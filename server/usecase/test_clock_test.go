package usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"seats/domain"
	"seats/mocks"
	"seats/usecase"
)

func TestClockOnlyMovesForward(t *testing.T) {
	t.Parallel()
	uptime := mocks.NewMockUptimeUsecase(t)
	clock := usecase.NewTestClock(uptime)
	assert.WithinDuration(t, time.Now(), clock.Now(), time.Minute)

	uptime.EXPECT().Record(mock.Anything, mock.Anything).Return(nil).Once()
	_, err := clock.Skip(t.Context(), domain.Day)
	require.NoError(t, err)
	_, err = clock.Skip(t.Context(), -domain.Day)
	require.NoError(t, err)
	assert.WithinDuration(t, time.Now().Add(24*time.Hour), clock.Now(), time.Minute)

	uptime.EXPECT().Record(mock.Anything, mock.Anything).Return(errBroken).Once()
	_, err = clock.Skip(t.Context(), domain.Day)
	require.ErrorIs(t, err, errBroken)
	assert.WithinDuration(t, time.Now().Add(24*time.Hour), clock.Now(), time.Minute)
}
