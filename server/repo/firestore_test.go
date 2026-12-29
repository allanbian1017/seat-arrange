package repo_test

import (
	"errors"
	"math"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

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
		RoundID:   new(domain.NewLink()),
		UpdatedAt: now, // never stored
	}
}

// assertChart compares all that is stored. The time of the last change is the database's own.
func assertChart(t *testing.T, want, got *domain.Chart) {
	t.Helper()
	assert.InDelta(t, time.Now().Unix(), got.UpdatedAt, 60)
	same := *got
	same.UpdatedAt = want.UpdatedAt
	assert.Equal(t, want, &same)
}

func create(t *testing.T, r *repo.Firestore, charts ...*domain.Chart) {
	t.Helper()
	for _, chart := range charts {
		require.NoError(t, r.CreateChart(t.Context(), chart))
	}
}

func saveChart(t *testing.T, r *repo.Firestore, chart *domain.Chart) {
	t.Helper()
	require.NoError(t, r.Transaction(t.Context(), func(tx repo.Tx) error {
		return tx.SaveChart(chart)
	}))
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
		Round:   turns.New(students, now, now+domain.Hour, domain.Minute),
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

// ADR 0034: a field that its model does not know would be lost without an error.
func TestEveryFieldIsStored(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	chart := chartOf(lin)
	chart.DeletedAt = new(now)
	round := roundOf(chart)
	round.Students[0].Pick = &turns.Pick{Row: 1, Col: 2, At: now}
	round.EndReason = turns.ByTeacher
	teacher := &domain.Teacher{Email: lin, CreatedAt: 1, RemovedAt: new(now)}
	requireEveryField(t, reflect.ValueOf(chart), "Chart")
	requireEveryField(t, reflect.ValueOf(round), "Round")
	requireEveryField(t, reflect.ValueOf(teacher), "Teacher")

	create(t, r, chart)
	createRounds(t, r, round)
	saveTeachers(t, r, teacher)
	reader := r.Read(t.Context())
	for range 2 { // created, and then saved
		gotChart, err := reader.Chart(chart.ID)
		require.NoError(t, err)
		assertChart(t, chart, gotChart)
		saveChart(t, r, chart)
	}
	gotRound, err := reader.Round(round.Link)
	require.NoError(t, err)
	assert.Equal(t, round, gotRound)
	gotTeacher, err := reader.Teacher(lin)
	require.NoError(t, err)
	assert.Equal(t, teacher, gotTeacher)
}

// requireEveryField fails if this test forgot to fill a field, such as a new one.
func requireEveryField(t *testing.T, v reflect.Value, name string) {
	t.Helper()
	require.Falsef(t, v.IsZero(), "%s is empty", name)
	switch v.Kind() {
	case reflect.Pointer:
		requireEveryField(t, v.Elem(), name)
	case reflect.Struct:
		for field, value := range v.Fields() {
			requireEveryField(t, value, name+"."+field.Name)
		}
	case reflect.Slice:
		require.NotZerof(t, v.Len(), "%s is empty", name)
		if v.Type().Elem().Kind() == reflect.Struct {
			requireEveryField(t, v.Index(0), name+"[0]")
		}
	default:
	}
}

func TestChartsComeBackAsTheyWere(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	chart := chartOf(lin)
	create(t, r, chart)
	got, err := r.Read(t.Context()).Chart(chart.ID)
	require.NoError(t, err)
	assertChart(t, chart, got)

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

func TestRunningRoundsOf(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	own, other, ended := roundOf(chartOf(lin)), roundOf(chartOf(chen)), roundOf(chartOf(lin))
	ended.End(turns.ByTeacher)
	createRounds(t, r, own, other, ended)
	var running []domain.Round
	require.NoError(t, r.Transaction(t.Context(), func(tx repo.Tx) (err error) {
		running, err = tx.RunningRoundsOf(lin)
		return err
	}))
	assert.Equal(t, []domain.Round{*own}, running)
}

func TestChartsOf(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	deleted := chartOf(lin)
	deleted.DeletedAt = new(now)
	create(t, r, deleted, chartOf(chen))
	list, err := r.ChartsOf(t.Context(), lin)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assertChart(t, &domain.Chart{
		Content:   domain.Content{Title: deleted.Title}, // no students
		ID:        deleted.ID,
		DeletedAt: deleted.DeletedAt,
	}, &list[0])
}

// Several changes in the same second must not get mixed up either.
func TestChartsOfBeginsWithTheOneChangedLast(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	charts := make([]*domain.Chart, 6)
	for i := range charts {
		charts[i] = chartOf(lin)
	}
	create(t, r, charts...)
	for _, chart := range charts {
		saveChart(t, r, chart)
	}
	list, err := r.ChartsOf(t.Context(), lin)
	require.NoError(t, err)
	require.Len(t, list, len(charts))
	for i, chart := range list {
		assert.Equal(t, charts[len(charts)-1-i].ID, chart.ID)
	}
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
	assertChart(t, chart, got)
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
				return tx.SaveChart(found)
			}))
		})
	}
	wait.Wait()
	got, err := r.Read(t.Context()).Chart(chart.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(1+times), got.Revision)
}

// The database compares the revisions, so nothing in our own code can forget it (ADR 0036).
func TestOnlyTheNewestRevisionIsFound(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	chart := chartOf(lin)
	create(t, r, chart, chartOf(lin))
	assert.Equal(t, int64(1), chart.Revision)
	saveChart(t, r, chart)
	assert.Equal(t, int64(2), chart.Revision)

	require.NoError(t, r.Transaction(t.Context(), func(tx repo.Tx) error {
		got, err := tx.ChartAt(chart.ID, 2)
		if err == nil {
			assertChart(t, chart, got)
		}
		return err
	}))
	for _, other := range []int64{math.MinInt64, -1, 0, 1, 3, math.MaxInt64} {
		require.ErrorIs(t, r.Transaction(t.Context(), func(tx repo.Tx) error {
			_, err := tx.ChartAt(chart.ID, other)
			return err
		}), repo.ErrOutdated, other)
	}
	require.ErrorIs(t, r.Transaction(t.Context(), func(tx repo.Tx) error {
		_, err := tx.ChartAt(domain.NewID(), 2)
		return err
	}), repo.ErrOutdated)
}

// Of several changes made from the same revision, at the same moment, only one is stored.
func TestARevisionIsReplacedOnlyOnce(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	chart := chartOf(lin)
	create(t, r, chart)
	const times = 5
	refused := make(chan error, times)
	var wait sync.WaitGroup
	for range times {
		wait.Go(func() {
			refused <- r.Transaction(t.Context(), func(tx repo.Tx) error {
				found, err := tx.ChartAt(chart.ID, chart.Revision)
				if err != nil {
					return err
				}
				found.Cols++
				return tx.SaveChart(found)
			})
		})
	}
	wait.Wait()
	close(refused)
	stored := 0
	for err := range refused {
		if err == nil {
			stored++
		} else {
			require.ErrorIs(t, err, repo.ErrOutdated)
		}
	}
	assert.Equal(t, 1, stored)
	got, err := r.Read(t.Context()).Chart(chart.ID)
	require.NoError(t, err)
	assert.Equal(t, chart.Cols+1, got.Cols)
	assert.Equal(t, chart.Revision+1, got.Revision)
}
