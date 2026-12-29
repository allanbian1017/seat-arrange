package repo

import (
	"context"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"seats/domain"
	"seats/domain/turns"
)

// transaction is one Firestore transaction, while it runs.
type transaction struct {
	reader

	tx     *firestore.Transaction
	writes int
	charts map[int]*domain.Chart // the ones saved, by the place of their write
}

var _ Tx = (*transaction)(nil)

func (r *Firestore) Transaction(ctx context.Context, change func(Tx) error) error {
	var last *transaction
	var stored firestore.CommitResponse
	err := r.db.RunTransaction(ctx, func(_ context.Context, tx *firestore.Transaction) error {
		last = &transaction{reader: reader{r, tx.Get}, tx: tx, charts: map[int]*domain.Chart{}}
		return change(last)
	}, firestore.WithCommitResponseTo(&stored))
	if status.Code(err) == codes.FailedPrecondition { // see SaveChart
		return ErrOutdated
	}
	if err != nil {
		return err
	}
	results, err := stored.WriteResults()
	if err != nil {
		return err
	}
	for i, chart := range last.charts {
		chart.Revision = revisionAt(results[i].UpdateTime)
	}
	return nil
}

func (t *transaction) RunningRoundsOf(owner string) ([]domain.Round, error) {
	running := t.db.Collection("rounds").
		Where("owner", "==", owner).Where("status", "==", turns.Running.String())
	return all(t.tx.Documents(running), roundFrom)
}

// SaveChart leaves it to Firestore to compare the revision: it refuses the whole transaction if
// the document was changed at another time than this (ADR 0036).
func (t *transaction) SaveChart(chart *domain.Chart) error {
	t.charts[t.writes] = chart
	t.writes++
	unchanged := firestore.LastUpdateTime(timeOf(chart.Revision))
	return t.tx.Update(t.chart(chart.ID), newChartModel(chart).updates(), unchanged)
}

func (t *transaction) CreateRound(round *domain.Round) error {
	t.writes++
	return t.tx.Create(t.round(round.Link), newRoundModel(round))
}

func (t *transaction) SaveRound(round *domain.Round) error {
	t.writes++
	return t.tx.Set(t.round(round.Link), newRoundModel(round))
}

func (t *transaction) SaveTeacher(teacher *domain.Teacher) error {
	t.writes++
	return t.tx.Set(t.teacher(teacher.Email), newTeacherModel(teacher))
}
