## Why

For category A, CIRS art. 25.º n.º 2 replaces the 8,54 × IAS deduction with the employee's mandatory contributions when those are higher. That happens above about 41 700 € of gross salary. The estimate ignored this, so it overstated the saving for higher earners.

## What Changes

- **New parameter** `irs.cat_a_social_security_rate` (11 %, Lei 110/2009 art. 53.º, consolidated DR text).
- **Category A deduction** = max(min(gross, 8,54 × IAS), 11 % × gross).
- **No category B change:** the simplified regime has no contributions deduction.

## Impact

`rules/benefits/irs_jovem.go`, parameters, 2 hand-computed golden cases.
