package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"seats/domain"
)

func TestValidID(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		id   string
		want bool
	}{
		{name: "one of ours", id: domain.NewID(), want: true},
		{name: "nothing", id: ""},
		{name: "too short", id: "short"},
		{name: "too long", id: domain.NewID() + "2"},
		{name: "the right length, but a path", id: "../../teachers/lin@sch"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, domain.ValidID(tt.id))
		})
	}
}
