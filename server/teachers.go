package main

import (
	"context"
	"net/http"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"seats/turns"
)

func (s *Server) teacherRef(email string) *firestore.DocumentRef {
	return s.db.Collection("teachers").Doc(email)
}

type teacherView struct {
	Email     string `json:"email"`
	AddedAt   int64  `json:"addedAt"`
	RemovedAt *int64 `json:"removedAt"`
	DeleteAt  *int64 `json:"deleteAt"`
}

func (s *Server) listTeachers(c *call) error {
	docs, err := s.db.Collection("teachers").Documents(c.ctx()).GetAll()
	if err != nil {
		return err
	}
	list := make([]teacherView, 0, len(docs))
	for _, doc := range docs {
		var t Teacher
		if err := doc.DataTo(&t); err != nil {
			return err
		}
		list = append(list, teacherView{doc.Ref.ID, t.AddedAt, t.RemovedAt, t.DeleteAt})
	}
	return c.send(map[string]any{"teachers": list})
}

func (s *Server) readEmail(c *call) (string, error) {
	var in struct{ Email string }
	if err := c.read(&in); err != nil {
		return "", err
	}
	email := emailKey(in.Email)
	if email == "" {
		return "", fail(http.StatusBadRequest, "bad_email")
	}
	if email == s.admin {
		return "", fail(http.StatusConflict, "is_admin")
	}
	return email, nil
}

// getTeacher returns nil if the address was never on the list.
func (s *Server) getTeacher(tx *firestore.Transaction, email string) (*Teacher, error) {
	doc, err := tx.Get(s.teacherRef(email))
	if status.Code(err) == codes.NotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var t Teacher
	return &t, doc.DataTo(&t)
}

// addTeacher also brings back a teacher who was removed less than 30 days ago, with their charts.
func (s *Server) addTeacher(c *call) error {
	email, err := s.readEmail(c)
	if err != nil {
		return err
	}
	err = s.db.RunTransaction(c.ctx(), func(ctx context.Context, tx *firestore.Transaction) error {
		t, err := s.getTeacher(tx, email)
		if err != nil {
			return err
		}
		if t != nil && t.RemovedAt == nil {
			return nil // already there; a new addedAt would sign them out
		}
		return tx.Set(s.teacherRef(email), Teacher{AddedAt: c.now})
	})
	if err != nil {
		return err
	}
	return s.listTeachers(c)
}

func (s *Server) removeTeacher(c *call) error {
	email, err := s.readEmail(c)
	if err != nil {
		return err
	}
	err = s.db.RunTransaction(c.ctx(), func(ctx context.Context, tx *firestore.Transaction) error {
		t, err := s.getTeacher(tx, email)
		if err != nil {
			return err
		}
		if t == nil {
			return errNotFound
		}
		if t.RemovedAt != nil {
			return nil
		}
		// R52: the turns they are running end. Confirmed seats stay.
		running, err := tx.Documents(s.db.Collection("rounds").
			Where("owner", "==", email).Where("status", "==", turns.Running)).GetAll()
		if err != nil {
			return err
		}
		for _, doc := range running {
			var round Round
			if err := doc.DataTo(&round); err != nil {
				return err
			}
			round.Settle(c.now)
			round.End(turns.TeacherRemoved)
			if err := tx.Set(doc.Ref, round); err != nil {
				return err
			}
		}
		t.RemovedAt = pointer(c.now)
		t.DeleteAt = pointer(c.now + keepDeleted)
		return tx.Set(s.teacherRef(email), t)
	})
	if err != nil {
		return err
	}
	return s.listTeachers(c)
}
