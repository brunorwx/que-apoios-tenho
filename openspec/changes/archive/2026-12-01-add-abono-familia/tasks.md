# Tasks

## 1. Rule

- [x] 1.1 Extract the SS guides (abono, majorações); add amounts, factors and the GI params; verified by `go test ./rules/params`
- [x] 1.2 Add `lookups` (keyed tables) to the params loader; verified by `go test ./rules/params`
- [x] 1.3 Implement `abono_familia` with GI, the sibling bonus, single-parent increase and September double; verified by `go test ./rules -run TestGolden/abono`
- [x] 1.4 Property test: estimate never rises with income; verified by `go test ./rules -run Monotonic`
