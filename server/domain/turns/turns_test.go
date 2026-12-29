package turns

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
)

// Times in these tests are minutes after 10:00.
const ten = int64(1799632800)

func at(minutes float64) int64 { return ten + int64(minutes*60) }

func round(students int, limit, closes float64) *Round {
	list := make([]Student, students)
	for i := range list {
		list[i] = Student{StudentID: fmt.Sprint("s", i+1), Code: fmt.Sprint("code", i+1)}
	}
	r := New(list, at(0), at(closes), int64(limit*60), at(-60))
	return &r
}

func expectPeriod(t *testing.T, r *Round, id string, from, to float64) {
	t.Helper()
	start, end, ok := r.Period(id)
	if !ok || start != at(from) || end != at(to) {
		t.Errorf(
			"%s: %v to %v (%v), want %v to %v",
			id,
			float64(start-ten)/60,
			float64(end-ten)/60,
			ok,
			from,
			to,
		)
	}
}

func expectChoosing(t *testing.T, r *Round, now float64, want string) {
	t.Helper()
	r.Settle(at(now))
	if got := r.Choosing(at(now)); got != want {
		t.Errorf("at %v: %q is choosing, want %q", now, got, want)
	}
}

func TestFixedPeriods(t *testing.T) { // R2, and the example with 5 students
	r := round(5, 10, 100)
	if r.NeedsUntil() != at(100) { // 11:40
		t.Error("needs until", r.NeedsUntil())
	}
	expectChoosing(t, r, -1, "")
	expectChoosing(t, r, 0, "s1")
	r.Confirm("s1", 1, 1, at(2))
	expectChoosing(t, r, 2, "") // s2 waits, although s1 finished early
	expectChoosing(t, r, 10, "s2")
	expectPeriod(t, r, "s2", 10, 20)
	expectChoosing(t, r, 19.99, "s2")
	expectChoosing(t, r, 20, "s3")
}

// R5: s1 misses 10:00 to 10:10; the second period is 10:50 to 11:00.
func TestMissedPeriod(t *testing.T) {
	r := round(5, 10, 100)
	r.Settle(at(10) + 1)
	if r.Find("s1").Misses != 1 {
		t.Error("the miss was not counted")
	}
	expectChoosing(t, r, 15, "s2")
	expectPeriod(t, r, "s1", 50, 60)
	for i, id := range []string{"s2", "s3", "s4", "s5"} {
		expectChoosing(t, r, float64(10*(i+1)), id)
		r.Confirm(id, 1, i+1, at(float64(10*(i+1))))
	}
	expectChoosing(t, r, 45, "")
	expectChoosing(t, r, 55, "s1")
	r.Settle(at(60)) // the second miss: out, and nobody is left (R12)
	if r.IsRunning() || r.EndReason != Finished || r.Find("s1").Misses != 2 {
		t.Errorf("%+v", r)
	}
}

func TestOneStudentAlone(t *testing.T) {
	r := round(1, 10, 20)
	expectChoosing(t, r, 10, "s1") // the second period follows at once
	expectPeriod(t, r, "s1", 10, 20)
	r.Confirm("s1", 1, 1, at(12))
	if r.IsRunning() {
		t.Error("still running with nobody left")
	}
}

func TestClosing(t *testing.T) { // R35
	r := round(2, 10, 40)
	r.CloseAt = at(15)
	expectChoosing(t, r, 14.9, "s2")
	expectChoosing(t, r, 15, "")
	if r.IsRunning() || r.EndReason != Closed {
		t.Errorf("%+v", r)
	}
}

// R43: s1's code was stolen; s3 is choosing when the teacher cancels.
func TestCancelledPick(t *testing.T) {
	r := round(4, 10, 80)
	r.Confirm("s1", 1, 1, at(0))
	r.Settle(at(10))
	r.Confirm("s2", 1, 2, at(11))
	expectChoosing(t, r, 24, "s3")
	r.Cancel("s1", "new", at(24))
	expectChoosing(t, r, 24, "s1")
	expectPeriod(t, r, "s1", 24, 34)
	expectPeriod(t, r, "s3", 34, 44)
	expectPeriod(t, r, "s4", 44, 54)
	if r.Tail != at(54) || r.NeedsUntil() != at(84) { // R36: more than the 80 there are
		t.Error("tail", r.Tail, "needs", r.NeedsUntil())
	}
	if s := r.Find("s1"); s.Code != "new" || s.Pick != nil {
		t.Errorf("%+v", s)
	}
	if r.Find("s2").Pick == nil {
		t.Error("another student's seat was lost") // R6
	}
}

// Nobody is interrupted, so others move only as far as needed.
func TestCancelledPickBetweenPeriods(t *testing.T) {
	r := round(3, 10, 60)
	r.Confirm("s1", 1, 1, at(1))
	r.Settle(at(4))
	r.Cancel("s1", "new", at(4))
	expectPeriod(t, r, "s1", 4, 14)
	expectPeriod(t, r, "s2", 14, 24)
	expectPeriod(t, r, "s3", 24, 34)
}

func TestServerStops(t *testing.T) { // R66
	r := round(3, 10, 120)
	r.Stopped(at(12), at(12)+10) // a restart of 10 seconds
	expectPeriod(t, r, "s2", 10, 20)
	r.Stopped(at(13), at(14)) // exactly 1 minute
	expectPeriod(t, r, "s2", 10, 20)

	r.Stopped(at(15), at(20))
	for range 2 { // the same stop again
		expectChoosing(t, r, 20, "s2")
		expectPeriod(t, r, "s2", 20, 30)
		expectPeriod(t, r, "s3", 30, 40)
		expectPeriod(t, r, "s1", 40, 50) // missed the first period before the stop
		r.Stopped(at(15), at(20)+30)
	}
}

func TestLongStop(t *testing.T) { // 20 minutes: nobody loses a chance they did not have
	r := round(3, 10, 120)
	r.Stopped(at(-5), at(25))
	expectPeriod(t, r, "s1", 25, 35)
	for _, s := range r.Students {
		if s.Misses != 0 {
			t.Error(s.StudentID, "was counted as missing")
		}
	}
	before := round(3, 10, 120)
	before.Stopped(at(-50), at(-10)) // over before the opening
	expectPeriod(t, before, "s1", 0, 10)

	past := round(3, 10, 60)
	past.Stopped(at(5), at(70)) // over after the closing time
	if past.IsRunning() || past.EndReason != Closed || past.Find("s1").Misses != 0 {
		t.Errorf("%+v", past)
	}
}

func TestStopBetweenPeriods(t *testing.T) {
	r := round(3, 10, 120)
	r.Confirm("s1", 1, 1, at(2))
	r.Stopped(at(5), at(12))
	expectPeriod(t, r, "s2", 12, 22) // would have started at 10:10
	expectPeriod(t, r, "s3", 22, 32)
}

func check(r *Round) error {
	place := map[string]int{}
	end := int64(0)
	for _, w := range r.Queue {
		place[w.StudentID]++
		if w.StartAt < end {
			return fmt.Errorf(
				"%s starts at %d, before the last period ends at %d",
				w.StudentID,
				w.StartAt,
				end,
			)
		}
		end = w.StartAt + r.LimitSeconds
	}
	if r.IsRunning() && (len(r.Queue) == 0 || r.Tail < end) {
		return fmt.Errorf("running with queue %v and tail %d", r.Queue, r.Tail)
	}
	for _, s := range r.Students {
		waits := r.IsRunning() && s.Pick == nil && s.Misses < chances
		if (place[s.StudentID] == 1) != waits || place[s.StudentID] > 1 || s.Misses > chances {
			return fmt.Errorf("%+v has %d periods", s, place[s.StudentID])
		}
	}
	return nil
}

func (r *Round) copy() *Round {
	c := *r
	c.Students = slices.Clone(r.Students)
	return &c
}

func TestRandomRounds(t *testing.T) {
	rounds := 100_000
	if testing.Short() {
		rounds = 5_000
	}
	for seed := range uint64(rounds) {
		rnd := rand.New(rand.NewPCG(seed, 1))
		r := round(1+rnd.IntN(6), float64(1+rnd.IntN(10)), 1000)
		r.CloseAt = r.NeedsUntil() + int64(rnd.IntN(3600))
		now := ten - 100
		for step := 0; r.IsRunning() && step < 60; step++ {
			from := now
			now += int64(rnd.IntN(int(r.LimitSeconds)))
			if rnd.IntN(12) == 0 {
				r.Settle(from)
				now += int64(rnd.IntN(3000))
				choosing, misses := r.Choosing(from), 0
				if choosing != "" {
					misses = r.Find(choosing).Misses
				}
				r.Stopped(from, now)
				if now-from > ShortStop && r.IsRunning() && choosing != "" {
					if start, _, _ := r.Period(
						choosing,
					); start != now ||
						r.Find(choosing).Misses != misses {
						t.Fatalf("seed %d: the interrupted student got no full period", seed)
					}
				}
			} else {
				// One big step and two small ones have to agree.
				other := r.copy()
				other.Settle(from + (now-from)/2)
				other.Settle(now)
				r.Settle(now)
				if !r.IsRunning() {
					other.SettledAt = r.SettledAt // nothing is settled any more after the end
				}
				if !reflect.DeepEqual(r, other) {
					t.Fatalf("seed %d: settling in steps differs:\n%+v\n%+v", seed, r, other)
				}
			}
			if id := r.Choosing(now); id != "" && rnd.IntN(3) == 0 {
				r.Confirm(id, 1, 1, now)
			} else if s := &r.Students[rnd.IntN(len(r.Students))]; r.IsRunning() &&
				s.Pick != nil && rnd.IntN(3) == 0 {
				r.Cancel(s.StudentID, "new", now)
				if r.Choosing(now) != s.StudentID {
					t.Fatalf("seed %d: the real student cannot choose at once", seed)
				}
			}
			if err := check(r); err != nil {
				t.Fatalf("seed %d, step %d: %v", seed, step, err)
			}
		}
	}
}
