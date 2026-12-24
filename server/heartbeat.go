package main

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"seats/turns"
)

const beatEvery = 20 * time.Second

// heartbeat remembers when the server last worked, so students get back the time that a stop took from them
// (R66). A stop is a server that was off, or one that could not reach the database.
type heartbeat struct {
	mu   sync.Mutex
	last atomic.Int64 // 0 until it has been read from the database
}

type beatDoc struct {
	At int64 `firestore:"at"`
}

func (s *Server) beatRef() *firestore.DocumentRef { return s.db.Collection("system").Doc("heartbeat") }

// awake has to succeed before anyone gets an answer about turns. Normally it does nothing. After a long gap
// it first moves the periods of every running round back.
func (s *Server) awake(ctx context.Context, now int64) error {
	if last := s.heart.last.Load(); last != 0 && now-last <= turns.ShortStop {
		return nil
	}
	s.heart.mu.Lock()
	defer s.heart.mu.Unlock()
	return s.wake(ctx, now)
}

func (s *Server) wake(ctx context.Context, now int64) error {
	last := s.heart.last.Load()
	if last == 0 {
		doc, err := s.beatRef().Get(ctx)
		switch {
		case status.Code(err) == codes.NotFound:
			last = now // the very first start
		case err != nil:
			return err
		default:
			var beat beatDoc
			if err := doc.DataTo(&beat); err != nil {
				return err
			}
			last = beat.At
		}
	}
	if now-last <= turns.ShortStop {
		s.heart.last.Store(last)
		return nil
	}
	err := s.eachRunning(ctx, func(r *Round) { r.Stopped(last, now) })
	if err != nil {
		return err // tried again before the next answer; rounds that were already moved stay as they are
	}
	return s.record(ctx, now)
}

func (s *Server) record(ctx context.Context, now int64) error {
	if _, err := s.beatRef().Set(ctx, beatDoc{now}); err != nil {
		return err
	}
	s.heart.last.Store(now)
	return nil
}

// beat records that the server works at this moment.
func (s *Server) beat(ctx context.Context, now int64) error {
	s.heart.mu.Lock()
	defer s.heart.mu.Unlock()
	if err := s.wake(ctx, now); err != nil {
		return err
	}
	if now <= s.heart.last.Load() {
		return nil
	}
	return s.record(ctx, now)
}

// eachRunning changes every running round, each in its own transaction.
func (s *Server) eachRunning(ctx context.Context, change func(*Round)) error {
	docs, err := s.db.Collection("rounds").Where("status", "==", turns.Running).Documents(ctx).GetAll()
	if err != nil {
		return err
	}
	for _, found := range docs {
		// Most rounds have nothing to settle at any one minute. Look before starting a transaction.
		var round Round
		if err := found.DataTo(&round); err != nil {
			return err
		}
		before := round.Round
		change(&round)
		if same(before, round.Round) {
			continue
		}
		err := s.db.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
			round, err := s.getRound(tx.Get, found.Ref.ID)
			if err != nil {
				return err
			}
			change(round)
			return tx.Set(found.Ref, round)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// settleAll moves turns on even when no page is open.
func (s *Server) settleAll(ctx context.Context, now int64) error {
	if err := s.awake(ctx, now); err != nil {
		return err
	}
	return s.eachRunning(ctx, func(r *Round) { r.Settle(now) })
}
