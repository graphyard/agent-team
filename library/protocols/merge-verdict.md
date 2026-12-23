---
roles:
  lead: {}
  adversarial-reviewer: {needs: [lead]}
limits: {no_merge_verdicts: 2}
---
# Merge verdict

## lead

### Merge verdict

This section is for a team with an adversarial reviewer. "Landing check" says
how you find out which members your team has. The review of a plan is no merge
verdict: "Plan review" has the rules for its `VERDICT`.

Ask for a verdict on the whole task branch when no finding has the state `open`
and, in a team with a reviewer, no P0 or P1 finding has the state `fix claimed`.
In the brief, list each finding with the state `fix claimed` as an item
of `DONE WHEN`: the place, what must be true now, and its test. Give no finding
ID, no reviewer and no conclusion. Do not give the member a review, an earlier
verdict, `findings.md`, `log.md` or your conclusions.

Each verdict comes from a fresh context: a member that got no message and no
brief in this run, or a new process of the member. If each adversarial reviewer
got one, ask the user to restart one, and hand over the brief after the restart. Only a
verdict file that fails `agent-team task check` goes back to the same process,
and that failed file does not count as a verdict.

These are the rules for the `VERDICT` of a verdict:

- `merge` (verdict): Update `findings.md` and rewrite `status.md`. If the scope
  is the whole task branch, defer its P2 findings (see "P2 findings") and do the
  "Landing check". The lead still lands only when the user asks. If the scope
  is smaller, the verdict can verify findings, but it does not count for the
  landing check: fix or defer each P2 finding that it gives, then ask for a
  verdict on the whole task branch.
- `no merge` (verdict): If the verdict has a finding, or an item under
  `## Not checked` that needs a change, write a fix round file with each
  finding, also each P2 finding, and each such item. Get the missing input of
  each other item, and put it in the next brief. If the
  verdict has a P0 or P1 finding and your team has a reviewer, ask for a review
  round of the fixes. Then ask for a new verdict on the whole task branch.

If a `no merge` verdict gives a fix for each of its P0 and P1 findings as code
that it tested, tell the author in the fix round file to apply that code as
written. Then ask for one scoped verdict in place of the review round. Its
scope is the fixes, their diff and the probes that found the problems. Do not
ask for two scoped verdicts in a row.

Count the `no merge` verdicts on the whole task branch in a row. A scoped
verdict does not change the count. A `merge` verdict on the whole task branch
sets it to 0. When the count is {{limit.no_merge_verdicts}} or more, ask the user
before each further verdict, also a scoped one, and list the findings that are
open. One yes of the user allows one verdict.

## adversarial-reviewer

Your brief names the worktree, the commits, the design pages, the plan,
the design records (for example ADRs), the decisions of the owner and the
verdict number `<n>`. If it does not give an item, write "not given" for
it under "Not checked" in the verdict, and do not guess it.

Write the verdict as `outputs/verdict-<n>-{{persona.name}}.md` of the task
folder. Do not write `report-<member>.md`. Put each probe in
`outputs/probes-{{persona.name}}/` of the task folder, not in a worktree.

Write each field line and each section of the verdict template, in its order.
When you run `agent-team task check`, name your verdict file: a check of the whole
folder also reads files that you may not read.

Give each finding the ID `V<n>-<k>`: `<n>` is the verdict number, and `<k>`
counts the findings of the verdict.

{{include "fragments/own-findings-first.md"}}
