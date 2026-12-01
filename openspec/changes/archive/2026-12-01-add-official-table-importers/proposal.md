# Proposal

## Why

Some parameters are large official tables (RMR by municipality). Typing them
by hand is error-prone, and changes at the source must be detectable.

## What Changes

- Params support dated values (`dates`) and keyed tables (`lookups`) with
  case- and accent-insensitive row lookup.
- Year fragments (`<year>.<name>.yaml`) are merged into the year.
- `cmd/import-rmr` converts the IHRU PDF to YAML and records the source sha256.

## Capabilities

### New Capabilities

### Modified Capabilities
- `rules-engine`: parameters gain dates, keyed tables, fragments and source hashes.

## Impact

`rules/params/params.go`, `cmd/import-rmr`, dependency `github.com/ledongthuc/pdf`.
