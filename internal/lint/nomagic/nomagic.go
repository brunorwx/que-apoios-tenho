// Package nomagic enforces "formulas never hard-code numbers": it reports any
// numeric literal other than 0 or 1, and any string literal that is itself a
// number (e.g. decimal.RequireFromString("0.75")), in non-test Go files.
package nomagic

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
)

// Finding is one offending literal.
type Finding struct {
	Pos     token.Position
	Literal string
}

func (f Finding) String() string {
	return fmt.Sprintf("%s: numeric literal %s — move it to rules/params/<year>.yaml", f.Pos, f.Literal)
}

var allowed = map[string]bool{"0": true, "1": true}

// CheckDir scans every non-test .go file in dir.
func CheckDir(dir string) ([]Finding, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	var out []Finding
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, f, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok {
				return true
			}
			switch lit.Kind {
			case token.INT, token.FLOAT, token.IMAG:
				if !allowed[lit.Value] {
					out = append(out, Finding{Pos: fset.Position(lit.Pos()), Literal: lit.Value})
				}
			case token.STRING:
				s, err := strconv.Unquote(lit.Value)
				if err != nil {
					return true
				}
				if _, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil && !allowed[strings.TrimSpace(s)] {
					out = append(out, Finding{Pos: fset.Position(lit.Pos()), Literal: lit.Value})
				}
			}
			return true
		})
	}
	return out, nil
}
