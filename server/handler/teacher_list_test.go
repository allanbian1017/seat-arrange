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
		{Email: lin, AddedAt: 5},
		{
			Email:     "chen@school.example",
			AddedAt:   4,
			RemovedAt: new(int64(6)),
			DeleteAt:  new(int64(9)),
		},
	}
	const want = `{"teachers": [
		{"email": "lin@school.example", "addedAt": 5, "removedAt": null, "deleteAt": null},
		{"email": "chen@school.example", "addedAt": 4, "removedAt": 6, "deleteAt": 9}
	]}`
	const body = `{"email": " LIN@school.example "}`
	s := signedIn(t, admin)
	s.access.EXPECT().IsAdmin(admin).Return(true)
	s.access.EXPECT().Teachers(mock.Anything).Return(list, nil)
	s.access.EXPECT().AddTeacher(mock.Anything, " LIN@school.example ", now).Return(nil).Once()
	s.access.EXPECT().RemoveTeacher(mock.Anything, " LIN@school.example ", now).Return(nil).Once()
	requireAnswer(t, s.send("GET", "/api/teachers", ""), http.StatusOK, want)
	requireAnswer(t, s.send("POST", "/api/teachers", body), http.StatusOK, want)
	requireAnswer(t, s.send("DELETE", "/api/teachers", body), http.StatusOK, want)

	refusal := &domain.Error{Kind: domain.Conflict, Code: "is_admin"}
	s.access.EXPECT().RemoveTeacher(mock.Anything, admin, now).Return(refusal)
	w := s.send("DELETE", "/api/teachers", `{"email": "`+admin+`"}`)
	requireAnswer(t, w, http.StatusConflict, `{"error":"is_admin"}`)
}

func TestOnlyTheAdminMayUseTheList(t *testing.T) { // R28
	t.Parallel()
	s := signedIn(t, lin)
	s.access.EXPECT().IsAdmin(lin).Return(false)
	for _, method := range []string{"GET", "POST", "DELETE"} {
		w := s.send(method, "/api/teachers", `{"email": "chen@school.example"}`)
		requireAnswer(t, w, http.StatusForbidden, `{"error":"not_admin"}`)
	}
}
