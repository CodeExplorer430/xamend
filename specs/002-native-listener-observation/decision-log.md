# Decision log — spec 002

"Proposed" still needs the owner. Statuses reflect the owner instruction of 2026-12-24 that authorized T01.

| ID | Decision | Basis | Status |
|---|---|---|---|
| E1 | Zero value means not acquired; closed reasons | F-009, ADR-0005 | **Accepted** (owner, 2026-12-24); in T01 |
| E2 | Native reports use schema v2; fixtures stay v1 | ADR-0007 | **Direction accepted**; field list proposed |
| E3 | Standard library only for Windows and Linux | `golang.org/x/sys` lacks the main function; ADR-0006 | **Accepted** as standard-library-first; the exact calls stay proposed |
| E4 | Raise the language minimum to `go 1.26` | `os.Root`; 1.22 is out of support | **Accepted** as future baseline; not changed in T01 |
| E5 | User names the root; no discovery | Owner scope: no scan. A discovery feature would add reads nobody asked for | Proposed |
| E6 | An unrecognized or absent root is a usage error (2); an unreadable one is incomplete (3) | The first is a wrong argument, the second is missing evidence | Proposed |
| E7 | Conditions are not evaluated; sections matter only if their body does | Smallest rule that lets ordinary configurations resolve. Whether it is enough for stock files is U10 | Proposed |
| E8 | Another program inside the selected root holding the port is Unknown | "Selected" is worded as Apache itself; calling it foreign would be false | Proposed |
| E9 | Owners are looked up only for configured ports | Less data read than a full scan | Proposed |
| E10 | No elevation, so Linux answers are often Unknown | Owner scope; stated in the spec instead of worked around | **Accepted** |
| E11 | Network and device paths are refused before access | Opening `\\server\…` can send the user's Windows credentials | Proposed |
| E12 | Files are shown as `main` and `include-<n>` | Include names can contain personal or client names | Proposed |
| E13 | First distribution candidate: portable Windows ZIP 8.4.29 | No installer runs; all current bundles state the same Apache version | Proposed, digest PENDING |
| E14 | macOS needs a separate ADR | No standard-library route found | Proposed |
| E15 | One spec package; the L3 workflow is a task that can become spec 003 | Avoids a second set of documents before it is needed | Replaced by E16 |
| E16 | Spec 003 `xampp-integration-lab` is reserved for distribution acquisition and the integration laboratory | Owner, 2026-12-24 | **Accepted**; no package yet |
| E17 | The existing issue kinds are the configuration's reasons; no second list | One closed list already exists and is in the v1 output | In T01 |
| E18 | Contradictory evidence is `Invalid`, not repaired | Guessing which half is right could hide a gap | In T01 |
| E19 | Reasons are not shown in v1 | Fixture output must stay byte-identical; v2 will show them (T02) | In T01 |
| E21 | An observed entry without an address is malformed; before, it was a dual-stack question | It carries no evidence about either IP family | In T01 |
| E22 | Installation references are opaque ASCII tokens; synthetic service labels may also contain inner spaces. Any other shape, or both fields at once, is no identity. Nothing is trimmed | Trimming could make two different or empty values equal. A shape check is neither trust nor redaction, and is no rule for real paths | Owner instruction for the correction; in T01 |
| E23 | A malformed identity affects only listeners that overlap; coverage stays complete | N06: owner and endpoint evidence are separate facts | In T01 |
| E24 | NAT-014 is synthetic (L1) only; native wildcard behaviour is an open gap | A wildcard listener breaks the loopback-only rule, also on a hosted runner | Owner instruction for the correction |
| E25 | N24 requires every holder of a socket to be accounted for; whether a normal user can show that is U15 | "All visible holders agree" would claim more than was seen | Requirement clarified; U15 **open** |
| E20 | A digest computed here proves which file was used, not that the vendor made it | Owner, 2026-12-24 | **Accepted**; see `test-infrastructure.md` §2 |

## Draft clauses that went beyond the owner's decisions
Found while reconciling the draft with the instruction that authorized T01. They stay proposed:
1. ADR-0005 said that accepting it would lift ADR-0002's ban on live adapters. It does not.
2. Provenance in the report input (ADR-0005) is reporting work (T02).
3. ADR-0006 names specific system calls. Only the strategy and the future Go baseline are accepted.
4. ADR-0007 lists exact v2 fields. Only the direction is accepted.
5. E5 to E9 and E11 to E14 are choices for later tasks.

## Corrective review of T01
Of the 25 documents in the pull request, every added or changed line was read again. Corrected: the Apache directory within the root (N14), failure of both address families (N21), holders of a socket (N24), ADR-0001 and ADR-0002 in the plan's impact table, NAT-014 levels, the tasks that own the provider cases of NAT-017, N28 for T07, the requirement range of F-010, and identity wording in ADR-0005, spec 001 and the threat model. Open findings moved to a ledger in `tasks.md`. No proposal became a decision.

## Cross-artifact analysis
Checked spec ↔ plan ↔ tasks ↔ matrix ↔ ADRs ↔ threat model ↔ spec 001:
- All requirements have a task (numbers 09 and 29 are unused). T09 and T10 implement the test design, not product requirements.
- Conflict resolved: ADR-0002 forbids arbitrary paths. It stays in force. No code may use `--root` until the owner authorizes that task.
- Conflict resolved: spec 001 R08 says `simulated=true` always. Kept for v1; v2 carries native data.
- Conflict resolved: spec 001 rejects protocol arguments and joined lines. Native mode extends the grammar; the fixture grammar does not change (N19).
- Conflict resolved: `NO-OVERLAP` text says "simulated"; it becomes provenance-aware without changing v1 bytes (N31, N34).
- The findings text for LISTEN-FOREIGN says "non-XAMPP service". Native evidence supports "a program outside the selected installation, not recognized as XAMPP"; v2 uses that wording.
