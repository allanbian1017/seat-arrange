package turns

import (
	"fmt"
	"strconv"
)

// Status says whether a round still runs. The database and the pages use its word.
type Status int

// The two states of a round.
const (
	Running Status = iota + 1
	Ended
)

func (s Status) String() string {
	switch s {
	case Running:
		return "running"
	case Ended:
		return "ended"
	}
	return "Status(" + strconv.Itoa(int(s)) + ")"
}

// ParseStatus finds the Status with this word.
func ParseStatus(word string) (Status, error) {
	return parse(word, Running, Ended)
}

// EndReason says why a round ended. The database and the pages use its word.
type EndReason int

// Why a round ended.
const (
	NotEnded       EndReason = iota // the round still runs, so there is no word for it
	Finished                        // nobody is left to choose
	Closed                          // the closing time came
	ByTeacher                       // the teacher ended it early
	Locked                          // the teacher locked all seats
	TeacherRemoved                  // the admin removed the teacher
)

func (r EndReason) String() string {
	switch r {
	case NotEnded:
		return ""
	case Finished:
		return "finished"
	case Closed:
		return "closed"
	case ByTeacher:
		return "teacher"
	case Locked:
		return "locked"
	case TeacherRemoved:
		return "teacher_removed"
	}
	return "EndReason(" + strconv.Itoa(int(r)) + ")"
}

// ParseEndReason finds the EndReason with this word.
func ParseEndReason(word string) (EndReason, error) {
	return parse(word, NotEnded, Finished, Closed, ByTeacher, Locked, TeacherRemoved)
}

func parse[T fmt.Stringer](word string, known ...T) (T, error) {
	for _, value := range known {
		if value.String() == word {
			return value, nil
		}
	}
	var none T
	return none, fmt.Errorf("%q is no %T", word, none)
}
