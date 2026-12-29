package repo

import (
	"fmt"

	"seats/domain"
	"seats/domain/turns"
)

// roundModel is a round as the database holds it. The last part of its link is the document name,
// and its enums are words.
type roundModel struct {
	ChartID      string             `firestore:"chartId"`
	Owner        string             `firestore:"owner"`
	Status       string             `firestore:"status"`
	EndReason    *string            `firestore:"endReason"` // null while the round runs
	OpenAt       int64              `firestore:"openAt"`
	CloseAt      int64              `firestore:"closeAt"`
	LimitSeconds int64              `firestore:"limitSeconds"`
	Students     []turnStudentModel `firestore:"students"`
	Queue        []waitingModel     `firestore:"queue"`
	Tail         int64              `firestore:"tail"`
}

type turnStudentModel struct {
	StudentID string     `firestore:"studentId"`
	No        string     `firestore:"no"`
	Code      string     `firestore:"code"`
	Misses    int        `firestore:"misses"`
	Pick      *pickModel `firestore:"pick"`
}

type pickModel struct {
	Row int   `firestore:"row"`
	Col int   `firestore:"col"`
	At  int64 `firestore:"at"`
}

type waitingModel struct {
	StudentID string `firestore:"studentId"`
	StartAt   int64  `firestore:"startAt"`
}

func newRoundModel(r *domain.Round) *roundModel {
	m := &roundModel{
		ChartID:      r.ChartID,
		Owner:        r.Owner,
		Status:       r.Status.String(),
		OpenAt:       r.OpenAt,
		CloseAt:      r.CloseAt,
		LimitSeconds: r.LimitSeconds,
		Students:     each(r.Students, newTurnStudentModel),
		Queue:        each(r.Queue, newWaitingModel),
		Tail:         r.Tail,
	}
	if r.EndReason != turns.NotEnded {
		m.EndReason = new(r.EndReason.String())
	}
	return m
}

func newTurnStudentModel(s turns.Student) turnStudentModel {
	return turnStudentModel{
		StudentID: s.StudentID, No: s.No, Code: s.Code, Misses: s.Misses,
		Pick: (*pickModel)(s.Pick),
	}
}

func (m turnStudentModel) student() turns.Student {
	return turns.Student{
		StudentID: m.StudentID, No: m.No, Code: m.Code, Misses: m.Misses,
		Pick: (*turns.Pick)(m.Pick),
	}
}

func newWaitingModel(w turns.Waiting) waitingModel { return waitingModel(w) }

func (m waitingModel) waiting() turns.Waiting { return turns.Waiting(m) }

func (m *roundModel) round(link string) (domain.Round, error) {
	status, err := turns.ParseStatus(m.Status)
	if err != nil {
		return domain.Round{}, fmt.Errorf("read round: %w", err)
	}
	reason := turns.NotEnded
	if m.EndReason != nil {
		if reason, err = turns.ParseEndReason(*m.EndReason); err != nil {
			return domain.Round{}, fmt.Errorf("read round: %w", err)
		}
	}
	return domain.Round{
		Round: turns.Round{
			Status:       status,
			EndReason:    reason,
			OpenAt:       m.OpenAt,
			CloseAt:      m.CloseAt,
			LimitSeconds: m.LimitSeconds,
			Students:     each(m.Students, turnStudentModel.student),
			Queue:        each(m.Queue, waitingModel.waiting),
			Tail:         m.Tail,
		},
		Link:    link,
		ChartID: m.ChartID,
		Owner:   m.Owner,
	}, nil
}
