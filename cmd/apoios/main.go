// Command apoios evaluates a household file against the rules.
//
//	apoios eval household.yaml          # human-readable PT-PT summary
//	apoios eval -json household.yaml    # machine-readable JSON
//	apoios params [year]                # list parameters and their provenance
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/brunorwx/que-apoios-tenho/api"
	"github.com/brunorwx/que-apoios-tenho/domain"
	"github.com/brunorwx/que-apoios-tenho/rules/params"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "apoios:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: apoios eval [-json] [-year N] <household.yaml|json> | apoios params [year]")
	}
	set, err := params.Default()
	if err != nil {
		return err
	}
	switch args[0] {
	case "eval":
		return runEval(args[1:], set, out)
	case "params":
		return runParams(args[1:], set, out)
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runEval(args []string, set *params.Set, out io.Writer) error {
	fs := flag.NewFlagSet("eval", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print JSON")
	year := fs.Int("year", 0, "evaluation year (overrides the file)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("eval needs exactly one household file")
	}
	raw, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		return err
	}
	var in api.HouseholdInput
	dec := yaml.NewDecoder(bytes.NewReader(raw)) // YAML is a superset of JSON
	dec.KnownFields(true)
	if err := dec.Decode(&in); err != nil {
		return fmt.Errorf("%s: %w", fs.Arg(0), err)
	}
	if *year != 0 {
		in.Year = *year
	}
	resp, err := api.Evaluate(in, set)
	if err != nil {
		return err
	}
	if *asJSON {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(resp)
	}
	return printHuman(out, resp)
}

type group struct {
	title string
	match func(domain.Result) bool
}

var groups = []group{
	{"Já deve estar a receber (automático)", func(r domain.Result) bool {
		return r.Mode == domain.ModeAutomatic && (r.Status == domain.StatusEligible || r.Status == domain.StatusLikely)
	}},
	{"Pode pedir", func(r domain.Result) bool {
		return r.Mode != domain.ModeAutomatic && (r.Status == domain.StatusEligible || r.Status == domain.StatusLikely)
	}},
	{"Quase lá", func(r domain.Result) bool {
		return r.Status == domain.StatusNotEligible && r.NearMiss != nil
	}},
	{"Precisamos de mais informação", func(r domain.Result) bool { return r.Status == domain.StatusNeedMoreInfo }},
	{"Não se aplica", func(r domain.Result) bool {
		return r.Status == domain.StatusNotEligible && r.NearMiss == nil
	}},
}

func printHuman(out io.Writer, resp api.Response) error {
	w := &strings.Builder{} // writes to a Builder cannot fail
	fmt.Fprintf(w, "Que apoios tenho? — %d\n", resp.Year)
	fmt.Fprintf(w, "Total anual estimado: %s\n", formatRange(resp.TotalAnnual))
	if !resp.TotalOneOff.IsZero() {
		fmt.Fprintf(w, "Poupança única estimada: %s\n", formatRange(resp.TotalOneOff))
	}
	for _, g := range groups {
		var items []domain.Result
		for _, r := range resp.Results {
			if g.match(r) {
				items = append(items, r)
			}
		}
		if len(items) == 0 {
			continue
		}
		fmt.Fprintf(w, "\n== %s ==\n", g.title)
		for _, r := range items {
			period := "/ano"
			if r.Period == domain.PeriodOneOff {
				period = " (uma vez)"
			}
			fmt.Fprintf(w, "\n• %s [%s] — %s%s — %s\n", r.Name, r.Agency, formatRange(r.AnnualEUR), period, statusPT(r.Status))
			for _, reason := range r.Reasons {
				fmt.Fprintf(w, "    - %s\n", reason.Text)
			}
			if r.NearMiss != nil {
				fmt.Fprintf(w, "    ↳ Quase lá: %s\n", r.NearMiss.Text)
			}
			if r.Deadline != "" {
				fmt.Fprintf(w, "    Prazo: %s\n", r.Deadline)
			}
			fmt.Fprintf(w, "    Como pedir: %s — %s\n", r.HowToApply.Label, r.HowToApply.URL)
			for _, s := range r.SourceRefs {
				fmt.Fprintf(w, "    Fonte: %s (verificado em %s)\n", s.Label, s.VerifiedOn)
			}
		}
	}
	fmt.Fprintf(w, "\n%s\nÚltima verificação das regras: %s\n", resp.Disclaimer, resp.RulesLastVerified)
	_, err := io.WriteString(out, w.String())
	return err
}

func formatRange(r domain.Range) string {
	if r.Min.Equal(r.Max) {
		return domain.FormatEUR(r.Min)
	}
	return strings.TrimSuffix(domain.FormatEUR(r.Min), " €") + " a " + domain.FormatEUR(r.Max)
}

func statusPT(s domain.Status) string {
	switch s {
	case domain.StatusEligible:
		return "tem direito"
	case domain.StatusLikely:
		return "provavelmente tem direito"
	case domain.StatusNeedMoreInfo:
		return "faltam dados"
	default:
		return "não tem direito"
	}
}

func runParams(args []string, set *params.Set, out io.Writer) error {
	years := set.Years()
	year := years[len(years)-1]
	if len(args) > 0 {
		y, err := strconv.Atoi(args[0])
		if err != nil {
			return err
		}
		year = y
	}
	p, ok := set.ForYear(year)
	if !ok {
		return fmt.Errorf("no parameters for %d", year)
	}
	for _, k := range p.Keys() {
		m, _ := p.Meta(k)
		if _, err := fmt.Fprintf(out, "%-40s %-10s verified %s  %s\n", k, m.Verification, m.VerifiedOn, m.Source); err != nil {
			return err
		}
	}
	return nil
}
