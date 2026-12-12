# Process Feedback Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Commit the project layer `.agent-team/` of this repository with
the trial rules of the first dogfood run, the process notes of each
persona, the `process-steward` member, and the first run record and
improvements register.

**Architecture:** Only project-layer files (YAML personas and teams,
Markdown fragments, templates and records) and docs. The existing
generator resolves them; no Go code changes. Each task checks its result
with `agent-team validate`, `agent-team explain` and the generated
settings of a `build`.

**Tech Stack:** agent-team project layer (persona `patches`/`extends`,
`{{include "..."}}`, team `patches` with `members`), Markdown, `jq`.

**Spec:** [docs/80-development/50-process-feedback.md](../50-process-feedback.md)

## Global Constraints

- No Go code changes, and no change under `library/` (spec section 2,
  non-goals).
- No patch sets `permission_mode: auto` (spec section 4, owner decision
  2026-12-12). The trial file `claude-auto.yaml` is not committed.
- Each new persona and fragment text follows the
  `plain-english:simple-english` skill (pragmatic mode), as the core
  personas do.
- Commit messages are the work of the developer: no `Co-Authored-By` or
  other attribution line (`.claude/rules/workflow.md`).
- `make mdlint` passes after each task.
- The trial personas to start from are in
  `docs/80-development/plans/2026-12-12-dogfood-files/project-personas/`
  (git-ignored, on this machine only). The dogfood findings are in
  `docs/80-development/plans/2026-12-12-dogfood-report.md` (git-ignored).
  Do not commit either path.

### The check commands

Each task uses these. Run them from the repository root.

```bash
T=$(mktemp -d)                                   # once per session
go build -o "$T/agent-team" ./cmd/agent-team
export XDG_DATA_HOME="$T/data" XDG_CACHE_HOME="$T/cache"
AT="$T/agent-team"
"$AT" validate                                   # exit 0
"$AT" explain --member <m> | grep -c '<marker>'  # count of a marker
dir=$("$AT" build)                               # prints the session folder
jq '.permissions' "$dir/machines/local/<m>/claude/settings.json"
```

`lock` and the first `build` need the network: they fetch the core sources
into the temporary cache. The temporary cache keeps the cache of the user
unchanged.

## Review Focus

1. **Auto mode left on.** A member of the committed layer runs in auto
   mode, so its allow rules do not bind. Expected: no generated
   `settings.json` has `"defaultMode": "auto"` (Task 1, step 6).
2. **Session folders in git.** A `build` in the repository adds
   `.agent-team/sessions/` or `state/` to `git status`. Expected: nothing
   under them shows (Task 1, step 6).
3. **A fragment included twice or not at all.** A member gets the same
   rules two times, or misses them. Expected: each marker counts exactly 1
   in `explain` of each member that needs it, and 0 in the others
   (Tasks 1 to 3).
4. **Steward edit paths too wide.** The rendered allow rules of the
   steward let it edit a brief, a report, a review, a verdict or the
   archive. Expected: its `Edit(...)` allow rules are exactly the three of
   Task 3, and its deny rules include the archive (Task 3, step 6).
5. **Lead cannot write the archive.** The core lead allows
   `Edit(/{{team.work_dir}}/*/*.md)`, which does not match
   `archive/<task id>/<file>.md`. Expected: the lead patch adds the allow
   rule of Task 3 (Task 3, step 6).

---

### Task 1: The committed project layer with the trial rules

**Files:**

- Create: `.agent-team/project.yaml`, `.agent-team/teams/default.yaml`
- Create: `.agent-team/personas/adversarial-reviewer.yaml`,
  `reviewer-rubric.yaml`, `lead-trial.yaml`, `developer-done.yaml`,
  `claude-commits.yaml`
- Create: `.agent-team/fragments/commit-messages.md`
- Create by command: `.agent-team/agent-team.lock`, `.agent-team/.gitignore`

**Interfaces:**

- Produces: the project layer that Tasks 2 to 4 extend. Persona refs
  `project:personas/<name>`; fragment paths `fragments/<name>.md`; the
  team `project:teams/default` patches `core:teams/default`.

- [ ] **Step 1: Check that the repository has no project layer**

Run: `"$AT" explain --member adversarial-reviewer`
Expected: an error (no project, or no member `adversarial-reviewer`).

- [ ] **Step 2: Copy the trial files**

Copy `project.yaml`, `teams/default.yaml`, the five persona files and
`fragments/commit-messages.md` from the dogfood copy (Global Constraints).
Do not copy `claude-auto.yaml`.

- [ ] **Step 3: Add the two rules that the trial had no file for**

In `lead-trial.yaml`, add two numbered rules after rule 12 (spec
section 10 and section 9):

- Cleanup: before it removes a task folder, the lead runs
  `cd '{{team.work_dir}}'` as its own command.
- The light check of spec section 9, its five items, for a change of only
  docs or backlog rows when the user says so.

- [ ] **Step 4: Write the lock and the ignore file**

Run: `"$AT" lock`
Expected: exit 0; `.agent-team/agent-team.lock` and `.agent-team/.gitignore`
exist; `.gitignore` lists `/sessions/` and `/state/`.

- [ ] **Step 5: Check the members**

Run `"$AT" validate`, then for each marker the count in `explain`:

| Member | `## Commit messages` | `Definition of done` | `Trial rules` | `Test scaffolding` | `adversarial-reviewer` |
|---|---|---|---|---|---|
| lead | 1 | 0 | 1 | 0 | ≥1 |
| developer | 1 | 1 | 0 | 0 | 0 |
| reviewer | 1 | 0 | 0 | 1 | 0 |
| adversarial-reviewer | 1 | 0 | 0 | 1 | ≥1 |

Expected: validate exits 0, and each count matches.

- [ ] **Step 6: Check the generated settings and git**

Run: `dir=$("$AT" build)`, then
`grep -l '"defaultMode": "auto"' "$dir"/machines/local/*/claude/settings.json`
and `git status --porcelain .agent-team`.
Expected: grep prints nothing; git lists only the files of this task,
nothing under `sessions/` or `state/`.

- [ ] **Step 7: Lint and commit**

Run: `make mdlint` (expected: 0 issues), then:

```bash
git add .agent-team
git commit -m "Commit the project layer with the trial rules of the first dogfood run"
```

### Task 2: Process notes of each persona

**Files:**

- Create: `.agent-team/fragments/process-notes.md`
- Modify: `.agent-team/personas/lead-trial.yaml`, `developer-done.yaml`,
  `reviewer-rubric.yaml`, `adversarial-reviewer.yaml`

**Interfaces:**

- Consumes: Task 1 files.
- Produces: the heading `## Process notes` that each member writes, and
  the four parts of a note, which the steward of Task 3 quotes.

- [ ] **Step 1: Check that no member has the rules**

Run: `"$AT" explain --member developer | grep -c 'Process feedback rules'`
Expected: `0`.

- [ ] **Step 2: Write `fragments/process-notes.md`**

Its first line is the heading `## Process feedback rules`, which is the
marker of the checks. Then the rules of spec section 5: end your own output file with
`## Process notes`; each note has the four parts Observation, Evidence,
Suggested change, Destination (`project`, `core` or `unsure`); note each
permission prompt, refused tool and open dialog that stopped you; write
"None." when you have no notes; process notes are not findings and do not
go in `findings.md`.

- [ ] **Step 3: Include it in the four patches**

Add `{{include "fragments/process-notes.md"}}` to the prompt of each of
the four persona files, followed by one paragraph with the output file and
the subjects of that persona from the table of spec section 5.

- [ ] **Step 4: Check the members**

Run `"$AT" validate`, then the count of `## Process feedback rules` in
`explain` of lead, developer, reviewer and adversarial-reviewer.
Expected: validate exits 0; `## Process feedback rules` counts exactly 1
in each of the four.

- [ ] **Step 5: Lint and commit**

```bash
make mdlint
git add .agent-team
git commit -m "Ask each member for process notes in its own output"
```

### Task 3: The process steward

**Files:**

- Create: `.agent-team/personas/process-steward.yaml`
- Create: `.agent-team/feedback/templates/run-record.md`
- Create: `.agent-team/feedback/improvements.md`
- Modify: `.agent-team/teams/default.yaml`,
  `.agent-team/personas/lead-trial.yaml`

**Interfaces:**

- Consumes: Task 2 (`## Process notes` and its four parts).
- Produces: the member `process-steward`; the paths
  `{{team.work_dir}}/archive/<task id>/`,
  `{{team.work_dir}}/<task id>-process/`, branch `task/<task id>-process`,
  `brief-process-steward.md`; the register columns of spec section 8.

- [ ] **Step 1: Check that the team has no steward**

Run: `"$AT" explain --member process-steward`
Expected: an error (no member `process-steward`).

- [ ] **Step 2: Write `personas/process-steward.yaml`**

`extends: core:personas/claude`, `model: {name: opus, effort: high}`.
Tools:

- allow: `Read`, `Grep`, `Glob`,
  `"Skill(plain-english:simple-english)"`, the six read-only git rules of
  `adversarial-reviewer.yaml`, and exactly these three `Edit` rules:
  `"Edit(/{{team.work_dir}}/*-process/report-{{persona.name}}.md)"`,
  `"Edit(/{{team.work_dir}}/*-process/worktrees/*/.agent-team/**/*)"`,
  `"Edit(/{{team.work_dir}}/*-process/worktrees/*/docs/80-development/40-backlog.md)"`;
- deny: `Agent`, `SendMessage`, `ListAgents`, `AskUserQuestion`, the four
  `.git` and git config rules of `adversarial-reviewer.yaml`, and
  `"Edit(/{{team.work_dir}}/archive/**)"`.

Prompt: the steps of spec sections 6.2 and 7 (two commits, one batch of
questions through the lead, no change of a persona, fragment, team,
template or backlog row before the decision), the routing of section 8.1,
the backport steps of section 8.2, the run definition of section 8.2
step 1, and the measures of section 7.1 counted from files, never
estimated. It names the template path and the register path. It
includes `{{include "fragments/process-notes.md"}}`: its own notes go in
section 3 of the run record, under `### process-steward`.

- [ ] **Step 3: Add the steward to the team**

In `teams/default.yaml`, add
`process-steward: {persona: project:personas/process-steward}` under
`members`.

- [ ] **Step 4: Add the hand-off to the lead**

In `lead-trial.yaml`: replace rule 8 (the copy of `findings.md` alone)
with spec section 6.1 steps 1 to 3 (copy each Markdown file of the task
folder to `{{team.work_dir}}/archive/<task id>/` before cleanup; create
the task `<task id>-process` with its worktree and
`brief-process-steward.md`; tell the user), and the rule that the steward
does not run after a `-process` task. Add the allow rule
`"Edit(/{{team.work_dir}}/archive/*/*.md)"` to its `tools.allow`.

- [ ] **Step 5: Write the template and the empty register**

`feedback/templates/run-record.md`: the text of the code block in spec
section 7.2, as is. `feedback/improvements.md`: a title, one sentence that
points to spec section 8, the status table of section 8, and the empty
register table with the nine columns of section 8.

- [ ] **Step 6: Check the steward and the lead**

Run `"$AT" validate` and `dir=$("$AT" build)`, then:

```bash
jq -r '.permissions.allow[] | select(startswith("Edit("))' \
  "$dir/machines/local/process-steward/claude/settings.json"
jq -r '.permissions.deny[]' \
  "$dir/machines/local/process-steward/claude/settings.json"
jq -r '.permissions.allow[] | select(contains("/archive/"))' \
  "$dir/machines/local/lead/claude/settings.json"
```

Expected: `explain --member process-steward` counts
`## Process feedback rules` exactly 1; the steward has exactly the three
`Edit` rules of step 2, with
`{{team.work_dir}}` rendered as an absolute path that starts with `//`;
its deny list has `AskUserQuestion` and the archive rule; the lead has the
archive allow rule.

- [ ] **Step 7: Lint and commit**

```bash
make mdlint
git add .agent-team
git commit -m "Add the process steward and its run record template"
```

### Task 4: The first run record and register, and the docs

**Files:**

- Create: `.agent-team/feedback/runs/2026-12-12-agent-team-gitignore.md`
- Modify: `.agent-team/feedback/improvements.md`
- Modify: `docs/80-development/40-backlog.md` (the row "Move the review
  rules of the first dogfood run into the core library")
- Modify: `docs/80-development/50-process-feedback.md` (status line)

**Interfaces:**

- Consumes: the template and register of Task 3.

- [ ] **Step 1: Write the run record**

Fill the template of Task 3 by hand from the dogfood report. Measures of
the gitignore task: 11 fix briefs, 3 review rounds, 6 verdicts (verdict 1
merge, 2 no merge, 3 merge, 4 to 6 no merge). Count the P0 and P1
findings and the owner questions from the archive
`<work root>/archive/2026-12-12-agent-team-gitignore.md` of the dogfood
run when it is still on this machine; else write "not counted: the archive
is gone". Tokens: "not measured". Process notes: each observation D1 to
D28 of the report, quoted with its evidence, under the member that
observed it, or under "outside session" for the session that ran the team.

- [ ] **Step 2: Fill the register**

Rows `I-1` to `I-7`, status `trial`, one run each, in the order of spec
section 10. Then one `proposed` row for each observation of D1 to D28 that
is neither a backlog row nor one of `I-1` to `I-7`. List those rows in the
section "Proposals" of the run record.

- [ ] **Step 3: Point the backlog row at the register**

In the backlog row "Move the review rules of the first dogfood run into
the core library", add that it is the backport of the register rows `I-1`
to `I-7`, each after two runs that count and a decision of the owner
(spec section 8.2).

- [ ] **Step 4: Set the status line**

In `docs/80-development/50-process-feedback.md`, set the status to
`Implemented.`

- [ ] **Step 5: Check**

Run: `"$AT" validate`, `make mdlint`, and
`grep -c '^| I-' .agent-team/feedback/improvements.md`.
Expected: validate exits 0; 0 lint issues; the count is 7 plus the number
of `proposed` rows of step 2.

- [ ] **Step 6: Commit**

```bash
git add .agent-team docs/80-development/40-backlog.md docs/80-development/50-process-feedback.md
git commit -m "Add the first run record and the improvements register"
```

## Deviations

The result differs from this plan in these points.

- The register has rows I-1 to I-12. Rows I-1 to I-7, I-9 and I-11 are
  `trial`. Rows I-8, I-10 and I-12 are `proposed`. I-3 covers lead rules
  1 to 7 only; rules 9 to 12 are I-9, and the test scaffolding rule is
  I-11.
- The deny list of `process-steward` has no `AskUserQuestion` rule. The
  build refuses it as an unknown tool. A backlog row tracks the fix, and
  the owner approved the interim on 2026-12-12.
- Section 6 of each run record has a trace table, and item f of lead
  rule 14 checks it.
