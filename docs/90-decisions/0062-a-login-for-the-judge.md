# ADR 0062: A service makes the model call of the loop guard

- Status: Accepted
- Date: 2026-12-29
- Amends: [ADR 0002](0002-core-tools.md) (which program makes the model call of the loop guard, and with which login;
  the reserved env variables),
  [ADR 0053](0053-start-and-stop.md) (what the launch script starts, what `start` removes from the state folder,
  and which commands of `agent-team` the guard refuses)

## Decision

The loop guard of TokenEconomizer asks a small model if a member goes in circles: the judge. A hook of the plugin makes
this call with the program `claude`. Claude Code removes the token of the member from the environment of each hook. So the
call had no login, and the plugin wrote a pause and turned its model calls off.

- **A service with the token.** The launch script of a member with TokenEconomizer starts `agent-team judge serve` before
  it becomes `claude`. The service has the token and makes the call. It gives no token to a hook, a Bash command or an MCP server.
- **A stand-in for the hooks.** The script puts the folder `judge/bin` of the member first on the `PATH`. Its program `claude`
  runs `agent-team judge ask`, which passes the text of the hook to the service. The script finds the real `claude` before
  this change, and the member and the service run that one.
- **A `claude` that is a wrapper.** It can look for the next `claude` on the `PATH`, and then it finds the stand-in. A
  hook and a Bash command of a member have no token, so a stand-in that has one does not run for a hook. It becomes the next
  `claude`, with the same arguments. The variable `AGENT_TEAM_CLAUDE_TRIED` has each `claude` that ran for this start, and
  none of them runs again. With no token, the script puts no stand-in on the `PATH`.
- **A `claude` that cannot run.** A text with no `#!` line runs by `/bin/sh`, as in a shell. A file that this
  user has no right to run is no program, and the stand-in passes over it with no line, as a shell does. For each program
  that cannot run, it writes a line with the path and the reason, and goes on. So with the stand-in, no other
  `claude` starts in the place of a program with no message. With the judge off there is no stand-in, and the search is that
  of `env` or of the wrapper, as for a member with no judge.
- **One fixed call.** For a hook, the stand-in compares the arguments word by word with the call of the plugin. It refuses
  each other call but `--help` and `--version`. The service gets only the text. It builds the arguments, the variables and the folders itself: no tools, one turn, a
  small model, no settings, an empty config folder and an empty list of MCP servers. The service changes the text so that
  `claude` reads it as plain text, and refuses an answer that has the token.
- **New files for each call.** The files of a call are in a new folder with a random name. The service refuses the call
  when the name is there, and removes the folder after the call.
- **The way in.** It is a Unix socket with the mode `0600`, in the folder `judge/`, which the build makes with the mode
  `0700`. Both sides go into the folder and use a relative name.
- **The end.** The service ends when its parent is no longer the member. The call runs in a process group of its own. A
  small shell in the group reads a pipe of the service, and ends the group when the pipe closes.
- **No direct call.** The guard refuses `agent-team judge` for each member, also for the lead. `judge ask` and `judge serve`
  can start `claude`, and a direct `claude` is refused too ([ADR 0060](0060-no-claude-in-a-member.md)).
- **Limits.** Each one has its reason:

  | Limit | Value | Reason |
  |---|---|---|
  | The text | 32 KiB | The largest digest of a real team had 3062 bytes, and the plugin adds about 1.3 KB |
  | The time for the text | 10 s | The stand-in has the whole text before it connects |
  | The answer | 256 KiB | The plugin uses at most 1200 characters of it |
  | One call | 150 s | With the time for the text, it ends before the 180 s of the plugin |
  | The stand-in in all | 170 s | The same |
  | Calls at one time | 1 for each member | A job of the plugin makes its two calls one after the other |
  | Calls in one hour | 60 for each member | A real session had at most 23 jobs in an hour, with at most two calls each |
  | The look at the parent | each 0.5 s | The process with the token ends soon after the member. Two looks in a second cost nearly no CPU time |
  | The output after the end of `claude` | 2 s | Without it, a child of `claude` that holds the output keeps the call and the service for ever. With the time for the text and the call, it stays inside the time of the stand-in |
  | The pause file that `start` removes | 64 KiB | A real one has about 300 bytes, so a larger file is not from the plugin |

- **The texts of errors.** The plugin turns its calls off when a text says that there is no login. So the service gives
  `Not logged in` only when the real `claude` said so, and it never passes on the text of a failed call.
- **The old pause.** `start` removes the pause file of the plugin after it checked the login. It goes by the form of the
  file, and leaves a link and each other file.
- **A judge that is off does not stop the member.** When the script finds no token, or no usable path of `claude` or of
  `agent-team`, the member starts with no service and no stand-in. The file `judge/log` has the reason.
- **Reserved names.** The `env` of a persona or of a capability cannot set a name that starts with `AGENT_TEAM_`: the build
  and `validate` refuse it. agent-team keeps these names for itself, also those that it does not set today. The owner
  decided this on 2026-12-29.

The owner accepted one cost on 2026-12-26: a script of a member can run the stand-in, and gets an answer of the small model
to its own text, within the limits. It chooses no flag, folder, variable or model. The owner also decided that no member
gets a credential.

## Rejected alternatives

- **A helper that gives the login or an API key to the call** (`apiKeyHelper`): a member can use it too.
- **A hook of the type `prompt`**: it asks the model at each event, and it needs a change of the plugin.
- **To turn the model calls off**: the owner wants no function turned off.
- **The token on the standard input of the service**: each call needs it in its environment anyway.
- **A service in Python in the session folder**: a second language for a program with processes and limits.
- **One service for the team**: its end needs the state of all members.
- **A comparison of the PID of the stand-in with that of the member**: it does not cover a wrapper that starts the next
  `claude` as a child.
- **A start through a wrapper that removes the token**: with no token, the stand-in cannot tell the start from a hook.
  agent-team gives each member its login by this token, so a wrapper with another login works against the design.
- **To stop at the first `claude` that cannot run**: `bash` does it for an interpreter that is gone, but `sh` goes on. With
  a wrapper in `sh`, a member that starts without the judge would then not start with it.
- **A list of the reserved names**: the first form of this rule named only `AGENT_TEAM_PROGRAM`. It was not complete:
  `AGENT_TEAM_USER_CLAUDE_DIR`, which the guard reads, passed.
- **A patch of the plugin**: the plugin finds `claude` on the `PATH`, so it needs none.

## Rationale

- A list of allowed flags can grow into a wider call with the next version of the plugin. A comparison word by word
  cannot. `make sources-check` compares the fixed call with the plugin, so a changed plugin shows there first.
- The settings of a folder can decide where a call goes, so the call reads none (`--setting-sources ""`). A real call with
  this argument gave an answer on 2026-12-29, with the exit code 0.
- A fixed name can have an entry before the call, and then its folder is not empty. This rule and the one on the settings
  do not replace each other.
- The working folder of the call is in `TMPDIR`, because a folder below the project gives the call the context of the
  project.
- The launch script makes `judge/log` before the service runs, so a mode that the service sets comes too late. The build
  sets it.
- The path of a socket can have only about 100 bytes, and the path of a session folder has more. A relative name has no
  such limit. A socket in a temporary folder can have a long path too, and stays behind there.
- The look at the parent works on Linux and macOS. An open file that `claude` inherits can also pass to its children.
- `start` runs before each hook of the new members, so its lift does not race with one. The plugin writes the pause only
  for a missing login and keeps only the end of the reason, so the words of the reason cannot decide.
- `start` gives the path of `agent-team` to the script. The `PATH` can have another version, and a path in the build output
  differs between computers.

With the judge on, another program that has the token and runs `claude` by the `PATH` gets the next `claude` that did not run
for this start, or an error. That can be an older `claude`, with no message. Such a program gets nothing that it does not
have: it can run each `claude` itself. The `claude` of the member has the token. For an MCP server, no run shows it
([B-245](../80-development/backlog/B-245.md)).

With the judge on, a member does not start when its wrapper removes the token, cleans the environment, or takes the second
`claude` of the `PATH`. [Section 9.2](../20-config-generator.md#the-judge-of-the-loop-guard) has the way out.

The rule on the reserved names has a cost: a project whose persona or capability sets such a name for a purpose of its own
no longer builds, and must choose another name.

A program of the same user can change the files of a call while it runs. Only another user or a sandbox is a boundary
between programs of one user, and the members have none.

## Related

- [The launch script](../20-config-generator.md#92-launch)
- [The commands](../20-config-generator.md#10-commands)
- [The plan](../80-development/plans/2026-12-29-judge-login-plan.md), with the results of the trial
