package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"seats/domain"
	"seats/mocks"
	"seats/repo"
)

// These tests put mocks in place of the database and of Google. A mock fails the test when it is
// asked for something the test did not expect, so "nothing is stored" needs no check of its own.

const (
	admin = "admin@school.example"
	lin   = "lin@school.example"
	chen  = "chen@school.example"
	now   = int64(1799632800) // 2027-01-11 10:00 in Taiwan
)

var errBroken = errors.New("the database is broken")

// expectRead lets the use case read documents one by one.
func expectRead(t *testing.T, stored *mocks.MockRepo) *mocks.MockReader {
	t.Helper()
	reader := mocks.NewMockReader(t)
	stored.EXPECT().Read(mock.Anything).Return(reader)
	return reader
}

// expectTransaction lets the use case change documents in one transaction.
func expectTransaction(t *testing.T, stored *mocks.MockRepo) *mocks.MockTx {
	t.Helper()
	tx := mocks.NewMockTx(t)
	stored.EXPECT().Transaction(mock.Anything, mock.Anything).
		RunAndReturn(func(_ context.Context, change func(repo.Tx) error) error {
			return change(tx)
		})
	return tx
}

// expectOutdated is a database whose chart has changed since the page got it. It notices that when
// the change is stored: saved has to name the revision of the page, which is not the newest.
func expectOutdated(t *testing.T, stored *mocks.MockRepo, revision int64) *mocks.MockTx {
	t.Helper()
	tx := mocks.NewMockTx(t)
	stored.EXPECT().Transaction(mock.Anything, mock.Anything).
		RunAndReturn(func(_ context.Context, change func(repo.Tx) error) error {
			if err := change(tx); err != nil {
				return err
			}
			return repo.ErrOutdated
		})
	tx.EXPECT().SaveChart(mock.MatchedBy(func(chart *domain.Chart) bool {
		return chart.Revision == revision
	})).Return(nil)
	return tx
}

// requireRefusal checks that err is a refusal the page can explain, and returns its detail.
func requireRefusal(t *testing.T, err error, kind domain.Kind, code string) any {
	t.Helper()
	var refusal *domain.Error
	require.ErrorAs(t, err, &refusal)
	require.Equal(t, code, refusal.Code)
	require.Equal(t, kind, refusal.Kind)
	return refusal.Detail
}

// wall is a clock that shows what the test sets.
type wall struct{ seconds int64 }

func newWall() *wall { return &wall{now} }

func (w *wall) now() time.Time { return time.Unix(w.seconds, 0) }
