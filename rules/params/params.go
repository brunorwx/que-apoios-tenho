// Package params loads the per-year parameter files (rules/params/<year>.yaml)
// and exposes them to formulas through domain.Params.
package params

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"gopkg.in/yaml.v3"

	"que-apoios-tenho/domain"
)

//go:embed *.yaml
var embedded embed.FS

// Verification levels for a parameter.
const (
	VerificationOfficial  = "official"
	VerificationSecondary = "secondary"
	VerificationModel     = "model"
)

// Meta is the provenance every parameter must carry.
type Meta struct {
	Unit         string `yaml:"unit"`
	ValidFrom    string `yaml:"valid_from"`
	ValidTo      string `yaml:"valid_to"`
	Source       string `yaml:"source"`
	SourceURL    string `yaml:"source_url"`
	VerifiedOn   string `yaml:"verified_on"`
	Verification string `yaml:"verification"`
}

type scalarFile struct {
	Meta  `yaml:",inline"`
	Value string `yaml:"value"`
}

type bracketRow struct {
	UpTo    string `yaml:"up_to"`
	Rate    string `yaml:"rate"`
	Average string `yaml:"average"`
	Flat    bool   `yaml:"flat"`
}

type bracketFile struct {
	Meta `yaml:",inline"`
	Rows []bracketRow `yaml:"rows"`
}

type stepRow struct {
	From  int    `yaml:"from"`
	To    int    `yaml:"to"`
	Value string `yaml:"value"`
}

type stepFile struct {
	Meta `yaml:",inline"`
	Rows []stepRow `yaml:"rows"`
}

type file struct {
	Year     int                    `yaml:"year"`
	Scalars  map[string]scalarFile  `yaml:"scalars"`
	Brackets map[string]bracketFile `yaml:"brackets"`
	Steps    map[string]stepFile    `yaml:"steps"`
}

// Year holds the parsed parameters of one year. It implements domain.Params.
type Year struct {
	year     int
	scalars  map[string]decimal.Decimal
	brackets map[string]domain.BracketTable
	steps    map[string]domain.StepTable
	meta     map[string]Meta
	set      *Set
}

var _ domain.Params = (*Year)(nil)

// Set is all loaded years.
type Set struct {
	years map[int]*Year
}

// Default loads the parameter files embedded in the binary.
func Default() (*Set, error) { return Load(embedded) }

// MustDefault is Default that panics; for CLIs, WASM init and tests.
func MustDefault() *Set {
	s, err := Default()
	if err != nil {
		panic(err)
	}
	return s
}

// Load parses every <year>.yaml at the root of fsys.
func Load(fsys fs.FS) (*Set, error) {
	names, err := fs.Glob(fsys, "*.yaml")
	if err != nil {
		return nil, err
	}
	s := &Set{years: map[int]*Year{}}
	for _, name := range names {
		raw, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		y, err := parse(raw)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if want := strings.TrimSuffix(path.Base(name), ".yaml"); want != strconv.Itoa(y.year) {
			return nil, fmt.Errorf("%s: declares year %d", name, y.year)
		}
		y.set = s
		s.years[y.year] = y
	}
	if len(s.years) == 0 {
		return nil, fmt.Errorf("no parameter files found")
	}
	return s, nil
}

// ForYear returns the parameters of a year.
func (s *Set) ForYear(year int) (*Year, bool) {
	y, ok := s.years[year]
	return y, ok
}

// Years lists the loaded years in ascending order.
func (s *Set) Years() []int {
	out := make([]int, 0, len(s.years))
	for y := range s.years {
		out = append(out, y)
	}
	sort.Ints(out)
	return out
}

func parse(raw []byte) (*Year, error) {
	var f file
	dec := yaml.NewDecoder(strings.NewReader(string(raw)))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil {
		return nil, err
	}
	y := &Year{
		year:     f.Year,
		scalars:  map[string]decimal.Decimal{},
		brackets: map[string]domain.BracketTable{},
		steps:    map[string]domain.StepTable{},
		meta:     map[string]Meta{},
	}
	for k, sc := range f.Scalars {
		if err := y.addMeta(k, sc.Meta); err != nil {
			return nil, err
		}
		v, err := decimal.NewFromString(sc.Value)
		if err != nil {
			return nil, fmt.Errorf("%s: value: %w", k, err)
		}
		y.scalars[k] = v
	}
	for k, bf := range f.Brackets {
		if err := y.addMeta(k, bf.Meta); err != nil {
			return nil, err
		}
		t, err := parseBrackets(bf.Rows)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", k, err)
		}
		y.brackets[k] = t
	}
	for k, sf := range f.Steps {
		if err := y.addMeta(k, sf.Meta); err != nil {
			return nil, err
		}
		t, err := parseSteps(sf.Rows)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", k, err)
		}
		y.steps[k] = t
	}
	return y, nil
}

func (y *Year) addMeta(key string, m Meta) error {
	if _, dup := y.meta[key]; dup {
		return fmt.Errorf("%s: duplicate key", key)
	}
	if err := m.validate(); err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	y.meta[key] = m
	return nil
}

func (m Meta) validate() error {
	if m.Unit == "" || m.Source == "" || m.SourceURL == "" {
		return fmt.Errorf("unit, source and source_url are required")
	}
	from, err := time.Parse(time.DateOnly, m.ValidFrom)
	if err != nil {
		return fmt.Errorf("valid_from: %w", err)
	}
	to, err := time.Parse(time.DateOnly, m.ValidTo)
	if err != nil {
		return fmt.Errorf("valid_to: %w", err)
	}
	if to.Before(from) {
		return fmt.Errorf("valid_to before valid_from")
	}
	if _, err := time.Parse(time.DateOnly, m.VerifiedOn); err != nil {
		return fmt.Errorf("verified_on: %w", err)
	}
	switch m.Verification {
	case VerificationOfficial, VerificationSecondary:
		if !strings.HasPrefix(m.SourceURL, "https://") {
			return fmt.Errorf("source_url must be https")
		}
	case VerificationModel:
	default:
		return fmt.Errorf("verification must be official, secondary or model")
	}
	return nil
}

func parseBrackets(rows []bracketRow) (domain.BracketTable, error) {
	var t domain.BracketTable
	var prev *decimal.Decimal
	for i, r := range rows {
		rate, err := decimal.NewFromString(r.Rate)
		if err != nil {
			return nil, fmt.Errorf("row %d rate: %w", i, err)
		}
		b := domain.Bracket{Rate: rate, Flat: r.Flat}
		if r.Average != "" {
			if b.Average, err = decimal.NewFromString(r.Average); err != nil {
				return nil, fmt.Errorf("row %d average: %w", i, err)
			}
		}
		if r.UpTo == "" {
			if i != len(rows)-1 {
				return nil, fmt.Errorf("row %d: only the last row may be unbounded", i)
			}
		} else {
			up, err := decimal.NewFromString(r.UpTo)
			if err != nil {
				return nil, fmt.Errorf("row %d up_to: %w", i, err)
			}
			if prev != nil && !up.GreaterThan(*prev) {
				return nil, fmt.Errorf("row %d: up_to must increase", i)
			}
			b.UpTo = &up
			prev = &up
		}
		// The next row uses this row's average for the split; require it
		// unless this row is flat or the last one.
		if !r.Flat && r.Average == "" && i+1 < len(rows) && !rows[i+1].Flat {
			return nil, fmt.Errorf("row %d: average required", i)
		}
		t = append(t, b)
	}
	if len(t) == 0 || t[len(t)-1].UpTo != nil {
		return nil, fmt.Errorf("last row must be unbounded")
	}
	return t, nil
}

func parseSteps(rows []stepRow) (domain.StepTable, error) {
	var t domain.StepTable
	for i, r := range rows {
		v, err := decimal.NewFromString(r.Value)
		if err != nil {
			return nil, fmt.Errorf("row %d value: %w", i, err)
		}
		if r.To < r.From || (i > 0 && r.From != rows[i-1].To+1) {
			return nil, fmt.Errorf("row %d: steps must be contiguous and ordered", i)
		}
		t = append(t, domain.Step{From: r.From, To: r.To, Value: v})
	}
	return t, nil
}

// Year implements domain.Params.
func (y *Year) Year() int { return y.year }

// Dec implements domain.Params.
func (y *Year) Dec(key string) decimal.Decimal {
	v, ok := y.scalars[key]
	if !ok {
		panic(fmt.Sprintf("params %d: missing scalar %q", y.year, key))
	}
	return v
}

// Int implements domain.Params.
func (y *Year) Int(key string) int {
	d := y.Dec(key)
	if !d.IsInteger() {
		panic(fmt.Sprintf("params %d: %q is not an integer", y.year, key))
	}
	return int(d.IntPart())
}

// Brackets implements domain.Params.
func (y *Year) Brackets(key string) domain.BracketTable {
	t, ok := y.brackets[key]
	if !ok {
		panic(fmt.Sprintf("params %d: missing bracket table %q", y.year, key))
	}
	return t
}

// Steps implements domain.Params.
func (y *Year) Steps(key string) domain.StepTable {
	t, ok := y.steps[key]
	if !ok {
		panic(fmt.Sprintf("params %d: missing step table %q", y.year, key))
	}
	return t
}

// Source implements domain.Params.
func (y *Year) Source(key string) domain.Source {
	m, ok := y.meta[key]
	if !ok {
		panic(fmt.Sprintf("params %d: missing key %q", y.year, key))
	}
	return domain.Source{Label: m.Source, URL: m.SourceURL, VerifiedOn: m.VerifiedOn}
}

// Meta returns the full provenance of a key.
func (y *Year) Meta(key string) (Meta, bool) {
	m, ok := y.meta[key]
	return m, ok
}

// Keys lists all parameter keys of the year, sorted.
func (y *Year) Keys() []string {
	out := make([]string, 0, len(y.meta))
	for k := range y.meta {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// LastVerified returns the most recent verified_on date of the year.
func (y *Year) LastVerified() string {
	last := ""
	for _, m := range y.meta {
		if m.VerifiedOn > last {
			last = m.VerifiedOn
		}
	}
	return last
}

// ForYear implements domain.Params.
func (y *Year) ForYear(year int) (domain.Params, bool) {
	if y.set == nil {
		return nil, false
	}
	o, ok := y.set.ForYear(year)
	if !ok {
		return nil, false
	}
	return o, true
}
