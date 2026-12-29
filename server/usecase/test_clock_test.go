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
	clock := usecase.NewTestClock()
	assert.WithinDuration(t, time.Now(), clock.Now(), time.Minute)
	tomorrow := time.Now().Add(24 * time.Hour)
	assert.InDelta(t, tomorrow.Unix(), clock.Skip(domain.Day), 60)
	assert.InDelta(t, tomorrow.Unix(), clock.Skip(-domain.Day), 60)
	assert.WithinDuration(t, tomorrow, clock.Now(), time.Minute)
}
