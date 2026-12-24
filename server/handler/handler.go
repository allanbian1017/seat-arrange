// Package handler answers requests from browsers, with Gin. It reads what was sent, calls a use
// case, and turns the result into JSON. It decides nothing about charts or turns.
package handler

import (
	"strings"
	"time"

	"seats/domain"
)

// UseCases do the work behind the addresses. A Handler knows them only by the interfaces in
// package domain.
type UseCases struct {
	Access       domain.AccessUsecase
	Charts       domain.ChartUsecase
	Rounds       domain.RoundUsecase
	StudentTurns domain.StudentTurnUsecase
	Uptime       domain.UptimeUsecase
}

// Settings are what a Handler has to know about the site.
type Settings struct {
	Now       func() time.Time
	ClientID  string           // of Google sign-in
	WebOrigin string           // the address of the website, the only one that may use this server
	Version   string           // which version is running
	Test      domain.TestClock // only with DEV_SIGN_IN; see settings.go
}

// Handler turns requests into calls of the use cases, and their results into answers.
type Handler struct {
	use UseCases
	set Settings
}

// New returns a Handler. Its Routes answer requests.
func New(use UseCases, set Settings) *Handler { return &Handler{use, set} }

// secure is false only on a developer's computer.
func (h *Handler) secure() bool { return strings.HasPrefix(h.set.WebOrigin, "https://") }
