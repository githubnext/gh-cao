package valueprocedure

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// GoTestCounts counts top-level tests and those whose first statement is t.Parallel().
type GoTestCounts struct {
	Marked int `json:"marked"`
	Total  int `json:"total"`
}

type goParallel struct {
	def     Definition
	weekday time.Weekday
	cache   *blobCache[GoTestCounts]
}

func newGoParallel(def Definition, weekday string) (*goParallel, error) {
	if def.Unit != "percent" || def.Direction != "higher_is_better" {
		return nil, errors.New("go parallel-first coverage requires percent and higher_is_better")
	}
	day, err := parseWeekday(weekday)
	if err != nil {
		return nil, err
	}
	return &goParallel{def, day, newBlobCache(countGoParallelTests)}, nil
}

func (m *goParallel) Definition() Definition { return m.def }
func (m *goParallel) Cutoffs(start, end time.Time) []time.Time {
	return weekdayCutoffs(m.weekday, start, end)
}

func (m *goParallel) Measure(ctx context.Context, source Source, sha string) (Snapshot, error) {
	snapshot := Snapshot{SHA: sha}
	entries, err := source.Tree(ctx, sha)
	if err != nil {
		return snapshot, err
	}
	counts := &GoTestCounts{}
	entries = slices.DeleteFunc(entries, func(entry TreeEntry) bool {
		return !regularFile(entry) || !strings.HasSuffix(entry.Path, "_test.go") || strings.Contains("/"+entry.Path, "/vendor/")
	})
	if err := m.cache.prefetch(ctx, source, entries); err != nil {
		return snapshot, err
	}
	for _, entry := range entries {
		file, err := m.cache.get(ctx, source, entry)
		if err != nil {
			return snapshot, err
		}
		counts.Total += file.Total
		counts.Marked += file.Marked
	}
	snapshot.GoTests = counts
	if counts.Total > 0 {
		value := 100 * float64(counts.Marked) / float64(counts.Total)
		snapshot.Value = &value
	}
	return snapshot, nil
}

func countGoParallelTests(path string, src []byte) (GoTestCounts, error) {
	var counts GoTestCounts
	file, err := parser.ParseFile(token.NewFileSet(), path, src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return counts, err
	}
	if ast.IsGenerated(file) {
		return counts, nil
	}
	importName := ""
	for _, spec := range file.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return counts, err
		}
		if importPath == "testing" {
			importName = "testing"
			if spec.Name != nil {
				importName = spec.Name.Name
			}
		}
	}
	if importName == "" {
		return counts, nil
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil || fn.Type.TypeParams != nil || fn.Type.Results != nil || fn.Type.Params.NumFields() != 1 {
			continue
		}
		suffix, ok := strings.CutPrefix(fn.Name.Name, "Test")
		first, _ := utf8.DecodeRuneInString(suffix)
		if !ok || unicode.IsLower(first) {
			continue
		}
		param := fn.Type.Params.List[0]
		pointer, ok := param.Type.(*ast.StarExpr)
		if !ok || !testingT(pointer.X, importName) {
			continue
		}
		counts.Total++
		if len(param.Names) == 1 && len(fn.Body.List) > 0 && firstParallelCall(fn.Body.List[0], param.Names[0].Name) {
			counts.Marked++
		}
	}
	return counts, nil
}

func testingT(expr ast.Expr, importName string) bool {
	switch t := expr.(type) {
	case *ast.SelectorExpr:
		id, ok := t.X.(*ast.Ident)
		return ok && id.Name == importName && t.Sel.Name == "T"
	case *ast.Ident:
		return importName == "." && t.Name == "T"
	}
	return false
}

func firstParallelCall(stmt ast.Stmt, receiver string) bool {
	expr, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := expr.X.(*ast.CallExpr)
	if !ok || len(call.Args) != 0 {
		return false
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "Parallel" {
		return false
	}
	id, ok := selector.X.(*ast.Ident)
	return ok && id.Name == receiver
}
