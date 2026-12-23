# Decision log — spec 001

| ID | Decision | Basis | Status |
|---|---|---|---|
| D1 | Go 1.22 (`go 1.22`), stdlib only, no `go.sum` | Avoid silent toolchain downloads | Language minimum only; build toolchain superseded by D12 |
| D2 | Fixture-only `doctor`; embedded IDs; no live mode | Owner scope | ADR-0002 |
| D3 | Ownership needs explicit attestation | Owner scope: names/PIDs are not identity | ADR-0003 |
| D4 | JSON envelope `xamend.doctor/v1` | Stable contract for CLI + future GUI | ADR-0004 |
| D5 | Thin `CLAUDE.md` = `@AGENTS.md` | Claude Code memory docs describe CLAUDE.md as the loaded file and `@` imports; blog claims of AGENTS.md fallback not relied on | Fresh-session check NOT VERIFIED |
| D6 | Bare `Listen <port>` modeled as any-family wildcard, conservative overlap | Dual-stack behaviour is host dependent | Spec §6; revisit with adapters |
| D7 | Exact-duplicate detection only; other intra-config overlap not analysed | Keep skeleton small | Limit documented |
| D8 | Extra finding codes `SNAPSHOT-INCOMPLETE`, `CONFIG-INCOMPLETE` | Needed to surface "insufficient visibility" and unresolved config separately | Spec R05 |
| D9 | Exit 1 only for error-severity findings; `LISTEN-SELF` is info → 0 | Spec table "no foreign conflict, exit 0" | Spec §8 |
| D10 | Private task inputs are never committed or copied here; they live outside the checkout | Keep private inputs out of the public repo | In force since 2026-12-24 |
| D11 | CI actions pinned: `actions/checkout` v7.0.1 `3d3c42e5aac5ba805825da76410c181273ba90b1`, `actions/setup-go` v7.1.0 `d8cbb8045d7f43706b9177cceb36c1f91a6644d5` | Resolved to commits via GitHub API on 2026-12-23; re-checked 2026-12-24: tags still point there, commits signed, `action.yml` reviewed (node24, no extra permissions needed) | In force |
| D12 | Trusted toolchain Go 1.27.5, separate from the `go 1.22` minimum; CI pins it explicitly | 1.22 is out of support; `go-version-file: go.mod` would have selected it | ADR-0001 |
| D13 | CI runs on pull requests to `main` only | A push trigger would re-test the same tree after merge. Trade-off: direct pushes to `main` are not validated | Owner may add a trigger |
| D14 | Line continuations and quoted or non-ASCII directive names make coverage incomplete (`syntax` issue) | They could hide an `Include` or `Listen`, giving a false all-clear | Spec R03 |
| D15 | Owner label is the last sort key | Two owners on one endpoint kept input order, against R11 | Spec R11 |
| D16 | A report that cannot be written exits 4 | It previously exited 0 | Spec §8 |
| D17 | Production imports are allowlisted by a test, replacing the denylist | A denylist misses new packages and OS-specific files | R12 R14 |
| D18 | The Git commit and tree identify the candidate; the hand-made hash manifest is removed | It could not cover itself or the handoff and went stale on every edit. Last one (historical, pre-correction, 69 files): SHA-256 `083a9d82b55f29e8acff0e2c3dc7d4b8d268d4b688f2b682b1ced190a10500ee` | In force |
| D19 | Directives are split on ASCII space and tab only | Fuzzing found a panic (caught as exit 4 in the CLI) on a line holding only a Unicode space | R15 |

## Cross-artifact analysis (before code)
Checked spec ↔ plan ↔ tasks ↔ ADRs ↔ profile ↔ matrix:
- Every R01–R18 has ≥1 task (tasks table). No orphan tasks.
- Exit-code table in spec §5 matches §8 precedence; `apache-unknown` produces warnings only → 3 (not 1).
- Conflict found and resolved: spec-listed "target already listening" vs foreign — modeled as separate `LISTEN-SELF` (D9).
- Conflict found and resolved: JSON `result.exitCode` duplicates process exit; kept for machine consumers, derived from the same function (single source).
- Untestable criterion removed: "clear text" is tested by required phrases (simulated label, unknown section, next step), not subjective grading.
- No dependency cycles. Unresolved: spec §11 U1–U5 (none block B0 code).
