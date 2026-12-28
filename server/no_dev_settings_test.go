//go:build !dev

package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Not even next to a test database.
func TestNoDevSettings(t *testing.T) {
	t.Parallel()
	_, err := read(map[string]string{
		"ADMIN_EMAIL":             admin,
		"DEV_SIGN_IN":             "1",
		"WEB_ORIGIN":              "http://localhost:5173",
		"FIRESTORE_EMULATOR_HOST": "127.0.0.1:1",
	}, nil)
	require.ErrorContains(t, err, "-tags dev")
}
