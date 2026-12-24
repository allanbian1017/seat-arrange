// Package usecase holds what the site does: who may sign in, and what happens to a chart. It knows neither the
// web nor Firestore. What it needs from outside is described by the interfaces in this file, and main.go hands
// it the real ones.
//
// Every function is told the moment its request arrived, and never looks at the clock.
package usecase

import (
	"context"

	"seats/model"
)

// Repo is where everything is stored. Package repo has the one for Firestore.
type Repo interface {
	// Read reads documents one by one, as they are now.
	Read(ctx context.Context) Reader
	// InOneStep stores everything that change does, or nothing if it fails. It may run change more than once,
	// when someone else changes the same documents. All reading has to come before the first write.
	InOneStep(ctx context.Context, change func(tx Tx) error) error

	ChartsOf(ctx context.Context, owner string) ([]model.Chart, error) // without students and seats
	CreateChart(ctx context.Context, chart *model.Chart) error
	Teachers(ctx context.Context) ([]model.Teacher, error)

	// The names of what has to be deleted by now.
	TeachersToDelete(ctx context.Context, now int64) ([]string, error)
	ChartsToDelete(ctx context.Context, now int64) ([]string, error)
}

// Reader answers ErrNotFound for a document that does not exist.
type Reader interface {
	Chart(id string) (*model.Chart, error)
	Teacher(email string) (*model.Teacher, error)
}

// Tx is one step that is stored as a whole.
type Tx interface {
	Reader
	SaveChart(chart *model.Chart) error
	SaveTeacher(teacher *model.Teacher) error

	DeleteTeacher(email string) error // with their charts
	DeleteChart(id string) error
}

// Google checks the proof that Google's sign-in button sends. Package service has the real one.
type Google interface {
	Email(ctx context.Context, credential string) (string, error)
}

// Caller is a signed-in teacher, and the moment their request arrived.
type Caller struct {
	Email string
	Now   int64
}

// Kind says what sort of refusal an Error is. Package handler turns it into an HTTP status.
type Kind int

const (
	Invalid Kind = iota
	SignedOut
	Forbidden
	NotFound
	Conflict
)

// Error is a refusal that the page knows how to explain. Any other error means that something broke.
type Error struct {
	Kind   Kind
	Code   string
	Detail any // sent along with the code: a Problem or a *ChartState
}

func (e *Error) Error() string { return e.Code }

// Problem is what is wrong with a chart; see model.Content.
type Problem string

var (
	ErrSignedOut  = &Error{Kind: SignedOut, Code: "signed_out"}
	ErrNotAllowed = &Error{Kind: Forbidden, Code: "not_allowed"}
	ErrNotAdmin   = &Error{Kind: Forbidden, Code: "not_admin"}
	ErrNotFound   = &Error{Kind: NotFound, Code: "not_found"}
)
