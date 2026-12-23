# Plan: the lead rules and the task file checks in the core library (G4b)

Date: 2026-12-23. Branch: `task/2026-12-23-backport-g4b`, on start tip
`57549d1a574fbda014c94e9e1e1f51baa3ca9440`. The items are `B-042`, `B-061`,
`B-066`, `B-151` and `B-160`.

This plan is no product code. Each result here comes from a throwaway copy of the
branch with a throwaway form of the change. The change is written again, after its
failing tests. The scripts and their outputs are in `outputs/data-developer/` of the
task folder, which this plan calls `DATA`.

Design pages: [team workflow](../../30-team-workflow.md) (sections 5.1 and 7),
[configuration generator](../../20-config-generator.md) (sections 7.9 and 10.1),
[process feedback](../50-process-feedback.md) (sections 7.1, 9 and 13).

## 1. Goal and owner decisions

The core lead prepares a task before the first brief: edge cases, top risks, one batch
of questions, and a review of the plan. `agent-team task check` reads the three files
of the lead, and finds a claimed fix before the landing.

| Decision | What it asks | Where this plan has it |
|---|---|---|
| G4-D3 | The plan review, the named risks and the one batch move. 13.1, 13.2, 13.7 and "one home" stay | Sections 2.1 and 3 |
| G4-D4 | Rule 12, `I-100` and `I-102` stay | Section 3.1 |
| G4-D7 | Three lists name the protocols | Sections 2.4 and 2.5 |
| G4b-D1 | The stop at a new P1 of the same kind stays here | Section 3.1, rule 6 |
| G4b-D2 | The limit on what a review of a fix reports stays here | Section 3.3. `reviewer-trial.yaml` keeps it |
| G4b-D3 | A plan review when there is a plan. The reviewer checks the plan when the team has no adversarial reviewer | Section 2.1, "Plan review" |
| G4b-D4 | The six questions move. The project file stays, empty | Sections 2.1, 2.4 and 3.3 |
| O6 of 2026-12-20 | The general part of rule 21, and the lead side of `L-20261216-e03781` | Section 2.3, `brief-report` |
| O9 of 2026-12-20, O1 of 2026-12-21 | The check of claimed fixes, and the `Kind` column with its check | Sections 2.2, 2.3 and 4 |
| O2 of 2026-12-23 | The place that a search must find, and one search for one list | Sections 2.3 and 4 |

## 2. The new text, word for word

`DATA/edits.py` and `DATA/docs_edits.py` hold these texts. `DATA/apply_design.py`
wrote the same texts in the throwaway copy. Each edit names the lines of the start tip
that it replaces, and gives the new lines in full.

### 2.1 `library/protocols/task-design.md` (new)

A new protocol, because these rules are one contract: what comes before the change.
`lead.yaml`, `reviewer.yaml` and `adversarial-reviewer.yaml` include its sections.

```text
---
roles:
  lead: {}
  reviewer: {needs: [lead]}
  adversarial-reviewer: {needs: [lead]}
---
# Task design

## lead

### Edge cases, risks and questions

Do these steps in this order at the start of each task, before you decide its
design and before the first brief of a member that changes files:

- List the edge cases of the task in `log.md`: odd input, the states of a file
  (missing, read-only, a link, a folder), the platforms, the users (for example
  root), and how other tools treat the same input. Do not wait for a review to
  find them. Give the list in the first brief of each member that changes files.
- Name the 2 or 3 top risks of the task in `log.md`. Give them in the field
  `MEMBER GOAL` of the brief of the plan review, and of the brief of the first
  review of the change. In a team with no reviewer, the first verdict on the
  change takes the place of that review.
- Ask the user, in one batch, each question of the edge cases and of the open
  points of the design that needs a decision of the user. Write each answer in
  `log.md`. If there is no such question, go on.

### Questions after the batch

After the batch, decide each open point and each edge case yourself. This holds
also for the question of a report that is `needs-decision`, and for each owner
question that a review or a verdict asks. Write each decision in `log.md` as a lead
ruling, with its reason and its cost if it is wrong. Ask the user at once only
when one of these is true:

- The decision changes the safety or the scope of the task, or an earlier
  decision of the user.
- Only the user can give the input.
- Another rule tells you to ask the user.

### Plan review

You decide if a task needs a written plan. A small task needs none, and a task
with no plan has no plan review. Each plan gets its review before any code:

- With an adversarial reviewer, ask for one plan review, in a single round. Write
  its brief from the template of a verdict brief, with `REVIEW SCOPE: the plan` and
  the next `VERDICT NUMBER`. Name the plan, what the design says about it, the
  decisions of the user and the top risks. "Merge verdict" says which files the
  member may not get, and what a fresh context is: both hold here too.
- With a reviewer and no adversarial reviewer, ask for a round for the plan, with
  `REVIEW SCOPE: the plan` in its brief. Name there also the decisions of the user
  and the top risks. "Review round" says how you count these rounds, and what you do
  at their limit.
- With no reviewer and no adversarial reviewer, the plan has no review.

Put the findings of a plan review in `findings.md`. These are the rules for its
`VERDICT`:

- `merge`, `approve` or `approve-with-nits` (plan): Tell the author in a round file
  to start the change, and to fix first each P2 finding that you do not defer.
- `changes-requested` (plan): Send the findings to the author in a round file. The
  author fixes the plan and writes no code. Then ask for the next round for the plan.
- `no merge` (plan): Send the findings, and each unchecked item that asks for a
  change of the plan, to the author in a round file. The author fixes the plan and
  then starts the change. Ask for no second plan review. The first review of the change
  checks these fixes: give the IDs in its `OPEN FINDINGS`. In a team with no
  reviewer, the first verdict on the change checks them, as "Merge verdict" says.

A plan review does not change the count of the `no merge` verdicts. It is never the
verdict or the review that a landing needs. A round file after it is not the one fix
round that "P2 findings" allows in a team with no adversarial reviewer.

## reviewer

If your brief names the top risks of the task, probe them first, before the rest
of the review.

{{include "fragments/plan-questions.md"}}

## adversarial-reviewer

When you attack the work, start with the top risks that your brief names.

{{include "fragments/plan-questions.md"}}

For a plan, write `merge` when it has no P0 and no P1 finding. A plan has no changed behavior yet, so a probe
of a claim of the plan against the repository is the probe that a `merge` needs.
```

The new fragment `library/fragments/plan-questions.md` has the questions for both roles
that can review a plan:

```text
When your brief says `REVIEW SCOPE: the plan`, you review a plan before any code.
Write the same `REVIEW SCOPE` in your output file. Break the design, do not
proofread it. After the risks, ask these questions:

- **The scope boundary.** Where does the change stop, and what is explicitly out?
- **A different place.** Does it work from a fresh checkout, from a subfolder and on
  each platform that the project supports?
- **Empty or malformed input.** What does an empty line or section do, or a form
  with two readings?
- **Real data.** Does each new check pass on the repository as it is today, not
  only on the fixtures?
- **What it breaks.** Which rule, test or prompt that exists does it contradict?
- **The procedure to its end.** Does each new or changed procedure run to its end,
  with each step in the state that the step before it leaves, and also when there is
  nothing to do?

In each finding, name the risk or the question that found it.
```

Two questions of the attack list have other words, because the core serves each
project: "on macOS" is now "on each platform that the project supports", and
"persona" is now "prompt".

### 2.2 `library/task-templates/findings.md` (new)

```text
# Findings

Write one row for each finding, on one line, and write `\|` for a `|` in a cell.
"Findings register" in the prompt of the lead has the rules for each column.

| ID | Rank | Kind | Finding | State | Evidence |
|---|---|---|---|---|---|
```

### 2.3 The other core files

There are 22 edits.

Step 1 of section 12 has 10 of them:

`library/protocols/review-round.md`, lines 13 to 15 become:

```text
Keep each finding of a task in `findings.md` of the task folder, in the table of
the template `{{team.task_templates_dir}}/findings.md`. Make the file at the first
finding. Only you write it. Give each finding one row, and never delete a row.
```

`library/protocols/review-round.md`, line 22 becomes:

```text
- The kind is a short name for the mistake, for example `limit not tested`. Read
  the kinds in the table before you write one, and use the same words for the same
  mistake.
- A finding that is in the table already gets no second row. Add its new ID to
```

`library/protocols/review-round.md`, lines 35 to 36 become:

```text
- `verified`: a review or a verdict says, with evidence, that the fix closes
  the finding. No other member decides this, also not you. The evidence in the row
  names the file of that review or verdict. A verdict has no finding IDs of others:
  its `met` for the item of `DONE WHEN` that you wrote for the fix is the
  confirmation.
```

`library/protocols/review-round.md`, lines 50 to 52 become:

```text
When a finding has a kind with 2 or more rows from earlier rounds, its fix round
file asks for a generated test over each place where the mistake can occur, or,
where no test fits, for a check that finds each case. Name it in `OPEN FINDINGS`, on
a line `Generated test for <ID>: <the test or the check>`. `agent-team task check`
refuses the file without this line.

### P2 findings

Only a P0 or P1 finding asks for another review round. The author fixes each P2
```

`library/protocols/review-round.md`, line 118 becomes:

```text
In each team, update `findings.md` and `status.md` before you land. If the task has
a `findings.md`, a review or a verdict, run
`agent-team task check --landing '{{team.work_dir}}/<task id>'`. It prints each
finding that is still `open` or `fix claimed`, and each `verified` one whose evidence
names no review and no verdict. With a reviewer or an adversarial reviewer, correct
each problem before you land. With neither, its output is your list of the findings
that are not verified.

Then give the user
```

`library/protocols/brief-report.md`, line 29 becomes:

```text
kind of round: `Fix round <n>` or `Review round <n>`, with the number of the file
name, or `Verdict <n>`, with the `VERDICT NUMBER` of the brief.
```

`library/protocols/merge-verdict.md`, line 67 becomes:

```text
Write each field line and each section of the verdict template, in its order.
When you run `agent-team task check`, name your verdict file: a check of the whole
folder also reads files that you may not read.
```

`library/task-templates/change-brief.md`, line 26 becomes:

```text
DEPENDENTS: <for each thing that the change adds, changes, moves, renames or removes, also each copy of a changed rule and each other use of a name: what depends on it, with "change" or "keep: <reason>" for each hit. One search for one list, each as an item "- Search: <command>; hits: <count at the start tip>; must find: <a place that the search must find>". Or none: <reason>>
```

`library/task-templates/change-brief.md`, line 28 becomes:

```text
LIMITS: <the limits of the member: the files it may change, the commands it may run, and, for a folder that is out of bounds, the files in it that may still change>
```

`library/task-templates/verdict-brief.md`, line 7 becomes:

```text
ROUND: <first brief, or Verdict <n> for a round file, where <n> is the VERDICT NUMBER>
```

Step 2 has the other 12:

`library/protocols/review-round.md`, lines 20 to 21 become:

```text
- Give a finding with no ID the next free number of its file. Give a problem
  that only a report or you found the ID `N<n>`, with `<n>` from 1. A needed
  follow-up item that a member reports gets such a row too.
```

`library/protocols/review-round.md`, lines 74 to 75 become:

```text
`OPEN FINDINGS`. These are the rules for the other values of the `VERDICT` of a
review of the change. For a review of a plan, "Plan review" has them:
```

`library/protocols/review-round.md`, lines 141 to 142 become:

```text
Check each finding that your brief gives in `OPEN FINDINGS`, and in a later round
also each open finding of your earlier rounds. For each ID, write under
```

`library/protocols/review-round.md`, lines 119 to 122 become:

```text
the list of all P2 findings with their states, with each deferred one as a
proposed follow-up task, and the list of your lead rulings, with each owner
question of a review or a verdict. The user can change a ruling before the landing. Land only after the user answers each question that "Questions after the batch"
leaves to the user. When the user then tells you to land, that also approves both
lists.
```

`library/protocols/brief-report.md`, line 31 becomes:

```text
Each fix round file asks for the fix of each finding and of every other case of the
same kind, in code, comments, docs and tests, and names what to search for. Do not
limit a fix to the docs or to the code, unless the user decided that. A round file
that brings answers of the user asks the member to write each point with more than
one reading as an open question in its report, not as a ruling.

Before you hand a brief to its member, run `agent-team task check` on it, and
```

`library/protocols/brief-report.md`, lines 59 to 61 become:

```text
- `needs-decision` (report): Answer the question in the next round file. When
  the brief, the plan and the earlier owner decisions do not answer it, follow
  "Questions after the batch".
```

`library/protocols/brief-report.md`, lines 91 to 92 become:

```text
The lead writes the briefs, `task-brief.md`, `status.md`, `log.md` and
`findings.md`, and has no brief.

If you are not the lead and you find a needed follow-up item (a gap, or work for a
later task), write it in your output file, with its content and its source. Do not
add it to a list of open work of the project, for example a backlog page or a
tracker: the lead records it.
```

`library/protocols/merge-verdict.md`, lines 13 to 14 become:

```text
This section is for a team with an adversarial reviewer. "Landing check" says
how you find out which members your team has. The review of a plan is no merge
verdict: "Plan review" has the rules for its `VERDICT`.
```

`library/personas/lead.yaml`, lines 61 to 62 become:

```text
     `{{team.task_templates_dir}}/log.md`. Then do "Edge cases, risks and
     questions". Then write the first brief of each member, as "Briefs and
     reports" and "Plan review" say.
```

`library/personas/lead.yaml`, line 80 becomes:

```text
  {{include "protocols/brief-report.md#lead"}}

  {{include "protocols/task-design.md#lead"}}
```

`library/personas/reviewer.yaml`, line 35 becomes:

```text
  {{include "protocols/review-round.md#reviewer"}}

  {{include "protocols/task-design.md#reviewer"}}
```

`library/personas/adversarial-reviewer.yaml`, line 41 becomes:

```text
  {{include "protocols/merge-verdict.md#adversarial-reviewer"}}

  {{include "protocols/task-design.md#adversarial-reviewer"}}
```

### 2.4 The project layer and the process page

There are 24 edits. The last lines of the table "Review rule tests" (G4-D7)
are here too.

Step 1 of section 12 has 1 of them:

`docs/80-development/50-process-feedback.md`, line 614 becomes:

```text
| `findings.md` | top | lead | `findings` | none | P0, P1 and P2 findings |
```

Step 2 has the other 23:

`.agent-team/personas/lead-trial.yaml`, lines 13 to 15 become:

```text
  round", "Landing check" and "Merge verdict"). The core has rules 1 to 4, 11
  and 29 now, and the numbers of the other rules stay, because other files name
  them:
```

`.agent-team/personas/lead-trial.yaml`, lines 29 to 30 become:

```text
     and ask the user for a systematic fix.
```

`.agent-team/personas/lead-trial.yaml`, lines 66 to 72 become:

```text
  9. For "Edge cases, risks and questions", also follow section 13.5 of the
     process page (trial `L-20261222-70fa32`).
     Trial `I-102`: run the search of the Dependents part
```

`.agent-team/personas/lead-trial.yaml`, lines 83 to 84 become:

```text
     the change changes. Trial `I-104`: for each folder in which a tool opens a
```

`.agent-team/personas/lead-trial.yaml`, lines 98 to 103 become:

```text
  10. Trial `I-100`: a fix round file gives the exact search command for the
     cases of the same kind, in the form of developer check 6.
```

`.agent-team/personas/lead-trial.yaml`, lines 174 to 178 become:

```text
     these kinds, of their measures and of the exceptions.
```

`.agent-team/personas/lead-trial.yaml`, lines 222 to 225 become:

```text
     command for the next number). For each follow-up item that a member
     reports, write the item as section 13.3 of the process page says. Two
     exceptions:
```

`.agent-team/personas/lead-trial.yaml`, lines 266 to 267 become:

```text
     `library/` or `internal/resolve/` (a persona, a fragment, a protocol, a
     template or the generated text), give this guidance in the field: list
```

`.agent-team/personas/lead-trial.yaml`, lines 299 to 300: go.

`.agent-team/personas/lead-trial.yaml`, lines 301 to 302 become:

```text
  30. Plan review (trial `L-20261222-8105ce`). For "Plan review", also follow
     section 13.6 of the process page.
```

`.agent-team/personas/reviewer-trial.yaml`, lines 13 to 15 become:

```text
  follow your parts. In a review of a plan, follow section 13.2 (trial
  `L-20261222-391d23`).
```

`.agent-team/personas/adversarial-reviewer-trial.yaml`, lines 26 to 27 become:

```text
  follow your parts. In a plan review, also follow section 13.6 (trial
  `L-20261222-8105ce`).
```

`.agent-team/personas/process-steward.yaml`, line 159 becomes:

```text
  Before the decision of the user, change no persona, fragment, protocol or team, no
```

`.agent-team/personas/process-steward.yaml`, lines 162 to 164 become:

```text
  of a lesson, except for a
  retired lesson whose mistake comes back or a `done` lesson that is reopened
  (section 8). You write the items of the approved batch yourself: they are decisions,
  not follow-up items that you report to the lead.
```

`docs/20-config-generator.md`, line 2474 becomes:

```text
  P2 findings are each in one text. No persona, fragment, protocol or team file of the core names a lesson,
```

`.agent-team/fragments/backlog-rows.md`, lines 2 to 6 become:

```text
`docs/80-development/backlog/`, or the page `docs/80-development/40-backlog.md`:
they are the list of open work of this project. The lead writes each item and
gives it its ID. When a brief asks you to write an item, report the item, and say
in your output file that the brief conflicts with this rule. One exception: a change that closes or
```

`.agent-team/feedback/plan-attack-list.md`, lines 3 to 4 become:

```text
The core fragment `plan-questions` (`library/fragments/plan-questions.md`) has the
six questions that each plan review asks. This file has the questions that this
project adds. The plan review asks them after the six. The section
```

`.agent-team/feedback/plan-attack-list.md`, lines 10 to 15: go.

`docs/80-development/50-process-feedback.md`, lines 1205 to 1207 become:

```text
The rule is in the core protocol `task-design` (`library/protocols/task-design.md`).
This repository adds nothing to it.
```

`docs/80-development/50-process-feedback.md`, lines 1214 to 1243 become:

```text
The rule is in the core protocol `task-design` (`library/protocols/task-design.md`,
"Edge cases, risks and questions" and "Questions after the batch"). This section
has only the parts of this repository.

The line "Find the open questions. Ask the owner. Do not choose for the owner." of
section 1 of `.claude/rules/quality.md` asks for the one batch. An open question
that comes up after the batch, also before the code of a plan task or of a fix, is
for the lead to decide.

These are inputs that only the user can give: a missing access, and a probe that
members may not run. An approval of the owner that a file of `.claude/rules/` asks
for while the code is written is a rule that tells the lead to ask, but the approval
to defer a P2 finding is not one (section 13.3). A significant difference from what
the design decides is a change of the scope. A plan step that is not done is in the
list of the lead rulings with its reason, and the go of the owner to land approves
it, but when the step changes the scope of the task, for example because a
`DONE WHEN` item of the task is not met, the lead asks the owner at once.
```

`docs/80-development/50-process-feedback.md`, lines 1250 to 1276 become:

```text
The rule is in the core protocol `task-design` (`library/protocols/task-design.md`,
"Plan review"), and the questions are in the core fragment `plan-questions`. This
section has only the parts of this repository.

The lead starts the plan review only after the self-check of the plan (section
13.2), and trial `I-76` says how it restarts the adversarial reviewer. After the
questions of the core, the adversarial reviewer asks those of
`.agent-team/feedback/plan-attack-list.md`, which it reads in its worktree.
Bookkeeping stays in the self-check and with the ordinary reviewer. An improve step,
a backlog-only task and a light check have no plan, so they have no plan review.

The attack list grows only from a finding that escaped a plan review, and the
improve step prunes a question that has stopped catching anything. The process
steward proposes each change of the list in the batch and makes it after the user
approves it. A change of a question of the core is a change of the core.
```

`docs/80-development/50-process-feedback.md`, line 1014 becomes:

```text
- The steward changes no persona, fragment, protocol or team in `.agent-team/`, no
```

`docs/80-development/50-process-feedback.md`, line 1052 becomes:

```text
  2. Each change of a persona, fragment, protocol, team, attack list, backlog item,
```

### 2.5 The design pages

There are 21 edits. Rule 23 of the lead, the steward prompt with section 9, and
"Review rule tests" are the three lists of `B-151`. They are in section 2.4.

Step 1 of section 12 has 12 of them:

`docs/30-team-workflow.md`, line 300 becomes:

```text
| `log` | `log.md` | lead | lead, `task check` |
| `findings` | `findings.md` | lead | lead, `task check` |
```

`docs/30-team-workflow.md`, line 299 becomes:

```text
| `status` | `status.md` | lead | lead (to resume), the user, `task check` |
```

`docs/30-team-workflow.md`, line 364 becomes:

```text
| `ROUND` | `first brief`, or the kind of the round and its number: `Fix round 2` or `Review round 2` in `brief-<member>-fix-2.md`, and `Verdict 3` in the round file whose `VERDICT NUMBER` is 3 (ADR 0036, ADR 0050) |
```

`docs/30-team-workflow.md`, lines 390 to 395 become:

```text
  placeholder. For each thing
  that the change adds, changes, moves, renames or removes, it lists what depends on it
  (the other side of each interface, each list or enum that names it, each copy of a
  changed rule, each other use of a name, the callers, the docs, the config and the
  data), with "change", or "keep" and its reason, for each hit. It gives, as evidence, one
  search for one list, each as an item
  `- Search: <command>; hits: <count>; must find: <place>`. `task check` refuses an item
  that starts with `Search:`, or that has a command `git grep`, `grep` or `rg` in
  backticks, when the item has no `must find:` with a place (`no-control`). A search
  that finds nothing needs such a place too, because it can be a wrong search. A list
  in another file is text, and passes. When a dependent itself calls such a command,
  name its place and leave out the command: else the item reads as a search. For a change of generated output (for example
```

`docs/30-team-workflow.md`, lines 512 to 513 become:

```text
**The three files of the lead.** `agent-team task check` also reads `findings.md`,
`status.md` and `log.md`. Each message gives a line number or a finding ID and never
the text of a finding, so that a member that may not read the register learns
nothing from it. The core protocols `review-round` and `merge-verdict` have the
rules for the content.

- **The form of `findings.md`** (`register-form`). The file has a table with the
  columns of the template `findings`, in any order. Each row has as many cells as the
  header, with `\|` for a `|` in a cell. The columns ID and Kind are not empty, no ID
  is in two rows, the rank is `P0`, `P1` or `P2`, and the state starts with `open`,
  `fix claimed`, `verified`, `deferred` or `waived`, with any text after it. A table
  with no row passes. A register with no column Kind is from before the template: it
  gets a note, and its form and its kinds are not checked.
- **A repeated kind** (`repeated-kind`). A round file from `change-brief` names
  findings in `OPEN FINDINGS`. For each kind of these findings, the command counts the
  rows of that kind that are before the last named one and from another round. All
  states and all ranks count. With 2 or more such rows, `OPEN FINDINGS` must have a
  line `Generated test for <ID>: <the test or the check>` for one of the named
  findings of that kind. Kinds are compared without case and extra blanks. The round
  of a row is its first ID without the member name and without the part after the last
  `-`: `reviewer:R1-1` and `reviewer-2:R1-2` are both in the round `R1`. An ID `N<n>`
  names no round, so all rows with such a first ID are one round.
- **`status.md`** (`stale-status`, `missing-field`). When `OPEN FINDINGS` starts with
  `none`, it names each finding of `findings.md` that is `open` or `fix claimed` by its
  ID, for example `none of rank P0 or P1. P2: R1-2`. One ID of a row with two IDs is
  enough. The mistake that it finds: a register or a status that was not updated.
- **`log.md`** (`log-order`). The dates of the level-2 headings that start with a date
  do not go back. The mistake that it finds: an entry that is not at the end.
- **The landing** (`not-verified`). `agent-team task check --landing <task folder>`
  checks only `findings.md` and `status.md`. In the middle of a task, `open` and
  `fix claimed` are right states, so only this form refuses them. It also refuses a
  `verified` row whose evidence names no review or verdict file that is in the task
  folder. When `findings.md` does not exist, each review and each verdict must have no
  finding. With none of these files, the command fails with `no task file to check`.

An ID in a text is the whole ID, with the member name when the register has one: the
commands do not read a range (`R1-1 to R1-4`) or an ID without its member name. These
are more things that the checks miss: `N` rows of two different reports count as one
round. `--landing` passes a P0 or P1 finding that is `deferred` or `waived`, and does not
read if the user decided that. It also does not read what the named review or verdict
says about the finding. [ADR 0050](90-decisions/0050-lead-files-and-task-design.md) has
the full list.

ADR 0012 asks each review round to name its tip and scope,
```

`docs/30-team-workflow.md`, line 526 becomes:

```text
`brief-<member>-fix-<n>.md` names its kind and number, where the number of a verdict
is its `VERDICT NUMBER` and not the number of the file, and the file that it builds
```

`docs/30-team-workflow.md`, lines 551 to 552 become:

```text
that a lead writes dated entries and not sections by topic (T-51). "The three files
of the lead" says what `task check` checks in them. Their deny rules for the other members, and
```

`docs/20-config-generator.md`, line 2286 becomes:

```text
| `agent-team task check [--landing] <task folder> [<file>...]` | Checks the task files of a task folder against the templates in effect, or, with `--landing`, if its findings let the task land (section 10.1). Writes nothing |
```

`docs/20-config-generator.md`, lines 2334 to 2335 become:

```text
  `task-brief.md`, `findings.md`, `status.md` or `log.md`, or starts with `brief`,
  `report`, `review` or `verdict` and ends in `.md`. It reads no other folder. When a brief with the field `TEMPLATE`
```

`docs/20-config-generator.md`, line 2353 becomes:

```text
     command does not check (for example `notes.md`), is a problem too. So is a
```

`docs/20-config-generator.md`, line 2380 becomes:

```text
     | `open-fit` | a report | The edge cases |
     | `no-control` | a brief from `change-brief` | The fields of a brief for one kind of member (`DEPENDENTS`) |
     | `repeated-kind` | a round file from `change-brief` | The three files of the lead |
     | `register-form` | `findings.md` | The three files of the lead |
     | `stale-status` | `status.md` | The three files of the lead |
     | `log-order` | `log.md` | The three files of the lead |
     | `not-verified` | `findings.md`, only with `--landing` | The three files of the lead |
```

`docs/20-config-generator.md`, line 2390 becomes:

```text
- **The landing.** `--landing` comes before `<task folder>` and takes no `<file>`. The
  command then checks only `findings.md` and `status.md`
  ([team workflow, section 5.1](30-team-workflow.md#51-the-task-file-templates), "The
  three files of the lead"). The lead runs it in the landing check of the core protocol
  `review-round`.
- **Output.** For each problem, the command writes one line
```

Step 2 has the other 9:

`docs/30-team-workflow.md`, line 1099 becomes:

```text
  | `needs-decision` (report) | Answer the question in the next round file. When the brief, the plan and the earlier owner decisions do not answer it, "Questions after the batch" of the core protocol `task-design` says who decides |
```

`docs/30-team-workflow.md`, line 1071 becomes:

```text
     Before the first brief of a member that changes files, do what the core protocol
     `task-design` says: the edge cases, the top risks and the one batch of questions
     for the user. Each plan gets its review before any code.
  2. Run `agent-team task check` on each brief that is handed over, and name its
```

`docs/30-team-workflow.md`, lines 1135 to 1136 become:

```text
  2026-12-15). The tip and the scope of a review, the IDs of its findings and the
  check of each open finding are rules of the role `reviewer` of
```

`docs/30-team-workflow.md`, lines 1101 to 1102 become:

```text
  | a value of a review | What "Review round" of the core protocol `review-round` says |
  | a value of a verdict | What "Merge verdict" of the core protocol `merge-verdict` says |
  | a value of a review or a verdict with `REVIEW SCOPE: the plan` | What "Plan review" of the core protocol `task-design` says |
```

`docs/20-config-generator.md`, lines 455 to 456 become:

```text
their own findings first (`fragments/own-findings-first.md`) and the questions for the
review of a plan (`fragments/plan-questions.md`) through their protocols.
```

`docs/20-config-generator.md`, line 1201 becomes:

```text
| `task-design` | `lead` | | the persona `lead` |
| `task-design` | `reviewer` | `lead` | the persona `reviewer` |
| `task-design` | `adversarial-reviewer` | `lead` | the persona `adversarial-reviewer` |
| `red-run-exception` | `lead` | | the persona `lead` |
```

`docs/20-config-generator.md`, lines 1219 to 1220 become:

```text
verdicts in a row after which the lead asks the user before each further
verdict. `task-design` holds what comes before the first brief: the edge cases, the top
risks, the one batch of questions for the user, and the review of a plan.
`red-run-exception` holds the approval of a
```

`docs/20-config-generator.md`, lines 1230 to 1232 become:

```text
The sections `lead` of `brief-report`, `review-round`, `merge-verdict` and
`task-design` name headings of each other, so a persona that includes one of them
includes all four. A need names a role of its own protocol only, so the build does
```

`docs/40-orchestrator.md`, lines 744 to 746 become:

```text
    verdict, the findings register and the rule for P2 findings
    ([ADR 0049](90-decisions/0049-merge-gate-in-core.md)). The other lead rules and the
    checks of the task files are done
    ([ADR 0050](90-decisions/0050-lead-files-and-task-design.md)).
```

The change also adds a status line entry for ADR 0050 to both design pages, and the
link of the ADR to its index.

## 3. The rules of the project layer

### 3.1 `lead-trial.yaml`, rules 5 to 31

| Rule | Answer | Part that moves or goes | Part that stays, and why |
|---|---|---|---|
| 5 | stays | | How the outside session starts a new process: `hc` is a tool of this project |
| 6 | stays | "A plan review follows section 13.6 of the process page, not "Merge verdict"." goes: `merge-verdict` says it now | The stop (G4b-D1) |
| 7 | stays | | It points to 13.5 and 13.3, which keep parts of this repository |
| 8 | stays | | The archive of each file is a trial of this project. The core copies `findings.md` |
| 9 | moves in part, to `task-design#lead` | "list the edge cases of the task: odd inputs, file states (missing, read-only, a link, a folder), platforms, users (for example root), and how other tools treat the same input, and the open questions of the design. Do not wait for a review to find them." and "write the edge case list in the brief" | `I-102` (G4-D4), the socket path, `hc`, herdr and `claude` (G4b-R8), `I-105` |
| 10 | moves in part, to `brief-report#lead` | "fix the finding and every case of the same kind in code, comments, docs and tests, and name what to search for. Do not limit a fix ..." | "the exact search command, in the form of developer check 6" (`I-100`, G4-D4) |
| 11 | gone before | | The core has it since G4a |
| 12 | stays | | G4-D4 |
| 13 | stays | | The light check uses scripts of this repository |
| 14 | stays | | The hand-off file is of this project |
| 15 | stays | | A trial, and the decisions do not name it |
| 16 | stays | | The form of the times is for the measures of this project |
| 17 | moves in part, to `brief-report#lead` | "each fix round that brings owner answers asks the developer to write each point with more than one reading as an open question in the report, not as a ruling" | The kinds that the steward counts |
| 18 | stays | | It names the rules and tests of this repository |
| 19 | stays | | `make tools` |
| 20 | stays | | The pre-push hook of this repository |
| 21 | moves in part, to `brief-report#member` and `review-round#lead` | "A member that finds a needed item (a gap, a deferred finding, a follow-up) reports its content in its report" | The item files, their IDs, the index, `Closes:` and the two exceptions |
| 22 | stays | | About the backport itself |
| 23 | stays, and names the protocols (G4-D7) | | Guidance for `library/` of this repository |
| 24 | stays | | The improve step |
| 25 | stays | | A trial, and the decisions do not name it |
| 26 | stays | | The steward |
| 27 | stays | | 13.1 (G4-D3) |
| 28 | stays | | 13.2 (G4-D3) |
| 29 | goes | All of it: `task-design#lead` | |
| 30 | stays as a pointer | "After the self-check of a plan and before any code" is in the core and in 13.6 | 13.6 has the self-check and the project questions |
| 31 | stays | | 13.7 (G4-D3) |

### 3.2 Section 13 of the process page

| Part | Answer | What moves | What stays, and why |
|---|---|---|---|
| 13.2 | stays | | G4-D3. The core text does not name the self-check (G4b-R5) |
| 13.4 | moves to `task-design` | All sentences | The heading, the lesson and a pointer: other texts link the heading |
| 13.5 | moves in part to `task-design#lead` | The batch, the lead rulings and their list, the three cases that go to the user, the answer to an owner question | What `quality.md` asks for, a missing access, a probe that members may not run, the approvals of `.claude/rules/`, a difference from the design, a step that is not done |
| 13.6 | moves in part to `task-design` | One fresh review, what it reads, the scope field, the job, `merge` and `no merge`, the limit | The self-check comes first, trial `I-76`, the project questions and who changes them, which tasks here have no plan |

### 3.3 The other project texts

| Text | Answer |
|---|---|
| Questions a to f of the attack list | each moves to `task-design#adversarial-reviewer`. The file keeps its header and an empty table |
| `reviewer-trial.yaml` | the pointer to 13.4 goes. The pointer to 13.2, `I-2` (G4b-D2) and the search command stay |
| `adversarial-reviewer-trial.yaml` | the pointer to 13.6 stays, with the word "also" |
| `backlog-rows.md` | the report of a needed item goes to `brief-report#member`. The page, the IDs and the exception stay |
| `process-steward.yaml` | names the protocols. A new sentence says that the steward writes the items of an approved batch, because the new core sentence would say something else |
| `developer-done.yaml` | stays |

## 4. The checks of `agent-team task check`

### 4.1 The rules and the messages

The home of the rules is [team workflow, section 5.1](../../30-team-workflow.md#51-the-task-file-templates),
"The three files of the lead", with the text of section 2.5. These are all new messages.
`<l>` is a line number.

| Kind | Message | Must pass |
|---|---|---|
| `register-form` | `has no table with the columns of the template findings` | a table with no row |
| `register-form` | `lacks the column <column>` | the columns in another order; a further column |
| `register-form` | `line <l>: the row has another number of cells than the header: write \| for a pipe in a cell` | a pipe written as `\|`; CRLF line ends |
| `register-form` | `line <l>: the column <column> is empty` (`id` and `kind`) | an empty evidence cell |
| `register-form` | `line <l>: an earlier row has one of its IDs` | a row with two IDs; an ID with a member name before it |
| `register-form` | `line <l>: the rank is not P0, P1 or P2` | |
| `register-form` | `line <l>: the state does not start with open, fix claimed, verified, deferred or waived` | `deferred: the next task` |
| note | `has no column Kind: a register from before the template, so its form and its kinds are not checked` | it is a note and no problem |
| `repeated-kind` | `the kind of <ID> has <n> rows from earlier rounds in findings.md (lines <l>, <l>): add the line "Generated test for <ID>: <the test or the check>" to OPEN FINDINGS` | two rows with one from an earlier round; three rows of one round, also three `N<n>` rows; a round file with the line; no register |
| `no-control` | `DEPENDENTS has a search in item <n> that names no place that it must find: add "must find: <place>" to the item` | `none: <reason>`; a pointer to a plan or to a file; a list of places |
| `stale-status` | `OPEN FINDINGS says none and does not name these findings, which are open or fix claimed in findings.md: <ID>, <ID>` | no register; a value such as `none open; R1-1 is fix claimed`, which names each such finding |
| `missing-field` | `lacks the field OPEN FINDINGS` | other fields in `status.md` are not checked |
| `log-order` | `line <l>: the entry of <date> comes after the entry of <date> at line <l>: add each entry at the end` | a heading with no date; a date with no time on the same day |
| `bad-value` | `ROUND is "<round>", but VERDICT NUMBER is <n>: write Verdict <n>` | `first brief` in the first brief, with any number |
| `not-verified` | `<ID> is <state>: no landing before it is verified, deferred or waived` | `open` and `fix claimed` without `--landing` |
| `not-verified` | `<ID> is verified, but its evidence names no review or verdict file of the task folder` | a file name with more text around it |
| `file-name` | `does not exist, and <file> has findings` (only `--landing`) | reviews and verdicts with no finding |
| `file-name` | `is not a regular file`, `does not exist`, `cannot be read: <error>`, `cannot read <file>: <error>`, `cannot read findings.md for the kinds of its findings: <error>` | a read-only file |
| usage, exit 2 | `--landing takes no <file>` | |

In the row about pipes, the real message has `for a |` in place of `for a pipe`,
because a table cell cannot show it well.

### 4.2 The decided edge cases

| Case | Decision |
|---|---|
| The columns of the register | ID, Rank, Kind, Finding, State, Evidence. The archive has 8 other columns. Source is in the ID, Requirement and Change needed are parts of the finding, and Closed by is the evidence. The five columns of today are a note like the 8 |
| The register is missing | right in a task with no finding. `--landing` fails when a review or a verdict has one |
| A link or a folder | `file-name`, when the file is named, and with `--landing`. A run without a file name does not read it, as for each other file |
| A line break in a cell | the row is cut, so its count of cells is wrong: `register-form` |
| A kind written in two ways | case and blanks do not count. Other words are another kind: the lead reads the kinds first (section 2.3) |
| "fix claimed" in the middle of a task | right. Only `--landing` refuses it. The flag is a change of the command line and goes into ADR 0050 |
| What confirms a claimed fix | a review names the ID. A verdict gets no ID, so its `met` for the item of `DONE WHEN` of that fix confirms it, and the lead writes the name of the verdict file in the row. `merge-verdict` does not change here |
| What the adversarial reviewer sees | the core text tells it to name its own file. A run without a name prints line numbers, IDs and states, and no text of a finding |
| What counts for a kind | rows from other rounds before the last named row, with each state and each rank. The finding of the brief and the rows of its own round do not count. Each kind of a brief is counted alone. Two rows of one earlier round are enough |
| The round of an ID | the ID without the part after the last `-`: `R1-1` has the round `R1`, and `V1-1` has `V1`. The member name does not count: `reviewer:R1-1` and `reviewer-2:R1-1` are both in the round `R1` (G4b-R21). An ID `N<n>` names no round, so all such rows are one round. For a row with IDs from two rounds, the first ID counts (G4b-R16) |
| An ID in a text (`OPEN FINDINGS`, the line for the test) | the whole ID, with its member name. `R1-1` is not in `R1-10` or in `reviewer-2:R1-1`. One ID of a row with two IDs is enough |
| A status in the middle of a task | `none open; R1-1 is fix claimed` is right. When the value starts with `none`, only a finding that it does not name is a problem |
| Plan review and merge verdict | one series of `VERDICT NUMBER` for both. A plan review needs a fresh context, does not count for the limit, and never lets a task land |
| `ROUND` and `VERDICT NUMBER` | the first brief has `first brief`. Each later one has `Verdict <number>`, so a verdict that failed the form check and a plan review before it need no other rule |
| A search | an item that starts with `Search:`, or an item with `git grep`, `grep` or `rg` in backticks. The core does not know the search script of a project |
| A search with no hit | it needs a place too. With none, the search can be wrong |
| A list in another file | passes, because a pointer is no search |
| An early round file makes a good report fail | the change does not touch it. `briefOf` stays as it is |
| `status.md` and `log.md` (G4b-R6) | the smallest check that finds a mistake: a status or a register that was not updated, and a log entry that is not at the end. The first one happened (section 4.3). I found no real case of the second one in the archive |
| macOS ignores case | the command compares the exact names of the folder list, as today |
| root | a test with an unreadable file is skipped for root, as the tests of today |

**A task that is open at the upgrade.** A register without the column Kind gets a note,
and `--landing` still reads its `open` and `fix claimed` rows. An old brief is refused
only when the lead checks the whole folder. The core text tells the lead to name the file
that it hands over, so a new brief passes alone. The lead does not change an old brief.

### 4.3 The run on real files

Tried on: each folder of the archive and the folders `2026-12-23-backport-g4` and
`2026-12-23-backport-g4b`, `python3 DATA/run_checks.py <old binary> <old copy> <new
binary> <new copy> <work folder> <scratch>`, output in `DATA/run-checks.txt`. The script
copies each file to the folder of its kind, because older folders have all files at the
top. It prints a line when only the new command gives it.

Result: 45 folders and 667 files.

| New line | Count | Why |
|---|---|---|
| note | 29 | each archived register, and the one of this task, is from before the template. No file is refused for it |
| `bad-value` | 19 | each later verdict brief of the archive has two different numbers. The template of today asks for that, and `B-160` is about it |
| `no-control` | 24 | the briefs have a search command and no place that it must find, or they say it in other words. The rule is new |
| `stale-status` | 1 | `2026-12-20-macos-tests`: `status.md` said `none` and R4-1 was `fix claimed`. A real mistake |
| all other kinds | 0 | |

The first draft of `no-control` looked for the word "search". It refused 49 briefs, and
among them pointers such as "Run the searches of 7.1 again". So the rule is narrower now.

An archived folder is the state after the landing. `status.md` and `findings.md` are also read
in the middle of a task, where other states are right (V1-2). So the controls below have such
states, and the change runs on a copy of the folder of this task, which is still open.

`--landing` on the same folders gives 54 lines `not-verified`:

| Folder | Lines |
|---|---|
| `2026-12-12-developer-report-name` | 14 |
| `2026-12-12-developer-report-name-process` | 11 |
| `2026-12-15-docs-run-part-3` | 9 |
| `2026-12-15-general-core` | 1 |
| `2026-12-16-backport-g2b` | 1 |
| `2026-12-16-event-log` | 9 |
| `2026-12-20-macos-tests` | 1 |
| `2026-12-23-backport-g4b` | 8 |

The folder `2026-12-20-macos-tests` is the case of `L-20261220-8fe88d`. This task
(`2026-12-23-backport-g4b`) is open, and its lines are the findings of the plan review: a
landing now would be wrong. The others are from 2026-12-12 to 2026-12-16, and landed or stopped
before the rule. 16 folders have no
register, no review and no verdict, and the command fails there with
`no task file to check`. The core text asks for the command only when one of them is there.

The controls ran through the same command (`DATA/controls.py`, `DATA/controls.txt`):

```text
ok    good search: exit 0; no problem
ok    search with no place: exit 1; brief-developer-fix-1.md: no-control: DEPENDENTS has a search in item 1 that names no place that it must find: add "must find: <place>" to the item
ok    search with the place none: exit 1; brief-developer-fix-1.md: no-control: DEPENDENTS has a search in item 1 that names no place that it must find: add "must find: <place>" to the item
ok    command with no place: exit 1; brief-developer-fix-1.md: no-control: DEPENDENTS has a search in item 1 that names no place that it must find: add "must find: <place>" to the item
ok    second search with no place: exit 1; brief-developer-fix-1.md: no-control: DEPENDENTS has a search in item 2 that names no place that it must find: add "must find: <place>" to the item
ok    none and a reason: exit 0; no problem
ok    pointer to the plan: exit 0; no problem
ok    third round of a kind: exit 1; brief-developer-fix-1.md: repeated-kind: the kind of R3-1 has 2 rows from earlier rounds in findings.md (lines 5, 6): add the line "Generated test for R3-1: <the test or the check>" to OPEN FIN
ok    third round, with the test: exit 0; no problem
ok    third round, test none: exit 1; brief-developer-fix-1.md: repeated-kind: the kind of R3-1 has 2 rows from earlier rounds in findings.md (lines 5, 6): add the line "Generated test for R3-1: <the test or the check>" to OPEN FI
ok    second round of a kind: exit 0; no problem
ok    three rows of one round: exit 0; no problem
ok    three N rows of one report: exit 0; no problem
ok    N rows, then two reviews: exit 1; brief-developer-fix-1.md: repeated-kind: the kind of R2-1 has 2 rows from earlier rounds in findings.md (lines 5, 6): add the line "Generated test for R2-1: <the test or the check>" to OPEN 
ok    two rows in the first round: exit 1; brief-developer-fix-1.md: repeated-kind: the kind of V1-1 has 2 rows from earlier rounds in findings.md (lines 5, 6): add the line "Generated test for V1-1: <the test or the check>" to OP
ok    row with two IDs, named by the second: exit 1; brief-developer-fix-1.md: repeated-kind: the kind of N1, R3-1 has 2 rows from earlier rounds in findings.md (lines 5, 6): add the line "Generated test for N1, R3-1: <the test or
ok    two kinds, one repeated: exit 1; brief-developer-fix-1.md: repeated-kind: the kind of R3-1 has 2 rows from earlier rounds in findings.md (lines 5, 6): add the line "Generated test for R3-1: <the test or the check>" to OPEN F
ok    member names in the IDs: exit 1; brief-developer-fix-1.md: repeated-kind: the kind of reviewer:R2-1 has 2 rows from earlier rounds in findings.md (lines 5, 6): add the line "Generated test for reviewer:R2-1: <the test or the
ok    pipe in a cell: exit 1; findings.md: register-form: line 5: the row has another number of cells than the header: write \| for a | in a cell
ok    escaped pipe and CRLF: exit 0; no problem
ok    row with no kind: exit 1; findings.md: register-form: line 5: the column kind is empty
ok    state that is unknown: exit 1; findings.md: register-form: line 5: the state does not start with open, fix claimed, verified, deferred or waived
ok    rank that is unknown: exit 1; findings.md: register-form: line 5: the rank is not P0, P1 or P2
ok    ID two times: exit 1; findings.md: register-form: line 6: an earlier row has one of its IDs
ok    register with no row: exit 0; no problem
ok    register with no table: exit 1; findings.md: register-form: has no table with the columns of the template findings
ok    open in the middle of a task: exit 0; no problem
ok    status says none: exit 1; status.md: stale-status: OPEN FINDINGS says none and does not name these findings, which are open or fix claimed in findings.md: R1-1
ok    status, none open, names the finding: exit 0; no problem
ok    status, none of P0 or P1: exit 0; no problem
ok    status names one of two: exit 1; status.md: stale-status: OPEN FINDINGS says none and does not name these findings, which are open or fix claimed in findings.md: N1
ok    status names a longer ID: exit 1; status.md: stale-status: OPEN FINDINGS says none and does not name these findings, which are open or fix claimed in findings.md: R1-1
ok    log entry not at the end: exit 1; log.md: log-order: line 7: the entry of 2030-01-01 09:00 comes after the entry of 2030-01-02 10:00 at line 3: add each entry at the end
ok    log with a date only: exit 0; no problem
ok    landing, fix claimed: exit 1; findings.md: not-verified: R1-1 is fix claimed: no landing before it is verified, deferred or waived
ok    landing, verified with a file: exit 0; no problem
ok    landing, verified with no file: exit 1; findings.md: not-verified: R1-1 is verified, but its evidence names no review or verdict file of the task folder
ok    landing, verified with a lost file: exit 1; findings.md: not-verified: R1-1 is verified, but its evidence names no review or verdict file of the task folder
ok    landing, deferred and waived: exit 0; no problem
ok    landing, a review and no register: exit 1; findings.md: file-name: does not exist, and review-reviewer.md has findings
ok    verdict brief with two numbers: exit 1; brief-adversarial-reviewer-fix-1.md: bad-value: ROUND is "Verdict 1", but VERDICT NUMBER is 2: write Verdict 2
ok    verdict brief with one number: exit 0; no problem
ok    register is a link: exit 1; findings.md: file-name: is not a regular file
ok    landing register is a link: exit 1; findings.md: file-name: is not a regular file
ok    register is a folder: exit 1; findings.md: file-name: is not a regular file
ok    register does not exist: exit 1; findings.md: file-name: does not exist
ok    landing with an empty folder: exit 1; agent-team: no task file to check in /tmp/claude-1000/s/527569334141/scratchpad/trial7/controls/landing-with-an-empty-folder
ok    register is read-only: exit 0; no problem
ok    landing with a file name: exit 2; agent-team task check: --landing takes no <file> // usage: agent-team task check [--landing] <task folder> [<file>...]
49 controls, 32 must be refused, 0 wrong
```

The last part of that run puts the real registers in the new columns:

```text
28 converted registers, 537 rows; refused rows by message:
   133 findings.md: register-form: the state does not start with open, fix claimed, verified, deferred or waived
    27 findings.md: register-form: the rank is not P0, P1 or P2
old state words that the new form refuses: [('closed', 126), ('owner question', 3), ('owner question answered', 1), ('the text', 1), ('goes in the next task of the run', 1), ('goes in the docs item of v2-1', 1)]
```

The state `closed` is in no core rule. It is what a register of the new form must not
have, because it does not say who confirmed the fix.

### 4.4 What the checks miss

- `register-form`: a wrong rank, a wrong kind, a finding with no row.
- `repeated-kind`: a kind with other words; a finding that `OPEN FINDINGS` does not name
  by its ID, for example in a range `R1-1 to R1-4`; an ID without the member name that the
  register has; a test that is named and does not exist. A register of the older forms.
- `no-control`: a search with another command that is not in an item `Search:`; a place that
  the search does not find; one search for two lists; a hit with no "change" or "keep".
- `repeated-kind` too: `N<n>` rows of two different reports, which count as one round; the first
  review of a second reviewer that comes after a fix, which counts as round 1; a row
  with IDs from two rounds, which counts for the first one only.
- `no-control` can refuse an item that is no search: a dependent that itself calls such a
  command, for example `` `scripts/find.sh:4` calls `git grep -n limit`: change ``. The lead
  names the place and leaves out the command. The archive has no such item.
- `stale-status`: a status that does not start with `none` and lacks an open finding; a wrong
  rank or owner of a named finding; the other fields. It refuses a status that names a finding
  in a range, or without its member name.
- `log-order`: an entry with a wrong time; an entry that was changed later.
- `not-verified`: a named file that does not confirm the fix; a state word of an old
  register that is not one of the five; a row that is missing.
- `--landing` passes a P0 or P1 finding that is `deferred` or `waived`, and does not read if the
  user decided that, as "P2 findings" of `review-round` asks.
- `--landing` does not read the commit, the scope or the `VERDICT` of a verdict. The lead
  does that in the landing check.

## 5. The teams

The prompt of the lead is the same in each team. These sentences decide.

| Team | The risks go to | The plan review | The fixes after `no merge` (plan) | `--landing` |
|---|---|---|---|---|
| default | the plan review and the first review | "With an adversarial reviewer, ask for one plan review, in a single round." | "The first review of the change checks these fixes" | "correct each problem before you land" |
| no adversarial reviewer | the round for the plan, and the first review of the change | "With a reviewer and no adversarial reviewer, ask for a round for the plan" | no plan verdict. `changes-requested` brings the next round for the plan | the same |
| no reviewer | "the first verdict on the change takes the place of that review" | as default | "In a team with no reviewer, the first verdict on the change checks them" | the same |
| neither | no brief of a review exists. They stay in `log.md` | "With no reviewer and no adversarial reviewer, the plan has no review." | none | "With neither, its output is your list of the findings that are not verified." |
| two reviewers | the first brief of the first review. "Findings register" puts the member name before each ID | as default | the first review of any of them | as default |
| two adversarial reviewers | as default | "ask for one plan review": one member does it | as default | as default |

The step after each value of the `VERDICT` of a plan review. The two members have different
values, so a team has the rows of its member only:

| Value | Who can write it | The teams | The next step |
|---|---|---|---|
| `merge` | adversarial reviewer | default, no reviewer, two reviewers, two adversarial reviewers | the change starts, with each P2 finding that is not deferred first |
| `no merge` | adversarial reviewer | the same four | the author fixes the plan and starts. No second plan review |
| `approve`, `approve-with-nits` | reviewer | no adversarial reviewer | as `merge` |
| `changes-requested` | reviewer | no adversarial reviewer | the author fixes the plan only, then the next round for the plan. At the limit `plan_rounds`, the user decides |
| `blocked` | reviewer | no adversarial reviewer | "Briefs and reports": the missing input, in a new round file |

The team with neither has no plan review, so it has no value.

"Merge verdict" asks for a fresh context. So after a plan review, the first verdict on the
change needs a new process, or the second adversarial reviewer.

## 6. The events

The table has 30 events and 74 quotes. `DATA/build_plan.py` stops when a
quote is not in the file with the design. "No rule" means that the text has no rule for the
event.

| Event | The one answer | `task-design` | Other core text | Project personas | Process page | `quality.md` |
|---|---|---|---|---|---|---|
| A task starts | List the edge cases, name the risks, ask one batch. The project adds its searches and probes | task-design: "Do these steps in this order at the start of each task" | lead.yaml: "Then do "Edge cases, risks and questions"." | lead-trial: "For "Edge cases, risks and questions", also follow section 13.5" | 50-process-feedback: "This repository adds nothing to it." | no rule |
| An open question before the design | Ask the user, in one batch | task-design: "Ask the user, in one batch, each question of the edge cases" | no rule | lead-trial: "or in the question set when it needs a decision of the user" | 50-process-feedback: "asks for the one batch" | quality: "Find the open questions. Ask the owner. Do not choose for the owner." |
| An open question after it | The lead decides, except for the three cases | task-design: "After the batch, decide each open point and each edge case yourself." | no rule | no rule | 50-process-feedback: "is for the lead to decide" | no rule |
| `needs-decision` in a report | The earlier texts answer it, else the lead decides, except for the three cases | task-design: "This holds also for the question of a report that is `needs-decision`" | brief-report: "do not answer it, follow "Questions after the batch"" | no rule | no rule | no rule |
| An owner question of a review or a verdict | The lead decides, except for the three cases. The user sees it in the list before the landing | task-design: "for each owner question that a review or a verdict asks" | review-round: "with each owner question of a review or a verdict" | no rule | no rule | no rule |
| A task that needs a plan | The plan gets one review before any code. Here the self-check comes first | task-design: "Each plan gets its review before any code" | no rule | lead-trial: "For "Plan review", also follow section 13.6" | 50-process-feedback: "The lead starts the plan review only after the self-check of the plan" | no rule |
| A task that needs no plan | No plan review | task-design: "a task with no plan has no plan review" | no rule | no rule | 50-process-feedback: "have no plan, so they have no plan review" | no rule |
| The self-check of a plan | A rule of this project only | no rule | no rule | lead-trial: "28. Plan self-check"; developer-done: "Before any review of a plan that you write, follow section 13.2" | 50-process-feedback: "The plan passes a self-check before any review" | no rule |
| `merge` of a plan review | The author starts the change, and first fixes each P2 finding that is not deferred | task-design: "Tell the author in a round file to start the change" | merge-verdict: "The review of a plan is no merge verdict" | no rule | no rule | no rule |
| `approve` or `approve-with-nits` for a plan | Only in a team with a reviewer and no adversarial reviewer. The author starts the change, and first fixes each P2 finding that is not deferred | task-design: "`merge`, `approve` or `approve-with-nits` (plan): Tell the author in a round file to start the change" | review-round: "For a review of a plan, "Plan review" has them" | no rule | no rule | no rule |
| `changes-requested` for a plan | In the same team. The author fixes the plan and writes no code, then the next round for the plan. At the limit, the user decides | task-design: "The author fixes the plan and writes no code. Then ask for the next round for the plan" | review-round: "rounds for the plan, or" | no rule | no rule | no rule |
| A `blocked` review, of a plan or of the change | The lead gives the missing input, or asks the user | no rule | brief-report: "`blocked` (report or review): Read `OPEN`" | no rule | no rule | no rule |
| `approve` for the change | On to the landing check | task-design: "It is never the verdict or the review that a landing needs" | review-round: "`approve` (review): Rewrite `status.md`; go on to the landing check." | no rule | no rule | no rule |
| `approve-with-nits` for the change | The rule for P2 findings, then the landing check | no rule | review-round: "`approve-with-nits` (review): Do what "P2 findings" says." | no rule | no rule | no rule |
| `changes-requested` for the change | A fix round, then a review round, up to the limit | no rule | review-round: "`changes-requested` (review): Write a fix round file for the author of the change" | no rule | no rule | no rule |
| `merge` for the change | The landing check | no rule | merge-verdict: "defer its P2 findings (see "P2 findings") and do the "Landing check"" | no rule | no rule | no rule |
| `no merge` for the change | A fix round, then a review round if there is a reviewer, then a new verdict | no rule | merge-verdict: "Then ask for a new verdict on the whole task branch." | lead-trial: "If a verdict finds a new P1 of the same kind as an earlier one, stop" | no rule | no rule |
| `done` or `failed` in a report | `done`: the next member. `failed`: a round file with another approach | no rule | brief-report: "give the work to the next member or reviewer"; brief-report: "`failed` (report): Read `EVIDENCE`" | no rule | no rule | no rule |
| `no merge` of a plan review | The author fixes the plan and starts. No second plan review. The first review of the change checks the fixes | task-design: "Ask for no second plan review." | merge-verdict: ""Plan review" has the rules for its `VERDICT`" | no rule | no rule | no rule |
| The plan review and the limit of verdicts | It does not count, and it is never the verdict or the review of a landing | task-design: "A plan review does not change the count of the `no merge` verdicts" | merge-verdict: "Count the `no merge` verdicts on the whole task branch in a row." | no rule | no rule | no rule |
| The first review | The risks first. It also checks the findings that its brief gives | task-design: "probe them first, before the rest of the review" | review-round: "Check each finding that your brief gives in `OPEN FINDINGS`, and in a later round also" | no rule | 50-process-feedback: "This repository adds nothing to it." | no rule |
| The first verdict in a team with no reviewer | The order of the verdict, with the risks first when it attacks the work | task-design: "When you attack the work, start with the top risks that your brief names." | adversarial-reviewer: "Work in this order:" | no rule | no rule | no rule |
| A fix round | Each finding and every other case of its kind. Here also the exact search command | no rule | brief-report: "asks for the fix of each finding and of every other case of the same kind" | lead-trial: "a fix round file gives the exact search command" | no rule | quality: "For each P0 and P1 finding, write a failing test before the fix." |
| A fix round with answers of the user | Each point with more than one reading is an open question | no rule | brief-report: "write each point with more than one reading as an open question in its report"; definition-of-done: "more than one reading, do not choose one" | no rule | no rule | no rule |
| A second finding of one kind | Fix it. Here a new P1 of the same kind in a verdict also stops the lead | task-design: "Another rule tells you to ask the user." | review-round: "When a finding has a kind with 2 or more rows from earlier rounds" | lead-trial: "If a verdict finds a new P1 of the same kind as an earlier one, stop" | no rule | no rule |
| A third and a fourth finding of one kind | The fix round file names a generated test or a check. The stop of this project holds too | no rule | review-round: "its fix round file asks for a generated test over each place" | lead-trial: "and ask the user for a systematic fix." | no rule | quality: "stop the loop. Add a systematic test, and tell the owner." |
| A needed follow-up item from a member | The member reports it, and the lead records it: a row, and here also an item | no rule | brief-report: "Do not add it to a list of open work of the project"; review-round: "A needed follow-up item that a member reports gets such a row too." | lead-trial: "For each follow-up item that a member reports, write the item as section 13.3"; backlog-rows: "The lead writes each item and gives it its ID." | 50-process-feedback: "The proposed follow-up task of a deferred finding is a backlog item." | no rule |
| A deferred P2 finding | The lead defers it. The user sees it in the list before the landing | no rule | review-round: "You can defer a P2 finding."; review-round: "with each deferred one as a proposed follow-up task" | lead-trial: "For each review finding that you defer, follow "Small review findings"" | 50-process-feedback: "The lead defers a P2 finding as a lead ruling" | quality: "For a P2 finding, follow "P2 findings" of the core protocol" |
| An item after the `merge` | A row now. Here the item goes in the next task | no rule | review-round: "Defer each P2 finding of the `merge` verdict that the landing check needs" | lead-trial: "goes where section 13.3 of the process page says" | 50-process-feedback: "It goes in the first commit of the next task of the same run." | no rule |
| The landing question with a finding that is "fix claimed" | No landing before it is verified, deferred or waived. With no member that can verify, the user gets the list | no rule | review-round: "It prints each finding that is still `open` or `fix claimed`"; review-round: "correct each problem before you land"; review-round: "With neither, its output is your list" | no rule | no rule | no rule |

Here "the three cases" are those of "Questions after the batch": a change of the safety, the
scope or an earlier decision; an input that only the user has; another rule that asks. When a
project text adds to a core text, both hold, and the answer names the added part.

## 7. What each added sentence needs

The table has the 102 sentences and list items that the change adds to
`library/`. `DATA/sentences.py` finds them. No row needs a file, a member or a rule that a
team with only the core does not have.

| | Text | Sentence | It needs | The core text that gives it |
|---|---|---|---|---|
| 1 | task-design | Do these steps in this order at the start of each task, before you decide its design and before the first brief of a member that changes files: | the start of a task | `lead.yaml`, step 1 |
| 2 | task-design | List the edge cases of the task in `log.md`: odd input, the states of a file (missing, read-only, a link, a folder), the platforms, the users (for example root), and how other tools treat the same input. | `log.md` | `lead.yaml`, step 1; template `log` |
| 3 | task-design | Do not wait for a review to find them. | nothing | none needed |
| 4 | task-design | Give the list in the first brief of each member that changes files. | a first brief | `brief-report#lead` |
| 5 | task-design | Name the 2 or 3 top risks of the task in `log.md`. | `log.md` | template `log` |
| 6 | task-design | Give them in the field `MEMBER GOAL` of the brief of the plan review, and of the brief of the first review of the change. | the field `MEMBER GOAL` | the three brief templates |
| 7 | task-design | In a team with no reviewer, the first verdict on the change takes the place of that review. | a verdict | `merge-verdict#lead`; the team without a reviewer |
| 8 | task-design | Ask the user, in one batch, each question of the edge cases and of the open points of the design that needs a decision of the user. | a user | `lead.yaml`, step 4 |
| 9 | task-design | Write each answer in `log.md`. | `log.md` | template `log` |
| 10 | task-design | If there is no such question, go on. | nothing | none needed |
| 11 | task-design | After the batch, decide each open point and each edge case yourself. | nothing | none needed |
| 12 | task-design | This holds also for the question of a report that is `needs-decision`, and for each owner question that a review or a verdict asks. | `needs-decision`; the owner questions of a review and a verdict | templates `report`, `review`, `verdict` |
| 13 | task-design | Write each decision in `log.md` as a lead ruling, with its reason and its cost if it is wrong. | a lead ruling | template `change-brief`, field `LEAD RULINGS`; template `log` |
| 14 | task-design | Ask the user at once only when one of these is true: | a user, and the other core rules that ask | `review-round#lead`, `merge-verdict#lead` |
| 15 | task-design | The decision changes the safety or the scope of the task, or an earlier decision of the user. | a user, and the other core rules that ask | `review-round#lead`, `merge-verdict#lead` |
| 16 | task-design | Only the user can give the input. | a user, and the other core rules that ask | `review-round#lead`, `merge-verdict#lead` |
| 17 | task-design | Another rule tells you to ask the user. | a user, and the other core rules that ask | `review-round#lead`, `merge-verdict#lead` |
| 18 | task-design | You decide if a task needs a written plan. | nothing: the lead decides if there is a plan | none needed |
| 19 | task-design | A small task needs none, and a task with no plan has no plan review. | nothing: the lead decides if there is a plan | none needed |
| 20 | task-design | Each plan gets its review before any code: | a plan | only when there is one |
| 21 | task-design | With an adversarial reviewer, ask for one plan review, in a single round. | an adversarial reviewer; the bullet says so | "Landing check" says how to find the members |
| 22 | task-design | Write its brief from the template of a verdict brief, with `REVIEW SCOPE: the plan` and the next `VERDICT NUMBER`. | the template `verdict-brief` and its two fields | `library/task-templates/verdict-brief.md` |
| 23 | task-design | Name the plan, what the design says about it, the decisions of the user and the top risks. | the plan and the decisions | template `verdict-brief` |
| 24 | task-design | "Merge verdict" says which files the member may not get, and what a fresh context is: both hold here too. | "Merge verdict" | `merge-verdict#lead`, included by the same persona |
| 25 | task-design | With a reviewer and no adversarial reviewer, ask for a round for the plan, with `REVIEW SCOPE: the plan` in its brief. | a reviewer; the bullet says so | template `review-brief`, field `REVIEW SCOPE` |
| 26 | task-design | Name there also the decisions of the user and the top risks. | a reviewer; the bullet says so | template `review-brief`, field `REVIEW SCOPE` |
| 27 | task-design | "Review round" says how you count these rounds, and what you do at their limit. | "Review round" | `review-round#lead`, limit `plan_rounds` |
| 28 | task-design | With no reviewer and no adversarial reviewer, the plan has no review. | nothing | none needed |
| 29 | task-design | Put the findings of a plan review in `findings.md`. | `findings.md` | `review-round#lead` |
| 30 | task-design | These are the rules for its `VERDICT`: | a round file | `brief-report#lead` |
| 31 | task-design | `merge`, `approve` or `approve-with-nits` (plan): | a round file | `brief-report#lead` |
| 32 | task-design | Tell the author in a round file to start the change, and to fix first each P2 finding that you do not defer. | a round file | `brief-report#lead` |
| 33 | task-design | `changes-requested` (plan): | a round file | `brief-report#lead` |
| 34 | task-design | Send the findings to the author in a round file. | a round file | `brief-report#lead` |
| 35 | task-design | The author fixes the plan and writes no code. | a round file | `brief-report#lead` |
| 36 | task-design | Then ask for the next round for the plan. | a reviewer; only it writes this value | `review-round#lead` |
| 37 | task-design | `no merge` (plan): | a round file | `brief-report#lead` |
| 38 | task-design | Send the findings, and each unchecked item that asks for a change of the plan, to the author in a round file. | a round file | `brief-report#lead` |
| 39 | task-design | The author fixes the plan and then starts the change. | a round file | `brief-report#lead` |
| 40 | task-design | Ask for no second plan review. | nothing | none needed |
| 41 | task-design | The first review of the change checks these fixes: give the IDs in its `OPEN FINDINGS`. | a review brief with `OPEN FINDINGS` | template `review-brief` |
| 42 | task-design | In a team with no reviewer, the first verdict on the change checks them, as "Merge verdict" says. | a verdict; the sentence names the team | `merge-verdict#lead` |
| 43 | task-design | A plan review does not change the count of the `no merge` verdicts. | the count | `merge-verdict#lead`, limit `no_merge_verdicts` |
| 44 | task-design | It is never the verdict or the review that a landing needs. | "Landing check" | `review-round#lead` |
| 45 | task-design | A round file after it is not the one fix round that "P2 findings" allows in a team with no adversarial reviewer. | "P2 findings" | `review-round#lead` |
| 46 | task-design | If your brief names the top risks of the task, probe them first, before the rest of the review. | a brief; "if" or "that your brief names" | `task-design#lead` |
| 47 | task-design | When you attack the work, start with the top risks that your brief names. | a brief; "if" or "that your brief names" | `task-design#lead` |
| 48 | task-design | For a plan, write `merge` when it has no P0 and no P1 finding. | a `merge` and its probe | the persona `adversarial-reviewer` |
| 49 | task-design | A plan has no changed behavior yet, so a probe of a claim of the plan against the repository is the probe that a `merge` needs. | a `merge` and its probe | the persona `adversarial-reviewer` |
| 50 | plan-questions | When your brief says `REVIEW SCOPE: the plan`, you review a plan before any code. | the field `REVIEW SCOPE` | templates `verdict-brief`, `review-brief` |
| 51 | plan-questions | Break the design, do not proofread it. | nothing | none needed |
| 52 | plan-questions | After the risks, ask these questions: | a repository and a plan | `task-design#lead` |
| 53 | plan-questions | **The scope boundary.** Where does the change stop, and what is explicitly out? | a repository and a plan | `task-design#lead` |
| 54 | plan-questions | **A different place.** Does it work from a fresh checkout, from a subfolder and on each platform that the project supports? | a repository and a plan | `task-design#lead` |
| 55 | plan-questions | **Empty or malformed input.** What does an empty line or section do, or a form with two readings? | a repository and a plan | `task-design#lead` |
| 56 | plan-questions | **Real data.** Does each new check pass on the repository as it is today, not only on the fixtures? | a repository and a plan | `task-design#lead` |
| 57 | plan-questions | **What it breaks.** Which rule, test or prompt that exists does it contradict? | a repository and a plan | `task-design#lead` |
| 58 | plan-questions | **The procedure to its end.** Does each new or changed procedure run to its end, with each step in the state that the step before it leaves, and also when there is nothing to do? | a repository and a plan | `task-design#lead` |
| 59 | plan-questions | In each finding, name the risk or the question that found it. | nothing | none needed |
| 60 | findings | Write one row for each finding, on one line, and write a backslash and a pipe for a pipe in a cell. | nothing | none needed |
| 61 | findings | "Findings register" in the prompt of the lead has the rules for each column. | "Findings register" | `review-round#lead` |
| 62 | review-round | Keep each finding of a task in `findings.md` of the task folder, in the table of the template `{{team.task_templates_dir}}/findings.md`. | the template `findings` | this change |
| 63 | review-round | A needed follow-up item that a member reports gets such a row too. | the report of a member | `brief-report#member` |
| 64 | review-round | The kind is a short name for the mistake, for example `limit not tested`. | the column Kind | template `findings` |
| 65 | review-round | Read the kinds in the table before you write one, and use the same words for the same mistake. | the column Kind | template `findings` |
| 66 | review-round | No other member decides this, also not you. | a review or a verdict file | `review-round#reviewer`, `merge-verdict#adversarial-reviewer` |
| 67 | review-round | The evidence in the row names the file of that review or verdict. | a review or a verdict file | `review-round#reviewer`, `merge-verdict#adversarial-reviewer` |
| 68 | review-round | A verdict has no finding IDs of others: its `met` for the item of `DONE WHEN` that you wrote for the fix is the confirmation. | the `DONE WHEN` of a verdict brief | `merge-verdict#lead` |
| 69 | review-round | When a finding has a kind with 2 or more rows from earlier rounds, its fix round file asks for a generated test over each place where the mistake can occur, or, where no test fits, for a check that finds each case. | the field `OPEN FINDINGS` of a round file | template `change-brief` |
| 70 | review-round | Name it in `OPEN FINDINGS`, on a line `Generated test for <ID>: <the test or the check>`. | the field `OPEN FINDINGS` of a round file | template `change-brief` |
| 71 | review-round | `agent-team task check` refuses the file without this line. | `agent-team task check` | `brief-report#lead`: on the `PATH` |
| 72 | review-round | These are the rules for the other values of the `VERDICT` of a review of the change. | "Plan review" | `task-design#lead` |
| 73 | review-round | For a review of a plan, "Plan review" has them: | "Plan review" | `task-design#lead` |
| 74 | review-round | Check each finding that your brief gives in `OPEN FINDINGS`, and in a later round also each open finding of your earlier rounds. | the field `OPEN FINDINGS` | template `review-brief` |
| 75 | review-round | In each team, update `findings.md` and `status.md` before you land. | `findings.md`, `status.md` | `review-round#lead`; template `status` |
| 76 | review-round | If the task has a `findings.md`, a review or a verdict, run `agent-team task check --landing '{{team.work_dir}}/<task id>'`. | `agent-team task check --landing` | this change |
| 77 | review-round | It prints each finding that is still `open` or `fix claimed`, and each `verified` one whose evidence names no review and no verdict. | `agent-team task check --landing` | this change |
| 78 | review-round | With a reviewer or an adversarial reviewer, correct each problem before you land. | a reviewer or an adversarial reviewer; the sentence says so | "Landing check" |
| 79 | review-round | With neither, its output is your list of the findings that are not verified. | nothing | none needed |
| 80 | review-round | Then give the user | the rulings in `log.md`, and a user | `task-design#lead` |
| 81 | review-round | the list of all P2 findings with their states, with each deferred one as a proposed follow-up task, and the list of your lead rulings, with each owner question of a review or a verdict. | the rulings in `log.md`, and a user | `task-design#lead` |
| 82 | review-round | The user can change a ruling before the landing. | the rulings in `log.md`, and a user | `task-design#lead` |
| 83 | review-round | Land only after the user answers each question that "Questions after the batch" leaves to the user. | the rulings in `log.md`, and a user | `task-design#lead` |
| 84 | review-round | When the user then tells you to land, that also approves both lists. | the rulings in `log.md`, and a user | `task-design#lead` |
| 85 | brief-report | `Fix round <n>` or `Review round <n>`, with the number of the file name, or `Verdict <n>`, with the `VERDICT NUMBER` of the brief. | the two fields | templates `change-brief`, `review-brief`, `verdict-brief` |
| 86 | brief-report | Each fix round file asks for the fix of each finding and of every other case of the same kind, in code, comments, docs and tests, and names what to search for. | a round file | `brief-report#lead` |
| 87 | brief-report | Do not limit a fix to the docs or to the code, unless the user decided that. | a round file | `brief-report#lead` |
| 88 | brief-report | A round file that brings answers of the user asks the member to write each point with more than one reading as an open question in its report, not as a ruling. | a round file | `brief-report#lead` |
| 89 | brief-report | Answer the question in the next round file. | "Questions after the batch" | `task-design#lead` |
| 90 | brief-report | When the brief, the plan and the earlier owner decisions do not answer it, follow "Questions after the batch". | "Questions after the batch" | `task-design#lead` |
| 91 | brief-report | If you are not the lead and you find a needed follow-up item (a gap, or work for a later task), write it in your output file, with its content and its source. | an output file | `brief-report#member` |
| 92 | brief-report | Do not add it to a list of open work of the project, for example a backlog page or a tracker: the lead records it. | nothing: the page and the tracker are examples | none needed |
| 93 | merge-verdict | The review of a plan is no merge verdict: | "Plan review" | `task-design#lead` |
| 94 | merge-verdict | "Plan review" has the rules for its `VERDICT`. | "Plan review" | `task-design#lead` |
| 95 | merge-verdict | When you run `agent-team task check`, name your verdict file: a check of the whole folder also reads files that you may not read. | the deny rules of the persona | the persona `adversarial-reviewer` |
| 96 | lead.yaml | Then do "Edge cases, risks and questions". | the headings of the protocols | the includes of `lead.yaml` |
| 97 | lead.yaml | Then write the first brief of each member, as "Briefs and reports" and "Plan review" say. | the headings of the protocols | the includes of `lead.yaml` |
| 98 | change-brief | DEPENDENTS: <for each thing that the change adds, changes, moves, renames or removes, also each copy of a changed rule and each other use of a name: what depends on it, with "change" or "keep: (reason)" for each hit. | the header of a brief | the brief templates |
| 99 | change-brief | One search for one list, each as an item "- Search: (command); hits: (count at the start tip); must find: (a place that the search must find)". | the header of a brief | the brief templates |
| 100 | change-brief | Or none: (reason)> | the header of a brief | the brief templates |
| 101 | change-brief | LIMITS: (the limits of the member: the files it may change, the commands it may run, and, for a folder that is out of bounds, the files in it that may still change) | the header of a brief | the brief templates |
| 102 | verdict-brief | ROUND: <first brief, or Verdict (n) for a round file, where (n) is the VERDICT NUMBER> | the header of a brief | the brief templates |

## 8. The upgrade of another project

- A project whose own lead persona does not extend `core:personas/lead` gets an error at
  `validate`: `member reviewer: protocol task-design: role reviewer needs a member with the
  role lead`. The repair is one more include, `core:protocols/task-design.md#lead`. ADR 0049
  has the same rule for `merge-verdict`.
- A project template that replaces `change-brief` or `verdict-brief` still passes: no field
  line is added, moved or removed.
- A project template with the name `findings` replaces the new core one. It has no field
  lines, so the build checks nothing in it. `task check` reads the columns of the file.
- A brief that an old template gave is refused as in section 4.2.

## 9. Acceptance criteria

Each test is written first and fails on the start tip. "New" is a new test.

| ID | Serves | Criterion | Test, and why it fails first |
|---|---|---|---|
| C1 | T2 | The lead lists the edge cases and the 2 or 3 top risks before the first brief of a member that changes files | `TestContractRules`, rows for `task-design#lead`: the text is not there |
| C2 | T2 | The first review and the plan review probe the risks first | `TestContractRules`, rows for the two other roles |
| C3 | T2, T4 | The text is right in each of the six teams of section 5, with one next step for each value of the `VERDICT` of a plan review | `TestPlanReviewInEachTeam` (new): for each team, it finds the sentence of section 5 and the step of each value that its member can write. It runs on the team table of `TestLandingCheckNamesEachTeam`, which has these six teams and two more, and counts 8 teams and 16 pairs of a team and a value |
| C4 | T3 | One batch before the design, then lead rulings, and three cases for the user | `TestContractRules`; `TestLandingCheckNamesEachTeam` for the list of rulings |
| C5 | T4 | Each plan gets one review before code, with a rule for each value of its `VERDICT` | `TestContractRules`; `TestLeadRoutesVerdicts` gets the three rules of a plan |
| C6 | T4 | The six questions are in the core, in the prompt of each role that can review a plan, and the project list can be empty | `TestContractRules`; `TestAttackListProblems` with a table that has no row |
| C7 | T5 | A fix round file asks for each case of the same kind | `TestContractRules`, `brief-report#lead` |
| C8 | T6 | A member reports a follow-up item, and the lead records it | `TestContractRules`, `brief-report#member` and `review-round#lead` |
| C9 | T6 | Answers of the user: each point with more than one reading is an open question | `TestContractRules`, `brief-report#lead` |
| C10 | T7 | The stop of rule 6 and the limit `I-2` are in the project, and not in the core | `TestCoreHasNoStopForKind` (new) passes on the start tip, because the core has no such text. So its red run is a mutant that adds the sentence to `review-round` |
| C11 | T8 | The core has the template `findings` with the six columns | `TestCoreHasTemplates`, and `TestFindingsTemplateColumns` (new), which compares the template with the columns of the code |
| C12 | T8 | The form of the register | `TestCheckRegister` (new): one case for each message and each "must pass" of section 4.1 |
| C13 | T8 | A repeated kind needs the line for the test | `TestCheckRepeatedKind` (new): the cases of section 4.3, with each form of an ID |
| C14 | T8 | `status.md` and `log.md`, also in the middle of a task | `TestCheckStatus` and `TestCheckLog` (new) |
| C15 | T8 | `--landing` finds each `open` and `fix claimed` row, and a `verified` row with no file | `TestCheckLanding` (new), and `TestTaskCheckCommand` for the flag, its usage error and the exit codes |
| C16 | T8 | No message has the text of a finding | `TestRegisterMessagesHideFindings` (new): a register with a marked word in each finding, and the word is in no message |
| C17 | T9 | The template asks for each copy, "change" or "keep", and one search for one list | `TestChangeBriefDependents` (new): it fails when a part of the text is missing |
| C18 | T9 | A search with no place is refused | `TestCheckDependentsSearch` (new) |
| C19 | T10 | `ROUND` is compared with `VERDICT NUMBER`, and the message has both | `TestCheckRounds`, new cases |
| C20 | T11 | The three lists name the protocols | `TestRulePointers` for section 9, the marks of the steward and of rule 23. No test reads the sentence of "Review rule tests": it is docs only |
| C21 | T12 | No project copy of a moved rule stays | `TestRuleOneHome`: the first words of each moved rule go in the list of words that are nowhere. It fails while a copy is there |
| C22 | T12 | The core text names no trial, lesson or project path | `TestCoreLibraryIsGeneral`. It fails on its count of files only, so the red run of this criterion is a mutant with a lesson ID in `task-design.md` |

T1 is done (`57549d1a`). T13 is a step of the lead.

## 10. The tests that fail, the goldens and the prompts

`go test -skip '^TestBuildUnder200ms$' ./...` (the timing test depends on the load) on the copy with
the whole design has 45 failing tests
(`DATA/design-tests.txt`). No other test fails.

| Tests | Why | What changes |
|---|---|---|
| `TestGoldenCoreOnly`, `TestGoldenLayered` | the prompts, two templates and the manifest change | written again (generated) |
| `TestCoreHasTemplates`, `TestTaskTemplatesCore`, `TestTaskTemplatesReadErrors`, `TestTaskTemplateNewBriefHeader`, `TestTemplatesOverrideByName`, `TestTemplateNamesAreKinds`, `TestTemplatesHaveNoVariables`, `TestTemplatesStartWithTitle`, `TestPromptTemplateNamesExist`, `TestManifestTaskTemplates`, `TestBuildCopiesTemplates` | 10 templates and not 9 | the list and the count |
| `TestCoreProtocols`, `TestFragmentsAreIncluded`, `TestCoreLibraryIsGeneral`, `TestSharedPhrases`, `TestSourcesListed`, `TestPromptSourcesTwoMembersOnePersona`, `TestMemberRoles` | a fifth protocol file with three sections | the list and the count |
| `TestCoreNeedsOfProjectPersonas` | a project with its own lead persona needs the new role | the case shows the new error, and a case shows the repair |
| `TestReviewRulesHaveOneHome` | the sentence on `OPEN FINDINGS` starts with a capital letter now (V1-4) | the mark of the sentence |
| `TestContractRules`, `TestContractRulesCoverProtocols` | changed and new sentences | the rows; written first, they are the red run of the text |
| `TestLandingCheckNamesEachTeam` | the landing check has 7 paragraphs and not 6 | the count, and the two sentences for a team with and without a reviewing member |
| `TestProjectPatchesBuild`, `TestProjectRulesHaveMarks` | project rules that go or get shorter | the marks and the count of rules (38 to 37) |
| `TestRulesOfATask`, `TestRulePointers`, `TestMeasureRows` | sentences of 13.4 to 13.6 that move; the steward rule; the row of `findings.md` | the sentences that stay; the moved ones go to `TestContractRules` |
| `TestPlanAttackList` | a table with no question | `attackListProblems` accepts a table with its header and no row, and still refuses a file with no table |
| `TestProblemKinds`, `TestParseTaskFileName`, `TestCheckNoFiles`, `TestCheckScanSkips`, `TestCheckSkipsOlderFiles`, `TestCheckLayout`, `TestCheckNamedFiles` | six new kinds; the command reads three more files | the expected kinds and files; `notes.md` takes the place of `log.md` as the file that is not read |
| `TestRoundNumberIsNamed`, `TestCheckVerdictBriefs`, `TestCheckRounds` | `ROUND` of a verdict is its `VERDICT NUMBER` | the fixtures get one number |
| `TestUsage`, `TestTaskCheckUsage`, `TestTaskCheckCommand`, `TestTaskCheckCommandNoFiles` | the usage line; `log.md` is a file that is read | the text and the file names |

The 16 golden files that change, below `internal/session/testdata/golden/`:

- `core-only/machines/local/adversarial-reviewer/claude/system-prompt.md`
- `core-only/machines/local/developer/claude/system-prompt.md`
- `core-only/machines/local/lead/claude/system-prompt.md`
- `core-only/machines/local/reviewer/claude/system-prompt.md`
- `core-only/machines/local/task-templates/change-brief.md`
- `core-only/machines/local/task-templates/verdict-brief.md`
- `core-only/manifest.json`
- `layered/machines/local/adversarial-reviewer/claude/system-prompt.md`
- `layered/machines/local/developer/claude/system-prompt.md`
- `layered/machines/local/lead/claude/system-prompt.md`
- `layered/machines/local/task-templates/change-brief.md`
- `layered/machines/local/task-templates/verdict-brief.md`
- `layered/machines/local/tester/claude/system-prompt.md`
- `layered/manifest.json`
- `core-only/machines/local/task-templates/findings.md` (new)
- `layered/machines/local/task-templates/findings.md` (new)

The merged prompt of each member, from `agent-team explain`, is in `DATA/prompts-before/` and
`DATA/prompts-after/`. The changed lines are in `DATA/prompts-before-after.txt`. The table
counts the words of the output of `explain`.

| Member | Before | After |
|---|---|---|
| `lead` | 10707 | 11644 |
| `developer` | 7201 | 7249 |
| `developer-2` | 7200 | 7248 |
| `reviewer` | 6796 | 7025 |
| `reviewer-2` | 6795 | 7024 |
| `adversarial-reviewer` | 7376 | 7668 |
| `process-steward` | 5725 | 5805 |

## 11. The files

The changed files are those of section 2, the 16 goldens,
`.agent-team/agent-team.lock`, the tests of section 10, and these:

- `internal/taskfile/`: the new files `register.go`, `leadfiles.go` and `landing.go`; `check.go`, `items.go`, `names.go`,
  `kinds.go` and `values.go`.
- `cmd/agent-team/commands.go` and `main.go`: the flag and the usage line.
- `README.md`: the usage line, the files that the command reads, the includes of a reviewer and of a
  lead persona of a project, and what the lead asks the user.
- The four templates with the field `REVIEW SCOPE`, and the rule for the scope in the role
  `reviewer` of `review-round`: both name the plan too.
- `docs/90-decisions/0050-lead-files-and-task-design.md` and the index of the ADRs.
- The items `B-042`, `B-061`, `B-066`, `B-151` and `B-160`, which move to `done/`, and the two
  indexes from `make index`.

**ADR 0050** holds: the new protocol and why it is not a part of `merge-verdict`; the template
and its columns; the six problem kinds; the flag `--landing`; `ROUND` of a verdict; what
confirms a claimed fix; the decisions G4-D3, G4-D7 and G4b-D1 to G4b-D4. For each choice it
holds the reason and the rejected way, from the table of section 13 (G4b-R10). It amends:

| ADR | What changes |
|---|---|
| 0018 | the owner questions before a landing: the lead decides some of them, and lists its rulings |
| 0037 | `ROUND` of a verdict brief, the text of `DEPENDENTS`, a template for `findings.md`, and `task check` reads the three files of the lead |
| 0039 | a fifth core protocol |
| 0046 | the home of the rules for the risks, the batch and the plan review |
| 0049 | the columns of the register, the confirmation of a fix, and the list before the landing |

ADR 0035 does not change, because no deny or allow rule changes: the lead may run
`agent-team task check:*` already. ADR 0047 does not change: no file gets another place.

The places of the field `DEPENDENTS` are 167 lines: 57 change and
110 stay. `DATA/live-hits.txt` has the text of each line. Some lines of the field are
near its rule and do not state it.

| File | Lines | Answer |
|---|---|---|
| `.agent-team/personas/lead-trial.yaml` | 28 | change: the pointer to section 13.6 goes, the stop stays (G4b-D1) |
| `.agent-team/personas/lead-trial.yaml` | 66 | change: the list goes to the core |
| `.agent-team/personas/lead-trial.yaml` | 80 | keep: `I-102` stays (G4-D4) |
| `.agent-team/personas/lead-trial.yaml` | 83 | change: the list in the brief is core text; the socket and probe rules stay |
| `.agent-team/personas/lead-trial.yaml` | 98 | change: only the search command stays |
| `.agent-team/personas/lead-trial.yaml` | 177 | change: goes to `brief-report#lead` |
| `.agent-team/personas/lead-trial.yaml` | 219 | keep: the item files are of this project |
| `.agent-team/personas/lead-trial.yaml` | 222 | change: the report of an item is core text |
| `.agent-team/personas/lead-trial.yaml` | 264, 265 | keep: guidance of this repository |
| `.agent-team/personas/lead-trial.yaml` | 266 | change: names the protocols (G4-D7) |
| `.agent-team/personas/lead-trial.yaml` | 299 | change: rule 29 goes |
| `.agent-team/personas/lead-trial.yaml` | 313 | keep: what a process note is about |
| `.agent-team/personas/process-steward.yaml` | 72 | keep: the order of the steward |
| `.agent-team/personas/process-steward.yaml` | 159 | change: names the protocols, and says who writes the items of a batch |
| `.agent-team/personas/developer-done.yaml` | 17 | keep: `I-100` |
| `.agent-team/fragments/backlog-rows.md` | 3 | change: the core has the report of an item |
| `.agent-team/fragments/process-notes.md` | 28 | keep: process notes are no findings |
| `.claude/rules/quality.md` | 26 | keep: section 13.5 says how it fits |
| `.claude/rules/quality.md` | 124 | keep: it agrees with rule 6 and with the check of a kind |
| `docs/80-development/50-process-feedback.md` | 148, 151, 153 | keep: the record of an earlier split |
| `docs/80-development/50-process-feedback.md` | 185 | keep: process notes |
| `docs/80-development/50-process-feedback.md` | 470 | keep: section 6.4 of this project |
| `docs/80-development/50-process-feedback.md` | 573, 574, 583 | keep: the IDs, the ranks and `REVIEW SCOPE: the plan` stay as the measures read them |
| `docs/80-development/50-process-feedback.md` | 611 | keep: a plan review is still a verdict file |
| `docs/80-development/50-process-feedback.md` | 648, 650 | keep: another meaning of "batch" |
| `docs/80-development/50-process-feedback.md` | 978 | keep: the attack list of the project stays |
| `docs/80-development/50-process-feedback.md` | 1014, 1052 | change: names the protocols |
| `docs/80-development/50-process-feedback.md` | 1015 | keep: the project file |
| `docs/80-development/50-process-feedback.md` | 1160 | keep: 13.2 stays |
| `docs/80-development/50-process-feedback.md` | 1184 | keep: 13.3 stays |
| `docs/80-development/50-process-feedback.md` | 1200 | keep: the heading, which other texts link |
| `docs/80-development/50-process-feedback.md` | 1206, 1207 | change: moves |
| `docs/80-development/50-process-feedback.md` | 1214, 1215, 1219, 1222, 1226, 1232, 1238 | change: 13.5 keeps the parts of this repository |
| `docs/80-development/50-process-feedback.md` | 1245 | keep: the heading |
| `docs/80-development/50-process-feedback.md` | 1253 | change: moves |
| `docs/80-development/50-process-feedback.md` | 1286 | keep: 13.7 stays |
| `docs/20-config-generator.md` | 852, 860, 1205, 1208 | keep: the limit does not change |
| `docs/20-config-generator.md` | 1285 | keep |
| `docs/20-config-generator.md` | 2370, 2375, 2388 | keep: the rows; the new kinds get rows of their own |
| `docs/30-team-workflow.md` | 223 | keep |
| `docs/30-team-workflow.md` | 381, 382 | change: the text of `DEPENDENTS` |
| `docs/30-team-workflow.md` | 410 | keep |
| `docs/30-team-workflow.md` | 457 | keep |
| `docs/30-team-workflow.md` | 464, 469 | keep: the next number after a failed file is the same rule |
| `docs/30-team-workflow.md` | 512, 541 | change: the command reads the three files |
| `docs/30-team-workflow.md` | 569 | keep |
| `docs/30-team-workflow.md` | 600, 601 | keep: `open-fit` does not change |
| `docs/30-team-workflow.md` | 643, 661 | keep: the checks of the developer |
| `docs/30-team-workflow.md` | 733 | keep: another meaning of "batch" |
| `docs/30-team-workflow.md` | 1063 | keep |
| `docs/30-team-workflow.md` | 1099 | change: the rule for `needs-decision` |
| `docs/30-team-workflow.md` | 1136 | change: each round (V1-4) |
| `docs/40-orchestrator.md` | 220, 221, 439, 458, 506, 512, 615, 630, 1201 | keep: a design that is not built, or a record |
| `docs/40-orchestrator.md` | 742 | change: G4 is done |
| `docs/40-orchestrator.md` | 747 | keep |
| `docs/80-development/60-backlog-and-indexes.md` | 165, 196 | keep |
| `docs/80-development/60-backlog-and-indexes.md` | 197 | keep: the target stays while `B-151` or another item names it |
| `docs/80-development/backlog/B-159.md` | 18 | keep: the lead owns the item |
| `docs/80-development/backlog/B-195.md` | 18 | keep |
| `docs/80-development/backlog/B-212.md` | 27 | keep |
| `docs/80-development/backlog/B-216.md` | 23 | keep |
| `docs/80-development/backlog/B-218.md` | 25 | keep |
| `.agent-team/feedback/lessons/done/I-93.md` | 15 | keep: a record |
| `docs/80-development/40-backlog.md` | 241 | keep: a record |
| `docs/80-development/backlog/B-137.md` | 14 | keep: another item |
| `internal/schema/schema_test.go` | 146 | keep: the limit does not change |
| `internal/resolve/coreprotocols_test.go` | 33 | keep: the limit does not change |
| `internal/resolve/taskfiletext_test.go` | 116 | keep: the value of a review of the change |
| `library/personas/adversarial-reviewer.yaml` | 43 | keep: the attack is in step 2 of the order, and `task-design` says what comes first in it (V1-7) |
| `library/protocols/review-round.md` | 77, 78 | keep: the sentence before them names the review of the change (V1-1) |
| `library/protocols/review-round.md` | 85, 88 | keep: "Plan review" points to it |
| `library/protocols/review-round.md` | 141 | change: each round, not only a later one (V1-4) |
| `library/protocols/review-round.md` | 5 | keep: a reviewer has plan rounds in a team with no adversarial reviewer |
| `library/protocols/review-round.md` | 13 | change: the template |
| `library/protocols/review-round.md` | 36 | change: what counts as the confirmation |
| `library/protocols/review-round.md` | 45 | keep |
| `library/protocols/review-round.md` | 118 | change: the list of rulings, and `--landing` |
| `library/protocols/brief-report.md` | 24 | keep |
| `library/protocols/brief-report.md` | 48 | keep |
| `library/protocols/brief-report.md` | 59 | change: who decides |
| `library/fragments/definition-of-done.md` | 12, 28 | keep: the side of the developer |
| `library/fragments/work-folder.md` | 12, 33, 36 | keep |
| `library/personas/lead.yaml` | 38, 52 | keep |
| `library/personas/lead.yaml` | 60 | change: step 1 names the new section |
| `library/task-templates/change-brief.md` | 26 | change |
| `library/task-templates/verdict-brief.md` | 21 | keep: only `ROUND` changes |
| `internal/taskfile/values.go` | 26, 32, 41 | keep: the names |
| `internal/taskfile/items.go` | 214, 217 | keep: the new rule runs after it |
| `internal/taskfile/check.go` | 385, 387 | change: calls the check of the searches |
| `internal/taskfile/check.go` | 410, 527 | keep |
| `internal/taskfile/names_internal_test.go` | 65 | change: the file is read |
| `internal/taskfile/check_files_test.go` | 21, 109 | change |
| `internal/taskfile/check_layout_test.go` | 84 | change |
| `internal/taskfile/check_rounds_test.go` | 85, 128 | change: the fixture gets one number |
| `internal/resolve/contractrules_test.go` | 119 | change |
| `internal/resolve/contractrules_test.go` | 137, 138, 144, 287 | keep |
| `internal/resolve/gaterules_test.go` | 39, 350, 363 | keep |
| `internal/resolve/gaterules_test.go` | 129 | change: each round (V1-4) |
| `internal/resolve/projectlayer_test.go` | 261 | keep |
| `internal/resolve/projectlayer_test.go` | 278, 324, 365, 367 | change: the marks follow the text |
| `internal/resolve/projectlayer_test.go` | 401, 441, 539 | keep |
| `internal/resolve/taskrules_test.go` | 107, 114 | keep |
| `internal/resolve/taskrules_test.go` | 148, 155, 160, 180, 192 | change: the sentence moves |
| `internal/resolve/taskrules_test.go` | 166 | change |
| `internal/resolve/taskrules_test.go` | 418 | keep: old words that must stay away |
| `internal/resolve/taskrules_test.go` | 552 | change: an empty table passes |

The steward changes the lesson files. These lessons have a rule that this change moves or
builds: `L-20261222-547345`, `L-20261222-70fa32`, `L-20261222-8105ce`, `L-20261216-e03781`,
`L-20261216-f0a26a`, `L-20261219-05bd42`, `L-20261220-8fe88d`, `L-20261221-0da39d`,
`L-20261220-a35aa7`, `L-20261223-0c4147` and `I-99`.

## 12. Steps

Each step starts with its failing tests. After each step, `make check` passes. Section 2
says for each edit which step it is in.

1. The checks, in one commit: C11 to C19, the template `findings.md`, the text of "Findings
   register", the kind and the paragraph on `--landing` in `review-round`, the sentence on
   `ROUND` in `brief-report`, the two template edits, the sentence on `task check` in
   `merge-verdict`, and the pages that describe them. ADR 0050 comes with the parts on the
   checks, and with the marks of ADR 0037 and ADR 0049.
2. The rules of the lead, in one commit: C1 to C10 and C20 to C22, `task-design` with its
   fragment, the other core text, the project text, and the pages that name `task-design`. ADR
   0050 gets the parts on these rules, and ADR 0018, ADR 0039 and ADR 0046 their marks. The
   project copy goes in the same commit as the core text comes.
3. The five items and the two indexes, in one commit.

So no commit has two rules for one event, and no page describes a file that its commit does
not have.

Steps 1 and 2 each run `agent-team lock`, write the goldens again, and quote
`agent-team validate`.

The first mutants, one for each new condition of the code:

| Mutant | The test that must fail |
|---|---|
| `>= 2` earlier rows becomes `>= 3` | `TestCheckRepeatedKind` |
| rows of the same round count | `TestCheckRepeatedKind`, three rows of one round |
| `deferred` rows do not count | `TestCheckRepeatedKind` |
| the first named row counts in place of the last | `TestCheckRepeatedKind`, two named rows |
| an ID `N<n>` is a round of its own | `TestCheckRepeatedKind`, three `N` rows |
| a status that names its open finding is refused | `TestCheckStatus` |
| `R1-1` is found in `R1-10` | `TestCheckStatus`, a longer ID |
| `fix claimed` passes with `--landing` | `TestCheckLanding` |
| any file name is evidence, also of a file that is not there | `TestCheckLanding` |
| `must find: none` passes | `TestCheckDependentsSearch` |
| only the first item is checked | `TestCheckDependentsSearch`, the second search |
| the number of the file name counts for a verdict | `TestCheckRounds` |
| a message prints the cell of the finding | `TestRegisterMessagesHideFindings` |
| the rule for `changes-requested` of a plan goes | `TestPlanReviewInEachTeam` |

## 13. Choices

ADR 0050 will hold this table, with the reasons.

| Choice | Why this one | The other way, and what fails with it |
|---|---|---|
| A new file `protocols/task-design.md` with three roles | A plan review has other rules for the words `merge` and `no merge` than a verdict on the code. Each has its own section, so one word has one rule | More text in `merge-verdict`: two rules for one `VERDICT` in one section. A fragment: it cannot say that a reviewer needs a lead. The cost is one more include for a project with its own lead persona (section 8) |
| Edge cases and risks before the first brief of a member that changes files | A case that the lead finds late changes the design and the brief again. The risks tell the reviewers where to look first | A list from the first review: the code is written then, and each case is a fix round |
| Risks in the field `MEMBER GOAL` | Each brief has the field, so no format changes | A new field `RISKS`: each template of a project that replaces a core one would fail until it has the field |
| One batch of questions, then lead rulings | Each late question stops the task until the user answers. The list before the landing keeps the last word with the user | Ask each question when it comes: many stops. Never ask: the lead would change the safety or the scope alone, so three cases still go to the user |
| A plan review only when there is a plan, and the lead decides if there is one | The review finds a wrong design before code depends on it. A small task has no design to attack | A plan for each task: a small fix would need a plan, a fresh context and a review |
| One plan verdict, and none after `no merge` | The first review of the change reads the same places again, so it can check the fixes | A verdict until `merge`: rounds on a text before any code runs, and each needs a new process |
| With no adversarial reviewer, the reviewer gets rounds for the plan up to `plan_rounds` | A reviewer needs no new process for the next round, and it knows its findings. So a round costs less than wrong code | One round only: the limit `plan_rounds` would have no use. No rule for this team: an approved plan led to the landing check (V1-1) |
| The rules for a plan say `(plan)`, also for the values of a review | The lead reads one value and finds one rule | The rules of "Review round" for a plan too: `approve` there means "go on to the landing check" |
| The questions are a fragment that two roles include | Both can review a plan, and the questions have one home | The questions in each role: two copies. Only in the role of the adversarial reviewer: a team without it asks none |
| The plan review is a `verdict-brief` with `REVIEW SCOPE: the plan` | The template, the output file and its deny rules are there already | A template of its own: a new kind of file, with new names, checks and permissions for the same fields |
| A plan review does not count for `no_merge_verdicts` | The limit is about a branch that does not get ready. A plan has no such history | Counting it: one bad plan and one bad verdict would stop the task at the user |
| Six questions in the core, and an empty project file | They hold for each plan. The file is the place where this project adds a question after a finding escapes | All in the project file: a core team has no questions. No project file: a new question of one project would need a change of the core |
| Each fix round file asks for each case of the same kind | A fix of one place leaves the other places for the next round | Only the developer has the rule: a brief that limits the fix to one file then says something else |
| A member reports a follow-up item, and the lead records it as a row | One writer, so no two members change one list. The row is there in each team, and a backlog page is not | Each member writes the list of the project: edits of one file on two branches, and a page that a core team may not have |
| Answers of the user: more than one reading is an open question | A ruling of the member on an answer replaces the decision of the user | A ruling in the report: the lead sees it after the work is done |
| A template `findings` with six columns | The form was only a sentence, so a command could not read it. A table is one line for each finding | The eight columns of the archive: Source repeats the ID, and three columns say what Finding and Evidence can say. A file for each finding: only the lead writes them, so there is no conflict to avoid |
| The column Kind, in free words | A count of the mistake is only possible when the row names it. In one task a kind had 4 rows in 3 rounds, and two written rules did not stop it (`B-061`) | A fixed list of kinds: the core cannot know the mistakes of a project |
| The limit of 2 earlier rows, from one or more other rounds | Two earlier rows show that the mistake was in two places, and the new one shows that the fixes did not find each place. It does not matter if one round or two rounds found the first two | 1 row: the first time that a mistake comes back would already ask for a generated test. Count rounds and not rows: two finds in the first review and one in the second would pass, and `B-061` asks for rows. Rows of the same round count too: the first review alone could ask for it |
| All `N<n>` rows are one round | The ID names no round. Three rows of one report are one look at the work | Each `N` row is a round: the check refuses a good brief after one report (V1-3). A column for the round: the lead fills it for each row, only for this case |
| All states and ranks count | A deferred or a P2 row is the same mistake, also a follow-up item that was deferred | Only open P0 and P1 rows: a kind with deferred rows would start at 0 |
| The line `Generated test for <ID>:` in `OPEN FINDINGS` | The field is there, and it names the findings already | A new field: each older brief and each project template would lack it |
| The flag `--landing` | "fix claimed" is right in the middle of a task and wrong at its end. Only the caller knows which it is | A stage in `status.md`: the lead can forget to change it, and the check passes then. A refusal in each run: it stops good files. A new command: out of scope, and it reads the same files |
| `verified` needs the name of a review or verdict file that is there | One task landed with three fixes that were only claimed (`B-061`). A name can be checked | The finding ID in the verdict: the brief of a verdict gives no ID, so that the member is not led by an earlier review |
| `--landing` fails when there is nothing to check | A run over no file is no check | Exit 0: a wrong path to the folder would look like a pass |
| A run without `--landing` reads the three files too | They are task files, and a run with no name checks each task file. The lead can also name one of them after a change | Only with `--landing`: the lead has no way to see a wrong row before the end |
| The smallest checks for `status.md` and `log.md` | Each finds a mistake: a status that was not updated, and an entry that is not at the end | A check of each template field: all archived `status.md` files have the fields, so it would find nothing |
| `stale-status` lets a value name its open findings after `none` | 12 of 24 archived status files write it so, for example `none of rank P0 or P1`. A named finding is not lost | Only the exact word `none` counts: the real case of `2026-12-20-macos-tests` has more text, and would pass. Each value that starts with `none` counts: it refuses good files (V1-2) |
| Messages with lines, IDs and states only | The adversarial reviewer can run the command, and it may not read the findings | The text of the finding in a message: the command goes around a deny rule |
| A note for a register with no column Kind | An open task still lands with its older register | A refusal: it stops each open task at the upgrade (RK3) |
| `ROUND` of a verdict follows `VERDICT NUMBER` | Today one brief shows two numbers, and a reader must find out which is right. That is so in 19 archived briefs | The number of the file for both: a plan review and a file that failed the form check make the two numbers differ |
| `Search:` and `must find:` as fixed words | A search with a wrong pattern finds nothing and looks like "no dependents". A known place shows that it works | Guess a search from free text: the first draft refused good briefs (section 4.3). No check: the rule is a sentence that nobody tests |
| `DEPENDENTS` asks for "change" or "keep" for each hit, and `LIMITS` for the files that may still change | A bare list of hits does not say what the developer does with them. A folder that is out of bounds can hold a dependent | The old text: each hit is a question, and a limit can forbid a change that the task needs |
| The steward needs the owner to change a protocol | A protocol file of the project changes the prompts of several members, as a persona does | No rule: the three lists would allow a change of a prompt as a record |
| No new permission or deny rule | The lead may run `agent-team task check` with any argument already, and no file gets another place | A rule for `--landing` alone: it repeats a rule that is there |

## Self-check

The four items are those of section 13.2 of the process page. The fifth is the event table.

- **Each rule has one home.** `TestSharedPhrases` on the copy with the design finds no shared
  phrase. Its two counts differ, because the core has four more texts. It does not read the
  project layer. For that, sections 3.1 to 3.3 have one answer for each rule, part and question.
  The first draft had 7 shared phrases, and the text is shorter for it.
- **Each task has a criterion and a test that fails first.** Section 9 has C1 to C22. T2 to T12
  each have one or more. C10 and C22 have a mutant in place of a failing test, and one part of C20
  is docs only. The rows say why.
- **Each count is computed, not typed.** `DATA/build_plan.py` fills in the counts of sections 2, 4.3,
  6, 7, 10 and 11. It stops when section 10 does not list the same tests as the run. I typed the
  49 briefs and the 7 phrases of the first draft from its outputs, the "38 to 37" rules from the
  test message, and the 8 teams with their 16 pairs.
- **Each changed file and its dependents are listed.** Sections 2 and 11. The script stops when
  the table does not have the same places as the field `DEPENDENTS`. The failing tests are the
  second check. Both miss a text that states a rule in other words and that no test reads.
- **The event table.** Section 6 has 30 events and 74 quotes. The script
  checks that each quote is in its text. It does not check that two quotes agree: I read each row
  for that. This reading found one conflict: the core sentence that the lead records each item,
  and the steward that writes the items of a batch. The steward prompt has a sentence for it now.
  It did not find V1-1, because the table had no event for an approved plan. Now it has one
  event for each value of the `VERDICT` of a report, a review and a verdict, for a plan and for
  the change.
- **Each reason of section 13 agrees with its rule.** I read each row again after V1-5. Two
  reasons were wrong: the limit of 2 rows, and why a run without `--landing` reads the three files.
