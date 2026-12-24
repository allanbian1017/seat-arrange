package domain

import "context"

// What the site can do. Package usecase implements these interfaces, and package handler calls
// them.
//
// Every function is told the moment its request arrived, and never looks at the clock.

// Caller is a signed-in teacher, and the moment their request arrived.
type Caller struct {
	Email string
	Now   int64
}

// AccessUsecase decides who gets in: the admin, and the teachers on the admin's allowed list.
type AccessUsecase interface {
	// SignInWithGoogle returns the token that keeps a teacher signed in.
	SignInWithGoogle(ctx context.Context, credential string, now int64) (token string, err error)
	// SignIn is for an address that is already proven.
	SignIn(ctx context.Context, address string, now int64) (token string, err error)
	// SignedIn returns the email address of the teacher a token belongs to, or ErrSignedOut.
	SignedIn(ctx context.Context, token string, now int64) (email string, err error)
	IsAdmin(email string) bool

	Teachers(ctx context.Context) ([]Teacher, error)
	// AddTeacher also brings back a teacher who was removed less than 30 days ago, with their
	// charts.
	AddTeacher(ctx context.Context, address string, now int64) error
	// RemoveTeacher signs the teacher out at once. Their charts wait 30 days.
	RemoveTeacher(ctx context.Context, address string, now int64) error
}

// ChartUsecase is what teachers do with their charts. For someone else's chart, every function
// answers ErrNotFound.
type ChartUsecase interface {
	// List returns the teacher's charts, the latest first, with the deleted ones that can be
	// restored.
	List(ctx context.Context, by Caller) ([]Chart, error)
	Create(ctx context.Context, by Caller, in Content) (*ChartState, error)
	Open(ctx context.Context, by Caller, id string) (*ChartState, error)
	Delete(ctx context.Context, by Caller, id string) error
	Restore(ctx context.Context, by Caller, id string) error

	// Save refuses a chart made from an older revision than the stored one.
	Save(ctx context.Context, by Caller, id string, in *SavedChart) (*ChartState, error)
	// Lock saves the chart, and then keeps its seating as it is until Unlock.
	Lock(ctx context.Context, by Caller, id string, in *SavedChart) (*ChartState, error)
	Unlock(ctx context.Context, by Caller, id string, in *SavedChart) (*ChartState, error)
}

// CleaningUsecase deletes for good whatever has waited its 30 days.
type CleaningUsecase interface {
	Clean(ctx context.Context, now int64) error
}

// TestClock lets tests move the server's time forward instead of waiting. See DEV_SIGN_IN in
// main.go.
type TestClock interface {
	// Skip moves the clock to a later time, and tells what time it is.
	Skip(seconds int64) (now int64)
}
