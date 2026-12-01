# Tasks

## 1. Data

- [x] 1.1 Import the IHRU 2026 RMR PDF into `2026.rmr.yaml` (308 rows, sha256 recorded); verified by `go test ./rules/params -run RMR`

## 2. Rule

- [x] 2.1 Verify the FAQ and Portaria 277-A/2010 (consolidated); add params; verified by `go test ./rules/params`
- [x] 2.2 Implement `porta65_jovem`; verified by `go test ./rules -run TestGolden/porta65`
- [x] 2.3 Document the points-score and corrected-income limitations in docs/modelling.md
