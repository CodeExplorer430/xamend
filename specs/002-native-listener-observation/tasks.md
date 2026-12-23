# Tasks — spec 002

**T01 is authorized** (owner, 2026-12-24) and DONE: implemented with local evidence in `handoff.md`, not yet accepted. All other tasks are TODO and **not authorized**. Each is one pull request. Order and dependencies are in `plan.md`.

| Task | Requirements | Write paths | Tests / evidence | Where verifiable |
|---|---|---|---|---|
| T01 Fail-closed observation states | N01–N08 | internal/{listener,apacheconf,diagnose,fixtures} | Zero-value and invalid-state table, NAT-017; fixture goldens unchanged | Ubuntu |
| T02 Provenance and report v2 | N28 N31–N34 N36 | internal/report, spec 002 example | Exact keys and types, canaries, v1 goldens unchanged, NAT-018 and 020 at L1 | Ubuntu |
| T03 Installation root | N10–N13 N27 | internal/install, `go.mod` minimum | Path-form table, layouts, links, pipes; NAT-002, 003, 004, 005, 015 | Ubuntu; junctions on Windows |
| T04 Configuration resolution | N12–N20 N27 N28 | internal/{confsource,apacheconf}, docs/parser-grammar.md | Include, limits, cycles, sections, change check, fuzz; NAT-011, 012, 013, 015 | Ubuntu; path rules on Windows |
| T05 Linux provider | N21–N26 N28 | internal/hostobs | `/proc` parsers with fuzzing, scripted identity change; NAT-006 to 010, 014, 016 | Ubuntu |
| T06 Windows provider | N21–N26 N28 | internal/hostobs | Buffer decoder with fuzzing on every OS; same scenarios natively | Decoder on Ubuntu; the rest on Windows |
| T07 CLI wiring | N10 N30 N34 N35 N37 N38 | internal/cli, README, SECURITY | Mode table, exit codes through the binary, import allowlist | Ubuntu and `validate.yml` |
| T08 L2 harness | N35 and NAT-001 to 020 | internal/labtest (test-only), `validate.yml` | L2 on hosted Linux and Windows; RO check | Hosted runners |
| T09 L3 catalog and workflow (moves to spec 003) | §2–4 of `test-infrastructure.md` | testdata/xampp-catalog.json, `.github/workflows/integration-xampp.yml` | `actionlint`, digest refusal tests, then one supervised run | Hosted runners, owner approval |
| T10 Windows 11 field check | U10 U11 | docs/compatibility.md | L4 records with a human reviewer | Lab |
| T11 Reconcile and hand off | all | specs, docs | Checklist, traceability | Ubuntu |

The owner reserved a separate specification for distribution acquisition and the integration laboratory: **003**, `xampp-integration-lab` (see `specs/README.md`). It has no package yet. T09 stays listed here only to show the order; it will be specified and approved there.

## T01: finding → requirement → code → test
| Finding | Requirements | Code | Tests |
|---|---|---|---|
| F-009 snapshot | N01–N06 | `listener/coverage.go` (`Completeness`, `Reason`, `Effective`, `Snapshot.Coverage`), `Observed.Valid`, `diagnose.Run` | `TestCoverage`, `TestEveryReasonAndStateHasAStableName`, `TestMissingEvidenceIsIncomplete`, `TestMalformedObservation*`, `TestMissingAddressIsNotADualStackQuestion`, `TestEverySnapshotState` |
| F-009 configuration | N03–N05 | `apacheconf.Config.State`, `Config.Coverage`, `Parse` | `TestParseState`, `TestCoverageOfHandBuiltConfig`, `TestInvalidConfiguration`, `TestUnlistedIssueKindIsNotRepeated`, `FuzzParse` |
| F-013 | N07 | `Owner.Classify` | `TestClassifyWithoutAnIdentity`, `TestMissingSelectedInstallation` |
| F-014 | N08 | `String` methods of the four enums, `Result.Outcome` | `TestStringOfUnlistedValuesIsSafe`, `TestUnlistedSeverity`, `TestOutcomeNeverIgnoresUnknowns` |
| Invariants | N02 N05 N07 | all of the above | `FuzzRunFailsClosed` |
| Fixtures unchanged | N31 | `fixtures` | `TestFixturesDeclareTheirCoverage`, existing goldens through the binary |

## Traceability
| Objective | Requirements | Tasks | Scenarios |
|---|---|---|---|
| Never a false all-clear | N01–N08 N20 N28 N38 | T01 T04 T07 | NAT-010 to 014, 016, 017 |
| Only the chosen folder | N10–N13 N27 N30 | T03 T07 | NAT-001 to 005, 015 |
| Real multi-file configurations | N14–N20 | T04 | NAT-001, 011 to 013 |
| Honest ownership | N07 N21–N26 | T05 T06 | NAT-006 to 010, 014, 016 |
| Private, truthful output | N31–N34 N36 | T02 T07 | NAT-018, 020 |
| Read-only | N25 N35 N37 | T05–T08 | NAT-019 |
