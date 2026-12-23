// Package apacheconf is a bounded parser for a tiny, documented subset of
// Apache configuration (the Listen directive). It is not a general Apache
// parser: anything it cannot model becomes an Issue so callers can treat the
// result as incomplete. See docs/parser-grammar.md.
package apacheconf

import (
	"net/netip"
	"strconv"
	"strings"

	"github.com/CodeExplorer430/xamend/internal/listener"
)

// Limits bound parser work. Exceeding any yields an IssueLimit.
type Limits struct {
	MaxBytes      int
	MaxLineBytes  int
	MaxDirectives int
	MaxListeners  int
}

// DefaultLimits are documented in docs/parser-grammar.md.
var DefaultLimits = Limits{MaxBytes: 64 << 10, MaxLineBytes: 1024, MaxDirectives: 256, MaxListeners: 64}

// IssueKind classifies why configuration coverage is incomplete.
type IssueKind string

const (
	IssueInclude           IssueKind = "include"
	IssueDefine            IssueKind = "define"
	IssueVariable          IssueKind = "variable"
	IssueSection           IssueKind = "section"
	IssueUnsupportedListen IssueKind = "unsupported-listen"
	IssueSyntax            IssueKind = "syntax"
	IssueLimit             IssueKind = "limit"
	IssueNoListen          IssueKind = "no-listen"
	IssueNotAcquired       IssueKind = "not-acquired" // no configuration was parsed
	IssueMalformed         IssueKind = "malformed"    // contradictory Config, see Coverage
)

func (k IssueKind) listed() bool {
	switch k {
	case IssueInclude, IssueDefine, IssueVariable, IssueSection, IssueUnsupportedListen, IssueSyntax,
		IssueLimit, IssueNoListen, IssueNotAcquired, IssueMalformed:
		return true
	}
	return false
}

// Issue carries a kind and a line number only, never raw text.
type Issue struct {
	Kind IssueKind
	Line int // 1-based; 0 when not tied to a line
}

// Listen is a validated Listen directive.
type Listen struct {
	Endpoint listener.Endpoint
	Line     int
}

// Config is the modeled result. State is what the parser declares and Issues
// are its reasons; Coverage says what that is worth.
type Config struct {
	State   listener.Completeness
	Listens []Listen
	Issues  []Issue
}

// Coverage validates the configuration and returns its effective state with
// the issues behind it. Rules must use this and never read State directly.
func (c Config) Coverage() (listener.Completeness, []Issue) {
	wellFormed := c.State != listener.Complete || len(c.Listens) > 0
	var issues []Issue
	for _, i := range c.Issues {
		if !i.Kind.listed() {
			wellFormed = false // its text is not trusted, so it is not passed on
			continue
		}
		issues = append(issues, i)
	}
	for _, l := range c.Listens {
		wellFormed = wellFormed && l.Endpoint.Port() != 0
	}
	state := listener.Effective(c.State, len(c.Issues), len(c.Listens), wellFormed)
	switch state {
	case listener.CompletenessUnknown:
		issues = append(issues, Issue{IssueNotAcquired, 0})
	case listener.Invalid:
		issues = append(issues, Issue{IssueMalformed, 0})
	}
	return state, issues
}

// Parse never panics and never returns an error; problems become Issues.
func Parse(text string, lim Limits) Config {
	if len(text) > lim.MaxBytes {
		return Config{State: listener.Unavailable, Issues: []Issue{{IssueLimit, 0}}}
	}
	// Set here, so that no return path inside parse can forget it.
	cfg := parse(text, lim)
	cfg.State = listener.Partial
	if len(cfg.Issues) == 0 {
		cfg.State = listener.Complete
	}
	return cfg
}

func parse(text string, lim Limits) Config {
	var cfg Config
	directives := 0
	for i, line := range strings.Split(text, "\n") {
		n := i + 1
		line = strings.TrimSuffix(line, "\r")
		if len(line) > lim.MaxLineBytes {
			cfg.Issues = append(cfg.Issues, Issue{IssueLimit, n})
			return cfg
		}
		// Apache joins a line ending in "\" with the next one (even a comment), so
		// a directive could be hidden across the break.
		if hasControl(line) || strings.HasSuffix(line, `\`) {
			cfg.Issues = append(cfg.Issues, Issue{IssueSyntax, n})
			continue
		}
		line = strings.Trim(line, " \t")
		if line == "" || line[0] == '#' {
			continue
		}
		directives++
		if directives > lim.MaxDirectives {
			cfg.Issues = append(cfg.Issues, Issue{IssueLimit, n})
			return cfg
		}
		if line[0] == '<' {
			cfg.Issues = append(cfg.Issues, Issue{IssueSection, n})
			continue
		}
		// Not strings.Fields: it also splits on Unicode spaces, Apache does not.
		tok := strings.FieldsFunc(line, func(r rune) bool { return r == ' ' || r == '\t' })
		if !plainName(tok[0]) {
			cfg.Issues = append(cfg.Issues, Issue{IssueSyntax, n})
			continue
		}
		switch strings.ToLower(tok[0]) {
		case "include", "includeoptional":
			cfg.Issues = append(cfg.Issues, Issue{IssueInclude, n})
		case "define", "undefine", "use":
			cfg.Issues = append(cfg.Issues, Issue{IssueDefine, n})
		case "listen":
			if len(cfg.Listens) >= lim.MaxListeners {
				cfg.Issues = append(cfg.Issues, Issue{IssueLimit, n})
				return cfg
			}
			if ep, kind := parseListen(tok[1:]); kind != "" {
				cfg.Issues = append(cfg.Issues, Issue{kind, n})
			} else {
				cfg.Listens = append(cfg.Listens, Listen{ep, n})
			}
		}
	}
	if len(cfg.Listens) == 0 && len(cfg.Issues) == 0 {
		cfg.Issues = append(cfg.Issues, Issue{IssueNoListen, 0})
	}
	return cfg
}

func hasControl(s string) bool {
	for i := 0; i < len(s); i++ {
		if c := s[i]; (c < 0x20 && c != '\t') || c == 0x7f {
			return true
		}
	}
	return false
}

// plainName is false for quoted names (valid in Apache), a byte order mark or
// lookalike characters: such a line could be a Listen or Include in disguise.
func plainName(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c != '_' && (c < '0' || c > '9') && (c < 'A' || c > 'Z') && (c < 'a' || c > 'z') {
			return false
		}
	}
	return true
}

// parseListen returns an issue kind ("" on success).
func parseListen(args []string) (listener.Endpoint, IssueKind) {
	var zero listener.Endpoint
	if len(args) == 0 {
		return zero, IssueSyntax
	}
	if strings.Contains(args[0], "${") {
		return zero, IssueVariable
	}
	if len(args) > 1 {
		return zero, IssueUnsupportedListen // protocol argument or trailing text
	}
	arg := args[0]
	if arg == "*" {
		return zero, IssueUnsupportedListen
	}
	var host, port string
	switch {
	case arg[0] == '[':
		end := strings.Index(arg, "]:")
		if end < 0 {
			return zero, IssueSyntax
		}
		host, port = arg[1:end], arg[end+2:]
		a, err := netip.ParseAddr(host)
		if err != nil || !a.Is6() || a.Zone() != "" {
			return zero, IssueSyntax
		}
		return build(a, port)
	case strings.Contains(arg, ":"):
		i := strings.LastIndex(arg, ":")
		host, port = arg[:i], arg[i+1:]
		if strings.Contains(host, ":") {
			return zero, IssueSyntax // unbracketed IPv6
		}
		if host == "*" || isHostname(host) {
			return zero, IssueUnsupportedListen
		}
		a, err := netip.ParseAddr(host)
		if err != nil || !a.Is4() {
			return zero, IssueSyntax
		}
		return build(a, port)
	default:
		return build(netip.Addr{}, arg)
	}
}

// isHostname is true for names containing a letter that are not IP literals.
func isHostname(s string) bool {
	letter := false
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
			letter = true
		case r >= '0' && r <= '9', r == '.', r == '-':
		default:
			return false
		}
	}
	return letter
}

func build(a netip.Addr, port string) (listener.Endpoint, IssueKind) {
	var zero listener.Endpoint
	if port == "" || len(port) > 5 {
		return zero, IssueSyntax
	}
	for i := 0; i < len(port); i++ {
		if port[i] < '0' || port[i] > '9' {
			return zero, IssueSyntax
		}
	}
	p, err := strconv.ParseUint(port, 10, 16)
	if err != nil || p == 0 {
		return zero, IssueSyntax
	}
	ep, err := listener.New(a, uint16(p))
	if err != nil {
		return zero, IssueSyntax
	}
	return ep, ""
}
