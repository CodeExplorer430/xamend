package diagnose

import (
	"reflect"
	"slices"
	"testing"

	"github.com/CodeExplorer430/xamend/internal/apacheconf"
	"github.com/CodeExplorer430/xamend/internal/listener"
)

// Only properly declared complete evidence can clear; every other state keeps
// a known conflict and exits as incomplete.
func TestEverySnapshotState(t *testing.T) {
	why := []listener.Reason{listener.ReasonError}
	cases := []struct {
		s      listener.Snapshot
		detail string // shown to the user; "" means no gap
	}{
		{listener.Snapshot{Completeness: listener.Complete}, ""},
		{listener.Snapshot{}, "unknown"},
		{listener.Snapshot{Completeness: listener.Partial, Reasons: why}, "partial"},
		{listener.Snapshot{Completeness: listener.Unavailable, Reasons: why}, "unavailable"},
		{listener.Snapshot{Completeness: listener.Invalid, Reasons: why}, "invalid"},
		{listener.Snapshot{Completeness: listener.Complete, Reasons: why}, "invalid"},
		{listener.Snapshot{Completeness: listener.Partial, Reasons: []listener.Reason{200}}, "invalid"},
		{listener.Snapshot{Completeness: 200}, "invalid"},
	}
	for _, c := range cases {
		r := Run(Input{cfg("Listen 127.0.0.1:80"), c.s, selected})
		if c.detail == "" {
			if r.Outcome() != "clear" || count(r, NoOverlap) != 1 {
				t.Errorf("%+v: %s %v, want an all-clear", c.s, r.Outcome(), codes(r))
			}
		} else {
			wantIncomplete(t, r, SnapshotIncomplete)
			if r.Findings[0].Detail != c.detail || !reflect.DeepEqual(r.Unknowns, []Unknown{{"snapshot-" + c.detail, "listener visibility is limited"}}) {
				t.Errorf("%+v: detail %q unknowns %v, want %q", c.s, r.Findings[0].Detail, r.Unknowns, c.detail)
			}
		}
		c.s.Listeners = []listener.Observed{foreign("127.0.0.1", 80)}
		r = Run(Input{cfg("Listen 127.0.0.1:80"), c.s, selected})
		if count(r, ListenForeign) != 1 || r.Complete != (c.detail == "") {
			t.Errorf("%+v with a conflict: complete=%v %v", c.s, r.Complete, codes(r))
		}
	}
}

func TestInvalidConfiguration(t *testing.T) {
	empty := snap(listener.Complete)
	good := cfg("Listen 127.0.0.1:80").Listens[0]
	bare := cfg("Listen 80")

	if r := Run(Input{bare, empty, selected}); r.Outcome() != "clear" {
		t.Errorf("a configured bare port is valid: %s %v", r.Outcome(), codes(r))
	}
	cases := map[string]apacheconf.Config{
		"no Listen":            cfg("ServerName x"),
		"port 0":               {State: listener.Complete, Listens: []apacheconf.Listen{{}}},
		"two entries, port 0":  {State: listener.Complete, Listens: []apacheconf.Listen{{Line: 1}, {Line: 2}, good}},
		"no state":             {Listens: []apacheconf.Listen{good}},
		"complete with issues": {State: listener.Complete, Listens: []apacheconf.Listen{good}, Issues: []apacheconf.Issue{{Kind: apacheconf.IssueInclude, Line: 2}}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r := Run(Input{c, empty, selected})
			wantIncomplete(t, r, ConfigIncomplete)
			if count(r, ListenDuplicate) != 0 {
				t.Errorf("invalid entries reported as duplicates: %v", codes(r))
			}
			if slices.Contains(c.Listens, good) {
				r = Run(Input{c, snap(listener.Complete, foreign("127.0.0.1", 80)), selected})
				if count(r, ListenForeign) != 1 {
					t.Errorf("valid Listen lost: %v", codes(r))
				}
			}
		})
	}
}

// Text from an unlisted issue kind must not reach the result.
func TestUnlistedIssueKindIsNotRepeated(t *testing.T) {
	c := cfg("Listen 127.0.0.1:80")
	c.State, c.Issues = listener.Partial, []apacheconf.Issue{{Kind: `C:\Users\canary`, Line: 1}}
	r := Run(Input{c, snap(listener.Complete), selected})
	wantIncomplete(t, r, ConfigIncomplete)
	if r.Findings[0].Detail != "malformed" || !reflect.DeepEqual(r.Unknowns, []Unknown{{"config-malformed", "configuration cannot be fully modeled"}}) {
		t.Errorf("got %+v %v", r.Findings[0], r.Unknowns)
	}
}

// FuzzRunFailsClosed builds evidence of any quality and checks the rules that
// must hold for all of it.
func FuzzRunFailsClosed(f *testing.F) {
	f.Add("Listen 127.0.0.1:80", uint8(1), []byte{}, []byte{0}, true)
	f.Add("Listen 80", uint8(1), []byte{}, []byte{1, 2, 3, 4, 5, 6, 7}, true)
	f.Add("Listen [::]:80\nListen 0", uint8(2), []byte{2, 2, 1}, []byte{1, 1, 5}, false)
	f.Add("Listen 127.0.0.1:80\nListen 127.0.0.1:80", uint8(0), []byte{0}, []byte{6}, true)
	f.Add("", uint8(200), []byte{200}, []byte{}, false)
	f.Add("Listen 80", uint8(1), []byte{}, []byte{8, 9, 10, 11, 1}, true)
	mixedInstall, mixedService := xampp("127.0.0.1", 80, selected), foreign("127.0.0.1", 80)
	mixedInstall.Owner.Attestation.Label, mixedService.Owner.Attestation.InstallRef = "svc", selected
	paddedLabel := foreign("127.0.0.1", 80)
	paddedLabel.Owner.Attestation.Label = " svc"
	pool := []listener.Observed{
		foreign("127.0.0.2", 80), foreign("127.0.0.1", 80), foreign("::", 80), xampp("127.0.0.1", 80, selected),
		xampp("0.0.0.0", 80, "inst-b"), xampp("127.0.0.1", 80, ""), {}, {Endpoint: ep("", 80)},
		xampp("127.0.0.1", 80, selected+" "), mixedInstall, mixedService, paddedLabel,
	}
	const firstBad, firstMalformedOwner = 6, 8
	f.Fuzz(func(t *testing.T, conf string, state uint8, reasons, entries []byte, withRef bool) {
		if len(entries) > 32 || len(reasons) > 32 || len(conf) > 1<<12 {
			return
		}
		in := Input{Config: cfg(conf), Snapshot: listener.Snapshot{Completeness: listener.Completeness(state)}}
		if withRef {
			in.SelectedRef = selected
		}
		for _, r := range reasons {
			in.Snapshot.Reasons = append(in.Snapshot.Reasons, listener.Reason(r))
		}
		bad := false
		var anonymous []listener.Observed // the same, without the malformed identities
		for _, e := range entries {
			i := int(e) % len(pool)
			bad = bad || (i >= firstBad && i < firstMalformedOwner)
			o := pool[i]
			in.Snapshot.Listeners = append(in.Snapshot.Listeners, o)
			if i >= firstMalformedOwner {
				o.Owner = listener.Owner{}
			}
			anonymous = append(anonymous, o)
		}
		r := Run(in)

		// Stated independently of Coverage: 1 is the value of Complete.
		sound := state == 1 && len(reasons) == 0 && !bad && len(in.Config.Issues) == 0 && len(in.Config.Listens) > 0
		if !sound && (r.Complete || r.Outcome() != "incomplete" || count(r, NoOverlap) != 0) {
			t.Fatalf("false completeness: %+v from %+v", r, in)
		}
		if r.Complete != (len(r.Unknowns) == 0) || (r.Outcome() == "clear" && !r.Complete) {
			t.Fatalf("inconsistent result %+v", r)
		}
		if !withRef && count(r, ListenOtherInstall)+count(r, ListenSelf) != 0 {
			t.Fatalf("installation named without a selected identity: %v", codes(r))
		}

		// A malformed identity is worth exactly as much as none.
		without := in
		without.Snapshot.Listeners = anonymous
		if got := Run(without); !reflect.DeepEqual(got, r) {
			t.Fatalf("malformed identity used as evidence:\n%+v\n%+v", r, got)
		}
		if !withRef {
			blank := in
			blank.SelectedRef = " "
			if got := Run(blank); !reflect.DeepEqual(got, r) {
				t.Fatalf("blank selected reference used as evidence:\n%+v\n%+v", r, got)
			}
		}

		// Order carries no meaning.
		rev := in
		rev.Snapshot.Listeners, rev.Snapshot.Reasons = slices.Clone(in.Snapshot.Listeners), slices.Clone(in.Snapshot.Reasons)
		slices.Reverse(rev.Snapshot.Listeners)
		slices.Reverse(rev.Snapshot.Reasons)
		if got := Run(rev); !reflect.DeepEqual(got, r) {
			t.Fatalf("order changed the result:\n%+v\n%+v", r, got)
		}

		// A malformed entry can only take certainty away, never a conflict.
		worse := in
		worse.Snapshot.Listeners = append(slices.Clone(in.Snapshot.Listeners), listener.Observed{})
		got := Run(worse)
		if got.Complete || count(got, NoOverlap) != 0 {
			t.Fatalf("malformed entry accepted: %+v", got)
		}
		for _, c := range []Code{ListenForeign, ListenOtherInstall, ListenSelf, ListenDuplicate, OwnerUnknown, DualStackUnknown} {
			if count(got, c) != count(r, c) {
				t.Fatalf("malformed entry changed %s: %v, was %v", c, codes(got), codes(r))
			}
		}

		// Losing the acquisition itself cannot clear anything.
		lost := in
		lost.Snapshot = listener.Snapshot{}
		if Run(lost).Complete {
			t.Fatal("complete without a snapshot")
		}
	})
}
