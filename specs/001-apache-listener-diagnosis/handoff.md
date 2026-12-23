# Handoff — spec 001 (B0 foundation, corrected candidate)

**Status: corrected after owner review, awaiting owner acceptance.** Local evidence below is complete. Hosted results are not claimed here: they belong to the commit they ran on, so they are recorded on the pull request.

## Identity
- Base: `2194944fe87fedd11a23ad687352abafc0d22a5a` (`main`). Branch: `spec/001-apache-listener-diagnosis`.
- The candidate is the commit that contains this file. Its commit and tree IDs are on the pull request; a file cannot state its own hash.
- Toolchain: Go 1.27.5 linux/amd64 (official archive, published SHA-256 checked), `GOTOOLCHAIN=local`, gcc 13.3.0 for `-race`. Language minimum `go 1.22`. No external modules, no `go.sum`.

## Corrective review
| Finding | Resolution |
|---|---|
| F-001 toolchain | Evidence moved from Go 1.22.2 (unsupported) to 1.27.5. CI pinned to it; it previously derived 1.22.x from `go.mod`. Minimum kept: the suite also passes on 1.22.2. |
| F-002 exit codes | README and spec use the compiled executable. `go run` returns 1 for every nonzero code, so 2 and 3 were misreported. Bash and PowerShell examples executed on Linux. |
| F-003 private inputs | Moved outside the checkout after an identity check; none in the candidate. |
| F-004 workflow | Pins re-verified. Pull requests to `main` only, one run per revision, race on Linux, explicit gofmt failure. |
| F-005 evidence | Hand-made manifest removed; Git commit and tree identify the candidate (D18). |
| F-006 security policy | Private vulnerability reporting confirmed enabled. Steps for exposed credentials added. |
| F-007 test independence | Hand-written severities, owner labels, exact JSON keys and types, simultaneous findings, incomplete-evidence matrix, import allowlist, scenario-ID scan. Goldens unchanged. |
| F-008 consistency | Five kinds of evidence separated in `docs/compatibility.md`; every XAMPP row stays Unverified. |

Defects the review exposed, each reproduced by a failing test and then fixed:
1. A line continuation or a quoted or non-ASCII directive name could hide an `Include` or `Listen` and produce a false all-clear (D14).
2. A line holding only a Unicode space crashed the parser; found by fuzzing (D19).
3. Two owners on one endpoint were ordered by input order (D15).
4. A report that could not be written still exited 0 or 1; now 4 (D16).
5. A test passed a 100,000-character argument, which Windows cannot start; the full length now runs in-process on every OS.

## Local verification (Go 1.27.5, Linux/amd64)
| Check | Command | Result |
|---|---|---|
| Format, vet | `gofmt -l .`, `go vet ./...` | PASS |
| Type-check for other systems, tests included | `GOOS=windows go vet ./...`, `GOOS=darwin go vet ./...` | PASS (not executed there) |
| Tests | `go test -count=1 ./...` | PASS, 6 packages; `cmd/xamend` is tested through its binary |
| Race | `go test -race -count=1 ./...` | PASS |
| Fuzz | `go test -run '^$' -fuzz FuzzParse -fuzztime 90s ./internal/apacheconf` | PASS after fix 2, 3.7 million runs |
| Nine fixtures, text and JSON, compiled binary | compared with goldens, run twice | PASS: foreign 1, self 0, other-install 1, clear 0, distinct 0, duplicate 1, unknown 3, dual 3, include 3 |
| Invalid invocation | 22 cases through the binary, plus one 100,000-character argument in-process | PASS: exit 2, empty stdout, no panic, no raw echo |
| Output to a full disk | `/dev/full` | PASS: exit 4 |
| Dependencies | `go list -deps`, `go list -m all` | PASS: standard library and this module only |
| Reproducible build | `CGO_ENABLED=0 go build -trimpath`, twice | PASS: identical hashes from the same tree (Go stamps the Git commit, so hashes differ between commits) |
| Cross-builds | linux/amd64, linux/arm64, windows/amd64, darwin/amd64, darwin/arm64 | PASS, build only |
| Workflow | `actionlint`, manual review | PASS |
| File size, whitespace, secrets, private content, LICENSE unchanged | scans | PASS |

## Not verified
- Any real XAMPP installation, release or layout, on any system.
- Repair and restoration: no such feature exists.
- Native Windows and macOS: only what the pull request's `validate` run shows, on synthetic data.
- Loading of `CLAUDE.md` and `AGENTS.md` in a fresh Claude Code session: run `/memory` there and look for both.

## Known limitations
- Synthetic fixtures only. A bare `Listen <port>` is treated as covering both IP families.
- Only exact duplicate `Listen` lines are detected inside one config; includes, variables and conditionals are reported as incomplete, not resolved.
- The "no files created" test watches one clean directory. It is not a full side-effect audit; the import allowlist is the stronger control.
- "Still unknown" text is cut at 64 characters, which can shorten a very long IPv6 address. The finding's evidence shows it in full.
- Direct pushes to `main` do not trigger validation (D13).

## Traceability
`tasks.md` maps requirement → task → test; `checklist.md` lists acceptance checks; decisions D1–D19 are in `decision-log.md`.

## Next decision
Owner accepts or rejects B0 after reviewing the pull request and its hosted run. Merging and any B1 work each need separate approval.
