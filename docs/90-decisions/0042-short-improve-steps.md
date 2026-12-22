# ADR 0042: Short improve steps and planned lessons

- Status: Accepted; amended by [ADR 0045](0045-governance-of-lessons-and-backlog.md) (the closing of a `planned` lesson, the work of the steward in a step and the counting of a lesson that waits on a code fix), [ADR 0046](0046-rules-of-a-task.md) (the work of the steward in a step: the attack list of the plan review)
- Date: 2026-12-20
- Amends: [ADR 0031](0031-lesson-files-for-process-feedback.md) (the status
  values, the `Tally` line, the `Recent` lines, the tally of a merged lesson,
  when a new lesson gets a file, and the values of `Home`)

## Decision

The owner decided each point on 2026-12-20. The aim is an improve cycle that is
better, more actionable and faster. The
[process feedback design](../80-development/50-process-feedback.md) is the one
home of the rules, with their details.

- **Short steps.** An improve step runs after every two or three landed tasks,
  and not one time for each run. One branch and one check cover these tasks, and
  the steward counts them in this step.
- **Restart.** After a step that changes a prompt, the lead asks the user to
  restart the team between two tasks.
- **Two notes.** A single note stays in the report of the steward. A second note
  of the same mistake makes the lesson file.
- **Themes.** A change is counted by its theme and names every lesson that it
  closes. The limit stays at 5 changes for each step.
- **Expiry.** A `proposed` lesson that does not recur in six landed tasks is
  `retired` with `Home: expired`. This rule replaces the "not ranked" rule of
  2026-12-15.
- **A returning mistake.** When the mistake of a retired lesson that was not
  merged comes back, the lesson is `proposed` again. The steward writes this as
  a record, with no approval, as for a new `proposed` lesson. Its report lists
  each such lesson.
- **A status `planned`.** It is for an approved change that waits for a task or a
  backlog row, which `Home` names. `core candidate` is only for a rule that ran
  in this repository and that the owner approved to move to the core. The report
  of the steward shows what waits for each task. When the row or the task closes,
  the next improve step sets the new status, so a task needs no extra round for
  it.
- **A short check of the trials.** The report quotes the archive only for a trial
  that a task used. The trials that a task did not use are one line.
- **A count of notes.** `Tally` gets a last part, `notes <n>`. The ranking uses
  it. `runs`, `helped` and `broken` show only whether the rule helped.
- **Merges.** The lesson that stays takes over the tally of the merged lesson. A
  merge adds the notes and the breaks, and counts a task that both lessons share
  as one run.
- **Questions.** The lead logs each question to the owner on a line of its own,
  with the time and the stage.

The design also states the counting rules that earlier improve steps had to
settle with a ruling.

## Rejected alternatives

- **One improve step for each run**, as the last phase of the team that ends
  (owner decision of 2026-12-15). A run now has many tasks, so the changes come
  late, and the notes of one step are too many for one batch.
- **A count of each task at its landing.** It needs a branch and a check for each
  task.
- **`core candidate` for each approved change that waits.** It was the status of
  32 lessons, and 28 of them were not rules on their way to the core.
- **Keep the "not ranked" rule next to the expiry.** It drops a lesson that keeps
  recurring, only because others rank higher.
- **A merge that adds the tallies with no count of notes.** A note with the tag
  `new` adds no run and no break. So the sum for a group of 14 lessons was 2 runs
  and 2 breaks, both from one task, and it did not show how often the mistake
  came back.
- **A restart only at the end of a run.** A changed prompt then has no effect on
  the next tasks, and nothing can measure it.

## Rationale

On 2026-12-20 the triage had 98 `proposed` lessons, and a step may bring at most
5 changes. Short steps, themes, the two-note rule and the expiry keep the list
small. The steps stay cheap, because one line for each question and one number
for each lesson are enough for the measures.

## Related

- [Process feedback](../80-development/50-process-feedback.md): the design.
- [Orchestrator and team runs](../40-orchestrator.md#54-the-run-end-and-the-improve-phase):
  the improve phase.
- [Orchestration requirements](../80-development/plans/2026-12-13-orchestration-requirements.md):
  R33 and R34.
