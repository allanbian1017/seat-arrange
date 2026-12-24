// Package service talks to services outside the site, one file for each. Each file has the
// interface first, and then what implements it.
package service

import (
	"context"
	"errors"

	"google.golang.org/api/idtoken"
)

// GoogleService checks the proof that Google's sign-in button sends. Google
// implements it.
type GoogleService interface {
	// Email returns the proven email address of whoever signed in.
	Email(ctx context.Context, credential string) (string, error)
}

// Google checks the tokens that Google's sign-in button sends.
// https://developers.google.com/identity/gsi/web/guides/verify-google-id-token
type Google struct{ ClientID string }

var _ GoogleService = Google{}

// Email returns the proven email address of whoever signed in.
func (g Google) Email(ctx context.Context, credential string) (string, error) {
	// This checks the signature, the time, and that the token is for this site.
	payload, err := idtoken.Validate(ctx, credential, g.ClientID)
	if err != nil {
		return "", err
	}
	if payload.Issuer != "accounts.google.com" && payload.Issuer != "https://accounts.google.com" {
		return "", errors.New("the token is not from Google")
	}
	if verified, _ := payload.Claims["email_verified"].(bool); !verified {
		return "", errors.New("the email address is not verified")
	}
	email, _ := payload.Claims["email"].(string)
	return email, nil
}
