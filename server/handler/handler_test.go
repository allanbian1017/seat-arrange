package handler_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"seats/handler"
	"seats/mocks"
)

// These tests put mocks in place of the use cases: they show what a request asks of them, and how
// their result becomes an answer. A mock fails the test when a function is called that the test
// did not expect.

const (
	admin = "admin@school.example"
	lin   = "lin@school.example"
	now   = int64(1799632800) // 2027-01-11 10:00 in Taiwan
	id    = "mhvXdrZT4jP5T8vBxuvm75"
	link  = "abcdefgh2345"
	web   = "https://seat.example" // the website

	cookieName    = "__Host-seats" // keeps a teacher signed in
	visitorCookie = "__Host-visitor"
)

var errBroken = errors.New("the database is broken")

// site is a handler with mocks behind it, and one browser that keeps cookies as a real one does.
type site struct {
	t        *testing.T
	access   *mocks.MockAccessUsecase
	charts   *mocks.MockChartUsecase
	rounds   *mocks.MockRoundUsecase
	students *mocks.MockStudentTurnUsecase
	uptime   *mocks.MockUptimeUsecase
	settings handler.Settings
	cookies  map[string]*http.Cookie
}

func newSite(t *testing.T) *site {
	t.Helper()
	return &site{
		t:        t,
		access:   mocks.NewMockAccessUsecase(t),
		charts:   mocks.NewMockChartUsecase(t),
		rounds:   mocks.NewMockRoundUsecase(t),
		students: mocks.NewMockStudentTurnUsecase(t),
		uptime:   mocks.NewMockUptimeUsecase(t),
		settings: handler.Settings{
			Now:       func() time.Time { return time.Unix(now, 0) },
			ClientID:  "client",
			WebOrigin: web,
			Version:   "v1",
		},
		cookies: map[string]*http.Cookie{},
	}
}

// signedIn is a site whose browser belongs to a teacher.
func signedIn(t *testing.T, email string) *site {
	t.Helper()
	s := newSite(t)
	s.cookies[cookieName] = &http.Cookie{Name: cookieName, Value: "token"}
	s.access.EXPECT().SignedIn(mock.Anything, "token", now).Return(email, nil)
	s.uptime.EXPECT().Awake(mock.Anything, now).Return(nil).Maybe()
	return s
}

func (s *site) request(r *http.Request) *httptest.ResponseRecorder {
	for _, cookie := range s.cookies {
		r.AddCookie(cookie)
	}
	h := handler.New(handler.UseCases{
		Access:       s.access,
		Charts:       s.charts,
		Rounds:       s.rounds,
		StudentTurns: s.students,
		Uptime:       s.uptime,
	}, s.settings)
	w := httptest.NewRecorder()
	h.Routes().ServeHTTP(w, r)
	for _, cookie := range w.Result().Cookies() {
		s.cookies[cookie.Name] = cookie
	}
	return w
}

// send makes a request as the website's pages do.
func (s *site) send(method, path, body string) *httptest.ResponseRecorder {
	return s.request(from(web, "same-site", method, path, body))
}

// requireAnswer checks the status and the whole JSON of an answer.
func requireAnswer(t *testing.T, w *httptest.ResponseRecorder, status int, want string) {
	t.Helper()
	require.Equal(t, status, w.Code, w.Body)
	require.JSONEq(t, want, w.Body.String())
	assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
}

func toJSON(t *testing.T, v any) string {
	t.Helper()
	text, err := json.Marshal(v)
	require.NoError(t, err)
	return string(text)
}
