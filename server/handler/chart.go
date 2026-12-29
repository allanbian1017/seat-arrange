package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"seats/domain"
)

// createChartReq is a chart that no one has saved yet.
type createChartReq struct{ domain.Content }

// saveChartReq is for every change that sends the whole chart along.
type saveChartReq struct{ domain.SavedChart }

// lockChartReq also says which turns the page shows, if any.
type lockChartReq struct {
	domain.SavedChart

	Link string `json:"link"`
}

// chartResp is a chart as its teacher's page gets it.
type chartResp struct {
	domain.Content

	ID        string `json:"id"`
	AllLocked bool   `json:"allLocked"`
	Revision  int64  `json:"revision"`
	UpdatedAt int64  `json:"updatedAt"`
}

type chartStateResp struct {
	Chart chartResp  `json:"chart"`
	Round *roundResp `json:"round"` // the latest one, or null
	Now   int64      `json:"now"`
}

func newChartStateResp(s *domain.ChartState) *chartStateResp {
	s.Chart.Normalize()
	return &chartStateResp{
		Chart: chartResp{
			Content:   s.Chart.Content,
			ID:        s.Chart.ID,
			AllLocked: s.Chart.AllLocked,
			Revision:  s.Chart.Revision,
			UpdatedAt: s.Chart.UpdatedAt,
		},
		Round: newRoundResp(s.Round, s.Now),
		Now:   s.Now,
	}
}

func answerState(c *gin.Context, s *domain.ChartState, err error) {
	if err != nil {
		refuse(c, err)
		return
	}
	c.JSON(http.StatusOK, newChartStateResp(s))
}

type chartSummaryResp struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	UpdatedAt int64  `json:"updatedAt"`
	DeletedAt *int64 `json:"deletedAt"`
}

type chartListResp struct {
	Charts []chartSummaryResp `json:"charts"`
}

func (h *Handler) listCharts(c *gin.Context) {
	charts, err := h.use.Charts.List(c.Request.Context(), caller(c))
	if err != nil {
		refuse(c, err)
		return
	}
	list := make([]chartSummaryResp, 0, len(charts))
	for _, chart := range charts {
		list = append(list, chartSummaryResp{
			ID:        chart.ID,
			Title:     chart.Title,
			UpdatedAt: chart.UpdatedAt,
			DeletedAt: chart.DeletedAt,
		})
	}
	c.JSON(http.StatusOK, chartListResp{list})
}

func (h *Handler) createChart(c *gin.Context) {
	var in createChartReq
	if !read(c, &in) {
		return
	}
	s, err := h.use.Charts.Create(c.Request.Context(), caller(c), in.Content)
	answerState(c, s, err)
}

func (h *Handler) openChart(c *gin.Context) {
	s, err := h.use.Charts.Open(c.Request.Context(), caller(c), c.Param("id"))
	answerState(c, s, err)
}

func (h *Handler) saveChart(c *gin.Context)   { h.withChart(c, h.use.Charts.Save) }
func (h *Handler) unlockChart(c *gin.Context) { h.withChart(c, h.use.Charts.Unlock) }

func (h *Handler) lockChart(c *gin.Context) {
	var in lockChartReq
	if !read(c, &in) {
		return
	}
	shown := roundRef(c, in.Link)
	s, err := h.use.Charts.Lock(c.Request.Context(), caller(c), shown, &in.SavedChart)
	answerState(c, s, err)
}

type changeFunc func(
	ctx context.Context, by domain.Caller, id string, in *domain.SavedChart,
) (*domain.ChartState, error)

// withChart is for changes that send the whole chart along.
func (h *Handler) withChart(c *gin.Context, change changeFunc) {
	var in saveChartReq
	if !read(c, &in) {
		return
	}
	s, err := change(c.Request.Context(), caller(c), c.Param("id"), &in.SavedChart)
	answerState(c, s, err)
}

// Deleting and restoring answer with the list of charts, because that is the screen they happen
// on.

func (h *Handler) deleteChart(c *gin.Context) {
	if err := h.use.Charts.Delete(c.Request.Context(), caller(c), c.Param("id")); err != nil {
		refuse(c, err)
		return
	}
	h.listCharts(c)
}

func (h *Handler) restoreChart(c *gin.Context) {
	if err := h.use.Charts.Restore(c.Request.Context(), caller(c), c.Param("id")); err != nil {
		refuse(c, err)
		return
	}
	h.listCharts(c)
}
