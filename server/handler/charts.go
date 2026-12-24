package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"seats/model"
	"seats/turns"
	"seats/usecase"
)

// chartView is a chart as its teacher's page gets it.
type chartView struct {
	ID string `json:"id"`
	model.Content
	AllLocked bool  `json:"allLocked"`
	Revision  int64 `json:"revision"`
	UpdatedAt int64 `json:"updatedAt"`
}

// roundView is a round as its teacher's page gets it, codes included, for printing slips.
type roundView struct {
	Link         string         `json:"link"`
	Status       string         `json:"status"`
	EndReason    *string        `json:"endReason"`
	OpenAt       int64          `json:"openAt"`
	CloseAt      int64          `json:"closeAt"`
	LimitSeconds int64          `json:"limitSeconds"`
	NeedsUntil   int64          `json:"needsUntil"` // the closing time that leaves everyone their chances
	Choosing     string         `json:"choosing"`
	Students     []roundStudent `json:"students"`
}

type roundStudent struct {
	StudentID string      `json:"studentId"`
	Code      string      `json:"code"`
	Misses    int         `json:"misses"`
	Pick      *turns.Pick `json:"pick"`
	Start     *int64      `json:"start"` // of the next or current period
	End       *int64      `json:"end"`
}

func viewRound(r *model.Round, now int64) *roundView {
	if r == nil {
		return nil
	}
	v := &roundView{
		Link: r.Link, Status: r.Status, EndReason: r.EndReason, OpenAt: r.OpenAt, CloseAt: r.CloseAt,
		LimitSeconds: r.LimitSeconds, Choosing: r.Choosing(now), Students: make([]roundStudent, 0, len(r.Students)),
	}
	if r.IsRunning() {
		v.NeedsUntil = r.NeedsUntil()
	}
	for _, s := range r.Students {
		student := roundStudent{StudentID: s.StudentID, Code: s.Code, Misses: s.Misses, Pick: s.Pick}
		if start, end, ok := r.Period(s.StudentID); ok {
			student.Start, student.End = &start, &end
		}
		v.Students = append(v.Students, student)
	}
	return v
}

func stateView(s *usecase.ChartState) gin.H {
	s.Chart.Normalize()
	return gin.H{
		"chart": chartView{s.Chart.ID, s.Chart.Content, s.Chart.AllLocked, s.Chart.Revision, s.Chart.UpdatedAt},
		"round": viewRound(s.Round, s.Now),
		"now":   s.Now,
	}
}

func answerState(c *gin.Context, s *usecase.ChartState, err error) {
	if err != nil {
		refuse(c, err)
		return
	}
	c.JSON(http.StatusOK, stateView(s))
}

type chartSummary struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	UpdatedAt int64  `json:"updatedAt"`
	DeletedAt *int64 `json:"deletedAt"`
	DeleteAt  *int64 `json:"deleteAt"`
}

func (h *Handler) listCharts(c *gin.Context) {
	charts, err := h.Charts.List(c.Request.Context(), caller(c))
	if err != nil {
		refuse(c, err)
		return
	}
	list := make([]chartSummary, 0, len(charts))
	for _, chart := range charts {
		list = append(list, chartSummary{chart.ID, chart.Title, chart.UpdatedAt, chart.DeletedAt, chart.DeleteAt})
	}
	c.JSON(http.StatusOK, gin.H{"charts": list})
}

func (h *Handler) createChart(c *gin.Context) {
	var in model.Content
	if !read(c, &in) {
		return
	}
	s, err := h.Charts.Create(c.Request.Context(), caller(c), in)
	answerState(c, s, err)
}

func (h *Handler) openChart(c *gin.Context) {
	s, err := h.Charts.Open(c.Request.Context(), caller(c), c.Param("id"))
	answerState(c, s, err)
}

func (h *Handler) saveChart(c *gin.Context)   { h.withChart(c, h.Charts.Save) }
func (h *Handler) lockChart(c *gin.Context)   { h.withChart(c, h.Charts.Lock) }
func (h *Handler) unlockChart(c *gin.Context) { h.withChart(c, h.Charts.Unlock) }

// withChart is for changes that send the whole chart along.
func (h *Handler) withChart(c *gin.Context,
	change func(ctx context.Context, by usecase.Caller, id string, in *usecase.SavedChart) (*usecase.ChartState, error),
) {
	var in usecase.SavedChart
	if !read(c, &in) {
		return
	}
	s, err := change(c.Request.Context(), caller(c), c.Param("id"), &in)
	answerState(c, s, err)
}

// Deleting and restoring answer with the list of charts, because that is the screen they happen on.

func (h *Handler) deleteChart(c *gin.Context) {
	if err := h.Charts.Delete(c.Request.Context(), caller(c), c.Param("id")); err != nil {
		refuse(c, err)
		return
	}
	h.listCharts(c)
}

func (h *Handler) restoreChart(c *gin.Context) {
	if err := h.Charts.Restore(c.Request.Context(), caller(c), c.Param("id")); err != nil {
		refuse(c, err)
		return
	}
	h.listCharts(c)
}
