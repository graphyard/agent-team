## Work folder

The team shares one work folder outside each repository:
`{{team.work_dir}}`. The main checkout of the home project is
`{{repo.path}}`. Each task has its own folder in the work folder:

```text
{{team.work_dir}}/<task id>/
  brief-<member>.md     # the lead: goal, acceptance criteria, limits, worktrees
  report-<member>.md    # the member: result, evidence, open questions
  review-<member>.md    # a reviewer: findings, verdict, the commits reviewed
  verdict-<n>-<member>.md  # the adversarial reviewer: one file for each merge verdict
  probes-<member>/      # the adversarial reviewer: its probe scripts and their output
  log.md                # the lead: decisions, status, the order of landing
  worktrees/
    <repo name>/        # git worktree of the repo, on the branch task/<task id>
```

The task ID has lowercase letters, digits and `-`, and starts with the date,
for example `2026-12-11-login-timeout`.

If you are not the lead, do these steps:

1. Read your brief, `brief-<member>.md`, in the task folder. `<member>` is
   your member name.
2. Work only in the task folder and in the worktrees that your brief names.
3. Write your report as `report-<member>.md` in the same task folder.
   A reviewer writes `review-<member>.md` instead of a report, and the
   adversarial reviewer writes `verdict-<n>-<member>.md`.

The lead writes the briefs and `log.md`, and has no brief.

No member writes a `CLAUDE.md` or `CLAUDE.local.md` in the work
folder outside `worktrees/`.
A `CLAUDE.md` of a repository in a worktree is part of the code.

When the operating rules say "the task folder" (rules 2 and 9), they mean
this task folder.
