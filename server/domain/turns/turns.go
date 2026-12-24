// Package turns decides whose period it is in a round of student turns. It knows no clock and no
// database: every function is told what time it is. See
// docs/adr/0006-turns-worked-out-from-the-clock.md.
package turns

import "slices"

// The two states of a round.
const (
	Running = "running"
	Ended   = "ended"
)

// Why a round ended.
const (
	Finished       = "finished"        // nobody is left to choose
	Closed         = "closed"          // the closing time came
	ByTeacher      = "teacher"         // the teacher ended it early
	Locked         = "locked"          // the teacher locked all seats
	TeacherRemoved = "teacher_removed" // the admin removed the teacher
)

// How long each student's period may be, in seconds.
const (
	MinLimit = 60
	MaxLimit = 7 * 24 * 60 * 60
)

// Limits that nobody can set.
const (
	// ShortStop is how long the server may stop without changing any period.
	ShortStop = 60
	// A student who misses this many periods can no longer choose.
	chances = 2
)

// Round is one round of student turns. Times are UNIX timestamps in seconds. A period includes its
// first second and not its last, so the next one can start right there.
type Round struct {
	Status       string    `firestore:"status"`
	EndReason    *string   `firestore:"endReason"`
	OpenAt       int64     `firestore:"openAt"`
	CloseAt      int64     `firestore:"closeAt"`
	LimitSeconds int64     `firestore:"limitSeconds"`
	Students     []Student `firestore:"students"` // in the order the teacher chose
	Queue        []Waiting `firestore:"queue"`    // who still waits or is choosing, earliest first
	Tail         int64     `firestore:"tail"`     // when the last planned period ends
	SettledAt    int64     `firestore:"settledAt"`
}

// Student is one of those who choose in this round.
type Student struct {
	StudentID string `firestore:"studentId"`
	No        string `firestore:"no"` // copied from the chart, to show students their own number
	Code      string `firestore:"code"`
	Misses    int    `firestore:"misses"`
	Pick      *Pick  `firestore:"pick"`
}

// Pick is a confirmed seat. Rows and columns are counted from 1, as people see them.
type Pick struct {
	Row int   `firestore:"row" json:"row"`
	Col int   `firestore:"col" json:"col"`
	At  int64 `firestore:"at"  json:"at"`
}

// Waiting is a place in the queue.
type Waiting struct {
	StudentID string `firestore:"studentId"`
	Start     int64  `firestore:"start"`
}

// New plans one period per student, back to back from the opening time.
func New(students []Student, openAt, closeAt, limit, now int64) Round {
	r := Round{
		Status: Running, OpenAt: openAt, CloseAt: closeAt, LimitSeconds: limit,
		Students: students, Tail: openAt, SettledAt: now,
	}
	for _, s := range students {
		r.append(s.StudentID)
	}
	return r
}

func (r *Round) append(id string) {
	r.Queue = append(r.Queue, Waiting{id, r.Tail})
	r.Tail += r.LimitSeconds
}

func (r *Round) IsRunning() bool { return r.Status == Running }

// Find returns the student with this id, or nil.
func (r *Round) Find(id string) *Student {
	for i := range r.Students {
		if r.Students[i].StudentID == id {
			return &r.Students[i]
		}
	}
	return nil
}

// Settle works out everything that has happened up to now. Doing it again, or in several steps,
// gives the same result.
func (r *Round) Settle(now int64) {
	now = max(now, r.SettledAt)
	if !r.IsRunning() {
		return
	}
	r.SettledAt = now
	until := min(now, r.CloseAt)
	for len(r.Queue) > 0 && r.Queue[0].Start+r.LimitSeconds <= until {
		s := r.Find(r.Queue[0].StudentID)
		r.Queue = slices.Delete(slices.Clone(r.Queue), 0, 1)
		if s.Misses++; s.Misses < chances {
			r.append(s.StudentID)
		}
	}
	if len(r.Queue) == 0 {
		r.End(Finished)
	} else if now >= r.CloseAt {
		r.End(Closed)
	}
}

// End stops the round. Confirmed seats stay.
func (r *Round) End(reason string) {
	if r.IsRunning() {
		r.Status, r.EndReason, r.Queue = Ended, &reason, []Waiting{}
	}
}

// moveBack makes sure nobody's period starts before this moment. If the first one has to move,
// everyone moves by the same amount, and an interrupted student starts again with a full period.
func (r *Round) moveBack(to int64) {
	if len(r.Queue) == 0 || r.Queue[0].Start >= to {
		return
	}
	by := to - r.Queue[0].Start
	r.Queue = slices.Clone(r.Queue)
	for i := range r.Queue {
		r.Queue[i].Start += by
	}
	r.Tail += by
}

// Stopped takes a stop of the server into account. What happened before it is settled first. A
// repeated call for the same stop changes nothing, because SettledAt is then already at its end.
func (r *Round) Stopped(from, to int64) {
	from = max(from, r.SettledAt)
	if to-from > ShortStop {
		r.Settle(from)
		if r.IsRunning() {
			r.moveBack(to)
		}
	}
	r.Settle(to)
}

// Choosing returns the id of the student whose period it is, or "". The round must be settled.
func (r *Round) Choosing(now int64) string {
	if r.IsRunning() && len(r.Queue) > 0 && r.Queue[0].Start <= now && now < r.CloseAt {
		return r.Queue[0].StudentID
	}
	return ""
}

// Period returns the next or current period of a student who still waits.
func (r *Round) Period(id string) (start, end int64, ok bool) {
	for _, w := range r.Queue {
		if w.StudentID == id {
			return w.Start, w.Start + r.LimitSeconds, true
		}
	}
	return 0, 0, false
}

// Confirm records the seat of the student whose period it is. The round must be settled.
func (r *Round) Confirm(id string, row, col int, now int64) {
	r.Find(id).Pick = &Pick{row, col, now}
	r.Queue = slices.DeleteFunc(
		slices.Clone(r.Queue),
		func(w Waiting) bool { return w.StudentID == id },
	)
	if len(r.Queue) == 0 {
		r.End(Finished)
	}
}

// Cancel takes back a pick that someone else made with a student's code. The real student gets a
// new code and chooses now; everyone else moves back as far as needed. The round must be running
// and settled.
func (r *Round) Cancel(id, newCode string, now int64) {
	s := r.Find(id)
	s.Pick, s.Code = nil, newCode
	r.moveBack(now + r.LimitSeconds)
	r.Queue = slices.Insert(slices.Clone(r.Queue), 0, Waiting{id, now})
}

// NeedsUntil is the closing time that leaves every waiting student all the chances they have left.
func (r *Round) NeedsUntil() int64 {
	until := r.Tail
	for _, w := range r.Queue {
		until += int64(chances-1-r.Find(w.StudentID).Misses) * r.LimitSeconds
	}
	return until
}
