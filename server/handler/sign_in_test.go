package handler_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"seats/domain"
	"seats/mocks"
)

// fromGoogle is the form that Google's button sends, from Google's own address.
func fromGoogle(csrf string) *http.Request {
	r := httptest.NewRequest(
		http.MethodPost, "/auth/google", strings.NewReader("credential=proof&g_csrf_token="+csrf))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	r.Header.Set("Origin", "https://accounts.google.com")
	return r
}

func TestGoogleSignIn(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		token string
		err   error
		want  string
	}{
		{name: "a teacher", token: "token", want: "/"},
		{name: "a stranger", err: domain.ErrNotAllowed, want: "/?signin=denied"},
		{name: "a false proof", err: errBroken, want: "/?signin=failed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := newSite(t)
			s.cookies["g_csrf_token"] = &http.Cookie{Name: "g_csrf_token", Value: "csrf"}
			s.access.EXPECT().
				SignInWithGoogle(mock.Anything, "proof", now).
				Return(tt.token, tt.err)
			w := s.request(fromGoogle("csrf"))
			assert.Equal(t, http.StatusSeeOther, w.Code)
			assert.Equal(t, tt.want, w.Header().Get("Location"))
			if tt.err != nil {
				assert.NotContains(t, s.cookies, "seats")
				return
			}
			require.Contains(t, s.cookies, "seats")
			cookie := s.cookies["seats"]
			assert.Equal(t, "token", cookie.Value)
			assert.Equal(t, 12*60*60, cookie.MaxAge) // R67
			assert.True(t, cookie.HttpOnly)
			assert.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
		})
	}
}

// Without the matching cookie, the form did not come from our sign-in page.
func TestGoogleSignInNeedsTheCookie(t *testing.T) {
	t.Parallel()
	for name, value := range map[string]string{"none": "", "another": "other"} {
		s := newSite(t)
		if value != "" {
			s.cookies["g_csrf_token"] = &http.Cookie{Name: "g_csrf_token", Value: value}
		}
		w := s.request(fromGoogle("csrf"))
		assert.Equal(t, "/?signin=failed", w.Header().Get("Location"), name)
		assert.NotContains(t, s.cookies, "seats", name)
	}
}

func TestSecureCookies(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	s.Secure = true
	s.cookies["g_csrf_token"] = &http.Cookie{Name: "g_csrf_token", Value: "csrf"}
	s.access.EXPECT().SignInWithGoogle(mock.Anything, "proof", now).Return("token", nil)
	w := s.request(fromGoogle("csrf"))
	require.Contains(t, s.cookies, "__Host-seats")
	assert.True(t, s.cookies["__Host-seats"].Secure)
	assert.NotEmpty(t, w.Header().Get("Strict-Transport-Security"))
}

func TestSignOut(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	requireAnswer(t, s.send("POST", "/auth/sign-out", ""), http.StatusOK, `{}`)
	require.Contains(t, s.cookies, "seats")
	assert.Negative(t, s.cookies["seats"].MaxAge, "the browser has to forget the cookie")
}

func TestMe(t *testing.T) {
	t.Parallel()
	for email, isAdmin := range map[string]bool{lin: false, admin: true} {
		s := signedIn(t, email)
		s.access.EXPECT().IsAdmin(email).Return(isAdmin)
		want := toJSON(t, map[string]any{"email": email, "admin": isAdmin})
		requireAnswer(t, s.send("GET", "/api/me", ""), http.StatusOK, want)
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
	s.Test = clock
	clock.EXPECT().Skip(int64(60)).Return(now + 60)
	s.access.EXPECT().SignIn(mock.Anything, lin, now).Return("token", nil).Once()
	s.access.EXPECT().SignIn(mock.Anything, lin, now).Return("", domain.ErrNotAllowed).Once()

	w := s.send("POST", "/dev/clock", `{"seconds": 60}`)
	requireAnswer(t, w, http.StatusOK, `{"now": 1799632860}`)
	const body = `{"email": "lin@school.example"}`
	requireAnswer(t, s.send("POST", "/dev/sign-in", body), http.StatusOK, `{}`)
	assert.Contains(t, s.cookies, "seats")
	w = s.send("POST", "/dev/sign-in", body)
	requireAnswer(t, w, http.StatusForbidden, `{"error":"not_allowed"}`)
}
