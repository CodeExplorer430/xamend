# Spec 001 — Apache listener diagnosis (B0 walking skeleton)

Status: **ACCEPTED** by the owner on 2026-12-24 for its synthetic-only scope (r2). Merged as `6f006d1`; see `handoff.md`.
Owner: project owner (see LICENSE holder). Author: AI-assisted draft. Revision: r2 (2026-12-24).

## 1. Problem and purpose
A student sees "Apache shutdown unexpectedly". They need to know which installation is involved, what evidence suggests, whether they can act without admin rights, and what comes next. Maintainers may intentionally run another web server beside an old PHP stack, so a listener must never be presumed disposable.

B0 proves one end-to-end, read-only, offline slice: Apache `Listen` text + typed listener observations → findings → text/JSON. Data is **synthetic and embedded**. B0 says nothing about any real XAMPP release.

## 2. Goals / non-goals
Goals: deterministic engine, accessible CLI, stable versioned JSON, explicit unknowns, honest labelling.
Non-goals (B0): live host inspection, adapters, repair/apply, Include resolution, virtual hosts, MariaDB/Tomcat/PHP, GUI, telemetry, daemon, database, Docker, runtime AI, publishing.

## 3. Actors
Student (reads text), maintainer (reads text/JSON), future GUI/adapter (consumes the same findings), contributor (extends rules). No authentication; no multi-user state.

## 4. Requirements
| ID | Requirement | Pri |
|---|---|---|
| R01 | CLI `xamend doctor --fixture <id> [--format text\|json]`. Only embedded IDs accepted. Missing flag, unknown ID, bad format, extra args, unknown command → usage on stderr, exit 2. No live fallback; no `apply` command. | P0 |
| R02 | Bounded parser for a documented `Listen` subset: `<port>`, `<ipv4>:<port>`, `[<ipv6>]:<port>`; blank lines, whole-line `#` comments, spaces/tabs, CRLF. Port 1–65535; addresses validated. Limits: 64 KiB input, 1024 B/line, 256 directives, 64 listeners. | P0 |
| R03 | Unsupported or unresolvable constructs (`Include*`, `${VAR}`, `<…>` sections, `Define/Use`, `*:port`, hostnames, protocol argument, extra tokens, `\` line continuations, quoted or non-ASCII directive names) and invalid syntax or exceeded limits are recorded as typed issues and make coverage **incomplete**; they are never silently dropped. A config with no `Listen` is incomplete. | P0 |
| R04 | Listener observation model: snapshot completeness (Complete/Partial/Unavailable), family, address, port, owner. Owner identity requires an explicit attestation (XAMPP install ref, or non-XAMPP service label). Process name and PID alone never establish identity. | P0 |
| R05 | Rules produce stable-coded findings: `XA-APACHE-LISTEN-FOREIGN`, `-LISTEN-OTHER-INSTALL`, `-LISTEN-SELF`, `-LISTEN-DUPLICATE`, `-NO-OVERLAP`, `-OWNER-UNKNOWN`, `-DUALSTACK-UNKNOWN`, `-CONFIG-INCOMPLETE`, `-SNAPSHOT-INCOMPLETE`. No diagnosis from port number alone. | P0 |
| R06 | Overlap semantics (§6). Unknown dual-stack/wildcard behaviour is **Unknown**, never assumed clear or conflicting. | P0 |
| R07 | Never assert a proven startup cause from a snapshot. Wording is "potential contention". Never recommend stopping the other service; foreign and other-install services are preserved. | P0 |
| R08 | JSON envelope `xamend.doctor/v1` (§7). Valid JSON mode writes exactly one JSON document to stdout; diagnostics go to stderr. `simulated=true` and `changesMade=false` always. | P0 |
| R09 | Text output: concise English, plain ASCII labels (`[ERROR]`, `[WARN]`, `[INFO]`), no ANSI/colour reliance, always states data is simulated, states what remains unknown, gives one practical next step. | P0 |
| R10 | Exit contract (§8). Precedence 4 > 3 > 1 > 0; incomplete evidence keeps known findings. | P0 |
| R11 | Determinism: findings ordered by severity rank (error, warning, info), then code, then configured endpoint, observed endpoint, detail and owner label; independent of input listener order. | P1 |
| R12 | Layering: `diagnose` is pure and does not import `fixtures` or scenario IDs; no scenario-name branching. | P0 |
| R13 | Privacy: output contains no raw log/config lines, local paths, usernames, command lines, process names, PIDs or untrusted input echoed raw. Synthetic canary strings in fixtures never appear in output. | P0 |
| R14 | Safety: the command makes no network, socket, host-inspection, executable-discovery or application-write calls. Verified in a clean temp working directory (filesystem observation only; not a full side-effect audit). | P0 |
| R15 | Robustness: no panic on zero/overflow/malformed IPv6/long line/mixed partial evidence/traversal strings/control characters; bounded fuzz seeds for the parser. Internal failure → exit 4, sanitized. | P0 |
| R16 | Reproducible build: stdlib only, language minimum `go 1.22`, supported trusted toolchain (ADR-0001), `-trimpath`, `CGO_ENABLED=0`; no `go.sum`. | P1 |
| R17 | Public materials: README with captured example and limits, compatibility matrix with unverified-by-default states, SECURITY.md, contribution guide, issue template, least-privilege CI workflow. | P1 |
| R18 | Independence/legal: existing MIT license preserved; no implied Apache Friends endorsement; no vendor software, logos, configs or logs. | P0 |

**Amendment, 2026-12-24 (spec 002 T01, ADR-0005).** The text above is the accepted B0 wording. R04's completeness gains two states: *unknown*, which is the zero value, and *invalid*; every state except *complete* needs a reason. R03's configuration carries the same state. A missing, malformed or ambiguous identity gives an unknown owner. Fixture results, output, finding codes and exit codes do not change.

## 5. Fixtures (synthetic scenarios → expected result)
| ID | Config `Listen` | Snapshot | Expected | Exit |
|---|---|---|---|---|
| apache-foreign | 127.0.0.1:80 | complete; 127.0.0.1:80 attested non-XAMPP service | LISTEN-FOREIGN (error) | 1 |
| apache-self | 127.0.0.1:80 | complete; same endpoint attested selected install | LISTEN-SELF (info) | 0 |
| apache-other-install | 127.0.0.1:80 | complete; attested other XAMPP install | LISTEN-OTHER-INSTALL (error) | 1 |
| apache-clear | 127.0.0.1:80 | complete, empty | NO-OVERLAP (info) | 0 |
| apache-distinct | 127.0.0.1:80 | complete; 127.0.0.2:80 foreign | NO-OVERLAP (info) | 0 |
| apache-duplicate | 127.0.0.1:80 ×2 | complete, empty | LISTEN-DUPLICATE (error) | 1 |
| apache-unknown | 127.0.0.1:80 | partial; owner hidden at 127.0.0.1:80 | OWNER-UNKNOWN + SNAPSHOT-INCOMPLETE (warn) | 3 |
| apache-dual | [::]:80 | complete; 127.0.0.1:80 foreign | DUALSTACK-UNKNOWN (warn) | 3 |
| apache-include | 127.0.0.1:80 + `Include` | complete, empty | CONFIG-INCOMPLETE (warn) | 3 |

## 6. Overlap rules (config endpoint vs observed endpoint, same port required)
Config forms: bare port = any-family wildcard (conservative); `0.0.0.0` / `[::]` per-family wildcards; explicit address. Observed endpoints always carry explicit family (IPv4-mapped IPv6 is unmapped).
- Different port → No.
- Bare port → Yes for any same-port observation (conservative: Apache may bind dual-stack).
- IPv4 specific: equal or IPv4 wildcard → Yes; other IPv4 → No; IPv6 wildcard → **Unknown**; IPv6 specific → No.
- IPv4 wildcard: any IPv4 → Yes; IPv6 wildcard → **Unknown**; IPv6 specific → No.
- IPv6 specific: equal or IPv6 wildcard → Yes; other IPv6 → No; IPv4 → No.
- IPv6 wildcard: any IPv6 → Yes; any IPv4 → **Unknown**.
Duplicate = two config directives with identical family+address+port (after normalization). Other intra-config overlaps (e.g. wildcard + specific) are not analysed in B0 (limit).

## 7. JSON envelope `xamend.doctor/v1`
```
schema, simulated, changesMade,
scenario{id,source:"embedded-synthetic"}, component{name,label,capability:"b0-synthetic-prototype"},
coverage{status:"complete|incomplete", unknowns[{code,detail}]},
result{exitCode,status},
findings[{code,severity,summary,evidence[],explanation,nextStep}]
```
Keys and array order are deterministic. Adding fields is compatible within v1; removing/renaming requires v2.

## 8. Exit contract
0 complete modeled check, no error-severity finding · 1 error-severity finding, coverage complete · 2 invalid invocation / unknown fixture · 3 incomplete evidence or unsupported config (known findings retained) · 4 internal failure, including a report that could not be written (sanitized). These are the codes of the **compiled executable**; `go run` replaces every nonzero code with its own exit code 1.

## 9. Negative and abuse paths
Traversal strings, control characters, very long arguments, repeated flags, `--fixture=` empty, unknown `--format`, secret-looking text in fixture comments, oversized/garbled config, hostile unicode. Expected: exit 2/3, no panic, no echo of raw input.

## 10. Accessibility (CLI)
Information never conveyed by colour; severity as text label; sentences not tables-only; stable ordering; no cursor control; screen-reader-friendly line structure. GUI accessibility (WCAG 2.2 AA target) N/A for B0, tracked for later.

## 11. Unresolved items
U1 Fresh-session verification of `CLAUDE.md` import (human). U2 First hosted CI run (recorded on the pull request, not here). U3 closed: GitHub private vulnerability reporting seen enabled on 2026-12-24. U4 Real-platform behaviour of `Listen` forms (future adapters). U5 Whether bare-port conservatism should become per-platform.

## 12. Acceptance
Every R-row maps to a task and test in `tasks.md`; all 9 fixtures meet §5 via the compiled binary; local checks listed in `checklist.md` pass with zero warnings; reviewer is the human owner (not this agent).
