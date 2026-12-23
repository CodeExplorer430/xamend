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
