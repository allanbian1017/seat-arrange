package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"seats/domain"
	"seats/domain/turns"
	"seats/repo"
	"seats/service"
)

const issuer = "seats"

// Access decides who gets in: the admin, and the teachers on the admin's allowed list.
type Access struct {
	repo   repo.Repo
	google service.GoogleService
	admin  string // email address
	key    []byte // signs our own tokens
	clock  clock
}

var _ domain.AccessUsecase = (*Access)(nil)

// NewAccess takes the admin's email address, and the key that signs our own tokens.
func NewAccess(
	store repo.Repo, google service.GoogleService, admin string, key []byte, now func() time.Time,
) *Access {
	return &Access{repo: store, google: google, admin: admin, key: key, clock: now}
}

// SignInWithGoogle returns the token that keeps a teacher signed in.
func (a *Access) SignInWithGoogle(
	ctx context.Context, credential string,
) (token string, err error) {
	address, err := a.google.Email(ctx, credential)
	if err != nil {
		return "", fmt.Errorf("refused by Google's check: %w", err)
	}
	return a.SignIn(ctx, address)
}

// SignIn is for an address that is already proven.
func (a *Access) SignIn(ctx context.Context, address string) (token string, err error) {
	email := domain.EmailKey(address)
	if email == "" {
		return "", domain.ErrNotAllowed
	}
	_, ok, err := a.allowed(ctx, email)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", domain.ErrNotAllowed
	}
	now := a.clock.now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    issuer,
		Subject:   email,
		IssuedAt:  jwt.NewNumericDate(time.Unix(now, 0)),
		ExpiresAt: jwt.NewNumericDate(time.Unix(now+domain.SignedInFor, 0)),
	}).SignedString(a.key)
}

// Verify checks a token of ours, and that its teacher is still allowed. It reads the allowed list
// every time, so a teacher who is removed is out at once. False tokens are refused without asking
// the database.
func (a *Access) Verify(ctx context.Context, token string) (email string, err error) {
	var claims jwt.RegisteredClaims
	key := func(*jwt.Token) (any, error) { return a.key, nil }
	_, err = jwt.ParseWithClaims(token, &claims, key,
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer), jwt.WithExpirationRequired(), jwt.WithIssuedAt(),
		jwt.WithTimeFunc(a.clock))
	if err != nil || claims.IssuedAt == nil {
		return "", domain.ErrSignedOut
	}
	createdAt, allowed, err := a.allowed(ctx, claims.Subject)
	if err != nil {
		return "", err
	}
	if !allowed || claims.IssuedAt.Unix() < createdAt {
		return "", domain.ErrSignedOut
	}
	return claims.Subject, nil
}

func (a *Access) IsAdmin(email string) bool { return email == a.admin }

// allowed looks the address up in the allowed list. The admin is always allowed and is not on it.
func (a *Access) allowed(ctx context.Context, email string) (createdAt int64, ok bool, err error) {
	if a.IsAdmin(email) {
		return 0, true, nil
	}
	teacher, err := a.repo.Read(ctx).Teacher(email)
	if errors.Is(err, domain.ErrNotFound) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return teacher.CreatedAt, teacher.RemovedAt == nil, nil
}

func (a *Access) Teachers(ctx context.Context) ([]domain.Teacher, error) {
	return a.repo.Teachers(ctx)
}

// onList reads an address that the admin typed.
func (a *Access) onList(address string) (email string, err error) {
	email = domain.EmailKey(address)
	if email == "" {
		return "", &domain.Error{Kind: domain.Invalid, Code: "bad_email"}
	}
	if a.IsAdmin(email) {
		return "", &domain.Error{Kind: domain.Conflict, Code: "is_admin"}
	}
	return email, nil
}

// AddTeacher also brings back a teacher who was removed, with their charts.
func (a *Access) AddTeacher(ctx context.Context, address string) error {
	now := a.clock.now()
	email, err := a.onList(address)
	if err != nil {
		return err
	}
	return a.repo.Transaction(ctx, func(tx repo.Tx) error {
		teacher, err := tx.Teacher(email)
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return err
		}
		if err == nil && teacher.RemovedAt == nil {
			return nil // already there; a new CreatedAt would sign them out
		}
		return tx.SaveTeacher(&domain.Teacher{Email: email, CreatedAt: now})
	})
}

func (a *Access) RemoveTeacher(ctx context.Context, address string) error {
	now := a.clock.now()
	email, err := a.onList(address)
	if err != nil {
		return err
	}
	return a.repo.Transaction(ctx, func(tx repo.Tx) error {
		teacher, err := tx.Teacher(email)
		if err != nil {
			return err
		}
		if teacher.RemovedAt != nil {
			return nil
		}
		// R52: the turns they are running end. Confirmed seats stay.
		running, err := tx.RunningRoundsOf(email)
		if err != nil {
			return err
		}
		charts := make([]*domain.Chart, len(running)) // read before anything is stored
		for i := range running {
			charts[i], err = tx.Chart(running[i].ChartID)
			if err != nil && !errors.Is(err, domain.ErrNotFound) { // erased by hand, see ADR 0030
				return err
			}
		}
		for i, chart := range charts {
			if chart != nil {
				chart.UpdatedAt = now
				if err := tx.SaveChart(chart); err != nil {
					return err
				}
			}
			running[i].Settle(now)
			running[i].End(turns.TeacherRemoved)
			if err := tx.SaveRound(&running[i]); err != nil {
				return err
			}
		}
		teacher.RemovedAt = new(now)
		return tx.SaveTeacher(teacher)
	})
}
