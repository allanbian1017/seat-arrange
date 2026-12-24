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
	Email     string `firestore:"-"`       // the document name, in lower case
	AddedAt   int64  `firestore:"addedAt"` // set again when a removed teacher is added back
	RemovedAt *int64 `firestore:"removedAt"`
	DeleteAt  *int64 `firestore:"deleteAt"`
}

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
	// RemoveTeacher signs the teacher out at once. Their turns end, and their charts wait 30 days.
	RemoveTeacher(ctx context.Context, address string, now int64) error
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
