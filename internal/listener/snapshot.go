package listener

// Completeness says how much of the host listener table the snapshot covers.
type Completeness uint8

const (
	Complete Completeness = iota
	Partial
	Unavailable
)

func (c Completeness) String() string { return [...]string{"complete", "partial", "unavailable"}[c] }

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
	return [...]string{"unknown", "selected", "other-install", "foreign"}[c]
}

// Classify derives identity from attestation alone.
func (o Owner) Classify(selectedRef string) OwnerClass {
	a := o.Attestation
	if o.Hidden || a == nil {
		return OwnerUnknown
	}
	switch a.Kind {
	case AttestXAMPP:
		switch {
		case a.InstallRef == "":
			return OwnerUnknown
		case a.InstallRef == selectedRef:
			return OwnerSelected
		default:
			return OwnerOtherInstall
		}
	case AttestOtherService:
		if a.Label == "" {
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

// Snapshot is a typed set of listener observations.
type Snapshot struct {
	Completeness Completeness
	Listeners    []Observed
}
