package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/CodeExplorer430/xamend/internal/diagnose"
	"github.com/CodeExplorer430/xamend/internal/fixtures"
)

var update = flag.Bool("update", false, "rewrite golden files")

var binPath string

// TestMain builds the real executable once, into a task-owned temp dir.
func TestMain(m *testing.M) {
	flag.Parse()
	dir, err := os.MkdirTemp("", "xamend-cli-test-")
	if err != nil {
		panic(err)
	}
	binPath = filepath.Join(dir, "xamend")
	if runtime.GOOS == "windows" {
		binPath += ".exe"
	}
	cmd := exec.Command("go", "build", "-trimpath", "-o", binPath, "../../cmd/xamend")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOTOOLCHAIN=local")
	if out, err := cmd.CombinedOutput(); err != nil {
		os.RemoveAll(dir)
		panic("build failed: " + string(out))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

type run struct {
	out, err string
	code     int
}

func exe(t *testing.T, cwd string, args ...string) run {
	t.Helper()
	cmd := exec.Command(binPath, args...)
	cmd.Dir = cwd
	var o, e bytes.Buffer
	cmd.Stdout, cmd.Stderr = &o, &e
	err := cmd.Run()
	code := 0
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("run failed: %v", err)
	}
	return run{o.String(), e.String(), code}
}

var expected = []struct {
	id    string
	exit  int
	codes []string // "severity:code", written by hand from spec 001
}{
	{"apache-foreign", 1, []string{"error:XA-APACHE-LISTEN-FOREIGN"}},
	{"apache-self", 0, []string{"info:XA-APACHE-LISTEN-SELF"}},
	{"apache-other-install", 1, []string{"error:XA-APACHE-LISTEN-OTHER-INSTALL"}},
	{"apache-clear", 0, []string{"info:XA-APACHE-NO-OVERLAP"}},
	{"apache-distinct", 0, []string{"info:XA-APACHE-NO-OVERLAP"}},
	{"apache-duplicate", 1, []string{"error:XA-APACHE-LISTEN-DUPLICATE"}},
	{"apache-unknown", 3, []string{"warning:XA-APACHE-OWNER-UNKNOWN", "warning:XA-APACHE-SNAPSHOT-INCOMPLETE"}},
	{"apache-dual", 3, []string{"warning:XA-APACHE-DUALSTACK-UNKNOWN"}},
	{"apache-include", 3, []string{"warning:XA-APACHE-CONFIG-INCOMPLETE"}},
}

func decode(t *testing.T, s string) map[string]any {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(s))
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, s)
	}
	if dec.More() {
		t.Fatalf("more than one JSON document on stdout:\n%s", s)
	}
	return m
}

func TestBinaryExitCodesAndFindings(t *testing.T) {
	cwd := t.TempDir()
	for _, c := range expected {
		for _, format := range []string{"text", "json"} {
			r := exe(t, cwd, "doctor", "--fixture", c.id, "--format", format)
			if r.code != c.exit {
				t.Errorf("%s/%s: exit %d, want %d\n%s%s", c.id, format, r.code, c.exit, r.out, r.err)
			}
			if r.err != "" {
				t.Errorf("%s/%s: unexpected stderr %q", c.id, format, r.err)
			}
			if format == "json" {
				m := decode(t, r.out)
				if int(m["result"].(map[string]any)["exitCode"].(float64)) != c.exit {
					t.Errorf("%s: envelope exitCode disagrees with process exit", c.id)
				}
				var got []string
				for _, f := range m["findings"].([]any) {
					o := f.(map[string]any)
					got = append(got, o["severity"].(string)+":"+o["code"].(string))
				}
				if strings.Join(got, ",") != strings.Join(c.codes, ",") {
					t.Errorf("%s: codes %v, want %v", c.id, got, c.codes)
				}
			} else {
				for _, want := range []string{"SIMULATED DATA", "Next step:", "Nothing was changed"} {
					if !strings.Contains(r.out, want) {
						t.Errorf("%s: text missing %q", c.id, want)
					}
				}
				if c.exit == 3 && !strings.Contains(r.out, "Still unknown:") {
					t.Errorf("%s: incomplete result must list what is unknown", c.id)
				}
			}
		}
	}
}

func TestDefaultFormatIsText(t *testing.T) {
	r := exe(t, t.TempDir(), "doctor", "--fixture=apache-clear")
	if r.code != 0 || !strings.HasPrefix(r.out, "Xamend doctor") {
		t.Errorf("%+v", r)
	}
	if r := exe(t, t.TempDir(), "doctor", "-fixture", "apache-clear", "-format", "json"); r.code != 0 {
		t.Errorf("single-dash flags: %+v", r)
	}
}

func TestInvalidInvocationNeverPanicsNeverGoesLive(t *testing.T) {
	long := strings.Repeat("A", 100000)
	var out, errb bytes.Buffer
	if code := Run([]string{"doctor", "--fixture", long}, &out, &errb); code != 2 || out.Len() != 0 || errb.Len() > 4000 {
		t.Errorf("100 KB argument: exit %d, %d stdout bytes, %d stderr bytes", code, out.Len(), errb.Len())
	}
	if runtime.GOOS == "windows" {
		long = long[:30000] // CreateProcess caps a command line at 32767 characters
	}
	cases := [][]string{
		{},
		{"doctor"},
		{"doctor", "--fixture"},
		{"doctor", "--fixture="},
		{"doctor", "--fixture", ""},
		{"doctor", "--fixture", "nope"},
		{"doctor", "--fixture", "../../etc/passwd"},
		{"doctor", "--fixture", "..\\..\\windows\\system32"},
		{"doctor", "--fixture", "/etc/passwd"},
		{"doctor", "--fixture", "apache-foreign\x1b[31m"},
		{"doctor", "--fixture", "apache-foreign\nINJECT"},
		{"doctor", "--fixture", "APACHE-FOREIGN"},
		{"doctor", "--fixture", "apache-foreign", "--fixture", "apache-self"},
		{"doctor", "--fixture", "apache-foreign", "--format", "xml"},
		{"doctor", "--fixture", "apache-foreign", "--format", "json", "--format", "text"},
		{"doctor", "--fixture", "apache-foreign", "extra"},
		{"doctor", "--live"},
		{"doctor", "--path", "/tmp"},
		{"doctor", "--fixture", long},
		{"apply"},
		{"repair", "--fixture", "apache-foreign"},
		{"--fixture", "apache-foreign"},
	}
	for _, args := range cases {
		r := exe(t, t.TempDir(), args...)
		if r.code != 2 {
			t.Errorf("%q: exit %d, want 2", trunc(args), r.code)
		}
		if r.out != "" {
			t.Errorf("%q: stdout must be empty on usage errors", trunc(args))
		}
		if !strings.Contains(r.err, "Usage:") || strings.Contains(r.err, "panic") || strings.Contains(r.err, "goroutine") {
			t.Errorf("%q: bad stderr %q", trunc(args), r.err)
		}
		for _, a := range args {
			if len(a) > 3 && strings.ContainsAny(a, "\x1b\n/\\") && strings.Contains(r.err, a) {
				t.Errorf("%q: stderr echoes untrusted input", trunc(args))
			}
		}
		if strings.Contains(r.err, "\x1b") || len(r.err) > 4000 {
			t.Errorf("%q: stderr unsafe or unbounded", trunc(args))
		}
	}
}

func trunc(a []string) string {
	s := strings.Join(a, " ")
	if len(s) > 80 {
		s = s[:80]
	}
	return s
}

func TestHelpIsNotAnError(t *testing.T) {
	for _, a := range []string{"help", "--help", "-h"} {
		r := exe(t, t.TempDir(), a)
		if r.code != 0 || !strings.Contains(r.out, "Usage:") || r.err != "" {
			t.Errorf("%s: %+v", a, r)
		}
		for _, id := range []string{"apache-foreign", "apache-include"} {
			if !strings.Contains(r.out, id) {
				t.Errorf("help does not list %s", id)
			}
		}
		if strings.Contains(r.out, "apply") && !strings.Contains(r.out, "never changes") {
			t.Error("help mentions apply")
		}
	}
}

func TestOutputHygiene(t *testing.T) {
	cwd := t.TempDir()
	forbidden := []string{"\x1b", "CANARY", "canary", "do-not-print", "4242", "4243", "/home", cwd, "passwd", "C:\\"}
	if u := os.Getenv("USER"); len(u) > 2 {
		forbidden = append(forbidden, u)
	}
	for _, c := range expected {
		for _, format := range []string{"text", "json"} {
			r := exe(t, cwd, "doctor", "--fixture", c.id, "--format", format)
			for _, bad := range forbidden {
				if strings.Contains(r.out+r.err, bad) {
					t.Errorf("%s/%s leaks %q", c.id, format, bad)
				}
			}
			for _, ch := range r.out {
				if ch > 0x7e || (ch < 0x20 && ch != '\n') {
					t.Errorf("%s/%s: non-ASCII or control char %q in output", c.id, format, ch)
					break
				}
			}
		}
	}
}

// Filesystem observation only: it does not audit every possible side effect.
func TestNoFilesCreatedInCleanWorkingDirectory(t *testing.T) {
	cwd := t.TempDir()
	for _, c := range expected {
		exe(t, cwd, "doctor", "--fixture", c.id)
		exe(t, cwd, "doctor", "--fixture", c.id, "--format", "json")
	}
	exe(t, cwd, "doctor", "--fixture", "nope")
	entries, err := os.ReadDir(cwd)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("working directory not clean after runs: %v", entries)
	}
}

func TestDeterministicOutput(t *testing.T) {
	for _, c := range expected {
		a := exe(t, t.TempDir(), "doctor", "--fixture", c.id, "--format", "json")
		b := exe(t, t.TempDir(), "doctor", "--fixture", c.id, "--format", "json")
		if a != b {
			t.Errorf("%s: output differs between runs", c.id)
		}
	}
}

func TestGolden(t *testing.T) {
	for _, c := range expected {
		for _, f := range []struct{ format, ext string }{{"json", ".json"}, {"text", ".txt"}} {
			var out, errb bytes.Buffer
			if code := Run([]string{"doctor", "--fixture", c.id, "--format", f.format}, &out, &errb); code != c.exit {
				t.Fatalf("%s: exit %d", c.id, code)
			}
			path := filepath.Join("testdata", c.id+f.ext)
			if *update {
				if err := os.MkdirAll("testdata", 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, out.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("%v (run with -update to create goldens)", err)
			}
			if !bytes.Equal(want, out.Bytes()) {
				t.Errorf("%s differs from golden %s; review and rerun with -update if intended", c.id, path)
			}
		}
	}
}

// shape reduces a decoded document to its keys and JSON types.
func shape(v any) any {
	switch v := v.(type) {
	case map[string]any:
		m := map[string]any{}
		for k, e := range v {
			m[k] = shape(e)
		}
		return m
	case []any:
		if len(v) == 0 {
			return "empty array"
		}
		for _, e := range v[1:] {
			if !reflect.DeepEqual(shape(e), shape(v[0])) {
				return "mixed array"
			}
		}
		return []any{shape(v[0])}
	}
	return fmt.Sprintf("%T", v)
}

// Exact v1 keys and types, written by hand from spec 001 section 7.
func TestJSONSchemaKeysAndTypes(t *testing.T) {
	for _, c := range expected {
		var unknowns any = "empty array"
		if c.exit == 3 {
			unknowns = []any{map[string]any{"code": "string", "detail": "string"}}
		}
		want := map[string]any{
			"schema": "string", "simulated": "bool", "changesMade": "bool",
			"scenario":  map[string]any{"id": "string", "source": "string"},
			"component": map[string]any{"name": "string", "label": "string", "capability": "string"},
			"coverage":  map[string]any{"status": "string", "unknowns": unknowns},
			"result":    map[string]any{"exitCode": "float64", "status": "string"},
			"findings": []any{map[string]any{"code": "string", "severity": "string", "summary": "string",
				"evidence": []any{"string"}, "explanation": "string", "nextStep": "string"}},
		}
		m := decode(t, exe(t, t.TempDir(), "doctor", "--fixture", c.id, "--format", "json").out)
		if got := shape(m); !reflect.DeepEqual(got, any(want)) {
			t.Errorf("%s: shape\n got %v\nwant %v", c.id, got, want)
		}
		status, coverage := map[int]string{0: "clear", 1: "findings", 3: "incomplete"}[c.exit], "complete"
		if c.exit == 3 {
			coverage = "incomplete"
		}
		if m["schema"] != "xamend.doctor/v1" || m["simulated"] != true || m["changesMade"] != false ||
			m["scenario"].(map[string]any)["id"] != c.id || m["result"].(map[string]any)["status"] != status ||
			m["coverage"].(map[string]any)["status"] != coverage {
			t.Errorf("%s: wrong header values: %v", c.id, m)
		}
	}
}

// Fixture IDs may appear only in the fixtures package: no other production
// source can branch on a scenario.
func TestNoScenarioSpecificBranching(t *testing.T) {
	files, err := filepath.Glob("../*/*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("no sources: %v", err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || filepath.Base(filepath.Dir(f)) == "fixtures" {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range fixtures.IDs() {
			if strings.Contains(string(b), id) {
				t.Errorf("%s mentions fixture %s", f, id)
			}
		}
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

// A lost report must not look like a successful check.
func TestFailedOutputIsExit4(t *testing.T) {
	for _, args := range [][]string{
		{"doctor", "--fixture", "apache-clear"},
		{"doctor", "--fixture", "apache-clear", "--format", "json"},
		{"help"},
	} {
		var errb bytes.Buffer
		if code := Run(args, brokenWriter{}, &errb); code != 4 || errb.Len() == 0 {
			t.Errorf("%v: exit %d, stderr %q", args, code, errb.String())
		}
	}
}

func TestInternalFailureIsSanitizedExit4(t *testing.T) {
	old := analyze
	analyze = func(string) (diagnose.Result, bool) { panic("secret-/home/user/path") }
	defer func() { analyze = old }()
	var out, errb bytes.Buffer
	code := Run([]string{"doctor", "--fixture", "apache-foreign"}, &out, &errb)
	if code != 4 || out.Len() != 0 || strings.Contains(errb.String(), "secret") || strings.Contains(errb.String(), "/home") {
		t.Errorf("code=%d out=%q err=%q", code, out.String(), errb.String())
	}
}
