# ADR 0066: The end of a generated hook

- Status: Accepted
- Date: 2027-01-01
- Amends: [ADR 0044](0044-guard-hook-and-member-boundary.md) (the form of the
  command of each hook, its settings entry, and a hook that runs past its
  timeout)

## Decision

The [configuration generator design](../20-config-generator.md#the-guard-and-the-member-boundary),
"Fail closed", is the home of the form.

- The command of each generated hook sets its end with a trap before it starts
  `python3`. The end writes one line into the refusal log, prints that the hook
  could not run, and exits 2. Only an end of `python3` with 0 takes the trap away.
- The end uses only builtins of the shell. The time of the line comes from `date`,
  and it is empty when `date` did not run.
- The settings entry of each generated hook has `"onFailure": "block"`. So
  Claude Code also blocks the call when the shell cannot start, when the command
  ends with a status other than 0 and 2, and when the hook runs past its timeout.

## Rejected alternatives

- **Only `onFailure`.** The block then depends on Claude Code alone, and a version
  before 2.1.295 does not have the setting.
- **A hook with `args` and no shell.** It writes no line into the log, and it finds
  `python3` on the `PATH` of the member, which ADR 0044 rejects.
- **A named variable for the time.** An exported variable of the same name would
  change for the programs behind it. The command uses `$1`.

## Rationale

- The command sets its end before it starts a program, so each later end of the
  shell blocks the call.
- Only an end of `python3` with 0 takes the trap away. Then the status and the
  output of the hook are those of the script.
- The end is the one place that writes the line and the message, so a call has
  each of them at most one time.
- The end uses only builtins, so it needs no free process. `mkdir` and `date` run
  only after a failure, and the end does not need them.
- The end reads the time as `"${1-}"`. So it also works in a bash with `nounset` in
  `SHELLOPTS` when `date` did not run.
- The end ignores the signal of a file size limit, so that a write over the limit
  does not end the shell before `exit 2`.
- `umask 077` gives a new log the mode 0600, as the scripts do.
- The error of a log that the shell cannot open goes to `/dev/null`. The message of
  the hook comes after it, and it names the hook.
- `-I` keeps `PYTHONPATH`, the user site folder and the folder of the script out of
  the imports of `python3`. So no other file takes the place of a module of the
  standard library. The reason of `command -p` is in ADR 0044.
- In bash, the trap also runs when a signal such as TERM ends the shell. So a hook
  that TERM stops while `python3` runs gets the line there, with no time.
- The command and the setting are two layers. The command blocks with each version
  of Claude Code and writes the line. The setting covers what is outside the
  command. When `sh` is zsh and no process is free, the trap does not run, and the
  setting blocks the call.
- Each script ends itself before the timeout, so that the log gets its line in the
  usual case. A shell that waits for a free process can run past the timeout, and
  the setting then blocks the call.
- macOS: not tried.

## Related

- [ADR 0044](0044-guard-hook-and-member-boundary.md): the guard, its rules and
  the reason of `command -p`
- [Facts for the orchestrator](../10-research/20-orchestrator-facts.md#3-claude-code):
  K14 and K19
