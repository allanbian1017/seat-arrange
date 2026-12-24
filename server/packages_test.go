package main

import (
	"net/http"
	"os/exec"
	"strings"
	"testing"
)

// Each package may use only these others; see docs/server-packages.md.
var mayUse = map[string][]string{
	"model":   {"github.com/lithammer/"},
	"usecase": {"seats/model", "github.com/golang-jwt/"},
	"repo":    {"seats/model", "seats/usecase", "cloud.google.com/", "google.golang.org/grpc/"},
	"service": {"google.golang.org/api/"},
	"handler": {"seats/model", "seats/usecase", "github.com/gin-gonic/"},
}

func TestPackagesKeepToTheirLayer(t *testing.T) {
	out, err := exec.Command("go", "list", "-f", `{{.ImportPath}}{{range .Imports}} {{.}}{{end}}`, "./...").Output()
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for line := range strings.Lines(string(out)) {
		used := strings.Fields(line)
		name := strings.TrimPrefix(used[0], "seats/")
		if name == "seats" {
			continue // main.go puts everything together
		}
		allowed, known := mayUse[name]
		if !known {
			t.Errorf("package %s is not described yet", name)
			continue
		}
		seen++
		for _, other := range used[1:] {
			if first, _, _ := strings.Cut(other, "/"); first != "seats" && !strings.Contains(first, ".") {
				if (other == "net/http" || other == "os") && name != "handler" {
					t.Errorf("%s uses %s, which belongs in handler", name, other)
				}
				continue // Go's own
			}
			ok := false
			for _, prefix := range allowed {
				ok = ok || strings.HasPrefix(other, prefix)
			}
			if !ok {
				t.Errorf("%s may not use %s", name, other)
			}
		}
	}
	if seen != len(mayUse) {
		t.Errorf("%d packages found, want %d", seen, len(mayUse))
	}
}

// What Gin does differently from Go's own router unless it is told otherwise.
func TestAddressesAreExact(t *testing.T) {
	t.Parallel()
	b := newWorld(t).teacher(lin)
	for _, path := range []string{"/", "/admin", "/healthz", "/assets/app-12345678.js", "/api/charts"} {
		if a := b.send("HEAD", path, nil); a.status != http.StatusOK {
			t.Error("HEAD", path, a.status)
		}
	}
	for address, want := range map[string]int{
		"POST /healthz":    http.StatusMethodNotAllowed,
		"PATCH /api/me":    http.StatusMethodNotAllowed,
		"GET /admin/":      http.StatusNotFound,
		"GET /api/charts/": http.StatusNotFound,
	} {
		method, path, _ := strings.Cut(address, " ")
		if a := b.send(method, path, nil); a.status != want {
			t.Error(address, a.status)
		} else if a.header.Get("Content-Security-Policy") == "" {
			t.Error(address, "has no security headers")
		}
	}
	b.refused("POST", "/api/charts", `{"title":"a"} {}`, http.StatusBadRequest, "bad_request")
}
