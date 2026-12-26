# ADR 0057: `start` with no session folder lists the sessions

- Status: Accepted
- Date: 2026-12-26
- Amends: [ADR 0053](0053-start-and-stop.md) (`start` with no session folder)

## Decision

The owner decided on 2026-12-25 that `agent-team start` with no session folder lists the sessions and stops. These are the
details:

- **It starts nothing.** No core tells which build to start, so the user names one. The rule of ADR 0053 that `start` needs the
  folder stays.
- **The list** has each session of the project of the working folder, also from a subfolder, as `stop` and `status` look for the
  team. A line has the path in quotes, so that a user can paste it, then the team, because a project can have several, and the time
  of the build. The time is in UTC, as in the names that `build` makes. The newest build stands last. The time comes from
  `manifest.json`, because a folder with a name from `--id` has no time in its name. A session with no time that can be read
  stands first: the time decides only the order, so it refuses no session.
- **A session that runs** has the mark `runs`, because `start` refuses it. A core that cannot be read is no error here. With no
  `/proc`, as on macOS, there is no mark.
- **A folder that `start` refuses** stands before the sessions, with the reason. A file, and the folder of a build that has not
  finished, are not in the output: nobody can start or repair them, and a build that runs at this moment has such a folder.
- **The sessions of an older agent-team** share one line with their count. After an upgrade an old build is the normal case, and
  all of them have the same answer: a new build. Each other reason names a fault of one folder and keeps its line.
- **With no session**, the text names `agent-team build`, because it is the next step. A folder `sessions` that cannot be
  read is an error of its own, because its sessions can be there.
- **The exit code is 2, as before, and the text goes to stderr.** The usage line follows the list and shows `<session>` with no
  brackets.
- **Outside a project**, the error and the exit code 1 are the ones of `stop` and `status`: one rule for all commands
  that look for a session.
- **`start ""`** gives the list too. The README and the guide write `agent-team start "$dir"`, and a new shell, where `dir` is
  empty, is the case that the list is for. Two folders stay a usage error with no list, because the user has the paths.

## Rejected alternatives

| Rejected | Reason |
|---|---|
| Start the newest build | It can be another one than the user wants (ADR 0053) |
| Ask the user for a number | A script would wait for an answer |
| Exit code 0 and the list on stdout | A script with an empty variable takes the list for a start |
| The newest session first | A person reads the end first. In a long list, the user has to scroll up |
| Cut the list at a limit | A cut list can hide the wanted session ([ADR 0054](0054-help-and-first-steps.md)) |
| A line for each session of an older agent-team | In a project with 15 old builds, they hid the 2 sessions that a user could start |
| `start ""` starts the session of the working folder | Nobody asked for that session. Elsewhere, the error named a file that the user does not know |
| Leave the refused folders out | The user looks for a build that is there, and gets no reason |
| An error for a core that cannot be read, as in `stop` | `stop` could end the wrong team. The list does no harm |
| `[<session>]` in the usage line, as for `stop` | `start` does its work only with a session. The last line of the output would say that the folder can be left out |

## Rationale

`build` prints the path one time, and a new shell does not have it. The error of `start` said only that a folder is missing, so
the user had to look into `.agent-team/sessions/`.

## Related

- [Orchestrator and team runs](../40-orchestrator.md): section 5.2.
- [Commands](../20-config-generator.md#10-commands), [User guide](../07-user-guide.md)
