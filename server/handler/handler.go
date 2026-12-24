// Package handler answers requests from browsers, with Gin. It reads what was sent, calls a use
// case, and turns the result into JSON. It decides nothing about charts.
package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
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
	Test     domain.TestClock // only with DEV_SIGN_IN; see main.go
}

const (
	nowKey   = "now"
	emailKey = "email"
)

// begin notes the moment a request arrived, and limits how long an answer may take. Rules use that
// moment and never look at the clock again.
func (h *Handler) begin(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()
	c.Request = c.Request.WithContext(ctx)
	c.Set(nowKey, h.Now().Unix())
	c.Header("Cache-Control", "no-store")
	c.Next()
}

func now(c *gin.Context) int64 { return c.GetInt64(nowKey) }

func caller(c *gin.Context) domain.Caller {
	return domain.Caller{Email: c.GetString(emailKey), Now: now(c)}
}

var errBadRequest = &domain.Error{Kind: domain.Invalid, Code: "bad_request"}

// read decodes the request, or answers that it cannot. Gin's own binding would let two things pass
// that are refused here: fields nobody expects, and anything after the end.
func read(c *gin.Context, into any) bool {
	d := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20))
	d.DisallowUnknownFields()
	if err := d.Decode(into); err != nil {
		refuse(c, errBadRequest)
		return false
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		refuse(c, errBadRequest)
		return false
	}
	return true
}

func status(kind domain.Kind) int {
	switch kind {
	case domain.Invalid:
		return http.StatusBadRequest
	case domain.SignedOut:
		return http.StatusUnauthorized
	case domain.Forbidden:
		return http.StatusForbidden
	case domain.NotFound:
		return http.StatusNotFound
	case domain.Conflict:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

// refuse answers with a code that the page explains, and stops. Whatever is not a domain.Error
// broke, and becomes "unavailable".
func refuse(c *gin.Context, err error) {
	var e *domain.Error
	if !errors.As(err, &e) {
		if errors.Is(c.Request.Context().Err(), context.Canceled) {
			c.Abort() // the page went away
			return
		}
		// Never the address asked for: later it can hold a class link. FullPath has ":link" in its
		// place.
		log.Printf("%s %s: %v", c.Request.Method, c.FullPath(), err)
		c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "unavailable"})
		return
	}
	answer := gin.H{}
	switch detail := e.Detail.(type) {
	case domain.Problem:
		answer["problem"] = detail
	case *domain.ChartState:
		answer = stateView(detail)
	}
	answer["error"] = e.Code
	c.AbortWithStatusJSON(status(e.Kind), answer)
}
