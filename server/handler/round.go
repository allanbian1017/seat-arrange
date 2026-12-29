package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"seats/domain"
	"seats/domain/turns"
)

// planReq is who may choose and when, to check or to start.
type planReq struct{ domain.Plan }

// The link in these says which round is meant.
type endTurnsReq struct {
	Link string `json:"link"`
}

type cancelPickReq struct {
	Link      string `json:"link"`
	StudentID string `json:"studentId"`
	Code      string `json:"code"` // says which pick is meant
}

type closingReq struct {
	Link    string `json:"link"`
	CloseAt int64  `json:"closeAt"`
}

// roundResp is a round as its teacher's page gets it, codes included, for printing slips.
type roundResp struct {
	Link         string             `json:"link"`
	Status       string             `json:"status"`
	EndReason    *string            `json:"endReason"` // null while it runs
	OpenAt       int64              `json:"openAt"`
	CloseAt      int64              `json:"closeAt"`
	LimitSeconds int64              `json:"limitSeconds"`
	NeedsUntil   int64              `json:"needsUntil"` // the closing time fair to everyone
	Choosing     string             `json:"choosing"`
	Students     []roundStudentResp `json:"students"`
}

type roundStudentResp struct {
	StudentID string      `json:"studentId"`
	Code      string      `json:"code"`
	Misses    int         `json:"misses"`
	Pick      *turns.Pick `json:"pick"`
	StartAt   *int64      `json:"startAt"` // of the next or current period
	EndAt     *int64      `json:"endAt"`
}

type periodResp struct {
	StudentID string `json:"studentId"`
	StartAt   int64  `json:"startAt"`
	EndAt     int64  `json:"endAt"`
}

// checkTurnsResp shows what would happen if the turns started like this.
type checkTurnsResp struct {
	Periods    []periodResp      `json:"periods"`
	Problems   []domain.Obstacle `json:"problems"`
	NeedsUntil int64             `json:"needsUntil"`
	Now        int64             `json:"now"`
}

func newRoundResp(r *domain.Round, now int64) *roundResp {
	if r == nil {
		return nil
	}
	v := &roundResp{
		Link:         r.Link,
		Status:       r.Status.String(),
		OpenAt:       r.OpenAt,
		CloseAt:      r.CloseAt,
		LimitSeconds: r.LimitSeconds,
		Choosing:     r.Choosing(now),
		Students:     make([]roundStudentResp, 0, len(r.Students)),
	}
	if r.IsRunning() {
		v.NeedsUntil = r.NeedsUntil()
	} else {
		v.EndReason = new(r.EndReason.String())
	}
	for _, s := range r.Students {
		student := roundStudentResp{
			StudentID: s.StudentID, Code: s.Code, Misses: s.Misses, Pick: s.Pick,
		}
		if startAt, endAt, ok := r.Period(s.StudentID); ok {
			student.StartAt, student.EndAt = &startAt, &endAt
		}
		v.Students = append(v.Students, student)
	}
	return v
}

func (h *Handler) checkTurns(c *gin.Context) {
	var in planReq
	if !read(c, &in) {
		return
	}
	check, err := h.use.Rounds.Check(c.Request.Context(), caller(c), c.Param("id"), &in.Plan)
	if err != nil {
		refuse(c, err)
		return
	}
	round := &check.Round
	periods := make([]periodResp, 0, len(round.Queue))
	for _, w := range round.Queue {
		periods = append(periods, periodResp{
			StudentID: w.StudentID, StartAt: w.StartAt, EndAt: w.StartAt + round.LimitSeconds,
		})
	}
	c.JSON(http.StatusOK, checkTurnsResp{periods, check.Obstacles, round.NeedsUntil(), check.Now})
}

func (h *Handler) startTurns(c *gin.Context) {
	var in planReq
	if !read(c, &in) {
		return
	}
	s, err := h.use.Rounds.Start(c.Request.Context(), caller(c), c.Param("id"), &in.Plan)
	answerState(c, s, err)
}

func (h *Handler) cancelPick(c *gin.Context) {
	var in cancelPickReq
	if !read(c, &in) {
		return
	}
	round := roundRef(c, in.Link)
	pick := domain.PickRef{StudentID: in.StudentID, Code: in.Code}
	s, err := h.use.Rounds.CancelPick(c.Request.Context(), caller(c), round, pick)
	answerState(c, s, err)
}

func (h *Handler) setClosing(c *gin.Context) {
	var in closingReq
	if !read(c, &in) {
		return
	}
	round := roundRef(c, in.Link)
	s, err := h.use.Rounds.SetClosing(c.Request.Context(), caller(c), round, in.CloseAt)
	answerState(c, s, err)
}

func (h *Handler) endTurns(c *gin.Context) {
	var in endTurnsReq
	if !read(c, &in) {
		return
	}
	s, err := h.use.Rounds.End(c.Request.Context(), caller(c), roundRef(c, in.Link))
	answerState(c, s, err)
}

func roundRef(c *gin.Context, link string) domain.RoundRef {
	return domain.RoundRef{ChartID: c.Param("id"), Link: link}
}
