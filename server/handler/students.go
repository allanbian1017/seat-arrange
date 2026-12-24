package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"seats/turns"
	"seats/usecase"
)

const visitorKey = "visitor"

type turnView struct {
	State   string      `json:"state"` // waiting, choosing, seated, out, ended or closed
	Now     int64       `json:"now"`
	No      string      `json:"no,omitempty"` // the student's own number, and never anyone else's
	Start   int64       `json:"start,omitempty"`
	End     int64       `json:"end,omitempty"`
	CloseAt int64       `json:"closeAt"`
	Misses  int         `json:"misses"`
	Seat    *turns.Pick `json:"seat,omitempty"`
	Room    *roomView   `json:"room,omitempty"` // only during the student's own period
}

type roomView struct {
	Cols       int    `json:"cols"`
	Rows       int    `json:"rows"`
	FrontAtTop bool   `json:"frontAtTop"`
	Taken      []bool `json:"taken"` // row by row from the front. No names, no numbers (R13)
}

func viewTurn(t *usecase.Turn) turnView {
	v := turnView{State: t.State, Now: t.Now, CloseAt: t.CloseAt, Start: t.Start, End: t.End}
	if t.Student != nil {
		v.No, v.Misses, v.Seat = t.Student.No, t.Student.Misses, t.Student.Pick
	}
	if t.Room != nil {
		v.Room = &roomView{t.Room.Cols, t.Room.Rows, t.Room.FrontAtTop, make([]bool, len(t.Room.Seats))}
		for i, id := range t.Room.Seats {
			v.Room.Taken[i] = id != nil
		}
	}
	return v
}

func visit(c *gin.Context, code string) usecase.Visit {
	return usecase.Visit{Browser: c.GetString(visitorKey), Link: c.Param("link"), Code: code, Now: now(c)}
}

func answerTurn(c *gin.Context, t *usecase.Turn, err error) {
	if err != nil {
		refuse(c, err)
		return
	}
	c.JSON(http.StatusOK, viewTurn(t))
}

func (h *Handler) studentStatus(c *gin.Context) {
	var in struct {
		Code string `json:"code"`
	}
	if !read(c, &in) {
		return
	}
	t, err := h.Students.Status(c.Request.Context(), visit(c, in.Code))
	answerTurn(c, t, err)
}

func (h *Handler) confirmSeat(c *gin.Context) {
	var in struct {
		Code string `json:"code"`
		Row  int    `json:"row"`
		Col  int    `json:"col"`
	}
	if !read(c, &in) {
		return
	}
	t, err := h.Students.Confirm(c.Request.Context(), visit(c, in.Code), in.Row, in.Col)
	answerTurn(c, t, err)
}
