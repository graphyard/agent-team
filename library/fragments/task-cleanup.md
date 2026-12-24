## Cleanup

Cleanup is a step of each task, not a later job. It is only for you: no other
member cleans up. Do it when a task ends: after each repository of the task
landed, or when the user stops the task.

1. Make sure that each member stopped its work on the task. Write your last
   entry in `log.md`. After this step, nobody writes in the task folder.
2. In the main checkout of the home project, run
   `agent-team task cleanup '{{team.work_dir}}/<task id>'`. It prints what goes
   and why it may go, and it removes nothing.
3. Read the plan. If it names a path, a worktree or a branch that is not of
   this task, stop and ask the user.
4. After a landing that the user approved, run the command again with the flag:
   `agent-team task cleanup --apply '{{team.work_dir}}/<task id>'`. Do not ask
   again. For a task that the user stopped, and for an old task folder, show
   the plan to the user and ask before you run it.
5. Make sure that the output ends with `cleanup done` or `nothing to do`. Tell
   the user where the archive is.

The command copies each file of the task folder, except the worktrees, to
`{{team.work_dir}}/archive/<task id>/`. Then it removes the folder, the
worktrees and the branch `task/<task id>`.

If the command refuses, stops or is missing, tell the user, with its output and
what it says to do. Do not clean up by hand, and do not move, change or unlock
a thing to get past a refusal, unless the user says so. After a stop, the same
command goes on where it stopped.

Use the flag `--keep-branch` only when the user said to keep the branch of a
task that did not land. The folder and the worktrees then go, and the branch
stays.

At the start of each new task, look for old tasks:

1. List the task folders in `{{team.work_dir}}`. Skip `archive/`.
2. In the main checkout of each repository of the new task, run
   `git worktree list`. Find the worktrees on a `task/*` branch.
3. Report each task folder or worktree that has no open task.
4. Clean it up only when the user says so.
