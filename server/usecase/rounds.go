package usecase

import (
	"context"
	"errors"

	"seats/model"
	"seats/turns"
)

// The teacher's side of student turns: check, start, cancel a pick, set a later closing time, end.

const farAway = 10 * 365 * model.Day // keeps times well inside what can be added up

// Plan is what a teacher fills in to start turns.
type Plan struct {
	Chart        SavedChart `json:"chart"`
	Students     []string   `json:"students"` // ids, in the order they choose
	OpenAt       int64      `json:"openAt"`
	CloseAt      int64      `json:"closeAt"`
	LimitSeconds int64      `json:"limitSeconds"`
}

// Obstacle is one reason why turns cannot start. The page explains it with the number given.
type Obstacle struct {
	Code string `json:"code"`
	N    int64  `json:"n,omitempty"`
}

// round works out the round this would be, and everything that keeps it from starting.
func (in *Plan) round(allLocked bool, now int64) (turns.Round, []Obstacle) {
	obstacles := []Obstacle{}
	add := func(code string, n int64) { obstacles = append(obstacles, Obstacle{code, n}) }
	if allLocked {
		add("all_locked", 0) // R11
	}

	listed := make(map[string]model.Student, len(in.Chart.Students))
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
	round := turns.New(chosen, in.OpenAt, in.CloseAt, limit, now)
	if needs := round.NeedsUntil(); needs > in.CloseAt {
		add("too_short", needs) // R34
	}
	return round, obstacles
}

// CheckTurns shows every student's period before anything is shared (R30).
func (c *Charts) CheckTurns(ctx context.Context, by Caller, id string, in *Plan) (turns.Round, []Obstacle, error) {
	chart, err := ownChart(c.Repo.Read(ctx), id, by.Email)
	if err != nil {
		return turns.Round{}, nil, err
	}
	if problem := in.Chart.Problem(); problem != "" {
		return turns.Round{}, nil, invalid(problem)
	}
	round, obstacles := in.round(chart.AllLocked, by.Now)
	return round, obstacles, nil
}

// StartTurns saves the chart, locks everyone who has a seat, and makes the link and the codes.
func (c *Charts) StartTurns(ctx context.Context, by Caller, id string, in *Plan) (*ChartState, error) {
	return c.change(ctx, by, id, func(tx Tx, s *ChartState) error {
		if s.running() {
			return s.refuse("turns_running")
		}
		// A teacher who is being removed right now must not leave a round behind.
		if !c.Access.IsAdmin(by.Email) {
			teacher, err := tx.Teacher(by.Email)
			if err != nil && !errors.Is(err, ErrNotFound) {
				return err
			}
			if err != nil || teacher.RemovedAt != nil {
				return ErrSignedOut
			}
		}
		if err := s.adopt(&in.Chart); err != nil {
			return err
		}
		plan, obstacles := in.round(s.Chart.AllLocked, by.Now)
		if len(obstacles) > 0 {
			return &Error{Kind: Conflict, Code: "cannot_start", Detail: obstacles}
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
		s.Round = &model.Round{Link: model.NewLink(), Round: plan, ChartID: s.Chart.ID, Owner: by.Email}
		s.Round.SetClosing(in.CloseAt)
		s.Chart.RoundID = &s.Round.Link
		return nil
	})
}

func freshCode(used map[string]bool) string {
	for {
		if code := model.NewID(); !used[code] {
			used[code] = true
			return code
		}
	}
}

// duringTurns changes a running round. Students keep changing the chart meanwhile, so no revision is asked for.
func (c *Charts) duringTurns(ctx context.Context, by Caller, id string, change func(s *ChartState) error) (*ChartState, error) {
	return c.change(ctx, by, id, func(_ Tx, s *ChartState) error {
		if !s.running() {
			return s.refuse("turns_ended")
		}
		return change(s)
	})
}

// CancelPick frees a seat that someone else took with a student's code. The student gets a new code.
func (c *Charts) CancelPick(ctx context.Context, by Caller, id, studentID string) (*ChartState, error) {
	return c.duringTurns(ctx, by, id, func(s *ChartState) error {
		student := s.Round.Find(studentID)
		if student == nil || student.Pick == nil {
			return s.refuse("no_pick")
		}
		used := map[string]bool{}
		for _, other := range s.Round.Students {
			used[other.Code] = true
		}
		s.Chart.Unseat(studentID)
		s.Round.Cancel(studentID, freshCode(used), by.Now)
		return nil
	})
}

func (c *Charts) SetClosing(ctx context.Context, by Caller, id string, closeAt int64) (*ChartState, error) {
	return c.duringTurns(ctx, by, id, func(s *ChartState) error {
		if closeAt <= s.Round.CloseAt || closeAt > by.Now+farAway {
			return s.refuse("not_later") // R36
		}
		s.Round.SetClosing(closeAt)
		return nil
	})
}

func (c *Charts) EndTurns(ctx context.Context, by Caller, id string) (*ChartState, error) {
	return c.duringTurns(ctx, by, id, func(s *ChartState) error {
		s.Round.End(turns.ByTeacher) // R44
		return nil
	})
}
