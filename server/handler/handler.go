// Package handler answers requests from browsers, with Gin. It reads what was sent, calls a use
// case, and turns the result into JSON. It decides nothing about charts.
package handler

import (
	"strings"
	"time"

	"seats/domain"
)

// Handler knows the use cases only by the interfaces in package domain.
type Handler struct {
	Access domain.AccessUsecase
	Charts domain.ChartUsecase

	Now       func() time.Time
	ClientID  string           // of Google sign-in
	WebOrigin string           // the address of the website, the only one that may use this server
	Version   string           // which version is running
	Test      domain.TestClock // only with DEV_SIGN_IN; see settings.go
}

// secure is false only on a developer's computer.
func (h *Handler) secure() bool { return strings.HasPrefix(h.WebOrigin, "https://") }
