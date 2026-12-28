package usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"seats/domain"
	"seats/usecase"
)

func TestClockOnlyMovesForward(t *testing.T) {
	t.Parallel()
	var clock usecase.TestClock
	assert.WithinDuration(t, time.Now(), clock.Now(), time.Minute)
	clock.Skip(domain.Day)
	clock.Skip(-domain.Day)
	assert.WithinDuration(t, time.Now().Add(24*time.Hour), clock.Now(), time.Minute)
}
