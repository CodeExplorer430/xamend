# ADR-0004 Versioned JSON envelope xamend.doctor/v1

Status: Accepted for B0 candidate (owner review pending) · Date: 2026-12-23

## Context
A future GUI and scripts must consume the same findings as the CLI text.

## Decision
Stable envelope `xamend.doctor/v1` (fields in spec §7), one JSON document on stdout in JSON mode, diagnostics on stderr, deterministic ordering, stable finding codes `XA-APACHE-*`. Adding fields is compatible; removal or renaming needs v2.

## Consequences
Codes and exit codes become public contract; tests include golden JSON. Schema is documented in the spec, not generated.

Supersession: none. Changing this requires a new ADR and owner approval.
