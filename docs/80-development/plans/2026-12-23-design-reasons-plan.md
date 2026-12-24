# Plan: a recorded reason for each design choice

Date: 2026-12-23. Branch: `task/2026-12-23-design-reasons`, start tip
`d47aa877aeece5b7dab470efb6b8b515adf97503`. The item is `B-227`.

This plan is no product code. Its texts and a throwaway form of the check ran in a
scratch clone. The change is written again, after its failing tests. The scripts and
their outputs are in `outputs/data-developer/` of the task folder, called `DATA` here.

Design pages: [team workflow](../../30-team-workflow.md) (sections 5.1 and 7),
[configuration generator](../../20-config-generator.md) (sections 7, 7.8, 7.9 and 10.1).

## 1. Goal and limits

Each design choice of a change has a recorded reason. A member lists its choices in its
report, `agent-team task check` looks up each place, and each reviewer makes a list of
its own first.

In scope: the rule, the field, the check, the ranks, the two templates of the reviewers
and ADR 0051. Out of scope: a repair of old choices, `B-218`, `B-197` and `B-212`.

| Decision | Where this plan has it |
|---|---|
| DC-1, the trigger | Section 2.1 |
| DC-2, the home, the field, the check and the list of the reviewers | Sections 2.1 to 2.4 and 3 |
| DC-3, the ranks | Section 2.3 |
| DC-4, an ADR and no trial | Section 2.7 |

## 2. The texts, word for word

| Subject | Its one home |
|---|---|
| What a design choice is, what a reason says, and where it stands | `library/fragments/design-quality.md` |
| The ranks, and the list that a reviewer makes first | `library/fragments/review-rubric.md` |
| The field that a member fills | `library/task-templates/report.md` |
| The grammar of the field, and what the check does | Section 5.1 of the team workflow |
| Why the rule has this form | ADR 0051 |

### 2.1 The rule

A new last point under "Docs:" of `library/fragments/design-quality.md`:

```text
- **Recorded reasons.** Each design choice of a change has a recorded reason. A
  change that adds, moves or removes one of these is a design choice: a folder
  or a file that the program or a member reads or writes; a setting, a flag, a
  field, a format, a default or a limit; a dependency; a permission or a
  boundary; a rule for members. So is each case where another reasonable way was
  rejected. These are no design choice: private code names, tests, a bug fix, and
  the use of a pattern whose reason is recorded.
  The reason says what problem the choice solves, or what fails with the obvious
  other way. "The owner chose it" alone is no reason. If you do not know the
  reason, ask for it. Do not invent one. The reason stands in a design record (for
  example an ADR) or a design page, and the page that describes the thing links to
  it. In a project with neither, it stands in the text that describes the thing,
  for example a README or a comment. In a round that writes only a plan, it stands
  in the plan.
```

The list and the exceptions are the words of DC-1. Question Q1 of section 11 asks
which one wins when both fit.

### 2.2 The field

A new last field line of `library/task-templates/report.md`, after `DONE WHEN`, on one
line:

```text
DESIGN CHOICES: <the design choices of all your rounds in this task, as items "- <one or more choices>; reason: <the path of a file, with #<anchor of a heading>, or an https:// address>", or "none: <cause>">
```

### 2.3 The ranks

A new paragraph of `library/fragments/review-rubric.md`, before "Red run:":

```text
Design choices: before you read the field `DESIGN CHOICES` of a report, list the
design choices of the work under review yourself, by "Recorded reasons" of the
design quality standard. Take them from the diff, or from the plan in a review of
a plan. Then compare your list with the report, and open the place of each reason.
A choice of the change with no recorded reason is P1, also when the report names a
place that gives none. A choice from before the change with no recorded reason is
P2. A choice with a recorded reason that the report leaves out is P2.
```

### 2.4 The review and the verdict

One sentence, as a paragraph of its own. It is the first one under `## Findings` in
`library/task-templates/review.md`, and under `## Facts` in
`library/task-templates/verdict.md`:

```text
List first each design choice of the diff with the place of its reason, as the review rubric says.
```

### 2.5 The process steward of this project

The steward writes a report and does not get the design quality standard. Its prompt,
`.agent-team/personas/process-steward.yaml`, gets this sentence at the end of step 6:

```text
     In the field `DESIGN CHOICES`, the place of the reason of a lesson
     decision is the lesson file.
```

### 2.6 Section 5.1 of the team workflow

The table of the output files gets `DESIGN CHOICES` in the row `report`, in place of
`none`. After "The brief of an output file", section 5.1 gets this paragraph:

```text
**DESIGN CHOICES.** Only a report has this field, because only a member that changes
files writes a report. The design quality standard (section 7) says what a design
choice is. The value has one of two forms:

- `none: <cause>`, for a member with no design choice. The words for none are those
  of `DEPENDENTS`.
- A list with one item `- <choices>; reason: <place>` for each place. One item can
  name more than one choice. The last `; reason:` of an item starts its place, and a
  further line of an item starts with a blank.

A place is an `https://` address, or the path of a file from the root of a repository
of the task. After the path of a file that ends in `.md`, it can have `#` and the
anchor of a heading, in the form that GitHub gives it. `task check` looks for the file,
by its [exact name](20-config-generator.md#7-inputs), and for the heading, in each
folder of `worktrees/`. One worktree that has both is enough. It opens no address. When
the task folder has no worktree, as in an archive, it checks the form and prints a note.
A problem is `empty-field` for a word for none with no cause, and `bad-value` for each
other one. The newest round has the choices of all rounds of the member, because
`task check` reads no other round. The command cannot see if a place gives a reason:
the reviewers open it (`fragments/review-rubric.md`).
[ADR 0051](90-decisions/0051-recorded-design-reasons.md) has the reasons.
```

Section 7 of that page gets one clause in each of two bullets. The rubric "also ranks a
design choice with no recorded reason". The standard asks for "a recorded reason for
each design choice". Section 7 of the generator design adds "a place in
`DESIGN CHOICES`" to the names that the exact rule covers, and the worktree as its root.

### 2.7 ADR 0051

`docs/90-decisions/0051-recorded-design-reasons.md`. The code round changes only the
date, if it is another day:

```text
# ADR 0051: A recorded reason for each design choice

- Status: Accepted
- Date: 2026-12-23
- Amends: [ADR 0018](0018-review-rules-in-core.md) (the rubric ranks a design choice
  with no recorded reason, and the design quality standard asks for the reason),
  [ADR 0037](0037-task-file-templates.md) (a report has the field `DESIGN CHOICES`),
  [ADR 0043](0043-exact-file-names.md) (`task check` calls `Set.Exact` for a place)

## Decision

The owner decided on 2026-12-23 that each design choice has a recorded reason.

- **The rule** is the point "Recorded reasons" of `library/fragments/design-quality.md`.
- **The field** `DESIGN CHOICES` of a report lists each choice with the place of its
  reason, or `none` with the cause.
- **The check.** `agent-team task check` refuses a report with no such field, and a
  place that does not exist. The form is in
  [section 5.1 of the team workflow](../30-team-workflow.md#51-the-task-file-templates).
- **The reviewers** make their own list before they read the field, and open each place.
- **The ranks.** A choice of the change with no recorded reason is P1. One from before
  the change is P2.

### The choices

<the table of section 9 of the plan>

### What the check misses

<the list "What passes with no message" of section 3 of the plan>

### Upgrade of a project

- A project that replaces the template `report` gets a build error that names the field
  and the core file. It adds the field line after `DONE WHEN`.
- A report that is open at the upgrade gets `missing-field`. Its member adds the field to
  its newest round.

## Rejected alternatives

The third column of "The choices" has each one, with what fails.

## Rationale

Some choices had a reason that nobody could find, for example the limit of 2 verdicts
`no merge`. A later change then cannot know if it may change them. In four finished
tasks, 9 of 25 listed places gave no reason. A command sees only that a place exists,
so the reviewers have to read it.

## Related

- [Team workflow](../30-team-workflow.md): sections 5.1 and 7.
- [Plan of this change](../80-development/plans/2026-12-23-design-reasons-plan.md).
```

## 3. The grammar of the field

`DATA/fixture_proto.py` ran 54 values, each with worktrees and with none
(`DATA/values.txt`). With worktrees, 16 pass and 38 are refused. With none, 4 pass, 25
get the note and 25 are refused. `docs/a.md` exists and has two headings `The choices`.
Each message starts with `DESIGN CHOICES`. FORM is `- <the choice>; reason: <place>`.

| Value | Result | Message |
|---|---|---|
| no field | `missing-field` | `lacks the field DESIGN CHOICES` |
| the text of the template | `unfilled-field` | the message of today |
| `none`, `none.`, `- none`, `n/a` | `empty-field` | `is only a word for none: list each choice as "FORM", or write "none: <cause>"` |
| `none:`, `none: none` | `empty-field` | `gives no reason after the word for none: ...` (the same end) |
| `none: a bug fix only`, also as one list item or on two lines | passes | |
| `none: <cause>`, then a list | `bad-value` | `starts with "none" and has a list too: write one of the two` |
| `- the flag; reason: docs/a.md#the-choices` | passes | |
| two items with one place; one item with two choices; the place in backticks; `Reason:`; an item on two lines | passes | |
| `no choice was made`, or an item with no list mark | `bad-value` | `: "<line>" is not in the form FORM` |
| `- the flag: docs/a.md`, or an item with no choice | `bad-value` | `: item 1 is not in the form FORM` |
| place empty, `none`, `/etc/hosts`, `../x.md`, `./docs/a.md`, `#the-choices`, `http://...` | `bad-value` | `: item 1: the place "..." is not a path from the root of the repository, with an optional #<anchor of a heading>, or an https:// address` |
| `docs/b.md`, `Docs/a.md`, a folder, a dead link, `docs/a.md:12`, `docs/a.md.`, `[a](docs/a.md)`, `T-12`, `the owner chose it` | `bad-value` | `: item 1: the place "..." is no file in a worktree of the task: write a path ...` (the same end) |
| `docs/a.md#the-choices-1` (the second of two equal headings) | passes | |
| `docs/a.md#the-choices-2`, `#The-choices`, a heading in a fenced block | `bad-value` | `: item 1: the place "..." names no heading of docs/a.md` |
| `docs/a.md#`, `main.go#L3` | `bad-value` | `: item 1: the place "..." needs a Markdown file and the anchor of a heading of it` |
| `main.go`, a file that only the second worktree has, a link to a file | passes | |
| `https://example.com/t/1` | passes | |
| `https://`, an address with a blank | `bad-value` | `: item 1: the place "..." is not an address` |
| a good path, and no worktree | passes with a note | `the task folder has no worktree, so no path in DESIGN CHOICES was looked up` |

**What passes with no message:**

- A place that exists and gives no reason. The trial has 9 of them.
- A choice that the list leaves out, and a wrong `none: <cause>`, for example
  `none: the owner chose it`.
- A choice with no list mark in a later line of `none: <cause>`.
- An address that does not exist.
- A file that is in the worktree and in no commit.
- A path that exists in another repository of the task than the one that the writer means.
- An old place in an earlier round. The newest round has each choice, so it counts.

The reviewers find the first two: they make the list from the diff and open each place.

**Anchors.** `DATA/anchors_proto.py` compared the anchors with rule MD051 of
markdownlint on 637 pages. MD051 refused each of the 637 invented anchors (the control)
and accepted 2311 of 2314 real ones. The other 3 are one heading, `## <date> <author>`,
in three copies of the template `log`, which markdownlint reads as HTML. Each of the 340
links with an anchor between these pages finds its heading.

## 4. The trial on real reports

`DATA/trial.py` put the field into the last round of four archived reports
(`DATA/trial.txt`). I made the lists from the diffs, by DC-1. "Gives a reason" is my
reading, and a reader can judge a case in another way.

| Report | Items | The place gives a reason | It gives none |
|---|---|---|---|
| `2026-12-22-hybrid-ci`, `report-developer-2.md` | 5 | 2 in ADR 0048: the start by hand; no tested notes | 3 in ADR 0048: the weekly run on Linux ("The owner chose one weekly run"); the limit of 20 minutes; the new direct dependency |
| `2026-12-22-subfolders`, `report-developer.md` | 8 | 6 in ADR 0047: the two folders; the data folder; `misplaced`; one deny rule for each path; no git in a data folder; the removal by file | 2 in ADR 0047: `task-read` leaves out a data folder; the archive of each file type |
| `2026-12-23-backport-g4a`, `report-developer.md` | 11 | 7 in ADR 0049: the member; the protocol; its need of a lead; the scoped verdict; the one P2 round; the deny rules; the removal by name | 4 in ADR 0049: the limit of 2; the five states; the archive of the register; own findings first |
| `2026-12-23-backport-g4b`, `report-developer.md` | 1, for 40 choices | 1: "The choices" of ADR 0050 | 0 |

What the check prints, the same for each of the four:

| Run | Output |
|---|---|
| the report as it is | `missing-field: lacks the field DESIGN CHOICES` |
| with the field, and the tree of its last commit as the worktree | 0 problems, also for the 9 places with no reason |
| with the field, and no worktree | the note, 0 problems |
| control: one more item, `docs/90-decisions/0099-invented.md#rationale` | 1 problem `bad-value`, "is no file in a worktree of the task" |

So the lists stay short: 1 to 11 items, with at most 1183 characters. One item for one
place keeps the 40 choices of G4b in one line. The check alone would have stopped none of
the 9, so top risk 1 is the work of the reviewers.

## 5. The events

"No rule" means that the text says nothing about the event.

| Event | The standard | The field of the report | The rubric | Template `review` | Template `verdict` |
|---|---|---|---|---|---|
| A new change | "Each design choice of a change has a recorded reason" | "the design choices of all your rounds in this task" | "A choice of the change with no recorded reason is P1" | no rule | no rule |
| A fix round | the same sentence | "of all your rounds in this task" | the same sentence | no rule | no rule |
| A plan round | "In a round that writes only a plan, it stands in the plan" | "the path of a file": the plan | "or from the plan in a review of a plan" | no rule | no rule |
| A review | no rule | no rule | "list the design choices of the work under review yourself" | "List first each design choice of the diff with the place of its reason, as the review rubric says." | no rule |
| A verdict | no rule | no rule | the same sentence | no rule | "List first each design choice of the diff with the place of its reason, as the review rubric says." |
| A task with no change | no rule: there is no change | "`none: <cause>`" | "Take them from the diff": it has none | the same sentence: the list is empty | the same sentence: the list is empty |

No row has two different answers. In a review of a plan, the templates say "the diff",
and the diff of such a round is the plan. A bug fix that adds a limit is the case of Q1.

## 6. The edge cases

The test IDs are those of section 7.

| Edge case | Answer | Test |
|---|---|---|
| A report of a member that is no developer | The field is in the template of each report. The steward names the lesson file (section 2.5) | C13 |
| A report with no design choice | One line, `none: <cause>` | C6 |
| A plan round | The place is a section of the plan. When the code comes, the newest round names the design record | C1 |
| A round of fixes | The newest round has the choices of all rounds | C9 |
| A choice of the lead or the owner | The author of the change lists it and records the reason. When nobody gave a reason, the author asks in `OPEN` | C1 |
| A project with no design records | The reason stands in the text that describes the thing, and a path to any file passes | C1, C6 |
| A page with an anchor | The check looks for the heading | C6, C10 |
| A file of another repository, or a ticket | An `https://` address. The check does not open it | C6 |
| A report that is open at the upgrade | `missing-field` names the field, only in the newest round | C5 |
| `B-218` | It adds lines to the same templates and the rubric. This change adds one paragraph to each, so `B-218` rebases with no conflict of rules | none: no shared rule |
| The list of P1 faults in the rubric | It stays. The new paragraph has the one rank of this rule | C2 |
| `workflow.md` and `docs.md` in `.claude/rules/` | They stay. They say when an ADR is needed and its form. A choice that needs no ADR has its reason on a design page | none: no change |
| A project with its own `report.md` | The build names the missing field and the core file. ADR 0051 has the repair | C11 |
| Two repositories in one task | One worktree that has the file and the heading is enough | C8 |
| A place in a file that the same change adds | The check reads the worktree, so it finds the file | C6 |
| A place that moves in a later round | The newest round has all choices, so an old place in it is refused | C9 |
| The same reason for two choices | One item for both, or two items with one place | C6 |
| A choice that the change removes | The removal is a choice (DC-1: "adds, moves or removes"). Its reason is in the record that removes it. A choice that a later round takes back leaves the list | C1 |
| A report of the steward | The place is the lesson file | C13 |

## 7. The criteria, the tests and the mutants

Each test runs before its code and fails, except where the table says so.

| ID | For | Criterion | Test | It fails first because | Mutant |
|---|---|---|---|---|---|
| C1 | T1 | Each sentence of the rule is once in the prompts of `developer`, `reviewer` and `adversarial-reviewer`, and not in the prompt of `lead` | new `TestRecordedReasons` (`internal/resolve`) | no prompt has the rule | remove one sentence, one for each |
| C2 | T3 | Each sentence of the rubric paragraph is once in the prompt of each reviewer, and the rubric does not hold the list of DC-1 | new `TestRubricDesignChoices` | no prompt has it | swap P1 and P2; remove "before you read the field" |
| C3 | T3 | The sentence is under `## Findings` of `review` and `## Facts` of `verdict` | new `TestListsChoicesFirst` (`internal/taskfile`) | no template has it | remove it from one template |
| C4 | T2 | Only `report` has the field, as its last one | `TestOutputTemplatesHeader` | the template lacks it | add the field to `review` |
| C5 | T2 | A report with no field gets `missing-field`, also when an older round has it | a new case of the output fixtures | today it passes | the check of the field skips a missing one in the header |
| C6 | T2 | Each value of section 3 has its result and its whole message | new `TestCheckDesignChoices`, 54 cases | each refused value passes the check or is an unknown field | one for each condition of the check |
| C7 | T2 | With no worktree, an empty `worktrees/`, or one that is a file: the form is checked, with one note | new `TestCheckDesignChoicesNoWorktree` | there is no note | no note; a refusal in place of the note |
| C8 | T2 | Two worktrees: the first, the second or none has the file, or only one has the heading | new `TestCheckDesignChoicesTwoRepositories` | as C6 | read only the first worktree; stop at the first file |
| C9 | T2 | A bad place in an older round passes, and one in the newest round is refused | two new cases of `TestCheckOutputRounds` | the newest round passes today | read the first round |
| C10 | T2 | The anchors of a fixed page: equal headings, code, a link, punctuation, an underscore, letters with accents. The wanted values come from markdownlint | new `TestAnchors` | the function is empty | no count for equal headings; no lower case; keep the link target |
| C11 | T2 | A project template with no such field gives `TaskTemplateFieldsMissing` with the field and the core file | a new case of `TestTaskTemplateFieldsError` | the core lacks the field, so the template passes | remove the field line from the core template |
| C12 | T1 | The texts hold in each project | `TestCoreLibraryIsGeneral` and `TestCorePromptsForbidOnly`, no new case | they pass before and after | none: no test changes |
| C13 | T2 | The steward prompt has the sentence of section 2.5 | a new mark of the project layer tests | the prompt lacks it | remove the sentence |
| C14 | T4 | ADR 0051, its row in the index, and the notes in ADR 0018, 0037 and 0043 | docs only. The docs checks of `internal/tools` pass | docs only | none |

In the clone, three tests that exist fail when the template gets the field:
`TestOutputTemplatesHeader`, `TestCheckHeader` (7 fields become 8) and
`TestCheckQuotedOutputHints` (4 missing fields become 5). They change with C4 and C5. The
helper `output` gives the field the value `none: a bug fix only`.

The move of the word for none into a function of its own is a refactoring.
`TestCheckDependents` covers it, before and after.

## 8. The files and the dependents

| File | Change |
|---|---|
| `library/fragments/design-quality.md`, `library/fragments/review-rubric.md` | Sections 2.1 and 2.3 |
| `library/task-templates/report.md`, `review.md`, `verdict.md` | Sections 2.2 and 2.4 |
| `internal/taskfile/choices.go` (new) | The check of the value, the lookup of a place, the anchors |
| `internal/taskfile/check.go`, `values.go`, `items.go`, `kinds.go` | One call in `checkOutput`; the field name; `noneProblem`, which `dependentsProblem` calls too; the comment of `EmptyField` |
| `internal/taskfile/*_test.go`, `internal/resolve/*_test.go` | Section 7 |
| `internal/session/testdata/golden/` | `generated`: 13 files, the prompts, the templates and the manifests |
| `.agent-team/personas/process-steward.yaml`, `.agent-team/agent-team.lock` | Section 2.5; `agent-team lock` |
| `docs/30-team-workflow.md`, `docs/20-config-generator.md` | Section 2.6, the status lines, and `DESIGN CHOICES` in the row of `bad-value` in section 10.1 |
| `docs/90-decisions/` | ADR 0051, the index, and the status lines of ADR 0018, 0037 and 0043 |
| `docs/80-development/backlog/B-227.md` and the backlog index | Closed by the change |

The code reuses `splitItems`, `named`, `isNoneWord`, `namesNothing` and `Headings` of
the package, and `Set.Exact` of `internal/library`. `internal/library` does not import
`internal/taskfile`, so there is no cycle. The function `slug` of
`internal/tools/docs_test.go` makes anchors too. It is test code of another module that
cannot use this package, so it stays.

The searches ran on the start tip:

| Search | Hits | Change | Keep, with the reason |
|---|---|---|---|
| `design-quality` (the command of the brief) | 14 | `docs/30-team-workflow.md:1305` | 3 includes, 3 lines of tests and 1 of `.claude/rules/quality.md` name the file, which stays. `docs/20-config-generator.md:450` names who includes it. ADR 0018, ADR 0019 and a retired lesson are records. `B-227` has 2, and closes |
| `review-rubric` (the command of the brief) | 17 | `docs/30-team-workflow.md:1295` and `1300`, one bullet | The includes, the tests, `quality.md`, line 451 of the generator design and line 769 name the file. The ADRs and the lessons are records. `B-218` changes the file later. `B-227` closes |
| `report` template (the command of the brief) | 15 | `internal/resolve/tasktemplates_test.go:284-300` gets a case | `cmd/agent-team/main_test.go:321` and `internal/session/session_test.go:1039` look for the first missing field, `SUMMARY`. The other hits name the template |
| `B-227` (the command of the brief) | 4 | the item itself | `B-052`, `B-195` and `B-197` name the order of the tasks |
| `sh scripts/same-kind.sh 'bad-value\|empty-field'` | 15, without the plans | `docs/20-config-generator.md:2385`, `docs/30-team-workflow.md:620`, the comment in `kinds.go` | The tests and the ADRs use the tokens, which stay |
| `git grep -n 'does not call it'` | 1 | ADR 0043 gets a note in its status line | Its decision text does not change |

Characters that the change adds, from the golden files of the core team
(`DATA/prompt-size.txt`):

| Prompt | Before | Added |
|---|---|---|
| `lead` | 43231 | 0 |
| `developer` | 31952 | 1026 |
| `reviewer` | 31752 | 1587 |
| `adversarial-reviewer` | 35069 | 1587 |
| template `report` | 513 | 208 |
| templates `review` and `verdict` | 940 and 1404 | 100 each |

## 9. Design choices

In the form of the field, tried with the check on this plan:

```text
DESIGN CHOICES:
- the field, its place and its form, the lookup of a place, the note, the ranks, the list of the reviewers, the sentence of the steward; reason: docs/80-development/plans/2026-12-23-design-reasons-plan.md#9-design-choices
```

ADR 0051 takes this table.

| Choice | Why this one | The other way, and what fails with it |
|---|---|---|
| The rule is a point of the design quality standard | Three personas include it already, so one text reaches the author and both reviewers | A fragment of its own: three more includes, and each project persona needs a fourth. A protocol: it is a rule for a change, not a contract |
| A field, and not a section of the report | `task check` finds a missing field, and reads its value | A section: the command does not check the body of a file |
| A field in the core template, although it stops a project that replaces `report` | The owner decided it (DC-2) so that no report can leave the choices out. The build error names the field and the file, and the repair is one line. ADR 0050 rejected a field `RISKS` for this cost, because the brief had a field for risks already. No field of a report holds choices | A section that the template only suggests: a forgotten list looks like "no choice" |
| Only a report has the field | Only its writer changes files. A reviewer writes its list in its own text | The field in all three: the reviewers need their list before they compare, and a copy of the field of the report would pass |
| `; reason: <place>` in each item | A choice can hold a colon, and an address has one. The form is like `; must find: <place>` of `DEPENDENTS` | `<choice>: <place>`: the command cannot tell where the place starts. A table: a cell needs more marks, and a value of a field is a list today |
| One item can name more than one choice | 40 choices of one table are one line (section 4), so the readers go on reading | One item for each choice: 40 lines that name one place |
| The newest round has the choices of all rounds | `task check` reads only that round, so a place that moved is refused | Only the new choices: an old place stays wrong, and a reviewer has to read each round |
| `none` needs a cause | The writer has to look at the change once, and the reviewer can disagree with a cause | `none` alone: it is the fastest answer, and it looks like a checked one |
| A place is looked up in the worktrees | The place can be in a file that the change adds, and only the worktree has it | The main checkout: it lacks each new file. The commit: the command would have to run git |
| A path from the root, by its exact name | It is right in each folder where the command runs, and on a disk that ignores case (ADR 0043) | A relative link: a report is in no folder of the repository |
| An anchor is optional | A file of code or a short page needs none | A required anchor: a comment in a file has no heading |
| Anchors as GitHub makes them | The links of a page use them, so a writer can copy one | The text of the heading: it can hold `;` and `#`. A line number: it moves with each edit |
| An address is not opened, and only `https://` is one | The command uses no network, and a private ticket would fail. A plain address has no protection on its way | Open it: a slow site stops a hand-off |
| A note with no worktree, not a problem | An archive has none, and its reports are good | A problem: each archived report fails. Nothing: the lead believes that the places were looked up |
| The kinds `bad-value` and `empty-field` | They mean this already, for the other fields | A new kind: one more name for the same repair |
| The reviewers list the choices before they read the field | A list that they read first hides what it leaves out | Compare only: a choice that is missing in the report is found by luck |
| A place with no reason is P1 | The check cannot see it: 9 of 25 in the trial | Only a missing place is P1: a writer can name any file |
| A choice that only the report leaves out is P2 | The reason is there, so the next change is not misled | P1: a second round for one line of a report. No rank: the lists get worse |
| The steward gets one sentence | Its choices are lesson decisions, and a lesson file has the reason | The whole standard: about 3000 characters about code that it does not write |
| "Do not invent one" | A member that does not know why the owner chose a thing writes a likely story, and it then looks like a fact | No sentence: the field pushes a member to fill it |

## 10. The steps

Each step has its failing tests first.

1. C4, C5 and C11: the field in the template.
2. The refactoring of the word for none. Then C6 to C10: the check, with sections 2.6
   and 10.1 of the docs, in the same commit.
3. C1, C2, C3 and C13: the texts, the golden files and the lock file.
4. ADR 0051 with its index row and notes, and the close of `B-227`.
5. The mutants, `/simplify`, then `make check`.

At step 2, the own report of the task gets the field. The team uses the new template
only after its restart, so until then the lead checks that report with the build of the
branch.

## 11. Questions for the owner

- **Q1.** DC-1 says that a bug fix is no design choice, and that a new limit or default
  is one. Which one wins for a bug fix that adds a time limit of 30 seconds? DC-1 can be
  read both ways. My proposal: the thing wins. The rule then says "a bug fix that adds,
  moves or removes none of these" in place of "a bug fix". The other answer keeps the
  words of section 2.1, and such a limit can land with no reason. The cost of the
  proposal is one more item in the report of some fixes.

No other question. The rank P2 for a choice that only the report leaves out, and the
sentence of the steward, are rulings of this plan that the lead can change.

## Self-check

- **Each rule has one home.** The table of section 2. Only `design-quality.md` holds the
  list of DC-1. C2 tests that the rubric does not. Section 2.5 names a place for lesson
  decisions and no trigger.
- **Each task has a criterion and a test that fails first.** T1: C1 and C12. T2: C4 to
  C11 and C13. T3: C2 and C3. T4: C14, which is docs only.
- **Each count is computed.** 54 values with 16, 38, 4, 25 and 25: `grep -c` on
  `DATA/values.txt`. 25 items with 16 and 9: `DATA/trial.py`. 40 choices: the rows of the
  table of ADR 0050, by `awk`. 637, 2314, 3 and 340: `DATA/anchors_proto.py`. The
  characters: `wc -m` on the golden files. The hits: the commands of section 8.
- **Each changed file and its dependents are listed.** Section 8.
- **The texts pass the checks of the core.** With the texts in the clone,
  `go test ./internal/resolve` passes, with `TestCoreLibraryIsGeneral` in it. I read the
  texts for a project with no design records and no `docs/`: the rule names the README or
  a comment for it, and a path to any file passes the check.
- **Open questions that only the owner can answer:** Q1 of section 11.
