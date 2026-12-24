package handler_test

import (
	"net/http"
	"net/http/httptest"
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
		"GET /api/me",
		"GET /api/charts",
		"POST /api/charts",
		"GET /api/charts/:id",
		"PUT /api/charts/:id",
		"DELETE /api/charts/:id",
		"POST /api/charts/:id/restore",
		"POST /api/charts/:id/lock",
		"POST /api/charts/:id/unlock",
		"GET /api/teachers",
		"POST /api/teachers",
		"DELETE /api/teachers",
	}
}

func TestTeacherAddressesAreAllListed(t *testing.T) {
	t.Parallel()
	found := []string{}
	for _, route := range (&handler.Handler{}).Routes().Routes() {
		if route.Method != http.MethodHead && strings.HasPrefix(route.Path, "/api/") {
			found = append(found, route.Method+" "+route.Path)
		}
	}
	assert.ElementsMatch(t, teacherAddresses(), found)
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
		removed.cookies["seats"] = &http.Cookie{Name: "seats", Value: "old"}
		removed.access.EXPECT().SignedIn(mock.Anything, "old", now).Return("", domain.ErrSignedOut)
		requireAnswer(t, removed.send(method, path, "{}"), http.StatusUnauthorized, signedOut)
	}
}

func TestChangesComeOnlyFromOwnPages(t *testing.T) {
	t.Parallel()
	for _, from := range []string{"cross-site", "same-site"} {
		r := httptest.NewRequest(http.MethodPost, "/api/charts", strings.NewReader(chartJSON))
		r.Header.Set("Sec-Fetch-Site", from)
		s := newSite(t)
		s.cookies["seats"] = &http.Cookie{Name: "seats", Value: "token"}
		assert.Equal(t, http.StatusForbidden, s.request(r).Code, from)
	}
}

// What Gin does differently from Go's own router unless it is told otherwise.
func TestAddressesAreExact(t *testing.T) {
	t.Parallel()
	for address, want := range map[string]int{
		"HEAD /":                       http.StatusOK,
		"HEAD /healthz":                http.StatusOK,
		"HEAD /assets/app-12345678.js": http.StatusOK,
		"HEAD /auth/config":            http.StatusOK,
		"POST /healthz":                http.StatusMethodNotAllowed,
		"PATCH /api/me":                http.StatusMethodNotAllowed,
		"GET /admin/":                  http.StatusNotFound,
		"GET /api/charts/":             http.StatusNotFound,
		"GET /index.html":              http.StatusNotFound,
		"GET /assets/":                 http.StatusNotFound,
		"GET /assets/nothing.js":       http.StatusNotFound,
		"GET /assets/..%2findex.html":  http.StatusNotFound,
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
