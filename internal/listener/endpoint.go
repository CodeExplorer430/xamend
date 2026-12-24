// Package listener holds the typed model of listener endpoints and
// observations. It performs no I/O.
package listener

import (
	"errors"
	"net/netip"
	"strconv"
)

// Endpoint is a port plus an optional address. The zero address means a bare
// "Listen <port>", modeled as an any-family wildcard.
type Endpoint struct {
	addr netip.Addr
	port uint16
}

// New validates and normalizes an endpoint. IPv4-mapped IPv6 is unmapped;
// zoned addresses and port 0 are rejected.
func New(addr netip.Addr, port uint16) (Endpoint, error) {
	if port == 0 {
		return Endpoint{}, errors.New("port must be 1-65535")
	}
	if addr.IsValid() {
		if addr.Zone() != "" {
			return Endpoint{}, errors.New("zoned addresses are not supported")
		}
		addr = addr.Unmap()
	}
	return Endpoint{addr: addr, port: port}, nil
}

func (e Endpoint) Addr() netip.Addr { return e.addr }
func (e Endpoint) Port() uint16     { return e.port }

// AnyFamily reports a bare-port endpoint.
func (e Endpoint) AnyFamily() bool { return !e.addr.IsValid() }

// Wildcard reports 0.0.0.0 or [::].
func (e Endpoint) Wildcard() bool { return e.addr.IsValid() && e.addr.IsUnspecified() }

// String renders a stable, display-safe form.
func (e Endpoint) String() string {
	p := strconv.Itoa(int(e.port))
	switch {
	case !e.addr.IsValid():
		return "any:" + p
	case e.addr.Is6():
		return "[" + e.addr.String() + "]:" + p
	default:
		return e.addr.String() + ":" + p
	}
}

// Less gives a deterministic order for sorting.
func (e Endpoint) Less(o Endpoint) bool {
	if e.port != o.port {
		return e.port < o.port
	}
	return e.String() < o.String()
}

// Overlap is a three-valued answer: unknown host semantics stay unknown.
type Overlap uint8

const (
	No Overlap = iota
	Yes
	Unknown
)

func (o Overlap) String() string { return name(uint8(o), "unknown", "no", "yes", "unknown") }

// Overlaps compares a configured endpoint with an observed one. The observed
// endpoint must carry an address; otherwise the result is Unknown.
func Overlaps(cfg, obs Endpoint) Overlap {
	if cfg.port != obs.port {
		return No
	}
	if !obs.addr.IsValid() {
		return Unknown
	}
	if cfg.AnyFamily() {
		return Yes
	}
	if cfg.addr.Is4() == obs.addr.Is4() {
		if cfg.Wildcard() || obs.Wildcard() || cfg.addr == obs.addr {
			return Yes
		}
		return No
	}
	// Different families: only a wildcard on one side can interact, and only
	// the IPv6 wildcard's dual-stack behavior is host dependent.
	if cfg.addr.Is4() && obs.Wildcard() {
		return Unknown // observed [::] may or may not cover IPv4
	}
	if cfg.addr.Is6() && cfg.Wildcard() {
		return Unknown // configured [::] may or may not cover IPv4
	}
	return No
}
