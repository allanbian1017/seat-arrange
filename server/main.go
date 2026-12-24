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
)

// Set by the deploy script, so it can tell that the new version is the one answering.
var version = "dev"

type Server struct {
	db       *firestore.Client
	now      func() time.Time
	admin    string // email address
	clientID string // of Google sign-in
	key      []byte // signs our own tokens
	origin   string // the site's address, https://…; empty on a developer's computer
	secure   bool   // the site is reached over https
	webDir   string // the built website
	dev      *devClock

	heart heartbeat
	guard guard

	verifyGoogle func(ctx context.Context, token string) (email string, err error)
}

func newServer(db *firestore.Client, now func() time.Time) *Server {
	return &Server{db: db, now: now, guard: guard{visitors: map[string]*visitor{}, links: map[string]bool{}}}
}

func setup(ctx context.Context, env func(string) string) (*Server, error) {
	s := newServer(nil, time.Now)
	s.webDir, s.clientID = env("WEB_DIR"), env("GOOGLE_CLIENT_ID")
	if s.webDir == "" {
		s.webDir = "dist"
	}
	if s.admin = emailKey(env("ADMIN_EMAIL")); s.admin == "" {
		return nil, errors.New("ADMIN_EMAIL must be the admin's Google email address")
	}
	if env("DEV_SIGN_IN") == "1" {
		// Anyone could sign in as anyone, so this must never run on real data.
		if env("FIRESTORE_EMULATOR_HOST") == "" {
			return nil, errors.New("DEV_SIGN_IN only works with the local test database (FIRESTORE_EMULATOR_HOST)")
		}
		s.dev = &devClock{}
		s.now = s.dev.now
		s.key = make([]byte, 32)
		if _, err := rand.Read(s.key); err != nil {
			return nil, err
		}
	} else {
		if s.clientID == "" {
			return nil, errors.New("GOOGLE_CLIENT_ID is missing")
		}
		origin, err := url.Parse(env("SITE_ORIGIN"))
		if err != nil || origin.Scheme != "https" || origin.Host == "" {
			return nil, errors.New("SITE_ORIGIN must be the site's https address")
		}
		s.origin, s.secure = "https://"+origin.Host, true
		if s.key, err = os.ReadFile(env("JWT_KEY_FILE")); err != nil {
			return nil, fmt.Errorf("JWT_KEY_FILE: %w", err)
		}
		if len(s.key) < 32 {
			return nil, errors.New("the key in JWT_KEY_FILE is shorter than 32 bytes")
		}
	}
	s.verifyGoogle = s.checkGoogleToken

	project := env("GOOGLE_CLOUD_PROJECT")
	if project == "" {
		project = firestore.DetectProjectID
	}
	db, err := firestore.NewClient(ctx, project)
	if err != nil {
		return nil, fmt.Errorf("Firestore: %w", err)
	}
	s.db = db
	return s, nil
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	s, err := setup(ctx, os.Getenv)
	if err != nil {
		return err
	}
	defer s.db.Close()

	address := os.Getenv("ADDRESS")
	if address == "" {
		address = "127.0.0.1:8080"
	}
	web := &http.Server{
		Addr:              address,
		Handler:           s.routes(),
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

// work does what nobody asks for, until ctx ends.
func (s *Server) work(ctx context.Context) {
	beat, settle, clean := time.NewTicker(beatEvery), time.NewTicker(time.Minute), time.NewTicker(time.Hour)
	defer beat.Stop()
	defer settle.Stop()
	defer clean.Stop()
	s.try(ctx, "heartbeat", s.beat)
	s.try(ctx, "clean-up", s.clean)
	for {
		select {
		case <-ctx.Done():
			// So that a planned restart is known to the second.
			last, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			s.try(last, "last heartbeat", s.beat)
			return
		case <-beat.C:
			s.try(ctx, "heartbeat", s.beat)
		case <-settle.C:
			s.try(ctx, "turns", s.settleAll)
		case <-clean.C:
			s.try(ctx, "clean-up", s.clean)
		}
	}
}

func (s *Server) try(ctx context.Context, name string, job func(context.Context, int64) error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	if err := job(ctx, s.now().Unix()); err != nil && ctx.Err() == nil {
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
