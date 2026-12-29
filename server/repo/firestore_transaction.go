package repo

import (
	"context"

	"cloud.google.com/go/firestore"
	"seats/domain"
	"seats/domain/turns"
)

// transaction is one Firestore transaction, while it runs.
type transaction struct {
	reader

	tx *firestore.Transaction
}

var _ Tx = transaction{}

func (r *Firestore) Transaction(ctx context.Context, change func(Tx) error) error {
	return r.db.RunTransaction(ctx, func(_ context.Context, tx *firestore.Transaction) error {
		return change(transaction{reader{r, tx.Get}, tx})
	})
}

func (t transaction) ChartAt(id string, revision int64) (*domain.Chart, error) {
	found, err := all(t.tx.Documents(t.db.Collection("charts").
		Where(firestore.DocumentID, "==", t.chart(id)).
		Where("revision", "==", revision)), chartFrom)
	if err != nil {
		return nil, err
	}
	if len(found) == 0 {
		return nil, ErrOutdated
	}
	return &found[0], nil
}

func (t transaction) RunningRoundsOf(owner string) ([]domain.Round, error) {
	running := t.db.Collection("rounds").
		Where("owner", "==", owner).Where("status", "==", turns.Running.String())
	return all(t.tx.Documents(running), roundFrom)
}

func (t transaction) SaveChart(chart *domain.Chart) error {
	chart.Revision++
	return t.tx.Set(t.chart(chart.ID), newChartModel(chart))
}

func (t transaction) CreateRound(round *domain.Round) error {
	return t.tx.Create(t.round(round.Link), newRoundModel(round))
}

func (t transaction) SaveRound(round *domain.Round) error {
	return t.tx.Set(t.round(round.Link), newRoundModel(round))
}

func (t transaction) SaveTeacher(teacher *domain.Teacher) error {
	return t.tx.Set(t.teacher(teacher.Email), newTeacherModel(teacher))
}
