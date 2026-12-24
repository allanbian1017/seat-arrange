package main

import (
	"context"
	"crypto/subtle"
	"errors"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/api/idtoken"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	signedInFor = 12 * hour
	issuer      = "seats"
)

func (s *Server) cookieName() string {
	if s.secure {
		return "__Host-seats" // the browser then accepts it only from this exact address, over https
	}
	return "seats"
}

func (s *Server) setCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: s.cookieName(), Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: s.secure,
		// Not Strict: coming back from Google counts as arriving from another site.
		SameSite: http.SameSiteLaxMode,
	})
}

// token makes the signed proof that keeps a teacher signed in.
func (s *Server) token(email string, now int64) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    issuer,
		Subject:   email,
		IssuedAt:  jwt.NewNumericDate(time.Unix(now, 0)),
		ExpiresAt: jwt.NewNumericDate(time.Unix(now+signedInFor, 0)),
	}).SignedString(s.key)
}

// signedIn returns the email address of the teacher who sent this request. It reads the allowed list every
// time, so a teacher who is removed is out at once. False tokens are refused without asking the database.
func (s *Server) signedIn(r *http.Request, now int64) (string, error) {
	cookie, err := r.Cookie(s.cookieName())
	if err != nil {
		return "", errSignedOut
	}
	var claims jwt.RegisteredClaims
	_, err = jwt.ParseWithClaims(cookie.Value, &claims, func(*jwt.Token) (any, error) { return s.key, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer), jwt.WithExpirationRequired(), jwt.WithIssuedAt(),
		jwt.WithTimeFunc(func() time.Time { return time.Unix(now, 0) }))
	if err != nil || claims.IssuedAt == nil {
		return "", errSignedOut
	}
	addedAt, allowed, err := s.allowed(r.Context(), claims.Subject)
	if err != nil {
		return "", err
	}
	if !allowed || claims.IssuedAt.Unix() < addedAt {
		return "", errSignedOut
	}
	return claims.Subject, nil
}

// allowed looks the address up in the allowed list. The admin is always allowed and is not on it.
func (s *Server) allowed(ctx context.Context, email string) (addedAt int64, ok bool, err error) {
	if email == s.admin {
		return 0, true, nil
	}
	doc, err := s.teacherRef(email).Get(ctx)
	if status.Code(err) == codes.NotFound {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	var teacher Teacher
	if err := doc.DataTo(&teacher); err != nil {
		return 0, false, err
	}
	return teacher.AddedAt, teacher.RemovedAt == nil, nil
}

func (s *Server) checkGoogleToken(ctx context.Context, token string) (string, error) {
	payload, err := idtoken.Validate(ctx, token, s.clientID) // the signature, the time, and that it is for this site
	if err != nil {
		return "", err
	}
	if payload.Issuer != "accounts.google.com" && payload.Issuer != "https://accounts.google.com" {
		return "", errors.New("the token is not from Google")
	}
	if verified, _ := payload.Claims["email_verified"].(bool); !verified {
		return "", errors.New("the email address is not verified")
	}
	email, _ := payload.Claims["email"].(string)
	return email, nil
}

// googleSignIn receives the form that Google's button sends from Google's own address.
// https://developers.google.com/identity/gsi/web/guides/verify-google-id-token
func (s *Server) googleSignIn(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	back := func(result string) { http.Redirect(w, r, "/"+result, http.StatusSeeOther) }
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	cookie, err := r.Cookie("g_csrf_token")
	if err != nil || cookie.Value == "" ||
		subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(r.PostFormValue("g_csrf_token"))) != 1 {
		back("?signin=failed")
		return
	}
	address, err := s.verifyGoogle(ctx, r.PostFormValue("credential"))
	if err != nil {
		log.Printf("sign-in refused: %v", err)
		back("?signin=failed")
		return
	}
	switch err := s.signIn(ctx, w, address); {
	case errors.Is(err, errNotAllowed):
		back("?signin=denied")
	case err != nil:
		log.Printf("sign-in: %v", err)
		back("?signin=failed")
	default:
		back("")
	}
}

var errNotAllowed = fail(http.StatusForbidden, "not_allowed")

func (s *Server) signIn(ctx context.Context, w http.ResponseWriter, address string) error {
	email := emailKey(address)
	if email == "" {
		return errNotAllowed
	}
	_, ok, err := s.allowed(ctx, email)
	if err != nil {
		return err
	}
	if !ok {
		return errNotAllowed
	}
	token, err := s.token(email, s.now().Unix())
	if err != nil {
		return err
	}
	s.setCookie(w, token, signedInFor)
	return nil
}

func (s *Server) signOut(c *call) error {
	s.setCookie(c.w, "", -1)
	return c.send(map[string]any{})
}

func (s *Server) signInConfig(c *call) error {
	return c.send(map[string]any{"clientId": s.clientID, "dev": s.dev != nil})
}

func (s *Server) me(c *call) error {
	return c.send(map[string]any{"email": c.email, "admin": c.email == s.admin})
}

// devClock lets tests move the server's time forward instead of waiting. See DEV_SIGN_IN in main.go.
type devClock struct{ ahead atomic.Int64 }

func (d *devClock) now() time.Time { return time.Now().Add(time.Duration(d.ahead.Load())) }

func (s *Server) devSignIn(c *call) error {
	var in struct{ Email string }
	if err := c.read(&in); err != nil {
		return err
	}
	if err := s.signIn(c.ctx(), c.w, in.Email); err != nil {
		return err
	}
	return c.send(map[string]any{})
}

// devSetClock moves the clock to a later time, and tells what time it is.
func (s *Server) devSetClock(c *call) error {
	var in struct{ Seconds int64 }
	if err := c.read(&in); err != nil {
		return err
	}
	if in.Seconds > 0 {
		// Only the clock moves; the server did not stop. So the heartbeat goes ahead first.
		if err := s.record(c.ctx(), s.now().Unix()+in.Seconds); err != nil {
			return err
		}
		s.dev.ahead.Add(int64(time.Duration(in.Seconds) * time.Second))
	}
	return c.send(map[string]any{"now": s.now().Unix()})
}
