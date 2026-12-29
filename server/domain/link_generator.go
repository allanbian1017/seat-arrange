package domain

import (
	"strings"

	"github.com/lithammer/shortuuid/v4"
)

// LinkAlphabet is small letters and digits, without those that look alike. Students may have to
// type a link from a slip.
const LinkAlphabet = "23456789abcdefghjkmnpqrstuvwxyz"

// LinkLength is how many characters a class link ends with.
const LinkLength = 12

// NewLink uses the last characters, because the first ones of a shortuuid are not evenly random.
func NewLink() string {
	id := shortuuid.NewWithAlphabet(LinkAlphabet)
	return id[len(id)-LinkLength:]
}

// ValidLink reports whether this could be a class link, before asking the database.
func ValidLink(link string) bool {
	return len(link) == LinkLength && strings.Trim(link, LinkAlphabet) == ""
}
