package benefits

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// trKeys returns every string literal passed as the format of a tr() call in
// this package's non-test sources.
func trKeys(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	fset := token.NewFileSet()
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) < 2 {
				return true
			}
			if id, ok := call.Fun.(*ast.Ident); !ok || id.Name != "tr" {
				return true
			}
			lit, ok := call.Args[1].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				t.Errorf("%s: tr() format must be a string literal", fset.Position(call.Pos()))
				return true
			}
			s, err := strconv.Unquote(lit.Value)
			if err != nil {
				t.Fatal(err)
			}
			seen[s] = true
			return true
		})
	}
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func TestEveryMessageHasEnglish(t *testing.T) {
	keys := trKeys(t)
	if len(keys) == 0 {
		t.Fatal("no tr() calls found")
	}
	for _, k := range keys {
		en, ok := messagesEN[k]
		if !ok {
			t.Errorf("missing English for %q", k)
			continue
		}
		if strings.Count(en, "%") != strings.Count(k, "%") {
			t.Errorf("verb count differs:\n  pt %q\n  en %q", k, en)
		}
	}
	used := map[string]bool{}
	for _, k := range keys {
		used[k] = true
	}
	for k := range messagesEN {
		if !used[k] {
			t.Errorf("unused English message for %q", k)
		}
	}
}
