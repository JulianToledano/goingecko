package integration

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/JulianToledano/goingecko/v3/api"
)

// TestEveryEndpointAndOptionIsTested needs no API key. It fails when a method of api.Client has no
// integration test, or when an option is not used by any of them.
func TestEveryEndpointAndOptionIsTested(t *testing.T) {
	tests, used := map[string]bool{}, map[string]bool{}
	for _, file := range parseFiles(t, "*_test.go") {
		ast.Inspect(file, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.FuncDecl:
				tests[n.Name.Name] = true
			case *ast.SelectorExpr:
				if pkg, ok := n.X.(*ast.Ident); ok {
					used[pkg.Name+"."+n.Sel.Name] = true
				}
			}
			return true
		})
	}

	contextType := reflect.TypeFor[context.Context]()
	clientType := reflect.TypeFor[*api.Client]()
	for i := range clientType.NumMethod() {
		method := clientType.Method(i)
		if method.Type.NumIn() > 1 && method.Type.In(1) == contextType && !tests["Test"+method.Name] {
			t.Errorf("%s has no integration test, add Test%s", method.Name, method.Name)
		}
	}

	for _, file := range parseFiles(t, "../api/*/*.go") {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "With") {
				continue
			}
			if option := file.Name.Name + "." + fn.Name.Name; !used[option] {
				t.Errorf("option %s is not used by any integration test", option)
			}
		}
	}
}

func parseFiles(t *testing.T, pattern string) []*ast.File {
	t.Helper()
	paths, err := filepath.Glob(pattern)
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatalf("no files match %s", pattern)
	}
	files := make([]*ast.File, 0, len(paths))
	for _, path := range paths {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	return files
}
