## Why

DL 308/2007 art. 13.º n.º 1 raises the Porta 65 Jovem support percentage by 20 % in historic areas, ARUs and critical recovery areas, and by 10 % in interior areas. The estimate left this out, which understated the support for many tenants in city centres.

## What Changes

- **New parameter** `porta65.location_majoracoes` (historic 20 %, interior 10 %), from the consolidated DL text.
- **New input** `housing.rent.area`: historic, interior, none or unknown. "unknown" ranges from no increase to the largest one.
- **Combining increases:** the location increase adds to the art. 13.º n.º 2 increase (one of each, n.º 3), applied the same × / + way.
- **Web:** an optional "Onde fica a casa?" question for tenants.

## Impact

`rules/benefits/porta65.go`, parameters, goldens (+5), domain/API inputs, questionnaire.
