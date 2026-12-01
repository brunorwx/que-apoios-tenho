package domain

import (
	"testing"

	"github.com/shopspring/decimal"
)

func d(s string) decimal.Decimal { return decimal.RequireFromString(s) }

func ptr(s string) *decimal.Decimal { v := d(s); return &v }

func TestBracketTableTax(t *testing.T) {
	// CIRS 2026 first three brackets + open top.
	table := BracketTable{
		{UpTo: ptr("8342"), Rate: d("0.122"), Average: d("0.122")},
		{UpTo: ptr("12587"), Rate: d("0.152"), Average: d("0.13212")},
		{Rate: d("0.207")},
	}
	cases := map[string]string{
		"0":     "0",
		"-5":    "0",
		"8342":  "1017.724",
		"10000": "1269.74",    // 8342×0,122 + 1658×0,152
		"15000": "2162.48544", // 12587×0,13212 + 2413×0,207
	}
	for in, want := range cases {
		if got := table.Tax(d(in)); !got.Equal(d(want)) {
			t.Errorf("Tax(%s) = %s, want %s", in, got, want)
		}
	}
	flat := BracketTable{{UpTo: ptr("100"), Rate: d("0"), Average: d("0")}, {UpTo: ptr("200"), Rate: d("0.1")}, {Rate: d("0.05"), Flat: true}}
	if got := flat.Tax(d("300")); !got.Equal(d("15")) {
		t.Errorf("flat Tax = %s", got)
	}
	if !flat.FirstLimit().Equal(d("100")) || !flat.ProgressiveLimit().Equal(d("200")) {
		t.Error("limits")
	}
	if !(BracketTable{}).FirstLimit().IsZero() || !(BracketTable{}).Tax(d("10")).IsZero() {
		t.Error("empty table")
	}
}

func TestStepTable(t *testing.T) {
	s := StepTable{{From: 1, To: 1, Value: d("1")}, {From: 2, To: 4, Value: d("0.75")}}
	if v, ok := s.Lookup(3); !ok || !v.Equal(d("0.75")) {
		t.Error("lookup 3")
	}
	if _, ok := s.Lookup(5); ok {
		t.Error("lookup 5")
	}
	if !s.Min().Equal(d("0.75")) || !s.Max().Equal(d("1")) {
		t.Error("min/max")
	}
	if !(StepTable{}).Min().IsZero() {
		t.Error("empty min")
	}
}

func TestFormat(t *testing.T) {
	cases := map[string]string{
		"29542.15": "29 542,15 €",
		"330539":   "330 539 €",
		"5.5":      "5,50 €",
		"0.05":     "0,05 €",
		"-1234":    "-1 234 €",
	}
	for in, want := range cases {
		if got := FormatEUR(d(in)); got != want {
			t.Errorf("FormatEUR(%s) = %q, want %q", in, got, want)
		}
	}
	if got := FormatPct(d("0.338")); got != "33,8 %" {
		t.Errorf("FormatPct = %q", got)
	}
}

func TestRange(t *testing.T) {
	r := Range{Min: d("1.4"), Max: d("2.6")}
	if w := r.Whole(); !w.Min.Equal(d("1")) || !w.Max.Equal(d("3")) {
		t.Error("Whole")
	}
	if s := r.Scale(d("2")); !s.Max.Equal(d("5.2")) {
		t.Error("Scale")
	}
	if c := (Range{Min: d("1.005"), Max: d("2.004")}).Cents(); !c.Min.Equal(d("1.01")) || !c.Max.Equal(d("2")) {
		t.Errorf("Cents %+v", c)
	}
	if !(Range{Min: d("0"), Max: d("0")}).IsZero() || r.IsZero() {
		t.Error("IsZero")
	}
}

func TestBuyers(t *testing.T) {
	h := Household{Adults: []Person{{ID: "a"}, {ID: "b"}}}
	if len(h.Buyers()) != 2 {
		t.Error("no purchase -> all adults")
	}
	h.Housing.Purchase = &Purchase{BuyerIDs: []string{"b"}}
	if b := h.Buyers(); len(b) != 1 || b[0].ID != "b" {
		t.Error("buyer ids")
	}
}
