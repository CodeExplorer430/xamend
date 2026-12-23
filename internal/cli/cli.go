// Package cli is the presentation edge: argument handling, the pipeline
// wiring and exit codes. It never reads the host, files or the network.
package cli

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/CodeExplorer430/xamend/internal/apacheconf"
	"github.com/CodeExplorer430/xamend/internal/diagnose"
	"github.com/CodeExplorer430/xamend/internal/fixtures"
	"github.com/CodeExplorer430/xamend/internal/report"
)

// Exit codes (public contract, spec §8).
const (
	ExitClear      = 0
	ExitFindings   = 1
	ExitUsage      = 2
	ExitIncomplete = 3
	ExitInternal   = 4
)

// analyze is a variable only so tests can force an internal failure.
var analyze = pipeline

func pipeline(id string) (diagnose.Result, bool) {
	sc, ok := fixtures.Get(id)
	if !ok {
		return diagnose.Result{}, false
	}
	cfg := apacheconf.Parse(sc.Config, apacheconf.DefaultLimits)
	return diagnose.Run(diagnose.Input{Config: cfg, Snapshot: sc.Snapshot, SelectedRef: sc.SelectedRef}), true
}

func exitCode(r diagnose.Result) int {
	switch r.Outcome() {
	case "incomplete":
		return ExitIncomplete
	case "findings":
		return ExitFindings
	}
	return ExitClear
}

// Run executes the CLI and returns the process exit code.
func Run(args []string, stdout, stderr io.Writer) (code int) {
	defer func() {
		if recover() != nil {
			fmt.Fprintln(stderr, "xamend: internal error (no details are shown to avoid leaking data)")
			code = ExitInternal
		}
	}()
	if len(args) == 0 {
		return usageError(stderr, "a command is required")
	}
	switch args[0] {
	case "doctor":
		return doctor(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		return emit(stdout, stderr, usage(), ExitClear)
	}
	return usageError(stderr, "unknown command")
}

// once rejects a flag given twice.
type once struct {
	dst *string
	set bool
}

func (o *once) String() string { return "" }
func (o *once) Set(v string) error {
	if o.set {
		return fmt.Errorf("flag given more than once")
	}
	o.set, *o.dst = true, v
	return nil
}

func doctor(args []string, stdout, stderr io.Writer) int {
	var id string
	format := "text"
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // the flag package would echo raw input
	fs.Var(&once{dst: &id}, "fixture", "")
	fs.Var(&once{dst: &format}, "format", "")
	if err := fs.Parse(args); err != nil {
		return usageError(stderr, "invalid arguments")
	}
	switch {
	case fs.NArg() > 0:
		return usageError(stderr, "unexpected extra arguments")
	case id == "":
		return usageError(stderr, "--fixture is required; this prototype has no live mode")
	case format != "text" && format != "json":
		return usageError(stderr, "--format must be text or json")
	}
	res, ok := analyze(id)
	if !ok {
		return usageError(stderr, "unknown fixture")
	}
	code := exitCode(res)
	env := report.Build(id, res, code)
	if format == "json" {
		b, err := report.JSON(env)
		if err != nil {
			fmt.Fprintln(stderr, "xamend: internal error rendering JSON")
			return ExitInternal
		}
		return emit(stdout, stderr, string(b), code)
	}
	return emit(stdout, stderr, report.Text(env), code)
}

// emit returns code only if the output was written: a lost report must not
// look like a successful check.
func emit(stdout, stderr io.Writer, s string, code int) int {
	if _, err := io.WriteString(stdout, s); err != nil {
		fmt.Fprintln(stderr, "xamend: could not write output")
		return ExitInternal
	}
	return code
}

func usageError(stderr io.Writer, msg string) int {
	fmt.Fprintf(stderr, "xamend: %s\n\n%s", msg, usage())
	return ExitUsage
}

func usage() string {
	return `Xamend B0 prototype: read-only diagnostics on embedded synthetic fixtures.
It never inspects this computer and never changes anything.

Usage:
  xamend doctor --fixture <id> [--format text|json]
  xamend help

Known fixtures:
  ` + strings.Join(fixtures.IDs(), "\n  ") + `

Exit codes:
  0  complete check, no actionable finding
  1  actionable finding, complete coverage
  2  invalid usage or unknown fixture
  3  incomplete evidence or unsupported configuration
  4  internal failure
`
}
