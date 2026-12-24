package handler_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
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
	return domain.Visit{Browser: id, Link: link, Code: "code2", Now: now}
}

// choosing is s2 in front of a room with someone in its second seat.
func choosing() *domain.Turn {
	return &domain.Turn{
		State:   "choosing",
		Now:     now,
		CloseAt: now + domain.Hour,
		Student: &turns.Student{StudentID: "s2", No: "2", Code: "code2", Misses: 1},
		Start:   now,
		End:     now + limit,
		Room:    state().Chart,
	}
}

// choosingJSON is all of choosing that a student may see: no name, and nobody else's number (R13).
const choosingJSON = `{
	"state": "choosing", "now": 1799632800, "no": "2", "misses": 1,
	"start": 1799632800, "end": 1799633400, "closeAt": 1799636400,
	"room": {"cols": 2, "rows": 1, "frontAtTop": true, "taken": [false, true]}
}`

func TestStudentStatus(t *testing.T) {
	t.Parallel()
	seated := &domain.Turn{
		State:   "seated",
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
		{&domain.Turn{State: "closed", Now: now, CloseAt: now}, `{
			"state": "closed", "now": 1799632800, "misses": 0, "closeAt": 1799632800
		}`},
	}
	for _, tt := range tests {
		t.Run(tt.turn.State, func(t *testing.T) {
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

// R41 counts wrong codes for each browser, so each one needs a name that others cannot guess.
func TestEveryBrowserGetsAName(t *testing.T) {
	t.Parallel()
	for _, before := range []string{"", "made up"} {
		s := newSite(t)
		if before != "" {
			s.cookies[visitorCookie] = &http.Cookie{Name: visitorCookie, Value: before}
		}
		names := []string{}
		s.students.EXPECT().Status(mock.Anything, mock.Anything).
			Run(func(_ context.Context, v domain.Visit) { names = append(names, v.Browser) }).
			Return(choosing(), nil)
		s.send("POST", "/c/"+link+"/status", `{"code": "code2"}`)
		require.Contains(t, s.cookies, visitorCookie)
		cookie := s.cookies[visitorCookie]
		assert.True(t, cookie.HttpOnly)
		assert.Equal(t, http.SameSiteStrictMode, cookie.SameSite)
		s.send("POST", "/c/"+link+"/status", `{"code": "code2"}`)
		require.Len(t, names, 2)
		assert.True(t, domain.ValidID(names[0]))
		assert.Equal(t, names[0], names[1])
		assert.Equal(t, names[0], cookie.Value)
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
