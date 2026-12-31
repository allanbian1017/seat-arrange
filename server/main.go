// The server for the seating chart site. It signs teachers in, keeps their charts in Firestore and
// runs student turns. The website is only files, and is served elsewhere. The server's settings
// come from the environment; see docs/infra-setup-guide.md.
package main

//go:generate go run github.com/vektra/mockery/v3@v3.9.2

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

// newSite puts the whole server together. See docs/server-packages.md.
func newSite(set *settings, db *firestore.Client, google service.GoogleService) http.Handler {
	store := repo.New(db)
	now := set.now
	var test domain.TestClock
	if set.dev {
		clock := usecase.NewTestClock()
		now, test = clock.Now, clock
	}
	access := usecase.NewAccess(store, google, set.admin, set.key, now)
	return handler.New(handler.UseCases{
		Access:       access,
		Charts:       usecase.NewCharts(store, now),
		Rounds:       usecase.NewRounds(store, access, now),
		StudentTurns: usecase.NewStudentTurns(store, now),
	}, handler.Settings{
		ClientID:  set.clientID,
		WebOrigin: set.webOrigin,
		Version:   version,
		Test:      test,
	}).Routes()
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

	address := os.Getenv("ADDRESS")
	if address == "" {
		address = "127.0.0.1:8080"
	}
	web := &http.Server{
		Addr:              address,
		Handler:           newSite(set, db, service.New(set.clientID)),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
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
	return web.Shutdown(end)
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
