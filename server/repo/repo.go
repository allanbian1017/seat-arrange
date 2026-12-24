// Package repo is where everything is stored. Repo says what can be stored and found, and
// Firestore does it. This is the only package that knows the database, and it decides nothing: the
// rules are in package usecase.
package repo

import (
	"context"

	"seats/domain"
)

// Repo is where everything is stored. Firestore implements it.
type Repo interface {
	// Read reads documents one by one, as they are now.
	Read(ctx context.Context) Reader
	// InOneStep stores everything that change does, or nothing if it fails. It may run change more
	// than once, when someone else changes the same documents. All reading has to come before the
	// first write.
	InOneStep(ctx context.Context, change func(tx Tx) error) error

	// ChartsOf leaves out the students and seats.
	ChartsOf(ctx context.Context, owner string) ([]domain.Chart, error)
	CreateChart(ctx context.Context, chart *domain.Chart) error
	Teachers(ctx context.Context) ([]domain.Teacher, error)
	RunningRounds(ctx context.Context) ([]domain.Round, error)

	// The names of what has to be deleted by now.

	TeachersToDelete(ctx context.Context, now int64) ([]string, error)
	ChartsToDelete(ctx context.Context, now int64) ([]string, error)
	RoundsToDelete(ctx context.Context, now int64) ([]string, error)
	CodesToDelete(ctx context.Context, now int64) ([]string, error)

	// Heartbeat is the last moment that SaveHeartbeat stored.
	Heartbeat(ctx context.Context) (at int64, err error)
	SaveHeartbeat(ctx context.Context, at int64) error
}

// Reader answers domain.ErrNotFound for a document that does not exist.
type Reader interface {
	Chart(id string) (*domain.Chart, error)
	Round(link string) (*domain.Round, error)
	Teacher(email string) (*domain.Teacher, error)
}

// Tx is one step that is stored as a whole.
type Tx interface {
	Reader

	RunningRoundsOf(owner string) ([]domain.Round, error)

	SaveChart(chart *domain.Chart) error
	CreateRound(round *domain.Round) error
	SaveRound(round *domain.Round) error
	SaveTeacher(teacher *domain.Teacher) error

	// DeleteTeacher also deletes their charts and rounds.
	DeleteTeacher(email string) error
	// DeleteChart also deletes its rounds, which hold student numbers.
	DeleteChart(id string) error
	DeleteRound(link string) error
}
