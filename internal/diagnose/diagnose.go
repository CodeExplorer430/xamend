// Package diagnose holds the pure, deterministic rules. It knows nothing
// about scenarios, I/O or presentation: input is a parsed config, a typed
// listener snapshot and the selected installation reference.
package diagnose

import (
	"fmt"
	"sort"
	"strings"

	"github.com/CodeExplorer430/xamend/internal/apacheconf"
	"github.com/CodeExplorer430/xamend/internal/listener"
)

// Severity orders findings: Error is actionable.
type Severity uint8

const (
	Info Severity = iota
	Warning
	Error
)

func (s Severity) String() string {
	switch s {
	case Info:
		return "info"
	case Warning:
		return "warning"
	case Error:
		return "error"
	}
	return "invalid"
}

// Code is a stable finding identifier (public contract).
type Code string

const (
	ListenForeign      Code = "XA-APACHE-LISTEN-FOREIGN"
	ListenOtherInstall Code = "XA-APACHE-LISTEN-OTHER-INSTALL"
	ListenSelf         Code = "XA-APACHE-LISTEN-SELF"
	ListenDuplicate    Code = "XA-APACHE-LISTEN-DUPLICATE"
	NoOverlap          Code = "XA-APACHE-NO-OVERLAP"
	OwnerUnknown       Code = "XA-APACHE-OWNER-UNKNOWN"
	DualStackUnknown   Code = "XA-APACHE-DUALSTACK-UNKNOWN"
	ConfigIncomplete   Code = "XA-APACHE-CONFIG-INCOMPLETE"
	SnapshotIncomplete Code = "XA-APACHE-SNAPSHOT-INCOMPLETE"
)

// Finding is structured fact; wording belongs to the report layer.
type Finding struct {
	Code       Code
	Severity   Severity
	Configured string // configured endpoint, display form
	Observed   string // observed endpoint, display form
	Label      string // attested owner label or opaque install ref (unsanitized)
	Lines      []int  // config line numbers
	Detail     string // sorted issue kinds, snapshot state or counts
}

// Unknown names something the evidence could not settle.
type Unknown struct {
	Code   string
	Detail string
}

// Input is everything the rules may use.
type Input struct {
	Config      apacheconf.Config
	Snapshot    listener.Snapshot
	SelectedRef string
}

// Result: Complete is false whenever any Unknown remains. Known findings are
// retained either way.
type Result struct {
	Findings []Finding
	Unknowns []Unknown
	Complete bool
}

// Run applies the rules. Output order is independent of input order.
func Run(in Input) Result {
	var r Result
	if state, issues := in.Config.Coverage(); state != listener.Complete {
		r.configIssues(issues)
	}
	if state, _ := in.Snapshot.Coverage(); state != listener.Complete {
		r.add(Finding{Code: SnapshotIncomplete, Severity: Warning, Detail: state.String()})
		r.unknown("snapshot-"+state.String(), "listener visibility is limited")
	}

	unique, dups := configured(in.Config)
	for _, d := range dups {
		r.add(Finding{Code: ListenDuplicate, Severity: Error, Configured: d.ep.String(), Lines: d.lines})
	}

	overlaps := 0
	for _, cfg := range unique {
		for _, obs := range in.Snapshot.Listeners {
			if !obs.Valid() {
				continue // already counted against coverage
			}
			switch listener.Overlaps(cfg.ep, obs.Endpoint) {
			case listener.No:
			case listener.Yes:
				overlaps++
				r.owned(cfg, obs, in.SelectedRef)
			default:
				overlaps++
				r.add(Finding{Code: DualStackUnknown, Severity: Warning, Configured: cfg.ep.String(),
					Observed: obs.Endpoint.String(), Lines: cfg.lines})
				r.unknown("dual-stack", cfg.ep.String()+" vs "+obs.Endpoint.String())
			}
		}
	}

	r.Complete = len(r.Unknowns) == 0
	if r.Complete && overlaps == 0 && len(dups) == 0 && len(unique) > 0 {
		r.add(Finding{Code: NoOverlap, Severity: Info,
			Detail: fmt.Sprintf("%d configured, %d observed", len(unique), len(in.Snapshot.Listeners))})
	}
	r.sort()
	return r
}

func (r *Result) add(f Finding) { r.Findings = append(r.Findings, f) }

func (r *Result) unknown(code, detail string) {
	for _, u := range r.Unknowns {
		if u.Code == code && u.Detail == detail {
			return
		}
	}
	r.Unknowns = append(r.Unknowns, Unknown{code, detail})
}

func (r *Result) configIssues(issues []apacheconf.Issue) {
	byKind := map[apacheconf.IssueKind][]int{}
	var all []int
	for _, i := range issues {
		byKind[i.Kind] = append(byKind[i.Kind], i.Line)
		if i.Line > 0 {
			all = append(all, i.Line)
		}
	}
	var kinds []string
	for k := range byKind {
		kinds = append(kinds, string(k))
		r.unknown("config-"+string(k), "configuration cannot be fully modeled")
	}
	sort.Strings(kinds)
	sort.Ints(all)
	r.add(Finding{Code: ConfigIncomplete, Severity: Warning, Lines: all, Detail: strings.Join(kinds, ",")})
}

func (r *Result) owned(cfg cfgEndpoint, obs listener.Observed, selected string) {
	f := Finding{Configured: cfg.ep.String(), Observed: obs.Endpoint.String(), Lines: cfg.lines}
	if a := obs.Owner.Attestation; a != nil {
		f.Label = a.Label
		if a.Kind == listener.AttestXAMPP {
			f.Label = a.InstallRef
		}
	}
	switch obs.Owner.Classify(selected) {
	case listener.OwnerSelected:
		f.Code, f.Severity = ListenSelf, Info
	case listener.OwnerOtherInstall:
		f.Code, f.Severity = ListenOtherInstall, Error
	case listener.OwnerForeign:
		f.Code, f.Severity = ListenForeign, Error
	default:
		f.Code, f.Severity, f.Label = OwnerUnknown, Warning, ""
		r.unknown("owner", "owner of "+obs.Endpoint.String()+" not identified")
	}
	r.add(f)
}

type cfgEndpoint struct {
	ep    listener.Endpoint
	lines []int
}

// configured groups valid Listen directives by normalized endpoint, in
// deterministic order, and reports those declared more than once.
func configured(c apacheconf.Config) (unique, dups []cfgEndpoint) {
	idx := map[string]*cfgEndpoint{}
	var order []string
	for _, l := range c.Listens {
		if l.Endpoint.Port() == 0 {
			continue // already counted against coverage
		}
		k := l.Endpoint.String()
		if idx[k] == nil {
			idx[k] = &cfgEndpoint{ep: l.Endpoint}
			order = append(order, k)
		}
		idx[k].lines = append(idx[k].lines, l.Line)
	}
	sort.Strings(order)
	for _, k := range order {
		e := idx[k]
		sort.Ints(e.lines)
		unique = append(unique, *e)
		if len(e.lines) > 1 {
			dups = append(dups, *e)
		}
	}
	return unique, dups
}

func (r *Result) sort() {
	sort.SliceStable(r.Findings, func(i, j int) bool {
		a, b := r.Findings[i], r.Findings[j]
		switch {
		case a.Severity != b.Severity:
			return a.Severity > b.Severity
		case a.Code != b.Code:
			return a.Code < b.Code
		case a.Configured != b.Configured:
			return a.Configured < b.Configured
		case a.Observed != b.Observed:
			return a.Observed < b.Observed
		case a.Detail != b.Detail:
			return a.Detail < b.Detail
		}
		return a.Label < b.Label
	})
	sort.Slice(r.Unknowns, func(i, j int) bool {
		a, b := r.Unknowns[i], r.Unknowns[j]
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		return a.Detail < b.Detail
	})
}

// Outcome summarizes a result: "incomplete" outranks "findings" outranks "clear".
// A severity outside the list counts as actionable.
func (r Result) Outcome() string {
	if !r.Complete || len(r.Unknowns) > 0 {
		return "incomplete"
	}
	for _, f := range r.Findings {
		if f.Severity >= Error {
			return "findings"
		}
	}
	return "clear"
}
