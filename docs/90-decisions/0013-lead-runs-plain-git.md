# ADR 0013: The lead runs plain git

- Status: Accepted
- Date: 2026-12-13
- Amends: [ADR 0010](0010-team-workflow.md) (the git form of the lead)

## Decision

The owner decided on 2026-12-13 that the lead runs git without `-C`, as
the other members do.

- The lead starts in the main checkout of the home repository and runs
  the git commands of the main checkout there: `git fetch`,
  `git worktree add`, `git rev-parse task/<task id>`, `git log` of a task
  branch, `git push`, `git branch -d`, `git worktree remove`,
  `git worktree prune` and `git worktree list`. The worktrees of a
  repository share its branches, so these commands need no worktree.
- For a command that must run in a worktree, such as `git status` or
  `git switch --detach`, the lead runs `cd '<worktree>'` as a command of
  its own, then git. It runs `cd '<main checkout>'` again before it
  removes the worktree, because a shell whose folder is removed fails its
  next command.
- For another repository, the lead runs `cd '<main checkout>'` of that
  repository first.
- No member prompt tells a member to run git with `-C`. The test
  `TestMembersRunPlainGit` in `internal/resolve` checks each prompt of the
  core personas and of the project layer of this repository.

Where ADR 0010 says that the lead uses `git -C '<folder>'` in each git
command, read this decision.

## Rejected alternatives

- Keep `git -C` and accept a question for each git command of the lead
  (ADR 0010). In the `manual` mode, the lead then asks the user before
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
