package handler_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"seats/domain"
	"seats/handler"
)

// teacherAddresses is every address that only teachers may use. TestTeacherAddressesAreAllListed
// keeps it complete.
func teacherAddresses() []string {
	return []string{
		"GET /me",
		"GET /charts",
		"POST /charts",
		"GET /charts/:id",
		"PUT /charts/:id",
		"DELETE /charts/:id",
		"POST /charts/:id/restore",
		"POST /charts/:id/lock",
		"POST /charts/:id/unlock",
		"POST /charts/:id/turns",
		"POST /charts/:id/turns/check",
		"POST /charts/:id/turns/cancel",
		"POST /charts/:id/turns/closing",
		"POST /charts/:id/turns/end",
		"GET /teachers",
		"POST /teachers",
		"DELETE /teachers",
	}
}

func TestTeacherAddressesAreAllListed(t *testing.T) {
	t.Parallel()
	found := []string{}
	for _, route := range handler.New(handler.UseCases{}, handler.Settings{}).Routes().Routes() {
		forAll := route.Path == "/healthz" || strings.HasPrefix(route.Path, "/auth/") ||
			strings.HasPrefix(route.Path, "/c/")
		if route.Method != http.MethodHead && !forAll {
			found = append(found, route.Method+" "+route.Path)
		}
	}
	assert.ElementsMatch(t, teacherAddresses(), found)
}

// R66: until a stop is made up for, no page may show turns.
func TestTeachersWaitUntilTheServerIsAwake(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	s.cookies[cookieName] = &http.Cookie{Name: cookieName, Value: "token"}
	s.access.EXPECT().SignedIn(mock.Anything, "token", now).Return(lin, nil)
	s.uptime.EXPECT().Awake(mock.Anything, now).Return(errBroken)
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
		removed.access.EXPECT().SignedIn(mock.Anything, "old", now).Return("", domain.ErrSignedOut)
		requireAnswer(t, removed.send(method, path, "{}"), http.StatusUnauthorized, signedOut)
	}
}

// What Gin does differently from Go's own router unless it is told otherwise.
func TestAddressesAreExact(t *testing.T) {
	t.Parallel()
	for address, want := range map[string]int{
		"HEAD /healthz":     http.StatusOK,
		"HEAD /auth/config": http.StatusOK,
		"POST /healthz":     http.StatusMethodNotAllowed,
		"PATCH /me":         http.StatusMethodNotAllowed,
		"GET /":             http.StatusNotFound, // the website is elsewhere
		"GET /c/" + link:    http.StatusNotFound, // so is the student page
		"GET /charts/":      http.StatusNotFound,
		// Only with DEV_SIGN_IN.
		"POST /dev/clock":   http.StatusNotFound,
		"POST /dev/sign-in": http.StatusNotFound,
	} {
		method, path, _ := strings.Cut(address, " ")
		w := newSite(t).send(method, path, "")
		assert.Equal(t, want, w.Code, address)
		assert.NotEmpty(t, w.Header().Get("Content-Security-Policy"), address)
	}
}
