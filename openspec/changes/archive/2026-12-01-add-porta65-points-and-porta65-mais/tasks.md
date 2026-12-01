# Tasks

## 1. Porta 65 Jovem

- [x] 1.1 Read Portaria 238/2024/1 (Quadros I, III, V) and DL 308/2007 art. 3.º, 5.º, 7.º, 13.º; add params; verified by `go test ./rules/params`
- [x] 1.2 Implement points, escalão, corrected income, typology and majorações; verified by `go test ./rules -run TestGolden/porta65_jovem` (17 hand-computed cases)

## 2. Porta 65+

- [x] 2.1 Read DL 308/2007 art. 16.º-A to 16.º-E; add params; implement `porta65_mais`; verified by `go test ./rules -run TestGolden/porta65_mais` (12 cases)
- [x] 2.2 Totals: not cumulative with Porta 65 Jovem; verified by `go test ./api`

## 3. Inputs and UI

- [x] 3.1 Add `disability_60` and `income_drop_20` to domain and API; verified by `go test ./api`
- [x] 3.2 Add the questionnaire fields; verified by the e2e test "single parent sees Porta 65+"
- [x] 3.3 Update docs/modelling.md
