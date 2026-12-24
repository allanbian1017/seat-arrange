package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"os"
	"time"

	"cloud.google.com/go/firestore"
	"seats/domain"
	"seats/usecase"
)

// settings come from the environment.
type settings struct {
	admin    string // email address
	clientID string // of Google sign-in
	key      []byte // signs our own tokens
	secure   bool   // the site is reached over https
	webDir   string // the built website
	project  string // of Firestore

	now func() time.Time
	// Only with DEV_SIGN_IN. An interface, so that "none" is still nil when the handler has it.
	test domain.TestClock
}

func readSettings(env func(string) string) (*settings, error) {
	set := &settings{
		admin:    domain.EmailKey(env("ADMIN_EMAIL")),
		clientID: env("GOOGLE_CLIENT_ID"),
		webDir:   env("WEB_DIR"),
		project:  env("GOOGLE_CLOUD_PROJECT"),
		now:      time.Now,
	}
	if set.webDir == "" {
		set.webDir = "dist"
	}
	if set.project == "" {
		set.project = firestore.DetectProjectID
	}
	if set.admin == "" {
		return nil, errors.New("ADMIN_EMAIL must be the admin's Google email address")
	}
	if env("DEV_SIGN_IN") == "1" {
		// Anyone could sign in as anyone, so this must never run on real data.
		if env("FIRESTORE_EMULATOR_HOST") == "" {
			return nil, errors.New(
				"DEV_SIGN_IN only works with the local test database (FIRESTORE_EMULATOR_HOST)")
		}
		clock := &usecase.TestClock{}
		set.now, set.test = clock.Now, clock
		set.key = make([]byte, 32)
		_, err := rand.Read(set.key)
		return set, err
	}
	if set.clientID == "" {
		return nil, errors.New("GOOGLE_CLIENT_ID is missing")
	}
	origin, err := url.Parse(env("SITE_ORIGIN"))
	if err != nil || origin.Scheme != "https" || origin.Host == "" {
		return nil, errors.New("SITE_ORIGIN must be the site's https address")
	}
	set.secure = true
	if set.key, err = os.ReadFile(env("JWT_KEY_FILE")); err != nil {
		return nil, fmt.Errorf("JWT_KEY_FILE: %w", err)
	}
	if len(set.key) < 32 {
		return nil, errors.New("the key in JWT_KEY_FILE is shorter than 32 bytes")
	}
	return set, nil
}
