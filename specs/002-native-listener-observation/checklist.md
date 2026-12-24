# Checklist — spec 002

## Design-only baseline (before T01 code)
| # | Check | Status |
|---|---|---|
| 1 | F-009, F-010, F-011 reproduced against the merged code | PASS |
| 2 | Every requirement has a task | PASS |
| 3 | All 20 scenarios have preconditions, environment, setup, ground truth, classification, exit, side effects, evidence, cleanup, platforms | PASS |
| 4 | Exit codes agree with spec 001 §8 | PASS |
| 5 | Dependency graph has no cycle | PASS |
| 6 | No product code, workflow, dependency or `go.mod` change | PASS |
| 7 | No digest without a named source; missing ones marked PENDING | PASS |
| 8 | Links, whitespace, private-content and secret scan | PASS |
| 9 | Owner review | Direction accepted 2026-12-24, with the clauses listed in `decision-log.md` still proposed |

## Implementation (only 20, 21 and 33 belong to T01, all PASS locally; the rest NOT STARTED)
| # | Check | Requirements |
|---|---|---|
| 20 | Zero input, snapshot and configuration each exit 3; a hidden owner on an unrelated port changes nothing; missing identities and unlisted enum values stay unknown | N01–N08 |
| 21 | Fixture output byte-identical to the current goldens | N31 |
| 33 | Malformed, padded, blank and mixed identities give an unknown owner, leave no text in the result and hide no other conflict | N07 |
| 22 | Path-form table, link and junction escapes | N10–N13 |
| 23 | Include, limit, cycle, section and change tests; 90 s fuzz per decoder and resolver | N14–N20 N26 |
| 24 | Owner matrix on Linux and Windows, as a normal user | N21–N25 |
| 25 | v2 keys, types and enums exact; canaries absent | N32–N34 N36 |
| 26 | RO check on every L2 and L3 run | N35 |
| 27 | Import allowlist extended per package | N37 |
| 28 | Interrupted run prints no complete result | N38 |
| 29 | Both modes or none: exit 2, nothing inspected | N30 |
| 31 | Confinement cases beyond `os.Root`: mount, pipe, device, network location, swapped file | N27 |
| 32 | Every bound at its value and one beyond, giving exit 3 | N28 |
| 30 | Compatibility matrix changed only with recorded evidence and a human reviewer | §9 |
