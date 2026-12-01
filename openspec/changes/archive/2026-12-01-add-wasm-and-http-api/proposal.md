# Proposal

## Why

Privacy by design: the questionnaire must evaluate rules in the browser, so no
answer leaves the device. Third parties should be able to reuse the same
engine over HTTP.

## What Changes

- `cmd/wasm` exposes `queApoios.evaluate(json)` and `queApoios.meta()` to the
  browser.
- `api.EvaluateJSON` / `api.Meta` give one transport-neutral code path for
  CLI, WASM and HTTP.
- `cmd/apoios-api` (optional) serves `POST /v1/evaluate` and `GET /v1/meta`.
  It is stateless, never logs bodies, and caps bodies at 64 KiB.
- `scripts/build-wasm.sh` enforces the < 2 MB gzip budget (currently about
  1,44 MB); `scripts/wasm-smoke.mjs` runs the engine in Node. CI runs both.

## Capabilities

### New Capabilities
- `engine-distribution`: how the engine is shipped to browsers and HTTP clients.

### Modified Capabilities

## Impact

New commands `cmd/wasm` and `cmd/apoios-api`; `api/json.go`; a CI job; generated files in web/static (gitignored).
