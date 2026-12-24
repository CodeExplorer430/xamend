package diagnose

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/CodeExplorer430/xamend/internal/listener"
)

func TestAmbiguousIdentityCannotClaimOwnership(t *testing.T) {
	conf := cfg("Listen 127.0.0.1:80")
	mixed := xampp("127.0.0.1", 80, selected)
	mixed.Owner.Attestation.Label = "svc"
	service := foreign("127.0.0.1", 80)
	service.Owner.Attestation.InstallRef = selected
	blank := foreign("127.0.0.1", 80)
	blank.Owner.Attestation.Label = "  "
	for _, tc := range []struct {
		name string
		ref  string
		obs  listener.Observed
	}{
		{"both blank", " ", xampp("127.0.0.1", 80, " ")},
		{"blank selected", "\t", xampp("127.0.0.1", 80, selected)},
		{"blank observed", selected, xampp("127.0.0.1", 80, "\u00a0")},
		{"padded", selected, xampp("127.0.0.1", 80, selected+" ")},
		{"path as identity", "/tmp/canary", xampp("127.0.0.1", 80, "/tmp/canary")},
		{"mixed installation", selected, mixed},
		{"mixed service", selected, service},
		{"blank label", selected, blank},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := Run(Input{conf, snap(listener.Complete, tc.obs), tc.ref})
			wantIncomplete(t, r, OwnerUnknown)
			if len(r.Findings) != 1 || r.Findings[0].Label != "" {
				t.Fatal("unverified attribution or label")
			}
		})
	}
}

func TestOwnerGapOnlyAffectsRelevantListeners(t *testing.T) {
	conf := cfg("Listen 127.0.0.1:80")
	other := xampp("127.0.0.1", 81, " ")
	r := Run(Input{conf, snap(listener.Complete, other), selected})
	if r.Outcome() != "clear" || count(r, NoOverlap) != 1 {
		t.Fatal("unrelated owner obscured complete endpoint evidence")
	}
	known := foreign("127.0.0.1", 80)
	bad := xampp("127.0.0.1", 80, " ")
	r = Run(Input{conf, snap(listener.Complete, known, bad), selected})
	wantIncomplete(t, r, OwnerUnknown)
	if count(r, ListenForeign) != 1 || count(r, ListenOtherInstall) != 0 {
		t.Fatal("lost valid service evidence or claimed an unidentified installation")
	}
	r = Run(Input{conf, snap(listener.Complete, known), " "})
	if r.Outcome() != "findings" || count(r, ListenForeign) != 1 {
		t.Fatal("independent foreign evidence requires no installation reference")
	}
}

// Rejected identity text must be gone from the whole result, not only from the
// label, and a valid conflict beside it must survive in either order.
func TestRejectedIdentityLeavesNoTrace(t *testing.T) {
	const canary = "canary"
	conf := cfg("Listen 127.0.0.1:80")
	badRef := xampp("127.0.0.1", 80, `C:\Users\`+canary)
	badLabel := foreign("127.0.0.1", 80)
	badLabel.Owner.Attestation.Label = canary + "\x1b[31m"
	mixed := foreign("127.0.0.1", 80)
	mixed.Owner.Attestation.InstallRef = canary
	known := foreign("127.0.0.1", 80)
	for name, bad := range map[string]listener.Observed{"reference": badRef, "label": badLabel, "both fields": mixed} {
		t.Run(name, func(t *testing.T) {
			a := Run(Input{conf, snap(listener.Complete, known, bad), selected})
			b := Run(Input{conf, snap(listener.Complete, bad, known), selected})
			if !reflect.DeepEqual(a, b) {
				t.Errorf("order changed the result:\n%+v\n%+v", a, b)
			}
			wantIncomplete(t, a, OwnerUnknown)
			if count(a, ListenForeign) != 1 || len(a.Findings) != 2 {
				t.Errorf("want the known conflict and one unknown owner, got %v", codes(a))
			}
			if s := fmt.Sprintf("%+v", a); strings.Contains(s, canary) {
				t.Errorf("rejected text kept: %s", s)
			}
		})
	}
}
