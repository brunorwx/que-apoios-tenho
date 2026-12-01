## Why

Buyers in the Azores and Madeira were estimated with the mainland IMT tables, but their escalões are 25 % higher (Lei n.º 21/90). Their saving was understated, and homes between 330 539 € and 413 174 € were shown as partial exemptions.

## What Changes

- **Regional tables:** `imt.hpp_ra` and `imt.hpp_young_ra`, from AT's Ofício-Circulado 40129/2026 (Tabelas IV and V).
- **Region from the municipality:** a new `regions.autonomous_municipalities` lookup (DGT CAOP).
- **Imposto do Selo:** no official source confirms the regional limit, so the IS deduction is a range between the mainland and regional limits, with a reason.

## Impact

`rules/benefits/imt_jovem.go`, its parameters, golden cases and property test, and the drift manifest.
