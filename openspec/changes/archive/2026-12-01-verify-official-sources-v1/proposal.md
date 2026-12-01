# Proposal

## Why

The definition of done for v1 requires every ⚠ VERIFY item to be resolved
against official sources. Three items relied on secondary sources or derived
values.

## What Changes

- **Imposto do Selo, verba 1.1 (0,8 %):** read on the AT TGIS page.
- **CIS art. 7.º-A and the couple rule (CIMT art. 9.º n.º 4):** read in the
  DL 48-A/2024 text. The model was already right: rates follow the whole
  value and apply to each share, and the IS deduction is reduced in
  proportion.
- **Garantia para a Infância:** the Guia Prático confirms the 127,33 € total.
  The income limit is now 0,35 × the reference-year IAS × 14 (2 560,25 €), the
  same basis as the escalão. It was a 2024-based constant.
- A test now fails if any parameter is only secondary-sourced.
- The GI guide is added to the drift manifest.

## Capabilities

### New Capabilities

### Modified Capabilities
- `benefit-abono-familia`: the Garantia para a Infância limit uses the reference-year IAS.

## Impact

`rules/params/2026.yaml`, `rules/benefits/abono.go`, `rules/sources.yaml`, two new golden cases.
