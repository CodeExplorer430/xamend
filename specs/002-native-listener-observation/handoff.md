# Handoff — spec 002 (B1 design candidate)

**Status: design direction accepted by the owner on 2026-12-24; T01 authorized and in progress.** The table shows the questions as asked, with the answers. Documents only so far: no native code, dependency, workflow, download, installation or virtual machine was created.

## Decisions
| # | Decision | Recommendation | Owner, 2026-12-24 |
|---|---|---|---|
| 1 | Accept ADR-0005: fail-closed states | Yes; needed before anything native | Accepted |
| 2 | Accept ADR-0007: v2 for native, v1 unchanged | Yes | Direction accepted |
| 3 | Accept ADR-0006: standard library, and `go 1.26` as minimum | Yes | Accepted; `go.mod` not changed in T01 |
| 4 | Portable ZIP digest: one supervised download and recorded SHA-256 | Yes, when T09 starts; ask the vendor to publish one | Deferred to spec 003 |
| 5 | Windows 11 lab: a machine with at least 64 GB free disk, and reading the evaluation terms | Needed for any Windows 11 claim; not a blocker for T01–T08 | Deferred |
| 6 | Linux without elevation will often answer "owner unknown" | Accept, and say so in the README | Accepted |

## Verified and not verified
Verified: the three findings against the merged code; `os.Root`, `syscall` and `x/sys` contents; runner labels and conditions, download page, digests and vendor FAQs as published on 2026-12-24.

Not verified: every native behaviour in this package; stock XAMPP configuration contents (U10); process visibility for a standard Windows user (U11); Linux marker files (U12); unattended installation of XAMPP; the portable ZIP's SHA-256; evaluation terms for virtual-machine copies.

## T01 as authorized
**Goal.** An observation that was never made can no longer look complete.

**Scope.** In `listener`, `apacheconf`, `diagnose` and `fixtures`: add the five states and closed reasons with `Unknown` as zero value; one coverage method used by the rules; a state on `Config`; port 0 or a missing address makes a snapshot `Invalid`; printing any value is safe. Update spec 001's model text and ADR-0005's status.

**Tests first.** Zero input, zero snapshot, zero configuration, each state, each reason, out-of-range values, a malformed entry beside a valid conflict (finding kept, exit 3), and `Complete` with a reason attached.

**Done when.** Those tests failed before and pass after; all fixture outputs are byte-identical without regenerating them; format, vet, race, 90 s fuzz and cross-builds pass on Go 1.27.5.

**Out of scope.** `--root`, schema v2, any file, process or socket access, `go.mod`, workflows, dependencies.

**Verifiable entirely on Ubuntu.** One pull request; the existing `validate.yml` covers Windows and macOS.
