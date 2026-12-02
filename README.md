<div align="center">

# Que apoios tenho?

**Find out which Portuguese public supports you're entitled to, how much they're worth and how to get them. It takes about 3 minutes, and your data never leaves your device.**

[![CI](https://github.com/brunorwx/que-apoios-tenho/actions/workflows/ci.yml/badge.svg)](https://github.com/brunorwx/que-apoios-tenho/actions/workflows/ci.yml)
[![Deploy](https://github.com/brunorwx/que-apoios-tenho/actions/workflows/deploy-pages.yml/badge.svg)](https://github.com/brunorwx/que-apoios-tenho/actions/workflows/deploy-pages.yml)
[![Code: AGPL-3.0](https://img.shields.io/badge/code-AGPL--3.0-blue)](LICENSE)
[![Rules: CC BY 4.0](https://img.shields.io/badge/rules-CC%20BY%204.0-green)](LICENSE-DATA)
[![Lighthouse 100](https://img.shields.io/badge/Lighthouse-100-brightgreen)](scripts/lighthouse.sh)
[![WCAG 2.2 AA](https://img.shields.io/badge/axe-WCAG%202.2%20AA-purple)](web/tests)

### [→ Open the app](https://brunorwx.github.io/que-apoios-tenho/)

PT-PT · English

<img src="docs/assets/intro-desktop.png" alt="Home page: headline, a Começar button, an example result card and four feature cards" width="780" />

<img src="docs/assets/step-mobile.png" alt="A questionnaire step on a phone, with a segmented progress bar and large tap targets" width="230" />
&nbsp;
<img src="docs/assets/results-desktop.png" alt="Results page in light mode: estimated yearly total and explained result cards" width="270" />
&nbsp;
<img src="docs/assets/results-dark.png" alt="The same results page in dark mode" width="270" />

</div>

---

## Why

Portugal has dozens of public supports, and people miss money they're entitled to because:

- the rules are spread across **Finanças, Segurança Social, IHRU and DGEG/ERSE**;
- some supports are **paid automatically**, so nobody notices when the payment doesn't arrive;
- eligibility depends on details like **prior-year income, the IAS or the 6.º escalão do IRS**.

Official simulators each cover a single agency. **Que apoios tenho?** asks one short set of questions and checks all of these agencies.

## Highlights

| | |
|---|---|
| 🏛️ **Cross-agency** | Tax (AT), Social Security, housing (IHRU) and energy (DGEG/ERSE) in one questionnaire |
| 💶 **Money first** | € per year for each support, plus a total. Shown as an honest range, never false precision |
| 🔎 **Explainable** | Every result says *why*, cites the article of law, and shows when the rule was last checked |
| 🎯 **Near misses** | *"If the price were up to €330 539, you'd get the full exemption"* |
| ⚡ **Automatic vs. apply** | Lists the supports you should *already* be receiving, and where to check |
| 🔒 **Private by design** | The rules engine runs in your browser (WebAssembly). No server, no cookies, no analytics, no third-party requests |
| 📖 **Open rules** | Every number lives in a versioned parameter file next to its official source, and every formula has hand-computed tests |

## Supports covered (2026)

| Support | Agency | How you get it | Legal basis |
|---|---|---|---|
| IRS Jovem | AT | Tick it in the IRS return | CIRS art. 12.º-B |
| IMT + Imposto do Selo jovem | AT | Ask for it before signing the deed | CIMT art. 9.º; TGIS verba 1.1 |
| Garantia pública (100 % mortgage) | Banks | Ask your bank (contracts until 31/12/2026) | DL 44/2024 |
| Porta 65 Jovem | IHRU | Apply on Portal da Habitação | DL 308/2007; Portaria 277-A/2010 |
| Porta 65+ | IHRU | Apply on Portal da Habitação | DL 308/2007 art. 16.º-A–F |
| Apoio extraordinário à renda | IHRU / SS | **Automatic** | DL 20-B/2023 |
| Abono de família + Garantia para a Infância | SS | Apply on Segurança Social Direta | DL 176/2003 |
| Abono pré-natal | SS | Apply from week 13 (or accept the automatic proposal) | DL 176/2003 |
| Bonificação por deficiência | SS | Apply on Segurança Social Direta | DL 133-B/97 |
| Creche Feliz (free creche) | SS | Request a place on the Segurança Social portal | Lei 2/2022; Portaria 198/2022 |
| Tarifa social de energia | DGEG / ERSE | **Automatic** | DL 138-A/2010; DL 101/2011 |

When sources disagree, the order of trust is Diário da República, then the official guide, then anything else. All values are in [`rules/params/2026.yaml`](rules/params/2026.yaml), and modelling choices are in [`docs/modelling.md`](docs/modelling.md).

## How it works

```mermaid
flowchart LR
    Q["Questionnaire<br/>SvelteKit · PT-PT / EN"] -->|answers stay in memory| W["Rules engine<br/>Go → WebAssembly"]
    P[("rules/params/2026.yaml<br/>values + sources")] -->|embedded at build time| W
    W --> R["Results<br/>grouped · explained · cited"]
    I["cmd/import-rmr<br/>official PDFs"] --> P
    D["rule-drift workflow<br/>monthly hash check"] -.->|opens a PR| P
```

- **Rules as code.** Parameters (YAML) are kept apart from formulas (Go). There is one parameter file per year, and each value carries `source_url` and `verified_on`. A lint fails the build if a formula contains a number.
- **One code path.** The same Go code runs as WASM in the browser, as a [CLI](cmd/apoios) and as an optional [HTTP API](cmd/apoios-api).
- **Decimal money.** The engine uses `shopspring/decimal` and never floats.

## Quick start

Requires **Go 1.26+** and **Node 22+**.

```bash
go test -race ./...
go run ./cmd/apoios eval examples/family-renting-porto.yaml
go run ./cmd/apoios params 2026
```

```bash
./scripts/build-wasm.sh
cd web && npm ci && npm run dev
```

<details>
<summary><b>More commands</b></summary>

```bash
go run ./cmd/apoios eval -json examples/young-couple-buying.yaml   # wire JSON
go run ./cmd/apoios-api                                            # POST /v1/evaluate, GET /v1/meta
go run ./cmd/check-sources                                         # official documents unchanged?
go run ./cmd/import-rmr -year 2026 -url <IHRU RendasMaximas PDF>   # regenerate the RMR table
go run scripts/crosscheck-table.go                                 # values for the manual cross-check

npm --prefix web run build && npm --prefix web run test:e2e        # Playwright: flows, axe, privacy, EN, resume
./scripts/lighthouse.sh                                            # Lighthouse on the built site
npx openspec list --specs                                          # feature specs
```

</details>

## Project layout

```
domain/                 Household, Person, Rule, Result, money helpers — no framework types
rules/params/           <year>.yaml (+ generated fragments) and the validating loader
rules/benefits/         one formula per support · messages_en.go holds the English copy
rules/testdata/golden/  hand-computed expected results, per rule and year
api/                    DTOs + Evaluate: the single path for CLI, WASM and HTTP
cmd/                    apoios (CLI) · wasm · apoios-api · import-rmr · check-sources
internal/lint/nomagic/  fails the tests if a number appears in a formula
web/                    SvelteKit static site + Playwright tests
openspec/               specs (what the system must do) and archived changes
testdata/crosscheck/    kit for comparing against the official simulators
docs/                   brief, modelling notes, screenshots
```

## Quality bar

| Gate | What it checks |
|---|---|
| Golden tests | ≥ 10 hand-computed households per rule and year, at every threshold (±1 €, age 35 vs 36, …) |
| Property tests | means-tested supports never increase with income · min ≤ max · English output has no Portuguese |
| Coverage | ≥ 90 % on `rules/` (about 97 % today), `go test -race`, golangci-lint v2 |
| No magic numbers | AST lint over `rules/benefits` |
| Translations | AST test: every PT string has an English entry, with the same placeholders |
| Accessibility | axe at WCAG 2.2 AA on every page and step, mobile and desktop |
| Privacy | Playwright asserts that no request carries an answer and nothing is stored unless you opt in |
| Performance | WASM < 2 MB gzipped (≈ 1.45 MB) · Lighthouse mobile 100 / 100 / 100 / 100 |
| Rule drift | a monthly workflow hashes the official PDFs and opens a PR when one changes |

## Adding a benefit

1. **Read the official source first.** Add every number to `rules/params/<year>.yaml`:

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

2. **Write the formula** in `rules/benefits/my_benefit.go`.
   - Implement `ID`, `Agency`, `Mode` and `Evaluate`.
   - Read values through `p.Dec`, `p.Int`, `p.Brackets`, `p.Steps`, `p.Lookup` and `p.Date`.
   - Wrap user-facing text in `tr(h, "…")`.
3. **Register** it in `rules.All()` (`rules/engine.go`).
4. **Translate** the new strings in `rules/benefits/messages_en.go`. The test suite lists any that are missing.
5. **Add golden cases** in `rules/testdata/golden/my_benefit_<year>.yaml` (at least 10). Compute them by hand from the law, not by running the code.
6. **Track it in OpenSpec:** add a change under `openspec/changes/`, run `validate --strict`, then archive it.

Then run `go test ./...`.

## Deploy

The site is fully static. On every push to `main`, [`deploy-pages.yml`](.github/workflows/deploy-pages.yml):

1. runs the Go tests;
2. builds the WASM;
3. type-checks and runs the Playwright, axe and privacy tests;
4. publishes `web/build` to GitHub Pages.

To build locally under the same sub-path:

```bash
BASE_PATH=/que-apoios-tenho npm --prefix web run build
```

## Contributing

Issues and PRs are welcome, especially:

- **rule corrections that cite an official source**;
- **results from the manual simulator cross-check** ([`testdata/crosscheck/`](testdata/crosscheck/README.md));
- new supports. Please open an issue first.

The conventions in [AGENTS.md](AGENTS.md) apply to human contributors as well as AI agents.

## Privacy

Your answers stay in your browser's memory.

The optional *"continuar mais tarde"* feature saves a copy in this browser only. The copy is **AES-GCM-encrypted** with a key derived from your passphrase (PBKDF2, 310 000 iterations).

The project has no server, no database and no analytics. See the [privacy page](https://brunorwx.github.io/que-apoios-tenho/privacidade/).

## License

- **Code** (engine, CLI, API, WASM, web app) is licensed under [GNU AGPL-3.0-only](LICENSE). If you run a modified version as a network service, you must offer its source to its users.
- **Rules data** (`rules/params/`, `rules/sources.yaml`, `rules/testdata/`, `openspec/specs/`) is licensed under [CC BY 4.0](LICENSE-DATA). The legal values come from public official sources, cited per parameter.

> [!IMPORTANT]
> The results are guidance only and not binding. The official decision always belongs to the responsible agency. This is an independent project, not affiliated with or endorsed by the Portuguese government.
