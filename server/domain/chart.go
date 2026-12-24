package domain

import (
	"context"
	"slices"
	"unicode/utf8"
)

const (
	maxSide     = 12
	maxStudents = 500
	maxTitle    = 80
	maxText     = 200 // for a name or a student number
)

// Student is one line of a class list.
type Student struct {
	// ID is ours. The page makes it up, nobody sees it, and it never changes. Seats and locks name
	// a student by it.
	ID string `firestore:"id" json:"id"`
	// No is the school's student number, as the teacher typed it. It may be empty, change
	// later, or be the same for two students.
	No   string `firestore:"no"   json:"no"`
	Name string `firestore:"name" json:"name"`
}

// Content is the part of a chart that a teacher edits and saves.
type Content struct {
	Title      string    `firestore:"title"      json:"title"`
	Cols       int       `firestore:"cols"       json:"cols"`
	Rows       int       `firestore:"rows"       json:"rows"`
	FrontAtTop bool      `firestore:"frontAtTop" json:"frontAtTop"`
	Students   []Student `firestore:"students"   json:"students"`
	// Student ids, row by row from the front of the room. nil is an empty seat.
	Seats []*string `firestore:"seats" json:"seats"`
	// Students who were seated before turns started or chose their own seat. Each one has a seat.
	Locked []string `firestore:"locked" json:"locked"`
}

// Chart is one class in its room, with everything the server adds to it.
type Chart struct {
	Content

	ID        string  `firestore:"-"` // the document name
	Owner     string  `firestore:"owner"`
	AllLocked bool    `firestore:"allLocked"`
	Revision  int64   `firestore:"revision"`
	RoundID   *string `firestore:"roundId"` // the latest round of student turns
	UpdatedAt int64   `firestore:"updatedAt"`
	DeletedAt *int64  `firestore:"deletedAt"` // nil, or when the teacher deleted it
}

// SavedChart is a whole chart sent by a page, with the revision it was made from.
type SavedChart struct {
	Content

	Revision int64 `json:"revision"`
}

// ChartState is a chart with its latest round.
type ChartState struct {
	Chart *Chart
	Round *Round // settled up to Now; nil if there never was one
	Now   int64
}

// Running reports whether student turns are going on.
func (s *ChartState) Running() bool { return s.Round != nil && s.Round.IsRunning() }

// ChartUsecase is what teachers do with their charts. For someone else's chart, every function
// answers ErrNotFound.
type ChartUsecase interface {
	// List returns the teacher's charts, the latest first, with the deleted ones.
	List(ctx context.Context, by Caller) ([]Chart, error)
	Create(ctx context.Context, by Caller, in Content) (*ChartState, error)
	Open(ctx context.Context, by Caller, id string) (*ChartState, error)
	// Delete only marks the chart as deleted. It can be restored at any time.
	Delete(ctx context.Context, by Caller, id string) error
	Restore(ctx context.Context, by Caller, id string) error

	// Save refuses a chart made from an older revision than the stored one.
	Save(ctx context.Context, by Caller, id string, in *SavedChart) (*ChartState, error)
	// Lock saves the chart, and then keeps its seating as it is until Unlock. If turns are
	// running, it ends them instead of saving.
	Lock(ctx context.Context, by Caller, id string, in *SavedChart) (*ChartState, error)
	Unlock(ctx context.Context, by Caller, id string, in *SavedChart) (*ChartState, error)
}

// Problem says what is wrong with a chart sent by a page, or nothing if it can be stored.
func (c *Content) Problem() string {
	if utf8.RuneCountInString(c.Title) > maxTitle {
		return "title"
	}
	if c.Cols < 1 || c.Cols > maxSide || c.Rows < 1 || c.Rows > maxSide {
		return "size"
	}
	if len(c.Students) > maxStudents {
		return "too_many_students"
	}
	unseated := make(map[string]bool, len(c.Students))
	for _, s := range c.Students {
		if s.ID == "" || len(s.ID) > 64 || unseated[s.ID] {
			return "student_id"
		}
		if utf8.RuneCountInString(s.No) > maxText || utf8.RuneCountInString(s.Name) > maxText {
			return "student_text"
		}
		unseated[s.ID] = true
	}
	if len(c.Seats) != c.Cols*c.Rows {
		return "seats"
	}
	seated := make(map[string]bool, len(c.Seats))
	for _, id := range c.Seats {
		if id == nil {
			continue
		}
		if !unseated[*id] { // not in the list, or already in another seat
			return "seats"
		}
		delete(unseated, *id)
		seated[*id] = true
	}
	for _, id := range c.Locked {
		if !seated[id] {
			return "locked"
		}
		delete(seated, id) // so nobody is listed twice
	}
	return ""
}

// SameSeating reports whether two charts differ only in their name and view.
func (c *Content) SameSeating(other *Content) bool {
	if c.Cols != other.Cols || c.Rows != other.Rows || len(c.Students) != len(other.Students) ||
		len(c.Seats) != len(other.Seats) || len(c.Locked) != len(other.Locked) {
		return false
	}
	for i := range c.Students {
		if c.Students[i] != other.Students[i] {
			return false
		}
	}
	for i := range c.Seats {
		if value(c.Seats[i]) != value(other.Seats[i]) {
			return false
		}
	}
	locked := make(map[string]bool, len(c.Locked))
	for _, id := range c.Locked {
		locked[id] = true
	}
	for _, id := range other.Locked {
		if !locked[id] {
			return false
		}
	}
	return true
}

// Normalize turns missing lists into empty ones, so pages never have to deal with null.
func (c *Content) Normalize() {
	if c.Students == nil {
		c.Students = []Student{}
	}
	if c.Seats == nil {
		c.Seats = []*string{}
	}
	if c.Locked == nil {
		c.Locked = []string{}
	}
}

// Unseat frees a student's seat, and with it the lock.
func (c *Content) Unseat(id string) {
	for i, other := range c.Seats {
		if other != nil && *other == id {
			c.Seats[i] = nil
		}
	}
	c.Locked = slices.DeleteFunc(c.Locked, func(other string) bool { return other == id })
}

func value(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
