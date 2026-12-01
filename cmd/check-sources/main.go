// Command check-sources re-downloads the official documents listed in
// rules/sources.yaml and compares their sha256 with the recorded one.
//
//	go run ./cmd/check-sources            # report; exit 1 if anything changed
//	go run ./cmd/check-sources -update    # also write the new hashes and dates
//	go run ./cmd/check-sources -report r.md   # write a Markdown report (for the drift PR)
//
// A changed hash is a "rule drift alert": a maintainer must re-read the
// document and re-verify the listed parameters before merging.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Source is one official document.
type Source struct {
	ID         string   `yaml:"id"`
	URL        string   `yaml:"url"`
	SHA256     string   `yaml:"sha256"`
	VerifiedOn string   `yaml:"verified_on"`
	Params     []string `yaml:"params"`
	Regenerate string   `yaml:"regenerate,omitempty"`
}

// Manifest is rules/sources.yaml.
type Manifest struct {
	Sources []Source `yaml:"sources"`
}

// Outcome is the check result for one source.
type Outcome struct {
	Source  Source
	NewHash string
	Err     error
}

// Changed reports whether the document differs from the recorded copy.
func (o Outcome) Changed() bool { return o.Err == nil && o.NewHash != o.Source.SHA256 }

func main() {
	path := flag.String("manifest", "rules/sources.yaml", "sources manifest")
	update := flag.Bool("update", false, "write new hashes to the manifest")
	report := flag.String("report", "", "write a Markdown report to this file")
	flag.Parse()
	changed, err := run(*path, *update, *report, http.DefaultClient, time.Now())
	if err != nil {
		fmt.Fprintln(os.Stderr, "check-sources:", err)
		os.Exit(2)
	}
	if changed {
		os.Exit(1)
	}
}

func run(path string, update bool, reportPath string, client *http.Client, now time.Time) (bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	var m Manifest
	if err := yaml.Unmarshal(raw, &m); err != nil {
		return false, err
	}
	outcomes := Check(m, client)
	changed := false
	for _, o := range outcomes {
		switch {
		case o.Err != nil:
			fmt.Printf("ERROR   %s: %v\n", o.Source.ID, o.Err)
		case o.Changed():
			changed = true
			fmt.Printf("CHANGED %s (%s)\n", o.Source.ID, o.Source.URL)
		default:
			fmt.Printf("ok      %s\n", o.Source.ID)
		}
	}
	if reportPath != "" {
		if err := os.WriteFile(reportPath, []byte(Report(outcomes)), 0o644); err != nil {
			return changed, err
		}
	}
	if update && changed {
		for i, o := range outcomes {
			if o.Changed() {
				m.Sources[i].SHA256 = o.NewHash
				m.Sources[i].VerifiedOn = now.Format(time.DateOnly) + " (hash only — re-verify params)"
			}
		}
		var buf bytes.Buffer
		buf.WriteString(header(raw))
		enc := yaml.NewEncoder(&buf)
		enc.SetIndent(2)
		if err := enc.Encode(m); err != nil {
			return changed, err
		}
		if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
			return changed, err
		}
	}
	return changed, nil
}

// header keeps the manifest's leading comment block.
func header(raw []byte) string {
	var b strings.Builder
	for _, line := range strings.SplitAfter(string(raw), "\n") {
		if !strings.HasPrefix(line, "#") {
			break
		}
		b.WriteString(line)
	}
	return b.String()
}

// Check downloads every source and hashes it.
func Check(m Manifest, client *http.Client) []Outcome {
	out := make([]Outcome, 0, len(m.Sources))
	for _, s := range m.Sources {
		h, err := fetchHash(client, s.URL)
		out = append(out, Outcome{Source: s, NewHash: h, Err: err})
	}
	return out
}

func fetchHash(client *http.Client, url string) (string, error) {
	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %s", resp.Status)
	}
	h := sha256.New()
	if _, err := io.Copy(h, resp.Body); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Report renders the outcomes as Markdown for the drift PR body.
func Report(outcomes []Outcome) string {
	var b strings.Builder
	b.WriteString("## Rule drift alert\n\nOfficial documents changed since the parameters were verified. Re-read each one, re-verify the listed parameters (update `verified_on`), and run the regenerate command if given.\n\n")
	b.WriteString("| Source | Status | Parameters to re-verify |\n|---|---|---|\n")
	for _, o := range outcomes {
		status := "unchanged"
		switch {
		case o.Err != nil:
			status = "⚠ could not fetch: " + o.Err.Error()
		case o.Changed():
			status = "**changed**"
		}
		fmt.Fprintf(&b, "| [%s](%s) | %s | %s |\n", o.Source.ID, o.Source.URL, status, strings.Join(o.Source.Params, ", "))
	}
	for _, o := range outcomes {
		if o.Changed() && o.Source.Regenerate != "" {
			fmt.Fprintf(&b, "\nRegenerate `%s`: `%s`\n", o.Source.ID, strings.ReplaceAll(o.Source.Regenerate, "$URL", o.Source.URL))
		}
	}
	return b.String()
}
