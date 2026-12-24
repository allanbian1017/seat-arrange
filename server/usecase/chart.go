package usecase

import (
	"context"
	"errors"
	"slices"

	"seats/domain"
	"seats/domain/turns"
	"seats/repo"
)

// Charts is what teachers do with their charts.
type Charts struct{ repo repo.Repo }

var _ domain.ChartUsecase = (*Charts)(nil)

// NewCharts returns the Charts in store.
func NewCharts(store repo.Repo) *Charts { return &Charts{store} }

// refuse sends the newest state along, because the page asking is behind.
func refuse(s *domain.ChartState, code string) error {
	return &domain.Error{Kind: domain.Conflict, Code: code, Detail: s}
}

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

// load reads a chart of this teacher, and its latest round settled up to the request.
func load(from repo.Reader, by domain.Caller, id string) (*domain.ChartState, error) {
	chart, err := ownChart(from, id, by.Email)
	if err != nil {
		return nil, err
	}
	s := &domain.ChartState{Chart: chart, Now: by.Now}
	if chart.RoundID == nil {
		return s, nil
	}
	round, err := from.Round(*chart.RoundID)
	if errors.Is(err, domain.ErrNotFound) { // deleted long after it ended
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	round.Settle(by.Now)
	s.Round = round
	return s, nil
}

type changeFunc func(tx repo.Tx, s *domain.ChartState) error

// changeChart stores a chart and its round all or nothing, and returns the result.
func changeChart(
	ctx context.Context, store repo.Repo, by domain.Caller, id string, change changeFunc,
) (*domain.ChartState, error) {
	var done *domain.ChartState
	err := store.InOneStep(ctx, func(tx repo.Tx) error {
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
	if s.Running() {
		return refuse(s, "turns_running")
	}
	if in.Revision != s.Chart.Revision {
		return refuse(s, "stale") // R26
	}
	if problem := in.Problem(); problem != "" {
		return invalid(problem)
	}
	if s.Chart.AllLocked && !in.SameSeating(&s.Chart.Content) {
		return refuse(s, "all_locked")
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
	list = slices.DeleteFunc(list, func(chart domain.Chart) bool {
		return chart.DeleteAt != nil && *chart.DeleteAt <= by.Now // the next clean-up deletes it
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
		UpdatedAt: by.Now,
	}
	chart.Normalize()
	if err := c.repo.CreateChart(ctx, chart); err != nil {
		return nil, err
	}
	return &domain.ChartState{Chart: chart, Now: by.Now}, nil
}

func (c *Charts) Open(
	ctx context.Context, by domain.Caller, id string,
) (*domain.ChartState, error) {
	s, err := load(c.repo.Read(ctx), by, id)
	if err != nil {
		return nil, err
	}
	if s.Chart.DeletedAt != nil {
		return nil, domain.ErrNotFound
	}
	return s, nil
}

func (c *Charts) Save(
	ctx context.Context, by domain.Caller, id string, in *domain.SavedChart,
) (*domain.ChartState, error) {
	return changeChart(ctx, c.repo, by, id, func(_ repo.Tx, s *domain.ChartState) error {
		return adopt(s, in)
	})
}

// Lock ends running turns (R42). The page's own copy is then not saved: it could only be older.
func (c *Charts) Lock(
	ctx context.Context, by domain.Caller, id string, in *domain.SavedChart,
) (*domain.ChartState, error) {
	return changeChart(ctx, c.repo, by, id, func(_ repo.Tx, s *domain.ChartState) error {
		if s.Running() {
			s.Round.End(turns.Locked)
		} else if err := adopt(s, in); err != nil {
			return err
		}
		s.Chart.AllLocked = true
		return nil
	})
}

func (c *Charts) Unlock(
	ctx context.Context, by domain.Caller, id string, in *domain.SavedChart,
) (*domain.ChartState, error) {
	return changeChart(ctx, c.repo, by, id, func(_ repo.Tx, s *domain.ChartState) error {
		if err := adopt(s, in); err != nil {
			return err
		}
		s.Chart.AllLocked = false
		return nil
	})
}

func (c *Charts) Delete(ctx context.Context, by domain.Caller, id string) error {
	_, err := changeChart(ctx, c.repo, by, id, func(_ repo.Tx, s *domain.ChartState) error {
		if s.Running() {
			return refuse(s, "turns_running")
		}
		if s.Chart.DeletedAt == nil {
			s.Chart.DeletedAt = new(by.Now)
			s.Chart.DeleteAt = new(by.Now + domain.KeepDeleted)
		}
		return nil
	})
	return err
}

func (c *Charts) Restore(ctx context.Context, by domain.Caller, id string) error {
	_, err := changeChart(ctx, c.repo, by, id, func(_ repo.Tx, s *domain.ChartState) error {
		if s.Chart.DeleteAt != nil && *s.Chart.DeleteAt <= by.Now {
			return domain.ErrNotFound
		}
		s.Chart.DeletedAt, s.Chart.DeleteAt = nil, nil
		return nil
	})
	return err
}
