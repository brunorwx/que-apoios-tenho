## 1. Sources and parameters

- [x] 1.1 Read both official guides (2026 versions) and record each value with its source
- [x] 1.2 Add both PDFs to `rules/sources.yaml` with their sha256

## 2. Engine

- [x] 2.1 `abono_prenatal` rule, with near miss above the 4.º escalão
- [x] 2.2 `bonificacao_deficiencia` rule
- [x] 2.3 Domain/API inputs; pregnancy amounts counted in the one-off total
- [x] 2.4 English strings
- [x] 2.5 Hand-computed golden cases; property tests cover pregnancies and support needs; API test for totals

## 3. Web

- [x] 3.1 Pregnancy question and support checkbox per child; review line
- [x] 3.2 "por gravidez" card label; one-off total label
- [x] 3.3 e2e flow for twins and a child in therapy
