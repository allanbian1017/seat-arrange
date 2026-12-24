package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"seats/usecase"
)

// The teacher's side of student turns.

func (h *Handler) checkTurns(c *gin.Context) {
	var in usecase.Plan
	if !read(c, &in) {
		return
	}
	round, obstacles, err := h.Charts.CheckTurns(c.Request.Context(), caller(c), c.Param("id"), &in)
	if err != nil {
		refuse(c, err)
		return
	}
	type period struct {
		StudentID string `json:"studentId"`
		Start     int64  `json:"start"`
		End       int64  `json:"end"`
	}
	periods := make([]period, 0, len(round.Queue))
	for _, w := range round.Queue {
		periods = append(periods, period{w.StudentID, w.Start, w.Start + round.LimitSeconds})
	}
	c.JSON(http.StatusOK, gin.H{
		"periods": periods, "problems": obstacles, "needsUntil": round.NeedsUntil(), "now": now(c),
	})
}

func (h *Handler) startTurns(c *gin.Context) {
	var in usecase.Plan
	if !read(c, &in) {
		return
	}
	s, err := h.Charts.StartTurns(c.Request.Context(), caller(c), c.Param("id"), &in)
	answerState(c, s, err)
}

func (h *Handler) cancelPick(c *gin.Context) {
	var in struct {
		StudentID string `json:"studentId"`
	}
	if !read(c, &in) {
		return
	}
	s, err := h.Charts.CancelPick(c.Request.Context(), caller(c), c.Param("id"), in.StudentID)
	answerState(c, s, err)
}

func (h *Handler) setClosing(c *gin.Context) {
	var in struct {
		CloseAt int64 `json:"closeAt"`
	}
	if !read(c, &in) {
		return
	}
	s, err := h.Charts.SetClosing(c.Request.Context(), caller(c), c.Param("id"), in.CloseAt)
	answerState(c, s, err)
}

func (h *Handler) endTurns(c *gin.Context) {
	s, err := h.Charts.EndTurns(c.Request.Context(), caller(c), c.Param("id"))
	answerState(c, s, err)
}
