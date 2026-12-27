# ADR 0015: A brief file for each fix round

- Status: Accepted; amended by [ADR 0031](0031-lesson-files-for-process-feedback.md) (the record of the trial `I-23`), [ADR 0036](0036-round-files-and-start-of-a-task.md) (the round file is in the core, and `validate` refuses a member name that clashes with it), [ADR 0047](0047-subfolders-of-a-task-folder.md) (the place of the brief files)
- Date: 2026-12-13
- Amends: [ADR 0012](0012-review-files-by-member.md) (the brief files)

## Decision

The owner decided on 2026-12-13 that each later round of a brief for a
member can be a file of its own, `brief-<member>-fix-<n>.md`. It is a task
file of the kind "brief", and it belongs to the member `<member>`.

The test of ADR 0012 treats it as it treats the other task files. A prompt
and an allow rule of a member name only the round files of that member, or
the generic `brief-<member>-fix-<n>.md`. They write `<n>` or `*` for the
round. The core [team workflow](../30-team-workflow.md) does not use this
name.

Known limit: a member name can end in `-fix-` and digits. Then the file name
is not unique. `brief-developer-fix-1.md` can be round 1 for `developer` or
the first brief of `developer-fix-1`. Do not give a member such a name.
`validate` does not refuse it.

## Rejected alternatives

- Write each later round as a section of the first brief. A member can miss
  a section that is added to a file that it already read.
- Make `validate` refuse a member name that ends in `-fix-` and digits. It
  changes which teams are valid, for a file name that the core team workflow
  does not use.
- Use another form of the name that cannot clash with a member name. The
  owner decided on this form for register row `I-23` before the decision on
  the clash, and kept it.
- Add a dated amendment section to ADR 0012. The
  [documentation rules](../../.claude/rules/docs.md) do not allow a change of
  an accepted ADR other than its status line.

## Rationale

The owner approved register row `I-23` as a trial of this repository for the
hand-off of a fix round. In one task, the lead added a fix round as a section
of the first brief. The member did not see it, and the hand-off stalled. A new
file for each round is a clear hand-off, because the message to the user names
it.

The owner accepted the known limit. No member of the default team has a name
with that ending. Only the lead writes briefs, and its allow rule covers each
Markdown file of a task folder. So no allow rule depends on the name of a brief
file. A `validate` refusal is a product change, and a trial of this repository
does not justify it.

## Related

- [ADR 0012](0012-review-files-by-member.md): the task files by member.
- [Configuration generator](../20-config-generator.md#12-testing): the task
  file test.
- [Improvements register](../90-decisions/0031-lesson-files-for-process-feedback.md): row
  `I-23`.

## Notes

- 2026-12-16: the link of the improvements register under Related now points to ADR 0031, because the register was removed (commit `0ce57291` has it), by [ADR 0031](0031-lesson-files-for-process-feedback.md).
