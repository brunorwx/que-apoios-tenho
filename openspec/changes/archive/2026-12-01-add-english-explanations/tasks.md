# Tasks

## 1. Engine

- [x] 1.1 Add `domain.Lang` and route rule strings through `tr`; verified by `go test ./rules` (goldens unchanged)
- [x] 1.2 Write the English catalog plus coverage and verb tests; verified by `go test ./rules/benefits`
- [x] 1.3 Add a no-Portuguese-in-English property test; verified by `go test ./rules`
- [x] 1.4 Add API `lang` and translated disclaimer and notes; verified by `go test ./api`

## 2. Web

- [x] 2.1 Send `lang`, re-evaluate on switch, remove the notice; verified by `tests/english.spec.ts`
