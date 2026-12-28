package handler_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

const chartsAddress = "/charts"

func from(origin, site, method, path, body string) *http.Request {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Origin", origin)
	r.Header.Set("Sec-Fetch-Site", site)
	return r
}

func TestChangesComeOnlyFromTheWebsite(t *testing.T) {
	t.Parallel()
	for origin, site := range map[string]string{
		"https://elsewhere.example":  "cross-site",
		"https://other.example":      "same-site", // on the same domain, but not ours
		"http://seat.example":        "cross-site",
		"https://seat.example:8443":  "same-site",
		"https://api-seat.example.":  "cross-site",
		"https://seat.example.other": "cross-site",
		"null":                       "cross-site",
	} {
		s := newSite(t)
		s.cookies[cookieName] = &http.Cookie{Name: cookieName, Value: "token"}
		w := s.request(from(origin, site, http.MethodPost, chartsAddress, chartJSON))
		assert.Equal(t, http.StatusForbidden, w.Code, origin)
		assert.Empty(t, w.Header().Get("Access-Control-Allow-Origin"), origin)

		w = s.request(from(origin, site, http.MethodGet, "/healthz", ""))
		assert.Empty(t, w.Header().Get("Access-Control-Allow-Origin"), "cannot read answers")
		assert.Equal(t, "Origin", w.Header().Get("Vary"))
	}
}

func TestTheWebsiteMayReadAnswers(t *testing.T) {
	t.Parallel()
	w := newSite(t).send(http.MethodGet, "/healthz", "")
	assert.JSONEq(t, `{"version": "v1"}`, w.Body.String())
	assert.Equal(t, web, w.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", w.Header().Get("Access-Control-Allow-Credentials"))
	assert.NotEmpty(t, w.Header().Get("Strict-Transport-Security"))
}

// A browser asks this before it sends a change, without the cookie.
func TestBrowsersAskFirst(t *testing.T) {
	t.Parallel()
	w := newSite(t).send(http.MethodOptions, "/charts/"+id, "")
	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.Contains(t, w.Header().Get("Access-Control-Allow-Methods"), "PUT")
	assert.Equal(t, "Content-Type", w.Header().Get("Access-Control-Allow-Headers"))

	ask := from("https://other.example", "same-site", http.MethodOptions, chartsAddress, "")
	w = newSite(t).request(ask)
	assert.NotEqual(t, http.StatusNoContent, w.Code)
	assert.Empty(t, w.Header().Get("Access-Control-Allow-Methods"))
}

// Scripts and monitoring are no browsers, and bring no cookie of anyone else's.
func TestWithoutABrowser(t *testing.T) {
	t.Parallel()
	w := newSite(t).request(httptest.NewRequest(http.MethodPost, "/auth/sign-out", nil))
	assert.Equal(t, http.StatusOK, w.Code)
}
