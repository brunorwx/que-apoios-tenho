package main

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/shopspring/decimal"

	"github.com/brunorwx/que-apoios-tenho/rules/params"
)

func TestRenderLoadsAsParams(t *testing.T) {
	rows := []Row{
		{Municipality: "VILA REAL DE SANTO", NUTS3: "ALGARVE", Rents: [typologies]decimal.Decimal{
			decimal.NewFromInt(536), decimal.NewFromInt(671), decimal.NewFromInt(866),
			decimal.NewFromInt(1034), decimal.NewFromInt(1146), decimal.NewFromInt(1257)}},
		{Municipality: "ABRANTES", NUTS3: "MÉDIO TEJO", Rents: [typologies]decimal.Decimal{
			decimal.NewFromInt(399), decimal.NewFromInt(399), decimal.NewFromInt(560),
			decimal.NewFromInt(560), decimal.NewFromInt(703), decimal.NewFromInt(703)}},
	}
	doc, err := Render(2026, rows, "https://example.org/rmr.pdf", "abc", "2026-12-01")
	if err != nil {
		t.Fatal(err)
	}
	base, err := os.ReadFile(filepath.Join("..", "..", "rules", "params", "2026.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	set, err := params.Load(fstest.MapFS{"2026.yaml": {Data: base}, "2026.rmr.yaml": {Data: doc}})
	if err != nil {
		t.Fatal(err)
	}
	y, _ := set.ForYear(2026)
	v, ok := y.Lookup("porta65.rmr", "Vila Real de Santo António")
	if !ok || !v[5].Equal(decimal.NewFromInt(1257)) {
		t.Fatalf("truncated name not expanded: %v %v", v, ok)
	}
	if _, err := Render(2026, append(rows, rows[1]), "u", "s", "d"); err == nil {
		t.Error("duplicate municipality should fail")
	}
}

func TestParseRejectsNonPDF(t *testing.T) {
	if _, err := Parse([]byte("not a pdf")); err == nil {
		t.Error("expected error")
	}
	if err := run(0, "", "", "", "", ""); err == nil {
		t.Error("missing year should fail")
	}
	if err := run(2026, "", "", "", "", ""); err == nil {
		t.Error("missing input should fail")
	}
	if err := run(2026, "x.pdf", "", "", "", ""); err == nil {
		t.Error("-in without -source-url should fail")
	}
}
