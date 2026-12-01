# engine-distribution Specification

## Purpose
Ships one rules engine to every surface — browser (WASM), HTTP and CLI — with identical results and no data leaving the user's device in the browser.

## Requirements

### Requirement: Browser engine
The browser build SHALL expose `evaluate(householdJSON)`, which returns the same JSON response as the HTTP API, or `{"error": …}`.

It SHALL also expose `meta()`, which returns the years, municipalities, accepted benefits and the last verification date.

It SHALL make no network requests.

#### Scenario: Smoke test
- **WHEN** the WASM engine evaluates a 25-year-old buying a 300 000 € first home
- **THEN** the IMT jovem result's maximum is 12941.96

### Requirement: Size budget
The gzipped WASM file SHALL be smaller than 2 MB, and the build SHALL fail otherwise.

#### Scenario: Budget exceeded
- **WHEN** the gzipped engine is 2 MB or more
- **THEN** `scripts/build-wasm.sh` exits non-zero

### Requirement: HTTP API
`POST /v1/evaluate` SHALL return 200 with the response, or 400 with `{"error"}` for invalid input.

Bodies over 64 KiB SHALL be rejected with 413.

The server SHALL NOT log or store request bodies.

#### Scenario: Invalid household
- **WHEN** the body has no adults
- **THEN** the API answers 400 with an error message
