# Que apoios tenho?

Find out which Portuguese public supports you are likely entitled to: how much
each is worth, whether it is automatic or must be requested, and how to apply.
It covers several agencies (AT, Segurança Social, IHRU, DGEG/ERSE), every
result is explained and cites its legal source, and nothing leaves your device.

> Status: all 7 MVP supports for 2026 run in the browser (WASM), with a PT-PT
> questionnaire and grouped results. Features are tracked in `openspec/specs/`.

## Quick start

```bash
go run ./cmd/apoios eval examples/young-couple-buying.yaml
go run ./cmd/apoios eval -json examples/young-couple-buying.yaml
go run ./cmd/apoios params 2026      # every parameter with source + verification date
go test -race ./...

# web app (static, engine runs client-side)
./scripts/build-wasm.sh          # engine.wasm (< 2 MB gz) + wasm_exec.js into web/static
cd web && npm ci && npm run build && npm run preview
npm run test:e2e                 # Playwright: flow, axe (WCAG 2.2 AA), no-data-leaves-the-device

# optional HTTP API for third parties
go run ./cmd/apoios-api          # POST /v1/evaluate, GET /v1/meta

# official tables
go run ./cmd/import-rmr -year 2026 -url <IHRU RendasMaximas PDF>
```

## Deploy (GitHub Pages)

The site is fully static. `.github/workflows/deploy-pages.yml` runs on every
push to `main`: Go tests, WASM build, type-check, and the Playwright e2e,
axe and privacy tests. It then publishes `web/build` to
<https://brunorwx.github.io/que-apoios-tenho/>.

One-time setup:

1. Create the public repo `brunorwx/que-apoios-tenho` and push `main`.
2. Under **Settings → Pages → Build and deployment → Source**, choose
   **GitHub Actions**.
3. Optional: create a `rule-drift` label for the monthly drift PRs.

To build locally under the same sub-path:
`BASE_PATH=/que-apoios-tenho npm --prefix web run build`.

## Feature tracking (OpenSpec)

Specs live in `openspec/specs/`; each feature is an archived change in
`openspec/changes/archive/`. Use the pinned CLI: `npx openspec list --specs`.

## Layout

```
domain/                 Household, Person, Rule, Result, BracketTable — no framework types
rules/params/2026.yaml  parameters (data only): value, unit, validity, source_url, verified_on
rules/params/           loader + validation (embedded in the binary; never fetched at runtime)
rules/benefits/         one formula per support; no numeric literals allowed
rules/testdata/golden/  input household -> expected result, per rule, per year (≥10 cases)
api/                    wire DTOs + Evaluate/EvaluateJSON: the single code path for CLI, WASM and HTTP
cmd/apoios/             CLI
cmd/wasm/               browser build (globalThis.queApoios)
cmd/apoios-api/         optional HTTP API
cmd/import-rmr/         IHRU RMR PDF -> rules/params/<year>.rmr.yaml (records sha256)
web/                    SvelteKit static site (PT-PT), Playwright + axe tests
internal/lint/nomagic/  fails the tests if a number appears in rules/benefits/*.go
docs/modelling.md       modelling assumptions and open ⚠ VERIFY items
```

## Adding a benefit

1. **Parameters**: add every number to `rules/params/<year>.yaml` with its
   provenance. Open the official source first; if sources conflict, prefer
   Diário da República > official guide > anything else.

   ```yaml
   scalars:
     my_benefit.max_age:
       value: "35"
       unit: years
       valid_from: 2026-01-01
       valid_to: 2026-12-31
       source: Lei n.º X/2026, art. Y.º
       source_url: https://diariodarepublica.pt/...
       verified_on: 2026-12-01
       verification: official
   ```

2. **Formula**: create `rules/benefits/my_benefit.go`.

   ```go
   type MyBenefit struct{}

   func (MyBenefit) ID() string            { return "my_benefit" }
   func (MyBenefit) Agency() domain.Agency { return domain.AgencySS }
   func (MyBenefit) Mode() domain.Mode     { return domain.ModeApply }

   func (r MyBenefit) Evaluate(h domain.Household, p domain.Params) domain.Result {
       res := domain.Result{RuleID: r.ID(), Name: "…", Agency: r.Agency(), Mode: r.Mode(),
           Status: domain.StatusNotEligible, Period: domain.PeriodAnnual, AnnualEUR: zeroRange(),
           SourceRefs: []domain.Source{p.Source("my_benefit.max_age")}}
       // read every number via p.Dec / p.Int / p.Brackets / p.Steps
       return res
   }
   ```

3. **Register** it in `rules.All()` (`rules/engine.go`).

4. **Golden tests**: add `rules/testdata/golden/my_benefit_2026.yaml` with at
   least 10 households. Cover every threshold at ±1 €, age boundaries, single
   parent, zero income, and income just above the cap. Compute the expected
   values by hand from the law, not by running the code.

`go test ./...` then checks the golden cases and the property tests, and runs
the no-magic-numbers lint.

## Principles

- Money uses `shopspring/decimal`, never floats.
- Estimates are ranges. A range is exact only when the computation is exact.
- Selecting the year selects the parameter file. A rule that uses prior-year
  income reaches it via `p.ForYear(year-1)`.
- User-facing text is PT-PT. Code, comments and docs are in English.

## Disclaimer

Guidance only. Estimates are not binding. The official decision always belongs
to the responsible agency. This project is not affiliated with or endorsed by
the Portuguese government.

## Licence

- **Code** (Go engine, CLI, API, WASM, web app): [GNU AGPL-3.0](LICENSE)
  (`AGPL-3.0-only`). If you run a modified version as a network service, you
  must offer its source to its users (§13). The site's footer links to the
  source through `SOURCE_URL` in `web/src/lib/site.ts`; set it before
  deploying.
- **Rules data** (`rules/params/*.yaml`, `rules/sources.yaml`,
  `rules/testdata/`, `openspec/specs/`): [CC BY 4.0](LICENSE-DATA). The
  underlying legal values come from public official sources, which are cited
  per parameter.
