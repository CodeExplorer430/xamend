package report

import (
	"fmt"
	"strings"

	"github.com/CodeExplorer430/xamend/internal/diagnose"
)

func lines(ls []int) string {
	if len(ls) == 0 {
		return ""
	}
	parts := make([]string, len(ls))
	for i, l := range ls {
		parts[i] = fmt.Sprint(l)
	}
	if len(ls) == 1 {
		return " (config line " + parts[0] + ")"
	}
	return " (config lines " + strings.Join(parts, ", ") + ")"
}

// describe maps structured facts to fixed-template prose. Only endpoints,
// sanitized labels and line numbers are interpolated.
func describe(f diagnose.Finding) FindingOut {
	cfg, obs, lbl := Clean(f.Configured), Clean(f.Observed), Clean(f.Label)
	out := FindingOut{Code: string(f.Code), Severity: f.Severity.String()}
	cfgLine := "Apache is configured to listen on " + cfg + lines(f.Lines)
	obsLine := "A listener was observed on " + obs
	const potential = "This is potential contention evidence from a snapshot; it cannot prove why Apache failed to start. "

	switch f.Code {
	case diagnose.ListenForeign:
		out.Summary = "Another service appears to hold " + obs + ", which Apache is configured to use."
		out.Evidence = []string{cfgLine, obsLine, "Owner was attested as a different, non-XAMPP service: " + lbl}
		out.Explanation = potential + "That service may be intentional, so it has been left untouched."
		out.NextStep = "Decide whether that service is needed before changing anything; if Apache needs another port, plan that change separately (this tool does not edit configuration)."
	case diagnose.ListenOtherInstall:
		out.Summary = "Another XAMPP installation appears to hold " + obs + ", which Apache is configured to use."
		out.Evidence = []string{cfgLine, obsLine, "Owner was attested as a different installation: " + lbl}
		out.Explanation = potential + "Both installations have been left untouched."
		out.NextStep = "Choose which installation should use this endpoint; do not run both on the same port."
	case diagnose.ListenSelf:
		out.Summary = "The selected installation already appears to hold " + obs + "."
		out.Evidence = []string{cfgLine, obsLine, "Owner was attested as the selected installation."}
		out.Explanation = "This is not a foreign conflict. It does not show that Apache is healthy."
		out.NextStep = "If Apache seems unresponsive, check that installation's control-panel status and error log."
	case diagnose.ListenDuplicate:
		out.Summary = "The same Listen endpoint " + cfg + " is declared more than once."
		out.Evidence = []string{"Identical active Listen directives" + lines(f.Lines), "No outside listener is needed for this finding."}
		out.Explanation = "Duplicate active Listen directives are an internal configuration error that can stop Apache from starting."
		out.NextStep = "After making a backup, keep one of the duplicate Listen lines (this tool does not edit files)."
	case diagnose.NoOverlap:
		out.Summary = "No overlap was observed between the configured and observed endpoints."
		out.Evidence = []string{"Complete simulated snapshot; " + Clean(f.Detail) + "."}
		out.Explanation = "This is not a health check and rules out only this kind of listener overlap."
		out.NextStep = "If Apache still fails to start, read the specific message in that installation's Apache error log."
	case diagnose.OwnerUnknown:
		out.Summary = "A listener on " + obs + " overlaps the configured endpoint, but its owner is unknown."
		out.Evidence = []string{cfgLine, obsLine, "Owner is hidden or lacks explicit identity evidence; process names and IDs are not accepted as proof."}
		out.Explanation = "No attribution is made, so the owner is neither blamed nor cleared."
		out.NextStep = "Identify the owner with permissions you legitimately have, or ask a lab administrator, before changing anything."
	case diagnose.DualStackUnknown:
		out.Summary = "Overlap between " + cfg + " and " + obs + " depends on dual-stack behavior."
		out.Evidence = []string{cfgLine, obsLine, "Whether an IPv6 wildcard also covers IPv4 depends on the operating system."}
		out.Explanation = "Neither a conflict nor an all-clear can be stated."
		out.NextStep = "Use an explicit address for each IP family in Listen, or verify the behavior on the target system."
	case diagnose.ConfigIncomplete:
		out.Summary = "The configuration could not be fully modeled."
		out.Evidence = []string{"Unmodeled constructs: " + Clean(f.Detail) + lines(f.Lines)}
		out.Explanation = "Includes, variables, conditionals, unsupported forms or invalid syntax prevent a complete answer, so no all-clear is given."
		out.NextStep = "Review the listed lines manually, or supply a flattened Listen configuration."
	case diagnose.SnapshotIncomplete:
		out.Summary = "Listener visibility is limited (" + Clean(f.Detail) + ")."
		out.Evidence = []string{"The snapshot does not cover every listener."}
		out.Explanation = "Some listeners may be invisible, so absence of a conflict cannot be concluded."
		out.NextStep = "Repeat the check with a complete listener view, or ask a lab administrator to confirm."
	default:
		out.Summary = "Unrecognized finding."
		out.Evidence = []string{}
		out.Explanation = "This finding code has no description in this version."
		out.NextStep = "Report this as a bug."
	}
	return out
}
