package usecase

import (
	"context"
	"slices"

	"seats/model"
)

// Charts is what teachers do with their charts.
type Charts struct{ Repo Repo }

// ChartState is a chart as it is stored now.
type ChartState struct{ Chart *model.Chart }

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

// change stores a chart as its next revision, and returns the result.
func (c *Charts) change(ctx context.Context, by Caller, id string, change func(s *ChartState) error) (*ChartState, error) {
	var done *ChartState
	err := c.Repo.InOneStep(ctx, func(tx Tx) error {
		chart, err := ownChart(tx, id, by.Email)
		if err != nil {
			return err
		}
		s := &ChartState{chart}
		if err := change(s); err != nil {
			return err
		}
		s.Chart.Revision++
		s.Chart.UpdatedAt = by.Now
		s.Chart.Normalize()
		done = s
		return tx.SaveChart(s.Chart)
	})
	return done, err
}

// adopt puts a chart sent by a page in place of the stored one, unless the stored one has moved on.
func (s *ChartState) adopt(in *SavedChart) error {
	if s.Chart.DeletedAt != nil {
		return ErrNotFound
	}
	if in.Revision != s.Chart.Revision {
		return &Error{Kind: Conflict, Code: "stale", Detail: s} // R26
	}
	if problem := in.Problem(); problem != "" {
		return invalid(problem)
	}
	if s.Chart.AllLocked && !in.SameSeating(&s.Chart.Content) {
		return &Error{Kind: Conflict, Code: "all_locked"}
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
	return &ChartState{chart}, nil
}

func (c *Charts) Open(ctx context.Context, by Caller, id string) (*ChartState, error) {
	chart, err := ownChart(c.Repo.Read(ctx), id, by.Email)
	if err != nil {
		return nil, err
	}
	if chart.DeletedAt != nil {
		return nil, ErrNotFound
	}
	return &ChartState{chart}, nil
}

func (c *Charts) Save(ctx context.Context, by Caller, id string, in *SavedChart) (*ChartState, error) {
	return c.change(ctx, by, id, func(s *ChartState) error { return s.adopt(in) })
}

func (c *Charts) Lock(ctx context.Context, by Caller, id string, in *SavedChart) (*ChartState, error) {
	return c.change(ctx, by, id, func(s *ChartState) error {
		if err := s.adopt(in); err != nil {
			return err
		}
		s.Chart.AllLocked = true
		return nil
	})
}

func (c *Charts) Unlock(ctx context.Context, by Caller, id string, in *SavedChart) (*ChartState, error) {
	return c.change(ctx, by, id, func(s *ChartState) error {
		if err := s.adopt(in); err != nil {
			return err
		}
		s.Chart.AllLocked = false
		return nil
	})
}

func (c *Charts) Delete(ctx context.Context, by Caller, id string) error {
	_, err := c.change(ctx, by, id, func(s *ChartState) error {
		if s.Chart.DeletedAt == nil {
			s.Chart.DeletedAt = new(by.Now)
			s.Chart.DeleteAt = new(by.Now + model.KeepDeleted)
		}
		return nil
	})
	return err
}

func (c *Charts) Restore(ctx context.Context, by Caller, id string) error {
	_, err := c.change(ctx, by, id, func(s *ChartState) error {
		if s.Chart.DeleteAt != nil && *s.Chart.DeleteAt <= by.Now {
			return ErrNotFound
		}
		s.Chart.DeletedAt, s.Chart.DeleteAt = nil, nil
		return nil
	})
	return err
}
