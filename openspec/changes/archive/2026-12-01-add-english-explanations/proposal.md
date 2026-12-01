# Proposal

## Why

In English mode the result cards still showed the engine's Portuguese
explanations, deadlines and how-to-apply labels. That was the main gap left in
the English version.

## What Changes

- Every user-facing rule string goes through `tr(h, format, args…)`. The PT-PT
  format is the key, and `rules/benefits/messages_en.go` holds about 130
  English formats.
- A test parses the rule sources and fails on any `tr` key without an English
  entry, any unused entry, or a mismatched number of verbs.
- A property test fails if English output contains Portuguese words. Rule
  names keep the official Portuguese programme name in brackets.
- The API takes `lang` ("pt" default, "en"); the disclaimer and totals notes
  are translated.
- The web app sends the current language and re-evaluates when it changes on
  the results page. The "explanations are in Portuguese" notice is removed.

## Capabilities

### New Capabilities

### Modified Capabilities
- `rules-engine`: explanations are available in PT-PT and English.
- `web-app`: the English interface also shows English explanations.

## Impact

`rules/benefits/*` (strings only, no logic change; goldens unchanged), `domain.Household.Lang`, `api`, web page and test.
