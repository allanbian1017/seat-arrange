package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"seats/domain"
	"seats/usecase"
)

func TestClockOnlyMovesForward(t *testing.T) {
	t.Parallel()
	var told int64
	var err error
	clock := usecase.NewTestClock(func(_ context.Context, at int64) error {
		told = at
		return err
	})
	assert.WithinDuration(t, time.Now(), clock.Now(), time.Minute)

	_, err = clock.Skip(t.Context(), domain.Day)
	require.NoError(t, err)
	assert.InDelta(t, clock.Now().Unix(), told, 60, "told before the clock moved")
	_, err = clock.Skip(t.Context(), -domain.Day)
	require.NoError(t, err)
	assert.WithinDuration(t, time.Now().Add(24*time.Hour), clock.Now(), time.Minute)

	err = errBroken
	_, err = clock.Skip(t.Context(), domain.Day)
	require.ErrorIs(t, err, errBroken)
	assert.WithinDuration(t, time.Now().Add(24*time.Hour), clock.Now(), time.Minute)
}
