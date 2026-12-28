package usecase

import (
	"sync/atomic"
	"time"

	"seats/domain"
)

// TestClock lets tests move the server's time forward instead of waiting. See DEV_SIGN_IN in
// settings.go.
type TestClock struct{ ahead atomic.Int64 }

var _ domain.TestClock = (*TestClock)(nil)

// NewTestClock returns a clock that shows the real time until it is moved.
func NewTestClock() *TestClock { return &TestClock{} }

func (c *TestClock) Now() time.Time { return time.Now().Add(time.Duration(c.ahead.Load())) }

// Skip moves the clock to a later time, and tells what time it is.
func (c *TestClock) Skip(seconds int64) (now int64) {
	if seconds > 0 {
		c.ahead.Add(int64(time.Duration(seconds) * time.Second))
	}
	return c.Now().Unix()
}
