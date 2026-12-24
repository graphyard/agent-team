# Plan: a recorded reason for each design choice

Date: 2026-12-23. Branch: `task/2026-12-23-design-reasons`. The item is `B-227`.

The scripts of the plan and their outputs are in `outputs/data-developer/` of the task
folder, called `DATA` here. A throwaway form of the check ran in a scratch clone. The
change is written again, after its failing tests.

Design pages: [team workflow](../../30-team-workflow.md) (sections 5.1 and 7),
[configuration generator](../../20-config-generator.md) (sections 7, 7.3, 7.8 and 10.1).

## 1. Goal and limits

Each design choice of a change has a recorded reason. A member lists its choices in its
report, `agent-team task check` looks for the file of each place, and each reviewer makes
a list of its own first.

Out of scope: a repair of old choices (`B-232`), `B-218`, `B-197` and `B-212`.

| Decision of the owner | Where this plan has it |
|---|---|
| DC-1, the trigger | Section 2.1 |
| DC-2, the home, the field, the check and the list of the reviewers | Sections 2.1 to 2.4 and 3 |
| DC-3, the ranks | Section 2.3 |
| DC-4, an ADR and no trial | Section 2.7 |
| Q1: a bug fix that adds, changes, moves or removes a listed thing needs a reason | Section 2.1 |
| OQ1: a change of a value counts | Section 2.1, "adds, changes, moves or removes" |
| OQ2: the user was asked and gave no reason: recorded with the date, and P2 | Sections 2.1 and 2.3 |
| V1-3: the check looks only for the file | Sections 2.6 and 3 |
| A change of a file means its name, its place or its form, not each edit of its content | Section 2.1 |
| A finding about a missing reason, and an author that does not know a reason, propose one with its basis (2026-12-24) | Sections 2.1 and 2.3 |
| Why private code names, tests and recorded patterns are no design choice (2026-12-24) | Section 9 |
| Why there is no trial (2026-12-24) | Section 9 |

## 2. The texts, word for word

| Subject | Its one home |
|---|---|
| What a design choice is, what a reason says, and where it stands | `library/fragments/recorded-reasons.md` |
| The ranks, and the list that a reviewer makes first | `library/fragments/review-rubric.md` |
| The field that a member fills | `library/task-templates/report.md` |
| The grammar of the field, and what the check does | Section 5.1 of the team workflow |
| Why the rule has this form | ADR 0051 |

### 2.1 The rule

The new fragment `library/fragments/recorded-reasons.md`:

```text
**Recorded reasons.** Each design choice of a change has a recorded reason. A
change that adds, changes, moves or removes one of these is a design choice: a
folder or a file that the program or a member reads or writes; a setting, a
flag, a field, a format, a default or a limit; a dependency; a permission or a
boundary; a rule for members. So is each case where another reasonable way was
rejected. A change of a file means its name, its place or its form, not each edit
of its content. These are no design choice: private code names, tests, and the use
of a pattern whose reason is recorded. A bug fix is no design choice only when it
adds, changes, moves or removes none of the things of that list.

The reason says what problem the choice solves, or what fails with the obvious
other way. "The user chose it" alone is no reason. If you do not know the
reason, ask for it, in a report, a review or a verdict: propose a reason with its
basis, for example a record, the code or a probe, or say that you found no basis.
The one who made the choice confirms or corrects it, and only then does it go
into the record. Until then, a report has the place `open`. Do not write a
proposal as a fact. When the user was asked and gave no reason, the record says
so, with the date.

The reason stands in a design record (for example an ADR) or a design page, and
the page that describes the thing links to it. In a project with neither, it
stands in the text that describes the thing, for example a README or a comment.
In a round that writes only a plan, it stands in the plan.
```

`library/fragments/design-quality.md` includes it at its end, after "Slop:". So the
`developer`, the `reviewer` and the `adversarial-reviewer` get it one time.

### 2.2 The field

A new last field line of `library/task-templates/report.md`, after `DONE WHEN`, on one
line:

```text
DESIGN CHOICES: <the design choices of all your rounds in this task, as items "- <choices>; reason: <place>", or "none: <cause>"; a place is the path of a file from the root of its repository, with an optional #<heading>, an https:// address, or open when you ask for the reason in OPEN>
```

### 2.3 The ranks

A new paragraph of `library/fragments/review-rubric.md`, before "Red run:":

```text
Design choices: before you read the field `DESIGN CHOICES` of a report, list the
design choices of the work under review yourself, by "Recorded reasons" of the
design quality standard. Take them from the diff, or from the plan in a review of
a plan. Then compare your list with the report, and open the place of each reason:
the command sees only that its file exists. A choice of the change with no
recorded reason is P1, also when the report names a place that gives none. A
choice from before the change with no recorded reason is P2. A choice is P2 too
when its record says that the user was asked for the reason and gave none. A
recorded reason is P2 when the page that describes the thing neither holds it nor
links to it. A choice with a recorded reason that the report leaves out is P2. An
item that names no choice, such as "all", leaves out each of its choices. A
finding about a missing reason has the proposal that "Recorded reasons" asks for.
```

### 2.4 The review and the verdict

One sentence, as a paragraph of its own. It is the first one under `## Findings` in
`library/task-templates/review.md`, and under `## Facts` in
`library/task-templates/verdict.md`:

```text
List first each design choice of the diff with the place of its reason, as the review rubric says.
```

### 2.5 Members with no design quality standard

- The process steward of this project writes a report. Its prompt,
  `.agent-team/personas/process-steward.yaml`, includes `core:fragments/recorded-reasons.md`
  after its other fragments, and gets this sentence at the end of step 6:

  ```text
  In the field `DESIGN CHOICES`, the place of the reason of a lesson decision is
  the lesson file.
  ```

- `README.md` tells a project to do the same, after the example of a reviewer persona:

  ```text
  A persona that writes a report, a review or a verdict lists design choices. When it
  does not extend a core persona with that rule, include the rule too:
  `{{include "core:fragments/recorded-reasons.md"}}`. For a reviewer, include
  `core:fragments/design-quality.md`, which holds that rule, and
  `core:fragments/review-rubric.md`, which ranks a finding.
  ```

### 2.6 Section 5.1 of the team workflow

The table of the output files gets `DESIGN CHOICES` in the row `report`, in place of
`none`. After "The brief of an output file", section 5.1 gets this text:

```text
**DESIGN CHOICES.** Only a report has this field, because only a member that changes
files writes a report. The fragment `recorded-reasons` (section 7) says what a design
choice is. The value has one of two forms:

- `none: <cause>`, for a member with no design choice. The words for none are those
  of `DEPENDENTS`. No list and no `; reason:` comes with it.
- A list with one item `- <choices>; reason: <place>` for each place. One item can name
  more than one choice, and it has one place. Each list mark starts an item, also an
  indented one, and the lines of an item are read as one text.

A place is one of these:

- The path of a file from the root of a repository of the task. After the path, it can
  have `#` and a text with no blank, for example the anchor of a heading. `task check`
  looks for the file by its [exact name](20-config-generator.md#7-inputs) in each
  folder of `worktrees/`, and one worktree that has it is enough. It follows a link in
  this path, and a link in place of `worktrees/` itself, because git makes real worktrees
  behind it. A link in place of one worktree is no worktree. It does not read the text
  after `#`, so a wrong heading passes. A path that holds a `#` itself is not found.
- An `https://` address. `task check` does not open it.
- `open`, for a reason that the member asks for in the field `OPEN`. It does not go with
  `VERDICT: done`.

When the task folder has no worktree, as in an archive, or its `worktrees/` does not
list, `task check` looks for no file and prints a note. A problem is `empty-field` for a
word for none with no cause, and `bad-value` for each other one. The newest round has the
choices of all rounds of the member, because `task check` reads no other round. The
command cannot see if a place gives a reason: the reviewers open it
(`fragments/review-rubric.md`).
[ADR 0051](90-decisions/0051-recorded-design-reasons.md) has the reasons, and the values
that pass and are wrong.
```

These sentences change too, because the change makes them false:

| Place | New text |
|---|---|
| `docs/30-team-workflow.md`, `DEPENDENTS` | "Each other field of a brief needs only text that is not empty and is not the placeholder", in place of "Another field needs only text ..." |
| `docs/20-config-generator.md`, section 10.1 | "It checks the files of no other folder. For a path in `DESIGN CHOICES` it looks in `worktrees/`: it follows a link in the path of the file, and a link in place of `worktrees/` itself. A link in place of one worktree is no worktree", in place of "It reads no other folder" |
| The comment of `scan` in `internal/taskfile/check.go` | "It lists no other folder, and it follows no link" |
| Section 7 of the generator design | A path in the field `DESIGN CHOICES` is a name that the exact rule covers, and its root is the worktree. A folder of it that does not list counts as a missing one |
| Section 7.3 of the generator design, and section 7 of the team workflow | The standard includes the fragment `recorded-reasons`. The rubric "also ranks a design choice with no recorded reason" |

### 2.7 ADR 0051

`docs/90-decisions/0051-recorded-design-reasons.md`:

```text
# ADR 0051: A recorded reason for each design choice

- Status: Accepted
- Date: 2026-12-23
- Amends: [ADR 0018](0018-review-rules-in-core.md) (the rubric ranks a design choice
  with no recorded reason, and the design quality standard asks for the reason),
  [ADR 0037](0037-task-file-templates.md) (a report has the field `DESIGN CHOICES`),
  [ADR 0043](0043-exact-file-names.md) (`task check` calls `Set.Exact` for a path in
  that field)

## Decision

<the decisions of the owner of section 1, one item for each, with its date>

### The choices

<the table of section 9 of the plan>

### What the check misses

<the list "What passes with no message" of section 3 of the plan>

### Upgrade of a project

1. Run `agent-team lock`, as for each new core.
2. A project that replaces the template `report` gets a build error that names the field
   and the core file. Copy the field line of the core template, after `DONE WHEN`.
3. A persona of the project that writes a report, a review or a verdict and extends no
   core persona with the rule includes the fragment (README, "Protocols").
4. A report that is open at the upgrade gets `missing-field`, with the form of the field.
   Its member adds the field to its newest round.

## Rejected alternatives

The third column of "The choices" has each one, with what fails.

## Rationale

Some choices had a reason that nobody could find, for example the limit of 2 verdicts
`no merge`. A later change then cannot know if it may change them. In four finished
tasks, 9 of 25 listed places gave no reason. A command sees only that a file exists, so
the reviewers have to read it.

## Related

- [Team workflow](../30-team-workflow.md): sections 5.1 and 7.
- [Configuration generator design](../20-config-generator.md): sections 7, 7.3 and 10.1.
- [Plan of this change](../80-development/plans/2026-12-23-design-reasons-plan.md).
```

## 3. The grammar of the field

`docs/a.md` exists, and `docs/gone.md` does not. A message about the value starts with
`DESIGN CHOICES`, and a message about an item with `DESIGN CHOICES: item <n>`. FORM is
`write "- <choices>; reason: <place>" for each place, or "none: <cause>"`. PLACE is
`write the path of a file from the root of a repository of the task, with an optional #<heading>, an https:// address, or open`.

| Value | Result | Message |
|---|---|---|
| no field | `missing-field` | `lacks the field DESIGN CHOICES: FORM` |
| empty | `empty-field` | `the field DESIGN CHOICES has no value: FORM` |
| the text of the template | `unfilled-field` | `the field DESIGN CHOICES still has the text of the template: FORM` |
| `none`, `None.`, `- none`, `n/a` | `empty-field` | `is only a word for none: FORM` |
| `none:`, `none: none` | `empty-field` | `gives no reason after the word for none: FORM` |
| `none: <cause>` as it stands | `bad-value` | `still has the text of the form: FORM` |
| `none: a bug fix only`, also as one list item, on two lines, or with a second paragraph | passes | |
| `none: see the list`, then an item with `-`, `*` or `1.`, also an indented one | `bad-value` | `has a list or a reason after the word for none: FORM` |
| `none: see below; reason: docs/gone.md` | `bad-value` | the same |
| `no choice was made`, `none, a bug fix only`, or a paragraph before or after a list | `bad-value` | `: "<its first line>" is no item of a list: FORM` |
| `- the flag; reason: docs/a.md`, also with `*`, `1.` or an indent, with the place in backticks, with `Reason:`, or on two lines | passes | |
| two items with one place; one item with two choices | passes | |
| `- the flag: docs/a.md`, or a nested list below `- the flag` | `bad-value` | `has no "; reason: <place>": FORM` |
| `- the flag; reason: docs/gone.md; reason: docs/a.md`, also with a second choice between them | `bad-value` | `has more than one "; reason:": FORM` |
| `- ; reason: docs/a.md`, `- none; reason: docs/a.md` | `bad-value` | `names no choice: FORM` |
| `- <choices>; reason: docs/a.md` | `bad-value` | `still has the text of the form: FORM` |
| place `docs/gone.md`, `Docs/a.md`, a folder, a dead link, `docs/a.md:12`, `docs/a.md.`, `[a](docs/a.md)`, `T-12`, `the user chose it`, `none`, `docs/gone.md#x` | `bad-value` | `: the place "..." is no file in a worktree of the task: PLACE` |
| place empty, `/etc/hosts`, `../x.md`, `./docs/a.md`, `#x`, `http://example.com` | `bad-value` | `: the place "..." is no path from the root of a repository: PLACE` |
| place `docs/a.md#the choices` | `bad-value` | `: the place "..." has a blank after the "#": PLACE` |
| place `docs/a.md#any-text`, `main.go#L3`, `docs/a.md#` | passes | |
| place `https://example.com/t/1` | passes | |
| place `https://`, or an address with a blank | `bad-value` | `: the place "..." is no address: PLACE` |
| place `open` or `OPEN`, and `VERDICT` is `blocked`, `needs-decision` or `failed` | passes | |
| place `open`, and `VERDICT: done` | `bad-value` | `: the place "open" does not go with VERDICT done: write the place of the reason, or report needs-decision and ask for it in OPEN` |
| a path, and no worktree | passes with a note | `worktrees/ has no worktree that can be read, so no path in DESIGN CHOICES was looked up` |

A form problem is found with no worktree too.

**What passes with no message:**

- A place that exists and gives no reason. The trial has 9 of them.
- A choice that the list leaves out, and an item that names no choice, such as
  `- all; reason: docs/a.md` or `- ?; reason: docs/a.md`.
- A wrong or weak `none: <cause>`, for example `none: the user chose it` or `none: todo`.
- A heading that does not exist, and each other text after `#`.
- An address that does not exist.
- A file that is in the worktree and in no commit, that git ignores, or that is empty,
  and a link to a file outside the worktree.
- A path that exists in another repository of the task than the one that the writer means.
- `open` with no question about the reason in `OPEN`. For `blocked` and
  `needs-decision`, `open-fit` refuses an `OPEN` that is only a word for none.
- An old place in an earlier round. The newest round has each choice, so it counts.

The reviewers find the first four: they make the list from the diff and open each place.

## 4. The trial on real reports

`DATA/trial.py` put the field into the last round of four archived reports
(`DATA/trial.txt`). I made the lists from the diffs, by DC-1. "Gives a reason" is my
reading, and a reader can judge a case in another way.

| Report | Items | The place gives a reason | It gives none |
|---|---|---|---|
| `2026-12-22-hybrid-ci`, `report-developer-2.md` | 5 | 2 in ADR 0048 | 3 in ADR 0048: the weekly run on Linux; the limit of 20 minutes; the new direct dependency |
| `2026-12-22-subfolders`, `report-developer.md` | 8 | 6 in ADR 0047 | 2 in ADR 0047: `task-read` leaves out a data folder; the archive of each file type |
| `2026-12-23-backport-g4a`, `report-developer.md` | 11 | 7 in ADR 0049 | 4 in ADR 0049: the limit of 2; the five states; the archive of the register; own findings first |
| `2026-12-23-backport-g4b`, `report-developer.md` | 1, for 40 choices | 1: "The choices" of ADR 0050 | 0 |

In the first trial, the item of G4b was `the 40 choices of the table`. It names no
choice, so by section 2.3 a reviewer counts each of the 40 as left out. With the 40 names
it is one item of about 2350 characters.

What the check prints for each of the four, and for the last report of the process
steward (`2026-12-23-improve-step-6`) with a lesson file as the place:

| Run | Output |
|---|---|
| the report as it is | `missing-field`, with the form |
| with the field, and the tree of its last commit as the worktree | 0 problems, also for the 9 places with no reason |
| with the field, and no worktree | the note, 0 problems |
| control: one more item, `docs/90-decisions/0099-invented.md#rationale` | 1 problem `bad-value`, "is no file in a worktree of the task" |

The check alone would have stopped none of the 9, so top risk 1 is the work of the
reviewers.

## 5. The events

"No rule" means that the text says nothing about the event.

| Event | The fragment `recorded-reasons` | The field of the report | The rubric | Templates `review` and `verdict` |
|---|---|---|---|---|
| A new change | "Each design choice of a change has a recorded reason" | "the design choices of all your rounds in this task" | "A choice of the change with no recorded reason is P1" | no rule |
| A change of a value, also in a bug fix | "adds, changes, moves or removes" | the same | the same | no rule |
| A fix round | the first sentence | "of all your rounds in this task" | the same | no rule |
| A plan round | "In a round that writes only a plan, it stands in the plan" | "the path of a file": the plan | "or from the plan in a review of a plan" | no rule |
| The reason is not known | "propose a reason with its basis", and "Until then, a report has the place `open`" | "or open when you ask for the reason in OPEN" | "A choice of the change with no recorded reason is P1" | no rule |
| The user was asked and gave none | "the record says so, with the date" | the path of that record | "A choice is P2 too when its record says that the user was asked for the reason and gave none" | no rule |
| A reviewer finds no reason | "ask for it, in a report, a review or a verdict: propose a reason with its basis" | no rule | "A finding about a missing reason has the proposal that "Recorded reasons" asks for" | no rule |
| The link is missing | "the page that describes the thing links to it" | no rule | "A recorded reason is P2 when the page that describes the thing neither holds it nor links to it" | no rule |
| A review or a verdict | no rule | no rule | "list the design choices of the work under review yourself" | "List first each design choice of the diff with the place of its reason, as the review rubric says." |
| A member with no standard | its prompt includes the fragment (section 2.5) | the same as for a new change | the prompt of a reviewer includes the rubric (section 2.5) | "as the review rubric says" |
| A task with no change | no rule: there is no change | "`none: <cause>`" | "Take them from the diff": it has none | the list is empty |

No row has two different answers. In a review of a plan, the templates say "the diff",
and the diff of such a round is the plan.

## 6. The edge cases

The test IDs are those of section 7.

| Edge case | Answer | Test |
|---|---|---|
| A report of a member that is no developer | The template has the field, and section 2.5 gives the member the rule | C13 |
| A report with no design choice | One line, `none: <cause>` | C6 |
| A plan round | The place is a section of the plan. When the code comes, the newest round names the design record | C1 |
| A round of fixes | The newest round has the choices of all rounds | C9 |
| A choice of the lead or the owner | The author of the change lists it and records the reason. When it is not known, the place is `open`. When the user gives none, the record says so | C1, C8 |
| A project with no design records | The reason stands in the text that describes the thing, and a path to any file passes | C1, C6 |
| A page with an anchor | The check looks for the file only | C6 |
| A file of another repository, or a ticket | An `https://` address | C6 |
| A report that is open at the upgrade | `missing-field` gives the form, only for the newest round | C5 |
| `B-218` | It adds other lines to the same templates and the rubric | none: no shared rule |
| The list of P1 faults in the rubric | It stays. The new paragraph has the ranks of this rule | C2 |
| `workflow.md` and `docs.md` in `.claude/rules/` | They stay. They say when an ADR is needed and its form. A choice that needs no ADR has its reason on a design page | none: no change |
| A project with its own `report.md` | The build names the missing field and the core file. ADR 0051 has the repair | C11 |
| Two repositories in one task | One worktree that has the file is enough | C7 |
| A place in a file that the same change adds | The check reads the worktree, so it finds the file | C6 |
| A place that moves in a later round | The newest round has all choices, so an old path in it is refused | C9 |
| The same reason for two choices | One item for both, or two items with one place | C6 |
| A choice that the change removes | The removal is a choice, and its reason is in the record that removes it. A choice that a later round takes back leaves the list | C1 |
| A report of the steward | The place is the lesson file | C13 |

## 7. The criteria, the tests and the mutants

Each test runs before its code and fails, except where the table says so.

| ID | For | Criterion | Test | It fails first because | Mutant |
|---|---|---|---|---|---|
| C1 | T1 | Each sentence of the rule is once in the prompts of `developer`, `reviewer` and `adversarial-reviewer`, and not in the prompt of `lead` | new `TestRecordedReasons` (`internal/resolve`) | no prompt has the rule | remove one sentence, one for each |
| C2 | T3 | Each sentence of the rubric paragraph is once in the prompt of each reviewer, and the rubric does not hold the list of DC-1 | new `TestRubricDesignChoices` | no prompt has it | remove one sentence, one for each; put the list in the rubric |
| C3 | T3 | The sentence is the first text under `## Findings` of `review` and `## Facts` of `verdict` | new `TestListsChoicesFirst` (`internal/taskfile`) | no template has it | remove it from one template, one for each |
| C4 | T2 | Only `report` has the field, as its last one | `TestOutputTemplatesHeader` | the template lacks it | add the field to `review` |
| C5 | T2 | A report with no field, an empty one and one with the text of the template get the whole message with the form, also when an older round has the field | new `TestDesignChoicesField` | the messages have no form | no form in one message, one for each |
| C6 | T2 | Each value of section 3 has its result and its whole message | new `TestDesignChoicesValues` | each refused value passes | one for each condition of the check |
| C7 | T2 | No `worktrees/`, an empty one, or one that is a file: the form is checked, with one note. Two worktrees: the first, the second or none has the file | new `TestDesignChoicesWorktrees` | there is no note | no note; a refusal in place of the note; read only the first worktree |
| C8 | T2 | The place `open` with each value of `VERDICT` | new `TestDesignChoicesOpen` | `done` passes | drop the condition on `done` |
| C9 | T2 | A bad place in an older round passes, and one in the newest round is refused | new `TestDesignChoicesRounds` | the newest round passes | read the first round |
| C11 | T2 | A project template with no such field gives `TaskTemplateFieldsMissing` with the field and the core file | a new case of `TestTaskTemplateFieldsError` | `dropLine` stops: the core template has no such line | remove the field line from the core template |
| C12 | T1 | The texts hold in each project | `TestCoreLibraryIsGeneral` and `TestCorePromptsForbidOnly`, no new case | they pass before and after | none: no test changes |
| C13 | T1 | The steward prompt has the rule once and the sentence of section 2.5 | new marks of the steward in `TestProjectPatchesBuild` | the prompt lacks both | remove the sentence; remove the include |
| C14 | T4 | ADR 0051, its row in the index, and the notes in ADR 0018, 0037, 0043 and 0047 | docs only. The docs checks of `internal/tools` pass | docs only | none |

The tests that exist and change with the template: `TestOutputTemplatesHeader`,
`TestCheckHeader` (7 fields become 8) and `TestCheckQuotedOutputHints` (4 missing fields
become 5). The helper `output` gives the field the value `none: a bug fix only`. The
counts of `TestFragmentsAreIncluded`, `TestPromptTemplateNamesExist`, `TestSharedPhrases`
and `TestCoreLibraryIsGeneral` go up for the new fragment, and the count of
`TestProjectPatchesBuild` for the new marks of the steward. `TestPagesListTaskFiles` gets the new sentence of section 10.1.

The move of the word for none into a function of its own is a refactoring.
`TestCheckDependents` covers it, before and after.

## 8. The files and the dependents

| File | Change |
|---|---|
| `library/fragments/recorded-reasons.md` (new), `design-quality.md`, `review-rubric.md` | Sections 2.1 and 2.3 |
| `library/task-templates/report.md`, `review.md`, `verdict.md` | Sections 2.2 and 2.4 |
| `internal/taskfile/choices.go` (new) | The check of the value and the lookup of a file |
| `internal/taskfile/check.go`, `values.go`, `items.go`, `kinds.go` | One call in `checkOutput`; the field name; the form in three messages; `noneProblem`, which takes the place of `dependentsProblem` and which `checkDependents` calls too; the comments |
| `internal/taskfile/*_test.go`, `internal/resolve/*_test.go` | Section 7 |
| `internal/session/testdata/golden/` | `generated` |
| `.agent-team/personas/process-steward.yaml`, `.agent-team/agent-team.lock` | Section 2.5; `agent-team lock` |
| `README.md` | Section 2.5 |
| `docs/30-team-workflow.md`, `docs/20-config-generator.md` | Section 2.6, the status lines, and `DESIGN CHOICES` in the rows of the kinds in section 10.1 |
| `docs/90-decisions/` | ADR 0051, the index, and the status lines of ADR 0018, 0037, 0043 and 0047 |
| `docs/80-development/backlog/`, `docs/80-development/40-backlog.md` | `B-227` moves to `done/` |

The code reuses `textItems`, `isNoneWord` and `noneProblem` of the package,
`fs.ValidPath` of the standard library, and `Set.Exact` of `internal/library`, which does
not import `internal/taskfile`.

The searches of the first brief ran on `d47aa877`, and the others on `79f76c06`:

| Search | Hits | Change | Keep, with the reason |
|---|---|---|---|
| `design-quality` (the command of the brief) | 14 | `docs/30-team-workflow.md:1305`, `docs/20-config-generator.md:450` | 3 includes, 3 lines of tests and 1 of `.claude/rules/quality.md` name the file, which stays. ADR 0018, ADR 0019 and a retired lesson are records. `B-227` closes |
| `review-rubric` (the command of the brief) | 17 | `docs/30-team-workflow.md:1295` and `1300`, one bullet | The includes, the tests, `quality.md`, line 451 of the generator design and line 769 name the file. The ADRs and the lessons are records. `B-218` changes the file later. `B-227` closes |
| `report` template (the command of the brief) | 15 | `internal/resolve/tasktemplates_test.go:284-300` gets a case | `cmd/agent-team/main_test.go:321` and `internal/session/session_test.go:1039` look for the first missing field, `SUMMARY`. The other hits name the template |
| `B-227` (the command of the brief) | 4 | the item itself | `B-052`, `B-195` and `B-197` name the order of the tasks |
| `Another field needs only text`, `It reads no other folder`, `does not call it` | 5 | `docs/30-team-workflow.md`, `docs/20-config-generator.md`, `check.go:186`, `pages_test.go:23` | ADR 0043 gets only a note in its status line |
| `red-run\.md` | 10 | `docs/20-config-generator.md:454` gets the new fragment next to it | The others name the red run rule |
| `wantCore` in `internal/resolve` | 6 | 3 of `fragmentorphans_test.go`: the count and its comment | 3 of `coretools_test.go` are another variable |
| `sh scripts/same-kind.sh 'bad-value\|empty-field'` | 15, without the plans | `docs/20-config-generator.md:2385`, `docs/30-team-workflow.md:620`, the comment in `kinds.go` | The tests and the ADRs use the tokens, which stay |

The report has the size of each prompt before and after.

## 9. Design choices

ADR 0051 takes this table. The report names each choice, with the ADR as its place.

| Choice | Why this one | The other way, and what fails with it |
|---|---|---|
| The rule is a fragment of its own, and the design quality standard includes it | The three core personas get it through the standard with no new include, and the steward or a persona of a project can take the rule alone | A point only in the standard: a member that writes a report and no code gets the field with no definition, or about 2000 characters on code |
| The word "changes" in the trigger | A limit that goes from 2 to 3 needs a reason as much as a new one | "adds, moves or removes": a new value of a default lands with no reason |
| An edit of the content of a file is no change of that file | The lists stay short enough to read. An edit of a rule, a setting, a default or a limit still counts, because the list names them | Each edit of a docs page or a prompt needs a reason: nobody reads the lists |
| A bug fix counts when it touches a listed thing | A limit that a fix adds is as hard to understand later as another one | Each bug fix is left out: a time limit lands with no reason |
| A field, and not a section of the report | `task check` finds a missing field, and reads its value | A section: the command does not check the body of a file |
| A field in the core template, although it stops a project that replaces `report` | No report can leave the choices out. The build error names the field and the file, and the repair is one line. ADR 0050 rejected a field `RISKS` for this cost, because the brief had a field for risks already. No field of a report holds choices | A section that the template only suggests: a forgotten list looks like "no choice" |
| Only a report has the field | Only its writer changes files. A reviewer writes its list in its own text | The field in all three: a copy of the field of the report would pass as the list of the reviewer |
| A label before the place in each item, `reason:` after a semicolon | A choice can hold a colon, and an address has one. The form is like `; must find: <place>` of `DEPENDENTS` | `<choice>: <place>`: the command cannot tell where the place starts |
| One item can name more than one choice, and has one place | Choices with one reason are one line, so the lists stay short | One item for each choice: 40 lines that name one place. More than one place in an item: the command looks up the last one, and a missing file before it passes |
| Each list mark starts an item | A nested list is a normal way to write, and each place in it is looked up | Only `-` in the first column: a missing file in a nested item passes |
| The newest round has the choices of all rounds | `task check` reads only that round, so a file that moved is refused | Only the new choices: a reviewer has to read each round |
| `none` needs a cause, and no list comes with it | The writer has to look at the change once, and the reviewer can disagree with a cause. A list after it is a second answer | `none` alone: it is the fastest answer, and it looks like a checked one |
| The place `open`, not with `VERDICT: done` | A member that does not know the reason has a true value, so it does not name a page that gives none | No such place: the member leaves the choice out or invents a place. `open` with `done`: a change lands with no reason. A check of the field `OPEN` too: the lead reads that field anyway |
| A place is looked up in the worktrees | The file can be new in the change, and only the worktree has it | The main checkout: it lacks each new file. The commit: the command would have to run git |
| A path from the root, by its exact name | It is right in each folder where the command runs, and on a disk that ignores case (ADR 0043) | A relative link: a report is in no folder of the repository |
| The text after `#` is not read | The reviewers open each place, and see a wrong heading | A lookup of the heading: a simple reader refused 6 of 9 real anchors in a probe, and 305 of 1757 pages of other projects have a heading that such a reader can get wrong |
| An address is not opened, and only `https://` is one | The command uses no network, and a private ticket would fail. A plain address has no protection on its way | Open it: a slow site stops a hand-off |
| A note with no worktree, not a problem | An archive has none, and its reports are good | A problem: each archived report fails. Nothing: the lead believes that the files were looked up |
| The kinds `bad-value` and `empty-field` | They mean this already, for the other fields | A new kind: one more name for the same repair |
| Each message has the form that is right | A report from before the upgrade has a template with no such field, and its message is all that its writer gets | Only the name of the field: the writer finds the form with a second, wrong try |
| The reviewers list the choices before they read the field | A list that they read first hides what it leaves out | Compare only: a choice that is missing in the report is found by luck |
| A place with no reason is P1 | The check cannot see it: 9 of 25 in the trial | Only a missing place is P1: a writer can name any file |
| A choice for which the user gave no reason is P2 | The next change sees that nobody knows a reason, and no work of a member can add one | P1: the change can never land. No record: the next member asks again |
| A missing link, and a choice that only the report leaves out, are P2 | The reason is there, so the next change is not misled | P1: a new round for one line. No rank: the links and the lists get worse |
| "Do not write a proposal as a fact" | A member that does not know why the user chose a thing can write a likely story, and it then looks like a fact. A proposal says what it is and has its basis, and it goes into no record before the one who made the choice confirms it | No sentence: the field pushes a member to fill it. "Do not invent one" alone: a member then proposes nothing |
| A reviewer that finds no reason, and an author that does not know one, propose it with its basis | The user answers with one word, and does not have to write a reason from nothing. An author often knows more than a reviewer | Only the gap is named: the user has to write each reason from nothing. Only reviewers propose: what the author knows is lost |
| Private code names, tests and the use of a recorded pattern are no design choice | A later change can see without a record if it may change them: nothing outside the code depends on a private name, a test shows what it checks, and the reason of a pattern is recorded already. The lists also stay short enough to read | Each of them is listed: the new check of this change and its tests alone add about 30 names, and the choices that matter are hard to find between them. A second reason for a pattern gives one fact two homes |
| No trial before the core | Every project needs the rule: choices that nobody can explain later exist in each project that uses agent-team, and do not depend on how this repository works | A trial here first: it only delays the rule |
| In a project with neither a design record nor a design page, the reason stands in the text that describes the thing | The core library serves each project, also one with no design records and no `docs/` folder | Only a design record or a design page: a member of such a project has no place to name |
| In a round that writes only a plan, the reason stands in the plan | The choice is in the plan, and not yet in a page or in the code. When the code comes, the newest round names the design record | Only a design record: it does not exist yet in that round |
| A blank after `#` is refused, although the text there is not read | It is most often the start of prose or of a second place, and nobody looks up a second place | It passes: in `docs/a.md#x, docs/gone.md`, the missing file is not seen |
| For the process steward of this repository, the place is the lesson file | Its choices are lesson decisions, and a lesson file has the reason | The whole design quality standard in its prompt, with no such sentence: about 2000 characters on code that it does not write |
| A folder that does not list counts as "no file" | The message names the place, and one worktree that cannot be read does not stop the check | An error, as ADR 0043 has it for a library: the command stops at the first such folder |
| Only a whole word for none, or the text of the form, is no choice | A true choice can start with such a word, for example "none, the rule is new" | Each choice that starts with a word for none is refused: a good report fails |
| The lookup follows a link, also out of the worktree | A page can be a link in the repository, and it is then a right place for its reader. The lookup asks only if the file exists, so it shows nothing of a target outside. | A link is refused: a report that names such a page fails, although a reader can open it |
| One worktree that has the file is enough, and the item does not name its repository | Almost each task has one repository, so the name would be one more part in each item that says nothing. | Each item names its repository: the form gets longer for each report. The cost of this choice: with two repositories, a file that exists only in the wrong one passes |
| The field is the last one, after `DONE WHEN` | A new field at the end moves no field that the members know, and a project that replaces the template adds one line at the end. | A place between two other fields: the fields after it move, and the project has to find the place of the line. Such a position would work too |
| A link in place of a worktree is no worktree | The lead makes each worktree of a task with `git worktree add`, which makes a real folder. So a link there is not a worktree of the task | A link is followed: a file in another folder, for example an old checkout, passes as a place |
| `open` is a fixed word: it counts in any case, and a file with this name at the root is no place | The words for none in this field count in any case too, and the word has one meaning | Only `open`: `Open` is looked up as a file, and the message names a missing file. A file with this name is a place: the command cannot tell the two apart |
| A link in place of `worktrees/` itself is followed | `git worktree add` makes a real worktree through such a link, so the folder can be on another disk, for example a larger one. A link in place of one worktree is another case: there the link stands for the worktree itself | The link counts as no worktree: the command looks for no file, although the worktrees are there. The cost of this choice: a link to a folder with old checkouts passes too |
| The path ends at the first `#`, so a file with a `#` in its name is no place | An address on the web has the same rule, so `docs/a.md#heading` reads as each writer expects. A page with a `#` in its name is rare | The longest path that exists: a wrong path and a wrong heading give the same message |
| The label `reason:` counts in any case, and a place can stand in backticks | A writer puts a path in backticks by habit, and starts a word with a capital. Neither one can hide a wrong place | Only the exact form: a good report fails for its form |
| A folder is no place | A reason is a text, and a reviewer opens the place to read it. A folder does not say which of its files has the reason | A folder counts: `docs/90-decisions` passes for each choice |

## 10. The steps

Each commit passes `go test ./internal/taskfile ./internal/resolve ./internal/session`,
the tests of `internal/tools`, and `agent-team validate` built from it. Each change of
`library/` has its golden files and its lock file in the same commit.

1. The rule: C1 and C13, the fragment with its includes, the README, the standard on the
   design pages.
2. The field: C2 to C9 and C11, the template, the check, the ranks, the sentences of the
   reviewers, sections 2.6 and 10.1 of the docs, and ADR 0051 with its index row and notes.
3. The close of `B-227`.

Then the mutants on the last tip, `/simplify` and `make check`.

The team uses the new template only after its restart. So the report of this task has its
choices in a section `## Design choices`, and the check of the branch reads them in a copy.

## 11. Questions for the owner

None. Q1, OQ1, OQ2 and the lookup of a heading have their answers in section 1.

## Self-check

- **Each rule has one home.** The table of section 2. Only `recorded-reasons.md` holds the
  list of DC-1. C2 tests that the rubric does not.
- **Each task has a criterion and a test that fails first.** T1: C1, C12 and C13. T2: C4 to
  C9 and C11. T3: C2 and C3. T4: C14, which is docs only.
- **Each count is computed.** 25 items with 16 and 9: `DATA/trial.py`. 40 choices and
  about 2350 characters: `awk` on the table of ADR 0050. 6 of 9 anchors and 305 of 1757
  pages: facts F6 and F7 of the first verdict. The hits: the commands of section 8.
- **Each changed file and its dependents are listed.** Section 8.
- **Each finding of the first verdict has its place.** V1-1: section 3, the list after
  `none:`, more than one `; reason:`, and no choice. V1-2: the place `open`. V1-3: no
  lookup of a heading. V1-4: section 10, and the first failure of C11. V1-5: section 2.3.
  V1-6: sections 2.1 and 2.5. V1-7: the first rows of section 3. V1-8: section 2.6.
- **Open questions that only the owner can answer:** none.
