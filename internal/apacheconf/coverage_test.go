package apacheconf

import (
	"net/netip"
	"reflect"
	"strings"
	"testing"

	"github.com/CodeExplorer430/xamend/internal/listener"
)

// Every way out of Parse must state how much was understood.
func TestParseState(t *testing.T) {
	small := Limits{MaxBytes: 64, MaxLineBytes: 20, MaxDirectives: 3, MaxListeners: 2}
	cases := []struct {
		name, in string
		lim      Limits
		want     listener.Completeness
		listens  int
	}{
		{"bare port", "Listen 80", DefaultLimits, listener.Complete, 1},
		{"address", "# c\nListen 127.0.0.1:80\nServerName x\n", DefaultLimits, listener.Complete, 1},
		{"empty", "", DefaultLimits, listener.Partial, 0},
		{"no Listen", "ServerName x", DefaultLimits, listener.Partial, 0},
		{"only an invalid Listen", "Listen 0", DefaultLimits, listener.Partial, 0},
		{"invalid beside valid", "Listen 80\nListen 0", DefaultLimits, listener.Partial, 1},
		{"unsupported syntax", "Listen 80\nInclude x", DefaultLimits, listener.Partial, 1},
		{"section", "Listen 80\n<IfModule x>", DefaultLimits, listener.Partial, 1},
		{"control character", "Listen 80\n\x01", DefaultLimits, listener.Partial, 1},
		{"line limit returns early", "Listen 80\n# " + strings.Repeat("a", 30), small, listener.Partial, 1},
		{"directive limit returns early", "Listen 80\nB 2\nC 3\nD 4", small, listener.Partial, 1},
		{"listener limit returns early", "Listen 1\nListen 2\nListen 3", small, listener.Partial, 2},
		{"too large to read", strings.Repeat("Listen 80\n", 10), small, listener.Unavailable, 0},
	}
	for _, c := range cases {
		cfg := Parse(c.in, c.lim)
		if cfg.State != c.want || len(cfg.Listens) != c.listens {
			t.Errorf("%s: state %v with %d listens, want %v with %d", c.name, cfg.State, len(cfg.Listens), c.want, c.listens)
		}
		// What the parser declares must survive its own validation unchanged.
		if state, issues := cfg.Coverage(); state != c.want || !reflect.DeepEqual(issues, cfg.Issues) {
			t.Errorf("%s: Coverage() = %v %v, declared %v %v", c.name, state, issues, cfg.State, cfg.Issues)
		}
	}
}

// Configurations the parser would not produce.
func TestCoverageOfHandBuiltConfig(t *testing.T) {
	endpoint := func(addr netip.Addr, port uint16) Listen {
		e, err := listener.New(addr, port)
		if err != nil {
			t.Fatal(err)
		}
		return Listen{Endpoint: e, Line: 1}
	}
	bare := []Listen{endpoint(netip.Addr{}, 80)}
	include := []Issue{{IssueInclude, 2}}
	cases := []struct {
		name  string
		c     Config
		state listener.Completeness
		want  []Issue
	}{
		{"zero value", Config{}, listener.CompletenessUnknown, []Issue{{IssueNotAcquired, 0}}},
		{"bare port", Config{State: listener.Complete, Listens: bare}, listener.Complete, nil},
		{"complete without Listen", Config{State: listener.Complete}, listener.Invalid, []Issue{{IssueMalformed, 0}}},
		{"complete with an issue", Config{State: listener.Complete, Listens: bare, Issues: include}, listener.Invalid, []Issue{{IssueInclude, 2}, {IssueMalformed, 0}}},
		{"partial without an issue", Config{State: listener.Partial, Listens: bare}, listener.Invalid, []Issue{{IssueMalformed, 0}}},
		{"unavailable with a Listen", Config{State: listener.Unavailable, Listens: bare, Issues: include}, listener.Invalid, []Issue{{IssueInclude, 2}, {IssueMalformed, 0}}},
		{"no state, with a Listen", Config{Listens: bare}, listener.Invalid, []Issue{{IssueMalformed, 0}}},
		{"port 0", Config{State: listener.Complete, Listens: append([]Listen{{}}, bare...)}, listener.Invalid, []Issue{{IssueMalformed, 0}}},
		{"unlisted state", Config{State: 200, Listens: bare}, listener.Invalid, []Issue{{IssueMalformed, 0}}},
		{"unlisted issue is not repeated", Config{State: listener.Partial, Listens: bare, Issues: []Issue{{"C:\\secret", 7}}}, listener.Invalid, []Issue{{IssueMalformed, 0}}},
	}
	for _, c := range cases {
		state, issues := c.c.Coverage()
		if state != c.state || !reflect.DeepEqual(issues, c.want) {
			t.Errorf("%s: got %v %v, want %v %v", c.name, state, issues, c.state, c.want)
		}
	}
}
