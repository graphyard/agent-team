# ADR 0012: Review and verdict files by member

- Status: Accepted; amended on 2026-12-13 (a file for each later round of a
  brief, [amendment](#amendment-2026-12-13))
- Date: 2026-12-12
- Amends: [ADR 0010](0010-team-workflow.md) (the review file, the `Edit`
  rule of the core `reviewer`, and the landing check)

## Decision

The owner decided on 2026-12-12 that each member on a persona writes its
own files in a task folder, also when two members share one persona.

- A reviewer writes `review-<member>.md`. The core `reviewer` allows
  `Edit(/{{team.work_dir}}/*/review-{{persona.name}}.md)`, so in the
  settings the rule is `Edit(//<work root>/*/review-<member>.md)`. The
  default member `reviewer` writes `review-reviewer.md`.
- The core prompts, the fragments and the [team
  workflow](../30-team-workflow.md) use this name. Where ADR 0010 says
  `review.md`, read the review file of a reviewer.
- A project persona that writes merge verdicts, such as the adversarial
  reviewer of this repository, writes `verdict-<n>-<member>.md` and allows
  `Edit(/{{team.work_dir}}/*/verdict-*-{{persona.name}}.md)`.
- A finding ID keeps the form `R<round>-<n>` or `V<verdict>-<n>` when one
  member writes the reviews or the verdicts of a task. When two or more
  members write them, the lead adds the member name, for example
  `reviewer-2:R1-1`.

The owner also decided which review counts before the lead lands a task.
A review whose scope is the whole task branch must name the tip of the
branch as reviewed, and no review may have an open defect. A review of a
slice, or another partial review, does not count for the tip. Each review
round states its scope next to the full commit id of the tip: the whole
task branch, or which commits or finding IDs. This replaces the rule of ADR
0010 that the tip is the last commit that `review.md` names.

The owner decided on 2026-12-12 that the same rule applies to merge
verdicts. In this repository, the trial rules of the lead land only a tip
that a `merge` verdict on the whole task branch names, except a change that
takes the light check ([process feedback](../80-development/50-process-feedback.md#9-approvals-and-the-light-check),
section 9). A scoped verdict can close findings, but it does not count for the
tip. Each verdict states its scope next to the full commit id. The owner
decided on 2026-12-13 that the light check also replaces the tip check of step
1 of "Push and merge". Before the push, the lead must still check that
`git rev-parse task/<task id>` prints the commit that the lead checked. If it
does not, the lead must do the light check again on the new tip.

The owner also decided these two trial rules on 2026-12-12:

- The `merge` verdict on the whole task branch is the tip check of the trial.
  It replaces the review of the whole task branch that the rule for reviews
  requires, so review rounds after a verdict may be scoped.
- The trial allows at most 2 verdicts on the whole task branch, unless the
  user allows more. Scoped verdicts do not count for this limit.

A test in `make test` gives each persona two members. It fails when the
prompt or an allow rule of a member names a brief, report, review, verdict
or probes file of another member, or a fixed name.

## Rejected alternatives

- Keep `review.md` for the first reviewer and add a suffix only for more
  reviewers. A persona has one text for all its members, so it cannot name
  the first member in another way.
- Let each review that names the tip count for the landing check. With
  more than one reviewer, a review of one slice can name the tip while no
  review read the rest of the branch.
- Keep one `review.md` with a section for each reviewer. Two members then
  write one file and can overwrite each other.

## Rationale

With one name for each persona, a second reviewer wrote the same file as
the first one, and its allow rule let it change that file with no
question. The member name is unique in a team, so it makes the file name
unique.

## Related

- [Team workflow](../30-team-workflow.md): the design.
- [ADR 0010](0010-team-workflow.md): the team workflow and its `Edit`
  rules.

## Amendment 2026-12-13

The owner decided on 2026-12-13 that each later round of a brief for a
member can be a file of its own, `brief-<member>-fix-<n>.md`. It is a file
of the kind "brief". The test of the Decision section treats it as it
treats the other task files. A prompt names only the round files of its own
member, or the generic `brief-<member>-fix-<n>.md`, with `<n>` or `*` for
the round. The core [team workflow](../30-team-workflow.md) does not use
this name.

Known limit, which the owner accepted: a member name can end in `-fix-` and
digits. Then the file name is not unique. `brief-developer-fix-1.md` can be
round 1 for `developer` or the first brief of `developer-fix-1`. Do not give
a member such a name. `validate` does not refuse it.
