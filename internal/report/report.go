// Package report turns diagnosis results into the versioned JSON envelope
// and the plain-text rendering. Wording lives here, not in the rules.
package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/CodeExplorer430/xamend/internal/diagnose"
)

// Schema identifies the JSON contract version (ADR-0004).
const Schema = "xamend.doctor/v1"

type Envelope struct {
	Schema      string        `json:"schema"`
	Simulated   bool          `json:"simulated"`
	ChangesMade bool          `json:"changesMade"`
	Scenario    ScenarioInfo  `json:"scenario"`
	Component   ComponentInfo `json:"component"`
	Coverage    Coverage      `json:"coverage"`
	Result      ResultInfo    `json:"result"`
	Findings    []FindingOut  `json:"findings"`
}

type ScenarioInfo struct {
	ID     string `json:"id"`
	Source string `json:"source"`
}

type ComponentInfo struct {
	Name       string `json:"name"`
	Label      string `json:"label"`
	Capability string `json:"capability"`
}

type Coverage struct {
	Status   string       `json:"status"`
	Unknowns []UnknownOut `json:"unknowns"`
}

type UnknownOut struct {
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

type ResultInfo struct {
	ExitCode int    `json:"exitCode"`
	Status   string `json:"status"`
}

type FindingOut struct {
	Code        string   `json:"code"`
	Severity    string   `json:"severity"`
	Summary     string   `json:"summary"`
	Evidence    []string `json:"evidence"`
	Explanation string   `json:"explanation"`
	NextStep    string   `json:"nextStep"`
}

// Build assembles the envelope. exitCode is supplied by the caller so the
// process exit and the envelope come from one computation.
func Build(scenarioID string, r diagnose.Result, exitCode int) Envelope {
	e := Envelope{
		Schema:      Schema,
		Simulated:   true,
		ChangesMade: false,
		Scenario:    ScenarioInfo{ID: Clean(scenarioID), Source: "embedded-synthetic"},
		Component:   ComponentInfo{Name: "apache-http-listener", Label: "Apache HTTP listener", Capability: "b0-synthetic-prototype"},
		Coverage:    Coverage{Status: "complete", Unknowns: []UnknownOut{}},
		Result:      ResultInfo{ExitCode: exitCode, Status: r.Outcome()},
		Findings:    []FindingOut{},
	}
	if !r.Complete {
		e.Coverage.Status = "incomplete"
	}
	for _, u := range r.Unknowns {
		e.Coverage.Unknowns = append(e.Coverage.Unknowns, UnknownOut{Clean(u.Code), Clean(u.Detail)})
	}
	for _, f := range r.Findings {
		e.Findings = append(e.Findings, describe(f))
	}
	return e
}

// JSON renders exactly one document followed by a newline.
func JSON(e Envelope) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(e); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// Text renders the plain, ASCII-labelled report.
func Text(e Envelope) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Xamend doctor | B0 prototype | SIMULATED DATA\n")
	fmt.Fprintf(&b, "Scenario: %s (embedded synthetic; no real system was inspected)\n", e.Scenario.ID)
	fmt.Fprintf(&b, "Component: %s\n", e.Component.Label)
	fmt.Fprintf(&b, "Coverage: %s\n", e.Coverage.Status)
	fmt.Fprintf(&b, "Result: %s (exit code %d)\n", e.Result.Status, e.Result.ExitCode)
	for _, f := range e.Findings {
		fmt.Fprintf(&b, "\n[%s] %s\n  Summary: %s\n  Evidence:\n", label(f.Severity), f.Code, f.Summary)
		for _, ev := range f.Evidence {
			fmt.Fprintf(&b, "    - %s\n", ev)
		}
		fmt.Fprintf(&b, "  What this means: %s\n  Next step: %s\n", f.Explanation, f.NextStep)
	}
	if len(e.Coverage.Unknowns) > 0 {
		b.WriteString("\nStill unknown:\n")
		for _, u := range e.Coverage.Unknowns {
			fmt.Fprintf(&b, "  - %s: %s\n", u.Code, u.Detail)
		}
	}
	b.WriteString("\nNothing was changed: no files, services or settings were modified.\n")
	return b.String()
}

func label(sev string) string {
	switch sev {
	case "error":
		return "ERROR"
	case "warning":
		return "WARN"
	}
	return "INFO"
}

// Clean keeps printable ASCII and truncates, so no untrusted or odd text
// reaches output.
func Clean(s string) string {
	const max = 64
	var b strings.Builder
	for _, r := range s {
		if b.Len() >= max {
			b.WriteString("...")
			break
		}
		if r >= 0x20 && r <= 0x7e {
			b.WriteRune(r)
		} else {
			b.WriteByte('?')
		}
	}
	return b.String()
}
