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

func (s *Server) eraseChart(tx *firestore.Transaction, doc *firestore.DocumentSnapshot) error {
	return tx.Delete(doc.Ref)
}

// eraseTeacher deletes a removed teacher with everything they owned.
func (s *Server) eraseTeacher(tx *firestore.Transaction, doc *firestore.DocumentSnapshot) error {
	owned, err := tx.Documents(s.db.Collection("charts").Where("owner", "==", doc.Ref.ID)).GetAll()
	if err != nil {
		return err
	}
	for _, d := range owned {
		if err := tx.Delete(d.Ref); err != nil {
			return err
		}
	}
	return tx.Delete(doc.Ref)
}
