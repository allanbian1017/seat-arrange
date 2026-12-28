package domain

import (
	"context"
	"net/mail"
	"strings"
)

// SignedInFor is how long a teacher stays signed in, in seconds.
const SignedInFor = 12 * Hour

// Teacher is one entry in the allowed list.
type Teacher struct {
	Email     string `firestore:"-"`         // the document name, in lower case
	CreatedAt int64  `firestore:"createdAt"` // set again when a removed teacher is added back
	RemovedAt *int64 `firestore:"removedAt"`
	DeleteAt  *int64 `firestore:"deleteAt"`
}

// Caller is a signed-in teacher. It is a type of its own so that nobody passes the address where
// the id of a chart belongs.
type Caller struct{ Email string }

// AccessUsecase decides who gets in: the admin, and the teachers on the admin's allowed list.
type AccessUsecase interface {
	// SignInWithGoogle returns the token that keeps a teacher signed in.
	SignInWithGoogle(ctx context.Context, credential string) (token string, err error)
	// SignIn is for an address that is already proven.
	SignIn(ctx context.Context, address string) (token string, err error)
	// Verify checks a token of ours, and that its teacher is still allowed. It returns their email
	// address, or ErrSignedOut.
	Verify(ctx context.Context, token string) (email string, err error)
	IsAdmin(email string) bool

	Teachers(ctx context.Context) ([]Teacher, error)
	// AddTeacher also brings back a teacher who was removed less than 30 days ago, with their
	// charts.
	AddTeacher(ctx context.Context, address string) error
	// RemoveTeacher signs the teacher out at once. Their charts wait 30 days.
	RemoveTeacher(ctx context.Context, address string) error
}

// EmailKey returns the address as the allowed list stores it, or "" if it is not a usable address.
func EmailKey(address string) string {
	address = strings.ToLower(strings.TrimSpace(address))
	parsed, err := mail.ParseAddress(address)
	if err != nil || parsed.Address != address {
		return ""
	}
	if strings.Contains(address, "/") || len(address) > 254 { // no document can have such a name
		return ""
	}
	return address
}
