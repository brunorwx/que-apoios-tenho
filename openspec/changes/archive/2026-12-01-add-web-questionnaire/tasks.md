# Tasks

## 1. App

- [x] 1.1 Scaffold SvelteKit 3 static with a strict CSP and #lib subpath imports; verified by `npm run check` (0 errors)
- [x] 1.2 Engine loader (WASM, same origin) and in-memory answers store with reset; verified by e2e "delete everything"
- [x] 1.3 Questionnaire (≤ 9 progressive screens, validation, glossary); verified by e2e flow and validation tests
- [x] 1.4 Results (groups, cards, totals with notes, print CSS); verified by the e2e flow test
- [x] 1.5 Privacy and methodology pages; verified by axe tests

## 2. Quality

- [x] 2.1 Playwright privacy test (no answers in any request, nothing persisted); verified by `npm run test:e2e`
- [x] 2.2 axe WCAG 2.2 AA on all pages and states (mobile and desktop); verified by `npm run test:e2e`
- [x] 2.3 CI job (WASM build, check, e2e)
