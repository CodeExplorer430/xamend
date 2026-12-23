# ADR-0006 Native observation with the standard library

Status: **Direction accepted** (owner, 2026-12-24), details proposed; see below · Date: 2026-12-24

## What the owner accepted
- Standard library first. Any external dependency needs its own reviewed ADR.
- Go 1.26 as the future minimum language and build baseline for native file acquisition. `go.mod` stays at 1.22 until the task that needs it; T01 does not change it.
- Limited visibility of process owners on Linux is a valid diagnostic limit. No elevation and no request for it.

The system calls and bindings below are still **proposed**. They are reviewed with the tasks that would write them (T03, T05, T06).

## Context
B1 needs three things from the operating system: files confined to one folder, the TCP listener table, and the program behind a listener. ADR-0001 allows only the standard library.

## Decision
**Files: `os.Root`.** It refuses names, symlinks and junctions that leave the folder, on Windows and Unix, and holds the folder open so it cannot be swapped. It rejects absolute links even when they point back inside. It does not exclude mount points, Linux bind mounts, special files or devices. It is one control, not the whole confinement policy; requirement N27 of spec 002 lists the rest.

`os.Root` appeared in Go 1.24 and `Root.ReadFile`/`Readlink` in 1.25. The `go.mod` minimum is 1.22, which is out of support. The accepted future minimum is `go 1.26`, the older of the two supported releases on this date. The build toolchain stays pinned separately (ADR-0001).

**Windows.** `GetExtendedTcpTable` with the listener class, for IPv4 and IPv6, gives address, port and PID. Then `OpenProcess` with `PROCESS_QUERY_LIMITED_INFORMATION`, `GetProcessTimes` and `QueryFullProcessImageNameW`.

`syscall` already has `OpenProcess`, `GetProcessTimes` and `CloseHandle`. Two functions need a small hand-written binding. `syscall.LoadDLL` is documented as open to DLL preloading, so `iphlpapi.dll` is loaded by `LoadLibraryExW` with `LOAD_LIBRARY_SEARCH_SYSTEM32`, resolved from the already loaded `kernel32.dll`. Bindings live in one file. The buffer decoder is a separate pure function with length checks, tested on every platform.

**Linux.** `/proc/net/tcp` and `/proc/net/tcp6` give endpoints and socket inodes to every user. `/proc/<pid>/fd`, `/proc/<pid>/exe` and `/proc/<pid>/stat` link an inode to a program and its start time, where permissions allow. Parsers are pure functions over bytes.

**macOS.** Not decided here. No standard-library route was found: `libproc` needs cgo or a library, and `lsof` means starting a program. Native macOS gets its own ADR before any work.

## Is `golang.org/x/sys` justified?
| | Standard library | `golang.org/x/sys` v0.51.0 |
|---|---|---|
| `GetExtendedTcpTable` | hand-written | **also hand-written**: not in the package |
| `QueryFullProcessImageNameW` | hand-written | provided |
| Safe system DLL loading | hand-written | provided (`NewLazySystemDLL`) |
| Supply chain | none | first external module and first `go.sum`; maintained by the Go project, BSD licence |
| Upkeep | two frozen Win32 signatures | regular version updates |

**Not justified for Windows and Linux.** It removes about two small bindings and not the largest one. Reconsider it for macOS, or if a third or fourth binding is needed.

## Other alternatives
- Running `netstat`, `ss`, `lsof` or PowerShell: text changes with version and language, and it means starting programs chosen by `PATH`. Kept for the *test harness* as independent ground truth.
- Linux netlink `sock_diag`: the kernel documentation prefers it over `/proc/net/tcp`, and it may expose more socket detail. More code; revisit if `/proc` proves too weak.
- Own path checking instead of `os.Root`: prone to races and to Windows path rules.

## Consequences
`unsafe` enters the code base in one Windows file and needs careful review. `CGO_ENABLED=0` stays. The minimum Go version rises with the first task that needs it.

## Verification
Decoder and parser tests and fuzzing on Ubuntu. Bindings can only be proven on Windows. See `specs/002-native-listener-observation/test-matrix.md`.

Sources, read 2026-12-24: `go doc os.Root` and `go doc syscall.LazyDLL` in Go 1.27.5; `golang.org/x/sys` source; Microsoft Learn pages for `GetExtendedTcpTable` and process access rights; `proc_pid_fd(5)`, `proc_pid_exe(5)`; kernel `proc_net_tcp`.
