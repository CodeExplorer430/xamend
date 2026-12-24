package listener

// Completeness says how much of something was observed. The zero value means
// nobody looked, so a forgotten or failed acquisition cannot pass for a clean
// one (ADR-0005).
type Completeness uint8

const (
	CompletenessUnknown Completeness = iota // not acquired
	Complete                                // everything was observed; may be empty
	Partial                                 // some was observed, some is missing
	Unavailable                             // nothing could be observed
	Invalid                                 // malformed or contradictory evidence
)

func (c Completeness) String() string {
	return name(uint8(c), "invalid", "unknown", "complete", "partial", "unavailable", "invalid")
}

// Reason is a stable code for a gap. The zero value is not a reason.
type Reason uint8

const (
	ReasonNotAcquired Reason = iota + 1
	ReasonPermission
	ReasonNotFound
	ReasonTruncated
	ReasonChanged
	ReasonError
	ReasonUnsupported
	ReasonMalformed
	reasonEnd
)

func (r Reason) String() string {
	return name(uint8(r), "invalid", "invalid", "not-acquired", "permission", "not-found", "truncated",
		"changed", "error", "unsupported", "malformed")
}

// name returns names[i], or fallback for a value outside the list.
func name(i uint8, fallback string, names ...string) string {
	if int(i) < len(names) {
		return names[i]
	}
	return fallback
}

// Effective is the one rule for what a declared state is worth. reasons and
// entries are counts; wellFormed is false if any of them is itself invalid.
// Evidence that contradicts its own state is Invalid: guessing which half is
// right could hide a gap.
func Effective(declared Completeness, reasons, entries int, wellFormed bool) Completeness {
	if !wellFormed {
		return Invalid
	}
	switch {
	case declared == Complete && reasons == 0,
		declared == Partial && reasons > 0,
		declared == Unavailable && reasons > 0 && entries == 0,
		declared == CompletenessUnknown && entries == 0:
		return declared
	}
	return Invalid
}

// Coverage validates the snapshot and returns its effective state with the
// reasons in a fixed order, without repeats. Rules must use this and never
// read Completeness directly.
func (s Snapshot) Coverage() (Completeness, []Reason) {
	wellFormed := true
	var seen [reasonEnd]bool
	for _, r := range s.Reasons {
		if r == 0 || r >= reasonEnd {
			wellFormed = false
			continue
		}
		seen[r] = true
	}
	for _, o := range s.Listeners {
		wellFormed = wellFormed && o.Valid()
	}
	state := Effective(s.Completeness, len(s.Reasons), len(s.Listeners), wellFormed)
	switch state {
	case CompletenessUnknown:
		seen[ReasonNotAcquired] = true
	case Invalid:
		seen[ReasonMalformed] = true
	}
	var reasons []Reason
	for r, ok := range seen {
		if ok {
			reasons = append(reasons, Reason(r))
		}
	}
	return state, reasons
}
