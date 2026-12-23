# Compatibility matrix

Xamend is an independent project and is not endorsed by Apache Friends. This matrix records **evidence**, not intent. Build success and cross-compilation do not establish XAMPP compatibility.

States: **Unverified** · **Synthetic fixture tested** · **Native diagnostic verified** · **Native repair + restore verified**.

Five kinds of evidence are kept apart. None implies the next:

| Evidence | Says | Status |
|---|---|---|
| Native Linux/amd64 synthetic execution | the test suite and compiled binary behave as specified on that OS, on embedded data | Done locally with Go 1.27.5 |
| Cross-compiled binary | it builds for linux/arm64, windows/amd64, darwin/amd64, darwin/arm64 | Builds; those binaries were never run |
| Native Windows/macOS synthetic execution | same as the first row, on hosted Windows and macOS runners | Only as recorded by the `validate` workflow run of the commit in question |
| XAMPP installation compatibility | correct diagnosis of a real XAMPP release and layout | **None** |
| Native repair and restoration | a repair was applied and undone on a real layout | **None**; no repair exists |

A green CI run changes only the third row, never the table below.

Tracked independently per row, when evidence exists: OS and version, architecture, installer or portable layout, native or VM, XAMPP bundle release, control-panel/manager version, component versions (Apache, PHP, MariaDB, Tomcat/Java), tested capability, evidence and provenance. Unknown values stay "unknown". Windows service mode and panel-managed processes may differ from foreground runs; a macOS VM has separate host forwarding and guest listeners, so host observations never imply guest conflicts. MariaDB is distinguished from historical MySQL even where a UI says "MySQL". Unknown or custom layouts are advisory only.

## Capability: Apache listener diagnosis (spec 001)

| Target | Layout | Diagnostic | Repair + restore | Evidence / provenance |
|---|---|---|---|---|
| Windows, installed (service mode and panel) | installer | Unverified | Unverified | none |
| Windows, portable | zip/portable | Unverified | Unverified | none |
| Ubuntu 24.04 (first Linux field target) | `/opt/lampp` hint only | Unverified | Unverified | none |
| macOS native | `/Applications/XAMPP` hint only | Unverified | Unverified | none |
| macOS VM (guest) | VM bundle | Unverified | Unverified | none |
| Legacy candidate (old XAMPP + old PHP) | to be chosen | Unverified | Unverified | none; candidate not selected |
| Embedded synthetic fixtures (not a XAMPP target) | n/a | **Synthetic fixture tested** (9 scenarios) | n/a (no repair exists) | `specs/001-apache-listener-diagnosis/handoff.md` for Linux/amd64; the pull request's `validate` run for hosted runners |

No XAMPP release has been observed or verified; no version provenance exists yet. Other components (MariaDB, phpMyAdmin, Tomcat, Java) are not covered: **Unverified**, not implemented.

Rule for changing a cell: record the exact platform, installation version(s) with source of the version information, the build/commit of Xamend, commands run and sanitized output, date, and the human reviewer.
