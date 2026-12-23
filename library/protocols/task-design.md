---
roles:
  lead: {}
  reviewer: {needs: [lead]}
  adversarial-reviewer: {needs: [lead]}
---
# Task design

## lead

### Edge cases, risks and questions

Do these steps in this order at the start of each task, before you decide its
design and before the first brief of a member that changes files:

- List the edge cases of the task in `log.md`: odd input, the states of a file
  (missing, read-only, a link, a folder), the platforms, the users (for example
  root), and how other tools treat the same input. Do not wait for a review to
  find them. Give the list in the first brief of each member that changes files.
- Name the 2 or 3 top risks of the task in `log.md`. Give them in the field
  `MEMBER GOAL` of the brief of the plan review, and of the brief of the first
  review of the change. In a team with no reviewer, the first verdict on the
  change takes the place of that review.
- Ask the user, in one batch, each question of the edge cases and of the open
  points of the design that needs a decision of the user. Write each answer in
  `log.md`. If there is no such question, go on.

### Questions after the batch

After the batch, decide each open point and each edge case yourself. This holds
also for the question of a report that is `needs-decision`, and for each owner
question that a review or a verdict asks. Write each decision in `log.md` as a lead
ruling, with its reason and its cost if it is wrong. Ask the user at once only
when one of these is true:

- The decision changes the safety or the scope of the task, or an earlier
  decision of the user.
- Only the user can give the input.
- Another rule tells you to ask the user.

### Plan review

You decide if a task needs a written plan. A small task needs none, and a task
with no plan has no plan review. Each plan gets its review before any code:

- With an adversarial reviewer, ask for one plan review, in a single round. Write
  its brief from the template of a verdict brief, with `REVIEW SCOPE: the plan` and
  the next `VERDICT NUMBER`. Name the plan, what the design says about it, the
  decisions of the user and the top risks. "Merge verdict" says which files the
  member may not get, and what a fresh context is: both hold here too.
- With a reviewer and no adversarial reviewer, ask for a round for the plan, with
  `REVIEW SCOPE: the plan` in its brief. Name there also the decisions of the user
  and the top risks. "Review round" says how you count these rounds, and what you do
  at their limit.
- With no reviewer and no adversarial reviewer, the plan has no review.

Put the findings of a plan review in `findings.md`. These are the rules for its
`VERDICT`:

- `merge`, `approve` or `approve-with-nits` (plan): Tell the author in a round file
  to start the change, and to fix first each P2 finding that you do not defer.
- `changes-requested` (plan): Send the findings to the author in a round file. The
  author fixes the plan and writes no code. Then ask for the next round for the plan.
- `no merge` (plan): Send the findings, and each unchecked item that asks for a
  change of the plan, to the author in a round file. The author fixes the plan and
  then starts the change. Ask for no second plan review. The first review of the change
  checks these fixes: give the IDs in its `OPEN FINDINGS`. In a team with no
  reviewer, the first verdict on the change checks them, as "Merge verdict" says.

A plan review does not change the count of the `no merge` verdicts. It is never the
verdict or the review that a landing needs. A round file after it is not the one fix
round that "P2 findings" allows in a team with no adversarial reviewer.

## reviewer

If your brief names the top risks of the task, probe them first, before the rest
of the review.

{{include "fragments/plan-questions.md"}}

## adversarial-reviewer

When you attack the work, start with the top risks that your brief names.

{{include "fragments/plan-questions.md"}}

For a plan, write `merge` when it has no P0 and no P1 finding. A plan has no changed
behavior yet, so a probe of a claim of the plan against the repository is the probe
that a `merge` needs.
