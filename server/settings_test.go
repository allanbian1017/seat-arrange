package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// read returns settings from these variables, with the ones in changes put on top.
func read(good, changes map[string]string) (*settings, error) {
	return readSettings(func(name string) string {
		if value, ok := changes[name]; ok {
			return value
		}
		return good[name]
	})
}

func TestSettingsOfTheRealSite(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	key, short := filepath.Join(folder, "key"), filepath.Join(folder, "short")
	require.NoError(t, os.WriteFile(key, []byte(strings.Repeat("k", 32)), 0o600))
	require.NoError(t, os.WriteFile(short, []byte("k"), 0o600))
	good := map[string]string{
		"ADMIN_EMAIL":      "Admin@school.example",
		"GOOGLE_CLIENT_ID": "client",
		"WEB_ORIGIN":       "https://Seat.example/",
		"JWT_KEY_FILE":     key,
	}
	set, err := read(good, nil)
	require.NoError(t, err)
	assert.Equal(t, admin, set.admin)
	assert.Equal(t, "https://seat.example", set.webOrigin)
	assert.Nil(t, set.test, "nobody may sign in without Google here")

	for name, changes := range map[string]map[string]string{
		"no admin":                            {"ADMIN_EMAIL": ""},
		"no Google client":                    {"GOOGLE_CLIENT_ID": ""},
		"no address":                          {"WEB_ORIGIN": ""},
		"no https":                            {"WEB_ORIGIN": "http://seat.example"},
		"no key":                              {"JWT_KEY_FILE": "/none"},
		"a short key":                         {"JWT_KEY_FILE": short},
		"sign-in without Google on real data": {"DEV_SIGN_IN": "1"},
	} {
		_, err := read(good, changes)
		require.Error(t, err, "started with "+name)
	}
}

func TestSettingsForTests(t *testing.T) {
	t.Parallel()
	set, err := read(map[string]string{
		"ADMIN_EMAIL":             admin,
		"DEV_SIGN_IN":             "1",
		"WEB_ORIGIN":              "http://localhost:5173",
		"FIRESTORE_EMULATOR_HOST": "127.0.0.1:1",
	}, nil)
	require.NoError(t, err)
	assert.NotNil(t, set.test)
	assert.Len(t, set.key, 32)
	assert.Equal(t, "http://localhost:5173", set.webOrigin)
}
