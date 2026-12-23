# ADR-0002 B0 diagnoses embedded synthetic fixtures only

Status: Accepted (owner accepted B0 on 2026-12-24) · Date: 2026-12-23

## Context
The first slice must prove the engine without risking real installations, services, data or credentials.

## Decision
`doctor` accepts only embedded scenario IDs. No arbitrary paths, host inspection, sockets, executable discovery, real config evaluation or network. A missing or unknown ID prints usage and exits 2; it never falls back to live mode. No apply command exists. All output declares simulated data.

## Consequences
Real-world accuracy is unproven; the compatibility matrix starts at 'unverified'. Adding a live adapter later is a new spec with its own threat model and owner approval.

Supersession: none. Changing this requires a new ADR and owner approval.
