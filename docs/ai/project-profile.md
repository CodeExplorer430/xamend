# Project profile — Xamend

## Constitution (project rules; the owner may amend)
1. **Safety first.** Diagnose before repair; B0 never changes anything. Future repairs need preview, exact-diff consent, backup, verify and undo.
2. **Never presume a listener is disposable.** Another web server may be intentional.
3. **Evidence over inference.** Unknown stays unknown; a snapshot never proves a startup cause; ownership needs explicit attestation.
4. **Offline and deterministic.** No telemetry, runtime AI, remote agent, daemon, backend or database.
5. **Small typed boundaries.** Acquisition, parsing, diagnosis and presentation stay separate; CLI and a future GUI share findings.
6. **Honest labelling.** Prototype capability and compatibility status are stated everywhere; build success is not compatibility.
7. **Independent project.** No implied Apache Friends endorsement; no vendor software, logos, configs or logs redistributed.
8. **Humans decide.** Agents draft, implement and verify locally; they do not self-approve, publish, release or start the next phase.

## Owner decisions
| # | Decision | Source | State |
|---|---|---|---|
| O1 | B0 local candidate authorized; action profile W (local writes, synthetic tests) | owner task brief | Granted, scoped to B0. Extended 2026-12-24: one commit, one pull request, one hosted validation; no merge or release |
| O2 | License: MIT, holder as in `LICENSE` (preserved) | existing file | In force |
| O3 | Go core, stdlib only, CLI first | owner brief | Adopted (ADR-0001) |
| O4 | Roadmap B1+ (adapters, dry-run, repair, MariaDB/Tomcat, GUI) | owner brief | **Not authorized**; each needs separate approval |
| O5 | Security reporting channel | repository setting | GitHub private vulnerability reporting, seen enabled on 2026-12-24 (read-only check); owner keeps it enabled |
| O6 | Private engineering inputs stay outside the repository | owner brief | In force |
| O7 | B0 accepted for its synthetic-only scope; pull request 1 squash-merged | owner, 2026-12-24 | Done, `main` = `6f006d1` |
| O8 | B1 design and specification documents | owner, 2026-12-24 | Granted for planning only. No native code, XAMPP download or install, push, pull request or integration run |
| O9 | B1 design direction accepted (ADR-0005 state model; ADR-0006 standard library first, Go 1.26 as later baseline; ADR-0007 v2 for native reports). Spec 002 task T01 may be implemented | owner, 2026-12-24, after O8 | Granted for T01 only: commits, one push of its branch, one draft pull request, one hosted validation. Not granted: merge, T02 or later, `--root` or any host access, dependency, `go.mod` or workflow change, XAMPP download, release. This is not acceptance of B1 |
| O10 | One corrective pass on spec 002 T01 after an independent review: ownership evidence and document consistency | owner, 2026-12-24, after O9 | Granted for one commit, one push to the existing draft pull request and one hosted validation. The limits of O9 stay in force |

## Toolchain and commands
Trusted toolchain Go 1.27.5; `go.mod` language minimum 1.22; `GOTOOLCHAIN=local`; see `AGENTS.md` for exact commands. Counting rule for file size: physical lines, 500 ceiling, 400 warning; generated/golden/test fixtures exempt.

## Six-level controls (applicable, B0)
Priority P0/P1/P2. Owner roles: ENG engineer, SEC security reviewer, QA, OWN project owner. Status PASS only with recorded evidence (see `specs/001-apache-listener-diagnosis/handoff.md`); otherwise as stated.

| Level | Control | Pri | Owner | Method | Acceptance | Status |
|---|---|---|---|---|---|---|
| 1 Business | Purpose, scope, non-goals documented | P0 | OWN | spec §1–2 | reviewed by owner | PASS (accepted 2026-12-24) |
| 1 | License preserved, no endorsement claim | P0 | OWN | README, LICENSE diff | LICENSE unchanged | see handoff |
| 1 | Data custody: synthetic only | P0 | SEC | leak/secret scan, fixtures review | no real data | see handoff |
| 2 Product | Behavior contract (R01–R11) | P0 | ENG/QA | tests, golden JSON, binary exit codes | checklist 3,6–9 | see handoff |
| 2 | Negative paths and invariants | P0 | QA | table + fuzz tests | checklist 5,7,13 | see handoff |
| 3 Experience | CLI accessibility (no colour dependence, text labels) | P1 | QA | output assertions | checklist 10 | see handoff |
| 3 | GUI accessibility (WCAG 2.2 AA) | — | — | — | — | N/A: no GUI in B0; required before any GUI |
| 4 Quality | Correctness, determinism | P0 | QA | tests, permutation test | checklist 3,9 | see handoff |
| 4 | Privacy: no paths/users/raw input in output | P0 | SEC | canary tests, scan | checklist 10,17 | see handoff |
| 4 | Performance/capacity | P2 | ENG | input limits tested | bounded input only; no SLOs invented | see handoff |
| 5 Code | Bounded parsing, typed model, safe errors | P0 | ENG | review, fuzz | checklist 5 | see handoff |
| 5 | Zero warnings, <500-line files | P1 | ENG | vet, gofmt, line count | checklist 1,2,16 | see handoff |
| 5 | AuthN/AuthZ, DB, transactions, migrations | — | — | — | — | N/A: no users, data store or network |
| 6 Ops | Reproducible artifact, least-privilege CI | P1 | ENG | double build hash; workflow review | checklist 14, 19 | see handoff |
| 6 | Deploy, backup/restore, alerts, incident | — | — | — | — | N/A: no deployment or runtime service in B0 |
| 6 | Release/signing | P0 later | OWN | — | — | NOT STARTED: human gate, out of scope |

## Gates
Gate A satisfied by owner authorization plus the spec package. B0 was accepted by the owner on 2026-12-24. B1 was first authorized for planning only (O8). Gate A is then satisfied **for spec 002 T01 alone** (O9, corrected under O10): scope and non-goals are in the spec, the ADR is accepted, requirements N01–N08 and their tests are defined, and rollback is reverting one pull request. Gate A for T02 and later is open.
