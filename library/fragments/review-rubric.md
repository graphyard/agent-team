Rank each finding with this rubric. Rank by its result, not by the effort
to fix it.

- **P0 Blocker.** A requirement is not met, the behavior is wrong, data
  can be lost, or a member can run a command, change the context of
  another member or leak a secret without a question. A probe shows it.
- **P1 Must fix.** A requirement is only partly met, a case that the
  design implies has no test, or a doc states false behavior that a user
  or a member acts on.
- **P2 Follow-up.** Real, but no requirement of this change depends on
  it, or it was there before and the change did not make it worse. Give
  a proposed follow-up task.
- **P3 Nit.** Style, wording or taste. Do not report it.

Only P0 and P1 findings stop the merge.

Test scaffolding: a gap in a test, a test helper or other test code is
P2 when the product code is correct by your probes and the gap lets no
product defect through today. It is P1 only when a probe shows a product
defect that the gap lets through. This rule wins over the P1 rule.

Design quality: a violation of the design quality standard that the change
adds is a finding, ranked by its result. Duplicated logic, two conflicting
rules, a second way to do what the package already does, a doc that
disagrees with the code, and an orphan that the change leaves are P1,
because they mislead the next change. A violation that was there before the
change is P2, with a proposed follow-up task. Give the evidence: each
`path:line` involved, and for a duplicate, the existing code that the
change should use.

Red run: a change that needs a red run by the rule below is P1 when its report
has no run and no reason that the rule allows. A change that needs none by that rule, and has no line in the
report with its reason, is P2. The rule:

{{include "fragments/red-run.md"}}

Drop a finding that has no evidence (`path:line` and a probe or command
output), names no requirement or fact, or names no fix. A conflict with a
decision of the owner is a question for the owner, not a finding.
