package usecase

import (
	"context"
	"errors"
	"slices"
	"time"

	"seats/domain"
	"seats/domain/turns"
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

// refuse sends the newest state along, because the page asking is behind.
func refuse(s *domain.ChartState, code string) error {
	return &domain.Error{Kind: domain.Conflict, Code: code, Detail: s}
}

func invalid(problem string) error {
	return &domain.Error{Kind: domain.Invalid, Code: "invalid", Detail: domain.Problem(problem)}
}

// ownChart answers "not found" for someone else's chart too, so nobody learns that it exists.
func ownChart(
	read func(id string) (*domain.Chart, error), id, owner string,
) (*domain.Chart, error) {
	if !domain.ValidID(id) {
		return nil, domain.ErrNotFound
	}
	chart, err := read(id)
	if err != nil {
		return nil, err
	}
	if chart.Owner != owner {
		return nil, domain.ErrNotFound
	}
	return chart, nil
}

// withRound adds the chart's latest round, settled up to now.
func withRound(
	from repo.Reader, chart *domain.Chart, now int64,
) (*domain.ChartState, error) {
	s := &domain.ChartState{Chart: chart, Now: now}
	if chart.RoundID == nil {
		return s, nil
	}
	round, err := from.Round(*chart.RoundID)
	if errors.Is(err, domain.ErrNotFound) { // erased by hand, see ADR 0030
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	round.Settle(now)
	s.Round = round
	return s, nil
}

// openChart is a chart as the teacher's page gets it.
func openChart(
	from repo.Reader, by domain.Caller, id string, now int64,
) (*domain.ChartState, error) {
	chart, err := ownChart(from.Chart, id, by.Email)
	if err != nil {
		return nil, err
	}
	if chart.DeletedAt != nil {
		return nil, domain.ErrNotFound
	}
	return withRound(from, chart, now)
}

type (
	findFunc   func(tx repo.Tx) (*domain.Chart, error)
	changeFunc func(tx repo.Tx, s *domain.ChartState) error
)

// changeChart changes a chart that is open on a page. The database finds it only at the revision
// the page shows, whatever the change is (ADR 0036).
func changeChart(
	ctx context.Context,
	store repo.Repo,
	now int64,
	by domain.Caller,
	shown domain.ChartRef,
	change changeFunc,
) (*domain.ChartState, error) {
	done, err := storeChange(ctx, store, now, func(tx repo.Tx) (*domain.Chart, error) {
		chart, err := ownChart(func(id string) (*domain.Chart, error) {
			return tx.ChartAt(id, shown.Revision)
		}, shown.ID, by.Email)
		if err == nil && chart.DeletedAt != nil {
			return nil, domain.ErrNotFound
		}
		return chart, err
	}, change)
	if !errors.Is(err, repo.ErrOutdated) {
		return done, err
	}
	newest, err := openChart(store.Read(ctx), by, shown.ID, now)
	if err != nil {
		return nil, err
	}
	return nil, refuse(newest, "stale") // R26
}

// storeChange stores a chart and its round all or nothing, and returns the result.
func storeChange(
	ctx context.Context,
	store repo.Repo,
	now int64,
	find findFunc,
	change changeFunc,
) (*domain.ChartState, error) {
	var done *domain.ChartState
	err := store.Transaction(ctx, func(tx repo.Tx) error {
		chart, err := find(tx)
		if err != nil {
			return err
		}
		s, err := withRound(tx, chart, now)
		if err != nil {
			return err
		}
		before := s.Round
		if err := change(tx, s); err != nil {
			return err
		}
		s.Chart.UpdatedAt = now
		s.Chart.Normalize()
		done = s
		if err := tx.SaveChart(s.Chart); err != nil {
			return err
		}
		switch {
		case s.Round == nil:
			return nil
		case before == nil || s.Round.Link != before.Link: // new turns have a new link
			return tx.CreateRound(s.Round)
		}
		return tx.SaveRound(s.Round)
	})
	if err != nil {
		return nil, err
	}
	return done, nil
}

func (c *Charts) change(
	ctx context.Context, by domain.Caller, shown domain.ChartRef, change changeFunc,
) (*domain.ChartState, error) {
	return changeChart(ctx, c.repo, c.clock.now(), by, shown, change)
}

// mark is for changes from the list of charts, which shows no revision. They can be undone.
func (c *Charts) mark(
	ctx context.Context, by domain.Caller, id string, change changeFunc,
) error {
	_, err := storeChange(ctx, c.repo, c.clock.now(), func(tx repo.Tx) (*domain.Chart, error) {
		return ownChart(tx.Chart, id, by.Email)
	}, change)
	return err
}

// adopt puts a chart sent by a page in place of the stored one.
func adopt(s *domain.ChartState, in *domain.SavedChart) error {
	if s.Running() {
		return refuse(s, "turns_running")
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

// List returns the teacher's charts, the latest first, with the deleted ones.
func (c *Charts) List(ctx context.Context, by domain.Caller) ([]domain.Chart, error) {
	list, err := c.repo.ChartsOf(ctx, by.Email)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(list, func(a, b domain.Chart) int { return int(b.UpdatedAt - a.UpdatedAt) })
	return list, nil
}

func (c *Charts) Create(
	ctx context.Context, by domain.Caller, in domain.Content,
) (*domain.ChartState, error) {
	if problem := in.Problem(); problem != "" {
		return nil, invalid(problem)
	}
	now := c.clock.now()
	chart := &domain.Chart{
		Content:   in,
		ID:        domain.NewID(),
		Owner:     by.Email,
		UpdatedAt: now,
	}
	chart.Normalize()
	if err := c.repo.CreateChart(ctx, chart); err != nil {
		return nil, err
	}
	return &domain.ChartState{Chart: chart, Now: now}, nil
}

func (c *Charts) Open(
	ctx context.Context, by domain.Caller, id string,
) (*domain.ChartState, error) {
	return openChart(c.repo.Read(ctx), by, id, c.clock.now())
}

func (c *Charts) Save(
	ctx context.Context, by domain.Caller, id string, in *domain.SavedChart,
) (*domain.ChartState, error) {
	shown := domain.ChartRef{ID: id, Revision: in.Revision}
	return c.change(ctx, by, shown, func(_ repo.Tx, s *domain.ChartState) error {
		return adopt(s, in)
	})
}

// Lock ends running turns (R42). The page's own copy is then not saved: it could only be older.
func (c *Charts) Lock(
	ctx context.Context, by domain.Caller, id string, in *domain.SavedChart,
) (*domain.ChartState, error) {
	shown := domain.ChartRef{ID: id, Revision: in.Revision}
	return c.change(ctx, by, shown, func(_ repo.Tx, s *domain.ChartState) error {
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
	shown := domain.ChartRef{ID: id, Revision: in.Revision}
	return c.change(ctx, by, shown, func(_ repo.Tx, s *domain.ChartState) error {
		if err := adopt(s, in); err != nil {
			return err
		}
		s.Chart.AllLocked = false
		return nil
	})
}

func (c *Charts) Delete(ctx context.Context, by domain.Caller, id string) error {
	return c.mark(ctx, by, id, func(_ repo.Tx, s *domain.ChartState) error {
		if s.Running() {
			return refuse(s, "turns_running")
		}
		if s.Chart.DeletedAt == nil {
			s.Chart.DeletedAt = new(s.Now)
		}
		return nil
	})
}

func (c *Charts) Restore(ctx context.Context, by domain.Caller, id string) error {
	return c.mark(ctx, by, id, func(_ repo.Tx, s *domain.ChartState) error {
		s.Chart.DeletedAt = nil
		return nil
	})
}
