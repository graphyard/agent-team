---
roles:
  lead: {}
  reviewer: {needs: [lead]}
limits: {plan_rounds: 3, code_rounds: 3}
---
# Review round

## lead

### Review round

If a review, `review-<member>.md`, has an open P0 or P1 finding, write a new
round file (see "Briefs and reports"). Do this until no review has an open P0
or P1 finding, or the limit on the review rounds stops it. A defect that a
review gives no rank counts as P1. These are the rules for the other values of
the `VERDICT` of a review:

- `approve` (review): Rewrite `status.md`; go on to the landing check.
- `approve-with-nits` (review): As `approve`, and give each P2 finding to the
  user as a follow-up task in the landing check.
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

Before you land, do the landing check in each repository of the task: in the
main checkout of that repository, run `git rev-parse task/<task id>`. A review
whose scope is the whole task branch, in a `review-<member>.md`, must name this
commit id as reviewed, and no review may have an open P0 or P1 finding. A review
of a slice, or another partial review, does not count for this commit id. If no
review of the whole task branch names it, give a reviewer a new brief for such a
review first. Before you land, also give the user each open P2 finding as a
proposed follow-up task, and each owner question of a review, and land only
after the user answers each owner question.

## reviewer

Write your findings in `outputs/review-{{persona.name}}.md` of the task
folder. Write there also your verdict and the commits that you reviewed, with
the full commit id of the tip that you reviewed
(`git rev-parse task/<task id>`). Next to that id, write the scope of the
review: the whole task branch, or which commits or finding IDs. Each review
round states its own tip and scope.
