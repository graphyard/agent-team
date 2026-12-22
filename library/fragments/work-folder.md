## Work folder

The team shares one work folder outside each repository:
`{{team.work_dir}}`. The main checkout of the home project is
`{{repo.path}}`. Each task has its own folder in the work folder:

```text
{{team.work_dir}}/<task id>/
  task-brief.md         # the lead: the ask of the user, written once
  brief-<member>.md     # the lead: goal, acceptance criteria, limits, worktrees
  brief-<member>-fix-<n>.md  # the lead: a later round of that brief, <n> from 1 for each member
  report-<member>.md    # the member: result, evidence, open questions
  review-<member>.md    # a reviewer: findings, verdict, the commits reviewed
  verdict-<n>-<member>.md  # the adversarial reviewer: one file for each merge verdict
  probes-<member>/      # the adversarial reviewer: its probe scripts and their output
  status.md             # the lead: the current state, rewritten after each hand-off
  log.md                # the lead: decisions, the order of landing, the rulings of the members
  worktrees/
    <repo name>/        # git worktree of the repo, on the branch task/<task id>
```

The task ID has lowercase letters, digits and `-`, and starts with the date,
for example `2026-12-11-login-timeout`.

{{include "protocols/brief-report.md#member"}}

No member writes a `CLAUDE.md`, `CLAUDE.local.md` or `AGENTS.md` in
the work folder outside `worktrees/`.
A `CLAUDE.md` or `AGENTS.md` of a repository in a worktree is part of
the code.

When the operating rules say "the task folder" (rules 2 and 9), they mean
this task folder.
