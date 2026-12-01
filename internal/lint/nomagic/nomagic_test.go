package nomagic

import (
	"os"
	"path/filepath"
	"testing"
)

// TestBenefitsHaveNoMagicNumbers is the CI gate for rules/benefits.
func TestBenefitsHaveNoMagicNumbers(t *testing.T) {
	findings, err := CheckDir(filepath.Join("..", "..", "..", "rules", "benefits"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range findings {
		t.Error(f)
	}
}

func TestDetectsLiterals(t *testing.T) {
	dir := t.TempDir()
	src := `package x
const a = 35
var b = 0.75
var c = "0.008"
var ok0, ok1, okText = 0, 1, "Adulto"
`
	if err := os.WriteFile(filepath.Join(dir, "x.go"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "x_test.go"), []byte("package x\nvar t = 42\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	findings, err := CheckDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 3 {
		t.Fatalf("got %d findings, want 3: %v", len(findings), findings)
	}
}
