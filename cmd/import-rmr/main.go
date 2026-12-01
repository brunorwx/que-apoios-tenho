// Command import-rmr turns the IHRU "Renda máxima admitida" PDF (Porta 65
// Jovem, one row per municipality, T0..T5) into rules/params/<year>.rmr.yaml.
//
//	go run ./cmd/import-rmr -year 2026 -url <official PDF URL>
//	go run ./cmd/import-rmr -year 2026 -in RendasMaximas_2026.pdf -source-url <official PDF URL>
//
// It records the sha256 of the source file so the drift check can detect
// when IHRU republishes the table. Generated YAML is committed; it is never
// fetched at runtime.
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
	"sort"
	"strings"
	"time"

	"github.com/ledongthuc/pdf"
	"github.com/shopspring/decimal"
	"gopkg.in/yaml.v3"
)

const typologies = 6 // T0..T5

func main() {
	year := flag.Int("year", 0, "parameter year")
	in := flag.String("in", "", "local PDF path (alternative to -url)")
	url := flag.String("url", "", "official PDF URL to download")
	sourceURL := flag.String("source-url", "", "official URL to record when using -in")
	out := flag.String("out", "", "output YAML (default rules/params/<year>.rmr.yaml)")
	verifiedOn := flag.String("verified-on", time.Now().Format(time.DateOnly), "verification date to record")
	flag.Parse()
	if err := run(*year, *in, *url, *sourceURL, *out, *verifiedOn); err != nil {
		fmt.Fprintln(os.Stderr, "import-rmr:", err)
		os.Exit(1)
	}
}

func run(year int, in, url, sourceURL, out, verifiedOn string) error {
	if year == 0 {
		return fmt.Errorf("-year is required")
	}
	raw, src, err := load(in, url, sourceURL)
	if err != nil {
		return err
	}
	rows, err := Parse(raw)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(raw)
	doc, err := Render(year, rows, src, hex.EncodeToString(sum[:]), verifiedOn)
	if err != nil {
		return err
	}
	if out == "" {
		out = fmt.Sprintf("rules/params/%d.rmr.yaml", year)
	}
	if err := os.WriteFile(out, doc, 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote %s: %d municipalities, sha256 %x\n", out, len(rows), sum)
	return nil
}

func load(in, url, sourceURL string) ([]byte, string, error) {
	switch {
	case url != "":
		resp, err := http.Get(url) //nolint:gosec // maintainer-supplied official URL
		if err != nil {
			return nil, "", err
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			return nil, "", fmt.Errorf("GET %s: %s", url, resp.Status)
		}
		b, err := io.ReadAll(resp.Body)
		return b, url, err
	case in != "":
		if sourceURL == "" {
			return nil, "", fmt.Errorf("-source-url is required with -in")
		}
		b, err := os.ReadFile(in)
		return b, sourceURL, err
	default:
		return nil, "", fmt.Errorf("one of -url or -in is required")
	}
}

// Row is one municipality's maximum rents.
type Row struct {
	Municipality string
	NUTS3        string
	Rents        [typologies]decimal.Decimal
}

// Parse extracts the table rows from the PDF bytes. Text fragments sharing an
// X position form one cell; a data row has name, NUTS III and six euro values.
func Parse(raw []byte) ([]Row, error) {
	r, err := pdf.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, err
	}
	var out []Row
	for i := 1; i <= r.NumPage(); i++ {
		textRows, err := r.Page(i).GetTextByRow()
		if err != nil {
			return nil, fmt.Errorf("page %d: %w", i, err)
		}
		// Most rows hold name, NUTS III and values on one baseline. Some put
		// the (two-line) names on a slightly different baseline: pair those
		// value-only rows with the nearest name-only row on the page.
		type pending struct {
			y     float64
			cells []string
		}
		var names, values []pending
		for _, tr := range textRows {
			cells := groupCells(tr.Content)
			hasEuro := len(cells) > 0 && strings.Contains(cells[len(cells)-1], "€")
			switch {
			case len(cells) == 2+typologies && hasEuro:
				row, err := toRow(cells[0], cells[1], cells[2:])
				if err != nil {
					return nil, fmt.Errorf("page %d: %w", i, err)
				}
				out = append(out, row)
			case len(cells) == typologies && hasEuro:
				values = append(values, pending{float64(tr.Position), cells})
			case len(cells) == 2 && !strings.Contains(strings.Join(cells, ""), "€"):
				names = append(names, pending{float64(tr.Position), cells})
			}
		}
		for _, v := range values {
			best, bestDY := -1, maxBaselineGap
			for j, n := range names {
				if dy := abs(n.y - v.y); dy < bestDY {
					best, bestDY = j, dy
				}
			}
			if best < 0 {
				return nil, fmt.Errorf("page %d: values %v have no municipality name", i, v.cells)
			}
			row, err := toRow(names[best].cells[0], names[best].cells[1], v.cells)
			if err != nil {
				return nil, fmt.Errorf("page %d: %w", i, err)
			}
			out = append(out, row)
			names = append(names[:best], names[best+1:]...)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no rows found: has the PDF layout changed?")
	}
	return out, nil
}

// maxBaselineGap is the largest vertical offset (PDF points) between a name
// and its values on a split row.
const maxBaselineGap = 8.0

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}

func toRow(name, nuts string, vals []string) (Row, error) {
	row := Row{Municipality: strings.TrimSpace(name), NUTS3: strings.TrimSpace(nuts)}
	for t := range typologies {
		v := strings.NewReplacer("€", "", ",", "", " ", "").Replace(vals[t])
		d, err := decimal.NewFromString(v)
		if err != nil {
			return Row{}, fmt.Errorf("%s T%d: %q", row.Municipality, t, vals[t])
		}
		row.Rents[t] = d
	}
	return row, nil
}

func groupCells(texts pdf.TextHorizontal) []string {
	var cells []string
	lastX := -1.0
	for _, t := range texts {
		if len(cells) == 0 || t.X != lastX {
			cells = append(cells, "")
			lastX = t.X
		}
		cells[len(cells)-1] += t.S
	}
	return cells
}

type lookupOut struct {
	Unit         string              `yaml:"unit"`
	ValidFrom    string              `yaml:"valid_from"`
	ValidTo      string              `yaml:"valid_to"`
	Source       string              `yaml:"source"`
	SourceURL    string              `yaml:"source_url"`
	VerifiedOn   string              `yaml:"verified_on"`
	Verification string              `yaml:"verification"`
	SourceSHA256 string              `yaml:"source_sha256"`
	Columns      []string            `yaml:"columns"`
	Rows         map[string]flowList `yaml:"rows"`
}

// flowList renders as [a, b, c] so each municipality is one line.
type flowList []string

func (f flowList) MarshalYAML() (any, error) {
	n := &yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle}
	for _, v := range f {
		n.Content = append(n.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: v})
	}
	return n, nil
}

// truncatedNames maps names the PDF cuts short to the full municipality name.
var truncatedNames = map[string]string{
	"VILA REAL DE SANTO":  "VILA REAL DE SANTO ANTONIO",
	"SANTA MARTA DE":      "SANTA MARTA DE PENAGUIAO",
	"FIGUEIRA DE CASTELO": "FIGUEIRA DE CASTELO RODRIGO",
}

type fileOut struct {
	Year    int                  `yaml:"year"`
	Lookups map[string]lookupOut `yaml:"lookups"`
}

// Render produces the params fragment, with rows sorted for stable diffs.
func Render(year int, rows []Row, sourceURL, sha, verifiedOn string) ([]byte, error) {
	sort.Slice(rows, func(i, j int) bool { return rows[i].Municipality < rows[j].Municipality })
	lk := lookupOut{
		Unit:         "EUR/month by typology",
		ValidFrom:    fmt.Sprintf("%d-01-01", year),
		ValidTo:      fmt.Sprintf("%d-12-31", year),
		Source:       fmt.Sprintf("IHRU — Renda máxima admitida para o ano de %d (Porta 65 Jovem; DL 90-C/2022; Portaria 277-A/2010 art. 3.º)", year),
		SourceURL:    sourceURL,
		VerifiedOn:   verifiedOn,
		Verification: "official",
		SourceSHA256: sha,
		Columns:      []string{"T0", "T1", "T2", "T3", "T4", "T5"},
		Rows:         map[string]flowList{},
	}
	for _, r := range rows {
		vals := make([]string, typologies)
		for i, d := range r.Rents {
			vals[i] = d.String()
		}
		name := r.Municipality
		if full, ok := truncatedNames[name]; ok {
			name = full
		}
		if _, dup := lk.Rows[name]; dup {
			return nil, fmt.Errorf("duplicate municipality %q", name)
		}
		lk.Rows[name] = vals
	}
	var buf bytes.Buffer
	buf.WriteString("# GENERATED by cmd/import-rmr — do not edit by hand.\n")
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(fileOut{Year: year, Lookups: map[string]lookupOut{"porta65.rmr": lk}}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
