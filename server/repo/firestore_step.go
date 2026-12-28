package repo

import (
	"context"

	"cloud.google.com/go/firestore"
	"seats/domain"
)

// step is one Firestore transaction.
type step struct {
	reader

	tx *firestore.Transaction
}

var _ Tx = step{}

func (r *Firestore) InOneStep(ctx context.Context, change func(Tx) error) error {
	return r.db.RunTransaction(ctx, func(_ context.Context, tx *firestore.Transaction) error {
		return change(step{reader{r, tx.Get}, tx})
	})
}

func (s step) SaveChart(chart *domain.Chart) error { return s.tx.Set(s.chart(chart.ID), chart) }
func (s step) SaveTeacher(t *domain.Teacher) error { return s.tx.Set(s.teacher(t.Email), t) }
