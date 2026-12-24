package domain

import "context"

// Repo is where everything is stored. Package repo implements it with Firestore.
type Repo interface {
	// Read reads documents one by one, as they are now.
	Read(ctx context.Context) Reader
	// InOneStep stores everything that change does, or nothing if it fails. It may run change more
	// than once, when someone else changes the same documents. All reading has to come before the
	// first write.
	InOneStep(ctx context.Context, change func(tx Tx) error) error

	// ChartsOf leaves out the students and seats.
	ChartsOf(ctx context.Context, owner string) ([]Chart, error)
	CreateChart(ctx context.Context, chart *Chart) error
	Teachers(ctx context.Context) ([]Teacher, error)

	// The names of what has to be deleted by now.

	TeachersToDelete(ctx context.Context, now int64) ([]string, error)
	ChartsToDelete(ctx context.Context, now int64) ([]string, error)
}

// Reader answers ErrNotFound for a document that does not exist.
type Reader interface {
	Chart(id string) (*Chart, error)
	Teacher(email string) (*Teacher, error)
}

// Tx is one step that is stored as a whole.
type Tx interface {
	Reader

	SaveChart(chart *Chart) error
	SaveTeacher(teacher *Teacher) error

	// DeleteTeacher also deletes their charts.
	DeleteTeacher(email string) error
	DeleteChart(id string) error
}
