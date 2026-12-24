# Spec 002 — Native listener observation (B1)

Status: **DIRECTION ACCEPTED** by the owner on 2026-12-24; only task T01 (N01–N08) is authorized; it is implemented and awaits owner review. Everything else is a proposal, and accepting T01 does not accept B1. Revision: r3 (2026-12-24, corrective review of T01).

## 1. Problem and purpose
B0 proves the rules on embedded data. A real user has a real installation. B1 lets them point Xamend at **one XAMPP folder they choose** and get the same kind of answer from read-only observations of that folder's Apache configuration and of the computer's TCP listeners.

A wrong all-clear is worse than "I could not tell". Every design choice below prefers the second.

## 2. Goals / non-goals
Goals: explicit selection, bounded reads, fail-closed evidence, honest ownership, private output, the same pure rule engine, unchanged fixture mode.

Order of targets: Windows first, Ubuntu 24.04 second, native macOS later under its own ADR. Legacy releases and macOS VM bundles are tracked separately in `docs/compatibility.md`.

Non-goals: finding installations automatically, disk scans, elevation, repair, service control, credentials, reading logs or databases, MariaDB/Tomcat/PHP diagnosis, running Apache or any vendor program, telemetry, daemon, runtime AI, network access.

## 3. Source-level findings from the B0 review
Each was reproduced against `6f006d1` with throwaway tests that were not added to the repository.

| ID | Verdict | Evidence | Requirements |
|---|---|---|---|
| F-009 zero-value completeness | **Confirmed, wider than reported** | A completely empty `diagnose.Input{}` returns complete, `clear` (exit 0) with no findings, because a zero `Config` has no issues either. A zero `Snapshot` with a valid config returns `NO-OVERLAP`. A zero listener entry (port 0) is ignored silently. `Completeness(9).String()` panics. | N01–N05 |
| F-010 configuration resolution | **Confirmed** | `Listen 80` followed by one ordinary `<Directory>` block gives two `section` issues, so an ordinary Apache configuration always exits 3. | N14–N20 |
| F-011 privacy and provenance | **Confirmed** | `report.Clean` returns `C:\Users\…\httpd.exe -D X` and `/home/… SECRET=abc` unchanged. `simulated: true`, the `scenario` object and "Complete simulated snapshot" are fixed text that would be false for native data. | N30–N34 |
| F-012 filesystem confinement | **Accepted as a design gap** | `os.Root` documents that it does not stop crossing file-system boundaries, Linux bind mounts, `/proc` files or Unix devices. | N27, future task |
| F-013 missing selected identity | **Confirmed** | `Owner.Classify("")` returns `other-install` for any attested XAMPP listener, because the strings differ. A review of the first fix (`5048584`) found it covered the empty string only: two blank references compared equal and gave `selected`, and an attestation naming both an installation and a service was accepted. | N07 |
| F-014 enum handling | **Confirmed** | `String()` of `Completeness`, `OwnerClass`, `Overlap` and `Severity` panics on a value outside the list. | N08 |
| F-015 observation volume | **Accepted as a design gap** | No bound exists for listeners, buffers, lookups, retries, findings or report size. | N28, future task |

F-009 to F-011, F-013 and F-014 are not reachable in B0: only embedded fixtures exist, and each sets its state and identity explicitly.

## 4. Requirements
### Observation model (ADR-0005)
| ID | Requirement | Pri |
|---|---|---|
| N01 | Coverage state is one of `Unknown` (the zero value), `Complete`, `Partial`, `Unavailable`, `Invalid`. | P0 |
| N02 | Only an explicit `Complete` with no reason attached counts as full coverage. Every other state adds an unknown and forbids an all-clear. | P0 |
| N03 | Listener table and configuration each carry their own state. A zero value of either, or of the whole input, gives incomplete, exit 3. | P0 |
| N04 | A state other than `Complete` carries at least one reason from a closed list (for configuration, the typed issues of the parser): `not-acquired`, `permission`, `not-found`, `truncated`, `changed`, `error`, `unsupported`, `malformed`. Unrecognized values are treated as `Invalid`, and printing them never panics. | P0 |
| N05 | A malformed observation (port 0, no address) makes the snapshot `Invalid`. It is never dropped silently. Valid observations beside it are kept. The same holds for contradictions: `Complete` with a reason, `Partial` or `Unavailable` without one, entries in a snapshot that is `Unknown` or `Unavailable`. A configured bare port (`Listen 80`) is valid. | P0 |
| N06 | Owner visibility is separate from listener coverage. A complete table with a hidden owner is complete; the hidden owner matters only where it overlaps. | P0 |
| N07 | Without the identity of the selected installation, or of the attested one, a XAMPP listener has an Unknown owner. Independently attested non-XAMPP ownership is kept. Installation references are nonempty internal ASCII tokens using letters, digits, dot, underscore and hyphen. Synthetic service labels also allow interior spaces. Reject ambiguous fields (both reference and label) or malformed tokens as unknown ownership without trimming. This does not affect unrelated endpoints or authorize raw native labels. | P0 |
| N08 | An enum value outside its list never panics and never counts as a valid, better or harmless one. The CLI's panic recovery is not input validation. | P0 |

### Selection and configuration
| ID | Requirement | Pri |
|---|---|---|
| N10 | `--root` takes one absolute local path. Relative, empty, over-long and control-character values, network (`\\server\…`) and device (`\\?\`, `\\.\`) paths are usage errors, rejected **before** any file access. A link on the way to the root that points to a network path is rejected before it is opened. | P0 |
| N11 | The root must match a known layout: marker files present as regular files. Layouts: `windows` (`apache\conf\httpd.conf`, `apache\bin\httpd.exe`) and `linux` (`etc/httpd.conf`, `bin/httpd`). Marker files are checked, never executed. | P0 |
| N12 | All configuration reads stay inside the root, including through `..`, symlinks, junctions and other reparse points. Anything resolving outside is not opened and is recorded as `include-outside-root`. | P0 |
| N13 | Only regular files are read. Pipes, devices and directories in their place are recorded, and never block the program. | P0 |
| N14 | `Include` and `IncludeOptional` are resolved relative to `ServerRoot`, which must match the layout-specific Apache server directory inside or equal to the selected installation root; otherwise `serverroot-mismatch`. Absolute paths are followed only if they map inside the root. A missing `Include` target or an `Include` pattern without a match is an issue; for `IncludeOptional` it is not. A directory target is not walked: it is an issue. | P0 |
| N15 | Patterns allow `*` and `?` in the last path element only, matched in byte order. Any other pattern is `include-pattern`. | P1 |
| N16 | Limits, counted over the whole configuration: 64 files, depth 8, 1 MiB total, 256 KiB per file, 8192 bytes per line, 20 000 directives, 64 `Listen`, 256 directory entries per pattern. Reaching a limit stops that work, records `limit`, and keeps what was found. A file already open on the include chain is `include-cycle`. | P0 |
| N17 | A section or conditional is harmless when its body holds no `Listen`, `Include*`, `ServerRoot`, `Define`, `UnDefine`, `Use` or `Macro`, at any depth. Otherwise it is an issue and its directives are not counted as active. B1 evaluates no condition. | P0 |
| N18 | `Define NAME value` outside sections is honoured, and `${NAME}` is expanded in `ServerRoot`, `Include*` and `Listen`. An undefined name is `variable`: Apache would fall back to the environment, which Xamend never reads. | P1 |
| N19 | Lines ending in `\` are joined as Apache does, within the line limit. One protocol argument (`Listen 443 https`) is accepted. `Listen *:port` is treated like a bare port. These extensions apply to native mode; the fixture grammar stays as documented. | P1 |
| N20 | Every file read is checked again after the listener table is taken (identity, size, modification time). A difference gives reason `changed`. One retry is allowed, then the run ends as incomplete. | P0 |

### Host observation (ADR-0006)
| ID | Requirement | Pri |
|---|---|---|
| N21 | One listener snapshot covers IPv4 and IPv6. If exactly one family fails, the snapshot is `Partial` and the other family's results are kept. If both fail without usable observations, the snapshot is `Unavailable` with explicit reasons. A successful empty table remains distinct. | P0 |
| N22 | Owner attestation compares **file identity**, not names. *Selected*: the image is the same file as the root's own Apache program. *Other install*: the image sits at the Apache position of another recognized XAMPP layout. *Foreign*: the image is readable and neither applies, and it is outside the selected root. Everything else is *Unknown*, including a different program inside the selected root. | P0 |
| N23 | A process is identified by PID plus start time, read before and after its image. The listener table is read again at the end. A mismatch makes that owner Unknown, never the previous owner. | P0 |
| N24 | Where several processes hold one socket, all holders must be accounted for and agree. Incomplete visibility or disagreement gives Unknown. | P0 |
| N25 | No elevation, no privilege is enabled, no process memory, environment or command line is read, no child process is started, no socket is opened. | P0 |
| N26 | Bounds: 65 536 table rows, 65 536 processes, 10 s per run. Reaching one gives `truncated`. | P1 |
| N27 | Confinement beyond `os.Root` (F-012). Supported locations are local fixed disks; network, removable and virtual file systems are refused or reported as `unsupported`. A mount point or bind mount below the root is not crossed. Files are opened without blocking, checked to be regular **on the open handle**, and identified by device and file number (volume and file index on Windows), before and after reading. What a platform cannot detect is listed as a limit, not assumed safe. | P0 |
| N28 | Volume (F-015). Listener rows, buffer sizes, process lookups, retries, configured × observed comparisons, findings and report bytes each have a fixed bound chosen with the task that needs it. Reaching any bound means `truncated`: incomplete, exit 3, known findings kept and the cut stated. | P0 |

### CLI, report and safety
| ID | Requirement | Pri |
|---|---|---|
| N30 | `xamend doctor --root <dir> [--format text\|json]`. `--root` and `--fixture` are mutually exclusive; both or neither is exit 2. No default root, no environment variable, no fallback to inspection. | P0 |
| N31 | Fixture mode output stays byte-identical, schema `xamend.doctor/v1`. | P0 |
| N32 | Native mode uses `xamend.doctor/v2` (§6, ADR-0007) and always `simulated=false`, `changesMade=false`. | P0 |
| N33 | Report values come from typed, allowlisted fields: enums, endpoints, integers. There is no field for a path, file name, user, process name, PID, command line, environment value or raw configuration text. Errors from the system are mapped to a reason; their text is discarded. | P0 |
| N34 | The rendered wording matches provenance: "simulated" only for fixtures; native text says the data was read from this computer. | P0 |
| N35 | Xamend writes nothing: no file, registry, service or setting. Files keep content, size, mode and modification time. Access times may change; that is the operating system's doing. | P0 |
| N36 | The same observations give the same bytes. No timestamp, host name or random value in the report. | P0 |
| N37 | `diagnose` stays pure and never imports acquisition packages. The import allowlist test grows per package; `os` and `syscall` are allowed only in acquisition packages. | P0 |
| N38 | Interrupting or timing out leaves nothing behind and never prints a complete result. | P1 |

## 5. Exit contract
Spec 001 §8 is unchanged: 0 clear, 1 finding with complete coverage, 2 invalid use, 3 incomplete, 4 internal failure. Native cases:

| Situation | Exit | Standard output |
|---|---|---|
| Root missing, not a directory, unrecognized layout, or a rejected path form | 2 | empty |
| Both or neither of `--root` and `--fixture` | 2 | empty |
| Root exists but may not be read, so its layout cannot be judged | 3 | report, configuration `Unavailable`, reason `permission` |
| Known finding plus any gap in coverage | 3 | report with the finding kept |
| Platform without a provider (macOS in this spec) | 3 | report, listeners `Unavailable`, reason `unsupported` |

For exit 2 the listener table is not read at all. The message on standard error names the problem class, never the path.

## 6. Report `xamend.doctor/v2`
```
schema:"xamend.doctor/v2", simulated:false, changesMade:false,
source{mode:"native", platform:"windows|linux|macos", layout:"windows|linux|unknown"},
component{name,label,capability:"b1-native-observation"},
observations{
  configuration{state, reasons[]},
  listeners{state, reasons[]}},
coverage{status, unknowns[{code, count}]},
result{exitCode, status},
findings[{code, severity,
  configured{endpoint, locations[{file:"main"|"include-<n>", line}]},
  observed{endpoint, owner:"selected|other-install|foreign|unknown"},
  summary, evidence[], explanation, nextStep}]
```
`state` is `complete`, `partial`, `unavailable`, `invalid` or `unknown`. `include-<n>` numbers files in the order they are first included, so no file name is shown. `configured` and `observed` are omitted where a finding has none. Prose is fixed templates filled only from the typed fields. Finding codes are those of spec 001.

Endpoints are shown because the diagnosis is meaningless without them. A configured LAN address is therefore visible; the README must say so.

## 7. Limits the user will meet
- **Linux:** the vendor documents starting XAMPP with `sudo`. A normal user can see the listener but not which program owns it, so the usual answer while Apache runs is OWNER-UNKNOWN, exit 3. N24 may extend this to listeners the user does own (U15). Xamend will not ask for elevation.
- **Windows:** Microsoft's page for the listener table names no required privilege, so a normal user is expected to get PIDs. Whether a normal user can read the program behind a *service* is not settled by the documentation found; it is test NAT-010. Listeners owned by Windows itself (for example IIS through `http.sys`) stay Unknown.
- **`[::]` listeners:** the listener tables do not say whether IPv4 is also covered, so DUALSTACK-UNKNOWN remains.
- **Running versus configured:** Apache may have started earlier with other settings or options. Xamend compares the files on disk now.
- **Containers and WSL:** only listeners visible in the current network namespace or Windows host are seen; a proxy process appears as the owner.

## 8. Unresolved items
| ID | Question | Settled by |
|---|---|---|
| U10 | Do stock configurations resolve fully? If `Listen` or `Include` lines sit inside `<IfModule>`/`<IfDefine>`, stock installs exit 3 and condition evaluation becomes the next need | Reading a stock configuration in the lab |
| U11 | Process visibility for a standard Windows user | NAT-010 on Windows |
| U12 | Real markers and `httpd` position on Linux; only `/opt/lampp/etc/httpd.conf` is confirmed by the vendor FAQ | Lab |
| U13 | macOS method: cgo, a library, or a fixed system tool | Separate ADR |
| U14 | Whether symlinks inside a stock Linux install are absolute; those are treated as leaving the root | Lab |
| U15 | Can a normal user show that *every* holder of a socket is accounted for (N24)? On Linux the descriptors of other accounts' processes are unreadable; a Windows table row names one PID. If not, SELF, FOREIGN and OTHER-INSTALL become OWNER-UNKNOWN there | Design review of T05 and T06, before NAT-006, 008 and 009 are written |

## 9. Acceptance
Every N-row maps to a task in `tasks.md` and a check. `test-matrix.md` passes at the level each platform claims. Fixture mode is byte-identical. The threat-model revision is accepted. The reviewer is the human owner.
