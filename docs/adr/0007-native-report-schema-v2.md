# ADR-0007 Native reports use `xamend.doctor/v2`

Status: **Direction accepted** (owner, 2026-12-24): native reports use v2, fixtures keep v1 unchanged. The exact v2 fields stay proposed until T02 · Date: 2026-12-24

## Context
`xamend.doctor/v1` promises `simulated=true` always, and carries a `scenario` object with `source: "embedded-synthetic"` (spec 001 R08, §7). Native data has no scenario and is not simulated. ADR-0004 lets v1 gain fields, not change meaning.

## Decision
- Fixture mode keeps v1, byte for byte.
- Native mode uses a new schema, `xamend.doctor/v2` (spec 002 §6).
- Finding codes, severities and exit codes are shared.
- v2 values are typed: closed enums, endpoints and integers. The build function takes these types, not strings, so a path cannot be passed by mistake. `Clean` remains as a last safety net; it is not treated as redaction.

## Alternatives
| Option | Why not |
|---|---|
| Extend v1 with `simulated=false` | A consumer that relies on "v1 is always simulated" would misread real data. `scenario` would be empty or invented |
| Move fixtures to v2 too | Breaks v1 for no user benefit, and loses the goldens as a regression check |
| Redact paths with patterns | Cannot recognise every user name, language or path form. An absent field cannot leak |

## Consequences
Two envelopes to maintain. Consumers pick by `schema`. If fixtures ever move to v2, v1 needs a deprecation decision first.
