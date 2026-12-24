package domain

import "context"

// GoogleService checks the proof that Google's sign-in button sends. Package service implements
// it.
type GoogleService interface {
	// Email returns the proven email address of whoever signed in.
	Email(ctx context.Context, credential string) (string, error)
}
