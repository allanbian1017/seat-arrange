package repo

import "seats/domain"

// teacherModel is a teacher as the database holds them. Their email address is the document name.
type teacherModel struct {
	CreatedAt int64  `firestore:"createdAt"`
	RemovedAt *int64 `firestore:"removedAt"`
}

func newTeacherModel(t *domain.Teacher) *teacherModel {
	return &teacherModel{CreatedAt: t.CreatedAt, RemovedAt: t.RemovedAt}
}

func (m *teacherModel) teacher(email string) (domain.Teacher, error) {
	return domain.Teacher{Email: email, CreatedAt: m.CreatedAt, RemovedAt: m.RemovedAt}, nil
}
