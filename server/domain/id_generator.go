package domain

import (
	"strings"

	"github.com/lithammer/shortuuid/v4"
)

// NewID makes a name for a new document that nobody can guess.
func NewID() string { return shortuuid.New() }

// ValidID reports whether a chart name from an address could be one of ours, before asking the
// database.
func ValidID(id string) bool {
	if len(id) != 22 {
		return false
	}
	return strings.Trim(id, shortuuid.DefaultAlphabet) == ""
}
