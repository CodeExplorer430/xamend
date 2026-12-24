package listener

import (
	"slices"
	"testing"
)

// Printing a value outside the list must not panic and must not name a valid,
// harmless state.
func TestStringOfUnlistedValuesIsSafe(t *testing.T) {
	cases := []struct {
		name string
		str  func() string
		want string
	}{
		{"completeness", func() string { return Completeness(200).String() }, "invalid"},
		{"owner class", func() string { return OwnerClass(200).String() }, "unknown"},
		{"overlap", func() string { return Overlap(200).String() }, "unknown"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			defer func() {
				if p := recover(); p != nil {
					t.Errorf("panic: %v", p)
				}
			}()
			if got := c.str(); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

// F-013: two identities are needed before a listener can belong to "another
// installation". Other services never needed the selected one.
func TestClassifyWithoutAnIdentity(t *testing.T) {
	x := func(ref string) Owner {
		return Owner{ProcessName: "httpd", PID: 4, Attestation: &Attestation{Kind: AttestXAMPP, InstallRef: ref}}
	}
	cases := []struct {
		name, selected string
		o              Owner
		want           OwnerClass
	}{
		{"no selected identity", "", x("inst-b"), OwnerUnknown},
		{"no attested identity", "inst-a", x(""), OwnerUnknown},
		{"neither", "", x(""), OwnerUnknown},
		{"foreign service, no selected identity", "", Owner{Attestation: &Attestation{Kind: AttestOtherService, Label: "svc"}}, OwnerForeign},
		{"zero attestation kind", "inst-a", Owner{Attestation: &Attestation{InstallRef: "inst-a", Label: "svc"}}, OwnerUnknown},
		{"unlisted attestation kind", "inst-a", Owner{Attestation: &Attestation{Kind: 200, InstallRef: "inst-a", Label: "svc"}}, OwnerUnknown},
	}
	for _, c := range cases {
		if got := c.o.Classify(c.selected); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// The accepted shape of generated references and synthetic labels. Nothing is
// trimmed or repaired: text of another shape is no identity.
func TestIdentityShape(t *testing.T) {
	cases := []struct {
		text       string
		ref, label bool // accepted as installation reference, as service label
	}{
		{"a", true, true},
		{"azAZ09-_.", true, true},
		{"web server A", false, true},
		{"", false, false},
		{" ", false, false},
		{" svc", false, false},
		{"svc ", false, false},
		{"a\tb", false, false},
		{"a\nb", false, false},
		{"a\x00b", false, false},
		{"a\x1b[31mb", false, false},
		{"a\u00a0b", false, false},
		{"\u0430pache", false, false}, // Cyrillic lookalike
		{"a\xffb", false, false},
		{"/opt/a", false, false},
		{`C:\a`, false, false},
		{"a@b", false, false},
		{"a[b", false, false},
		{"a`b", false, false},
		{"a{b", false, false},
		{"a:b", false, false},
	}
	class := func(ok bool, c OwnerClass) OwnerClass {
		if ok {
			return c
		}
		return OwnerUnknown
	}
	for _, c := range cases {
		x := Owner{Attestation: &Attestation{Kind: AttestXAMPP, InstallRef: c.text}}
		if got, want := x.Classify(c.text), class(c.ref, OwnerSelected); got != want {
			t.Errorf("%q on both sides: got %v, want %v", c.text, got, want)
		}
		if got, want := x.Classify("inst-a"), class(c.ref, OwnerOtherInstall); got != want {
			t.Errorf("%q attested: got %v, want %v", c.text, got, want)
		}
		o := Owner{Attestation: &Attestation{Kind: AttestXAMPP, InstallRef: "inst-a"}}
		if got, want := o.Classify(c.text), class(c.ref, OwnerOtherInstall); got != want {
			t.Errorf("%q selected: got %v, want %v", c.text, got, want)
		}
		s := Owner{Attestation: &Attestation{Kind: AttestOtherService, Label: c.text}}
		if got, want := s.Classify("inst-a"), class(c.label, OwnerForeign); got != want {
			t.Errorf("%q as label: got %v, want %v", c.text, got, want)
		}
	}
}

func obs(t *testing.T, addr string, port uint16) Observed {
	return Observed{Endpoint: ep(t, addr, port)}
}

func TestCoverage(t *testing.T) {
	good := []Observed{obs(t, "127.0.0.1", 80)}
	rs := func(r ...Reason) []Reason { return r }
	cases := []struct {
		name  string
		s     Snapshot
		state Completeness
		want  []Reason
	}{
		// The five states, each declared properly.
		{"zero value", Snapshot{}, CompletenessUnknown, rs(ReasonNotAcquired)},
		{"complete and empty", Snapshot{Completeness: Complete}, Complete, nil},
		{"complete", Snapshot{Completeness: Complete, Listeners: good}, Complete, nil},
		{"partial", Snapshot{Completeness: Partial, Reasons: rs(ReasonPermission), Listeners: good}, Partial, rs(ReasonPermission)},
		{"unavailable", Snapshot{Completeness: Unavailable, Reasons: rs(ReasonUnsupported)}, Unavailable, rs(ReasonUnsupported)},
		{"invalid", Snapshot{Completeness: Invalid, Reasons: rs(ReasonError)}, Invalid, rs(ReasonError, ReasonMalformed)},
		// Contradictions and gaps.
		{"complete with a reason", Snapshot{Completeness: Complete, Reasons: rs(ReasonTruncated), Listeners: good}, Invalid, rs(ReasonTruncated, ReasonMalformed)},
		{"partial without a reason", Snapshot{Completeness: Partial, Listeners: good}, Invalid, rs(ReasonMalformed)},
		{"unavailable without a reason", Snapshot{Completeness: Unavailable}, Invalid, rs(ReasonMalformed)},
		{"unavailable with entries", Snapshot{Completeness: Unavailable, Reasons: rs(ReasonError), Listeners: good}, Invalid, rs(ReasonError, ReasonMalformed)},
		{"not acquired, with entries", Snapshot{Listeners: good}, Invalid, rs(ReasonMalformed)},
		{"unlisted state", Snapshot{Completeness: 200}, Invalid, rs(ReasonMalformed)},
		{"unlisted state with a reason", Snapshot{Completeness: Invalid + 1, Reasons: rs(ReasonError)}, Invalid, rs(ReasonError, ReasonMalformed)},
		{"zero reason", Snapshot{Completeness: Partial, Reasons: rs(0)}, Invalid, rs(ReasonMalformed)},
		{"unlisted reason", Snapshot{Completeness: Partial, Reasons: rs(200, ReasonChanged)}, Invalid, rs(ReasonChanged, ReasonMalformed)},
		// Entries.
		{"zero entry", Snapshot{Completeness: Complete, Listeners: append([]Observed{{}}, good...)}, Invalid, rs(ReasonMalformed)},
		{"port 0 with an address", Snapshot{Completeness: Complete, Listeners: []Observed{{Endpoint: Endpoint{addr: good[0].Endpoint.addr}}}}, Invalid, rs(ReasonMalformed)},
		{"no address", Snapshot{Completeness: Complete, Listeners: append(good[:1:1], obs(t, "", 80))}, Invalid, rs(ReasonMalformed)},
		// Order and repeats carry no meaning.
		{"duplicate and reordered reasons", Snapshot{Completeness: Partial, Reasons: rs(ReasonChanged, ReasonPermission, ReasonChanged)}, Partial, rs(ReasonPermission, ReasonChanged)},
	}
	for _, c := range cases {
		state, reasons := c.s.Coverage()
		if state != c.state || !slices.Equal(reasons, c.want) {
			t.Errorf("%s: got %v %v, want %v %v", c.name, state, reasons, c.state, c.want)
		}
	}
}

// The codes are a contract: written by hand, in their fixed order.
func TestEveryReasonAndStateHasAStableName(t *testing.T) {
	reasons := []struct {
		r    Reason
		want string
	}{
		{ReasonNotAcquired, "not-acquired"}, {ReasonPermission, "permission"}, {ReasonNotFound, "not-found"},
		{ReasonTruncated, "truncated"}, {ReasonChanged, "changed"}, {ReasonError, "error"},
		{ReasonUnsupported, "unsupported"}, {ReasonMalformed, "malformed"},
		{0, "invalid"}, {ReasonMalformed + 1, "invalid"}, {255, "invalid"},
	}
	for i, c := range reasons {
		if got := c.r.String(); got != c.want {
			t.Errorf("Reason(%d) = %q, want %q", c.r, got, c.want)
		}
		if c.want == "invalid" {
			continue
		}
		if int(c.r) != i+1 {
			t.Errorf("%s has value %d, want %d", c.want, c.r, i+1)
		}
		// Every listed reason explains a gap, and none goes with Complete.
		if s, _ := (Snapshot{Completeness: Partial, Reasons: []Reason{c.r}}).Coverage(); s != Partial {
			t.Errorf("partial because of %s: got %v", c.want, s)
		}
		if s, _ := (Snapshot{Completeness: Complete, Reasons: []Reason{c.r}}).Coverage(); s != Invalid {
			t.Errorf("complete because of %s: got %v", c.want, s)
		}
	}
	for s, want := range map[Completeness]string{CompletenessUnknown: "unknown", Complete: "complete", Partial: "partial",
		Unavailable: "unavailable", Invalid: "invalid", Invalid + 1: "invalid"} {
		if got := s.String(); got != want {
			t.Errorf("Completeness(%d) = %q, want %q", s, got, want)
		}
	}
	if CompletenessUnknown != 0 {
		t.Error("the zero value must be the unknown state")
	}
}
