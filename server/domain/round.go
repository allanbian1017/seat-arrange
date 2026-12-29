package domain

import (
	"context"

	"seats/domain/turns"
)

// Round is one round of student turns.
type Round struct {
	turns.Round

	Link    string // the last part of the class link
	ChartID string
	Owner   string
}

// RoundRef says which round a teacher means. A page may still show one that is over, while the
// chart already has the next.
type RoundRef struct {
	ChartID string
	Link    string
}

// PickRef says which pick a teacher means. The code tells it from a later one by the same student,
// who gets a new code whenever a pick is cancelled.
type PickRef struct {
	StudentID string
	Code      string
}

// Plan is what a teacher fills in to start turns.
type Plan struct {
	Chart        SavedChart `json:"chart"`
	Students     []string   `json:"students"` // ids, in the order they choose
	OpenAt       int64      `json:"openAt"`
	CloseAt      int64      `json:"closeAt"`
	LimitSeconds int64      `json:"limitSeconds"`
}

// Obstacle is one reason why turns cannot start. The page explains it with the number given.
type Obstacle struct {
	Code string `json:"code"`
	N    int64  `json:"n,omitempty"`
}

// PlanCheck is what would happen if turns started from a plan.
type PlanCheck struct {
	Round     turns.Round // with every student's period
	Obstacles []Obstacle  // what keeps the turns from starting
	Now       int64
}

// RoundUsecase is the teacher's side of student turns. For someone else's chart, every function
// answers ErrNotFound.
type RoundUsecase interface {
	// Check works out every student's period before anything is shared, and what keeps turns
	// from starting.
	Check(ctx context.Context, by Caller, chartID string, in *Plan) (*PlanCheck, error)
	// Start saves the chart, locks everyone who has a seat, and makes the link and the codes.
	Start(ctx context.Context, by Caller, chartID string, in *Plan) (*ChartState, error)
	// CancelPick frees a seat that someone else took with a student's code. The student gets a new
	// code.
	CancelPick(ctx context.Context, by Caller, in RoundRef, pick PickRef) (*ChartState, error)
	// SetClosing only accepts a later closing time.
	SetClosing(ctx context.Context, by Caller, in RoundRef, closeAt int64) (*ChartState, error)
	End(ctx context.Context, by Caller, in RoundRef) (*ChartState, error)
}
