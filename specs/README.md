# Specs

Spec packages live in `specs/<id>-<slug>/`. IDs are allocated sequentially here before work starts; never reuse one.

| ID | Slug | Status | Notes |
|---|---|---|---|
| 001 | apache-listener-diagnosis | ACCEPTED (owner, 2026-12-24) | Synthetic fixtures only |
| 002 | native-listener-observation | IN_IMPLEMENTATION (direction accepted 2026-12-24; task T01 only) | Also has `test-matrix.md` and `test-infrastructure.md` |
| 003 | xampp-integration-lab | RESERVED (owner, 2026-12-24) | Distribution acquisition and native integration laboratory; no package, not authorized |

Package files: `context-pack.md`, `spec.md`, `plan.md`, `tasks.md`, `checklist.md`, `decision-log.md`, `handoff.md`. States: DRAFT → REVIEWED → IN_IMPLEMENTATION → IMPLEMENTED → VERIFIED → ACCEPTED (owner); BLOCKED, DEFERRED, SUPERSEDED, REJECTED are separate. An agent may draft but never marks ACCEPTED.
