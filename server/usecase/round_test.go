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

const limit = 10 * domain.Minute

func newRounds(repo *mocks.MockRepo) *usecase.Rounds {
	rounds, _ := newRoundsAndClock(repo)
	return rounds
}

func newRoundsAndClock(repo *mocks.MockRepo) (*usecase.Rounds, *wall) {
	clock := newWall()
	access := usecase.NewAccess(repo, nil, admin, key(), clock.now)
	return usecase.NewRounds(repo, access, clock.now), clock
}

// roundOf is a round on this chart that opens now, with 10 minutes each for s2 and s3. s1 has a
// seat.
func roundOf(chart *domain.Chart) *domain.Round {
	students := []turns.Student{
		{StudentID: "s2", No: "2", Code: "code2"}, {StudentID: "s3", No: "3", Code: "code3"},
	}
	round := &domain.Round{
		Round:   turns.New(students, now, now+domain.Hour, limit),
		Link:    domain.NewLink(),
		ChartID: chart.ID,
		Owner:   chart.Owner,
	}
	round.CloseAt = now + domain.Hour
	chart.RoundID = &round.Link
	chart.Locked = []string{"s1"}
	return round
}

// plan lets s2 and s3 choose, one hour long.
func plan() *domain.Plan {
	return &domain.Plan{
		Chart:        domain.SavedChart{Content: content(), Revision: 7},
		Students:     []string{"s2", "s3"},
		OpenAt:       now,
		CloseAt:      now + domain.Hour,
		LimitSeconds: limit,
	}
}

func TestStartTurns(t *testing.T) {
	t.Parallel()
	repo := mocks.NewMockRepo(t)
	rounds := newRounds(repo)
	chart := stored()
	in := plan()
	in.Chart.Title = "new" // R32: saved with the start
	tx := expectTransaction(t, repo)
	tx.EXPECT().Chart(chart.ID).Return(chart, nil)
	tx.EXPECT().Teacher(lin).Return(&domain.Teacher{Email: lin}, nil)
	tx.EXPECT().SaveChart(chart).Return(nil)
	tx.EXPECT().CreateRound(mock.Anything).Return(nil)

	state, err := rounds.Start(t.Context(), byLin(), chart.ID, in)
	require.NoError(t, err)
	assert.Equal(t, "new", state.Chart.Title)
	assert.Equal(t, []string{"s1"}, state.Chart.Locked) // R10
	round := state.Round
	assert.Equal(t, new(round.Link), state.Chart.RoundID)
	assert.True(t, domain.ValidLink(round.Link))
	assert.Equal(t, chart.ID, round.ChartID)
	assert.Equal(t, lin, round.Owner)
	assert.Equal(t, in.CloseAt, round.CloseAt)
	require.Len(t, round.Students, 2)
	assert.True(t, domain.ValidID(round.Students[0].Code)) // R62
	assert.True(t, domain.ValidID(round.Students[1].Code))
	assert.NotEqual(t, round.Students[0].Code, round.Students[1].Code)
}

// A teacher who is being removed right now must not leave a round behind.
func TestRemovedTeachersStartNoTurns(t *testing.T) {
	t.Parallel()
	for name, teacher := range map[string]*domain.Teacher{
		"removed": {Email: lin, RemovedAt: new(now)},
		"unknown": nil,
	} {
		repo := mocks.NewMockRepo(t)
		rounds := newRounds(repo)
		chart := stored()
		tx := expectTransaction(t, repo)
		tx.EXPECT().Chart(chart.ID).Return(chart, nil)
		if teacher != nil {
			tx.EXPECT().Teacher(lin).Return(teacher, nil)
		} else {
			tx.EXPECT().Teacher(lin).Return(nil, domain.ErrNotFound)
		}
		_, err := rounds.Start(t.Context(), byLin(), chart.ID, plan())
		require.ErrorIs(t, err, domain.ErrSignedOut, name)
	}
}

func TestWhatKeepsTurnsFromStarting(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		change func(in *domain.Plan)
		want   []domain.Obstacle
	}{
		{
			"nobody",
			func(in *domain.Plan) { in.Students = nil },
			[]domain.Obstacle{{Code: "no_students"}},
		},
		{"already seated", func(in *domain.Plan) { in.Students = []string{"s1"} }, // R37
			[]domain.Obstacle{{Code: "seated_student"}}},
		{"twice", func(in *domain.Plan) { in.Students = []string{"s2", "s2"} },
			[]domain.Obstacle{{Code: "unknown_student"}}},
		{"one seat missing", func(in *domain.Plan) { // R38
			in.Chart.Cols, in.Chart.Rows, in.Chart.Seats = 2, 1, in.Chart.Seats[:2]
		}, []domain.Obstacle{{Code: "seats_missing", N: 1}}},
		{"in the past", func(in *domain.Plan) { in.OpenAt = now - 1 },
			[]domain.Obstacle{{Code: "open_past"}}},
		{"too short", func(in *domain.Plan) { in.CloseAt = now + 4*limit - 1 }, // R34
			[]domain.Obstacle{{Code: "too_short", N: now + 4*limit}}},
		{"over 7 days", func(in *domain.Plan) {
			in.LimitSeconds, in.CloseAt = 7*domain.Day+1, now+60*domain.Day
		}, []domain.Obstacle{{Code: "limit"}}},
		{"59 seconds", func(in *domain.Plan) { in.LimitSeconds = 59 }, // R30
			[]domain.Obstacle{{Code: "limit"}}},
		{"in 200 years", func(in *domain.Plan) { in.CloseAt = now + 200*365*domain.Day },
			[]domain.Obstacle{{Code: "too_far"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := mocks.NewMockRepo(t)
			rounds := newRounds(repo)
			chart := stored()
			in := plan()
			tt.change(in)
			expectRead(t, repo).EXPECT().Chart(chart.ID).Return(chart, nil)
			check, err := rounds.Check(t.Context(), byLin(), chart.ID, in)
			require.NoError(t, err)
			assert.Equal(t, tt.want, check.Obstacles)

			// Starting refuses for the same reasons, and stores nothing.
			tx := expectTransaction(t, repo)
			tx.EXPECT().Chart(chart.ID).Return(chart, nil)
			tx.EXPECT().Teacher(lin).Return(&domain.Teacher{Email: lin}, nil)
			_, err = rounds.Start(t.Context(), byLin(), chart.ID, in)
			assert.Equal(t, tt.want, requireRefusal(t, err, domain.Conflict, "cannot_start"))
		})
	}
}

// The example in the specification: from 18:00 with 2 hours each, student 4
// would start at midnight.
func TestCheckTurnsShowsEveryPeriod(t *testing.T) {
	t.Parallel()
	repo := mocks.NewMockRepo(t)
	rounds := newRounds(repo)
	chart := stored()
	expectRead(t, repo).EXPECT().Chart(chart.ID).Return(chart, nil)
	const evening, each = now + 8*domain.Hour, 2 * domain.Hour
	in := plan()
	in.OpenAt, in.CloseAt, in.LimitSeconds = evening, evening+4*domain.Day, each
	in.Chart.Cols, in.Chart.Rows, in.Chart.Seats = 5, 1, make([]*string, 5)
	in.Chart.Students = nil
	in.Students = []string{"a", "b", "c", "d"}
	for _, id := range in.Students {
		in.Chart.Students = append(in.Chart.Students, domain.Student{ID: id, No: id, Name: id})
	}
	in.Chart.Locked = nil
	check, err := rounds.Check(t.Context(), byLin(), chart.ID, in)
	require.NoError(t, err)
	assert.Empty(t, check.Obstacles)
	round := check.Round
	start, _, _ := round.Period("d")
	assert.Equal(t, now+14*domain.Hour, start)
	assert.Equal(t, now+24*domain.Hour, round.NeedsUntil())
}

func TestCheckTurns(t *testing.T) {
	t.Parallel()
	repo := mocks.NewMockRepo(t)
	rounds := newRounds(repo)
	chart := stored()
	expectRead(t, repo).EXPECT().Chart(chart.ID).Return(chart, nil)
	check, err := rounds.Check(t.Context(), byLin(), chart.ID, plan())
	require.NoError(t, err)
	assert.Empty(t, check.Obstacles)
	assert.Equal(t, now+4*limit, check.Round.NeedsUntil())
	assert.Equal(t, now, check.Now)

	chart.AllLocked = true // R11
	check, err = rounds.Check(t.Context(), byLin(), chart.ID, plan())
	require.NoError(t, err)
	assert.Equal(t, []domain.Obstacle{{Code: "all_locked"}}, check.Obstacles)

	bad := plan()
	bad.Chart.Seats = nil
	_, err = rounds.Check(t.Context(), byLin(), chart.ID, bad)
	requireRefusal(t, err, domain.Invalid, "invalid")
	_, err = rounds.Check(
		t.Context(),
		domain.Caller{Email: chen},
		chart.ID,
		plan(),
	)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

// duringTurns is a teacher whose turns run on this chart. Changes to both are stored if stores is
// true.
func duringTurns(
	t *testing.T, stores bool,
) (*mocks.MockRepo, *domain.Chart, *domain.Round) {
	t.Helper()
	repo := mocks.NewMockRepo(t)
	chart := stored()
	round := roundOf(chart)
	tx := expectTransaction(t, repo)
	tx.EXPECT().Chart(chart.ID).Return(chart, nil)
	tx.EXPECT().Round(round.Link).Return(round, nil)
	if stores {
		expectBothSaved(tx, chart, round)
	}
	return repo, chart, round
}

func expectBothSaved(tx *mocks.MockTx, chart *domain.Chart, round *domain.Round) {
	tx.EXPECT().SaveChart(chart).Return(nil)
	tx.EXPECT().SaveRound(round).Return(nil)
}

func TestCancelPick(t *testing.T) { // R6
	t.Parallel()
	repo, chart, round := duringTurns(t, true)
	rounds := newRounds(repo)
	round.Confirm("s2", 1, 2, now)
	chart.Seats[1] = new("s2")
	chart.Locked = []string{"s1", "s2"}
	state, err := rounds.CancelPick(t.Context(), byLin(), ref(chart), "s2")
	require.NoError(t, err)
	assert.Nil(t, state.Chart.Seats[1])
	assert.Equal(t, []string{"s1"}, state.Chart.Locked)
	student := round.Find("s2")
	assert.Nil(t, student.Pick)
	assert.NotEqual(t, "code2", student.Code)
	assert.Equal(t, "s2", round.Choosing(now))

	for _, nothing := range []string{"s2", "s3", "nobody"} {
		_, err = rounds.CancelPick(t.Context(), byLin(), ref(chart), nothing)
		requireRefusal(t, err, domain.Conflict, "no_pick")
	}
}

func TestSetClosing(t *testing.T) { // R36
	t.Parallel()
	repo, chart, round := duringTurns(t, true)
	rounds := newRounds(repo)
	_, err := rounds.SetClosing(t.Context(), byLin(), ref(chart), now+domain.Hour)
	requireRefusal(t, err, domain.Conflict, "not_later")
	_, err = rounds.SetClosing(t.Context(), byLin(), ref(chart), now+200*365*domain.Day)
	requireRefusal(t, err, domain.Invalid, "too_far")
	const later = now + 2*domain.Hour
	_, err = rounds.SetClosing(t.Context(), byLin(), ref(chart), later)
	require.NoError(t, err)
	assert.Equal(t, later, round.CloseAt)
}

func TestClosingCannotMoveOnceItIsReached(t *testing.T) { // R24
	t.Parallel()
	repo, chart, _ := duringTurns(t, false)
	rounds, clock := newRoundsAndClock(repo)
	clock.seconds += domain.Hour
	_, err := rounds.SetClosing(t.Context(), byLin(), ref(chart), now+2*domain.Hour)
	requireRefusal(t, err, domain.Conflict, "turns_ended")
}

func TestEndTurns(t *testing.T) { // R44
	t.Parallel()
	repo, chart, round := duringTurns(t, true)
	rounds := newRounds(repo)
	_, err := rounds.End(t.Context(), byLin(), ref(chart))
	require.NoError(t, err)
	assert.Equal(t, turns.ByTeacher, round.EndReason)

	_, err = rounds.End(t.Context(), byLin(), ref(chart))
	requireRefusal(t, err, domain.Conflict, "turns_ended")
	_, err = rounds.CancelPick(t.Context(), byLin(), ref(chart), "s2")
	requireRefusal(t, err, domain.Conflict, "turns_ended")
	_, err = rounds.SetClosing(t.Context(), byLin(), ref(chart), now+2*domain.Hour)
	requireRefusal(t, err, domain.Conflict, "turns_ended")
}

// ref is the chart as a page shows it that has the newest one.
func ref(chart *domain.Chart) domain.ChartRef {
	return domain.ChartRef{ID: chart.ID, Revision: chart.Revision}
}

// Something changed since the page got its copy: a seat, the closing time, or the whole round.
// What the teacher agreed to may no longer be what would happen (ADR 0036). The database refuses
// it, so each change has to say which revision the page shows.
func TestAnOldPageGetsTheNewestChart(t *testing.T) { // R26
	t.Parallel()
	const old = 6
	in := &domain.SavedChart{Content: moved(), Revision: old}
	atOnce := plan()
	atOnce.Chart.Revision = old
	tests := []struct {
		name    string
		running bool
		change  func(c *usecase.Charts, r *usecase.Rounds, id string) error
	}{
		{"cancel", true, func(_ *usecase.Charts, r *usecase.Rounds, id string) error {
			shown := domain.ChartRef{ID: id, Revision: old}
			_, err := r.CancelPick(t.Context(), byLin(), shown, "s2")
			return err
		}},
		{"closing", true, func(_ *usecase.Charts, r *usecase.Rounds, id string) error {
			shown := domain.ChartRef{ID: id, Revision: old}
			_, err := r.SetClosing(t.Context(), byLin(), shown, now+2*domain.Hour)
			return err
		}},
		{"end", true, func(_ *usecase.Charts, r *usecase.Rounds, id string) error {
			_, err := r.End(t.Context(), byLin(), domain.ChartRef{ID: id, Revision: old})
			return err
		}},
		{"start", false, func(_ *usecase.Charts, r *usecase.Rounds, id string) error {
			_, err := r.Start(t.Context(), byLin(), id, atOnce)
			return err
		}},
		{"save", false, func(c *usecase.Charts, _ *usecase.Rounds, id string) error {
			_, err := c.Save(t.Context(), byLin(), id, in)
			return err
		}},
		{"lock", true, func(c *usecase.Charts, _ *usecase.Rounds, id string) error {
			_, err := c.Lock(t.Context(), byLin(), id, in)
			return err
		}},
		{"unlock", false, func(c *usecase.Charts, _ *usecase.Rounds, id string) error {
			_, err := c.Unlock(t.Context(), byLin(), id, in)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			store := mocks.NewMockRepo(t)
			tx, reader := expectOutdated(t, store, old), expectRead(t, store)
			chart, newest := stored(), stored()
			newest.ID, newest.Title = chart.ID, "newest"
			want := &domain.ChartState{Chart: newest, Now: now}
			tx.EXPECT().Chart(chart.ID).Return(chart, nil)
			reader.EXPECT().Chart(chart.ID).Return(newest, nil)
			if tt.running {
				round := roundOf(chart)
				round.Confirm("s2", 1, 2, now)
				tx.EXPECT().Round(round.Link).Return(round, nil)
				tx.EXPECT().SaveRound(round).Return(nil)
				want.Round = roundOf(newest)
				reader.EXPECT().Round(want.Round.Link).Return(want.Round, nil)
			}
			if tt.name == "start" {
				tx.EXPECT().Teacher(lin).Return(&domain.Teacher{Email: lin}, nil)
				tx.EXPECT().CreateRound(mock.Anything).Return(nil)
			}
			err := tt.change(usecase.NewCharts(store, newWall().now), newRounds(store), chart.ID)
			assert.Equal(t, want, requireRefusal(t, err, domain.Conflict, "stale"))
		})
	}
}
