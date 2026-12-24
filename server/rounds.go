package main

import (
	"context"
	"errors"
	"net/http"
	"reflect"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"seats/turns"
)

// The teacher's side of student turns: check, start, cancel a pick, set a later closing time, end.

const farAway = 10 * 365 * day // keeps times well inside what can be added up

func (s *Server) roundRef(link string) *firestore.DocumentRef {
	return s.db.Collection("rounds").Doc(link)
}

func (s *Server) getRound(get getter, link string) (*Round, error) {
	doc, err := get(s.roundRef(link))
	if status.Code(err) == codes.NotFound {
		return nil, errNotFound
	}
	if err != nil {
		return nil, err
	}
	var round Round
	return &round, doc.DataTo(&round)
}

// same reports whether nothing but the moment of settling differs, so there is nothing worth storing.
func same(a, b turns.Round) bool {
	a.SettledAt = b.SettledAt
	return reflect.DeepEqual(a, b)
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

func viewRound(link string, r *Round, now int64) *roundView {
	v := &roundView{
		Link: link, Status: r.Status, EndReason: r.EndReason, OpenAt: r.OpenAt, CloseAt: r.CloseAt,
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

type turnsIn struct {
	Chart        savedChart `json:"chart"`
	Students     []string   `json:"students"` // ids, in the order they choose
	OpenAt       int64      `json:"openAt"`
	CloseAt      int64      `json:"closeAt"`
	LimitSeconds int64      `json:"limitSeconds"`
}

// problem is one reason why turns cannot start. The page explains it with the number given.
type problem struct {
	Code string `json:"code"`
	N    int64  `json:"n,omitempty"`
}

// plan works out the round this would be, and everything that keeps it from starting.
func (in *turnsIn) plan(allLocked bool, now int64) (turns.Round, []problem) {
	problems := []problem{}
	add := func(code string, n int64) { problems = append(problems, problem{code, n}) }
	if allLocked {
		add("all_locked", 0) // R11
	}

	listed := make(map[string]Student, len(in.Chart.Students))
	for _, s := range in.Chart.Students {
		listed[s.ID] = s
	}
	seated := map[string]bool{}
	empty := 0
	for _, id := range in.Chart.Seats {
		if id == nil {
			empty++
		} else {
			seated[*id] = true
		}
	}
	chosen := make([]turns.Student, 0, len(in.Students))
	for _, id := range in.Students {
		s, ok := listed[id]
		if !ok {
			add("unknown_student", 0)
			continue
		}
		delete(listed, id) // so nobody is chosen twice
		if seated[id] {
			add("seated_student", 0) // R37
		}
		chosen = append(chosen, turns.Student{StudentID: id, No: s.No})
	}
	if len(in.Students) == 0 {
		add("no_students", 0)
	}
	if missing := len(chosen) - empty; missing > 0 {
		add("seats_missing", int64(missing)) // R38
	}

	limit := in.LimitSeconds
	if limit < turns.MinLimit || limit > turns.MaxLimit {
		add("limit", 0) // R30
		limit = min(max(limit, turns.MinLimit), turns.MaxLimit)
	}
	if in.OpenAt < now {
		add("open_past", 0)
	}
	if in.OpenAt > now+farAway || in.CloseAt > now+farAway || in.OpenAt < 0 || in.CloseAt < 0 {
		add("too_far", 0)
		return turns.Round{}, problems
	}
	round := turns.New(chosen, in.OpenAt, in.CloseAt, limit, now)
	if needs := round.NeedsUntil(); needs > in.CloseAt {
		add("too_short", needs) // R34
	}
	return round, problems
}

// checkTurns shows every student's period before anything is shared (R30).
func (s *Server) checkTurns(c *call) error {
	id := c.r.PathValue("id")
	var in turnsIn
	if err := c.read(&in); err != nil {
		return err
	}
	chart, err := s.getChart(plain(c.ctx()), id, c.email)
	if err != nil {
		return err
	}
	if problem := in.Chart.problem(); problem != "" {
		return refuse(problem)
	}
	round, problems := in.plan(chart.AllLocked, c.now)
	type period struct {
		StudentID string `json:"studentId"`
		Start     int64  `json:"start"`
		End       int64  `json:"end"`
	}
	periods := make([]period, 0, len(round.Queue))
	for _, w := range round.Queue {
		periods = append(periods, period{w.StudentID, w.Start, w.Start + round.LimitSeconds})
	}
	return c.send(map[string]any{"periods": periods, "problems": problems, "needsUntil": round.NeedsUntil(), "now": c.now})
}

// startTurns saves the chart, locks everyone who has a seat, and makes the link and the codes.
func (s *Server) startTurns(c *call) error {
	var in turnsIn
	if err := c.read(&in); err != nil {
		return err
	}
	return s.changeChart(c, func(w *work) error {
		if w.running() {
			return w.refuse("turns_running")
		}
		// A teacher who is being removed right now must not leave a round behind.
		if c.email != s.admin {
			teacher, err := s.getTeacher(w.tx, c.email)
			if err != nil {
				return err
			}
			if teacher == nil || teacher.RemovedAt != nil {
				return errSignedOut
			}
		}
		if err := w.adopt(&in.Chart); err != nil {
			return err
		}
		plan, problems := in.plan(w.chart.AllLocked, c.now)
		if len(problems) > 0 {
			return &failure{http.StatusConflict, "cannot_start", map[string]any{"problems": problems}}
		}
		used := map[string]bool{}
		for i := range plan.Students {
			plan.Students[i].Code = freshCode(used)
		}
		w.chart.Locked = []string{} // R10
		for _, id := range w.chart.Seats {
			if id != nil {
				w.chart.Locked = append(w.chart.Locked, *id)
			}
		}
		w.link = newLink()
		w.chart.RoundID = &w.link
		w.round = &Round{Round: plan, ChartID: w.id, Owner: c.email}
		w.round.closeAt(in.CloseAt)
		w.isNew = true
		return nil
	})
}

func freshCode(used map[string]bool) string {
	for {
		if code := newID(); !used[code] {
			used[code] = true
			return code
		}
	}
}

// duringTurns changes a running round. Students keep changing the chart meanwhile, so no revision is asked for.
func (s *Server) duringTurns(c *call, change func(w *work) error) error {
	return s.changeChart(c, func(w *work) error {
		if !w.running() {
			return w.refuse("turns_ended")
		}
		return change(w)
	})
}

func (s *Server) cancelPick(c *call) error {
	var in struct {
		StudentID string `json:"studentId"`
	}
	if err := c.read(&in); err != nil {
		return err
	}
	return s.duringTurns(c, func(w *work) error {
		student := w.round.Find(in.StudentID)
		if student == nil || student.Pick == nil {
			return w.refuse("no_pick")
		}
		used := map[string]bool{}
		for _, other := range w.round.Students {
			used[other.Code] = true
		}
		w.chart.unseat(in.StudentID)
		w.round.Cancel(in.StudentID, freshCode(used), c.now)
		return nil
	})
}

func (s *Server) setClosing(c *call) error {
	var in struct {
		CloseAt int64 `json:"closeAt"`
	}
	if err := c.read(&in); err != nil {
		return err
	}
	return s.duringTurns(c, func(w *work) error {
		if in.CloseAt <= w.round.CloseAt || in.CloseAt > c.now+farAway {
			return w.refuse("not_later") // R36
		}
		w.round.closeAt(in.CloseAt)
		return nil
	})
}

func (s *Server) endTurns(c *call) error {
	return s.duringTurns(c, func(w *work) error {
		w.round.End(turns.ByTeacher) // R44
		return nil
	})
}

// work is a chart with its latest round, being changed in one transaction.
type work struct {
	c     *call
	tx    *firestore.Transaction
	id    string
	chart *Chart
	link  string
	round *Round // settled up to the request; nil if there never was one
	isNew bool
}

func (w *work) running() bool { return w.round != nil && w.round.IsRunning() }

// refuse sends the newest state along, because the page asking is behind.
func (w *work) refuse(code string) *failure {
	return &failure{http.StatusConflict, code, w.answer()}
}

func (w *work) answer() map[string]any {
	var round *roundView
	if w.round != nil {
		round = viewRound(w.link, w.round, w.c.now)
	}
	return map[string]any{"chart": viewChart(w.id, w.chart), "round": round, "now": w.c.now}
}

// load reads a chart of this teacher, and its latest round settled up to the request.
func (s *Server) load(c *call, tx *firestore.Transaction) (*work, error) {
	get := plain(c.ctx())
	if tx != nil {
		get = tx.Get
	}
	w := &work{c: c, tx: tx, id: c.r.PathValue("id")}
	var err error
	if w.chart, err = s.getChart(get, w.id, c.email); err != nil {
		return nil, err
	}
	if w.chart.RoundID == nil {
		return w, nil
	}
	w.link = *w.chart.RoundID
	w.round, err = s.getRound(get, w.link)
	if errors.Is(err, errNotFound) { // deleted long after it ended
		return w, nil
	}
	if err != nil {
		return nil, err
	}
	w.round.Settle(c.now)
	return w, nil
}

// changeChart changes a chart, its round, or both, and answers with the result.
func (s *Server) changeChart(c *call, change func(w *work) error) error {
	w, err := s.changeInOneStep(c, change)
	if err != nil {
		return err
	}
	return c.send(w.answer())
}

// changeInOneStep stores the chart and its round all or nothing.
func (s *Server) changeInOneStep(c *call, change func(w *work) error) (*work, error) {
	var done *work
	err := s.db.RunTransaction(c.ctx(), func(ctx context.Context, tx *firestore.Transaction) error {
		w, err := s.load(c, tx)
		if err != nil {
			return err
		}
		if err := change(w); err != nil {
			return err
		}
		w.chart.Revision++
		w.chart.UpdatedAt = c.now
		w.chart.normalize()
		done = w
		if err := tx.Set(s.chartRef(w.id), w.chart); err != nil {
			return err
		}
		switch {
		case w.isNew:
			return tx.Create(s.roundRef(w.link), w.round)
		case w.round != nil:
			return tx.Set(s.roundRef(w.link), w.round)
		}
		return nil
	})
	return done, err
}
