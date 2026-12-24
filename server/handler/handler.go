// Package handler answers requests from browsers, with Gin. It reads what was sent, calls a use
// case, and turns the result into JSON. It decides nothing about charts.
package handler

import (
	"time"

	"seats/domain"
)

// Handler knows the use cases only by the interfaces in package domain.
type Handler struct {
	Access domain.AccessUsecase
	Charts domain.ChartUsecase

	Now      func() time.Time
	ClientID string           // of Google sign-in
	Secure   bool             // the site is reached over https
	WebDir   string           // the built website
	Version  string           // which version is running
	Test     domain.TestClock // only with DEV_SIGN_IN; see settings.go
}
