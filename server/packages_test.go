package main

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// mayUse says which others each package may import; see docs/server-packages.md.
func mayUse() map[string][]string {
	return map[string][]string{
		"domain/turns": {},
		"domain":       {"seats/domain/turns", "github.com/lithammer/"},
		"usecase":      {"seats/domain", "seats/repo", "seats/service", "github.com/golang-jwt/"},
		"repo":         {"seats/domain", "cloud.google.com/", "google.golang.org/grpc/"},
		"service":      {"seats/domain", "google.golang.org/api/"},
		"handler":      {"seats/domain", "github.com/gin-gonic/"},
		"mocks":        {"seats/", "github.com/stretchr/"}, // only for tests
	}
}

func TestPackagesKeepToTheirLayer(t *testing.T) {
	t.Parallel()
	const format = `{{.ImportPath}}{{range .Imports}} {{.}}{{end}}`
	out, err := exec.CommandContext(t.Context(), "go", "list", "-f", format, "./...").Output()
	require.NoError(t, err)
	rules, seen := mayUse(), 0
	for line := range strings.Lines(string(out)) {
		used := strings.Fields(line)
		name := strings.TrimPrefix(used[0], "seats/")
		if name == "seats" {
			continue // main.go puts everything together
		}
		allowed, known := rules[name]
		if !known {
			t.Errorf("package %s is not described yet", name)
			continue
		}
		seen++
		for _, other := range used[1:] {
			first, _, _ := strings.Cut(other, "/")
			if first != "seats" && !strings.Contains(first, ".") {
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
	if seen != len(rules) {
		t.Errorf("%d packages found, want %d", seen, len(rules))
	}
}
