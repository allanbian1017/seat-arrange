package repo_test

import (
	"errors"
	"os"
	"strings"
	"sync"
	"testing"

	"cloud.google.com/go/firestore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"seats/domain"
	"seats/domain/turns"
	"seats/repo"
)

// These tests use a local Firestore, because a mock could not show how its transactions behave.

const (
	lin  = "lin@school.example"
	chen = "chen@school.example"
	now  = int64(1799632800) // 2027-01-11 10:00 in Taiwan
)

// newRepo has an empty database of its own.
func newRepo(t *testing.T) *repo.Firestore {
	t.Helper()
	require.NotEmpty(t, os.Getenv("FIRESTORE_EMULATOR_HOST"),
		"these tests need the local test database: npm run test:server")
	db, err := firestore.NewClient(t.Context(), "repo-"+strings.ToLower(domain.NewID()))
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, db.Close()) })
	return repo.New(db)
}

func chartOf(owner string) *domain.Chart {
	return &domain.Chart{
		Content: domain.Content{
			Title:      "三年甲班",
			Cols:       2,
			Rows:       1,
			FrontAtTop: true,
			Students:   []domain.Student{{ID: "s1", No: "1", Name: "Ann"}},
			Seats:      []*string{nil, new("s1")},
			Locked:     []string{"s1"},
		},
		ID:        domain.NewID(),
		Owner:     owner,
		AllLocked: true,
		Revision:  1,
		UpdatedAt: now,
	}
}

func create(t *testing.T, r *repo.Firestore, charts ...*domain.Chart) {
	t.Helper()
	for _, chart := range charts {
		require.NoError(t, r.CreateChart(t.Context(), chart))
	}
}

func saveTeachers(t *testing.T, r *repo.Firestore, teachers ...*domain.Teacher) {
	t.Helper()
	require.NoError(t, r.InOneStep(t.Context(), func(tx repo.Tx) error {
		for _, teacher := range teachers {
			if err := tx.SaveTeacher(teacher); err != nil {
				return err
			}
		}
		return nil
	}))
}

func roundOf(chart *domain.Chart) *domain.Round {
	students := []turns.Student{{StudentID: "s2", No: "2", Code: "code2", Misses: 1}}
	round := &domain.Round{
		Round:   turns.New(students, now, now+domain.Hour, domain.Minute, now),
		Link:    domain.NewLink(),
		ChartID: chart.ID,
		Owner:   chart.Owner,
	}
	round.SetClosing(now + domain.Hour)
	return round
}

func createRounds(t *testing.T, r *repo.Firestore, rounds ...*domain.Round) {
	t.Helper()
	require.NoError(t, r.InOneStep(t.Context(), func(tx repo.Tx) error {
		for _, round := range rounds {
			if err := tx.CreateRound(round); err != nil {
				return err
			}
		}
		return nil
	}))
}

func TestChartsComeBackAsTheyWere(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	chart := chartOf(lin)
	create(t, r, chart)
	got, err := r.Read(t.Context()).Chart(chart.ID)
	require.NoError(t, err)
	assert.Equal(t, chart, got)

	require.Error(t, r.CreateChart(t.Context(), chart), "a name is used only once")
	_, err = r.Read(t.Context()).Chart(domain.NewID())
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestTeachersComeBackAsTheyWere(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	removed := &domain.Teacher{
		Email:     chen,
		AddedAt:   1,
		RemovedAt: new(now),
		DeleteAt:  new(now + 1),
	}
	saveTeachers(t, r, &domain.Teacher{Email: lin, AddedAt: 2}, removed)
	got, err := r.Read(t.Context()).Teacher(chen)
	require.NoError(t, err)
	assert.Equal(t, removed, got)
	list, err := r.Teachers(t.Context())
	require.NoError(t, err)
	assert.ElementsMatch(t, []domain.Teacher{{Email: lin, AddedAt: 2}, *removed}, list)

	_, err = r.Read(t.Context()).Teacher("stranger@school.example")
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestRoundsComeBackAsTheyWere(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	round := roundOf(chartOf(lin))
	createRounds(t, r, round)
	got, err := r.Read(t.Context()).Round(round.Link)
	require.NoError(t, err)
	assert.Equal(t, round, got)

	round.Confirm("s2", 1, 2, now)
	require.NoError(t, r.InOneStep(t.Context(), func(tx repo.Tx) error {
		return tx.SaveRound(round)
	}))
	got, err = r.Read(t.Context()).Round(round.Link)
	require.NoError(t, err)
	assert.Equal(t, round.Students, got.Students)

	require.Error(t, r.InOneStep(t.Context(), func(tx repo.Tx) error {
		return tx.CreateRound(round)
	}), "a link is used only once")
	_, err = r.Read(t.Context()).Round(domain.NewLink())
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestRunningRounds(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	own, other, ended := roundOf(chartOf(lin)), roundOf(chartOf(chen)), roundOf(chartOf(lin))
	ended.End(turns.ByTeacher)
	createRounds(t, r, own, other, ended)
	running, err := r.RunningRounds(t.Context())
	require.NoError(t, err)
	assert.ElementsMatch(t, []domain.Round{*own, *other}, running)
	require.NoError(t, r.InOneStep(t.Context(), func(tx repo.Tx) error {
		running, err = tx.RunningRoundsOf(lin)
		return err
	}))
	assert.Equal(t, []domain.Round{*own}, running)
}

func TestHeartbeat(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	_, err := r.Heartbeat(t.Context())
	require.ErrorIs(t, err, domain.ErrNotFound)
	for _, at := range []int64{now, now + 20} {
		require.NoError(t, r.SaveHeartbeat(t.Context(), at))
		last, err := r.Heartbeat(t.Context())
		require.NoError(t, err)
		assert.Equal(t, at, last)
	}
}

func TestChartsOf(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	deleted := chartOf(lin)
	deleted.DeletedAt, deleted.DeleteAt = new(now), new(now+1)
	create(t, r, deleted, chartOf(chen))
	list, err := r.ChartsOf(t.Context(), lin)
	require.NoError(t, err)
	assert.Equal(t, []domain.Chart{{
		Content:   domain.Content{Title: deleted.Title}, // no students
		ID:        deleted.ID,
		UpdatedAt: now,
		DeletedAt: deleted.DeletedAt,
		DeleteAt:  deleted.DeleteAt,
	}}, list)
}

func TestAStepIsStoredAsAWholeOrNotAtAll(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	chart, stop := chartOf(lin), errors.New("stop")
	create(t, r, chart)
	err := r.InOneStep(t.Context(), func(tx repo.Tx) error {
		if err := tx.DeleteChart(chart.ID); err != nil {
			return err
		}
		if err := tx.SaveTeacher(&domain.Teacher{Email: lin}); err != nil {
			return err
		}
		return stop
	})
	require.ErrorIs(t, err, stop)
	_, err = r.Read(t.Context()).Teacher(lin)
	require.ErrorIs(t, err, domain.ErrNotFound)
	_, err = r.Read(t.Context()).Chart(chart.ID)
	assert.NoError(t, err)
}

// Without this, one of two teachers' devices that save at the same moment would silently win.
func TestStepsAtTheSameMomentDoNotMix(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	chart := chartOf(lin)
	create(t, r, chart)
	const steps = 3
	var wait sync.WaitGroup
	for range steps {
		wait.Go(func() {
			assert.NoError(t, r.InOneStep(t.Context(), func(tx repo.Tx) error {
				found, err := tx.Chart(chart.ID)
				if err != nil {
					return err
				}
				found.Revision++
				return tx.SaveChart(found)
			}))
		})
	}
	wait.Wait()
	got, err := r.Read(t.Context()).Chart(chart.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(1+steps), got.Revision)
}

func TestWhatHasToBeDeleted(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	due, later := chartOf(lin), chartOf(lin)
	due.DeleteAt, later.DeleteAt = new(now), new(now+1)
	create(t, r, due, later, chartOf(lin))
	saveTeachers(t, r,
		&domain.Teacher{Email: lin, DeleteAt: new(now)},
		&domain.Teacher{Email: chen, DeleteAt: new(now + 1)},
		&domain.Teacher{Email: "wu@school.example"})
	charts, err := r.ChartsToDelete(t.Context(), now)
	require.NoError(t, err)
	assert.Equal(t, []string{due.ID}, charts)
	teachers, err := r.TeachersToDelete(t.Context(), now)
	require.NoError(t, err)
	assert.Equal(t, []string{lin}, teachers)

	open, closed, gone := roundOf(due), roundOf(due), roundOf(due)
	closed.SetClosing(now)
	gone.CodesDeleteAt, gone.DeleteAt = nil, now // its codes were erased before
	createRounds(t, r, open, closed, gone)
	rounds, err := r.RoundsToDelete(t.Context(), now)
	require.NoError(t, err)
	assert.Equal(t, []string{gone.Link}, rounds)
	codes, err := r.CodesToDelete(t.Context(), now)
	require.NoError(t, err)
	assert.Equal(t, []string{closed.Link}, codes)
}

// Rounds hold student numbers.
func TestDeletingAChartDeletesItsRounds(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	chart, other := chartOf(lin), chartOf(lin)
	create(t, r, chart, other)
	own, second, stays := roundOf(chart), roundOf(chart), roundOf(other)
	createRounds(t, r, own, second, stays)
	require.NoError(t, r.InOneStep(t.Context(), func(tx repo.Tx) error {
		return tx.DeleteChart(chart.ID)
	}))
	_, err := r.Read(t.Context()).Chart(chart.ID)
	require.ErrorIs(t, err, domain.ErrNotFound)
	left, err := r.RunningRounds(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []domain.Round{*stays}, left)

	require.NoError(t, r.InOneStep(t.Context(), func(tx repo.Tx) error {
		return tx.DeleteRound(stays.Link)
	}))
	_, err = r.Read(t.Context()).Round(stays.Link)
	require.ErrorIs(t, err, domain.ErrNotFound)
	_, err = r.Read(t.Context()).Chart(other.ID)
	assert.NoError(t, err)
}

func TestDeletingATeacherDeletesWhatTheyMade(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	own, other := chartOf(lin), chartOf(chen)
	create(t, r, own, chartOf(lin), other)
	stays := roundOf(other)
	createRounds(t, r, roundOf(own), stays)
	saveTeachers(t, r, &domain.Teacher{Email: lin}, &domain.Teacher{Email: chen})
	require.NoError(t, r.InOneStep(t.Context(), func(tx repo.Tx) error {
		return tx.DeleteTeacher(lin)
	}))
	list, err := r.ChartsOf(t.Context(), lin)
	require.NoError(t, err)
	assert.Empty(t, list)
	_, err = r.Read(t.Context()).Teacher(lin)
	require.ErrorIs(t, err, domain.ErrNotFound)
	_, err = r.Read(t.Context()).Chart(other.ID)
	require.NoError(t, err)
	_, err = r.Read(t.Context()).Teacher(chen)
	require.NoError(t, err)
	left, err := r.RunningRounds(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []domain.Round{*stays}, left)
}
