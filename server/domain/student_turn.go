package domain

import (
	"context"

	"seats/domain/turns"
)

// Visit is one request to a class link.
type Visit struct {
	Browser string // a random name from a cookie
	Link    string
	Code    string
	Now     int64
}

// Turn is where a student stands. It never holds anything about another student.
type Turn struct {
	State   string // waiting, choosing, seated, out, ended or closed
	Now     int64
	CloseAt int64
	Student *turns.Student // nil once the closing time has passed, whatever the code
	Start   int64          // of the next or current period; 0 if there is none
	End     int64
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
