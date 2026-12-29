package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"seats/domain"
	"seats/domain/turns"
)

type studentStatusReq struct {
	Code string `json:"code"`
}

type confirmSeatReq struct {
	Code string `json:"code"`
	Row  int    `json:"row"`
	Col  int    `json:"col"`
}

// turnResp is all that a student's page learns.
type turnResp struct {
	State   string      `json:"state"` // waiting, choosing, seated, out, ended or closed
	Now     int64       `json:"now"`
	No      string      `json:"no,omitempty"` // the student's own number, and never anyone else's
	StartAt int64       `json:"startAt,omitempty"`
	EndAt   int64       `json:"endAt,omitempty"`
	CloseAt int64       `json:"closeAt"`
	Misses  int         `json:"misses"`
	Seat    *turns.Pick `json:"seat,omitempty"`
	Room    *roomResp   `json:"room,omitempty"` // only during the student's own period
}

type roomResp struct {
	Cols       int    `json:"cols"`
	Rows       int    `json:"rows"`
	FrontAtTop bool   `json:"frontAtTop"`
	Taken      []bool `json:"taken"` // row by row from the front. No names, no numbers (R13)
}

func newTurnResp(t *domain.Turn) turnResp {
	v := turnResp{
		State: t.State.String(), Now: t.Now, CloseAt: t.CloseAt,
		StartAt: t.StartAt, EndAt: t.EndAt,
	}
	if t.Student != nil {
		v.No, v.Misses, v.Seat = t.Student.No, t.Student.Misses, t.Student.Pick
	}
	if t.Room != nil {
		v.Room = &roomResp{
			t.Room.Cols,
			t.Room.Rows,
			t.Room.FrontAtTop,
			make([]bool, len(t.Room.Seats)),
		}
		for i, id := range t.Room.Seats {
			v.Room.Taken[i] = id != nil
		}
	}
	return v
}

func visit(c *gin.Context, code string) domain.Visit {
	return domain.Visit{
		Browser: c.GetString(visitorKey),
		Link:    c.Param("link"),
		Code:    code,
	}
}

func answerTurn(c *gin.Context, t *domain.Turn, err error) {
	if err != nil {
		refuse(c, err)
		return
	}
	c.JSON(http.StatusOK, newTurnResp(t))
}

func (h *Handler) studentStatus(c *gin.Context) {
	var in studentStatusReq
	if !read(c, &in) {
		return
	}
	t, err := h.use.StudentTurns.Status(c.Request.Context(), visit(c, in.Code))
	answerTurn(c, t, err)
}

func (h *Handler) confirmSeat(c *gin.Context) {
	var in confirmSeatReq
	if !read(c, &in) {
		return
	}
	t, err := h.use.StudentTurns.Confirm(c.Request.Context(), visit(c, in.Code), in.Row, in.Col)
	answerTurn(c, t, err)
}
