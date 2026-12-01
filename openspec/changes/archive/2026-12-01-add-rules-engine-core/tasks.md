# Tasks

## 1. Engine core

- [x] 1.1 Domain types, money helpers and progressive tables; verified by `go test ./domain`
- [x] 1.2 Parameter loader with provenance validation and 2026.yaml; verified by `go test ./rules/params`
- [x] 1.3 No-magic-numbers lint over rules/benefits; verified by `go test ./internal/lint/...`

## 2. Benefits

- [x] 2.1 IRS Jovem rule + 12 golden cases; verified by `go test ./rules -run TestGolden/irs_jovem`
- [x] 2.2 IMT + IS jovem rule + 15 golden cases; verified by `go test ./rules -run TestGolden/imt_jovem`
- [x] 2.3 Property tests (ranges, bounds); verified by `go test -race ./rules`

## 3. Surfaces

- [x] 3.1 api package (validate, map, evaluate, totals); verified by `go test ./api`
- [x] 3.2 `apoios` CLI with eval/params; verified by `go test ./cmd/apoios`
- [x] 3.3 README, docs/modelling.md and CI workflow
