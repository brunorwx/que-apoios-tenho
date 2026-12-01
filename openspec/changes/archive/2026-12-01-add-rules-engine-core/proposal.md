# Proposal

## Why

The product needs one explainable, testable rules engine that every surface
(CLI, WASM in the browser, optional HTTP API) can share. Milestone 1 proves the
engine design on two AT tax supports with hand-computed golden tests. (Recorded
retroactively: implemented in commit 191f32f.)

## What Changes

- Domain model: household, person, rule, result. Results carry a status, a
  € range, a period, reasons, a near miss, how to apply and dated sources.
- Per-year parameter files with mandatory provenance, validated at load time.
- IRS Jovem (CIRS art. 12.º-B) and IMT + Imposto do Selo jovem (CIMT art. 9.º/17.º).
- Golden tests, property tests, and a lint that rejects numeric literals in formulas.
- `apoios` CLI (`eval`, `params`) and a shared `api` entry point.

## Capabilities

### New Capabilities
- `rules-engine`: parameters, evaluation contract, result shape, explainability and the quality gates every rule must pass.
- `benefit-irs-jovem`: eligibility and estimate for IRS Jovem.
- `benefit-imt-jovem`: eligibility and estimate for the IMT and IS exemption for young home buyers.
- `cli`: command-line evaluation of a household file.

### Modified Capabilities

## Impact

New Go module (`domain/`, `rules/`, `api/`, `cmd/apoios/`, `internal/lint/`).
Dependencies: shopspring/decimal, gopkg.in/yaml.v3.
