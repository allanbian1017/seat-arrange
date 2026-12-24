package handler_test

import (
	"bytes"
	"log"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"seats/domain"
)

func TestRefusals(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		err    error
		status int
		want   string
	}{
		{
			name: "invalid",
			err: &domain.Error{
				Kind:   domain.Invalid,
				Code:   "invalid",
				Detail: domain.Problem("size"),
			},
			status: http.StatusBadRequest,
			want:   `{"error":"invalid","problem":"size"}`,
		},
		{
			name:   "signed out",
			err:    domain.ErrSignedOut,
			status: http.StatusUnauthorized,
			want:   `{"error":"signed_out"}`,
		},
		{
			name:   "forbidden",
			err:    domain.ErrNotAllowed,
			status: http.StatusForbidden,
			want:   `{"error":"not_allowed"}`,
		},
		{
			name:   "not found",
			err:    domain.ErrNotFound,
			status: http.StatusNotFound,
			want:   `{"error":"not_found"}`,
		},
		{
			name:   "conflict",
			err:    &domain.Error{Kind: domain.Conflict, Code: "all_locked"},
			status: http.StatusConflict,
			want:   `{"error":"all_locked"}`,
		},
		{
			name:   "too many",
			err:    &domain.Error{Kind: domain.TooMany, Code: "wait", Detail: domain.Seconds(30)},
			status: http.StatusTooManyRequests,
			want:   `{"error":"wait","seconds":30}`,
		},
		{
			name: "obstacles",
			err: &domain.Error{
				Kind:   domain.Conflict,
				Code:   "cannot_start",
				Detail: []domain.Obstacle{{Code: "seats_missing", N: 2}, {Code: "limit"}},
			},
			status: http.StatusConflict,
			want: `{"error":"cannot_start",
				"problems":[{"code":"seats_missing","n":2},{"code":"limit"}]}`,
		},
		{
			name:   "broken",
			err:    errBroken,
			status: http.StatusServiceUnavailable,
			want:   `{"error":"unavailable"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := signedIn(t, lin)
			s.charts.EXPECT().Open(mock.Anything, mock.Anything, id).Return(nil, tt.err)
			requireAnswer(t, s.send("GET", "/charts/"+id, ""), tt.status, tt.want)
		})
	}
}

// A class link lets anyone who reads it try codes, so not even an error may write it down.
func TestLogsNameNoDocument(t *testing.T) { // not parallel: it reads the log
	var out bytes.Buffer
	before := log.Writer()
	log.SetOutput(&out)
	defer log.SetOutput(before)
	s := signedIn(t, lin)
	s.charts.EXPECT().Open(mock.Anything, mock.Anything, id).Return(nil, errBroken)
	s.send("GET", "/charts/"+id, "")
	assert.Contains(t, out.String(), "GET /charts/:id: the database is broken")
	assert.NotContains(t, out.String(), id)

	s.students.EXPECT().Status(mock.Anything, mock.Anything).Return(nil, errBroken)
	s.send("POST", "/c/"+link+"/status", `{"code": "secret"}`)
	assert.Contains(t, out.String(), "POST /c/:link/status: the database is broken")
	assert.NotContains(t, out.String(), link)
	assert.NotContains(t, out.String(), "secret")
}
