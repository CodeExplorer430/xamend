package listener

import (
	"net/netip"
	"testing"
)

func ep(t *testing.T, addr string, port uint16) Endpoint {
	t.Helper()
	if addr == "" {
		e, err := New(netip.Addr{}, port)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	e, err := New(netip.MustParseAddr(addr), port)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestNewValidation(t *testing.T) {
	if _, err := New(netip.MustParseAddr("127.0.0.1"), 0); err == nil {
		t.Error("port 0 accepted")
	}
	if _, err := New(netip.MustParseAddr("fe80::1%eth0"), 80); err == nil {
		t.Error("zoned address accepted")
	}
	e := ep(t, "::ffff:127.0.0.1", 80)
	if e.Addr().Is6() || e.String() != "127.0.0.1:80" {
		t.Errorf("v4-mapped not unmapped: %v", e)
	}
}

func TestString(t *testing.T) {
	cases := map[string]Endpoint{
		"any:80":             ep(t, "", 80),
		"0.0.0.0:80":         ep(t, "0.0.0.0", 80),
		"[::]:80":            ep(t, "::", 80),
		"[2001:db8::1]:8080": ep(t, "2001:db8::1", 8080),
	}
	for want, e := range cases {
		if got := e.String(); got != want {
			t.Errorf("String() = %q, want %q", got, want)
		}
	}
}

func TestOverlap(t *testing.T) {
	cases := []struct {
		cfg, obs string
		cp, op   uint16
		want     Overlap
	}{
		{"127.0.0.1", "127.0.0.1", 80, 80, Yes},
		{"127.0.0.1", "127.0.0.1", 80, 81, No},
		{"127.0.0.1", "127.0.0.2", 80, 80, No},
		{"127.0.0.1", "0.0.0.0", 80, 80, Yes},
		{"127.0.0.1", "::", 80, 80, Unknown},
		{"127.0.0.1", "::1", 80, 80, No},
		{"0.0.0.0", "127.0.0.1", 80, 80, Yes},
		{"0.0.0.0", "::", 80, 80, Unknown},
		{"0.0.0.0", "::1", 80, 80, No},
		{"::1", "::1", 80, 80, Yes},
		{"::1", "::", 80, 80, Yes},
		{"::1", "2001:db8::1", 80, 80, No},
		{"::1", "127.0.0.1", 80, 80, No},
		{"::1", "0.0.0.0", 80, 80, No},
		{"::", "::1", 80, 80, Yes},
		{"::", "127.0.0.1", 80, 80, Unknown},
		{"::", "0.0.0.0", 80, 80, Unknown},
		{"", "127.0.0.1", 80, 80, Yes},
		{"", "::1", 80, 80, Yes},
		{"", "127.0.0.1", 80, 81, No},
	}
	for _, c := range cases {
		got := Overlaps(ep(t, c.cfg, c.cp), ep(t, c.obs, c.op))
		if got != c.want {
			t.Errorf("Overlaps(%q:%d, %q:%d) = %v, want %v", c.cfg, c.cp, c.obs, c.op, got, c.want)
		}
	}
}

func TestOverlapObservedAnyIsUnknown(t *testing.T) {
	if got := Overlaps(ep(t, "127.0.0.1", 80), ep(t, "", 80)); got != Unknown {
		t.Errorf("got %v, want Unknown", got)
	}
}

func TestClassify(t *testing.T) {
	sel := "inst-a"
	cases := []struct {
		name string
		o    Owner
		want OwnerClass
	}{
		{"hidden", Owner{Hidden: true, Attestation: &Attestation{Kind: AttestXAMPP, InstallRef: sel}}, OwnerUnknown},
		{"name and pid only", Owner{ProcessName: "httpd", PID: 4}, OwnerUnknown},
		{"selected", Owner{Attestation: &Attestation{Kind: AttestXAMPP, InstallRef: sel}}, OwnerSelected},
		{"other install", Owner{Attestation: &Attestation{Kind: AttestXAMPP, InstallRef: "inst-b"}}, OwnerOtherInstall},
		{"empty ref", Owner{Attestation: &Attestation{Kind: AttestXAMPP}}, OwnerUnknown},
		{"foreign", Owner{Attestation: &Attestation{Kind: AttestOtherService, Label: "svc"}}, OwnerForeign},
		{"foreign no label", Owner{Attestation: &Attestation{Kind: AttestOtherService}}, OwnerUnknown},
	}
	for _, c := range cases {
		if got := c.o.Classify(sel); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}
