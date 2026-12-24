package repo

import (
	"context"

	"cloud.google.com/go/firestore"
	"seats/domain"
	"seats/domain/turns"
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

func (s step) RunningRoundsOf(owner string) ([]domain.Round, error) {
	running := s.db.Collection("rounds").
		Where("owner", "==", owner).Where("status", "==", turns.Running)
	return all(s.tx.Documents(running), roundFrom)
}

func (s step) SaveChart(chart *domain.Chart) error { return s.tx.Set(s.chart(chart.ID), chart) }

func (s step) CreateRound(round *domain.Round) error {
	return s.tx.Create(s.round(round.Link), round)
}

func (s step) SaveRound(round *domain.Round) error { return s.tx.Set(s.round(round.Link), round) }
func (s step) SaveTeacher(t *domain.Teacher) error { return s.tx.Set(s.teacher(t.Email), t) }

func (s step) DeleteRound(link string) error { return s.tx.Delete(s.round(link)) }

func (s step) DeleteChart(id string) error {
	return s.deleteWith(s.chart(id), s.db.Collection("rounds").Where("chartId", "==", id))
}

func (s step) DeleteTeacher(email string) error {
	return s.deleteWith(s.teacher(email),
		s.db.Collection("charts").Where("owner", "==", email),
		s.db.Collection("rounds").Where("owner", "==", email))
}

// deleteWith deletes a document and everything the queries find.
func (s step) deleteWith(ref *firestore.DocumentRef, queries ...firestore.Query) error {
	refs := []*firestore.DocumentRef{ref}
	for _, query := range queries { // all reads before the first write
		found, err := s.tx.Documents(query).GetAll()
		if err != nil {
			return err
		}
		for _, doc := range found {
			refs = append(refs, doc.Ref)
		}
	}
	for _, ref := range refs {
		if err := s.tx.Delete(ref); err != nil {
			return err
		}
	}
	return nil
}
