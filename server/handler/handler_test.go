package handler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"seats/domain"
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
)

var errBroken = errors.New("the database is broken")

// site is the handler with mocks behind it, and one browser that keeps cookies as a real one does.
type site struct {
	*handler.Handler

	t       *testing.T
	access  *mocks.MockAccessUsecase
	charts  *mocks.MockChartUsecase
	cookies map[string]*http.Cookie
}

func newSite(t *testing.T) *site {
	t.Helper()
	web := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(web, "assets"), 0o755))
	for _, name := range []string{"index.html", "signin.html", "assets/app-12345678.js"} {
		require.NoError(t, os.WriteFile(filepath.Join(web, name), []byte(name), 0o600))
	}
	s := &site{
		t:       t,
		access:  mocks.NewMockAccessUsecase(t),
		charts:  mocks.NewMockChartUsecase(t),
		cookies: map[string]*http.Cookie{},
	}
	s.Handler = &handler.Handler{
		Access:   s.access,
		Charts:   s.charts,
		Now:      func() time.Time { return time.Unix(now, 0) },
		ClientID: "client",
		WebDir:   web,
		Version:  "v1",
	}
	return s
}

// signedIn is a site whose browser belongs to a teacher.
func signedIn(t *testing.T, email string) *site {
	t.Helper()
	s := newSite(t)
	s.cookies["seats"] = &http.Cookie{Name: "seats", Value: "token"}
	s.access.EXPECT().SignedIn(mock.Anything, "token", now).Return(email, nil)
	return s
}

func (s *site) request(r *http.Request) *httptest.ResponseRecorder {
	for _, cookie := range s.cookies {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	s.Routes().ServeHTTP(w, r)
	for _, cookie := range w.Result().Cookies() {
		s.cookies[cookie.Name] = cookie
	}
	return w
}

// send makes a request as the site's own pages do.
func (s *site) send(method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	return s.request(r)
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

func TestRefusals(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		err    error
		status int
		want   string
	}{
		{
			name: "invalid",
			err: &domain.Error{
				Kind:   domain.Invalid,
				Code:   "invalid",
				Detail: domain.Problem("size"),
			},
			status: http.StatusBadRequest,
			want:   `{"error":"invalid","problem":"size"}`,
		},
		{
			name:   "signed out",
			err:    domain.ErrSignedOut,
			status: http.StatusUnauthorized,
			want:   `{"error":"signed_out"}`,
		},
		{
			name:   "forbidden",
			err:    domain.ErrNotAllowed,
			status: http.StatusForbidden,
			want:   `{"error":"not_allowed"}`,
		},
		{
			name:   "not found",
			err:    domain.ErrNotFound,
			status: http.StatusNotFound,
			want:   `{"error":"not_found"}`,
		},
		{
			name:   "conflict",
			err:    &domain.Error{Kind: domain.Conflict, Code: "all_locked"},
			status: http.StatusConflict,
			want:   `{"error":"all_locked"}`,
		},
		{
			name:   "broken",
			err:    errBroken,
			status: http.StatusServiceUnavailable,
			want:   `{"error":"unavailable"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := signedIn(t, lin)
			s.charts.EXPECT().Open(mock.Anything, mock.Anything, id).Return(nil, tt.err)
			requireAnswer(t, s.send("GET", "/api/charts/"+id, ""), tt.status, tt.want)
		})
	}
}

func TestLogsNameNoDocument(t *testing.T) { // not parallel: it reads the log
	var out bytes.Buffer
	before := log.Writer()
	log.SetOutput(&out)
	defer log.SetOutput(before)
	s := signedIn(t, lin)
	s.charts.EXPECT().Open(mock.Anything, mock.Anything, id).Return(nil, errBroken)
	s.send("GET", "/api/charts/"+id, "")
	assert.Contains(t, out.String(), "GET /api/charts/:id: the database is broken")
	assert.NotContains(t, out.String(), id)
}

// No use case may hear of a request that cannot be read.
func TestUnreadableRequests(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"nothing":                  "",
		"no JSON":                  "title=a",
		"the wrong type":           `{"title":1}`,
		"a field nobody asked for": `{"title":"a","owner":"chen@school.example"}`,
		"something after the end":  `{"title":"a"} {}`,
		"more than 1 MB":           `{"title":"` + strings.Repeat("a", 1<<20) + `"}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := signedIn(t, lin).send("POST", "/api/charts", body)
			requireAnswer(t, w, http.StatusBadRequest, `{"error":"bad_request"}`)
		})
	}
}
