# AGENTS.md — Xamend

Independent, open-source diagnostic tool for XAMPP. Not affiliated with or endorsed by Apache Friends. B0 foundation: a read-only CLI that diagnoses Apache listener contention from **embedded synthetic fixtures only**.

## Read first
`docs/ai/context-index.md` → `docs/ai/project-profile.md` (constitution, controls) → `specs/001-apache-listener-diagnosis/spec.md`. Approved spec text outranks code; code and tests are evidence of behavior.

## Commands (trusted toolchain Go 1.27.5, `go.mod` language minimum 1.22, stdlib only, always `GOTOOLCHAIN=local`)
```
gofmt -l .                                  # must print nothing
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...                # needs cgo/gcc
go test -run '^$' -fuzz FuzzParse -fuzztime 10s ./internal/apacheconf
CGO_ENABLED=0 go build -trimpath -o xamend ./cmd/xamend
./xamend doctor --fixture apache-foreign [--format json]
```
Exit codes are defined for the compiled executable. `go run` turns every nonzero code into 1; use it only for a quick look.

## Hard rules
- B0 must not touch real XAMPP, services, databases, auth settings, host config, sockets or network. `doctor` accepts only embedded fixture IDs; a missing or unknown ID is a usage error (exit 2), never a live-mode fallback.
- No repair/apply command, no telemetry, no runtime AI, no daemon, no external modules (no `go.sum`).
- Diagnosis logic never branches on scenario IDs. Layers: acquisition (`fixtures`) → `apacheconf` → `diagnose` → `report` → `cli`. `diagnose` must not import `fixtures`. Imports are allowlisted in `internal/diagnose/diagnose_test.go`.
- A listener snapshot never proves a startup cause. Process name or PID alone never establishes ownership. Wording: "potential", not "caused by". Never advise stopping another service.
- Output has no ANSI dependence, raw logs, local paths, usernames or command lines. Never echo untrusted input raw.
- Handwritten source files stay under 500 physical lines; zero warnings; never weaken a test to pass.
- Do not claim platform support from a build or fixture test. Update `docs/compatibility.md` only with recorded evidence.
- Do not commit, push, release or start the next phase without explicit owner authorization.
- Keep private engineering inputs, personal paths and task prompts out of the repository.

## Changing behavior
Update spec/ADR first, then tests, then code. Record the decision in `specs/<id>/decision-log.md`.
