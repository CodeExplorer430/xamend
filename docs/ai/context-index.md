# Context index

Load progressively: AGENTS.md → this index → only what the task needs.

| Need | Read |
|---|---|
| Rules, controls, owner decisions | `docs/ai/project-profile.md` |
| Intended behavior (authority) | `specs/001-apache-listener-diagnosis/spec.md` |
| Design and tasks | `specs/001-apache-listener-diagnosis/{plan,tasks}.md` |
| Decisions and analysis | `specs/001-apache-listener-diagnosis/decision-log.md`, `docs/adr/` |
| Threats and trust boundaries | `docs/security/threat-model.md` |
| Parser limits and grammar | `docs/parser-grammar.md` |
| What is verified where | `docs/compatibility.md` |
| Latest evidence and open items | `specs/001-apache-listener-diagnosis/handoff.md` |
| B1 (direction accepted; only T01 authorized) | `specs/002-native-listener-observation/spec.md`, then its `plan.md`; open defects in its `tasks.md`, evidence in its `handoff.md`; ADR-0005 to 0007 |
| Entry point / types | `cmd/xamend/main.go`, `internal/cli/`, `internal/diagnose/` |

Verify instruction loading in a fresh Claude Code session: start `claude` in the repo root, run `/memory`, and confirm `CLAUDE.md` and the imported `AGENTS.md` are listed. Markdown does not enforce rules; tests and CI do.
