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
	uptime domain.UptimeUsecase

	ahead atomic.Int64
}

var _ domain.TestClock = (*TestClock)(nil)

// NewTestClock returns a clock that shows the real time until it is moved.
func NewTestClock(uptime domain.UptimeUsecase) *TestClock { return &TestClock{uptime: uptime} }

func (c *TestClock) Now() time.Time { return time.Now().Add(time.Duration(c.ahead.Load())) }

// Skip moves the clock to a later time, and tells what time it is.
func (c *TestClock) Skip(ctx context.Context, seconds int64) (now int64, err error) {
	if seconds > 0 {
		// Only the clock moves; the server did not stop. So the heartbeat goes ahead first.
		if err := c.uptime.Record(ctx, c.Now().Unix()+seconds); err != nil {
			return 0, err
		}
		c.ahead.Add(int64(time.Duration(seconds) * time.Second))
	}
	return c.Now().Unix(), nil
}
