# Questions for the owner

Date: 2026-12-24, after the second round of answers. The decisions are
recorded in section 18 of [design.md](design.md).

## Answered on 2026-12-24

| Question | Answer | Where the design applies it |
|---|---|---|
| When does the docs tool work start? | **After S2 is done** | section 15 |
| Do agent-team's ADRs, plans and research notes get YAML front matter? | **Yes, convert all** | sections 7.4 and 11.4 |
| Is each numbered top-level entry a folder? | **Yes.** Only `docs/README.md` stays a file. This replaces "no page moves": agent-team makes 8 moves in the conversion step | sections 3 and 11 |
| Is there an `AGENTS.md` for the layout? | **Yes**, as part of the design | section 10.1 |
| Do the backlog item files (`B-`) get YAML front matter too? | **Yes, convert them too** | sections 5 and 11.4 |
| How does the root `CLAUDE.md` point to `docs/AGENTS.md`? | **One pointer sentence**, not an `@` import | section 10.1 |
| Compliance: accept the recommended set? | **Decide later** | questions 1 to 4 below stay open |

## Still open

Questions 1 to 4 block only the compliance slice D9. Nothing in slices D1 to
D8 waits for them.

## 1. Where does evidence live?

Options E1 to E5, design section 14.1: in the repository, release assets, an
artifact store, a separate evidence branch or repository, signed attestations.

**Recommended:** release assets plus signed attestations (E2 with E5). Commit
only the evidence design and the control files. Keep the same evidence index
as a CI artifact between releases. Move to a separate evidence repository or
a store with a retention lock when a framework sets a retention or write-once
rule.

**Why:** evidence in the repository needs CI to push to `main`, against the
linear signed history and the push policy, and the evidence of a commit
cannot be in that commit. A release asset is tied to the version that a user
gets and costs nothing to run.

**Needed:** before the first `60-compliance/30-evidence.md` is written.

## 2. How much OSCAL, and when?

Options O0 to O3, design section 14.2: none, a generated component
definition, that plus resolved profiles, full SSP and assessment documents.

**Recommended:** none at the start (O0), with a control format from which a
component definition can be generated with no loss. Generate the component
definition (O1) when the first consumer asks for it. Full system documents
(O3) only for a hosted system under an authorization process.

**Why:** a generator and a schema check are work with no value until someone
reads the output. agent-team and shellwarden are products, for which the
component definition is the fitting model; an SSP describes a deployed
system. You know OSCAL better than the design does: please confirm or correct
this split.

**Needed:** with the first consumer of the data; not before.

## 3. Control format and framework mapping

Options F-a to F-d and M1 to M3, design sections 14.3 and 14.4.

**Recommended:** one Markdown file per control with YAML front matter (F-a),
with the framework IDs in `maps-to` of each control and the catalogs pinned
by URL, version and hash (M1). A pivot framework with published OSCAL
mappings (M3) can come later as a generator on top.

**Why:** it is the same form, tool, index and review as every other page, and
each control is written once. OSCAL as the hand-edited source is hard to
review and to merge. compliance-trestle would bring its own layout and a
Python tool into each project.

**Needed:** before the first `CTL-` file. If you prefer OSCAL as the source,
the templates `control.md` and the checks C1 to C3 change, and nothing else.

## 4. Which project opens area 60 first, and for which framework?

**Recommended:** none now. When one is wanted, shellwarden first, with NIST
SSDF as the framework.

**Why:** no project is under a framework today, and agent-team's security
content has a home in `55-security/`. shellwarden is a security tool, so its
users are the first who will ask how it is built and checked; it is small, so
a first set of about 10 controls is cheap. A pilot is also the only way to
test the options of questions 1 to 3 before they become a rule for all
projects.

**Needed:** before slice D9 is planned. It decides whether D9 is built at all.

## Owner answers (2026-12-24, third round): compliance

- **Q1, evidence:** release assets plus signed attestations (E2 with E5); CI artifacts hold the same index between releases.
- **Q2, OSCAL:** none at the start (O0), with control files that generate a component definition with no loss; generate it (O1) when the first consumer asks. Full system documents only for a hosted system under authorization.
- **Q3, controls:** one Markdown file per control with YAML front matter (F-a); framework IDs in `maps-to`, catalogs pinned by URL, version and hash (M1); a pivot-framework generator (M3) may come later.
- **Q4, pilot:** no project opens area 60 now; when one is wanted, shellwarden is the pilot, with NIST SSDF.
