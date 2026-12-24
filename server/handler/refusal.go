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

	Error   string         `json:"error"`             // a code that the page explains
	Problem domain.Problem `json:"problem,omitempty"` // with the chart that was sent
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
		c.AbortWithStatusJSON(http.StatusServiceUnavailable, errorResp{Error: "unavailable"})
		return
	}
	answer := errorResp{Error: e.Code}
	switch detail := e.Detail.(type) {
	case domain.Problem:
		answer.Problem = detail
	case *domain.ChartState:
		answer.chartStateResp = newChartStateResp(detail)
	}
	c.AbortWithStatusJSON(status(e.Kind), answer)
}
