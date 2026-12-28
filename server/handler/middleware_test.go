package handler_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"seats/domain"
)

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
		removed.access.EXPECT().Verify(mock.Anything, "old").Return("", domain.ErrSignedOut)
		requireAnswer(t, removed.send(method, path, "{}"), http.StatusUnauthorized, signedOut)
	}
}

func TestOnlyTheAdminMayUseTheList(t *testing.T) { // R28
	t.Parallel()
	s := signedIn(t, lin)
	s.access.EXPECT().IsAdmin(lin).Return(false)
	for _, method := range []string{"GET", "POST", "DELETE"} {
		w := s.send(method, "/teachers", `{"email": "chen@school.example"}`)
		requireAnswer(t, w, http.StatusForbidden, `{"error":"not_admin"}`)
	}
}
