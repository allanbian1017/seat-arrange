package handler_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/mock"
	"seats/domain"
)

func TestTeachersList(t *testing.T) {
	t.Parallel()
	list := []domain.Teacher{
		{Email: lin, CreatedAt: 5},
		{
			Email:     "chen@school.example",
			CreatedAt: 4,
			RemovedAt: new(int64(6)),
		},
	}
	const want = `{"teachers": [
		{"email": "lin@school.example", "createdAt": 5, "removedAt": null},
		{"email": "chen@school.example", "createdAt": 4, "removedAt": 6}
	]}`
	const body = `{"email": " LIN@school.example "}`
	s := signedIn(t, admin)
	s.access.EXPECT().IsAdmin(admin).Return(true)
	s.access.EXPECT().Teachers(mock.Anything).Return(list, nil)
	s.access.EXPECT().AddTeacher(mock.Anything, " LIN@school.example ").Return(nil).Once()
	s.access.EXPECT().RemoveTeacher(mock.Anything, " LIN@school.example ").Return(nil).Once()
	requireAnswer(t, s.send("GET", "/teachers", ""), http.StatusOK, want)
	requireAnswer(t, s.send("POST", "/teachers", body), http.StatusOK, want)
	requireAnswer(t, s.send("DELETE", "/teachers", body), http.StatusOK, want)

	refusal := &domain.Error{Kind: domain.Conflict, Code: "is_admin"}
	s.access.EXPECT().RemoveTeacher(mock.Anything, admin).Return(refusal)
	w := s.send("DELETE", "/teachers", `{"email": "`+admin+`"}`)
	requireAnswer(t, w, http.StatusConflict, `{"error":"is_admin"}`)
}
