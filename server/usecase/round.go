package usecase

import (
	"context"
	"errors"
	"time"

	"seats/domain"
	"seats/domain/turns"
	"seats/repo"
)

// Rounds is the teacher's side of student turns.
type Rounds struct {
	repo   repo.Repo
	access domain.AccessUsecase
	clock  clock
}

var _ domain.RoundUsecase = (*Rounds)(nil)

// NewRounds returns the Rounds in store. It asks access who the admin is.
func NewRounds(
	store repo.Repo, access domain.AccessUsecase, now func() time.Time,
) *Rounds {
	return &Rounds{repo: store, access: access, clock: now}
}

func (r *Rounds) change(
	ctx context.Context, by domain.Caller, shown domain.ChartRef, change changeFunc,
) (*domain.ChartState, error) {
	return changeChart(ctx, r.repo, r.clock.now(), by, shown, change)
}

const farAway = 10 * 365 * domain.Day // keeps times well inside what can be added up

// roundOf works out the round this would be, and everything that keeps it from starting.
func roundOf(in *domain.Plan, allLocked bool, now int64) (turns.Round, []domain.Obstacle) {
	obstacles := []domain.Obstacle{}
	add := func(code string, n int64) {
		obstacles = append(obstacles, domain.Obstacle{Code: code, N: n})
	}
	if allLocked {
		add("all_locked", 0) // R11
	}

	listed := make(map[string]domain.Student, len(in.Chart.Students))
	for _, s := range in.Chart.Students {
		listed[s.ID] = s
	}
	seated := map[string]bool{}
	empty := 0
	for _, id := range in.Chart.Seats {
		if id == nil {
			empty++
		} else {
			seated[*id] = true
		}
	}
	chosen := make([]turns.Student, 0, len(in.Students))
	for _, id := range in.Students {
		s, ok := listed[id]
		if !ok {
			add("unknown_student", 0)
			continue
		}
		delete(listed, id) // so nobody is chosen twice
		if seated[id] {
			add("seated_student", 0) // R37
		}
		chosen = append(chosen, turns.Student{StudentID: id, No: s.No})
	}
	if len(in.Students) == 0 {
		add("no_students", 0)
	}
	if missing := len(chosen) - empty; missing > 0 {
		add("seats_missing", int64(missing)) // R38
	}

	limit := in.LimitSeconds
	if limit < turns.MinLimit || limit > turns.MaxLimit {
		add("limit", 0) // R30
		limit = min(max(limit, turns.MinLimit), turns.MaxLimit)
	}
	if in.OpenAt < now {
		add("open_past", 0)
	}
	if in.OpenAt > now+farAway || in.CloseAt > now+farAway || in.OpenAt < 0 || in.CloseAt < 0 {
		add("too_far", 0)
		return turns.Round{}, obstacles
	}
	round := turns.New(chosen, in.OpenAt, in.CloseAt, limit)
	if needs := round.NeedsUntil(); needs > in.CloseAt {
		add("too_short", needs) // R34
	}
	return round, obstacles
}

// Check shows every student's period before anything is shared (R30).
func (r *Rounds) Check(
	ctx context.Context,
	by domain.Caller,
	id string,
	in *domain.Plan,
) (*domain.PlanCheck, error) {
	chart, err := ownChart(r.repo.Read(ctx), id, by.Email)
	if err != nil {
		return nil, err
	}
	if problem := in.Chart.Problem(); problem != "" {
		return nil, invalid(problem)
	}
	now := r.clock.now()
	round, obstacles := roundOf(in, chart.AllLocked, now)
	return &domain.PlanCheck{Round: round, Obstacles: obstacles, Now: now}, nil
}

// Start saves the chart, locks everyone who has a seat, and makes the link and the codes.
func (r *Rounds) Start(
	ctx context.Context,
	by domain.Caller,
	id string,
	in *domain.Plan,
) (*domain.ChartState, error) {
	shown := domain.ChartRef{ID: id, Revision: in.Chart.Revision}
	return r.change(ctx, by, shown, func(tx repo.Tx, s *domain.ChartState) error {
		if s.Running() {
			return refuse(s, "turns_running")
		}
		// A teacher who is being removed right now must not leave a round behind.
		if !r.access.IsAdmin(by.Email) {
			teacher, err := tx.Teacher(by.Email)
			if err != nil && !errors.Is(err, domain.ErrNotFound) {
				return err
			}
			if err != nil || teacher.RemovedAt != nil {
				return domain.ErrSignedOut
			}
		}
		if s.Chart.AllLocked { // R11; the page does not show that yet, or it could not have asked
			return refuse(s, "all_locked")
		}
		if err := adopt(s, &in.Chart); err != nil {
			return err
		}
		plan, obstacles := roundOf(in, false, s.Now)
		if len(obstacles) > 0 {
			return &domain.Error{Kind: domain.Conflict, Code: "cannot_start", Detail: obstacles}
		}
		used := map[string]bool{}
		for i := range plan.Students {
			plan.Students[i].Code = freshCode(used)
		}
		s.Chart.Locked = []string{} // R10
		for _, id := range s.Chart.Seats {
			if id != nil {
				s.Chart.Locked = append(s.Chart.Locked, *id)
			}
		}
		s.Round = &domain.Round{
			Link:    domain.NewLink(),
			Round:   plan,
			ChartID: s.Chart.ID,
			Owner:   by.Email,
		}
		s.Round.CloseAt = in.CloseAt
		s.Chart.RoundID = &s.Round.Link
		return nil
	})
}

func freshCode(used map[string]bool) string {
	for {
		if code := domain.NewID(); !used[code] {
			used[code] = true
			return code
		}
	}
}

// duringTurns changes a running round. The page may still show one whose time has just run out.
func (r *Rounds) duringTurns(
	ctx context.Context,
	by domain.Caller,
	shown domain.ChartRef,
	change func(s *domain.ChartState) error,
) (*domain.ChartState, error) {
	return r.change(ctx, by, shown, func(_ repo.Tx, s *domain.ChartState) error {
		if !s.Running() {
			return refuse(s, "turns_ended")
		}
		return change(s)
	})
}

// CancelPick frees a seat that someone else took with a student's code. The student gets a new
// code.
func (r *Rounds) CancelPick(
	ctx context.Context,
	by domain.Caller,
	shown domain.ChartRef,
	studentID string,
) (*domain.ChartState, error) {
	return r.duringTurns(ctx, by, shown, func(s *domain.ChartState) error {
		student := s.Round.Find(studentID)
		if student == nil || student.Pick == nil {
			return refuse(s, "no_pick")
		}
		used := map[string]bool{}
		for _, other := range s.Round.Students {
			used[other.Code] = true
		}
		s.Chart.Unseat(studentID)
		s.Round.Cancel(studentID, freshCode(used), s.Now)
		return nil
	})
}

func (r *Rounds) SetClosing(
	ctx context.Context,
	by domain.Caller,
	shown domain.ChartRef,
	closeAt int64,
) (*domain.ChartState, error) {
	return r.duringTurns(ctx, by, shown, func(s *domain.ChartState) error {
		if closeAt > s.Now+farAway {
			return &domain.Error{Kind: domain.Invalid, Code: "too_far"}
		}
		if closeAt <= s.Round.CloseAt {
			return refuse(s, "not_later") // R36
		}
		s.Round.CloseAt = closeAt
		return nil
	})
}

func (r *Rounds) End(
	ctx context.Context,
	by domain.Caller,
	shown domain.ChartRef,
) (*domain.ChartState, error) {
	return r.duringTurns(ctx, by, shown, func(s *domain.ChartState) error {
		s.Round.End(turns.ByTeacher) // R44
		return nil
	})
}
