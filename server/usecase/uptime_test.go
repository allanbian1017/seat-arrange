package usecase_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"seats/domain"
	"seats/domain/turns"
	"seats/mocks"
	"seats/usecase"
)

func newUptime(t *testing.T) (*usecase.Uptime, *mocks.MockRepo) {
	t.Helper()
	repo := mocks.NewMockRepo(t)
	return usecase.NewUptime(repo), repo
}

func TestAwakeAfterAShortStopChangesNothing(t *testing.T) {
	t.Parallel()
	uptime, repo := newUptime(t)
	repo.EXPECT().Heartbeat(mock.Anything).Return(now-turns.ShortStop, nil).Once()
	require.NoError(t, uptime.Awake(t.Context(), now))
	assert.NoError(t, uptime.Awake(t.Context(), now), "it asks the database only once")
}

func TestTheVeryFirstStart(t *testing.T) {
	t.Parallel()
	uptime, repo := newUptime(t)
	repo.EXPECT().Heartbeat(mock.Anything).Return(0, domain.ErrNotFound).Once()
	assert.NoError(t, uptime.Awake(t.Context(), now))
}

func TestAwakeAfterALongStop(t *testing.T) { // R66
	t.Parallel()
	uptime, repo := newUptime(t)
	round := roundOf(stored())
	repo.EXPECT().Heartbeat(mock.Anything).Return(now+60, nil)
	repo.EXPECT().RunningRounds(mock.Anything).Return([]domain.Round{*round}, nil).Once()
	tx := expectStep(t, repo)
	tx.EXPECT().Round(round.Link).Return(round, nil)
	tx.EXPECT().SaveRound(round).Return(nil)
	repo.EXPECT().SaveHeartbeat(mock.Anything, now+300).Return(nil).Once()

	require.NoError(t, uptime.Awake(t.Context(), now+300))
	start, end, _ := round.Period("s2")
	assert.Equal(t, now+300, start, "a full period, from the moment the server is back")
	assert.Equal(t, now+300+limit, end)
	start, _, _ = round.Period("s3")
	assert.Equal(t, now+300+limit, start)
}

func TestAStopIsTriedAgainAfterAnError(t *testing.T) {
	t.Parallel()
	uptime, repo := newUptime(t)
	repo.EXPECT().Heartbeat(mock.Anything).Return(0, errBroken).Once()
	require.ErrorIs(t, uptime.Awake(t.Context(), now), errBroken)
	repo.EXPECT().Heartbeat(mock.Anything).Return(now-300, nil)
	repo.EXPECT().RunningRounds(mock.Anything).Return(nil, errBroken).Once()
	require.ErrorIs(t, uptime.Awake(t.Context(), now), errBroken)

	repo.EXPECT().RunningRounds(mock.Anything).Return(nil, nil).Once()
	repo.EXPECT().SaveHeartbeat(mock.Anything, now).Return(errBroken).Once()
	require.ErrorIs(t, uptime.Awake(t.Context(), now), errBroken)

	repo.EXPECT().RunningRounds(mock.Anything).Return(nil, nil).Once()
	repo.EXPECT().SaveHeartbeat(mock.Anything, now).Return(nil).Once()
	assert.NoError(t, uptime.Awake(t.Context(), now))
}

// The server stops again before it could record that it is back.
func TestAStopIsMadeUpForOnce(t *testing.T) {
	t.Parallel()
	round := roundOf(stored())
	for i, back := range []int64{now + 300, now + 320} {
		uptime, repo := newUptime(t)
		repo.EXPECT().Heartbeat(mock.Anything).Return(now+60, nil)
		repo.EXPECT().RunningRounds(mock.Anything).Return([]domain.Round{*round}, nil)
		if i == 0 { // the second time, there is nothing left to change
			tx := expectStep(t, repo)
			tx.EXPECT().Round(round.Link).Return(round, nil)
			tx.EXPECT().SaveRound(round).Return(nil)
		}
		repo.EXPECT().SaveHeartbeat(mock.Anything, back).Return(errBroken)
		require.ErrorIs(t, uptime.Awake(t.Context(), back), errBroken)
		start, _, _ := round.Period("s2")
		assert.Equal(t, now+300, start)
	}
}

// The server kept running, but no heartbeat got through to the database.
func TestAnUnreachableDatabaseCountsAsAStop(t *testing.T) {
	t.Parallel()
	uptime, repo := newUptime(t)
	round := roundOf(stored())
	repo.EXPECT().Heartbeat(mock.Anything).Return(now, nil).Once()
	require.NoError(t, uptime.Awake(t.Context(), now))
	repo.EXPECT().RunningRounds(mock.Anything).Return([]domain.Round{*round}, nil)
	tx := expectStep(t, repo)
	tx.EXPECT().Round(round.Link).Return(round, nil)
	tx.EXPECT().SaveRound(round).Return(nil)
	repo.EXPECT().SaveHeartbeat(mock.Anything, now+300).Return(nil)
	require.NoError(t, uptime.Awake(t.Context(), now+300))
	start, _, _ := round.Period("s2")
	assert.Equal(t, now+300, start)
}

func TestBeat(t *testing.T) {
	t.Parallel()
	uptime, repo := newUptime(t)
	repo.EXPECT().Heartbeat(mock.Anything).Return(now, nil).Once()
	repo.EXPECT().SaveHeartbeat(mock.Anything, now+20).Return(nil).Once()
	require.NoError(t, uptime.Beat(t.Context(), now+20))
	assert.NoError(t, uptime.Beat(t.Context(), now+19), "it never goes back")
}

func TestSettle(t *testing.T) { // R45
	t.Parallel()
	uptime, repo := newUptime(t)
	repo.EXPECT().Heartbeat(mock.Anything).Return(now+limit, nil).Once()
	missed, quiet := roundOf(stored()), roundOf(stored())
	quiet.Queue[0].Start += limit
	quiet.Queue[1].Start += limit
	repo.EXPECT().RunningRounds(mock.Anything).Return([]domain.Round{*missed, *quiet}, nil)
	tx := expectStep(t, repo)
	tx.EXPECT().Round(missed.Link).Return(missed, nil)
	tx.EXPECT().
		SaveRound(missed).
		Return(nil)
		// nothing happened in the other one, so it is not stored
	require.NoError(t, uptime.Settle(t.Context(), now+limit))
	assert.Equal(t, "s3", missed.Choosing(now+limit))
}
