// Package conventions is a linter for golangci-lint. It checks what reviews of this server asked
// for and no ready-made linter does; see docs/adr/0035-review-remarks-become-checks.md.
package conventions

import (
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
)

func init() { //nolint:gochecknoinits // golangci-lint learns about its plugins this way
	register.Plugin("conventions", func(any) (register.LinterPlugin, error) {
		return plugin{}, nil
	})
}

type plugin struct{}

func (plugin) GetLoadMode() string { return register.LoadModeTypesInfo }

func (plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	list := rules()
	all := make([]*analysis.Analyzer, 0, len(list))
	for _, r := range list {
		all = append(all, r.analyzer())
	}
	return all, nil
}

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
	name string // only letters
	adr  string // the start of the record that explains it
	find func(s source) []broken
}

func (r rule) analyzer() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: r.name,
		Doc:  "Explained in docs/adr/" + r.adr,
		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				s := source{
					layer: strings.TrimPrefix(pass.Pkg.Path(), "seats/"),
					name:  filepath.Base(pass.Fset.Position(file.Package).Filename),
					fset:  pass.Fset,
					file:  file,
					pkg:   pass.Pkg,
					info:  pass.TypesInfo,
				}
				for _, b := range r.find(s) {
					pass.Reportf(b.at, "%s (docs/adr/%s)", b.problem, r.adr)
				}
			}
			return nil, nil
		},
	}
}
