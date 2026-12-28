package usecase

import (
	"context"
	"slices"
	"time"

	"seats/domain"
	"seats/repo"
)

// Charts is what teachers do with their charts.
type Charts struct {
	repo  repo.Repo
	clock clock
}

var _ domain.ChartUsecase = (*Charts)(nil)

// NewCharts returns the Charts in store.
func NewCharts(store repo.Repo, now func() time.Time) *Charts { return &Charts{store, now} }

func invalid(problem string) error {
	return &domain.Error{Kind: domain.Invalid, Code: "invalid", Detail: domain.Problem(problem)}
}

// ownChart answers "not found" for someone else's chart too, so nobody learns that it exists.
func ownChart(from repo.Reader, id, owner string) (*domain.Chart, error) {
	if !domain.ValidID(id) {
		return nil, domain.ErrNotFound
	}
	chart, err := from.Chart(id)
	if err != nil {
		return nil, err
	}
	if chart.Owner != owner {
		return nil, domain.ErrNotFound
	}
	return chart, nil
}

type changeFunc func(s *domain.ChartState, now int64) error

// change stores a chart as its next revision, and returns the result.
func (c *Charts) change(
	ctx context.Context, by domain.Caller, id string, change changeFunc,
) (*domain.ChartState, error) {
	now := c.clock.now()
	var done *domain.ChartState
	err := c.repo.InOneStep(ctx, func(tx repo.Tx) error {
		chart, err := ownChart(tx, id, by.Email)
		if err != nil {
			return err
		}
		s := &domain.ChartState{Chart: chart}
		if err := change(s, now); err != nil {
			return err
		}
		s.Chart.Revision++
		s.Chart.UpdatedAt = now
		s.Chart.Normalize()
		done = s
		return tx.SaveChart(s.Chart)
	})
	if err != nil {
		return nil, err
	}
	return done, nil
}

// adopt puts a chart sent by a page in place of the stored one, unless the stored one has moved
// on.
func adopt(s *domain.ChartState, in *domain.SavedChart) error {
	if s.Chart.DeletedAt != nil {
		return domain.ErrNotFound
	}
	if in.Revision != s.Chart.Revision {
		return &domain.Error{Kind: domain.Conflict, Code: "stale", Detail: s} // R26
	}
	if problem := in.Problem(); problem != "" {
		return invalid(problem)
	}
	if s.Chart.AllLocked && !in.SameSeating(&s.Chart.Content) {
		return &domain.Error{Kind: domain.Conflict, Code: "all_locked"}
	}
	s.Chart.Content = in.Content
	return nil
}

// List returns the teacher's charts, the latest first, with the deleted ones that can still be
// restored.
func (c *Charts) List(ctx context.Context, by domain.Caller) ([]domain.Chart, error) {
	list, err := c.repo.ChartsOf(ctx, by.Email)
	if err != nil {
		return nil, err
	}
	now := c.clock.now()
	list = slices.DeleteFunc(list, func(chart domain.Chart) bool {
		return chart.DeleteAt != nil && *chart.DeleteAt <= now // the next clean-up deletes it
	})
	slices.SortFunc(list, func(a, b domain.Chart) int { return int(b.UpdatedAt - a.UpdatedAt) })
	return list, nil
}

func (c *Charts) Create(
	ctx context.Context, by domain.Caller, in domain.Content,
) (*domain.ChartState, error) {
	if problem := in.Problem(); problem != "" {
		return nil, invalid(problem)
	}
	chart := &domain.Chart{
		Content:   in,
		ID:        domain.NewID(),
		Owner:     by.Email,
		Revision:  1,
		UpdatedAt: c.clock.now(),
	}
	chart.Normalize()
	if err := c.repo.CreateChart(ctx, chart); err != nil {
		return nil, err
	}
	return &domain.ChartState{Chart: chart}, nil
}

func (c *Charts) Open(
	ctx context.Context, by domain.Caller, id string,
) (*domain.ChartState, error) {
	chart, err := ownChart(c.repo.Read(ctx), id, by.Email)
	if err != nil {
		return nil, err
	}
	if chart.DeletedAt != nil {
		return nil, domain.ErrNotFound
	}
	return &domain.ChartState{Chart: chart}, nil
}

func (c *Charts) Save(
	ctx context.Context, by domain.Caller, id string, in *domain.SavedChart,
) (*domain.ChartState, error) {
	return c.change(ctx, by, id, func(s *domain.ChartState, _ int64) error {
		return adopt(s, in)
	})
}

func (c *Charts) Lock(
	ctx context.Context, by domain.Caller, id string, in *domain.SavedChart,
) (*domain.ChartState, error) {
	return c.change(ctx, by, id, func(s *domain.ChartState, _ int64) error {
		if err := adopt(s, in); err != nil {
			return err
		}
		s.Chart.AllLocked = true
		return nil
	})
}

func (c *Charts) Unlock(
	ctx context.Context, by domain.Caller, id string, in *domain.SavedChart,
) (*domain.ChartState, error) {
	return c.change(ctx, by, id, func(s *domain.ChartState, _ int64) error {
		if err := adopt(s, in); err != nil {
			return err
		}
		s.Chart.AllLocked = false
		return nil
	})
}

func (c *Charts) Delete(ctx context.Context, by domain.Caller, id string) error {
	_, err := c.change(ctx, by, id, func(s *domain.ChartState, now int64) error {
		if s.Chart.DeletedAt == nil {
			s.Chart.DeletedAt = new(now)
			s.Chart.DeleteAt = new(now + domain.KeepDeleted)
		}
		return nil
	})
	return err
}

func (c *Charts) Restore(ctx context.Context, by domain.Caller, id string) error {
	_, err := c.change(ctx, by, id, func(s *domain.ChartState, now int64) error {
		if s.Chart.DeleteAt != nil && *s.Chart.DeleteAt <= now {
			return domain.ErrNotFound
		}
		s.Chart.DeletedAt, s.Chart.DeleteAt = nil, nil
		return nil
	})
	return err
}
