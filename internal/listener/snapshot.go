package listener

// AttestKind is the explicit evidence behind an owner identity.
type AttestKind uint8

const (
	AttestXAMPP        AttestKind = iota + 1 // listener belongs to a XAMPP installation
	AttestOtherService                       // listener belongs to a non-XAMPP service
)

// Attestation is explicit identity evidence, e.g. an executable verified to
// live inside an install root. Label is a sanitized, display-safe name.
type Attestation struct {
	Kind       AttestKind
	InstallRef string // for AttestXAMPP: opaque installation reference
	Label      string // for AttestOtherService: sanitized service label
}

// Owner describes who holds a listener. ProcessName and PID are
// informational only: they never establish identity and are never rendered.
type Owner struct {
	Hidden      bool // owner not visible (permissions, platform limits)
	ProcessName string
	PID         int
	Attestation *Attestation
}

// OwnerClass is the identity of an owner relative to the selected install.
type OwnerClass uint8

const (
	OwnerUnknown OwnerClass = iota
	OwnerSelected
	OwnerOtherInstall
	OwnerForeign
)

func (c OwnerClass) String() string {
	return name(uint8(c), "unknown", "unknown", "selected", "other-install", "foreign")
}

// identityText checks opaque references and the existing synthetic labels.
// Never trim identifiers into equality. This is shape validation, not redaction.
func identityText(s string, spaces bool) bool {
	if len(s) == 0 || s[0] == ' ' || s[len(s)-1] == ' ' {
		return false
	}
	for _, c := range s {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case c == '-' || c == '_' || c == '.', spaces && c == ' ':
		default:
			return false
		}
	}
	return true
}

// Classify derives identity from attestation alone. "Another installation" is a
// comparison, so it needs both identities; a foreign service needs neither.
func (o Owner) Classify(selectedRef string) OwnerClass {
	a := o.Attestation
	if o.Hidden || a == nil {
		return OwnerUnknown
	}
	switch a.Kind {
	case AttestXAMPP:
		switch {
		case a.Label != "" || !identityText(a.InstallRef, false) || !identityText(selectedRef, false):
			return OwnerUnknown
		case a.InstallRef == selectedRef:
			return OwnerSelected
		default:
			return OwnerOtherInstall
		}
	case AttestOtherService:
		if a.InstallRef != "" || !identityText(a.Label, true) {
			return OwnerUnknown
		}
		return OwnerForeign
	}
	return OwnerUnknown
}

// Observed is one listener seen in a snapshot.
type Observed struct {
	Endpoint Endpoint
	Owner    Owner
}

// Valid reports a real listener: unlike a configured endpoint, an observed one
// always has an address.
func (o Observed) Valid() bool { return o.Endpoint.port != 0 && !o.Endpoint.AnyFamily() }

// Snapshot is a typed set of listener observations. Completeness and Reasons
// are what the provider declares; Coverage says what that is worth.
type Snapshot struct {
	Completeness Completeness
	Reasons      []Reason // why it is not Complete
	Listeners    []Observed
}
