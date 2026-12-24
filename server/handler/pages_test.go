package handler_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestTeacherPages(t *testing.T) {
	t.Parallel()
	for _, path := range []string{"/", "/admin"} {
		w := newSite(t).send("GET", path, "")
		assert.Equal(t, "signin.html", w.Body.String())
		assert.Contains(t, w.Header().Get("Content-Security-Policy"), "accounts.google.com")

		w = signedIn(t, lin).send("GET", path, "")
		assert.Equal(t, "index.html", w.Body.String())
		assert.NotContains(t, w.Header().Get("Content-Security-Policy"), "google")
		assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	}
}

// The page itself then says that the server is unavailable.
func TestTeacherPageWithoutTheDatabase(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	s.cookies["seats"] = &http.Cookie{Name: "seats", Value: "token"}
	s.access.EXPECT().SignedIn(mock.Anything, "token", now).Return("", errBroken)
	assert.Equal(t, "index.html", s.send("GET", "/", "").Body.String())
}

func TestAssetsAndVersion(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	w := s.send("GET", "/assets/app-12345678.js", "")
	assert.Equal(t, "assets/app-12345678.js", w.Body.String())
	assert.Contains(t, w.Header().Get("Cache-Control"), "immutable")
	assert.JSONEq(t, `{"version": "v1"}`, s.send("GET", "/healthz", "").Body.String())
}
