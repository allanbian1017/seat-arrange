package usecase

import (
	"context"
	"errors"
	"slices"

	"seats/model"
	"seats/turns"
)

// Charts is the teacher's side: their charts, and the student turns on them (see rounds.go).
type Charts struct {
	Repo   Repo
	Access *Access
}

// ChartState is a chart with its latest round.
type ChartState struct {
	Chart *model.Chart
	Round *model.Round // settled up to Now; nil if there never was one
	Now   int64
}

func (s *ChartState) running() bool { return s.Round != nil && s.Round.IsRunning() }

// refuse sends the newest state along, because the page asking is behind.
func (s *ChartState) refuse(code string) error {
	return &Error{Kind: Conflict, Code: code, Detail: s}
}

func invalid(problem string) error {
	return &Error{Kind: Invalid, Code: "invalid", Detail: Problem(problem)}
}

// SavedChart is a whole chart sent by a page, with the revision it was made from.
type SavedChart struct {
	model.Content
	Revision int64 `json:"revision"`
}

// ownChart answers "not found" for someone else's chart too, so nobody learns that it exists.
func ownChart(from Reader, id, owner string) (*model.Chart, error) {
	if !model.ValidID(id) {
		return nil, ErrNotFound
	}
	chart, err := from.Chart(id)
	if err != nil {
		return nil, err
	}
	if chart.Owner != owner {
		return nil, ErrNotFound
	}
	return chart, nil
}

// load reads a chart of this teacher, and its latest round settled up to the request.
func load(from Reader, by Caller, id string) (*ChartState, error) {
	chart, err := ownChart(from, id, by.Email)
	if err != nil {
		return nil, err
	}
	s := &ChartState{Chart: chart, Now: by.Now}
	if chart.RoundID == nil {
		return s, nil
	}
	round, err := from.Round(*chart.RoundID)
	if errors.Is(err, ErrNotFound) { // deleted long after it ended
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	round.Settle(by.Now)
	s.Round = round
	return s, nil
}

// change stores a chart and its round all or nothing, and returns the result.
func (c *Charts) change(ctx context.Context, by Caller, id string, change func(tx Tx, s *ChartState) error) (*ChartState, error) {
	var done *ChartState
	err := c.Repo.InOneStep(ctx, func(tx Tx) error {
		s, err := load(tx, by, id)
		if err != nil {
			return err
		}
		before := s.Round
		if err := change(tx, s); err != nil {
			return err
		}
		s.Chart.Revision++
		s.Chart.UpdatedAt = by.Now
		s.Chart.Normalize()
		done = s
		if err := tx.SaveChart(s.Chart); err != nil {
			return err
		}
		switch {
		case s.Round == nil:
			return nil
		case s.Round != before:
			return tx.CreateRound(s.Round)
		}
		return tx.SaveRound(s.Round)
	})
	return done, err
}

// adopt puts a chart sent by a page in place of the stored one, unless the stored one has moved on.
func (s *ChartState) adopt(in *SavedChart) error {
	if s.Chart.DeletedAt != nil {
		return ErrNotFound
	}
	if s.running() {
		return s.refuse("turns_running")
	}
	if in.Revision != s.Chart.Revision {
		return s.refuse("stale") // R26
	}
	if problem := in.Problem(); problem != "" {
		return invalid(problem)
	}
	if s.Chart.AllLocked && !in.SameSeating(&s.Chart.Content) {
		return s.refuse("all_locked")
	}
	s.Chart.Content = in.Content
	return nil
}

// List returns the teacher's charts, the latest first, with the deleted ones that can still be restored.
func (c *Charts) List(ctx context.Context, by Caller) ([]model.Chart, error) {
	list, err := c.Repo.ChartsOf(ctx, by.Email)
	if err != nil {
		return nil, err
	}
	list = slices.DeleteFunc(list, func(chart model.Chart) bool {
		return chart.DeleteAt != nil && *chart.DeleteAt <= by.Now // the next clean-up deletes it
	})
	slices.SortFunc(list, func(a, b model.Chart) int { return int(b.UpdatedAt - a.UpdatedAt) })
	return list, nil
}

func (c *Charts) Create(ctx context.Context, by Caller, in model.Content) (*ChartState, error) {
	if problem := in.Problem(); problem != "" {
		return nil, invalid(problem)
	}
	chart := &model.Chart{ID: model.NewID(), Content: in, Owner: by.Email, Revision: 1, UpdatedAt: by.Now}
	chart.Normalize()
	if err := c.Repo.CreateChart(ctx, chart); err != nil {
		return nil, err
	}
	return &ChartState{Chart: chart, Now: by.Now}, nil
}

func (c *Charts) Open(ctx context.Context, by Caller, id string) (*ChartState, error) {
	s, err := load(c.Repo.Read(ctx), by, id)
	if err != nil {
		return nil, err
	}
	if s.Chart.DeletedAt != nil {
		return nil, ErrNotFound
	}
	return s, nil
}

func (c *Charts) Save(ctx context.Context, by Caller, id string, in *SavedChart) (*ChartState, error) {
	return c.change(ctx, by, id, func(_ Tx, s *ChartState) error { return s.adopt(in) })
}

// Lock also ends student turns (R42). The page's own copy is then not saved: it could only be older.
func (c *Charts) Lock(ctx context.Context, by Caller, id string, in *SavedChart) (*ChartState, error) {
	return c.change(ctx, by, id, func(_ Tx, s *ChartState) error {
		if s.running() {
			s.Round.End(turns.Locked)
		} else if err := s.adopt(in); err != nil {
			return err
		}
		s.Chart.AllLocked = true
		return nil
	})
}

func (c *Charts) Unlock(ctx context.Context, by Caller, id string, in *SavedChart) (*ChartState, error) {
	return c.change(ctx, by, id, func(_ Tx, s *ChartState) error {
		if err := s.adopt(in); err != nil {
			return err
		}
		s.Chart.AllLocked = false
		return nil
	})
}

func (c *Charts) Delete(ctx context.Context, by Caller, id string) error {
	_, err := c.change(ctx, by, id, func(_ Tx, s *ChartState) error {
		if s.running() {
			return s.refuse("turns_running")
		}
		if s.Chart.DeletedAt == nil {
			s.Chart.DeletedAt = new(by.Now)
			s.Chart.DeleteAt = new(by.Now + model.KeepDeleted)
		}
		return nil
	})
	return err
}

func (c *Charts) Restore(ctx context.Context, by Caller, id string) error {
	_, err := c.change(ctx, by, id, func(_ Tx, s *ChartState) error {
		if s.Chart.DeleteAt != nil && *s.Chart.DeleteAt <= by.Now {
			return ErrNotFound
		}
		s.Chart.DeletedAt, s.Chart.DeleteAt = nil, nil
		return nil
	})
	return err
}
