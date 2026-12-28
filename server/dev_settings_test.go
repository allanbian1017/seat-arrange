//go:build dev

package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDevSettings(t *testing.T) {
	t.Parallel()
	good := map[string]string{
		"ADMIN_EMAIL":             admin,
		"DEV_SIGN_IN":             "1",
		"WEB_ORIGIN":              "http://localhost:5173",
		"FIRESTORE_EMULATOR_HOST": "127.0.0.1:1",
	}
	set, err := read(good, nil)
	require.NoError(t, err)
	assert.True(t, set.dev)
	assert.Len(t, set.key, 32)
	assert.Equal(t, "http://localhost:5173", set.webOrigin)

	_, err = read(good, map[string]string{"FIRESTORE_EMULATOR_HOST": ""})
	require.ErrorContains(t, err, "FIRESTORE_EMULATOR_HOST", "never on real data")
}
