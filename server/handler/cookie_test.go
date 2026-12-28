package handler_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// Browsers accept the safe kind of cookie only over https.
func TestCookiesOnADevelopersComputer(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	s.settings.WebOrigin = "http://localhost:5173"
	s.access.EXPECT().SignInWithGoogle(mock.Anything, "proof").Return("token", nil)
	r := from(s.settings.WebOrigin, "same-site", http.MethodPost, "/auth/google", fromGoogle)
	w := s.request(r)
	require.Contains(t, s.cookies, "seats")
	assert.False(t, s.cookies["seats"].Secure)
	assert.Empty(t, w.Header().Get("Strict-Transport-Security"))
}
