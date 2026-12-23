# Specs

Spec packages live in `specs/<id>-<slug>/`. IDs are allocated sequentially here before work starts; never reuse one.

| ID | Slug | Status | Notes |
|---|---|---|---|
| 001 | apache-listener-diagnosis | IMPLEMENTED (B0 corrected candidate, awaiting owner acceptance) | Synthetic fixtures only |

Package files: `context-pack.md`, `spec.md`, `plan.md`, `tasks.md`, `checklist.md`, `decision-log.md`, `handoff.md`. States: DRAFT → REVIEWED → IN_IMPLEMENTATION → IMPLEMENTED → VERIFIED → ACCEPTED (owner); BLOCKED, DEFERRED, SUPERSEDED, REJECTED are separate. An agent may draft but never marks ACCEPTED.
