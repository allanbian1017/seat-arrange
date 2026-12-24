package main

import (
	"context"
	"net/http"
	"slices"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) chartRef(id string) *firestore.DocumentRef {
	return s.db.Collection("charts").Doc(id)
}

// chartView is a chart as its teacher's page gets it.
type chartView struct {
	ID string `json:"id"`
	Content
	AllLocked bool  `json:"allLocked"`
	Revision  int64 `json:"revision"`
	UpdatedAt int64 `json:"updatedAt"`
}

func viewChart(id string, chart *Chart) chartView {
	chart.normalize()
	return chartView{id, chart.Content, chart.AllLocked, chart.Revision, chart.UpdatedAt}
}

// getter reads documents one by one, or inside a transaction.
type getter func(*firestore.DocumentRef) (*firestore.DocumentSnapshot, error)

func plain(ctx context.Context) getter {
	return func(ref *firestore.DocumentRef) (*firestore.DocumentSnapshot, error) { return ref.Get(ctx) }
}

// getChart answers "not found" for someone else's chart too, so nobody learns that it exists.
func (s *Server) getChart(get getter, id, owner string) (*Chart, error) {
	if !validID(id) {
		return nil, errNotFound
	}
	doc, err := get(s.chartRef(id))
	if status.Code(err) == codes.NotFound {
		return nil, errNotFound
	}
	if err != nil {
		return nil, err
	}
	var chart Chart
	if err := doc.DataTo(&chart); err != nil {
		return nil, err
	}
	if chart.Owner != owner {
		return nil, errNotFound
	}
	return &chart, nil
}

// changeChart reads a chart, changes it and stores it as the next revision, all or nothing.
func (s *Server) changeChart(c *call, change func(chart *Chart) error) (chartView, error) {
	id := c.r.PathValue("id")
	var after *Chart
	err := s.db.RunTransaction(c.ctx(), func(ctx context.Context, tx *firestore.Transaction) error {
		chart, err := s.getChart(tx.Get, id, c.email)
		if err != nil {
			return err
		}
		if err := change(chart); err != nil {
			return err
		}
		chart.Revision++
		chart.UpdatedAt = c.now
		chart.normalize()
		after = chart
		return tx.Set(s.chartRef(id), chart)
	})
	if err != nil {
		return chartView{}, err
	}
	return viewChart(id, after), nil
}

type chartSummary struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	UpdatedAt int64  `json:"updatedAt"`
	DeletedAt *int64 `json:"deletedAt"`
	DeleteAt  *int64 `json:"deleteAt"`
}

func (s *Server) listCharts(c *call) error {
	docs, err := s.db.Collection("charts").Where("owner", "==", c.email).
		Select("title", "updatedAt", "deletedAt", "deleteAt").Documents(c.ctx()).GetAll()
	if err != nil {
		return err
	}
	list := make([]chartSummary, 0, len(docs))
	for _, doc := range docs {
		var chart Chart
		if err := doc.DataTo(&chart); err != nil {
			return err
		}
		if chart.DeleteAt != nil && *chart.DeleteAt <= c.now {
			continue // the next clean-up deletes it
		}
		list = append(list, chartSummary{doc.Ref.ID, chart.Title, chart.UpdatedAt, chart.DeletedAt, chart.DeleteAt})
	}
	slices.SortFunc(list, func(a, b chartSummary) int { return int(b.UpdatedAt - a.UpdatedAt) })
	return c.send(map[string]any{"charts": list})
}

func (s *Server) createChart(c *call) error {
	var in Content
	if err := c.read(&in); err != nil {
		return err
	}
	if problem := in.problem(); problem != "" {
		return refuse(problem)
	}
	in.normalize()
	id := newID()
	chart := &Chart{Content: in, Owner: c.email, Revision: 1, UpdatedAt: c.now}
	if _, err := s.chartRef(id).Create(c.ctx(), chart); err != nil {
		return err
	}
	return c.send(map[string]any{"chart": viewChart(id, chart)})
}

func refuse(problem string) *failure {
	return &failure{http.StatusBadRequest, "invalid", map[string]any{"problem": problem}}
}

func (s *Server) openChart(c *call) error {
	id := c.r.PathValue("id")
	chart, err := s.getChart(plain(c.ctx()), id, c.email)
	if err != nil {
		return err
	}
	if chart.DeletedAt != nil {
		return errNotFound
	}
	return c.send(map[string]any{"chart": viewChart(id, chart)})
}

// savedChart is a whole chart sent by a page, with the revision it was made from.
type savedChart struct {
	Content
	Revision int64 `json:"revision"`
}

// adopt puts a chart sent by a page in place of the stored one, unless the stored one has moved on.
func adopt(id string, chart *Chart, in *savedChart) error {
	if chart.DeletedAt != nil {
		return errNotFound
	}
	if in.Revision != chart.Revision {
		return &failure{http.StatusConflict, "stale", map[string]any{"chart": viewChart(id, chart)}}
	}
	if problem := in.problem(); problem != "" {
		return refuse(problem)
	}
	if chart.AllLocked && !in.sameSeating(&chart.Content) {
		return fail(http.StatusConflict, "all_locked")
	}
	chart.Content = in.Content
	return nil
}

func (s *Server) save(c *call, then func(chart *Chart)) error {
	var in savedChart
	if err := c.read(&in); err != nil {
		return err
	}
	view, err := s.changeChart(c, func(chart *Chart) error {
		if err := adopt(c.r.PathValue("id"), chart, &in); err != nil {
			return err
		}
		then(chart)
		return nil
	})
	if err != nil {
		return err
	}
	return c.send(map[string]any{"chart": view})
}

func (s *Server) saveChart(c *call) error { return s.save(c, func(*Chart) {}) }

func (s *Server) lockChart(c *call) error {
	return s.save(c, func(chart *Chart) { chart.AllLocked = true })
}

func (s *Server) unlockChart(c *call) error {
	return s.save(c, func(chart *Chart) { chart.AllLocked = false })
}

func (s *Server) deleteChart(c *call) error {
	_, err := s.changeChart(c, func(chart *Chart) error {
		if chart.DeletedAt == nil {
			chart.DeletedAt = pointer(c.now)
			chart.DeleteAt = pointer(c.now + keepDeleted)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return s.listCharts(c)
}

func (s *Server) restoreChart(c *call) error {
	_, err := s.changeChart(c, func(chart *Chart) error {
		if chart.DeleteAt != nil && *chart.DeleteAt <= c.now {
			return errNotFound
		}
		chart.DeletedAt, chart.DeleteAt = nil, nil
		return nil
	})
	if err != nil {
		return err
	}
	return s.listCharts(c)
}
