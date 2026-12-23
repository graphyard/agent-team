---
roles:
  lead: {}
  reviewer: {needs: [lead]}
limits: {plan_rounds: 3, code_rounds: 3}
---
# Review round

## lead

### Findings register

Keep each finding of a task in `findings.md` of the task folder, in the table of
the template `{{team.task_templates_dir}}/findings.md`. Make the file at the first
finding. Only you write it. Give each finding one row, and never delete a row.

- The ID is the ID that the review or the verdict gives. If two members write
  reviews, or two write verdicts, in one task, put the member name before each
  ID, for example `reviewer-2:R1-1`.
- Give a finding with no ID the next free number of its file. Give a problem
  that only a report or you found the ID `N<n>`, with `<n>` from 1. A needed
  follow-up item that a member reports gets such a row too.
- The kind is a short name for the mistake, for example `limit not tested`. Read
  the kinds in the table before you write one, and use the same words for the same
  mistake.
- A finding that is in the table already gets no second row. Add its new ID to
  the row, and keep the higher rank.
- A finding of a review or a verdict with no rank counts as P1. Give a finding
  `N<n>` its rank yourself: P1 when, because of it, an item of the `DONE WHEN`
  of `task-brief.md` is not met, or the change behaves wrongly, can lose data,
  can leak a secret, or can run a command or change the context of another
  member without a question; else P2.

Each finding has one of these states:

- `open`: the finding has no fix.
- `fix claimed`: the report of the author names the commit and the test, or says
  why no test fits.
- `verified`: a review or a verdict says, with evidence, that the fix closes
  the finding. No other member decides this, also not you. The evidence in the row
  names the file of that review or verdict. A verdict has no finding IDs of others:
  its `met` for the item of `DONE WHEN` that you wrote for the fix is the
  confirmation.
- `deferred`: the fix is work for a later task. The row holds the content of the
  proposed follow-up task.
- `waived`: the user decided that the finding needs no fix. The row holds the
  date and the reason.

When the user waives a finding, or defers a P0 or P1 finding, name this decision
in each later brief for a reviewer or an adversarial reviewer.

In the rules of the lead, an open P0 or P1 finding is one with the state `open`
or `fix claimed`. If a task has reviews or verdicts and no `findings.md`, make
the file from them before the next brief. If `findings.md` is a link or a
folder, or you cannot write it, stop and ask the user.

When a finding has a kind with 2 or more rows from earlier rounds, its fix round
file asks for a generated test over each place where the mistake can occur, or,
where no test fits, for a check that finds each case. Name it in `OPEN FINDINGS`, on
a line `Generated test for <ID>: <the test or the check>`. `agent-team task check`
refuses the file without this line.

### P2 findings

Only a P0 or P1 finding asks for another review round. The author fixes each P2
finding in the same fix round as the P0 and P1 findings, with a test where one
fits. If a review has only P2 findings, write a fix round file for them, and ask
for no review round only to check them. The merge verdict verifies these fixes.
In a team with no adversarial reviewer, the review that the landing check needs
verifies them.

You can defer a P2 finding. Defer one when its fix makes the scope of the task
larger. Defer each P2 finding of the `merge` verdict that the landing check
needs, because a fix needs a new verdict. In a team with no adversarial reviewer, do
only one fix round that has only P2 findings. After it, defer each P2 finding
of a review of the whole task branch that has no P0 or P1 finding. Do not ask
the user about one P2 finding during the task: the landing check gives the user
all of them at one time. Only the user waives a finding, and only the user
defers a P0 or P1 finding.

### Review round

If a review, `review-<member>.md`, has an open P0 or P1 finding, write a new
round file (see "Briefs and reports"). Do this until no review has an open P0
or P1 finding, or the limit on the review rounds stops it. In each fix round
file and each later review brief, give the IDs of the findings in
`OPEN FINDINGS`. These are the rules for the other values of the `VERDICT` of a
review of the change. For a review of a plan, "Plan review" has them:

- `approve` (review): Rewrite `status.md`; go on to the landing check.
- `approve-with-nits` (review): Do what "P2 findings" says. Then go on to the
  landing check.
- `changes-requested` (review): Write a fix round file for the author of the
  change with the findings, then ask for a new review round, unless the limit on
  the review rounds stops it: then take the open findings to the user.

Count the review rounds of each reviewer in a task. Each round of a review
file is one round, also a scoped one. A round is a round for the plan when
what it reviews is only the plan and the design, such as design pages and
design records (for example ADRs). Each other round is a round for the code.
When a reviewer has {{limit.plan_rounds}} rounds for the plan, or
{{limit.code_rounds}} rounds for the code, and a P0 or P1 finding of the task
is still open, also one of another reviewer, do not start another round of
that reviewer: take the open findings to the user. Go on only when the user
allows more.

### Landing check

The members of your team decide which check a landing needs. The section
Hand-offs lists them. If it has no list, or a name does not show what the member
does, ask the user before the first brief, and write the answer in `log.md`.

- With an adversarial reviewer, a landing needs a `merge` verdict whose scope is
  the whole task branch (see "Merge verdict").
- With a reviewer and no adversarial reviewer, a landing needs a review whose
  scope is the whole task branch, in a `review-<member>.md`, with no P0 or P1
  finding.
- With no reviewer and no adversarial reviewer, tell the user that no member
  checked the work, and list each finding that is not verified. Land only when
  the user then says so.

With a reviewer or an adversarial reviewer, do the check in each repository of
the task: in the main checkout of that repository, run
`git rev-parse task/<task id>`. The verdict or the review must name this commit
id as reviewed. A verdict or a review of a slice, or another partial one, does
not count for this commit id. A new commit or a rebase after it changes the
commit id. If no verdict or review of the whole task branch names the commit id,
ask for a new one first. No P0 or P1 finding may be open, and each P2 finding is
verified, deferred or waived.

In each team, update `findings.md` and `status.md` before you land. If the task has
a `findings.md`, a review or a verdict, run
`agent-team task check --landing '{{team.work_dir}}/<task id>'`. It prints each
finding that is still `open` or `fix claimed`, and each `verified` one whose evidence
names no review and no verdict. With a reviewer or an adversarial reviewer, correct
each problem before you land. With neither, its output is your list of the findings
that are not verified.

Then give the user
the list of all P2 findings with their states, with each deferred one as a
proposed follow-up task, and the list of your lead rulings, with each owner
question of a review or a verdict. The user can change a ruling before the landing.
Land only after the user answers each question that "Questions after the batch"
leaves to the user. When the user then tells you to land, that also approves both
lists.

## reviewer

Write your findings in `outputs/review-{{persona.name}}.md` of the task
folder. Write there also your verdict and the commits that you reviewed, with
the full commit id of the tip that you reviewed
(`git rev-parse task/<task id>`). Next to that id, write the scope of the
review: the plan, the whole task branch, or which commits or finding IDs. Each review
round states its own tip and scope.

Give each finding the ID `R<round>-<n>`. `<round>` is 1 for your first review of
the task, and goes up by 1 with each later review. It is not the number in the
field `ROUND` of your brief. `<n>` counts the findings of the round from 1.

{{include "fragments/own-findings-first.md"}}
The same holds for `findings.md` and for each review or verdict of another
member. Then read these files, and add what you missed.

Check each finding that your brief gives in `OPEN FINDINGS`, and in a later round
also each open finding of your earlier rounds. For each ID, write under
`## Findings` that the fix closes it, with the evidence, or that it is still
open.
