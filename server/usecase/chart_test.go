package usecase_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"seats/domain"
	"seats/domain/turns"
	"seats/mocks"
	"seats/usecase"
)

func newCharts(t *testing.T) (*usecase.Charts, *mocks.MockRepo, *wall) {
	t.Helper()
	repo, clock := mocks.NewMockRepo(t), newWall()
	return usecase.NewCharts(repo, clock.now), repo, clock
}

func byLin() domain.Caller { return domain.Caller{Email: lin} }

// content is a room of 3 × 2 with the students s1 to s3, of whom s1 has the first seat.
func content() domain.Content {
	return domain.Content{
		Title:    "三年甲班",
		Cols:     3,
		Rows:     2,
		Students: []domain.Student{{ID: "s1"}, {ID: "s2"}, {ID: "s3"}},
		Seats:    []*string{new("s1"), nil, nil, nil, nil, nil},
		Locked:   []string{},
	}
}

// moved is content after s1 took another seat.
func moved() domain.Content {
	c := content()
	c.Seats[0], c.Seats[1] = nil, c.Seats[0]
	return c
}

// stored is Lin's chart in the database, at revision 7.
func stored() *domain.Chart {
	return &domain.Chart{
		Content:   content(),
		ID:        domain.NewID(),
		Owner:     lin,
		Revision:  7,
		UpdatedAt: now - domain.Day,
	}
}

func TestCreate(t *testing.T) {
	t.Parallel()
	charts, repo, _ := newCharts(t)
	var kept *domain.Chart
	repo.EXPECT().CreateChart(mock.Anything, mock.Anything).Return(nil).
		Run(func(_ context.Context, chart *domain.Chart) { kept = chart })
	in := content()
	in.Locked = nil
	state, err := charts.Create(t.Context(), byLin(), in)
	require.NoError(t, err)
	assert.Same(t, kept, state.Chart)
	assert.True(t, domain.ValidID(kept.ID))
	assert.Equal(t, &domain.Chart{
		Content: content(), ID: kept.ID, Owner: lin, Revision: 1, UpdatedAt: now,
	}, kept)
}

func TestCreateRefusesABadChart(t *testing.T) {
	t.Parallel()
	charts, _, _ := newCharts(t)
	in := content()
	in.Cols = 13
	_, err := charts.Create(t.Context(), byLin(), in)
	detail := requireRefusal(t, err, domain.Invalid, "invalid")
	assert.Equal(t, domain.Problem("size"), detail)
}

func TestSave(t *testing.T) {
	t.Parallel()
	renamed := content()
	renamed.Title = "new"
	bad := content()
	bad.Seats = nil
	tests := []struct {
		name     string
		stored   func(chart *domain.Chart)
		in       domain.Content
		revision int64
		kind     domain.Kind
		code     string
		detail   func(chart *domain.Chart) any
	}{
		{name: "the newest copy", in: moved(), revision: 7},
		{
			name:     "an old copy",
			in:       moved(),
			revision: 6,
			kind:     domain.Conflict,
			code:     "stale", // R26
			detail: func(chart *domain.Chart) any {
				return &domain.ChartState{Chart: chart, Now: now}
			},
		},
		{
			name: "a bad chart", in: bad, revision: 7, kind: domain.Invalid, code: "invalid",
			detail: func(*domain.Chart) any { return domain.Problem("seats") },
		},
		{
			name: "a deleted chart", stored: func(c *domain.Chart) { c.DeletedAt = new(now) },
			in: moved(), revision: 7, kind: domain.NotFound, code: "not_found",
		},
		{
			name:     "a move while all is locked",
			stored:   func(c *domain.Chart) { c.AllLocked = true },
			in:       moved(),
			revision: 7,
			kind:     domain.Conflict,
			code:     "all_locked", // R59
		},
		{
			name:     "a new title while all is locked",
			stored:   func(c *domain.Chart) { c.AllLocked = true },
			in:       renamed,
			revision: 7,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			charts, repo, _ := newCharts(t)
			chart := stored()
			if tt.stored != nil {
				tt.stored(chart)
			}
			tx := expectTransaction(t, repo)
			tx.EXPECT().Chart(chart.ID).Return(chart, nil)
			if tt.code == "" {
				tx.EXPECT().SaveChart(chart).Return(nil)
			}
			in := &domain.SavedChart{Content: tt.in, Revision: tt.revision}
			state, err := charts.Save(t.Context(), byLin(), chart.ID, in)
			if tt.code != "" {
				detail := requireRefusal(t, err, tt.kind, tt.code)
				if tt.detail != nil {
					assert.Equal(t, tt.detail(chart), detail)
				}
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.in, state.Chart.Content)
			assert.Equal(t, int64(8), state.Chart.Revision)
			assert.Equal(t, now, state.Chart.UpdatedAt)
		})
	}
}

func TestLockAndUnlock(t *testing.T) {
	t.Parallel()
	charts, repo, _ := newCharts(t)
	chart := stored()
	tx := expectTransaction(t, repo)
	tx.EXPECT().Chart(chart.ID).Return(chart, nil)
	tx.EXPECT().SaveChart(chart).Return(nil)

	in := &domain.SavedChart{Content: moved(), Revision: 7}
	noTurns := domain.RoundRef{ChartID: chart.ID}
	state, err := charts.Lock(t.Context(), byLin(), noTurns, in) // R32: saves first
	require.NoError(t, err)
	assert.True(t, state.Chart.AllLocked)
	assert.Equal(t, moved(), state.Chart.Content)

	_, err = charts.Unlock(t.Context(), byLin(), chart.ID, in)
	requireRefusal(t, err, domain.Conflict, "stale")
	in.Revision = state.Chart.Revision
	state, err = charts.Unlock(t.Context(), byLin(), chart.ID, in)
	require.NoError(t, err)
	assert.False(t, state.Chart.AllLocked)
}

func TestDeleteAndRestore(t *testing.T) {
	t.Parallel()
	charts, repo, clock := newCharts(t)
	chart := stored()
	tx := expectTransaction(t, repo)
	tx.EXPECT().Chart(chart.ID).Return(chart, nil)
	tx.EXPECT().SaveChart(chart).Return(nil)
	reader := expectRead(t, repo)
	reader.EXPECT().Chart(chart.ID).Return(chart, nil)
	at := func(later int64) domain.Caller {
		clock.seconds = now + later
		return byLin()
	}

	require.NoError(t, charts.Delete(t.Context(), at(0), chart.ID))
	assert.Equal(t, new(now), chart.DeletedAt)
	_, err := charts.Open(t.Context(), at(1), chart.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)

	require.NoError(t, charts.Delete(t.Context(), at(5), chart.ID))
	assert.Equal(t, new(now), chart.DeletedAt, "deleting twice keeps the first time")

	require.NoError(t, charts.Restore(t.Context(), at(365*domain.Day), chart.ID)) // R50
	assert.Nil(t, chart.DeletedAt)
	state, err := charts.Open(t.Context(), at(365*domain.Day), chart.ID)
	require.NoError(t, err)
	assert.Same(t, chart, state.Chart)
}

func TestSomeoneElsesChartIsNotFound(t *testing.T) { // R49
	t.Parallel()
	charts, repo, _ := newCharts(t)
	chart := stored()
	expectTransaction(t, repo).EXPECT().Chart(chart.ID).Return(chart, nil)
	expectRead(t, repo).EXPECT().Chart(chart.ID).Return(chart, nil)
	in := &domain.SavedChart{Content: content(), Revision: 7}
	by := domain.Caller{Email: chen}
	for name, try := range chartFunctions(charts, by, in) {
		require.ErrorIs(t, try(t.Context(), chart.ID), domain.ErrNotFound, name)
	}
}

// What cannot be one of our names is refused without looking it up.
func TestBadChartNames(t *testing.T) {
	t.Parallel()
	charts, repo, _ := newCharts(t)
	expectTransaction(t, repo)
	expectRead(t, repo)
	for name, try := range chartFunctions(charts, byLin(), &domain.SavedChart{}) {
		require.ErrorIs(t, try(t.Context(), "../teachers"), domain.ErrNotFound, name)
	}
}

// chartFunctions is everything that can be done with one chart.
func chartFunctions(
	charts *usecase.Charts, by domain.Caller, in *domain.SavedChart,
) map[string]func(ctx context.Context, id string) error {
	return map[string]func(ctx context.Context, id string) error{
		"open": func(ctx context.Context, id string) error {
			_, err := charts.Open(ctx, by, id)
			return err
		},
		"save": func(ctx context.Context, id string) error {
			_, err := charts.Save(ctx, by, id, in)
			return err
		},
		"lock": func(ctx context.Context, id string) error {
			_, err := charts.Lock(ctx, by, domain.RoundRef{ChartID: id}, in)
			return err
		},
		"unlock": func(ctx context.Context, id string) error {
			_, err := charts.Unlock(ctx, by, id, in)
			return err
		},
		"delete": func(ctx context.Context, id string) error {
			return charts.Delete(ctx, by, id)
		},
		"restore": func(ctx context.Context, id string) error {
			return charts.Restore(ctx, by, id)
		},
	}
}

func TestList(t *testing.T) {
	t.Parallel()
	charts, repo, _ := newCharts(t)
	repo.EXPECT().ChartsOf(mock.Anything, lin).Return([]domain.Chart{
		{ID: "old", UpdatedAt: now - 9},
		{ID: "new", UpdatedAt: now - 1},
		{ID: "deleted", UpdatedAt: now - 5, DeletedAt: new(now - 5)},
	}, nil).Once()
	list, err := charts.List(t.Context(), byLin())
	require.NoError(t, err)
	ids := make([]string, 0, len(list))
	for _, chart := range list {
		ids = append(ids, chart.ID)
	}
	assert.Equal(t, []string{"new", "deleted", "old"}, ids)

	repo.EXPECT().ChartsOf(mock.Anything, lin).Return(nil, errBroken).Once()
	_, err = charts.List(t.Context(), byLin())
	assert.ErrorIs(t, err, errBroken)
}

func TestNothingIsReportedAsStoredWhenItWasNot(t *testing.T) {
	t.Parallel()
	charts, repo, _ := newCharts(t)
	chart := stored()
	tx := expectTransaction(t, repo)
	tx.EXPECT().Chart(chart.ID).Return(chart, nil)
	tx.EXPECT().SaveChart(chart).Return(errBroken)
	repo.EXPECT().CreateChart(mock.Anything, mock.Anything).Return(errBroken)

	state, err := charts.Create(t.Context(), byLin(), content())
	require.ErrorIs(t, err, errBroken)
	assert.Nil(t, state)
	state, err = charts.Save(t.Context(), byLin(), chart.ID,
		&domain.SavedChart{Content: moved(), Revision: 7})
	require.ErrorIs(t, err, errBroken)
	assert.Nil(t, state)
}

func TestNoSavingWhileTurnsRun(t *testing.T) { // R42
	t.Parallel()
	repo, chart, round := duringTurns(t, false)
	charts := usecase.NewCharts(repo, newWall().now)
	rounds := newRounds(repo)
	in := &domain.SavedChart{Content: moved(), Revision: 7}
	newest := &domain.ChartState{Chart: chart, Round: round, Now: now}
	_, err := charts.Save(t.Context(), byLin(), chart.ID, in)
	assert.Equal(t, newest, requireRefusal(t, err, domain.Conflict, "turns_running"))
	_, err = charts.Unlock(t.Context(), byLin(), chart.ID, in)
	requireRefusal(t, err, domain.Conflict, "turns_running")
	_, err = rounds.Start(t.Context(), byLin(), chart.ID, plan())
	requireRefusal(t, err, domain.Conflict, "turns_running")
	err = charts.Delete(t.Context(), byLin(), chart.ID)
	requireRefusal(t, err, domain.Conflict, "turns_running")
}

func TestLockEndsTurnsAndDropsTheOldCopy(t *testing.T) { // R42
	t.Parallel()
	repo, _, round := duringTurns(t, true)
	charts := usecase.NewCharts(repo, newWall().now)
	in := &domain.SavedChart{Content: moved(), Revision: 1}
	state, err := charts.Lock(t.Context(), byLin(), ref(round), in)
	require.NoError(t, err)
	assert.True(t, state.Chart.AllLocked)
	assert.Equal(t, content().Seats, state.Chart.Seats)
	assert.Equal(t, turns.Locked, round.EndReason)
}

// Nobody agreed to end these turns: the page asked about the ones before, or shows none.
func TestLockEndsOnlyTheTurnsThePageShows(t *testing.T) {
	t.Parallel()
	for name, link := range map[string]string{"the ones before": "the-one-before", "none": ""} {
		repo, chart, round := duringTurns(t, false)
		charts := usecase.NewCharts(repo, newWall().now)
		in := &domain.SavedChart{Content: content(), Revision: chart.Revision}
		shown := domain.RoundRef{ChartID: chart.ID, Link: link}
		_, err := charts.Lock(t.Context(), byLin(), shown, in)
		requireRefusal(t, err, domain.Conflict, "turns_running")
		assert.True(t, round.IsRunning(), name)
		assert.False(t, chart.AllLocked, name)
	}
}

func TestOpenShowsTheRoundAsItIsNow(t *testing.T) {
	t.Parallel()
	charts, repo, clock := newCharts(t)
	chart := stored()
	round := roundOf(chart)
	reader := expectRead(t, repo)
	reader.EXPECT().Chart(chart.ID).Return(chart, nil)
	reader.EXPECT().Round(round.Link).Return(round, nil).Once()
	clock.seconds += limit
	state, err := charts.Open(t.Context(), byLin(), chart.ID)
	require.NoError(t, err)
	assert.Equal(t, "s3", state.Round.Choosing(now+limit))
	assert.Equal(t, 1, state.Round.Find("s2").Misses)

	// If someone erased the round by hand in the database, the chart still opens.
	reader.EXPECT().Round(round.Link).Return(nil, domain.ErrNotFound).Once()
	state, err = charts.Open(t.Context(), byLin(), chart.ID)
	require.NoError(t, err)
	assert.Nil(t, state.Round)
	reader.EXPECT().Round(round.Link).Return(nil, errBroken).Once()
	_, err = charts.Open(t.Context(), byLin(), chart.ID)
	assert.ErrorIs(t, err, errBroken)
}
