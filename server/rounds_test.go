package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"testing"
)

const minutes = 60

// game is a class whose student turns run. Codes are looked up by student id.
type game struct {
	*site
	teacher *browser
	path    string
	chart   map[string]any
	round   map[string]any
	link    string
}

type obj = map[string]any

func turnsFor(chart map[string]any, openAt, closeAt, limit int64, ids ...string) obj {
	students := []any{}
	for _, id := range ids {
		students = append(students, id)
	}
	return obj{"chart": edit(chart, nil), "students": students, "openAt": start + openAt, "closeAt": start + closeAt, "limitSeconds": limit}
}

// play starts turns at 10:00 with 10 minutes each, for as long as given, in a room with that many seats taken.
func play(t *testing.T, taken int, closeAt int64, ids ...string) *game {
	t.Helper()
	g := &game{site: newSite(t)}
	g.at(-10 * minutes)
	g.teacher = g.site.teacher(lin)
	g.path, g.chart = g.teacher.create(seatedLast(taken))
	g.take(g.teacher.ok("POST", g.path+"/turns", turnsFor(g.chart, 0, closeAt, 600, ids...)))
	g.at(0)
	return g
}

// seatedLast is a room of 3 × 2 with 10 students. The last ones sit in the last seats.
func seatedLast(taken int) obj {
	c := class(3, 2, 10, 0)
	for i := range taken {
		c["seats"].([]any)[5-i] = fmt.Sprintf("s%d", 10-i)
	}
	return c
}

func (g *game) take(answer map[string]any) {
	g.chart = answer["chart"].(map[string]any)
	g.round = answer["round"].(map[string]any)
	g.link = "/api/c/" + g.round["link"].(string)
}

func (g *game) refresh() { g.t.Helper(); g.take(g.teacher.ok("GET", g.path, nil)) }

func (g *game) student(id string) map[string]any {
	for _, s := range g.round["students"].([]any) {
		if s := s.(map[string]any); s["studentId"] == id {
			return s
		}
	}
	g.t.Fatal(id, "is not in the round")
	return nil
}
func (g *game) code(id string) string { return g.student(id)["code"].(string) }

func (g *game) status(id string) map[string]any {
	g.t.Helper()
	return g.browser().ok("POST", g.link+"/status", obj{"code": g.code(id)})
}

func (g *game) confirm(id string, row, col int) answer {
	return g.browser().send("POST", g.link+"/confirm", obj{"code": g.code(id), "row": row, "col": col})
}

func (g *game) expect(id, state string, period ...int64) map[string]any {
	g.t.Helper()
	s := g.status(id)
	if s["state"] != state {
		g.t.Fatalf("%s is %v, want %s", id, s["state"], state)
	}
	if len(period) == 2 && (s["start"] != float64(start+period[0]) || s["end"] != float64(start+period[1])) {
		g.t.Fatalf("%s: from %v to %v, want %v", id, s["start"].(float64)-float64(start), s["end"].(float64)-float64(start), period)
	}
	return s
}

func (g *game) seats() string {
	g.refresh()
	list := []string{}
	for _, id := range g.chart["seats"].([]any) {
		if id == nil {
			id = "-"
		}
		list = append(list, id.(string))
	}
	return strings.Join(list, " ")
}

func (g *game) expectSeats(want string) {
	g.t.Helper()
	if got := g.seats(); got != want {
		g.t.Errorf("seats: %s, want %s", got, want)
	}
}

func TestARoundFromStartToEnd(t *testing.T) {
	t.Parallel()
	g := play(t, 1, 60*minutes, "s2", "s4")
	if locked := g.chart["locked"].([]any); len(locked) != 1 || locked[0] != "s10" { // R10
		t.Error("locked:", locked)
	}
	code := regexp.MustCompile(`^[2-9A-HJ-NP-Za-km-z]{22}$`) // R62
	if !code.MatchString(g.code("s2")) || g.code("s2") == g.code("s4") || !regexp.MustCompile(`^/api/c/[2-9a-z]{12}$`).MatchString(g.link) {
		t.Error("codes or link:", g.code("s2"), g.link)
	}

	s := g.expect("s2", "choosing", 0, 600)
	if s["no"] != "A1016" { // R60
		t.Error("number:", s["no"])
	}
	taken, _ := json.Marshal(s["room"].(map[string]any)["taken"])
	if string(taken) != "[false,false,false,false,false,true]" { // R13
		t.Error("taken:", string(taken))
	}
	if s := g.expect("s4", "waiting", 600, 1200); s["room"] != nil { // R1, R40
		t.Error("seats are shown before the period")
	}
	if a := g.confirm("s4", 1, 1); a.status != 200 || a.body["state"] != "waiting" { // R4
		t.Error("s4 out of turn:", a.text)
	}
	if a := g.confirm("s2", 2, 3); a.errorCode() != "taken" || a.body["status"].(map[string]any)["state"] != "choosing" {
		t.Error("a taken seat:", a.text)
	}
	for _, seat := range [][2]int{{0, 1}, {3, 1}, {1, 4}, {1, 0}, {-1, 5}} {
		if a := g.confirm("s2", seat[0], seat[1]); a.errorCode() != "bad_seat" {
			t.Error("a seat outside the room:", seat, a.text)
		}
	}
	g.at(2 * minutes)
	if a := g.confirm("s2", 2, 2); a.body["state"] != "seated" {
		t.Error(a.text)
	}
	if a := g.confirm("s2", 1, 1); a.body["seat"].(map[string]any)["row"] != 2.0 { // R7, R46: the same seat again
		t.Error(a.text)
	}
	g.expectSeats("- - - - s2 s10")
	g.expect("s4", "waiting", 600, 1200) // R2: fixed, although s2 finished early
	g.at(12 * minutes)
	g.confirm("s4", 1, 3)
	g.expectSeats("- - s4 - s2 s10")
	if g.round["status"] != "ended" || g.round["endReason"] != "finished" { // R12
		t.Error(g.round)
	}
	if locked := g.chart["locked"].([]any); len(locked) != 3 {
		t.Error("locked:", locked)
	}
	g.expect("s2", "seated") // R40: until the closing time
	g.at(60 * minutes)
	g.expect("s2", "closed") // R35
	g.teacher.ok("PUT", g.path, edit(g.chart, nil))
}

func TestTooLate(t *testing.T) {
	t.Parallel()
	g := play(t, 0, 60*minutes, "s1", "s2")
	g.at(10*minutes + 1)
	if a := g.confirm("s1", 1, 1); a.body["state"] != "waiting" || a.body["misses"] != 1.0 { // R5
		t.Error(a.text)
	}
	g.expect("s1", "waiting", 20*minutes, 30*minutes)
	g.at(30 * minutes) // both missed once; s1 now for the second time
	g.expect("s1", "out")
	g.expect("s2", "choosing", 30*minutes, 40*minutes)
	g.at(59 * minutes)
	g.expect("s2", "out")
	if a := g.confirm("s2", 1, 1); a.body["state"] != "out" {
		t.Error(a.text)
	}
	g.expectSeats("- - - - - -")

	open := play(t, 0, 40*minutes, "s1", "s2")
	open.at(40*minutes - 1)
	open.teacher.ok("POST", open.path+"/turns/closing", obj{"closeAt": start + 90*minutes})
	open.refresh()
}

func TestAfterClosing(t *testing.T) { // R24
	t.Parallel()
	g := play(t, 0, 40*minutes, "s1", "s2")
	g.confirm("s1", 1, 1)
	g.at(41 * minutes)
	if a := g.confirm("s2", 1, 2); a.body["state"] != "closed" {
		t.Error(a.text)
	}
	g.expectSeats("s1 - - - - -")
	g.teacher.refused("POST", g.path+"/turns/closing", obj{"closeAt": start + 90*minutes}, http.StatusConflict, "turns_ended")
}

func TestOnlyTheCodeCounts(t *testing.T) {
	t.Parallel()
	g := play(t, 0, 60*minutes, "s1", "s2")
	code := g.code("s1")
	b := g.browser()
	b.refused("POST", g.link+"/confirm", obj{"code": "", "row": 1, "col": 1}, http.StatusForbidden, "wrong_code")
	b.refused("POST", g.link+"/confirm", obj{"code": "A1015", "row": 1, "col": 1}, http.StatusForbidden, "wrong_code")               // R39
	b.refused("POST", g.link+"/confirm", obj{"code": strings.ToLower(code), "row": 1, "col": 1}, http.StatusForbidden, "wrong_code") // R63
	// R23, R68: no other student and no time can be slipped in.
	for name, extra := range map[string]any{"studentId": "s2", "at": start, "now": start, "locked": []any{}} {
		b.refused("POST", g.link+"/confirm", obj{"code": code, "row": 1, "col": 1, name: extra}, http.StatusBadRequest, "bad_request")
	}
	g.expectSeats("- - - - - -")

	// R27: a student's code opens no teacher address, and a teacher's sign-in makes no difference here.
	refusedEverywhere(t, b, g.path, http.StatusUnauthorized, "signed_out")
	g.teacher.refused("POST", g.link+"/status", obj{}, http.StatusForbidden, "wrong_code")
	if s := g.teacher.ok("POST", g.link+"/status", obj{"code": code}); s["state"] != "choosing" {
		t.Error(s)
	}
	b.refused("POST", "/api/c/abcdefgh2345/status", obj{"code": code}, http.StatusNotFound, "not_found")
}

func TestNoAnswerNamesAnyone(t *testing.T) { // R13, R60
	t.Parallel()
	g := play(t, 2, 60*minutes, "s1", "s2", "s3")
	texts := []string{g.confirm("s1", 2, 3).text, g.confirm("s1", 1, 1).text}
	for _, id := range []string{"s1", "s2", "s3"} {
		texts = append(texts, g.browser().send("POST", g.link+"/status", obj{"code": g.code(id)}).text)
	}
	g.at(10 * minutes)
	texts = append(texts, g.browser().send("POST", g.link+"/status", obj{"code": g.code("s2")}).text)
	g.at(60 * minutes)
	texts = append(texts, g.browser().send("POST", g.link+"/status", obj{"code": g.code("s2")}).text)
	own := []string{"A1015", "A1015", "A1015", "A1016", "A1017", "A1016", "none"}
	for i, text := range texts {
		rest := strings.ReplaceAll(text, own[i], "")
		if strings.Contains(text, "Name") || strings.Contains(rest, "A10") || strings.Contains(rest, `"s`+"1") {
			t.Error("this answer says too much:", text)
		}
	}
}

func TestStolenCode(t *testing.T) { // R6, R43: s1's code was stolen; s3 is choosing when the teacher cancels
	t.Parallel()
	g := play(t, 0, 80*minutes, "s1", "s2", "s3", "s4")
	stolen := g.code("s1")
	g.confirm("s1", 1, 1)
	g.at(10 * minutes)
	g.confirm("s2", 1, 2)
	g.at(24 * minutes)
	g.expect("s3", "choosing")
	g.take(g.teacher.ok("POST", g.path+"/turns/cancel", obj{"studentId": "s1"}))
	g.expectSeats("- s2 - - - -")
	if locked := g.chart["locked"].([]any); len(locked) != 1 {
		t.Error("locked:", locked)
	}
	if g.code("s1") == stolen {
		t.Error("the code did not change")
	}
	g.browser().refused("POST", g.link+"/confirm", obj{"code": stolen, "row": 1, "col": 1}, http.StatusForbidden, "wrong_code")
	g.expect("s1", "choosing", 24*minutes, 34*minutes)
	g.expect("s3", "waiting", 34*minutes, 44*minutes)
	g.expect("s4", "waiting", 44*minutes, 54*minutes)
	if g.round["needsUntil"] != float64(start+84*minutes) { // R36
		t.Error("needs until:", g.round["needsUntil"])
	}
	g.teacher.refused("POST", g.path+"/turns/closing", obj{"closeAt": start + 80*minutes}, http.StatusConflict, "not_later")
	g.take(g.teacher.ok("POST", g.path+"/turns/closing", obj{"closeAt": start + 84*minutes}))
	g.teacher.refused("POST", g.path+"/turns/cancel", obj{"studentId": "s3"}, http.StatusConflict, "no_pick")
}

func TestAtTheSameMoment(t *testing.T) {
	for i := range 3 { // side by side, because the emulator needs seconds to sort out two transactions
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			g := play(t, 0, 80*minutes, "s1", "s2", "s3")
			// Two browsers with the same code confirm different seats: only one seat is taken.
			answers := make([]answer, 2)
			both := func(jobs ...func()) {
				var wait sync.WaitGroup
				for _, job := range jobs {
					wait.Go(job)
				}
				wait.Wait()
			}
			both(func() { answers[0] = g.confirm("s1", 1, 1) }, func() { answers[1] = g.confirm("s1", 1, 2) })
			seat := func(a answer) string { return fmt.Sprint(a.body["seat"]) }
			if answers[0].body["state"] != "seated" || seat(answers[0]) != seat(answers[1]) {
				t.Error("different answers:", answers[0].text, answers[1].text)
			}
			if got := g.seats(); strings.Count(got, "s1") != 1 {
				t.Error("seats:", got)
			}

			// s2 confirms while the teacher cancels s1's pick. Either order is fine, but not half of each.
			g.at(10 * minutes)
			both(func() { answers[0] = g.confirm("s2", 2, 1) },
				func() { g.teacher.ok("POST", g.path+"/turns/cancel", obj{"studentId": "s1"}) })
			g.refresh()
			if g.round["status"] != "running" {
				t.Fatal("the round ended with a student still waiting")
			}
			has := strings.Contains(g.seats(), "s2")
			if (answers[0].body["state"] == "seated") != has || (g.student("s2")["pick"] != nil) != has || strings.Contains(g.seats(), "s1") {
				t.Error("half done:", answers[0].text, g.seats())
			}
			if !has {
				g.expect("s2", "waiting", 20*minutes, 30*minutes)
			}
		})
	}
}

func TestTheTeacherCannotSaveWhileTurnsRun(t *testing.T) { // R42
	t.Parallel()
	g := play(t, 1, 60*minutes, "s1", "s2")
	a := g.teacher.refused("PUT", g.path, edit(g.chart, obj{"title": "x"}), http.StatusConflict, "turns_running")
	if a.body["round"] == nil {
		t.Error("the answer does not say what is going on")
	}
	g.teacher.refused("DELETE", g.path, nil, http.StatusConflict, "turns_running")
	g.teacher.refused("POST", g.path+"/turns", turnsFor(g.chart, 0, 60*minutes, 60, "s3"), http.StatusConflict, "turns_running")

	old := edit(g.chart, nil)
	g.confirm("s1", 1, 1)
	g.take(g.teacher.ok("POST", g.path+"/lock", old)) // ends the turns, and does not put the old copy back
	if g.round["endReason"] != "locked" || g.chart["allLocked"] != true {
		t.Error(g.round, g.chart)
	}
	g.expectSeats("s1 - - - - s10")
	g.expect("s2", "ended")

	// R11: locked, so no turns until the teacher unlocks. Locks on single seats stay (R55).
	g.teacher.refused("POST", g.path+"/turns", turnsFor(g.chart, 0, 60*minutes, 60, "s2"), http.StatusConflict, "cannot_start")
	in := turnsFor(g.chart, 0, 60*minutes, 60, "s2")
	if text := g.teacher.send("POST", g.path+"/turns/check", in).text; !strings.Contains(text, "all_locked") {
		t.Error(text)
	}
	chart := g.teacher.ok("POST", g.path+"/unlock", edit(g.chart, nil))["chart"].(map[string]any)
	if locked := chart["locked"].([]any); len(locked) != 2 {
		t.Error("locked:", locked)
	}
	old2 := g.link
	g.at(1 * minutes)
	g.take(g.teacher.ok("POST", g.path+"/turns", turnsFor(chart, 1*minutes, 60*minutes, 60, "s2"))) // Q10
	if g.link == old2 {
		t.Error("the link is the same as before") // C8
	}
}

func TestEndingEarly(t *testing.T) { // R44
	t.Parallel()
	g := play(t, 0, 60*minutes, "s1", "s2")
	g.confirm("s1", 1, 1)
	g.take(g.teacher.ok("POST", g.path+"/turns/end", nil))
	g.expectSeats("s1 - - - - -")
	g.expect("s1", "seated")
	g.expect("s2", "ended")
	g.teacher.refused("POST", g.path+"/turns/end", nil, http.StatusConflict, "turns_ended")
	g.teacher.refused("POST", g.path+"/turns/cancel", obj{"studentId": "s1"}, http.StatusConflict, "turns_ended")
}

func TestWhatKeepsTurnsFromStarting(t *testing.T) {
	t.Parallel()
	g := newSite(t)
	b := g.teacher(lin)
	path, chart := b.create(seatedLast(4)) // 2 of 6 seats are empty
	try := func(in obj) string {
		t.Helper()
		check := b.ok("POST", path+"/turns/check", in)["problems"]
		a := b.refused("POST", path+"/turns", in, http.StatusConflict, "cannot_start")
		if fmt.Sprint(check) != fmt.Sprint(a.body["problems"]) {
			t.Error("checking and starting disagree:", check, a.text)
		}
		return fmt.Sprint(check)
	}
	for name, test := range map[string]struct {
		in   obj
		want string
	}{
		"one seat missing": {turnsFor(chart, 0, 60*minutes, 600, "s1", "s2", "s3"), "[map[code:seats_missing n:1]]"},                                  // R38
		"too short":        {turnsFor(chart, 0, 40*minutes-1, 600, "s1", "s2"), fmt.Sprintf("[map[code:too_short n:%v]]", float64(start+40*minutes))}, // R34
		"nobody":           {turnsFor(chart, 0, 60*minutes, 600), "[map[code:no_students]]"},
		"already seated":   {turnsFor(chart, 0, 60*minutes, 600, "s10"), "[map[code:seated_student]]"}, // R37
		"twice":            {turnsFor(chart, 0, 60*minutes, 600, "s1", "s1"), "[map[code:unknown_student]]"},
		"in the past":      {turnsFor(chart, -1, 60*minutes, 600, "s1"), "[map[code:open_past]]"},
		"59 seconds":       {turnsFor(chart, 0, 60*minutes, 59, "s1"), "[map[code:limit]]"},
		"over 7 days":      {turnsFor(chart, 0, 60*day, 7*day+1, "s1"), "[map[code:limit]]"},
		"in 200 years":     {turnsFor(chart, 0, 200*365*day, 600, "s1"), "[map[code:too_far]]"},
	} {
		if got := try(test.in); got != test.want {
			t.Errorf("%s: %s, want %s", name, got, test.want)
		}
	}
	b.refused("POST", path+"/turns", turnsFor(edit(chart, obj{"revision": 0}), 0, 60*minutes, 600, "s1"), http.StatusConflict, "stale")

	// The example with 18:00 and 2 hours each: student 4 would start at midnight.
	check := b.ok("POST", path+"/turns/check", turnsFor(chart, 8*hour, 100*hour, 2*hour, "s1", "s2", "s3", "s4"))
	fourth := check["periods"].([]any)[3].(map[string]any)
	if fourth["start"] != float64(start+14*hour) || check["needsUntil"] != float64(start+24*hour) {
		t.Error(check)
	}
	// Unsaved changes are saved with the start (R32).
	answer := b.ok("POST", path+"/turns", turnsFor(edit(chart, obj{"title": "new"}), 0, 40*minutes, 600, "s1", "s2"))
	if answer["chart"].(map[string]any)["title"] != "new" {
		t.Error("not saved")
	}
}

func TestWrongCodes(t *testing.T) { // R41
	t.Parallel()
	g := play(t, 0, 60*minutes, "s1", "s2")
	b, other := g.browser(), g.browser()
	wrong, right := obj{"code": newID()}, obj{"code": g.code("s1")}
	for range 4 {
		b.refused("POST", g.link+"/status", wrong, http.StatusForbidden, "wrong_code")
	}
	b.ok("POST", g.link+"/status", right) // the count starts again
	for range 4 {
		b.refused("POST", g.link+"/status", wrong, http.StatusForbidden, "wrong_code")
	}
	a := b.refused("POST", g.link+"/status", wrong, http.StatusTooManyRequests, "wait")
	if a.body["seconds"] != 30.0 {
		t.Error(a.text)
	}
	g.at(29)
	b.refused("POST", g.link+"/confirm", obj{"code": g.code("s1"), "row": 1, "col": 1}, http.StatusTooManyRequests, "wait")
	other.ok("POST", g.link+"/status", right) // nobody else is held up
	g.at(30)
	b.ok("POST", g.link+"/status", right)
}

func TestUnknownLinksAreLimited(t *testing.T) {
	t.Parallel()
	g := play(t, 0, 60*minutes, "s1")
	g.status("s1") // this link has been seen working
	last := ""
	for range lostLinks + 1 {
		last = g.browser().send("POST", "/api/c/"+newLink()+"/status", obj{"code": ""}).errorCode()
	}
	if last != "busy" {
		t.Error("the last lookup:", last)
	}
	g.expect("s1", "choosing")
	g.at(1)
	g.browser().refused("POST", "/api/c/"+newLink()+"/status", obj{"code": ""}, http.StatusNotFound, "not_found")
}

func TestServerStops(t *testing.T) { // R66
	t.Parallel()
	for name, test := range map[string]struct{ from, to, period int64 }{
		"10 seconds": {12 * minutes, 12*minutes + 10, 10 * minutes},
		"1 minute":   {12 * minutes, 13 * minutes, 10 * minutes},
		"5 minutes":  {12 * minutes, 17 * minutes, 17 * minutes},
		"20 minutes": {12 * minutes, 32 * minutes, 32 * minutes},
	} {
		g := play(t, 0, 300*minutes, "s1", "s2", "s3")
		g.confirm("s1", 1, 1)
		g.stopped(test.from, test.to)
		s := g.browser().ok("POST", g.link+"/status", obj{"code": g.code("s2")})
		if s["state"] != "choosing" || s["start"] != float64(start+test.period) || s["misses"] != 0.0 {
			t.Errorf("%s: %v", name, s)
		}
		g.expect("s3", "waiting", test.period+10*minutes, test.period+20*minutes)
		g.expectSeats("s1 - - - - -") // R47
	}
}

func TestAStopIsCountedOnce(t *testing.T) {
	t.Parallel()
	g := play(t, 0, 300*minutes, "s1", "s2")
	g.stopped(5*minutes, 10*minutes)
	ctx := context.Background()
	// The new server stops again before it could record that it is back.
	stop := func() {
		if err := g.eachRunning(ctx, func(r *Round) { r.Stopped(start+5*minutes, g.now().Unix()) }); err != nil {
			t.Fatal(err)
		}
	}
	stop()
	g.seconds.Add(20)
	stop()
	g.expect("s1", "choosing", 10*minutes, 20*minutes)
	g.at(15 * minutes)
	g.beat(ctx, g.now().Unix())
	g.expect("s1", "choosing", 10*minutes, 20*minutes)
}

func TestUnreachableDatabaseCountsAsAStop(t *testing.T) {
	t.Parallel()
	g := play(t, 0, 300*minutes, "s1", "s2")
	g.at(5 * minutes)
	g.seconds.Store(start + 9*minutes) // no heartbeat got through meanwhile, but the server kept running
	g.expect("s1", "choosing", 9*minutes, 19*minutes)
}

func TestTurnsGoOnWithoutAnyPage(t *testing.T) { // R45
	t.Parallel()
	g := play(t, 0, 40*minutes, "s1", "s2")
	for minute := range int64(41) {
		g.at(minute * minutes)
		if err := g.settleAll(context.Background(), g.now().Unix()); err != nil {
			t.Fatal(err)
		}
	}
	doc, err := g.roundRef(strings.TrimPrefix(g.link, "/api/c/")).Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if doc.Data()["status"] != "ended" || doc.Data()["endReason"] != "finished" {
		t.Error(doc.Data())
	}
}

func TestRemovingTheTeacherEndsTurns(t *testing.T) { // R52
	t.Parallel()
	g := play(t, 0, 60*minutes, "s1", "s2")
	g.confirm("s1", 1, 1)
	boss := g.site.teacher(admin)
	boss.ok("DELETE", "/api/teachers", obj{"email": lin})
	g.expect("s1", "seated")
	g.expect("s2", "ended")
	g.teacher = g.site.teacher(lin)
	g.expectSeats("s1 - - - - -")
	if g.round["endReason"] != "teacher_removed" {
		t.Error(g.round)
	}
}

func TestOldRoundsAreCleanedUp(t *testing.T) {
	t.Parallel()
	g := play(t, 0, 60*minutes, "s1", "s2")
	code := g.code("s1")
	ask := func() answer { return g.browser().send("POST", g.link+"/status", obj{"code": code}) }
	clean := func() {
		t.Helper()
		if err := g.clean(context.Background(), g.now().Unix()); err != nil {
			t.Fatal(err)
		}
	}
	g.at(60 * minutes)
	clean()
	g.teacher = g.site.teacher(lin)
	g.refresh()
	if g.code("s1") != "" || g.round["status"] != "ended" {
		t.Error("codes are still stored:", g.round)
	}
	if a := ask(); a.body["state"] != "closed" {
		t.Error(a.text)
	}
	g.at(60*minutes + keepDeleted)
	clean()
	if a := ask(); a.errorCode() != "not_found" {
		t.Error(a.text)
	}
	g.teacher = g.site.teacher(lin)
	if answer := g.teacher.ok("GET", g.path, nil); answer["round"] != nil { // the chart itself stays
		t.Error(answer["round"])
	}
}

func TestDeletingAChartDeletesItsRounds(t *testing.T) {
	t.Parallel()
	g := play(t, 0, 2*keepDeleted, "s1")
	g.teacher.ok("POST", g.path+"/turns/end", nil)
	g.teacher.ok("DELETE", g.path, nil)
	g.later(keepDeleted)
	if err := g.clean(context.Background(), g.now().Unix()); err != nil {
		t.Fatal(err)
	}
	if n := g.count("rounds") + g.count("charts"); n != 0 {
		t.Error("documents left:", n)
	}
}

func TestLinksAreEvenlyRandom(t *testing.T) {
	const n = 31_000
	counts := [linkLength]map[byte]int{}
	for i := range counts {
		counts[i] = map[byte]int{}
	}
	for range n {
		link := newLink()
		if !validLink(link) {
			t.Fatal(link)
		}
		for i := range counts {
			counts[i][link[i]]++
		}
	}
	for i, count := range counts {
		for _, letter := range linkAlphabet {
			if c := count[byte(letter)]; c < 800 || c > 1200 { // 1000 on average, 32 standard deviation
				t.Errorf("place %d: %c appears %d times", i, letter, c)
			}
		}
	}
}
