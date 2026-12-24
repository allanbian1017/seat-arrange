package usecase

import (
	"context"
	"errors"

	"seats/domain"
	"seats/repo"
)

// Cleaning deletes for good whatever has waited its 30 days. It runs once an hour.
type Cleaning struct{ Repo repo.Repo }

var _ domain.CleaningUsecase = (*Cleaning)(nil)

func (c *Cleaning) Clean(ctx context.Context, now int64) error {
	due := func(at *int64) bool { return at != nil && *at <= now }
	return errors.Join(
		c.each(ctx, now, c.Repo.TeachersToDelete, func(tx repo.Tx, email string) error {
			teacher, err := tx.Teacher(email)
			if err != nil || !due(teacher.DeleteAt) {
				return err
			}
			return tx.DeleteTeacher(email)
		}),
		c.each(ctx, now, c.Repo.ChartsToDelete, func(tx repo.Tx, id string) error {
			chart, err := tx.Chart(id)
			if err != nil || !due(chart.DeleteAt) {
				return err
			}
			return tx.DeleteChart(id)
		}),
	)
}

// each erases everything whose time has come. Each document is read again inside its own step,
// because it could have been restored or deleted in the meantime.
func (c *Cleaning) each(
	ctx context.Context,
	now int64,
	find func(ctx context.Context, now int64) ([]string, error),
	erase func(tx repo.Tx, name string) error,
) error {
	names, err := find(ctx, now)
	if err != nil {
		return err
	}
	for _, name := range names {
		err := c.Repo.InOneStep(ctx, func(tx repo.Tx) error { return erase(tx, name) })
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return err
		}
	}
	return nil
}
