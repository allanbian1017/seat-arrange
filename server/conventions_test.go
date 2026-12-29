package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/packages"
)

// Remarks from reviews that a program can check. Each is a rule in conventions_rules_test.go, and
// has samples below. See docs/adr/0035-review-remarks-become-checks.md.

// source is one file of the server, and what the compiler knows about it.
type source struct {
	layer string // the package without "seats/", such as "domain/turns"
	name  string // of the file
	fset  *token.FileSet
	file  *ast.File
	pkg   *types.Package
	info  *types.Info
}

// broken is a place that breaks a rule.
type broken struct {
	at      token.Pos
	problem string
}

type rule struct {
	name string
	adr  string // the start of the record that explains it
	find func(s source) []broken
}

func TestConventions(t *testing.T) {
	t.Parallel()
	loaded, err := packages.Load(&packages.Config{
		Mode: packages.NeedName | packages.NeedImports | packages.NeedDeps |
			packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo,
		BuildFlags: []string{"-tags=dev"}, // so that handler/dev_sign_in.go is checked too
	}, "./...")
	require.NoError(t, err)
	here, err := filepath.Abs(".")
	require.NoError(t, err)
	files := 0
	for _, pkg := range loaded {
		require.Empty(t, pkg.Errors)
		layer := strings.TrimPrefix(pkg.PkgPath, "seats/")
		if layer == "mocks" {
			continue // generated
		}
		for _, file := range pkg.Syntax {
			files++
			path, err := filepath.Rel(here, pkg.Fset.Position(file.Package).Filename)
			require.NoError(t, err)
			s := source{layer, filepath.Base(path), pkg.Fset, file, pkg.Types, pkg.TypesInfo}
			for _, r := range rules() {
				for _, b := range r.find(s) {
					t.Errorf("%s:%d: %s (rule %q, docs/adr/%s)",
						path, s.fset.Position(b.at).Line, b.problem, r.name, r.adr)
				}
			}
		}
	}
	require.Greater(t, files, 20, "the server's files were not found")
}

// Every rule has to find the mistake it was made for, and leave the right way alone.
func TestConventionsFindMistakes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		rule string
		path string
		code string
		want []string // the names each finding has to mention; empty if the code is right
	}{
		{"file name", "domain/usecase.go", ``, []string{"usecase.go"}},
		{"file name", "domain/chart.go", ``, nil},

		{"interface", "domain/access.go", `type ChartUsecase interface{}`, []string{"chart.go"}},
		{"interface", "domain/repo.go", `type Repo interface{}`, []string{"Repo"}},
		{"interface", "domain/student_turn.go", `type StudentTurnUsecase interface{}`, nil},
		{"interface", "repo/repo.go", `type Repo interface{}`, nil},

		{
			"clock", "domain/chart.go",
			`type ChartUsecase interface{ List(now int64) }`, []string{"List"},
		},
		{
			"clock", "domain/chart.go", `
			type Caller struct { Email string; Now int64 }
			type ChartUsecase interface { List(by Caller); Open(by *Caller) }`,
			[]string{"List", "Open"},
		},
		{
			"clock", "domain/chart.go", `
			type Caller struct { Email string }
			type State struct { Now int64 }
			type ChartUsecase interface { Open(by Caller) *State }`,
			nil,
		},

		{
			"time name", "domain/turns/turns.go",
			`type Waiting struct { Start int64; Deleted *int64 }`, []string{"Start", "Deleted"},
		},
		{
			"time name", "domain/turns/turns.go",
			`type Waiting struct { StartAt, LimitSeconds, Revision int64; Row int }`, nil,
		},

		{
			"enum", "domain/turns/turns.go",
			`const ( Running = "running"; Ended = "ended" )`, []string{"Running", "Ended"},
		},
		{
			"enum", "domain/turns/turns.go", `
			type Status string
			const ( Running Status = "running"; Ended Status = "ended" )`,
			[]string{"Running", "Ended"},
		},
		{
			"enum", "domain/turns/turns.go", `
			type Status int
			const ( Running Status = iota + 1; Ended )
			const topic = "turns"`,
			nil,
		},
		{
			"enum", "usecase/student_turn.go", `
			type turn struct { State string }
			func set(t *turn) { t.State = "closed" }`,
			[]string{"State"},
		},

		{
			"stored model", "domain/round.go",
			"type Round struct { Owner string `firestore:\"owner\"` }", []string{"Round"},
		},
		{
			"stored model", "repo/round_model.go",
			"type roundModel struct { Owner string `firestore:\"owner\"` }", nil,
		},

		{
			"request and answer", "handler/chart.go",
			"type chartView struct { ID string `json:\"id\"` }", []string{"chartView"},
		},
		{
			"request and answer", "handler/chart.go", `
			type chartResp struct { ID string ` + "`json:\"id\"`" + ` }
			type settings struct { ID string }`,
			nil,
		},

		{
			"middleware", "handler/sign_in.go", `
			type router struct{}
			func (router) Group(path string, before ...func()) {}
			func teacherOnly() {}
			func routes(r router) { r.Group("/charts", teacherOnly) }`,
			[]string{"teacherOnly"},
		},
		{
			"middleware", "handler/middleware.go", `
			type router struct{}
			func (router) Group(path string, before ...func()) {}
			func teacherOnly() {}
			func routes(r router) { r.Group("/charts", teacherOnly) }`,
			nil,
		},

		{
			"constructor", "usecase/chart.go", `
			type Charts struct { Repo any }
			func (c *Charts) List() {}`,
			[]string{"New", "Repo"},
		},
		{
			"constructor", "usecase/chart.go", `
			type Charts struct { repo any }
			func (c *Charts) List() {}
			func MakeCharts() *Charts { return nil }`,
			[]string{"New"},
		},
		{
			"constructor", "usecase/chart.go", `
			type Charts struct { repo any }
			func (c *Charts) List() {}
			func NewCharts() (*Charts, error) { return nil, nil }
			type Plan struct { Title string }`,
			nil,
		},

		{
			"pointer", "usecase/chart.go", `
			type round struct { link string }
			func same(a, b *round) bool { return a == b || a != b }`,
			[]string{"==", "!="},
		},
		{
			"pointer", "usecase/chart.go", `
			type round struct { link string }
			func same(a, b *round) bool { return a != nil && nil != b && a.link == b.link }`,
			nil,
		},
	}
	known, tested := map[string]rule{}, map[string]bool{}
	for _, r := range rules() {
		known[r.name] = r
	}
	for _, tt := range tests {
		tested[tt.rule] = true
		t.Run(fmt.Sprintf("%s/%s/%d", tt.rule, tt.path, len(tt.want)), func(t *testing.T) {
			t.Parallel()
			require.Contains(t, known, tt.rule)
			found := known[tt.rule].find(sample(t, tt.path, tt.code))
			require.Len(t, found, len(tt.want))
			for i, b := range found {
				assert.Contains(t, b.problem, tt.want[i])
			}
		})
	}
	for name := range known {
		assert.Contains(t, tested, name, "this rule has no sample")
	}
}

// sample is a file that exists only in a test. It imports nothing.
func sample(t *testing.T, path, code string) source {
	t.Helper()
	fset, layer := token.NewFileSet(), filepath.Dir(path)
	name := filepath.Base(layer)
	file, err := parser.ParseFile(fset, path, "package "+name+"\n"+code, 0)
	require.NoError(t, err)
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
	}
	pkg, err := (&types.Config{}).Check(layer, fset, []*ast.File{file}, info)
	require.NoError(t, err)
	return source{layer, filepath.Base(path), fset, file, pkg, info}
}
