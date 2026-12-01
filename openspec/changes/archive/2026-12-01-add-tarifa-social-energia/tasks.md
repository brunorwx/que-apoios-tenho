# Tasks

## 1. Rule

- [x] 1.1 Verify DGEG conditions and ERSE Oct 2026 discounts; add params; verified by `go test ./rules/params`
- [x] 1.2 Implement `tarifa_social_energia` for electricity and gas; verified by `go test ./rules -run TestGolden/tarifa_social`
- [x] 1.3 Add energy data and current benefits to the domain and API input; verified by `go test ./api`
- [x] 1.4 Property test: estimate never rises with income; verified by `go test ./rules -run Monotonic`
