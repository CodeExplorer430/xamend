// Package fixtures is the B0 acquisition layer: embedded, synthetic
// scenarios only. It reads nothing from the host. Scenario IDs exist here
// and nowhere in the diagnosis logic.
package fixtures

import (
	"embed"
	"net/netip"
	"sort"

	"github.com/CodeExplorer430/xamend/internal/listener"
)

//go:embed data/*.conf
var data embed.FS

const (
	SelectedRef = "synthetic-install-selected"
	otherRef    = "synthetic-install-other"
	foreignName = "Synthetic web server A"
)

// Scenario is synthetic config text plus a typed listener snapshot.
type Scenario struct {
	ID          string
	Config      string
	Snapshot    listener.Snapshot
	SelectedRef string
}

func ep(addr string, port uint16) listener.Endpoint {
	var a netip.Addr
	if addr != "" {
		a = netip.MustParseAddr(addr)
	}
	e, err := listener.New(a, port)
	if err != nil {
		panic("fixtures: invalid built-in endpoint: " + err.Error())
	}
	return e
}

func other(addr string) listener.Observed {
	return listener.Observed{Endpoint: ep(addr, 80), Owner: listener.Owner{
		ProcessName: "synthetic-canary-proc", PID: 4242,
		Attestation: &listener.Attestation{Kind: listener.AttestOtherService, Label: foreignName}}}
}

func xampp(ref string) listener.Observed {
	return listener.Observed{Endpoint: ep("127.0.0.1", 80), Owner: listener.Owner{
		ProcessName: "synthetic-canary-proc", PID: 4243,
		Attestation: &listener.Attestation{Kind: listener.AttestXAMPP, InstallRef: ref}}}
}

func snap(c listener.Completeness, l ...listener.Observed) listener.Snapshot {
	return listener.Snapshot{Completeness: c, Listeners: l}
}

func table() map[string]listener.Snapshot {
	hidden := listener.Observed{Endpoint: ep("127.0.0.1", 80), Owner: listener.Owner{Hidden: true}}
	return map[string]listener.Snapshot{
		"apache-foreign":       snap(listener.Complete, other("127.0.0.1")),
		"apache-self":          snap(listener.Complete, xampp(SelectedRef)),
		"apache-other-install": snap(listener.Complete, xampp(otherRef)),
		"apache-clear":         snap(listener.Complete),
		"apache-distinct":      snap(listener.Complete, other("127.0.0.2")),
		"apache-duplicate":     snap(listener.Complete),
		"apache-unknown":       snap(listener.Partial, hidden),
		"apache-dual":          snap(listener.Complete, other("127.0.0.1")),
		"apache-include":       snap(listener.Complete),
	}
}

// IDs lists the known scenario IDs in sorted order.
func IDs() []string {
	var ids []string
	for id := range table() {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// Get returns a scenario by exact ID. Anything else is not found; there is
// no path handling and no fallback.
func Get(id string) (Scenario, bool) {
	snapshot, ok := table()[id]
	if !ok {
		return Scenario{}, false
	}
	text, err := data.ReadFile("data/" + id + ".conf")
	if err != nil {
		return Scenario{}, false
	}
	return Scenario{ID: id, Config: string(text), Snapshot: snapshot, SelectedRef: SelectedRef}, true
}
