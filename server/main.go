// The server for the seating chart site. It signs teachers in and keeps their charts in Firestore.
// The website is only files, and is served elsewhere. The server's settings come from the
// environment; see docs/google-cloud.md.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"cloud.google.com/go/firestore"
	"seats/domain"
	"seats/handler"
	"seats/repo"
	"seats/service"
	"seats/usecase"
)

// Set by the deploy script, so it can tell that the new version is the one answering.
var version = "dev"

// site is the whole server, put together. See docs/server-packages.md.
type site struct {
	handler  http.Handler
	now      func() time.Time
	cleaning domain.CleaningUsecase
}

func newSite(set *settings, db *firestore.Client, google service.GoogleService) *site {
	store := repo.New(db)
	now := set.now
	var test domain.TestClock
	if set.dev {
		clock := usecase.NewTestClock()
		now, test = clock.Now, clock
	}
	h := handler.New(handler.UseCases{
		Access: usecase.NewAccess(store, google, set.admin, set.key),
		Charts: usecase.NewCharts(store),
	}, handler.Settings{
		Now:       now,
		ClientID:  set.clientID,
		WebOrigin: set.webOrigin,
		Version:   version,
		Test:      test,
	})
	return &site{handler: h.Routes(), now: now, cleaning: usecase.NewCleaning(store)}
}

func run() (err error) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	set, err := readSettings(os.Getenv)
	if err != nil {
		return err
	}
	db, err := firestore.NewClient(ctx, set.project)
	if err != nil {
		return fmt.Errorf("connect to Firestore: %w", err)
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	s := newSite(set, db, service.New(set.clientID))

	address := os.Getenv("ADDRESS")
	if address == "" {
		address = "127.0.0.1:8080"
	}
	web := &http.Server{
		Addr:              address,
		Handler:           s.handler,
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
func (s *site) work(ctx context.Context) {
	clean := time.NewTicker(time.Hour)
	defer clean.Stop()
	s.try(ctx, "clean-up", s.cleaning.Clean)
	for {
		select {
		case <-ctx.Done():
			return
		case <-clean.C:
			s.try(ctx, "clean-up", s.cleaning.Clean)
		}
	}
}

func (s *site) try(ctx context.Context, name string, job func(context.Context, int64) error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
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
