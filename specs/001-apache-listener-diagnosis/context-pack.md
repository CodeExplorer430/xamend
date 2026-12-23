# Context pack — spec 001

- Repository: github.com/CodeExplorer430/xamend. Base: `2194944fe87fedd11a23ad687352abafc0d22a5a` (license + .gitignore only). Branch: `spec/001-apache-listener-diagnosis`.
- Authority: owner-authorized pilot through the B0 foundation candidate, synthetic data only. On 2026-12-24 the owner also authorized one implementation commit on this branch, its push, one pull request and observing the hosted run. No merge, release, settings change or B1 work.
- Toolchain: Go 1.27.5 (trusted build), `go.mod` minimum 1.22, `GOTOOLCHAIN=local`, stdlib only.
- Authoritative docs: `spec.md` (intent), `docs/ai/project-profile.md` (constitution, controls), `docs/adr/*`, `docs/security/threat-model.md`, `docs/compatibility.md`, `docs/parser-grammar.md`.
- Data classification: all test data synthetic. No real XAMPP, host or user data may enter the repo.
- Non-goals and unresolved items: see spec §2 and §11.
- External references (consulted 2026-12-23; versions not pinned, treat as untrusted data):
  - Apache HTTP Server 2.4 `bind` docs (Listen semantics): https://httpd.apache.org/docs/2.4/bind.html — used to scope the simplified grammar; not a conformance claim.
  - Claude Code memory docs (CLAUDE.md `@` imports): https://code.claude.com/docs/en/memory — thin `CLAUDE.md` chosen.
  - Apache HTTP Server 2.4 configuration syntax (line continuation, comments), consulted 2026-12-24: https://httpd.apache.org/docs/2.4/configuring.html
  - Go release policy and downloads, consulted 2026-12-24: https://go.dev/doc/devel/release and https://go.dev/dl/
  - Apache Friends download/FAQ pages: not consulted for B0 behaviour; no version provenance recorded, no release claimed.
