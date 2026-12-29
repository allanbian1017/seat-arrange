package conventions

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis"
)

// Every rule has to find the mistake it was made for, and leave the right way alone.
func TestRulesFindMistakes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		rule string
		path string
		code string
		want []string // the names each finding has to mention; empty if the code is right
	}{
		{"filename", "domain/usecase.go", ``, []string{"usecase.go"}},
		{"filename", "domain/chart.go", ``, nil},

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
			"timename", "domain/turns/turns.go",
			`type Waiting struct { Start int64; Deleted *int64 }`,
			[]string{"StartAt", "DeletedAt"},
		},
		{
			"timename", "domain/turns/turns.go",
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
			"storedmodel", "domain/round.go",
			"type Round struct { Owner string `firestore:\"owner\"` }", []string{"Round"},
		},
		{
			"storedmodel", "repo/round_model.go",
			"type roundModel struct { Owner string `firestore:\"owner\"` }", nil,
		},

		{
			"reqresp", "handler/chart.go",
			"type chartView struct { ID string `json:\"id\"` }", []string{"chartView"},
		},
		{
			"reqresp", "handler/chart.go", `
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

		{
			"revision", "usecase/chart.go", `
			type Chart struct { Revision int64 }
			func save(shown int64, c *Chart) bool { c.Revision++; return shown != c.Revision }`,
			[]string{"counted", "!="},
		},
		{
			"revision", "usecase/chart.go", `
			type Chart struct { Revision int64 }
			func save(shown int64, c *Chart) { c.Revision = shown }`,
			nil,
		},
		{
			"revision", "repo/firestore.go", `
			type Chart struct { Revision int64 }
			func isNew(c *Chart) bool { return c.Revision == 0 }`,
			nil,
		},

		{
			"roundchart", "usecase/access.go", `
			type Tx interface { SaveRound(); CreateRound() }
			func remove(tx Tx) { tx.SaveRound(); func() { tx.CreateRound() }() }`,
			[]string{"SaveRound", "CreateRound"},
		},
		{
			"roundchart", "usecase/chart.go", `
			type Tx interface { SaveChart(); SaveRound() }
			func change(tx Tx) { tx.SaveChart(); tx.SaveRound() }`,
			nil,
		},

		{
			"updatedat", "usecase/chart.go", `
			type Chart struct { UpdatedAt int64 }
			func change(c *Chart, now int64) { c.UpdatedAt = now }
			func create(now int64) *Chart { return &Chart{UpdatedAt: now} }`,
			[]string{"UpdatedAt", "UpdatedAt"},
		},
		{
			"updatedat", "usecase/chart.go", `
			type Chart struct { UpdatedAt int64 }
			func newer(a, b *Chart) bool { return a.UpdatedAt > b.UpdatedAt }`,
			nil,
		},
		{
			"updatedat", "repo/firestore.go", `
			type Chart struct { UpdatedAt int64 }
			func read(c *Chart, at int64) { c.UpdatedAt = at }`,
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
			found := find(t, known[tt.rule], tt.path, tt.code)
			require.Len(t, found, len(tt.want))
			for i, problem := range found {
				assert.Contains(t, problem, tt.want[i])
			}
		})
	}
	for name := range known {
		assert.Contains(t, tested, name, "this rule has no sample")
	}
}

// find runs a rule as golangci-lint does, on a file that exists only here and imports nothing.
func find(t *testing.T, r rule, path, code string) []string {
	t.Helper()
	fset, layer := token.NewFileSet(), filepath.Dir(path)
	file, err := parser.ParseFile(fset, path, "package "+filepath.Base(layer)+"\n"+code, 0)
	require.NoError(t, err)
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
	}
	pkg, err := (&types.Config{}).Check("seats/"+layer, fset, []*ast.File{file}, info)
	require.NoError(t, err)
	var found []string
	_, err = r.analyzer().Run(&analysis.Pass{
		Fset:      fset,
		Files:     []*ast.File{file},
		Pkg:       pkg,
		TypesInfo: info,
		Report:    func(d analysis.Diagnostic) { found = append(found, d.Message) },
	})
	require.NoError(t, err)
	return found
}

func TestGolangciLintCanUseTheRules(t *testing.T) {
	t.Parallel()
	all, err := plugin{}.BuildAnalyzers()
	require.NoError(t, err)
	require.NoError(t, analysis.Validate(all))
	assert.Len(t, all, len(rules()))
}
