package main

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"sync"

	"cloud.google.com/go/firestore"

	"seats/turns"
)

// The students' side of turns. A request holds a code and at most a seat: the student comes from the code, and
// the time from the server's own clock (R23, R68). Nothing here looks at who is signed in as a teacher (R27).

const (
	wrongCodes  = 5  // in a row, before a browser has to wait
	waitSeconds = 30 // R41
	lostLinks   = 20 // lookups of links that do not exist, a second
	remembered  = 10_000
)

// guard slows down guessing. It lives in memory only; a restart forgets it, which does no harm.
type guard struct {
	mu       sync.Mutex
	visitors map[string]*visitor // by a random cookie, never by network address: a school often shares one
	links    map[string]bool     // class links seen working
	second   int64
	lost     int
}

type visitor struct {
	wrong int
	until int64 // has to wait until then
	seen  int64
}

func (g *guard) wait(id string, now int64) int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	if v := g.visitors[id]; v != nil && v.until > now {
		return v.until - now
	}
	return 0
}

// result counts wrong codes in a row, and returns how long the browser has to wait now.
func (g *guard) result(id string, right bool, now int64) int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	if right {
		delete(g.visitors, id)
		return 0
	}
	if len(g.visitors) >= remembered {
		for id, v := range g.visitors {
			if v.seen < now-hour || len(g.visitors) >= 2*remembered {
				delete(g.visitors, id)
			}
		}
	}
	v := g.visitors[id]
	if v == nil {
		v = &visitor{}
		g.visitors[id] = v
	}
	v.seen = now
	if v.wrong++; v.wrong >= wrongCodes {
		v.wrong, v.until = 0, now+waitSeconds
		return waitSeconds
	}
	return 0
}

// mayLookUp limits what strangers can make the database do. Links already seen working are not affected.
func (g *guard) mayLookUp(link string, now int64) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.second != now {
		g.second, g.lost = now, 0
	}
	return g.links[link] || g.lost < lostLinks
}

func (g *guard) lookedUp(link string, found bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !found {
		g.lost++
		return
	}
	if len(g.links) >= remembered {
		clear(g.links)
	}
	g.links[link] = true
}

func (s *Server) visitorCookie() string {
	if s.secure {
		return "__Host-visitor"
	}
	return "visitor"
}

type studentView struct {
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

func viewStudent(r *Round, student *turns.Student, chart *Chart, now int64) studentView {
	v := studentView{Now: now, No: student.No, CloseAt: r.CloseAt, Misses: student.Misses}
	start, end, waits := r.Period(student.StudentID)
	switch {
	case student.Pick != nil:
		v.State, v.Seat = "seated", student.Pick
	case waits && r.Choosing(now) == student.StudentID:
		v.State = "choosing"
		if chart != nil {
			room := roomView{chart.Cols, chart.Rows, chart.FrontAtTop, make([]bool, len(chart.Seats))}
			for i, id := range chart.Seats {
				room.Taken[i] = id != nil
			}
			v.Room = &room
		}
	case waits:
		v.State = "waiting"
	case student.Misses > 1:
		v.State = "out"
	default:
		v.State = "ended"
	}
	if waits {
		v.Start, v.End = start, min(end, r.CloseAt)
	}
	return v
}

// attempt finds the round and the student for a code, and is where every wrong code ends.
type attempt struct {
	round   *Round
	student *turns.Student
}

func closedView(r *Round, now int64) studentView {
	return studentView{State: "closed", Now: now, CloseAt: r.CloseAt}
}

// enter checks the link and the code. It returns a nil student once the closing time has passed, whatever the code.
func (s *Server) enter(get getter, link, code string, now int64) (*attempt, error) {
	round, err := s.getRound(get, link)
	if err != nil {
		return nil, err
	}
	round.Settle(now)
	if now >= round.CloseAt {
		return &attempt{round: round}, nil // R35
	}
	var found *turns.Student
	for i := range round.Students {
		known := round.Students[i].Code
		if known != "" && subtle.ConstantTimeCompare([]byte(known), []byte(code)) == 1 {
			found = &round.Students[i]
		}
	}
	if found == nil {
		return nil, errWrongCode
	}
	return &attempt{round, found}, nil
}

var errWrongCode = fail(http.StatusForbidden, "wrong_code")

// student wraps what both student addresses have in common: the limits on guessing.
func (s *Server) student(h func(c *call, link string) error) http.HandlerFunc {
	return s.api(func(c *call) error {
		id := ""
		if cookie, err := c.r.Cookie(s.visitorCookie()); err == nil && validID(cookie.Value) {
			id = cookie.Value
		} else {
			id = newID()
			http.SetCookie(c.w, &http.Cookie{Name: s.visitorCookie(), Value: id, Path: "/",
				HttpOnly: true, Secure: s.secure, SameSite: http.SameSiteStrictMode})
		}
		wait := func(seconds int64) error {
			return &failure{http.StatusTooManyRequests, "wait", map[string]any{"seconds": seconds}}
		}
		if seconds := s.guard.wait(id, c.now); seconds > 0 {
			return wait(seconds)
		}
		link := c.r.PathValue("link")
		if !validLink(link) {
			return errNotFound
		}
		if !s.guard.mayLookUp(link, c.now) {
			return fail(http.StatusTooManyRequests, "busy")
		}
		if err := s.awake(c.ctx(), c.now); err != nil {
			return err
		}
		err := h(c, link)
		switch {
		case errors.Is(err, errNotFound):
			s.guard.lookedUp(link, false)
		case errors.Is(err, errWrongCode):
			s.guard.lookedUp(link, true)
			if seconds := s.guard.result(id, false, c.now); seconds > 0 {
				return wait(seconds)
			}
		case err == nil:
			s.guard.lookedUp(link, true)
			s.guard.result(id, true, c.now)
		}
		return err
	})
}

func (s *Server) studentStatus(c *call, link string) error {
	var in struct {
		Code string `json:"code"`
	}
	if err := c.read(&in); err != nil {
		return err
	}
	a, err := s.enter(plain(c.ctx()), link, in.Code, c.now)
	if err != nil {
		return err
	}
	if a.student == nil {
		return c.send(closedView(a.round, c.now))
	}
	var chart *Chart
	if a.round.Choosing(c.now) == a.student.StudentID {
		if chart, err = s.getChart(plain(c.ctx()), a.round.ChartID, a.round.Owner); err != nil {
			return err
		}
	}
	return c.send(viewStudent(a.round, a.student, chart, c.now))
}

// confirmSeat gives the student the seat, if it is their period and the seat is empty. The round and the chart
// change together or not at all. A student who already has a seat gets that one as the answer, whatever was
// asked, so confirming twice does no harm (R46).
func (s *Server) confirmSeat(c *call, link string) error {
	var in struct {
		Code string `json:"code"`
		Row  int    `json:"row"`
		Col  int    `json:"col"`
	}
	if err := c.read(&in); err != nil {
		return err
	}
	var answer studentView
	err := s.db.RunTransaction(c.ctx(), func(ctx context.Context, tx *firestore.Transaction) error {
		a, err := s.enter(tx.Get, link, in.Code, c.now)
		if err != nil {
			return err
		}
		if a.student == nil {
			answer = closedView(a.round, c.now)
			return nil
		}
		if a.round.Choosing(c.now) != a.student.StudentID {
			answer = viewStudent(a.round, a.student, nil, c.now) // seated already, too early or too late (R24)
			return nil
		}
		chart, err := s.getChart(tx.Get, a.round.ChartID, a.round.Owner)
		if err != nil {
			return err
		}
		seat := (in.Row-1)*chart.Cols + in.Col - 1
		if in.Row < 1 || in.Row > chart.Rows || in.Col < 1 || in.Col > chart.Cols {
			return fail(http.StatusBadRequest, "bad_seat")
		}
		if chart.Seats[seat] != nil {
			return &failure{http.StatusConflict, "taken", map[string]any{"status": viewStudent(a.round, a.student, chart, c.now)}}
		}
		id := a.student.StudentID
		chart.Seats[seat] = &id
		chart.Locked = append(chart.Locked, id)
		chart.Revision++
		chart.UpdatedAt = c.now
		a.round.Confirm(id, in.Row, in.Col, c.now)
		answer = viewStudent(a.round, a.round.Find(id), nil, c.now)
		if err := tx.Set(s.chartRef(a.round.ChartID), chart); err != nil {
			return err
		}
		return tx.Set(s.roundRef(link), a.round)
	})
	if err != nil {
		return err
	}
	return c.send(answer)
}
