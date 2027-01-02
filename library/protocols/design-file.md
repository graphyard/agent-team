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
