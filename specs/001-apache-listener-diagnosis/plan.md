# Plan — spec 001

## Architecture
```
cmd/xamend            main: os.Exit(cli.Run(...))
internal/cli          flags, usage, exit codes, panic→exit 4
internal/fixtures     embedded synthetic scenarios (the only place IDs exist)
internal/apacheconf   bounded Listen parser → Config{Listens, Issues}
internal/listener     typed model: Endpoint, Snapshot, Owner/Attestation
internal/diagnose     pure rules: (Config, Snapshot, selected ref) → Result
internal/report       envelope v1, JSON + text renderers
```
Data flow: fixtures.Get(id) → apacheconf.Parse(text) → diagnose.Run(cfg, snap, selected) → report.Build/Render → exit code. Future adapters replace `fixtures` only. Alternatives rejected: single package (blurs boundaries), external CLI/parser libraries (supply chain, no need), embedding scenarios as JSON (extra parser surface).

## Boundaries and impact
New repo; no consumers. Public contract = CLI flags, exit codes, JSON v1, finding codes (ADR-0004). Everything else internal.

## Test strategy
Unit tables per package; fuzz seeds for parser; rule property tests (order permutation, owner-flip); golden JSON; compiled-binary tests for exit codes, stdout/stderr separation and clean-temp-cwd observation; import-boundary test. See `tasks.md` for mapping.

## Operational impact
None at runtime (no daemon, no network). Build: `CGO_ENABLED=0 go build -trimpath`. CI: authored GitHub Actions workflow (Linux/Windows/macOS), read-only token, SHA-pinned actions, pull requests to `main` only.

## Risk
| Risk | Mitigation |
|---|---|
| Output misread as real diagnosis | `simulated` flag, label in text, README limits |
| Overclaiming compatibility | matrix defaults to unverified; ADR-0002 |
| Parser mistaken for Apache parser | grammar doc, incomplete on anything unrecognized |
| Identity guessed from names | Owner attestation model, regression test |
| Private-file leakage | private inputs kept outside the checkout; explicit staging list; scan of the staged diff |

## Rollout / rollback
One commit on the work branch, reviewed through a pull request. Rollback = close it and delete the branch; base `2194944` untouched.

## Dependency graph
T01 → T02 → T03 → T04 → T05 → T06 → T07; T08 (docs) after T07; T09 verification after T07/T08; T10 reconcile last.
