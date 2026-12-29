package usecase

import (
	"context"
	"crypto/subtle"
	"errors"
	"time"

	"seats/domain"
	"seats/domain/turns"
	"seats/repo"
)

// StudentTurns is the students' side of turns. A request holds a code and at most a seat: the
// student comes from the code, and the time from the server's own clock (R23, R68). Nothing here
// knows who is signed in as a teacher (R27).
type StudentTurns struct {
	repo   repo.Repo
	uptime domain.UptimeUsecase
	clock  clock

	guard guard
}

var _ domain.StudentTurnUsecase = (*StudentTurns)(nil)

// NewStudentTurns returns a StudentTurns that remembers nobody yet.
func NewStudentTurns(
	store repo.Repo, uptime domain.UptimeUsecase, now func() time.Time,
) *StudentTurns {
	return &StudentTurns{repo: store, uptime: uptime, clock: now, guard: newGuard()}
}

func turnOf(r *domain.Round, student *turns.Student, room *domain.Chart, now int64) *domain.Turn {
	t := &domain.Turn{Now: now, CloseAt: r.CloseAt, Student: student}
	if student == nil {
		t.State = domain.TurnClosed
		return t
	}
	startAt, endAt, waits := r.Period(student.StudentID)
	switch {
	case student.Pick != nil:
		t.State = domain.TurnSeated
	case waits && r.Choosing(now) == student.StudentID:
		t.State, t.Room = domain.TurnChoosing, room
	case waits:
		t.State = domain.TurnWaiting
	case student.Misses > 1:
		t.State = domain.TurnOut
	default:
		t.State = domain.TurnEnded
	}
	if waits {
		t.StartAt, t.EndAt = startAt, min(endAt, r.CloseAt)
	}
	return t
}

// enter checks the link and the code. It returns a nil student once the closing time has passed,
// whatever the code.
func enter(
	from repo.Reader, v domain.Visit, now int64,
) (*domain.Round, *turns.Student, error) {
	round, err := from.Round(v.Link)
	if err != nil {
		return nil, nil, err
	}
	round.Settle(now)
	if now >= round.CloseAt {
		return round, nil, nil // R35
	}
	var found *turns.Student
	for i := range round.Students {
		known := round.Students[i].Code
		if known != "" && subtle.ConstantTimeCompare([]byte(known), []byte(v.Code)) == 1 {
			found = &round.Students[i]
		}
	}
	if found == nil {
		return nil, nil, domain.ErrWrongCode
	}
	return round, found, nil
}

// guarded puts the limits on guessing around both things a student can do.
func (s *StudentTurns) guarded(
	ctx context.Context,
	v domain.Visit,
	do func(now int64) (*domain.Turn, error),
) (*domain.Turn, error) {
	wait := func(seconds int64) error {
		return &domain.Error{Kind: domain.TooMany, Code: "wait", Detail: domain.Seconds(seconds)}
	}
	// First, because after a stop it moves the periods. A time from before could be too early.
	if err := s.uptime.Awake(ctx); err != nil {
		return nil, err
	}
	now := s.clock.now()
	if seconds := s.guard.wait(v.Browser, now); seconds > 0 {
		return nil, wait(seconds)
	}
	if !domain.ValidLink(v.Link) {
		return nil, domain.ErrNotFound
	}
	if !s.guard.mayLookUp(v.Link, now) {
		return nil, &domain.Error{Kind: domain.TooMany, Code: "busy"}
	}
	turn, err := do(now)
	switch {
	case errors.Is(err, domain.ErrNotFound):
		s.guard.lookedUp(v.Link, false)
	case errors.Is(err, domain.ErrWrongCode):
		s.guard.lookedUp(v.Link, true)
		if seconds := s.guard.result(v.Browser, false, now); seconds > 0 {
			return nil, wait(seconds)
		}
	case err == nil:
		s.guard.lookedUp(v.Link, true)
		s.guard.result(v.Browser, true, now)
	}
	return turn, err
}

func (s *StudentTurns) Status(ctx context.Context, v domain.Visit) (*domain.Turn, error) {
	return s.guarded(ctx, v, func(now int64) (*domain.Turn, error) {
		from := s.repo.Read(ctx)
		round, student, err := enter(from, v, now)
		if err != nil {
			return nil, err
		}
		var room *domain.Chart
		if student != nil && round.Choosing(now) == student.StudentID {
			if room, err = ownChart(from, round.ChartID, round.Owner); err != nil {
				return nil, err
			}
		}
		return turnOf(round, student, room, now), nil
	})
}

// Confirm gives the student the seat, if it is their period and the seat is empty. The round and
// the chart change together or not at all. A student who already has a seat gets that one as the
// answer, whatever was asked, so confirming twice does no harm (R46).
func (s *StudentTurns) Confirm(
	ctx context.Context,
	v domain.Visit,
	row, col int,
) (*domain.Turn, error) {
	return s.guarded(ctx, v, func(now int64) (*domain.Turn, error) {
		var turn *domain.Turn
		err := s.repo.Transaction(ctx, func(tx repo.Tx) error {
			round, student, err := enter(tx, v, now)
			if err != nil {
				return err
			}
			if student == nil || round.Choosing(now) != student.StudentID {
				// Closed, seated already, too early or too late (R24).
				turn = turnOf(round, student, nil, now)
				return nil
			}
			chart, err := ownChart(tx, round.ChartID, round.Owner)
			if err != nil {
				return err
			}
			if row < 1 || row > chart.Rows || col < 1 || col > chart.Cols {
				return &domain.Error{Kind: domain.Invalid, Code: "bad_seat"}
			}
			seat := (row-1)*chart.Cols + col - 1
			if chart.Seats[seat] != nil {
				return &domain.Error{
					Kind:   domain.Conflict,
					Code:   "taken",
					Detail: turnOf(round, student, chart, now),
				}
			}
			id := student.StudentID
			chart.Seats[seat] = &id
			chart.Locked = append(chart.Locked, id)
			chart.Revision++
			chart.UpdatedAt = now
			round.Confirm(id, row, col, now)
			turn = turnOf(round, round.Find(id), nil, now)
			if err := tx.SaveChart(chart); err != nil {
				return err
			}
			return tx.SaveRound(round)
		})
		return turn, err
	})
}
