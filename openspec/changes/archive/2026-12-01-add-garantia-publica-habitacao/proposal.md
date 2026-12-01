# Proposal

## Why

The State guarantee lets under-35s borrow 100 % of a first home's price, but
it currently covers contracts only until 31/12/2026, weeks from now. The
deadline must be prominent.

## What Changes

- New rule `garantia_publica_habitacao` (banks, apply), verified against the
  DL 44/2024 text:
  - borrowers aged 18–35;
  - income ≤ 8.º IRS escalão;
  - not a homeowner;
  - price ≤ 450 000 €;
  - guarantee ≤ 15 %.
- Deadline 31/12/2026, from the Government explainer. The OE 2027 extension
  is not yet published.
- New params `dates` section.

## Capabilities

### New Capabilities
- `benefit-garantia-publica`: eligibility for the State guarantee on young people's home loans.

### Modified Capabilities

## Impact

`rules/benefits/garantia_publica.go`, params, golden file with 11 cases.
