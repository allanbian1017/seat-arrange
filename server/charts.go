package main

import (
	"context"
	"net/http"
	"slices"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"seats/turns"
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
	return c.send((&work{c: c, id: id, chart: chart}).answer())
}

func refuse(problem string) *failure {
	return &failure{http.StatusBadRequest, "invalid", map[string]any{"problem": problem}}
}

func (s *Server) openChart(c *call) error {
	w, err := s.load(c, nil)
	if err != nil {
		return err
	}
	if w.chart.DeletedAt != nil {
		return errNotFound
	}
	return c.send(w.answer())
}

// savedChart is a whole chart sent by a page, with the revision it was made from.
type savedChart struct {
	Content
	Revision int64 `json:"revision"`
}

// adopt puts a chart sent by a page in place of the stored one, unless the stored one has moved on.
func (w *work) adopt(in *savedChart) error {
	if w.chart.DeletedAt != nil {
		return errNotFound
	}
	if w.running() {
		return w.refuse("turns_running")
	}
	if in.Revision != w.chart.Revision {
		return w.refuse("stale") // R26
	}
	if problem := in.problem(); problem != "" {
		return refuse(problem)
	}
	if w.chart.AllLocked && !in.sameSeating(&w.chart.Content) {
		return w.refuse("all_locked")
	}
	w.chart.Content = in.Content
	return nil
}

// unseat frees a student's seat, and with it the lock.
func (c *Content) unseat(id string) {
	for i, other := range c.Seats {
		if other != nil && *other == id {
			c.Seats[i] = nil
		}
	}
	c.Locked = slices.DeleteFunc(c.Locked, func(other string) bool { return other == id })
}

func (s *Server) save(c *call, then func(w *work)) error {
	var in savedChart
	if err := c.read(&in); err != nil {
		return err
	}
	return s.changeChart(c, func(w *work) error {
		if err := w.adopt(&in); err != nil {
			return err
		}
		then(w)
		return nil
	})
}

func (s *Server) saveChart(c *call) error { return s.save(c, func(*work) {}) }

// lockChart also ends student turns (R42). The page's own copy is then not saved: it could only be older.
func (s *Server) lockChart(c *call) error {
	var in savedChart
	if err := c.read(&in); err != nil {
		return err
	}
	return s.changeChart(c, func(w *work) error {
		if w.running() {
			w.round.End(turns.Locked)
		} else if err := w.adopt(&in); err != nil {
			return err
		}
		w.chart.AllLocked = true
		return nil
	})
}

func (s *Server) unlockChart(c *call) error {
	return s.save(c, func(w *work) { w.chart.AllLocked = false })
}

func (s *Server) deleteChart(c *call) error {
	return s.changeAndList(c, func(w *work) error {
		if w.running() {
			return w.refuse("turns_running")
		}
		if w.chart.DeletedAt == nil {
			w.chart.DeletedAt = pointer(c.now)
			w.chart.DeleteAt = pointer(c.now + keepDeleted)
		}
		return nil
	})
}

func (s *Server) restoreChart(c *call) error {
	return s.changeAndList(c, func(w *work) error {
		if w.chart.DeleteAt != nil && *w.chart.DeleteAt <= c.now {
			return errNotFound
		}
		w.chart.DeletedAt, w.chart.DeleteAt = nil, nil
		return nil
	})
}

// changeAndList answers with the list of charts, because that is the screen this happens on.
func (s *Server) changeAndList(c *call, change func(w *work) error) error {
	if _, err := s.changeInOneStep(c, change); err != nil {
		return err
	}
	return s.listCharts(c)
}
