package usecase

import (
	"context"
	"sync/atomic"
	"time"

	"seats/domain"
)

// TestClock lets tests move the server's time forward instead of waiting. See DEV_SIGN_IN in
// settings.go.
type TestClock struct {
	before func(ctx context.Context, at int64) error

	ahead atomic.Int64
}

var _ domain.TestClock = (*TestClock)(nil)

// NewTestClock returns a clock that shows the real time until it is moved. Each time, it first
// tells before where it will move to.
func NewTestClock(before func(ctx context.Context, at int64) error) *TestClock {
	return &TestClock{before: before}
}

func (c *TestClock) Now() time.Time { return time.Now().Add(time.Duration(c.ahead.Load())) }

// Skip moves the clock to a later time, and tells what time it is.
func (c *TestClock) Skip(ctx context.Context, seconds int64) (now int64, err error) {
	if seconds > 0 {
		if err := c.before(ctx, c.Now().Unix()+seconds); err != nil {
			return 0, err
		}
		c.ahead.Add(int64(time.Duration(seconds) * time.Second))
	}
	return c.Now().Unix(), nil
}
