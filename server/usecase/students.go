package usecase

import (
	"context"
	"crypto/subtle"
	"errors"

	"seats/model"
	"seats/turns"
)

// Students is the students' side of turns. A request holds a code and at most a seat: the student comes from
// the code, and the time from the server's own clock (R23, R68). Nothing here knows who is signed in as a
// teacher (R27).
type Students struct {
	Repo   Repo
	Uptime *Uptime

	guard guard
}

func NewStudents(repo Repo, uptime *Uptime) *Students {
	return &Students{Repo: repo, Uptime: uptime, guard: newGuard()}
}

// Visit is one request to a class link.
type Visit struct {
	Browser string // a random name from a cookie
	Link    string
	Code    string
	Now     int64
}

// Turn is where a student stands. It never holds anything about another student.
type Turn struct {
	State   string // waiting, choosing, seated, out, ended or closed
	Now     int64
	CloseAt int64
	Student *turns.Student // nil once the closing time has passed, whatever the code
	Start   int64          // of the next or current period; 0 if there is none
	End     int64
	Room    *model.Chart // only during the student's own period
}

func turnOf(r *model.Round, student *turns.Student, room *model.Chart, now int64) *Turn {
	t := &Turn{Now: now, CloseAt: r.CloseAt, Student: student}
	if student == nil {
		t.State = "closed"
		return t
	}
	start, end, waits := r.Period(student.StudentID)
	switch {
	case student.Pick != nil:
		t.State = "seated"
	case waits && r.Choosing(now) == student.StudentID:
		t.State, t.Room = "choosing", room
	case waits:
		t.State = "waiting"
	case student.Misses > 1:
		t.State = "out"
	default:
		t.State = "ended"
	}
	if waits {
		t.Start, t.End = start, min(end, r.CloseAt)
	}
	return t
}

// enter checks the link and the code. It returns a nil student once the closing time has passed, whatever the code.
func enter(from Reader, v Visit) (*model.Round, *turns.Student, error) {
	round, err := from.Round(v.Link)
	if err != nil {
		return nil, nil, err
	}
	round.Settle(v.Now)
	if v.Now >= round.CloseAt {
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
		return nil, nil, errWrongCode
	}
	return round, found, nil
}

// guarded puts the limits on guessing around both things a student can do.
func (s *Students) guarded(ctx context.Context, v Visit, do func() (*Turn, error)) (*Turn, error) {
	wait := func(seconds int64) error {
		return &Error{Kind: TooMany, Code: "wait", Detail: Seconds(seconds)}
	}
	if seconds := s.guard.wait(v.Browser, v.Now); seconds > 0 {
		return nil, wait(seconds)
	}
	if !model.ValidLink(v.Link) {
		return nil, ErrNotFound
	}
	if !s.guard.mayLookUp(v.Link, v.Now) {
		return nil, &Error{Kind: TooMany, Code: "busy"}
	}
	if err := s.Uptime.Awake(ctx, v.Now); err != nil {
		return nil, err
	}
	turn, err := do()
	switch {
	case errors.Is(err, ErrNotFound):
		s.guard.lookedUp(v.Link, false)
	case errors.Is(err, errWrongCode):
		s.guard.lookedUp(v.Link, true)
		if seconds := s.guard.result(v.Browser, false, v.Now); seconds > 0 {
			return nil, wait(seconds)
		}
	case err == nil:
		s.guard.lookedUp(v.Link, true)
		s.guard.result(v.Browser, true, v.Now)
	}
	return turn, err
}

func (s *Students) Status(ctx context.Context, v Visit) (*Turn, error) {
	return s.guarded(ctx, v, func() (*Turn, error) {
		from := s.Repo.Read(ctx)
		round, student, err := enter(from, v)
		if err != nil {
			return nil, err
		}
		var room *model.Chart
		if student != nil && round.Choosing(v.Now) == student.StudentID {
			if room, err = ownChart(from, round.ChartID, round.Owner); err != nil {
				return nil, err
			}
		}
		return turnOf(round, student, room, v.Now), nil
	})
}

// Confirm gives the student the seat, if it is their period and the seat is empty. The round and the chart
// change together or not at all. A student who already has a seat gets that one as the answer, whatever was
// asked, so confirming twice does no harm (R46).
func (s *Students) Confirm(ctx context.Context, v Visit, row, col int) (*Turn, error) {
	return s.guarded(ctx, v, func() (*Turn, error) {
		var turn *Turn
		err := s.Repo.InOneStep(ctx, func(tx Tx) error {
			round, student, err := enter(tx, v)
			if err != nil {
				return err
			}
			if student == nil || round.Choosing(v.Now) != student.StudentID {
				turn = turnOf(round, student, nil, v.Now) // closed, seated already, too early or too late (R24)
				return nil
			}
			chart, err := ownChart(tx, round.ChartID, round.Owner)
			if err != nil {
				return err
			}
			if row < 1 || row > chart.Rows || col < 1 || col > chart.Cols {
				return &Error{Kind: Invalid, Code: "bad_seat"}
			}
			seat := (row-1)*chart.Cols + col - 1
			if chart.Seats[seat] != nil {
				return &Error{Kind: Conflict, Code: "taken", Detail: turnOf(round, student, chart, v.Now)}
			}
			id := student.StudentID
			chart.Seats[seat] = &id
			chart.Locked = append(chart.Locked, id)
			chart.Revision++
			chart.UpdatedAt = v.Now
			round.Confirm(id, row, col, v.Now)
			turn = turnOf(round, round.Find(id), nil, v.Now)
			if err := tx.SaveChart(chart); err != nil {
				return err
			}
			return tx.SaveRound(round)
		})
		return turn, err
	})
}
