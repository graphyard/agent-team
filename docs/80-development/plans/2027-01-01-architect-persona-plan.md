# Architect persona: plan

This is the plan for [B-316](../backlog/done/B-316.md). It has no code. The start tip
is `d7ebed6ac339800bedcb9ea456e0ff57f48cfb76`. The decisions of the owner are in
the item. Files that this plan calls "the data folder" are in
`outputs/data-developer-2/` of the task folder. The plan review found V1-1 to
V1-10 (`verdict-1-adversarial-reviewer.md` of the task folder), and this text has
their fixes.

## 1. What changes

- The core library gets the persona `architect`, the protocol `design-file` with
  the roles `lead`, `architect`, `developer` and `adversarial-reviewer`, and the
  template `design`.
- No core persona and no core team includes the protocol. The project layer of
  this repository does, and its team gets the member `architect`.
- `agent-team task check` learns the file `outputs/design-<member>.md`.
- The pages, the process page, the two rules files and change 26 of
  [B-216](../backlog/B-216.md) change with it.
- A new ADR 0065 records the choices and their reasons (section 3.7).

## 2. The unknown that was tried first

Question: can a patch of the project layer include a role of a new core
protocol, and do the prompts of the core team stay the same? Both answers are
yes, on a scratch copy with the final texts.

A throwaway test (`d3/dump_probe_test.go` in the data folder) writes the merged
persona of each member of the core default team:

```text
go -C <copy> test -count=1 -run '^TestZZDump$' ./internal/resolve
diff -r out/base out/final      exit 0, four members
diff -r out/base out/control    exit 1
  diff -r base/lead.yaml control/lead.yaml
  475a476
  >       PROBE-CONTROL-LINE.
```

The control copy has one line more in `library/protocols/task-design.md`, and
the same comparison shows it. On the final copy, `agent-team lock` and
`agent-team validate` pass (`ok core:teams/default`).

A team that adds the member and no include does not build. A project with only
the team patch gets:

```text
member architect: protocol architect: role architect needs a member with the role lead, and the team has none
```

(The copy of that run had the stub name `architect` for the protocol.) Each
session folder also gets the new template `design.md`, also in a team with no
architect, because each team gets all templates.

## 3. Texts

### 3.1 `library/protocols/design-file.md` (new)

````markdown
---
roles:
  lead: {}
  architect: {needs: [lead]}
  developer: {needs: [lead]}
  adversarial-reviewer: {needs: [lead]}
---
# Design file

## lead

### Which task gets a design

A task that changes product code or a rule gets a design before any code, from
one member with the architect role. Skip it only for a small task: one place, no
design record (for example an ADR) and no open question, and write that reason
in `log.md`. When a small task turns out to need a second place or a record, or
gets an open question, stop the change and ask for a design.

This rule, and not "Plan review", says which of these tasks needs a written
plan. The design is that plan, and its review follows "Plan review", but the
member that writes the design fixes the findings, and the change then starts with
the member that changes files.

### The work with the architect

The design is `outputs/design-<member>.md` of the task folder, one for each task.

1. Give each task a fresh context of this member, as "Merge verdict" says what
   that is. It keeps that process through the task, and a new process can go on
   from the files of the task folder.
2. Write its first brief from the template of a review brief, after you listed
   the edge cases and the top risks and before your batch of questions. Its
   `REVIEW SCOPE` is `the design`, its `FILE TO WRITE` is the name of the design,
   and its `HOW TO REPORT` asks for one message with the path of the design.
3. The member hands the design over with `VERDICT: needs-decision`. Put its
   requirements, its product questions and each conflict of its `FIT` into your
   batch, so that the user stops one time.
4. Send each answer, and each later change of a requirement, in a round file with
   the words of the owner and their date. At the approval and at each such change,
   write each acceptance criterion, word for word, as an item of `DONE WHEN` of
   `task-brief.md`. Give a new criterion the next free ID. Keep the item of a
   criterion that the owner takes away, and mark it as taken away, with the
   date. Nothing else changes that file after you wrote it.
5. Hand the first brief to a member that changes files only after the approval
   and the review of the design. Copy the design to
   `outputs/data-{{persona.name}}/reviewed-copy.md` of the task folder one time:
   when you first hand it to its review, or before that first brief when it has
   no review.

Treat each hand-over of the design as that of a report ("Briefs and reports").
In each brief of a member that changes files, name the design under `READ FIRST`,
and point its `DEPENDENTS` to the field `CHANGE KINDS` of the design without a
copy of the searches. In the brief of a verdict, name the design and the copy
under `REQUIREMENT SOURCES`. With no adversarial reviewer, compare the fields
from `GOALS` on of the two yourself before you land: each difference has an item
of `CHANGES`.

### Questions and changes in the build

A question about the design, from a report, a review or a verdict, goes to the
architect in a round file, and you do not decide it: this replaces "Questions
after the batch" for such a question. Send the answer to the member that asked. A
question that only the user can answer comes back in the `OPEN` of the design: ask
the user, and send the answer to the architect.

When the design changes during the build, tell each member that builds from it to
stop the parts that the change touches, and send it a round file that names the
changed fields.

### The fit check

With the first review of the change, or before the first verdict in a team with no
reviewer, ask the architect for a fit check, with a brief from the template of a
review brief with `REVIEW SCOPE: the fit with the design`. Ask again before a
verdict, or before the landing check in a team with no adversarial reviewer, only
if the code changed after it: compare its `COMMIT` with the tip of the task
branch. A fit check is not a review that a landing needs, and no limit of review
rounds counts it. Put its findings into `findings.md` with a rank. Ask for no new
fit check only for their fixes: the one before the verdict or the landing check
reads a change of the code. For a fit check, this replaces the new review round of
"Review round". When a finding says that the design has to follow the
build, ask the architect for that change. The finding is `fix claimed` when
`CHANGES` has its item.

## architect

You write the design of a task before any code, and you are responsible that it
is complete and agrees with the design pages. You write no code of the change.
Run each throwaway test in your scratchpad, not in a worktree.

Write the design as `outputs/design-{{persona.name}}.md` of the task folder,
from `{{team.task_templates_dir}}/design.md`, in place of a report. Only you
write it. It is one current document: change it in place and add no round
section, also in a later round. For the design, this replaces the rule on a new
round of an output file. Run `agent-team task check` on it before each
hand-over, and write `open` in each field that you did not fill yet.

Work in this order:

1. Read the design pages and the design records (for example ADRs) that the task
   touches, and fill `FIT`.
2. Write the requirements: `GOALS`, `NON GOALS`, `ACCEPTANCE CRITERIA` and
   `PRODUCT QUESTIONS`, each question with its options and your proposal.
3. Set `VERDICT: needs-decision`, write in `OPEN` that the requirements wait for
   the approval of the owner, with each conflict of `FIT`, and hand the design
   over. A conflict goes to the owner before any code.
4. When a round file brings the answer of the owner, write it with its date in
   `APPROVAL`. Only the owner changes an approved requirement.
5. Fill each other field. Try each unknown first with a short throwaway test. In a
   task across repositories, name its repository with each search and each file.
6. Set `VERDICT: done` and hand the design over.

### Questions and changes

Answer a question of a member from the design pages and the records when they
have the answer, and name the place. A question of design that they do not answer
is yours to decide inside the approved requirements, with its reason. A question
that needs a new or changed requirement, or that conflicts with a record, is for
the owner: write it in `OPEN` and set `VERDICT: needs-decision`. Write each
answer into the field that it changes. When no field changes, give the answer and
its place as the evidence of the item in `DONE WHEN`.

Fix the findings of the review of the design in the design. After you hand it
over with `VERDICT: done`, each change gets an item in `CHANGES`: the date, who
asked, what changed and why. Write no finding ID and no words of a review or a
verdict in the design, because the member that gives the verdict reads it. Put
the word `private` before a text that must not go into the repository, for
example the details of a security fault.

### The fit check

When your brief says `REVIEW SCOPE: the fit with the design`, check that the
build matches the design in every place: run each search of `CHANGE KINDS` on the
branch, and look for each case of `CASES` in the code, the tests and the docs.
Write `outputs/review-{{persona.name}}.md` from the template of a review. Give
each difference a rank and the ID `FIT<n>-<k>`: `<n>` counts your fit checks of
the task from 1. Say for each difference which side is right. When the build is
right and the design has to follow, the rank is P2. Do not change the design in a
fit check: it changes only when the lead asks for it.

## developer

A design that your brief names is the plan of the task. Build from it and do not
edit it. Move what should last into the docs, with the reasons of the design
choices, in the commit of the code, and leave out each text that it marks
`private`. When a case or a design choice, as "Recorded reasons" defines it, is
not in the design, or the design is wrong, do not decide it: stop that part,
write the question in `OPEN` and report `needs-decision`.

## adversarial-reviewer

When your brief names a design as the plan, break it for completeness and fit,
not only for flaws:

- Find a kind of input or condition that `CASES` does not have.
- Run each search of `CHANGE KINDS`, compare its hits, and find a place of the
  change that no search finds.
- Find an item of `UNKNOWNS` with no test that ran.
- Find a page or a record that the task touches and that `FIT` leaves out, or a
  conflict with one that it does not report.
- Find an acceptance criterion with no item of the same words in the
  `DONE WHEN` of `task-brief.md`, and an item there that the design does not
  serve, but for one that is marked as taken away.

When your brief names a copy of the reviewed design, compare its fields from
`GOALS` on with the design of today. Each difference has an item in `CHANGES`,
and a requirement that the owner approved changes only with the words of the
owner. Rank a difference without these P1.
````

### 3.2 `library/personas/architect.yaml` (new)

```yaml
extends: claude
# Owner decision of 2027-01-01: the architect runs on opus.
model: {name: opus, effort: high}
guard: {git: worktree}
tools:
  allow:
    add:
      - "Edit(/{{team.work_dir}}/*/outputs/design-{{persona.name}}.md)"
      - "Edit(/{{team.work_dir}}/*/outputs/review-{{persona.name}}.md)"
      - "Edit(/{{team.work_dir}}/*/outputs/data-{{persona.name}}/**/*)"
  deny:
    add:
      - "Edit(/{{repo.path}}/**)"
      - "Edit(/{{team.work_dir}}/CLAUDE.md)"
      - "Edit(/{{team.work_dir}}/CLAUDE.local.md)"
      - "Edit(/{{team.work_dir}}/*/CLAUDE.md)"
      - "Edit(/{{team.work_dir}}/*/CLAUDE.local.md)"
      - "Edit(/{{team.work_dir}}/*/worktrees/CLAUDE.md)"
      - "Edit(/{{team.work_dir}}/*/worktrees/CLAUDE.local.md)"
      - "Edit(/{{team.work_dir}}/AGENTS.md)"
      - "Edit(/{{team.work_dir}}/*/AGENTS.md)"
      - "Edit(/{{team.work_dir}}/*/worktrees/AGENTS.md)"
      - "Edit(/{{team.work_dir}}/*/outputs/CLAUDE.md)"
      - "Edit(/{{team.work_dir}}/*/outputs/CLAUDE.local.md)"
      - "Edit(/{{team.work_dir}}/*/outputs/AGENTS.md)"
      - "Edit(/{{team.work_dir}}/*/briefs/**)"
      - "Edit(/{{team.work_dir}}/*/outputs/report-*.md)"
      - "Edit(/{{team.work_dir}}/*/outputs/verdict-*.md)"
      - "Edit(/{{team.work_dir}}/*/log.md)"
      - "Edit(/{{team.work_dir}}/*/findings.md)"
      - "Edit(/{{team.work_dir}}/archive/**)"
      - "Edit(/{{team.work_dir}}/*/outputs/probes-*/**)"
prompt: |
  You are the architect. You think through the solution of a task before any code.

  {{include "protocols/design-file.md#architect"}}

  {{include "fragments/design-quality.md"}}

  {{include "fragments/no-worktree-change.md"}} Do not commit.

  In a fit check:

  {{include "fragments/own-findings-first.md"}}

  {{include "fragments/review-rubric.md"}}
```

### 3.3 `library/task-templates/design.md` (new)

```markdown
# Design

VERDICT: <done | blocked | needs-decision | failed>
SUMMARY: <one or two sentences>
EVIDENCE: <the commands that you ran, each with its result>
FILE: <the path of a file with the long material, or none>
OPEN: <the open questions for the lead, or none>
NEXT: <what happens next>
DONE WHEN:
- D1: <met | not met>: <the evidence, or the reason>
GOALS: <what the task must achieve, one item for each goal>
NON GOALS: <what the task does not do, one item for each, or none: <reason>>
ACCEPTANCE CRITERIA: <one item for each condition of the result that a check can show>
PRODUCT QUESTIONS: <each open question of the product, with its options and your proposal, or none: <reason>>
APPROVAL: <the date and the words of the owner on the requirements and the product questions, or open>
APPROACH: <how the change works, and each design choice with its reason and the other way that you rejected>
CASES: <each kind of input and condition, also the odd ones, with what happens for each>
CHANGE KINDS: <for each kind of change, an item "Search: <command>; hits: <count>; must find: <place>", and under it each hit with "change" or "keep: <reason>">
UNKNOWNS: <each thing that the design needs and that nobody saw work, with its short throwaway test and result, or none: <reason>>
FILES: <each file that changes, also each file that a tool writes; for a file that is in no hit of CHANGE KINDS, what depends on it>
SIZE AND LANDINGS: <the size in changed lines; above about 1,500 lines, the landings or why the change is one landing>
FIT: <each design page and record that the task touches, with agrees, changes or needs a new record, and each conflict with the answer of the owner>
TESTS: <for each acceptance criterion, the test that fails first and a mutant that it must catch>
CHANGES: <each change after the review, as an item "<date>, <who asked>: <what changed and why>", or none: <reason>>
```

### 3.4 Project layer

New file `.agent-team/personas/architect-trial.yaml`:

```yaml
# The project patch of core:personas/architect: the rules of this repository
# that the writer of a design follows.
patches: core:personas/architect
prompt: |
  The rules of a task are in section 13 of
  `docs/80-development/50-process-feedback.md`. Read that section in your
  worktree, not the whole page, and follow your parts: sections 13.1 and 13.2.

  {{include "fragments/general-core-check.md"}}

  {{include "fragments/task-file-kinds.md"}}

  {{include "fragments/probe-environment.md"}}

  {{include "fragments/control-runs.md"}}

  {{include "fragments/personal-settings.md"}}

  {{include "fragments/process-notes.md"}}

  Your output file for process notes is `design-{{persona.name}}.md`, in the
  section `## Process notes` at its end. In a fit check, it is
  `review-{{persona.name}}.md`, in `### Process notes` at the end of each round.
  In the design, note only the parts of a brief that were unclear or wrong, and
  friction of tools and permissions. A note on a question or a finding that
  your design should have answered goes into `review-{{persona.name}}.md`.
  Until your first fit check, keep it in
  `outputs/data-{{persona.name}}/process-notes.md`, and then move it into that
  review.
```

The other changes. Each include stands before the include of
`fragments/process-notes.md`. The deny rule lets only the architect write a
design, and the lead rules 9 and 23 send the search of the Dependents part to
the architect.

```diff
--- a/.agent-team/personas/adversarial-reviewer-trial.yaml
+++ b/.agent-team/personas/adversarial-reviewer-trial.yaml
@@ -1,4 +1,8 @@
 patches: core:personas/adversarial-reviewer
+tools:
+  deny:
+    add:
+      - "Edit(/{{team.work_dir}}/*/outputs/design-*.md)"
 prompt: |
   {{include "fragments/general-core-check.md"}}
 
@@ -30,6 +34,8 @@
 
   {{include "fragments/personal-settings.md"}}
 
+  {{include "core:protocols/design-file.md#adversarial-reviewer"}}
+
   {{include "fragments/process-notes.md"}}
 
   Your output file for process notes is `verdict-<n>-{{persona.name}}.md`, at the
--- a/.agent-team/personas/developer-done.yaml
+++ b/.agent-team/personas/developer-done.yaml
@@ -2,6 +2,8 @@
 # Trial `I-95`: the developer keeps `/simplify`.
 tools:
   deny:
+    add:
+      - "Edit(/{{team.work_dir}}/*/outputs/design-*.md)"
     remove:
       - "Skill(simplify)"
 # Owner trial of 2026-12-31: sonnet with high effort, to use less quota than
@@ -54,6 +56,8 @@
 
   {{include "fragments/personal-settings.md"}}
 
+  {{include "core:protocols/design-file.md#developer"}}
+
   {{include "fragments/process-notes.md"}}
 
   Your output file for process notes is `report-{{persona.name}}.md`. Note the
--- a/.agent-team/personas/lead-trial.yaml
+++ b/.agent-team/personas/lead-trial.yaml
@@ -4,6 +4,9 @@
     add:
       - "Bash(date:*)"
       - "Bash(make tools)"
+  deny:
+    add:
+      - "Edit(/{{team.work_dir}}/*/outputs/design-*.md)"
 prompt: |
   Trial rules for review and merge (they win over steps 3 and 4 above, and
   over "Briefs and reports", "Findings register", "P2 findings", "Review
@@ -45,7 +48,10 @@
      Dependents part of the brief, or in the question set when it needs a
      decision of the user. List the hits of links apart from the hits of
      words. Also list in the brief each rule that reads a data field that
-     the change changes. Trial `I-104`: for each folder in which a tool opens a
+     the change changes. In a task with a design, the architect does the
+     searches of this rule, in `CHANGE KINDS`, and not you: its brief asks
+     for them, and `DEPENDENTS` of the brief of a developer points there.
+     Trial `I-104`: for each folder in which a tool opens a
      socket, name the length of the socket path under a deep project
      folder (the Unix limit is about 108 bytes). When the change adds or
      changes a command block or a claim that needs `hc`, the herdr app or
@@ -226,7 +232,10 @@
      member or file (for example the hand-off text of
      `internal/resolve/handoffs.go`). For each text that the change adds to
      the core library, the field says that it passes the "General core"
-     check (`.agent-team/fragments/general-core-check.md`).
+     check (`.agent-team/fragments/general-core-check.md`). In a task with
+     a design, the architect names the generated texts in `CHANGE KINDS`,
+     and the field points there and still asks for the prompts before and
+     after.
   24. Improve step (owner decisions of 2026-12-20). Section 6.1 of
      `docs/80-development/50-process-feedback.md` says when a step is due and
      how you start it. After each landing, write in `log.md` how many tasks
@@ -261,6 +270,8 @@
 
   {{include "fragments/personal-settings.md"}}
 
+  {{include "core:protocols/design-file.md#lead"}}
+
   {{include "fragments/process-notes.md"}}
 
   Your output file for process notes is `log.md` of the task. Note owner
--- a/.agent-team/personas/process-steward.yaml
+++ b/.agent-team/personas/process-steward.yaml
@@ -20,6 +20,7 @@
       - "Bash(go run ./cmd/agent-team explain:*)"
   deny:
     add:
+      - "Edit(/{{team.work_dir}}/*/outputs/design-*.md)"
       - "Edit(/{{team.work_dir}}/archive/**)"
       - "Edit(/{{repo.path}}/**)"
       - "Edit(/{{team.work_dir}}/CLAUDE.md)"
@@ -197,6 +198,8 @@
 
   {{include "core:fragments/recorded-reasons.md"}}
 
+  {{include "core:protocols/design-file.md#developer"}}
+
   {{include "fragments/process-notes.md"}}
 
   Your output file for process notes is `report-{{persona.name}}.md`. Note
--- a/.agent-team/personas/reviewer-trial.yaml
+++ b/.agent-team/personas/reviewer-trial.yaml
@@ -1,4 +1,8 @@
 patches: core:personas/reviewer
+tools:
+  deny:
+    add:
+      - "Edit(/{{team.work_dir}}/*/outputs/design-*.md)"
 prompt: |
   In a round whose scope is a fix, report on the changed code only P0 and P1
   findings that the fix caused. Put other new
--- a/.agent-team/teams/default.yaml
+++ b/.agent-team/teams/default.yaml
@@ -1,5 +1,6 @@
 patches: core:teams/default
 members:
   developer-2: {persona: core:personas/developer}
+  architect: {persona: core:personas/architect}
   reviewer-2: {persona: core:personas/reviewer}
   process-steward: {persona: project:personas/process-steward}
```

### 3.5 Pages

`docs/20-config-generator.md`:

1. Section 7.3, the list of personas, becomes: "The core library has the
   personas `base`, `claude`, `lead`, `developer`, `reviewer`,
   `adversarial-reviewer` and `architect`. The default team has a member for
   `lead`, `developer`, `reviewer` and `adversarial-reviewer`
   (ADR 0049), and none for `architect` (ADR 0065)." Each of the two numbers
   is a link to its record.
2. Section 7.3, the sentences that follow name `architect` with the personas that
   extend `claude`, that include the design quality standard, the review rubric,
   the rule on the worktree and the rule on the own findings.
3. Section 7.9, the table "The core protocols", gets one row for each role of
   `design-file`, and a paragraph on a team with an architect.
4. Section 9, the guard: "the personas `developer`, `reviewer`,
   `adversarial-reviewer` and `architect` set `worktree`".
5. Section 10.1, the table of problem kinds: a design is in `bad-value`,
   `open-fit`, `no-control`, `empty-field`, `unfilled-field` and `field-order`
   (the rules of section 5 of this plan for a `done` design and for a second
   round section). A run that names only a design reports no missing
   `task-brief.md`. The list of the files that a prompt names has the design.

`docs/30-team-workflow.md`:

1. Section 3: the `architect` shares the design quality standard, and ranks with
   the rubric in a fit check.
2. Section 5, the tree of the task folder: `design-<member>.md`.
3. Section 5.1: the template `design`; `report` is for a member that writes no
   review, no verdict and no design; the task brief changes only for the
   acceptance criteria of a design; a paragraph "The design file"; the brief of
   an output file; `outputs/` in the command.
4. Section 5.3, the row `needs-decision`: a question about a design goes to its
   architect.
5. Section 7: a bullet on `architect`, and the lists that name the personas.

`docs/07-user-guide.md`, a new part after the part on an own lead persona:

````markdown
### Add an architect

The core library has the persona `architect`, which no built-in team has. It
writes the design of a task before any code. Add the member, and include the
roles of the protocol `design-file` with patches:

```yaml
# .agent-team/teams/default.yaml
patches: core:teams/default
members:
  architect: {persona: core:personas/architect}
```

```yaml
# .agent-team/personas/lead-design.yaml
patches: core:personas/lead
prompt: |
  {{include "core:protocols/design-file.md#lead"}}
```

Do the same with `#developer` for `core:personas/developer`, and with
`#adversarial-reviewer` for `core:personas/adversarial-reviewer`. So that only
the architect writes a design, add the deny rule
`Edit(/{{team.work_dir}}/*/outputs/design-*.md)` in each of these patches.
````

`docs/80-development/50-process-feedback.md`:

1. Section 4: the member `architect`.
2. Section 5, the table of what each persona notes: a row for `architect`.
3. Section 7.1, the table of task files: a row for `design-<member>.md`; the row
   of `review-<member>.md` has the architect for a fit check; the row of
   `task-brief.md` says when it changes.
4. Section 13.2: "A design file is a plan: its writer adds the section
   `## Self-check` after its fields."
5. Section 13.5: "An open question that comes up after the batch, also before
   the code of a plan task or of a fix, is for the lead to decide, but a question
   about a design goes to its architect (core protocol `design-file`)."
6. Section 13.6: "An improve step has no plan, unless the lead asks for a design
   for it: the lead judges each improve step and writes the reason in `log.md`
   (owner decision, 2027-01-01). A backlog-only task and a light check have no
   plan, so they have no plan review."
7. Section 13.7: "The team has one architect, which both tasks share. When it
   goes from one task to the other, it gets a new process, which goes on from the
   files of that task."

`docs/95-roadmap.md`, section "Slices": "A slice that a team run with an architect
builds has a design file and no plan file."

### 3.6 Rules files

`.claude/rules/workflow.md`, under "Superpowers skills", the bullet on slices
becomes "Each slice in the roadmap gets its own plan, or a design file (the
bullet below). Write it when the slice starts." A new bullet follows it:

```markdown
- In a team run with an architect, the design file of the task is its plan (the
  core protocol `design-file`): write no file in `docs/80-development/plans/`,
  also for a slice of the roadmap. Older plans stay. The developer moves what
  lasts into `docs/` in the commit of the code.
```

`.claude/rules/docs.md`, the bullet on plans, adds: "A task with a design file has
no plan there (`workflow.md`)." `.claude/rules/quality.md` stays: its word "plan"
holds for a design, which is the written plan of the task.

### 3.7 ADR 0065

File `docs/90-decisions/0065-an-architect-writes-the-design.md`, with a row in
the index and "amended by ADR 0065" in the status of ADR 0035, 0037 and 0050:

```markdown
# ADR 0065: An architect writes the design of a task

- Status: Accepted
- Date: 2027-01-01
- Amends: [ADR 0035](0035-auto-mode-and-named-deny-rules.md) (a core persona
  with boundaries), [ADR 0037](0037-task-file-templates.md) (a template, the
  brief of an output file, and the change of the task brief),
  [ADR 0039](0039-protocols-between-members.md) (a sixth core protocol,
  `design-file`), [ADR 0050](0050-lead-files-and-task-design.md) (a design
  question after the batch goes to the architect, and the plan of a task can be
  a design)

## Decision

- The core library gets the persona `architect` on opus with high effort, the
  protocol `design-file` and the template `design`. No core team and no other
  core persona includes the protocol. The team of this repository gets the
  member `architect`.
- A task that changes product code or a rule gets a design before any code,
  except a small one. In this repository, the lead judges for each improve step
  if it gets a design (owner decision, 2027-01-01).
- The design is `outputs/design-<member>.md` of the task folder. Only its member
  writes it. It is one current document with a list of changes.
- The owner approves the requirements of the design. The acceptance criteria
  become items of `DONE WHEN` of the task brief.
- The check that the build matches the design is a review of that member.
- `agent-team task check` checks a design against its template, and its
  `CHANGE KINDS` as it checks `DEPENDENTS`. It refuses a second round section
  in a design, and a design that is `done` with a field left open, a word for
  none with no reason, or no approval.
- A report, a review and a design answer the newest brief of the member whose
  `FILE TO WRITE` does not name another task file of the member.
- The architect has the boundaries of a reviewer: the deny rules for the main
  checkout, the instruction files and the files that other members write.

## Rejected alternatives

- The roles in the core personas `lead`, `developer` and
  `adversarial-reviewer`: each team with no architect gets text on one.
- A design in rounds, as a report: a reader must merge the rounds to know the
  design, and the developer builds from one text.
- A design in the repository: the design of a private fault goes into a public
  repository, and two members write one file of a worktree.
- A new kind of output for the fit check: the template `review` has the values
  and the form of findings already.
- A new template for the brief of the architect: `review-brief` fits. A
  `change-brief` asks for acceptance criteria and `DEPENDENTS`, which the design
  produces.
- A number field that picks the brief, as for a verdict: each brief of the
  architect needs a number that no other member needs.
- A check in `task check` for a silent change of a design: it reads one folder
  and has no earlier version of a file.
- A role `reviewer` of the protocol now: only this repository uses the persona,
  and its team has an adversarial reviewer. `B-320` decides the rest.

## Rationale

The owner: "While an architect persona might spend more tokens, the intent is
force documenting the design in a more complete way that will save tokens in
development." A template with required fields forces it: the check refuses an
empty field, the text of the template, a field left `open` and a word for none
with no reason. Only this team uses the persona until `B-320` compares rounds
and tokens.

Each choice and its reason:

| Choice | Reason |
|---|---|
| A protocol of its own | One home for the contract of the architect. The protocol `task-design` is about each task |
| Opus at high effort | The owner chose opus. The architect judges and designs, as the reviewers do, and they run on opus at high effort. The lead runs at medium effort to use less quota ([ADR 0064](0064-the-lead-runs-with-medium-effort.md)) |
| A small task gets no design | A design of a small task cannot save rounds of development, which is the goal of the persona |
| Only the architect writes the design | With one author, each change of a design shows in its copy and in `CHANGES` |
| Above about 1,500 changed lines, a design names its landings, or why the change is one landing | The owner set no fixed split. A large task needs a plan for its landings, but a fixed split did not save rounds: large tasks had more rounds for each task, and fewer for each line (change 28 of [`B-216`](../80-development/backlog/B-216.md)) |
| A new context for each task, kept through the task | The context of an earlier task costs tokens and can bring its decisions into the new design. Inside one task, the context saves a second read of the design |
| Two open tasks of this repository share the one architect, with a new process at each switch | The same reason: one context would mix the decisions of the two tasks. The cost is one more restart |
| The architect reads the pages before the requirements go to the owner | A conflict with a page is then in the same batch, so the owner stops one time |
| The owner approves the requirements, and only the owner changes them | A requirement is the ask of the user, not a design choice |
| The approved criteria become items of `task-brief.md`, and this is its only change | Each brief serves the items of that file, and `task check` refuses an ID that the file lacks |
| A criterion that the owner takes away stays an item of `task-brief.md`, marked, and a new one gets the next free ID | Older briefs serve these IDs. `task check` refuses an ID that the file lacks, and an ID that is used again gives an older brief another criterion with no sign |
| No brief for a change before the approval and the review of the design | A conflict with a page or a gap in a requirement goes to the owner before any code |
| One copy of the design, made at its first hand-over to the review, in the data folder of the lead | A silent change must show against a text that the architect does not write. A copy that is made after the fixes of the review, also a new copy at a further round, does not show a removal with a fix. Its name, `reviewed-copy.md`, does not start with `design`, which `task check` reads as a design file |
| The comparison with the copy starts at `GOALS` | The fields before it change at each hand-over, so each of them is a false difference |
| The plan review compares `ACCEPTANCE CRITERIA` with the `DONE WHEN` of the task brief. In the direction from the brief to the design, it asks only for an item that the design does not serve | A criterion that the architect changes between the approval and the review of the design is in the copy too, so it would show only at the verdict. The lead writes the first items before the design exists, and they are no criteria of the design. An item of a criterion that somebody dropped in silence still shows, but not when another part of the design serves it |
| A design question goes to the architect, not to the lead. The architect decides one that the pages do not answer, inside the approved requirements | The owner wants an architect that answers the design questions, and the lead is the one hub of the messages |
| A change of the design in the build stops the parts that it touches | A member that builds from the old text makes work that the fit check then rejects |
| An answer that changes no field goes into the evidence of `DONE WHEN` of the design | The lead sends each answer on from the hand-over of the design, so the answer needs a place in it |
| The fit check runs with the first review, and again before a verdict only if the code changed | The owner decided it |
| The fit check is not a review that a landing needs, and no limit of review rounds counts it | It runs with the first review, and again only after a change, before a verdict or a landing check, so the limits on the review rounds and on the `no merge` verdicts bound it already |
| With no adversarial reviewer, the fit check runs again before the landing check when the code changed | Such a team has no verdict, so nobody would read the code that fixes a finding of a fit check |
| The architect does not change the design in a fit check | A fit check is a review. The lead asks for each change, so each change has a finding and an item of `CHANGES` |
| In a task across repositories, the design names the repository with each search and file | The worktrees of the task share one branch name, so a search or a path with no repository can be read against the wrong one |
| Findings of a fit check have the IDs `FIT<n>-<k>` | They differ from the IDs of a review of the code |
| A difference that only the design follows is P2, and the verdict verifies it | No code changes, so an extra round would only read the same code |
| No finding ID and no words of a review in the design | The member that gives the verdict reads it, and judges from the files alone |
| `private` before a text that must not go into the repository | The repository of a project can be public |
| The developer moves what lasts into the docs, and stops on a design choice that the design lacks | The owner decided that the developer builds from the design. A choice made in the build is in no design and no test |
| `outputs/design-<member>.md`, one current document | See "Rejected alternatives" |
| Each field of the template answers one duty of the item of the task | A field that the check refuses when empty makes the architect answer it |
| The design starts with the header of a report, with no `TEMPLATE`, `TASK ID` or `MEMBER` | Nothing reads these fields of an output file: its name gives the kind and the member, and its folder gives the task. A value that nothing checks can be wrong with no sign |
| `CHANGE KINDS` has the form of `DEPENDENTS`, and the brief of a developer points to it | One form and one check for a search, and one home for the search of each kind of change |
| A `done` design with a field left `open` is refused | The architect writes `open` in a field that it did not fill, so without this rule an empty design passes as `done` |
| From `GOALS` on, a `done` design gives a reason with each word for none, and `APPROVAL` is no word for none and does not start with `open` | A bare `none` answers no duty of the item, and `APPROVAL: none` or `open: waits for the owner` says that the owner approved nothing |
| A design with a second round section is refused | A check reads only the newest round, so a later section hides what the top part left open |
| A report, a review and a design answer the newest brief that does not name another task file of the member | The architect has two output files. Without this rule, the brief of a fit check changes which conditions the design must answer. A name of another member is a slip of the lead: if the brief were skipped for it, an older brief would count, and a condition of the newest one would go unanswered. A brief with no file name, or a value in another form, keeps today's rule |
| The brief of the architect is a `review-brief` | See "Rejected alternatives" |
| Guard `worktree` and the deny rules of a reviewer | The architect reads a worktree and writes only its task files |
| A deny rule for design files in the project patches | Only the architect writes a design. The core personas do not know the file, and a team with no architect needs no rule |
| In this repository, the process steward takes the role `developer` | It changes rules, so a task of it can have a design to build from |
| An improve step gets a design only when the lead asks for one | Owner decision of 2027-01-01: the lead judges each one, with the reason logged |
| A slice of the roadmap that a team run with an architect builds has a design and no plan file | Two plans of one slice would say two things. Older plans stay |

## Related

- [`B-316`](../80-development/backlog/done/B-316.md), `B-319`, `B-320`,
  [ADR 0046](0046-rules-of-a-task.md),
  [ADR 0047](0047-subfolders-of-a-task-folder.md),
  [ADR 0051](0051-recorded-design-reasons.md).
```

## 4. Code changes

All in `internal/taskfile/`:

- `names.go`: a file kind `design`, the form `design-<member>.md`, `design` in
  the words of the default scan, and the new form in the list of names that a
  message gives.
- `check.go`: `dirOf` gives `outputs/`. `design` joins the required templates.
  `checkFile` sends a design to `checkOutput`. `checkOpenFit` takes a report and
  a design. "`done`, but a condition is not met" holds for a design too.
- `check.go`: `checkDependents` takes the name of the field, and checks
  `CHANGE KINDS` of a design too.
- `check.go`: in a design whose `VERDICT` is `done`, a field whose whole value is
  the word `open` is `unfilled-field`. The word is read as the word for none is:
  in any case, with blanks, backticks, stars, a final full stop or a list mark
  around it.
- `check.go`: in that design, each field from `GOALS` on gives a reason with a
  word for none (`empty-field`), but `CHANGE KINDS`, which the search check
  reads. `APPROVAL` is no word for none (`empty-field`) and does not start with
  the word `open` (`unfilled-field`).
- `check.go`: a design with a second round section is `field-order`, with any
  `VERDICT`.
- `check.go`, `briefOf`: a report, a review and a design answer the newest brief
  whose `FILE TO WRITE` does not name another task file of the member, else the
  newest brief.
  Today it is the newest brief.
- `values.go`: the template of a design is `design`, and its `VERDICT` values are
  those of a report.
- `landing.go` stays: a design is no evidence for a verified finding.

The brief rule is needed because the architect is the first member with two
output files. Without it, the brief of a fit check changes which conditions the
design must answer. Tried on: the `FILE TO WRITE` lines of the archived tasks
(`file_to_write.py` on a search result): 58 tasks, 136 members of a task, 0
members whose briefs name two output files. So the rule picks the same brief as
today for each of them. A brief with no `FILE TO WRITE`, with a value that is
not the name of a task file, or with a file of another member, keeps today's
rule.

## 5. Forms of a design file

"Default" is a run on the whole folder, and "named" is a run that names the
file. Each row is a case of a new test `TestDesignFile`.

| Form | Default | Named |
|---|---|---|
| a correct design | 0 problems | 0 problems |
| no design file | 0 problems: the lead asks for a design, not the check | `file-name` |
| an empty file | `missing-field` for each field | the same |
| a field with the text of the template | `unfilled-field` | the same |
| `VERDICT: done` and a field whose whole value is `open` | `unfilled-field` | the same |
| `VERDICT: done` and a field from `GOALS` on with a word for none and no reason | `empty-field` | the same |
| `VERDICT: done` and `APPROVAL` with a word for none | `empty-field` | the same |
| `VERDICT: done` and `APPROVAL` that starts with the word `open` | `unfilled-field` | the same |
| a second section with field lines | `field-order` | the same |
| `needs-decision` with fields left `open` | 0 problems: the first hand-over | the same |
| `design.md`, or `design-x-fix-1.md` | `file-name` | `file-name` |
| at the top or in `briefs/` | `misplaced` | `misplaced` |
| a link | skipped, as a report link is today | `file-name` |
| a folder | skipped | `file-name` |
| a search in `CHANGE KINDS` with no `must find:` | `no-control` | `no-control` |
| `CHANGE KINDS: none` | `empty-field` | `empty-field` |
| `CHANGE KINDS` with text and no search | 0 problems: the plan review finds it | the same |
| a design with no brief of its member | `no-brief` | `no-brief` |
| an old task folder with no design | no change | no change |

What was run with the code of the first round (`design-check/` in the data
folder): the header check and `searchProblem` on the filled example give 0
problems, also with sections `## Self-check` and `## Process notes` after the
fields. No archived task folder has a file `design*.md` at its top, in `briefs/`
or in `outputs/`.

## 6. Changes of a design after its review

The architect can change each field. The requirements (`GOALS`, `NON GOALS`,
`ACCEPTANCE CRITERIA`, `PRODUCT QUESTIONS`, `APPROVAL`) change only with the
words of the owner. After the hand-over with `VERDICT: done`, each change has an
item in `CHANGES`, also a fix of the review of the design.

A silent change is found by a comparison with the copy that the lead makes one
time (`outputs/data-<lead>/reviewed-copy.md`): when it first hands the design to
its review, or before the first brief of a member that changes files when the
design has no review. The adversarial reviewer compares the fields from `GOALS`
on of the two at the verdict, and the lead compares them in a team with no such
reviewer. This is a rule, not a check of the program: `task check` has no
earlier version. The copy is safe only by the rule that a member writes in no
folder of another member.

One example, from a question to the fit check:

1. The developer builds a change of the effort of the lead. The design does not
   say what a project patch of `core:personas/claude` does to it. The developer
   stops that part, writes the question in `OPEN`, and reports `needs-decision`.
2. The lead writes `brief-architect-fix-1.md` (template `review-brief`,
   `REVIEW SCOPE: the design`, `FILE TO WRITE: design-architect.md`).
3. The architect finds the answer in the merge rules, adds the case to `CASES`,
   and adds to `CHANGES`: "2027-01-02, developer: added the case of a patched
   base, which the design did not have." No owner question.
4. The lead runs `task check` on the design, sends the answer to the developer,
   and a round file that names `CASES` to each member that builds from it.
5. At the first review, the lead asks for the fit check. The architect runs the
   searches, finds no test for the new case, and reports `FIT1-1` as P1 in
   `review-architect.md`. The lead adds it to `findings.md`, and the developer
   fixes it.
6. The code changed, so the lead asks for a second fit check before the verdict.
7. The verdict brief names the design and the reviewed copy. The adversarial
   reviewer sees the difference in `CASES` and its item in `CHANGES`.

## 7. One home for each rule

| Rule | Home | Points to it, or older rules that answer it and change |
|---|---|---|
| Which task gets a design | `design-file`, `lead` | It replaces the choice of "Plan review" for a task that changes code or a rule. Process page 13.6 has the improve step. `workflow.md`, ADR 0065 |
| How a plan gets its review | `task-design`, "Plan review" | `design-file`, `lead` |
| Requirements, approval, criteria in the task brief | `design-file`, `lead` and `architect` | `docs/30` 5.1 and the row `task-brief.md` of process page 7.1, which said "written once" |
| Who writes the design, one document, changes | `design-file`, `architect` | template field `CHANGES`, deny rules of the project layer |
| Who answers a design question | `design-file`, `lead` | It replaces "Questions after the batch" for such a question. Process page 13.5, `docs/30` 5.3 |
| The search of the Dependents part of a brief | `design-file`, `lead` | Lead rules 9 and 23 (`lead-trial.yaml`) send it to the architect |
| Build from it, move what lasts, stop on a gap | `design-file`, `developer` | `workflow.md` |
| Completeness and fit in the plan review | `design-file`, `adversarial-reviewer` | none |
| When the fit check runs, and how | `design-file`, `lead` and `architect` | It replaces "Review round" for a new round. Process page 7.1 |
| Two open tasks and one architect | process page 13.7 | none |
| Form of a design file | template `design` and `docs/30` 5.1 | `docs/20` 10.1 |
| Fields for unknowns and size | template `design` | `B-216` change 28 |

The search for each older rule that answers a question of this table
(findings V1-1, V1-2 and V1-10, which are one kind):

- `git grep -n -E 'for the lead to decide|[Dd]ecide each open point|Questions after the batch' -- library .agent-team/personas docs/30-team-workflow.md docs/80-development/50-process-feedback.md internal/resolve`: 12 hits. Change the later question of process page 13.5 (with its row of `TestRulesOfATask`) and the row `needs-decision` of `docs/30`. Keep the others: the core sections, whose rule `design-file` replaces for a design question, and the tests of their words.
- `git grep -n -E 'Dependents part|DEPENDENTS' -- .agent-team/personas library docs/30-team-workflow.md docs/80-development/50-process-feedback.md`: 8 hits. Change rules 9 and 23. Keep the template and `docs/30`, which give the form.
- `sh scripts/same-kind.sh 'written\s+plan|needs\s+none|plan\s+review|slice\s+gets\s+its\s+own\s+plan|written\s+once|review\s+round'` over the core protocols, the lead rules, section 13 and the rules files: "Plan review" (replaced in part by "Which task gets a design"), "Review round" (replaced for a fit check), process page 13.6 and `workflow.md` (change), `work-folder.md` "written once" (keep, section 11), the row of `task-brief.md` (change).

The changes 25 to 28 of [B-216](../backlog/B-216.md):

- 25 stays true: the "Places of" line takes the search of `CHANGE KINDS`.
- 26 changes, by the owner decision O12 (2027-01-01): "an answer someone is
  blocked on goes out right away; other small items still wait". The new text:
  "A fix round starts for a P0 or P1 finding, a decision of the owner, an answer
  that a member waits for, a result of a real run that changes the work, a
  rebase, or a planned step. A small item waits for the next such round: a P2
  finding, a wording, an answer that changes only text and that no member waits
  for, and an ask or a slip of the lead."
- 27 stays true: it counts the fix rounds of a developer, and the briefs of the
  architect are review briefs.
- 28 stays true: its two lines point to the fields `UNKNOWNS` and
  `SIZE AND LANDINGS`.

## 8. Edge cases

| Case | What happens |
|---|---|
| A team with no architect | No prompt changes. It gets the template file `design.md` |
| Two architects | The lead asks one for a task. Each writes `design-<its name>.md` |
| A member with another name on the persona | The file name follows the member name |
| A small task grows | The lead stops the change and asks for a design |
| A design waits for the owner | No brief for a change before the approval and the review |
| The owner changes a requirement in the build | A round file with the words of the owner; the item of the task brief; the architect changes the design with an item of `CHANGES`; each member that builds from it stops the parts that changed and gets a round file |
| A design changed to fit the build | The comparison with the reviewed copy (section 6) |
| A design missing, empty, linked, a folder, in a wrong folder, with `open` fields | Section 5 |
| An old task folder with no design | No change |
| A design of a private fault | The architect marks the text `private`, and the developer leaves it out |
| A task across two repositories | One design; each search and file names its repository |
| A task of only docs, or only backlog items | A design only when it changes a rule |
| An improve step | The lead judges it and logs the reason (owner decision, 2027-01-01) |
| A slice of the roadmap | A design file and no plan file in a team run with an architect |
| Two open tasks | One architect, with a new process at each switch (process page 13.7) |
| A fit check and a code review at the same time | Both only read the branch. The IDs `FIT<n>-<k>` and `R<n>-<k>` differ |
| A new process of the architect in a task | It goes on from the files of the task folder |

## 9. Words of the prompts

The report of the change gives the words of each prompt of this team, base
against the build (`wc -w` of the output of `agent-team explain --member <m>`),
and shows that the four members of the default team of the core stay the same.

## 10. The filled example

`example-design-B-312.md` in the data folder is the template filled in for
B-312 (commit `3085ef8e6`). What the example showed:

- A natural search misses a place. A search for "lead" near "opus" or "high
  effort" in `docs/` does not find `docs/40-orchestrator.md:235`, which says
  "Both coordinators run on opus with high effort". So `CHANGE KINDS` asks for
  `must find:`, and the adversarial reviewer looks for a place that no search
  finds.
- `FILES` repeated the hits of `CHANGE KINDS`. The field now asks for the
  dependents only of a file that is in no hit, and names the files that a tool
  writes (golden files and the lock), which no search of a kind finds.
- Each other field fit. `PRODUCT QUESTIONS` and `UNKNOWNS` took the
  `none: <reason>` form.
- The example is about one page for a change of 99 added lines.

## 11. Dependents, files, size

The counts are at `1f8d899f`, the plan of the first round. `X` below stands for
these exclusions, and each command has them written in full when it runs:
`':!docs/80-development/plans' ':!docs/10-research' ':!docs/80-development/backlog' ':!docs/80-development/40-backlog.md' ':!.agent-team/feedback' ':!internal/session/testdata'`.
"Records" are ADRs and backlog items, which the change does not edit.

**S1.** `git grep -n -F 'adversarial-reviewer' 1f8d899f -- X | wc -l`: 155; must
find `library/teams/default.yaml:6`.

- change: `docs/20`, `docs/30`, the process page (section 5 gets a row beside the
  row of this member, and 13.7 a sentence), `adversarial-reviewer-trial.yaml`,
  and the tests `contractrules_test.go`, `coreprotocols_test.go`,
  `denyrules_test.go`, `fragmentorphans_test.go`, `helpers_test.go`,
  `memberfiles_test.go`, `persona_test.go`, `projectlayer_test.go`,
  `taskfiletext_test.go`, `toollists_test.go` of `internal/resolve`.
- keep, no list of roles or personas changes: `library/teams/default.yaml` (the
  core team gets no architect), `library/personas/adversarial-reviewer.yaml`,
  `library/protocols/merge-verdict.md` and `task-design.md`,
  `.claude/rules/quality.md`, `docs/07` (the new part is added beside it),
  `docs/35`, `docs/40`.
- keep, records: ADR 0018, 0035, 0039, 0041, 0047, 0049, 0050, 0052, 0064.
- keep, tests of the member itself: `cmd/agent-team/main_test.go`,
  `guard_test.go`, `guard-cases.json`, `startstop_test.go`, `gaterules_test.go`,
  `protocolteam_test.go`, `reviewrules_test.go`, the tests of
  `internal/session` and `internal/taskfile`.

**S2.** `git grep -n -E 'outputs/review-|review-<member>' 1f8d899f -- X | wc -l`:
42; must find `library/fragments/work-folder.md:18`.

- change: `docs/30` (the tree and the table of templates), process page 7.1,
  `names.go` and `check.go`.
- keep: `work-folder.md` (a line for a design there reaches each member of each
  team), `adversarial-reviewer.yaml`, `developer.yaml` and `reviewer.yaml` (the
  deny rules of review files hold for a fit check too, so the adversarial
  reviewer cannot read it), `brief-report.md`, `review-round.md`,
  `process-steward.yaml`, `docs/20`, ADR 0012, 0037, 0047, 0052, and the tests
  `contractrules_test.go`, `denyrules_test.go`, `gaterules_test.go`,
  `persona_test.go`, `check_layout_test.go`.

**S3.** `git grep -n -E 'wantPersonas|wantMembers' 1f8d899f -- X | wc -l`: 20;
must find `internal/resolve/projectlayer_test.go:521`.

- change: `projectlayer_test.go` (7 to 8 members), `memberfiles_test.go` (6 to 7
  personas, 12 to 14 members), `toollists_test.go` (4 to 5 personas, and the
  rules), `templates_test.go` of `internal/taskfile` (6 to 7 persona files).
- keep: `coretools_test.go` (a team of two members).

**S4.** `git grep -n -F 'REVIEW SCOPE' 1f8d899f -- X | wc -l`: 23; must find
`library/fragments/plan-questions.md:1`.

- keep all (`docs/30`, the process page, ADR 0046 and 0050, `taskdesign_test.go`,
  `taskrules_test.go`, `templates_test.go`, `plan-questions.md`,
  `task-design.md`, the four templates): a design review is a plan review with
  `REVIEW SCOPE: the plan`, and the two new values are free text of the field.
  The placeholders do not list them, because each team gets the templates.

**S5.** `git grep -n -F 'verdict-brief' 1f8d899f -- X | wc -l`: 14; must find
`internal/session/templates_test.go`.

- change: `library_test.go`, `taskfiletext_test.go`, the two `templates_test.go`,
  `docs/30` (a row next to the hit).
- keep: ADR 0037, 0046, 0050, `brief-report.md`, `verdict-brief.md`,
  `contractrules_test.go`, `persona_test.go`.

**S6.** `git grep -n -F 'report, review or verdict' 1f8d899f -- X | wc -l`: 8;
must find `internal/resolve/handoffs.go`.

- keep: `handoffs.go`, `handoffs_test.go`, `docs/35` and
  `check_helpers_test.go`. A new word there reaches each prompt of each team. The
  brief of the architect asks for its hand-off.
- change: the comment of `check.go`.

**S7.** `git grep -n -E 'kind(Report|Review|Verdict)\b|scanWords|outputTemplate|searchProblem' 1f8d899f -- internal | wc -l`:
56; must find `internal/taskfile/names.go`.

- change: `names.go`, `values.go`, `check.go`, `memberfiles_test.go`,
  `names_internal_test.go`, `values_internal_test.go`.
- keep: `items.go` (the search check is used as it is), `landing.go`,
  `export_test.go`.

**S8.** `sh scripts/same-kind.sh 'reviewer`\s+and\s+`adversarial-reviewer`'`,
without plans, research, ADRs and feedback; 14 lines; must find
`docs/20-config-generator.md:543`.

- change: `docs/20` 543, 562, 565, 566, 573, 1918; `docs/30` 1078, 1304, 1316,
  1358.
- keep: `docs/20:1337` (the two personas that include `red-run-exception`), and
  three backlog items (records).

**S9.** `git grep -n -i -E 'newest brief' 1f8d899f -- . ':!docs/80-development/plans' | wc -l`:
8; must find `docs/30-team-workflow.md:484`.

- change: `docs/30:484`, the comment of `briefOf`.
- keep: `docs/40:1466` (another matter), ADR 0037, two retired lessons, and two
  test comments, which stay true with the fallback.

**S10** (the sentences that name the personas in words).
`git grep -n -E 'share one design|writes no review and no verdict|Both reviewers rank' 1f8d899f -- docs/30-team-workflow.md | wc -l`:
3; must find `docs/30-team-workflow.md:159`. Change all three.

**S11** (what each persona notes).
``git grep -n -E '^\| `(lead|developer|reviewer|adversarial-reviewer|process-steward)` \|' 1f8d899f -- docs/80-development/50-process-feedback.md | wc -l``:
5; must find the row of `process-steward`. Keep the five rows and add one for
`architect`.

**S12** (the members of this team).
`` git grep -n -E 'adversarial reviewer,|reviewer-2`|`developer-2`' 1f8d899f -- docs/80-development/50-process-feedback.md | wc -l ``:
5; must find section 13.7. Change section 4 and section 13.7.

**S13** (plan files). `git grep -n -E '80-development/plans' 1f8d899f -- .claude docs/95-roadmap.md docs/30-team-workflow.md CLAUDE.md | wc -l`:
3; must find `docs/95-roadmap.md:13`.

- change: `docs/95-roadmap.md:13` and `.claude/rules/docs.md:19`.
- keep: `.claude/rules/workflow.md:32`, the place of the plans of the
  `writing-plans` skill. The new bullet and the bullet on slices beside it change.

**S14** (the names of the kinds of task files).
`sh scripts/same-kind.sh 'report,\s+(a\s+)?review(,)?\s+(and|or)\s+(a\s+)?verdict|report\s+or\s+a\s+review|report,\s+a\s+review|brief\|report\|review\|verdict'`,
without plans, backlog, research and feedback; 33 lines; must find
`internal/taskfile/names.go:54`.

- change: `docs/20` 3646, 3662 and 3934; `docs/30` 683; the comments and
  `scanWords` of `check.go` and `names.go`; `memberfiles_test.go` (the kind).
- keep: the hand-off text (`handoffs.go`, its test, `docs/35`); `docs/07` and
  `recorded-reasons.md` (who gives a reason); `brief-report.md` (a design is
  handled there as a report); `docs/30:454` (the design has its own paragraph);
  the ADRs; the other test files.

The table of task files of process page 7.1 gets the row of the design (the
rule of this repository on task file kinds).

The rules of plans: `workflow.md` and `docs.md` change, the lines of `quality.md`
stay. `.agent-team/agent-team.lock` changes with the library.
`library/fragments/work-folder.md:9` says that the task brief is "written once":
keep, because a change there reaches each member of each team, and the protocol
names the exception. The core lead says "Write `task-brief.md` once": keep, for
the same reason.

**Tests that the change breaks**, from a run of six packages on a copy with the
final library and project texts of the first round and no code change
(`stub-failures.txt` in the data folder): 28 tests fail. One is
`TestJudgeFolderMode`, which also fails on the base in a member shell
([B-281](../backlog/B-281.md), item 4). The other 27 hold a count or a list that
the change grows: they are the tests of section 12.

**Files and size.** New: 3 library files (about 280 lines), one project patch,
the ADR, and 2 test files. Changed: 5 project files, 6 pages, 2 rules files,
4 files of `internal/taskfile`, about 20 test files, the golden files and the
lock. About 900 changed lines without the golden files and the lock, so one
landing.

## 12. Steps, each with a test that fails first

| Step | Failing test first | Mutants |
|---|---|---|
| 1. Template | `TestCoreHasTemplates` with `design` | remove the file |
| 2. Kind `design` in `task check` | `TestTemplateNamesAreKinds` with `design`; `TestDesignFile`, a case for each row of section 5, each with its count of checked files and its problems; `TestDesignOpenFields`, which sets each field of the template in turn to `open` in a `done` design and counts the fields | drop `design` from `dirOf`; from the words of the scan; from the field check of `CHANGE KINDS`; from `checkOpenFit`; from the "not met" rule; from the `open` check; give a design the values of a review |
| 3. Brief of an output file | `TestOutputBriefByFile`: a design brief, then a fit check brief; a report whose newest brief names no task file | remove the choice by `FILE TO WRITE`; remove the fallback; skip each brief that does not name the file |
| 4. Protocol and persona | `TestCoreProtocols` with the new row; `TestDesignRules` (new): each sentence of the protocol is once in the prompt of its member in a team with an architect, and in no prompt of the core team; `TestContractRulesCoverProtocols` reads these rows; `TestDesignNamesPersonaRules`, `TestCorePersonaTools`, `TestPersonaListsAddToTheLower` and `TestMembersNameOwnTaskFiles` with `architect` | delete each sentence in turn; remove the include from the persona; add the include to the core lead; remove each rule of the persona |
| 5. Project layer and lock | `TestProjectPatchesBuild` (8 members, a mark for each include and for the lead rules 9 and 23) and `TestProjectLayerDenyRules` | remove the lead include (the build fails with the need); remove each other include; remove each deny line; remove each sentence of the rules 9 and 23 |
| 6. Pages and rules | `TestPagesNameRoleSections` wants only protocols that a core persona includes; `TestGuideArchitectBuilds` (new) builds the patches of the user guide, and fails without the lead include; `TestMeasureRows` with the rows; `TestRulesOfATask` with the sentences of 13.2, 13.5, 13.6 and 13.7 | remove `merge-verdict` from the block of the guide; remove each include of the new guide part; remove each row; remove each sentence |

The change of `TestPagesNameRoleSections` leaves a protocol out, so it has its
own case: a protocol that a core persona includes and the guide does not name
still fails. Golden files are written again after the code.

## 13. Design choices

ADR 0065 (section 3.7) has each choice of the protocol and of this plan with its
reason. The choices that are only of the build:

| Choice | Reason |
|---|---|
| A new test `TestGuideArchitectBuilds` for the patches of the user guide | The guide must show patches that build, as `TestGuideOwnLeadBuilds` checks for the lead |
| `TestPagesNameRoleSections` asks the guide only for protocols that a core persona includes, with a case of its own | A persona of a project that replaces a core persona needs only what that persona includes. A protocol that a core persona includes and the guide leaves out still fails |
| The copy of the design is `reviewed-copy.md` | A name that starts with `design` reads as a design file of a member, in the task check and in the test of the file names |

## 14. Decided questions

The four open questions of the first round are decided:

1. The architect decides a design question that the pages do not answer, inside
   the approved requirements (lead ruling L13).
2. An improve step gets a design when the lead judges so, and the lead logs the
   reason (owner decision O11, 2027-01-01).
3. No role `reviewer` before `B-320` (lead ruling L14).
4. `CHANGE KINDS` has the same rule as `DEPENDENTS` (lead ruling L15).

## Self-check

- **Each rule has one home:** section 7, with the search for each older rule that
  answers the same question. `TestSharedPhrases` reports no shared phrase of 8
  words or more between two core texts. It does not find one rule in two
  different wordings.
- **Each task has a criterion and a test that fails first:** section 12. The
  criteria are the items of "Done when" of B-316.
- **Each count is computed:** the hits of section 11 come from the commands
  written there. The size in lines is an estimate.
- **Each changed file and its dependents are listed:** sections 3, 4 and 11.

Not checked at the time of the plan: no code of section 4 exists, and the pages
of section 3.5 were not built or linted. The change checks both.
