# Proposal

## Why

The apoio extraordinário à renda is paid automatically, but many tenants don't
know they qualify or that they must validate their data by 31 March. It is the
clearest case for the "Já deve estar a receber" group.

## What Changes

- New rule `apoio_renda` (IHRU, automatic), with 2026 parameters verified
  against the IHRU guide (Dec 2025): contract cutoff, 6.º escalão limit for
  2024 income (39 791 €), the /14 monthly income, 35 % effort, 200 € cap and
  the end date (31/12/2028).
- Household input gains a rent (monthly, contract date, typology) and an
  optional prior-year income.

## Capabilities

### New Capabilities
- `benefit-apoio-renda`: eligibility and estimate for the apoio extraordinário à renda.

### Modified Capabilities

## Impact

`rules/benefits/apoio_renda.go`, `rules/params/2026.yaml`, `domain` (Rent,
PriorYearIncome), `api` input, golden file with 11 cases.
