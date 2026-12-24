package handler_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"seats/domain"
	"seats/mocks"
)

const fromGoogle = `{"credential": "proof"}`

func TestGoogleSignIn(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		token  string
		err    error
		status int
		want   string
	}{
		{name: "a teacher", token: "token", status: http.StatusOK, want: `{}`},
		{
			name:   "a stranger",
			err:    domain.ErrNotAllowed,
			status: http.StatusForbidden,
			want:   `{"error": "not_allowed"}`,
		},
		{
			name:   "a false proof",
			err:    errBroken,
			status: http.StatusServiceUnavailable,
			want:   `{"error": "unavailable"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := newSite(t)
			s.access.EXPECT().
				SignInWithGoogle(mock.Anything, "proof", now).
				Return(tt.token, tt.err)
			requireAnswer(t, s.send("POST", "/auth/google", fromGoogle), tt.status, tt.want)
			if tt.err != nil {
				assert.Empty(t, s.cookies)
				return
			}
			require.Contains(t, s.cookies, cookieName)
			cookie := s.cookies[cookieName]
			assert.Equal(t, "token", cookie.Value)
			assert.Equal(t, 12*60*60, cookie.MaxAge) // R67
			assert.True(t, cookie.HttpOnly)
			assert.True(t, cookie.Secure)
			assert.Equal(t, http.SameSiteStrictMode, cookie.SameSite)
		})
	}
}

// Otherwise a stranger's page could sign someone in to the stranger's account.
func TestGoogleSignInOnlyFromTheWebsite(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	const elsewhere = "https://elsewhere.example"
	w := s.request(from(elsewhere, "cross-site", http.MethodPost, "/auth/google", fromGoogle))
	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Empty(t, s.cookies)
}

// Browsers accept the safe kind of cookie only over https.
func TestCookiesOnADevelopersComputer(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	s.settings.WebOrigin = "http://localhost:5173"
	s.access.EXPECT().SignInWithGoogle(mock.Anything, "proof", now).Return("token", nil)
	r := from(s.settings.WebOrigin, "same-site", http.MethodPost, "/auth/google", fromGoogle)
	w := s.request(r)
	require.Contains(t, s.cookies, "seats")
	assert.False(t, s.cookies["seats"].Secure)
	assert.Empty(t, w.Header().Get("Strict-Transport-Security"))
}

func TestSignOut(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	requireAnswer(t, s.send("POST", "/auth/sign-out", ""), http.StatusOK, `{}`)
	require.Contains(t, s.cookies, cookieName)
	assert.Negative(t, s.cookies[cookieName].MaxAge, "the browser has to forget the cookie")
}

func TestMe(t *testing.T) {
	t.Parallel()
	for email, isAdmin := range map[string]bool{lin: false, admin: true} {
		s := signedIn(t, email)
		s.access.EXPECT().IsAdmin(email).Return(isAdmin)
		want := toJSON(t, map[string]any{"email": email, "admin": isAdmin})
		requireAnswer(t, s.send("GET", "/me", ""), http.StatusOK, want)
	}
}

func TestSignInConfig(t *testing.T) {
	t.Parallel()
	w := newSite(t).send("GET", "/auth/config", "")
	requireAnswer(t, w, http.StatusOK, `{"clientId": "client", "dev": false}`)
}

func TestTestSignInAndClock(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	clock := mocks.NewMockTestClock(t)
	s.settings.Test = clock
	clock.EXPECT().Skip(mock.Anything, int64(60)).Return(now+60, nil).Once()
	clock.EXPECT().Skip(mock.Anything, int64(60)).Return(0, errBroken).Once()
	s.access.EXPECT().SignIn(mock.Anything, lin, now).Return("token", nil).Once()
	s.access.EXPECT().SignIn(mock.Anything, lin, now).Return("", domain.ErrNotAllowed).Once()

	w := s.send("POST", "/dev/clock", `{"seconds": 60}`)
	requireAnswer(t, w, http.StatusOK, `{"now": 1799632860}`)
	w = s.send("POST", "/dev/clock", `{"seconds": 60}`)
	requireAnswer(t, w, http.StatusServiceUnavailable, `{"error":"unavailable"}`)
	const body = `{"email": "lin@school.example"}`
	requireAnswer(t, s.send("POST", "/dev/sign-in", body), http.StatusOK, `{}`)
	assert.Contains(t, s.cookies, cookieName)
	w = s.send("POST", "/dev/sign-in", body)
	requireAnswer(t, w, http.StatusForbidden, `{"error":"not_allowed"}`)
}
