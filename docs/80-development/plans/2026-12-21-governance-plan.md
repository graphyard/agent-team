# Plan: governance of lessons and backlog

Date: 2026-12-21. Branch: `task/2026-12-21-governance`. Round 1 of the task is
this plan, the design text and
[ADR 0045](../../90-decisions/0045-governance-of-lessons-and-backlog.md). It
writes no code. A reviewer checks the design before the code round. Fix round 1
puts the owner answers GV-5 to GV-12 and the lead rulings on the open questions
of round 1 into the design, the ADR and this plan, and it adds the four lesson
riders of GV-12. It writes no code either. Fix round 2 fixes the findings R1-1 to R1-19 of the review
of that design, and writes no code. The later rounds are in section 7.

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
| Writers (also who gives out IDs and runs the allocation command), nit batches, the `Closes` line, the improve step for the backlog, the expiry of P3 items (T5, T6) | [process feedback, section 6.4](../50-process-feedback.md#64-the-backlog-in-the-work-of-the-team) |
| The item file, the values, the form of an ID and the allocation command, links, the GitHub mapping, the two indexes, the checks (T3, T4, T7) | [backlog design](../60-backlog-and-indexes.md) |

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
| GV-4 | Both improve-step rows ride. The guard rows get the target `shellwarden` and are not closed | C18, C19, C21 |
| GV-5 | The order of the tasks: governance, subfolders, G4, S2a1, then codegraph use and the two scripts | C10 (the `P1` meaning in the design) |
| GV-6 | `P1` means needed by a task in that order up to S2a1, or a safety gap with harm seen and no plan | C10, C20 |
| GV-7 | No `P0` item at the sort | C20 |
| GV-8 | The subfolders task, not this task, changes the layout tests of `guard.py`, a named exception to the freeze | none here; section 8 names it |
| GV-9 | Eight kinds: safety, bug, process, tooling, docs, decision, feature, refactor | C9, C10 |
| GV-10 | `done` count: the steward checks the archive of each task for `backported` and `adopted` lessons as for `trial`; the streak starts at 0 when this task lands | C5, C6 |
| GV-11 | N4 covers each lesson whose `Home` names an open item of kind safety, bug or tooling, whatever its status; `I-15` and `I-94` stay covered while their guard fix is open in `shellwarden`. "Open item" is a live item (OQ-17 gives my reading of the two parts) | C14, C33 |
| GV-12 | The 7 merges and the close of B-114 are approved. The riders B-158 rules 1 and 3, B-096, B-116 and B-117 ride in this task. A `Recurring` marker for B-004 and B-044 | C16, C17, C20, C24 to C28 |
| GV-13 | There is no status "parked": the steward proposes `adopted` or `retired` for a trial that no run used, and the owner chooses | C26 |
| Lead rulings of 2026-12-21 | The lead gives out each new ID after the landing, also for the items of the steward. `Home` of `I-15` and `I-94` names the guard item. A live item has the status `open`, `blocked`, `decision` or `planned`. A reopened `done` lesson goes back to its status before `done` | R-4, C14, C3, C5 |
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
| C3 | T1 | The reading of all prompts goes through the three folders, and a prompt may name a `done` lesson or an `adopted` lesson that was reopened from `done` (status `adopted`, `streak 0`) | `TestDeadRefs` (cases for `done`, for a reopened `adopted` lesson, and for a lesson in `retired/`), `TestLessonReferencesAreLive` on disk | a prompt that names a lesson that only `retired/` holds: must fail. A prompt that names a lesson reopened as `proposed` (the rule of `0ce57291`): must fail, so the reopen rule of the process page is the one that keeps the prompt valid. Mutant: read the live folder only |
| C4 | T1 | The lesson index is generated and compared, with the counts of lessons for each of the 8 statuses, the `First` date of each lesson and the column `Waits on` | `TestLessonIndex` (golden), `TestLessonIndexOrder` (scrambled input: `I-10` before `I-9` in the input, `L-` IDs by date, then hex, and the list of the 8 statuses of design section 6 for the counts and for the live table), `TestLessonIndexCounts` (the 8 statuses, the count of each, 0 for a status with none), `TestLessonIndexWaitsOn` (see C14) | change one `Tally` and do not run `make index`: the test must fail and name `make index`. Mutant: sort by text; mutant: count `retired` as `done`; mutant: swap `adopted` and `planned` in the order of the counts |
| C5 | T2 | The status `done` is valid only in `done/`, the `streak` part is valid only for `adopted`, `backported` and `done`, and `streak` is at most `helped` | `TestParseLessonValues` and the folder cases. The `Decided` line of a `done` lesson names its former status (E29): 4 cases, counted | `streak 2` on a `trial` lesson: refused. `streak 5` with `helped 3`: refused. A `done` lesson that is reopened to `adopted` with `streak 0` and its `Home`: valid. A `done` lesson with `Decided: 2026-12-21 owner: done, was adopted`: valid; with `done, was backported`: valid; with `Decided: 2026-12-21 owner: done`: refused; with `done, was trial`: refused. Mutant: skip the check of `Decided`: the two refused cases pass and fail the count of refusals |
| C6 | T2 | The rule of `done`, the reopen rule and the counted run for `adopted` and `backported` are in the process page | docs only | the reviewer finds a rule that the process page leaves out |
| C7 | T1 | A `merged into <ID>` names a lesson, not itself, with no cycle. The same rule holds for an item (design section 3.3) | `TestMergedInto`, and `TestMergedItems` for the items | a name with no file, the lesson itself, and A to B to A |
| C8 | T1 | The relative links of a lesson file resolve, so a move that does not change the depth of the links fails | `TestLessonLinksResolve` | move a file to `retired/` and keep `](../../../docs/...)`: must fail |
| C9 | T3 | The item file has its name, ID, 8 fields in order (with `Recurring` `yes` or `no`), 3 sections and a `Done when` list. Each value is in its list | `TestReadBacklog`: one case for each refusal of the table in design section 7 (each edge case of section 5) and one valid case, counted | a field missing, a field repeated, `Priority: P9`, `Kind: Bug`, `Kind: feature` (valid), `Recurring: maybe`, `Seen: 2026-13-40`, `Closed: none` in `done/`. The ID cases: `B-0101` and `B-000` are refused (the pattern of design section 3.1), `B-001`, `B-100` and `B-1000` are valid. The link cases: `](B-014.md)`, `](../x.md)`, `](docs/x.md)` and `](#a)` are refused, `](https://example.org)` is valid. Mutant: skip the value list; mutant: accept `[0-9]{3,}` for the ID |
| C10 | T3 | The values of the design tables are the constants of the code, and no more: 8 kinds, 4 priorities, 7 statuses and 29 targets | `TestBacklogDesignValues`: reads the tables of the design page, and counts 8, 4, 7 and 29 | add `Target: x` to the constants only: must fail. Remove a row from the page: must fail. Drop `feature` from the constants: must fail |
| C11 | T3 | The backlog index is generated and compared, with the order of the design | `TestBacklogIndex` (golden), `TestBacklogIndexOrder` (`B-1000` after `B-999`, an empty priority prints `None.`, a `\|` in a title) | an item changed and no `make index`: must fail and name it |
| C12 | T4 | `make check` refuses an unknown value, a duplicate ID and a dangling ID | the tests C9 and C13 run in `make test`, which `make check` runs | on the worktree: set `Priority: P9` in an item, copy an item to a second name with the same ID, name `B-999` in an item. Each: `make test` fails with its reason, and `make check` stops at it. Undo each |
| C13 | T4 | A dangling ID and a duplicate ID are found in the places of design section 4: the items, the lessons, the project layer (`.agent-team/` with `feedback/handoff.md`, `CLAUDE.md`, `.claude/`) and the docs pages (for `B-` and `L-` IDs), and a link to a done, closed or retired file is valid | `TestBacklogRefs`: its cases, counted in the test. The duplicate ID has no test of its own: both folder readers refuse it, and `TestReadBacklog` and `TestReadLessonFolders` hold the cases | `B-999` in `docs/80-development/50-process-feedback.md`, in `.agent-team/feedback/handoff.md` and in a lesson `Home`: each must fail. `B-999` in an ADR, in a plan and in the design page: each must pass. `I-12` in `docs/40-orchestrator.md`: must pass. A reference to a closed item: must pass. Mutant: skip the docs pages; mutant: skip `handoff.md` |
| C14 | T9 | The counting rule N4 is in the process page, with the quoted text and its scope: a lesson waits on a code fix when its `Home` names a live item of kind `safety`, `bug` or `tooling`, or of target `shellwarden`. A waiting lesson has no `streak` part and is not `done` | `TestLessonsWaitOnFix` (reads the lessons and the items): 10 cases, counted: a waiting lesson with `streak 1` fails; a waiting lesson with the status `done` fails; the same lesson when its item is in `done/` passes; an item of kind `docs` passes; an item of target `shellwarden` and kind `decision` fails with `streak 1`; a `Home` with no item ID passes; a lesson with `streak 1` whose item moves out of `done/` into the live folder (a reopen, E28) fails and names the lesson and the item; the same lesson with its `streak` part dropped passes; a `done` lesson whose item is reopened, reopened to `adopted` with `streak 0` (R3-1): fails, because `streak 0` is a `streak` part; with no `streak` part: passes. `TestParseLesson` accepts the `Recent` line `- <date> process-steward: <task id>: waits on <item ID>`, `TestWaitsRecentLineOnPage` parses the line that the process page gives, and C13 finds a dangling ID in it (a case of `TestBacklogRefs`). `TestLessonIndexWaitsOn`: the column shows the item ID for each waiting lesson and is empty for the others (the same 10 cases). `TestProcessPageRules`: the quoted sentence of N4, its three kinds with the target `shellwarden`, and the number 3 of the streak, on the process page | a waiting lesson with `streak 1`: must fail. A `waits on B-999` line with no item: C13 fails. Mutant: ignore the kind of the item; mutant: ignore the target; mutant: treat `done/` items as live; mutant: treat a live item as not waiting (the reopen case must fail); mutant: change the quoted sentence, a kind or the number 3 on the page (`TestProcessPageRules` fails) |
| C15 | T5 | A task brief, or a brief of the steward in an improve step (the round brief of the decisions, or its first brief when the step has no decision round), names the IDs that it closes on one line of its own, and `scripts/check-closes.sh` checks them. The script takes the path of the file, so the two kinds of brief need no case of their own | `TestCheckClosesScript` in `internal/tools`, with a git fixture: 21 cases, counted, and `TestCheckClosesScriptUsage` for the arguments | the brief names `B-005` and the branch moves nothing; the branch moves `B-006` and the brief does not name it; no `Closes:` line; two `Closes:` lines; the words `Closes: B-005` inside the value of `CONSTRAINTS` and no line of its own. Each: exit 1 and the ID on stdout. An item added in `done/` or `closed/` that the brief names: exit 0, and that the brief does not name: exit 1. An item moved out of `done/` (a reopen): not a close, exit 0 with `Closes: none`. Equal sets: exit 0. Mutant: read only the files that the branch moves (git `R` status) |
| C16 | T6 | The expiry of P3 items is in the process page, with what the steward does in each step, and the steward persona states both steps and the skip of `Recurring` `yes` or of the target `shellwarden` (owner answer of 2026-12-22) | `TestProcessPageRules` for the page (the skip is one of its cases). Marks in `projectMarks()` for the persona (3 marks: the listing step, the closing step, the skip) | before the persona change: each of the 3 marks fails `TestProjectPatchesBuild`. Mutant: remove the sentence of one mark from the persona: the test fails. Mutant: remove the skip of the target `shellwarden` from the page: `TestProcessPageRules` fails. The first real use is the second improve step after the landing |
| C17 | T7 | The fields map one to one to a GitHub issue, `Recurring` included (the label `recurring`) | `TestBacklogGitHubMapping`: each field of the code is in the mapping table, and each row of the table is a field or a part | add a field to the code only: must fail. Drop the `Recurring` row of the table: must fail |
| C18 | T10 | The three parts of the row of the second improve step are done. The row has the ID `B-168`, the target `governance` and the status `planned`; it closes when this task lands (lead ruling 3 of the sort brief) | the existing `TestProjectPatchesBuild` and `projectMarks()` (part 1 and 2 add marks; part 2 adds a test that fails for an unmarked numbered rule); docs for part 3 | before the code: the test of part 2 fails for the 20 rules with no mark (the row names them). At the move, `B-168` is in `backlog/done/` with `Closed` naming this task |
| C19 | T11 | The three parts of the row of the third improve step are done (`B-169`, the same ruling) | `TestProjectPatchesBuild` with the 11 new marks | a prompt rule with no mark: fails. At the move, `B-169` is in `backlog/done/` |
| C20 | T8 | Each of the 195 rows of the old table has an item, with the kind, priority, status and target of the sort. The owner approved 13 `P1` items, 11 decision items, 7 merges and the close of `B-114`; there is no `P0` item. The two splits add 5 items (`B-196` to `B-199` for `B-055`, `B-200` for part 2 of `B-175`, R-4), so the move gives 200 item files. The count never goes down, and `minBacklogItems` is 209 (the 200 files of the move, the 8 new items `B-201` to `B-208` and `B-209`) | a one-time check of the move (section 6), and `minBacklogItems` in `TestBacklogFiles` | delete one item file: the count is 199 and fails. A split of `B-055` that makes 3 new items, not 4: 199 files, fails. The one-time check counts, with the commands of section 6, 195 rows at `0ce57291` and after the move 200 files: 190 in the live folder (185 rows and the 5 split items), 3 in `done/` (`B-114`, `B-168` and `B-169`; with the four riders `B-096`, `B-116`, `B-117` and `B-158` it is 7) and 7 in `closed/`. The counts by priority are P0 0, P1 13, P2 55 (the 51 rows and the 4 split items of `B-055`) and P3 132 (the 131 rows and part 2 of `B-175`) |
| C21 | T12 | Each of the 22 guard items has `Target: shellwarden` and is not closed, and keeps the status of the sort table (`B-097` is `decision`, `B-187` and `B-189` are `blocked`, the others are `open`): `B-097`, `B-176` to `B-194` without `B-178`, `B-088`, `B-098` and `B-173`. Part 2 of `B-175` (the protected files named in `guard.py`) is a new item with the target `shellwarden`, and `B-175` keeps part 1 | a one-time check with two lists, not one count: the IDs that `git grep -l -e '^- Target: shellwarden$' -- docs/80-development/backlog` prints (the file names, sorted) are compared with the list of this row plus the new ID of the split (`B-200`), and the status of each is compared with the sort table too. The count is 23 for the target (the 22 and the split item) | one item of the 22 with another target: the list has 22 names, and the comparison names the item that is missing. A wrong item in its place also fails, because the lists are compared by name. `B-097` is a `decision` item in the sort table and keeps the status `decision` (OQ-14) |
| C22 | T1, T3 | `make index` writes both files, and a second run changes nothing | `make index` twice and `git status --porcelain` | none after the second run. Mutant: write the entries in the map order of the files, not in the order of the design: with 195 items the two runs differ (checked with the run repeated 5 times), so `git status --porcelain` shows the file after the second run |
| C23 | T3 | An item file and a generated index are clean for `make mdlint`, and the docs checks find each item page linked | `make mdlint`, `TestDocsConsistency` | an item with a heading after a list and no blank line: `make mdlint` must fail |
| C24 | T1 (rider B-158 rule 1) | The steward does a triage pass over the `proposed` lessons in each step: one line for each, with the ID, `First`, `notes`, the step of its expiry and `wait`, `merge into <ID>` or `retire` | docs for the rule (process page, section 8). The steward persona (round 4) states the pass, with 1 mark in `projectMarks()` | before the persona change: the mark of the new sentence fails `TestProjectPatchesBuild`. The first real use is the first improve step after the landing |
| C25 | T1 (rider B-158 rule 3) | The report of the steward shows the count of lessons for each status and the oldest `proposed` lesson, from the lesson index | `TestLessonIndexCounts` and `TestLessonIndex` (the `First` column), see C4. The steward persona states that the report quotes them (round 4, 1 mark) | the count of a status that is wrong in the index: `TestLessonIndexCounts` fails. Mutant: drop the `First` column: the golden test fails |
| C26 | T1 (rider B-096) | The status table of section 8 and section 8.3 of the process page say what happens to a trial that no run uses: `adopted` or `retired`, with no status "parked" | docs only. A search: `sh scripts/same-kind.sh '\bpark(?:ed)?\b'` over the tracked files finds the word only in history (ADRs, plans, lessons, the backlog) and in the explanation of the decision (section 8.3 and ADR 0045) | before: the search finds section 8.3 ("gets a proposal to park it") and `docs/40-orchestrator.md:642` ("when a trial is parked or retired"). After round 4: the orchestrator page does not, and section 8.3 only says that there is no such status |
| C27 | T1 (rider B-116) | The retirement step of the steward sets `Home` too: `none`, `merged into <ID>` or the file that replaces the rule. The process page (section 6.2 step 6) and `.agent-team/personas/process-steward.yaml` (step 7) say it | docs for the page. The persona text with a mark in `projectMarks()` | before the persona change: the mark of the new words fails `TestProjectPatchesBuild`. The lesson tests accept any `Home` of a retired lesson, as today |
| C28 | T1 (rider B-117) | Each field of the test struct `lesson` that only `TestParseLessonValues` reads is removed, and each field that the index or a check reads stays. The five fields of the row are `destination`, `runs`, `broken`, `notes` and `hasNotes`. The index reads each of them: the destination in the column Status, `runs`, `broken` and `notes` in their columns, and `hasNotes` for the `Notes` cell of a file with no `notes` part (`-`, not `0`) | `TestLessonIndexFields` in `lessons_test.go`: 5 cases, counted. Each case changes the one field in a fixture lesson and the index text must change (for `hasNotes`: the cell is `-` or `0`). The step a2 of round 2 names, in its report, the `path:line` of the read of each field in the index code (a search for `\.destination` and the others finds writes as well as reads, so the search alone does not decide) | mutant: the index code ignores one field: its case fails. For a field that no case can change, the field is removed and the commit says so. After: `deadcode -test` and the linter pass |
| C29 | T5 | Lead rule 21 and the fragment `.agent-team/fragments/backlog-rows.md` state: items are files with an ID that the lead gives out, a brief carries the line `Closes:` of its own, and a small review finding goes into the batch item of its area | 4 marks in `projectMarks()` (one for each of the three statements, and one for the sentence of the writer of an item change that makes a lesson wait, see E28: it tells the lead, and the lead asks the steward), in the lists of the members that include them | before the prompt change: each of the 4 marks fails `TestProjectPatchesBuild`. Mutant: remove one sentence from `lead-trial.yaml`: its mark fails |
| C30 | T5, T2 | The steward persona states the sort of the new items (kind, priority, target against the design tables), the list for the owner (P0 and P1 items with no schedule, the decision items, the changes that need approval), the record that needs no approval for a `done` lesson that is reopened (`process-steward.yaml:102` names only a retired lesson today), and the `Home` that moves to the target of a merged item (E27) | 4 marks in `projectMarks()` | before the persona change: the 4 marks fail `TestProjectPatchesBuild`. Mutant: remove the sentence of the list: its mark fails |
| C31 | T3 | The old forms of a reference are refused: the words "row that starts" and the word `row` followed by a quoted text, in the project layer, the lesson files and the docs, except in ADRs, plans, research notes, reports and the design page, which quote them | `TestNoRowReferences`, turned on in round 4 with the move (it fails on the table of today): 2 patterns, 5 places (a lesson, a persona, a docs page, an ADR and the design page), its cases, counted in `TestNoRowReferences` | a lesson with the words "the row that starts": must fail. The same words in the design page and in an ADR: must pass. Mutant: drop the exemption of the design page (the design page fails: it quotes the form at lines 22, 234, 244 and 337 of `0ce57291`); mutant: skip the lesson folder (the control lesson passes) |
| C32 | T5 | The steward may write the new paths: the item files, `lessons/done/`, `lessons/retired/`, and `feedback/lessons-index.md` | 4 more cases in `allowed` of `TestDenyRules` (`internal/resolve/denyrules_test.go`, near line 389) | a deny rule that names one of the 4 paths (added in a scratch copy of the persona, one rule for each run): the case of that path fails. Four runs, four failures |
| C33 | T9 | Members read the column `Waits on` of the lesson index before they write a note: `.agent-team/fragments/process-notes.md` says so | 1 mark in `projectMarks()` | before the fragment change: the mark fails `TestProjectPatchesBuild`. Mutant: remove the sentence: the test fails |
| C34 | T9 | A live lesson (a status that `lessons/` holds) whose `Home` names an item with the status `merged` is refused, and the message names the item that it merged into (OQ-25, lead ruling of fix round 4). A `retired` or `done` lesson keeps its `Home` as history | `TestLessonHomeMergedItem` (reads the lessons and the items): 4 cases, counted: a `trial` lesson that names a merged item fails and names its target; a `planned` lesson the same; a `retired` lesson that names a merged item passes; a live lesson that names a live item passes | a live lesson that names `B-002`, which is `merged into B-001`: must fail with `B-001` in the message. Mutant: skip the check; mutant: name the merged item and not its target; mutant: include the `retired` folder |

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
- R-3. Ruling: IDs are `B-<number>`, and the one pattern in design section 3.1
  decides the form. It has no cap, so a number above 999 is valid, and a number
  has one name. The index sorts by the number. — A cap would make a check fail at
  the 1000th item, with no gain, and a second form of one number would make
  `sort -n -u` drop an ID. — Cost if wrong: a one-line pattern. Tried on: the
  pattern with `B-000`, `B-001`, `B-009`,
  `B-010`, `B-099`, `B-100`, `B-999`, `B-1000`, `B-0007`, `B-0101`, `B-01`, `B-12`
  and `B-10000` with `grep -qE` printed valid for `B-001`, `B-009`, `B-010`,
  `B-099`, `B-100`, `B-999`, `B-1000` and `B-10000`, and refused for the others
  (scratch run, fix round 2).
- R-4. Ruling: the lead gives out each new ID after this task lands, also for the
  items of the steward, which asks the lead for them (lead ruling on R1-15). The
  lead takes the next number above the highest in `origin/main` and on each local
  `task/*` branch (the command in design section 4). — A branch that is local is
  visible at once, because worktrees share the branch refs, and one giver of
  numbers cannot clash with itself. A clash that a mistake makes shows as a
  duplicate at the rebase, and the second branch renumbers. For the move of round
  4 only, the IDs come from the order of the sort (`B-001` to `B-195`), and the
  script gives the next free numbers to the 5 items of the two splits, in this
  order, and then to each row that another branch adds in the old format before
  the move, from `B-201`; the lead approves those numbers by approving the move.
  The split of `B-055` is by step, as the sort table says (parts 2 and 5 are one
  step): `B-055` keeps its number for part 1 (target `S2a1`), and 4 new items
  take the other steps: `B-196` for parts 2 and 5 (`S2b`), `B-197` for part 3
  (`S2a2`), `B-198` for part 4 (`S2c2`) and `B-199` for part 6 (`S2d`). Part 2 of
  `B-175` is `B-200` (target `shellwarden`). Each of the 5 split items has the
  kind, priority and status of its parent (OQ-23). — Cost if wrong: one
  renumbering and its references. Tried on: the pipe `grep -oE 'B-[0-9]+' | sort
  -t- -k2 -n -u | tail -1` printed `B-1000` for the input `B-007`, `B-012`,
  `B-1000`, `B-999`, `B-1000` (scratch run, round 1), and the reviewer's probe of
  `0ce57291` ran the whole command in a scratch repository with items on a task
  branch (the output is in the review, finding R1-6).
- R-5. Ruling: an item has the folders `done/` for `done` and `closed/` for
  `merged` and `obsolete`. — The owner asked for "done and closed items in
  folders of their own" (T3), and the two groups differ in how a reader treats
  them: work that landed, and work that will not be done. — Cost if wrong: one
  more `git mv` for each file and one constant.
- R-6. Ruling: an item file holds no link except one that starts with `https://`,
  and a reference to a lesson, an item or a file is an ID or a path in a code
  span. A lesson file may hold a relative link, and the link must resolve (C8). —
  A relative link breaks when the file moves to another folder, and an item moves
  at least once. For lessons, 29 files have relative links today, and C8 makes
  the move of each fix its links, so the lesson files keep their links and gain
  one `../`. — Cost if wrong: a broken link in a retired record that a test sees,
  or 29 files that lose their links.
- R-7. Ruling: the lesson index is `.agent-team/feedback/lessons-index.md`, and not
  in the lesson folder. — The folder holds only lesson files. Making it a file in
  `feedback/` leaves the folder rule simple. — Cost if wrong: one `git mv`.
- R-8. Ruling: `40-backlog.md` keeps its path and the heading `## Open items`. —
  `sh scripts/same-kind.sh '40-backlog\.md'` prints 116 hits outside the page, in
  63 files (42 in 39 lesson files, 25 in plans, 11 in ADRs and 38 in other files),
  and 5 hits name the anchor `#open-items` (ADR 0035). — Cost if wrong: an edit of
  116 places.
- R-9. Ruling: the batch item for small findings has `Kind` `bug` and `Priority`
  `P3`, one for each area (a package or a topic, as the groups of the steward in
  its report), with the `Target` of the area. — The brief of the steward gives 13
  such groups, and a target is too wide for one batch. Each new small
  finding renews the clock of its item. — Cost if wrong: a relabel of the batch
  items. This replaces the ruling of round 1 (one for each target).
- R-11. Ruling: the marker of GV-12 is a field `Recurring` with the values `yes`
  and `no` in each item, and a GitHub label `recurring` when `yes`. — A field is
  checked like the others and maps one to one (T7). A target or a priority would
  mix two things. — Cost if wrong: one field less, and a value of `Target`
  (`claude-update`) that names the same two items.
- R-12. Ruling: the targets are the list of the process steward, with its
  meanings, with no merge. — The lead checked the list against all 195 rows. I
  found no two values that one rule could merge: each one is a task, a step or a
  kind of place that an item waits for. `S2a2` and `S2d` have no item yet, and
  the split of `B-055` gives them one (`B-197` and `B-199`, R-4). After the split
  no item has the target `S2`, which stays in the list. — Cost if wrong: one constant, one table
  row and the items that use it.
- R-13. Ruling: the lesson index shows the destination in the Status column, the
  `First` date in a column of its own, and the column `Waits on`. — Rule 3 of
  B-158 asks for the oldest `proposed` lesson, B-117 asks that no field of the
  test struct is read only by one test, and the lesson index is the one page that
  tells a member which lessons the counting rule covers (R1-19). The index reads
  the five fields. — Cost if wrong: one column.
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
| E8 | An ID above 999, and an ID with a leading zero beyond three digits | `B-1000` is valid. `B-0101`, `B-0007` and `B-000` are refused. The one pattern is in design section 3.1 | C9, C11 |
| E9 | A committed index that differs from the files | `make test` fails and names `make index` | C4, C11 |
| E10 | A row in the old format added on another branch during this task (N5) | Section 6 | C20 |
| E11 | The order of the entries, no time stamp, LF line ends, a clean `make mdlint` | Design section 6. The text of an index depends on the files only | C4, C11, C22, C23 |
| E12 | A link to a lesson file path, when the file moves to a subfolder | Section 6: the links become IDs before the move, and the links inside a moved lesson file get one more `../` in the move commit | C8 |
| E13 | An item in `done/` with `Closed: none`, or a live item with a `Closed` reason | Refused | C9 |
| E14 | A section with only `none` or `tbd`, an empty `Done when` | Refused | C9 |
| E15 | A byte order mark, a CRLF line end, no line end at the end | Refused | C9, C11 |
| E16 | Two branches add an item with one ID, or both change the index | The duplicate shows at the rebase, and the second branch renumbers. An index conflict is solved by `make index` | C13 |
| E17 | A reopened item or lesson | `git mv` back, with the status changed in the same commit. Checked by C1 and C9 (the folder follows the status) | C1, C9 |
| E18 | An ID in a place that the dangling check does not read (an ADR, a plan, a research note, the design page) | Not checked: they are dated records, or examples. A docs page, `feedback/handoff.md`, `CLAUDE.md` and `.claude/` are read. Named in "What the checks do not find" | C13 |
| E19 | A P3 item with `Recurring` `yes` (`B-004`, `B-044`) or with the target `shellwarden` (`B-088`) | The expiry skips it, and the steward never lists it. The value is checked like the others | C9, C16 |
| E20 | A `Recurring` item that the owner closes | A decision closes it (`obsolete` or `done`), with a `Closed` reason. Nothing else does | C9 |
| E21 | A `done` lesson that a prompt names, and then breaks | It goes back to `adopted` or `backported` (the status in `Decided`), with `streak 0` and its `Home`, so the prompt stays valid | C3, C5 |
| E22 | A lesson that waits on a code fix and has `streak 1`, or the status `done` | Refused: the path and the item ID that it waits on | C14 |
| E23 | An item that a branch adds directly in `done/` or `closed/` (as the move does for `B-114`, `B-168`, `B-169` and the 7 merged items) | It is a close: the `Closes:` line names it | C15 |
| E24 | An item that moves out of `done/` or `closed/` (a reopen) | It is not a close: `Closes:` does not name it | C15 |
| E25 | `Closes: B-005` written inside the value of `CONSTRAINTS` | Not read: only a line of its own counts, so the check fails with "no `Closes:` line" | C15 |
| E26 | A link `](B-014.md)`, `](plans/x.md)` or `](#anchor)` in an item file | Refused: each `](` that is not followed by `https://` | C9 |
| E27 | The item that a lesson names merges into another item (the steward writes this in its second commit) | The steward moves the `Home` of each lesson that names it to the item that it merged into, in the commit of the merge. The lesson keeps its status and still waits when the new item is live. A `planned` lesson does not get a new status from a merge. The writer is the steward (light check item 2 asks that each change of a `Home` is a record or matches an approved item, and the merge is approved). A test finds a `Home` that the steward forgot to move (OQ-25) | C34 (a live lesson that names a merged item fails and names the target), C14 case 1 (the same lesson with the new `Home` and `streak 1` fails) |
| E28 | A reopen of an item, or a new kind `safety`, `bug` or `tooling`, or a new target `shellwarden`, makes a lesson wait while it has a `streak` part or the status `done` | The test refuses it and names the lesson and the item. The writer of the change tells the lead in its output file, and the lead asks the steward to drop the `streak` part in the same branch (a `done` lesson is reopened). Until then the branch fails `make test` | C14 cases 7 to 10 (a `done` lesson that is reopened has no `streak` part, R3-1), C29 (the sentence of the fragment) |
| E29 | A `done` lesson whose `Decided` line does not say `done, was adopted` or `done, was backported` | Refused: the steward could not apply the reopen rule | C5 |
| E30 | The item that a lesson waits on closes as `obsolete` | The lesson no longer waits (the item is not live). The steward lists it in the batch with the proposal `retire`, or a new item for the fix. The owner decides. No test reads it | OQ-24 |

## 6. The move, the links and the rows added on other branches

**Links by ID (A5).** Round 4 changes the references in this order, so that each
commit passes `make test`:

1. The links to a lesson file path become the ID in a code span. The search is
   `git grep -lE 'feedback/lessons/[A-Za-z0-9-]+\.md'`, which gives 56 hits in 4
   files at `0ce57291` (`40-backlog.md`, the plan `2026-12-19-tdd-skill-plan.md`,
   and two tests). The two tests hold fixture strings, not links, and stay. The
   links of `40-backlog.md` go with the table. The plan is a dated record: its
   links become IDs, with a note. The 39 lesson files that link `40-backlog.md`
   keep a relative link to that page, which stays, and get one more `../` when
   they move.
2. The words "the row that starts ..." become the ID. The sort table gives the
   new ID of each row, found by the start of its text. A script in the scratchpad
   (not committed) reads the sort table and replaces each reference. `sh
   scripts/same-kind.sh 'row\s+that\s+starts'` gives 46 hits in 40 files at
   `0ce57291` (`git grep -c 'row that starts'` gives 44 lines, because a phrase
   that wraps over two lines is not one hit). The other forms are `backlog row "<text>"` and
   `the row "<text>"`: the search `sh scripts/same-kind.sh
   'backlog\s+row\s+[“"]'` finds them. The lessons are changed by the steward,
   because only the steward changes a lesson file that exists. The other files
   are changed by the developer.
3. The item files are written by a script from the sort table. The script
   converts each other link of a row that is not a link to a lesson file, with
   this rule: a link to a file becomes the path from the root of the repository
   in a code span, and the text of the link stays as words before it, so
   `[section 11](../20-config-generator.md#11-performance)` becomes
   "section 11 (`docs/20-config-generator.md#11-performance`)"; a link to a
   lesson file becomes the ID in a code span (item 1); a link with `https://`
   stays. The script resolves each path from `docs/80-development/`, where the
   table is. The counts at `0ce57291` are: 208 links with `](../`, `](plans/` or a
   file of the folder in the 195 rows, in 103 rows, and 155 of them are not
   links to a lesson file (the commands are in the report of fix round 2). After
   the move, the search for `](` that is not followed by `https://` in
   `docs/80-development/backlog/` finds 0 hits, which is the check of C9 on
   disk. The two counts are the control: a row that keeps its link makes the
   count 1.
4. The steward moves the lesson files with `git mv` and changes their `Home`
   lines. The developer's script has already fixed the links of the 29 lesson
   files that have relative links, in the same commit as each move (lead ruling
   on OQ-11: the developer writes the script, and the steward runs the move and
   reviews the diff). The steward also changes the `Home` of `I-15` and `I-94`
   to name `B-097`, the item of their guard fix (lead ruling on R1-3), so that
   the lesson test of C14 reads them as waiting lessons.
5. A test, `TestNoRowReferences` (C31), refuses the old forms in the lessons, the
   project layer and the docs, except in ADRs, plans, research notes, reports and
   the design page. It is turned on in this round, with the move, because it
   fails on the table of today.

**A row added in the old format on another branch (A5, E10).** Until this task
lands, new rows go in `40-backlog.md` (N5). The task branch rebases on
`origin/main` before the owner gives the go:

1. After the sort is approved, the lead tells each other branch that adds rows to
   put them in the old table and to name their text in the report.
2. At each rebase of this task, the developer lists the rows that `origin/main`
   added since the base tip: `git diff <base>..origin/main --
   docs/80-development/40-backlog.md`. For each, the lead gives a kind, a
   priority and a target (the lead wrote the row), and the developer's script
   writes its item with the next free number after the 5 split items, from
   `B-201` (R-4). The lead approves these numbers by approving the move.
3. The table is gone after the move. A branch that still adds a row in the old
   form meets a conflict at its own rebase, because the page is now generated.
   It writes an item file instead, and runs `make index`. C11 fails for the page
   if the branch edits the table by hand.
4. After the landing, the lead reads the table of each open branch. The
   branches that were open at the landing are listed in `log.md`.

**The count (T8, C20).** The old table has 195 rows at `0ce57291`: `git show
0ce57291:docs/80-development/40-backlog.md | grep -c '^| '` prints 196, which is
the 195 rows and the header line (the delimiter line starts with `|-`, so it is
not counted). The sort table of the steward has one line for each row, `B-001` to
`B-195`, in page order. The files after the move are the 195 rows plus the 5
items that the two splits add (R-4), so 200, in three folders: 190 live, 3 in
`done/` and 7 in `closed/`. The fix round for the review of the whole branch closed the four
riders, so the folders then hold 186 live, 7 in `done/` and 7 in `closed/`. The 7 merged rows and the `B-114` close are not
deleted, they move to `closed/` and `done/`. The rows `B-168` and `B-169` (T10,
T11) stay in the table until the move, and close as `done` there, at the landing
(lead ruling 3 of the sort brief), not in round 3.

The commands, with the counts that they print at `0ce57291` (before the move) and
the count that each prints after it. The numbers of the table are for `B-001` to
`B-200` (the move); the later items `B-201` to `B-209` and the close of the four
riders change them. `R` is `report-process-steward.md` of the
task folder:

| Count | Command | Before the move | After the move |
|---|---|---|---|
| Rows of the old table | `git show 0ce57291:docs/80-development/40-backlog.md \| grep -c '^\| '` | 196 (195 and the header) | the table is a generated index |
| Lines of the sort table | `grep -c '^\| B-[0-9][0-9][0-9] \|' R` | 195 | 195 |
| By priority | `grep '^\| B-[0-9][0-9][0-9] \|' R \| awk -F'\|' '{gsub(/ /,"",$5); print $5}' \| sort \| uniq -c` | P1 13, P2 51, P3 131 | P1 13, P2 55, P3 132 (`git grep -h -e '^- Priority: P.$' -- docs/80-development/backlog \| sort \| uniq -c`) |
| Item files | `git ls-files -- docs/80-development/backlog \| grep -cE '/B-[0-9]+\.md$'` | 0 | 200 |
| In `done/` and `closed/` | the same, with `backlog/done/` and `backlog/closed/` in the pattern | 0 and 0 | 3 and 7 |
| Live files | the first count minus the last two | none | 190 |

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

**The landing check of this task (R2-5, lead ruling).** The `task-brief.md` of
this task was written once, before the script existed, and has no `Closes:` line,
and the script exits 1 for a file with no such line. So the lead writes the line
in the round brief of round 4, the move, and the landing check runs `sh
scripts/check-closes.sh origin/main '<task folder>/<brief of round 4>'` at the root
of the worktree. The line is `Closes: B-114, B-168, B-169, B-057, B-103, B-106,
B-121, B-133, B-139, B-172`: the done items (E23: `B-114`, `B-168`, `B-169`) and
the 7 merged items. The script finds the same 10 files that the branch adds in
`done/` and `closed/` (C15), and exits 0. The riders `B-096`, `B-116`, `B-117` and
`B-158` closed in the fix round for the review of the whole branch, so the line
that the landing check reads is the one of that round brief, with 14 IDs. A later task, and a step of the steward,
use the line in their own brief, as the process page says.

**Round 2 in order.** Each step writes the failing test first and quotes its run.

- a1. The lesson tests (C1, C2, C3, C5, C7, C8): `readLessons` reads three
  folders. The on-disk test `TestLessonFiles` passes at once, because the folders
  `done/` and `retired/` do not exist yet.
- a2. The lesson index and `make index` (C4, C22), with the counts and the
  `First` column (C25, the test part), and the clean-up of the test struct
  `lesson` (C28, rider B-117): the index reads the five fields of C28, and the step
  proves it with the 5 cases of `TestLessonIndexFields` and removes each field
  that no case needs. The first golden file is written for the live folder only,
  without the column `Waits on`, which needs the item parser (a4).
- a3. The item parser, the values, the design test and the mapping test (C9, C10,
  C17), with the ID and link cases of C9. The tests run on fixtures. No item file
  is in the repository yet, so the on-disk tests wait for round 4.
- a4. The backlog index and the dangling-ID and duplicate checks (C11, C12, C13),
  on fixtures, with `TestBacklogFiles` and `TestBacklogRefs` turned on in round
  4. Also the waiting-lesson check and the column `Waits on` of the lesson index
  (C14), which read the lessons and the items together.
- a5. `scripts/check-closes.sh` and its test with the 21 cases of C15 (the 9 of the first design, and a word that is no ID, `none` next to an ID, an ID with a letter, an ID with a leading zero, a `*`, a line that ends with a carriage return, an item that was done before the branch, a run from a subfolder (2 cases) and a `Closes:` line with no word (2 cases)).
- a6. The docs of the code: the commands table of `CLAUDE.md` (the target `make
  index`), the checks list of the static analysis design, `statusExempt` of
  `internal/tools/docs_test.go` (a test first: the pages of
  `docs/80-development/backlog/` need no status line), and in
  `.claude/rules/docs.md` the two places that the exemption makes stale: the list
  of pages that have no status line (line 29) and the rule that slice names stay
  in the status line (lines 49 to 52), which name the backlog folder as well as
  `40-backlog.md`. The rule that new work goes in the backlog folder (lines 21 to
  25) waits for round 4, so that the rule and the table change in one commit.

**Round 4 prompts.** These change a prompt, so each needs its mark in
`projectMarks()` and a restart of the team after the landing. The marks are 15:
C16 (3), C24 (1), C25 (1), C27 (1), C29 (4), C30 (4) and C33 (1). A mark that a fragment
gives to several members counts once for each member, so `TestProjectPatchesBuild`
counts the marks that it compares, in its own count. Lead rule 21 and
the fragment `backlog-rows.md` name the item files, the IDs that the lead gives
out, the `Closes:` line and the batch items (C29). The steward persona names the
folders, `make index`, the sort, the owner list, the expiry, the triage and the
counts, and the `Home` of a retirement (C16, C24, C25, C27, C30). The fragment
`process-notes.md` tells members to read the column `Waits on` of the lesson index
(C33). The lead writes in `log.md` that the team must restart. The same round
adds the 4 cases of C32 to `TestDenyRules`, turns on `TestNoRowReferences` (C31)
and sets the `Home` of `I-15` and `I-94` (section 6, step 4).

**Round 4: the orchestrator design** (lead ruling on OQ-10). The IDs `B-<number>`
of this task are the stable backlog IDs that S2d promises, so round 4 changes
these four places of `docs/40-orchestrator.md` (the line numbers are those at
`0ce57291`, and round 4 finds each by its text):

| Line | Text now | Change |
|---|---|---|
| 535 | "a backlog row with a stable ID" (section on the queue items) | the item is a backlog item with its ID `B-<number>` |
| 672 | "stable backlog IDs (`I-71`) ship before that first hand-off" | the IDs exist (`B-<number>`, the governance task); the sentence says so, and `I-71` is no longer the name of the step |
| 944 | "IDs for the backlog rows (`I-71`), before the first hand-off of the orchestrator" (section 7.8, S2d) | removed from the "Adds" of S2d, with the sentence in section 7.8 that the IDs exist |
| 1368 | "the stable backlog IDs ship in S2d" (the row M-4 of the review table) | "the stable backlog IDs `B-<number>` shipped in the governance task" |

Round 4 also puts the text of the row `B-195` (owner decision S2a1-W of
2026-12-21) into section 7.2 of the same page, because the owner said that it goes
there with the next docs task that changes the page. The text, from the row at
`0ce57291`, is four parts that `start` must do, after what failed at the restart of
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

The searches ran in the worktree at `0ce57291` (the brief gives the search of the
lead at `0ce57291`).

| Dependent | Why | Plan item |
|---|---|---|
| `docs/80-development/50-process-feedback.md` | sections 6.2, 6.3, 6.4, 8, 8.1 to 8.3, 9 and 10 | round 1 (done). Line 544 ("the row that starts "Write two scripts ...") waits for round 4 |
| `docs/80-development/60-backlog-and-indexes.md` | new page | round 1 |
| `docs/80-development/README.md` | links the new page and the plan | round 1 |
| ADRs 0031, 0042, `docs/90-decisions/README.md` | amended | round 1 |
| `internal/resolve/lessons_test.go`, `lessonrefs_test.go` | read one folder | a1 |
| `internal/resolve/backlog_test.go`, `backlogitem_test.go`, `backlogdesign_test.go`, `backlogindex_test.go`, `backlogrefs_test.go`, `lessonwaits_test.go`, `idfolders_test.go` (new) | the item parser and its cases, the design test, the backlog index, the dangling IDs, the waiting lessons and the folder reader that lessons and items share | a3, a4 |
| `internal/tools/docs_test.go` (`statusExempt`), `docsstatus_test.go` (new) | an item page has no status line | a6 |
| `internal/tools/scripts_closes_test.go` (new) | `check-closes.sh` | a5 |
| `Makefile`, `CLAUDE.md` (commands), `docs/80-development/10-static-analysis.md` | `make index`, the checks | a2, a6 |
| `.claude/rules/docs.md` lines 21 to 25 | "add a row there" (the rule for new work) | round 4 |
| `.claude/rules/docs.md` lines 29 to 30 and 49 to 52 | the pages with no status line, and "Slice names and progress appear only in the status line ... This rule does not apply to the roadmap, the backlog (`docs/80-development/40-backlog.md`) ...". Each item file is a page in `docs/80-development/backlog/` with a target such as `S2a1`, so the rule would be false for them. The lesson index is not under `docs/`, and the docs rules do not cover it (OQ-21) | a6, with `statusExempt` |
| `internal/resolve/denyrules_test.go` lines 389 to 392 | the paths that the steward must write name `lessons/I-1.md` and `40-backlog.md` only. The new paths (`docs/80-development/backlog/B-001.md`, `lessons/done/`, `lessons/retired/`, `feedback/lessons-index.md`) are not cases | round 4 (C32) |
| `.agent-team/feedback/lessons/I-15.md`, `I-94.md` | their `Home` names no item, so the counting rule does not reach them. Round 4 adds `B-097` to each `Home` (the steward is the one writer of an existing lesson file) | round 4 (C14, section 6 step 4) |
| `.claude/` and `internal/` | `git grep -n '40-backlog\|feedback/lessons' -- .claude internal` at `0ce57291` prints 7 hits: `.claude/rules/docs.md:22` and `:51`, `denyrules_test.go:390` and `:391`, `lessonrefs_test.go:103`, `lessons_test.go:26`, `projectlayer_test.go:188`. Each is in this table | the rows above |
| `.agent-team/personas/lead-trial.yaml` (rules 21 and 24) | the one writer of rows; the improve step | round 4 |
| `.agent-team/fragments/backlog-rows.md` | the rule of the rows | round 4 |
| `.agent-team/personas/process-steward.yaml` | the paths, `make index`, the sort and the expiry. Line 102 lets the steward change a `Status` or `Home` with no approval "for a retired lesson whose mistake comes back", and not for a reopened `done` lesson (C30). Lines 83, 91, 117 say "backlog row" and "add a row to `docs/80-development/40-backlog.md`" | round 4 |
| `.agent-team/personas/lead-trial.yaml` lines 22, 55, 133, 150, 169, 170 | the word "backlog row" in rules other than 21 and 24 (the review, the light check). A row means an item (design section 4), and the old-form test refuses only the two forms of C31, so these stay | none. `git grep -n 'backlog row\|40-backlog' -- .agent-team/personas .agent-team/fragments` prints 13 hits in 3 files at `0ce57291` |
| `internal/resolve/projectlayer_test.go` (`projectMarks()`, the steward text at line 188) | marks for the changed prompts | rounds 3 and 4 |
| `internal/resolve/projectlayer_test.go` lines 89 to 91 | `TestTrialRulesNameCoreSections` pins the words "The steward adds a backlog row" in step 4 of section 8.2, which lead rule 21 cites. A first draft of round 1 changed the word and `make test` failed on it (`projectlayer_test.go:114`), so step 4 keeps "backlog row, an item" until round 4 changes the pinned phrase, the page and rule 21 in one commit | round 4 |
| `.agent-team/fragments/process-notes.md`, `.agent-team/feedback/handoff.md` | name the folder `feedback/lessons` and "backlog rows". The fragment also gets the sentence about the column `Waits on` (C33) | round 4 (a search finds each) |
| `.markdownlint-cli2.yaml` (line 24) | `.agent-team/feedback/lessons/**` already covers the subfolders. The lesson index is not under it and is linted | none, a test of C23 |
| `docs/20-config-generator.md`, `30-team-workflow.md`, `35-member-messages.md`, `40-orchestrator.md` | 19 hits of `40-backlog.md` in these four pages stay valid. The words "backlog row ..." stay as history | round 4, only the forms "row that starts" and `backlog row "<text>"` |
| `docs/40-orchestrator.md` lines 535, 672, 944, 1368 (checked at `0ce57291`: each line has the text in section 7) | they promise "stable backlog IDs (`I-71`)" in S2d | round 4 (OQ-10) |
| `docs/40-orchestrator.md` section 7.2 | the text of `B-195` (S2a1-W) goes there | round 4 |
| `docs/40-orchestrator.md` line 642 | "when a trial is parked or retired" | round 4 (C26) |
| `docs/40-orchestrator.md` line 999 and lines 1090 to 1096 | line 999 says that the target of the rows of S2g "stays "S2 follow-up" and "Team workflow follow-up"", two values of the old table that are in none of the 28 targets. Lines 1090 to 1096 are a map of old rows with these values, a record of the decision of 2026-12-15 | round 4: line 999 says that the guard rows have the target `shellwarden`; the map stays as a record (a search `sh scripts/same-kind.sh 'Team\s+workflow\s+follow-up'` finds 6 hits in the page at `0ce57291`, 1 of them at line 999) |
| `internal/claude/guard.py` layout tests (lines 585, 625 and 1289 at `0ce57291`) | the subfolders task changes them (GV-8) | not this task; the move of `probes-<member>/` is the row `B-142` |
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
| OQ-2 | Which lessons N4 covers | GV-11: each lesson whose `Home` names an open item of kind `safety`, `bug` or `tooling`, whatever its status. `I-15` and `I-94` stay covered while their guard fix is open in `shellwarden`. Lead ruling: "open item" is a live item (status `open`, `blocked`, `decision` or `planned`); round 4 sets the `Home` of the two lessons to name `B-097`. OQ-17 asks how the two parts fit | process page, section 8, "A lesson that waits on a code fix"; C14 |
| OQ-3 | A `merged into <ID>` to a retired lesson | Lead ruling: valid | design page, section 7 (Merges), E7 |
| OQ-4 | "All decision items" | Lead ruling: the items whose status or kind is `decision` | process page, section 6.4 |
| OQ-5 | The values of T3 | Lead ruling: the 28 targets of the steward, with the eight kinds of GV-9. The meanings of `P0` to `P3` are in the design, with GV-5, GV-6 and GV-7. R-12 gives my reason for no merge of targets | design page, section 3.3 |
| OQ-6 | The fields `Seen` and `Closed` | Lead ruling: they stay | design page, section 3.2 |
| OQ-7 | The sort items and the limits of the batch | Lead ruling: they do not count | process page, section 8.3 |
| OQ-8 | A small review nit | Lead ruling: my reading stands (a P2 finding, a few lines in one file, no decision of the owner) | process page, section 6.4 |
| OQ-9 | The guard rows of section 8 | Lead ruling: the 19 rows of the "Map of section 8" of the steward (`B-097`, `B-176` to `B-194` without `B-178`) and `B-088`, `B-098` and `B-173`, all `shellwarden` and not closed. Part 2 of `B-175` splits off with the target `shellwarden` | C21 |
| OQ-10 | The promise of stable IDs in S2d | Lead ruling: the IDs `B-<number>` are those IDs. Round 4 changes the four places and adds the S2a1-W text to section 7.2 | section 7 of this plan ("Round 4: the orchestrator design") |
| OQ-11 | Who fixes the links of a moved lesson file | Lead ruling: the developer writes the script, the steward runs the move and reviews the diff | section 6, item 4 |
| OQ-12 | GV-12, rider B-158 rule 1: what is a "triage pass over the `proposed` lessons"? | Lead ruling of 2026-12-21: the reading of the design stands. One line for each `proposed` lesson that is not in a theme of the batch: ID, `First`, `notes`, the step of its expiry, and `wait`, `merge into <ID>` or `retire`. A merge and a retirement go to the batch | process page, section 8, "Triage and counts"; C24 |
| OQ-13 | GV-12, rider B-096: what does "park" set? | GV-13 (owner, 2026-12-21): "Propose adopted or retired". There is no status "parked"; the owner chooses in the batch | process page, section 8.3; C26 |
| OQ-14 | `B-097` is a `decision` item in the sort table, and the ruling of OQ-9 says that each guard item is `open` | Lead ruling of 2026-12-21: `B-097` is `open`, with the kind `decision` and the target `shellwarden`, and the owner list keeps it by its kind. Changed on 2026-12-21 by the ruling on OQ-36 (GV-4 says "not closed"): `B-097` keeps the status `decision` of the sort table, and `B-187` and `B-189` keep `blocked` | C21 |
| OQ-15 | T5: do the 13 groups of small items of the steward become batch items at the move? | Lead ruling of 2026-12-21: only new findings go into batch items, and the rows keep their own items (the owner approved only the 7 merges). The 13 groups are the first areas | section 6, "The first areas of batch items" |
| OQ-16 | GV-12, rider B-117 asks to remove five test fields that the lesson index reads | Lead ruling of 2026-12-21: the reading of C28 stands (remove each field that only `TestParseLessonValues` reads after the index exists, and keep each that the index or a check reads) | C28 |
| OQ-18 | The backport step 4 of the process page named the target `team-workflow`, which is in no list (R1-1). No value of the 28 means "a backport task", and the review (R2-3) found that `improve` names a step that does not do a backport | Lead ruling on R2-3: a backport item keeps `improve`, and the meaning of `improve` widens to "the next improve step does the item, or places it in a task" | design section 3.3 (the table of targets), process page section 8.2 step 4 |
| OQ-23 | The split of `B-055` (R2-2): 5 items by step, `B-055` keeps part 1, `B-062` and `B-122` stay whole | Lead ruling of fix round 4: the reading of the plan stands (R-4, C20) | R-4, C20 |
| OQ-24 | The item of a waiting lesson closes as `obsolete` (E30) | Lead ruling of fix round 4: the reading of the plan stands: the lesson stops waiting, and the steward proposes `retire` or a new item | process page section 8, E30 |
| OQ-25 | The `Home` of a live lesson that names a `merged` item (E27, R2-6). No rule found a `Home` that the steward forgot to move | Lead ruling of fix round 4: a test refuses a live lesson whose `Home` names a merged item, and the message names the item that it merged into | C34 |

### 9.2 Open

Each question is for the lead and the owner. The design uses the reading in the
third column until it is answered. The report of the fix round repeats this list.

| ID | Question | Reading in the design | Cost if it changes |
|---|---|---|---|
| OQ-17 | GV-11 gives two parts: a lesson waits on a live item of kind `safety`, `bug` or `tooling`, and `I-15` and `I-94` stay covered while their guard fix is open in `shellwarden`. Their item `B-097` has the kind `decision`, so the first part does not reach them (R1-3) | The rule has a second condition: a live item with the target `shellwarden`. This covers `B-097`, and the 22 guard items, with no list of lesson IDs in a test | a list of two lesson IDs in the code and in the page, or the kind of `B-097` set to `safety` |
| OQ-19 | A reopened `done` lesson goes back to the status that it had (R1-2). The file has no field for that status | The steward writes it in the `Decided` line when it sets `done` (`done, was adopted`) and reads it from there at the reopen. A test refuses a `done` lesson whose `Decided` line names neither form (R2-4, E29, C5) | a field in the `Status` line, which the format has not today |
| OQ-20 | The dangling-ID check reads a docs page for the IDs `B-<number>` and `L-<yyyymmdd>-<hex>` only (R1-5), because `I-12` in `docs/40-orchestrator.md` is a finding ID. So a dead `I-<number>` in a docs page is not found | As written in design section 4 | a skip list of finding IDs, so that the check reads `I-<number>` too |
| OQ-21 | `.claude/rules/docs.md` covers pages under `docs/`. The lesson index is in `.agent-team/feedback/`, and the review (R1-14) asks that the exemption names it too | The rule names the backlog folder only, because it has no say over a file outside `docs/` | one more name in two places of the rules file |
| OQ-22 | The round brief of an improve step, or its first brief when the step has no decision round (R2-5), carries the line `Closes:` after its last field, `LIMITS` (R1-4). The template of a change brief does not name this line | `agent-team task check` reports no problem for such a line after `LIMITS` (probe of fix round 2, in the report). The line is the one place for the closes of a step | a field `CLOSES` in the template of the brief, which the review's probe showed that `task check` refuses today |

## 10. Needed backlog items (reported, not written)

The lead is the one writer of rows. Round 1 proposes none that the plan does not
already carry. The report of round 1 lists the follow-ups that the design leaves.
