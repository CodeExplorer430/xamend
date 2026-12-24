package diagnose

import (
	"testing"

	"github.com/CodeExplorer430/xamend/internal/listener"
)

func count(r Result, c Code) int {
	n := 0
	for _, f := range r.Findings {
		if f.Code == c {
			n++
		}
	}
	return n
}

func wantIncomplete(t *testing.T, r Result, because Code) {
	t.Helper()
	if r.Complete || r.Outcome() != "incomplete" || count(r, NoOverlap) != 0 || count(r, because) != 1 {
		t.Errorf("want incomplete because of %s; got complete=%v outcome=%s codes=%v", because, r.Complete, r.Outcome(), codes(r))
	}
}

// F-009: an observation nobody made is not a clean result.
func TestMissingEvidenceIsIncomplete(t *testing.T) {
	listen := cfg("Listen 127.0.0.1:80")
	empty := snap(listener.Complete)
	cases := []struct {
		name    string
		in      Input
		because []Code
	}{
		{"zero input", Input{}, []Code{ConfigIncomplete, SnapshotIncomplete}},
		{"zero snapshot", Input{Config: listen, SelectedRef: selected}, []Code{SnapshotIncomplete}},
		{"zero configuration", Input{Snapshot: empty, SelectedRef: selected}, []Code{ConfigIncomplete}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := Run(c.in)
			for _, code := range c.because {
				wantIncomplete(t, r, code)
			}
		})
	}
}

// The address and port are hidden behind a constructor, so these are the two
// malformed entries a faulty provider can still produce.
var malformed = map[string]listener.Observed{
	"zero entry, port 0": {},
	"missing address":    {Endpoint: ep("", 81)},
}

func TestMalformedObservationIsIncomplete(t *testing.T) {
	for name, bad := range malformed {
		t.Run(name, func(t *testing.T) {
			wantIncomplete(t, Run(Input{cfg("Listen 127.0.0.1:80"), snap(listener.Complete, bad), selected}), SnapshotIncomplete)
		})
	}
}

func TestMalformedObservationKeepsValidConflict(t *testing.T) {
	for name, bad := range malformed {
		t.Run(name, func(t *testing.T) {
			for _, obs := range [][]listener.Observed{{bad, foreign("127.0.0.1", 80)}, {foreign("127.0.0.1", 80), bad}} {
				r := Run(Input{cfg("Listen 127.0.0.1:80"), snap(listener.Complete, obs...), selected})
				wantIncomplete(t, r, SnapshotIncomplete)
				if count(r, ListenForeign) != 1 {
					t.Errorf("valid conflict lost: %v", codes(r))
				}
			}
		})
	}
}

// An entry without an address says nothing about IPv4 or IPv6, even on the
// configured port.
func TestMissingAddressIsNotADualStackQuestion(t *testing.T) {
	r := Run(Input{cfg("Listen 80"), snap(listener.Complete, listener.Observed{Endpoint: ep("", 80)}), selected})
	wantIncomplete(t, r, SnapshotIncomplete)
	if len(r.Findings) != 1 {
		t.Errorf("malformed entry used as evidence: %v", codes(r))
	}
}

// F-013 as a user would see it.
func TestMissingSelectedInstallation(t *testing.T) {
	c := cfg("Listen 127.0.0.1:80")
	wantIncomplete(t, Run(Input{c, snap(listener.Complete, xampp("127.0.0.1", 80, "inst-b")), ""}), OwnerUnknown)

	r := Run(Input{c, snap(listener.Complete, foreign("127.0.0.1", 80)), ""})
	if r.Outcome() != "findings" || count(r, ListenForeign) != 1 {
		t.Errorf("foreign ownership does not need the selected installation: %s %v", r.Outcome(), codes(r))
	}
}

// F-014: an unlisted severity must not read as harmless.
func TestUnlistedSeverity(t *testing.T) {
	defer func() {
		if p := recover(); p != nil {
			t.Errorf("panic: %v", p)
		}
	}()
	if got := (Result{Complete: true, Findings: []Finding{{Severity: 200}}}).Outcome(); got != "findings" {
		t.Errorf("outcome %q, want findings", got)
	}
	if got := Severity(200).String(); got != "invalid" {
		t.Errorf("String() = %q, want invalid", got)
	}
}

func TestOutcomeNeverIgnoresUnknowns(t *testing.T) {
	if got := (Result{Complete: true, Unknowns: []Unknown{{Code: "x"}}}).Outcome(); got != "incomplete" {
		t.Errorf("outcome %q, want incomplete", got)
	}
}
