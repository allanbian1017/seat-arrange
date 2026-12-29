package handler_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/mock"
	"seats/domain"
	"seats/domain/turns"
)

// asVisitor is a site whose browser has been to a class link before.
func asVisitor(t *testing.T) *site {
	t.Helper()
	s := newSite(t)
	s.cookies[visitorCookie] = &http.Cookie{Name: visitorCookie, Value: id}
	return s
}

func visit() domain.Visit {
	return domain.Visit{Browser: id, Link: link, Code: "code2"}
}

// choosing is s2 in front of a room with someone in its second seat.
func choosing() *domain.Turn {
	return &domain.Turn{
		State:   domain.TurnChoosing,
		Now:     now,
		CloseAt: now + domain.Hour,
		Student: &turns.Student{StudentID: "s2", No: "2", Code: "code2", Misses: 1},
		StartAt: now,
		EndAt:   now + limit,
		Room:    state().Chart,
	}
}

// choosingJSON is all of choosing that a student may see: no name, and nobody else's number (R13).
const choosingJSON = `{
	"state": "choosing", "now": 1799632800, "no": "2", "misses": 1,
	"startAt": 1799632800, "endAt": 1799633400, "closeAt": 1799636400,
	"room": {"cols": 2, "rows": 1, "frontAtTop": true, "taken": [false, true]}
}`

func TestStudentStatus(t *testing.T) {
	t.Parallel()
	seated := &domain.Turn{
		State:   domain.TurnSeated,
		Now:     now,
		CloseAt: now + domain.Hour,
		Student: &turns.Student{
			StudentID: "s2",
			No:        "2",
			Pick:      &turns.Pick{Row: 1, Col: 2, At: now},
		},
	}
	tests := []struct {
		turn *domain.Turn
		want string
	}{
		{choosing(), choosingJSON},
		{seated, `{
			"state": "seated", "now": 1799632800, "no": "2", "misses": 0, "closeAt": 1799636400,
			"seat": {"row": 1, "col": 2, "at": 1799632800}
		}`},
		{&domain.Turn{State: domain.TurnClosed, Now: now, CloseAt: now}, `{
			"state": "closed", "now": 1799632800, "misses": 0, "closeAt": 1799632800
		}`},
	}
	for _, tt := range tests {
		t.Run(tt.turn.State.String(), func(t *testing.T) {
			t.Parallel()
			s := asVisitor(t)
			s.students.EXPECT().Status(mock.Anything, visit()).Return(tt.turn, nil)
			w := s.send("POST", "/c/"+link+"/status", `{"code": "code2"}`)
			requireAnswer(t, w, http.StatusOK, tt.want)
		})
	}
}

func TestConfirmSeat(t *testing.T) {
	t.Parallel()
	s := asVisitor(t)
	taken := &domain.Error{Kind: domain.Conflict, Code: "taken", Detail: choosing()}
	s.students.EXPECT().Confirm(mock.Anything, visit(), 1, 2).Return(choosing(), nil).Once()
	s.students.EXPECT().Confirm(mock.Anything, visit(), 1, 2).Return(nil, taken).Once()
	const path, body = "/c/" + link + "/confirm", `{"code": "code2", "row": 1, "col": 2}`
	requireAnswer(t, s.send("POST", path, body), http.StatusOK, choosingJSON)
	// The page then shows the seats as they are now.
	want := `{"error": "taken", "status": ` + choosingJSON + `}`
	requireAnswer(t, s.send("POST", path, body), http.StatusConflict, want)
}

// R23, R68: a page can say neither who the student is nor what time it is.
func TestStudentsSendNothingElse(t *testing.T) {
	t.Parallel()
	for _, body := range []string{
		`{"code": "code2", "row": 1, "col": 2, "studentId": "s3"}`,
		`{"code": "code2", "row": 1, "col": 2, "now": 1}`,
	} {
		for _, path := range []string{"/status", "/confirm"} {
			w := asVisitor(t).send("POST", "/c/"+link+path, body)
			requireAnswer(t, w, http.StatusBadRequest, `{"error":"bad_request"}`)
		}
	}
}

// R27: a teacher who opens a class link is a student like any other.
func TestStudentAddressesIgnoreTheSignIn(t *testing.T) {
	t.Parallel()
	s := asVisitor(t)
	s.cookies[cookieName] = &http.Cookie{Name: cookieName, Value: "token"}
	s.students.EXPECT().Status(mock.Anything, visit()).Return(nil, domain.ErrWrongCode)
	w := s.send("POST", "/c/"+link+"/status", `{"code": "code2"}`)
	requireAnswer(t, w, http.StatusForbidden, `{"error":"wrong_code"}`)
}
