# Proposal

## Why

The brief says "PT-PT first, EN second". Many people living in Portugal who
are entitled to these supports read English more easily than Portuguese.

## What Changes

- A header switch toggles PT-PT ↔ EN, in memory only. PT-PT stays the default
  and the prerendered language, and `<html lang>` follows the choice.
- The whole UI is translated:
  - the questionnaire, results layout, status and group labels;
  - the glossary and the resume panels;
  - the privacy and methodology pages.
- Rule explanations (reasons, deadlines, how-to-apply labels) come from the
  engine in PT-PT. In EN mode a notice says so.
- A WCAG 2.5.3 fix: the language button's accessible name is its visible text.
- Out of scope, offered as a follow-up: an engine message catalog to translate
  the ~150 reason sentences.

## Capabilities

### New Capabilities

### Modified Capabilities
- `web-app`: the site can be used in English.

## Impact

`web/src/lib/i18n.svelte.ts`, all components and pages, an EN e2e + axe test.
