# Proposal

## Why

Official tables and guides change, often without notice. Parameters must not
silently go stale ("open rules", "verificado em").

## What Changes

- `rules/sources.yaml` lists the six official PDFs read during verification,
  with their sha256 and the parameters each one backs.
- `cmd/check-sources` re-downloads them and compares hashes. It can update the
  manifest and write a Markdown report.
- The monthly `rule-drift` GitHub Action opens a PR when anything changed and
  regenerates the RMR table. It uses only git and gh, no third-party actions.

## Capabilities

### New Capabilities

### Modified Capabilities
- `rules-engine`: sources are monitored for drift.

## Impact

New command and workflow; the manifest is checked against the params in tests.
