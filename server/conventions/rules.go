package conventions

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"unicode"
)

// To add a rule: write it here, and give it samples in rules_test.go.
func rules() []rule {
	return []rule{
		{"filename", "0024", vagueFileNames},
		{"interface", "0024", misplacedInterfaces},
		{"clock", "0028", useCasesToldTheTime},
		{"timename", "0008", unclearTimes},
		{"enum", "0032", textsInsteadOfEnums},
		{"storedmodel", "0034", storedOutsideRepo},
		{"reqresp", "0027", unclearJSON},
		{"middleware", "0035", misplacedMiddleware},
		{"constructor", "0027", missingConstructors},
		{"pointer", "0035", comparedPointers},
		{"revision", "0036", revisionsUsedInCode},
		{"roundchart", "0036", roundsSavedAlone},
		{"updatedat", "0039", changesTimedInCode},
	}
}

func (s source) inDomain() bool { return s.layer == "domain" || s.layer == "domain/turns" }

// typesIn calls visit for every type that has a name.
func (s source) typesIn(visit func(name *ast.Ident, t types.Type)) {
	ast.Inspect(s.file, func(n ast.Node) bool {
		if spec, ok := n.(*ast.TypeSpec); ok {
			visit(spec.Name, s.info.Defs[spec.Name].Type().Underlying())
		}
		return true
	})
}

// A file is named after its topic, not after the kind of thing in it.
func vagueFileNames(s source) []broken {
	switch strings.TrimSuffix(s.name, ".go") {
	case "domain", "usecase", "usecases", "service", "services", "interface", "interfaces",
		"type", "types", "model", "models", "name", "names",
		"util", "utils", "helper", "helpers", "common", "misc":
		return []broken{{s.file.Name.Pos(), s.name + " does not say what the file is about"}}
	}
	return nil
}

// ChartUsecase is in domain/chart.go. What the repo and the services can do is defined there.
func misplacedInterfaces(s source) (found []broken) {
	if s.layer != "domain" {
		return nil
	}
	s.typesIn(func(name *ast.Ident, t types.Type) {
		topic, isUseCase := strings.CutSuffix(name.Name, "Usecase")
		file := snake(topic) + ".go"
		switch {
		case !types.IsInterface(t):
		case !isUseCase && name.Name != "TestClock":
			found = append(found, broken{name.Pos(), name.Name +
				" is not a use case, so define it in the package that implements it"})
		case file != s.name:
			found = append(found, broken{name.Pos(), name.Name + " belongs in " + file})
		}
	})
	return found
}

func snake(name string) string {
	var b strings.Builder
	for i, r := range name {
		if unicode.IsUpper(r) && i > 0 {
			b.WriteByte('_')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// A use case asks its own clock.
func useCasesToldTheTime(s source) (found []broken) {
	if s.layer != "domain" {
		return nil
	}
	s.typesIn(func(_ *ast.Ident, t types.Type) {
		methods, ok := t.(*types.Interface)
		if !ok {
			return
		}
		for method := range methods.ExplicitMethods() {
			for input := range method.Signature().Params().Variables() {
				if strings.EqualFold(input.Name(), "now") || hasNow(input.Type()) {
					found = append(found, broken{input.Pos(), method.Name() +
						" is told the time; give the use case a clock when it is made"})
				}
			}
		}
	})
	return found
}

func hasNow(t types.Type) bool {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	fields, ok := t.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	for field := range fields.Fields() {
		if field.Name() == "Now" {
			return true
		}
	}
	return false
}

// Times are int64, so only the name can say which numbers are times.
func unclearTimes(s source) (found []broken) {
	s.typesIn(func(name *ast.Ident, t types.Type) {
		fields, ok := t.(*types.Struct)
		if !ok {
			return
		}
		for field := range fields.Fields() {
			kind := field.Type()
			if p, ok := kind.(*types.Pointer); ok {
				kind = p.Elem()
			}
			isInt64 := types.Identical(kind, types.Typ[types.Int64])
			if isInt64 && field.Exported() && !saysWhatItCounts(field.Name()) {
				found = append(found, broken{field.Pos(), fmt.Sprintf(
					"%s.%s is unclear: call a time %[2]sAt, and a length of time %[2]sSeconds",
					name.Name, field.Name())})
			}
		}
	})
	return found
}

func saysWhatItCounts(name string) bool {
	switch name {
	case "Now", "Tail": // times, explained where they are defined
		return true
	case "Revision", "N": // no times
		return true
	}
	return strings.HasSuffix(name, "At") || strings.HasSuffix(name, "Until") ||
		strings.HasSuffix(name, "Seconds")
}

// A fixed set of values is a type of its own, with a number for each value.
func textsInsteadOfEnums(s source) (found []broken) {
	if !s.inDomain() && s.layer != "usecase" {
		return nil
	}
	ast.Inspect(s.file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.GenDecl:
			if n.Tok != token.CONST || !s.inDomain() {
				return true
			}
			var texts []broken
			for _, spec := range n.Specs {
				values, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, name := range values.Names {
					c, ok := s.info.Defs[name].(*types.Const)
					if ok && c.Val().Kind() == constant.String {
						texts = append(texts, broken{name.Pos(), name.Name +
							" is one of several texts; make them an enum with String()"})
					}
				}
			}
			if len(texts) > 1 {
				found = append(found, texts...)
			}
		case *ast.AssignStmt:
			for i, to := range n.Lhs {
				field, ok := to.(*ast.SelectorExpr)
				if !ok || i >= len(n.Rhs) {
					continue
				}
				if text, ok := n.Rhs[i].(*ast.BasicLit); ok && text.Kind == token.STRING {
					found = append(found, broken{text.Pos(), fmt.Sprintf(
						"%s is set to the text %s; make it an enum", field.Sel.Name, text.Value)})
				}
			}
		}
		return true
	})
	return found
}

// Only repo knows how things are stored.
func storedOutsideRepo(s source) (found []broken) {
	if s.layer == "repo" {
		return nil
	}
	s.typesIn(func(name *ast.Ident, t types.Type) {
		if hasTag(t, "firestore") {
			found = append(found, broken{name.Pos(), name.Name +
				" has firestore tags; they belong on a …Model in repo"})
		}
	})
	return found
}

func hasTag(t types.Type, key string) bool {
	fields, ok := t.(*types.Struct)
	if !ok {
		return false
	}
	for i := range fields.NumFields() {
		if _, ok := reflect.StructTag(fields.Tag(i)).Lookup(key); ok {
			return true
		}
	}
	return false
}

// The name says whether JSON comes in or goes out.
func unclearJSON(s source) (found []broken) {
	if s.layer != "handler" {
		return nil
	}
	s.typesIn(func(name *ast.Ident, t types.Type) {
		isClear := strings.HasSuffix(name.Name, "Req") || strings.HasSuffix(name.Name, "Resp")
		if hasTag(t, "json") && !isClear {
			found = append(found, broken{name.Pos(), name.Name +
				" has json tags, so its name has to end in Req or Resp"})
		}
	})
	return found
}

// What runs before the handlers is all in one place.
func misplacedMiddleware(s source) (found []broken) {
	if s.layer != "handler" {
		return nil
	}
	ast.Inspect(s.file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		to, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || (to.Sel.Name != "Use" && to.Sel.Name != "Group") {
			return true
		}
		for _, input := range call.Args {
			var name *ast.Ident
			switch input := input.(type) {
			case *ast.Ident:
				name = input
			case *ast.SelectorExpr:
				name = input.Sel
			default:
				continue
			}
			before, ok := s.info.Uses[name].(*types.Func)
			if !ok || before.Pkg() == nil || before.Pkg().Path() != s.pkg.Path() {
				continue
			}
			file := filepath.Base(s.fset.Position(before.Pos()).Filename)
			if file != "middleware.go" && file != "browser_security.go" {
				found = append(found, broken{input.Pos(), fmt.Sprintf(
					"%s runs before the handlers, so move it from %s to middleware.go",
					name.Name, file)})
			}
		}
		return true
	})
	return found
}

// A part of the server is made by New…, and cannot be changed from outside afterwards.
func missingConstructors(s source) (found []broken) {
	if !slices.Contains([]string{"handler", "usecase", "repo", "service"}, s.layer) {
		return nil
	}
	s.typesIn(func(name *ast.Ident, t types.Type) {
		fields, ok := t.(*types.Struct)
		self := s.info.Defs[name].Type()
		if !ok || !name.IsExported() || types.NewMethodSet(types.NewPointer(self)).Len() == 0 {
			return
		}
		if !hasNew(s.pkg, self) {
			found = append(found, broken{name.Pos(), name.Name +
				" needs a function that makes it, with a name that begins with New"})
		}
		for field := range fields.Fields() {
			if field.Exported() {
				found = append(found, broken{field.Pos(), fmt.Sprintf(
					"%s.%s can be changed from outside; make it private, and an input of New",
					name.Name, field.Name())})
			}
		}
	})
	return found
}

func hasNew(pkg *types.Package, made types.Type) bool {
	for _, name := range pkg.Scope().Names() {
		f, ok := pkg.Scope().Lookup(name).(*types.Func)
		if !ok || !strings.HasPrefix(name, "New") || f.Signature().Results().Len() == 0 {
			continue
		}
		first := f.Signature().Results().At(0).Type()
		if types.Identical(first, made) || types.Identical(first, types.NewPointer(made)) {
			return true
		}
	}
	return false
}

// Two pointers are equal only if they point to the same thing in memory, whatever is in it.
func comparedPointers(s source) (found []broken) {
	isPointer := func(e ast.Expr) bool {
		_, ok := s.info.TypeOf(e).(*types.Pointer)
		return ok
	}
	ast.Inspect(s.file, func(n ast.Node) bool {
		c, ok := n.(*ast.BinaryExpr)
		if ok && (c.Op == token.EQL || c.Op == token.NEQ) && isPointer(c.X) && isPointer(c.Y) {
			found = append(found, broken{c.OpPos, c.Op.String() +
				" compares two pointers, not what they point to; compare what identifies the two"})
		}
		return true
	})
	return found
}

// The database compares revisions, and repo gives a chart the next one.
func revisionsUsedInCode(s source) (found []broken) {
	if s.layer == "repo" {
		return nil
	}
	isRevision := func(e ast.Expr) bool {
		field, ok := e.(*ast.SelectorExpr)
		return ok && field.Sel.Name == "Revision"
	}
	ast.Inspect(s.file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BinaryExpr:
			if isRevision(n.X) || isRevision(n.Y) {
				found = append(found, broken{n.OpPos, "Revision is used with " + n.Op.String() +
					" here; let the database find the chart at this revision, with ChartAt"})
			}
		case *ast.IncDecStmt:
			if isRevision(n.X) {
				found = append(found, broken{n.TokPos,
					"Revision is counted here; SaveChart does that"})
			}
		}
		return true
	})
	return found
}

// The revision of a chart also stands for its round, so both are saved together.
func roundsSavedAlone(s source) (found []broken) {
	if s.layer != "usecase" {
		return nil
	}
	for _, d := range s.file.Decls {
		var rounds []broken
		withChart := false
		ast.Inspect(d, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			to, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			switch to.Sel.Name {
			case "SaveChart":
				withChart = true
			case "SaveRound", "CreateRound":
				rounds = append(rounds, broken{to.Sel.Pos(), to.Sel.Name +
					" is called without SaveChart, so the chart keeps its revision; save both"})
			}
			return true
		})
		if !withChart {
			found = append(found, rounds...)
		}
	}
	return found
}

// Firestore knows when each document was last changed.
func changesTimedInCode(s source) (found []broken) {
	if s.layer != "usecase" {
		return nil
	}
	refuse := func(name *ast.Ident) {
		if name.Name == "UpdatedAt" {
			found = append(found, broken{name.Pos(),
				"UpdatedAt is set here; leave it out, the database keeps the time of each change"})
		}
	}
	ast.Inspect(s.file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, to := range n.Lhs {
				if field, ok := to.(*ast.SelectorExpr); ok {
					refuse(field.Sel)
				}
			}
		case *ast.KeyValueExpr:
			if name, ok := n.Key.(*ast.Ident); ok {
				refuse(name)
			}
		}
		return true
	})
	return found
}
