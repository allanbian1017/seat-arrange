// Package service talks to services outside the site, one file for each. Today that is only Google's sign-in.
package service

import (
	"context"
	"errors"

	"google.golang.org/api/idtoken"
)

// Google checks the tokens that Google's sign-in button sends.
// https://developers.google.com/identity/gsi/web/guides/verify-google-id-token
type Google struct{ ClientID string }

// Email returns the proven email address of whoever signed in.
func (g Google) Email(ctx context.Context, credential string) (string, error) {
	payload, err := idtoken.Validate(ctx, credential, g.ClientID) // the signature, the time, and that it is for this site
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
