# Parallel developers

> **Status:** Designed.

This page describes how several developers work on separable parts of one
task at the same time. It rests on D17, D18, D19, D21 and D22 of the run of
2026-12-12 (`.agent-team/feedback/runs/2026-12-12-agent-team-gitignore.md` at
commit `e80ac81`), and on owner decisions of 2026-12-15. The [team workflow](30-team-workflow.md)
applies until the first trial changes it (section 4).

## 1. Intent

In a core team, one developer writes the code of a task. A larger effort has
parts that share few files. Several developers can then work on these parts
at the same time, and each part can be tested, reviewed and rejected on its
own.

## 2. Goals, non-goals and anti-goals

Goals:

- Several developers change one task at the same time, each on its own part.
- Each part has its own review, and the whole task has one verdict.
- The development lead stays a member that does not write code.
- The branch of a task stays linear.
- A developer cannot change the worktree of another developer with the file
  tools.

Non-goals:

- Developers on two tasks at the same time. This page is about one task.
- The start of the members and their hand-offs. They belong to the
  [orchestrator](40-orchestrator.md).

Anti-goals:

- The development lead merges parts or resolves their conflicts.
- Two developers write in one worktree.
- A merge commit on the branch of a task.

## 3. The design

### 3.1 Vertical slices

The development lead
([orchestrator design, section 5.1](40-orchestrator.md#51-roles)) splits the
task into vertical slices. Each developer owns one slice from end to end:
code, tests and docs (D22).

Some files serve more than one slice, for example a shared function, a docs
page or an ADR. For these files, one of two ways applies (D22):

- A first slice, the foundation slice, runs alone and lands the shared parts
  on `task/<id>`. The other slices start after it.
- The development lead names one owner for each shared file.

Each developer is a member of its own in the team file, for example
`developer` and `developer-2`, both on `core:personas/developer` (D18). A
file that a member writes has the member name in it, so two members on one
persona already write separate files
([ADR 0012](90-decisions/0012-review-files-by-member.md)). No member name
variable and no extra persona is needed.

### 3.2 Branches and worktrees

Each slice has its own worktree and its own branch, `task/<id>--<slice>`,
next to `task/<id>` (D18, and the owner decision of 2026-12-15 on the name).
The lead creates them, as it creates each worktree.

A slice branch cannot be `task/<id>/<slice>`: git refuses to create it while
the branch `task/<id>` exists. With git 2.53.0:

```text
$ git branch task/2026-12-16-x
$ git branch task/2026-12-16-x/slice-a
fatal: cannot lock ref 'refs/heads/task/2026-12-16-x/slice-a': 'refs/heads/task/2026-12-16-x' exists; cannot create 'refs/heads/task/2026-12-16-x/slice-a'
```

`git branch task/2026-12-16-x--slice-a` succeeds.

### 3.3 Reviews

Each slice gets a scoped review round. A scoped review does not count for the
tip of the task branch
([ADR 0012](90-decisions/0012-review-files-by-member.md)). One fresh verdict
judges the merged branch as a whole, and names the tip that it reviewed
(D18).

The findings register of a team that keeps one (`findings.md`) has a column
that names the slice of each finding.

### 3.4 Integration

A developer, not the development lead, integrates the slices onto
`task/<id>` and resolves the conflicts (D21). So the lead stays a member that
does not write code.

The slices join in a straight line. For each slice, in turn:

1. The integrating developer rebases the slice branch onto `task/<id>`.
2. It fast-forwards `task/<id>` to the slice branch (`git merge --ff-only`).

A rebase gives the commits of a slice new IDs. So the review of a slice does
not name the tip, and the whole-branch verdict does.

These facts about git 2.53.0 limit the method. They were probed in a scratch
repository on 2026-12-15, with slice branches that have no upstream:

- From the worktree of `task/<id>`, git refuses to rebase a slice branch that
  the worktree of the slice has checked out
  (`is already used by worktree at`). So the rebase runs in the worktree of
  the slice, or that worktree lets the branch go first, for example with
  `git switch --detach`. After the worktree lets it go, the rebase and the
  fast-forward both run from the worktree of `task/<id>`. This rebase leaves
  that worktree on the slice branch, so switch it back to `task/<id>` before
  the fast-forward.
- `git branch -d` refuses a slice branch that a worktree has checked out.
- From the worktree of `task/<id>`, `git branch -d` deletes a slice branch
  after `task/<id>` is fast-forwarded to it. It refuses a rebased slice
  branch that `task/<id>` was not fast-forwarded to (`is not fully merged`).
  So cleanup can delete each slice branch with `-d` only after step 2.

After the integration and before the verdict, `/simplify` runs one time on
the merged branch (D19), and one developer applies its fixes. It also finds
a helper that two slices both wrote.

### 3.5 Isolation of the developers

In the `auto` mode, Claude Code enforces deny rules and not allow rules
(D17, and K1 of the
[facts note](10-research/20-orchestrator-facts.md#3-claude-code)). The allow
rule of `developer` for worktrees covers each worktree in the work folder. So
deny rules keep each developer out of the worktrees of the others. An `Edit`
deny rule refuses the file tools and a redirection, but not a command that
writes a file itself (K10). It is a guard and not a boundary.

### 3.6 A separate tester

The first trial also tests a tester member that writes tests in the same
worktree as a developer, on files that the brief assigns to it
([R29](80-development/plans/2026-12-13-orchestration-requirements.md#r29-separate-tester-trial)).

## 4. The first trial

The first trial runs after the [orchestrator](40-orchestrator.md), which
gives the hand-offs (owner decision of 2026-12-15). The ADR for this design
comes with the plan of the trial. The trial measures the tokens of one
`/simplify` run on the merged branch against one run for each slice.

### Changes at the trial

These rules change with the trial, and do not change before it:

- [Workflow rules](../.claude/rules/workflow.md), "Version control": run
  `/simplify` before each commit.
- [Quality rules](../.claude/rules/quality.md), section 3: the `/simplify`
  item of the checklist.
- [Coding workflow fragment](../library/fragments/claude-coding.md), step 3:
  run `/simplify` and apply its fixes.
- The
  [trial rules of the developer](../.agent-team/personas/developer-done.yaml)
  in this project: each developer runs `/simplify` before its report.
- [Git workflow fragment](../library/fragments/git-workflow.md): one worktree
  for each repository of a task, and one member at a time writes in a
  worktree.
- [Team workflow, section 6](30-team-workflow.md#6-fragments): the same two
  rules.
- [Developer persona](../library/personas/developer.yaml): the allow rule
  `Edit(/{{team.work_dir}}/*/worktrees/*/**/*)` covers each worktree, so the
  trial adds the deny rules of section 3.5.

## 5. Left to the builder

- Where the rebase of a slice runs: in the worktree of the slice, or from the
  worktree of `task/<id>` after the slice worktree lets the branch go. The
  choice sets where the integrating developer writes, and so its deny rules.
- The names of the slice worktrees in a task folder, and how a deny rule,
  which the build writes before a task exists, names the worktree of another
  developer.
- How many developers run at once, within the limit of the orchestrator on
  the members that work on a task
  ([orchestrator design, section 5.2](40-orchestrator.md#52-commands)).
