package params

import (
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/shopspring/decimal"
)

func TestDefaultLoadsAndValidates(t *testing.T) {
	set, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	y, ok := set.ForYear(2026)
	if !ok {
		t.Fatal("2026 missing")
	}
	if got := y.Dec("ias").String(); got != "537.13" {
		t.Errorf("IAS 2026 = %s, want 537.13", got)
	}
	if y.Int("irs_jovem.max_years") != 10 {
		t.Error("irs_jovem.max_years")
	}
	if y.LastVerified() == "" {
		t.Error("LastVerified empty")
	}
	if src := y.Source("ias"); src.URL == "" || src.VerifiedOn == "" {
		t.Errorf("source incomplete: %+v", src)
	}
	if _, ok := y.ForYear(2026); !ok {
		t.Error("ForYear(2026) via Year")
	}
	if _, ok := y.ForYear(1999); ok {
		t.Error("ForYear(1999) should be missing")
	}
	if len(y.Keys()) == 0 {
		t.Error("no keys")
	}
}

// TestNoSecondaryParams: v1 requires every parameter to come from an official
// source (or be an explicit modelling assumption).
func TestNoSecondaryParams(t *testing.T) {
	set := MustDefault()
	for _, year := range set.Years() {
		y, _ := set.ForYear(year)
		for _, k := range y.Keys() {
			if m, _ := y.Meta(k); m.Verification == VerificationSecondary {
				t.Errorf("%d %s: only secondary sources — verify against an official source", year, k)
			}
		}
	}
}

func TestPanicsOnMissingKey(t *testing.T) {
	y, _ := MustDefault().ForYear(2026)
	for name, f := range map[string]func(){
		"Dec":      func() { y.Dec("nope") },
		"Brackets": func() { y.Brackets("nope") },
		"Steps":    func() { y.Steps("nope") },
		"Source":   func() { y.Source("nope") },
		"IntFrac":  func() { y.Int("ias") },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected panic")
				}
			}()
			f()
		})
	}
}

const meta = `unit: x
    valid_from: 2026-01-01
    valid_to: 2026-12-31
    source: s
    source_url: https://example.org
    verified_on: 2026-12-01
    verification: official`

func load(t *testing.T, body string) error {
	t.Helper()
	_, err := Load(fstest.MapFS{"2026.yaml": {Data: []byte(body)}})
	return err
}

func TestLoadRejectsBadFiles(t *testing.T) {
	cases := map[string]string{
		"year mismatch":  "year: 2025\n",
		"unknown field":  "year: 2026\nfoo: 1\n",
		"bad value":      "year: 2026\nscalars:\n  a:\n    value: abc\n    " + meta + "\n",
		"missing source": "year: 2026\nscalars:\n  a:\n    value: \"1\"\n    unit: x\n    valid_from: 2026-01-01\n    valid_to: 2026-12-31\n    verified_on: 2026-12-01\n    verification: official\n",
		"bad date":       "year: 2026\nscalars:\n  a:\n    value: \"1\"\n    " + strings.Replace(meta, "2026-01-01", "01/01/2026", 1) + "\n",
		"to before from": "year: 2026\nscalars:\n  a:\n    value: \"1\"\n    " + strings.Replace(meta, "2026-12-31", "2025-12-31", 1) + "\n",
		"bad verify":     "year: 2026\nscalars:\n  a:\n    value: \"1\"\n    " + strings.Replace(meta, "verification: official", "verification: maybe", 1) + "\n",
		"http url":       "year: 2026\nscalars:\n  a:\n    value: \"1\"\n    " + strings.Replace(meta, "https://", "http://", 1) + "\n",
		"bad verified":   "year: 2026\nscalars:\n  a:\n    value: \"1\"\n    " + strings.Replace(meta, "verified_on: 2026-12-01", "verified_on: soon", 1) + "\n",
		"brackets order": "year: 2026\nbrackets:\n  b:\n    " + meta + "\n    rows:\n      - {up_to: \"10\", rate: \"0\", average: \"0\"}\n      - {up_to: \"5\", rate: \"0.1\", average: \"0\"}\n      - {rate: \"0.2\"}\n",
		"brackets open":  "year: 2026\nbrackets:\n  b:\n    " + meta + "\n    rows:\n      - {up_to: \"10\", rate: \"0\", average: \"0\"}\n",
		"brackets mid":   "year: 2026\nbrackets:\n  b:\n    " + meta + "\n    rows:\n      - {rate: \"0\"}\n      - {rate: \"0.1\"}\n",
		"brackets avg":   "year: 2026\nbrackets:\n  b:\n    " + meta + "\n    rows:\n      - {up_to: \"10\", rate: \"0\"}\n      - {rate: \"0.1\"}\n",
		"brackets rate":  "year: 2026\nbrackets:\n  b:\n    " + meta + "\n    rows:\n      - {rate: \"x\"}\n",
		"steps gap":      "year: 2026\nsteps:\n  s:\n    " + meta + "\n    rows:\n      - {from: 1, to: 1, value: \"1\"}\n      - {from: 3, to: 4, value: \"0.5\"}\n",
		"steps value":    "year: 2026\nsteps:\n  s:\n    " + meta + "\n    rows:\n      - {from: 1, to: 1, value: \"x\"}\n",
		"duplicate key":  "year: 2026\nscalars:\n  a:\n    value: \"1\"\n    " + meta + "\nsteps:\n  a:\n    " + meta + "\n    rows: []\n",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if err := load(t, body); err == nil {
				t.Error("expected error")
			}
		})
	}
	if _, err := Load(fstest.MapFS{}); err == nil {
		t.Error("empty FS should fail")
	}
}

func TestLoadAcceptsModelWithLocalURL(t *testing.T) {
	body := "year: 2026\nscalars:\n  a:\n    value: \"1\"\n    " +
		strings.NewReplacer("https://example.org", "docs/modelling.md", "verification: official", "verification: model").Replace(meta) + "\n"
	if err := load(t, body); err != nil {
		t.Fatal(err)
	}
}

func TestRMRTable2026(t *testing.T) {
	y, _ := MustDefault().ForYear(2026)
	const municipalities = 308 // all Portuguese municipalities
	if n := len(y.LookupRows("porta65.rmr")); n != municipalities {
		t.Fatalf("RMR rows = %d, want %d", n, municipalities)
	}
	// Spot checks against the IHRU PDF.
	for name, want := range map[string][2]string{
		"Lisboa":                      {"1", "1006"},
		"PORTO":                       {"0", "587"},
		"Évora":                       {"1", "531"},
		"Vila Real de Santo António":  {"5", "1257"},
		"Figueira de Castelo Rodrigo": {"2", "495"},
	} {
		row, ok := y.Lookup("porta65.rmr", name)
		if !ok {
			t.Errorf("%s: missing", name)
			continue
		}
		col := int(decimal.RequireFromString(want[0]).IntPart())
		if !row[col].Equal(decimal.RequireFromString(want[1])) {
			t.Errorf("%s T%d = %s, want %s", name, col, row[col], want[1])
		}
	}
	if m, _ := y.Meta("porta65.rmr"); m.Verification != VerificationOfficial {
		t.Error("RMR must be official")
	}
	if !y.Date("apoio_renda.contract_cutoff").Equal(time.Date(2023, 3, 15, 0, 0, 0, 0, time.UTC)) {
		t.Error("apoio_renda cutoff")
	}
	if len(y.LookupAll("abono.monthly_amounts")) != 4 {
		t.Error("abono amounts rows")
	}
}

func TestLookupAndDateErrors(t *testing.T) {
	y, _ := MustDefault().ForYear(2026)
	for name, f := range map[string]func(){
		"Date":      func() { y.Date("nope") },
		"Lookup":    func() { y.Lookup("nope", "x") },
		"LookupAll": func() { y.LookupAll("nope") },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected panic")
				}
			}()
			f()
		})
	}
	bad := map[string]string{
		"bad date":     "year: 2026\ndates:\n  d:\n    value: soon\n    " + meta + "\n",
		"bad lookup":   "year: 2026\nlookups:\n  l:\n    " + meta + "\n    rows:\n      a: [x]\n",
		"column count": "year: 2026\nlookups:\n  l:\n    " + meta + "\n    columns: [a, b]\n    rows:\n      a: [\"1\"]\n",
		"dup row":      "year: 2026\nlookups:\n  l:\n    " + meta + "\n    rows:\n      Évora: [\"1\"]\n      EVORA: [\"2\"]\n",
		"bad name":     "",
	}
	for name, body := range bad {
		t.Run(name, func(t *testing.T) {
			fsys := fstest.MapFS{"2026.yaml": {Data: []byte(body)}}
			if name == "bad name" {
				fsys = fstest.MapFS{"rates.yaml": {Data: []byte("year: 2026\n")}}
			}
			if _, err := Load(fsys); err == nil {
				t.Error("expected error")
			}
		})
	}
}
