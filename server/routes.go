package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// failure is an answer the page knows how to explain. Anything else that goes wrong becomes "unavailable".
type failure struct {
	status int
	code   string
	more   map[string]any // sent along with the code
}

func (f *failure) Error() string { return f.code }

func fail(status int, code string) *failure { return &failure{status: status, code: code} }

var (
	errSignedOut = fail(http.StatusUnauthorized, "signed_out")
	errNotAdmin  = fail(http.StatusForbidden, "not_admin")
	errNotFound  = fail(http.StatusNotFound, "not_found")
)

// call is one request, with the moment it arrived. Rules use that moment and never look at the clock again.
type call struct {
	w     http.ResponseWriter
	r     *http.Request
	now   int64
	email string // of the signed-in teacher
}

func (c *call) ctx() context.Context { return c.r.Context() }

// read decodes the request. Fields nobody expects are refused, so a page cannot slip in a time or a student.
func (c *call) read(into any) error {
	d := json.NewDecoder(http.MaxBytesReader(c.w, c.r.Body, 1<<20))
	d.DisallowUnknownFields()
	if err := d.Decode(into); err != nil {
		return fail(http.StatusBadRequest, "bad_request")
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return fail(http.StatusBadRequest, "bad_request")
	}
	return nil
}

func (c *call) send(answer any) error {
	sendJSON(c.w, http.StatusOK, answer)
	return nil
}

func sendJSON(w http.ResponseWriter, status int, answer any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(answer); err != nil {
		log.Printf("sending an answer: %v", err)
	}
}

type handler func(c *call) error

func (s *Server) api(h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		now := s.now().Unix()
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		w.Header().Set("Cache-Control", "no-store")
		err := h(&call{w: w, r: r.WithContext(ctx), now: now})
		if err == nil {
			return
		}
		var f *failure
		if !errors.As(err, &f) {
			if r.Context().Err() != nil {
				return // the page went away
			}
			// Never the address asked for: it can hold a class link.
			log.Printf("%s: %v", r.Pattern, err)
			f = fail(http.StatusServiceUnavailable, "unavailable")
		}
		answer := map[string]any{"error": f.code}
		for key, value := range f.more {
			answer[key] = value
		}
		sendJSON(w, f.status, answer)
	}
}

// teacher lets in only signed-in teachers who are still on the allowed list.
func (s *Server) teacher(h handler) http.HandlerFunc {
	return s.api(func(c *call) error {
		email, err := s.signedIn(c.r, c.now)
		if err != nil {
			return err
		}
		c.email = email
		if err := s.awake(c.ctx(), c.now); err != nil {
			return err
		}
		return h(c)
	})
}

func (s *Server) adminOnly(h handler) http.HandlerFunc {
	return s.teacher(func(c *call) error {
		if c.email != s.admin {
			return errNotAdmin
		}
		return h(c)
	})
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.page("index.html"))
	mux.HandleFunc("GET /admin", s.page("index.html"))
	mux.HandleFunc("GET /assets/{file}", s.asset)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		sendJSON(w, http.StatusOK, map[string]string{"version": version})
	})

	mux.HandleFunc("GET /auth/config", s.api(s.signInConfig))
	mux.HandleFunc("POST /auth/google", s.googleSignIn)
	mux.HandleFunc("POST /auth/sign-out", s.api(s.signOut))
	mux.HandleFunc("GET /api/me", s.teacher(s.me))

	mux.HandleFunc("GET /api/charts", s.teacher(s.listCharts))
	mux.HandleFunc("POST /api/charts", s.teacher(s.createChart))
	mux.HandleFunc("GET /api/charts/{id}", s.teacher(s.openChart))
	mux.HandleFunc("PUT /api/charts/{id}", s.teacher(s.saveChart))
	mux.HandleFunc("DELETE /api/charts/{id}", s.teacher(s.deleteChart))
	mux.HandleFunc("POST /api/charts/{id}/restore", s.teacher(s.restoreChart))
	mux.HandleFunc("POST /api/charts/{id}/lock", s.teacher(s.lockChart))
	mux.HandleFunc("POST /api/charts/{id}/unlock", s.teacher(s.unlockChart))

	mux.HandleFunc("POST /api/charts/{id}/turns/check", s.teacher(s.checkTurns))
	mux.HandleFunc("POST /api/charts/{id}/turns", s.teacher(s.startTurns))
	mux.HandleFunc("POST /api/charts/{id}/turns/cancel", s.teacher(s.cancelPick))
	mux.HandleFunc("POST /api/charts/{id}/turns/closing", s.teacher(s.setClosing))
	mux.HandleFunc("POST /api/charts/{id}/turns/end", s.teacher(s.endTurns))

	mux.HandleFunc("GET /c/{link}", func(w http.ResponseWriter, r *http.Request) { s.html(w, r, "student.html") })
	mux.HandleFunc("POST /api/c/{link}/status", s.student(s.studentStatus))
	mux.HandleFunc("POST /api/c/{link}/confirm", s.student(s.confirmSeat))

	mux.HandleFunc("GET /api/teachers", s.adminOnly(s.listTeachers))
	mux.HandleFunc("POST /api/teachers", s.adminOnly(s.addTeacher))
	mux.HandleFunc("DELETE /api/teachers", s.adminOnly(s.removeTeacher))

	if s.dev != nil {
		mux.HandleFunc("POST /dev/sign-in", s.api(s.devSignIn))
		mux.HandleFunc("POST /dev/clock", s.api(s.devSetClock))
	}

	// Changes are accepted only from the site's own pages. Google's button posts from Google's address,
	// and brings its own proof instead; see googleSignIn.
	own := http.NewCrossOriginProtection()
	own.AddInsecureBypassPattern("POST /auth/google")
	return s.headers(own.Handler(mux))
}

const (
	policy = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data: blob:; " +
		"connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'"
	// Only the sign-in page may contact Google.
	// https://developers.google.com/identity/gsi/web/guides/get-google-api-clientid#content_security_policy
	signInPolicy = "default-src 'none'; script-src 'self' https://accounts.google.com/gsi/client; " +
		"style-src 'self' https://accounts.google.com/gsi/style; img-src 'self' data:; " +
		"connect-src 'self' https://accounts.google.com/gsi/; frame-src https://accounts.google.com/gsi/; " +
		"form-action 'self'; base-uri 'none'; frame-ancestors 'none'"
)

func (s *Server) headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", policy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		if s.secure {
			h.Set("Strict-Transport-Security", "max-age=31536000")
			// Cloudflare tells how the visitor reached it. Without https, nobody can sign in.
			if strings.Contains(r.Header.Get("Cf-Visitor"), `"scheme":"http"`) {
				http.Redirect(w, r, s.origin+r.URL.RequestURI(), http.StatusPermanentRedirect)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// page hands out a teacher's page, or the sign-in page to anyone who is not signed in.
func (s *Server) page(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		// If the database cannot be asked, the page itself says that the server is unavailable.
		if _, err := s.signedIn(r.WithContext(ctx), s.now().Unix()); errors.Is(err, errSignedOut) {
			w.Header().Set("Content-Security-Policy", signInPolicy)
			w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin") // Google checks which site asks
			w.Header().Set("Cross-Origin-Opener-Policy", "same-origin-allow-popups")
			s.html(w, r, "signin.html")
			return
		}
		s.html(w, r, name)
	}
}

func (s *Server) html(w http.ResponseWriter, r *http.Request, name string) {
	w.Header().Set("Cache-Control", "no-store, no-transform") // so that Cloudflare adds no scripts to the page
	http.ServeFile(w, r, filepath.Join(s.webDir, name))
}

// asset hands out scripts and styles. Their names change with their content, so browsers can keep them.
func (s *Server) asset(w http.ResponseWriter, r *http.Request) {
	name := filepath.Join(s.webDir, "assets", filepath.Base(r.PathValue("file")))
	info, err := os.Stat(name)
	if err != nil || info.IsDir() || strings.HasPrefix(filepath.Base(name), ".") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeFile(w, r, name)
}
