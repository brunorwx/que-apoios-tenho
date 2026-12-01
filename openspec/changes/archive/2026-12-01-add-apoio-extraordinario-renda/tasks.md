# Tasks

## 1. Rule

- [x] 1.1 Verify parameters on the IHRU guide and add them to 2026.yaml; verified by `go test ./rules/params`
- [x] 1.2 Implement `apoio_renda` with reasons and the automatic-payment guidance; verified by `go test ./rules -run TestGolden/apoio_renda`
- [x] 1.3 Add rent and prior-year income to the domain and API input; verified by `go test ./api`
- [x] 1.4 Document modelling choices in docs/modelling.md
