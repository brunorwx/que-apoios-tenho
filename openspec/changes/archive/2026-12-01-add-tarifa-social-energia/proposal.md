# Proposal

## Why

The tarifa social de energia is automatic, but people outside the DGEG
cross-check (or with power above 6,9 kVA) miss it. We help them check their
bill and claim it.

## What Changes

- New rule `tarifa_social_energia` (DGEG/ERSE, automatic). Parameters are
  verified against DGEG's conditions page and ERSE's Oct 2026 leaflet: the
  qualifying benefits, the 6 272,64 € income limit (+50 % per member without
  income, up to 10), 6,9 kVA, 500 m³, and average discounts of 33,8 % / 31,2 %.
- Household input gains energy data and the benefits already received.

## Capabilities

### New Capabilities
- `benefit-tarifa-social`: eligibility and estimate for the electricity and natural gas social tariff.

### Modified Capabilities

## Impact

`rules/benefits/tarifa_social.go`, params, `domain` (Energy, Benefit), `api` input, golden file with 11 cases.
