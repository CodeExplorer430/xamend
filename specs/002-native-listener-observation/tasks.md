# Tasks — spec 002

**T01 is authorized** (owner, 2026-12-24) and DONE: implemented, corrected once after review (O10), local evidence in `handoff.md`, not yet accepted. All other tasks are TODO and **not authorized**. Each is one pull request. Order and dependencies are in `plan.md`.

| Task | Requirements | Write paths | Tests / evidence | Where verifiable |
|---|---|---|---|---|
| T01 Fail-closed observation states | N01–N08 | internal/{listener,apacheconf,diagnose,fixtures} | Zero-value and invalid-state table, NAT-017; fixture goldens unchanged | Ubuntu |
| T02 Provenance and report v2 | N28 N31–N34 N36 | internal/report, spec 002 example | Exact keys and types, canaries, v1 goldens unchanged, NAT-018 and 020 at L1 | Ubuntu |
| T03 Installation root | N10–N13 N27 | internal/install, `go.mod` minimum | Path-form table, layouts, links, pipes; NAT-002, 003, 004, 005, 015 | Ubuntu; junctions on Windows |
| T04 Configuration resolution | N12–N20 N27 N28 | internal/{confsource,apacheconf}, docs/parser-grammar.md | Include, limits, cycles, sections, change check, fuzz; NAT-011, 012, 013, 015 | Ubuntu; path rules on Windows |
| T05 Linux provider | N21–N26 N28 | internal/hostobs | `/proc` parsers with fuzzing, scripted identity change; NAT-006 to 010, 014 (L1), 016, and the family and buffer cases of 017 (L1). Settle U15 first | Ubuntu |
| T06 Windows provider | N21–N26 N28 | internal/hostobs | Buffer decoder with fuzzing on every OS; the scenarios of T05 natively, except NAT-014 and 017, which stay L1. Settle U15 first | Decoder on Ubuntu; the rest on Windows |
| T07 CLI wiring | N10 N28 N30 N34 N35 N37 N38 | internal/cli, README, SECURITY | Mode table, exit codes through the binary, import allowlist | Ubuntu and `validate.yml` |
| T08 L2 harness | N35 and L2-applicable scenarios only (exclude NAT-014 and NAT-017) | internal/labtest (test-only), `validate.yml` | L2 on hosted Linux and Windows; RO check | Hosted runners |
| T09 L3 catalog and workflow (moves to spec 003) | §2–4 of `test-infrastructure.md` | testdata/xampp-catalog.json, `.github/workflows/integration-xampp.yml` | `actionlint`, digest refusal tests, then one supervised run | Hosted runners, owner approval |
| T10 Windows 11 field check | U10 U11 | docs/compatibility.md | L4 records with a human reviewer | Lab |
| T11 Reconcile and hand off | all | specs, docs | Checklist, traceability | Ubuntu |

The owner reserved a separate specification for distribution acquisition and the integration laboratory: **003**, `xampp-integration-lab` (see `specs/README.md`). It has no package yet. T09 stays listed here only to show the order; it will be specified and approved there.

## T01: finding → requirement → code → test
| Finding | Requirements | Code | Tests |
|---|---|---|---|
| F-009 snapshot | N01–N06 | `listener/coverage.go` (`Completeness`, `Reason`, `Effective`, `Snapshot.Coverage`), `Observed.Valid`, `diagnose.Run` | `TestCoverage`, `TestEveryReasonAndStateHasAStableName`, `TestMissingEvidenceIsIncomplete`, `TestMalformedObservation*`, `TestMissingAddressIsNotADualStackQuestion`, `TestEverySnapshotState` |
| F-009 configuration | N03–N05 | `apacheconf.Config.State`, `Config.Coverage`, `Parse` | `TestParseState`, `TestCoverageOfHandBuiltConfig`, `TestInvalidConfiguration`, `TestUnlistedIssueKindIsNotRepeated`, `FuzzParse` |
| F-013 | N07 | `Owner.Classify` | `TestClassifyWithoutAnIdentity`, `TestMissingSelectedInstallation`, `TestAmbiguousIdentityCannotClaimOwnership`, `TestOwnerGapOnlyAffectsRelevantListeners`, `TestIdentityShape`, `TestRejectedIdentityLeavesNoTrace` |
| F-014 | N08 | `String` methods of the four enums, `Result.Outcome` | `TestStringOfUnlistedValuesIsSafe`, `TestUnlistedSeverity`, `TestOutcomeNeverIgnoresUnknowns` |
| Invariants | N02 N05 N07 | all of the above | `FuzzRunFailsClosed` |
| Fixtures unchanged | N31 | `fixtures` | `TestFixturesDeclareTheirCoverage`, existing goldens through the binary |

## Defect ledger
A finding is closed when its regression passes **and** the owner accepts it. A written requirement closes nothing. The conditions for later tasks are proposals; they authorize no work.

| Finding | Requirements | Task | Regression and evidence | Status |
|---|---|---|---|---|
| F-009 missing evidence looks complete | N01–N06 | T01 | Table above; fuzz invariants | Fixed, awaiting owner acceptance |
| F-013 ownership from missing, malformed or ambiguous identity | N07 | T01 | First fix: empty text. Second: every other malformed or mixed identity, `TestAmbiguousIdentityCannotClaimOwnership`, `TestIdentityShape`, `TestRejectedIdentityLeavesNoTrace` | Fixed, awaiting owner acceptance |
| F-014 unlisted enum values | N08 | T01 | Table above | Fixed, awaiting owner acceptance |
| F-010 configuration resolution | N14–N20 | T04 | None yet | **Open** |
| F-011 privacy and provenance | N31–N34 N36 | T02 | None yet; v1 goldens guard only v1 | **Open** |
| F-012 filesystem confinement | N10–N13 N27 | T03 T04 | None yet | **Open** |
| F-015 observation volume | N16 N26 N28 | T02 T04–T07 | None yet; only the fixture parser has limits | **Open** |

### Conditions to close the open findings
- **F-011, T02.** Entry: the v2 schema is approved, and T02's write paths are amended here before `diagnose` or the import allowlist is touched. Today `Run` discards the snapshot's reasons and flattens endpoints and locations into text, so v2 needs a narrow typed result, reviewed first. Origin is an explicit value; a missing or invalid one is refused before rendering and never guessed from prose. One validated input yields coverage, ordered reasons, findings, result and exit code. Free label and detail text never reaches v2, and synthetic data never appears under a native label. Tests use mock native records without a live command or host access, put canaries in every field and error path, and check that a shortened report is still valid JSON. Endpoint visibility is documented. v1 stays byte-identical.
- **F-010, T04.** `ServerRoot` per layout, bounded includes, conservative conditionals; no arbitrary directive is evaluated. Tests: missing required against absent optional include, unreadable optional file, cycle, ambiguity, change during reading, and stock behaviour once L3 exists.
- **F-012, T03 and T04.** Tests: path forms before any access, confinement, handle identity, links and junctions, mounts, special files, time limits, races. Where safety cannot be shown, the operation stays unsupported. Synthetic, operating-system and lab evidence are reported separately.
- **F-015, T02 and T04–T07.** Limits are fixed before anything is allocated: decoder bytes, owner lookups, comparisons, reasons, findings, report size, time. Tests below, at and above each, including many matches on one port. A cut stays explicit, incomplete and deterministic, and a shortened summary distinguishes omitted findings from none.
- **Spec 003.** The digest of the Windows ZIP stays PENDING. U10 to U15 need the evidence named in `spec.md` §8.

## Traceability
| Objective | Requirements | Tasks | Scenarios |
|---|---|---|---|
| Never a false all-clear | N01–N08 N20 N28 N38 | T01 T04 T07 | NAT-010 to 014, 016, 017 |
| Only the chosen folder | N10–N13 N27 N30 | T03 T07 | NAT-001 to 005, 015 |
| Real multi-file configurations | N14–N20 | T04 | NAT-001, 011 to 013 |
| Honest ownership | N07 N21–N26 | T05 T06 | NAT-006 to 010, 014 (L1), 016 |
| Private, truthful output | N31–N34 N36 | T02 T07 | NAT-018, 020 |
| Read-only | N25 N35 N37 | T05–T08 | NAT-019 |
