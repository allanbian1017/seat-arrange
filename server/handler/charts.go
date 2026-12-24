package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"seats/domain"
)

// chartView is a chart as its teacher's page gets it.
type chartView struct {
	domain.Content

	ID        string `json:"id"`
	AllLocked bool   `json:"allLocked"`
	Revision  int64  `json:"revision"`
	UpdatedAt int64  `json:"updatedAt"`
}

func stateView(s *domain.ChartState) gin.H {
	s.Chart.Normalize()
	return gin.H{
		"chart": chartView{
			Content:   s.Chart.Content,
			ID:        s.Chart.ID,
			AllLocked: s.Chart.AllLocked,
			Revision:  s.Chart.Revision,
			UpdatedAt: s.Chart.UpdatedAt,
		},
	}
}

func answerState(c *gin.Context, s *domain.ChartState, err error) {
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
		list = append(list, chartSummary{
			ID:        chart.ID,
			Title:     chart.Title,
			UpdatedAt: chart.UpdatedAt,
			DeletedAt: chart.DeletedAt,
			DeleteAt:  chart.DeleteAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"charts": list})
}

func (h *Handler) createChart(c *gin.Context) {
	var in domain.Content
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

type changeFunc func(
	ctx context.Context, by domain.Caller, id string, in *domain.SavedChart,
) (*domain.ChartState, error)

// withChart is for changes that send the whole chart along.
func (h *Handler) withChart(c *gin.Context, change changeFunc) {
	var in domain.SavedChart
	if !read(c, &in) {
		return
	}
	s, err := change(c.Request.Context(), caller(c), c.Param("id"), &in)
	answerState(c, s, err)
}

// Deleting and restoring answer with the list of charts, because that is the screen they happen
// on.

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
