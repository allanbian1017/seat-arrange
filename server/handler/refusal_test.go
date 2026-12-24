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
			requireAnswer(t, s.send("GET", "/api/charts/"+id, ""), tt.status, tt.want)
		})
	}
}

func TestLogsNameNoDocument(t *testing.T) { // not parallel: it reads the log
	var out bytes.Buffer
	before := log.Writer()
	log.SetOutput(&out)
	defer log.SetOutput(before)
	s := signedIn(t, lin)
	s.charts.EXPECT().Open(mock.Anything, mock.Anything, id).Return(nil, errBroken)
	s.send("GET", "/api/charts/"+id, "")
	assert.Contains(t, out.String(), "GET /api/charts/:id: the database is broken")
	assert.NotContains(t, out.String(), id)
}
