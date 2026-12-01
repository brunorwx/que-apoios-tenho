# Tasks

## 1. Rule

- [x] 1.1 Read CIRS art. 70.º and art. 78.º-B on the AT code pages; add 5 params; verified by `go test ./rules/params`
- [x] 1.2 Implement `minimoAbatement` and `netIRS`; verified by `go test ./rules -run TestGolden/irs_jovem` (goldens recomputed by hand)
- [x] 1.3 Add a monotonicity property test; verified by `go test ./rules -run IRSJovemMonotonic`
- [x] 1.4 Update docs/modelling.md
