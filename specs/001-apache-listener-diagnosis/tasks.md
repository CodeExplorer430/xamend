# Tasks — spec 001

Status key: TODO · DONE (implemented, evidence in handoff) · BLOCKED. DONE ≠ VERIFIED ≠ ACCEPTED.

| Task | Requirements | Write paths | Tests / evidence | Status |
|---|---|---|---|---|
| T00 Gate A: governance, spec, ADRs, threat model, matrix, analysis | R17 R18 | AGENTS.md, CLAUDE.md, docs/, specs/ | cross-artifact analysis in `decision-log.md` | DONE |
| T01 Listener model (`listener`) | R04 R06 | internal/listener | `internal/listener/endpoint_test.go` (overlap table, unmap, validation, owner classification) | DONE |
| T02 Parser (`apacheconf`) | R02 R03 R15 | internal/apacheconf | `parse_test.go`, `FuzzParse` (seeds inline via `f.Add`) | DONE |
| T03 Rules (`diagnose`) | R05 R06 R07 R11 R12 | internal/diagnose | `diagnose_test.go` (owner-flip, order permutation, import boundary) | DONE |
| T04 Report (`report`) | R08 R09 R13 | internal/report | `report_test.go`, golden JSON, canary/ANSI/path checks | DONE |
| T05 Fixtures | R01 R13 | internal/fixtures | `fixtures_test.go` (ID set, rejection of non-IDs); expected outcomes via compiled binary in `internal/cli/cli_test.go` | DONE |
| T06 CLI | R01 R10 R14 R15 | internal/cli, cmd/xamend | `cli_test.go` in-process + compiled binary exit codes, clean-cwd | DONE |
| T07 Smoke demo | R01 R08 R09 | — | captured text + JSON output | DONE |
| T08 Public docs + CI | R16 R17 R18 | README, CONTRIBUTING, SECURITY, .github | link/consistency review; workflow authored; hosted result recorded on the pull request | DONE |
| T09 Verification | R14 R15 R16 | — | gofmt, vet, test, race, fuzz, build×2 hash, cross-builds, leak scan | DONE |
| T10 Reconcile + handoff | all | specs/001…/handoff.md, checklist.md | traceability | DONE |
| T11 Corrective review F-001–F-008 | R01 R03 R05 R08 R10–R13 R15–R17 | internal/{apacheconf,diagnose,cli}, .github/workflows, docs, specs | findings table in `handoff.md`; decisions D12–D19 | DONE |

## Traceability: objective → requirement → task → file/test → evidence → review
| Objective | Req | Task | Code/Test | Evidence | Review |
|---|---|---|---|---|---|
| Diagnose Apache listener contention offline | R02–R07 R11 | T01–T03 | internal/{apacheconf,listener,diagnose} | go test, fixture runs | accepted 2026-12-24 |
| Honest, stable contract | R08–R10 | T04 T06 | internal/{report,cli}, golden JSON | binary exit-code tests | accepted 2026-12-24 |
| Safe, read-only, private | R12–R15 | T03 T05 T06 | boundary + canary + clean-cwd tests | test output | accepted 2026-12-24 |
| Reproducible, verifiable foundation | R16 | T09 | go.mod, build commands | hash compare, cross-builds | accepted 2026-12-24 |
| Truthful public materials | R17 R18 | T08 | README, docs/compatibility.md | doc review | accepted 2026-12-24 |
