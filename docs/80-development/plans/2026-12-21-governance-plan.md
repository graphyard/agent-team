# Plan: governance of lessons and backlog

Date: 2026-12-21. Branch: `task/2026-12-21-governance`. Round 1 of the task is
this plan, the design text and
[ADR 0045](../../90-decisions/0045-governance-of-lessons-and-backlog.md). It
writes no code. A reviewer checks the design before the code round. The later
rounds are in section 7.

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
| R34-SG | `internal/claude/guard.py` is frozen | no change to the guard in any round |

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
| C4 | T1 | The lesson index is generated and compared | `TestLessonIndex` (golden), `TestLessonIndexOrder` (scrambled input: `I-10` before `I-9` in the input, `L-` IDs by date, then hex, and the status order of the live table) | change one `Tally` and do not run `make index`: the test must fail and name `make index`. Mutant: sort by text |
| C5 | T2 | The status `done` is valid only in `done/`, the `streak` part is valid only for `adopted`, `backported` and `done`, and `streak` is at most `helped` | `TestParseLessonValues` and the folder cases | `streak 2` on a `trial` lesson: refused. `streak 5` with `helped 3`: refused |
| C6 | T2 | The rule of `done`, the reopen rule and the counted run for `adopted` and `backported` are in the process page | docs only | the reviewer finds a rule that the process page leaves out |
| C7 | T1 | A `merged into <ID>` names a lesson, not itself, with no cycle | `TestMergedInto` | a name with no file, the lesson itself, and A to B to A |
| C8 | T1 | The relative links of a lesson file resolve, so a move that does not change the depth of the links fails | `TestLessonLinksResolve` | move a file to `retired/` and keep `](../../../docs/...)`: must fail |
| C9 | T3 | The item file has its name, ID, 7 fields in order, 3 sections and a `Done when` list. Each value is in its list | `TestReadBacklog`: one case for each refusal of the table in design section 7 (each edge case of section 5) and one valid case, counted | a field missing, a field repeated, `Priority: P9`, `Kind: Bug`, `Seen: 2026-13-40`, `Closed: none` in `done/`. Mutant: skip the value list |
| C10 | T3 | The values of the design tables are the constants of the code, and no more | `TestBacklogDesignValues`: reads the tables of the design page | add `Target: x` to the constants only: must fail. Remove a row from the page: must fail |
| C11 | T3 | The backlog index is generated and compared, with the order of the design | `TestBacklogIndex` (golden), `TestBacklogIndexOrder` (`B-1000` after `B-999`, an empty priority prints `None.`, a `\|` in a title) | an item changed and no `make index`: must fail and name it |
| C12 | T4 | `make check` refuses an unknown value, a duplicate ID and a dangling ID | the tests C9 and C13 run in `make test`, which `make check` runs | on the worktree: set `Priority: P9` in an item, copy an item to a second name with the same ID, name `B-999` in an item. Each: `make test` fails with its reason, and `make check` stops at it. Undo each |
| C13 | T4 | A dangling ID and a duplicate ID are found in the items, the lessons and the project layer, and a link to a done, closed or retired file is valid | `TestBacklogRefs`, `TestDuplicateIDs` | an ID in a lesson `Home` with no file. A reference to a closed item: must pass |
| C14 | T9 | The counting rule N4 is in the process page, with the quoted text | docs only. `TestLessonFiles` accepts the `Recent` line `<task id>: waits on <ID>` and C13 finds a dangling ID in it | a `waits on B-999` line with no item: C13 fails |
| C15 | T5 | A task brief names the IDs that it closes, and `scripts/check-closes.sh` checks them | `TestCheckCloses` in `internal/tools`, with a git fixture | the brief names `B-005` and the branch moves nothing; the branch moves `B-006` and the brief does not name it; no `Closes:` line. Each: exit 1 and the ID on stdout. Equal sets: exit 0 |
| C16 | T6 | The expiry of P3 items is in the process page, with what the steward does in each step | docs only. A test that no process page text names an expiry other than six tasks is not possible; the first real use is the second improve step after the landing | the reviewer checks that the steward persona (round 4) states both steps |
| C17 | T7 | The fields map one to one to a GitHub issue | `TestBacklogGitHubMapping`: each field of the code is in the mapping table, and each row of the table is a field or a part | add a field to the code only: must fail |
| C18 | T10 | The three parts of the row of the second improve step are done | the existing `TestProjectPatchesBuild` and `projectMarks()` (part 1 and 2 add marks; part 2 adds a test that fails for an unmarked numbered rule); docs for part 3 | before the code: the test of part 2 fails for the 20 rules with no mark (the row names them) |
| C19 | T11 | The three parts of the row of the third improve step are done | `TestProjectPatchesBuild` with the 11 new marks | a prompt rule with no mark: fails |
| C20 | T8 | Each row of the old table has an item, with fields from the sort, and the count never goes down | a one-time check of the move (section 6) and `minBacklogItems` in `TestBacklogFiles` | delete one item file: the count fails. The one-time check counts the rows of the table at the base and the files after the move, and the numbers are equal |
| C21 | T12 | Each guard row of section 8 of the rethink plan has `Target: shellwarden` and stays open | a one-time search with `scripts/same-kind.sh` over the items (the set is OQ-9) | one item of the set with another target: the search finds the odd one |
| C22 | T1, T3 | `make index` writes both files, and a second run changes nothing | `make index` twice and `git status --porcelain` | none after the second run. Mutant: add the date to a line: the second run differs |
| C23 | T3 | An item file and a generated index are clean for `make mdlint`, and the docs checks find each item page linked | `make mdlint`, `TestDocsConsistency` | an item with a heading after a list and no blank line: `make mdlint` must fail |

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
  `P3`, one for each `Target`. — Few items, and each new small finding renews
  the clock of its item. — Cost if wrong: a relabel of the batch items.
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
| E5 | A missing, unknown, repeated or misordered field | Refused with the line: the file has the 7 fields in one order, so the line that is not the next field is the error | C9 |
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

## 6. The move, the links and the rows added on other branches

**Links by ID (A5).** Round 4 changes the references in this order, so that each
commit passes `make test`:

1. The links to a lesson file path become the ID in a code span. The search is
   `git grep -lE 'feedback/lessons/[A-Za-z0-9-]+\.md'`, which gives 56 hits in 4
   files at `b8add06` (`40-backlog.md`, the plan `2026-12-19-tdd-skill-plan.md`,
   and two tests). The two tests hold fixture strings, not links, and stay. The
   links of `40-backlog.md` go with the table. The plan is a dated record: its
   links become IDs, with a note. The 39 lesson files that link `40-backlog.md`
   keep a relative link to that page, which stays, and get one more `../` when
   they move.
2. The words "the row that starts ..." become the ID. The sort table gives the
   new ID of each row, found by the start of its text. A script in the scratchpad
   (not committed) reads the sort table and replaces each reference. `sh
   scripts/same-kind.sh 'row\s+that\s+starts'` gives 46 hits in 40 files at
   `b8add06` (`git grep -c 'row that starts'` gives 44 lines, because a phrase
   that wraps over two lines is not one hit). The other forms are `backlog row "<text>"` and
   `the row "<text>"`: the search `sh scripts/same-kind.sh
   'backlog\s+row\s+[“"]'` finds them. The lessons are changed by the steward,
   because only the steward changes a lesson file that exists. The other files
   are changed by the developer.
3. The item files are written by a script from the sort table.
4. The steward moves the lesson files with `git mv` and changes their `Home`
   lines. The developer's script has already fixed the links of the 29 lesson
   files that have relative links, in the same commit as each move, or the
   steward does it (OQ-11).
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

**The count (T8, C20).** The old table has 194 rows at `b8add06`
(`grep -c '^| ' docs/80-development/40-backlog.md` prints 196, with the header
and the delimiter line). The sort table has one line for each row, with its new
ID or its close. The files after the move are equal to the rows minus the
closes that the owner approved and that the table names, plus the two rows that
round 3 removes from the table first.

**Each audit claim that the sort acts on (T8).** The outside audit
(`outside-notes/backlog-audit-rows-2-87.md` and `-88-172.md`) was made by a fast
model, and its claims are not checked. The sort table has a column "Checked" for
each row that the sort closes or changes by an audit claim. It holds the command
and its output, or the `path:line`, that the steward ran. A claim with no check
changes nothing. The control: the reviewer takes 10 closes at random, and runs the
command of each. A claim that the command does not support is a finding.

## 7. The rounds

The rounds run in this order. The sort (round 3) runs at the same time as round
2, as the owner decided (GV-1). One member writes in the worktree at a time.

| Round | Who | What |
|---|---|---|
| 1 | developer | This plan, the design, ADR 0045 and the marks of the amended ADRs. Review before round 2 |
| 2 | developer | The code and the tests of the lesson folders, the item format, the checks and the two indexes (a1 to a4 below). The two improve-step rows do not wait for the move, so round 3 follows it |
| 3 | developer | The two improve-step rows (T10, T11), with their marks, in the old format: the rows leave the table in the commit of their work (N5) |
| 4 | developer, steward | The move: links by ID, the item files from the sort table, the lesson moves, the prompts, the count (section 6). It starts only after the owner approves the sort (STOP AT) |
| 5 | reviewers | Review rounds and the verdict, as the limits of the review protocol say |

**Round 2 in order.** Each step writes the failing test first and quotes its run.

- a1. The lesson tests (C1, C2, C3, C5, C7, C8): `readLessons` reads three
  folders. The on-disk test `TestLessonFiles` passes at once, because the folders
  `done/` and `retired/` do not exist yet.
- a2. The lesson index and `make index` (C4, C22). The first golden file is
  written for the live folder only.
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
the owner list and the expiry. The lead writes in `log.md` that the team must
restart.

## 8. Dependents

The searches ran in the worktree at `b8add06` (the brief gives the search of the
lead at `947fd15`).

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
| `docs/40-orchestrator.md` lines 535, 672, 944, 1368 | they promise "stable backlog IDs (`I-71`)" in S2d | OQ-10 |
| ADRs 0032, 0035, 0038 and 6 plans | link `40-backlog.md`. ADR 0035 uses the anchor `#open-items` | none: the page and the heading stay |
| `docs/20-config-generator.md` line 2103 | "backlog row B11" | round 4, after the sort: B11 is a label of a row, not an ID of the new form |
| 56 lesson-path hits (4 files) and the 39 lesson files that link `40-backlog.md` | section 6 | round 4 |

## 9. Open questions

Each question is for the lead and the owner. The design uses the reading in the
second column until it is answered. The report of round 1 repeats this list.

| ID | Question | Reading in the design | Cost if it changes |
|---|---|---|---|
| OQ-1 | GV-2: what is a "counted run" for a `backported` or `adopted` lesson, and when does the streak start? | The steward checks the archive for each such lesson as for a `trial` lesson (a task that used the rule), keeps `streak`, and the streak starts at 0 when this task lands | the check of 25 lessons in each step; or the streak from the `Recent` lines |
| OQ-2 | N4: which lessons does the counting rule cover after the landing? | A lesson whose `Home` names an open item of kind `safety`, `bug` or `tooling`, whatever its status. `I-15` and `I-94` are covered while the fix of their guard rule is open | the six lessons of the row, and `I-15` and `I-94`, may differ |
| OQ-3 | A `merged into <ID>` whose target is `retired` | Valid | one more check |
| OQ-4 | The kind `decision` and the status `decision` overlap. What is "all decision items" in the owner list? | The items whose status or kind is `decision` | one query |
| OQ-5 | The lists of T3: the meaning of `P0` to `P3` and of each kind, and the 13 targets (the design takes them from the targets of the table) | The tables of the design | the sort may need a value; one constant and one table row change it |
| OQ-6 | The fields beyond T3: `Seen`, `Closed` and the sections `What` and `Why it waits` | They are in the design: `Seen` is the clock of the P3 expiry, `Closed` is the reason of a close | a field less, with the clock moved to `Source` |
| OQ-7 | Do the sort items count in the limit of 5 changes and 4 questions of the batch? | No: the items are not changes of the process. One question holds one kind | the batch may need more dialogs |
| OQ-8 | The words "small review nit" (T5) | A P2 finding with a fix of a few lines in one file and no decision of the owner | the lead chooses by hand |
| OQ-9 | The guard rows of section 8 of the rethink plan (T12): the row numbers moved when `b8add06` split a row, V4-1 and V4-2 are not rows, section 8 says "close" and GV-4 says "open", and row 121 closes with S2b | The steward finds the set by text in the sort. Each guard row of the list gets `shellwarden` and stays open. Row 121 and V4-1 and V4-2 are not in the set | the set of C21 |
| OQ-10 | `docs/40-orchestrator.md` says that "stable backlog IDs (`I-71`)" ship in S2d. Do the IDs `B-<number>` of this task replace that step? | The doc is not changed in round 1 | one edit of four places in round 4 |
| OQ-11 | Who fixes the relative links of a lesson file when it moves: the steward (it edits the file) or a script of the developer | The developer writes the script, the steward runs the move and reviews the diff | the order of round 4 |

## 10. Needed backlog items (reported, not written)

The lead is the one writer of rows. Round 1 proposes none that the plan does not
already carry. The report of round 1 lists the follow-ups that the design leaves.
