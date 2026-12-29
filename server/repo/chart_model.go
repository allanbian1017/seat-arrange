package repo

import "seats/domain"

// chartModel is a chart as the database holds it. Its id is the document name.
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
	Revision   int64          `firestore:"revision"`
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
		Revision:   c.Revision,
		RoundID:    c.RoundID,
		UpdatedAt:  c.UpdatedAt,
		DeletedAt:  c.DeletedAt,
	}
}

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
		Revision:  m.Revision,
		RoundID:   m.RoundID,
		UpdatedAt: m.UpdatedAt,
		DeletedAt: m.DeletedAt,
	}, nil
}
