package handler_test

import (
	"net/http"
	"strings"
	"testing"
)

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
