# ADR 0031: Lesson files for process feedback

- Status: Accepted; amended by [ADR 0042](0042-short-improve-steps.md) (the status values, the tally, the lines of a lesson and when it gets a file), [ADR 0045](0045-governance-of-lessons-and-backlog.md) (the three lesson folders, the status `done`, the `streak` part of the tally and the checks)
- Date: 2026-12-16
- Amends: [ADR 0015](0015-brief-file-per-fix-round.md) (the record of the
  trial `I-23`), [ADR 0018](0018-review-rules-in-core.md) (the improvements
  register and the run records as the record of the trials and their runs),
  [ADR 0019](0019-general-core.md) (the record of a backport and of a
  partial backport)

## Decision

The owner decided on 2026-12-16 that process feedback takes the room of its
lessons, not of its runs. The
[process feedback design](../80-development/50-process-feedback.md) is the
one home of the design that follows.

- **One file for each lesson**, `.agent-team/feedback/lessons/<ID>.md`, with
  a fixed set of lines: the title, `Status`, `Keywords`, `Rule`, `Measure`,
  `Decided`, `Tally`, `First` and at most 10 lines of `Recent`. A lesson
  file stays for life: retiring a lesson changes its `Status` and `Home`.
- **Lesson IDs.** An existing `I-<n>` keeps its number and its file name. A
  new lesson is `L-<yyyymmdd>-<6 lower-case hex>`, with the hex from
  `openssl rand -hex 3`, so several writers need no central allocation.
- **One writer of existing lessons.** Any writer may add a new lesson file.
  Only the process steward changes a lesson file that exists, because two
  branches that change one `Tally` line conflict.
- **Status values:** `proposed`, `trial`, `adopted`, `core candidate`,
  `backported` and `retired`, followed by the destination, `project`,
  `core` or `unsure`. A merged lesson is `retired` with
  `Home: merged into <ID>`.
- **The hand-off is current state only**, in
  `.agent-team/feedback/handoff.md`, overwritten by each run. Git keeps the
  old versions.
- **These are removed:** the improvements register, the run records, the
  hand-off files of earlier runs and the run record template. The measures
  of a task go in the report of the process steward.
- **A process note names its lesson:** `I-94` helped, `I-94` broken, or
  `new`. A `broken` tag may carry the number of breaks, as in
  `I-94` broken 3, and with no number it means 1, so `broken` counts breaks
  (owner decision, 2026-12-16).
- **A counted run is a task that used the lesson**, also when no member wrote
  a note about it. The steward checks each `trial` lesson against the
  archive, and writes the check in its report. A run that did not use the
  lesson adds a "not used" `Recent` line and changes no number of the tally
  (owner decision, 2026-12-16).
- **Checks.** Go tests in `internal/resolve` check the format of each lesson
  file and that no prompt of the project names a lesson that is retired or
  unknown. No product code, command or dependency is added.
- **Migration**, once. Each register row becomes one lesson file. `runs` is
  the number of "used" entries of the Runs column, and `helped` the "used"
  entries that report no break. `broken` is the sum of the counts that the
  entries state, plus 1 for each "used" entry that reports a break with no
  count, as a new `broken` tag with no number counts (owner decision,
  2026-12-16). `Rule` is the Change text, `Measure` the Recommendation and
  `Decided` the newest decision. A test compared each row with its lesson
  before the register was removed, so it compared the stated counts only:
  the 1 for a break with no count came after it. Git keeps the removed files
  (commit `0ce57291` has them), and the test is in the commit that added the
  lesson files.
- **Accepted ADRs may get dated notes.** The owner decided on 2026-12-16
  that, besides its status line, an accepted or superseded ADR may get dated
  notes, with no change of its decision text: a link whose target was
  removed or moved may point at a new target, and a fact that a later probe
  or record shows to be wrong may get a correction. The
  [documentation rules](../../.claude/rules/docs.md#adrs) hold the rule. ADR
  0015 and ADR 0019 use it: one link of each now points at this ADR, because
  the file that it linked is removed. ADR 0016 uses it for a correction.

## Rejected alternatives

- **An event log**, one JSON file for each event, with compaction rules.
  Its data grows with the number of runs, and compaction needs rules that
  never drop an event without a verified home. The owner stopped it.
- **Keep the register and the run records.** Each run adds a record of
  hundreds of lines and an entry to each row, so both grow with the runs.
- **Only the lines of the first design**, with no `Rule`, `Measure` and
  `Decided`. A `proposed` lesson has no other home for its rule.
- **Tallies with `runs` only.** It drops the breaks, which are the measure
  of most lessons.
- **New IDs `I-<n>` from one writer.** Parallel teams and the improve step
  write at the same time, and would take the same number.

## Rationale

The register row of a lesson grew with each run, and the run records and
hand-offs held one file for each run, so the cost of reading them grew with
time. A lesson file is small, a search for its ID finds it for years, and git
keeps what a file no longer says. The tally and at most 10 recent lines hold
the evidence that a decision of the owner needs.

## Related

- [Process feedback](../80-development/50-process-feedback.md): the design.
- [Orchestrator and team runs](../40-orchestrator.md#64-the-hand-off-r33):
  the open work on the hand-off.
- [Orchestration requirements](../80-development/plans/2026-12-13-orchestration-requirements.md):
  R33 and R34.
