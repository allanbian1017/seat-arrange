package handler

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"seats/domain"
)

// errorResp is the answer to everything that is refused.
type errorResp struct {
	*chartStateResp // the stored chart, when it is not the one the page knows

	Error    string            `json:"error"`              // a code that the page explains
	Problem  domain.Problem    `json:"problem,omitempty"`  // with the chart that was sent
	Problems []domain.Obstacle `json:"problems,omitempty"` // that keep the turns from starting
	Seconds  domain.Seconds    `json:"seconds,omitempty"`  // to wait
	Status   *turnResp         `json:"status,omitempty"`   // of the student who asked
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
	case domain.TooMany:
		return http.StatusTooManyRequests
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
		// Never the address asked for: it can hold a class link. FullPath has ":link" in its
		// place.
		log.Printf("%s %s: %v", c.Request.Method, c.FullPath(), err)
		c.AbortWithStatusJSON(http.StatusServiceUnavailable, errorResp{Error: "unavailable"})
		return
	}
	answer := errorResp{Error: e.Code}
	switch detail := e.Detail.(type) {
	case domain.Problem:
		answer.Problem = detail
	case []domain.Obstacle:
		answer.Problems = detail
	case domain.Seconds:
		answer.Seconds = detail
	case *domain.Turn:
		status := newTurnResp(detail)
		answer.Status = &status
	case *domain.ChartState:
		answer.chartStateResp = newChartStateResp(detail)
	}
	c.AbortWithStatusJSON(status(e.Kind), answer)
}
