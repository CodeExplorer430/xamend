# ADR-0001 Go, standard library only, one binary

Status: Accepted for B0 candidate (owner review pending) · Date: 2026-12-23

## Context
Users include students on locked-down lab machines. A single static executable per OS/architecture avoids runtime installs. Automatic toolchain downloads are not wanted.

## Decision
Core in Go with `go 1.22` in go.mod, module `github.com/CodeExplorer430/xamend`, standard library only (no go.sum), built with `CGO_ENABLED=0 go build -trimpath`. Checks run with `GOTOOLCHAIN=local`.

The `go 1.22` line is only the language minimum. The trusted build toolchain is separate: **Go 1.27.5** (corrective review, 2026-12-24), pinned in the CI workflow and used for release-relevant evidence. Go supports a major release until two newer ones exist, so 1.22 itself no longer gets security fixes. Update the pinned patch when a newer supported one ships; that does not need a new ADR.

## Consequences
No third-party supply chain. Language features after Go 1.22 are unavailable. Cross-compilation is cheap but proves nothing about native behavior. Raising the minimum Go version is a new decision.

Supersession: none. Changing this requires a new ADR and owner approval.
