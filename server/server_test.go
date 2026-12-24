package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"cloud.google.com/go/firestore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"seats/domain"
)

const (
	admin = "admin@school.example"
	lin   = "lin@school.example"
	chen  = "chen@school.example"
	start = int64(1799632800) // 2027-01-11 10:00 in Taiwan
)

// These tests send requests through all the layers, to a local Firestore. What one layer does by
// itself is tested in its own package.

// world is a server on an empty database of its own, with a clock the test moves by hand.
type world struct {
	*site

	db      *firestore.Client
	t       *testing.T
	seconds atomic.Int64
	handler http.Handler
}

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
	require.NotEmpty(t, os.Getenv("FIRESTORE_EMULATOR_HOST"),
		"these tests need the local test database: npm run test:server")
	db, err := firestore.NewClient(t.Context(), "test-"+strings.ToLower(domain.NewID()))
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, db.Close()) })
	web := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(web, "assets"), 0o755))
	for _, name := range []string{
		"index.html", "signin.html", "student.html", "assets/app-12345678.js",
	} {
		require.NoError(t, os.WriteFile(filepath.Join(web, name), []byte(name), 0o600))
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

func (s *world) later(by int64) { s.seconds.Add(by) }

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
	body   object
}

func (a answer) errorCode() string {
	code, _ := a.body["error"].(string)
	return code
}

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
	if strings.HasPrefix(a.header.Get("Content-Type"), "application/json") {
		assert.NoError(b.t, json.Unmarshal(w.Body.Bytes(), &a.body))
	}
	return a
}

// send makes a request as the site's own pages do. body is sent as JSON, or as it is if it is a
// string.
func (b *browser) send(method, path string, body any) answer {
	var data []byte
	switch body := body.(type) {
	case nil:
	case string:
		data = []byte(body)
	default:
		var err error
		data, err = json.Marshal(body)
		require.NoError(b.t, err)
	}
	r := httptest.NewRequest(method, path, bytes.NewReader(data))
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	return b.request(r)
}

// ok is send for requests that have to work.
func (b *browser) ok(method, path string, body any) object {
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
	r := httptest.NewRequest(http.MethodPost, "/auth/google", strings.NewReader(form))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Sec-Fetch-Site", "cross-site") // Google's button posts from Google
	r.Header.Set("Origin", "https://accounts.google.com")
	return b.request(r)
}

// teacher signs in someone, after adding them to the allowed list if needed.
func (s *world) teacher(email string) *browser {
	s.t.Helper()
	if email != admin {
		s.teacher(admin).ok("POST", "/api/teachers", object{"email": email})
	}
	b := s.browser()
	if a := b.google("google:" + email); a.header.Get("Location") != "/" {
		s.t.Fatalf("%s could not sign in: %s", email, a.header.Get("Location"))
	}
	return b
}

// object is JSON as a page sends or gets it.
type object = map[string]any

// class is a chart as a page sends it, with count students s1, s2, … and the first seated ones in
// order.
func class(cols, rows, count, seated int) object {
	students := make([]any, 0, count)
	seats := make([]any, cols*rows)
	for i := range count {
		id := "s" + strconv.Itoa(i+1)
		students = append(students, object{
			"id": id, "no": "A" + strconv.Itoa(1015+i), "name": "Name" + id,
		})
		if i < seated {
			seats[i] = id
		}
	}
	return object{
		"title": "三年甲班", "cols": cols, "rows": rows, "frontAtTop": false,
		"students": students, "seats": seats, "locked": []any{},
	}
}

// part returns what a JSON object holds under this name, which has to be a T.
func part[T any](t *testing.T, from object, name string) T {
	t.Helper()
	found, ok := from[name].(T)
	require.True(t, ok, "%s is %v", name, from[name])
	return found
}

func (b *browser) create(content object) (path string, chart object) {
	b.t.Helper()
	chart = part[object](b.t, b.ok("POST", "/api/charts", content), "chart")
	return "/api/charts/" + part[string](b.t, chart, "id"), chart
}

// edit returns a chart from the server as a page sends it back, with some fields changed.
func edit(chart object, changes object) object {
	out := object{}
	for _, key := range []string{
		"title", "cols", "rows", "frontAtTop", "students", "seats", "locked", "revision",
	} {
		out[key] = chart[key]
	}
	maps.Copy(out, changes)
	return out
}

// copy is a second device of the same teacher.
func (b *browser) copy() *browser {
	return &browser{world: b.world, cookies: maps.Clone(b.cookies)}
}

func TestATeacherFromStartToEnd(t *testing.T) {
	t.Parallel()
	s := newWorld(t)
	if a := s.browser().google("google:" + lin); a.header.Get("Location") != "/?signin=denied" {
		t.Error("a stranger was not refused:", a.header.Get("Location"))
	}
	home := s.teacher(strings.ToUpper(lin)) // capital letters make no difference
	school := home.copy()
	path, chart := home.create(class(3, 2, 5, 1))
	saved := part[object](t, home.ok("PUT", path, edit(chart, object{"title": "home"})), "chart")
	assert.InEpsilon(t, 2, saved["revision"], 0)

	// R26: the old copy does not get in, and its page gets the newest chart.
	a := school.refused(
		"PUT",
		path,
		edit(chart, object{"title": "x"}),
		http.StatusConflict,
		"stale",
	)
	assert.Equal(t, "home", part[object](t, a.body, "chart")["title"])
	assert.Equal(t, "home", part[object](t, school.ok("GET", path, nil), "chart")["title"])

	// Two saves at the same moment: one of them wins, the other is told.
	done := make(chan int)
	for _, b := range []*browser{home, school} {
		go func() { done <- b.send("PUT", path, edit(saved, nil)).status }()
	}
	assert.ElementsMatch(t, []int{http.StatusOK, http.StatusConflict}, []int{<-done, <-done})

	boss, other := s.teacher(admin), s.teacher(chen)
	other.refused("GET", path, nil, http.StatusNotFound, "not_found") // R49
	other.refused("GET", "/api/teachers", nil, http.StatusForbidden, "not_admin")
	boss.ok("DELETE", "/api/teachers", object{"email": lin}) // R52
	home.refused("GET", path, nil, http.StatusUnauthorized, "signed_out")
	s.later(domain.KeepDeleted - 1)
	require.NoError(t, s.cleaning.Clean(t.Context(), s.Now().Unix()))
	s.teacher(lin).ok("GET", path, nil) // added again, with the same chart
	home.refused("GET", path, nil, http.StatusUnauthorized, "signed_out")
}

func TestWhatWasDeletedIsErasedAfter30Days(t *testing.T) {
	t.Parallel()
	s := newWorld(t)
	path, _ := s.teacher(lin).create(class(3, 2, 5, 1))
	s.teacher(chen).create(class(3, 2, 5, 1))
	s.teacher(lin).ok("DELETE", path, nil)
	s.later(domain.KeepDeleted)
	require.NoError(t, s.cleaning.Clean(t.Context(), s.Now().Unix()))
	assert.Equal(t, 1, s.count("charts"), "only the other teacher's chart stays")

	s.teacher(admin).ok("DELETE", "/api/teachers", object{"email": chen})
	s.later(domain.KeepDeleted)
	require.NoError(t, s.cleaning.Clean(t.Context(), s.Now().Unix()))
	assert.Zero(t, s.count("charts"))
	assert.Equal(t, 1, s.count("teachers"), "only the other teacher stays")
}

func (s *world) count(collection string) int {
	s.t.Helper()
	docs, err := s.db.Collection(collection).Documents(s.t.Context()).GetAll()
	require.NoError(s.t, err)
	return len(docs)
}

// The handler's own tests set this by hand. Here it comes from the settings, as on the real site.
func TestNobodySignsInWithoutGoogle(t *testing.T) {
	t.Parallel()
	b := newWorld(t).browser()
	for _, path := range []string{"/dev/sign-in", "/dev/clock"} {
		assert.Equal(t, http.StatusNotFound, b.send("POST", path, object{"email": admin}).status)
	}
	assert.Equal(t, false, b.ok("GET", "/auth/config", nil)["dev"])
}
