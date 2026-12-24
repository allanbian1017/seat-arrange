//go:build dev

package handler_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"seats/domain"
	"seats/mocks"
)

func TestDevSignInAndClock(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	clock := mocks.NewMockTestClock(t)
	s.settings.Test = clock
	clock.EXPECT().Skip(mock.Anything, int64(60)).Return(now+60, nil).Once()
	clock.EXPECT().Skip(mock.Anything, int64(60)).Return(0, errBroken).Once()
	s.access.EXPECT().SignIn(mock.Anything, lin).Return("token", nil).Once()
	s.access.EXPECT().SignIn(mock.Anything, lin).Return("", domain.ErrNotAllowed).Once()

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
