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

// newStudents has a server that never stopped.
func newStudents(t *testing.T) (*usecase.StudentTurns, *mocks.MockRepo, *wall) {
	t.Helper()
	repo, uptime := mocks.NewMockRepo(t), mocks.NewMockUptimeUsecase(t)
	uptime.EXPECT().Awake(mock.Anything).Return(nil).Maybe()
	clock := newWall()
	return usecase.NewStudentTurns(repo, uptime, clock.now), repo, clock
}

func visit(round *domain.Round, code string) domain.Visit {
	return domain.Visit{Browser: "browser", Link: round.Link, Code: code}
}

func TestStatus(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		later  int64
		change func(round *domain.Round)
		want   domain.TurnState
		start  int64
	}{
		{name: "their period", want: domain.TurnChoosing, start: now},
		{ // R5
			name: "after missing one", later: limit,
			want: domain.TurnWaiting, start: now + 2*limit,
		},
		{name: "after missing two", later: 3 * limit, want: domain.TurnOut},
		{
			name:   "with a seat",
			change: func(round *domain.Round) { round.Confirm("s2", 1, 2, now) },
			want:   domain.TurnSeated,
		},
		{
			name: "with a seat, ended by the teacher", // R40
			change: func(round *domain.Round) {
				round.Confirm("s2", 1, 2, now)
				round.End(turns.ByTeacher)
			},
			want: domain.TurnSeated,
		},
		{
			name:   "ended by the teacher",
			change: func(round *domain.Round) { round.End(turns.ByTeacher) },
			want:   domain.TurnEnded,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			students, repo, clock := newStudents(t)
			chart := stored()
			round := roundOf(chart)
			if tt.change != nil {
				tt.change(round)
			}
			reader := expectRead(t, repo)
			reader.EXPECT().Round(round.Link).Return(round, nil)
			if tt.want == domain.TurnChoosing { // R1, R40: nobody else gets to see the seats
				reader.EXPECT().Chart(chart.ID).Return(chart, nil)
			}
			clock.seconds += tt.later
			turn, err := students.Status(t.Context(), visit(round, "code2"))
			require.NoError(t, err)
			assert.Equal(t, tt.want, turn.State)
			assert.Equal(t, tt.start, turn.StartAt)
			assert.Equal(t, "s2", turn.Student.StudentID)
			assert.Equal(t, tt.want == domain.TurnChoosing, turn.Room != nil)
		})
	}
}

func TestStatusAfterClosing(t *testing.T) { // R35
	t.Parallel()
	students, repo, clock := newStudents(t)
	round := roundOf(stored())
	expectRead(t, repo).EXPECT().Round(round.Link).Return(round, nil)
	clock.seconds += domain.Hour
	turn, err := students.Status(t.Context(), visit(round, "whatever"))
	require.NoError(t, err)
	assert.Equal(t, domain.TurnClosed, turn.State)
	assert.Nil(t, turn.Student)
}

func TestConfirm(t *testing.T) {
	t.Parallel()
	students, repo, clock := newStudents(t)
	chart := stored()
	round := roundOf(chart)
	tx := expectTransaction(t, repo)
	tx.EXPECT().Round(round.Link).Return(round, nil)
	tx.EXPECT().Chart(chart.ID).Return(chart, nil)
	expectBothSaved(tx, chart, round)

	clock.seconds += 60
	turn, err := students.Confirm(t.Context(), visit(round, "code2"), 2, 1)
	require.NoError(t, err)
	assert.Equal(t, domain.TurnSeated, turn.State)
	assert.Equal(t, new("s2"), chart.Seats[3])
	assert.Equal(t, []string{"s1", "s2"}, chart.Locked)
	assert.Equal(t, int64(8), chart.Revision)
	assert.Equal(t, now+60, chart.UpdatedAt)

	// R7, R46: the same seat again, whatever is asked.
	clock.seconds++
	turn, err = students.Confirm(t.Context(), visit(round, "code2"), 1, 2)
	require.NoError(t, err)
	assert.Equal(t, 2, turn.Student.Pick.Row)
	assert.Equal(t, int64(8), chart.Revision)
}

// The mock expects no saving here.
func TestConfirmThatChangesNothing(t *testing.T) {
	t.Parallel()
	students, repo, clock := newStudents(t)
	chart := stored()
	round := roundOf(chart)
	tx := expectTransaction(t, repo)
	tx.EXPECT().Round(round.Link).Return(round, nil)
	tx.EXPECT().Chart(chart.ID).Return(chart, nil)

	_, err := students.Confirm(t.Context(), visit(round, "code2"), 1, 1)
	turn, ok := requireRefusal(t, err, domain.Conflict, "taken").(*domain.Turn)
	require.True(t, ok)
	assert.Equal(t, domain.TurnChoosing, turn.State)
	assert.NotNil(t, turn.Room)

	for _, seat := range [][2]int{{0, 1}, {3, 1}, {1, 4}, {1, 0}, {-1, 5}} {
		_, err = students.Confirm(t.Context(), visit(round, "code2"), seat[0], seat[1])
		requireRefusal(t, err, domain.Invalid, "bad_seat")
	}
	turn, err = students.Confirm(t.Context(), visit(round, "code3"), 1, 2) // R4: too early
	require.NoError(t, err)
	assert.Equal(t, domain.TurnWaiting, turn.State)
	clock.seconds = now + limit
	turn, err = students.Confirm(t.Context(), visit(round, "code2"), 1, 2) // R5: too late
	require.NoError(t, err)
	assert.Equal(t, domain.TurnWaiting, turn.State)
	clock.seconds = now + domain.Hour
	turn, err = students.Confirm(t.Context(), visit(round, "code2"), 1, 2) // R24
	require.NoError(t, err)
	assert.Equal(t, domain.TurnClosed, turn.State)
}

func TestWhatIsNoCode(t *testing.T) {
	t.Parallel()
	students, repo, _ := newStudents(t)
	round := roundOf(stored())
	round.Students[0].Code, round.Students[1].Code = "Code", ""
	expectRead(t, repo).EXPECT().Round(round.Link).Return(round, nil)
	for name, code := range map[string]string{
		"a student number": "2",    // R39
		"small letters":    "code", // R63
		"nothing":          "",     // not even if a student had no code
	} {
		_, err := students.Status(t.Context(), visit(round, code))
		require.ErrorIs(t, err, domain.ErrWrongCode, name)
	}
}

func TestWrongCodesHaveToWait(t *testing.T) { // R41
	t.Parallel()
	students, repo, clock := newStudents(t)
	round := roundOf(stored())
	reader := expectRead(t, repo)
	reader.EXPECT().Round(round.Link).Return(round, nil)
	wrong := func() error {
		_, err := students.Status(t.Context(), visit(round, "wrong"))
		return err
	}
	right := visit(round, "code3")
	for range 4 {
		require.ErrorIs(t, wrong(), domain.ErrWrongCode)
	}
	_, err := students.Status(t.Context(), right) // the count starts again
	require.NoError(t, err)
	for range 4 {
		require.ErrorIs(t, wrong(), domain.ErrWrongCode)
	}
	detail := requireRefusal(t, wrong(), domain.TooMany, "wait")
	assert.Equal(t, domain.Seconds(30), detail)

	clock.seconds = now + 29
	_, err = students.Status(t.Context(), right)
	assert.Equal(t, domain.Seconds(1), requireRefusal(t, err, domain.TooMany, "wait"))
	right.Browser = "another" // nobody else is held up
	_, err = students.Status(t.Context(), right)
	require.NoError(t, err)
	right.Browser, clock.seconds = "browser", now+30
	_, err = students.Status(t.Context(), right)
	require.NoError(t, err)
}

func TestUnknownLinksAreLimited(t *testing.T) {
	t.Parallel()
	const perSecond = 20
	students, repo, clock := newStudents(t)
	round := roundOf(stored())
	reader := expectRead(t, repo)
	reader.EXPECT().Round(round.Link).Return(round, nil)
	good := visit(round, "code3")
	_, err := students.Status(t.Context(), good) // this link has been seen working
	require.NoError(t, err)

	reader.EXPECT().
		Round(mock.Anything).
		Return(nil, domain.ErrNotFound).
		Times(perSecond + 1)
	stranger := func(link string) error {
		_, err := students.Status(t.Context(), domain.Visit{Link: link})
		return err
	}
	// Without asking the database.
	require.ErrorIs(t, stranger("not a link"), domain.ErrNotFound)
	for range perSecond {
		require.ErrorIs(t, stranger(domain.NewLink()), domain.ErrNotFound)
	}
	requireRefusal(t, stranger(domain.NewLink()), domain.TooMany, "busy")
	_, err = students.Status(t.Context(), good)
	require.NoError(t, err)
	clock.seconds++
	require.ErrorIs(t, stranger(domain.NewLink()), domain.ErrNotFound)
}

// R66: until a stop is made up for, nobody gets an answer about turns.
func TestNoAnswerBeforeTheServerIsAwake(t *testing.T) {
	t.Parallel()
	uptime := mocks.NewMockUptimeUsecase(t)
	uptime.EXPECT().Awake(mock.Anything).Return(errBroken)
	students := usecase.NewStudentTurns(mocks.NewMockRepo(t), uptime, newWall().now)
	_, err := students.Status(t.Context(), visit(roundOf(stored()), "code2"))
	assert.ErrorIs(t, err, errBroken)
}

// The first request after a stop moves the periods to the moment the server is back. It must not
// be refused for having arrived a second before that.
func TestTheFirstRequestAfterAStop(t *testing.T) {
	t.Parallel()
	repo, uptime, clock := mocks.NewMockRepo(t), mocks.NewMockUptimeUsecase(t), newWall()
	students := usecase.NewStudentTurns(repo, uptime, clock.now)
	chart := stored()
	round := roundOf(chart)
	uptime.EXPECT().Awake(mock.Anything).RunAndReturn(func(context.Context) error {
		clock.seconds += 301
		round.Stopped(now, clock.seconds)
		return nil
	}).Once()
	tx := expectTransaction(t, repo)
	tx.EXPECT().Round(round.Link).Return(round, nil)
	tx.EXPECT().Chart(chart.ID).Return(chart, nil)
	expectBothSaved(tx, chart, round)

	turn, err := students.Confirm(t.Context(), visit(round, "code2"), 2, 1)
	require.NoError(t, err)
	assert.Equal(t, domain.TurnSeated, turn.State)
}
