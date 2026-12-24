package main

import (
	"context"
	"errors"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// clean deletes for good whatever has waited its 30 days. It runs once an hour.
func (s *Server) clean(ctx context.Context, now int64) error {
	return errors.Join(
		s.cleanEach(ctx, "teachers", "deleteAt", now, s.eraseTeacher),
		s.cleanEach(ctx, "charts", "deleteAt", now, s.eraseChart),
		s.cleanEach(ctx, "rounds", "deleteAt", now, func(tx *firestore.Transaction, doc *firestore.DocumentSnapshot) error {
			return tx.Delete(doc.Ref)
		}),
		s.cleanEach(ctx, "rounds", "codesDeleteAt", now, s.eraseCodes),
	)
}

// cleanEach runs erase on every document whose time has come. Each is read again inside its own transaction,
// because it could have been restored in the meantime.
func (s *Server) cleanEach(ctx context.Context, collection, field string, now int64,
	erase func(tx *firestore.Transaction, doc *firestore.DocumentSnapshot) error,
) error {
	due, err := s.db.Collection(collection).Where(field, "<=", now).Select().Documents(ctx).GetAll()
	if err != nil {
		return err
	}
	for _, found := range due {
		err := s.db.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
			doc, err := tx.Get(found.Ref)
			if status.Code(err) == codes.NotFound {
				return nil
			}
			if err != nil {
				return err
			}
			if at, ok := doc.Data()[field].(int64); !ok || at > now {
				return nil
			}
			return erase(tx, doc)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// eraseChart deletes a chart with its rounds, which hold student numbers.
func (s *Server) eraseChart(tx *firestore.Transaction, doc *firestore.DocumentSnapshot) error {
	return s.eraseWith(tx, doc, s.db.Collection("rounds").Where("chartId", "==", doc.Ref.ID))
}

// eraseCodes also settles the round, so it can no longer be running.
func (s *Server) eraseCodes(tx *firestore.Transaction, doc *firestore.DocumentSnapshot) error {
	var round Round
	if err := doc.DataTo(&round); err != nil {
		return err
	}
	round.Settle(round.CloseAt)
	for i := range round.Students {
		round.Students[i].Code = ""
	}
	round.CodesDeleteAt = nil
	return tx.Set(doc.Ref, round)
}

// eraseTeacher deletes a removed teacher with everything they owned.
func (s *Server) eraseTeacher(tx *firestore.Transaction, doc *firestore.DocumentSnapshot) error {
	return s.eraseWith(tx, doc, s.db.Collection("charts").Where("owner", "==", doc.Ref.ID),
		s.db.Collection("rounds").Where("owner", "==", doc.Ref.ID))
}

// eraseWith deletes a document and everything the queries find.
func (s *Server) eraseWith(tx *firestore.Transaction, doc *firestore.DocumentSnapshot, queries ...firestore.Query) error {
	refs := []*firestore.DocumentRef{doc.Ref}
	for _, query := range queries { // all reads before the first write
		found, err := tx.Documents(query).GetAll()
		if err != nil {
			return err
		}
		for _, d := range found {
			refs = append(refs, d.Ref)
		}
	}
	for _, ref := range refs {
		if err := tx.Delete(ref); err != nil {
			return err
		}
	}
	return nil
}
