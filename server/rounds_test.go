package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"seats/domain"
)

const minutes = 60

// These stories are about what only shows with all the layers together: turns that go on from one
// request to the next, steps at the same moment, and what is left in the database.

// game is a class whose student turns run. Codes are looked up by student id.
type game struct {
	*world

	teacher *browser
	path    string
	chart   object
	round   object
	link    string
}

func turnsFor(chart object, openAt, closeAt int64, ids ...string) object {
	return object{
		"chart":        edit(chart, nil),
		"students":     ids,
		"openAt":       start + openAt,
		"closeAt":      start + closeAt,
		"limitSeconds": 10 * minutes,
	}
}

// play starts turns at 10:00 with 10 minutes each, for as long as given, in a room with that many
// seats taken.
func play(t *testing.T, taken int, closeAt int64, ids ...string) *game {
	t.Helper()
	g := &game{world: newWorld(t)}
	g.at(-10 * minutes)
	g.teacher = g.world.teacher(lin)
	g.path, g.chart = g.teacher.create(seatedLast(t, taken))
	g.take(g.teacher.ok("POST", g.path+"/turns", turnsFor(g.chart, 0, closeAt, ids...)))
	g.at(0)
	return g
}

// seatedLast is a room of 3 × 2 with 10 students. The last ones sit in the last seats.
func seatedLast(t *testing.T, taken int) object {
	t.Helper()
	c := class(3, 2, 10, 0)
	seats := part[[]any](t, c, "seats")
	for i := range taken {
		seats[5-i] = "s" + strconv.Itoa(10-i)
	}
	return c
}

func (g *game) take(answer object) {
	g.chart = part[object](g.t, answer, "chart")
	g.round = part[object](g.t, answer, "round")
	g.link = "/c/" + part[string](g.t, g.round, "link")
}

func (g *game) refresh() { g.t.Helper(); g.take(g.teacher.ok("GET", g.path, nil)) }

// change is something the teacher does to the running round, with the newest chart on screen.
func (g *game) change(what string, in object) {
	g.t.Helper()
	g.refresh()
	in["revision"] = g.chart["revision"]
	g.take(g.teacher.ok("POST", g.path+"/turns/"+what, in))
}

func (g *game) student(id string) object {
	g.t.Helper()
	for _, s := range part[[]any](g.t, g.round, "students") {
		if s, ok := s.(object); ok && s["studentId"] == id {
			return s
		}
	}
	require.Fail(g.t, id+" is not in the round")
	return nil
}
func (g *game) code(id string) string { return part[string](g.t, g.student(id), "code") }

func (g *game) status(id string) object {
	g.t.Helper()
	return g.browser().ok("POST", g.link+"/status", object{"code": g.code(id)})
}

func (g *game) confirm(id string, row, col int) answer {
	return g.browser().
		send("POST", g.link+"/confirm", object{"code": g.code(id), "row": row, "col": col})
}

func (g *game) expect(id, state string, period ...int64) {
	g.t.Helper()
	s := g.status(id)
	require.Equal(g.t, state, s["state"], id)
	if len(period) == 2 {
		got := []any{s["startAt"], s["endAt"]}
		require.Equal(g.t, []any{float64(start + period[0]), float64(start + period[1])}, got, id)
	}
}

func (g *game) seats() string {
	g.refresh()
	seats := part[[]any](g.t, g.chart, "seats")
	list := make([]string, 0, len(seats))
	for _, id := range seats {
		if id == nil {
			id = "-"
		}
		list = append(list, fmt.Sprint(id))
	}
	return strings.Join(list, " ")
}

func (g *game) expectSeats(want string) { g.t.Helper(); assert.Equal(g.t, want, g.seats()) }

func TestARoundFromStartToEnd(t *testing.T) {
	t.Parallel()
	g := play(t, 1, 60*minutes, "s2", "s4")
	g.expect("s2", "choosing", 0, 10*minutes)
	g.expect("s4", "waiting", 10*minutes, 20*minutes)
	assert.Equal(t, "waiting", g.confirm("s4", 1, 1).body["state"]) // R4
	assert.Equal(t, "taken", g.confirm("s2", 2, 3).errorCode())
	g.at(2 * minutes)
	assert.Equal(t, "seated", g.confirm("s2", 2, 2).body["state"])
	assert.Equal(t, "seated", g.confirm("s2", 1, 1).body["state"]) // R7, R46: in the same seat
	g.expectSeats("- - - - s2 s10")
	g.expect("s4", "waiting", 10*minutes, 20*minutes) // R2: fixed, although s2 finished early
	g.at(12 * minutes)
	g.confirm("s4", 1, 3)
	g.expectSeats("- - s4 - s2 s10")
	assert.Equal(t, "ended", g.round["status"]) // R12
	assert.Equal(t, "finished", g.round["endReason"])
	assert.Len(t, g.chart["locked"], 3)
	g.expect("s2", "seated") // R40: until the closing time
	g.at(60 * minutes)
	g.expect("s2", "closed") // R35
	g.teacher.ok("PUT", g.path, edit(g.chart, nil))
}

// s1's code was stolen. s3 is choosing when the teacher cancels.
func TestStolenCode(t *testing.T) { // R6, R43
	t.Parallel()
	g := play(t, 0, 80*minutes, "s1", "s2", "s3", "s4")
	stolen := g.code("s1")
	g.confirm("s1", 1, 1)
	g.at(10 * minutes)
	g.confirm("s2", 1, 2)
	g.at(24 * minutes)
	g.expect("s3", "choosing")
	g.change("cancel", object{"studentId": "s1"})
	g.expectSeats("- s2 - - - -")
	in := object{"code": stolen, "row": 1, "col": 1}
	g.browser().refused("POST", g.link+"/confirm", in, http.StatusForbidden, "wrong_code")
	g.expect("s1", "choosing", 24*minutes, 34*minutes)
	g.expect("s3", "waiting", 34*minutes, 44*minutes)
	g.expect("s4", "waiting", 44*minutes, 54*minutes)
	needs := start + 84*minutes // R36
	assert.InDelta(t, needs, g.round["needsUntil"], 0)
	g.change("closing", object{"closeAt": needs})
	assert.InDelta(t, needs, g.round["closeAt"], 0)
}

func TestAtTheSameMoment(t *testing.T) {
	t.Parallel()
	both := func(jobs ...func()) {
		var wait sync.WaitGroup
		for _, job := range jobs {
			wait.Go(job)
		}
		wait.Wait()
	}
	// Side by side, because the emulator needs seconds to sort out two transactions.
	for i := range 3 {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()
			g := play(t, 0, 80*minutes, "s1", "s2", "s3")
			// Two browsers with the same code confirm different seats: only one seat is taken.
			var one, other answer
			both(func() { one = g.confirm("s1", 1, 1) }, func() { other = g.confirm("s1", 1, 2) })
			assert.Equal(t, "seated", one.body["state"], one.text)
			assert.Equal(t, one.body["seat"], other.body["seat"])
			assert.Equal(t, 1, strings.Count(g.seats(), "s1"))

			// s2 confirms while the teacher cancels s1's pick. If s2 is first, the teacher's page
			// is behind and has to try again. Either order is fine, but not half of each.
			g.at(10 * minutes)
			in := object{"revision": g.chart["revision"], "studentId": "s1"}
			var cancelled answer
			both(func() { one = g.confirm("s2", 2, 1) }, func() {
				cancelled = g.teacher.send("POST", g.path+"/turns/cancel", in)
			})
			if cancelled.status != http.StatusOK {
				assert.Equal(t, "stale", cancelled.errorCode())
				assert.Equal(t, "seated", one.body["state"], one.text)
				g.change("cancel", object{"studentId": "s1"})
			}
			seats := g.seats()
			has := strings.Contains(seats, "s2")
			require.Equal(t, "running", g.round["status"], "a student is still waiting")
			assert.Equal(t, has, one.body["state"] == "seated", one.text)
			assert.Equal(t, has, g.student("s2")["pick"] != nil)
			assert.NotContains(t, seats, "s1")
			if !has {
				g.expect("s2", "waiting", 20*minutes, 30*minutes)
			}
		})
	}
}

// The database refuses it, whatever the teacher does (ADR 0036).
func TestAnOldPageChangesNothing(t *testing.T) { // R26
	t.Parallel()
	g := play(t, 1, 60*minutes, "s1", "s2")
	refused := func(method, what string, in object) {
		t.Helper()
		before := g.teacher.ok("GET", g.path, nil)
		a := g.teacher.refused(method, g.path+what, in, http.StatusConflict, "stale")
		assert.Equal(t, before["chart"], a.body["chart"], what)
		assert.Equal(t, before["round"], a.body["round"], what)
		assert.Equal(t, before, g.teacher.ok("GET", g.path, nil), what)
	}

	g.confirm("s1", 1, 1)
	old := g.chart["revision"]
	refused("POST", "/turns/cancel", object{"revision": old, "studentId": "s1"})
	refused("POST", "/turns/closing", object{"revision": old, "closeAt": start + 90*minutes})
	refused("POST", "/turns/end", object{"revision": old})
	refused("POST", "/lock", edit(g.chart, nil))

	g.change("end", object{})
	outdated := edit(g.chart, nil)
	g.teacher.ok("PUT", g.path, edit(g.chart, object{"title": "new"}))
	refused("PUT", "", outdated)
	refused("POST", "/lock", outdated)
	refused("POST", "/unlock", outdated)
	refused("POST", "/turns", turnsFor(outdated, 0, 60*minutes, "s2"))
	for _, never := range []int64{-1, 0, 1 << 60} {
		refused("PUT", "", edit(g.chart, object{"revision": never}))
	}
}

func TestLockingAndStartingAgain(t *testing.T) {
	t.Parallel()
	g := play(t, 1, 60*minutes, "s1", "s2")
	old, link := edit(g.chart, nil), g.link
	g.confirm("s1", 1, 1)
	g.teacher.refused("PUT", g.path, old, http.StatusConflict, "stale") // s1 has chosen since
	g.teacher.refused("POST", g.path+"/lock", old, http.StatusConflict, "stale")
	g.refresh()
	newest := edit(g.chart, nil)
	g.teacher.refused("PUT", g.path, newest, http.StatusConflict, "turns_running") // R42
	g.take(g.teacher.ok("POST", g.path+"/lock", newest))
	g.expectSeats("s1 - - - - s10")
	g.expect("s1", "seated")
	g.expect("s2", "ended")

	in := turnsFor(g.chart, 0, 60*minutes, "s2")
	g.teacher.refused("POST", g.path+"/turns", in, http.StatusConflict, "cannot_start") // R11
	g.chart = part[object](t, g.teacher.ok("POST", g.path+"/unlock", edit(g.chart, nil)), "chart")
	in = turnsFor(g.chart, 0, 60*minutes, "s2")
	g.take(g.teacher.ok("POST", g.path+"/turns", in))
	assert.NotEqual(t, link, g.link)    // C8
	assert.Len(t, g.chart["locked"], 2) // R55
	g.expect("s2", "choosing", 0, 10*minutes)
}

// R66: a stop changes no times. Only the clock counts.
func TestTheServerStops(t *testing.T) {
	t.Parallel()
	g := play(t, 0, 300*minutes, "s1", "s2", "s3")
	g.confirm("s1", 1, 1)
	g.at(12 * minutes)
	g.expect("s2", "choosing", 10*minutes, 20*minutes)
	g.restart()
	g.at(17 * minutes)
	g.expect("s2", "choosing", 10*minutes, 20*minutes)
	g.restart()
	g.at(24 * minutes) // s2 has missed the rest, and gets the usual second period (R5)
	g.expect("s3", "choosing", 20*minutes, 30*minutes)
	g.expect("s2", "waiting", 30*minutes, 40*minutes)
	g.expectSeats("s1 - - - - -") // R47
}

func TestTurnsGoOnWithoutAnyPage(t *testing.T) { // R45
	t.Parallel()
	g := play(t, 0, 40*minutes, "s1", "s2")
	g.at(25 * minutes) // nobody has asked anything since the start
	g.expect("s1", "choosing", 20*minutes, 30*minutes)
	g.at(40 * minutes)
	g.refresh()
	assert.Equal(t, "ended", g.round["status"])
	assert.Equal(t, "finished", g.round["endReason"])
}

func TestRemovingTheTeacherEndsTurns(t *testing.T) { // R52
	t.Parallel()
	g := play(t, 0, 60*minutes, "s1", "s2")
	g.confirm("s1", 1, 1)
	g.refresh()
	old := edit(g.chart, nil)
	g.world.teacher(admin).ok("DELETE", "/teachers", object{"email": lin})
	g.expect("s1", "seated")
	g.expect("s2", "ended")
	g.teacher = g.world.teacher(lin)
	g.expectSeats("s1 - - - - -")
	assert.Equal(t, "teacher_removed", g.round["endReason"])
	// Added again, the teacher may still have the page from before (R26).
	g.teacher.refused("POST", g.path+"/lock", old, http.StatusConflict, "stale")
}

func TestAnOldLinkSaysClosed(t *testing.T) { // R35
	t.Parallel()
	g := play(t, 0, 60*minutes, "s1", "s2")
	in := object{"code": g.code("s1")}
	for _, later := range []int64{60 * minutes, 365 * domain.Day} {
		g.at(later)
		assert.Equal(t, "closed", g.browser().ok("POST", g.link+"/status", in)["state"])
	}
	g.teacher = g.world.teacher(lin)
	g.refresh()
	assert.Equal(t, "ended", g.round["status"])
}

func TestARestoredChartHasItsTurns(t *testing.T) { // R50
	t.Parallel()
	g := play(t, 0, 60*minutes, "s1")
	g.confirm("s1", 1, 1)
	g.teacher.ok("DELETE", g.path, nil)
	g.at(365 * domain.Day)
	g.teacher = g.world.teacher(lin)
	g.teacher.ok("POST", g.path+"/restore", nil)
	g.expectSeats("s1 - - - - -")
	assert.Equal(t, "finished", g.round["endReason"])
}
