# Proposal

## Why

Porta 65 Jovem showed only a 30–50 % range and treated income limits loosely.
Porta 65+, which is part of the MVP, was missing. Both are now fully readable
in Diário da República (Portaria 238/2024/1 Quadro V; DL 308/2007 art. 3.º,
5.º, 7.º, 13.º, 16.º-A to 16.º-E).

## What Changes

- **Porta 65 Jovem:**
  - scores Quadro V (A + B + C + D) to get the escalão;
  - applies the corrected-income test (art. 5.º n.º 3 equivalence scale) and
    the full Quadro III typology table (one more with a disability ≥ 60 %);
  - applies the art. 13.º majorações for dependents, disability and single
    parents, as a ×/+ range because the text is ambiguous.
- **Porta 65+ (new):**
  - eligible with an income drop above 20 % or as a single parent, at any age;
  - income ≤ 4 × RMR and ≤ the 6.º escalão;
  - support = rent − 35 % × income, clamped to 50–200 €/month.
- **Totals:** Porta 65 Jovem and Porta 65+ are not cumulative; the apoio à
  renda is reduced by whichever counts.
- **Inputs:** `disability_60` (adults, children) and `income_drop_20` in the
  API and the questionnaire.

## Capabilities

### New Capabilities
- `benefit-porta65-mais`: Porta 65+ eligibility and estimate.

### Modified Capabilities
- `benefit-porta65`: eligibility uses corrected income and Quadro III; the estimate uses Quadro V points and majorações.

## Impact

`rules/benefits/porta65.go`, `rules/benefits/porta65_mais.go`, params, `api`, web questionnaire, goldens (17 + 12), an e2e test.
