# ADR 0044: A guard hook and a member boundary

- Status: Proposed
- Date: 2026-12-20
- Amends: [ADR 0035](0035-auto-mode-and-named-deny-rules.md) (the Claude
  config folder that `CLAUDE_CONFIG_DIR` names, which its boundary table
  marks as not expressible)

## Decision

The build gives each member a guard and a boundary. The
[configuration generator design](../20-config-generator.md#the-guard-and-the-member-boundary)
is the one home of their behavior and limits.

- A `PreToolUse` hook, `claude/hooks/guard.py`, for `Bash`, `Monitor`,
  `Edit`, `Write` and `NotebookEdit`. It denies a call or prints nothing.
- The persona key `guard.git`, `worktree` or `coordinator`, says where a
  member may run git. A persona without it has no git rule.
- Each generated hook runs as `command -p python3 -I`, blocks on each
  failure, and adds each refusal to a log of the member in the state folder of
  the team.
- The build denies `mcp__claude-in-chrome`, `SavePlugin` and `Artifact` for
  each member.

| Task | Mechanism | Why this one | What it cannot see | When it fails |
|---|---|---|---|---|
| A git command in a folder that the member may not use, and a `cd` that can move a later command | rules `git-form`, `git-folder` and `cd`, from the folder in the hook input and the parsed command | Deny rules match a command, not the folder of the shell. A start in the task worktree (the [orchestrator design](../40-orchestrator.md), M1) needs a probe of the trust prompt and helps only a member that stays in the worktree | a `cd` of the same batch, when the old folder is one that the member may use; git that a script, a `make` target or an alias runs | the call is blocked (exit 2) |
| A destructive command on a built path | rule `destructive` on the parsed command, on the text before the shell expands it | A deny rule cannot say "a path with a variable", and it does not see `sh -c` or a heredoc to a shell (P7). The check of the text before expansion is the point: after it, `rm -rf "$D"` is one literal path | a script, an interpreter, `make` | the call is blocked |
| An edit of the Claude config folder that `CLAUDE_CONFIG_DIR` names | rule `protected`, with the variable read from the environment of the hook at each call | A deny rule that the build writes would depend on the environment of the user at build time, so two builds of one lock file would differ. The hook also resolves links and has no glob characters | a command that writes the file itself, such as `cp` or a script (K10) | the call is blocked |
| Hooks that fail closed, with a log of refusals | `command -p python3`, the wrapper that blocks on any non-zero exit, an alarm in the script, one log file for each member | A wrapper with `timeout` needs GNU coreutils on macOS; an absolute interpreter path from the build would make the output depend on the machine that builds | a disabled or managed hook, and a `python3` that hangs before the script starts | the call is blocked, and the line in the log can be missing when the log cannot be written |
| No tool of `claude-in-chrome`, `SavePlugin` or `Artifact` | deny rules that the build adds, as for `ListAgents`, and `--no-chrome` if the deny rule leaves text of the server in the prompt | The persona list would not bind a project persona that replaces it, and `resolve.KnownTools` does not know these tools | a new tool of a later Claude Code that sends data outside | Claude Code refuses the call |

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
- **A build rule for `CLAUDE_CONFIG_DIR`** (the form in the backlog row). The
  output would depend on the shell of the user, and a variable that differs at
  the launch would leave the folder open.
- **`timeout` around the hook command.** macOS does not have it without GNU
  coreutils.
- **`python3` from the `PATH`.** A `python3` that is first on the `PATH` of a
  member would decide instead.
- **Refusing each script that a member runs.** A member writes a script with
  `Write` and runs it for a change in many places, so the refusal would stop a
  documented step.
- **A hook that returns `allow` for a call that it passes.** `allow` lets the
  call skip the review of the `auto` mode.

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
