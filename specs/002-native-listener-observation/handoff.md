# Handoff — spec 002, task T01

**Status: T01 candidate, corrected after an independent review and locally verified, awaiting owner review.** The B1 design direction is accepted; B1 is not. No native access, dependency, workflow, `go.mod`, command-line or report change. Hosted results are recorded on the pull request, which also names the commits; a file cannot state its own hash.

## Decisions
| # | Decision | Recommendation | Owner, 2026-12-24 |
|---|---|---|---|
| 1 | Accept ADR-0005: fail-closed states | Yes; needed before anything native | Accepted |
| 2 | Accept ADR-0007: v2 for native, v1 unchanged | Yes | Direction accepted |
| 3 | Accept ADR-0006: standard library, and `go 1.26` as minimum | Yes | Accepted; `go.mod` not changed in T01 |
| 4 | Portable ZIP digest: one supervised download and recorded SHA-256 | Yes, when T09 starts; ask the vendor to publish one | Deferred to spec 003 |
| 5 | Windows 11 lab: a machine with at least 64 GB free disk, and reading the evaluation terms | Needed for any Windows 11 claim; not a blocker for T01–T08 | Deferred |
| 6 | Linux without elevation will often answer "owner unknown" | Accept, and say so in the README | Accepted |

## What T01 changed
An observation that was never made, failed, or contradicts itself can no longer produce an all-clear. Unfixed code is `6f006d1`.

| Input | Before | After |
|---|---|---|
| Nothing at all | complete, clear, no finding | incomplete, both observations reported |
| Valid configuration, snapshot never taken | clear, NO-OVERLAP | incomplete, SNAPSHOT-INCOMPLETE |
| Configuration never parsed | clear, no finding | incomplete, CONFIG-INCOMPLETE |
| Entry with port 0 or without an address | clear, NO-OVERLAP | incomplete, SNAPSHOT-INCOMPLETE |
| The same entry beside a real conflict | findings, gap hidden | incomplete, conflict kept |
| XAMPP listener, selected installation not known | LISTEN-OTHER-INSTALL | OWNER-UNKNOWN |
| Foreign service, selected installation not known | LISTEN-FOREIGN | the same |
| Complete, empty listener table | clear, NO-OVERLAP | the same |
| Printing an unlisted enum value | panic | fixed word |
| The nine fixtures | — | byte-identical |

None of the "before" cases could be reached from the command line.

## Correction after review
The first fix for F-013 checked only for empty text. Unfixed code here is `5048584`.

| Overlapping listener | Before | After |
|---|---|---|
| Blank reference on both sides | LISTEN-SELF, **clear, exit 0** | OWNER-UNKNOWN, exit 3 |
| A path as reference on both sides | LISTEN-SELF, **clear, exit 0** | OWNER-UNKNOWN, exit 3 |
| Selected reference plus a service label | LISTEN-SELF, **clear, exit 0** | OWNER-UNKNOWN, exit 3 |
| Reference blank or padded on one side | LISTEN-OTHER-INSTALL | OWNER-UNKNOWN, exit 3 |
| Service with a blank label, or also naming an installation | LISTEN-FOREIGN | OWNER-UNKNOWN, exit 3 |
| Any of these on an unrelated port | not reported | the same |
| Valid foreign service beside one of these | reported | the same, now with exit 3 |

Exit codes are those the result maps to; the command line cannot reach these cases.

| Check on the corrected code (Go 1.27.5, Linux/amd64) | Result |
|---|---|
| Four identity test functions and the extended fuzz seeds on `5048584` | all failed with wrong results, none by not compiling |
| Format, vet for three systems, tests, race detector | PASS |
| `FuzzParse` 90 s, `FuzzRunFailsClosed` 60 s with malformed identities added | PASS, 4.0 million and 194 000 runs |
| 18 deliberate one-line defects in the new rule | all caught |
| Nine fixtures, text and JSON, against a binary built from `6f006d1` | byte-identical, same exit codes |
| Invalid use, `/dev/full`; five cross-builds; tests with Go 1.22.2 | exit 2 and 4; PASS, build only; PASS |

No other route from incomplete evidence to an all-clear was found in `Coverage`, `Parse`, `Run` or `Outcome`.

## Evidence for the first candidate, `5048584` (Go 1.27.5, Linux/amd64, `GOTOOLCHAIN=local`)
| Check | Result |
|---|---|
| Behaviour tests on unfixed code | all 9 test functions failed with wrong results or a panic. Eight were run before the fix; the ninth (`TestMissingAddressIsNotADualStackQuestion`) was added after it and then run against `6f006d1` |
| Tests of the new types on unfixed code | did not compile, as expected; not counted as reproduced defects |
| `gofmt -l .`, `go vet ./...` (also for Windows and macOS) | PASS |
| `go test -count=1 ./...`, with `-race` | PASS, 6 packages |
| `FuzzParse`, 90 s | PASS, 4.4 million runs |
| `FuzzRunFailsClosed`, 60 s | PASS, 288 000 runs |
| 23 deliberate one-line defects in a scratch copy | all caught by the tests |
| Nine fixtures, text and JSON, compiled binary against one built from `6f006d1` and the goldens | byte-identical, same exit codes |
| Invalid use, `/dev/full` | exit 2 with empty output, exit 4 |
| Five cross-builds | PASS, build only |
| Tests with Go 1.22.2, the language minimum | PASS |
| Dependencies | standard library and this module only; no `go.sum` |

## Limits
- Pure code on synthetic values. Nothing here says anything about a real system.
- Reasons are validated and ordered but not shown: v1 output is frozen. T02 would show them.
- The CLI wording for the new `not-acquired` and `malformed` configuration kinds is generic, and unreachable today.
- Open: F-010, F-011, F-012 and F-015, with owners and closing conditions in the ledger in `tasks.md`.
- A well-formed identity is not a proven one. Making it true is the provider's job (T05, T06), and U15 may limit what a provider can state.
- Native wildcard behaviour has no planned test (NAT-014 is synthetic only).

## Verified and not verified
Design phase. Verified: the first three findings against the merged code; `os.Root`, `syscall` and `x/sys` contents; runner labels and conditions, download page, digests and vendor FAQs as published on 2026-12-24.

Not verified: every native behaviour in this package; stock XAMPP configuration contents (U10); process visibility for a standard Windows user (U11); whether every holder of a socket can be accounted for (U15); Linux marker files (U12); unattended installation of XAMPP; the portable ZIP's SHA-256; evaluation terms for virtual-machine copies.

## Next decision
Owner reviews the pull request. Merging needs a separate instruction. The next task in order is T02 (provenance and report v2); it is not authorized, and its entry conditions are in `tasks.md`.
