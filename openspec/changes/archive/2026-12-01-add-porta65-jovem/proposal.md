# Proposal

## Why

Porta 65 Jovem is the main rent support for under-35s, but its limits depend
on a 308-municipality table that people rarely check.

## What Changes

- New rule `porta65_jovem` (IHRU, apply). Subsidy = rate × min(rent, RMR),
  with first-year rates of 30–50 % by points escalão (Portaria 277-A/2010
  art. 2.º and Quadro I). Limits: ≤ 4 × RMMG and ≤ 4 × RMR; rent ≤ 60 % of
  income.
- The official 2026 RMR table is imported (308 municipalities × T0–T5).
- Municipality lookup ignores case and accents.
- Out of scope: Porta 65+ (its formula is not yet verified), and the points
  score (Quadro V is only published as an image).

## Capabilities

### New Capabilities
- `benefit-porta65`: Porta 65 Jovem eligibility and first-year estimate.

### Modified Capabilities

## Impact

`rules/benefits/porta65.go`, `rules/params/2026.rmr.yaml` (generated), golden file with 14 cases.
