## Why

The abono de família is in the MVP, but two of its parts were missing.
- **Pre-natal abono:** paid during pregnancy.
- **Disability bonus (bonificação por deficiência):** paid for children with a disability who need support.

Families with a pregnancy or a child in therapy were shown less than they can get.

## What Changes

- **New rule `abono_prenatal`** (Guia Prático Abono de Família Pré-Natal, v4.46):
  - escalões 1–4, with the reference income dividing by children + babies + 1;
  - the amount per baby times the number of babies, +35 % when the pregnant woman lives alone;
  - paid for 6–7 months, counted in the one-off total (`period: pregnancy`).
- **New rule `bonificacao_deficiencia`** (Guia Prático Bonificação por Deficiência, v4.48):
  - not income-tested; new requests only up to age 10, with older children pointed to the PSI;
  - +50 % for single-parent households.
- **Inputs:** `expected_babies` on the household and `disability_support` on each child. The web questionnaire asks both in the household step.
- **Parameters:** new parameters with sources, and both guides added to the drift manifest.

## Impact

- New: `rules/benefits/abono_prenatal.go`, `rules/benefits/bonificacao_deficiencia.go` and their golden files (15 + 12 cases).
- Changed: `domain` (household and child fields, `PeriodPregnancy`), `api` (inputs, one-off total), and the web questionnaire, result card and copy.
