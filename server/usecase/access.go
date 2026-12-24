package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"seats/model"
	"seats/turns"
)

const (
	SignedInFor = 12 * model.Hour
	issuer      = "seats"
)

// Access decides who gets in: the admin, and the teachers on the admin's allowed list.
type Access struct {
	Repo   Repo
	Google Google
	Admin  string // email address
	Key    []byte // signs our own tokens
}

// SignInWithGoogle returns the token that keeps a teacher signed in.
func (a *Access) SignInWithGoogle(ctx context.Context, credential string, now int64) (token string, err error) {
	address, err := a.Google.Email(ctx, credential)
	if err != nil {
		return "", fmt.Errorf("refused by Google's check: %w", err)
	}
	return a.SignIn(ctx, address, now)
}

// SignIn is for an address that is already proven.
func (a *Access) SignIn(ctx context.Context, address string, now int64) (token string, err error) {
	email := model.EmailKey(address)
	if email == "" {
		return "", ErrNotAllowed
	}
	_, ok, err := a.allowed(ctx, email)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", ErrNotAllowed
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    issuer,
		Subject:   email,
		IssuedAt:  jwt.NewNumericDate(time.Unix(now, 0)),
		ExpiresAt: jwt.NewNumericDate(time.Unix(now+SignedInFor, 0)),
	}).SignedString(a.Key)
}

// SignedIn returns the email address of the teacher a token belongs to. It reads the allowed list every
// time, so a teacher who is removed is out at once. False tokens are refused without asking the database.
func (a *Access) SignedIn(ctx context.Context, token string, now int64) (email string, err error) {
	var claims jwt.RegisteredClaims
	_, err = jwt.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) { return a.Key, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer), jwt.WithExpirationRequired(), jwt.WithIssuedAt(),
		jwt.WithTimeFunc(func() time.Time { return time.Unix(now, 0) }))
	if err != nil || claims.IssuedAt == nil {
		return "", ErrSignedOut
	}
	addedAt, allowed, err := a.allowed(ctx, claims.Subject)
	if err != nil {
		return "", err
	}
	if !allowed || claims.IssuedAt.Unix() < addedAt {
		return "", ErrSignedOut
	}
	return claims.Subject, nil
}

func (a *Access) IsAdmin(email string) bool { return email == a.Admin }

// allowed looks the address up in the allowed list. The admin is always allowed and is not on it.
func (a *Access) allowed(ctx context.Context, email string) (addedAt int64, ok bool, err error) {
	if a.IsAdmin(email) {
		return 0, true, nil
	}
	teacher, err := a.Repo.Read(ctx).Teacher(email)
	if errors.Is(err, ErrNotFound) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return teacher.AddedAt, teacher.RemovedAt == nil, nil
}

func (a *Access) Teachers(ctx context.Context) ([]model.Teacher, error) { return a.Repo.Teachers(ctx) }

// onList reads an address that the admin typed.
func (a *Access) onList(address string) (email string, err error) {
	email = model.EmailKey(address)
	if email == "" {
		return "", &Error{Kind: Invalid, Code: "bad_email"}
	}
	if a.IsAdmin(email) {
		return "", &Error{Kind: Conflict, Code: "is_admin"}
	}
	return email, nil
}

// AddTeacher also brings back a teacher who was removed less than 30 days ago, with their charts.
func (a *Access) AddTeacher(ctx context.Context, address string, now int64) error {
	email, err := a.onList(address)
	if err != nil {
		return err
	}
	return a.Repo.InOneStep(ctx, func(tx Tx) error {
		teacher, err := tx.Teacher(email)
		if err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
		if err == nil && teacher.RemovedAt == nil {
			return nil // already there; a new AddedAt would sign them out
		}
		return tx.SaveTeacher(&model.Teacher{Email: email, AddedAt: now})
	})
}

func (a *Access) RemoveTeacher(ctx context.Context, address string, now int64) error {
	email, err := a.onList(address)
	if err != nil {
		return err
	}
	return a.Repo.InOneStep(ctx, func(tx Tx) error {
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
		for i := range running {
			running[i].Settle(now)
			running[i].End(turns.TeacherRemoved)
			if err := tx.SaveRound(&running[i]); err != nil {
				return err
			}
		}
		teacher.RemovedAt = new(now)
		teacher.DeleteAt = new(now + model.KeepDeleted)
		return tx.SaveTeacher(teacher)
	})
}
