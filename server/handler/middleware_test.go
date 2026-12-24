package handler_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"seats/domain"
)

// R66: until a stop is made up for, no page may show turns.
func TestTeachersWaitUntilTheServerIsAwake(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	s.cookies[cookieName] = &http.Cookie{Name: cookieName, Value: "token"}
	s.access.EXPECT().Verify(mock.Anything, "token").Return(lin, nil)
	s.uptime.EXPECT().Awake(mock.Anything).Return(errBroken)
	w := s.send("GET", "/charts/"+id, "")
	requireAnswer(t, w, http.StatusServiceUnavailable, `{"error":"unavailable"}`)
}

// The mocks behind the site expect nothing else, so no use case hears of these requests.
func TestOnlySignedInTeachersGetIn(t *testing.T) {
	t.Parallel()
	const signedOut = `{"error":"signed_out"}`
	for _, address := range teacherAddresses() {
		method, path, _ := strings.Cut(address, " ")
		path = strings.Replace(path, ":id", id, 1)

		stranger := newSite(t)
		requireAnswer(t, stranger.send(method, path, "{}"), http.StatusUnauthorized, signedOut)

		removed := newSite(t) // R52
		removed.cookies[cookieName] = &http.Cookie{Name: cookieName, Value: "old"}
		removed.access.EXPECT().Verify(mock.Anything, "old").Return("", domain.ErrSignedOut)
		requireAnswer(t, removed.send(method, path, "{}"), http.StatusUnauthorized, signedOut)
	}
}

func TestOnlyTheAdminMayUseTheList(t *testing.T) { // R28
	t.Parallel()
	s := signedIn(t, lin)
	s.access.EXPECT().IsAdmin(lin).Return(false)
	for _, method := range []string{"GET", "POST", "DELETE"} {
		w := s.send(method, "/teachers", `{"email": "chen@school.example"}`)
		requireAnswer(t, w, http.StatusForbidden, `{"error":"not_admin"}`)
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
