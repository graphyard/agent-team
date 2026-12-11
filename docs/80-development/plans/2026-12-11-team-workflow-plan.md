# Team workflow Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The lead delegates and does not code; members share a work folder
outside the repos, with one git worktree per repo of each task, a shared git
workflow, code search per worktree and a cleanup step.

**Architecture:** A new variable `team.work_dir` (resolve) names the work
root. The launch script creates it and Claude reaches it through `add_dirs`.
The rest is library content: two new fragments, changes to `codegraph.md`
and `claude-coding.md`, and new tool lists and prompts for `lead` and
`reviewer`.

**Tech Stack:** Go 1.27, the core library YAML and Markdown, golden session
tests.

**Spec:** [Team workflow](../../30-team-workflow.md), approved 2026-12-11.
Related design: [configuration generator](../../20-config-generator.md)
sections 7.2, 7.3, 7.5, 9.1, 9.2.

## Global Constraints

- Work root: `<data home>/agent-team/work/<home id>/<team name>/`.
  `<data home>` is `$XDG_DATA_HOME`, or `~/.local/share` when it is not set.
- `<home id>`: the base name of the home project root, `-`, then the first
  8 hex digits of the SHA-256 of the absolute path of the home project root.
- The build does not create the work root; the launch script does
  (`mkdir -p`) before `exec claude`.
- `lead` and `reviewer` allow `Write` and `Edit` only on
  `{{team.work_dir}}/*/*.md`; a file under `worktrees/` is not covered.
- `lead`: allow `Read`, `Grep`, `Glob`, `Skill` plus the two rules; deny
  `Agent`. `reviewer`: the `claude` lists plus the two rules.
- `base` sets `add_dirs: ["{{team.work_dir}}"]`.
- Task folder files: `brief-<member>.md`, `report-<member>.md`,
  `review.md`, `log.md`, `worktrees/<repo name>/`. Branch:
  `task/<task id>`.
- Never `rm -rf`, never `git stash`, never `codegraph init`, never
  `codegraph unlock`, never `git branch -D` unless the user asks.
- Repo rules: failing test first; `/simplify` before a commit; regenerate
  goldens only with `AGENT_TEAM_UPDATE_GOLDEN=1 go test ./internal/session
  -run TestGolden` and read the diff; docs, ADR and status lines in the same
  commit as the code; commit only when the owner asks.
- The new ADR takes the next free number when it is committed (0009 is
  planned by the build-used-sources plan).

## Review Focus

- A home project root with a space or a quote in its path: the launch
  script line and the `--allowed-tools` value stay one shell word, and
  `mkdir -p` makes the right folder.
- `XDG_DATA_HOME` set to a relative path or to an empty value: the XDG rule
  is to ignore it, so the work root is under `~/.local/share`.
- Two home projects with the same folder name and the same team name get
  two different work roots.
- A persona that sets its own `add_dirs` replaces the work root entry
  (lists replace): `explain` shows the effective list, so the loss is
  visible.
- The glob `*/*.md` matches `brief-developer.md` in a task folder, but not
  `worktrees/repo/README.md` or `worktrees/repo/a/b.md`.

---

### Task 1: Verify the open points of the design

No code. Each result goes into the design page in the same branch, and a
result that changes the design stops the plan for the owner.

**Files:**

- Modify: `docs/30-team-workflow.md` (replace each *to be verified* with
  the result and its source)

- [ ] **Step 1: Claude Code facts.** From the Claude Code docs (use the
  `claude-code-guide` agent or the docs pages), record with a link:
  1. whether a folder given with `--add-dir` needs a trust prompt;
  2. the exact name of the setting or variable that loads `CLAUDE.md` from
     `--add-dir` folders (from memory:
     `CLAUDE_CODE_ADDITIONAL_DIRECTORIES_CLAUDE_MD=1`);
  3. the rule syntax for an absolute path in a `Write`/`Edit` rule (from
     memory: a `//` prefix), whether an `Edit` rule also covers `Write`,
     and whether `*` in a path rule stops at `/`;
  4. whether a deny rule wins over an allow rule.
- [ ] **Step 2: codegraph facts.** In the scratchpad, `git clone` a repo
  that has an index (for example the switchgraph repo; the clone leaves the
  source repo unchanged). Copy the source `.codegraph/` into the clone,
  change one Go function in the clone, run `codegraph sync <clone>`, then
  `codegraph explore` for that function. Record: the sync output, whether
  the search shows the change, and whether `codegraph status` reports a
  complete index. Do not run `codegraph init` or `codegraph unlock`.
- [ ] **Step 3: Server sync.** Find out from `codegraph --help` and the
  codegraph docs whether the MCP server syncs an index by itself when
  files change. Record the answer; if yes, the sync step of section 6.1
  goes away.
- [ ] **Step 4: Rulings.** For each result that differs from the design,
  write the change into the design page, and ask the owner before Task 2
  when the change is not a detail (for example, `--add-dir` needs trust:
  then the work root goes into `trust_paths`, as section 7 of the design
  says).

### Task 2: The variable `team.work_dir`

**Files:**

- Modify: `internal/library/core.go` (new `DataDir`)
- Modify: `internal/resolve/env.go` (`Env.DataDir`, set in `Open` and
  `OpenNoFetch`)
- Modify: `internal/resolve/team.go:274-281` (new value in `vals`; new
  field `Team.WorkRoot`)
- Create: `internal/resolve/workroot.go` (`WorkRoot`)
- Test: `internal/library/core_test.go`, `internal/resolve/workroot_test.go`,
  `internal/resolve/team_test.go`
- Modify: test helpers that call `resolve.NewEnv` (6 sites) to set
  `DataDir` to a test folder
- Docs: `docs/20-config-generator.md` section 7.5 (the variable list) and
  section 7.2 (the work root is outside the project)

**Interfaces:**

- Produces: `func library.DataDir() (string, error)`: the user data folder
  plus `agent-team`. It reads `XDG_DATA_HOME` and the home folder; no other
  function of the package reads them.
- Produces: `func resolve.WorkRoot(dataDir, root, team string) string`: the
  work root `<dataDir>/work/<home id>/<team>`.
- Produces: `Env.DataDir string`: the agent-team data folder; empty means
  that a persona that uses `{{team.work_dir}}` fails with the error of an
  unknown variable that names `team.work_dir`.
- Produces: `Team.WorkRoot string`: the work root of the team, or empty
  when `Env.DataDir` is empty.
- Names: `WorkRoot`, not `WorkDir`, because `Member.Workdir` already means
  the working folder of a member (`.claude/rules/api-consistency.md`
  section 4).

- [ ] **Step 1: Write the failing tests.**
  - `TestDataDir` (serial, `t.Setenv`): `XDG_DATA_HOME=/x` gives
    `/x/agent-team`; unset, empty and `rel/path` give
    `<home>/.local/share/agent-team`.
  - `TestWorkRoot` (table): root `/a/proj`, team `default` gives
    `<data>/work/proj-<8 hex of sha256("/a/proj")>/default`; `/b/proj` gives
    a different `<home id>`; a root with a space keeps the space.
  - `TestTeamWorkRootVariable`: a persona with
    `add_dirs: ["{{team.work_dir}}"]` and a tool rule
    `Write({{team.work_dir}}/*/*.md)` resolves both to the value of
    `WorkRoot`; `Team.WorkRoot` equals it; with `Env.DataDir == ""` the
    build fails and the error names `team.work_dir`.
- [ ] **Step 2: Run them and see them fail** (`go test ./internal/library
  ./internal/resolve -run 'DataDir|WorkRoot'`): undefined names.
- [ ] **Step 3: Implement** `DataDir`, `WorkRoot`, the `Env` field, the
  value in `vals` (only when `DataDir` is set), `Team.WorkRoot`, and the
  calls in `Open`/`OpenNoFetch` (an error of `DataDir` returns from
  `Open`).
- [ ] **Step 4: Run** `go test ./...`; existing tests pass after their
  helpers set `DataDir`.
- [ ] **Step 5: Docs** for the variable and the work root; `make check`.

### Task 3: The launch script and the Claude settings

**Files:**

- Modify: `internal/session/launch.go` (`launchScript` takes the work
  root), `internal/session/session.go:294`
- Modify: `internal/claude/claude.go:228` (fixed variable from Task 1
  step 1.2)
- Modify, only if Task 1 step 1.1 says trust is needed:
  `internal/session/manifest.go:124` (the work root in `trust_paths`)
- Test: `internal/session/launch_test.go` or `session_test.go`,
  `internal/claude/claude_test.go`
- Goldens: `internal/session/testdata/golden/**`
- Docs: `docs/20-config-generator.md` sections 9.1 (the fixed variable)
  and 9.2 (the `mkdir -p` line)

**Interfaces:**

- Consumes: `Team.WorkRoot` (Task 2).
- Produces: `func launchScript(id, member, workRoot string, out
  *claude.Output) ([]byte, error)`: when `workRoot` is not empty, the line
  `mkdir -p -- <quoted workRoot>` comes after the `unset` line and before
  the first `export`.

- [ ] **Step 1: Write the failing tests.**
  - `TestLaunchMakesWorkRoot`: with workRoot `/d/work/p-1/default` the
    script has `mkdir -p -- '/d/work/p-1/default'` after `unset`; with a
    path that has `'` and a space, `sh -n` accepts the script and the line
    quotes the path as one word; with `""` there is no `mkdir` line.
  - The fixed-variable test of the claude package expects the new
    variable with the value from Task 1, and a capability that sets it
    fails like the other fixed variables.
- [ ] **Step 2: Run and see them fail.**
- [ ] **Step 3: Implement**; pass `team.WorkRoot` from `session.go`.
- [ ] **Step 4: Regenerate the goldens** (the command in Global
  Constraints) after the test helpers replace the work root with a mark
  such as `$WORK`. Read `git diff -- '*testdata*'`: only the `mkdir` line
  and the new variable change.
- [ ] **Step 5: Docs**; `make check`.

### Task 4: The library: fragments, personas and the ADR

**Files:**

- Create: `library/fragments/work-folder.md`,
  `library/fragments/git-workflow.md`
- Modify: `library/fragments/codegraph.md` (the rules of design section
  6.1), `library/fragments/claude-coding.md` (remove step 6),
  `library/personas/base.yaml` (`add_dirs`, two includes after the
  operating rules), `library/personas/lead.yaml`,
  `library/personas/reviewer.yaml`
- Test: `internal/resolve/persona_test.go`, `helpers_test.go`
  (`claudeOf` and the expected prompts), `cmd/agent-team/main_test.go`
  (the embedded file list)
- Goldens: `internal/session/testdata/golden/**`
- Create: `docs/90-decisions/NNNN-team-workflow.md`; modify
  `docs/90-decisions/README.md`, `docs/20-config-generator.md` section 7.3
  (the core personas), `docs/30-team-workflow.md` (status line),
  `docs/95-roadmap.md` (S3 row: the team workflow is in)

**Interfaces:**

- Consumes: `team.work_dir` (Task 2), the Task 1 results (rule syntax,
  server sync).

- [ ] **Step 1: Write the failing tests.**
  - `TestCorePersonaTools` rows: `lead` allow
    `[Edit(<rule path>), Glob, Grep, Read, Skill, Write(<rule path>),
    mcp__codegraph__codegraph_explore]`, deny `[Agent]`; `reviewer` the
    `claude` lists plus the two rules; `developer` unchanged. `<rule path>`
    is `{{team.work_dir}}/*/*.md` in the syntax from Task 1, after the
    variable is filled.
  - `TestBaseAddDirs`: each core member has the work root in `add_dirs`.
  - The prompt tests: `base` includes `work-folder.md` and
    `git-workflow.md` after the operating rules and before the code search
    text; `claude-coding.md` has 5 steps; the lead prompt has the 5 steps
    of design section 7 and says not to write code.
- [ ] **Step 2: Run and see them fail.**
- [ ] **Step 3: Write the fragments and personas** from design sections 6,
  6.1, 6.2 and 7, in plain simple English (`plain-english:simple-english`).
  Each rule of design section 6 is in `git-workflow.md`; cleanup has the 5
  steps of section 6.2 and the check at the start of a task.
- [ ] **Step 4: Regenerate the goldens and read the diff**: new prompt
  text, the `add_dirs` flag, the lead and reviewer tool lists, hashes.
- [ ] **Step 5: ADR and docs.** The ADR records the decisions of design
  section 3 and the Task 1 results. It amends ADR 0007 (the coding workflow
  of the developer loses its git step; the lead and reviewer tool lists) and
  ADR 0008 (the tool lists of `lead` and `reviewer`): status lines and index
  rows as `.claude/rules/docs.md` says. Doc 30 status:
  `Partly implemented (S3).` with `Not yet:` the hand-over of briefs by
  message (S2).
- [ ] **Step 6:** `make check`, `/simplify`, then the independent review of
  `.claude/rules/quality.md` section 4.
