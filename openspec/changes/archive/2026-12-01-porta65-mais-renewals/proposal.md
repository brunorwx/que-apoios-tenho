## Why

Porta 65+ lasts up to 60 months, but the support falls after the first year: the effort rate rises to 40 % and then 45 % (DL 308/2007 art. 16.º-E n.º 3). Only the first year was shown, so people couldn't see how the support changes.

## What Changes

- **New parameters** `porta65_mais.effort_rate_months_13_36` (40 %) and `porta65_mais.effort_rate_months_37_60` (45 %), from the consolidated DR text.
- **New "renewal" reason** with the monthly support in months 13–36 and 37–60, assuming the same income and rent, using the same 50–200 € clamp.
- **Unchanged:** the estimate and the totals remain the first year.

## Impact

`rules/benefits/porta65_mais.go`, parameters, English strings, a focused test of the renewal amounts.
