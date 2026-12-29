package domain

import (
	"context"
	"strconv"

	"seats/domain/turns"
)

// Visit is one request to a class link.
type Visit struct {
	Browser string // a random name from a cookie
	Link    string
	Code    string
}

// TurnState says where a student stands. Pages use its word. It is worked out for every answer and
// never stored, so nothing reads the word back.
type TurnState int

// Where a student can stand.
const (
	TurnWaiting  TurnState = iota + 1 // the student's period is still to come
	TurnChoosing                      // it is the student's period
	TurnSeated                        // the student has a seat
	TurnOut                           // the student missed every period
	TurnEnded                         // the turns ended before the student had a seat
	TurnClosed                        // the closing time has passed
)

func (s TurnState) String() string {
	switch s {
	case TurnWaiting:
		return "waiting"
	case TurnChoosing:
		return "choosing"
	case TurnSeated:
		return "seated"
	case TurnOut:
		return "out"
	case TurnEnded:
		return "ended"
	case TurnClosed:
		return "closed"
	}
	return "TurnState(" + strconv.Itoa(int(s)) + ")"
}

// Turn is where a student stands. It never holds anything about another student.
type Turn struct {
	State   TurnState
	Now     int64
	CloseAt int64
	Student *turns.Student // nil once the closing time has passed, whatever the code
	StartAt int64          // of the next or current period; 0 if there is none
	EndAt   int64
	Room    *Chart // only during the student's own period
}

// StudentTurnUsecase is the students' side of turns. A visit holds a code: the student comes from
// the code, and the time from the server's own clock (R23, R68). Nothing here knows who is signed
// in as a teacher (R27).
type StudentTurnUsecase interface {
	Status(ctx context.Context, v Visit) (*Turn, error)
	// Confirm gives the student the seat, if it is their period and the seat is empty. A student
	// who already has a seat gets that one as the answer, so confirming twice does no harm (R46).
	Confirm(ctx context.Context, v Visit, row, col int) (*Turn, error)
}
