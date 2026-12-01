# Proposal

## Why

The abono de família is the most common family benefit, and its escalão logic
(reference income, prior-year IAS) is opaque. Resolves the brief's ⚠ item on
the income reference year.

## What Changes

- New rule `abono_familia` (SS, apply), covering abono de família and the
  Garantia para a Infância.
- 2026 amounts, escalão factors, sibling bonus, single-parent +50 % and the GI
  threshold are verified against the SS Guias Práticos. Reference year: new
  requests in 2026 use 2025 income with IAS 2025 (522,50 €).
- New params `lookups` section (keyed tables).

## Capabilities

### New Capabilities
- `benefit-abono-familia`: abono de família and Garantia para a Infância eligibility and estimate.

### Modified Capabilities

## Impact

`rules/benefits/abono.go`, params, golden file with 14 cases. Exposes the
escalão estimate to the tarifa social.
