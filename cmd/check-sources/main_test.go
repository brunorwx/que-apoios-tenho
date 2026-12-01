package main

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/brunorwx/que-apoios-tenho/rules/params"
)

func TestDetectsAndUpdatesDrift(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/same.pdf":
			_, _ = w.Write([]byte("same"))
		case "/new.pdf":
			_, _ = w.Write([]byte("new content"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	sum := sha256.Sum256([]byte("same"))
	m := Manifest{Sources: []Source{
		{ID: "same", URL: srv.URL + "/same.pdf", SHA256: hex.EncodeToString(sum[:]), Params: []string{"a"}},
		{ID: "new", URL: srv.URL + "/new.pdf", SHA256: "old", Params: []string{"b"}, Regenerate: "go run x -url \"$URL\""},
		{ID: "gone", URL: srv.URL + "/gone.pdf", SHA256: "x", Params: []string{"c"}},
	}}
	dir := t.TempDir()
	path := filepath.Join(dir, "sources.yaml")
	raw, _ := yaml.Marshal(m)
	if err := os.WriteFile(path, append([]byte("# header\n"), raw...), 0o600); err != nil {
		t.Fatal(err)
	}
	report := filepath.Join(dir, "report.md")
	changed, err := run(path, true, report, srv.Client(), time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC))
	if err != nil || !changed {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	md, _ := os.ReadFile(report)
	for _, want := range []string{"**changed**", "could not fetch", "unchanged", "go run x -url \"" + srv.URL + "/new.pdf\""} {
		if !strings.Contains(string(md), want) {
			t.Errorf("report missing %q:\n%s", want, md)
		}
	}
	updated, _ := os.ReadFile(path)
	if !strings.HasPrefix(string(updated), "# header\n") || !strings.Contains(string(updated), "2027-01-05 (hash only") {
		t.Errorf("manifest not updated:\n%s", updated)
	}
	// Second run: no drift left except the unreachable source.
	changed, err = run(path, false, "", srv.Client(), time.Now())
	if err != nil || changed {
		t.Fatalf("second run changed=%v err=%v", changed, err)
	}
}

// Every parameter named in the real manifest must exist in the params.
func TestManifestParamsExist(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "rules", "sources.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var m Manifest
	if err := yaml.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	y, _ := params.MustDefault().ForYear(2026)
	for _, s := range m.Sources {
		if len(s.SHA256) != sha256.Size*2 || !strings.HasPrefix(s.URL, "https://") {
			t.Errorf("%s: bad hash or url", s.ID)
		}
		for _, k := range s.Params {
			if _, ok := y.Meta(k); !ok {
				t.Errorf("%s: unknown param %q", s.ID, k)
			}
		}
	}
	if _, err := run("missing.yaml", false, "", http.DefaultClient, time.Now()); err == nil {
		t.Error("missing manifest should fail")
	}
}
