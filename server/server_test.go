package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"cloud.google.com/go/firestore"

	"seats/usecase"
)

const (
	admin = "admin@school.example"
	lin   = "lin@school.example"
	chen  = "chen@school.example"
	start = int64(1799632800) // 2027-01-11 10:00 in Taiwan
)

// world is a server on an empty database of its own, with a clock the test moves by hand.
type world struct {
	*site
	db      *firestore.Client
	t       *testing.T
	seconds atomic.Int64
	handler http.Handler
}

var worlds atomic.Int64

// google accepts "google:" and an address in place of a real token.
type google struct{}

func (google) Email(_ context.Context, token string) (string, error) {
	if email, ok := strings.CutPrefix(token, "google:"); ok {
		return email, nil
	}
	return "", errors.New("not signed by Google")
}

func newWorld(t *testing.T) *world {
	t.Helper()
	if os.Getenv("FIRESTORE_EMULATOR_HOST") == "" {
		t.Fatal("these tests need the local test database: npm run test:server")
	}
	project := fmt.Sprintf("test-%d-%d", os.Getpid(), worlds.Add(1))
	db, err := firestore.NewClient(context.Background(), project)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	web := t.TempDir()
	for _, name := range []string{"index.html", "signin.html", "student.html", "assets/app-12345678.js"} {
		os.MkdirAll(filepath.Join(web, filepath.Dir(name)), 0o755)
		os.WriteFile(filepath.Join(web, name), []byte(name), 0o644)
	}
	s := &world{t: t, db: db}
	s.seconds.Store(start)
	s.site = newSite(&settings{
		admin: admin, key: []byte(strings.Repeat("k", 32)), webDir: web, clientID: "client",
		now: func() time.Time { return time.Unix(s.seconds.Load(), 0) },
	}, db, google{})
	s.handler = s.Routes()
	return s
}

// at sets the clock to so many seconds after start.
func (s *world) at(seconds int64) { s.move(start + seconds) }
func (s *world) later(by int64)   { s.move(s.seconds.Load() + by) }

// move changes only the clock. The server counts as having worked all along; see stopped for the opposite.
func (s *world) move(to int64) {
	if err := s.Uptime.Record(context.Background(), to); err != nil {
		s.t.Fatal(err)
	}
	s.seconds.Store(to)
}

// stopped is a server that last worked at one moment and starts again at another. Its memory is empty.
func (s *world) stopped(from, to int64) {
	s.at(from)
	uptime := &usecase.Uptime{Repo: s.Uptime.Repo}
	s.Uptime, s.Students = uptime, usecase.NewStudents(uptime.Repo, uptime)
	s.seconds.Store(start + to)
}

// browser keeps cookies, as a real one does.
type browser struct {
	*world
	cookies map[string]string
}

func (s *world) browser() *browser { return &browser{s, map[string]string{}} }

type answer struct {
	status int
	header http.Header
	text   string
	body   map[string]any
}

func (a answer) errorCode() string { code, _ := a.body["error"].(string); return code }

func (b *browser) request(r *http.Request) answer {
	for name, value := range b.cookies {
		r.AddCookie(&http.Cookie{Name: name, Value: value})
	}
	w := httptest.NewRecorder()
	b.handler.ServeHTTP(w, r)
	for _, c := range w.Result().Cookies() {
		if c.MaxAge < 0 {
			delete(b.cookies, c.Name)
		} else {
			b.cookies[c.Name] = c.Value
		}
	}
	a := answer{status: w.Code, header: w.Header(), text: w.Body.String()}
	json.Unmarshal(w.Body.Bytes(), &a.body)
	return a
}

// send makes a request as the site's own pages do. body is sent as JSON, or as it is if it is a string.
func (b *browser) send(method, path string, body any) answer {
	var data []byte
	switch body := body.(type) {
	case nil:
	case string:
		data = []byte(body)
	default:
		var err error
		if data, err = json.Marshal(body); err != nil {
			b.t.Error(err)
		}
	}
	r := httptest.NewRequest(method, path, bytes.NewReader(data))
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	return b.request(r)
}

// ok is send for requests that have to work.
func (b *browser) ok(method, path string, body any) map[string]any {
	b.t.Helper()
	a := b.send(method, path, body)
	if a.status != http.StatusOK {
		b.t.Fatalf("%s %s: %d %s", method, path, a.status, a.text)
	}
	return a.body
}

func (b *browser) refused(method, path string, body any, status int, code string) answer {
	b.t.Helper()
	a := b.send(method, path, body)
	if a.status != status || a.errorCode() != code {
		b.t.Fatalf("%s %s: got %d %s, want %d %s", method, path, a.status, a.text, status, code)
	}
	return a
}

func (b *browser) google(token string) answer {
	b.cookies["g_csrf_token"] = "csrf"
	form := "credential=" + token + "&g_csrf_token=csrf"
	r := httptest.NewRequest("POST", "/auth/google", strings.NewReader(form))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Sec-Fetch-Site", "cross-site") // Google's button posts from Google
	r.Header.Set("Origin", "https://accounts.google.com")
	return b.request(r)
}

// teacher signs in someone, after adding them to the allowed list if needed.
func (s *world) teacher(email string) *browser {
	s.t.Helper()
	if email != admin {
		s.teacher(admin).ok("POST", "/api/teachers", map[string]any{"email": email})
	}
	b := s.browser()
	if a := b.google("google:" + email); a.header.Get("Location") != "/" {
		s.t.Fatalf("%s could not sign in: %s", email, a.header.Get("Location"))
	}
	return b
}

// class is a chart as a page sends it, with count students s1, s2, … and the first seated ones in order.
func class(cols, rows, count, seated int) map[string]any {
	students := []any{}
	seats := make([]any, cols*rows)
	for i := range count {
		id := fmt.Sprintf("s%d", i+1)
		students = append(students, map[string]any{"id": id, "no": fmt.Sprintf("A%d", 1015+i), "name": "Name" + id})
		if i < seated {
			seats[i] = id
		}
	}
	return map[string]any{
		"title": "三年甲班", "cols": cols, "rows": rows, "frontAtTop": false,
		"students": students, "seats": seats, "locked": []any{},
	}
}

func (b *browser) create(content map[string]any) (path string, chart map[string]any) {
	b.t.Helper()
	chart = b.ok("POST", "/api/charts", content)["chart"].(map[string]any)
	return "/api/charts/" + chart["id"].(string), chart
}

// edit returns a chart from the server as a page sends it back, with some fields changed.
func edit(chart map[string]any, changes map[string]any) map[string]any {
	out := map[string]any{}
	for _, key := range []string{"title", "cols", "rows", "frontAtTop", "students", "seats", "locked", "revision"} {
		out[key] = chart[key]
	}
	for key, value := range changes {
		out[key] = value
	}
	return out
}

func TestVisitorsWithoutHTTPS(t *testing.T) {
	s := newWorld(t)
	s.Origin, s.Secure = "https://seats.example", true
	for scheme, want := range map[string]int{"http": http.StatusPermanentRedirect, "https": http.StatusOK} {
		r := httptest.NewRequest("GET", "/c/k7m2q9x4w8np?a=1", nil)
		r.Header.Set("Cf-Visitor", `{"scheme":"`+scheme+`"}`)
		a := s.browser().request(r)
		if a.status != want {
			t.Errorf("%s: %d", scheme, a.status)
		}
		if to := a.header.Get("Location"); scheme == "http" && to != "https://seats.example/c/k7m2q9x4w8np?a=1" {
			t.Errorf("sent on to %q", to)
		}
		if scheme == "https" && !strings.Contains(a.header.Get("Cache-Control"), "no-transform") {
			t.Error("Cloudflare may change the page")
		}
	}
}
