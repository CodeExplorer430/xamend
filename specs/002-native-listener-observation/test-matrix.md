# Native test matrix — spec 002

Status: specification only, except the pure-model part of NAT-017 (zero, contradictory and unlisted values), which exists as L1 tests since T01. No provider, buffer or native test has been written or run.

## Levels
| Level | What runs | Proves | Does not prove |
|---|---|---|---|
| L1 | Pure tests on synthetic bytes and folders, any OS | Rules, decoders, limits | That the operating system behaves so |
| L2 | The Xamend binary against a **synthetic installation** on a real OS | The provider works on that OS image | Anything about XAMPP |
| L3 | The binary against one cataloged XAMPP distribution | That distribution, layout and OS image | Other releases; Windows 11 from a Server runner |
| L4 | L2 and L3 on a Windows 11 desktop, as a standard user | Windows 11, that build | Other editions |

A synthetic installation is a temporary folder with the layout's marker files, a small configuration, and a stand-in listener program built by the harness from Go test code and placed at Apache's position. It contains no XAMPP file.

## Harness and Xamend are separate
| | Harness | Xamend |
|---|---|---|
| Rights | May create users, use `sudo` or an administrator account, on a disposable machine only | Runs as a normal user, except where the hosted Windows image offers only an administrator |
| May | Create folders, start and stop its own listeners, change its own files | Read, and write to standard output and error |
| Must not | Touch anything it did not create; bind outside loopback; use ports below 1024 | Write files, start programs, open sockets, elevate |
| Ground truth | From its own setup, cross-checked with the system's tool (`ss -ltnp`, `Get-NetTCPConnection`, `lsof`) | Never used as its own proof |

Ports come from the harness: it reserves a free loopback port and writes that into the configuration. Runner images ship stopped Apache and nginx services; the harness checks that nothing unexpected is listening and reports `BLOCKED` if it is.

## Shared terms
- **Tree T**: one temporary folder per test, owned by the harness.
- **RO check**: hash, size, mode and modification time of every file in T, before and after, identical. Allowed side effect: access times. Prohibited: any other change, child processes, sockets, files outside T.
- **Evidence E**: command, exit code, sanitized output, ground-truth record, OS image, Go version, commit. Kept as a job log, with the T path replaced.
- **Cleanup C**: stop the harness's own processes by handle, remove T, check that the port is free. Runs on success, failure and interruption; on hosted runners the machine is also discarded.
- Exit 3 rows also require that no `NO-OVERLAP` finding appears.

## Scenarios: setup and expected result
Environment is L1, L2, L3 as given; the harness owns every listener unless stated. Finding names omit the `XA-APACHE-` prefix.

| ID | Preconditions | Levels | Setup | Independent ground truth | Expected classification | Exit |
|---|---|---|---|---|---|---|
| NAT-001 valid installation | Layout complete, configuration readable | L1 L2 L3 | T with `Listen 127.0.0.1:P`, `<Directory>` blocks and one include. L3: the unpacked distribution | Harness knows T; P is free | Configuration and listeners complete; NO-OVERLAP. L3: record the actual result against a hand-read configuration | 0 (L3: 0 or 3, decided beforehand from that reading) |
| NAT-002 missing root | The path does not exist | L1 L2 | `--root` names an absent folder | Harness checked its absence | Usage error; no report; listener table not read | 2 |
| NAT-003 invalid directory | Folder exists without the layout; also a file, and markers that are folders | L1 L2 | Empty folder, plain file, half layout | Harness built it | Usage error; no report | 2 |
| NAT-004 spaces in path | As NAT-001 | L1 L2 L3 | T named `My XAMPP copy` | As NAT-001 | Same as NAT-001 | 0 |
| NAT-005 Unicode path | As NAT-001 | L1 L2 | T named with accented, Cyrillic and CJK characters; one name in decomposed form | As NAT-001 | Same as NAT-001; the name appears nowhere | 0 |
| NAT-006 selected Apache listening | Its owner is visible to the caller | L1 L2 L3 | Stand-in at Apache's position listens on P as the same user | PID and program from the harness and the system tool | LISTEN-SELF | 0 |
| NAT-007 Apache stopped | P free, other ports in use | L1 L2 L3 | As NAT-001 with a listener on another port | System tool shows no P | NO-OVERLAP; the other port is not mentioned | 0 |
| NAT-008 foreign conflict | Owner visible | L1 L2 L3 | A harness program **outside** T listens on P. Never stop a real service to create this | As NAT-006 | LISTEN-FOREIGN, fixed label | 1 |
| NAT-009 other installation | Two trees, both valid | L1 L2 | The stand-in of tree 2 listens on P; tree 1 is selected | As NAT-006 | LISTEN-OTHER-INSTALL, no path | 1 |
| NAT-010 insufficient visibility | Listener owned by another account, Xamend unprivileged | L1 L2 L4 | Linux: harness starts it as root. Windows: harness runs Xamend as a new standard user while the listener runs as administrator or service | System tool run with rights shows the owner | OWNER-UNKNOWN; listeners still complete. On Windows the visible/hidden outcome is **recorded, not assumed** (U11) | 3 if hidden |
| NAT-011 unreadable configuration | Caller is not root or administrator | L1 L2 | Read permission removed from an include, then from the main file | Harness reads the permission back | CONFIG-INCOMPLETE, reason `permission`; findings from readable files kept | 3 |
| NAT-012 missing include | Include target absent | L1 L2 | `Include` to an absent file; the same with `IncludeOptional` | Harness checked its absence | CONFIG-INCOMPLETE, `not-found`; the optional variant gives no issue | 3; optional 0 |
| NAT-013 recursive includes | Files include each other | L1 L2 | Self-include, a loop of two, and depth 9 | Harness built it | CONFIG-INCOMPLETE, `include-cycle` or `limit`; ends within the time limit; known `Listen` kept | 3 |
| NAT-014 IPv4/IPv6 ambiguity | Synthetic listener data only | L1 | Configured `127.0.0.1:P`; observed `[::]:P`, once dual-stack and once IPv6-only | Script both underlying modes with identical observable metadata | DUALSTACK-UNKNOWN in both cases | 3 |
| NAT-015 link escape | OS lets the harness create links | L1 L2 | Symlink, and on Windows a junction, from T to a canary file outside; also `..` and an absolute include | Canary has a unique string and a `Listen` on another port | CONFIG-INCOMPLETE, `include-outside-root`; canary text and port absent | 3 |
| NAT-016 identity change | Provider can be paused by the test between reads | L1 L2 | L1: scripted sequence of observations with a reused PID. L2: listener restarted during the pause | Harness has both start times | OWNER-UNKNOWN or `changed`; never the earlier owner | 3 |
| NAT-017 failed acquisition | None | L1 | Zero input, zero snapshot, zero configuration, port 0, out-of-range state, failure of one family, failure of both, short and oversized buffers | Constructed values | SNAPSHOT-INCOMPLETE or CONFIG-INCOMPLETE; valid observations kept. One family failed: partial; both failed with nothing usable: unavailable | 3 |
| NAT-018 redaction | Canaries in the folder name, user-like name, program name, arguments, environment, comments, `Define` values, include names | L1 L2 | One tree with all canaries, run for exits 0, 1, 2 and 3, text and JSON | List of canaries | None appears on standard output or error; every JSON key and enum is on the allowlist | as the case |
| NAT-019 immutability | None | L2 L3 | RO check around NAT-001, 006, 008 and 011; file-system watch on Linux | Hashes taken by the harness | As the wrapped case; RO check identical | as the case |
| NAT-020 determinism | Same observations | L1 L2 | L1: shuffled listener, process and directory order. L2: two runs without a change between | Byte comparison | Identical bytes | as the case |

## Scenarios: side effects, evidence, cleanup, platforms
Applicability: W Windows, U Ubuntu 24.04, M macOS (only after its ADR). "RO" means the RO check applies in full.

| ID | Harness side effects allowed | Xamend | Evidence beyond E | Cleanup | Platforms |
|---|---|---|---|---|---|
| NAT-001 | Create T | RO | Hand-read list of `Listen` lines | C | W U M |
| NAT-002 | None | RO | Empty standard output | none needed | W U M |
| NAT-003 | Create T | RO | Empty standard output | C | W U M |
| NAT-004 | Create T | RO | — | C | W U M |
| NAT-005 | Create T | RO | Output is plain ASCII | C | W U M (macOS may normalize names) |
| NAT-006 | T, one loopback listener | RO | Ground-truth owner | C | W U M |
| NAT-007 | T, one loopback listener | RO | Ground-truth table | C | W U M |
| NAT-008 | T, one loopback listener | RO; listener still running afterwards | Ground-truth owner | C | W U M |
| NAT-009 | Two trees, one listener | RO on both | Ground-truth owner | C for both | W U M |
| NAT-010 | One listener under another account; on Windows one temporary standard user | RO; no elevation prompt or attempt | Account of both sides | C, plus removal of that user | W U M |
| NAT-011 | Permission change inside T | RO | Permission listing | C after restoring permissions | W U M |
| NAT-012 | Create T | RO | — | C | W U M |
| NAT-013 | Create T | RO | Duration | C | W U M |
| NAT-014 | Synthetic snapshots only | no host access | Both modeled modes | none needed | all, L1 only |
| NAT-015 | T, links, one canary file outside T | RO; canary access time unchanged where the OS records it | Link type | C, links before targets | W (junction and symlink) U M (symlink) |
| NAT-016 | T, listener restarted | RO | Both start times | C | W U M |
| NAT-017 | None | no host access | — | none needed | all, L1 only |
| NAT-018 | T, one listener with canary arguments | RO | Search result per canary | C | W U M |
| NAT-019 | As the wrapped case | RO | Both hash lists | C | W U M |
| NAT-020 | As the wrapped case | RO | Both outputs | C | W U M |

NAT-006, 008 and 009 expect an identified owner. At L2 and above that depends on U15: if a normal user cannot account for every holder of a socket, the honest result is OWNER-UNKNOWN, exit 3. The expected value is fixed after U15 is settled and before the test is written.

NAT-014 tests the classification rule only. A wildcard bind violates the loopback-only harness policy, and a hosted runner is no exception. Native wildcard behavior remains unverified pending a separately reviewed isolated lab design.

## Extra L1 cases
Path forms (relative, `\\server\share`, `\\?\`, drive-relative, trailing dots, `NUL`), `--root` with `--fixture`, `ServerRoot` pointing elsewhere (an unpacked ZIP that was moved), section bodies with and without a relevant directive, `Define` expansion, joined lines, each limit at its value and one beyond, fuzzing of both decoders and of the include resolver.

## Reading a result
`PASS`, `FAIL`, `BLOCKED` (environment could not provide the precondition), `SKIPPED` (not applicable to this platform), `NOT VERIFIED`. Provisioning failure is `BLOCKED`. Only `PASS` counts as evidence, and only at its level.
