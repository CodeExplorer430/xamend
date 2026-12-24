# Plan — spec 002

## Architecture
```
                 --fixture <id>                       --root <dir>
                       |                                   |
internal/fixtures  (unchanged)          internal/install   validate path, open root, match layout
        |                                   |                    |
        |                        internal/confsource      internal/hostobs
        |                        bounded files, includes   listener table, owner evidence
        |                                   |              hostobs_windows / _linux / _other
        |                                   |                    |
        +------------- apacheconf.Config + listener.Snapshot ----+
                                    |
                          internal/diagnose   (pure, unchanged rules)
                                    |
                          internal/report     v1 for fixtures, v2 for native
                                    |
                              internal/cli
```

| Package | Owns | May import from the host side | Never |
|---|---|---|---|
| `install` | path rules, layout match, opaque `InstallRef`, Apache file identity | `os` | config parsing, processes |
| `confsource` | include resolution, limits, change check; calls `apacheconf` for lines | `io/fs` through the opened root | open anything by plain path |
| `hostobs` | listener table, process identity, attestation | `os`, `syscall`; `unsafe` in one Windows file | config, reporting |
| `diagnose`, `report`, `listener`, `apacheconf` | as today | nothing | host access |

Three new packages, each with a reason to be alone: they have different privileges, different tests, and one of them is per-platform. There is no plugin system and no provider interface registered at run time: a build-tagged function is enough. Discovery of installations is left out, because the user names the root.

`cli` gets one variable for the native pipeline, in the same way as `analyze` today, so tests can inject observations.

### Order of one native run
1. Check the arguments, then the path form. Failure: exit 2, nothing read.
2. Open the root, match the layout, take the identity of the Apache program.
3. Resolve the configuration; remember identity, size and time of each file.
4. Read the listener table, then owner evidence only for sockets whose port is configured.
5. Read the table again, re-check process start times and configuration files. Retry once if something changed.
6. Normalize, diagnose, report.

Step 4 limits what Xamend learns: programs on unrelated ports are never looked at.

### Mapping evidence to today's rules
| Evidence | `listener` model | Finding |
|---|---|---|
| Same file as the root's Apache program | `AttestXAMPP`, ref = selected | LISTEN-SELF |
| Apache position in another recognized layout | `AttestXAMPP`, ref = `other` | LISTEN-OTHER-INSTALL |
| Readable program outside the root, not such a layout | `AttestOtherService`, fixed label | LISTEN-FOREIGN |
| Not readable, changed, conflicting, not all holders accounted for, or another program inside the root | none | OWNER-UNKNOWN |

`DUALSTACK-UNKNOWN`, `NO-OVERLAP` and the rest stay as they are. The wording "Complete simulated snapshot" becomes provenance-aware.

## Impact on existing contracts
| Contract | Change |
|---|---|
| CLI | adds `--root`; `--fixture` unchanged; the message for a missing mode changes |
| Exit codes | none |
| JSON v1, finding codes | none |
| `docs/parser-grammar.md` | adds a native section; fixture grammar unchanged |
| ADR-0001 | Go 1.26 minimum accepted for T03, unchanged through T02 |
| ADR-0002 | remains fully in force. Live access requires a separate approved superseding decision |
| Import allowlist test | three new rows |

## Test strategy
Levels are defined in `test-matrix.md`: L1 pure tests, L2 a synthetic installation on a real system, L3 a real XAMPP distribution, L4 a Windows 11 desktop.

| Can be built and verified on Ubuntu | Needs a real runner |
|---|---|
| State model, diagnosis, v2 report, CLI rules | Windows bindings and DLL loading |
| Configuration resolution, limits, cycles, change check | Junctions, reparse points, drive-relative and network paths |
| Windows table decoder, from synthetic bytes | Windows process visibility for a standard user |
| Linux provider, L1 and L2, including a root-owned listener in a container | macOS provider, all of it |
| Workflow and catalog review, `actionlint` | Any claim about Windows Server or Windows 11 |

Path rules that depend on the operating system are written as pure functions where possible, so most Windows cases also run on Ubuntu. Those tests support, and do not replace, the Windows run.

## Dependency graph
```
T01 states ──┬─> T02 report v2 ───────────────┐
             ├─> T03 install root ─> T04 config resolution ─┐
             ├─> T05 Linux provider ──────────┼─────────────┼─> T07 CLI wiring ─> T08 L2 harness + CI ─┬─> T10 Windows field check
             └─> T06 Windows provider ────────┘             │                                          └─> T09 L3 workflow ─> T10
                                              (T04) ────────┘                                              T11 reconcile, last
```
In words: T02, T03, T05 and T06 need T01. T04 needs T03. T07 needs T02 to T06. T08 needs T07, T09 belongs to Spec 003 and needs T08, T10 needs T08 and T09, T11 is last. No cycles.

## Risks
| ID | Risk | Likelihood / impact | Response |
|---|---|---|---|
| K1 | False all-clear from a missing observation | Medium / high | ADR-0005 first, before any provider exists |
| K2 | Stock configurations stay incomplete because of conditionals (U10) | High / medium | Known findings are kept; measure in the lab before writing a condition evaluator |
| K3 | Linux answers are mostly "owner unknown", possibly always for a normal user (U15) | High / medium | Settle U15 before writing T05. State it plainly; no elevation. Windows gives more value first |
| K4 | Memory-unsafe or wrong Win32 binding | Medium / high | One file, pure decoder, fuzzing, native tests, second review |
| K5 | Path escape or a network path that sends credentials | Medium / high | Reject by form before access, `os.Root`, junction tests |
| K6 | Private data in output | Medium / high | No field exists for it; canary tests |
| K7 | Hosted success read as Windows 11 support | High / medium | Separate rows in the compatibility matrix |
| K8 | Vendor download changes or disappears | Medium / low | Catalog with digests; failure is "provisioning failed", not "test failed" |
| K9 | Raising the Go minimum surprises contributors | Low / low | ADR-0006; the pinned toolchain already is newer |

## Rollout / rollback
One task per pull request, in graph order. `--root` appears only in T07, so earlier tasks change nothing a user can see. Rollback is reverting that commit; there is no stored data.
