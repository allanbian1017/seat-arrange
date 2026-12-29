package repo

import (
	"reflect"
	"time"

	"cloud.google.com/go/firestore"
	"seats/domain"
)

// chartModel is a chart as the database holds it. Its id is the document name. Its revision is the
// time of the last change, which Firestore keeps for every document by itself.
type chartModel struct {
	Owner      string         `firestore:"owner"`
	Title      string         `firestore:"title"`
	Cols       int            `firestore:"cols"`
	Rows       int            `firestore:"rows"`
	FrontAtTop bool           `firestore:"frontAtTop"`
	Students   []studentModel `firestore:"students"`
	Seats      []*string      `firestore:"seats"`
	Locked     []string       `firestore:"locked"`
	AllLocked  bool           `firestore:"allLocked"`
	RoundID    *string        `firestore:"roundId"`
	UpdatedAt  int64          `firestore:"updatedAt"`
	DeletedAt  *int64         `firestore:"deletedAt"`
}

type studentModel struct {
	ID   string `firestore:"id"`
	No   string `firestore:"no"`
	Name string `firestore:"name"`
}

// These two have the same fields, so Go converts them, and refuses once the fields differ.

func newStudentModel(s domain.Student) studentModel { return studentModel(s) }

func (m studentModel) student() domain.Student { return domain.Student(m) }

func newChartModel(c *domain.Chart) *chartModel {
	return &chartModel{
		Owner:      c.Owner,
		Title:      c.Title,
		Cols:       c.Cols,
		Rows:       c.Rows,
		FrontAtTop: c.FrontAtTop,
		Students:   each(c.Students, newStudentModel),
		Seats:      c.Seats,
		Locked:     c.Locked,
		AllLocked:  c.AllLocked,
		RoundID:    c.RoundID,
		UpdatedAt:  c.UpdatedAt,
		DeletedAt:  c.DeletedAt,
	}
}

// updates are all fields, for an update that names the revision it replaces. The counter makes
// sure that every save changes the document. Otherwise Firestore would keep the time of the last
// change, also if the round has changed.
func (m *chartModel) updates() []firestore.Update {
	updates := []firestore.Update{{Path: "saves", Value: firestore.Increment(1)}}
	for field, value := range reflect.ValueOf(*m).Fields() {
		name := field.Tag.Get("firestore")
		updates = append(updates, firestore.Update{Path: name, Value: value.Interface()})
	}
	return updates
}

// A revision is a time in microseconds, as exact as Firestore keeps it.

func revisionAt(t time.Time) int64 { return t.UnixMicro() }

func timeOf(revision int64) time.Time { return time.UnixMicro(revision) }

func (m *chartModel) chart(id string) (domain.Chart, error) {
	return domain.Chart{
		Content: domain.Content{
			Title:      m.Title,
			Cols:       m.Cols,
			Rows:       m.Rows,
			FrontAtTop: m.FrontAtTop,
			Students:   each(m.Students, studentModel.student),
			Seats:      m.Seats,
			Locked:     m.Locked,
		},
		ID:        id,
		Owner:     m.Owner,
		AllLocked: m.AllLocked,
		RoundID:   m.RoundID,
		UpdatedAt: m.UpdatedAt,
		DeletedAt: m.DeletedAt,
	}, nil
}
