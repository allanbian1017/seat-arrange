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
	return repo.New(newDatabase(t))
}

func newDatabase(t *testing.T) *firestore.Client {
	t.Helper()
	require.NotEmpty(t, os.Getenv("FIRESTORE_EMULATOR_HOST"),
		"these tests need the local test database: make test")
	db, err := firestore.NewClient(t.Context(), "repo-"+strings.ToLower(domain.NewID()))
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, db.Close()) })
	return db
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
	require.NoError(t, r.Transaction(t.Context(), func(tx repo.Tx) error {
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
	round.CloseAt = now + domain.Hour
	return round
}

func createRounds(t *testing.T, r *repo.Firestore, rounds ...*domain.Round) {
	t.Helper()
	require.NoError(t, r.Transaction(t.Context(), func(tx repo.Tx) error {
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
		CreatedAt: 1,
		RemovedAt: new(now),
	}
	saveTeachers(t, r, &domain.Teacher{Email: lin, CreatedAt: 2}, removed)
	got, err := r.Read(t.Context()).Teacher(chen)
	require.NoError(t, err)
	assert.Equal(t, removed, got)
	list, err := r.Teachers(t.Context())
	require.NoError(t, err)
	assert.ElementsMatch(t, []domain.Teacher{{Email: lin, CreatedAt: 2}, *removed}, list)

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
	require.NoError(t, r.Transaction(t.Context(), func(tx repo.Tx) error {
		return tx.SaveRound(round)
	}))
	got, err = r.Read(t.Context()).Round(round.Link)
	require.NoError(t, err)
	assert.Equal(t, round.Students, got.Students)
	assert.Equal(t, turns.Ended, got.Status)
	assert.Equal(t, turns.Finished, got.EndReason)

	require.Error(t, r.Transaction(t.Context(), func(tx repo.Tx) error {
		return tx.CreateRound(round)
	}), "a link is used only once")
	_, err = r.Read(t.Context()).Round(domain.NewLink())
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

// ADR 0032: the database holds words, and a word that nobody knows is an error.
func TestRoundsAreStoredWithWords(t *testing.T) {
	t.Parallel()
	db := newDatabase(t)
	r := repo.New(db)
	running, ended := roundOf(chartOf(lin)), roundOf(chartOf(lin))
	ended.End(turns.TeacherRemoved)
	createRounds(t, r, running, ended)
	words := func(link string) []any {
		doc, err := db.Collection("rounds").Doc(link).Get(t.Context())
		require.NoError(t, err)
		return []any{doc.Data()["status"], doc.Data()["endReason"]}
	}
	assert.Equal(t, []any{"running", nil}, words(running.Link))
	assert.Equal(t, []any{"ended", "teacher_removed"}, words(ended.Link))

	for _, field := range []string{"status", "endReason"} {
		broken := roundOf(chartOf(lin))
		createRounds(t, r, broken)
		_, err := db.Collection("rounds").Doc(broken.Link).
			Update(t.Context(), []firestore.Update{{Path: field, Value: "bored"}})
		require.NoError(t, err)
		_, err = r.Read(t.Context()).Round(broken.Link)
		require.ErrorContains(t, err, "bored", field)
	}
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
	require.NoError(t, r.Transaction(t.Context(), func(tx repo.Tx) error {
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
	deleted.DeletedAt = new(now)
	create(t, r, deleted, chartOf(chen))
	list, err := r.ChartsOf(t.Context(), lin)
	require.NoError(t, err)
	assert.Equal(t, []domain.Chart{{
		Content:   domain.Content{Title: deleted.Title}, // no students
		ID:        deleted.ID,
		UpdatedAt: now,
		DeletedAt: deleted.DeletedAt,
	}}, list)
}

func TestATransactionIsStoredAsAWholeOrNotAtAll(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	chart, stop := chartOf(lin), errors.New("stop")
	create(t, r, chart)
	err := r.Transaction(t.Context(), func(tx repo.Tx) error {
		if err := tx.SaveChart(&domain.Chart{ID: chart.ID}); err != nil {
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
	got, err := r.Read(t.Context()).Chart(chart.ID)
	require.NoError(t, err)
	assert.Equal(t, chart, got)
}

// Without this, one of two teachers' devices that save at the same moment would silently win.
func TestTransactionsAtTheSameMomentDoNotMix(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	chart := chartOf(lin)
	create(t, r, chart)
	const times = 3
	var wait sync.WaitGroup
	for range times {
		wait.Go(func() {
			assert.NoError(t, r.Transaction(t.Context(), func(tx repo.Tx) error {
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
	assert.Equal(t, int64(1+times), got.Revision)
}
