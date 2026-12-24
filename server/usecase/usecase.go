// Package usecase holds what the site does: who may sign in, what happens to a chart, and how student turns
// run. It knows neither the web nor Firestore. What it needs from outside is described by the interfaces in
// this file, and main.go hands it the real ones.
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
	RunningRounds(ctx context.Context) ([]model.Round, error)

	// The names of what has to be deleted by now.
	TeachersToDelete(ctx context.Context, now int64) ([]string, error)
	ChartsToDelete(ctx context.Context, now int64) ([]string, error)
	RoundsToDelete(ctx context.Context, now int64) ([]string, error)
	CodesToDelete(ctx context.Context, now int64) ([]string, error)

	Heartbeat(ctx context.Context) (at int64, err error)
	SaveHeartbeat(ctx context.Context, at int64) error
}

// Reader answers ErrNotFound for a document that does not exist.
type Reader interface {
	Chart(id string) (*model.Chart, error)
	Round(link string) (*model.Round, error)
	Teacher(email string) (*model.Teacher, error)
}

// Tx is one step that is stored as a whole.
type Tx interface {
	Reader
	RunningRoundsOf(owner string) ([]model.Round, error)

	SaveChart(chart *model.Chart) error
	CreateRound(round *model.Round) error
	SaveRound(round *model.Round) error
	SaveTeacher(teacher *model.Teacher) error

	DeleteTeacher(email string) error // with their charts and rounds
	DeleteChart(id string) error      // with its rounds, which hold student numbers
	DeleteRound(link string) error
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
	TooMany
)

// Error is a refusal that the page knows how to explain. Any other error means that something broke.
type Error struct {
	Kind   Kind
	Code   string
	Detail any // sent along with the code: a Problem, []Obstacle, Seconds, *ChartState or *Turn
}

func (e *Error) Error() string { return e.Code }

type (
	Problem string // what is wrong with a chart; see model.Content
	Seconds int64  // how long to wait
)

var (
	ErrSignedOut  = &Error{Kind: SignedOut, Code: "signed_out"}
	ErrNotAllowed = &Error{Kind: Forbidden, Code: "not_allowed"}
	ErrNotAdmin   = &Error{Kind: Forbidden, Code: "not_admin"}
	ErrNotFound   = &Error{Kind: NotFound, Code: "not_found"}
	errWrongCode  = &Error{Kind: Forbidden, Code: "wrong_code"}
)
