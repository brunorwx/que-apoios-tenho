# Tasks

## 1. Engine distribution

- [x] 1.1 Add `api.EvaluateJSON` and `api.Meta`; verified by `go test ./api`
- [x] 1.2 Add `cmd/wasm` and the build script with the size budget; verified by `./scripts/build-wasm.sh` (1,44 MB gz)
- [x] 1.3 Add the Node smoke test; verified by `node scripts/wasm-smoke.mjs`
- [x] 1.4 Add `cmd/apoios-api`; verified by `go test ./cmd/apoios-api`
- [x] 1.5 Add a CI job building and smoke-testing the WASM
