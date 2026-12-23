# ADR 0036: Round files and the start of a task in the core

- Status: Accepted; amended by [ADR 0037](0037-task-file-templates.md) (the field `ROUND` of a brief, not its title, names the kind of a round; the lead resumes a task from `status.md`), [ADR 0039](0039-protocols-between-members.md) (the home of the rules for round files, the reading order and the hand-offs), [ADR 0047](0047-subfolders-of-a-task-folder.md) (the place of the round files)
- Date: 2026-12-17
- Amends: [ADR 0015](0015-brief-file-per-fix-round.md) (the round file is in
  the core, and `validate` refuses a member name that clashes with it)

## Decision

The owner decided on 2026-12-16 and 2026-12-17 (G3 of the backport project,
decisions S3, S4, S6 and G3-1 to G3-4, G3-8 to G3-13) that two rules of the lead of
this repository move into the core library. The core lead and the work
folder fragment now say:

- **Round files.** The first brief of a member is `brief-<member>.md`. Each
  later round for that member (a fix round, a review round or a verdict) is
  a new file `brief-<member>-fix-<n>.md`. `<n>` starts at 1 for each member
  and counts the later rounds of all kinds, so one file name has one
  meaning (owner decision G3-10). The verdict number `<n>` of
  `verdict-<n>-<member>.md` is a separate count, not the round number. A
  round is never a section added to a brief that exists. The round file
  names the brief that it builds on, and its title names its kind of round:
  "Fix round", "Review round" or "Verdict". The title is a reading aid for
  the member.
- **Reading order.** A member reads its first brief and then each round file,
  from the lowest `<n>` to the highest. Where they differ, the newest round
  wins. A round that contradicts an owner decision of an earlier round is an
  open question: the member reports it and does not act on it (owner
  decision G3-11).
- **Hand-offs.** Each hand-off message, also for a first brief, names the
  full path of the file that it hands over, and the start tip of the round:
  the output of `git rev-parse task/<task id>`, one for each repository of a
  task across repositories. The generated section Hand-offs says it too: the example
  message of the hub, and the text of a team without messages, name the
  start tip next to the path of the brief (owner decision G3-12).
- **The start of a task.** In step 1 of the core lead, before it creates
  anything for a task, the lead looks in the work folder for a task folder
  with the same task ID. If one exists, it reads its `log.md` first, does
  not create again what the log names, makes sure that each one exists,
  writes what it found in `log.md` and continues from the last status
  entry. When the folder has no `log.md`, or a branch or a worktree has the
  task ID and no folder, the lead has no log to read, so it stops and asks
  the user (owner decision G3-9).
- **A member name that clashes.** `validate` and `build` refuse a member name
  that ends in `-fix-` and digits. The error is a `*MemberNameError` that
  matches `ErrMemberName` (section 7.4 of the
  [configuration generator design](../20-config-generator.md#74-team)). The
  check reads the merged team, so a name that a patch or the session file
  adds is refused, and a name that a layer removes with `null` is not.
- **One home.** The core text (`library/personas/lead.yaml`, steps 1 and 2,
  and `library/fragments/work-folder.md`) is the one home of the rules
  above, except the name refusal, whose home is section 7.4 of the
  configuration generator design (owner decision G3-13). The
  [team workflow](../30-team-workflow.md#5-the-work-folder) points to them
  and does not restate them.

Stays in this repository: the hand-off read at the start of a run (lead
trial rule 14), the sentence that the steward counts only a fix round in
"Fix briefs" (lead trial rule 17, section 7.1 of the
[process feedback design](../80-development/50-process-feedback.md#71-measures)),
and the request to write owner answers with more than one reading as open
questions. The trial mechanism does not move to the core (owner direction of
2026-12-17, item 9 of section 8.2 of the process feedback design), so the
core text has no trial word, no lesson word or ID, and no `.agent-team/`
path.

## Rejected alternatives

- Keep the known limit of ADR 0015 and do not refuse the name. ADR 0015 kept
  it because the core team workflow did not use the name. The core now uses
  it, and a team of any project can name a member `developer-fix-1`. The cost
  of the refusal is one error, a test and a docs paragraph.
- Put the same-ID check in the list "look for old tasks" of the git
  workflow. That list looks for tasks that nobody has open. The same-ID check
  is about the task that the lead starts, so it belongs to step 1 of the
  lead.
- Add the rounds to the first brief as sections. A member can miss a section
  that is added to a file that it already read (ADR 0015).
- A counter of `<n>` for each kind of round. Then `brief-reviewer-fix-1.md`
  could be a fix round and a review round.

## Rationale

Lessons `I-16`, `I-23` and `I-27` of this repository each had 7 counted runs
with no break (their `Tally`), and the owner approved the backport. The rules
do not depend on one project, so a team of any project gets them from the
core. The refusal of the clashing member name closes the one gap that ADR
0015 left open.

## Related

- [ADR 0015: A brief file for each fix round](0015-brief-file-per-fix-round.md)
- [ADR 0012: Review and verdict files by member](0012-review-files-by-member.md)
- [ADR 0019: The core library is general](0019-general-core.md)
- [Team workflow, the work folder](../30-team-workflow.md#5-the-work-folder)
- [Process feedback, backports](../80-development/50-process-feedback.md#82-backports)
