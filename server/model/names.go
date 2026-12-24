package model

import (
	"net/mail"
	"strings"

	"github.com/lithammer/shortuuid/v4"
)

// EmailKey returns the address as the allowed list stores it, or "" if it is not a usable address.
func EmailKey(address string) string {
	address = strings.ToLower(strings.TrimSpace(address))
	parsed, err := mail.ParseAddress(address)
	if err != nil || parsed.Address != address || strings.Contains(address, "/") || len(address) > 254 {
		return ""
	}
	return address
}

func NewID() string { return shortuuid.New() }

// ValidID reports whether a chart name from an address could be one of ours, before asking the database.
func ValidID(id string) bool {
	if len(id) != 22 {
		return false
	}
	return strings.Trim(id, shortuuid.DefaultAlphabet) == ""
}

// Small letters and digits, without those that look alike. Students may have to type a link from a slip.
const LinkAlphabet = "23456789abcdefghjkmnpqrstuvwxyz"

const LinkLength = 12

// NewLink uses the last characters, because the first ones of a shortuuid are not evenly random.
func NewLink() string {
	id := shortuuid.NewWithAlphabet(LinkAlphabet)
	return id[len(id)-LinkLength:]
}

func ValidLink(link string) bool {
	return len(link) == LinkLength && strings.Trim(link, LinkAlphabet) == ""
}
