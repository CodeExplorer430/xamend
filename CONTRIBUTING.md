# Contributing

Thanks for helping. Xamend is early: B0 is a foundation under owner review, so please open an issue before starting anything beyond a small fix.

## Ground rules

- Read [AGENTS.md](AGENTS.md) and [docs/ai/project-profile.md](docs/ai/project-profile.md). They apply to humans too.
- Behavior changes start in the spec (`specs/001-apache-listener-diagnosis/spec.md`) or a new ADR, then tests, then code.
- Standard library only. A new dependency needs an ADR.
- No real XAMPP data, logs, configs, vendor files, logos, passwords or database files in the repo, tests or issues. Fixtures must be synthetic.
- Do not claim platform support without recorded evidence; update `docs/compatibility.md` only with it.

## Checks (run before opening a PR)

Use a supported Go release (validated: 1.27.5). `go.mod` states only the language minimum.

```
export GOTOOLCHAIN=local
gofmt -l .                 # prints nothing
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
go test -run '^$' -fuzz FuzzParse -fuzztime 10s ./internal/apacheconf
CGO_ENABLED=0 go build -trimpath -o xamend ./cmd/xamend
```

Golden files in `internal/cli/testdata` change only on purpose: `go test ./internal/cli -update`, then review the diff.

## Style

Small typed packages, files under 500 lines, zero warnings, plain ASCII output, no color-only information. Never echo untrusted input in output. A new standard library import in production code must be added to the allowlist in `internal/diagnose/diagnose_test.go`; anything that reaches the host, processes or network needs an owner decision first.

By contributing you agree your work is released under the MIT license.
