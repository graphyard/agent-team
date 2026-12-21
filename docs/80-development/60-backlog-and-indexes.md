# Backlog items and generated indexes

> **Status:** Designed.
> Not yet built: the item files, the lesson folders `done/` and `retired/`, the
> checks and the two generated indexes. The [backlog](40-backlog.md) is still a
> table until the task `2026-12-21-governance` lands
> ([plan](plans/2026-12-21-governance-plan.md)).

This page is the one home of the format of a backlog item, of the values of its
fields, of the checks that `make check` runs on the lesson files and the item
files, and of the two generated indexes. The rules of the work (who writes an
item, the nit batches, the improve step, the expiry of P3 items) are in
[section 6.4 of the process feedback design](50-process-feedback.md#64-the-backlog-in-the-work-of-the-team).
The lesson files and their folders are in
[section 8 of the same page](50-process-feedback.md#8-the-lesson-files). The
decision and the rejected options are in
[ADR 0045](../90-decisions/0045-governance-of-lessons-and-backlog.md).

## 1. Intent

The backlog was one table of about 190 rows, and a row had four long cells. The
page is hard to read, a row has no stable name (a link says "the row that
starts ..."), every writer edits the one file, and a closed row has no record.
The lesson files had the same problems on a smaller scale: 212 files in one
folder, and a reader must open each to learn its status.

The design makes both small to read and safe to change:

- One file for each item and for each lesson, so two writers rarely edit one
  file (the lead is still the one writer of items, section 4).
- A name that never changes: `B-<number>` for an item, and the existing ID for a
  lesson. A link goes by ID.
- A folder for work that is over, so the live list stays short.
- A generated index of each, so a reader reads one page, not each file.
- Fixed fields with fixed values, so a check can refuse a mistake, and so that
  each item maps one to one to a GitHub issue (section 5).

## 2. Where the files are

| Files | Folder | Holds |
|---|---|---|
| Lessons, live | `.agent-team/feedback/lessons/` | the statuses `proposed`, `trial`, `planned`, `adopted`, `core candidate` and `backported` |
| Lessons, done | `.agent-team/feedback/lessons/done/` | the status `done` |
| Lessons, retired | `.agent-team/feedback/lessons/retired/` | the status `retired` |
| Items, live | `docs/80-development/backlog/` | the statuses `open`, `blocked`, `decision` and `planned` |
| Items, done | `docs/80-development/backlog/done/` | the status `done` |
| Items, closed | `docs/80-development/backlog/closed/` | the statuses `merged` and `obsolete` |
| Lesson index | `.agent-team/feedback/lessons-index.md` | generated |
| Backlog index | `docs/80-development/40-backlog.md` | generated |

A file has the same name `<ID>.md` in each folder. Its ID is unique across the
three folders of its kind. A change of status that crosses a folder moves the
file with `git mv`, in the commit that changes its `Status`, so that git keeps
its history. A reopened file moves back the same way.

Git does not track an empty folder. So a missing `done/`, `retired/` or
`closed/` is an empty folder. A folder that is a file or a link is refused.

## 3. The item file

### 3.1 Name and ID

The file is `B-<number>.md`. The number has at least 3 digits, with no leading
zero beyond the first two (`B-007` and `B-1000` are valid, `B-0007` and `B-000`
are not). `B` is upper case. The index sorts by the number, not by the text, so
`B-1000` comes after `B-999`.

### 3.2 Layout

```markdown
# B-014: Move the tested note into one script

- Kind: tooling
- Priority: P2
- Status: open
- Target: tooling
- Recurring: no
- Source: 2026-12-18 S1 final review (M4, M6)
- Seen: 2026-12-18
- Closed: none

## What

One script with two commands, `record` and `check`. ...

## Why it waits

The hook and the CI file work today. ...

## Done when

- A test records a note in a temporary repository and checks it.
```

The file has these parts, in this order, with LF line ends, no byte order mark
and one line end after the last line:

- The title: `# <ID>: <title>`. The ID is the file name without `.md`. The title
  is one line, not empty, with no more than 100 characters.
- A blank line, then the 8 field lines of the table below, one for each field, in
  this order, with no blank line between them.
- A blank line, then the three sections `## What`, `## Why it waits` and
  `## Done when`, in this order. Each has at least one line of text. `Done when`
  is a list of at least one item. A text that is only `none`, `n/a`, `tbd` or
  `todo` (any case, and a final full stop) is refused.

Each field value is the rest of its line: at least one character, no space at
either end, no tab and no carriage return. A value never has a line break, so a
second line is read as the next field and refused if it is not that field.

| Field | Value |
|---|---|
| `Kind` | one of section 3.3 |
| `Priority` | one of section 3.3 |
| `Status` | one of section 3.3, and it matches the folder of the file |
| `Target` | one of section 3.3 |
| `Recurring` | `yes` or `no`. `yes` marks work that repeats, such as a check after each update of Claude Code. The expiry of a P3 item skips it and never closes it (owner decision GV-12, 2026-12-21). It is a label in GitHub (section 5) |
| `Source` | where the item came from, on one line: a decision of the owner, a review finding, an ADR, a report or a task. It may name lessons and items by ID |
| `Seen` | `<yyyy-mm-dd>`: the date of the newest source. A writer that finds a new source for the item sets it ([section 6.4](50-process-feedback.md#64-the-backlog-in-the-work-of-the-team) uses it for the expiry of a P3 item) |
| `Closed` | `none` for a live item. For a done or closed item: `<yyyy-mm-dd> <by>: <reason>`. `<by>` is a task ID or `owner`. The reason of a `merged` item is `merged into B-<number>`, and the reason of an item that expired is `expired` |

A file in `done/` or `closed/` keeps its sections. A done item adds, in the
reason of `Closed`, the task or the commit that did the work.

An item file holds no link with a relative path (`](../` or `](docs/`). A link
breaks when the file moves to another folder. A reference to a lesson or an
item is its ID in a code span, for example `` `B-014` `` or `` `I-15` ``, and a
reference to another file is its path in a code span, not a link. A link with
an `https://` address is allowed.

### 3.3 The values

The values are constants of the checks (section 7). A test makes sure that the
tables below name exactly those constants, so the page and the code cannot
differ.

**Kind.** What the work is. The owner decided the eight kinds on 2026-12-21
(GV-9).

| Value | Meaning |
|---|---|
| `safety` | A command or a member can leak a secret, lose data or run without a question |
| `bug` | The product or a check gives a wrong result |
| `process` | A rule, a persona or a fragment of the team |
| `tooling` | A script, a check, a build, a test tool or a test |
| `docs` | A page, a comment or a record |
| `decision` | The work is to decide: the owner chooses between designs, and the choice may make new items |
| `feature` | A new capability, with no defect to fix |
| `refactor` | A change of structure that keeps the behavior |

**Priority.** How soon.

| Value | Meaning |
|---|---|
| `P0` | A safety defect with harm now, or the team cannot work. Done before the next task. The owner set no `P0` item at the first sort (GV-7, 2026-12-21) |
| `P1` | A task of the order of the owner needs it, up to S2a1, or it is a safety gap with harm seen and no plan. The order is: governance, the subfolders of the task folder, G4, S2a1, then codegraph use by members and the scripts for names in a brief (GV-5 and GV-6, 2026-12-21). A later step of S2 is `P2`, also when it is planned |
| `P2` | Wanted. No date |
| `P3` | Small, or an idea. It expires ([section 6.4](50-process-feedback.md#64-the-backlog-in-the-work-of-the-team)) |

**Status.**

| Value | Folder | Meaning |
|---|---|---|
| `open` | live | Ready to take. Nothing blocks it |
| `blocked` | live | Waits for another item or an event. `Why it waits` names it by ID or by name |
| `decision` | live | Waits for the owner, for any kind. A reader brings it to the owner at each improve step |
| `planned` | live | A task or a slice step takes it. `Why it waits` names the task or the step |
| `done` | `done/` | The work landed. `Closed` names the task or the commit |
| `merged` | `closed/` | The same work is in another item. `Closed` says `merged into B-<number>` |
| `obsolete` | `closed/` | It will not be done. `Closed` gives the reason |

**Target.** The task, the step or the place that takes the item. The 28 values
are the list that the process steward made from the 195 rows of the table at the
first sort (lead ruling of 2026-12-21). A step of S2 is in the
[orchestrator design](../40-orchestrator.md), and a slice in the
[roadmap](../95-roadmap.md).

| Value | Meaning |
|---|---|
| `governance` | The task of the governance of lessons and backlog |
| `subfolders` | The task of the subfolders of the task folder |
| `codegraph-use` | The task "Codegraph use by members" |
| `scripts` | The task of the scripts for names in a brief, moved rules, dependents and tokens |
| `G4` | Group G4 of the backport |
| `S2a1` | Step S2a1, start and stop |
| `S2a2` | Step S2a2, task commands |
| `S2b` | Step S2b, member commands |
| `S2c1` | Step S2c1, the rename |
| `S2c2` | Step S2c2, the orchestrator and one user channel |
| `S2c3` | Step S2c3, routing and the goal of the user |
| `S2d` | Step S2d, the hand-off |
| `S2e` | Step S2e, the improve phase |
| `S2f` | Step S2f, close the second path |
| `S2h` | Step S2h, spaces in the herdr app |
| `S2` | S2, the step is not set yet |
| `S3` | Slice S3, personas and workflows |
| `later` | A later slice, a second provider, or the orchestrator project |
| `shellwarden` | The Bash guard work, in the repository `graphyard/shellwarden`. The guard of this repository is frozen |
| `owner` | An owner choice or action, or a design task that the owner places |
| `improve` | The next improve step |
| `probe` | A live check by a person: a team restart, a quiet moment, macOS, root |
| `claude-update` | Each update of Claude Code |
| `product` | A product fix with no slice |
| `tests` | A test gap with no slice |
| `tooling` | The build setup, the hooks and the scripts, with no slice |
| `refactor` | A refactor with no slice |
| `docs` | A docs change with no slice |

`S2g` has no value: its guard work moved to `shellwarden`. A step with no item
yet (`S2a2`, `S2d`) stays in the list for the items that a split makes. A new
value needs an owner decision, and one commit that changes the constant, this
table and the items that use it.

## 4. IDs and links

**Allocation.** The lead is the one writer of items (lead rule 21), and the
process steward writes the items of its own improve decisions. Each takes the
next number above the highest ID in `origin/main` and on each local `task/*`
branch, in the three folders (`B-001` when none), with this command:

```sh
git for-each-ref --format='%(refname)' refs/heads/task refs/remotes/origin/main |
  while read -r ref; do
    git ls-tree -r --name-only "$ref" -- docs/80-development/backlog
  done | grep -oE 'B-[0-9]+' | sort -t- -k2 -n -u | tail -1
```

Two branches that write at the same moment can take one number. The check
refuses a duplicate ID, so the second branch to land renumbers its item at its
rebase, and changes each reference to it in the same commit.

**Links by ID.** A page, a lesson, a prompt or an item names an item or a lesson
by its ID in a code span, and not by a link to its file and not by words such as
"the row that starts ...". The ID does not change when the file moves. A link
to the page `40-backlog.md` stays valid, and its heading `## Open items` stays,
so the anchor `#open-items` stays valid too.

**What counts as a dangling ID.** An ID that names no file in any of the three
folders of its kind. A link to a done, closed or retired file is valid. The
check reads the item files, the lesson files, and the files of the project
layer (`.agent-team/`, except `feedback/`, which holds the lesson files). It
does not read ADRs, plans, research notes and reports: they are dated records.

**The word "row".** Text from before the move says "backlog row" and "the row
that starts ...". A row means an item. A test refuses the second form in the
project layer, the lesson files and the docs, except in ADRs, plans, research
notes and reports.

## 5. The mapping to GitHub issues

Each item file is one issue, and each issue is one file. This page builds no
GitHub integration. The mapping is the contract, so that a later tool can copy
in each direction with no loss.

| Item | Issue |
|---|---|
| `# B-014: <title>` | the issue title, `B-014: <title>`. The ID in the title is the key |
| `Kind` | the label `kind:<value>` |
| `Priority` | the label `priority:<value>` |
| `Status` | the label `status:<value>`, and the state: open for `open`, `blocked`, `decision` and `planned`, closed as completed for `done`, closed as not planned for `merged` and `obsolete` |
| `Target` | the label `target:<value>` |
| `Recurring` | the label `recurring`, present when the value is `yes` |
| `Source`, `Seen` | the first lines of the issue body, as `Source: ...` and `Seen: ...` |
| `Closed` | the last comment of a closed issue, with the same text |
| The three sections | the rest of the issue body, as they are |

The folders have no field in an issue: the state and the label `status:` give
them. The labels are the only fields that a person edits in the GitHub page.

## 6. The generated indexes

A test builds each index from the files and compares it with the committed file
(the golden-file helper `testutil.AssertGolden`, with the environment variable
`AGENT_TEAM_UPDATE_GOLDEN`). The make target `make index` runs the two tests with
the variable set, so it writes the two files again. A writer runs it after each
change of a lesson file or an item file, and after each rebase that touched
either. `make test` and so `make check` fail when a committed index differs from
the files, and the failure names `make index`.

An index has no time stamp and no other text that changes with the run. It has
LF line ends, one line end after the last line, no trailing space, and a clean
`make mdlint`. A `|` in a title becomes `\|`. The order of its entries is fixed,
so two runs give the same bytes.

**The lesson index**, `.agent-team/feedback/lessons-index.md`. The title
`# Lesson index`, one line that says that `make index` generates it, then
`## Counts` (one line for each status, with the number of lessons, in the order
of the table of section 8 of the process page, with 0 for a status that has none),
then one table for each folder: `## Live`, `## Done` and `## Retired`. A table
has the columns ID (a link to the file), Status (the status and, in parentheses,
its destination), Title, Keywords, First (the date of the `First` line), Runs,
Helped, Broken and Notes. The counts and the `First` column give the steward the
numbers of rule 3 of the lifecycle rules (owner decision GV-12, 2026-12-21;
[process feedback, section 8](50-process-feedback.md#8-the-lesson-files)): the
count of lessons for each status, and the oldest `proposed` lesson. The order: in the live table by status (`proposed`, `trial`,
`planned`, `core candidate`, `adopted`, `backported`), and in each table by ID.
The order of IDs: the form `I-<n>` by the number, then the form
`L-<yyyymmdd>-<hex>` by the date and then the hex. A reader finds a lesson in
this page and opens its file only to change it or to quote it.

**The backlog index**, `docs/80-development/40-backlog.md`. The title
`# Backlog`, the status line `> **Status:** Maintained. Generated by make index
from the files in backlog/; do not edit.`, one paragraph that links this page,
then `## Open items` with `### P0`, `### P1`, `### P2` and `### P3`, and then
`## Done` and `## Closed`. A table has the columns ID (a link to the file),
Title, Kind, Status, Target and Source. The tables of done and closed items have
the columns ID, Title, Status and Closed. The order is by ID in each table. A
priority with no item has the line `None.` The index links each item file, so
the docs check for orphan pages finds each one.

A generated index is a hot spot: two branches that add a file both change it.
A conflict is solved by running `make index` again after the rebase, and never
by hand.

## 7. The checks

The checks are Go tests of the root module. They add no dependency and no
command. The lesson tests stay in `internal/resolve`, which holds the parser of
the lesson files (`lessons_test.go`, `lessonrefs_test.go`), because a second
parser would be a second home of the format. The item tests join them there, in
`backlog_test.go`, with the same helpers. `make test` runs them, so `make check`
and the pre-push hook run them. CI skips `make test` only for a commit with a
tested note ([static analysis design](10-static-analysis.md)).

Each check below refuses with the path and the reason:

| Check | Refuses |
|---|---|
| Names | a file that is not a regular `.md` file, a link, a subfolder (except `done` and `retired` in the lesson folder, and `done` and `closed` in the backlog folder), a name that is not an ID of its kind, an ID with `B`, `I` or `L` in lower case, and two files that differ only in case |
| Duplicates | one ID in two files, also in two folders |
| Folder | a status that its folder does not hold (section 2) |
| Fields | a title that is empty or longer than 100 characters, a missing, unknown, repeated or misordered field, an empty value, a value with a space at an end, a tab or a carriage return, a value that is not in its list, a date that is not a date, and a `Closed` line that does not match the folder |
| Sections | a missing, repeated or misordered section, an empty section, and a `Done when` with no list item |
| Links | a relative link in an item file, and a relative link of a lesson file that does not resolve |
| Merges | a `merged into <ID>` that names no file, the file itself, or a cycle of merges. A target that is `retired` or in `closed/` is valid, because a chain of merges can end there |
| Dangling IDs | an ID that names no file, in the places of section 4 |
| Old form | the words "row that starts" where section 4 forbids them |
| Indexes | an index that differs from the generated one |
| Values | a page of this design whose tables differ from the constants |
| Count | fewer items than `minBacklogItems`, and fewer lessons than `minLessons`: a file stays for life |

The lesson tests also keep their checks of the format (section 8 of the process
page) and add: a status in the wrong folder, the `streak` part, and the status
`done`.

What the checks do not find: a priority, a kind or a target that is valid and
wrong, a `Done when` that is vague, an ID in a place that section 4 does not
read, a stale `Seen`, and an expiry (the steward counts it by hand).

**The landing check of closed items.** The script is
`scripts/check-closes.sh`, and it takes a base and the path of the task brief.
It reads the line `Closes: B-<number>, ...` (or `Closes: none`) of the task
brief, and lists the item files that the branch moves into `done/` or `closed/`
since the base. It exits 1 when the two sets differ, and prints each ID of the
difference and its side. The lead runs it in the landing check
([section 6.4](50-process-feedback.md#64-the-backlog-in-the-work-of-the-team)).
