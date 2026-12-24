## Work folder

The team shares one work folder outside each repository:
`{{team.work_dir}}`. The main checkout of the home project is
`{{repo.path}}`. Each task has its own folder in the work folder:

```text
{{team.work_dir}}/<task id>/
  task-brief.md         # the lead: the ask of the user, written once
  status.md             # the lead: the current state, rewritten after each hand-off
  log.md                # the lead: decisions, the order of landing, the rulings of the members
  findings.md           # the lead: each finding of the task with its state, from the first finding on
  briefs/
    brief-<member>.md   # the lead: goal, acceptance criteria, limits, worktrees
    brief-<member>-fix-<n>.md  # the lead: a later round of that brief, <n> from 1 for each member
  outputs/
    report-<member>.md  # the member: result, evidence, open questions
    review-<member>.md  # a reviewer: findings, verdict, the commits reviewed
    verdict-<n>-<member>.md  # the adversarial reviewer: one file for each merge verdict
    data-<member>/      # each other member: its scripts, data and long material
    probes-<member>/    # the adversarial reviewer: its probe scripts, their output and long material
  worktrees/
    <repo name>/        # git worktree of the repo, on the branch task/<task id>
```

The task ID has lowercase letters, digits and `-`, and starts with the date,
for example `2026-12-11-login-timeout`.

The lead makes `briefs/` and `outputs/` when it makes the task folder.
`agent-team task check` and a field of a brief name a task file without
its folder: the folder follows from the name.

A run of the team keeps its `status.md` and its `log.md` in a folder of
its own in the work folder, for example `<date>-run-<name>/`. That folder
is not a task folder. The folder `archive/` is not a task folder either. It
keeps a copy of each file of a finished task, without its worktrees.

{{include "protocols/brief-report.md#member"}}

To use a probe script of another member, read it. Copy it into your own
folder in `outputs/` or into a scratch folder outside the work folder,
and run the copy. Never write in the folder of another member. Your own
folder also holds your long material. A clone of a repository goes in a
scratch folder outside the work folder only, not in a folder of the
task.

No member writes a `CLAUDE.md`, `CLAUDE.local.md` or `AGENTS.md` in
the work folder outside `worktrees/`.
A `CLAUDE.md` or `AGENTS.md` of a repository in a worktree is part of
the code.

When the operating rules say "the task folder" (rules 2 and 9), they mean
this task folder.
