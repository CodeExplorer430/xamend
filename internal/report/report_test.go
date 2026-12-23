package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/CodeExplorer430/xamend/internal/diagnose"
)

var allCodes = []diagnose.Code{
	diagnose.ListenForeign, diagnose.ListenOtherInstall, diagnose.ListenSelf, diagnose.ListenDuplicate,
	diagnose.NoOverlap, diagnose.OwnerUnknown, diagnose.DualStackUnknown, diagnose.ConfigIncomplete,
	diagnose.SnapshotIncomplete,
}

func TestEveryCodeHasCompleteDescription(t *testing.T) {
	for _, c := range allCodes {
		f := describe(diagnose.Finding{Code: c, Severity: diagnose.Warning, Configured: "127.0.0.1:80", Observed: "127.0.0.1:80", Label: "svc", Lines: []int{2}, Detail: "x"})
		if f.Summary == "" || f.Explanation == "" || f.NextStep == "" || len(f.Evidence) == 0 || f.Code != string(c) {
			t.Errorf("%s: incomplete description %+v", c, f)
		}
		if strings.Contains(f.Summary+f.Explanation+f.NextStep, "Unrecognized") {
			t.Errorf("%s fell through to default", c)
		}
	}
}

func TestWordingNeverClaimsProvenCauseOrAdvisesStopping(t *testing.T) {
	banned := []string{"caused by", "the cause is", "stop the", "kill ", "terminate", "disable the other"}
	for _, c := range allCodes {
		f := describe(diagnose.Finding{Code: c, Configured: "a", Observed: "b", Label: "l"})
		s := strings.ToLower(strings.Join(append(f.Evidence, f.Summary, f.Explanation, f.NextStep), " "))
		for _, w := range banned {
			if strings.Contains(s, w) {
				t.Errorf("%s contains %q", c, w)
			}
		}
	}
}

func TestEnvelopeContract(t *testing.T) {
	r := diagnose.Result{Complete: true}
	e := Build("apache-clear", r, 0)
	b, err := JSON(e)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	dec := json.NewDecoder(bytes.NewReader(b))
	if err := dec.Decode(&m); err != nil {
		t.Fatal(err)
	}
	if dec.More() {
		t.Error("more than one JSON document")
	}
	if m["schema"] != "xamend.doctor/v1" || m["simulated"] != true || m["changesMade"] != false {
		t.Errorf("bad envelope header: %v", m)
	}
	for _, k := range []string{"scenario", "component", "coverage", "result", "findings"} {
		if _, ok := m[k]; !ok {
			t.Errorf("missing key %s", k)
		}
	}
	if !strings.Contains(string(b), `"findings": []`) || !strings.Contains(string(b), `"unknowns": []`) {
		t.Errorf("empty collections must be [] not null:\n%s", b)
	}
}

func TestClean(t *testing.T) {
	cases := map[string]string{
		"plain":                  "plain",
		"a\x1b[31mred":           "a?[31mred",
		"tab\there":              "tab?here",
		"caf\u00e9":              "caf?",
		"line\nbreak":            "line?break",
		strings.Repeat("x", 100): strings.Repeat("x", 64) + "...",
	}
	for in, want := range cases {
		if got := Clean(in); got != want {
			t.Errorf("Clean(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTextHasRequiredSections(t *testing.T) {
	r := diagnose.Result{Complete: false, Unknowns: []diagnose.Unknown{{Code: "owner", Detail: "d"}},
		Findings: []diagnose.Finding{{Code: diagnose.OwnerUnknown, Severity: diagnose.Warning, Configured: "a", Observed: "b"}}}
	s := Text(Build("x", r, 3))
	for _, want := range []string{"SIMULATED DATA", "[WARN] XA-APACHE-OWNER-UNKNOWN", "Next step:", "Still unknown:", "Nothing was changed", "Coverage: incomplete"} {
		if !strings.Contains(s, want) {
			t.Errorf("text missing %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "\x1b") {
		t.Error("ANSI escape in text")
	}
}
