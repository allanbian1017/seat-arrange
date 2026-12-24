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

var _ domain.Tx = step{}

func (r *Repo) InOneStep(ctx context.Context, change func(domain.Tx) error) error {
	return r.db.RunTransaction(ctx, func(_ context.Context, tx *firestore.Transaction) error {
		return change(step{reader{r, tx.Get}, tx})
	})
}

func (s step) SaveChart(chart *domain.Chart) error { return s.tx.Set(s.chart(chart.ID), chart) }
func (s step) SaveTeacher(t *domain.Teacher) error { return s.tx.Set(s.teacher(t.Email), t) }

func (s step) DeleteChart(id string) error { return s.tx.Delete(s.chart(id)) }

func (s step) DeleteTeacher(email string) error {
	charts, err := s.tx.Documents(s.db.Collection("charts").Where("owner", "==", email)).GetAll()
	if err != nil {
		return err
	}
	for _, chart := range charts {
		if err := s.tx.Delete(chart.Ref); err != nil {
			return err
		}
	}
	return s.tx.Delete(s.teacher(email))
}
