# AGENTS.md

These are instructions for AI coding agents (and humans) working on **Que apoios tenho?**. Read this file before changing anything. For product context, see [`docs/brief.md`](docs/brief.md). For modelling decisions, see [`docs/modelling.md`](docs/modelling.md).

## What this is

This is an open-source finder for Portuguese public supports.

- **Engine:** a Go rules engine, compiled to WebAssembly so it runs in the browser. The same engine is also available as a Go library, a CLI and an optional HTTP API.
- **Web app:** a static SvelteKit site, published on GitHub Pages.
- **Privacy:** the user's answers never leave their device.

## Commands

| Task | Command |
|---|---|
| All Go tests (goldens, properties, lint, i18n) | `go test -race ./...` |
| Coverage of the rules | `go test -cover ./rules/...` (must stay ≥ 90 %) |
| Linter (same as CI) | `go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run ./...` |
| Evaluate a household | `go run ./cmd/apoios eval examples/family-renting-porto.yaml` |
| Dump parameters with sources | `go run ./cmd/apoios params 2026` |
| Build the WASM engine into `web/static` | `./scripts/build-wasm.sh` |
| Web: type-check | `npm --prefix web run check` |
| Web: build + e2e (Playwright + axe) | `npm --prefix web run build && npm --prefix web run test:e2e` |
| Lighthouse | `./scripts/lighthouse.sh` |
| Official sources unchanged? | `go run ./cmd/check-sources` |
| OpenSpec | `npx openspec list --specs` · `npx openspec validate <change> --strict` · `npx openspec archive <change> --yes` |

Before you say a change is done, run `go test -race ./...`. If you touched `web/` or anything the WASM build includes, also run the web build and the e2e tests.

## Hard rules

These come from the project brief. Do not relax them without the maintainer's explicit approval.

1. **Verify before you code a rule.**
   - Open the official source and confirm every parameter, then set `verified_on`.
   - If sources conflict, the order of trust is **Diário da República > official guide (SS, IHRU, AT, ERSE) > anything else**. Leave a `// SOURCE:` comment that explains the choice.
   - Never commit a parameter with `verification: secondary`; a test fails if you do.
   - Mark modelling assumptions with `verification: model` and document them in `docs/modelling.md`.
2. **No numbers in formulas.**
   - `rules/benefits/*.go` may only contain the literals `0` and `1`. Every other value comes from `rules/params/<year>.yaml` through `p.Dec`, `p.Int`, `p.Brackets`, `p.Steps`, `p.Lookup`, `p.LookupAll` or `p.Date`.
   - Don't work around the lint with tricks like `1+1`, `len([]int{…})` or hard-coded strings to parse. Use `iota` constants for indices, or add a parameter.
3. **Money is `decimal.Decimal`.** Never use `float64` for euros. Show estimates as a `Range`, which is exact only when the computation is exact.
4. **Golden tests are computed by hand.**
   - Each rule needs at least 10 cases per year in `rules/testdata/golden/<id>_<year>.yaml`, covering every threshold at ±1 € and every age boundary.
   - Derive the expected values from the law, never by running the code.
   - If the code and a golden disagree, recompute by hand to find out which one is wrong. Don't just update the expectation.
5. **Language.**
   - User-facing copy is **PT-PT**, never Brazilian Portuguese (*candidatar-se*, *agregado*, *renda*, *concelho*). English is the second locale.
   - Code, comments, commit messages and docs are in **English**.
   - Rule text goes through `tr(h, "<PT format>", args...)`. Add the English entry in `rules/benefits/messages_en.go` with the same verbs (`%s`, `%d`, `%q`). An AST test fails on missing or unused entries.
   - Web copy lives in `web/src/lib/i18n.svelte.ts`, with PT and EN dictionaries that have the same keys.
6. **Privacy is a feature, not a setting.**
   - No request may carry answers.
   - Add no analytics, no cookies and no third-party requests (fonts, CDNs, embeds).
   - The CSP is strict and same-origin, so keep it that way.
   - The only thing persisted is the opt-in, passphrase-encrypted resume blob.
7. **Accessibility.**
   - Every page and step must pass axe at WCAG 2.2 AA on mobile and desktop.
   - Labels must match visible text (WCAG 2.5.3); for extra hints, use `title`, not a conflicting `aria-label`.
8. **Performance.**
   - WASM must stay under 2 MB gzipped.
   - Lighthouse must score ≥ 95 on every category; it is currently 100. Don't load the engine before the user starts the questionnaire.

## Ask the maintainer first

Ask before you do any of the following:

- add a support that isn't in the brief's MVP list (§5);
- add any backend storage or server-side component;
- add any third-party service, dependency that phones home, font or CDN;
- **push** to `main`, because it redeploys the live site; or open, close or merge PRs;
- change the licences (code AGPL-3.0-only, data CC BY 4.0).

## Non-goals

Never do any of these:

- submit applications on the user's behalf;
- give legal or tax advice (results are estimates with a disclaimer);
- store personal data;
- scrape authenticated government portals.

The official simulators (Segurança Social, Portal das Finanças) are for **manual cross-checking only, never scraping or automation**. Use the kit in `testdata/crosscheck/`.

## Workflow

1. **Track each feature in OpenSpec.**
   - Create `openspec/changes/<kebab-name>/` with `proposal.md`, `tasks.md` and delta specs under `specs/<capability>/spec.md` (`## ADDED` / `## MODIFIED Requirements`).
   - Every requirement needs at least one `#### Scenario:`.
   - A MODIFIED block must restate the whole requirement, including all of its existing scenarios.
   - Run `validate --strict`, implement, tick the tasks, then `archive --yes`.
2. **Keep commits small:** one rule per commit or PR, with its tests. Write imperative, English commit subjects.
3. **When a law changes**, edit only the parameters (and the goldens) if possible. A new year means a new `rules/params/<year>.yaml`, and rules reach the prior year via `p.ForYear(year-1)`.
4. **Generated files** (for example `rules/params/2026.rmr.yaml`) come from `cmd/import-rmr`. Regenerate them; don't edit them by hand.

## Code map

```
domain/            Household (+ IsCouple, DisabledCount), Result, Reason, Range, Params interface
rules/params/      YAML loader + validation; BracketTable.Tax (CIRS art. 68.º n.º 2 split)
rules/benefits/    one file per support; common.go helpers; i18n.go (tr); messages_en.go
rules/engine.go    All(): the registered rules, in display order
api/               HouseholdInput → domain; Evaluate; contributions() avoids double counting
                   (Porta 65 Jovem vs 65+ are not cumulative; apoio à renda is reduced by IHRU support)
cmd/wasm           exposes globalThis.queApoios to the web app
web/src/lib/       engine.ts (WASM loader), answers.svelte.ts, i18n.svelte.ts, resume.ts, components/
web/tests/         flow, a11y, privacy, english, resume
```

## Gotchas

- **SvelteKit 3:**
  - Config lives in `vite.config.ts` (`sveltekit({...})`); there is no `svelte.config.js`.
  - Import `$lib` as `#lib/…` with explicit `.ts` / `.svelte` extensions.
  - `asset()` paths take no leading slash.
  - Svelte 5 runes only.
- **GitHub Pages:** the base path comes from `BASE_PATH` (`/que-apoios-tenho`). Always build links with `resolve()` / `asset()` from `$app/paths`.
- **The tax brackets** apply CIRS art. 68.º n.º 2: the income up to the bracket's lower limit is taxed at the previous bracket's average rate. `BracketTable.Tax` already does this, so don't reimplement it.
- **Decimal division:** compute ratios with a single division. Chained divisions can produce 49.999 instead of 50 points.
- **`tr` with no args** returns the format unchanged, so a literal `%` is safe there.
- **golangci-lint** is built from source with the module's Go version; the prebuilt binaries don't match Go 1.26.
