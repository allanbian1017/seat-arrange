package domain_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"seats/domain"
)

func TestEmailKey(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		address string
		want    string
	}{
		{name: "an address", address: "lin@school.example", want: "lin@school.example"},
		{name: "capitals and spaces", address: " LIN@School.example ", want: "lin@school.example"},
		{name: "nothing", address: ""},
		{name: "no address", address: "lin"},
		{name: "a slash", address: "a/b@school.example"},
		{name: "a name as well", address: "Lin <lin@school.example>"},
		{name: "too long", address: strings.Repeat("a", 250) + "@x.example"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, domain.EmailKey(tt.address))
		})
	}
}
