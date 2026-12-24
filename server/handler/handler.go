// Package handler answers requests from browsers, with Gin. It reads what was sent, calls package usecase,
// and turns the result into JSON. It decides nothing about charts or turns.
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

	"seats/usecase"
)

type Handler struct {
	Access   *usecase.Access
	Charts   *usecase.Charts
	Students *usecase.Students
	Uptime   *usecase.Uptime

	Now      func() time.Time
	ClientID string             // of Google sign-in
	Origin   string             // the site's address, https://…; empty on a developer's computer
	Secure   bool               // the site is reached over https
	WebDir   string             // the built website
	Version  string             // which version is running
	Test     *usecase.TestClock // only with DEV_SIGN_IN; see main.go
}

const (
	nowKey   = "now"
	emailKey = "email"
)

// begin notes the moment a request arrived, and limits how long an answer may take. Rules use that moment
// and never look at the clock again.
func (h *Handler) begin(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()
	c.Request = c.Request.WithContext(ctx)
	c.Set(nowKey, h.Now().Unix())
	c.Header("Cache-Control", "no-store")
	c.Next()
}

func now(c *gin.Context) int64 { return c.GetInt64(nowKey) }

func caller(c *gin.Context) usecase.Caller {
	return usecase.Caller{Email: c.GetString(emailKey), Now: now(c)}
}

var errBadRequest = &usecase.Error{Kind: usecase.Invalid, Code: "bad_request"}

// read decodes the request, or answers that it cannot. Gin's own binding would let two things pass that are
// refused here: fields nobody expects, so a page cannot slip in a time or a student, and anything after the end.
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

var statuses = map[usecase.Kind]int{
	usecase.Invalid:   http.StatusBadRequest,
	usecase.SignedOut: http.StatusUnauthorized,
	usecase.Forbidden: http.StatusForbidden,
	usecase.NotFound:  http.StatusNotFound,
	usecase.Conflict:  http.StatusConflict,
	usecase.TooMany:   http.StatusTooManyRequests,
}

// refuse answers with a code that the page explains, and stops. Whatever is not a usecase.Error broke, and
// becomes "unavailable".
func refuse(c *gin.Context, err error) {
	var e *usecase.Error
	if !errors.As(err, &e) {
		if errors.Is(c.Request.Context().Err(), context.Canceled) {
			c.Abort() // the page went away
			return
		}
		// Never the address asked for: it can hold a class link. FullPath has ":link" in its place.
		log.Printf("%s %s: %v", c.Request.Method, c.FullPath(), err)
		c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "unavailable"})
		return
	}
	answer := gin.H{}
	switch detail := e.Detail.(type) {
	case usecase.Problem:
		answer["problem"] = detail
	case []usecase.Obstacle:
		answer["problems"] = detail
	case usecase.Seconds:
		answer["seconds"] = detail
	case *usecase.ChartState:
		answer = stateView(detail)
	case *usecase.Turn:
		answer["status"] = viewTurn(detail)
	}
	answer["error"] = e.Code
	c.AbortWithStatusJSON(statuses[e.Kind], answer)
}
