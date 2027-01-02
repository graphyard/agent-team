# ADR 0044: A guard hook and a member boundary

- Status: Accepted; amended by [ADR 0047](0047-subfolders-of-a-task-folder.md) (the folders where git runs, and the files that `task-read` leaves out), [ADR 0053](0053-start-and-stop.md) (the folder of the user's Claude config, the tools that the guard reads, three rules, and the key `guard.status`), [ADR 0055](0055-own-places-and-shared-git-state.md) (removals, a recursive `rm` of a known path, the session environment, git in the worktree of another task, git commands on shared refs, a push that removes a ref, the text that git runs, and `gh`), [ADR 0060](0060-no-claude-in-a-member.md) (one more rule, `claude`), [ADR 0061](0061-values-of-variables-in-the-guard.md) (a call is also judged with the values of its variables), [ADR 0066](0066-the-end-of-a-generated-hook.md) (the form of the command of each hook, its settings entry, and a hook that runs past its timeout)
- Date: 2026-12-20
- Amends: [ADR 0035](0035-auto-mode-and-named-deny-rules.md) (the Claude
  config folder that `CLAUDE_CONFIG_DIR` names, which its boundary table
  marks as not expressible), [ADR 0014](0014-member-messages.md) (the
  command of the send-message hook)

## Decision

The build gives each member a guard and a boundary. The
[configuration generator design](../20-config-generator.md#the-guard-and-the-member-boundary)
is the one home of their behavior and limits. The owner decided the points
below on 2026-12-20.

- A `PreToolUse` hook, `claude/hooks/guard.py`, for `Bash`, `Monitor`,
  `Edit`, `Write` and `NotebookEdit`. It denies a call or prints nothing.
  Each member of each team gets it.
- The persona key `guard.git`, `worktree` or `coordinator`, says where a
  member may run git. A persona without it has no git rule.
- For a member with a git class, the guard records each `cd` alone, and it
  refuses git until the shell is in the target.
- In the main checkout, a `worktree` member runs only
  `git rev-parse --show-toplevel`. So git there is refused after the worktree
  of the member is gone. A `coordinator` may use the main checkout.
- A member may run git in each worktree of the work root, not only in those
  of its task.
- The guard refuses each heredoc and each `sed -i`, a `cat` that waits for
  input, each recursive `rm`, `sh -c`, `bash -c`, `eval`, a shell that reads
  its input (also with `/dev/stdin`, `/dev/fd/<n>`, `/proc/<pid>/fd/<n>` or
  `<(...)` as its script file), `source` and the dot with such a script file,
  `env -S` (also in a cluster such as `-vS`, as `--split-string`, and after an
  assignment, as in `env X=1 -S 'ls'`), and a command that it cannot read. A
  script file runs.
- The guard refuses a destructive command of operating rule 1 on a built
  path, and on a broad one: `/`, the home folder, a temporary folder, the
  project root, the work root, the root of each worktree of the work root, and
  a folder above one of them. A folder below a worktree root is not broad.
- For a member with a git class, the guard refuses `git stash`, a forced
  push, a forced delete of a branch, and a push by a member other than the
  `coordinator`.
- The guard refuses `cat <file>` and a `sed -n` that only prints, on a file
  of the work folder (the rule `task-read`), with the reason "Read task files
  with the Read tool, one file per call." These are the two forms that the
  review of the `auto` mode was seen to refuse, and it gave no reason. The rule
  refuses no command in a pipe, and no command whose output goes into a file
  or a substitution. `head`, `tail`, `less`, `more`, `awk`, `grep`, `wc`, `jq`
  and a script pass: members process the task files and the archive with them,
  and the Read tool cannot do that. The rule can grow when the refusals of the
  review are counted. A file below `<task>/worktrees/` or a probe folder is not
  covered.
- The guard protects the session folder of the team, the settings files, the
  refusal logs, the records of a `cd` and the folder that `CLAUDE_CONFIG_DIR`
  names, which it reads at each call. It refuses a file tool, a redirection,
  `tee`, and the destination of `cp`, `mv`, `ln`, `install` and `truncate` on
  them. A copy over a hook script would turn that hook off.
- Each generated hook runs as `command -p python3 -I`, blocks on each
  failure, and adds each refusal to a log of the member in the state folder
  of the team. The log holds the first 100 characters of the input, with each
  `NAME=value` value masked.
- The build denies `mcp__claude-in-chrome`, `SavePlugin`, `Artifact`,
  `ArtifactCheck`, `ArtifactComments`, `ArtifactData`, `PushNotification`,
  `RemoteTrigger`, `CronCreate`, `CronDelete`, `CronList`, `DesignSync`,
  `SendToProject` and `SendToProjectContext` for each member, and no persona
  turns one on again. `WebSearch` and `WebFetch` stay.

| Task | Mechanism | Why this one | What it cannot see | When it fails |
|---|---|---|---|---|
| A git command in a folder that the member may not use, and a `cd` that can move a later command | rules `git-form`, `git-folder` and `cd`, from the folder in the hook input, the parsed command and the record of the last `cd` | Deny rules match a command, not the folder of the shell. A start in the task worktree (the [orchestrator design](../40-orchestrator.md), M1) needs a probe of the trust prompt and helps only a member that stays in the worktree | a command other than git in a batch with a `cd`; git that a script, a `make` target or an alias runs; git behind a program outside the wrapper list below; an exported `GIT_DIR` or `GIT_WORK_TREE` | the call is blocked (exit 2); a record that cannot be read or written is not used |
| A destructive command on a built path | rule `destructive` on the parsed command, on the text before the shell expands it | A deny rule cannot say "a path with a variable", and it does not see `sh -c` or a heredoc to a shell (P7). The check of the text before expansion is the point: after it, `rm -rf "$D"` is one literal path | a script, an interpreter, `make`; a command behind a program outside the wrapper list below; a string that `trap`, `watch`, `flock -c` or another shell runs | the call is blocked |
| An edit of the Claude config folder that `CLAUDE_CONFIG_DIR` names | rule `protected`, with the variable read from the environment of the hook at each call | A deny rule that the build writes would depend on the environment of the user at build time, so two builds of one lock file would differ. The hook also resolves links and has no glob characters | a program that writes the file itself, other than `cp`, `mv`, `ln`, `install` and `truncate`, such as `dd of=`, `rsync`, a script or an interpreter (K10); a redirection, `tee` or destination whose path a variable builds, for each protected file; `mv` or `rm -f` of a protected file; a hard link to a protected file (`ln <file> <name>`, `cp -l`), because a source is only read | the call is blocked |
| Hooks that fail closed, with a log of refusals | `command -p python3`, the wrapper that blocks on any non-zero exit, an alarm in the script, one log file for each member | A wrapper with `timeout` needs GNU coreutils on macOS; an absolute interpreter path from the build would make the output depend on the machine that builds | a disabled or managed hook, and a `python3` that hangs before the script starts | the call is blocked, and the line in the log can be missing when the log cannot be written |
| A show of a task file that the review of the `auto` mode refuses with no reason | rule `task-read` on `cat` and a printing `sed -n`, on the parsed command | The model of the review gives no reason, so a prompt rule cannot say what to do. The hook can say "use the Read tool" before the review. Only the two forms that were seen refused are in the rule, so that it stops no processing of a task file | `head`, `tail`, `awk`, `grep`, a script, a path that a variable builds, a command in a pipe | the call is blocked |
| No tool that acts outside the team or outlives the run | deny rules that the build adds, as for `ListAgents` | The persona list would not bind a project persona that replaces it, and `resolve.KnownTools` does not know these tools | a new tool of a later Claude Code that sends data outside | Claude Code refuses the call |

The guard catches honest slips and is not a security boundary. The review of
the `auto` mode is the backstop. The owner decided a closed scope for its
reading of shells and wrappers on 2026-12-20:

- In scope: the shells `bash`, `sh`, `dash`, `zsh` and `ksh`, and `source` and
  `.`; the 13 named wrappers (the list below); and the ways to pass command
  text: plain words, a `-c` string, a script file path, a path of the standard
  input (`/dev/stdin`, `/proc/self/fd/0`, a pipe into the shell), a process
  substitution `<(...)`, and `env -S` or `--split-string` in any word order.
  The generated test `TestGuardShellForms`, each entry times each way that
  applies to it, is the contract. A form on the list that passes is a P1
  defect.
- Out of scope, never chased: a wrapper that is not on the list (`ionice`,
  `flock`, `chrt`, `taskset`, `trap`, `watch`), another interpreter
  (`python -c`, `perl -e`, `node -e`), `eval`, a command or a path that a
  variable or an expansion builds, an alias, a function, a script that the
  member wrote and then runs, a change of the environment such as
  `export GIT_DIR`, and a hard link or a copy of a protected file. The guard
  refuses `eval` and a built program name today, and each refusal stays; a
  form of these items that passes is not a defect.
- A passing form outside the list is not a finding, at most a note "out of
  scope". The list grows only on evidence: a real slip in the refusal log or
  in the archive, taken up at an improve step, not a new idea of a review.

The guard reads the program of a command behind the wrappers `builtin`,
`command`, `doas`, `env`, `exec`, `nice`, `nohup`, `setsid`, `stdbuf`, `sudo`,
`time`, `timeout` and `xargs`, behind the keywords `time` and `coproc`, and
behind `-exec`, `-execdir`, `-ok` and `-okdir` of `find`. It refuses `-c` of
the shells `sh`, `bash`, `zsh`, `dash` and `ksh`, and a shell, `source` or `.`
whose script file is its input. A program outside these
lists that runs its arguments, such as `ionice`, `chrt`, `taskset`, `flock`,
`parallel` and `busybox`, is the program of its command, so the guard does
not read what follows. The owner chose to name these forms and to add no code
for them on 2026-12-20. The guard reads the options of `env` after its
assignments and the options of `timeout` after its duration, as the `env` and
the `timeout` of uutils do (the owner put `timeout` in scope on 2026-12-20).
It reads the options of `sudo` only before its assignments, so
`sudo X=1 -u root rm -rf "$D"` passes; whether `sudo` reads an option there is
not probed. The review of the `auto` mode still reads each such call, because
the guard never prints `allow`.

The tables of the wrappers list the options that take a value, and a table
that lacks one hides the program behind it. Three reviews found such an option
(`env -a`, `xargs --process-slot-var`, `source -p`), and the owner chose on
2026-12-20 to read the options that no table lists in both ways, because no
table can list each option of each implementation of each program. For a
wrapper, a shell, `source` or `.`, the guard reads an option that its table
does not list as an option that takes the next word, and as one that takes
none, and refuses when either reading refuses. The cost is a refusal when the
word that such an option might take is a command that the guard refuses
(`env -i echo rm -rf "$D"`). The guard reads at most 8 such options in one
command and refuses more with the rule `parse`, so the readings are bounded.
The limit counts the options in one reading: a word of the program counts as
an option in the reading where the option before it takes the program, so `env
-1 -2 -3 -4 -5 -6 -7 -8 ls` passes and the same with `ls -l` is refused.
Such an option does not take the last word, because that leaves nothing to
judge and the reading that takes none judges it, so `bash -e script.sh` passes
and `bash -Q` is refused. A listed option keeps its one reading. The owner
chose on 2026-12-21 to read the options of `git` before its subcommand and the
options of the programs that the guard judges by their words (`chmod`,
`chown`, `chgrp`, `rsync`, `shred`, `git clean`, `git push`, `git branch`,
`sed`, `cp`, `mv`, `ln`, `install`, `truncate`) the same way, with the same
limit. The options that take no value of `chmod`, `chown`, `chgrp`, `shred`
and `git clean` are listed, so they keep one reading and a plain command is
not refused. `rm` and `tee` keep one reading, because a second reading can
only refuse them less, and `cat` keeps one because it has no option that takes
a value (see the design). The owner chose on 2026-12-21 that `read_options`
reads a cluster of short options as the wrappers do: an unlisted letter takes
the rest of the cluster, or the next word when it is the last letter, or takes
none, and a listed letter ends the cluster. So `cp -Zt /tmp/a f` and `cp -Z -t
/tmp/a f` get one decision. A generated test (`TestGuardClusters`) holds each
reader to that for each short option that its table lists as taking a value.
A cluster is one option in the count, so the limit is on the readings of a
command: at most 2 to the power of 8.

## Rejected alternatives

- **Deny rules only.** `Bash(...)` deny rules see each part of a compound
  command, a path form and `command`, but not a script, a heredoc to a shell
  or `sh -c` (P7), and no rule can name a folder of the shell or a built path.
- **A list of bad git forms.** git accepts shortened options and options after
  positional arguments, so such a list always misses one (R17). The guard
  allows one plain form.
- **A `worktree` rule from a deny rule or a protocol role.** The deny of the
  main checkout or the role `lead` could stand for the class, but it would tie
  the guard to a rule of another purpose. A persona key says what it means.
- **A build rule for `CLAUDE_CONFIG_DIR`** (the form that the backlog had). The
  output would depend on the shell of the user, and a variable that differs at
  the launch would leave the folder open.
- **`timeout` around the hook command.** macOS does not have it without GNU
  coreutils.
- **`python3` from the `PATH`.** A `python3` that is first on the `PATH` of a
  member would decide instead.
- **Refusing each script that a member runs.** A member writes a script with
  `Write` and runs it for a change in many places, so the refusal would stop a
  documented step.
- **Refusing each command that shows a task file, or the end of a pipe.** The
  owner narrowed the rule to `cat` and a printing `sed -n` in steps. `head`,
  `tail`, `awk` and the rest process a task file in a way that the Read tool
  cannot, and a pipe is such a processing too.
- **A hook that returns `allow` for a call that it passes.** `allow` lets the
  call skip the review of the `auto` mode.
- **No record of a `cd`.** A `cd` in a batch does not move the other calls, so
  a git command of the batch ran in the old folder, and a `coordinator` may
  use the main checkout. The record refuses it there too.
- **Git rules only for a member with a task.** A scratch repository in a
  temporary folder shares nothing, but one rule for each folder needs no
  judgment of the folder.
- **`--no-chrome` now.** No probe shows yet what the deny rule leaves in the
  prompt, so the build does not pass the flag.
- **Protect the session folders of other teams.** The owner chose the session
  folder of the current team only.

## Rationale

The slips that the runs of the team repeat are at the Bash tool: a git command
in the wrong folder, a plain `cd` in a compound command, a heredoc, and, once,
a `find -delete` on a path from a variable. A prompt rule did not stop them
(lessons `I-15`, `I-20`, `I-21`, `I-77`, `I-94`). One hook sees each call
before the shell expands it, so one mechanism takes these rows, and it gives a
count of refusals that measures the lessons. A guard that stops the normal
work of a member costs more than a slip that it misses, so the guard refuses
the forms that the slips showed and leaves the other forms open, and names
them.

## Related

- [ADR 0010: Team workflow](0010-team-workflow.md)
- [ADR 0014: Messages between members](0014-member-messages.md)
- [ADR 0035: The auto mode and named deny rules](0035-auto-mode-and-named-deny-rules.md)
- [ADR 0041: Three built-in plugins are on for each member](0041-built-in-plugins-that-stay-on.md)
- [Facts and probes for the orchestrator](../10-research/20-orchestrator-facts.md)
  (P7, P13)
