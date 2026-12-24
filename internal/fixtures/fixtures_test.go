package fixtures

import (
	"reflect"
	"testing"

	"github.com/CodeExplorer430/xamend/internal/listener"
)

func TestIDs(t *testing.T) {
	want := []string{"apache-clear", "apache-distinct", "apache-dual", "apache-duplicate", "apache-foreign",
		"apache-include", "apache-other-install", "apache-self", "apache-unknown"}
	if got := IDs(); !reflect.DeepEqual(got, want) {
		t.Errorf("IDs() = %v", got)
	}
	for _, id := range want {
		s, ok := Get(id)
		if !ok || s.ID != id || s.Config == "" || s.SelectedRef == "" {
			t.Errorf("Get(%q) = %+v, %v", id, s, ok)
		}
	}
}

func TestGetRejectsEverythingElse(t *testing.T) {
	for _, id := range []string{"", "apache", "APACHE-FOREIGN", "apache-foreign ", "../data/apache-foreign",
		"data/apache-foreign.conf", "apache-foreign.conf", "/etc/passwd", "..\\..\\x", "apache-foreign\x00", "apache-foreign\n"} {
		if _, ok := Get(id); ok {
			t.Errorf("Get(%q) succeeded", id)
		}
	}
}

// Fixtures declare their evidence properly: none relies on a default or on
// Coverage repairing it.
func TestFixturesDeclareTheirCoverage(t *testing.T) {
	for _, id := range IDs() {
		s, _ := Get(id)
		state, reasons := s.Snapshot.Coverage()
		want, wantReasons := listener.Complete, []listener.Reason(nil)
		if id == "apache-unknown" {
			want, wantReasons = listener.Partial, []listener.Reason{listener.ReasonPermission}
		}
		if state != want || state != s.Snapshot.Completeness || !reflect.DeepEqual(reasons, wantReasons) {
			t.Errorf("%s: coverage %v %v, want %v %v", id, state, reasons, want, wantReasons)
		}
	}
}
