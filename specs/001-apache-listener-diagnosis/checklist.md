# Acceptance checklist — spec 001

Results are recorded in `handoff.md` with exact commands. Status here: PASS / FAIL / BLOCKED / NOT VERIFIED / N/A. Empty = not yet run.

| # | Check | Req | Status |
|---|---|---|---|
| 1 | `gofmt -l .` empty | R16 | PASS |
| 2 | `go vet ./...` clean | R16 | PASS |
| 3 | `go test -count=1 ./...` | all | PASS |
| 4 | `go test -race -count=1 ./...` | R15 | PASS |
| 5 | `FuzzParse` seeds + 90 s fuzz | R15 | PASS |
| 6 | Compiled-binary exit codes for all 9 fixtures | R10 | PASS |
| 7 | Invalid-invocation cases exit 2, no panic | R01 R15 | PASS |
| 8 | JSON mode: exactly one document on stdout | R08 | PASS |
| 9 | Golden JSON stable; ordering deterministic | R11 | PASS |
| 10 | Canary/path/ANSI absent from output | R09 R13 | PASS |
| 11 | Clean temp cwd: no files created (filesystem observation) | R14 | PASS (observation only) |
| 12 | Production imports match the allowlist; no fixture ID outside `fixtures` | R12 R14 | PASS |
| 13 | Owner-flip regression | R04 R05 | PASS |
| 14 | Build reproducible (`-trimpath`, 2 builds equal hash) | R16 | PASS |
| 15 | Cross-builds linux/amd64+arm64, windows/amd64, darwin/amd64+arm64 (build only) | R16 | PASS (build only; not run natively) |
| 16 | Source files < 500 lines | profile | PASS (production max 234 lines, tests max 409) |
| 17 | Private-content leak scan, secret scan, whitespace/CR grep (`git diff --check` does not cover untracked files) | R13 R18 | PASS |
| 18 | Docs ↔ code ↔ tests reconciled | R17 | PASS |
| 19 | CI workflow executed on hosted runners | R17 | PASS (run 51388006812; see `handoff.md`) |
| 20 | Fresh-session `CLAUDE.md`/`AGENTS.md` load | — | NOT VERIFIED (human) |
| 21 | Behaviour on a real XAMPP installation (any OS/release) | — | NOT VERIFIED (out of B0) |
| 22 | Supported toolchain used for local evidence and CI (Go 1.27.5) | R16 | PASS (local); CI see 19 |
| 23 | JSON keys and types match spec §7 exactly | R08 | PASS |
| 24 | Incomplete evidence never yields an all-clear; known findings kept | R03 R10 | PASS |
| 25 | A report that cannot be written exits 4 | R10 | PASS |
