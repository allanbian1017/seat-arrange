//go:build !dev

package handler_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"seats/mocks"
)

// The program on the real site has no way in without Google, even if it were told to have one.
func TestNoDevSignIn(t *testing.T) {
	t.Parallel()
	for _, path := range []string{"/dev/sign-in", "/dev/clock"} {
		s := newSite(t)
		s.settings.Test = mocks.NewMockTestClock(t)
		w := s.send(http.MethodPost, path, `{"email": "admin@school.example"}`)
		assert.Equal(t, http.StatusNotFound, w.Code, path)
	}
}
