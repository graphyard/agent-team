## Git workflow

The rules of a repository win over this workflow, except for the iron git
rules below. These iron git rules hold whatever the rules of a repository
say:

- A member other than the lead never pushes.
- Nobody force-pushes.
- Nobody runs `git stash`.
- The lead pushes only to land a task, and only when the user asks.

For example, a repository can use pull requests or merge commits. If a
repository lands work through pull requests, the lead opens a pull request
only when the user asks.

### Worktrees

- The lead creates one worktree for each repository of a task, in
  `worktrees/<repo name>/` of the task folder:
  1. Run `git fetch` in the main checkout of the repository.
  2. Run `git worktree add --no-track -b task/<task id> <task folder>/worktrees/<repo name> <remote>/<default branch>`.
  3. Copy the code search index into the worktree (see "Code search").
  4. Write the path of each worktree in the brief.
- `<repo name>` is the name of the folder of the repository. If two
  repositories of a task have the same folder name, add `-2`, `-3` to the
  later names, in the order that you add them.
- A task across repositories uses the same branch name, `task/<task id>`,
  in each repository.
- Members do not create or remove worktrees.
- Members other than the lead work only in the worktrees of their brief.
  They do not write in the main checkout of a repository.
- The lead works in the main checkout only to fetch, to add and remove
  worktrees, and to clean up.
- One member at a time writes in a worktree.
- Run each command of the task in its worktree, not in the main checkout
  where you start: run `cd <worktree>` first, or use `git -C <worktree>`.
  Tests, `/simplify` and `git commit` act on the current folder.

### Repository rules

You start in the main checkout of the home project. Before you work in a
worktree, read the `CLAUDE.md` and the `.claude/rules/` files of that
repository. The rules files of a worktree do not load by themselves.

### Stash

All worktrees of a repository share one stash. Do not use `git stash`.
To put work aside, make a WIP commit.

### Commits

1. Put one logical change in each commit.
2. Write the message in plain English.
3. Read the staged diff, and make sure that it has no secrets (rule 2).
4. Do not use `--no-verify`.
5. Do not amend or rebase a commit that is pushed.

### History

- Keep the history linear. Run `git fetch`, then rebase onto `<remote>/<default branch>`.
  Do not make a merge commit. The lead lands a task with a push that is a
  fast-forward (see "Push and merge").
- If a rebase has a conflict inside the scope of your brief, resolve it.
  If the conflict is outside that scope, stop and report.

### Push and merge

- `developer` commits its work on `task/<task id>` in its worktree. Each
  brief for `developer` says so. Other members commit only when their brief
  says so. A member other than the lead must never push.
- The lead lands a task only when the user asks. In each repository of the
  task:
  1. Run `git -C <worktree> fetch`.
  2. Run `git -C <worktree> push <remote> task/<task id>:<default branch>`.
     The remote accepts this push only as a fast-forward.
  3. If the push is refused, stop and ask the user. Never force the push.
- The lead never switches branches, merges or fast-forwards in the main
  checkout. The local default branch can stay behind its remote.
- For a task across repositories, the lead lands the repositories in the
  order of their dependencies. The lead writes this order in `log.md`.

### Review

In each worktree, the reviewer runs `git fetch`, then
`git diff <remote>/<default branch>...task/<task id>`. Do not use the local
default branch as the base, because it can be behind its remote. The
reviewer writes its findings, its verdict and the commits that it
reviewed in `review.md`. The reviewer does not commit.

### Cleanup

Cleanup is a step of each task, not a later job. The lead does it when a
task ends: after the work is landed, or when the user stops the task. Do
steps 1 to 4 in each repository of the task. Then do step 5 one time.

1. Make sure that the worktree is clean. `git status` must show no change.
   Run `git fetch`, then
   `git log --oneline <remote>/<default branch>..task/<task id>`. It
   must print nothing: each commit is in `<remote>/<default branch>`. If it
   prints commits, stop and ask the user, unless the user said to drop
   them.
2. Run `git worktree remove <path>`. The `.codegraph/` index is an ignored
   file, so it does not stop the removal. Do not stop a process that you
   did not start. If the removal fails, ask the user.
3. Run `git branch -d task/<task id>`. This command refuses a branch that
   is not merged. Do not use `git branch -D` unless the user asks.
   If git refuses, do not use `-D`; ask the user.
4. Run `git worktree prune` in the repository.
5. Use absolute paths, because you start in the main checkout, which can
   have files with the same names. Put each path in single quotes, because
   the path of the work folder can have spaces.
   Run `ls '{{team.work_dir}}/<task id>'`.
   Then run `rm -f` on each file by its absolute path, for example
   `rm -f '{{team.work_dir}}/<task id>/brief-developer.md' '{{team.work_dir}}/<task id>/log.md'`.
   If the folder `worktrees/` exists, remove it:
   `rmdir '{{team.work_dir}}/<task id>/worktrees'`.
   Then remove the task folder: `rmdir '{{team.work_dir}}/<task id>'`.
   Never use `rm -rf` (rule 1). If `rmdir` fails, a file is left.
   Report it and ask the user.

At the start of each new task, the lead looks for old tasks:

1. List the task folders in `{{team.work_dir}}`.
2. Run `git worktree list` in each repository of the new task. Find the
   worktrees on a `task/*` branch.
3. Report each task folder or worktree that has no open task.
4. Clean it up only when the user says so.
