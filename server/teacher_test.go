package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"seats/handler"
	"seats/model"
)

// teacherAddresses is every address that only teachers may use. TestTeacherAddressesAreAllListed keeps it complete.
var teacherAddresses = []string{
	"GET /api/me",
	"GET /api/charts", "POST /api/charts",
	"GET /api/charts/{id}", "PUT /api/charts/{id}", "DELETE /api/charts/{id}",
	"POST /api/charts/{id}/restore", "POST /api/charts/{id}/lock", "POST /api/charts/{id}/unlock",
	"POST /api/charts/{id}/turns/check", "POST /api/charts/{id}/turns", "POST /api/charts/{id}/turns/cancel",
	"POST /api/charts/{id}/turns/closing", "POST /api/charts/{id}/turns/end",
	"GET /api/teachers", "POST /api/teachers", "DELETE /api/teachers",
}

func refusedEverywhere(t *testing.T, b *browser, path string, status int, code string) {
	t.Helper()
	for _, address := range teacherAddresses {
		method, at, _ := strings.Cut(address, " ")
		b.refused(method, strings.Replace(at, "/api/charts/{id}", path, 1), map[string]any{}, status, code)
	}
}

func TestOnlyAllowedTeachersGetIn(t *testing.T) {
	t.Parallel()
	s := newWorld(t)
	teacher := s.teacher(lin)
	path, _ := teacher.create(class(3, 2, 5, 1))

	stranger := s.browser()
	if a := stranger.google("google:stranger@gmail.com"); a.header.Get("Location") != "/?signin=denied" {
		t.Error("a stranger was not refused:", a.header.Get("Location"))
	}
	if a := stranger.google("forged"); a.header.Get("Location") != "/?signin=failed" {
		t.Error("a false token was not refused")
	}
	refusedEverywhere(t, stranger, path, http.StatusUnauthorized, "signed_out")

	s.teacher(admin).ok("DELETE", "/api/teachers", map[string]any{"email": lin})
	refusedEverywhere(t, teacher, path, http.StatusUnauthorized, "signed_out") // R52, at once
	if a := s.browser().google("google:" + lin); a.header.Get("Location") != "/?signin=denied" {
		t.Error("a removed teacher could sign in again")
	}

	other := s.teacher(chen)
	for _, address := range teacherAddresses {
		method, at, _ := strings.Cut(address, " ")
		if strings.Contains(at, "{id}") {
			var body any = edit(class(3, 2, 5, 1), map[string]any{"revision": 1})
			if strings.Contains(at, "turns") {
				body = map[string]any{}
			}
			other.refused(method, strings.Replace(at, "/api/charts/{id}", path, 1), body, http.StatusNotFound, "not_found") // R49
		}
		if strings.Contains(at, "teachers") {
			other.refused(method, at, map[string]any{"email": chen}, http.StatusForbidden, "not_admin") // R28
		}
	}
	if list := other.ok("GET", "/api/charts", nil)["charts"].([]any); len(list) != 0 {
		t.Error("another teacher's charts are listed:", list)
	}
}

func TestTeacherAddressesAreAllListed(t *testing.T) {
	listed := map[string]bool{}
	for _, address := range teacherAddresses {
		listed[address] = true
	}
	for _, route := range (&handler.Handler{}).Routes().Routes() {
		if route.Method == "HEAD" || !strings.HasPrefix(route.Path, "/api/") || strings.HasPrefix(route.Path, "/api/c/") {
			continue
		}
		address := route.Method + " " + strings.Replace(route.Path, ":id", "{id}", 1)
		if !listed[address] {
			t.Errorf("%s is missing from teacherAddresses, so the tests above do not cover it", address)
		}
		delete(listed, address)
	}
	for address := range listed {
		t.Errorf("%s is in teacherAddresses, but not on the site", address)
	}
}

func TestSignInFromGoogle(t *testing.T) {
	t.Parallel()
	s := newWorld(t)
	b := s.teacher(strings.ToUpper(lin)) // capital letters make no difference
	if me := b.ok("GET", "/api/me", nil); me["email"] != lin || me["admin"] != false {
		t.Error(me)
	}
	if me := s.teacher(admin).ok("GET", "/api/me", nil); me["admin"] != true {
		t.Error(me)
	}

	// Without the matching cookie, the form did not come from our sign-in page.
	r := httptest.NewRequest("POST", "/auth/google", strings.NewReader("credential=google:"+lin+"&g_csrf_token=csrf"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	c := s.browser()
	if a := c.request(r); a.header.Get("Location") != "/?signin=failed" || len(c.cookies) != 0 {
		t.Error("signed in without the CSRF cookie")
	}

	b.ok("POST", "/auth/sign-out", nil)
	b.refused("GET", "/api/me", nil, http.StatusUnauthorized, "signed_out")
}

func TestTokens(t *testing.T) {
	t.Parallel()
	s := newWorld(t)
	b := s.teacher(lin)
	token := b.cookies["seats"]
	try := func(token string) string {
		c := s.browser()
		c.cookies["seats"] = token
		return c.send("GET", "/api/me", nil).errorCode()
	}

	s.later(12*model.Hour - 1)
	if code := try(token); code != "" {
		t.Error("refused within 12 hours:", code)
	}
	s.later(1)
	if try(token) == "" {
		t.Error("accepted after 12 hours") // R67
	}
	s.at(0)

	parts := strings.Split(token, ".")
	otherToken := s.teacher(chen).cookies["seats"]
	changed := parts[0] + "." + strings.Split(otherToken, ".")[1] + "." + parts[2]
	if try(changed) == "" {
		t.Error("accepted a changed token")
	}
	claims := jwt.RegisteredClaims{Issuer: "seats", Subject: admin, IssuedAt: jwt.NewNumericDate(time.Unix(start, 0)),
		ExpiresAt: jwt.NewNumericDate(time.Unix(start+model.Hour, 0))}
	unsigned, _ := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	otherKey, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(strings.Repeat("x", 32)))
	claims.ExpiresAt = nil
	forever, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.Access.Key)
	for name, false := range map[string]string{"unsigned": unsigned, "other key": otherKey, "no expiry": forever, "empty": ""} {
		if try(false) == "" {
			t.Error("accepted:", name)
		}
	}

	// Removing and adding someone does not bring an old sign-in back.
	boss := s.teacher(admin)
	s.later(10)
	boss.ok("DELETE", "/api/teachers", map[string]any{"email": lin})
	boss.ok("POST", "/api/teachers", map[string]any{"email": lin})
	if try(token) == "" {
		t.Error("accepted a token older than addedAt")
	}
	if code := s.teacher(lin).send("GET", "/api/me", nil).errorCode(); code != "" {
		t.Error("a new sign-in was refused:", code)
	}
}

func TestOldCopyCannotOverwrite(t *testing.T) {
	t.Parallel()
	s := newWorld(t)
	home, school := s.teacher(lin), s.teacher(lin)
	path, chart := home.create(class(3, 2, 5, 1))
	saved := home.ok("PUT", path, edit(chart, map[string]any{"title": "home"}))["chart"].(map[string]any)
	if saved["revision"] != 2.0 {
		t.Error("revision:", saved["revision"])
	}
	a := school.refused("PUT", path, edit(chart, map[string]any{"title": "school"}), http.StatusConflict, "stale")
	if newest := a.body["chart"].(map[string]any); newest["title"] != "home" { // R26
		t.Error("the answer does not hold the newest chart:", newest)
	}
	if now := school.ok("GET", path, nil)["chart"].(map[string]any); now["title"] != "home" {
		t.Error("an old copy was saved:", now["title"])
	}

	// Two saves at the same moment: one of them wins, the other is told.
	done := make(chan int, 2)
	for range 2 {
		go func() { done <- home.world.copyOf(home).send("PUT", path, edit(saved, nil)).status }()
	}
	if a, b := <-done, <-done; a+b != http.StatusOK+http.StatusConflict {
		t.Error("two saves at once:", a, b)
	}
}

func (s *world) copyOf(b *browser) *browser {
	c := s.browser()
	for name, value := range b.cookies {
		c.cookies[name] = value
	}
	return c
}

func TestBadChartsAreRefused(t *testing.T) {
	t.Parallel()
	s := newWorld(t)
	b := s.teacher(lin)
	path, chart := b.create(class(3, 2, 5, 1))
	s1, long := "s1", strings.Repeat("字", 201)
	for name, changes := range map[string]map[string]any{
		"a student in two seats":   {"seats": []any{s1, s1, nil, nil, nil, nil}},
		"a seat for a stranger":    {"seats": []any{"x", nil, nil, nil, nil, nil}},
		"too few seats":            {"seats": []any{s1}},
		"a lock without a seat":    {"locked": []any{"s2"}},
		"a lock listed twice":      {"locked": []any{s1, s1}},
		"a room of 13 columns":     {"cols": 13},
		"a student listed twice":   {"students": []any{map[string]any{"id": s1, "no": "", "name": ""}, map[string]any{"id": s1, "no": "", "name": ""}}},
		"a very long name":         {"students": []any{map[string]any{"id": s1, "no": "1", "name": long}}},
		"a very long class name":   {"title": strings.Repeat("字", 81)},
		"a field nobody asked for": {"owner": chen},
	} {
		if a := b.send("PUT", path, edit(chart, changes)); a.status != http.StatusBadRequest {
			t.Errorf("%s: %d %s", name, a.status, a.text)
		}
	}
	b.ok("PUT", path, edit(chart, map[string]any{"title": strings.Repeat("字", 80), "locked": []any{s1}}))
}

func TestLockAllSeats(t *testing.T) {
	t.Parallel()
	b := newWorld(t).teacher(lin)
	path, chart := b.create(class(3, 2, 5, 1))
	moved := map[string]any{"seats": []any{nil, "s1", nil, nil, nil, nil}}
	chart = b.ok("POST", path+"/lock", edit(chart, moved))["chart"].(map[string]any) // saves first (R32)
	if chart["allLocked"] != true || chart["seats"].([]any)[1] != "s1" {
		t.Error(chart)
	}
	b.refused("PUT", path, edit(chart, map[string]any{"seats": []any{"s1", nil, nil, nil, nil, nil}}), http.StatusConflict, "all_locked")
	b.refused("PUT", path, edit(chart, map[string]any{"students": chart["students"].([]any)[:4]}), http.StatusConflict, "all_locked") // R59
	chart = b.ok("PUT", path, edit(chart, map[string]any{"title": "new name"}))["chart"].(map[string]any)
	chart = b.ok("POST", path+"/unlock", edit(chart, nil))["chart"].(map[string]any)
	b.ok("PUT", path, edit(chart, map[string]any{"seats": []any{"s1", nil, nil, nil, nil, nil}}))
}

func TestDeletedChartsWait30Days(t *testing.T) {
	t.Parallel()
	s := newWorld(t)
	path, chart := s.teacher(lin).create(class(3, 2, 5, 1))
	b := s.teacher(lin)
	b.ok("DELETE", path, nil)
	b.refused("GET", path, nil, http.StatusNotFound, "not_found")
	b.refused("PUT", path, edit(chart, map[string]any{"revision": 2}), http.StatusNotFound, "not_found")

	s.later(model.KeepDeleted - 1)
	b = s.teacher(lin)
	s.cleaning.Clean(context.Background(), s.Now().Unix())
	b.ok("POST", path+"/restore", nil) // R50
	b.ok("GET", path, nil)

	b.ok("DELETE", path, nil)
	s.later(model.KeepDeleted)
	b = s.teacher(lin)
	b.refused("POST", path+"/restore", nil, http.StatusNotFound, "not_found")
	if err := s.cleaning.Clean(context.Background(), s.Now().Unix()); err != nil {
		t.Fatal(err)
	}
	if n := s.count("charts"); n != 0 {
		t.Error("charts left:", n)
	}
}

func (s *world) count(collection string) int {
	docs, err := s.db.Collection(collection).Documents(context.Background()).GetAll()
	if err != nil {
		s.t.Fatal(err)
	}
	return len(docs)
}

func TestRemovedTeachersWait30Days(t *testing.T) {
	t.Parallel()
	s := newWorld(t)
	path, _ := s.teacher(lin).create(class(3, 2, 5, 1))
	s.teacher(chen).create(class(3, 2, 5, 1))
	remove := map[string]any{"email": lin}
	s.teacher(admin).ok("DELETE", "/api/teachers", remove)
	s.later(model.KeepDeleted - 1)
	s.cleaning.Clean(context.Background(), s.Now().Unix())
	s.teacher(lin).ok("GET", path, nil) // R52: added again, with the same charts

	s.teacher(admin).ok("DELETE", "/api/teachers", remove)
	s.later(model.KeepDeleted)
	if err := s.cleaning.Clean(context.Background(), s.Now().Unix()); err != nil {
		t.Fatal(err)
	}
	s.teacher(lin).refused("GET", path, nil, http.StatusNotFound, "not_found")
	if n := s.count("charts"); n != 1 {
		t.Error("charts left:", n, "instead of only the other teacher's")
	}
}

func TestAdminList(t *testing.T) {
	t.Parallel()
	s := newWorld(t)
	b := s.teacher(admin)
	b.refused("DELETE", "/api/teachers", map[string]any{"email": admin}, http.StatusConflict, "is_admin") // R53
	b.refused("DELETE", "/api/teachers", map[string]any{"email": lin}, http.StatusNotFound, "not_found")
	for _, bad := range []string{"", "lin", "a/b@school.example", "Lin <lin@school.example>"} {
		b.refused("POST", "/api/teachers", map[string]any{"email": bad}, http.StatusBadRequest, "bad_email")
	}
	list := b.ok("POST", "/api/teachers", map[string]any{"email": " LIN@school.example "})["teachers"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["email"] != lin {
		t.Error(list)
	}
	b.create(class(3, 2, 5, 1)) // the admin can use the teacher tools too
}

func TestPagesAndHeaders(t *testing.T) {
	t.Parallel()
	s := newWorld(t)
	guest, teacher := s.browser(), s.teacher(lin)
	page := func(b *browser, path string) (string, string) {
		a := b.send("GET", path, nil)
		return a.text, a.header.Get("Content-Security-Policy")
	}
	if text, csp := page(guest, "/"); text != "signin.html" || !strings.Contains(csp, "accounts.google.com") {
		t.Error("guests get", text, csp)
	}
	for _, path := range []string{"/", "/admin"} {
		if text, csp := page(teacher, path); text != "index.html" || strings.Contains(csp, "google") {
			t.Error("teachers get", text, csp)
		}
	}
	if a := guest.send("GET", "/assets/app-12345678.js", nil); a.status != 200 || !strings.Contains(a.header.Get("Cache-Control"), "immutable") {
		t.Error("asset:", a.status, a.header)
	}
	for _, path := range []string{"/assets/", "/assets/..%2findex.html", "/assets/nothing.js", "/index.html", "/dev/clock"} {
		if a := guest.send("GET", path, nil); a.status != http.StatusNotFound {
			t.Error(path, a.status)
		}
	}
}

func TestChangesComeOnlyFromOwnPages(t *testing.T) {
	t.Parallel()
	s := newWorld(t)
	b := s.teacher(lin)
	for _, from := range []string{"cross-site", "same-site"} {
		r := httptest.NewRequest("POST", "/api/charts", strings.NewReader("{}"))
		r.Header.Set("Sec-Fetch-Site", from)
		if a := b.request(r); a.status != http.StatusForbidden {
			t.Error(from, a.status)
		}
	}
	if n := s.count("charts"); n != 0 {
		t.Error("charts:", n)
	}
}

func TestSetupRefusesUnsafeSettings(t *testing.T) {
	good := map[string]string{"ADMIN_EMAIL": admin, "DEV_SIGN_IN": "1", "FIRESTORE_EMULATOR_HOST": "127.0.0.1:1", "GOOGLE_CLOUD_PROJECT": "p"}
	try := func(changes map[string]string) error {
		_, err := readSettings(func(name string) string {
			if v, ok := changes[name]; ok {
				return v
			}
			return good[name]
		})
		return err
	}
	if err := try(nil); err != nil {
		t.Error(err)
	}
	for name, changes := range map[string]map[string]string{
		"sign-in without Google on real data": {"FIRESTORE_EMULATOR_HOST": ""},
		"no admin":                            {"ADMIN_EMAIL": ""},
		"no Google client":                    {"DEV_SIGN_IN": ""},
		"no https":                            {"DEV_SIGN_IN": "", "GOOGLE_CLIENT_ID": "c", "SITE_ORIGIN": "http://seats.example"},
		"no key":                              {"DEV_SIGN_IN": "", "GOOGLE_CLIENT_ID": "c", "SITE_ORIGIN": "https://seats.example", "JWT_KEY_FILE": "/none"},
	} {
		if try(changes) == nil {
			t.Error("started with", name)
		}
	}
}
