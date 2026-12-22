# ADR 0045: Governance of lessons and backlog

- Status: Accepted; amended by [ADR 0046](0046-rules-of-a-task.md) (which review findings go into a batch item, and the section of the page that holds the rule about an item change that needs the owner)
- Date: 2026-12-21
- Amends: [ADR 0031](0031-lesson-files-for-process-feedback.md) (the one folder
  of the lesson files, the status values, the `Tally` line and the checks),
  [ADR 0042](0042-short-improve-steps.md) (the status `planned` and its
  closing, the expiry of lessons, and the work of the steward in a step)

## Decision

The owner decided the design on 2026-12-20 (N4, N5, N7, N8) and 2026-12-21
(GV-1 to GV-13). The [backlog design](../80-development/60-backlog-and-indexes.md)
is the one home of the format of an item, of its values, of the checks and of
the indexes. The [process feedback design](../80-development/50-process-feedback.md)
is the one home of the rules of the work (section 6.4) and of the rules of the
lessons (section 8).

- **Three folders of lessons**: one for the live statuses, one for `done` and
  one for `retired`. A lesson keeps its ID and its file name, and its file follows
  its status. The folders and their rules are in section 8 of the process feedback
  design.
- **The status `done`.** A `backported` or `adopted` lesson gets it after 3
  counted runs in a row with no break. The steward proposes it in the improve
  batch, and the owner approves it there (GV-2). The steward checks the archive
  of each task for these lessons as for a `trial` lesson, and the streak starts at
  0 when this task lands (GV-10). The `Tally` has an optional last part
  `streak <n>` for this count. A break in a `done` lesson, or a change of its item
  that makes it wait on a code fix, reopens it, as a record,
  to the status that it had before `done`, with `streak 0` (with no `streak` part
  when it waits on a code fix).
- **Lifecycle rules of the lessons** (GV-12, GV-13): a triage line for each
  `proposed` lesson in each step, the counts of lessons for each status and the
  oldest `proposed` lesson in the report, the `Home` of a retired lesson set to
  where the rule went, and no status "parked" (a trial that no run uses is
  proposed as `adopted` or `retired`, and the owner chooses).
- **One file for each backlog item**, `docs/80-development/backlog/B-<number>.md`,
  with a title and 8 fixed fields (`Kind`, `Priority`, `Status`, `Target`,
  `Recurring`, `Source`, `Seen`, `Closed`) and three sections (`What`,
  `Why it waits`, `Done when`). The values of `Kind` (eight, GV-9), `Priority`,
  `Status` and `Target` come from fixed lists. The
  field `Recurring` marks work that repeats, so the expiry of P3 items skips it
  (GV-12). Done items are in `backlog/done/`, and merged and obsolete items are in
  `backlog/closed/`. `P1` means that a task of the order of the owner needs the
  item, up to S2a1, or that it is a safety gap with harm seen and no plan (GV-5,
  GV-6).
- **Two generated indexes.** `docs/80-development/40-backlog.md` is the backlog
  by priority, and `.agent-team/feedback/lessons-index.md` is the lessons by
  folder. A golden-file test builds each, and `make index` writes them. A
  committed index that differs from the files fails `make test`.
- **Links by ID.** A page, a lesson, a prompt or an item names an item or a
  lesson by its ID in a code span, not by a path and not by "the row that
  starts". A dangling ID, a duplicate ID and an unknown value fail `make check`.
- **The fields map one to one to GitHub issues** (title with the ID, labels,
  state and body). No integration is built.
- **The work.** Small review findings go into one batch item for each area. The
  lead gives out each new ID. A task brief names the IDs that it closes, and a
  script checks them in the landing check; an improve step names them in a brief
  of the steward. Each improve step sorts the new items and brings the
  owner the P0 and P1 items with no schedule, all decision items and each close.
  A P3 item expires after six landed tasks with no new source, is listed one step
  before it closes, and then closes as `obsolete` with the reason `expired`. The
  clock starts at the landing of this task (GV-3). An item with `Recurring` `yes`
  or with the target `shellwarden` never expires (GV-12, and the owner answer of
  2026-12-22 for the guard items, which stay open until the guard integration
  slices take them).
- **The counting rule N4.** Once a lesson is planned on a code fix, members write
  no more notes for it, and the steward records "waits on `<item ID>`" instead of
  adding breaks; after the fix lands, the guard's refusals are the measure. It
  covers each lesson whose `Home` names a live item (status `open`, `blocked`,
  `decision` or `planned`) of kind `safety`, `bug` or `tooling`, whatever its
  status. `I-15` and `I-94` stay covered while their guard fix is open in
  `shellwarden` (GV-11), so the rule also takes a live item with the target
  `shellwarden`. A covered lesson has no `streak` and no proposal of `done`. This
  replaces the rulings of the improve steps of 2026-12-20 and 2026-12-21.
- **The sort and the move.** The steward sorts each existing row, in parallel
  with the code. The owner approves the P0 and P1 items, the decision items and
  each close, and then the rows move (GV-1). The owner approved the 13 P1 items,
  the 11 decision items, seven merges and the close of one row as done (GV-6,
  GV-7, GV-12). The task takes the rows of the second and the third improve step
  with it (GV-4), and the guard rows of the rethink plan get the target
  `shellwarden` and are not closed. The subfolders task, not this task, changes the
  layout tests of the frozen `internal/claude/guard.py`, as a named exception to
  the freeze (GV-8).
- **The checks are Go tests** of the root module, in `internal/resolve`, where
  the parser of the lesson files is. They add no dependency and no command. One
  new make target, `make index`, writes the two indexes.

## Rejected alternatives

- **Keep the table and add columns.** A row has long cells and no name, so a link
  says "the row that starts", and every writer edits one file. The owner decided
  one file for each item (N7).
- **A new tool in the tools module for the checks and the indexes.** It would
  need its own parser of the lesson files, which is a second home of the format,
  or a move of the 640 lines of the lesson tests out of the root module, which
  the tools module cannot import.
- **A command of agent-team for the checks.** It adds a command that users get
  and must support, for a rule of this repository only.
- **A check outside `make test`.** `make check` and the pre-push hook would need a
  new target, and CI would need a new step.
- **No committed index**, built when a reader asks. The steward and the lead must
  then run a program to read the lessons, and the docs cannot show the list. The
  owner decided a generated index (T1).
- **Item IDs like `L-<date>-<hex>`.** They need no allocation, but they are long
  and hard to say. The owner decided `B-<number>` (T3).
- **A table of the lesson files with their folder in one field**, so no move.
  Retired lessons are about half of the 212, and the live folder stays hard to
  read.
- **Delete the done and closed items.** A link, a lesson `Home` and a `Closed`
  reason name them, and git history is hard to search by ID.
- **A GitHub integration now.** It needs credentials and a decision on where the
  issues live. The mapping is the contract, so the integration can come later.
- **The expiry of each item.** P0 to P2 items stay until a decision closes them
  (GV-3: only P3 expires).
- **A priority above P3, or a target, for a recurring item.** It hides that the
  work repeats, and the expiry would still need a way to skip it. A field says it
  once, and it maps to one GitHub label (GV-12).
- **A status `parked` for a lesson.** It adds a folder rule and a test for a state
  that is either a rule of the project or a rule that is not needed. The owner
  chose to propose `adopted` or `retired` (GV-13, rider B-096).
- **Six kinds only.** Of the 195 rows at the first sort, 47 are a new capability
  or a change of structure with no defect, and no kind of the six fits them. A
  forced kind hides what the item is (GV-9).

## Rationale

On 2026-12-21 the backlog had about 190 rows and the lessons had 212 files, 113
of them retired. A reader must open a file or read a table to learn what is
open. Files with fixed fields can be checked by a test, sorted by a program and
copied to GitHub. A folder for the work that is over keeps the live list small.
The checks run in `make test`, so each writer meets them before a push, and the
pre-push hook and CI need no change.

## Related

- [Backlog items and generated indexes](../80-development/60-backlog-and-indexes.md):
  the design.
- [Process feedback](../80-development/50-process-feedback.md): sections 6.4 and 8.
- [Plan](../80-development/plans/2026-12-21-governance-plan.md): the rounds and
  the criteria.
- [ADR 0042](0042-short-improve-steps.md): the improve steps that this ADR
  changes.
