# Process feedback

> **Status:** Implemented.
> Built: everything on this page, including
> section 4.1, the split of the trial definition of done between the core and the
> project layer ([ADR 0037](../90-decisions/0037-task-file-templates.md)), item 10
> of section 8.2, with the core protocols of
> [ADR 0039](../90-decisions/0039-protocols-between-members.md), the rules
> of [ADR 0042](../90-decisions/0042-short-improve-steps.md), and the parts of
> [ADR 0045](../90-decisions/0045-governance-of-lessons-and-backlog.md) that the
> tests and the script of [the backlog design](60-backlog-and-indexes.md) check:
> the three lesson folders, the status `done` with the `streak` part, the lesson
> index and `make index`, the counting rule of section 8 for a lesson that waits
> on a code fix (with the column `Waits on`), the format of an item file, the
> item files with the generated backlog index, the landing check
> `scripts/check-closes.sh` of section 6.4, the prompts of the lead, the
> steward and the fragments for the item files and the lesson folders, and the
> rules of a task of section 13
> ([ADR 0046](../90-decisions/0046-rules-of-a-task.md)).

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

This page makes that loop a part of the way that we develop agent-team, and
it is the one home of its design:

1. Each member records what it observes about the process, and names the
   lesson that each note is about.
2. A `process-steward` member keeps one file for each lesson, measures the
   tasks, and routes each improvement to its destination.
3. The owner approves each change of status that is not a
   [record of the steward](#9-approvals-and-the-light-check).
4. Each change is tried in runs. A change that proves itself in at least
   two runs can be backported to the core library, when the owner decides.

The feedback takes room for each lesson, not for each run, so it stays small
over many runs.

## 2. Goals, non-goals and anti-goals

Goals:

- Each process mistake that two notes name reaches a committed lesson file,
  with its evidence. A single note waits in the report of the steward.
- The improve cycle is better, more actionable and faster: each step rests on
  measures that it can trust, and these measures are cheap to make (owner
  decision, 2026-12-20).
- Each observation goes to the right destination: the project layer of
  this repository, or the core library through the backlog.
- Each lesson has a status, and a tally of the runs that used it.
- The backport of a change to the core is an explicit step with a decision
  of the owner, not a side effect.
- Each recommendation uses measured outcomes where the files of the run
  give them.
- A lesson keeps its file for life, so a search for its ID finds it, with
  where it went.

Non-goals:

- A feature of the core library. The loop is a feature of the project
  layer of this repository. Users of agent-team do not get it, and the core
  personas do not change for it.
- New product code. The loop uses personas, fragments and files that the
  project layer supports today. Go tests check the lesson files.
- Product findings. The findings register of a task (`findings.md`) keeps
  them, as before.

Anti-goals:

- A change of the process that the owner did not approve.
- A change that reaches the core because it worked in one run.
- Feedback that only the lead writes. The lead takes part in the process
  that the feedback judges, so each member writes its own notes.
- A process change that stays in the project layer after its backport, so
  that the rule applies two times or hides a gap of the core version.
- A record for each run, a summary on a schedule, or a cleanup of old
  feedback.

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

- `project.yaml`, `teams/`, `personas/`, `fragments/` and `feedback/`, which
  holds the [lesson files](#8-the-lesson-files), their generated index and the
  [hand-off](#10-the-hand-off).
- `.agent-team/.gitignore` keeps `sessions/` and `state/` out of git (ADR
  0011).

The project personas are patches of the core personas, and new personas
such as `process-steward`. The first content is the set of personas that the
first dogfood run tried. A backport (section 8.2) removes its project copy,
except a project part. The adversarial reviewer persona, the review rubric
and the design quality standard are in the core since
[ADR 0018](../90-decisions/0018-review-rules-in-core.md). The member
`adversarial-reviewer`, the merge verdict, the findings register and the rounds of
a reviewer are in the core since
[ADR 0049](../90-decisions/0049-merge-gate-in-core.md). This project adds
`developer-2`, a second member on `core:personas/developer`, which works on
another task at the same time as `developer` (owner decision, 2026-12-19).
Each of the two has a task folder, a branch and a worktree of its own. For two
tasks at one time, this project also adds `reviewer-2`, a second member on
`core:personas/reviewer` (owner decision GV-17). They share the one adversarial
reviewer, whose briefs wait in a queue, and use `reviewer` and `reviewer-2`.
[Section 13.7](#137-two-tasks-at-one-time) gives the rule for two tasks. Work on
two tasks is not the trial of
[parallel developers](../45-parallel-developers.md), which is about one
task. This project also adds `architect`, a member on `core:personas/architect`
that writes the design of a task before any code
([ADR 0065](../90-decisions/0065-an-architect-writes-the-design.md)). The project layer holds the other rules of the reviewers, in the patch files
[`reviewer-trial.yaml`](../../.agent-team/personas/reviewer-trial.yaml) and
[`adversarial-reviewer-trial.yaml`](../../.agent-team/personas/adversarial-reviewer-trial.yaml)
and in the fragments that they include.

### 4.1 The definition of done of the developer

[ADR 0037](../90-decisions/0037-task-file-templates.md) moves the decided content
of `.agent-team/personas/developer-done.yaml` (lesson `I-4`) into the core, as
the fragment `fragments/definition-of-done.md` (team workflow, section
[5.2](../30-team-workflow.md#52-the-definition-of-done-of-the-developer)). It
splits each part by generality, as section 8.2 asks. The file stays as a patch of
`core:personas/developer` that holds the project parts.

| Part of the trial text | Goes to | Reason |
|---|---|---|
| The patch header, the tool change for `Skill(simplify)` (`I-95`) and the model line | Project | Choices of this repository |
| The opening paragraph (a fresh reviewer judges the branch; the table with one row for each check) | Core | General. The words "trial" and "adversarial" are dropped: a team can have no adversarial reviewer |
| Check 1, requirements, and the rule that an answer with more than one reading is an open question | Core | General. The lesson ID is dropped. The rule about such an answer moves before its trial has two counted runs: an exception of the owner to [section 8.2](#82-backports) (T-58) |
| Checks 2, 3 and 4: mutants, loops in tests, another tool decides | Core | General, with the lines "a mutant that passes is a missing test: add it" (check 2) and "fails on zero cases and on a wrong count" (check 3). Git stays as an example. The text is in section 5.2 of the team workflow |
| Check 5, docs agree | Core and project | Core: the search of each page, record and comment, with the exact command and its hits, and the line that each owner decision of the brief is in a docs page or a design record (ADRs are an example); the text is in 5.2. Project: `agent-team lock`, the lock file in the commit, and the output of `agent-team validate` (`I-98`), because they name tools and files of this repository |
| Check 6, same kind | Core and project | Core: the search of the whole repository, the project layer and the README, for each statement of the rule and for the name of each table or section that the change removes, with a search that joins lines, the list of what was searched, the exact command, the hits before and after, and the reason that each remaining hit stays; the text is in 5.2. Project: the Perl command and the note that `rg` is not installed, which become the script `scripts/same-kind.sh`; the search for the flags that agent-team gives a third-party tool (`I-106`) |
| Check 7, lint, simplify, full checks | Core and project | Core: the order, the diff of the fix only in a fix round, the criteria for the review, the inline review of a diff under 100 lines or with no code, one review for a task with several commits, and the line that an edit asked for by the linter or the review needs only a passing run of the full checks. These rules move to steps 3 and 4 of `fragments/claude-coding.md`, their one home (T-37; the text is in [section 6](../30-team-workflow.md#6-fragments) of the team workflow); check 7 asks for the evidence of those steps (5.2). Project: the `make lint` and `make check` targets, and the mark `I-93` (dropped from the core) |
| Check 8, commit messages | Core and project | Core: follow the rules of the repository. Project: no attribution line (the fragment `commit-messages.md`) and the script `scripts/check-messages.sh`, whose refusals are in [section 14 of the static analysis design](10-static-analysis.md#14-message-check-same-kind-search-and-limits) |
| Check 9, design quality | Core | General |
| "If you cannot do a check, write not done with the reason" | Core | General |
| The includes of the General core check, the task file kinds, the backlog items and the process notes, and the sentence about the output file for process notes | Project | Features of this loop |
| New: the results of the `DONE WHEN` only in the report field, and a table of the checks (S10a, as T-53 amends it) | Core | Part of the report shape |
| The marks `Trial` and the lesson IDs (`I-93`, `I-98`, `I-100`, `I-106`, `L-20261216-e03781`) in each check | Dropped | The core holds no lesson ID and no "trial" word. The rules that the marks name stay in the rows above |
| New: check 10, the evidence for the red run | Core | For each change, the report gives the evidence that the rule asks for: each quoted run and each line with a reason (T-35, T-62, [ADR 0040](../90-decisions/0040-superpowers-skills-and-test-first.md)). The rule (T-4, T-13, T-19, T-23, T-62, T-64) has one home, `fragments/red-run.md` (T-52), which step 1 of the coding workflow and the review rubric include; section 6 of the team workflow gives the reasons for it |
| New: the exact search command and its hits for checks 5 and 6 (S10b) | Core | General |

The order of the checks stays, so that a lesson or a report that says "check 6"
still means the same check. The new check is number 10.

A change of a file in `.agent-team/` reaches a member only when the team
starts again from a new build. A running member keeps its prompt.

Each member runs in the `auto` permission mode, which
`core:personas/claude` sets
([ADR 0035](../90-decisions/0035-auto-mode-and-named-deny-rules.md); the
owner decided it for this project on 2026-12-13). In this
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
| `architect` | Parts of the brief that were unclear or wrong, questions and fit findings that its design should have answered, and friction of tools and permissions. The notes on a question or a finding go into its review, never into the design. Before its first fit check, they wait in `outputs/data-<member>/process-notes.md`: the review does not exist yet, and `agent-team task check` refuses a review with a note and no header. |

Each member also notes each permission prompt, refused tool and open
dialog that stopped it.

Each note has five parts:

- **Observation:** what happened.
- **Evidence:** a file and line, a quote, or a command and its output.
- **Suggested change:** what would prevent it.
- **Destination:** `project`, `core` or `unsure` (section 8).
- **Lesson:** `` `I-<n>` helped ``, `` `I-<n>` broken `` or `new`: the
  [lesson](#8-the-lesson-files) that the note is about and whether its rule
  helped or was broken, or `new` when no lesson covers the note. A `broken`
  tag may carry the number of breaks, as in `` `I-<n>` broken 3 ``. With no
  number it means 1.

A member with no notes writes "None." Process notes are not product
findings: they do not go in `findings.md`, and they do not block a merge.

A fragment, `fragments/process-notes.md`, gives these rules to each member.
Each persona patch names what its member notes about.

**A guard deficiency goes to the owner at once** (owner decision, 2026-12-23). A
guard deficiency is a call that the guard passes and should refuse, a call that it
refuses and should pass, or a gap in its rules. A member that finds one, in its own
work or in a log, sends it to the lead in a message of its own, and does not wait
for its report. The message has the shape of the command with no secret, the rule,
the result, and the place in the log. It also names the backlog item, the lesson or
the page that has the case already. The lead passes each one to the owner in a short
message of its own, and the owner passes it to the project `shellwarden`. The
fragment only points to this paragraph.

## 6. The process steward

`process-steward` is a project persona. It runs on opus with high effort,
because it judges and routes. It does not write product code. It is a
member of the default team of this repository (a project team patch adds
it), so it shares the work root of the team and finds the archive.

### 6.1 When it runs

The steward works in a short improve step after every two or three landed
tasks, and not one time for each run (owner decision, 2026-12-20,
[ADR 0042](../90-decisions/0042-short-improve-steps.md)). The lead starts the
step.

- A step is due after the second landed task since the last step. The lead may
  wait for the third one when it is close to its landing, and not longer.
- An improve step does not count as a landed task. With no landed task since the
  last step, no step is due.
- One step covers each task since the last step, also a task that the user
  stopped, with one branch and one check. A task that lands after the brief of
  the step belongs to the next step.

The order of the work:

1. At cleanup, `agent-team task cleanup` copies each file of the task folder,
   except those below `worktrees/`, to the same path below
   `{{team.work_dir}}/archive/<task id>/`. Before it, the lead makes sure that the
   process notes are there (lead rule 8 of
   `.agent-team/personas/lead-trial.yaml`). The notes and the tags
   of a stopped task go into the archive of that task, not into the log of
   another one.
2. When a step is due, the lead creates its task: a task folder, and a worktree
   on the branch `task/<task id>` from the default branch. The brief of the
   steward names the tasks of the step, in the order of their landings, and the
   path of each archive.
3. The lead hands the brief to the steward. The steward reads the archives and
   the lesson files. It does not need the worktrees of the tasks.
4. After a step that changes a prompt, the lead asks the user to restart the
   team from a new build, between two tasks (owner decision, 2026-12-20). The
   change then takes effect at once, and each member loses its context. A step
   that changes no prompt needs no restart.

One improve step is open at a time, so no two branches change one `Tally` line.

### 6.2 What it does

1. For each task of the step, it reads the output files that have process
   notes, in `outputs/` of the archive (in an archive from before the two
   folders, at its top), in the order of their file names. It also reads `log.md` for slips and
   lesson IDs that no process note names. Each of them counts as a note of the
   steward, with its place. A slip against the rule of a lesson has the tag
   `broken`.
2. It counts each note as [section 8](#8-the-lesson-files) says. When a lesson
   covers a note with the tag `new`, the steward asks the lead for a correction
   of the tag while the member still knows the case. It asks for all such tags
   in one message to the lead, and writes the answer in its report. Then it
   checks in the archive whether each task used each lesson
   in `trial`, `adopted` or `backported`, also with no note. It writes the check in its report: each trial
   that a task used, with a quote from the archive, and one line for each task
   with the IDs of the trials that the task did not use.
3. It counts the measures of section 7.1 for each task. For each lesson in
   `trial` with at least two counted runs, it writes a recommendation in the
   `Measure` line of the lesson: backport, adopt for the project only, continue
   the trial, or retire. The recommendation names the measures that support it,
   where the files give them. For each `adopted` or `backported` lesson whose
   `streak` reaches 3, it proposes `done` ([section 8](#8-the-lesson-files)).
   It also does the work of [section 6.4](#64-the-backlog-in-the-work-of-the-team)
   for the backlog: the sort of the new items, the new sources, the list for
   the owner and the expiry of the P3 items.
4. Before each commit that changes a lesson file, it runs `make test`. It
   commits the lesson files, the items that it sorted, gave a new source or
   closed as an expiry, and the two indexes. These are records, not changes of the process,
   so they need no approval (section 9).
5. It writes its report: the tasks of the step in the order of their landings,
   the measures of section 7.1, the check of the trials, the list of single notes (section 8),
   the triage of the `proposed` lessons and the counts of lessons for each status
   (section 8), what waits, each retired lesson that is `proposed` again, each
   `done` lesson that is reopened, and the batch
   ([section 8.3](#83-the-batch-of-the-owner)). What waits is a table with one
   row for each task or backlog item that the `Home` of a `planned` lesson
   names, with the IDs of these lessons. The lead (after S2, the orchestrator)
   brings the batch to the user. The steward does not ask the user directly.
   Only its prompt holds this rule: the build does not let a persona deny
   `AskUserQuestion`, and a [backlog](40-backlog.md) item tracks the change.
6. After the decisions of the user, it acts on each approved item, in a
   second commit, and writes the decision in the `Decided` line of each
   lesson:
   - a project change: it edits the files in `.agent-team/` and sets the
     lesson to `trial`;
   - a backport: it adds a backlog item
     ([section 6.4](#64-the-backlog-in-the-work-of-the-team)) and sets the
     lesson to `core candidate`;
   - another change that waits for a task, such as a framework defect, a
     missing feature or a script: it adds a backlog item, or uses one that
     exists, and sets the lesson to `planned`;
   - a retirement: it removes the project files of the change, sets the
     lesson to `retired`, sets `Home` to where the rule went (`none`,
     `merged into <ID>`, or the file that replaces it; rider B-116, GV-12) and
     moves its file to the folder of its new status (section 8). The file
     stays;
   - `done`: it moves the file to the folder of its new status and sets the
     lesson to `done`;
   - for each change of a lesson or an item file, it runs `make index` before
     the commit, so that the two indexes match the files.
7. It reports to the lead, which checks the branch as
   [section 9](#9-approvals-and-the-light-check) says, and lands all its
   commits at one time. Then the lead cleans up the task of the step.

The steward works on its own task branch and worktree, as the other
writers do. In its worktree, the steward edits and commits no file outside
`.agent-team/`, the backlog folder `docs/80-development/backlog/` and the
backlog index `docs/80-development/40-backlog.md` (which `make index` writes),
unless its brief names the file. Its
commands also write other paths ([section 6.3](#63-its-tools)).

### 6.3 Its tools

The steward reads the work folder and the repository. Its `Edit` allow
rules name these paths:

- the lesson files, the lesson index and the other files in `.agent-team/` of
  its worktree;
- the item files in `docs/80-development/backlog/`, and
  `docs/80-development/40-backlog.md`, in its worktree;
- its report `outputs/report-<member>.md` and its data folder
  `outputs/data-<member>/`, with its member name, in the folder of its task.

Its `Bash` allow rules name the git commands that read and commit,
`make test` and `make index` in their bare forms, and
`go run ./cmd/agent-team validate` and `explain`. The steward does not run `make mdlint`: the lead runs it in
its check (section 9). It makes the ID of a new lesson with `openssl rand`,
which writes no file.

The steward runs in the `auto` mode (section 4), so its allow rules do
not bind: they name the tools that its work needs. Its deny rules bind.
`go run ./cmd/agent-team explain --member process-steward` lists them:

- `Agent`, and `ListAgents`, which the build adds;
- the deny rule for the `--output` option of `git diff`, `git log` and
  `git show`, as in each core persona
  ([ADR 0035](../90-decisions/0035-auto-mode-and-named-deny-rules.md#boundaries-and-rules));
- `Edit` rules for each `.git` folder, for the git config, the Claude config
  (`~/.claude/` and `~/.claude.json`; the guard protects a folder that
  `CLAUDE_CONFIG_DIR` names) and the shell start files of the user, for the
  archive, for the main checkout, and for the paths of the work folder that
  the steward does not write: the `CLAUDE.md`, `CLAUDE.local.md` and `AGENTS.md`
  rules of the folders above a worktree and directly in `outputs/`, `briefs/`,
  the reviews and verdicts of the task folders, `log.md` and the probe folders
  (owner decision G2b-4, G2b-28,
  [ADR 0047](../90-decisions/0047-subfolders-of-a-task-folder.md));
- the `Edit` rules that the build adds for a member with recipients:
  the session folder, and `.claude/settings.json` and
  `.claude/settings.local.json` of the project and of each worktree
  ([Messages between members](../35-member-messages.md#7-generated-output)).
  The steward has a recipient, the hub `lead`.

The deny rules are not a security boundary. These are examples of the
known ways around them, not a complete list:

- In the `auto` mode, the built-in file tools can write each file that
  no `Edit` deny rule names, also outside the `Edit` allow rules. Only
  the prompt of the steward holds the paths of section 6.2 that no deny
  rule can name: the files of its worktree outside `.agent-team/` and the
  backlog files, and the report of another member.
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
  `:*` only exactly; lesson `I-37` holds the probe.
- markdownlint-cli2 reads a config file in each folder that it lints,
  and some of these files run as code. A `.markdownlint.cjs` in
  `.agent-team/` ran as code in `make mdlint` (verdict 2 of the same
  task). A `.markdownlint-cli2.yaml` can name a module in `customRules`,
  which markdownlint-cli2 imports (its README; not probed). The steward
  can write such a file in `.agent-team/`, so it does not run
  `make mdlint`.

The boundary is the check before the lead lands a branch of the steward
(section 9). In the light check, the lead checks item 1 first: the diff
touches only Markdown and YAML files of `.agent-team/` and the backlog files
(section 9 lists them). Item 1 sees only the committed files. So item 4 runs the
[commit check](10-static-analysis.md#9-commit-check) on the checked
commit, and not in the worktree of the steward. Section 9 item 4 gives
the steps. The branch cannot change the script that checks it, but the
`Makefile` and the tests of the branch still run with the rights of the
user. Item 1 lets a `.markdownlint-cli2.yaml` pass, so the `make mdlint`
of item 4 can still import a module that such a file names (lesson
`I-50`).

The known write paths of the commands of the steward are:

- in its worktree:
  - `.agent-team/feedback/lessons-index.md` and
    `docs/80-development/40-backlog.md`, from `make index`. Both are
    committed files that the steward may change;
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
    `resolve.OpenNoPrepare`). No argument adds to this: both commands
    refuse each argument other than `--team` and `--member`;
- any file that one of the ways around the deny rules above writes.

A change that gives the steward a new command adds the write paths of
that command to this list.

### 6.4 The backlog in the work of the team

The backlog has one file for each item. The
[backlog design](60-backlog-and-indexes.md) is the one home of the format, of the
values of the fields and of the checks. This section gives the rules of the
work: who writes, how a task closes an item, what each improve step does, and
when a P3 item expires. The owner decided them on 2026-12-20 and 2026-12-21
([ADR 0045](../90-decisions/0045-governance-of-lessons-and-backlog.md)).

**Who writes an item.** The lead writes each new item from the report of a
member (lead rule 21). The process steward writes the items of its own
improve decisions. The lead gives out each new ID, also for the items of the
steward, which asks the lead for the IDs of its items (lead ruling of
2026-12-21). The lead runs the command of the
[backlog design](60-backlog-and-indexes.md#4-ids-and-links) to find the next
number. A task that closes
or narrows an item edits that item with its other docs, and moves a closed item
with `git mv` in the commit of the work. Each writer sets `Kind`, `Priority` and
`Target` from the tables of the design (P2 when it is not sure), and runs
`make index`. The lead does not run it in a task worktree that another member
wrote in: it runs it in a fresh copy of the tip with the new item file, and commits the item file and the two
files that it writes as one commit (lead trial rule 21). A member other than these two does not add an item: it reports the
needed item in its output file.

**Small review findings.** A P2 finding that the lead defers
([section 13.3](#133-p2-findings)) and whose fix is a few lines in one file, with
no decision of the owner, is a small finding. It does not get an item of its
own. The lead adds it, as one list item with its
source, to the batch item of its area: one live item for each area, titled
`Small findings of <area>`, with `Kind` `bug`, `Priority` `P3` and the `Target`
of the area. An area is a package or a topic, such as the test gaps of the S1
packages, or the checks of `agent-team task check` (the first list of areas is in
the [plan of the governance task](plans/2026-12-21-governance-plan.md)). A finding that fits no
area starts a new batch item. A new small finding sets `Seen` to its date. When a task fixes some of them, it
removes their list items, and when the list is empty the item is `done`. A
deferred P2 finding that is not small gets its own item.

**What a task closes.** The `task-brief.md` of a task has a line of its own, after
the field `CONSTRAINTS`, that starts with `Closes:` and holds the IDs
`B-<number>` with a comma and a space between them (`Closes: B-014, B-021`), or the
word `none`. The words
`Closes: ...` inside the value of `CONSTRAINTS` are not that line, and the script
does not read them. Each brief that the lead writes for a member repeats the IDs
that the member's work closes. The `task-brief.md` is written once, before the
decisions of an improve step, so a brief of the steward has the line of its own,
after its last field, `LIMITS`.

For a task that is not an improve step, the file that the closes check reads is
its `task-brief.md`. For an improve step, the file is the round brief that brings
the approved decisions to the steward. A step with no decision round has no such
brief, and the file is the first brief of the steward,
`briefs/brief-process-steward.md`: the closes of such a step are known at its start,
from the list that the owner saw one step before (the expiry below). When a
listed item gets a new source after that first brief was written, the line
`Closes:` of that brief names an item that the branch does not close, and the
script exits 1. The lead then writes a round brief with the corrected line, and
the check reads that brief.

In the landing check the lead runs the copy of the script in `origin/main`, as
the light check does (item 4 of
[section 9](#9-approvals-and-the-light-check)), so that the author of a branch
cannot change the check of its own closes:
`sh '<scratch>/scripts/check-closes.sh' origin/main '<task folder>/<brief>'` at
the root of the worktree, where `<brief>` is the path of the file of this
paragraph below the task folder. When
`origin/main` has no such script yet, it runs the copy of the branch. The light
check runs the script too ([section 9](#9-approvals-and-the-light-check), item
7). The script must exit 0: the items that the branch closes are exactly the IDs
of the line ([backlog design](60-backlog-and-indexes.md#7-the-checks) gives the
contract). An item that the work closes only in part stays live, with its `What`
and `Done when` narrowed.

**Each improve step.** The steward does these things for the backlog, after
the lessons:

1. It sorts each item that was added since the last step: it checks `Kind`,
   `Priority` and `Target` against the tables of the design and changes what is
   wrong. It also writes each new source of an item: a change of its `Source` and
   `Seen`. [Section 9](#9-approvals-and-the-light-check) says which of these
   changes are records and which wait for the owner.
2. It lists for the owner, in the batch ([section 8.3](#83-the-batch-of-the-owner)):
   - each item with `Priority` `P0` or `P1` and a status other than `planned` (no
     schedule), with its age and what it waits for;
   - each item whose status or kind is `decision`;
   - each change that needs the approval of the owner
     ([section 9](#9-approvals-and-the-light-check)).
3. It lists the P3 items that expire (below).

The owner approves the items in the dialogs of the batch. The steward makes the
approved changes in the second commit, as for a lesson, and runs `make index`.

**The expiry of a P3 item.** An item with `Priority` `P3` expires when six
landed tasks since its `Seen` date, and since the landing of the task
`2026-12-21-governance`, have brought no new source for it (owner decision GV-3,
2026-12-21). An item with `Recurring` `yes`, or with the target `shellwarden`, never expires, and the
steward never lists it (GV-12, 2026-12-21; owner answer of 2026-12-22 for `shellwarden`: those items stay
open until the guard integration slices take them). An improve step is not a landed task, and
neither is a task in which the steward only counted notes (owner decision,
2026-12-21: the same rule as for a lesson). The steward counts the new sources
of a step before it looks for expiries, as for a lesson
([section 8](#8-the-lesson-files)). The steward does two steps:

1. In the step where an item first meets the rule, it lists the item in its
   report, with its ID, its title and its `Seen`, as one question of the batch:
   "these items expire at the next step". It changes nothing.
2. In the next step, it closes each listed item that still has no new source:
   `git mv` to `closed/`, `Status` `obsolete`, and `Closed` with the reason
   `expired`. This is a record ([section 9](#9-approvals-and-the-light-check)).
   An item with a new source, or one that the owner keeps, leaves the list, and
   the steward does not close it. For a kept item the steward sets `Seen` to the
   date of the decision, in the second commit.

A priority that changes from `P3` to another value ends the clock. The clock of
each item that exists when the task lands starts at that landing.

## 7. Measures and task files

### 7.1 Measures

The steward counts these for each task, from the files of the archive, and
writes them in its report. It does not estimate them.

| Measure | Source |
|---|---|
| Fix briefs, for each member | the files and sections of a fix round, from the table of task files below |
| Review rounds and verdicts, for each member, with the plan review apart | the review rounds, the verdict files and the plan review, from the table of task files below |
| P0, P1 and P2 findings, for each review round and verdict, with the plan review apart | `findings.md`: the `Rank` of each row, grouped by the round or verdict that its ID names |
| Findings that a check of the developer's definition of done should have found | the verdicts and the reviews, against the checks |
| Owner dialogs, and the questions in them, before the first brief and after it | the question lines of `log.md`; lines with the same time are one dialog |
| Hours from the start to the landing | `log.md`: from the time of its first entry, the task start, to the time of the entry that records the landing push; a wait for the owner is inside them |
| Tokens of each member: model and effort, input, output, cache read and cache write | the transcript files of the session of each member (P17); else "not measured", with the reason |

In the measure of the findings, a row of `findings.md` with more than one ID counts
for its first ID. The rows with an ID `N<n>` are a group of their own, because this
ID names no round and no verdict.

When a measure cannot be counted, the report says so and why.

The lead logs each question that it brings to the user in `log.md`, on one line
for each question: the words "Owner question", the time, the stage of the task
("before the first brief" or "after the first brief") and the question.

The item `B-159` is the home of the token measure: where the transcripts are,
how to match one to a member, and what is open for a session with more than one
task (part (4) of the item). The transcripts of a session that `agent-team start`
started are in `.agent-team/state/<team>/claude/<session id>/projects/`. The others are
in the config of the user.

The table of task files is the one home of the kinds of files in a task
folder, of their rounds and of their process notes. Lead rules 8 and 17
of `.agent-team/personas/lead-trial.yaml` and the steward persona point to
it. The names are the generic forms that `TestMembersNameOwnTaskFiles`
accepts ([ADR 0012](../90-decisions/0012-review-files-by-member.md),
[ADR 0015](../90-decisions/0015-brief-file-per-fix-round.md),
[ADR 0036](../90-decisions/0036-round-files-and-start-of-a-task.md)). The
form of a round file is in the role `lead` of the core protocol `brief-report`
(`library/protocols/brief-report.md`).

| Task file | Folder | Written by | Round | Process notes | Counts in |
|---|---|---|---|---|---|
| `task-brief.md` | top | lead | none; written once for each task from the template `task-brief` ([team workflow, section 5.1](../30-team-workflow.md#51-the-task-file-templates)); it changes only when the owner approves or changes the acceptance criteria of a design | none | none |
| `brief-<member>.md` | `briefs/` | lead | the first brief of a member | none | "Fix briefs": each fix section in it, for a run before round files existed (lesson `I-23`) |
| `brief-<member>-fix-<n>.md` | `briefs/` | lead | a later round of the member. Its field `ROUND` names the kind: `Fix round <n>`, `Review round <n>` or `Verdict <n>` (a brief from before the templates: its title) | none | "Fix briefs", only when the kind is a fix round. A round file that brings decisions of the owner and closes no finding (its field `OPEN FINDINGS` is `none`) is not a fix brief in this measure. A round file of a review or a verdict counts in no measure: its round counts through its review section or its verdict file |
| `report-<member>.md` | `outputs/` | developer, process steward | one report; a later round adds a section | `## Process notes` | none |
| `design-<member>.md` | `outputs/` | architect | one current document; its field `CHANGES` lists each change after the review | `## Process notes`, at the end of the file | none |
| `review-<member>.md` | `outputs/` | reviewer, and the architect for a fit check | one section for each review round | `### Process notes` at the end of each round | "Review rounds": one for the first round at the top and one for each round section |
| `verdict-<n>-<member>.md` | `outputs/` | adversarial reviewer | one file for each verdict, and one for the plan review ([section 13.6](#136-the-plan-review)) | `## Process notes`, at the end of the file, after the section `Not checked` | "Verdicts": one for each file, except a plan review, whose field `REVIEW SCOPE` is `the plan`: it counts as "Plan review" |
| `status.md` | top | lead | none; rewritten after each hand-off | none | none |
| `log.md` | top | lead | none | `## Process notes` | owner questions, exceptions to the limits, time |
| `findings.md` | top | lead | `findings` | none | P0, P1 and P2 findings |
| `probes-<member>/` | `outputs/` | adversarial reviewer | none | none | none |
| `data-<member>/` | `outputs/` | a member with no probes folder | none | none, but for the notes of the architect that wait for its first fit check, in `process-notes.md` ([section 5](#5-process-notes-of-each-persona)) | none |

## 8. The lesson files

A lesson is one change of the way that the team works. Each lesson has one
file, `<ID>.md`, for life, in one of three folders of `.agent-team/feedback/`:

| Folder | Statuses |
|---|---|
| `lessons/` | `proposed`, `trial`, `adopted`, `planned`, `core candidate`, `backported` |
| `lessons/done/` | `done` |
| `lessons/retired/` | `retired` |

A change of status that crosses a folder moves the file with `git mv`, in the
commit that changes its `Status`. A reopened lesson moves back the same way. The
tests read the three folders, refuse a status in the wrong folder, and refuse
one ID in two folders. The
[backlog design](60-backlog-and-indexes.md#2-where-the-files-are) gives the rules
for a folder that is missing or has an entry that is not a lesson file. A
reader opens the generated index, `.agent-team/feedback/lessons-index.md`
([section 6 of the backlog design](60-backlog-and-indexes.md#6-the-generated-indexes)
says how it is made and when a writer runs `make index`), and not each file.
A file looks like this:

```markdown
# I-<n>: run elsewhere in a subshell
Status: trial (project) | Home: .agent-team/fragments/<name>.md
Keywords: cd, subshell, worktree
Rule: A command in another folder runs in a subshell.
Measure: Count plain cd slips in each run.
Decided: 2026-12-15 owner: widened to each plain cd in a compound command
Tally: runs 14, helped 5, broken 9 (lead 5, developer 3, reviewer 1), notes 12
First: 2026-12-14 lead, `cd` and `git rev-parse` in one batch
Recent:
- 2026-12-16 lead: cd and check in one batch, check ran first
```

A file has these lines, in this order, with LF line ends, no byte order mark
and nothing after the last `Recent` line:

| Line | Content |
|---|---|
| Title | `# <ID>: <title>`. The ID is the file name without `.md`. |
| `Status` | a status below, the destination in parentheses (`project`, `core` or `unsure`, section 8.1), then `Home`: the files that hold the rule, the backlog item (by ID) or the task that it waits for, `merged into <ID>`, `expired`, or `none` |
| `Keywords` | 2 to 5 words with no spaces, separated by a comma and a space |
| `Rule` | what changes, on one line |
| `Measure` | the latest recommendation of the steward and what it counts, on one line |
| `Decided` | `<date> owner: <the newest decision>`, or `none` for a `proposed` lesson with no decision |
| `Tally` | `runs <n>, helped <n>, broken <n>`, with an optional part `(<member> <n>, ...)` that adds up to `broken`, then `, notes <n>`, then for an `adopted`, `backported` or `done` lesson an optional `, streak <n>`. A file has no `notes` part until the steward changes its `Tally`, and no `streak` part until the steward counts a run for it. |
| `First` | `<date> <member>, <origin>`: when the mistake or the need was first seen, by which member, and where (the task and the note, or the source). The member is `outside` for the session outside the team. |
| `Recent` | 0 to 10 lines `- <date> <member>: <text>`, oldest first, one line for each task, also when the task has several notes. Adding an 11th drops the oldest. The date is that of the task. The member is the writer of the first note, or the steward for a line of its own check. A migrated line names the writer of the run record, whose text names the members. |

**IDs.** `I-<number>` IDs keep their numbers and file names, and no new one
is made. A new lesson has the ID `L-<yyyymmdd>-<6 lower-case hex>`: the date
of the day that the lesson is made, and the output of `openssl rand -hex 3`.
So several writers need no central allocation. No two lessons have one ID,
also not two that differ only in case. The folder `lessons/` holds only
regular `.md` files.

**Status values:**

| Status | Meaning |
|---|---|
| `proposed` | Waits for the user. |
| `trial` | In `.agent-team/` and used in runs. |
| `adopted` | Kept for this project only. Never backported. |
| `planned` | The user approved a change that waits for a task or a backlog item, which `Home` names. |
| `core candidate` | A rule that ran here and that the user approved to move to the core. A backlog item tracks it. |
| `backported` | In the core library. The project copy is removed, except a project part that `Home` names (section 8.2). |
| `done` | The rule works. A lesson that is `backported` or `adopted` gets it after 3 counted runs in a row with no break (below). |
| `retired` | It did not help, was replaced, was merged or expired. The project copy is removed. |

**Planned lessons.** When the item or the task of a `planned` lesson closes (the
item is in `backlog/done/` or `backlog/closed/`, except a `merged` or an `obsolete` item, see
"When the item of a lesson merges or changes" below), the next improve step sets the
new status: `trial`, `adopted`, `backported` or `retired`. An item that closes
with no change of the process gives `retired`. The
new status is in the batch that the user approves
([section 8.3](#83-the-batch-of-the-owner),
[section 9](#9-approvals-and-the-light-check)). Only a task that puts the rule
into a prompt changes the status on its own branch, because a test refuses a
prompt that names a `planned` lesson. The user approves the status with that
task, and the steward makes this change there too.

**A lesson that waits on a code fix** (owner decision N4, 2026-12-20, moved here
by N8). Once a lesson is planned on a code fix, members write no more notes for
it, and the steward records "waits on `<item ID>`" instead of adding breaks;
after the fix lands, the guard's refusals are the measure. A lesson waits on a
code fix when its `Home` names a live item (the status `open`, `blocked`,
`decision` or `planned`; [backlog design, section 3.3](60-backlog-and-indexes.md#33-the-values))
whose kind is `safety`, `bug` or `tooling`, or whose target is `shellwarden`,
whatever the status of the lesson (owner decision GV-11, 2026-12-21). The target
`shellwarden` counts for each kind of item, also for a decision item. A lesson that waits
has no `streak` part and gets no proposal of `done`, and a test refuses a
`streak` part or the status `done` in it. When the steward finds a slip of such
a lesson in an archive, it adds the `Recent` line
`- <date> process-steward: <task id>: waits on <item ID>` and changes no number of the `Tally`, not `notes` either. A member that writes a
note for such a lesson anyway adds nothing to the count. The column `Waits on` of
the lesson index lists these lessons, so a member sees them before it writes a
note.

When the item is `done`, the lesson no longer waits. Its `Measure` line then names
what measures the fix, and the steward counts that, not notes: for a guard fix,
the refusal log of the member ([ADR 0044](../90-decisions/0044-guard-hook-and-member-boundary.md)
describes it); for another fix, the output of the fix, such as the failing check
or the refusal of the script, by its path; and for a fix with no such output, the
notes and the archive, as for any lesson. The `streak` of the lesson starts at 0
from that day.

**When the item of a lesson merges or changes.** The `Home` of a lesson names its
item by ID, and these cases change what the lesson does:

- An item that closes as `merged` has not done the work. In the commit of the
  merge, the steward moves the `Home` of each lesson that names it to the item
  that it merged into, and changes nothing else. A test refuses a live lesson
  whose `Home` names a merged item and names the item that it merged into. The lesson keeps its status, and
  it still waits if the new item is live. So a merged item never sets the new
  status of a `planned` lesson (above).
- An item that closes as `obsolete` will not be fixed. The lesson no longer waits.
  The steward lists it in the batch with a proposal: `retire`, or a new item for
  the fix. The owner decides.
- A change of an item that makes a lesson wait is a reopened item (a task moves it
  out of `done/`), or a new kind `safety`, `bug` or `tooling`, or a new target
  `shellwarden`. A test then refuses the `streak` part or the status `done` of
  that lesson and names the lesson and the item. The writer of the change tells the
  lead in its output file, and the lead asks the steward to drop the `streak` part
  in the same branch (for a `done` lesson, to reopen it to the status that its
  `Decided` line names, with no `streak` part, because it waits), because only the
  steward changes a lesson file.

**Triage and counts** (rules 1 and 3 of the lifecycle rules, owner decision
GV-12, 2026-12-21; rule 2 is the three folders above, and rule 4 is the
[expiry](#8-the-lesson-files) below). In each step, after it counts the notes,
the steward goes through each `proposed` lesson that is not in a theme of the
batch. For each, its report has one line: the ID, the `First` date, `notes`, the
step where it expires, and one word: `wait`, `merge into <ID>` (it states the
same mistake as that lesson) or `retire` (its mistake is fixed or no longer
applies, with the evidence). A merge and a retirement are proposals for the
batch. The report also shows the count of lessons for each status and the oldest
`proposed` lesson that waits, both from the lesson index.

**Done and reopened.** The steward counts a run for each `adopted` and
`backported` lesson that a task used, as for a lesson in `trial`: 1 to `runs`,
and 1 to `helped` when no note of the run says `broken`. It also keeps the
`streak` part of the `Tally`: 1 more for each counted run with no break, and 0
after a break. It keeps no `streak` for a lesson that waits on a code fix
(above). A counted run with no note adds no `Recent` line for these two
statuses. A `streak` starts at 0 when the task of the governance rules lands,
and runs from before do not count (owner decisions GV-2 and GV-10, 2026-12-21).
A counted run is the same for these two statuses as for a lesson in `trial`: a
task that used the rule, found by the note or by the check of the archive. When the
`streak` of a lesson is 3, the steward proposes `done` in the batch
([section 8.3](#83-the-batch-of-the-owner)). After the approval of the owner, it
moves the file to the folder of the status `done`, sets `Status` to `done`, and
writes the decision in `Decided` with the status before it (`done, was adopted`
or `done, was backported`). A `done` lesson keeps its `Home` and its tally, and
the steward counts no more runs for it. A note that tags a `done` lesson
`broken`, or a slip of its rule that the steward finds in an archive, reopens it.
A change of its item that makes it wait on a code fix reopens it too (the paragraph "When the
item of a lesson merges or changes").
This is a record, with no approval: the steward moves the file back to the live
folder and sets `Status` to the status that the `Decided` line names, with
`streak 0`, the same `Home` and the other numbers. A lesson that waits on a code
fix (above) gets no `streak` part, so it is reopened with none. So a prompt that names an
`adopted` lesson stays valid when the lesson is reopened. The steward counts runs
for it again from 0.

**New notes.** A note of a mistake that no lesson covers gets no file of its own
at first (owner decision, 2026-12-20). It stays in a list in the report of the
steward, with its date, task, member, place and mistake. Each report takes over
the list of the last one. The second note of the same mistake makes the lesson
file, also when it comes from the same task or describes the same slip. The file
counts both notes.

**Tally.** A run is one task. It counts for a lesson when the task used the
lesson: for example, a task with a fix cycle for the rule "stop on the same
kind". A task that did not use it does not count (owner decision,
2026-12-12). `runs` counts the counted runs, `broken` the breaks of the rule
in them, `helped` the counted runs with no break, and `notes` the notes about
the lesson.

A note that tags the lesson ([section 5](#5-process-notes-of-each-persona))
shows use. A task can also use a rule and write no note, so for each lesson
in `trial`, `adopted` or `backported` the steward also checks the archive
(owner decision, 2026-12-16). For each counted run, the steward adds:

- 1 to `runs`;
- the number of each `broken` tag to `broken`, and to the member part when
  the line has one. Each tag counts, also when two members tag one slip (owner
  decision, 2026-12-19);
- 1 to `helped` when no note of the run says `broken`.

Each note adds 1 to `notes`, also a note with `broken 3`. A note with the tag
`new` that a lesson covers, and that gets no correction, adds 1 to `notes` and
nothing else. A tag of a merged lesson counts for the lesson that its `Home`
names, or for the last one when that lesson is merged too.

The notes of a task for one lesson add one `Recent` line. For a lesson in
`trial`, a counted run with no note adds the line "`<task id>`: used, no note",
and a run that did not use it adds the line "`<task id>`: not used" and changes
no number of the tally. So the `Recent` lines of a lesson in `trial` show each
run, with two exceptions that add no "not used" line: a task of the steward
alone, and a task that ran on a build without the text of the trial (`log.md`
names the build). A note of such a task still counts.

A file with no `notes` part gets it when the steward next changes its `Tally`.
The part starts with the number of `Recent` lines that tell a note, and the new
notes are added. A "not used" line and a "used, no note" line tell none. Lines
that were dropped are not counted, so the start can be too low.

**Merges.** The lesson that stays takes over the tally of the merged lesson
(owner decision, 2026-12-20):

- `broken` and `notes` are the sums. The member part is the sum too. When a
  lesson has breaks and no member part, the result has no member part.
- `runs` counts a task that both lessons counted as one run. The `Recent` lines
  name the tasks, and git has the lines that were dropped. A run whose task no
  line names counts as a run of its own.
- `helped` counts the runs of the result with no break in either lesson.
- The `Recent` lines of both join, with one line for each task, and the newest
  10 stay.

The merged lesson keeps its own `Tally`. When the lesson that stays is merged
later, its tally already has these numbers, and they are not added again.

**Expiry.** A `proposed` lesson expires when six landed tasks in a row after
its newest note bring no note of its mistake (owner decision, 2026-12-20). It
becomes `retired`, with `Home: expired`. A single note leaves the list of the
report by the same rule. An improve step does not count as a landed task, and
neither does a task in which the steward only counted notes (owner decision,
2026-12-20). The steward counts the notes of a step before it looks for
expiries, so a note in the sixth task starts the count again. A lesson does not
expire while an owner decision in its `Decided` line holds it. A decision holds
a lesson only when it says so and names when the hold ends.

When a mistake comes back after its lesson retired, and the lesson was not
merged, the steward sets the lesson to `proposed` again, with its old tally and
`Home: none`, and moves its file back to the live folder. A single note that
left the list starts again as a single note.

**Writers.** A writer other than the process steward adds a new lesson file,
on any branch, only for a second note of the same mistake, or when an owner
decision asks for it. Only the steward changes a file that exists, and moves
it, because two branches that change one `Tally` line conflict. A writer that
adds a lesson file runs `make index`
([backlog design, section 6](60-backlog-and-indexes.md#6-the-generated-indexes)).

**Prompts.** A persona or fragment of the project names the lesson of its rule
as "Trial `I-<n>`", or as "Lesson `I-<n>`" when the lesson is `adopted` or
`done`, or with the new ID form in the same way. A test
(`internal/resolve/lessonrefs_test.go`) fails when such a file names a lesson
that has no file in any of the three folders, or whose status is not `trial`,
`adopted`, `done` or `core candidate`, so a retired or a `planned` rule cannot
stay in a prompt. A second test (`internal/resolve/lessons_test.go`) checks the
format of each file, and that each `Tally` has `helped` at most `runs` and
`broken` at least `runs - helped`, because a run with a break has at least one.
It also checks that a `streak` is at most `helped`, that the `Decided` line of a
`done` lesson names its former status (`done, was adopted` or `done, was
backported`), and that `merged into <ID>` names a lesson, not itself, with no
cycle. The
[backlog design](60-backlog-and-indexes.md#7-the-checks) lists the other checks
of the lesson files.

### 8.1 Routing

The steward sets the destination of each proposal:

- **`core`, as a backlog item at once:** a defect or a missing feature of
  the framework, for example the auto mode gap of the allow rules, or the
  `hc` path between members. It does not need a trial in the project
  layer, and often a project file cannot fix it. The lesson is `planned`.
- **`project`, as a trial:** a rule of the process, a persona text, a
  fragment or a template. This includes a rule that could help each user
  of agent-team: it starts as a trial here, and it can reach the core only
  by a backport (section 8.2). A project change that needs a task of its own,
  such as a script, is a backlog item, and the lesson is `planned`.
- **`unsure`:** the steward asks the user.

### 8.2 Backports

1. A lesson in `trial` has at least two counted runs in its
   [tally](#8-the-lesson-files), on builds that have the text of the trial.
2. The steward recommends a backport, with the measures.
3. The user decides. A backport needs the decision of the user, also when
   the measures are good.
4. The steward adds a backlog item
   ([section 6.4](#64-the-backlog-in-the-work-of-the-team)), "Backport
   `I-<number>`: …" (or with the new ID form) with `Kind` `process` and `Target`
   `improve`, and sets the lesson to `core candidate`. The target `improve` means
   that the next improve step places the item in a task
   ([backlog design, section 3.3](60-backlog-and-indexes.md#33-the-values)), because
   a backport is a normal task (section 9).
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
   notes show whether the core version works.
8. The steward sets the lesson to `backported`, and names the commit in
   `Home`.
9. The trial mechanism never moves to the core (owner direction of
   2026-12-17). It stays in this repository: trial rules in the patches of
   `.agent-team/`, the lesson files and their status, `Home` and counted
   runs, lesson IDs (`I-<n>`, `L-<yyyymmdd>-<hex>`) in the text of a rule,
   trial limits, and the improve step of the steward with its counting. A
   backport moves only the decided content of a rule into the core, written
   with no trial word, no lesson word or ID, and no `.agent-team/` path. An
   ADR or a backlog item of this repository may cite the source lessons;
   the text of `library/` may not. The deny list of
   `TestCoreLibraryIsGeneral` has a term for each of these words. The
   steward, the lead (in each backport brief and review) and each member
   that changes `library/` follow this item.
10. A backport moves whole protocols, not personas. A rule of a contract
    between members goes into the section of its role in the protocol of that
    contract
    ([configuration generator, section 7.9](../20-config-generator.md#79-protocols)),
    and the rules that the other side needs move in the same change.

A worked split, from the second dogfood run. The project text of the review
rules said "the ADRs", "the status line, the index and the package map",
and "the Go standard library". The check of the 184 lines that the run added
to `library/` (run record `2026-12-15-review-rules-backport`, section 4.2, at
commit `0ce57291`) split each one:

| Project text | General part, moved to the core | Project part, stays in the project |
|---|---|---|
| "the ADRs" | "design records (for example ADRs)" | The fact that this repository keeps ADRs in `docs/90-decisions/` (`CLAUDE.md`, `.claude/rules/docs.md`) |
| "the status line, the index and the package map" | "each index and overview of the docs" | The status line and the package map of this repository (`CLAUDE.md`, `.claude/rules/docs.md`) |
| "the Go standard library", as the code to read | "the code of a library that the change calls" | None. The example named one language. A Go project says it in its own rules (`.claude/rules/go-code.md`) |

The check kept "package" as a unit of code of most languages.

A backport can move only part of a lesson. Run 2 moved the rubric of `I-2`
and kept its review round protocol in the project (owner decision D15 of the
second dogfood run,
[ADR 0018](../90-decisions/0018-review-rules-in-core.md)). Record a partial
backport in three places:

- `Home` names the part that moved (`core: <file>`) and the part that stays
  (`project: <file>`).
- `Measure` says why that part stays and when it moves, for example the lead
  rules that it needs.
- A backlog item holds the part that stays, with its trigger. A part that
  item 9 keeps never moves, so no backlog item holds it, and the `Measure`
  of the lesson says so.

The status follows the part that moved. The backlog item, not the status,
keeps the project part from being forgotten.

### 8.3 The batch of the owner

The owner approves only changes of status: start a trial, make a rule, move
to the core, plan a change for a task or a backlog item, mark a lesson `done`, or
retire. It also approves the changes of the backlog items that need its approval
([section 9](#9-approvals-and-the-light-check)) and the changes of the attack
list ([section 13.6](#136-the-plan-review)). A record needs no approval
([section 9](#9-approvals-and-the-light-check)).

- The improve step lists at most 5 new changes (R34) and the lessons whose
  status would change. The lessons that would become `done`, the items for the
  owner of section 6.4 (the P0 and P1 items with no schedule, the decision items,
  the changes that need approval) and the P3 items that expire are not new
  changes of the process, so they are not in the limit of 5, and each kind is
  one question of the batch. A change is counted by its theme (owner decision,
  2026-12-20): the steward groups the lessons into themes first, and each change
  names every lesson that it closes. "Continue the trial" is the default and
  needs no decision. When more than 5 themes need a change, the steward ranks
  them, and the rest wait for the next step.
- The batch goes to the user in dialogs of at most 4 questions. The status
  changes that a rule asks for, such as the expiries, are in this limit. One
  question can hold all changes of one rule.
- Themes are ranked by the `notes` of their lessons together, and then by the
  number of members that hit the mistake. A tie goes to the mistake that
  stopped the owner.
- A trial retires after two counted runs with no effect, the same number as a
  backport, on builds that have its text. The improve step compares its
  `Measure` over the counted runs. A trial that conflicts with an owner decision
  retires at once.
- A trial that no run used in three runs in a row, so its three newest
  `Recent` lines are "not used" lines, gets a proposal in the batch: `adopted`
  when its rule stays in the prompts and the owner wants it kept, or `retired`.
  There is no status "parked": a lesson that no run uses is either a rule of the
  project or a rule that is not needed (rider B-096 of the governance task, owner
  decisions GV-12 and GV-13, 2026-12-21).
- A `proposed` lesson leaves by its [expiry](#8-the-lesson-files), or by a
  merge or a retirement that the owner approved after the triage of section 8,
  never for its rank.

## 9. Approvals and the light check

- The steward changes no persona, fragment, protocol or team in `.agent-team/`, no
  question of the attack list, no backlog item (except the records below) and no
  `Status` or `Home` of a lesson before the user approves the item. The one exception is a record. The steward
  writes these records with no approval, before the decisions
  ([section 6.2](#62-what-it-does)):
  - a `Recent` line;
  - a change of a tally, also the start of a `notes` part from the `Recent`
    lines, and the `streak` part;
  - a recommendation in a `Measure` line;
  - a new lesson file with the status `proposed`;
  - a retired lesson that is `proposed` again with `Home: none`, and a `done`
    lesson that is reopened to its status before `done` with `streak 0` (with no
    `streak` part when it waits on a code fix), because its mistake came back or because it waits on a code fix again ([section 8](#8-the-lesson-files)),
    with the move of its file;
  - a new backlog item, and, for an item that has `P2` or `P3`, its sort into
    `P2` or `P3` and a change of its kind (not to `decision`) or target
    ([section 6.4](#64-the-backlog-in-the-work-of-the-team));
  - a new source of an item, also of one that has `P0` or `P1`: a change of its
    `Source` and `Seen`;
  - the close of a P3 item that expired after the owner saw it in the list of the
    step before;
  - the two indexes, which `make index` writes.

  Each other change of a backlog item by the steward needs the approval of the
  owner, for example an item set to `P0`, `P1` or `decision`, a change of an item
  that has `P0` or `P1`, and the close of an item as `merged` or `obsolete`. A
  `done` item is closed by the task that did the work.
- The lead checks a branch of the steward with the light check when it
  changes only Markdown and YAML files of `.agent-team/`, the item files of
  `docs/80-development/backlog/` and the backlog index
  `docs/80-development/40-backlog.md`. When a brief lets the steward change
  another file (section 6.2),
  the branch gets review rounds and a verdict, as another task does, and
  not the light check. The lead lands a branch of the light check only
  when each item is true. It checks item 1 first, and runs no command of
  item 4 on the branch before item 1 is true:
  1. The diff touches only those paths, and the page of a line that item 2
     allows.
  2. Each change of a persona, fragment, protocol, team, attack list, backlog item,
     `Status` or `Home` is a record, or matches an item that the user approved, as the
     round brief that brought the decisions names it. The diff may also change
     a status or progress line that an approved decision makes stale, when the
     user approved the exact line.
  3. Each code name and path in the changed text exists.
  4. The [commit check](10-static-analysis.md#9-commit-check) passes on
     the checked commit. It runs `make test` on each light check
     (lesson `I-25`). Item 1 sees only the committed diff, so the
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
  6. Each new `Recent` line and each change of a tally matches a note or a slip
     in a file of the archive, an entry of the trial check in the report of the
     steward (section 6.2), or a merge that the user approved. The start of a
     `notes` part is also right when its number is the count that
     [section 8](#8-the-lesson-files) gives.
  7. `sh '<scratch>/scripts/check-closes.sh' origin/main '<task folder>/<brief>'`
     exits 0, run at the root of the worktree, with the copy of the script that
     item 4 puts in `<scratch>`. The brief is the file that
     [section 6.4](#64-the-backlog-in-the-work-of-the-team) names in "What a task
     closes". A branch that closes no item has the line `Closes: none`.

  No review round and no verdict. The same light check applies to other
  changes of only docs or backlog items, when the user says so. The light
  check replaces the verdict that the landing check of the core protocol `review-round` asks for
  ([configuration generator design, section
  7.9](../20-config-generator.md#79-protocols)), so no review and no verdict needs
  to name the tip.
  Before the push, the lead must still check that `git rev-parse task/<task id>`
  prints the commit that the lead checked. If it does not, the lead must do
  the light check again on the new tip.
- A backport is not a change of the steward. It is a normal task.

## 10. The hand-off

`.agent-team/feedback/handoff.md` holds the current state of the work, and
only that: what landed, with the commit ids; the build commit that the team
ran on; the open queue, with the IDs of backlog items and lessons; the
decisions that wait for the user; and the open probes. Each run overwrites it
(R33), and git keeps the old versions. No hand-off history is kept in the
folder.

In a team run, the lead gives the text, and the writer of the branch commits it,
one time at the end of the run, until the orchestrator writes it
([orchestrator design](../40-orchestrator.md#64-the-hand-off-r33)). The lead
reads it at the start of a run with `git fetch`, then
`git show origin/main:.agent-team/feedback/handoff.md` (lead rule 14),
because the main checkout is never fast-forwarded.

## 11. Relation to S2

Until S2, the lead starts the improve step, hands the brief to the steward and
brings its batch to the user. After S2, the orchestrator does these three jobs
and writes the hand-off ([orchestrator
design](../40-orchestrator.md#54-the-run-end-and-the-improve-phase)).

## 12. Left to the builder

- The exact text of each persona and of `fragments/process-notes.md`.

## 13. The rules of a task

The owner decided the rules of sections 13.1 to 13.7 on 2026-12-21 and 2026-12-22
(GV-15, GV-16, GV-17, GV-18), and the rule of section 13.8 on 2026-12-28. Each
part names the [lesson](#8-the-lesson-files) of its rule, and the lesson file has
the status of the rule. This section is the one home of each
rule, except where a part names a core text, as sections 13.3 to 13.6 do. The
core then has the rule, and the part has only what this repository adds. A prompt
points to a part of this section and does not restate it (lesson
`L-20261222-42cd50`). The same holds for a rule that a later change writes: it has
one home, and a prompt points to it.
[ADR 0046](../90-decisions/0046-rules-of-a-task.md) records the choice.

### 13.1 One deliverable

**Who and when:** the lead, at the start of a task and when the task would grow.
**Lesson:** `L-20261222-1dfef5`.

Each task has one deliverable. A rider, which is other work that comes up,
becomes its own next task. A task that grows past one deliverable is split, not
widened.

### 13.2 The self-check of a plan

**Who and when:** the writer of a plan, before any review of the plan.
**Lesson:** `L-20261222-391d23`.

The plan passes a self-check before any review, and the self-check is a
checklist and not a script (GV-16):

- each rule has one home;
- each task has a criterion and a test that fails first;
- each count is computed, not typed;
- each changed file and its dependents are listed.

The writer gives the result as the section `## Self-check` of the plan, with the
evidence of each item. The reviewer gets the self-check with the plan and reads
it. A design file is a plan: its writer adds the section `## Self-check` after
its fields.

### 13.3 P2 findings

**Who and when:** the lead, at the verdict and after it.
**Lesson:** `L-20261222-8dc3c8`.

The rule for P2 findings is in the role `lead` of the core protocol
`review-round` (`library/protocols/review-round.md`, "P2 findings" and "Landing
check"). This section has only the parts of this repository.

The proposed follow-up task of a deferred finding is a backlog item. This holds
also for a problem that only a report or the lead found: it gets a row and a
rank in `findings.md` as the core protocol says, and an item when the lead
defers it. The lead defers a P2 finding as a lead ruling, and gives the owner
the list of the P2 findings at the verdict, with the list of its rulings
(section 13.5). Rule 15 of the lead says which fix goes to a task of its own
(lesson `I-18`).

A backlog item that comes up after the `merge` verdict of the whole task branch,
such as the item of a P2 finding of that verdict, does not go on the task
branch, because a commit there would need a new verdict. It goes in the first
commit of the next task of the same run. When no next task starts in the run, it
goes in a backlog-only task before the run ends. Until then a row in
`findings.md` holds it, and the lead adds that row also for a gap that is no
finding. Each earlier item of a task goes on the task branch.

### 13.4 The top risks of a task

**Who and when:** the lead at the start of a task, and the first reviewer.
**Lesson:** `L-20261222-547345`.

The rule is in the core protocol `task-design` (`library/protocols/task-design.md`).
This repository adds nothing to it.

### 13.5 Owner decisions

**Who and when:** the lead, from before the design to the verdict.
**Lesson:** `L-20261222-70fa32`.

The rule is in the core protocol `task-design` (`library/protocols/task-design.md`,
"Edge cases, risks and questions" and "Questions after the batch"). This section
has only the parts of this repository.

The line "Find the open questions. Ask the owner. Do not choose for the owner." of
section 1 of `.claude/rules/quality.md` asks for the one batch. An open question
that comes up after the batch, also before the code of a plan task or of a fix, is
for the lead to decide, but a question about a design goes to its architect (core
protocol `design-file`).

These are inputs that only the user can give: a missing access, and a probe that
members may not run. An approval of the owner that a file of `.claude/rules/` asks
for while the code is written is a rule that tells the lead to ask, but the approval
to defer a P2 finding is not one (section 13.3). A significant difference from what
the design decides is a change of the scope. A plan step that is not done is in the
list of the lead rulings with its reason, and the go of the owner to land approves
it, but when the step changes the scope of the task, for example because a
`DONE WHEN` item of the task is not met, the lead asks the owner at once.

### 13.6 The plan review

**Who and when:** the lead, after the self-check of the plan and before any code.
**Lesson:** `L-20261222-8105ce`.

The rule is in the core protocol `task-design` (`library/protocols/task-design.md`,
"Plan review"), and the questions are in the core fragment `plan-questions`. This
section has only the parts of this repository.

The lead starts the plan review only after the self-check of the plan (section
13.2), and trial `I-76` says how it restarts the adversarial reviewer. After the
questions of the core, the adversarial reviewer asks those of
`.agent-team/feedback/plan-attack-list.md`, which it reads in its worktree.
Bookkeeping stays in the self-check and with the ordinary reviewer. An improve step
has no plan, unless the lead asks for a design for it: the lead judges each
improve step and writes the reason in `log.md` (owner decision, 2027-01-01). A
backlog-only task and a light check have no plan, so they have no plan review.

The attack list grows only from a finding that escaped a plan review, and the
improve step prunes a question that has stopped catching anything. The process
steward proposes each change of the list in the batch and makes it after the user
approves it. A change of a question of the core is a change of the core.

### 13.7 Two tasks at one time

**Who and when:** the lead, before it starts a second task and until both land.
**Lesson:** `L-20261222-7b19cd`.

One lead may run two tasks at the same time when their files do not overlap. Each
task has its own worktree, task folder, status file, log, findings and reviewer
slot (`reviewer` and `reviewer-2`; a fresh adversarial reviewer for each
verdict). The team has one adversarial reviewer, so the plan reviews and verdicts
of the two tasks run one at a time. The team has one architect, which both tasks
share. When it goes from one task to the other, it gets a new process, which goes
on from the files of that task.

Before the lead starts the second task, it lists in `log.md` the files that each
task will change and confirms that the two lists do not overlap, except for small
shared lines that the second one to land rebases. Examples of small shared lines
are the two generated indexes, a row that each task adds to an index page, and a
count in a test. If the second task cannot rebase such a line without a decision
on its content, the files overlap. If the lists start to overlap after the second
task started, one of the two tasks waits until the other lands.

Landing stays one at a time, fast-forward only: the second task rebases on the
first and runs its checks again before its verdict. Owner dialogs name their
task.

### 13.8 The briefs of the lead

**Who and when:** the lead, when it writes a brief, and the member that runs the
probe or the test.
**Lesson:** `L-20261228-a72440`.

A probe or a test that gives generated text to a shell runs in
`scripts/bounded.sh`, and the brief gives the three limits. A call that can do harm
is only read, with `bash -n`. A recorder on the `PATH` is no protection.
[Section 14 of the static analysis page](10-static-analysis.md#14-message-check-same-kind-search-and-limits)
describes the script.
