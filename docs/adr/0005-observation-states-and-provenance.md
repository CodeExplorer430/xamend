# ADR-0005 Fail-closed observation states and explicit provenance

Status: **Accepted** for the numbered decision (owner, 2026-12-24) · Items under "Still proposed" are not in force · Date: 2026-12-24

## Context
`listener.Complete` is the zero value of `Completeness`, and a zero `apacheconf.Config` has no issues. An observation that was never made therefore looks like a perfect one: an empty input is reported as clear, exit 0. That cannot happen with fixtures, which set everything explicitly. A native provider that returns early on an error would trigger it.

## Decision
1. The zero value means *not acquired*. States: `Unknown` (0), `Complete`, `Partial`, `Unavailable`, `Invalid`.
2. Each observation has one method that validates it and returns its effective state. Only `Complete` without a reason, with every entry valid, counts. Rules never read the declared state.
3. Configuration gets the same state type. Its existing typed issues serve as its reasons. The fixture path and the parser set `Complete` explicitly when nothing went wrong.
4. Reasons are a closed list of codes. System error text is never stored in an observation.
5. A malformed or contradictory observation turns the snapshot `Invalid`; it is not skipped silently. Valid entries beside it are kept.
6. Endpoint coverage and owner visibility are separate facts.
7. Without the identity of the selected installation, a XAMPP listener is *unknown*, not "another installation". Ownership by another service does not need that identity and is kept. A malformed identity, or an attestation that names both an installation and a service, counts as no identity (spec 002 N07).

## Still proposed
- Provenance (`fixture` or `native`) becomes part of the input to the report, set by the acquisition path; its zero value is refused as an internal error, exit 4. This belongs to the reporting task (T02).
- Replacing the parts of ADR-0002 that say no live adapter exists. Accepting the state model does not do that: **ADR-0002 stays fully in force** until the owner authorizes a task that adds live inspection.

## Alternatives
- Keep the order and add a lint or test: leaves the unsafe default in place.
- Return `(Snapshot, error)` and trust callers: errors get dropped, and partial results need a state anyway.
- A boolean `Complete`: also safe at zero, but cannot say why coverage is missing.

## Consequences
Implemented by spec 002 T01. Touches `listener`, `apacheconf`, `diagnose`, `fixtures` and tests. Fixture output must stay byte-identical, which the existing goldens check.
