package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const example = "../../examples/young-couple-buying.yaml"

func TestEvalHuman(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"eval", example}, &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Pode pedir", "IRS Jovem", "Quase lá", "Última verificação das regras"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output missing %q", want)
		}
	}
}

func TestEvalJSON(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"eval", "-json", "-year", "2026", example}, &out); err != nil {
		t.Fatal(err)
	}
	var v map[string]any
	if err := json.Unmarshal(out.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	if v["year"].(float64) != 2026 {
		t.Error("year")
	}
}

func TestParams(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"params", "2026"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "irs_jovem.cap_ias_factor") {
		t.Error("params listing")
	}
}

func TestErrors(t *testing.T) {
	dir := t.TempDir()
	badField := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(badField, []byte("adults: []\nwat: 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{}, {"nope"}, {"eval"}, {"eval", "missing.yaml"}, {"eval", badField},
		{"params", "x"}, {"params", "1990"},
	} {
		if err := run(args, &bytes.Buffer{}); err == nil {
			t.Errorf("%v: expected error", args)
		}
	}
}
