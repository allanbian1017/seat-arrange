package domain

import (
	"context"

	"seats/domain/turns"
)

// Round is one round of student turns.
type Round struct {
	turns.Round

	Link          string `firestore:"-"` // the document name, and the last part of the class link
	ChartID       string `firestore:"chartId"`
	Owner         string `firestore:"owner"`
	CodesDeleteAt *int64 `firestore:"codesDeleteAt"` // when it closes; nil once the codes are gone
	DeleteAt      int64  `firestore:"deleteAt"`      // until then, an old link says "closed"
}

// SetClosing sets the closing time and everything that follows from it.
func (r *Round) SetClosing(at int64) {
	r.CloseAt, r.CodesDeleteAt, r.DeleteAt = at, new(at), at+KeepDeleted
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

// RoundUsecase is the teacher's side of student turns. For someone else's chart, every function
// answers ErrNotFound.
type RoundUsecase interface {
	// Check works out every student's period before anything is shared, and what keeps turns
	// from starting.
	Check(
		ctx context.Context,
		by Caller,
		chartID string,
		in *Plan,
	) (turns.Round, []Obstacle, error)
	// Start saves the chart, locks everyone who has a seat, and makes the link and the codes.
	Start(ctx context.Context, by Caller, chartID string, in *Plan) (*ChartState, error)
	// CancelPick frees a seat that someone else took with a student's code. The student gets a new
	// code.
	CancelPick(ctx context.Context, by Caller, chartID, studentID string) (*ChartState, error)
	// SetClosing only accepts a later closing time.
	SetClosing(ctx context.Context, by Caller, chartID string, closeAt int64) (*ChartState, error)
	End(ctx context.Context, by Caller, chartID string) (*ChartState, error)
}
