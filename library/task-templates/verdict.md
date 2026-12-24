# Verdict

VERDICT: <merge | no merge>
SUMMARY: <the result in a few sentences>
EVIDENCE: <the probes and tests that you ran against the changed behavior, and their output>
FILE: <the path of a file with the long material, or none>
OPEN: <the questions for the lead, or none>
NEXT: <what you suggest that the lead does next>
DONE WHEN:
- D<n>: <met | not met>: <the evidence, or the reason>
COMMIT: <the full commit id that you judged, one for each repository>
REVIEW SCOPE: <the plan, the whole task branch, or which commits or finding IDs>
FINDINGS: P0 <n>, P1 <n>, P2 <n>

## Requirements

List what the change must do. Give each requirement an ID (Q1, Q2, ...) and its source.

## Facts

List first each design choice of the diff with the place of its reason, as the review rubric says.

List what the implementation does. Give each fact an ID (F1, F2, ...) and its evidence.

## Comparison

Match each requirement with the facts. Name each requirement that no fact meets, and each fact that no requirement explains.

## Findings

Write each finding with its ID, its rank (P0, P1 or P2), its requirement or fact, its evidence and the change that fixes it.

## Owner questions

Write each decision that only the owner can make, or none.

## Checked

List what you checked, each with its probe or its source.

## Not checked

List what you did not check, each with the reason and the probe that would settle it, as list items. A `no merge` verdict with no P0 and no P1 finding needs at least one item.
