# Xamend

**Cross-platform diagnostics and guided repair for XAMPP** (project direction).

An open-source troubleshooting tool for XAMPP on Windows, macOS and Linux. The goal: diagnose port conflicts, startup failures and configuration issues, then preview and undo supported repairs. It is designed for students, developers and maintainers of legacy PHP applications.

> Xamend is an independent project. It is not affiliated with, endorsed by or sponsored by Apache Friends or the XAMPP project. XAMPP and Apache are trademarks of their respective owners.

## What works today (B0 prototype)

Exactly one thing: a **read-only** `doctor` command that diagnoses *Apache listener contention* against **embedded synthetic scenarios**. It does **not** inspect your computer, read any real XAMPP installation, open sockets, use the network, or change anything. There is no repair command yet.

Output always says it is simulated. Real-world accuracy is **unverified**: see [docs/compatibility.md](docs/compatibility.md).

## Quick start

Needs Go. The code requires at least Go 1.22, but build with a [Go release that still gets security fixes](https://go.dev/doc/devel/release#policy); this project is validated with Go 1.27.5. There are no other dependencies.

Build the executable and run that. Its exit codes are the ones to use in scripts.

**Linux (Bash)**

```bash
CGO_ENABLED=0 go build -trimpath -o xamend ./cmd/xamend
./xamend doctor --fixture apache-foreign
echo $?
```

**macOS (Terminal)**

```sh
CGO_ENABLED=0 go build -trimpath -o xamend ./cmd/xamend
./xamend doctor --fixture apache-foreign
echo $?
```

**Windows (PowerShell)**

```powershell
$env:CGO_ENABLED = "0"
go build -trimpath -o xamend.exe ./cmd/xamend
.\xamend.exe doctor --fixture apache-foreign
$LASTEXITCODE
```

Each prints the report and then `1`. More to try, one per outcome (on Windows, write `.\xamend.exe`):

| Command | Exit code |
|---|---|
| `./xamend doctor --fixture apache-foreign` | 1, something to act on |
| `./xamend doctor --fixture apache-clear` | 0, complete check, nothing to act on |
| `./xamend doctor` | 2, invalid usage (fixture missing) |
| `./xamend doctor --fixture apache-include` | 3, incomplete evidence |

`./xamend help` lists every fixture. `--format json` prints one JSON document (`xamend.doctor/v1`) on stdout; [spec 001](specs/001-apache-listener-diagnosis/spec.md) describes it.

While developing, `go run ./cmd/xamend doctor --fixture apache-foreign` works without a build step. Do not rely on its exit code: `go run` itself exits 1 whenever the program exits with any nonzero code, so 2 and 3 are lost.

### Captured example

`./xamend doctor --fixture apache-foreign`:

```
Xamend doctor | B0 prototype | SIMULATED DATA
Scenario: apache-foreign (embedded synthetic; no real system was inspected)
Component: Apache HTTP listener
Coverage: complete
Result: findings (exit code 1)

[ERROR] XA-APACHE-LISTEN-FOREIGN
  Summary: Another service appears to hold 127.0.0.1:80, which Apache is configured to use.
  Evidence:
    - Apache is configured to listen on 127.0.0.1:80 (config line 3)
    - A listener was observed on 127.0.0.1:80
    - Owner was attested as a different, non-XAMPP service: Synthetic web server A
  What this means: This is potential contention evidence from a snapshot; it cannot prove why Apache failed to start. That service may be intentional, so it has been left untouched.
  Next step: Decide whether that service is needed before changing anything; if Apache needs another port, plan that change separately (this tool does not edit configuration).

Nothing was changed: no files, services or settings were modified.
```

### Exit codes of the compiled executable

| Code | Meaning |
|---|---|
| 0 | Complete modeled check, no actionable finding |
| 1 | Actionable finding, complete coverage |
| 2 | Invalid usage or unknown fixture |
| 3 | Incomplete evidence or unsupported configuration (known findings are kept) |
| 4 | Internal failure, or the report could not be written (sanitized message) |

## Scope and limitations

- Synthetic fixtures only; unknown fixture IDs are rejected, never treated as paths or live targets.
- A snapshot shows *potential* contention. It never proves why Apache failed to start, and Xamend never suggests stopping another service: it may be intentional.
- Ownership is only claimed from explicit evidence. A process name or PID alone is never identity.
- The `Listen` reader handles a small documented subset ([grammar](docs/parser-grammar.md)); `Include`, variables, conditionals and line continuations make the result *incomplete* rather than guessed.
- Only exact duplicate `Listen` lines are detected inside one config.
- No verified XAMPP release, OS or layout yet. Building or testing on a platform is not a compatibility claim.

## Safety and privacy

Offline and deterministic. No telemetry, no runtime AI, no daemon, no database. Output excludes paths, usernames, command lines and raw logs. Please do not post raw logs, passwords or database files in issues; see [SECURITY.md](SECURITY.md).

## Roadmap (not implemented)

1. Read-only adapter for a selected XAMPP root on a controlled lab install (Windows first, then Linux and macOS), with verified compatibility rows.
2. Dry-run plan for a constrained Apache HTTP port change.
3. One reversible repair on one verified layout, with consent bound to an exact diff, backup and tested undo.
4. MariaDB/MySQL, phpMyAdmin and optional Tomcat/Java diagnosis.
5. Accessible desktop workflow over the same engine: Diagnose, Explain, Preview, Confirm, Verify, Undo.

Each step needs separate owner approval.

## Development

See [CONTRIBUTING.md](CONTRIBUTING.md) and [AGENTS.md](AGENTS.md). Project rules and controls: [docs/ai/project-profile.md](docs/ai/project-profile.md).

## License

MIT, see [LICENSE](LICENSE).
