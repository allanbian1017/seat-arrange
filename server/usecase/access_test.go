package usecase_test

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"seats/domain"
	"seats/domain/turns"
	"seats/mocks"
	"seats/usecase"
)

// key signs the tokens in these tests.
func key() []byte { return []byte(strings.Repeat("k", 32)) }

func newAccess(t *testing.T) (*usecase.Access, *mocks.MockRepo) {
	t.Helper()
	repo := mocks.NewMockRepo(t)
	return usecase.NewAccess(repo, nil, admin, key()), repo
}

func TestSignIn(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		address string
		teacher *domain.Teacher // as stored
		stored  error
		want    error
	}{
		{name: "on the list", address: lin, teacher: &domain.Teacher{Email: lin, AddedAt: now}},
		{
			name:    "in capital letters",
			address: "LIN@school.example",
			teacher: &domain.Teacher{Email: lin},
		},
		{name: "a stranger", address: lin, stored: domain.ErrNotFound, want: domain.ErrNotAllowed},
		{
			name:    "removed",
			address: lin,
			teacher: &domain.Teacher{Email: lin, RemovedAt: new(now - 1)},
			want:    domain.ErrNotAllowed,
		},
		{name: "a broken database", address: lin, stored: errBroken, want: errBroken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			access, repo := newAccess(t)
			expectRead(t, repo).EXPECT().Teacher(lin).Return(tt.teacher, tt.stored)
			token, err := access.SignIn(t.Context(), tt.address, now)
			require.ErrorIs(t, err, tt.want)
			assert.Equal(t, tt.want == nil, token != "")
		})
	}
}

func TestSignInWithoutAskingTheDatabase(t *testing.T) {
	t.Parallel()
	access, _ := newAccess(t)
	token, err := access.SignIn(t.Context(), admin, now) // always allowed, and not on the list
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	_, err = access.SignIn(t.Context(), "not an address", now)
	assert.ErrorIs(t, err, domain.ErrNotAllowed)
}

func TestSignInWithGoogle(t *testing.T) {
	t.Parallel()
	google := mocks.NewMockGoogleService(t)
	access := usecase.NewAccess(mocks.NewMockRepo(t), google, admin, key())
	google.EXPECT().Email(mock.Anything, "good").Return(admin, nil)
	google.EXPECT().Email(mock.Anything, "forged").Return("", errBroken)

	token, err := access.SignInWithGoogle(t.Context(), "good", now)
	require.NoError(t, err)
	email, err := access.SignedIn(t.Context(), token, now)
	require.NoError(t, err)
	assert.Equal(t, admin, email)

	_, err = access.SignInWithGoogle(t.Context(), "forged", now)
	require.ErrorIs(t, err, errBroken)
	assert.NotErrorIs(t, err, domain.ErrNotAllowed)
}

func TestSignedIn(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		later   int64           // after signing in
		teacher *domain.Teacher // as stored by then
		stored  error
		want    error
	}{
		{name: "at once", teacher: &domain.Teacher{Email: lin, AddedAt: now}},
		{
			name:    "after 11:59:59",
			later:   domain.SignedInFor - 1,
			teacher: &domain.Teacher{Email: lin},
		},
		{
			name:    "removed meanwhile", // R52
			later:   1,
			teacher: &domain.Teacher{Email: lin, RemovedAt: new(now + 1)},
			want:    domain.ErrSignedOut,
		},
		{
			name:    "removed and added again",
			later:   10,
			teacher: &domain.Teacher{Email: lin, AddedAt: now + 10},
			want:    domain.ErrSignedOut,
		},
		{name: "erased", later: 1, stored: domain.ErrNotFound, want: domain.ErrSignedOut},
		{name: "a broken database", later: 1, stored: errBroken, want: errBroken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			access, repo := newAccess(t)
			reader := expectRead(t, repo)
			reader.EXPECT().Teacher(lin).Return(&domain.Teacher{Email: lin}, nil).Once()
			token, err := access.SignIn(t.Context(), lin, now)
			require.NoError(t, err)

			reader.EXPECT().Teacher(lin).Return(tt.teacher, tt.stored).Once()
			email, err := access.SignedIn(t.Context(), token, now+tt.later)
			require.ErrorIs(t, err, tt.want)
			if tt.want == nil {
				assert.Equal(t, lin, email)
			}
		})
	}
}

// The mock expects no question here: false tokens must not reach the database.
func TestFalseTokens(t *testing.T) {
	t.Parallel()
	access, _ := newAccess(t)
	at := func(seconds int64) *jwt.NumericDate { return jwt.NewNumericDate(time.Unix(seconds, 0)) }
	good := jwt.RegisteredClaims{
		Issuer: "seats", Subject: admin, IssuedAt: at(now), ExpiresAt: at(now + domain.Hour),
	}
	sign := func(claims jwt.RegisteredClaims, method jwt.SigningMethod, key any) string {
		token, err := jwt.NewWithClaims(method, claims).SignedString(key)
		require.NoError(t, err)
		return token
	}
	token := sign(good, jwt.SigningMethodHS256, key())
	_, err := access.SignedIn(t.Context(), token, now)
	require.NoError(t, err, "the token that the others are made from")

	other := good
	other.Subject = chen
	mixed := strings.Split(token, ".")
	mixed[1] = strings.Split(sign(other, jwt.SigningMethodHS256, key()), ".")[1]

	forever, undated, foreign := good, good, good
	forever.ExpiresAt, undated.IssuedAt, foreign.Issuer = nil, nil, "someone"
	for name, bad := range map[string]string{
		"empty":           "",
		"changed":         strings.Join(mixed, "."),
		"not signed":      sign(good, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType),
		"another key":     sign(good, jwt.SigningMethodHS256, []byte(strings.Repeat("x", 32))),
		"another method":  sign(good, jwt.SigningMethodHS512, key()),
		"no expiry":       sign(forever, jwt.SigningMethodHS256, key()),
		"no signing time": sign(undated, jwt.SigningMethodHS256, key()),
		"another issuer":  sign(foreign, jwt.SigningMethodHS256, key()),
	} {
		_, err := access.SignedIn(t.Context(), bad, now)
		require.ErrorIs(t, err, domain.ErrSignedOut, name)
	}
	_, err = access.SignedIn(t.Context(), token, now+domain.Hour)
	assert.ErrorIs(t, err, domain.ErrSignedOut, "expired")
}

func TestTeachers(t *testing.T) {
	t.Parallel()
	access, repo := newAccess(t)
	list := []domain.Teacher{{Email: lin}}
	repo.EXPECT().Teachers(mock.Anything).Return(list, nil)
	got, err := access.Teachers(t.Context())
	require.NoError(t, err)
	assert.Equal(t, list, got)
}

func TestAddTeacher(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		stored *domain.Teacher
		err    error
		saved  bool
		want   error
	}{
		{name: "new", err: domain.ErrNotFound, saved: true},
		{name: "already there", stored: &domain.Teacher{Email: lin, AddedAt: 1}},
		{
			name: "removed last week",
			stored: &domain.Teacher{
				Email:     lin,
				AddedAt:   1,
				RemovedAt: new(int64(2)),
				DeleteAt:  new(int64(3)),
			},
			saved: true,
		},
		{name: "a broken database", err: errBroken, want: errBroken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			access, repo := newAccess(t)
			tx := expectStep(t, repo)
			tx.EXPECT().Teacher(lin).Return(tt.stored, tt.err)
			if tt.saved {
				tx.EXPECT().SaveTeacher(&domain.Teacher{Email: lin, AddedAt: now}).Return(nil)
			}
			assert.ErrorIs(t, access.AddTeacher(t.Context(), " LIN@school.example ", now), tt.want)
		})
	}
}

func TestRemoveTeacher(t *testing.T) {
	t.Parallel()
	removed := &domain.Teacher{
		Email: lin, AddedAt: 1, RemovedAt: new(now), DeleteAt: new(now + domain.KeepDeleted),
	}
	tests := []struct {
		name   string
		stored *domain.Teacher
		err    error
		saved  bool
		want   error
	}{
		{name: "on the list", stored: &domain.Teacher{Email: lin, AddedAt: 1}, saved: true},
		{name: "removed already", stored: removed}, // the 30 days do not start again
		{name: "a stranger", err: domain.ErrNotFound, want: domain.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			access, repo := newAccess(t)
			tx := expectStep(t, repo)
			tx.EXPECT().Teacher(lin).Return(tt.stored, tt.err)
			if tt.saved {
				tx.EXPECT().RunningRoundsOf(lin).Return(nil, nil)
				tx.EXPECT().SaveTeacher(removed).Return(nil)
			}
			assert.ErrorIs(t, access.RemoveTeacher(t.Context(), lin, now), tt.want)
		})
	}
}

func TestRemovingATeacherEndsTheirTurns(t *testing.T) { // R52
	t.Parallel()
	access, repo := newAccess(t)
	tx := expectStep(t, repo)
	running := roundOf(stored())
	tx.EXPECT().Teacher(lin).Return(&domain.Teacher{Email: lin}, nil)
	tx.EXPECT().RunningRoundsOf(lin).Return([]domain.Round{*running}, nil)
	tx.EXPECT().SaveRound(mock.Anything).Return(nil).Run(func(round *domain.Round) {
		assert.Equal(t, turns.Ended, round.Status)
		assert.Equal(t, new(turns.TeacherRemoved), round.EndReason)
	}).Once()
	tx.EXPECT().SaveTeacher(mock.Anything).Return(nil)
	require.NoError(t, access.RemoveTeacher(t.Context(), lin, now))
}

func TestAddressesTheListRefuses(t *testing.T) {
	t.Parallel()
	access, _ := newAccess(t)
	requireRefusal(t, access.AddTeacher(t.Context(), "lin", now), domain.Invalid, "bad_email")
	requireRefusal(t, access.RemoveTeacher(t.Context(), "", now), domain.Invalid, "bad_email")
	// R53: the admin is always allowed.
	requireRefusal(t, access.AddTeacher(t.Context(), admin, now), domain.Conflict, "is_admin")
	requireRefusal(t, access.RemoveTeacher(t.Context(), admin, now), domain.Conflict, "is_admin")
}
