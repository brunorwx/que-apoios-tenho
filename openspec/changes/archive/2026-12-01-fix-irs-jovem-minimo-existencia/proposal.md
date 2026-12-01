# Proposal

## Why

The IRS Jovem estimate approximated the mínimo de existência with the pre-2024
"net income floor". That inflated savings at low incomes and made the saving
jump around 42–45 k€. The current art. 70.º (read on the AT code page) is an
abatement to taxable income with three bands.

## What Changes

- Model art. 70.º n.os 2–5 exactly:
  - VR, L, slopes 2,60 / 1,35 and the 2,2 × 14 × IAS exclusion;
  - gross income includes the exempt income.
- Net IRS subtracts the 250 € art. 78.º-B general-expenses deduction.
- The range is now point × (1 − margin) to point.
- A property test asserts the saving is monotonic in income.
- **BREAKING (estimates):** lower savings at low incomes. A 12 000 € first
  year now saves 0 € (it was "up to 905 €").

## Capabilities

### New Capabilities

### Modified Capabilities
- `benefit-irs-jovem`: the estimate uses the exact mínimo de existência abatement and the general-expenses deduction.

## Impact

`rules/benefits/irs_jovem.go`, 5 new official params, the IRS Jovem golden file (recomputed by hand).
