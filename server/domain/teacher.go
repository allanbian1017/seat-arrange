package domain

import (
	"net/mail"
	"strings"
)

// Teacher is one entry in the allowed list.
type Teacher struct {
	Email     string `firestore:"-"`       // the document name, in lower case
	AddedAt   int64  `firestore:"addedAt"` // set again when a removed teacher is added back
	RemovedAt *int64 `firestore:"removedAt"`
	DeleteAt  *int64 `firestore:"deleteAt"`
}

// EmailKey returns the address as the allowed list stores it, or "" if it is not a usable address.
func EmailKey(address string) string {
	address = strings.ToLower(strings.TrimSpace(address))
	parsed, err := mail.ParseAddress(address)
	if err != nil || parsed.Address != address {
		return ""
	}
	if strings.Contains(address, "/") || len(address) > 254 { // no document can have such a name
		return ""
	}
	return address
}
