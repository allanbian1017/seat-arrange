package usecase_test

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"seats/domain"
	"seats/mocks"
	"seats/usecase"
)

func TestCleanDeletesWhatIsDue(t *testing.T) {
	t.Parallel()
	repo := mocks.NewMockRepo(t)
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
	cleaning := usecase.NewCleaning(repo, newWall().now)
	require.NoError(t, cleaning.Clean(t.Context()))
}

func TestCleanGoesOnAfterAnError(t *testing.T) {
	t.Parallel()
	repo := mocks.NewMockRepo(t)
	repo.EXPECT().TeachersToDelete(mock.Anything, now).Return(nil, errBroken)
	repo.EXPECT().ChartsToDelete(mock.Anything, now).Return([]string{"due"}, nil)
	tx := expectStep(t, repo)
	tx.EXPECT().Chart("due").Return(&domain.Chart{DeleteAt: new(now)}, nil)
	tx.EXPECT().DeleteChart("due").Return(nil)
	cleaning := usecase.NewCleaning(repo, newWall().now)
	require.ErrorIs(t, cleaning.Clean(t.Context()), errBroken)
}
