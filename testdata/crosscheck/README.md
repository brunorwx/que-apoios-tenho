# Cross-check against the official simulators

The brief asks for 20 or more households checked by hand against the
official simulators. This directory is the kit for that:

- `households.yaml` lists 20 households: 10 for the Segurança Social
  simulator, 5 for the AT IRS simulator and 5 for AT IMT.
- `table.md` holds our engine's result for each one. Regenerate it after any
  rule or parameter change:

  ```bash
  go run scripts/crosscheck-table.go > testdata/crosscheck/table.md
  ```

## How to run a check

1. Open the simulator:
   - **SS:** <https://www.seg-social.pt/ptss/sps/simulador/inicio>, then
     choose "Simular sem pré-preenchimento". No login is needed.
   - **AT (IRS / IMT):** the simulators in the Portal das Finanças. Some of
     them need you to sign in.
2. Enter the household exactly as listed. For SS, use the household income
   given (`prior_year_income`) as the annual gross income, and set every
   other answer to "no" or "not applicable".
3. Copy the official amount into the **official** column of `table.md`.
   Mark **match** as ✅ (same amount or inside our range) or ❌.
4. For every ❌, open an issue. Include the household, both amounts and the
   simulator's breakdown.

Do not automate or scrape the simulators. They are checked by a person, on
purpose.

## Status

**Not yet run.** On 2026-12-01 an attempt to drive the SS simulator from a
browser failed: its numeric inputs ignored automated typing. That confirms
this is a manual task. The AT simulators need taxpayer login.
