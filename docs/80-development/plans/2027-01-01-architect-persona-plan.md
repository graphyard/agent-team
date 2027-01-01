# Architect persona: plan

This is the plan for [B-316](../backlog/B-316.md). It has no code. The start tip
is `d7ebed6ac339800bedcb9ea456e0ff57f48cfb76`. The decisions of the owner are in
the item. Files that this plan calls "the data folder" are in
`outputs/data-developer-2/` of the task folder.

## 1. What changes

- The core library gets the persona `architect`, the protocol `design-file` with
  the roles `lead`, `architect`, `developer` and `adversarial-reviewer`, and the
  template `design`.
- No core persona and no core team includes the protocol. The project layer of
  this repository does, and its team gets the member `architect`.
- `agent-team task check` learns the file `outputs/design-<member>.md`.
- A new ADR 0065 records the choices (section 3.7).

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

A design is the written plan of "Plan review", and its review follows that
section. One thing differs: the member that fixes the findings of that review
writes the design, and the change then starts with the member that changes
files.

### The work with the architect

The design is `outputs/design-<member>.md` of the task folder, one for each
task, and only its member writes it. Do these steps:

1. Ask the user for a new process of this member for each task, unless it got no
   brief in this run. It keeps that process through the task, and a new process
   can go on from the files of the task folder.
2. Write its first brief from the template of a review brief, after you listed
   the edge cases and the top risks and before your batch of questions. Its
   `REVIEW SCOPE` is `the design`, and its `FILE TO WRITE` is the name of the
   design. Its `HOW TO REPORT` asks for one message with the path of the design.
3. The member writes the requirements first and hands the design over with
   `VERDICT: needs-decision`. Put its requirements and its product questions into
   your batch, so that the user stops one time.
4. Send the answers in a round file, with the words of the owner and their date.
   Only the owner changes an approved requirement. At the approval, and when the
   owner changes a criterion later, write each acceptance criterion, word for
   word, as an item of `DONE WHEN` of `task-brief.md`. These are the only changes
   of the task brief after you wrote it.
5. Hand the first brief to a member that changes files only after the approval
   and the review of the design. Before you hand it, copy the design to
   `outputs/data-{{persona.name}}/design-reviewed.md` of the task folder.

At each hand-off of the design, run `agent-team task check` on it by its name. In
each brief of a member that changes files, name the design under `READ FIRST`.
Its `DEPENDENTS` points to the field `CHANGE KINDS` of the design and does not
copy the searches. In the brief of a verdict, name the design and the copy of the
reviewed design under `REQUIREMENT SOURCES`. In a team with no adversarial
reviewer, compare the design with the copy yourself before you land: each
difference has an item of `CHANGES`.

A report that is `needs-decision` with a question about the design goes to the
architect in a round file, and you do not decide it: this replaces "Questions
after the batch" for such a question. When the design has the answer, send it to
the member that asked. A question that only the user can answer comes back in the
`OPEN` of the design: ask the user, and send the answer to the architect.

### The fit check

With the first review of the change, ask the architect to check that the build
matches the design, from the template of a review brief with
`REVIEW SCOPE: the fit with the design`. In a team with no reviewer, ask for it
before the first verdict. Ask for it again before a verdict only if the code
changed after it: compare the commit that it reviewed with the tip of the task
branch. A fit check is not a review that a landing needs, and no limit of review
rounds counts it. Its findings go into `findings.md` with a rank, as each other
finding does. When they are open, ask for no new round of it: the fit check
before the verdict reads the fixes.

## architect

You write the design of a task before any code, and you are responsible that it
is complete and agrees with the design pages. You write no code of the change.
Run each throwaway test in your scratchpad, not in a worktree.

Write the design as `outputs/design-{{persona.name}}.md` of the task folder,
from `{{team.task_templates_dir}}/design.md`, in place of a report. Only you
write it. It is one current document: change it in place and add no round
section. Run `agent-team task check` on it before each hand-off, and write
`open` in each field that you did not fill yet.

Work in this order:

1. Write the requirements: `GOALS`, `NON GOALS`, `ACCEPTANCE CRITERIA` and
   `PRODUCT QUESTIONS`. Give each product question its options and your
   proposal. Set `VERDICT: needs-decision` and hand the design over. Write the
   answer of the owner, with its date, in `APPROVAL` when a round file brings it.
   Only the owner changes an approved requirement.
2. Read the design pages and the design records (for example ADRs) that the task
   touches, and fill `FIT`. A conflict with them goes to the owner through the
   lead before any code.
3. Fill each other field. Try each unknown first with a short throwaway test.
   In a task across repositories, name its repository with each search and each
   file.
4. Set `VERDICT: done` and hand the design over.

When the review of the design has findings, fix them in the design.

### Questions and changes

Answer a question of a member from the design pages and the records when they
have the answer, and name the place. A question of design that they do not
answer is yours to decide inside the approved requirements, with its reason. A
question that needs a new or changed requirement, or that conflicts with a
record, is for the owner: write it in `OPEN` and set
`VERDICT: needs-decision`. Write each answer into the field that it changes, and
add an item to `CHANGES`.

After the review of the design, each change gets an item in `CHANGES`: the date,
who asked, what changed and why. Write no finding ID and no words of a review or
a verdict in the design, because the member that gives the verdict reads it. Put
the word `private` before a text that must not go into the repository, for
example the details of a security fault.

### The fit check

When your brief says `REVIEW SCOPE: the fit with the design`, check that the
build matches the design in every place: run each search of `CHANGE KINDS` on
the branch, and look for each case of `CASES` in the code, the tests and the
docs. Write `outputs/review-{{persona.name}}.md` from the template of a review.
Give each difference a rank and the ID `FIT<n>-<k>`: `<n>` counts your fit
checks of the task from 1. Do not change the design in a fit check. A difference
that the design should take over is a finding too, and the design changes only
when the lead asks for it.

## developer

A design that your brief names is the plan of the task. Build from it and do not
edit it. Move what should last into the docs, with the reasons of the design
choices, in the commit of the code, and leave out each text that it marks
`private`. When a case or a choice is not in the design, or the design is wrong,
do not decide it: stop that part, write the question in `OPEN` and report
`needs-decision`.

## adversarial-reviewer

When your brief names a design as the plan, break it for completeness and fit,
not only for flaws:

- Find a kind of input or condition that `CASES` does not have.
- Run each search of `CHANGE KINDS`, compare its hits, and find a place of the
  change that no search finds.
- Find an item of `UNKNOWNS` with no test that ran.
- Find a page or a record that the task touches and that `FIT` leaves out, or a
  conflict with one that it does not report.

When your brief names a copy of the reviewed design, compare it with the design
of today. Each difference has an item in `CHANGES`, and a requirement that the
owner approved changes only with the words of the owner. Rank a difference
without these P1.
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

  In a fit check:

  {{include "fragments/own-findings-first.md"}}

  {{include "fragments/review-rubric.md"}}

  {{include "fragments/design-quality.md"}}

  {{include "fragments/no-worktree-change.md"}} Do not commit.
```

### 3.3 `library/task-templates/design.md` (new)

```markdown
# Design

TEMPLATE: design
TASK ID: <the task id, also the name of the task folder>
MEMBER: <the member of this design, as in the file name>
VERDICT: <done, blocked, needs-decision or failed>
SUMMARY: <one or two sentences>
EVIDENCE: <the commands that you ran, each with its result>
FILE: <the path of a file with the long material, or none>
OPEN: <the open questions for the lead, or none>
NEXT: <what happens next>
DONE WHEN:
- D1: <met or not met>: <the evidence or the reason>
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
  `review-{{persona.name}}.md`.
```

The other changes. Each include stands before the include of
`fragments/process-notes.md`. The deny rule lets only the architect write a
design.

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
@@ -261,6 +264,8 @@
 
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
   ([ADR 0049](90-decisions/0049-merge-gate-in-core.md)), and none for
   `architect` ([ADR 0065](90-decisions/0065-an-architect-writes-the-design.md))."
2. Section 7.3, the sentences that follow: "`lead`, `developer`, `reviewer`,
   `adversarial-reviewer` and `architect` extend `claude`." "`developer`,
   `reviewer`, `adversarial-reviewer` and `architect` include the design quality
   standard (`fragments/design-quality.md`), and `reviewer`,
   `adversarial-reviewer` and `architect` include the review rubric
   (`fragments/review-rubric.md`)". "`reviewer`, `adversarial-reviewer` and
   `architect` include the rule that they change no file of a worktree and
   remove nothing of the task in a probe (`fragments/no-worktree-change.md`).
   `reviewer` and `adversarial-reviewer` take the rule that they write their own
   findings first (`fragments/own-findings-first.md`) and the questions for the
   review of a plan (`fragments/plan-questions.md`) through their protocols, and
   `architect` includes the first of these in its persona."
3. Section 7.9, the table "The core protocols", gets four rows:

   ```markdown
   | `design-file` | `lead` | | no core persona; a project patch |
   | `design-file` | `architect` | `lead` | the persona `architect` |
   | `design-file` | `developer` | `lead` | no core persona; a project patch |
   | `design-file` | `adversarial-reviewer` | `lead` | no core persona; a project patch |
   ```

4. Section 7.9, after the paragraph on a persona that reviews, a new paragraph:
   "A team with a member on `core:personas/architect` includes
   `core:protocols/design-file.md#lead` in its lead. Without it, the need of the
   architect makes the build fail. The team also includes `#developer` in each
   member that changes files, and `#adversarial-reviewer` in the member that
   reviews plans ([ADR 0065](90-decisions/0065-an-architect-writes-the-design.md))."
5. Section 9, the guard: "the personas `developer`, `reviewer`,
   `adversarial-reviewer` and `architect` set `worktree`".
6. Section 10.1, the table of problem kinds: `bad-value` says "the header of a
   report, a review, a verdict and a design". `open-fit` says "a report and a
   design". `no-control` says "a brief from `change-brief`, and a design".
   `empty-field` adds "`CHANGE KINDS` of a design" to the `DEPENDENTS` words.

`docs/30-team-workflow.md`:

1. Section 5, the tree of the task folder, under `outputs/`:
   `design-<member>.md  # an architect: the design of the task`.
2. Section 5.1, the table of templates, after `report`:
   ``| `design` | `design-<member>.md` | an architect | lead, the member that builds, the member that reviews the plan, `task check` |``
3. Section 5.1, the task brief: "written once and not changed" becomes "written
   once. It changes only when the acceptance criteria of a design are approved
   or changed by the owner (core protocol `design-file`)".
4. Section 5.1, after the table of `VERDICT` and counts, a new paragraph:
   "**The design file.** A design has the header of a report and the fields of
   the template `design`. It has no rounds: its member changes it in place, and
   the field `CHANGES` lists each change after its review. Its `VERDICT` has the
   values of a report. `task check` refuses a `CHANGE KINDS` that is only a word
   for none (`empty-field`) and a search in it with no `must find:`
   (`no-control`), as for `DEPENDENTS`. It refuses `needs-decision` or `blocked`
   with no open question (`open-fit`)."
5. Section 5.1, "The brief of an output file": "A report, a review and a design
   answer the newest brief of the member whose `FILE TO WRITE` names the file,
   and the newest brief of the member when none does."
6. Section 5.1, the command: "and a report, a review, a verdict and a design are
   in `outputs/`".
7. Section 7, a new bullet: "`architect` runs on opus with high effort (owner
   decision of 2027-01-01). It adds the allow rules
   `Edit(/{{team.work_dir}}/*/outputs/design-{{persona.name}}.md)`,
   `Edit(/{{team.work_dir}}/*/outputs/review-{{persona.name}}.md)` and
   `Edit(/{{team.work_dir}}/*/outputs/data-{{persona.name}}/**/*)`, and the deny
   rules of a reviewer for the main checkout and for the files that other
   members write. The default team has no member on it. The core protocol
   `design-file` says what it does
   ([ADR 0065](90-decisions/0065-an-architect-writes-the-design.md))."
8. Section 7, four lists that name personas:
   "`lead`, `developer`, `reviewer`, `adversarial-reviewer` and `architect` add
   to these lists and remove from them" (line 1078). "The rubric that
   `reviewer`, `adversarial-reviewer` and `architect` share is the fragment
   `fragments/review-rubric.md`." (1304). "`developer`, `reviewer`,
   `adversarial-reviewer` and `architect` include it." (1316). "The nine deny
   rules for the instruction files of `lead`, `developer`, `reviewer`,
   `adversarial-reviewer` and `architect` keep a member from writing" (1358).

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

1. Section 4: "It adds `architect` on `core:personas/architect`, which writes the
   design of each task that needs one
   ([ADR 0065](../90-decisions/0065-an-architect-writes-the-design.md))."
2. Section 7.1, the table of task files, a new row:
   ``| `design-<member>.md` | `outputs/` | architect | none; one current document, with its changes in the field `CHANGES` | `## Process notes` | none |``.
   In the row of `review-<member>.md`, "reviewer" becomes "reviewer; architect
   for a fit check".
3. Section 13.2, at the end: "A design file is a plan: its writer adds the
   section `## Self-check` after its fields."
4. Section 13.6: "An improve step, a backlog-only task and a light check have no
   plan and no design, so they have no plan review." See open question 2.

### 3.6 Rules files

`.claude/rules/workflow.md`, under "Superpowers skills", a new bullet:

```markdown
- In a team run with an architect, the design file of the task is its plan (the
  core protocol `design-file`): write no file in `docs/80-development/plans/`.
  The developer moves what lasts into `docs/` in the commit of the code.
```

`.claude/rules/docs.md`, the bullet on plans, adds at its end: "A task with a
design file has no plan there (`workflow.md`)." `.claude/rules/quality.md` stays:
its word "plan" holds for a design, which is the written plan of the task.

### 3.7 ADR 0065

File `docs/90-decisions/0065-an-architect-writes-the-design.md`, with a row in
the index and "amended by ADR 0065" in the status of ADR 0035, 0037 and 0050:

```markdown
# ADR 0065: An architect writes the design of a task

- Status: Accepted
- Date: 2027-01-01
- Amends: [ADR 0035](0035-auto-mode-and-named-deny-rules.md) (a core persona
  with boundaries), [ADR 0037](0037-task-file-templates.md) (a template, and the
  brief of an output file), [ADR 0050](0050-lead-files-and-task-design.md) (the
  plan of a task can be a design)

## Decision

- The core library gets the persona `architect` on opus with high effort, the
  protocol `design-file` and the template `design`. No core team and no other
  core persona includes the protocol. The team of this repository gets the
  member `architect`.
- A task that changes product code or a rule gets a design, except a small one.
- The design is `outputs/design-<member>.md` of the task folder. Only its member
  writes it. It is one current document with a list of changes.
- The fit of the build with the design is a review of that member.
- `agent-team task check` checks a design against its template, and its
  `CHANGE KINDS` as it checks `DEPENDENTS`.
- An output file answers the newest brief of its member whose `FILE TO WRITE`
  names it, and the newest brief when none does.
- The architect has the boundaries of a reviewer: the rules of the tables of ADR
  0035, 0041, 0047 and 0049 for the main checkout, the instruction files, and
  the files that other members write.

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

## Rationale

The owner: "While an architect persona might spend more tokens, the intent is
force documenting the design in a more complete way that will save tokens in
development." A template with required fields forces it: the check refuses an
empty field and the text of the template. Only this team uses the persona until
`B-320` compares rounds and tokens.

## Related

- `B-316`, `B-319`, `B-320`, ADR 0039, ADR 0046, ADR 0047, ADR 0051.
```

## 4. Code changes

All in `internal/taskfile/`:

- `names.go`: a file kind `design`, the form `design-<member>.md`, `design` in
  the words of the default scan, and the new form in the list of names that a
  message gives.
- `check.go`: `dirOf` gives `outputs/`. `design` joins the required templates
  (`check.go:169`). `checkFile` sends a design to `checkOutput`. `checkOpenFit`
  takes a report and a design. "`done`, but a condition is not met" holds for a
  design too.
- `check.go`: `checkDependents` takes the name of the field, and checks
  `CHANGE KINDS` of a design too.
- `check.go`, `briefOf`: a report, a review and a design answer the newest brief
  whose `FILE TO WRITE` names the file, else the newest brief. Today it is the
  newest brief (`check.go:579-597`).
- `values.go`: the template of a design is `design`, and its `VERDICT` values are
  those of a report.
- `landing.go` stays: a design is no evidence for a verified finding.

The brief rule is needed because the architect is the first member with two
output files. Without it, the brief of a fit check changes which conditions the
design must answer. Tried on: the `FILE TO WRITE` lines of the archived tasks
(`file_to_write.py` on a search result): 58 tasks, 136 members of a task, 0
members whose briefs name two output files. So the rule picks the same brief as
today for each of them.

## 5. Forms of a design file

"Default" is a run on the whole folder, and "named" is a run that names the
file. Each row is a case of a new test `TestDesignFile`.

| Form | Default | Named |
|---|---|---|
| a correct design | 0 problems | 0 problems |
| no design file | 0 problems: the lead asks for a design, not the check | `file-name` |
| an empty file | `missing-field` for each field | the same |
| a field with the text of the template | `unfilled-field` | the same |
| `design.md`, or `design-x-fix-1.md` | `file-name` | `file-name` |
| at the top or in `briefs/` | `misplaced` | `misplaced` |
| a link | skipped, as a report link is today | `file-name` |
| a folder | skipped | `file-name` |
| a search in `CHANGE KINDS` with no `must find:` | `no-control` | `no-control` |
| `CHANGE KINDS: none` | `empty-field` | `empty-field` |
| `CHANGE KINDS` with text and no search | 0 problems: the plan review finds it | the same |
| a design with no brief of its member | `no-brief` | `no-brief` |
| an old task folder with no design | no change | no change |

What was run today (`design-check/` in the data folder): the header check and
`searchProblem` on the filled example give 0 problems, also with sections
`## Self-check` and `## Process notes` after the fields. An empty file gives 24
`missing-field`, the template gives 23 `unfilled-field`, a search with no place
gives `no-control`, and text with no search gives 0 problems. Today's check
passes a design in each place on a default run, and says `file-name` on a named
run. No archived task folder has a file `design*.md` at its top, in `briefs/` or
in `outputs/`.

## 6. Changes of a design after its review

The architect can change each field. The requirements (`GOALS`, `NON GOALS`,
`ACCEPTANCE CRITERIA`, `PRODUCT QUESTIONS`, `APPROVAL`) change only with the
words of the owner. A reader sees each change in `CHANGES`.

A silent change is found by a comparison with the copy that the lead made at the
end of the review (`outputs/data-<lead>/design-reviewed.md`). The adversarial
reviewer compares them at the verdict, and the lead compares them in a team with
no such reviewer. This is a rule, not a check of the program: `task check` has no
earlier version. The copy is safe only by the rule that a member writes in no
folder of another member.

One example:

1. The developer builds a change of the effort of the lead. The design does not
   say what a project patch of `core:personas/claude` does to it. The developer
   stops that part, writes the question in `OPEN`, and reports `needs-decision`.
2. The lead writes `brief-architect-fix-1.md` (template `review-brief`,
   `REVIEW SCOPE: the design`, `FILE TO WRITE: design-architect.md`).
3. The architect finds the answer in the merge rules (the lead persona is above
   the patched layer), adds the case to `CASES`, and adds to `CHANGES`:
   "2027-01-02, developer: added the case of a patched base, which the design
   did not have." No owner question.
4. The lead runs `task check` on the design and sends the answer to the
   developer in its next round file.
5. At the first review, the lead asks for the fit check. The architect runs the
   searches, finds no test for the new case, and reports `FIT1-1` as P1 in
   `review-architect.md`. The lead adds it to `findings.md`, and the developer
   fixes it.
6. The code changed, so the lead asks for a second fit check before the verdict.
7. The verdict brief names the design and the reviewed copy. The adversarial
   reviewer sees the difference in `CASES` and its item in `CHANGES`.

## 7. One home for each rule

| Rule | Home | Points to it |
|---|---|---|
| Which task gets a design | `design-file`, `lead` | process page 13.6, `workflow.md`, ADR 0065 |
| How a plan gets its review | `task-design`, "Plan review" | `design-file`, `lead` |
| Requirements, approval, criteria in the task brief | `design-file`, `lead` and `architect` | `docs/30` 5.1 |
| Who writes the design, one document, changes | `design-file`, `architect` | template field `CHANGES`, deny rules of the project layer |
| Build from it, move what lasts, stop on a gap | `design-file`, `developer` | `workflow.md` |
| Completeness and fit in the plan review | `design-file`, `adversarial-reviewer` | none |
| When the fit check runs, and how | `design-file`, `lead` and `architect` | process page 7.1 |
| Form of a design file | template `design` and `docs/30` 5.1 | `docs/20` 10.1 |
| Fields for unknowns and size | template `design` | `B-216` change 28 |

The changes 25 to 28 of [B-216](../backlog/B-216.md):

- 25 stays true: the "Places of" line takes the search of `CHANGE KINDS`.
- 26 needs an edit. It makes "an answer that changes only text" wait, but a
  developer that reported `needs-decision` waits for the answer. Proposed text
  for the lead: "A fix round starts for a P0 or P1 finding, a decision of the
  owner, an answer that a member waits for, a result of a real run that changes
  the work, a rebase, or a planned step. A small item waits for the next such
  round: a P2 finding, a wording, an answer that changes only text and that no
  member waits for, and an ask or a slip of the lead."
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
| The owner changes a requirement in the build | A round file with the words of the owner; `CHANGES`; the item of the task brief |
| A design changed to fit the build | The comparison with the reviewed copy (section 6) |
| A design missing, empty, linked, a folder, in a wrong folder | Section 5 |
| An old task folder with no design | No change |
| A design of a private fault | The architect marks the text `private`, and the developer leaves it out |
| A task across two repositories | One design; each search and file names its repository |
| A task of only docs, or only backlog items | A design only when it changes a rule |
| An improve step | Open question 2 |
| A fit check and a code review at the same time | Both only read the branch. The IDs `FIT<n>-<k>` and `R<n>-<k>` differ |
| A new process of the architect in a task | It goes on from the files of the task folder |

## 9. Words of the prompts

`wc -w` of the output of `agent-team explain --member <m>`, base against the
copy with the final texts (`explain/` in the data folder):

| Member | Base | New | Added |
|---|---|---|---|
| `lead` | 11356 | 12038 | 682 |
| `developer` | 7223 | 7312 | 89 |
| `developer-2` | 7222 | 7311 | 89 |
| `reviewer` | 7207 | 7211 | 4 |
| `reviewer-2` | 7206 | 7210 | 4 |
| `adversarial-reviewer` | 7859 | 8003 | 144 |
| `process-steward` | 5706 | 5795 | 89 |
| `architect` (new) | | 7138 | 7138 |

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

Searches at `d7ebed6`. "Pages" means the files of section 3.5. Each search
leaves out `docs/80-development/plans`, `docs/10-research`,
`docs/80-development/backlog`, `.agent-team/feedback` and
`internal/session/testdata`, as the search says.

**S1.** `git grep -n -F 'adversarial-reviewer'`; hits: 155; must find:
`library/teams/default.yaml:6`.

- change: pages `docs/20` and `docs/30`; tests `coreprotocols_test.go`,
  `contractrules_test.go`, `fragmentorphans_test.go`, `memberfiles_test.go`,
  `persona_test.go`, `projectlayer_test.go`, `taskfiletext_test.go`,
  `helpers_test.go`.
- keep, no list of roles or personas changes: `library/teams/default.yaml` (the
  core team gets no architect), `library/personas/adversarial-reviewer.yaml`,
  `library/protocols/merge-verdict.md` and `task-design.md`,
  `adversarial-reviewer-trial.yaml` line 1, `quality.md`, `docs/07`, `docs/35`,
  `docs/40`, the process page (its hits are history and a link).
- keep, records: ADR 0018, 0035, 0039, 0041, 0047, 0049, 0050, 0052, 0064.
- keep, tests of the reviewer itself: `main_test.go`, `guard_test.go`,
  `guard-cases.json`, `startstop_test.go`, `denyrules_test.go`,
  `gaterules_test.go`, `protocolteam_test.go`, `reviewrules_test.go`,
  `toollists_test.go` (its count changes, see S3), the tests of
  `internal/session` and `internal/taskfile`.

**S2.** `git grep -n -E 'outputs/review-|review-<member>'`; hits: 42; must find:
`library/fragments/work-folder.md:18`.

- change: `docs/30` (the tree and the table of templates), process page 7.1,
  `names.go` and `check.go` (the new kind).
- keep: `work-folder.md` (a line for a design there reaches each member of each
  team), the personas (the deny rules of review files hold for a fit check too,
  so the adversarial reviewer cannot read it), `brief-report.md`,
  `review-round.md`, `process-steward.yaml`, `docs/20:995`, ADR 0012, 0037,
  0047, 0052, and the tests.

**S3.** `git grep -n -E 'wantPersonas|wantMembers'`; hits: 20; must find:
`internal/resolve/projectlayer_test.go:521`.

- change: `projectlayer_test.go` (7 to 8 members), `memberfiles_test.go` (6 to 7
  personas, 12 to 14 members), `toollists_test.go` (4 to 5 personas, and the
  rules), `templates_test.go:264` (6 to 7 persona files).
- keep: `coretools_test.go` (a team of two members).

**S4.** `git grep -n -F 'REVIEW SCOPE'`; hits: 23; must find:
`library/fragments/plan-questions.md:1`.

- keep all: a design review is a plan review with `REVIEW SCOPE: the plan`, and
  the two new values are free text of the field. The placeholders of the
  templates do not list them, because each team gets the templates.

**S5.** `git grep -n -F 'verdict-brief'`; hits: 14; must find:
`internal/session/templates_test.go`.

- change: `library_test.go`, `taskfiletext_test.go`, the two `templates_test.go`,
  `docs/30` (a row next to the hit).
- keep: ADR 0037, 0046, 0050, `brief-report.md`, `verdict-brief.md`,
  `contractrules_test.go`, `persona_test.go`.

**S6.** `git grep -n -F 'report, review or verdict'`; hits: 8; must find:
`internal/resolve/handoffs.go`.

- keep: `handoffs.go`, its test and `docs/35`. A new word there reaches each
  prompt of each team. The brief of the architect asks for its hand-off.
- change: the comment at `check.go:97`.

**S7.** `git grep -n -E 'kind(Report|Review|Verdict)\b|scanWords|outputTemplate|searchProblem' -- internal`;
hits: 56; must find: `internal/taskfile/names.go`.

- change: `names.go`, `values.go`, `check.go`, `items.go`,
  `memberfiles_test.go`, `names_internal_test.go`, `values_internal_test.go`.
- keep: `landing.go`, `export_test.go`.

**S8.** `sh scripts/same-kind.sh 'reviewer`\s+and\s+`adversarial-reviewer`'`
without plans, research, ADRs and feedback; hits: 14; must find:
`docs/20-config-generator.md:543`.

- change: `docs/20` 543, 562, 565, 566, 573, 1918; `docs/30` 1078, 1304, 1316,
  1358.
- keep: `docs/20:1337` (the two personas that include `red-run-exception`), and
  the three backlog items (records).

**S9.** `git grep -n -i -E 'newest brief' -- . ':!docs/80-development/plans'`;
hits: 8; must find: `docs/30-team-workflow.md:484`.

- change: `docs/30:484`, the comment of `briefOf` (`check.go:580`).
- keep: `docs/40:1466` (another matter), ADR 0037, two retired lessons, and two
  test comments, which stay true with the fallback.

The rules of plans: `workflow.md:31` and `docs.md:19` change, the lines of
`quality.md` stay. `.agent-team/agent-team.lock` changes with the library.
`library/fragments/work-folder.md:9` says that the task brief is "written once":
keep, because a change there reaches each member of each team, and the protocol
names the exception.

**Tests that the change breaks**, from a run of six packages on the copy with
the final library and project texts and no code change (`stub-failures.txt` in
the data folder): 28 tests fail. One is `TestJudgeFolderMode`, which also fails
on the base in a member shell ([B-281](../backlog/B-281.md), item 4). The other
27 hold a count or a list that the change grows: they are the tests of section
12.

**Files and size.** New: 3 library files (about 280 lines), one project patch,
the ADR, and 2 test files. Changed: 5 project files, 5 pages, 2 rules files,
4 files of `internal/taskfile`, about 20 test files, the golden files and the
lock. About 900 changed lines without the golden files and the lock, so one
landing.

## 12. Steps, each with a test that fails first

| Step | Failing test first | Mutants |
|---|---|---|
| 1. Template | `TestCoreHasTemplates` and `TestTemplateNamesAreKinds` with `design` | remove the file |
| 2. Kind `design` in `task check` | `TestDesignFile`, a case for each row of section 5; each asserts the count of checked files and the kinds | drop `design` from `dirOf`; from the words of the scan; from the field check of `CHANGE KINDS`; from `checkOpenFit`; from the "not met" rule; give a design the values of a review |
| 3. Brief of an output file | `TestOutputBriefByFile`: a design brief, then a fit check brief; and a report whose newest brief names no file | remove the choice by `FILE TO WRITE`; remove the fallback |
| 4. Protocol and persona | `TestCoreProtocols` with the new row; `TestDesignRules` (new): each sentence of the protocol is once in the prompt of its member in a team with an architect, and in no prompt of the core team; `TestContractRulesCoverProtocols` reads these rows; `TestDesignNamesPersonaRules`, `TestCorePersonaTools`, `TestPersonaListsAddToTheLower` and `TestMembersNameOwnTaskFiles` with `architect` | delete each sentence in turn (the coverage test and the row fail); remove the include from the persona; add the include to the core lead; remove each rule of the persona |
| 5. Project layer and lock | `TestProjectPatchesBuild` (8 members, a mark for each include) and `TestProjectLayerDenyRules` | remove the lead include (the build fails with the need); remove each other include; remove each deny line |
| 6. Pages and rules | `TestPagesNameRoleSections` wants only protocols that a core persona includes; `TestGuideArchitectBuilds` (new) builds the patches of the user guide, and fails without the lead include; `TestMeasureRows` with the row of the design; `TestRulesOfATask` with the sentences of 13.2 and 13.6 | remove `merge-verdict` from the block of the guide; remove each include of the new guide part; remove the row; remove each sentence |

The change of `TestPagesNameRoleSections` leaves a protocol out, so it has its
own case: a protocol that a core persona includes and the guide does not name
still fails. Goldens are written again after the code.

## 13. Design choices

| Choice | Reason |
|---|---|
| A protocol of its own, `design-file` | One home for the contract of the architect; `task-design` is about each task |
| No core persona includes it | A team with no architect gets no text on one |
| Opus, high effort | Owner decision; high as the other members on opus |
| Guard `worktree`, deny rules of a reviewer | The architect reads a worktree and writes only task files |
| A deny rule for design files in the project patches | Only the architect writes a design. It is not in the core personas, which do not know the file |
| The process steward takes the role `developer` | It changes rules, so a task of it can have a design to build from |
| `outputs/design-<member>.md` with no rounds | Section 3.7 |
| Fields of the template | Each field answers one duty of the item; a field that is empty or has the template text is refused |
| `CHANGE KINDS` in the form of `DEPENDENTS` | One form and one check for a search |
| The brief of the architect is a `review-brief` | Section 3.7 |
| The fit check is a review with IDs `FIT<n>-<k>` | The template has the values; the IDs cannot be those of a code review |
| A copy of the reviewed design in the data folder of the lead | A silent change must show against a text that the architect does not own |
| An output file answers the brief that names it | Section 4 |

## 14. Open questions

1. The lead ruling on questions says: answer from the pages and records, and
   "only the open ones go to the owner". It can mean that each question with no
   answer there goes to the owner, or only those that the architect cannot
   decide inside the approved requirements. Proposal: the second, as the text of
   section 3.1 says. The first makes the owner answer each small design
   question. For the first, the sentence "A question of design that they do not
   answer is yours to decide inside the approved requirements, with its reason"
   goes, and such a question goes to the owner.
2. Does an improve step need a design? The owner says "every task that changes
   product code or a rule". An improve step changes rules, has no plan today
   (process page 13.6), and the owner approves each of its changes. Proposal: no
   design, as the text of section 3.5 says.
3. A team with a reviewer and no adversarial reviewer gets the plan questions of
   the core, but not the completeness checks of a design, because the protocol
   has no role `reviewer`. Proposal: leave it until `B-320`.
4. `CHANGE KINDS` with text and no search passes the check, as `DEPENDENTS`
   does. Proposal: keep one rule for both.

## Self-check

- **Each rule has one home:** section 7. `TestSharedPhrases` on the copy reports
  no shared phrase of 8 words or more between two core texts. It does not find
  one rule in two different wordings.
- **Each task has a criterion and a test that fails first:** section 12. The
  criteria are the items of "Done when" of B-316.
- **Each count is computed:** the hits of section 11 and the words of section 9
  come from the commands written there. The size in lines is an estimate.
- **Each changed file and its dependents are listed:** sections 3, 4 and 11. The
  list of broken tests comes from a run, and the new tests of section 12 are not
  written yet.

Not checked: no code of section 4 exists, so the rows of section 5 for a design
kind are not run. The page texts of section 3.5 were not built or linted in
place, and the patches of the new part of the user guide were not built.
