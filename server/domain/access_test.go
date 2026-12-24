package domain_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"seats/domain"
)

func TestEmailKey(t *testing.T) {
	t.Parallel()
	for address, want := range map[string]string{
		"lin@school.example":                    "lin@school.example",
		" LIN@School.example ":                  "lin@school.example",
		"":                                      "",
		"lin":                                   "",
		"a/b@school.example":                    "",
		"Lin <lin@school.example>":              "",
		strings.Repeat("a", 250) + "@x.example": "",
	} {
		assert.Equal(t, want, domain.EmailKey(address), address)
	}
}
