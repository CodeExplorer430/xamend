# Threat model — B0

Scope: the `xamend doctor` CLI over embedded synthetic fixtures. Assets: user trust in output, user machine integrity, privacy of local data. B0 touches no user data.

| Boundary / input | Threat | Control | Test |
|---|---|---|---|
| CLI arguments | traversal, control chars, oversized, repeated flags to reach files or live mode | closed fixture ID set; no path handling; input never echoed raw; unknown → exit 2 | cli tests |
| Config text (synthetic now, real later) | parser DoS, ambiguity, unsafe execution | size/line/directive/listener bounds; no evaluation of Include/variables; incomplete on unknown | parser tests, fuzz |
| Listener observations (future adapter) | spoofed names/PIDs, misattribution | ownership only from explicit attestation; names/PIDs never output | owner-flip test |
| Output | leakage of paths, users, secrets, raw lines | fixed templates; sanitizer; canary tests | report/cli tests |
| Misleading result | user stops a needed service, assumes health | "potential" wording, unknown listed, no stop advice, `simulated` label | text assertions |
| Build/CI | supply chain, token abuse | stdlib only; no deps; CI read-only token, SHA-pinned actions, no persisted checkout credentials, no `pull_request_target`, no secrets, pinned supported compiler | workflow review |
| Agent tooling | prompt injection from config/logs, private data leak to public repo | fixtures are inert data; leak scan before handoff; private inputs excluded | leak grep |

Out of scope until later phases (new threat-model revision required): live process/socket inspection, reading real config, file writes, service control, credentials, PHP/phpMyAdmin/MariaDB handling.

Residual risks: simplified grammar may be mistaken for Apache's; fixture realism unknown against real hosts; no native verification.

# Revision for B1 (spec 002)

Scope: `doctor --root <dir>`, reading one chosen folder and the listener table as the current user. That command does not exist yet, and no host access is authorized. Only the row "Failed observation" is implemented, by spec 002 T01, in the pure model; every other row is a plan. New assets: file names and configuration contents, which can name people, clients and hosts; the user's Windows credentials; the running installation.

| Boundary / input | Threat | Planned control | Test |
|---|---|---|---|
| `--root` value | Network path makes Windows send credentials; device path; traversal | Refused by form before any access; links to network paths refused before opening | path-form table |
| Folder contents | Symlink, junction or `..` leads outside; swap during the run | `os.Root`; outside targets not opened | NAT-015 |
| Special files | A pipe or device hangs or misleads the read | Regular files only, checked on the open handle; non-blocking open; time limit | T03 tests |
| Mounts below the root (F-012) | A bind mount or mounted volume leads outside although every name is inside; `os.Root` allows it | Do not cross file-system boundaries; local fixed disks only; compare file identity before and after reading | N27 tests |
| Volume (F-015) | Huge listener tables, process lists, retries or findings exhaust memory or time, or a cut list looks complete | Fixed bounds; reaching one is `truncated` and incomplete | N28 tests |
| Configuration text | Endless or huge includes; hidden `Listen` | Whole-run limits, cycle check, relevant unresolved sections are incomplete | NAT-012, 013 |
| Listener table and processes | Reused PID, renamed program, look-alike path | File identity, start time read twice, every holder accounted for and in agreement, otherwise unknown (N24, U15) | NAT-009, 016 |
| System call buffers | Out-of-bounds read from a wrong length | Pure decoder with length checks, fuzzing, one reviewed `unsafe` file | T06 tests |
| Windows DLL loading | Planted `iphlpapi.dll` | System directory only | review, native test |
| Failed observation | Early return, malformed entry, or missing, malformed or ambiguous identity looks like a clean or wrong result | Zero value is Unknown; explicit, validated completeness only; an identity that is not well formed stays unknown. Checking the form proves no trust and removes no secret | NAT-017, identity tests |
| Report | Path, user, program, secret or raw line shown | No field exists for them; system error text discarded | NAT-018 |
| Pressure to run as administrator | More rights than needed | No elevation; hidden owners stay Unknown | NAT-010 |
| Test harness and vendor files | Tampered download, installer side effects, misuse by outsiders | Reviewed digests (a digest calculated here proves identity, not vendor origin), disposable machines, manual start from `main`, no secrets, no self-hosted runner | T09 review |

Accepted limits: a hostile program running as the same user can change files or processes between reads, and one that holds a hard link to the Apache program looks like it. Configured addresses are visible in the report. A mapped network drive cannot always be told apart by its drive letter. Between checking and reading, a file can still change; the second check detects most cases, not all. Bind mounts of the same file system may be undetectable.
