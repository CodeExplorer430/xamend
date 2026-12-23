package diagnose

import (
	"fmt"
	"go/parser"
	"go/token"
	"net/netip"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/CodeExplorer430/xamend/internal/apacheconf"
	"github.com/CodeExplorer430/xamend/internal/listener"
)

const selected = "inst-selected"

func ep(addr string, port uint16) listener.Endpoint {
	var a netip.Addr
	if addr != "" {
		a = netip.MustParseAddr(addr)
	}
	e, err := listener.New(a, port)
	if err != nil {
		panic(err)
	}
	return e
}

func cfg(listens ...string) apacheconf.Config {
	return apacheconf.Parse(strings.Join(listens, "\n"), apacheconf.DefaultLimits)
}

func foreign(addr string, port uint16) listener.Observed {
	return listener.Observed{Endpoint: ep(addr, port), Owner: listener.Owner{
		ProcessName: "x", PID: 7,
		Attestation: &listener.Attestation{Kind: listener.AttestOtherService, Label: "svc"}}}
}

func xampp(addr string, port uint16, ref string) listener.Observed {
	return listener.Observed{Endpoint: ep(addr, port), Owner: listener.Owner{
		Attestation: &listener.Attestation{Kind: listener.AttestXAMPP, InstallRef: ref}}}
}

func codes(r Result) []Code {
	var out []Code
	for _, f := range r.Findings {
		out = append(out, f.Code)
	}
	return out
}

func snap(c listener.Completeness, l ...listener.Observed) listener.Snapshot {
	return listener.Snapshot{Completeness: c, Listeners: l}
}

// Severity contract, written by hand from spec 001, not from output.
var wantSeverity = map[Code]Severity{
	ListenForeign: Error, ListenOtherInstall: Error, ListenDuplicate: Error,
	OwnerUnknown: Warning, DualStackUnknown: Warning, ConfigIncomplete: Warning, SnapshotIncomplete: Warning,
	ListenSelf: Info, NoOverlap: Info,
}

func TestScenarios(t *testing.T) {
	cases := []struct {
		name    string
		in      Input
		codes   []Code
		outcome string
	}{
		{"foreign", Input{cfg("Listen 127.0.0.1:80"), snap(listener.Complete, foreign("127.0.0.1", 80)), selected},
			[]Code{ListenForeign}, "findings"},
		{"self", Input{cfg("Listen 127.0.0.1:80"), snap(listener.Complete, xampp("127.0.0.1", 80, selected)), selected},
			[]Code{ListenSelf}, "clear"},
		{"other install", Input{cfg("Listen 127.0.0.1:80"), snap(listener.Complete, xampp("127.0.0.1", 80, "inst-b")), selected},
			[]Code{ListenOtherInstall}, "findings"},
		{"clear", Input{cfg("Listen 127.0.0.1:80"), snap(listener.Complete), selected},
			[]Code{NoOverlap}, "clear"},
		{"distinct", Input{cfg("Listen 127.0.0.1:80"), snap(listener.Complete, foreign("127.0.0.2", 80)), selected},
			[]Code{NoOverlap}, "clear"},
		{"different port", Input{cfg("Listen 127.0.0.1:80"), snap(listener.Complete, foreign("127.0.0.1", 81)), selected},
			[]Code{NoOverlap}, "clear"},
		{"duplicate", Input{cfg("Listen 127.0.0.1:80", "Listen 127.0.0.1:80"), snap(listener.Complete), selected},
			[]Code{ListenDuplicate}, "findings"},
		{"unknown owner partial", Input{cfg("Listen 127.0.0.1:80"),
			snap(listener.Partial, listener.Observed{Endpoint: ep("127.0.0.1", 80), Owner: listener.Owner{Hidden: true, ProcessName: "httpd", PID: 1}}), selected},
			[]Code{OwnerUnknown, SnapshotIncomplete}, "incomplete"},
		{"name and pid only is unknown", Input{cfg("Listen 127.0.0.1:80"),
			snap(listener.Complete, listener.Observed{Endpoint: ep("127.0.0.1", 80), Owner: listener.Owner{ProcessName: "httpd", PID: 1}}), selected},
			[]Code{OwnerUnknown}, "incomplete"},
		{"dual stack", Input{cfg("Listen [::]:80"), snap(listener.Complete, foreign("127.0.0.1", 80)), selected},
			[]Code{DualStackUnknown}, "incomplete"},
		{"include", Input{cfg("Listen 127.0.0.1:80", "Include x.conf"), snap(listener.Complete), selected},
			[]Code{ConfigIncomplete}, "incomplete"},
		{"no listen", Input{cfg("ServerName x"), snap(listener.Complete), selected},
			[]Code{ConfigIncomplete}, "incomplete"},
		{"unavailable", Input{cfg("Listen 80"), snap(listener.Unavailable), selected},
			[]Code{SnapshotIncomplete}, "incomplete"},
		{"finding retained when incomplete", Input{cfg("Listen 127.0.0.1:80", "Include x"), snap(listener.Complete, foreign("127.0.0.1", 80)), selected},
			[]Code{ListenForeign, ConfigIncomplete}, "incomplete"},
		{"bare port covers v6 specific", Input{cfg("Listen 80"), snap(listener.Complete, foreign("::1", 80)), selected},
			[]Code{ListenForeign}, "findings"},
	}
	for _, c := range cases {
		got := Run(c.in)
		if !reflect.DeepEqual(codes(got), c.codes) {
			t.Errorf("%s: codes %v, want %v", c.name, codes(got), c.codes)
		}
		if got.Outcome() != c.outcome {
			t.Errorf("%s: outcome %s, want %s", c.name, got.Outcome(), c.outcome)
		}
		for _, f := range got.Findings {
			if want, ok := wantSeverity[f.Code]; !ok || f.Severity != want {
				t.Errorf("%s: %s has severity %v, want %v", c.name, f.Code, f.Severity, want)
			}
		}
		if got.Complete != (len(got.Unknowns) == 0) {
			t.Errorf("%s: Complete inconsistent with Unknowns", c.name)
		}
	}
}

// Changing only owner identity must flip the classification.
func TestOwnerIdentityFlipsClassification(t *testing.T) {
	base := func(a *listener.Attestation) Result {
		o := listener.Observed{Endpoint: ep("127.0.0.1", 80), Owner: listener.Owner{ProcessName: "httpd", PID: 42, Attestation: a}}
		return Run(Input{cfg("Listen 127.0.0.1:80"), snap(listener.Complete, o), selected})
	}
	cases := []struct {
		a    *listener.Attestation
		want Code
	}{
		{&listener.Attestation{Kind: listener.AttestXAMPP, InstallRef: selected}, ListenSelf},
		{&listener.Attestation{Kind: listener.AttestXAMPP, InstallRef: "inst-b"}, ListenOtherInstall},
		{&listener.Attestation{Kind: listener.AttestOtherService, Label: "svc"}, ListenForeign},
		{nil, OwnerUnknown},
	}
	for _, c := range cases {
		if got := codes(base(c.a)); len(got) != 1 || got[0] != c.want {
			t.Errorf("attestation %+v: got %v want %v", c.a, got, c.want)
		}
	}
	// Same process name and PID everywhere: they never decide anything.
}

func TestFindingsCarryNoProcessIdentity(t *testing.T) {
	o := foreign("127.0.0.1", 80)
	o.Owner.ProcessName, o.Owner.PID = "procname-canary", 987654
	r := Run(Input{cfg("Listen 127.0.0.1:80"), snap(listener.Complete, o), selected})
	if s := fmt.Sprintf("%+v", r); strings.Contains(s, "procname-canary") || strings.Contains(s, "987654") {
		t.Errorf("process identity leaked into result: %s", s)
	}
}

func permutations(n int) [][]int {
	if n == 1 {
		return [][]int{{0}}
	}
	var out [][]int
	for _, p := range permutations(n - 1) {
		for i := 0; i <= len(p); i++ {
			q := append(append(append([]int{}, p[:i]...), n-1), p[i:]...)
			out = append(out, q)
		}
	}
	return out
}

func TestOrderIndependence(t *testing.T) {
	lines := []string{"Listen 127.0.0.1:80", "Listen 127.0.0.1:80", "Listen [::]:81", "Listen 0.0.0.0:82"}
	obs := []listener.Observed{foreign("127.0.0.1", 80), xampp("0.0.0.0", 82, "inst-b"), foreign("10.0.0.1", 81), xampp("127.0.0.1", 80, selected)}
	var want *Result
	for _, lp := range permutations(len(lines)) {
		for _, op := range permutations(len(obs)) {
			var ls []string
			var ol []listener.Observed
			for _, i := range lp {
				ls = append(ls, lines[i])
			}
			for _, i := range op {
				ol = append(ol, obs[i])
			}
			c := cfg(ls...)
			// Line numbers follow input order; normalize so only order of
			// evaluation is under test.
			for i := range c.Listens {
				c.Listens[i].Line = 1
			}
			got := Run(Input{c, snap(listener.Complete, ol...), selected})
			if want == nil {
				want = &got
				continue
			}
			if !reflect.DeepEqual(*want, got) {
				t.Fatalf("order changed result:\n%+v\n%+v", *want, got)
			}
		}
	}
}

func TestSeverityOrdering(t *testing.T) {
	r := Run(Input{cfg("Listen 127.0.0.1:80", "Listen 127.0.0.1:81", "Include x"),
		snap(listener.Complete, foreign("127.0.0.1", 80), xampp("127.0.0.1", 81, selected)), selected})
	want := []Code{ListenForeign, ConfigIncomplete, ListenSelf}
	if !reflect.DeepEqual(codes(r), want) {
		t.Errorf("order %v want %v", codes(r), want)
	}
}

// Several different problems at once: each listener keeps its own owner class,
// endpoint and label, and the unknown one does not hide the known ones.
func TestSimultaneousFindings(t *testing.T) {
	hidden := listener.Observed{Endpoint: ep("127.0.0.1", 83), Owner: listener.Owner{Hidden: true}}
	r := Run(Input{
		cfg("Listen 127.0.0.1:80", "Listen 127.0.0.1:81", "Listen 127.0.0.1:82", "Listen 127.0.0.1:83", "Listen 127.0.0.1:84", "Listen 127.0.0.1:84"),
		snap(listener.Complete, hidden, xampp("127.0.0.1", 82, selected), xampp("127.0.0.1", 81, "inst-b"), foreign("0.0.0.0", 80)), selected})
	want := []Finding{
		{ListenDuplicate, Error, "127.0.0.1:84", "", "", []int{5, 6}, ""},
		{ListenForeign, Error, "127.0.0.1:80", "0.0.0.0:80", "svc", []int{1}, ""},
		{ListenOtherInstall, Error, "127.0.0.1:81", "127.0.0.1:81", "inst-b", []int{2}, ""},
		{OwnerUnknown, Warning, "127.0.0.1:83", "127.0.0.1:83", "", []int{4}, ""},
		{ListenSelf, Info, "127.0.0.1:82", "127.0.0.1:82", selected, []int{3}, ""},
	}
	if !reflect.DeepEqual(r.Findings, want) {
		t.Errorf("findings:\n got %+v\nwant %+v", r.Findings, want)
	}
	if r.Outcome() != "incomplete" || len(r.Unknowns) != 1 {
		t.Errorf("outcome %s, unknowns %v", r.Outcome(), r.Unknowns)
	}
}

// Two owners can be reported for one endpoint; order must still be stable.
func TestSameEndpointDifferentOwnersIsOrderIndependent(t *testing.T) {
	a, b := foreign("127.0.0.1", 80), foreign("127.0.0.1", 80)
	b.Owner.Attestation = &listener.Attestation{Kind: listener.AttestOtherService, Label: "another"}
	c := cfg("Listen 127.0.0.1:80")
	x, y := Run(Input{c, snap(listener.Complete, a, b), selected}), Run(Input{c, snap(listener.Complete, b, a), selected})
	if len(x.Findings) != 2 || !reflect.DeepEqual(x, y) {
		t.Errorf("observation order changed the result:\n%+v\n%+v", x, y)
	}
}

// Whatever makes evidence incomplete, there is never an all-clear, and a known
// foreign listener is still reported.
func TestIncompleteEvidenceNeverClearsAndKeepsKnownFindings(t *testing.T) {
	const listen = "Listen 127.0.0.1:80"
	var tooMany []string
	for i := 0; i <= apacheconf.DefaultLimits.MaxDirectives; i++ {
		tooMany = append(tooMany, "ServerName x")
	}
	cases := map[string]struct {
		line string
		c    listener.Completeness
	}{
		"include":              {"Include x", listener.Complete},
		"define":               {"Define P 80", listener.Complete},
		"variable":             {"Listen ${P}", listener.Complete},
		"section":              {"<IfModule x>", listener.Complete},
		"unsupported listen":   {"Listen *:81", listener.Complete},
		"syntax":               {"Listen 0", listener.Complete},
		"continuation":         {"Inc\\\nlude x", listener.Complete},
		"quoted directive":     {"\"Include\" x", listener.Complete},
		"limit":                {strings.Join(tooMany, "\n"), listener.Complete},
		"partial snapshot":     {"", listener.Partial},
		"unavailable snapshot": {"", listener.Unavailable},
	}
	for name, c := range cases {
		for _, obs := range [][]listener.Observed{nil, {foreign("127.0.0.1", 80)}} {
			r := Run(Input{cfg(listen, c.line), snap(c.c, obs...), selected})
			has := map[Code]bool{}
			for _, code := range codes(r) {
				has[code] = true
			}
			if has[NoOverlap] || r.Complete || r.Outcome() != "incomplete" {
				t.Errorf("%s: false all-clear: %+v", name, r)
			}
			if has[ListenForeign] != (len(obs) == 1) {
				t.Errorf("%s: known finding lost or invented: %v", name, codes(r))
			}
		}
	}
}

// Every production package may import only these standard library packages.
// An allowlist means any new route to the host, network or processes fails here.
// All files are parsed, so OS-specific file suffixes cannot hide an import.
func TestPureLayerBoundaries(t *testing.T) {
	const module = "github.com/CodeExplorer430/xamend/internal/"
	allowed := map[string]string{
		".":                "fmt sort strings " + module + "apacheconf " + module + "listener",
		"../listener":      "errors net/netip strconv",
		"../apacheconf":    "net/netip strconv strings " + module + "listener",
		"../fixtures":      "embed net/netip sort " + module + "listener",
		"../report":        "bytes encoding/json fmt strings " + module + "diagnose",
		"../cli":           "flag fmt io strings " + module + "apacheconf " + module + "diagnose " + module + "fixtures " + module + "report",
		"../../cmd/xamend": "os " + module + "cli",
	}
	dirs, err := filepath.Glob("../*")
	if err != nil || len(dirs) != len(allowed)-1 {
		t.Fatalf("internal packages %v do not match the allowlist (%v)", dirs, err)
	}
	for dir, list := range allowed {
		ok := map[string]bool{}
		for _, p := range strings.Fields(list) {
			ok[p] = true
		}
		files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
		seen := 0
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			seen++
			tree, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, imp := range tree.Imports {
				if p := strings.Trim(imp.Path.Value, `"`); !ok[p] {
					t.Errorf("%s imports %s, which is not allowlisted", f, p)
				}
			}
		}
		if seen == 0 {
			t.Errorf("no source files found in %s", dir)
		}
	}
}
