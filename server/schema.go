package main

import (
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/lithammer/shortuuid/v4"

	"seats/turns"
)

// The documents in Firestore, which enforces none of this. See docs/student-seat-choice-plan.md, "Database schema".
// Every time is a UNIX timestamp in whole seconds. A nil pointer is stored as null.

const (
	maxSide     = 12
	maxStudents = 500
	maxTitle    = 80
	maxText     = 200 // for a name or a student number

	minute = 60
	hour   = 60 * minute
	day    = 24 * hour

	keepDeleted = 30 * day
)

// Teacher is one entry in the allowed list. The document name is the email address in lower case.
type Teacher struct {
	AddedAt   int64  `firestore:"addedAt"` // set again when a removed teacher is added back
	RemovedAt *int64 `firestore:"removedAt"`
	DeleteAt  *int64 `firestore:"deleteAt"`
}

type Student struct {
	ID   string `firestore:"id" json:"id"`
	No   string `firestore:"no" json:"no"`
	Name string `firestore:"name" json:"name"`
}

// Content is the part of a chart that a teacher edits and saves.
type Content struct {
	Title      string    `firestore:"title" json:"title"`
	Cols       int       `firestore:"cols" json:"cols"`
	Rows       int       `firestore:"rows" json:"rows"`
	FrontAtTop bool      `firestore:"frontAtTop" json:"frontAtTop"`
	Students   []Student `firestore:"students" json:"students"`
	// Student ids, row by row from the front of the room. nil is an empty seat.
	Seats []*string `firestore:"seats" json:"seats"`
	// Students who were seated before turns started or chose their own seat. Each one has a seat.
	Locked []string `firestore:"locked" json:"locked"`
}

type Chart struct {
	Content
	Owner     string  `firestore:"owner"`
	AllLocked bool    `firestore:"allLocked"`
	Revision  int64   `firestore:"revision"`
	RoundID   *string `firestore:"roundId"` // the latest round of student turns
	UpdatedAt int64   `firestore:"updatedAt"`
	DeletedAt *int64  `firestore:"deletedAt"`
	DeleteAt  *int64  `firestore:"deleteAt"`
}

// Round is one round of student turns. The document name is the last part of its class link.
type Round struct {
	turns.Round
	ChartID       string `firestore:"chartId"`
	Owner         string `firestore:"owner"`
	CodesDeleteAt *int64 `firestore:"codesDeleteAt"` // the closing time; nil once the codes are gone
	DeleteAt      int64  `firestore:"deleteAt"`      // until then, an old link says that choosing is closed
}

// closeAt sets the closing time and everything that follows from it.
func (r *Round) closeAt(at int64) {
	r.CloseAt, r.CodesDeleteAt, r.DeleteAt = at, pointer(at), at+keepDeleted
}

// problem says what is wrong with a chart sent by a page, or nothing if it can be stored.
func (c *Content) problem() string {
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

// sameSeating reports whether two charts differ only in their name and view.
func (c *Content) sameSeating(other *Content) bool {
	if c.Cols != other.Cols || c.Rows != other.Rows ||
		len(c.Students) != len(other.Students) || len(c.Seats) != len(other.Seats) || len(c.Locked) != len(other.Locked) {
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

// normalize turns missing lists into empty ones, so pages never have to deal with null.
func (c *Content) normalize() {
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

// emailKey returns the address as the allowed list stores it, or "" if it is not a usable address.
func emailKey(address string) string {
	address = strings.ToLower(strings.TrimSpace(address))
	parsed, err := mail.ParseAddress(address)
	if err != nil || parsed.Address != address || strings.Contains(address, "/") || len(address) > 254 {
		return ""
	}
	return address
}

func newID() string { return shortuuid.New() }

// validID reports whether a chart name from an address could be one of ours, before asking the database.
func validID(id string) bool {
	if len(id) != 22 {
		return false
	}
	return strings.Trim(id, shortuuid.DefaultAlphabet) == ""
}

// Small letters and digits, without those that look alike. Students may have to type a link from a slip.
const linkAlphabet = "23456789abcdefghjkmnpqrstuvwxyz"

const linkLength = 12

// newLink uses the last characters, because the first ones of a shortuuid are not evenly random.
func newLink() string {
	id := shortuuid.NewWithAlphabet(linkAlphabet)
	return id[len(id)-linkLength:]
}

func validLink(link string) bool {
	return len(link) == linkLength && strings.Trim(link, linkAlphabet) == ""
}

func value[T any](p *T) T {
	if p == nil {
		var none T
		return none
	}
	return *p
}

func pointer[T any](v T) *T { return &v }
