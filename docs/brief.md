# Product brief — "Que apoios tenho?"

The maintainer's original build brief, kept as the reference for every change.
⚠ marks items that must be checked against official sources before they are
relied on. For their current status, see `rules/params/<year>.yaml` and
`docs/modelling.md`.

## Goal

An open-source web app that tells people living in Portugal which public
supports they are likely entitled to, roughly how much each is worth per year,
whether it is **automatic or must be requested**, and how and where to apply.
About 10 questions, under 3 minutes, no login, and no personal data leaves the
device.

**Non-goals:** submitting applications, legal or tax advice, storing personal
data, scraping authenticated government portals.

## Differentiation (vs. the Segurança Social *Simulador de Prestações Sociais*)

1. **Cross-agency:** Segurança Social + Finanças (AT) + IHRU/Habitação + DGEG/ERSE.
2. **Money first:** an estimated €/year per support, and a total.
3. **Explainable:** why yes or why no, the rule that decided it, and a link to the law.
4. **Near misses:** "you'd qualify if your income were €X lower".
5. **Automatic vs. apply:** flag supports paid automatically, so people can check they receive them.
6. **Privacy by design:** the rules engine runs in the browser (WASM).
7. **Open rules:** versioned per year, legal source cited, golden tests, reusable library/API.

## Architecture

- Go rules engine: WASM in the browser, plus a Go library and an optional HTTP API (`/v1/evaluate`). One code path for all three.
- Frontend: TypeScript + SvelteKit, static build, PT-PT first and EN second, mobile-first, WCAG 2.2 AA.
- Static hosting with no database.
- Clean Architecture: the domain is `Household`, `Person`, `Rule`, `Result`.
- Rules as code: parameters (YAML, one file per year, each with a source) are kept separate from formulas (Go, no numeric literals).
- Rules model the income reference year explicitly (e.g. abono uses prior-year income with prior-year IAS).
- Money uses decimal, never float.

## Questionnaire (≤ 10 screens, progressive)

1. District / municipality (INE code)
2. Household: adults, children with ages, single parent, disability ≥ 60 %
3. Each adult: age on 31 Dec, and whether they are an IRS dependent of their parents
4. Annual gross income (bands are fine) and its type (A, B, pensions, none). Optional: last year's income, and whether income dropped more than 20 %
5. Years of income already declared (IRS Jovem)
6. Housing: renting / buying / owner / other. Renting: rent, contract date (before or after 15 Mar 2023), typology T0–T5. Buying: price, first home?
7. Energy: contracted power (kVA), natural gas
8. Benefits already received (abono, RSI, CSI, PSI, unemployment, pensão social…)
9. Childcare: children in creche
10. Review

Answers are kept in memory only (an optional encrypted "resume later"). A "delete everything" button is always visible.

## MVP benefits (v1) — 2026

IAS 2026 = €537,13; RMMG 2026 = €920.

1. **IRS Jovem** (AT, apply): CIRS art. 12.º-B.
2. **Porta 65 Jovem / Porta 65+** (IHRU, apply in application windows):
   - Jovem: ages 18–35; income ≤ 4 × RMMG and ≤ 4 × RMR.
   - 65+: an income drop of more than 20 %, or a single-parent family; effort rate 35 / 40 / 45 %.
   - ⚠ escalões and *rendimento mensal corrigido* (Portaria 238/2024/1, DL 42/2024).
3. **Apoio extraordinário à renda** (automatic):
   - Contract signed before 15 Mar 2023.
   - Effort rate ≥ 35 %.
   - Income ≤ the 6th IRS bracket limit.
   - Amount = rent − 35 % × income, up to €200/month. ⚠ the 4,94 % reinforcement.
   - Valid until 31 Dec 2028.
4. **Abono de família + Garantia para a Infância** (SS, apply):
   - Reference income = household income ÷ (children + 1).
   - Escalões: × IAS × 14 at 0,5 / 1 / 1,7 / 2,5.
   - ⚠ reference year.
   - Single parent: +50 %.
   - Garantia para a Infância: 1.º escalão and income < 0,35 × IAS × 14.
5. **Tarifa social de energia** (automatic):
   - Qualifying benefits, or an income limit that rises 50 % per extra member without income.
   - ≤ 6,9 kVA.
   - Discounts of 33,8 % (electricity) and 31,2 % (gas). ⚠
6. **IMT + IS jovem** (AT, apply at purchase): limits €330.539 / €660.982.
7. **Garantia pública — crédito habitação jovem** (banks): buyer ≤ 35, first home, the State guarantees up to 15 %. ⚠ contracts only until 31 Dec 2026.

**v2 candidates:** Creche Feliz, CSI, PSI, RSI, abono pré-natal, bolsas DGES, transport passes, municipal supports, forgotten IRS deductions. These need the maintainer's approval.

## Results UX

- Results are grouped as: "Já deve estar a receber", "Pode pedir", "Quase lá", "Não se aplica".
- Each card shows: the amount range, status, reasons, deadline, "Como pedir", the legal source and "verificado em".
- At the top: a total, with "estimativa, não vinculativa".
- Print / PDF export is generated client-side.
- Every result carries a disclaimer.
- Plain PT-PT, with tooltips for terms such as IAS.

## Data sources

| What | Where |
|---|---|
| Laws (primary) | diariodarepublica.pt |
| Guides | gov.pt, seg-social.pt |
| SS simulator | seg-social.pt — cross-check by hand only, never scrape |
| Tax | info.portaldasfinancas.gov.pt |
| Housing | portaldahabitacao.pt |
| Energy | erse.pt |
| Municipality codes | INE |
| Cross-validation | OECD TaxBEN, EUROMOD |

Importers (`cmd/import-*`) turn official tables into YAML and record `source_url` and `sha256`. A monthly GitHub Action opens a PR when a source hash changes.

## Quality bar

- Golden tests: ≥ 10 cases per benefit and year.
- Cross-check ≥ 20 households by hand against the official simulators (`testdata/crosscheck/`).
- Property tests.
- `go test -race`.
- ≥ 90 % coverage on `rules/`.
- Playwright and axe.
- WASM < 2 MB gzipped.
- A Playwright test proves that no request carries user answers.
- Lighthouse ≥ 95.
- The README explains how to add a benefit in < 30 lines.

## Privacy, legal and trust

- No analytics on personal data.
- A privacy page.
- "Última verificação das regras" in the footer.
- Licence to decide: AGPL-3.0 or MIT for code; CC-BY-4.0 for rules.
- No official logos, and no implied government endorsement.
