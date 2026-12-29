// Package repo is where everything is stored. Repo says what can be stored and found, and
// Firestore does it. This is the only package that knows the database, and it decides nothing: the
// rules are in package usecase.
package repo

import (
	"context"
	"errors"

	"seats/domain"
)

// ErrOutdated means that the chart does not have this revision any more.
var ErrOutdated = errors.New("the chart has another revision")

// Repo is where everything is stored. Firestore implements it.
type Repo interface {
	// Read reads documents one by one, as they are now.
	Read(ctx context.Context) Reader
	// Transaction stores everything that change does, or nothing if it fails. It may run change
	// more than once, when someone else changes the same documents. All reading has to come before
	// the first write.
	Transaction(ctx context.Context, change func(tx Tx) error) error

	// ChartsOf returns the one changed last first, and leaves out the students and seats.
	ChartsOf(ctx context.Context, owner string) ([]domain.Chart, error)
	// CreateChart gives the chart its first revision.
	CreateChart(ctx context.Context, chart *domain.Chart) error
	Teachers(ctx context.Context) ([]domain.Teacher, error)
}

// Reader answers domain.ErrNotFound for a document that does not exist.
type Reader interface {
	Chart(id string) (*domain.Chart, error)
	Round(link string) (*domain.Round, error)
	Teacher(email string) (*domain.Teacher, error)
}

// Tx is one transaction, while it runs. It cannot erase anything: what is deleted is saved
// again, with the time it was deleted.
type Tx interface {
	Reader

	// ChartAt finds a chart only if it still has this revision, and otherwise answers ErrOutdated.
	// The database compares them. Until the transaction ends, nobody else can change the chart.
	ChartAt(id string, revision int64) (*domain.Chart, error)
	RunningRoundsOf(owner string) ([]domain.Round, error)

	// SaveChart gives the chart its next revision.
	SaveChart(chart *domain.Chart) error
	CreateRound(round *domain.Round) error
	SaveRound(round *domain.Round) error
	SaveTeacher(teacher *domain.Teacher) error
}
