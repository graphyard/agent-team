# Workflow rules

These rules apply to all work in the repository.

## When to write an ADR

Write an ADR in `docs/90-decisions/` for each significant change. A change is
significant if it does one of these things:

- It changes a format that users write or read. Examples are the persona,
  team, capability and library formats, the project files, and the lock file.
- It changes a generated output: the session folder, `manifest.json`, the
  herdr config and templates, or the Claude settings and launch command.
- It changes the flags that agent-team passes to Claude, or the isolation
  from the personal setup of the user.
- It adds, removes, or changes a command or a flag of the `agent-team` CLI.
- It changes behavior that the docs promise. Examples are the merge rules,
  the library resolution, and reproducible output.
- It adds a module or a dependency, or it changes a hard rule.
- It chooses one option over others, with lasting results. Examples are a
  performance or compatibility trade-off, and a choice of algorithm.
- It goes against an accepted ADR.

A bug fix, a refactor that keeps the behavior, a test, or a change of docs wording
does not need an ADR.

## Superpowers skills

- Put each design from `superpowers:brainstorming` in the numbered `docs/`
  section that it belongs to. Do not use `docs/superpowers/specs/`.
- Put each implementation plan from `superpowers:writing-plans` in
  `docs/80-development/plans/`. Name the file `YYYY-MM-DD-<topic>-plan.md`.
- Write each report from a plan execution next to its plan. Name the file
  `YYYY-MM-DD-<topic>-report.md`. Reports are git-ignored. Never commit a
  report.
- Each slice in the roadmap gets its own plan, or a design file (the bullet
  below). Write it when the slice starts.
- In a team run with an architect, the design file of the task is its plan (the
  core protocol `design-file`): write no file in `docs/80-development/plans/`,
  also for a slice of the roadmap. Older plans stay. The developer moves what
  lasts into `docs/` in the commit of the code.

## Worktrees

- Create each git worktree in `.worktrees/` at the root of the repository, for
  example `.worktrees/config-generator`.
- Do not create worktrees in other locations.
- Do not use the `isolation: worktree` option of the Agent tool. It creates
  worktrees in `.claude/worktrees/`. Instead, create the worktree with
  `git worktree add .worktrees/<name> -b <branch>`, then give the subagent that
  path as its working directory.
- `.worktrees/` is in `.gitignore`. Do not commit its contents.
- Remove a worktree with `git worktree remove` when its work is merged.
- The worktrees of a team task are in the team work folder (see
  `docs/30-team-workflow.md`). The `.worktrees/` rule is for work outside a
  team run.

## Version control

- After each code change, run `/simplify` before you commit.
- Apply the fixes from `/simplify`, then run the checks again.
- Do not commit or push unless the user asks.
- Keep the history of `main` linear. Bring a branch in with a rebase and a
  fast-forward. Do not create merge commits.
- Write commit messages and PR descriptions as the work of the developer.
