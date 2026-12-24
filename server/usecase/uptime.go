package usecase

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"sync/atomic"
	"time"

	"seats/model"
	"seats/turns"
)

// Uptime remembers when the server last worked, so students get back the time that a stop took from them
// (R66). A stop is a server that was off, or one that could not reach the database.
type Uptime struct {
	Repo Repo

	mu   sync.Mutex
	last atomic.Int64 // 0 until it has been read from the database
}

// Awake has to succeed before anyone gets an answer about turns. Normally it does nothing. After a long gap
// it first moves the periods of every running round back.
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
		if last, err = u.Repo.Heartbeat(ctx); errors.Is(err, ErrNotFound) {
			last = now // the very first start
		} else if err != nil {
			return err
		}
	}
	if now-last <= turns.ShortStop {
		u.last.Store(last)
		return nil
	}
	if err := u.Stopped(ctx, last, now); err != nil {
		return err // tried again before the next answer; rounds that were already moved stay as they are
	}
	return u.Record(ctx, now)
}

// Stopped gives every running round back the time between two moments.
func (u *Uptime) Stopped(ctx context.Context, from, to int64) error {
	return u.eachRunning(ctx, func(r *model.Round) { r.Stopped(from, to) })
}

// Record stores that the server works at this moment.
func (u *Uptime) Record(ctx context.Context, now int64) error {
	if err := u.Repo.SaveHeartbeat(ctx, now); err != nil {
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
	return u.eachRunning(ctx, func(r *model.Round) { r.Settle(now) })
}

// eachRunning changes every running round, each in a step of its own.
func (u *Uptime) eachRunning(ctx context.Context, change func(*model.Round)) error {
	rounds, err := u.Repo.RunningRounds(ctx)
	if err != nil {
		return err
	}
	for _, found := range rounds {
		// Most rounds have nothing to settle at any one minute. Look before starting a transaction.
		before := found.Round
		change(&found)
		if same(before, found.Round) {
			continue
		}
		err := u.Repo.InOneStep(ctx, func(tx Tx) error {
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

// same reports whether nothing but the moment of settling differs, so there is nothing worth storing.
func same(a, b turns.Round) bool {
	a.SettledAt = b.SettledAt
	return reflect.DeepEqual(a, b)
}

// TestClock lets tests move the server's time forward instead of waiting. See DEV_SIGN_IN in main.go.
type TestClock struct{ ahead atomic.Int64 }

func (c *TestClock) Now() time.Time { return time.Now().Add(time.Duration(c.ahead.Load())) }

// Skip moves the clock to a later time, and tells what time it is.
func (c *TestClock) Skip(ctx context.Context, uptime *Uptime, seconds int64) (now int64, err error) {
	if seconds > 0 {
		// Only the clock moves; the server did not stop. So the heartbeat goes ahead first.
		if err := uptime.Record(ctx, c.Now().Unix()+seconds); err != nil {
			return 0, err
		}
		c.ahead.Add(int64(time.Duration(seconds) * time.Second))
	}
	return c.Now().Unix(), nil
}
