package usecase

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"sync/atomic"

	"seats/domain"
	"seats/domain/turns"
	"seats/repo"
)

// Uptime remembers when the server last worked, so students get back the time that a stop took
// from them (R66). A stop is a server that was off, or one that could not reach the database.
type Uptime struct {
	repo repo.Repo

	mu   sync.Mutex
	last atomic.Int64 // 0 until it has been read from the database
}

var _ domain.UptimeUsecase = (*Uptime)(nil)

// NewUptime returns an Uptime that has not looked into store yet.
func NewUptime(store repo.Repo) *Uptime { return &Uptime{repo: store} }

// Awake has to succeed before anyone gets an answer about turns. Normally it does nothing. After a
// long gap it first moves the periods of every running round back.
func (u *Uptime) Awake(ctx context.Context, now int64) error {
	if last := u.last.Load(); last != 0 && now-last <= turns.ShortStop {
		return nil
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.wake(ctx, now)
}

func (u *Uptime) wake(ctx context.Context, now int64) error {
	last := u.last.Load()
	if last == 0 {
		var err error
		if last, err = u.repo.Heartbeat(ctx); errors.Is(err, domain.ErrNotFound) {
			last = now // the very first start
		} else if err != nil {
			return err
		}
	}
	if now-last <= turns.ShortStop {
		u.last.Store(last)
		return nil
	}
	if err := u.makeUp(ctx, last, now); err != nil {
		// Tried again before the next answer. Rounds that were already moved stay as they are.
		return err
	}
	return u.Record(ctx, now)
}

// makeUp gives every running round back the time between two moments.
func (u *Uptime) makeUp(ctx context.Context, from, to int64) error {
	return u.eachRunning(ctx, func(r *domain.Round) { r.Stopped(from, to) })
}

// Record stores that the server works at this moment.
func (u *Uptime) Record(ctx context.Context, now int64) error {
	if err := u.repo.SaveHeartbeat(ctx, now); err != nil {
		return err
	}
	u.last.Store(now)
	return nil
}

// Beat is Record for a server that may have been away.
func (u *Uptime) Beat(ctx context.Context, now int64) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if err := u.wake(ctx, now); err != nil {
		return err
	}
	if now <= u.last.Load() {
		return nil
	}
	return u.Record(ctx, now)
}

// Settle moves turns on even when no page is open.
func (u *Uptime) Settle(ctx context.Context, now int64) error {
	if err := u.Awake(ctx, now); err != nil {
		return err
	}
	return u.eachRunning(ctx, func(r *domain.Round) { r.Settle(now) })
}

// eachRunning changes every running round, each in a step of its own.
func (u *Uptime) eachRunning(ctx context.Context, change func(*domain.Round)) error {
	rounds, err := u.repo.RunningRounds(ctx)
	if err != nil {
		return err
	}
	for _, found := range rounds {
		// Most rounds have nothing to settle at any one minute. Look before starting a
		// transaction.
		before := found.Round
		change(&found)
		if same(before, found.Round) {
			continue
		}
		err := u.repo.InOneStep(ctx, func(tx repo.Tx) error {
			round, err := tx.Round(found.Link)
			if err != nil {
				return err
			}
			change(round)
			return tx.SaveRound(round)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// same reports whether nothing but the moment of settling differs, so there is nothing worth
// storing.
func same(a, b turns.Round) bool {
	a.SettledAt = b.SettledAt
	return reflect.DeepEqual(a, b)
}
