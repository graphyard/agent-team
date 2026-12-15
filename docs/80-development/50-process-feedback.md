# Process feedback

> **Status:** Implemented.

This page describes how the team that develops agent-team captures feedback
about its own way of working, and how that feedback becomes improvements:
changes to the project layer of this repository, and backports of proven
changes to the core library.

## 1. Intent

The first dogfood run (2026-12-12) used agent-team to develop agent-team.
The run found 28 problems in the process itself: briefs that were too
narrow, rules that caused many fix cycles, a permission gap of auto mode,
and steps that a person did by hand. A session outside the team found and
wrote them down by hand. Most of them were saved only in a git-ignored
report.

This page makes that loop a part of the way that we develop agent-team:

1. Each member records what it observes about the process.
2. A `process-steward` member collects the notes of each task, measures
   the task, and routes each improvement to its destination.
3. The owner approves each change.
4. Each change is tried in runs. A change that proves itself in at least
   two runs can be backported to the core library, when the owner decides.

## 2. Goals, non-goals and anti-goals

Goals:

- Each process observation of a run is saved in a committed file, with its
  evidence.
- Each observation goes to the right destination: the project layer of
  this repository, or the core library through the backlog.
- Each change has a status, and the evidence of each run in which it was
  used.
- The backport of a change to the core is an explicit step with a decision
  of the owner, not a side effect.
- Each recommendation uses measured outcomes where the files of the run
  give them.

Non-goals:

- A feature of the core library. The loop is a feature of the project
  layer of this repository. Users of agent-team do not get it, and the core
  personas do not change for it.
- New Go code. The loop uses personas, fragments and files that the
  project layer supports today.
- Product findings. The findings register of a task (`findings.md`) keeps
  them, as before.

Anti-goals:

- A change of the process that the owner did not approve.
- A change that reaches the core because it worked in one run.
- A run record that only the lead writes. The lead takes part in the
  process that the record judges, so the record quotes each member.
- A process change that stays in the project layer after its backport, so
  that the rule applies two times or hides a gap of the core version.

## 3. Approaches

| Approach | Description | Result |
|---|---|---|
| A. Notes in each output, retrospective by the lead | Each member writes process notes in its own output file. The lead collects them at cleanup. | No new member. But the lead judges a process in which it took part, and in the first run it reported its own slips only after it landed them. |
| B. One shared `process.md` for each task | Members append notes while they work. | Fresh notes in one file. Each persona needs a new allow rule and new deny rules, because auto mode does not enforce allow rules. |
| C. A separate `process-steward` member | One member collects, measures and routes the feedback of each task. | Independent of the lead. Costs one member and one launch for each task. |

The owner chose a hybrid of A and C: each member writes its notes in its
own output file (A), and a `process-steward` member collects them, measures
the task, routes each improvement and acts on the approved ones (C).

## 4. The project layer of this repository

The repository commits its project layer in `.agent-team/`:

- `project.yaml`, `teams/` and `personas/`, `fragments/` and the files of
  this page (section 8).
- `.agent-team/.gitignore` keeps `sessions/` and `state/` out of git (ADR
  0011).

The project personas are patches of the core personas, and new personas
such as `process-steward`. The first content is the set of personas that the
first dogfood run tried (section 10). A backport (section 8.2) removes its
project copy, except a project part. The adversarial reviewer persona, the review rubric and the
design quality standard are in the core since
[ADR 0018](../90-decisions/0018-review-rules-in-core.md). The default team of
the core has no adversarial reviewer member and the core lead has no verdict
gate, so this project adds the member in `.agent-team/teams/default.yaml` and
keeps the verdict rules in `.agent-team/personas/lead-trial.yaml`, until the
lead rules of `I-3` are backported. What stays in the
project layer for the reviewers is the review round protocol of register row
`I-2` (a trial until the lead rules of `I-3` are backported, because the
protocol needs them), the trial text of register row `I-89`, the process
notes rule, which are features of this loop (section 2), and the "General
core" check and its rank, which are rules of this repository
([General core](../20-config-generator.md#78-general-core)). The developer
gets the check too.

A change of a file in `.agent-team/` reaches a member only when the team
starts again from a new build. A running member keeps its prompt.

The committed layer runs each member in the `auto` permission mode:
[`personas/claude-auto.yaml`](../../.agent-team/personas/claude-auto.yaml)
patches `core:personas/claude` (owner decision, 2026-12-13). In this
mode, Claude Code enforces the deny rules of each persona, not its allow
rules. So of the rules of a persona, only its deny rules limit its
member ([section 6.3](#63-its-tools) gives the rules of the steward).

## 5. Process notes of each persona

Each member writes process notes in its own output file. The
[table of task files](#71-measures) gives the output file of each member
and the heading of its process notes section. Each persona notes these
things:

| Persona | Notes about |
|---|---|
| `lead` | Owner questions that came late, rulings that changed, briefs that were too narrow or unclear, hand-offs that stalled, and its own slips. |
| `developer` | Parts of the brief that were unclear or wrong, the causes of rework, the checks of its definition of done that found a problem, and friction of tools and permissions. |
| `reviewer` | What the brief left out, rules that were unclear, and findings that the checks of the developer should have found. |
| `adversarial-reviewer` | For each finding, the earlier step that should have found it (the developer checks, a review round, the brief), and rules that slowed the verdict. |
| `process-steward` | Gaps in the notes of the others, and friction in its own step. |

Each member also notes each permission prompt, refused tool and open
dialog that stopped it.

Each note has four parts:

- **Observation:** what happened.
- **Evidence:** a file and line, a quote, or a command and its output.
- **Suggested change:** what would prevent it.
- **Destination:** `project`, `core` or `unsure` (section 8).

A member with no notes writes "None." Process notes are not product
findings: they do not go in `findings.md`, and they do not block a merge.

A fragment, `fragments/process-notes.md`, gives these rules to each member.
Each persona patch names what its member notes about.

## 6. The process steward

`process-steward` is a project persona. It runs on opus with high effort,
because it judges and routes. It does not write product code. It is a
member of the default team of this repository (a project team patch adds
it), so it shares the work root of the team and finds the archive.

### 6.1 When it runs

Since the owner decisions of 2026-12-14, an improve step between runs
replaces the steward task after each task (R33 and R34 of the
[orchestration requirements](plans/2026-12-13-orchestration-requirements.md)).
The improve step writes the run record and the register entries. The
steps below describe the steward task until S2 replaces them.

The steward runs once for each task, after the task lands or the user
stops it:

1. At cleanup, before the lead deletes the task folder, the lead copies
   each Markdown file of the task folder to
   `{{team.work_dir}}/archive/<task id>/`, also each one below a
   `probes-<member>/` folder, with its path below that folder, and checks
   the copy (lead rule 8 of `.agent-team/personas/lead-trial.yaml`). This
   replaces the copy of `findings.md` alone.
2. The lead creates the task `<task id>-process`: its task folder, and a
   worktree on the branch `task/<task id>-process` from the default
   branch. It writes `brief-<member>.md`, with the member name of the
   steward, with the task ID, the path of the archive and the paths of the
   register and the earlier run records.
3. The lead tells the user (after S2, the orchestrator) that the brief is
   ready.
4. The steward reads the archive, the improvements register and the
   earlier run records. It does not need the worktree of the task.

The steward runs after each task, also after a backport task. It does not
run after a `-process` task of its own: the lead archives the files of a
`-process` task, but creates no new steward task. Steward tasks run one at a time, so
each `I-<number>` is unique.

### 6.2 What it does

1. It writes the run record (section 7): the measures, each process note
   quoted as its member wrote it, and its own analysis.
2. It updates the improvements register (section 8): a new `proposed` row
   for each suggested change, and the evidence of this run for each row in
   `trial`.
3. For each row in `trial` with at least two runs, it writes a
   recommendation: backport, adopt for the project only, continue the
   trial, or retire. Each recommendation names the measures that support
   it, where the files give them.
4. It commits the run record and the register with the new `proposed`
   rows and the trial evidence. These are records, not changes of the
   process, so they need no approval (section 9).
5. It brings the proposals and recommendations to the user in one batch,
   through the lead (after S2, the orchestrator). It does not ask the user
   directly. Only its prompt holds this rule: the build does not let a
   persona deny `AskUserQuestion`, and a [backlog](40-backlog.md) row
   tracks the change.
6. After the decisions of the user, it acts on each approved item, in a
   second commit:
   - a project change: it edits the files in `.agent-team/` and sets the
     row to `trial`;
   - a framework defect, a missing feature or a backport: it adds a
     backlog row to `docs/80-development/40-backlog.md` and sets the row
     to `core candidate`;
   - a retirement: it removes the project files of the change and sets the
     row to `retired`.

   It adds the section "Decisions" to the run record in the same commit.
7. It reports to the lead, which checks the branch as
   [section 9](#9-approvals-and-the-light-check) says, and lands all its
   commits at one time. Then the lead cleans up the `-process` task.

The steward works on its own task branch and worktree, as the other
writers do: `task/<task id>-process`. In its worktree, the steward
edits and commits no file outside `.agent-team/` and the backlog page,
unless its brief names the file. Its commands also write other paths
([section 6.3](#63-its-tools)).

### 6.3 Its tools

The steward reads the work folder and the repository. Its `Edit` allow
rules name these paths:

- the files of section 8 and the other files in `.agent-team/` of its
  worktree;
- `docs/80-development/40-backlog.md` in its worktree;
- its report `report-<member>.md`, with its member name, in the folder
  of its task.

Its `Bash` allow rules name the git commands that read and commit,
`make test` in its bare form, and `go run ./cmd/agent-team validate` and
`explain`. The steward does not run `make mdlint`: the lead runs it in
its check (section 9).

The steward runs in the `auto` mode (section 4), so its allow rules do
not bind: they name the tools that its work needs. Its deny rules bind.
`go run ./cmd/agent-team explain --member process-steward` lists them:

- `Agent`, and `ListAgents`, which the build adds;
- `Bash(git * --output*)`, as in each core persona
  ([team workflow](../30-team-workflow.md#7-personas)). It refuses the
  `--output` option of `git diff`, `git log` and `git show`;
- `Edit` rules for each `.git` folder, for the git config files of the
  user and for the archive;
- the `Edit` rules that the build adds for a member with recipients:
  the session folder, and `.claude/settings.json` and
  `.claude/settings.local.json` of the project and of each worktree
  ([Messages between members](../35-member-messages.md#7-generated-output)).
  The steward has a recipient, the hub `lead`.

The deny rules are not a security boundary. These are examples of the
known ways around them, not a complete list:

- In the `auto` mode, the built-in file tools can write each file that
  no `Edit` deny rule names, also outside the `Edit` allow rules. Only
  the prompt of the steward holds the paths of section 6.2.
- In the `auto` mode, a redirection (`>`, `>>`, `tee`) writes a file, and
  an env prefix or `git -c` can make git run a program. The
  `.git/config` of a repository can make a plain `git status` or
  `git diff` run a program. An `Edit` deny rule refuses a redirection to
  the path that it names, but not a program that writes the file itself.
  The home of these facts is
  [Messages between members](../35-member-messages.md#4-facts-from-claude-code),
  and its section 7 gives the limits of the `Edit` rules.
- `make` runs a variable from its command line as a shell command:
  `make mdlint NODE_CHECK='echo INJECTED-BY-VARIABLE; exit 7'` printed
  `INJECTED-BY-VARIABLE` (verdict 1 of the task
  `2026-12-12-developer-report-name-process`, 2026-12-13). No deny rule
  names `make`. This is why the allow rule names `make test` only in its
  bare form, with no `:*`, but in the `auto` mode an allow rule limits no
  command. No probe shows that Claude Code matches an allow rule with no
  `:*` only exactly; register row `I-37` holds the probe.
- markdownlint-cli2 reads a config file in each folder that it lints,
  and some of these files run as code. A `.markdownlint.cjs` in
  `.agent-team/` ran as code in `make mdlint` (verdict 2 of the same
  task). A `.markdownlint-cli2.yaml` can name a module in `customRules`,
  which markdownlint-cli2 imports (its README; not probed). The steward
  can write such a file in `.agent-team/`, so it does not run
  `make mdlint`.

The boundary is the check before the lead lands a branch of the steward
(section 9). In the light check, the lead checks item 1 first: the diff
touches only Markdown and YAML files of `.agent-team/` and the backlog
page. Item 1 sees only the committed files. So item 4 runs the
[commit check](10-static-analysis.md#9-commit-check) on the checked
commit, and not in the worktree of the steward. Section 9 item 4 gives
the steps. The branch cannot change the script that checks it, but the
`Makefile` and the tests of the branch still run with the rights of the
user. Item 1 lets a `.markdownlint-cli2.yaml` pass, so the `make mdlint`
of item 4 can still import a module that such a file names (register row
`I-50`).

The known write paths of the commands of the steward are:

- in its worktree:
  - `coverage.out`, `coverage-funcs.out` and `coverage-funcs.txt`
    (ignored), from `make test`;
  - `.coverage-baseline.json`, from `make test` outside CI when the
    coverage goes up. The steward does not commit it;
  - `bin/agent-team-lint` (ignored), only when the `make tools` of the
    lead is missing or stale: then `make test` builds the lint binary.
    The lead runs `make tools` in each new worktree, so there `make test`
    does not build the lint binary;
- outside its worktree:
  - the git index, objects and refs, from `git add` and `git commit`.
    They are in the `.git` folder of the main checkout;
  - the temporary folder of the go command and of the tests:
    `GOTMPDIR`, else the temporary folder of the system, such as `/tmp`
    (`go help environment`). `go run` builds its binary there;
  - the Go build cache and the Go module cache, from the `go` commands,
    and from `golangci-lint custom` when the lint binary is built;
  - the cache of golangci-lint, from `make test`: a test in
    `internal/tools/lintconfig_test.go` runs the lint binary. The cache
    is `GOLANGCI_LINT_CACHE`, else the folder `golangci-lint` in the
    cache folder of the user (`os.UserCacheDir`), such as
    `~/.cache/golangci-lint` on Linux;
  - the cache of agent-team, from `agent-team validate` and
    `agent-team explain`, when the core library or a locked library is
    missing from it (`library.CoreFrom` and `gitcache.Fetch`, through
    `resolve.OpenNoFetch`). No argument adds to this: both commands
    refuse each argument other than `--team` and `--member`;
- any file that one of the ways around the deny rules above writes.

A change that gives the steward a new command adds the write paths of
that command to this list.

## 7. The run record

The steward writes one committed run record for each task:
`.agent-team/feedback/runs/<task id>.md`. Task IDs start with the date. It
has these sections:

1. **Task:** the task ID, the commits that landed, and the dates.
2. **Measures:** the measures that the files give (section 7.1).
3. **Process notes:** each note of each member, quoted with its evidence.
4. **Analysis:** the causes that the steward finds across the notes, for
   example a rule that caused several fix cycles.
5. **Proposals:** the new rows of the register, each with its destination.
6. **Trial evidence:** a trace table with one line for each row in
   `trial`: its rules or files, whether this task used it, a quote from
   the archive that shows the use or the reason why it was not used, its
   backlog row and part, and the runs that count. Then a recommendation
   for each row with at least two runs that count.
7. **Decisions:** the decision of the user on each proposal and
   recommendation, with the date. The steward adds this section after the
   decisions.

Run records are not reports of a plan execution. They are committed,
because they are the evidence for the decisions.

### 7.1 Measures

The steward counts these from the files of the archive. It does not
estimate them.

| Measure | Source |
|---|---|
| Fix briefs, for each member | the files and sections of a fix round, from the table of task files below |
| Review rounds and verdicts, for each member | the review rounds and the verdict files, from the table of task files below |
| P0 and P1 findings, by source (review round or verdict) | `findings.md` |
| Findings that a check of the developer's definition of done should have found | the verdicts and the reviews, against the checks |
| Owner questions before the first brief and after it | `log.md` |
| Time from the first brief to the landing | `log.md` |
| Tokens of each member | the transcript files of the session of each member (P17); else "not measured" |

When a measure cannot be counted, the record says so and why.

The table of task files is the one home of the kinds of files in a task
folder, of their rounds and of their process notes. Lead rules 5, 8 and 17
of `.agent-team/personas/lead-trial.yaml` and the steward persona point to
it. The names are the generic forms that `TestMembersNameOwnTaskFiles`
accepts ([ADR 0012](../90-decisions/0012-review-files-by-member.md),
[ADR 0015](../90-decisions/0015-brief-file-per-fix-round.md)).

| Task file | Written by | Round | Process notes | Counts in |
|---|---|---|---|---|
| `brief-<member>.md` | lead | the first brief of a member | none | "Fix briefs": each fix section in it, for a run before round files existed (register row `I-23`) |
| `brief-<member>-fix-<n>.md` | lead | a later round of the member. Its title names the kind: "Fix round", "Review round" or "Verdict" (lead rule 17) | none | "Fix briefs", only when its title is "Fix round". A round file of a review or a verdict counts in no measure: its round counts through its review section or its verdict file |
| `report-<member>.md` | developer, process steward | one report; a later round adds a section | `## Process notes`. The steward writes its own notes in section 3 of the run record | none |
| `review-<member>.md` | reviewer | one section for each review round | `### Process notes` at the end of each round | "Review rounds": one for each round section |
| `verdict-<n>-<member>.md` | adversarial reviewer | one file for each verdict | `## Process notes`, after the section Verdict | "Verdicts": one for each file |
| `log.md` | lead | none | `## Process notes` | owner questions, exceptions to the limits, time |
| `findings.md` | lead | none | none | P0 and P1 findings |
| `probes-<member>/` | adversarial reviewer | none | none | none |

### 7.2 Template

The template is in `.agent-team/feedback/templates/run-record.md`. The
steward copies it for each run record and fills each part in `<...>`. It
keeps each heading, also when a section is empty: then it writes "None."

```markdown
# Run record: <task id>

- Date: <date the task landed or stopped>
- Steward task: none (R34 improve step)
- Archive: {{team.work_dir}}/archive/<task id>/

## 1. Task

- Goal: <one sentence, from the first developer brief>
- Outcome: <landed | stopped by the user>
- Commits: <first commit>..<last commit> (<count>), landed as <commit on
  the default branch>
- Members: <each member, with its model>
- First brief: <date and time, from log.md>
- Landing: <date and time, from log.md>

## 2. Measures

| Measure | Value | Source |
|---|---|---|
| Fix briefs | <member: n, for each member that got one> | the files and sections of a fix round (design section 7.1, the table of task files) |
| Review rounds | <member: n, for each reviewer> | review-<member>.md |
| Verdicts | <member: n (merge or no merge for each), for each adversarial reviewer> | verdict-<n>-<member>.md |
| P0 findings | <n> (review <n>, verdict <n>) | findings.md |
| P1 findings | <n> (review <n>, verdict <n>) | findings.md |
| Findings that a developer check should have found | <n>: <IDs, each with its check> | verdicts, reviews |
| Owner questions before the first brief | <n> | log.md |
| Owner questions after the first brief | <n>: <the subjects> | log.md |
| Exceptions to the limits that the user allowed | <n>: <which> | log.md |
| Time from the first brief to the landing | <hours and minutes> | log.md |

### Tokens

The token measure of each member (P17 of
`docs/10-research/20-orchestrator-facts.md`). herdr gives no count for each
member. The planned method, not verified until probe P17 runs: read the
transcript files of the session of each member, and sum the usage fields
of each turn. Until P17 runs, write "not measured: P17 open". Until the improve phase runs, the outside
session fills this section.

| Member | Model and effort | Input | Output | Cache read | Cache write | Source |
|---|---|---|---|---|---|---|
| <member> | <model, effort> | <n> | <n> | <n> | <n> | <the transcript files> or "not measured: <reason>" |

## 3. Process notes

Each note as its member wrote it, with no change. Write one heading for
each member of the task, with its member name, also when two members share
a persona. The process steward is the last one.

### <member>

> <note, quoted, with its observation, evidence, suggested change and
> destination>

## 4. Analysis

<The causes that the steward finds across the notes and the measures.
For each cause: what happened, the evidence (note, measure or file and
line), and the step of the workflow where it started.>

## 5. Proposals

| Register ID | Change | Destination | From note | Recommendation |
|---|---|---|---|---|
| I-<n> | <one sentence> | <project, core or unsure> | <member, note> | <why, with the measures> |

## 6. Trial evidence

| Register ID | Rules or files | Used in this task | Evidence: a quote, or why not used | Backlog row and part | Runs that count |
|---|---|---|---|---|---|
| I-<n> | <the rule numbers or files of the row> | <yes or "not used"> | <a quote from the archive, or the reason> | <the backlog row and its part, or "none"> | <n> |

For each row with at least two runs that count:

- I-<n>: <backport | adopt | continue the trial | retire>, because
  <measures and evidence>.

## 7. Decisions

Added after the decisions of the user.

| Item | Decision | Date | Action |
|---|---|---|---|
| I-<n> | <approved, declined, backport, adopt, continue, retire> | <date> | <files changed, or backlog row added> |
```

## 8. The improvements register

`.agent-team/feedback/improvements.md` has one row for each change:

| Column | Content |
|---|---|
| ID | `I-<number>`, never reused |
| Change | what changes, in one sentence |
| Origin | the run record and the note that proposed it |
| Destination | `project`, `core` or `unsure` (section 8.1) |
| Files | the files in `.agent-team/` that hold it, or the backlog row |
| Status | see below |
| Runs | for each run: the run record and what it showed |
| Recommendation | the latest one of the steward, with its measures |
| Decided | the date and the decision of the user |

Status values:

| Status | Meaning |
|---|---|
| `proposed` | From a run record. Waits for the user. |
| `trial` | In `.agent-team/` and used in runs. |
| `adopted` | Kept for this project only. Never backported. |
| `core candidate` | The user approved a core change: a backport, a defect or a missing feature. A backlog row tracks it. |
| `backported` | In the core library. The project copy is removed, except a project part that the Files column names (section 8.2). |
| `retired` | It did not help or was replaced. The project copy is removed. |

### 8.1 Routing

The steward sets the destination of each proposal:

- **`core`, as a backlog row at once:** a defect or a missing feature of
  the framework, for example the auto mode gap of the allow rules, or the
  `hc` path between members. It does not need a trial in the project
  layer, and often a project file cannot fix it.
- **`project`, as a trial:** a rule of the process, a persona text, a
  fragment or a template. This includes a rule that could help each user
  of agent-team: it starts as a trial here, and it can reach the core only
  by a backport (section 8.2).
- **`unsure`:** the steward asks the user.

### 8.2 Backports

1. A row in `trial` has at least two runs with evidence in the register.
   A run is one task with its own run record in which the change was
   used: for example, a task with a fix cycle for the rule "stop on the
   same kind". When a task did not use the change, its run record says
   "not used", and the task does not count (owner decision, 2026-12-12).
2. The steward recommends a backport, with the measures.
3. The user decides. A backport needs the decision of the user, also when
   the measures are good.
4. The steward adds a backlog row "Backport `I-<number>`: …" with target
   "Team workflow follow-up" and sets the row to `core candidate`.
5. Split the change by generality. The core serves any project
   ([General core](../20-config-generator.md#78-general-core)), and a rule of
   this repository names its own paths, tools and conventions. The general
   part moves to the core. The project part stays in the project: a patch of
   the core text in `.agent-team/`, or nothing new when the rules of the
   repository already state it. Each statement in the part that moves passes the
   ["General core" check](../../.agent-team/fragments/general-core-check.md)
   of the project layer.
6. The backport is a normal change of the core: a design update, an ADR
   when `.claude/rules/workflow.md` asks for one, goldens, a review and a
   verdict.
7. The same change removes the project copy from `.agent-team/`, except the
   project part of step 5. The next run uses the core version alone, and its
   run record checks that the core version works.
8. The steward sets the row to `backported`, with the commit.

A worked split, from the second dogfood run. The project text of the review
rules said "the ADRs", "the status line, the index and the package map",
and "the Go standard library". The check of the 184 lines that the run added
to `library/` (run record
`.agent-team/feedback/runs/2026-12-15-review-rules-backport.md`, section
4.2) split each one:

| Project text | General part, moved to the core | Project part, stays in the project |
|---|---|---|
| "the ADRs" | "design records (for example ADRs)" | The fact that this repository keeps ADRs in `docs/90-decisions/` (`CLAUDE.md`, `.claude/rules/docs.md`) |
| "the status line, the index and the package map" | "each index and overview of the docs" | The status line and the package map of this repository (`CLAUDE.md`, `.claude/rules/docs.md`) |
| "the Go standard library", as the code to read | "the code of a library that the change calls" | None. The example named one language. A Go project says it in its own rules (`.claude/rules/go-code.md`) |

The check kept "package" as a unit of code of most languages.

A backport can move only part of a row. Run 2 moved the rubric of `I-2` and
kept its review round protocol in the project (owner decision D15 of the
second dogfood run, [ADR 0018](../90-decisions/0018-review-rules-in-core.md)). Record a partial backport in three places:

- The Files column of the register row names the part that moved
  (`core: <file>`) and the part that stays (`project: <file>`).
- The Recommendation column says why that part stays and when it moves, for
  example the lead rules that it needs.
- A backlog row holds the part that stays, with its trigger.

The Status column follows the part that moved. The backlog row, not the
status, keeps the project part from being forgotten.

## 9. Approvals and the light check

- The steward changes no persona, fragment, team or template in
  `.agent-team/`, and no backlog row, before the user approves the item.
  The run record and the register are records: the steward writes them
  before the decisions (section 6.2).
- The lead checks a branch of the steward with the light check when it
  changes only Markdown and YAML files of `.agent-team/` and the backlog
  page. When a brief lets the steward change another file (section 6.2),
  the branch gets review rounds and a verdict, as another task does, and
  not the light check. The lead lands a branch of the light check only
  when each item is true. It checks item 1 first, and runs no command of
  item 4 on the branch before item 1 is true:
  1. The diff touches only those paths.
  2. Each change of a persona, fragment, team, template or backlog row
     matches an item that the user approved, as the section "Decisions" of
     the run record names it.
  3. Each code name and path in the changed text exists.
  4. The [commit check](10-static-analysis.md#9-commit-check) passes on
     the checked commit. It runs `make test` on each light check
     (register row `I-25`). Item 1 sees only the committed diff, so the
     check runs in a fresh checkout of the checked commit, not in the
     worktree of the steward. In that worktree, the commands also run an
     untracked file, an ignored file such as a file in
     `node_modules/.bin/`, and a changed tracked file (verdict 6 of the
     task `2026-12-12-developer-report-name-process`). The lead runs the
     copy of the script in `origin/main`, not the copy of the branch, so
     the author of the checked commit cannot change the script that
     checks it. `<sha>` is the full id of the checked commit. The lead
     does these steps:
     1. In the main checkout, it runs `git fetch`.
     2. It makes `<scratch>`, a new empty folder in its scratchpad. In the
        main checkout, it runs
        `git archive origin/main scripts | tar -x -C '<scratch>'`.
     3. In the main checkout, it runs
        `TMPDIR='<scratch>' sh '<scratch>/scripts/check-commit.sh' <sha>`.
        `TMPDIR` puts the scratch folder of the script in `<scratch>`.
        The step passes when the script exits 0 and prints
        `check-commit: passed <sha>`.

     In the main checkout, the lead runs only git (the git workflow
     fragment, [team workflow](../30-team-workflow.md#6-fragments)). The
     owner approved two other commands there: the `tar` of step 2, which
     writes only in `<scratch>`, and the script call of step 3, which runs
     the checks in a checkout of its own, not in the main checkout. Rule 13 of
     `.agent-team/personas/lead-trial.yaml` holds the same steps as
     commands. The checkout of the script shares the `.git` folder of the
     main checkout, so its git config still applies (section 6.3).
  5. The lead knows of no error in the diff. If it finds one, it briefs a
     fix before it lands.
  6. Each row of the trial evidence of the run record names its rules or
     files and its backlog row, and has a quote from the archive or "not
     used" with a reason.

  No review round and no verdict. The same light check applies to other
  changes of only docs or backlog rows, when the user says so. The light
  check replaces the tip check of step 1 of "Push and merge" in the [team
  workflow](../30-team-workflow.md), so no review needs to name the tip.
  Before the push, the lead must still check that `git rev-parse task/<task id>`
  prints the commit that the lead checked. If it does not, the lead must do
  the light check again on the new tip.
- A backport is not a change of the steward. It is a normal task.

## 10. The first content

The first run record is `.agent-team/feedback/runs/2026-12-12-agent-team-gitignore.md`.
It is written once, by hand, from the git-ignored report of the first
dogfood run: the measures of the gitignore task (11 fix briefs, 3 review
rounds, 6 verdicts) and each observation D1 to D28 with its evidence. Each
observation that is not a backlog row and not one of the items below
becomes a `proposed` row.

The register starts with the changes of that run, each in `trial`. A row
counts this run only when the run used it (section 8.2):

- the `adversarial-reviewer` persona;
- the ranking rubric and the review rounds;
- the lead rules: the findings register, the limits, the stop on the same
  kind (rules 1 to 7);
- the later lead rules: the edge cases up front, fixes of the whole kind,
  scoped verdicts (rules 9 to 12);
- the test scaffolding rule of both reviewers;
- the definition of done of the developer;
- the commit message fragment;
- the cleanup from the team work folder: before the lead removes a task
  folder, it runs `cd '{{team.work_dir}}'` as its own command, because a
  `rmdir` of the folder of its shell stops at a prompt of Claude Code,
  also in auto mode;
- the light check for small changes.

Of these, the adversarial reviewer persona, the ranking rubric and the test
scaffolding rule moved to the core library on 2026-12-15 (section 8.2,
[ADR 0018](../90-decisions/0018-review-rules-in-core.md)).

The framework findings of that run are backlog rows already, with the
target S2, S3 or a follow-up. The backlog row "Move the review rules of the
first dogfood run into the core library" becomes the backport of the
matching register rows, after their second run.

## 11. Relation to S2

Until S2, the lead and the user do the hand-offs: the lead tells the user
that a task is ready for the steward, and the steward brings its batch to
the user through the lead. After S2, the orchestrator starts the steward
after each task and brings its batch to the user.

## 12. Left to the builder

- The exact text of each persona and of `fragments/process-notes.md`.
- The format of the register, within section 8. The run record follows
  the template of section 7.2.
- How the steward sums the tokens of each member from the transcript files
  (P17).
