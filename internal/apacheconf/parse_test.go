package apacheconf

import (
	"reflect"
	"strings"
	"testing"

	"github.com/CodeExplorer430/xamend/internal/listener"
)

func endpoints(c Config) []string {
	var out []string
	for _, l := range c.Listens {
		out = append(out, l.Endpoint.String())
	}
	return out
}

func kinds(c Config) []IssueKind {
	var out []IssueKind
	for _, i := range c.Issues {
		out = append(out, i.Kind)
	}
	return out
}

func TestParseValid(t *testing.T) {
	cases := []struct {
		name, in string
		want     []string
	}{
		{"bare port", "Listen 80", []string{"any:80"}},
		{"ipv4", "Listen 127.0.0.1:8080", []string{"127.0.0.1:8080"}},
		{"ipv6", "Listen [::1]:80", []string{"[::1]:80"}},
		{"wildcards", "Listen 0.0.0.0:80\nListen [::]:81", []string{"0.0.0.0:80", "[::]:81"}},
		{"case insensitive", "listen 80\nLISTEN 81", []string{"any:80", "any:81"}},
		{"crlf blanks comments", "# c\r\n\r\n  Listen\t127.0.0.1:80  \r\n   # x\r\n", []string{"127.0.0.1:80"}},
		{"other directives ignored", "ServerRoot \"${SRVROOT}\"\nListen 80\nServerName localhost", []string{"any:80"}},
		{"v4 mapped", "Listen [::ffff:127.0.0.1]:80", []string{"127.0.0.1:80"}},
		{"inner backslash is not a continuation", "DocumentRoot \"C:\\\\x\\\\\"\nListen 80", []string{"any:80"}},
		{"max port", "Listen 65535", []string{"any:65535"}},
		{"duplicates preserved", "Listen 80\nListen 80", []string{"any:80", "any:80"}},
	}
	for _, c := range cases {
		got := Parse(c.in, DefaultLimits)
		if len(got.Issues) != 0 {
			t.Errorf("%s: unexpected issues %v", c.name, got.Issues)
		}
		if !reflect.DeepEqual(endpoints(got), c.want) {
			t.Errorf("%s: got %v want %v", c.name, endpoints(got), c.want)
		}
	}
}

func TestParseLineNumbers(t *testing.T) {
	got := Parse("# a\n\nListen 80\nInclude x\n", DefaultLimits)
	if got.Listens[0].Line != 3 || got.Issues[0].Line != 4 {
		t.Errorf("lines: %+v %+v", got.Listens, got.Issues)
	}
}

func TestParseIssues(t *testing.T) {
	cases := []struct {
		name, in string
		want     IssueKind
	}{
		{"include", "Listen 80\nInclude conf/x.conf", IssueInclude},
		{"include optional", "Listen 80\nIncludeOptional conf/*.conf", IssueInclude},
		{"define", "Define PORT 80\nListen 80", IssueDefine},
		{"use", "Use Macro", IssueDefine},
		{"variable", "Listen ${PORT}", IssueVariable},
		{"section", "<IfModule mod_ssl.c>\nListen 443\n</IfModule>", IssueSection},
		{"star", "Listen *:80", IssueUnsupportedListen},
		{"star alone", "Listen *", IssueUnsupportedListen},
		{"hostname", "Listen example.test:80", IssueUnsupportedListen},
		{"protocol arg", "Listen 443 https", IssueUnsupportedListen},
		{"inline comment", "Listen 80 # web", IssueUnsupportedListen},
		{"no argument", "Listen", IssueSyntax},
		{"port zero", "Listen 0", IssueSyntax},
		{"port overflow", "Listen 65536", IssueSyntax},
		{"port huge", "Listen 99999999999999999999", IssueSyntax},
		{"negative", "Listen -1", IssueSyntax},
		{"plus", "Listen +80", IssueSyntax},
		{"hex", "Listen 0x50", IssueSyntax},
		{"bad ipv4", "Listen 256.1.1.1:80", IssueSyntax},
		{"short ipv4", "Listen 1.2.3:80", IssueSyntax},
		{"bad ipv6", "Listen [::1:80", IssueSyntax},
		{"malformed ipv6", "Listen [:::1]:80", IssueSyntax},
		{"unbracketed ipv6", "Listen ::1:80", IssueSyntax},
		{"ipv4 in brackets", "Listen [127.0.0.1]:80", IssueSyntax},
		{"zoned ipv6", "Listen [fe80::1%eth0]:80", IssueSyntax},
		{"missing port", "Listen 127.0.0.1:", IssueSyntax},
		{"control char", "Listen 80\x01", IssueSyntax},
		{"nul", "Listen 8\x000", IssueSyntax},
		{"continuation hides include", "Listen 80\nInc\\\nlude x.conf", IssueSyntax},
		{"continuation hides listen", "Listen 80\nLis\\\r\nten 81", IssueSyntax},
		{"continued comment", "Listen 80\n# old \\\nListen 81", IssueSyntax},
		{"quoted directive name", "Listen 80\n\"Include\" x.conf", IssueSyntax},
		{"single-quoted directive name", "Listen 80\n'Listen' 81", IssueSyntax},
		{"only a non-breaking space", "Listen 80\n\u00a0", IssueSyntax},
		{"non-breaking space after name", "Listen 80\nListen\u00a081", IssueSyntax},
		{"byte order mark", "\ufeffListen 80\nListen 81", IssueSyntax},
		{"no listen", "ServerName localhost", IssueNoListen},
		{"empty", "", IssueNoListen},
	}
	for _, c := range cases {
		got := Parse(c.in, DefaultLimits)
		found := false
		for _, k := range kinds(got) {
			if k == c.want {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: want issue %q, got %v (listens %v)", c.name, c.want, kinds(got), endpoints(got))
		}
	}
}

func TestParseKeepsValidListensBesideIssues(t *testing.T) {
	got := Parse("Listen 127.0.0.1:80\nListen 0\n", DefaultLimits)
	if !reflect.DeepEqual(endpoints(got), []string{"127.0.0.1:80"}) || len(got.Issues) != 1 {
		t.Errorf("got %v %v", endpoints(got), got.Issues)
	}
}

func TestParseLimits(t *testing.T) {
	lim := Limits{MaxBytes: 64, MaxLineBytes: 20, MaxDirectives: 3, MaxListeners: 2}
	cases := []struct{ name, in string }{
		{"size", strings.Repeat("# x\n", 100)},
		{"line", "Listen 80\n# " + strings.Repeat("a", 30) + "\n"},
		{"directives", "A 1\nB 2\nC 3\nD 4\n"},
		{"listeners", "Listen 1\nListen 2\nListen 3\n"},
	}
	for _, c := range cases {
		got := Parse(c.in, lim)
		if !reflect.DeepEqual(kinds(got), []IssueKind{IssueLimit}) {
			t.Errorf("%s: got %v", c.name, kinds(got))
		}
	}
	if got := Parse("Listen 1\nListen 2\n", lim); len(got.Issues) != 0 || len(got.Listens) != 2 {
		t.Errorf("at-limit input rejected: %+v", got)
	}
}

func TestParseDefaultLimitsAreDocumented(t *testing.T) {
	want := Limits{MaxBytes: 64 << 10, MaxLineBytes: 1024, MaxDirectives: 256, MaxListeners: 64}
	if DefaultLimits != want {
		t.Errorf("DefaultLimits = %+v; update docs/parser-grammar.md if intentional", DefaultLimits)
	}
}

func TestParseDeterministic(t *testing.T) {
	in := "Listen 80\nInclude x\nListen 0\nListen [::1]:81\n"
	if !reflect.DeepEqual(Parse(in, DefaultLimits), Parse(in, DefaultLimits)) {
		t.Error("non-deterministic")
	}
}

func FuzzParse(f *testing.F) {
	seeds := []string{
		"", "Listen 80", "Listen 127.0.0.1:80\r\n", "Listen [::1]:80", "Listen [::]:0",
		"Listen 65536", "Listen [:::1]:80", "Listen *:80", "Include x", "<IfModule a>\nListen 1\n</IfModule>",
		"Listen ${X}", "\x00\x01Listen 80", "Listen " + strings.Repeat("9", 2000),
		strings.Repeat("Listen 80\n", 300), "Listen 80 https", "listen\t80", "# SYNTHETIC_CANARY\nListen 80",
		"Listen [::ffff:1.2.3.4]:80", "Listen 1.2.3.4:", "Listen :80", "Listen [", "Listen []:80",
		"Listen 80\nInc\\\nlude x", "\"Include\" x\nListen 80", "\\", "\u00a0", "\ufeffListen 80",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, in string) {
		a := Parse(in, DefaultLimits)
		if len(a.Listens) > DefaultLimits.MaxListeners {
			t.Fatalf("listener cap exceeded: %d", len(a.Listens))
		}
		for _, l := range a.Listens {
			if l.Endpoint.Port() == 0 || l.Line < 1 {
				t.Fatalf("invalid listen %+v", l)
			}
		}
		for _, i := range a.Issues {
			if i.Line < 0 || i.Kind == "" {
				t.Fatalf("invalid issue %+v", i)
			}
		}
		state, _ := a.Coverage()
		if state != a.State || (state == listener.Complete) != (len(a.Issues) == 0 && len(a.Listens) > 0) {
			t.Fatalf("state %v (declared %v) does not match %d listens and issues %v", state, a.State, len(a.Listens), a.Issues)
		}
		if !reflect.DeepEqual(a, Parse(in, DefaultLimits)) {
			t.Fatal("non-deterministic")
		}
	})
}
