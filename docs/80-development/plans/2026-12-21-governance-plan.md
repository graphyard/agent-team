# Plan: governance of lessons and backlog

Date: 2026-12-21. Branch: `task/2026-12-21-governance`. Round 1 of the task is
this plan, the design text and
[ADR 0045](../../90-decisions/0045-governance-of-lessons-and-backlog.md). It
writes no code. A reviewer checks the design before the code round. Fix round 1
puts the owner answers GV-5 to GV-12 and the lead rulings on the open questions
of round 1 into the design, the ADR and this plan, and it adds the four lesson
riders of GV-12. It writes no code either. The later rounds are in section 7.

## 1. Goal

Put lessons in three folders with a generated index, and make the backlog one
file for each item with fixed fields and a generated index by priority, with
links by ID and checks that `make check` runs. Move the rows of the old table.
Take the counting rule N4 and the backlog rows of the second and the third
improve step with the task.

Design text, with one home for each rule:

| Rule | Home |
|---|---|
| The lesson folders, the status `done`, `streak`, the reopen rule, the counting rule N4 (T1, T2, T9) | [process feedback, section 8](../50-process-feedback.md#8-the-lesson-files) |
| Writers, nit batches, the `Closes` line, the improve step for the backlog, the expiry of P3 items (T5, T6) | [process feedback, section 6.4](../50-process-feedback.md#64-the-backlog-in-the-work-of-the-team) |
| The item file, the values, IDs and links, the GitHub mapping, the two indexes, the checks (T3, T4, T7) | [backlog design](../60-backlog-and-indexes.md) |

Other pages link to these homes and do not repeat the rules. ADR 0045 records
the decision and the rejected options, and amends
[ADR 0031](../../90-decisions/0031-lesson-files-for-process-feedback.md) and
[ADR 0042](../../90-decisions/0042-short-improve-steps.md).

## 2. Where each owner decision goes

| Source | Decision | Criteria |
|---|---|---|
| N4, N8 | The counting rule moves to this task | C14 |
| N5 | New and closed rows go in `40-backlog.md` as before until the task lands | section 6 |
| N7 | One design-and-migration task, one ADR | ADR 0045 |
| GV-1 | The steward sorts the rows in parallel. The owner approves only the P0 and P1 items, the decision items and each close | C20 |
| GV-2 | `done` after 3 counted runs in a row with no break, for `backported` or `adopted`, proposed by the steward and approved in the batch | C5, C6 |
| GV-3 | Only P3 expires, after six landed tasks with no new source, listed one step before it closes as `obsolete` with the reason `expired`. The clock starts at the landing | C16 |
| GV-4 | Both improve-step rows ride. The guard rows get the target `shellwarden` and stay open | C18, C19, C21 |
| GV-5 | The order of the tasks: governance, subfolders, G4, S2a1, then codegraph use and the two scripts | C10 (the `P1` meaning in the design) |
| GV-6 | `P1` means needed by a task in that order up to S2a1, or a safety gap with harm seen and no plan | C10, C20 |
| GV-7 | No `P0` item at the sort | C20 |
| GV-8 | The subfolders task, not this task, changes the layout tests of `guard.py`, a named exception to the freeze | none here; section 8 names it |
| GV-9 | Eight kinds: safety, bug, process, tooling, docs, decision, feature, refactor | C9, C10 |
| GV-10 | `done` count: the steward checks the archive of each task for `backported` and `adopted` lessons as for `trial`; the streak starts at 0 when this task lands | C5, C6 |
| GV-11 | N4 covers each lesson whose `Home` names an open item of kind safety, bug or tooling, whatever its status; `I-15` and `I-94` stay covered while their guard fix is open in `shellwarden` | C14 |
| GV-12 | The 7 merges and the close of B-114 are approved. The riders B-158 rules 1 and 3, B-096, B-116 and B-117 ride in this task. A `Recurring` marker for B-004 and B-044 | C16, C17, C20, C24 to C28 |
| R34-SG | `internal/claude/guard.py` is frozen | no change to the guard in any round, except the exception of GV-8 in the subfolders task |

## 3. Criteria

Each criterion has the test that proves it and a control run: the defect that the
test must find, run through the same command. Round 2 writes each test first and
quotes its failing run. "Docs only" means that a reviewer reads the text and no
test can fail on it.

| ID | Serves | Criterion | Test | Control run (the defect) |
|---|---|---|---|---|
| C1 | T1 | The lesson tests read the three folders, and refuse a status in the wrong folder | `TestReadLessonFolders`: each of the 8 statuses in each of the 3 folders (24 cases, counted) | a `retired` file in `lessons/`: the test must name the path and the folder. Mutant: drop the folder check |
| C2 | T1 | One ID in two folders, a name that differs only in case across folders, an entry that is not a lesson file, and a missing or linked optional folder | the same test, one case for each | the same ID in `lessons/` and `lessons/done/`. Mutant: check each folder alone |
| C3 | T1 | The reading of all prompts goes through the three folders, and a prompt may name a `done` lesson | `TestDeadRefs` (cases for `done`, and for a lesson in `retired/`), `TestLessonReferencesAreLive` on disk | a prompt that names a lesson that only `retired/` holds: must fail. Mutant: read the live folder only |
| C4 | T1 | The lesson index is generated and compared, with the counts of lessons for each status and the `First` date of each lesson | `TestLessonIndex` (golden), `TestLessonIndexOrder` (scrambled input: `I-10` before `I-9` in the input, `L-` IDs by date, then hex, and the status order of the live table), `TestLessonIndexCounts` (the 7 statuses, the count of each, 0 for a status with none) | change one `Tally` and do not run `make index`: the test must fail and name `make index`. Mutant: sort by text; mutant: count `retired` as `done` |
| C5 | T2 | The status `done` is valid only in `done/`, the `streak` part is valid only for `adopted`, `backported` and `done`, and `streak` is at most `helped` | `TestParseLessonValues` and the folder cases | `streak 2` on a `trial` lesson: refused. `streak 5` with `helped 3`: refused |
| C6 | T2 | The rule of `done`, the reopen rule and the counted run for `adopted` and `backported` are in the process page | docs only | the reviewer finds a rule that the process page leaves out |
| C7 | T1 | A `merged into <ID>` names a lesson, not itself, with no cycle | `TestMergedInto` | a name with no file, the lesson itself, and A to B to A |
| C8 | T1 | The relative links of a lesson file resolve, so a move that does not change the depth of the links fails | `TestLessonLinksResolve` | move a file to `retired/` and keep `](../../../docs/...)`: must fail |
| C9 | T3 | The item file has its name, ID, 8 fields in order (with `Recurring` `yes` or `no`), 3 sections and a `Done when` list. Each value is in its list | `TestReadBacklog`: one case for each refusal of the table in design section 7 (each edge case of section 5) and one valid case, counted | a field missing, a field repeated, `Priority: P9`, `Kind: Bug`, `Kind: feature` (valid), `Recurring: maybe`, `Seen: 2026-13-40`, `Closed: none` in `done/`. Mutant: skip the value list |
| C10 | T3 | The values of the design tables are the constants of the code, and no more: 8 kinds, 4 priorities, 7 statuses and 28 targets | `TestBacklogDesignValues`: reads the tables of the design page, and counts 8, 4, 7 and 28 | add `Target: x` to the constants only: must fail. Remove a row from the page: must fail. Drop `feature` from the constants: must fail |
| C11 | T3 | The backlog index is generated and compared, with the order of the design | `TestBacklogIndex` (golden), `TestBacklogIndexOrder` (`B-1000` after `B-999`, an empty priority prints `None.`, a `\|` in a title) | an item changed and no `make index`: must fail and name it |
| C12 | T4 | `make check` refuses an unknown value, a duplicate ID and a dangling ID | the tests C9 and C13 run in `make test`, which `make check` runs | on the worktree: set `Priority: P9` in an item, copy an item to a second name with the same ID, name `B-999` in an item. Each: `make test` fails with its reason, and `make check` stops at it. Undo each |
| C13 | T4 | A dangling ID and a duplicate ID are found in the items, the lessons and the project layer, and a link to a done, closed or retired file is valid | `TestBacklogRefs`, `TestDuplicateIDs` | an ID in a lesson `Home` with no file. A reference to a closed item: must pass |
| C14 | T9 | The counting rule N4 is in the process page, with the quoted text | docs only. `TestLessonFiles` accepts the `Recent` line `<task id>: waits on <ID>` and C13 finds a dangling ID in it | a `waits on B-999` line with no item: C13 fails |
| C15 | T5 | A task brief names the IDs that it closes, and `scripts/check-closes.sh` checks them | `TestCheckCloses` in `internal/tools`, with a git fixture | the brief names `B-005` and the branch moves nothing; the branch moves `B-006` and the brief does not name it; no `Closes:` line. Each: exit 1 and the ID on stdout. Equal sets: exit 0 |
| C16 | T6 | The expiry of P3 items is in the process page, with what the steward does in each step | docs only. A test that no process page text names an expiry other than six tasks is not possible; the first real use is the second improve step after the landing | the reviewer checks that the steward persona (round 4) states both steps, and that `Recurring` `yes` is skipped |
| C17 | T7 | The fields map one to one to a GitHub issue, `Recurring` included (the label `recurring`) | `TestBacklogGitHubMapping`: each field of the code is in the mapping table, and each row of the table is a field or a part | add a field to the code only: must fail. Drop the `Recurring` row of the table: must fail |
| C18 | T10 | The three parts of the row of the second improve step are done. The row has the ID `B-168`, the target `governance` and the status `planned`; it closes when this task lands (lead ruling 3 of the sort brief) | the existing `TestProjectPatchesBuild` and `projectMarks()` (part 1 and 2 add marks; part 2 adds a test that fails for an unmarked numbered rule); docs for part 3 | before the code: the test of part 2 fails for the 20 rules with no mark (the row names them). At the move, `B-168` is in `backlog/done/` with `Closed` naming this task |
| C19 | T11 | The three parts of the row of the third improve step are done (`B-169`, the same ruling) | `TestProjectPatchesBuild` with the 11 new marks | a prompt rule with no mark: fails. At the move, `B-169` is in `backlog/done/` |
| C20 | T8 | Each of the 195 rows of the old table has an item, with the kind, priority, status and target of the sort. The owner approved 13 `P1` items, 11 decision items, 7 merges and the close of `B-114`; there is no `P0` item. The splits (`B-055` by step, part 2 of `B-175`) add items. The count never goes down | a one-time check of the move (section 6), and `minBacklogItems` in `TestBacklogFiles` | delete one item file: the count fails. The one-time check counts, with the commands of section 6, 195 rows at `b38d96e`, and after the move 195 files plus the split items, with 185 in the live folder before the splits, 3 in `done/` (`B-114`, `B-168` and `B-169`) and 7 in `closed/`; the counts by priority are P0 0, P1 13, P2 51 and P3 131 |
| C21 | T12 | Each of the 22 guard items has `Target: shellwarden` and `Status: open`: `B-097`, `B-176` to `B-194` without `B-178`, `B-088`, `B-098` and `B-173`. Part 2 of `B-175` (the protected files named in `guard.py`) is a new item with the target `shellwarden`, and `B-175` keeps part 1 | a one-time search with `scripts/same-kind.sh` over the items, and one count: 22 items with the target and 22 with the status `open` | one item of the set with another target or status: the search finds the odd one. `B-097` is a `decision` item in the sort table and the ruling says `open` (OQ-14) |
| C22 | T1, T3 | `make index` writes both files, and a second run changes nothing | `make index` twice and `git status --porcelain` | none after the second run. Mutant: add the date to a line: the second run differs |
| C23 | T3 | An item file and a generated index are clean for `make mdlint`, and the docs checks find each item page linked | `make mdlint`, `TestDocsConsistency` | an item with a heading after a list and no blank line: `make mdlint` must fail |
| C24 | T1 (rider B-158 rule 1) | The steward does a triage pass over the `proposed` lessons in each step: one line for each, with the ID, `First`, `notes`, the step of its expiry and `wait`, `merge into <ID>` or `retire` | docs for the rule (process page, section 8). The steward persona (round 4) states the pass, with a mark in `projectMarks()` | before the persona change: the mark of the new sentence fails `TestProjectPatchesBuild`. The first real use is the first improve step after the landing |
| C25 | T1 (rider B-158 rule 3) | The report of the steward shows the count of lessons for each status and the oldest `proposed` lesson, from the lesson index | `TestLessonIndexCounts` and `TestLessonIndex` (the `First` column), see C4. The steward persona states that the report quotes them (round 4, a mark) | the count of a status that is wrong in the index: `TestLessonIndexCounts` fails. Mutant: drop the `First` column: the golden test fails |
| C26 | T1 (rider B-096) | The status table of section 8 and section 8.3 of the process page say what happens to a trial that no run uses: `adopted` or `retired`, with no status "parked" | docs only. A search: `sh scripts/same-kind.sh '\bpark(?:ed)?\b'` over the tracked files finds the word only in history (ADRs, plans, lessons, the backlog) and in the explanation of the decision (section 8.3 and ADR 0045) | before: the search finds section 8.3 ("gets a proposal to park it") and `docs/40-orchestrator.md:642` ("when a trial is parked or retired"). After round 4: the orchestrator page does not, and section 8.3 only says that there is no such status |
| C27 | T1 (rider B-116) | The retirement step of the steward sets `Home` too: `none`, `merged into <ID>` or the file that replaces the rule. The process page (section 6.2 step 6) and `.agent-team/personas/process-steward.yaml` (step 7) say it | docs for the page. The persona text with a mark in `projectMarks()` | before the persona change: the mark of the new words fails `TestProjectPatchesBuild`. The lesson tests accept any `Home` of a retired lesson, as today |
| C28 | T1 (rider B-117) | Each field of the test struct `lesson` that only `TestParseLessonValues` reads is removed, and each field that the index or a check reads stays. The index reads `runs`, `helped`, `broken` and `notes`, and the destination of the status | `go vet` and the tests, and one search after round 2 step a2: `git grep -n '\.destination\|\.runs\|\.broken\|\.notes\|\.hasNotes' -- internal/resolve` | before (at `15e17d8`): the reads of the five fields are in `TestParseLessonValues` only. After: each field that remains has a read outside it, and `deadcode -test` and the linter pass. A field that the index adds (`helped`, `streak`) has a read in the index |

## 4. Rulings

Each ruling is `Ruling: what — why — cost if wrong`.

- R-1. Ruling: the checks and the generators are Go tests of the root module,
  in `internal/resolve`, next to the parser of the lesson files, with
  `testutil.AssertGolden` and the variable `AGENT_TEAM_UPDATE_GOLDEN`. —
  The lesson parser is in `lessons_test.go`, which the tools module cannot
  import, and a second parser would be a second home of the format. A test
  runs in `make test`, so `make check` and the pre-push hook need no change
  (lead ruling 3). — Cost if wrong: moving the tests to the tools module means
  moving about 800 lines and the parser together, and changing no behavior.
- R-2. Ruling: one new make target, `make index`
  (`AGENT_TEAM_UPDATE_GOLDEN=1 go test -count=1 -run '^Test(Lesson|Backlog)Index$'
  ./internal/resolve/`). — The steward may run `make test` in its bare form only,
  and a bare target is the command that it and the lead can allow. — Cost if
  wrong: one target and one row of the commands table of `CLAUDE.md`.
- R-3. Ruling: IDs are `B-<number>` with at least 3 digits, and a number above 999
  is valid, so there is no cap to refuse. The index sorts by the number. — A
  cap would make a check fail at the 1000th item, with no gain. — Cost if wrong:
  a one-line pattern.
- R-4. Ruling: the lead proposal for allocation stands, with one rule for the
  lead and the steward: the next number above the highest in `origin/main` and
  on each local `task/*` branch (the command in design section 4). — A branch
  that is local is visible at once, because worktrees share the branch refs. A
  clash of two uncommitted branches shows as a duplicate at the rebase, and the
  second branch renumbers. — Cost if wrong: one renumbering and its references.
  Tried on: the pipe `grep -oE 'B-[0-9]+' | sort -t- -k2 -n -u | tail -1`
  printed `B-1000` for the input `B-007`, `B-012`, `B-1000`, `B-999`, `B-1000`
  (scratch run, round 1), and `git for-each-ref` lists the 4 refs of this
  repository. Not tried: a repository with items on a branch (the hook refuses
  `git` in another folder).
- R-5. Ruling: an item has the folders `done/` for `done` and `closed/` for
  `merged` and `obsolete`. — The owner asked for "done and closed items in
  folders of their own" (T3), and the two groups differ in how a reader treats
  them: work that landed, and work that will not be done. — Cost if wrong: one
  more `git mv` for each file and one constant.
- R-6. Ruling: an item file and a lesson file hold no relative link. A reference
  is an ID or a path in a code span. — A relative link breaks when the file moves
  to another folder, and an item moves at least once. For lessons, 29 files have
  relative links today, and C8 makes the move of each fix its links. — Cost if
  wrong: a broken link in a retired record that no test sees.
- R-7. Ruling: the lesson index is `.agent-team/feedback/lessons-index.md`, and not
  in the lesson folder. — The folder holds only lesson files. Making it a file in
  `feedback/` leaves the folder rule simple. — Cost if wrong: one `git mv`.
- R-8. Ruling: `40-backlog.md` keeps its path and the heading `## Open items`. — 95
  hits link the page, and 5 link the anchor `#open-items` (ADR 0035). — Cost if
  wrong: an edit of 95 links.
- R-9. Ruling: the batch item for small findings has `Kind` `bug` and `Priority`
  `P3`, one for each area (a package or a topic, as the groups of the steward in
  its report), with the `Target` of the area. — The brief of the steward gives 13
  such groups, and a target (28 values) is too wide for one batch. Each new small
  finding renews the clock of its item. — Cost if wrong: a relabel of the batch
  items. This replaces the ruling of round 1 (one for each target).
- R-11. Ruling: the marker of GV-12 is a field `Recurring` with the values `yes`
  and `no` in each item, and a GitHub label `recurring` when `yes`. — A field is
  checked like the others and maps one to one (T7). A target or a priority would
  mix two things. — Cost if wrong: one field less, and a value of `Target`
  (`claude-update`) that names the same two items.
- R-12. Ruling: the 28 targets are the list of the process steward, with its
  meanings, with no merge. — The lead checked the list against all 195 rows. I
  found no two values that one rule could merge: each one is a task, a step or a
  kind of place that an item waits for. `S2a2` and `S2d` have no item yet, and
  the split of `B-055` gives them one. — Cost if wrong: one constant, one table
  row and the items that use it.
- R-13. Ruling: the lesson index shows the destination in the Status column and the
  `First` date in a column of its own. — Rule 3 of B-158 asks for the oldest
  `proposed` lesson, and B-117 asks that no field of the test struct is read only
  by one test. The index reads the five fields. — Cost if wrong: one column.
- R-10. Ruling: the check script `scripts/check-closes.sh` is a shell script with
  git, like `scripts/check-messages.sh`, and its test is in `internal/tools`. —
  The landing check must be mechanical to find a task that closes an item that
  its brief does not name, and the reverse (T5). — Cost if wrong: remove one script and
  one test, and the lead checks by eye.

## 5. Edge cases

Each answer is in the design, and each test is in section 3.

| ID | Case | Answer | Test |
|---|---|---|---|
| E1 | A lesson or an item in the wrong folder | Refused: the path, the status and the folders that the status allows | C1, C9 |
| E2 | One ID in two folders | Refused: both paths. Checked over the union of the three folders before the per-file checks | C2, C13 |
| E3 | Two IDs that differ only in case | Refused, also across folders. IDs have `B`, `I` and `L` in upper case, so a lower-case name is refused by its pattern too | C2, C9 |
| E4 | A file that is not a regular `.md` file, a link or a subfolder | Refused in each folder. The live folder may hold the two subfolders by their names only, and each of them must be a folder, not a link. A missing optional folder is empty | C2, C9 |
| E5 | A missing, unknown, repeated or misordered field | Refused with the line: the file has the 8 fields in one order, so the line that is not the next field is the error | C9 |
| E6 | A field value with a line break | A value is the rest of its line. A second line is the next field or an error. A carriage return, a tab and a space at an end are refused | C9 |
| E7 | A `merged into <ID>` to a retired or a missing lesson | Missing, itself and a cycle are refused. A lesson that is `retired` is a valid target, because a chain of merges ends at a retired lesson when the last one expired (OQ-3) | C7 |
| E8 | An ID above 999 | Valid. The width is at least 3 digits, with no leading zero beyond that | C9, C11 |
| E9 | A committed index that differs from the files | `make test` fails and names `make index` | C4, C11 |
| E10 | A row in the old format added on another branch during this task (N5) | Section 6 | C20 |
| E11 | The order of the entries, no time stamp, LF line ends, a clean `make mdlint` | Design section 6. The text of an index depends on the files only | C4, C11, C22, C23 |
| E12 | A link to a lesson file path, when the file moves to a subfolder | Section 6: the links become IDs before the move, and the links inside a moved lesson file get one more `../` in the move commit | C8 |
| E13 | An item in `done/` with `Closed: none`, or a live item with a `Closed` reason | Refused | C9 |
| E14 | A section with only `none` or `tbd`, an empty `Done when` | Refused | C9 |
| E15 | A byte order mark, a CRLF line end, no line end at the end | Refused | C9, C11 |
| E16 | Two branches add an item with one ID, or both change the index | The duplicate shows at the rebase, and the second branch renumbers. An index conflict is solved by `make index` | C13 |
| E17 | A reopened item or lesson | `git mv` back, with the status changed in the same commit. Checked by C1 and C9 (the folder follows the status) | C1, C9 |
| E18 | An ID in a place that the dangling check does not read (an ADR, a plan) | Not checked: they are dated records. Named in "What the checks do not find" | none |
| E19 | A P3 item with `Recurring` `yes` (`B-004`, `B-044`) | The expiry skips it, and the steward never lists it. The value is checked like the others | C9, C16 |
| E20 | A `Recurring` item that the owner closes | A decision closes it (`obsolete` or `done`), with a `Closed` reason. Nothing else does | C9 |

## 6. The move, the links and the rows added on other branches

**Links by ID (A5).** Round 4 changes the references in this order, so that each
commit passes `make test`:

1. The links to a lesson file path become the ID in a code span. The search is
   `git grep -lE 'feedback/lessons/[A-Za-z0-9-]+\.md'`, which gives 56 hits in 4
   files at `b38d96e` (`40-backlog.md`, the plan `2026-12-19-tdd-skill-plan.md`,
   and two tests). The two tests hold fixture strings, not links, and stay. The
   links of `40-backlog.md` go with the table. The plan is a dated record: its
   links become IDs, with a note. The 39 lesson files that link `40-backlog.md`
   keep a relative link to that page, which stays, and get one more `../` when
   they move.
2. The words "the row that starts ..." become the ID. The sort table gives the
   new ID of each row, found by the start of its text. A script in the scratchpad
   (not committed) reads the sort table and replaces each reference. `sh
   scripts/same-kind.sh 'row\s+that\s+starts'` gives 46 hits in 40 files at
   `b38d96e` (`git grep -c 'row that starts'` gives 44 lines, because a phrase
   that wraps over two lines is not one hit). The other forms are `backlog row "<text>"` and
   `the row "<text>"`: the search `sh scripts/same-kind.sh
   'backlog\s+row\s+[“"]'` finds them. The lessons are changed by the steward,
   because only the steward changes a lesson file that exists. The other files
   are changed by the developer.
3. The item files are written by a script from the sort table.
4. The steward moves the lesson files with `git mv` and changes their `Home`
   lines. The developer's script has already fixed the links of the 29 lesson
   files that have relative links, in the same commit as each move (lead ruling
   on OQ-11: the developer writes the script, and the steward runs the move and
   reviews the diff).
5. A test, `TestNoRowReferences`, refuses "row that starts" in the lessons, the
   project layer and the docs, except in ADRs, plans, research notes and reports.

**A row added in the old format on another branch (A5, E10).** Until this task
lands, new rows go in `40-backlog.md` (N5). The task branch rebases on
`origin/main` before the owner gives the go:

1. After the sort is approved, the lead tells each other branch that adds rows to
   put them in the old table and to name their text in the report.
2. At each rebase of this task, the developer lists the rows that `origin/main`
   added since the base tip: `git diff <base>..origin/main --
   docs/80-development/40-backlog.md`. For each, the lead gives a kind, a
   priority and a target (the lead wrote the row), and the developer's script
   writes its item with the next ID.
3. The table is gone after the move. A branch that still adds a row in the old
   form meets a conflict at its own rebase, because the page is now generated.
   It writes an item file instead, and runs `make index`. C11 fails for the page
   if the branch edits the table by hand.
4. After the landing, the lead reads the table of each open branch. The
   branches that were open at the landing are listed in `log.md`.

**The count (T8, C20).** The old table has 195 rows at `b38d96e`: `git show
b38d96e:docs/80-development/40-backlog.md | grep -c '^| '` prints 196, which is
the 195 rows and the header line (the delimiter line starts with `|-`, so it is
not counted). The sort table of the steward has one line for each row, `B-001` to
`B-195`, in page order. The files after the move are the 195 rows plus the items
that the splits add, in three folders: 7 merged rows and the `B-114` close are
not deleted, they move to `closed/` and `done/`. The rows `B-168` and `B-169`
(T10, T11) stay in the table until the move, and close as `done` there, at the
landing (lead ruling 3 of the sort brief), not in round 3.

**Each audit claim that the sort acts on (T8).** The outside audit
(`outside-notes/backlog-audit-rows-2-87.md` and `-88-172.md`) was made by a fast
model, and its claims are not checked. The sort table has a column "Verdict and
evidence" for each row. For a row that the sort closes or changes by an audit
claim it holds the command and its output, or the `path:line`, that the steward
ran. A claim with no check changes nothing. The control: the reviewer takes 10
closes or changes at random, and runs the command of each. A claim that the
command does not support is a finding. The steward checked 11 claims (3 duplicate
claims, 1 obsolete claim, 7 partly-done claims) and 4 merges that the audit did
not claim.

**The first areas of batch items (T5, OQ-15).** The steward proposed 13 groups of
small rows (section "Groups of small review nits" of its report). Their names are
the first areas for new small findings: (1) test gaps of the S1 packages; (2)
small product fixes of the S1 packages; (3) `agent-team task check`
(`internal/taskfile`); (4) text checks of the core; (5) build setup, hooks and
`check-commit.sh`; (6) docs page checks (`TestDocsConsistency`); (7) tests of
`internal/resolve` from G2b, the protocols and macOS; (8) `.gitignore` and the
git fixtures of the tests; (9) links to nothing in the library and the project
layer; (10) the project root `/` and the work root; (11) flaky tests and
coverage; (12) checks of the `superpowers` source; (13) docs nits. A batch item
is made when the first new finding of an area comes, not at the move.

## 7. The rounds

The rounds run in this order. The sort of the rows is the work of the steward,
and it ran at the same time as round 1 (GV-1): its table is
`report-process-steward.md` of the task folder, and the owner approved its P1
items, decision items, 7 merges and the close of `B-114` (GV-6, GV-7, GV-12). One
member writes in the worktree at a time.

| Round | Who | What |
|---|---|---|
| 1 | developer | This plan, the design, ADR 0045 and the marks of the amended ADRs. Review before round 2 |
| 2 | developer | The code and the tests of the lesson folders, the item format, the checks and the two indexes (a1 to a4 below). The two improve-step rows do not wait for the move, so round 3 follows it |
| 3 | developer | The work of the two improve-step rows (T10 `B-168`, T11 `B-169`), with their marks. The rows stay in the table, with the status `planned`; they close as `done` at the move, when the task lands (lead ruling 3 of the sort brief) |
| 4 | developer, steward | The move: links by ID, the item files from the sort table, the lesson moves, the prompts, the riders of the prompts (C24, C25, C26, C27), the orchestrator design (below), the count (section 6). It starts only after the owner approves the sort (STOP AT), and it closes `B-168` and `B-169` |
| 5 | reviewers | Review rounds and the verdict, as the limits of the review protocol say |

**Round 2 in order.** Each step writes the failing test first and quotes its run.

- a1. The lesson tests (C1, C2, C3, C5, C7, C8): `readLessons` reads three
  folders. The on-disk test `TestLessonFiles` passes at once, because the folders
  `done/` and `retired/` do not exist yet.
- a2. The lesson index and `make index` (C4, C22), with the counts and the
  `First` column (C25, the test part), and the clean-up of the test struct
  `lesson` (C28, rider B-117): the index reads `runs`, `helped`, `broken` and
  `notes`, so the step runs the search of C28 and removes each field that nothing
  but `TestParseLessonValues` reads. The first golden file is written for the live
  folder only.
- a3. The item parser, the values, the design test and the mapping test (C9, C10,
  C17). The tests run on fixtures. No item file is in the repository yet, so the
  on-disk tests wait for round 4.
- a4. The backlog index and the dangling-ID and duplicate checks (C11, C12, C13),
  on fixtures, with `TestBacklogFiles` and `TestBacklogRefs` turned on in round
  4.
- a5. `scripts/check-closes.sh` and its test (C15).
- a6. The docs of the code: the commands table of `CLAUDE.md` (the target `make
  index`), the checks list of the static analysis design, `statusExempt` of
  `internal/tools/docs_test.go` (a test first: the pages of
  `docs/80-development/backlog/` need no status line), and `.claude/rules/docs.md`
  (the rule that new work goes in the backlog folder, which waits for round 4, so
  that the rule and the table change in one commit).

**Round 4 prompts.** These change a prompt, so each needs its mark in
`projectMarks()` and a restart of the team after the landing. Lead rule 21 and the
fragment `backlog-rows.md` name the item files, the `Closes` line and the
landing check. The steward persona names the folders, `make index`, the sort,
the owner list and the expiry, the triage and the counts (C24, C25), and the
`Home` of a retirement (C27). The lead writes in `log.md` that the team must
restart.

**Round 4: the orchestrator design** (lead ruling on OQ-10). The IDs `B-<number>`
of this task are the stable backlog IDs that S2d promises, so round 4 changes
these four places of `docs/40-orchestrator.md` (the line numbers are those at
`15e17d8`, and round 4 finds each by its text):

| Line | Text now | Change |
|---|---|---|
| 535 | "a backlog row with a stable ID" (section on the queue items) | the item is a backlog item with its ID `B-<number>` |
| 672 | "stable backlog IDs (`I-71`) ship before that first hand-off" | the IDs exist (`B-<number>`, the governance task); the sentence says so, and `I-71` is no longer the name of the step |
| 944 | "IDs for the backlog rows (`I-71`), before the first hand-off of the orchestrator" (section 7.8, S2d) | removed from the "Adds" of S2d, with the sentence in section 7.8 that the IDs exist |
| 1368 | "the stable backlog IDs ship in S2d" (the row M-4 of the review table) | "the stable backlog IDs `B-<number>` shipped in the governance task" |

Round 4 also puts the text of the row `B-195` (owner decision S2a1-W of
2026-12-21) into section 7.2 of the same page, because the owner said that it goes
there with the next docs task that changes the page. The text, from the row at
`b38d96e`, is four parts that `start` must do, after what failed at the restart of
the team on 2026-12-21: (1) `start` passes the agent environment of the caller
into the herdr core explicitly, at least `CLAUDE_CONFIG_DIR`, and later the
variables of other providers, and prints it (on 2026-12-21 the core started
without `CLAUDE_CONFIG_DIR`, so each member read `~/.claude.json` and stopped at
"Trust this folder?"); (2) the trust answer for the `trust_paths` of the build
(section 5.2, step 5 of `start`) moves into S2a1 from later in S2, because a team
of a new project hits the trust prompt on each new clone; (3) `start` makes the
GUI space, gives each member the label `herdr.space`, opens the `work` tab on the
work folder, and puts the `bin/` folder of the environment on the `PATH` of the
members; (4) `start` waits until each member shows that it is ready (auto mode
on), and names each member that stops at a dialog, with its screen. `B-057` merges
into `B-195`, so the text for section 5.10 and the README that `B-057` holds goes
with it (the item `B-195` has the final text after the move, and round 4 copies
that text, not this summary). Round 4 also changes the words "when a trial is
parked or retired" (`docs/40-orchestrator.md:642`), by C26.

## 8. Dependents

The searches ran in the worktree at `b38d96e` (the brief gives the search of the
lead at `5a13407`).

| Dependent | Why | Plan item |
|---|---|---|
| `docs/80-development/50-process-feedback.md` | sections 6.2, 6.3, 6.4, 8, 8.1 to 8.3, 9 and 10 | round 1 (done). Line 544 ("the row that starts "Write two scripts ...") waits for round 4 |
| `docs/80-development/60-backlog-and-indexes.md` | new page | round 1 |
| `docs/80-development/README.md` | links the new page and the plan | round 1 |
| ADRs 0031, 0042, `docs/90-decisions/README.md` | amended | round 1 |
| `internal/resolve/lessons_test.go`, `lessonrefs_test.go` | read one folder | a1 |
| `internal/resolve/backlog_test.go` (new) | the item checks and the two index tests | a3, a4 |
| `internal/tools/docs_test.go` (`statusExempt`) | an item page has no status line | a6 |
| `internal/tools/scripts_test.go` or a new test | `check-closes.sh` | a5 |
| `Makefile`, `CLAUDE.md` (commands), `docs/80-development/10-static-analysis.md` | `make index`, the checks | a2, a6 |
| `.claude/rules/docs.md` | "add a row there" | round 4 |
| `.agent-team/personas/lead-trial.yaml` (rules 21 and 24) | the one writer of rows; the improve step | round 4 |
| `.agent-team/fragments/backlog-rows.md` | the rule of the rows | round 4 |
| `.agent-team/personas/process-steward.yaml` | the paths, `make index`, the sort and the expiry | round 4 |
| `internal/resolve/projectlayer_test.go` (`projectMarks()`, the steward text at line 188) | marks for the changed prompts | rounds 3 and 4 |
| `internal/resolve/projectlayer_test.go` lines 89 to 91 | `TestTrialRulesNameCoreSections` pins the words "The steward adds a backlog row" in step 4 of section 8.2, which lead rule 21 cites. A first draft of round 1 changed the word and `make test` failed on it (`projectlayer_test.go:114`), so step 4 keeps "backlog row, an item" until round 4 changes the pinned phrase, the page and rule 21 in one commit | round 4 |
| `.agent-team/fragments/process-notes.md`, `.agent-team/feedback/handoff.md` | name the folder `feedback/lessons` and "backlog rows" | round 4 (a search finds each) |
| `.markdownlint-cli2.yaml` (line 24) | `.agent-team/feedback/lessons/**` already covers the subfolders. The lesson index is not under it and is linted | none, a test of C23 |
| `docs/20-config-generator.md`, `30-team-workflow.md`, `35-member-messages.md`, `40-orchestrator.md` | 40 links to `40-backlog.md` stay valid. The words "backlog row ..." stay as history | round 4, only the forms "row that starts" and `backlog row "<text>"` |
| `docs/40-orchestrator.md` lines 535, 672, 944, 1368 (checked at `15e17d8`: each line has the text in section 7) | they promise "stable backlog IDs (`I-71`)" in S2d | round 4 (OQ-10) |
| `docs/40-orchestrator.md` section 7.2 | the text of `B-195` (S2a1-W) goes there | round 4 |
| `docs/40-orchestrator.md` line 642 | "when a trial is parked or retired" | round 4 (C26) |
| `internal/claude/guard.py` layout tests (lines 585, 625 and 1289 at `b38d96e`) | the subfolders task changes them (GV-8) | not this task; the move of `probes-<member>/` is the row `B-142` |
| The backlog rows `B-158` (rules 1 and 3), `B-096`, `B-116` and `B-117` | the riders of GV-12; each closes or narrows when its criterion (C24 to C28) passes | round 2 (C28) and round 4 (C24 to C27); `B-158` rule 2 is T1 |
| ADRs 0032, 0035, 0038 and 6 plans | link `40-backlog.md`. ADR 0035 uses the anchor `#open-items` | none: the page and the heading stay |
| `docs/20-config-generator.md` line 2103 | "backlog row B11" | round 4, after the sort: B11 is a label of a row, not an ID of the new form |
| 56 lesson-path hits (4 files) and the 39 lesson files that link `40-backlog.md` | section 6 | round 4 |

## 9. Open questions

### 9.1 Answered

The questions of round 1 are answered by an owner decision or a lead ruling of
2026-12-21. Each answer is in one home, and the plan items name it.

| ID | Question | Answer | Where |
|---|---|---|---|
| OQ-1 | A counted run for `backported` and `adopted`, and the start of the streak | GV-10: the steward checks the archive as for `trial`, and the streak starts at 0 when this task lands | process page, section 8, "Done and reopened" |
| OQ-2 | Which lessons N4 covers | GV-11: each lesson whose `Home` names an open item of kind `safety`, `bug` or `tooling`, whatever its status. `I-15` and `I-94` stay covered while their guard fix is open in `shellwarden` | process page, section 8, "A lesson that waits on a code fix" |
| OQ-3 | A `merged into <ID>` to a retired lesson | Lead ruling: valid | design page, section 7 (Merges), E7 |
| OQ-4 | "All decision items" | Lead ruling: the items whose status or kind is `decision` | process page, section 6.4 |
| OQ-5 | The values of T3 | Lead ruling: the 28 targets of the steward, with the eight kinds of GV-9. The meanings of `P0` to `P3` are in the design, with GV-5, GV-6 and GV-7. R-12 gives my reason for no merge of targets | design page, section 3.3 |
| OQ-6 | The fields `Seen` and `Closed` | Lead ruling: they stay | design page, section 3.2 |
| OQ-7 | The sort items and the limits of the batch | Lead ruling: they do not count | process page, section 8.3 |
| OQ-8 | A small review nit | Lead ruling: my reading stands (a P2 finding, a few lines in one file, no decision of the owner) | process page, section 6.4 |
| OQ-9 | The guard rows of section 8 | Lead ruling: the 19 rows of the "Map of section 8" of the steward (`B-097`, `B-176` to `B-194` without `B-178`) and `B-088`, `B-098` and `B-173`, all `shellwarden` and open. Part 2 of `B-175` splits off with the target `shellwarden` | C21 |
| OQ-10 | The promise of stable IDs in S2d | Lead ruling: the IDs `B-<number>` are those IDs. Round 4 changes the four places and adds the S2a1-W text to section 7.2 | section 7 of this plan ("Round 4: the orchestrator design") |
| OQ-11 | Who fixes the links of a moved lesson file | Lead ruling: the developer writes the script, the steward runs the move and reviews the diff | section 6, item 4 |

### 9.2 Open

Each question is for the lead and the owner. The design uses the reading in the
third column until it is answered. The report of the fix round repeats this list.

| ID | Question | Reading in the design | Cost if it changes |
|---|---|---|---|
| OQ-12 | GV-12, rider B-158 rule 1: what is a "triage pass over the `proposed` lessons"? | One line for each `proposed` lesson that is not in a theme of the batch: ID, `First`, `notes`, the step of its expiry, and `wait`, `merge into <ID>` or `retire`. A merge and a retirement go to the batch | the persona text and the mark of C24 |
| OQ-13 | GV-12, rider B-096: what does "park" set? The row is a `decision` item, and the owner approved it in this task with no choice named | There is no status "parked". A trial that no run used in three runs is proposed as `adopted` (the rule stays) or `retired` | a new status, with a folder rule and a test |
| OQ-14 | `B-097` is a `decision` item in the sort table (it is one of the 11 decision items that the owner approved), and the ruling of OQ-9 says that each guard item is `open` | C21 follows the ruling: `open`. The owner list keeps `B-097` by its kind, because OQ-4 takes the items whose kind is `decision` too | one status of one item, and C21 counts 21 `open` |
| OQ-15 | T5: do the 13 groups of small items of the steward become batch items at the move (their rows merge into them, about 85 rows), or only the new small findings go into batch items? | Only new findings. The rows keep their own items (the 7 approved merges are the only ones). The first areas of batch items are the 13 groups | the count of C20, and the merges that the owner must approve |
| OQ-16 | GV-12, rider B-117 asks to remove the fields `destination`, `runs`, `broken`, `notes` and `hasNotes` of the test struct `lesson`. The lesson index (design, section 6) reads `runs`, `helped`, `broken`, `notes` and the destination | C28: remove each field that only `TestParseLessonValues` reads after the index exists, and keep each that the index or a check reads | none removed, if the index reads all of them |

## 10. Needed backlog items (reported, not written)

The lead is the one writer of rows. Round 1 proposes none that the plan does not
already carry. The report of round 1 lists the follow-ups that the design leaves.
