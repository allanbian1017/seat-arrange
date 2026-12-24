package usecase_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"seats/domain"
	"seats/mocks"
	"seats/usecase"
)

// expectNoRounds is for a database that holds none to clean.
func expectNoRounds(repo *mocks.MockRepo) {
	repo.EXPECT().RoundsToDelete(mock.Anything, now).Return(nil, nil)
	repo.EXPECT().CodesToDelete(mock.Anything, now).Return(nil, nil)
}

func TestCleanDeletesWhatIsDue(t *testing.T) {
	t.Parallel()
	repo := mocks.NewMockRepo(t)
	expectNoRounds(repo)
	repo.EXPECT().TeachersToDelete(mock.Anything, now).Return([]string{lin, chen}, nil)
	repo.EXPECT().
		ChartsToDelete(mock.Anything, now).
		Return([]string{"due", "gone", "restored"}, nil)
	tx := expectStep(t, repo)
	tx.EXPECT().Teacher(lin).Return(&domain.Teacher{DeleteAt: new(now)}, nil)
	tx.EXPECT().Teacher(chen).Return(&domain.Teacher{}, nil) // added again since the search
	tx.EXPECT().Chart("due").Return(&domain.Chart{DeleteAt: new(now)}, nil)
	tx.EXPECT().Chart("gone").Return(nil, domain.ErrNotFound) // deleted with its teacher
	tx.EXPECT().Chart("restored").Return(&domain.Chart{}, nil)

	tx.EXPECT().DeleteTeacher(lin).Return(nil)
	tx.EXPECT().DeleteChart("due").Return(nil)
	cleaning := usecase.NewCleaning(repo)
	require.NoError(t, cleaning.Clean(t.Context(), now))
}

func TestCleanGoesOnAfterAnError(t *testing.T) {
	t.Parallel()
	repo := mocks.NewMockRepo(t)
	expectNoRounds(repo)
	repo.EXPECT().TeachersToDelete(mock.Anything, now).Return(nil, errBroken)
	repo.EXPECT().ChartsToDelete(mock.Anything, now).Return([]string{"due"}, nil)
	tx := expectStep(t, repo)
	tx.EXPECT().Chart("due").Return(&domain.Chart{DeleteAt: new(now)}, nil)
	tx.EXPECT().DeleteChart("due").Return(nil)
	cleaning := usecase.NewCleaning(repo)
	require.ErrorIs(t, cleaning.Clean(t.Context(), now), errBroken)
}

func TestCleanErasesCodesThenRounds(t *testing.T) {
	t.Parallel()
	repo := mocks.NewMockRepo(t)
	repo.EXPECT().TeachersToDelete(mock.Anything, now).Return(nil, nil)
	repo.EXPECT().ChartsToDelete(mock.Anything, now).Return(nil, nil)
	repo.EXPECT().RoundsToDelete(mock.Anything, now).Return([]string{"old"}, nil)
	repo.EXPECT().CodesToDelete(mock.Anything, now).Return([]string{"closed", "longer"}, nil)
	closed, longer := roundOf(stored()), roundOf(stored())
	closed.SetClosing(now)
	longer.SetClosing(now + 1) // the teacher chose a later time since the search
	tx := expectStep(t, repo)
	tx.EXPECT().Round("old").Return(&domain.Round{DeleteAt: now}, nil)
	tx.EXPECT().Round("closed").Return(closed, nil)
	tx.EXPECT().Round("longer").Return(longer, nil)

	tx.EXPECT().DeleteRound("old").Return(nil)
	tx.EXPECT().SaveRound(closed).Return(nil)
	cleaning := usecase.NewCleaning(repo)
	require.NoError(t, cleaning.Clean(t.Context(), now))
	assert.False(t, closed.IsRunning())
	assert.Nil(t, closed.CodesDeleteAt)
	for _, student := range closed.Students {
		assert.Empty(t, student.Code)
	}
	assert.NotEmpty(t, longer.Students[0].Code)
}
