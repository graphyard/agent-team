# Plan: the merge gate in the core library (G4a)

Date: 2026-12-23. Branch: `task/2026-12-23-backport-g4a`, on start tip
`76992718f83ccaedab22d5d789cabfe64dee09fd`. The items are `B-112`, `B-104`,
`B-033` and the gate part of `B-042`.

This plan holds no code. Each output in a "Tried on" line comes from a throwaway
copy of the branch with a throwaway form of the change. The change is written
again, after its failing tests. The scripts and outputs are in
`outputs/data-developer/` of the task folder, which this plan calls `DATA`.

Design pages: [team workflow](../../30-team-workflow.md) (sections 3, 5, 5.1,
6.2 and 7), [configuration generator](../../20-config-generator.md) (section 7.9),
[process feedback](../50-process-feedback.md) (sections 4, 7.1 and 13).

## 1. Goal and owner decisions

The default team of the core gets the member `adversarial-reviewer`. The lead
lands only after its `merge` verdict, and keeps a register of findings.

| Decision | What it asks | Where this plan has it |
|---|---|---|
| G4-D1 | Two tasks, and the gate goes first | Section 8 has what stays for G4b |
| G4-D2 | With no adversarial reviewer, a review of the whole branch is the gate | Section 2.2, "Landing check" |
| G4-D3 | The P2 rule moves with the gate | Section 2.2, "P2 findings" |
| G4-D4 | Rule 11 moves. Rule 12, `I-100` and `I-102` stay | Sections 2.1 and 3 |
| G4-D5 | Archive `findings.md`, and remove by name | Sections 2.4 and 2.5 |
| G4-D6 | `quality.md` links the persona | Section 2.6 |
| G4-D8 (1) | With no gate member, say so, and land only on the word of the user | Section 2.2, "Landing check" |
| G4-D8 (2) | A fresh context for each verdict | Section 2.1, paragraph 3 |
| G4-D8 (3) | A reviewer writes its own findings first | Section 2.3 |
| G4-D8 (4) | After 2 `no merge` in a row, ask the user. A project can change the number | Section 2.1, the limit `no_merge_verdicts` |
| G4-D8 (5) | The adversarial reviewer cannot read `findings.md`, and only the lead edits it | Section 5 |

## 2. The new text, word for word

Three files hold the rules. `merge-verdict` is about the verdict. `review-round`
is about the findings, the review rounds and the landing check. The cleanup stays
in `git-workflow`.

### 2.1 `library/protocols/merge-verdict.md` (new)

The first three paragraphs of its section `adversarial-reviewer` move from
`brief-report#adversarial-reviewer` with no change.

```text
---
roles:
  lead: {}
  adversarial-reviewer: {needs: [lead]}
limits: {no_merge_verdicts: 2}
---
# Merge verdict

## lead

### Merge verdict

This section is for a team with an adversarial reviewer. "Landing check" says
how you find out which members your team has.

Ask for a verdict on the whole task branch when no finding has the state `open`
and, in a team with a reviewer, no P0 or P1 finding has the state `fix claimed`.
In the brief, list each finding with the state `fix claimed` as an item
of `DONE WHEN`: the place, what must be true now, and its test. Give no finding
ID, no reviewer and no conclusion. Do not give the member a review, an earlier
verdict, `findings.md`, `log.md` or your conclusions.

Each verdict comes from a fresh context: a member that got no message and no
brief in this run, or a new process of the member. If each adversarial reviewer
got one, ask the user to restart one, and hand over the brief after the restart. Only a
verdict file that fails `agent-team task check` goes back to the same process,
and that failed file does not count as a verdict.

These are the rules for the `VERDICT` of a verdict:

- `merge` (verdict): Update `findings.md` and rewrite `status.md`. If the scope
  is the whole task branch, defer its P2 findings (see "P2 findings") and do the
  "Landing check". The lead still lands only when the user asks. If the scope
  is smaller, the verdict can verify findings, but it does not count for the
  landing check: fix or defer each P2 finding that it gives, then ask for a
  verdict on the whole task branch.
- `no merge` (verdict): If the verdict has a finding, or an item under
  `## Not checked` that needs a change, write a fix round file with each
  finding, also each P2 finding, and each such item. Get the missing input of
  each other item, and put it in the next brief. If the
  verdict has a P0 or P1 finding and your team has a reviewer, ask for a review
  round of the fixes. Then ask for a new verdict on the whole task branch.

If a `no merge` verdict gives a fix for each of its P0 and P1 findings as code
that it tested, tell the author in the fix round file to apply that code as
written. Then ask for one scoped verdict in place of the review round. Its
scope is the fixes, their diff and the probes that found the problems. Do not
ask for two scoped verdicts in a row.

Count the `no merge` verdicts on the whole task branch in a row. A scoped
verdict does not change the count. A `merge` verdict on the whole task branch
sets it to 0. When the count is {{limit.no_merge_verdicts}} or more, ask the user
before each further verdict, also a scoped one, and list the findings that are
open. One yes of the user allows one verdict.

## adversarial-reviewer

Your brief names the worktree, the commits, the design pages, the plan,
the design records (for example ADRs), the decisions of the owner and the
verdict number `<n>`. If it does not give an item, write "not given" for
it under "Not checked" in the verdict, and do not guess it.

Write the verdict as `outputs/verdict-<n>-{{persona.name}}.md` of the task
folder. Do not write `report-<member>.md`. Put each probe in
`outputs/probes-{{persona.name}}/` of the task folder, not in a worktree.

Write each field line and each section of the verdict template, in its order.

Give each finding the ID `V<n>-<k>`: `<n>` is the verdict number, and `<k>`
counts the findings of the verdict.

{{include "fragments/own-findings-first.md"}}
```

### 2.2 `library/protocols/review-round.md` (the whole file)

The section "Findings register" is the one home for the names of the states. The
landing check stays in this protocol, also with the verdict in it.

```text
---
roles:
  lead: {}
  reviewer: {needs: [lead]}
limits: {plan_rounds: 3, code_rounds: 3}
---
# Review round

## lead

### Findings register

Keep each finding of a task in `findings.md` of the task folder, in a table with
the columns ID, rank, finding, state and evidence. Make the file at the first
finding. Only you write it. Give each finding one row, and never delete a row.

- The ID is the ID that the review or the verdict gives. If two members write
  reviews, or two write verdicts, in one task, put the member name before each
  ID, for example `reviewer-2:R1-1`.
- Give a finding with no ID the next free number of its file. Give a problem
  that only a report or you found the ID `N<n>`, with `<n>` from 1.
- A finding that is in the table already gets no second row. Add its new ID to
  the row, and keep the higher rank.
- A finding of a review or a verdict with no rank counts as P1. Give a finding
  `N<n>` its rank yourself: P1 when an item of the `DONE WHEN` of
  `task-brief.md` is not met because of it, else P2.

Each finding has one of these states:

- `open`: the finding has no fix.
- `fix claimed`: the report of the author names the commit and the test, or says
  why no test fits.
- `verified`: a review or a verdict says, with evidence, that the fix closes
  the finding. No other member sets this state, also not you.
- `deferred`: the fix is work for a later task. The row holds the content of the
  proposed follow-up task.
- `waived`: the user decided that the finding needs no fix. The row holds the
  date and the reason.

When the user waives a finding, or defers a P0 or P1 finding, name this decision
in each later brief for a reviewer or an adversarial reviewer.

In the rules of the lead, an open P0 or P1 finding is one with the state `open`
or `fix claimed`. If a task has reviews or verdicts and no `findings.md`, make
the file from them before the next brief. If `findings.md` is a link or a
folder, or you cannot write it, stop and ask the user.

### P2 findings

Only a P0 or P1 finding asks for another review round. The author fixes each P2
finding in the same fix round as the P0 and P1 findings, with a test where one
fits. If a review has only P2 findings, write a fix round file for them, and ask
for no review round only to check them. The merge verdict verifies these fixes.
In a team with no adversarial reviewer, the review that the landing check needs
verifies them.

You can defer a P2 finding. Defer one when its fix makes the scope of the task
larger. Defer each P2 finding of the `merge` verdict that the landing check
needs, because a fix needs a new verdict. In a team with no adversarial reviewer, do
only one fix round that has only P2 findings. After it, defer each P2 finding
of a review of the whole task branch that has no P0 or P1 finding. Do not ask
the user about one P2 finding during the task: the landing check gives the user
all of them at one time. Only the user waives a finding, and only the user
defers a P0 or P1 finding.

### Review round

If a review, `review-<member>.md`, has an open P0 or P1 finding, write a new
round file (see "Briefs and reports"). Do this until no review has an open P0
or P1 finding, or the limit on the review rounds stops it. In each fix round
file and each later review brief, give the IDs of the findings in
`OPEN FINDINGS`. These are the rules for the other values of the `VERDICT` of a
review:

- `approve` (review): Rewrite `status.md`; go on to the landing check.
- `approve-with-nits` (review): Do what "P2 findings" says. Then go on to the
  landing check.
- `changes-requested` (review): Write a fix round file for the author of the
  change with the findings, then ask for a new review round, unless the limit on
  the review rounds stops it: then take the open findings to the user.

Count the review rounds of each reviewer in a task. Each round of a review
file is one round, also a scoped one. A round is a round for the plan when
what it reviews is only the plan and the design, such as design pages and
design records (for example ADRs). Each other round is a round for the code.
When a reviewer has {{limit.plan_rounds}} rounds for the plan, or
{{limit.code_rounds}} rounds for the code, and a P0 or P1 finding of the task
is still open, also one of another reviewer, do not start another round of
that reviewer: take the open findings to the user. Go on only when the user
allows more.

### Landing check

The members of your team decide which check a landing needs. The section
Hand-offs lists them. If it has no list, or a name does not show what the member
does, ask the user before the first brief, and write the answer in `log.md`.

- With an adversarial reviewer, a landing needs a `merge` verdict whose scope is
  the whole task branch (see "Merge verdict").
- With a reviewer and no adversarial reviewer, a landing needs a review whose
  scope is the whole task branch, in a `review-<member>.md`, with no P0 or P1
  finding.
- With no reviewer and no adversarial reviewer, tell the user that no member
  checked the work, and list each finding that is not verified. Land only when
  the user then says so.

With a reviewer or an adversarial reviewer, do the check in each repository of
the task: in the main checkout of that repository, run
`git rev-parse task/<task id>`. The verdict or the review must name this commit
id as reviewed. A verdict or a review of a slice, or another partial one, does
not count for this commit id. A new commit or a rebase after it changes the
commit id. If no verdict or review of the whole task branch names the commit id,
ask for a new one first. No P0 or P1 finding may be open, and each P2 finding is
verified, deferred or waived.

In each team, before you land, give the user
the list of all P2 findings with their states, with each deferred one as a
proposed follow-up task, and each owner question of a review or a verdict. Land
only after the user answers each owner question. When the user then tells you to
land, that also approves the list.

## reviewer

Write your findings in `outputs/review-{{persona.name}}.md` of the task
folder. Write there also your verdict and the commits that you reviewed, with
the full commit id of the tip that you reviewed
(`git rev-parse task/<task id>`). Next to that id, write the scope of the
review: the whole task branch, or which commits or finding IDs. Each review
round states its own tip and scope.

Give each finding the ID `R<round>-<n>`. `<round>` is 1 for your first review of
the task, and goes up by 1 with each later review. It is not the number in the
field `ROUND` of your brief. `<n>` counts the findings of the round from 1.

{{include "fragments/own-findings-first.md"}}
The same holds for `findings.md` and for each review or verdict of another
member. Then read these files, and add what you missed.

In a later round, check each finding that your brief gives in `OPEN FINDINGS`,
and each open finding of your earlier rounds. For each ID, write under
`## Findings` that the fix closes it, with the evidence, or that it is still
open.
```

### 2.3 `library/fragments/own-findings-first.md` (new)

The two reviewer roles include it. `TestSharedPhrases` refuses the same sentence
in two protocols, so the rule has a fragment.

```text
Write your own findings before you read a report of another member, also when
your brief names the report.
```

### 2.4 The other core files

Each item names the first and the last line of the old text. The new text follows.

`library/teams/default.yaml`: `reviewer: {persona: personas/reviewer}` becomes:

```text
  reviewer: {persona: personas/reviewer}
  adversarial-reviewer: {persona: personas/adversarial-reviewer}
```

`library/personas/developer.yaml`: `- "Edit(/{{team.work_dir}}/*/log.md)"` becomes:

```text
      - "Edit(/{{team.work_dir}}/*/log.md)"
      - "Edit(/{{team.work_dir}}/*/findings.md)"
      - "Edit(/{{team.work_dir}}/archive/*/findings.md)"
```

`library/personas/reviewer.yaml`: `- "Edit(/{{team.work_dir}}/*/log.md)"` becomes:

```text
      - "Edit(/{{team.work_dir}}/*/log.md)"
      - "Edit(/{{team.work_dir}}/*/findings.md)"
      - "Edit(/{{team.work_dir}}/archive/*/findings.md)"
```

`library/personas/adversarial-reviewer.yaml`: `- "Edit(/{{team.work_dir}}/*/log.md)"` becomes:

```text
      - "Edit(/{{team.work_dir}}/*/log.md)"
      - "Edit(/{{team.work_dir}}/*/findings.md)"
      - "Edit(/{{team.work_dir}}/archive/*/findings.md)"
```

`library/personas/adversarial-reviewer.yaml`: `- "Read(/{{team.work_dir}}/*/log.md)"` becomes:

```text
      - "Read(/{{team.work_dir}}/*/log.md)"
      - "Read(/{{team.work_dir}}/*/findings.md)"
      - "Read(/{{team.work_dir}}/archive/*/findings.md)"
```

`library/personas/lead.yaml`: `- "Edit(/{{team.work_dir}}/*/briefs/*.md)"` becomes:

```text
      - "Edit(/{{team.work_dir}}/*/briefs/*.md)"
      - "Edit(/{{team.work_dir}}/archive/*/findings.md)"
```

`library/personas/lead.yaml`: ``files in `worktrees/`. If the code must change, give the change to`` becomes:

```text
  files in `worktrees/`. The one exception is the copy of `findings.md` in
  `archive/` (see "Cleanup" in "Git workflow"). If the code must change, give the change to
```

`library/personas/lead.yaml`: `3. Check the output files of the members, as "Briefs and reports" and "Review` to `land, do the landing check of "Review round", then push` becomes:

```text
  3. Check the output files of the members, as "Briefs and reports", "Review
     round" and "Merge verdict" say. Keep the findings as "Findings register"
     says.
  4. Report the result to the user. Land the work only when the user asks. To
     land, do the "Landing check", then push
```

`library/personas/lead.yaml`: `{{include "protocols/review-round.md#lead"}}` becomes:

```text
  {{include "protocols/review-round.md#lead"}}

  {{include "protocols/merge-verdict.md#lead"}}
```

`library/personas/adversarial-reviewer.yaml`: `{{include "protocols/brief-report.md#adversarial-reviewer"}}` becomes:

```text
  {{include "protocols/merge-verdict.md#adversarial-reviewer"}}
```

`library/personas/adversarial-reviewer.yaml`: ``You do not see earlier reviews, earlier verdicts, `log.md` or other notes`` to `of the lead. Do not read them.` becomes:

```text
  You do not see earlier reviews, earlier verdicts, `findings.md`, `log.md` or
  other notes of the lead. Do not read them.
```

`library/protocols/brief-report.md`: `adversarial-reviewer: {needs: [lead]}` goes.

`library/protocols/brief-report.md`: `## adversarial-reviewer` to `Write each field line and each section of the verdict template, in its order.` goes.

`library/protocols/brief-report.md`: ``The lead writes the briefs, `task-brief.md`, `status.md` and `log.md`, and has no`` to `brief.` becomes:

```text
The lead writes the briefs, `task-brief.md`, `status.md`, `log.md` and
`findings.md`, and has no brief.
```

`library/fragments/no-worktree-change.md`: `Do not change the files in a worktree.` becomes:

```text
Do not change the files in a worktree. In a probe, run no step of "Cleanup"
(see "Git workflow") in a worktree of the task. In a copy of a worktree, make
no link from the copy into a worktree.
```

`library/fragments/review-rubric.md`: `- **P2 Follow-up.** Real, but no requirement of this change depends on` to `a proposed follow-up task.` becomes:

```text
- **P2 Fix or defer.** Real, but no requirement of this change depends on
  it, or it was there before and the change did not make it worse. The lead
  decides if the author fixes it in this task.
```

`library/fragments/review-rubric.md`: `because they mislead the next change. A violation that was there before the` to `change is P2, with a proposed follow-up task. Give the evidence: each` becomes:

```text
because they mislead the next change. A violation that was there before the
change is P2. Give the evidence: each
```

`library/fragments/work-folder.md`: `log.md                # the lead: decisions, the order of landing, the rulings of the members` becomes:

```text
  log.md                # the lead: decisions, the order of landing, the rulings of the members
  findings.md           # the lead: each finding of the task with its state, from the first finding on
```

`library/fragments/work-folder.md`: `is not a task folder.` becomes:

```text
is not a task folder. The folder `archive/` is not a task folder either. It
keeps the `findings.md` of each task after its cleanup.
```

`library/fragments/git-workflow.md`: `` Run `ls -A '{{team.work_dir}}/<task id>'`, and `ls -A` on its `briefs/` `` to `left. Report it and ask the user.` becomes:

```text
   If the task folder has a `findings.md`, archive it first:
   1. Run `mkdir -p '{{team.work_dir}}/archive/<task id>'`.
   2. Run `test -e '{{team.work_dir}}/archive/<task id>/findings.md'`. If it exits
      1, run
      `cp '{{team.work_dir}}/<task id>/findings.md' '{{team.work_dir}}/archive/<task id>/findings.md'`.
      If it exits 0, a copy is there already: do not write over it.
   3. Run `cmp` on the two files. It must exit 0. If it does not, stop and ask
      the user, and remove nothing.

   Then remove the files and the folders:
   1. If the folder `worktrees/` exists, run
      `rmdir '{{team.work_dir}}/<task id>/worktrees'`.
   2. Run `find '{{team.work_dir}}/<task id>' ! -type d`. It prints each file and
      each link, also in a subfolder such as `outputs/probes-<member>/`.
   3. Run `rm -f` on each path that it printed, written out in single quotes, for
      example
      `rm -f '{{team.work_dir}}/<task id>/briefs/brief-developer.md' '{{team.work_dir}}/<task id>/log.md'`.
      Use no glob and no variable. For a long list, use more than one command.
   4. Run `find '{{team.work_dir}}/<task id>' -depth -type d`. Run `rmdir` on each
      folder that it printed, in that order. The last one is the task folder.

   Never use `rm -rf` or `find -delete` (rule 1). If `rmdir` fails, a file or a
   folder is left. Report it and ask the user.
```

`library/fragments/git-workflow.md`: ``1. List the task folders in `{{team.work_dir}}`.`` becomes:

```text
1. List the task folders in `{{team.work_dir}}`. Skip `archive/`.
```

`library/fragments/git-workflow.md`: `and only after the landing` to `check of the review round. In each repository of the task:` becomes:

```text
and only after the landing
  check. In each repository of the task:
```

`library/task-templates/verdict-brief.md`: `MAY NOT READ: <the review files, log.md,` becomes:

```text
MAY NOT READ: <the review files, findings.md, log.md,
```

`library/task-templates/verdict-brief.md`: `READ FIRST: <the files to read first>` becomes:

```text
READ FIRST: <the files to read before the member writes its own findings: no report>
```

`library/task-templates/review-brief.md`: `READ FIRST: <the files to read first>` becomes:

```text
READ FIRST: <the files to read before the member writes its own findings: no report, no other review, no verdict and not findings.md>
```

`library/task-templates/review.md`: `Write each finding with its rank (P0, P1 or P2), its evidence` becomes:

```text
Write each finding with its ID, its rank (P0, P1 or P2), its evidence
```

`library/task-templates/verdict.md`: `Write each finding with its rank (P0, P1 or P2), its requirement` becomes:

```text
Write each finding with its ID, its rank (P0, P1 or P2), its requirement
```

### 2.5 The archive and the removal

Tried on: `sh DATA/cleanup_trial.sh <new folder>` on 11 throwaway task folders
in a work folder with a space in its name (GNU coreutils 9.7). The output is
`DATA/cleanup_trial.txt`.

| Case | Result |
|---|---|
| `findings.md`, a probe folder with a subfolder, an empty folder, a hidden file, a name with a space, and three links (to a file, to a folder, to nothing) | The task folder is gone, the copy is in the archive, and the targets of the links stay |
| No `findings.md`, and no probe folder | The task folder is gone, with no archive folder |
| An empty probe folder | The task folder is gone |
| A read-only `findings.md` | The copy is made, and the task folder is gone |
| `archive/<task id>/findings.md` exists with the same content | `cmp` exits 0, and the task folder is gone |
| `archive/<task id>/findings.md` exists with other content | `cmp` exits 1. The lead stops, and nothing is removed |
| `findings.md` is a folder | `cmp` exits 2. The lead stops, and nothing is removed |
| `findings.md` is a link | The archive gets the content. Only the link is removed |
| `outputs/` is a link | The check that is there today stops the lead |
| A file is left in `worktrees/` | `rmdir` fails before the first `rm`, and nothing is removed |
| A name with a `'` | The task folder is gone |

The first draft had `cp -n`. GNU `cp` prints a warning that `-n` is not portable,
so the text uses `test -e` before `cp`.

What the trial misses: macOS, a name with a line end (then a file is left, and
`rmdir` fails), and a lead that writes a path wrong. The script reads the list
with a loop, and the lead writes each path by hand.

### 2.6 The project layer, the process page and `quality.md`

The form is that of section 2.4. Section 3 gives the reason for each rule.

`.agent-team/teams/default.yaml`: `adversarial-reviewer: {persona: core:personas/adversarial-reviewer}` goes.

`.agent-team/personas/lead-trial.yaml`: `Trial rules for review and merge (they win over steps 3 and 4 above, and` to `over "Briefs and reports" and "Review round"):` becomes:

```text
  Trial rules for review and merge (they win over steps 3 and 4 above, and
  over "Briefs and reports", "Findings register", "P2 findings", "Review
  round", "Landing check" and "Merge verdict"). The core has rules 1 to 4 and
  11 now, and the numbers of the other rules stay, because other files name
  them:
```

`.agent-team/personas/lead-trial.yaml`: ``1. Keep `findings.md` in the task folder: one row per finding, never`` to `8. Before cleanup` becomes:

```text
  5. For a new process of the adversarial reviewer (see "Merge verdict"),
     tell the user in the restart request how the outside session starts one:
     `hc kill` on the member, then `hc run` with the brief (trial `I-76`).
  6. If a verdict finds a new P1 of the same kind as an earlier one, stop
     and ask the user for a systematic fix. A plan review follows section
     13.6 of the process page, not "Merge verdict".
  7. At the verdict, follow section 13.5 of the process page (trial
     `L-20261222-70fa32`), and section 13.3 for the list of the P2 findings
     (trial `L-20261222-8dc3c8`).
  8. Before cleanup
```

`.agent-team/personas/lead-trial.yaml`: `` `{{team.work_dir}}/archive/<task id>/` (trial `I-83`). For each `` to `checks of step b of "Probe folders" (below). Then run` becomes:

```text
     `{{team.work_dir}}/archive/<task id>/` (trial `I-83`). Run
```

`.agent-team/personas/lead-trial.yaml`: ``Probe folders (trial `I-10`): in cleanup step 5, after`` to ``Last copy (trial `I-13`): as the last step before the`` becomes:

```text
     Last copy (trial `I-13`): as the last step before the
```

`.agent-team/personas/lead-trial.yaml`: `` `rm -f` of cleanup step 5, after the probe and data folders, copy `log.md` `` to `copy. Each` becomes:

```text
     first `rm -f` of cleanup step 5, copy `log.md` to the archive again. The
     archive then has the outputs of the archive check. Then run `cmp` on each
     file of the first list and its copy. Each
```

`.agent-team/personas/lead-trial.yaml`: ``folder. `archive/` is not a task folder: keep it when you look for`` to `edits to the files of a task folder.` becomes:

```text
     folder. These archive writes are an exception to the core limit on
     edits to the files of a task folder.
```

`.agent-team/personas/lead-trial.yaml`: `11. When a verdict gives a fix as code that it tested, the fix brief` to `whole task branch before you land.` goes.

`.agent-team/personas/lead-trial.yaml`: `For such findings, follow section 13.3 of the process page (trial` to `` `L-20261222-8dc3c8`). They do not stop the landing. `` becomes:

```text
     For such findings, follow "P2 findings". They do not stop the landing.
```

`.agent-team/personas/lead-trial.yaml`: `The light check replaces the review of the whole task branch that the` to `tip. Before` becomes:

```text
     The light check replaces the verdict that "Landing check" requires, so no
     verdict needs to name the tip. Before
```

`.agent-team/personas/lead-trial.yaml`: `command for the next number). A member that finds a needed item (a` to `report, and you write the item. Two exceptions:` becomes:

```text
     command for the next number). A member that finds a needed item (a
     gap, a deferred finding, a follow-up) reports its content in its
     report, and you write the item as section 13.3 of the process page
     says. Two exceptions:
```

`.agent-team/personas/reviewer-trial.yaml`: ``Review rounds: give each finding the ID `R<round>-<number>`. In round 2`` to `code, report only P0 and P1 findings that a fix caused. Put other new` becomes:

```text
  In a round whose scope is a fix, report on the changed code only P0 and P1
  findings that the fix caused. Put other new
```

`.agent-team/personas/reviewer-trial.yaml`: `` `L-20261222-391d23`). For a P2 finding, follow section 13.3 (trial `` to `` `L-20261222-8dc3c8`). In your first review `` becomes:

```text
`L-20261222-391d23`). In your first review
```

`.agent-team/personas/reviewer-trial.yaml`: `{{include "fragments/probes-no-cleanup.md"}}` goes.

`.agent-team/personas/adversarial-reviewer-trial.yaml`: ``# `findings.md` is the findings register of the lead (lesson `I-3`, rule 1 of`` to `- "Read(/{{team.work_dir}}/*/findings.md)"` goes.

`.agent-team/personas/adversarial-reviewer-trial.yaml`: `{{include "fragments/probes-no-cleanup.md"}}` goes.

`.agent-team/personas/adversarial-reviewer-trial.yaml`: ``review: follow section 13.6 (trial `L-20261222-8105ce`). When the brief of a`` to `` `L-20261222-8dc3c8`). `` becomes:

```text
  review: follow section 13.6 (trial `L-20261222-8105ce`).
```

`.agent-team/personas/process-steward.yaml`: `- "Edit(/{{team.work_dir}}/*/log.md)"` becomes:

```text
      - "Edit(/{{team.work_dir}}/*/log.md)"
      - "Edit(/{{team.work_dir}}/*/findings.md)"
```

`.agent-team/personas/developer-done.yaml`: `- In a fix round, for each P2 or lower finding, follow section 13.3 (trial` to `` `L-20261222-8dc3c8`). `` goes.

`docs/80-development/50-process-feedback.md`: `**Who and when:** the lead, the developer and the reviewers, in each review round` to `` `I-18`). `` becomes:

```text
**Who and when:** the lead, at the verdict and after it.
**Lesson:** `L-20261222-8dc3c8`.

The rule for P2 findings is in the role `lead` of the core protocol
`review-round` (`library/protocols/review-round.md`, "P2 findings" and "Landing
check"). This section has only the parts of this repository.

The proposed follow-up task of a deferred finding is a backlog item. This holds
also for a problem that only a report or the lead found: it gets a row and a rank
in `findings.md` as the core protocol says, and an item when the lead defers it.
The lead defers a P2 finding as a lead ruling, and gives the owner the list of the P2 findings at
the verdict, with the list of its rulings (section 13.5). Rule 15 of the lead
says which fix goes to a task of its own (lesson `I-18`).
```

`docs/80-development/50-process-feedback.md`: ``After `no merge`, the developer fixes the plan, no second plan review runs, and`` to `review.` becomes:

```text
After `no merge`, the developer fixes the plan, no second plan review runs, and
the first code review checks these fixes. The rules of the core protocol
`merge-verdict` for `merge` and `no merge` are for a verdict on the code and do
not apply to a plan review.
```

`docs/80-development/50-process-feedback.md`: ``the adversarial reviewer fresh for it, as for a verdict (trials `I-92` and`` to `` `I-76`). `` becomes:

```text
the adversarial reviewer fresh for it, as for a verdict (the core protocol
`merge-verdict`, and trial `I-76`).
```

`docs/80-development/50-process-feedback.md`: `7.9](../20-config-generator.md#79-protocols)), so no review needs to name the` to `tip.` becomes:

```text
  7.9](../20-config-generator.md#79-protocols)), so no review and no verdict needs
  to name the tip.
```

`.claude/rules/quality.md`: `the project layer. The reviewer reports the findings, the` to `decisions for the owner, and a verdict: ready to merge or not.` becomes:

```text
  the project layer. The reviewer reports the findings, the
  decisions for the owner, and a verdict: ready to merge or not.
- The merge verdict comes from a reviewer that follows the persona
  [adversarial reviewer](../../library/personas/adversarial-reviewer.yaml), also
  in work outside a team run.
```

`.claude/rules/quality.md`: `test in the suite. For a P2 finding, follow` to `the approval of the owner to defer it.` becomes:

```text
  test in the suite. For a P2 finding, follow "P2 findings" of the core protocol
  [review-round](../../library/protocols/review-round.md).
- Fix each P0 and P1 finding before the merge.
```

`.claude/rules/quality.md`: `- After the fixes of the P0 and P1 findings, a scoped re-review examines each of` to `rounds cannot give the final verdict.` becomes:

```text
- After the fixes of the P0 and P1 findings, a scoped re-review examines each of
  them. When a verdict gave the fixes as code that it tested, a scoped verdict
  examines them instead (the core protocol
  [merge-verdict](../../library/protocols/merge-verdict.md)).
- The merge verdict comes from a new reviewer that follows the persona of section
  4. A reviewer that saw earlier rounds cannot give the final verdict.
```

`.claude/rules/quality.md`: ``the round limits of the core protocol `review-round` hold`` to `them). At a limit, the lead takes the open findings to the owner.` becomes:

```text
  the limits of the core protocols `review-round` and `merge-verdict` hold
  (`library/protocols/`, and a project file that changes them). At a limit, the
  lead takes the open findings to the owner.
```

`.claude/rules/quality.md`: `- [ ] A new reviewer gave the verdict "ready to merge".` becomes:

```text
- [ ] A new reviewer that follows the persona of section 4 gave the verdict
      `merge` on the commit that lands.
```

The file `.agent-team/fragments/probes-no-cleanup.md` goes.

## 3. The rules of the project layer

### 3.1 `lead-trial.yaml`, rules 1 to 12

The numbers of the rules that stay do not change, because tests, items and
lessons name them.

| Rule | Answer | Part that moves or goes | Part that stays, and why |
|---|---|---|---|
| 1 | Moves to `review-round#lead` | "Keep `findings.md` in the task folder: one row per finding, never deleted", the IDs, and the link to an old ID. The columns become five | None |
| 2 | Moves to `review-round#lead` | "open, fix claimed", "verified", "deferred" and "waived". The names "closed" and "owner question" go: "closed" says the same as "verified", and an owner question is in its review and in the landing check | None. "backlog item" stays in section 13.3 |
| 3 | Moves to `review-round#lead` | "Each fix brief and each later review brief names the open IDs" | None |
| 4 | Goes | "Review rounds: their limit is in "Review round" above" only points | None |
| 5 | Moves in part to `merge-verdict#lead` | "When no review has an open P0 or P1, write a brief for the adversarial reviewer", "Do not give it a review, `findings.md`, `log.md` or your conclusions", and the fresh context (`I-92`) | "`hc kill` on the member, then `hc run` with the brief" (`I-76`): the way of this team to restart |
| 6 | Moves in part to `merge-verdict#lead` | "add its findings to `findings.md`, brief the fixes, run a scoped review round" and the limit of 2 | "If a verdict finds a new P1 of the same kind as an earlier one, stop", because no owner decision moves it, and the pointer to section 13.6 |
| 7 | Moves in part to `review-round#lead` | "Land only after a `merge` verdict whose scope is the whole task branch", the open findings and the tip check | "(except a change of rule 13)" and the pointers to sections 13.3 and 13.5 |
| 8 | Stays in part | The two parts "Probe folders" (with `find -delete`) and "Data folders" go: the new cleanup removes both by name | The archive of each file, `I-83` and `I-13`: G4-D5 moves only `findings.md` |
| 9 | Stays | None | G4b has the edge case list. `I-102` stays (G4-D4) |
| 10 | Stays | None | `I-100` stays (G4-D4) |
| 11 | Moves to `merge-verdict#lead` | "tells the developer to apply it as written. The next verdict is scoped", and that it does not count for the landing | None |
| 12 | Stays | None. Its pointer to section 13.3 becomes "P2 findings" | G4-D4 |

### 3.2 The two reviewer patches

| Paragraph | Answer |
|---|---|
| `reviewer-trial.yaml`, "Review rounds: give each finding the ID" | Moves to `review-round#reviewer`: the ID, and the check of each open finding. Stays: "On the changed code, report only P0 and P1 findings that a fix caused" and "P2 found in passing". In a core team with no adversarial reviewer, that rule makes the gate weaker |
| `reviewer-trial.yaml`, "Trial `I-100`" | Stays (G4-D4) |
| `reviewer-trial.yaml`, "The rules of a task" | Stays. The pointer to section 13.3 goes, because no part of that section is for a reviewer after the change |
| `reviewer-trial.yaml`, the include `probes-no-cleanup` | Moves to `no-worktree-change.md` (T9) |
| `reviewer-trial.yaml`, the other includes and the process notes | Stay: rules of this repository |
| `adversarial-reviewer-trial.yaml`, the `Read` deny of `findings.md` with its comment | Moves to the core persona |
| `adversarial-reviewer-trial.yaml`, the include `probes-no-cleanup` | Moves to `no-worktree-change.md` (T9) |
| `adversarial-reviewer-trial.yaml`, the two paragraphs "Trial `I-10`" | Stay. No owner decision moves them, and the second one names commands of this repository |
| `adversarial-reviewer-trial.yaml`, "The rules of a task" | Stays. The pointer to section 13.3 goes, because the brief lists each fix as an item of `DONE WHEN` |
| `adversarial-reviewer-trial.yaml`, the other includes and the process notes | Stay: rules of this repository |

The line of the member in `.agent-team/teams/default.yaml` goes. The pointer to
section 13.3 in `developer-done.yaml` goes too: the fix round file names each
finding. `process-steward.yaml` gets the `Edit` deny of `findings.md`.

## 4. The teams

The prompt of the lead is the same text in each team, except the list of the
members in "Hand-offs". So the text names each case.

| Team | The text that decides |
|---|---|
| Default | "With an adversarial reviewer, a landing needs a `merge` verdict whose scope is the whole task branch" |
| No adversarial reviewer | "With a reviewer and no adversarial reviewer, a landing needs a review whose scope is the whole task branch, in a `review-<member>.md`, with no P0 or P1 finding" |
| No reviewer | The first line decides. After a `no merge`, "If the verdict has a P0 or P1 finding and your team has a reviewer" gives no review round, and the next verdict verifies each fix |
| Neither | "With no reviewer and no adversarial reviewer, tell the user that no member checked the work". The check of the commit id starts with "With a reviewer or an adversarial reviewer", so it does not hold here |
| Two adversarial reviewers | "a member that got no message and no brief in this run". The register puts the member name before the ID |
| A persona of the project that extends the adversarial reviewer under another name | "If it has no list, or a name does not show what the member does, ask the user before the first brief" |
| `messages: null` | The same sentence: "Hand-offs" has no list then |

Tried on: `DATA/zz_g4a_test.go.txt` as a test in the copy with the design. It
builds 9 teams: the seven of this table, a team that adds the member again, and
a project file that has only `limits: {no_merge_verdicts: 4}`. All 9 build. Each
lead prompt has each of the three landing lines one time. The last team says
"When the count is 4 or more,". The output is `DATA/teams.txt`, and the prompts are in
`DATA/lead-prompts/`.

What the probe misses: if a lead obeys the text. Only a run shows that.

## 5. The deny and allow rules

| Persona | New rule | ADR row | Case in `denyrules_test.go` |
|---|---|---|---|
| `developer` | `Edit(/{{team.work_dir}}/*/findings.md)`, `Edit(/{{team.work_dir}}/archive/*/findings.md)` | New rows in the table of ADR 0049, next to the rows for `log.md` of ADR 0035 | `pathCases`, member `developer`: two paths more in `denied`, and a `findings.md` of a worktree in `allowed` |
| `reviewer` | The same two | The same | `pathCases`, member `reviewer`: the same, and the read of the register in `allowed` |
| `adversarial-reviewer` | The same two, and the same two patterns as `Read` rules | The row "`adversarial-reviewer` (this project) reading `findings.md`" of ADR 0035 moves to the core | `pathCases`, member `adversarial-reviewer`: four paths more in `denied` |
| `lead` | Allow: `Edit(/{{team.work_dir}}/archive/*/findings.md)` | New row in ADR 0049 | `pathCases`, member `lead`: the archive path in `allowed` |
| `process-steward` (this project) | `Edit(/{{team.work_dir}}/*/findings.md)`. Its rule for `archive/**` is there already | The bullet "Project layer" of ADR 0035 | `TestProjectLayerDenyRules`: one rule and one path more. The entry of `adversarial-reviewer-trial.yaml` goes |

A `*` stays in one path part. So `*/findings.md` does not reach
`archive/<task id>/findings.md`, and a second pattern names it. That is right:
after the cleanup, the copy is the only record, and a reopened task with the same
ID has its old findings there.

Tried on: `DATA/zz_g4adeny_test.go.txt` in the copy with the design, 24 lines in
`DATA/deny.txt`. For the three members, one rule matches an edit of each of the
two paths. For the adversarial reviewer, one rule also matches a read of each. No
rule matches `worktrees/r/findings.md`, which is a file of a repository.

Boundary: a deny rule does not stop a program that a member runs, such as a
script that opens the file. ADR 0035 has this limit for each rule. On macOS, the
file system can ignore the case of a name. No rule names another spelling, as
for `log.md` today.

## 6. The events

Each cell quotes the text after the change. "no rule" says that the text has no
rule for the event. `DATA/build_plan.py` compares each quote with its text and
fails on a quote that is not there. It does not check a "no rule" cell. I read each of
them against its whole text. It compared 20 events and 57 quotes.

"Other core text" is the rubric, the git workflow, the work folder and the persona
`lead`. "Process page" is `docs/80-development/50-process-feedback.md`.

| Event | The one answer | review-round | merge-verdict | other core text | lead-trial.yaml | process page | quality.md |
|---|---|---|---|---|---|---|---|
| A review with only P2 findings | a fix round, and no review round only for it | “If a review has only P2 findings, write a fix round file for them, and ask for no review round only to check them.” | no rule | “The lead decides if the author fixes it in this task.” | no rule | “The rule for P2 findings is in the role `lead` of the core protocol `review-round`” | “For a P2 finding, follow "P2 findings" of the core protocol” |
| A review with a P0 or P1 finding | a fix round, then a review round | “Write a fix round file for the author of the change with the findings, then ask for a new review round, unless the limit on the review rounds stops it” | no rule | “Only P0 and P1 findings stop the merge.” | no rule | no rule | “Fix each P0 and P1 finding before the merge.” |
| A finding of a review or a verdict with no rank | it counts as P1 | “A finding of a review or a verdict with no rank counts as P1.” | no rule | no rule | no rule | no rule | no rule |
| A report names a problem outside the task | the lead gives it a row and a rank, here P2, and defers it | “Give a finding `N<n>` its rank yourself: P1 when an item of the `DONE WHEN` of `task-brief.md` is not met because of it, else P2.” | no rule | no rule | “and you write the item as section 13.3 of the process page says.” | “This holds also for a problem that only a report or the lead found” | no rule |
| `merge` on the whole task branch | the landing check, then the word of the user | “With an adversarial reviewer, a landing needs a `merge` verdict whose scope is the whole task branch” | “defer its P2 findings (see "P2 findings") and do the "Landing check". The lead still lands only when the user asks.” | “Land the work only when the user asks.” | “At the verdict, follow section 13.5 of the process page” | “and lists them all for the owner at the verdict.” | “The merge happens only when the owner asks for it.” |
| `merge` with P2 findings | defer them, and list them at the landing | “Defer each P2 finding of the `merge` verdict that the landing check needs, because a fix needs a new verdict.” | “defer its P2 findings (see "P2 findings")” | no rule | “and section 13.3 for the list of the P2 findings” | “gives the owner the list of the P2 findings at the verdict” | “The report lists each ruling, each deferred item” |
| `no merge` with a P0 or P1 finding | fix all findings, a review round, a new verdict | no rule | “write a fix round file with each finding, also each P2 finding, and each such item.” | no rule | “If a verdict finds a new P1 of the same kind as an earlier one, stop and ask the user for a systematic fix.” | “The rules of the core protocol `merge-verdict` for `merge` and `no merge` are for a verdict on the code” | “a scoped re-review examines each of them.” |
| `no merge` with no P0 or P1 finding | give the missing input, no review round, a new verdict | no rule | “Get the missing input of each other item, and put it in the next brief. If the verdict has a P0 or P1 finding and your team has a reviewer, ask for a review round of the fixes.” | no rule | no rule | no rule | no rule |
| `no merge` with tested code for each P0 and P1 finding | apply the code, one scoped verdict, then a verdict on the whole branch | no rule | “Then ask for one scoped verdict in place of the review round.” | no rule | no rule | no rule | “When a verdict gave the fixes as code that it tested, a scoped verdict examines them instead” |
| A scoped `merge` | it verifies findings, and a verdict on the whole branch follows | “A verdict or a review of a slice, or another partial one, does not count for this commit id.” | “the verdict can verify findings, but it does not count for the landing check: fix or defer each P2 finding that it gives, then ask for a verdict on the whole task branch.” | no rule | no rule | no rule | no rule |
| A commit or a rebase after the `merge` | a new verdict on the whole branch | “A new commit or a rebase after it changes the commit id. If no verdict or review of the whole task branch names the commit id, ask for a new one first.” | no rule | no rule | no rule | “because a commit there would need a new verdict.” | “gave the verdict `merge` on the commit that lands.” |
| The second or a later `no merge` in a row on the whole branch | ask the user before each further verdict, also a scoped one | no rule | “When the count is {{limit.no_merge_verdicts}} or more, ask the user before each further verdict, also a scoped one” | no rule | no rule | “The plan review does not count for the limit of whole-branch verdicts” | “At a limit, the lead takes the open findings to the owner.” |
| A deferred P2 finding | the lead defers it, and the landing list shows it | “Defer one when its fix makes the scope of the task larger.” | no rule | no rule | “For each review finding that you defer, follow "Small review findings"” | “The proposed follow-up task of a deferred finding is a backlog item.” | no rule |
| A waived finding | only the user waives | “Only the user waives a finding, and only the user defers a P0 or P1 finding.” | no rule | no rule | no rule | no rule | no rule |
| A P0 or P1 finding that the user defers | each later reviewer learns of the decision | “When the user waives a finding, or defers a P0 or P1 finding, name this decision in each later brief for a reviewer or an adversarial reviewer.” | no rule | no rule | no rule | no rule | “At a limit, the lead takes the open findings to the owner.” |
| An owner question of a review or a verdict | the user answers it before the landing | “each owner question of a review or a verdict. Land only after the user answers each owner question.” | no rule | “is a question for the owner, not a finding.” | “At the verdict, follow section 13.5 of the process page” | “answers each such question, as the core protocol `review-round` asks.” | “Find the open questions. Ask the owner.” |
| An item that comes up after the `merge` | no commit on the task branch | “Defer each P2 finding of the `merge` verdict that the landing check needs” | no rule | no rule | “An item that comes up after the `merge` verdict of the whole task branch goes where section 13.3 of the process page says” | “does not go on the task branch, because a commit there would need a new verdict.” | no rule |
| The cleanup | copy the register, then remove by name | no rule | no rule | “If the task folder has a `findings.md`, archive it first:” | “Before cleanup, copy each regular file of the task folder” | “At cleanup, before the lead deletes the task folder, the lead copies” | no rule |
| A landing with no reviewer and no adversarial reviewer | say that no member checked the work, and ask | “tell the user that no member checked the work, and list each finding that is not verified. Land only when the user then says so.” | no rule | no rule | no rule | no rule | no rule |
| A light check of this repository | no review and no verdict | no rule | no rule | no rule | “The light check replaces the verdict that "Landing check" requires” | “so no review and no verdict needs to name the tip.” | no rule |

Two rows have a text that adds to the core. In the row "`no merge` with a P0 or
P1 finding", rule 6 stops the lead for one kind of finding. In the row "A light
check of this repository", rule 13 takes away the gate. The first paragraph of the
trial rules says that they win over the core sections, so each row has one
answer.

## 7. What each added sentence needs

This is the check against D21 of ADR 0018: a core rule must not need a file, a
member or a rule that only this project has. The table has 94 rows, one for
each sentence of the protocols and of the two fragments that the start tip does
not have. `DATA/build_plan.py` makes it. It fails when a sentence has a name in
backticks that no core file gives. A sentence that names a member or the user
holds in each team, because section 4 names each case.

| Text | Added sentence | Needs, and the core text that gives it | Members that it names |
|---|---|---|---|
| review-round.md | Keep each finding of a task in `findings.md` of the task folder, in a table with the columns ID, rank, finding, state and evidence. | `findings.md` from `fragments/work-folder.md` | none |
| review-round.md | Make the file at the first finding. | nothing | none |
| review-round.md | Only you write it. | nothing | none |
| review-round.md | Give each finding one row, and never delete a row. | nothing | none |
| review-round.md | The ID is the ID that the review or the verdict gives. | nothing | adversarial reviewer, reviewer |
| review-round.md | If two members write reviews, or two write verdicts, in one task, put the member name before each ID, for example `reviewer-2:R1-1`. | nothing | adversarial reviewer, reviewer |
| review-round.md | Give a finding with no ID the next free number of its file. | nothing | none |
| review-round.md | Give a problem that only a report or you found the ID `N<n>`, with `<n>` from 1. | nothing | none |
| review-round.md | A finding that is in the table already gets no second row. | nothing | none |
| review-round.md | Add its new ID to the row, and keep the higher rank. | nothing | none |
| review-round.md | A finding of a review or a verdict with no rank counts as P1. | nothing | adversarial reviewer, reviewer |
| review-round.md | Give a finding `N<n>` its rank yourself: | nothing | none |
| review-round.md | P1 when an item of the `DONE WHEN` of `task-brief.md` is not met because of it, else P2. | `task-brief.md` from `fragments/work-folder.md`; `DONE WHEN` from `task-templates/verdict-brief.md` | none |
| review-round.md | Each finding has one of these states: | nothing | none |
| review-round.md | `open`: the finding has no fix. | nothing | none |
| review-round.md | `fix claimed`: the report of the author names the commit and the test, or says why no test fits. | nothing | none |
| review-round.md | `verified`: a review or a verdict says, with evidence, that the fix closes the finding. | nothing | adversarial reviewer, reviewer |
| review-round.md | No other member sets this state, also not you. | nothing | none |
| review-round.md | `deferred`: the fix is work for a later task. | nothing | none |
| review-round.md | The row holds the content of the proposed follow-up task. | nothing | none |
| review-round.md | `waived`: the user decided that the finding needs no fix. | nothing | user |
| review-round.md | The row holds the date and the reason. | nothing | none |
| review-round.md | When the user waives a finding, or defers a P0 or P1 finding, name this decision in each later brief for a reviewer or an adversarial reviewer. | nothing | adversarial reviewer, reviewer, user |
| review-round.md | In the rules of the lead, an open P0 or P1 finding is one with the state `open` or `fix claimed`. | nothing | none |
| review-round.md | If a task has reviews or verdicts and no `findings.md`, make the file from them before the next brief. | `findings.md` from `fragments/work-folder.md` | adversarial reviewer |
| review-round.md | If `findings.md` is a link or a folder, or you cannot write it, stop and ask the user. | `findings.md` from `fragments/work-folder.md` | user |
| review-round.md | Only a P0 or P1 finding asks for another review round. | nothing | reviewer |
| review-round.md | The author fixes each P2 finding in the same fix round as the P0 and P1 findings, with a test where one fits. | nothing | none |
| review-round.md | If a review has only P2 findings, write a fix round file for them, and ask for no review round only to check them. | nothing | reviewer |
| review-round.md | The merge verdict verifies these fixes. | nothing | adversarial reviewer |
| review-round.md | In a team with no adversarial reviewer, the review that the landing check needs verifies them. | nothing | adversarial reviewer, reviewer |
| review-round.md | You can defer a P2 finding. | nothing | none |
| review-round.md | Defer one when its fix makes the scope of the task larger. | nothing | none |
| review-round.md | Defer each P2 finding of the `merge` verdict that the landing check needs, because a fix needs a new verdict. | `merge` from `task-templates/verdict.md` | adversarial reviewer |
| review-round.md | In a team with no adversarial reviewer, do only one fix round that has only P2 findings. | nothing | adversarial reviewer |
| review-round.md | After it, defer each P2 finding of a review of the whole task branch that has no P0 or P1 finding. | nothing | reviewer |
| review-round.md | Do not ask the user about one P2 finding during the task: the landing check gives the user all of them at one time. | nothing | user |
| review-round.md | Only the user waives a finding, and only the user defers a P0 or P1 finding. | nothing | user |
| review-round.md | In each fix round file and each later review brief, give the IDs of the findings in `OPEN FINDINGS`. | `OPEN FINDINGS` from `task-templates/review-brief.md` | reviewer |
| review-round.md | Do what "P2 findings" says. | "P2 findings" from `protocols/review-round.md` | none |
| review-round.md | Then go on to the landing check. | nothing | none |
| review-round.md | The members of your team decide which check a landing needs. | nothing | none |
| review-round.md | The section Hand-offs lists them. | Hand-offs from `internal/resolve/handoffs.go` | none |
| review-round.md | If it has no list, or a name does not show what the member does, ask the user before the first brief, and write the answer in `log.md`. | `log.md` from `fragments/work-folder.md` | user |
| review-round.md | With an adversarial reviewer, a landing needs a `merge` verdict whose scope is the whole task branch (see "Merge verdict"). | `merge` from `task-templates/verdict.md`; "Merge verdict" from `protocols/merge-verdict.md` | adversarial reviewer |
| review-round.md | With a reviewer and no adversarial reviewer, a landing needs a review whose scope is the whole task branch, in a `review-<member>.md`, with no P0 or P1 finding. | `review-<member>.md` from `fragments/work-folder.md` | adversarial reviewer, reviewer |
| review-round.md | With no reviewer and no adversarial reviewer, tell the user that no member checked the work, and list each finding that is not verified. | nothing | adversarial reviewer, reviewer, user |
| review-round.md | Land only when the user then says so. | nothing | user |
| review-round.md | With a reviewer or an adversarial reviewer, do the check in each repository of the task: in the main checkout of that repository, run `git rev-parse task/<task id>`. | `git rev-parse task/<task id>` from `fragments/git-workflow.md` | adversarial reviewer, reviewer |
| review-round.md | The verdict or the review must name this commit id as reviewed. | nothing | adversarial reviewer, reviewer |
| review-round.md | A verdict or a review of a slice, or another partial one, does not count for this commit id. | nothing | adversarial reviewer, reviewer |
| review-round.md | A new commit or a rebase after it changes the commit id. | nothing | none |
| review-round.md | If no verdict or review of the whole task branch names the commit id, ask for a new one first. | nothing | adversarial reviewer, reviewer |
| review-round.md | No P0 or P1 finding may be open, and each P2 finding is verified, deferred or waived. | nothing | none |
| review-round.md | In each team, before you land, give the user the list of all P2 findings with their states, with each deferred one as a proposed follow-up task, and each owner question of a review or a verdict. | nothing | adversarial reviewer, reviewer, user |
| review-round.md | Land only after the user answers each owner question. | nothing | user |
| review-round.md | When the user then tells you to land, that also approves the list. | nothing | user |
| review-round.md | Give each finding the ID `R<round>-<n>`. | nothing | none |
| review-round.md | `<round>` is 1 for your first review of the task, and goes up by 1 with each later review. | nothing | reviewer |
| review-round.md | It is not the number in the field `ROUND` of your brief. | `ROUND` from `task-templates/review-brief.md` | none |
| review-round.md | `<n>` counts the findings of the round from 1. | nothing | none |
| review-round.md | The same holds for `findings.md` and for each review or verdict of another member. | `findings.md` from `fragments/work-folder.md` | adversarial reviewer, reviewer |
| review-round.md | Then read these files, and add what you missed. | nothing | none |
| review-round.md | In a later round, check each finding that your brief gives in `OPEN FINDINGS`, and each open finding of your earlier rounds. | `OPEN FINDINGS` from `task-templates/review-brief.md` | none |
| review-round.md | For each ID, write under `## Findings` that the fix closes it, with the evidence, or that it is still open. | `## Findings` from `task-templates/review.md` | none |
| merge-verdict.md | This section is for a team with an adversarial reviewer. "Landing check" says how you find out which members your team has. | "Landing check" from `protocols/review-round.md` | adversarial reviewer |
| merge-verdict.md | Ask for a verdict on the whole task branch when no finding has the state `open` and, in a team with a reviewer, no P0 or P1 finding has the state `fix claimed`. | nothing | adversarial reviewer, reviewer |
| merge-verdict.md | In the brief, list each finding with the state `fix claimed` as an item of `DONE WHEN`: the place, what must be true now, and its test. | `DONE WHEN` from `task-templates/verdict-brief.md` | none |
| merge-verdict.md | Give no finding ID, no reviewer and no conclusion. | nothing | reviewer |
| merge-verdict.md | Do not give the member a review, an earlier verdict, `findings.md`, `log.md` or your conclusions. | `findings.md` from `fragments/work-folder.md`; `log.md` from `fragments/work-folder.md` | adversarial reviewer, reviewer |
| merge-verdict.md | Each verdict comes from a fresh context: a member that got no message and no brief in this run, or a new process of the member. | nothing | adversarial reviewer |
| merge-verdict.md | If each adversarial reviewer got one, ask the user to restart one, and hand over the brief after the restart. | nothing | adversarial reviewer, user |
| merge-verdict.md | Only a verdict file that fails `agent-team task check` goes back to the same process, and that failed file does not count as a verdict. | `agent-team task check` from `protocols/brief-report.md` | adversarial reviewer |
| merge-verdict.md | Update `findings.md` and rewrite `status.md`. | `findings.md` from `fragments/work-folder.md`; `status.md` from `fragments/work-folder.md` | none |
| merge-verdict.md | If the scope is the whole task branch, defer its P2 findings (see "P2 findings") and do the "Landing check". | "P2 findings" from `protocols/review-round.md`; "Landing check" from `protocols/review-round.md` | none |
| merge-verdict.md | If the scope is smaller, the verdict can verify findings, but it does not count for the landing check: fix or defer each P2 finding that it gives, then ask for a verdict on the whole task branch. | nothing | adversarial reviewer |
| merge-verdict.md | If the verdict has a finding, or an item under `## Not checked` that needs a change, write a fix round file with each finding, also each P2 finding, and each such item. | `## Not checked` from `task-templates/verdict.md` | adversarial reviewer |
| merge-verdict.md | Get the missing input of each other item, and put it in the next brief. | nothing | none |
| merge-verdict.md | If the verdict has a P0 or P1 finding and your team has a reviewer, ask for a review round of the fixes. | nothing | adversarial reviewer, reviewer |
| merge-verdict.md | Then ask for a new verdict on the whole task branch. | nothing | adversarial reviewer |
| merge-verdict.md | If a `no merge` verdict gives a fix for each of its P0 and P1 findings as code that it tested, tell the author in the fix round file to apply that code as written. | `no merge` from `task-templates/verdict.md` | adversarial reviewer |
| merge-verdict.md | Then ask for one scoped verdict in place of the review round. | nothing | adversarial reviewer, reviewer |
| merge-verdict.md | Its scope is the fixes, their diff and the probes that found the problems. | nothing | none |
| merge-verdict.md | Do not ask for two scoped verdicts in a row. | nothing | adversarial reviewer |
| merge-verdict.md | Count the `no merge` verdicts on the whole task branch in a row. | `no merge` from `task-templates/verdict.md` | adversarial reviewer |
| merge-verdict.md | A scoped verdict does not change the count. | nothing | adversarial reviewer |
| merge-verdict.md | A `merge` verdict on the whole task branch sets it to 0. | `merge` from `task-templates/verdict.md` | adversarial reviewer |
| merge-verdict.md | When the count is {{limit.no_merge_verdicts}} or more, ask the user before each further verdict, also a scoped one, and list the findings that are open. | nothing | adversarial reviewer, user |
| merge-verdict.md | One yes of the user allows one verdict. | nothing | adversarial reviewer, user |
| merge-verdict.md | Give each finding the ID `V<n>-<k>`: | nothing | none |
| merge-verdict.md | `<n>` is the verdict number, and `<k>` counts the findings of the verdict. | nothing | adversarial reviewer |
| own-findings-first.md | Write your own findings before you read a report of another member, also when your brief names the report. | nothing | none |
| no-worktree-change.md | In a probe, run no step of "Cleanup" (see "Git workflow") in a worktree of the task. | "Cleanup" from `fragments/git-workflow.md`; "Git workflow" from `fragments/git-workflow.md` | none |
| no-worktree-change.md | In a copy of a worktree, make no link from the copy into a worktree. | nothing | none |

## 8. The upgrade of another project

| What the project has | What it sees |
|---|---|
| The default team | A fourth member on opus with high effort, and the lead lands after its `merge`. `adversarial-reviewer: null` in the team file takes the member away, and a review of the whole branch is then the gate |
| An open task with no `findings.md` | "If a task has reviews or verdicts and no `findings.md`, make the file from them before the next brief". A finding with no ID gets the next number of its file |
| A team file that adds the member already | It builds, with one member. The line can go |
| A patch that extends the adversarial reviewer | It builds, also with its own `Read` deny of `findings.md` |
| A lead persona that includes the core sections one by one | The build fails: `member adversarial-reviewer: protocol merge-verdict: role adversarial-reviewer needs a member with the role lead, and the team has none`. The project includes `core:protocols/merge-verdict.md#lead`, or takes the member away |
| A persona that includes `brief-report.md#adversarial-reviewer` | The build fails: `the file has no section for role adversarial-reviewer`. The project includes the section of `merge-verdict` |

Tried on: `DATA/zz_g4aup_test.go.txt`, 4 cases, output `DATA/upgrade.txt`. The two
failures are the errors of the table. ADR 0049 and the section "Protocols" of
`README.md` say what the project does.

G4b keeps `B-061`, `B-066`, `B-151`, `B-160`, the edge case list, the batch of
owner questions, the named risks, the plan review and the writer of follow-up
items. So `B-042` stays open with these parts.

## 9. Acceptance criteria

Each test is in `internal/resolve` if the row names no other package. "Fails
first" says why the test fails on the start tip.

| ID | Serves | Criterion | Test, and why it fails first |
|---|---|---|---|
| C1 | T1 | The core default team has the four members | `TestDefaultTeamHasVerdictGate` (in place of `TestDefaultTeamHasNoVerdictGate`): the team has three |
| C2 | T1, T7 | The lead prompt has the landing line of each team one time, in the 7 teams of section 4. In each team, each paragraph of "Landing check" that asks for a review or a verdict starts with the members that it is for | `TestLandingCheckNamesEachTeam`, new, 7 counted cases, each with the texts that must hold and the texts that must not: no such line. It also fails on the first text of this plan, which had no condition |
| C3 | T1 | The landing check names the tip, a new commit, a rebase and a partial verdict | `TestContractRules`, new rows of `landingRules`: no such sentence |
| C4 | T2 | The register has its columns, IDs, rows and five states, in `review-round#lead` only | `TestFindingStatesHaveOneHome`, new: it counts the definition of each of the 5 states in the core and in the project layer, and wants 1 |
| C5 | T2 | A reviewer gives IDs, and checks each open finding | `TestContractRules`, new rows of `reviewerRules`. `TestReviewRulesHaveOneHome`: the marks for the IDs become 1 |
| C6 | T3 | The P2 rule is in the core, and "follow-up task" is only the form of a deferral | `TestOneRuleForP2`, new: it counts "follow-up task" in the library and wants the 2 places of `review-round#lead`. Today the rubric has 2 more |
| C7 | T3, T10 | Section 13.3 has only the parts of this repository | `TestRulesOfATask`: the cases for the new sentences. `TestRuleOneHome`: the moved sentences get the count 0 in the project files |
| C8 | T4 | A tested fix gets one scoped verdict, which does not count for the landing | `TestContractRules`, new rows for `merge-verdict#lead`: no such sentence |
| C9 | T5 | The cleanup has the copy, `cmp`, the two `find` lists, `rm -f` and `rmdir`, in this order | `TestCorePromptText`, case "git workflow": the old sentences |
| C10 | T5 | No core text and no project text tells a member to run `find` with `-delete` | `TestNoRecursiveDelete`, new: it wants no `find` on a folder with `-delete` in both. Rule 8 has it today |
| C11 | T6 | Sections 4 to 6 of `quality.md` name the persona | `TestQualityRulesNameTheVerdictPersona`, new, 3 counted sections: no section has the name |
| C12 | T7 | The limit is 2, and a project file with only `limits` changes it | `TestCoreRoundLimits`, two new cases: the protocol does not exist |
| C13 | T7 | The fresh context and "own findings first" are in the prompts that need them, and in no other | `TestContractRules`, new rows with their members |
| C14 | T7 | The deny and allow rules of section 5 | `TestDenyRulesMatchPaths` and `TestProjectLayerDenyRules`: no rule matches the new paths |
| C15 | T7 | The verdict brief may not name `findings.md` as a file to read | `TestCorePromptText`, case "verdict brief": the template does not name it |
| C16 | T9 | A probe runs no step of the cleanup in a worktree of the task | `TestContractRules`, row 29 with the new sentences: the fragment does not have them |
| C17 | T10 | The core has no project text, and no phrase two times | `TestCoreLibraryIsGeneral` and `TestSharedPhrases`. They pass on the start tip, so their red run is a mutant: a trial word in the new protocol, and a sentence of one protocol copied to the other |
| C18 | T10 | The project copies are gone, and the rules that stay have a mark | `TestProjectRulesHaveMarks` and `TestProjectPatchesBuild` with the new marks: the old text has none of them |
| C19 | T1, T7 | ADR 0049, and the docs of section 11 | `TestDesignNamesPersonaRules`: no ADR table names the new rules. For the other sentences no test can fail, because they are docs only |
| C20 | T1 | The two failures of section 8 have the errors of the table | `TestCoreTeamNeeds`, new wanted errors, and `TestCoreNeedsOfProjectPersonas`, new: the protocol does not exist |

T8 is done in the first commit of this branch. T11 needs no change: the sentences
"Land the work only when the user asks" and "Never force the push" stay, and
`TestContractRules` has them.

There are 20 criteria.

## 10. The tests that fail

### 10.1 With only the member added

Tried on: `go test ./...` on a copy with one line more in
`library/teams/default.yaml`. 12 top-level tests fail (`DATA/member-tests.txt`).

| Test | Why it fails | What happens with it |
|---|---|---|
| `TestDefaultTeamHasNoVerdictGate` | It wants three members | C1 replaces it |
| `TestLiteralBracesKept` | Its lead has no protocol role, so the new member has an unmet need | Its team takes the member away |
| `TestSessionRemovesAndAddsMembers` | It wants an exact list of members | The new name goes in the wanted lists |
| `TestSuperpowersHidesLowerList` | It compares 3 members, and the new one is the fourth | The count becomes 4, with a wanted value for the new member |
| `TestRoleNeeds` | The first unmet need by name is now the one of `adversarial-reviewer` | The two wanted errors name that member and `merge-verdict` |
| `TestProtocolMergeEntries` | The first member by name is now `adversarial-reviewer` | The wanted error names that member |
| `TestPromptLayers` | Four cases replace the prompt of the lead, so its roles are gone | Their team takes the member away |
| `TestCoreTeamNeeds` | The same as `TestRoleNeeds`, in three cases | The wanted errors change, and C20 adds cases |
| `TestGeneratedTextIsGeneral` | It counts the prompts and the files | The counts go up by one member |
| `TestCodegraphTelemetryOff` | It wants an exact list of members | The new member goes in the wanted map |
| `TestGoldenCoreOnly` | The golden has three members | The golden is written again |
| `TestGoldenLayered` | The same | The golden is written again |

### 10.2 With the whole design

Tried on: `go test ./...` on a copy with `DATA/apply_core.py` and
`DATA/apply_project.py`, and no change of a test. 37 top-level tests fail
(`DATA/design-tests.txt`): the 12 of 10.1 and 25 more.

| Test | What happens with it |
|---|---|
| `TestContractRules` | New rows for the new sentences. The old rows for the P2 rule and the landing check go |
| `TestContractRulesCoverProtocols` | The number of sections goes from 9 to 10. The limit `no_merge_verdicts` joins the replacer, and the included fragment joins the text |
| `TestCoreLibraryIsGeneral` | The number of Markdown files goes up |
| `TestCorePersonaTools` | The new rules go in the wanted lists |
| `TestCorePromptsNeedNothingOfOthers` | The ban of `findings.md` goes, because the core has the register now. The other three bans stay |
| `TestCorePromptText` | C9 and C15 |
| `TestCoreProtocols` | `merge-verdict` joins the list, with its roles, needs and limit |
| `TestDesignNamesPersonaRules` | C19 |
| `TestExtendsChainBaseFirst` | The new rules go in the wanted lists |
| `TestFragmentsAreIncluded` | One core fragment more, and one project fragment less |
| `TestLeadRoutesVerdicts` | The rows for `approve-with-nits`, `merge` and `no merge` get the new next step |
| `TestPersonaListsAddToTheLower` | The number of rules changes. It refused the project deny that the core has too, so that rule goes |
| `TestPlainDenyOfClaudePatch` | The new rules go in the wanted lists |
| `TestProjectLayerDenyRules` | C14 |
| `TestProjectPatchesBuild` | C18 |
| `TestProjectRulesHaveMarks` | C18. The number of numbered rules goes from 43 to 38 |
| `TestPromptSourcesTwoMembersOnePersona` | The new files go in the wanted sources |
| `TestPromptTemplateNamesExist` | It reads one file more |
| `TestRuleOneHome` | C7. The phrase "all P2 rows" goes |
| `TestCleanupOrder` and `TestNoRecursiveDelete`, new | C9 and C10: the order of step 5, and no `find -delete` |
| `TestDevelopersHaveNoI89` | It goes with its fragment. Row 29 of `TestContractRules` says who has the rule |
| `TestRulePointers` | The two cases for `quality.md` get the new pointer to `review-round` |
| `TestRulesOfATask` | C7. The cases of the moved sentences go, and the sentences are rows of `TestContractRules` |
| `TestSharedPhrases` | Only its two counts change. It found 4 shared phrases in the first draft and 1 in the second, and finds none now |
| `TestSourcesListed` | The new files go in the wanted sources |
| `TestToolListChangeLayers` | The new rules go in the wanted lists |
| `TestTrialRulesNameCoreSections` | Rule 8 names "cleanup step 5" one time, and the wanted text of step 5 changes |

No test turns off, and no test accepts more, except the ban of `findings.md`.

### 10.3 The goldens and the prompts

`TestGoldenCoreOnly` and `TestGoldenLayered` write again 34 entries
(`DATA/goldens.txt`): 18 of `core-only` and 16 of `layered`. In both, they are
the new folder `machines/local/adversarial-reviewer/`, the new herdr template,
`herdr/members.json`, `manifest.json`, the prompts, the four task templates, and
the settings and launch files that hold a changed rule or hash. The golden
`sources` does not change.

The merged configuration of each member of this repository, before and after, is
in `DATA/prompts-before/` and `DATA/prompts-after/`, and the diffs are in
`DATA/prompt-diffs/` (`agent-team explain --member <member>`):

| Member | Lines that go | Lines that come | Characters |
|---|---|---|---|
| `lead` | 162 | 205 | +1660 |
| `adversarial-reviewer` | 39 | 63 | +2000 |
| `reviewer`, `reviewer-2` | 41 | 68 | +1986 |
| `developer`, `developer-2` | 23 | 40 | +1448 |
| `process-steward` | 20 | 37 | +1359 |

Most of the +1359 characters of `process-steward` are the longer cleanup. Each
member reads that text, as today.

## 11. The files

`DATA/dependents.sh` searches 18 patterns with `scripts/same-kind.sh`, and leaves
out the ADRs, the closed items, the lessons, the plans, the generated indexes and
the goldens. The ADRs have a list of their own below. It finds 486 hits in 103 files. 44 files
change and 59 stay. `DATA/build_plan.py` fails on a file with no row.

| File | Answer | What changes, or why it stays |
|---|---|---|
| `library/fragments/review-rubric.md` | change | Section 2.4 |
| `library/fragments/work-folder.md` | change | Section 2.4 |
| `library/personas/adversarial-reviewer.yaml` | change | Section 2.4 |
| `library/personas/developer.yaml` | change | Section 5 |
| `library/personas/lead.yaml` | change | Section 2.4 |
| `library/personas/reviewer.yaml` | change | Section 5 |
| `library/personas/claude.yaml` | keep | It names the output folders only |
| `library/protocols/brief-report.md` | change | The role `adversarial-reviewer` goes, and the lead writes `findings.md` |
| `library/protocols/review-round.md` | change | Section 2.2 |
| `library/task-templates/review-brief.md` | change | `READ FIRST` |
| `library/task-templates/review.md` | change | The ID of a finding |
| `library/task-templates/verdict-brief.md` | change | `READ FIRST` and `MAY NOT READ` |
| `library/task-templates/verdict.md` | change | The ID of a finding |
| `.agent-team/fragments/process-notes.md` | keep | Process notes are still no findings |
| `.agent-team/personas/adversarial-reviewer-trial.yaml` | change | Section 3.2 |
| `.agent-team/personas/lead-trial.yaml` | change | Section 3.1 |
| `.agent-team/personas/process-steward.yaml` | change | Section 5 |
| `.agent-team/teams/default.yaml` | change | The line of the member goes |
| `.claude/rules/quality.md` | change | Section 2.6 |
| `.claude/rules/docs.md` | keep | It is about the state of a docs page on a branch |
| `docs/20-config-generator.md` | change | Section 7.9: the table of the core protocols gets `merge-verdict` and loses a row, "The merge verdict has no protocol" goes, and the worked example names `adversarial-reviewer` as the first unmet need. The default team, the persona rules and the status line change too |
| `docs/30-team-workflow.md` | change | Sections 3, 5, 6.2 and 7: the gate, the register in the tree of the task folder, the cleanup, the table of the values of `VERDICT` and the two reviewer personas. The text of a protocol gets a link and no second copy |
| `docs/35-member-messages.md` | keep | Its two hits are records of an earlier run |
| `docs/40-orchestrator.md` | change | Item 10 of the delivery order: the gate part is done. The design of the register gets a link |
| `docs/45-parallel-developers.md` | change | "of a team that keeps one" goes: each core team keeps the register |
| `docs/10-research/20-orchestrator-facts.md` | keep | The first commit wrote its row, and the other hits are probe IDs |
| `docs/80-development/50-process-feedback.md` | change | Section 4 (the member and the gate are core now), section 13.3 and section 13.6 |
| `docs/80-development/60-backlog-and-indexes.md` | keep | It defines the target G4 and has no progress of it |
| `docs/80-development/backlog/B-033.md` | change | Closes: C11 |
| `docs/80-development/backlog/B-042.md` | change | Narrows to G4b |
| `docs/80-development/backlog/B-095.md` | change | Its reason quotes rule 8, which loses that text |
| `docs/80-development/backlog/B-104.md` | change | Closes: C13 |
| `docs/80-development/backlog/B-112.md` | change | Closes: C4 and C5 |
| `docs/80-development/backlog/*` | keep | Open work that this task does not do. Section 12 names what the lead or the steward can change |
| `cmd/agent-team/main_test.go` | change | The list of the core files gets the new ones |
| `internal/claude/*` | keep | The guard is frozen (G4-D9), and `findings.md` is a task file there already |
| `internal/resolve/handoffs.go` | keep | Its text names the verdict already |
| `internal/resolve/backlogitem_test.go` | keep | `G4` is a target there |
| `internal/resolve/backlogrefs_test.go` | keep | It reads finding IDs of lessons and items |
| `internal/resolve/generalrules_test.go` | keep | Its rules do not move |
| `internal/resolve/memberfiles_test.go` | keep | The names of the output files stay |
| `internal/resolve/sources_test.go` | keep | It is about the sources of the default team |
| `internal/resolve/contractrules_test.go` | change | C3, C5, C8, C13, C16 |
| `internal/resolve/coreprotocols_test.go` | change | C12, C20 |
| `internal/resolve/denyrules_test.go` | change | C14 |
| `internal/resolve/fragmentorphans_test.go` | change | Section 10.2 |
| `internal/resolve/helpers_test.go` | change | `withAdversarial` goes: the default team has the member |
| `internal/resolve/persona_test.go` | change | C9, C15, C19 |
| `internal/resolve/projectlayer_test.go` | change | C10, C18 |
| `internal/resolve/protocolteam_test.go` | change | Section 10.1 |
| `internal/resolve/reviewrules_test.go` | change | C5, and the old test of C1 goes |
| `internal/resolve/taskfiletext_test.go` | change | Section 10.2 |
| `internal/resolve/taskrules_test.go` | change | C7, C11 |
| `internal/resolve/toollists_test.go` | change | Section 10.2 |
| `internal/session/session_test.go` | change | Section 10.1 |
| `internal/taskfile/*` | keep | `agent-team task check` does not read `findings.md`: its check is `B-061`, in G4b |
| `.agent-team/feedback/handoff.md` | keep | The writer of the run rewrites it (G4-R11) |
| `.agent-team/fragments/probes-no-cleanup.md` | change | It goes: its rule moves to `no-worktree-change.md` |
| `docs/80-development/README.md` | keep | Its hit is the link to this plan |
| `internal/tools/scripts_closes_test.go` | keep | Its landing check is the one of the closed items |
| `library/fragments/git-workflow.md` | change | Section 2.4 |
| `library/fragments/operating-rules.md` | keep | Rule 6 tells a member to report a problem. The rank is in `review-round#lead` |
| `internal/tools/readme_test.go` | keep | It has the four members of this repository already |

These files have no hit and change too: `library/teams/default.yaml`,
`library/fragments/no-worktree-change.md`,
`.agent-team/personas/reviewer-trial.yaml`,
`.agent-team/personas/developer-done.yaml`, `.agent-team/agent-team.lock`,
`README.md` (the section "Protocols"), and the tests `generatedtext_test.go`,
`generalcore_test.go`, `phrases_test.go`, `superpowers_test.go` and
`team_test.go`. The new files are `library/protocols/merge-verdict.md`,
`library/fragments/own-findings-first.md`,
`docs/90-decisions/0049-merge-gate-in-core.md` and
`internal/resolve/gaterules_test.go` (C1, C2, C4, C6 and the rows of the gate).

ADR 0049 amends the seven records with a mark in this table. `sh dependents.sh adrs`
finds them, and its output is `DATA/dependents-adrs.txt`. Each one gets its mark in
its status line and in the index, and no new text in its body.

| ADR | Mark, or why it has none |
|---|---|
| 0012 | The form of the IDs, and the tip check by a verdict, which were a trial of this project |
| 0018 | D15 (the review round protocol stays in the project), D20 (a new process for each verdict is a trial), D21 (the member and the gate), and the follow-up task of each P2 finding |
| 0035 | The rule for `findings.md`, and the row of the probe folder with `find -delete` |
| 0037 | "the finding IDs and the check of each fix stay in the project" |
| 0039 | The merge verdict has a protocol, and the role `adversarial-reviewer` leaves `brief-report` |
| 0046 | The P2 rule leaves section 13 |
| 0047 | Step 5 of the cleanup |
| 0007, 0015 | None. They name the default team, and no rule of theirs changes |
| 0010 | None. 0018 and 0047 changed its follow-up tasks and its cleanup already |
| 0019 | None. Its line "stays in the project" is about the text of one project |
| 0040, 0041 | None. They name the persona, and it stays |

## 12. Steps

Each step is one commit. In each one, the tests come first, and the report quotes
the failing and the passing run.

1. The gate: the member, `merge-verdict`, the new `review-round`, the fragment
   `own-findings-first`, the rubric, the templates, the rules of section 5, the
   project parts of rules 1 to 7, 11 and 12, section 13.3, ADR 0049 and the docs
   (C1 to C8, C12 to C15, and C17 to C20). It is one commit, because two rules for
   one event would be in force between two smaller ones.
2. The cleanup: `git-workflow`, the sentence on `archive/` in `work-folder`, and
   rule 8 (C9 and C10).
3. The probe rule: `no-worktree-change.md`, and the project fragment goes (C16).
4. `quality.md`, and `B-033` closes (C11).
5. `B-104` and `B-112` close, and `B-042` narrows. Then `make index`.

After each change under `library/`: `agent-team lock`, and the lock file goes in
the same commit. The process steward changes the lesson files on this branch
before the review: the `Home` of the moved lessons, and `I-15`, `I-94` and
`L-20261219-f3ecf1`, which name the closed item `B-097`.

The team needs a restart after the landing, because the prompts change.

Each new or changed test gets a mutant. These are the first ones:

| Test | Mutant that it must catch |
|---|---|
| C2 | Remove the line for a team with neither member. Remove the condition of the check of the commit id. Skip one team in the loop |
| C4 | Name a state in `lead-trial.yaml` again |
| C6 | Put "Give a proposed follow-up task" back in the rubric |
| C10 | Put step c of the old rule 8 back |
| C12 | Write the number 2 in the text in place of the limit |
| C14 | Remove each new rule, one at a time. Write `**/findings.md`, which also matches a file of a repository |
| C11 | Remove the name of the persona from one section |

## 13. Choices

The lead accepted each choice (G4-R12 to G4-R20). After a review of this plan it
added two: after the limit, each further verdict needs the word of the user, also a
scoped one (G4-R24), and the lead ranks a problem that only a report or the lead
found (G4-R25). The way to restart one member is `B-225`.

- P1. After a tested fix, the scoped verdict takes the place of the review round.
  Rules 6 and 11 of the lead give two answers today. The other choice is both.
- P2. In a team with no adversarial reviewer, only one fix round has only P2
  findings. Without this limit, each gate review can find a new P2 finding and
  ask for the next fix and the next gate review.
- P3 (safety). The deny rules also name `archive/*/findings.md`, for edits and,
  for the adversarial reviewer, for reads.
- P4 (safety). `find -delete` goes from rule 8 of this project, with the approval
  that it holds (`I-10`). The core cleanup removes each file by its name.
- P5. The states "closed" and "owner question" go.
- P6. "A new P1 of the same kind" stays in this project, because no owner decision
  moves it.
- P7. A project with its own lead persona gets a build error at the upgrade. The
  other choice is a role with no need, and then such a lead has no verdict rules
  and nobody sees it.
- P8. The cleanup is in the prompt of each member, as today. A later item can
  give it to the lead only.
- P9. A verdict file that fails `agent-team task check` goes back to the same
  process, because only its form is wrong.

## Self-check

The four items are those of section 13.2 of the process page. The fifth is the
event table (G4-R10).

- **Each rule has one home.** The states, the P2 rule and the landing check are in
  `review-round`, the verdict rules in `merge-verdict`, and the cleanup in
  `git-workflow`. `TestSharedPhrases` ran on the copy with the design and found no
  shared phrase in 406 pairs of 29 texts. Only its two counts differ. It does not
  read the project layer. Section 3 has one answer for each of the 12 rules and
  for each paragraph of the two patches.
- **Each task has a criterion and a test that fails first.** Section 9 has
  20 criteria. T1 to T7, T9 and T10 each have one. C17 has a mutant in place of
  a failing test, and the docs part of C19 has no test. The two rows say why.
- **Each count is computed, not typed.** `DATA/build_plan.py` fills in the counts
  of sections 6, 7, 9, 10 and 11, except these, which I copied from an output: the
  11 folders (`cleanup_trial.txt`), the 9 teams (`teams.txt`), the 24 lines
  (`deny.txt`), the 4 cases (`upgrade.txt`), the 34 goldens (`goldens.txt`), the
  characters and lines of section 10.3 (`prompt_diff.py`), and the 406 pairs.
- **Each changed file and its dependents are listed.** Section 11 has a row for
  each of the 103 files with a hit. The search misses a text that states a rule
  in other words. The 37 failing tests are the second check.
- **The event table.** Section 6 has 20 events and 57 quotes, and no row
  has two answers. The script checks that each quote is there. It does not check
  that two quotes agree: I read each row for that. I also read each "no rule" cell
  against its whole text. That found a rule for eight cells, and they have a quote now.
