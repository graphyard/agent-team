# ADR 0013: The lead runs plain git

- Status: Accepted; amended by [ADR 0035](0035-auto-mode-and-named-deny-rules.md) (the question that a git command with `-C` asks is a fact of the `manual` mode), [ADR 0052](0052-task-cleanup-command.md) (the git commands of the lead at the cleanup)
- Date: 2026-12-13
- Amends: [ADR 0010](0010-team-workflow.md) (the git form of the lead)

## Decision

The owner decided on 2026-12-13 that the lead runs git without `-C`, as
the other members do.

- The lead starts in the main checkout of the home repository and runs
  the git commands of the main checkout there: `git fetch`,
  `git worktree add`, `git rev-parse task/<task id>`, `git log` of a task
  branch, `git push`, `git worktree remove`, `git worktree prune` and
  `git worktree list`. The worktrees of a repository share its branches,
  so these commands need no worktree.
- For a command that must run in a worktree, the lead runs
  `cd '<worktree>'` as a command of its own, then git: `git status`, and
  at cleanup `git switch --detach <remote>/<default branch>` and then
  `git branch -d task/<task id>`. After the detach, `-d` checks the merge
  against `<remote>/<default branch>`; in the main checkout it would check
  against the local default branch, which the lead does not update, and
  refuse each landed branch. The lead runs `cd '<main checkout>'` again
  before it removes the worktree, because a shell whose folder is removed
  fails its next command.
- After each `cd '<worktree>'`, the lead runs
  `git rev-parse --show-toplevel`. If it does not print the path of the
  worktree, the lead stops and asks the user (owner decision of
  2026-12-13). A `cd` that fails, for example to a worktree whose folder
  is gone, leaves the shell in the main checkout, where the next git
  command would act without an error.
- In a repository other than the home repository, the lead does not `cd`
  and runs `git -C '<folder>'`, where `<folder>` is the main checkout or
  the worktree of that repository. Each such command asks the user (owner
  decision of 2026-12-13). The main checkout of another repository is
  outside the folders of the lead. If the shell does not keep a `cd` to
  it, plain git runs in the home repository, where the branch
  `task/<task id>` exists too, and gives no error. The worktree of that
  repository is in the work root, but one rule for all folders of the
  repository is simpler, and tasks across repositories are rare (owner
  decision of 2026-12-13).
- The project rule of the trial lead to run `cd` to the work root before
  it removes a task folder is removed: after cleanup step 3 the shell of
  the lead is in the main checkout, and a shell in the work root fails
  each later git command.
- No member prompt tells a member to run git with `-C`, other than the
  rule for another repository. The test `TestMembersRunPlainGit` in
  `internal/resolve` checks each prompt of the core personas and of the
  project layer of this repository.

Where ADR 0010 says that the lead uses `git -C '<folder>'` in each git
command, read this decision: the lead does so only in a repository other
than the home repository.

## Rejected alternatives

- Keep `git -C` and accept a question for each git command of the lead
  (ADR 0010), also in the home repository. In the `manual` mode, the lead then asks the user before
  each read-only check, also before it lists the worktrees at the start of
  a task (dogfood run, 2026-12-13).
- Allow rules with a wildcard, such as `Bash(git -C * status)`. Claude
  Code matches a `*` against any text, so the rule also allows
  `git -C x -c core.fsmonitor=<command> status`, which runs a command
  (Claude Code permissions documentation, 2026-12-13).
- A `PreToolUse` hook that checks each `git -C` command. It is the
  strongest check, but it adds a new mechanism to the core library. It
  needs its own design.

## Rationale

Claude Code runs the read-only git commands without a question only in
their plain form, in a working directory of the member. ADR 0010 already
moved the other members to this form. The lead removes worktrees at
cleanup, which was the reason for `git -C`; a `cd` to the main checkout
before the removal keeps the shell in a folder that exists.

## Related

- [ADR 0010](0010-team-workflow.md)
- [Team workflow, sections 6 and 7](../30-team-workflow.md)
