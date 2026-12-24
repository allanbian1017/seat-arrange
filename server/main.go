// The server for the seating chart site. It hands out the website, signs teachers in, keeps their charts in
// Firestore and runs student turns. Its settings come from the environment; see docs/google-cloud.md.
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"cloud.google.com/go/firestore"

	"seats/handler"
	"seats/model"
	"seats/repo"
	"seats/service"
	"seats/usecase"
)

// Set by the deploy script, so it can tell that the new version is the one answering.
var version = "dev"

// settings come from the environment.
type settings struct {
	admin    string // email address
	clientID string // of Google sign-in
	key      []byte // signs our own tokens
	origin   string // the site's address, https://…; empty on a developer's computer
	webDir   string // the built website
	project  string // of Firestore

	now  func() time.Time
	test *usecase.TestClock // only with DEV_SIGN_IN
}

func readSettings(env func(string) string) (*settings, error) {
	set := &settings{admin: model.EmailKey(env("ADMIN_EMAIL")), clientID: env("GOOGLE_CLIENT_ID"),
		webDir: env("WEB_DIR"), project: env("GOOGLE_CLOUD_PROJECT"), now: time.Now}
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
			return nil, errors.New("DEV_SIGN_IN only works with the local test database (FIRESTORE_EMULATOR_HOST)")
		}
		set.test = &usecase.TestClock{}
		set.now = set.test.Now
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
	set.origin = "https://" + origin.Host
	if set.key, err = os.ReadFile(env("JWT_KEY_FILE")); err != nil {
		return nil, fmt.Errorf("JWT_KEY_FILE: %w", err)
	}
	if len(set.key) < 32 {
		return nil, errors.New("the key in JWT_KEY_FILE is shorter than 32 bytes")
	}
	return set, nil
}

// site is the whole server, put together. See docs/server-packages.md.
type site struct {
	*handler.Handler
	cleaning *usecase.Cleaning
}

func newSite(set *settings, db *firestore.Client, google usecase.Google) *site {
	store := repo.New(db)
	uptime := &usecase.Uptime{Repo: store}
	access := &usecase.Access{Repo: store, Google: google, Admin: set.admin, Key: set.key}
	return &site{
		Handler: &handler.Handler{
			Access:   access,
			Charts:   &usecase.Charts{Repo: store, Access: access},
			Students: usecase.NewStudents(store, uptime),
			Uptime:   uptime,
			Now:      set.now, ClientID: set.clientID, Origin: set.origin, Secure: set.origin != "",
			WebDir: set.webDir, Version: version, Test: set.test,
		},
		cleaning: &usecase.Cleaning{Repo: store},
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	set, err := readSettings(os.Getenv)
	if err != nil {
		return err
	}
	db, err := firestore.NewClient(ctx, set.project)
	if err != nil {
		return fmt.Errorf("Firestore: %w", err)
	}
	defer db.Close()
	s := newSite(set, db, service.Google{ClientID: set.clientID})

	address := os.Getenv("ADDRESS")
	if address == "" {
		address = "127.0.0.1:8080"
	}
	web := &http.Server{
		Addr:              address,
		Handler:           s.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	background := make(chan struct{})
	go func() { defer close(background); s.work(ctx) }()

	failed := make(chan error, 1)
	go func() { failed <- web.ListenAndServe() }()
	log.Printf("Version %s, ready at %s", version, address)
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	// Answer what has already arrived, then stop.
	end, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err = web.Shutdown(end)
	<-background
	return err
}

const beatEvery = 20 * time.Second

// work does what nobody asks for, until ctx ends.
func (s *site) work(ctx context.Context) {
	beat, settle, clean := time.NewTicker(beatEvery), time.NewTicker(time.Minute), time.NewTicker(time.Hour)
	defer beat.Stop()
	defer settle.Stop()
	defer clean.Stop()
	s.try(ctx, "heartbeat", s.Uptime.Beat)
	s.try(ctx, "clean-up", s.cleaning.Clean)
	for {
		select {
		case <-ctx.Done():
			// So that a planned restart is known to the second.
			last, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			s.try(last, "last heartbeat", s.Uptime.Beat)
			return
		case <-beat.C:
			s.try(ctx, "heartbeat", s.Uptime.Beat)
		case <-settle.C:
			s.try(ctx, "turns", s.Uptime.Settle)
		case <-clean.C:
			s.try(ctx, "clean-up", s.cleaning.Clean)
		}
	}
}

func (s *site) try(ctx context.Context, name string, job func(context.Context, int64) error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	if err := job(ctx, s.Now().Unix()); err != nil && ctx.Err() == nil {
		log.Printf("%s: %v", name, err)
	}
}

func main() {
	if len(os.Args) > 1 && strings.TrimLeft(os.Args[1], "-") == "version" {
		fmt.Println(version)
		return
	}
	if err := run(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
