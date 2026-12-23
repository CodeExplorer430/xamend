# ADR-0003 Ownership requires explicit attestation

Status: Accepted for B0 candidate (owner review pending) · Date: 2026-12-23

## Context
A listener on port 80 could be another web server, another XAMPP copy or the selected Apache. Process names and PIDs are spoofable, reused or invisible without privileges.

## Decision
An observed listener's owner is classified Selected, OtherInstall or Foreign only from an explicit attestation (XAMPP install reference, or a non-XAMPP service label). Hidden owners or name/PID-only evidence classify as Unknown, which makes coverage incomplete. Process name and PID are never rendered. A snapshot supports 'potential contention', never a proven startup cause.

## Consequences
Adapters must produce attestations from verifiable evidence (e.g. executable inside a selected install root). Many real cases will be Unknown until that exists, which is intended.

Supersession: none. Changing this requires a new ADR and owner approval.
