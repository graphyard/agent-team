# Plan: a login for the judge of the loop guard

Date: 2026-12-29. Item: [B-274](../backlog/B-274.md). Branch: `task/2026-12-29-judge-login`, start tip
`3cba2856`. T1 to T5 are the criteria of the task, in the order of "Done when" of the item.

**The trial did not run.** Its code is complete, but nobody ran it, so this plan has no measured result of the new
parts. The statements about the plugin come from its code. The other statements about a run are inferences.
Section 12 lists what a run must show before the code starts.

## 1. The parts

| Part | What it is |
|---|---|
| Service | `agent-team judge serve`, one process for each member. It has the token and makes the model call. |
| Stand-in | A script with the name `claude` in `judge/bin/` of the member. It runs `agent-team judge ask`, which passes the text to the service. |
| Lift | A step of `agent-team start` that removes an old pause of the plugin. |

The new files of a member in the session folder, `machines/local/<member>/judge/`:

| Entry | Written by | Content |
|---|---|---|
| `bin/claude` | the build, mode `0755` | the stand-in |
| `log` | the launch script and the service | one line for each start, end and call, with no text of a call |
| `socket` | the service, mode `0600` | the way in |
| `call/` | the service, during one call | the config folder of the call and its empty `mcp.json` |

The service sets the mode of `judge/` to `0700`. The guard already refuses a direct write of a member in the session
folder, so `internal/claude/guard.py` does not change.

A member gets these parts only when its capabilities have `core:tokeneconomizer`. A persona that turns the tool off gets
the launch script of today, no `judge/` folder and no service (A8). The change adds no text below `library/`, so the
"General core" check has nothing to read.

## 2. The launch script

The first part stays as it is, up to the loop that puts `-u <name>` into the arguments for each variable to remove.
Then a member with the judge has this end:

```sh
agent_team_claude=$(command -v claude)
agent_team_off=
case $agent_team_claude in
*=* | [!/]* | '') agent_team_off='the path of claude is not usable' ;;
esac
[ -f "$agent_team_claude" ] && [ -x "$agent_team_claude" ] || agent_team_off='there is no claude to run'
case ${AGENT_TEAM_PROGRAM-} in
*=* | [!/]* | '') agent_team_off='AGENT_TEAM_PROGRAM has no usable path' ;;
esac
[ -z "$agent_team_off" ] && [ ! -x "$AGENT_TEAM_PROGRAM" ] && agent_team_off="$AGENT_TEAM_PROGRAM is not there"
if [ -n "$agent_team_off" ]; then
  (echo "the judge is off: $agent_team_off" >>'<judge>/log') 2>/dev/null
  exec /usr/bin/env "$@" claude <arguments>
fi
/usr/bin/env "$@" "$AGENT_TEAM_PROGRAM" judge serve --parent "$$" --claude "$agent_team_claude" '<judge>' \
  </dev/null >>'<judge>/log' 2>&1 &
PATH='<judge>/bin':$PATH
export PATH
exec /usr/bin/env "$@" "$agent_team_claude" <arguments>
```

- **The real `claude`.** The script finds its path before it changes the `PATH`. The member and the service get this
  path, so neither one can start the stand-in.
- **The program `agent-team`.** `start` puts its own path, from `os.Executable`, into `AGENT_TEAM_PROGRAM`, which it
  hands over with the other variables. The `PATH` can have another version, and a path in the build output differs
  between computers.
- **The path has a `=`.** `env` reads such a word as a variable, and the member would not start. So the script then uses
  the name `claude`, as today.
- **The order.** The service is a child of the shell. The shell then becomes `claude` with `exec` and keeps its PID, so
  the parent of the service is the member.

| Fault | The member | The judge |
|---|---|---|
| No usable path of `claude`, or no program there | starts as today, or fails as today | off, as today. The log has the reason. |
| `AGENT_TEAM_PROGRAM` is missing: an older `start` | starts as today | the same |
| `agent-team` moved, or is gone | starts as today | the same |
| `agent-team` has another version with no command `judge serve` | starts, with the stand-in | off. The log has the usage error. |
| `agent-team` has another version with this command | starts, with the stand-in | on. The command line is the contract between the versions. |
| The service cannot listen, or ends | starts, with the stand-in | off. The log has the reason. The stand-in fails with a message that writes no pause. |
| Nobody can write the log | starts, with the stand-in | off. The terminal shows the error of the shell. |

**The order of the `PATH` in the Bash tool.** It does not matter. A hook gets the environment of the `claude` process and
reads no profile (*inference*, with the probe of the user from 2026-12-26). In a Bash command, the guard refuses each
`claude` but `claude --version`, and that call gives the real version in both orders.

## 3. The calls of the plugin

Read in the plugin at commit `747b8016`, below `lib/tokeneconomizer/plugin/`. All calls get the environment of the hook
and `TE_SIDECALL=1`, but the first one, which gets no extra variable.

| Call | Arguments | Folder and input | Limit | The stand-in |
|---|---|---|---|---|
| `_claude_help`, `sidecall.py:243` | `--help` | the folder of the project, no input | 30 s | prints a short text of its own with the four flags of the fixed form |
| `claude_call`, `sidecall.py:303`: the judge and the writer of the redirect | the fixed form (below) | a new empty folder, the text on standard input | 180 s | passes the text to the service |
| `claude_call` with `claude_paid_effort` set | the fixed form and `--effort` | the same | 180 s | never comes: its `--help` has no `--effort`. A direct call is refused. |
| `claude_call` with another `paid_model` | the fixed form with another model | the same | 180 s | refused |
| `_init_tools`, `toolcheck.py:58`: only a command of `te` | `-p "Reply with OK" --output-format stream-json --verbose --model haiku --max-turns 1` and more | a new empty folder, no input | 60 s | refused |
| `_prompt_tokens`, `toolcheck.py:221`: only a command of `te` | `-p "Reply with exactly: OK" --output-format json --model haiku --max-turns 1` and more | a new empty folder, the input of the caller | 180 s | refused |

The proposer of `fold.py:86` uses `claude_call` too. It does not run, because `TE_MICROSKILLS` is `envfacts`.

The fixed form has these words in this order. `<path>` is any one word, and nothing reads it:

```text
-p --output-format json --max-turns 1 --tools "" --strict-mcp-config --mcp-config <path>
--model haiku --no-session-persistence --safe-mode
```

`claude --version` runs the next `claude` on the `PATH` that is not in the folder of the stand-in. Each other call exits
1 with `refused: this claude only passes on the one model call of TokenEconomizer`. So an update of the plugin with a new
flag gives this message in its `errors.log`, and no wider call.

## 4. The real call

The service gets only the text. It builds the rest:

| Part of the call | The plugin today | The service |
|---|---|---|
| `-p`, `--output-format json`, `--max-turns 1`, `--model haiku`, `--no-session-persistence` | the same | the same |
| `--tools ""` | no built-in tool | the same |
| `--strict-mcp-config --mcp-config` | an empty file in its folder | an empty file in `judge/call/` |
| `--safe-mode` | no hooks, plugins, skills and `CLAUDE.md` | the same |
| `--setting-sources` | not there, so user, project and local settings count | `user`, which names only the empty config folder of the call |
| The config folder | the one of the session | a new empty one in `judge/call/config` |
| The working folder | a new empty one | the same, made by the service |
| The variables | all of the hook | the list below |

The variables are `PATH`, `HOME`, `USER`, `LOGNAME`, `SHELL`, `LANG`, `LANGUAGE`, `LC_*`, `TZ`, `TMPDIR`, the names for a
proxy and for certificates that `oftenNeeded` in `internal/teamcore/variables.go` has, and the token. The service adds
`CLAUDE_CONFIG_DIR` and `DISABLE_AUTOUPDATER=1`. The `PATH` has no stand-in.

The settings and the server of a call decide where the token goes. So no part of them comes from a folder or a variable
that the caller chooses. That is why the call does not use the config of the session.

The answer to the plugin is a new JSON object with only `type`, `is_error`, `result`, `usage` and `modelUsage`. The
plugin reads no other key.

## 5. Who can reach the service

**The way in** is a Unix socket with the mode `0600` in a folder with the mode `0700`. The service and the stand-in go
into the folder and use the relative name `socket`. So the length of the project path does not matter: a socket path has
at most about 108 bytes on Linux and 104 on macOS, and the path of this project is longer already.

**What a Bash command of a member can do.** The guard refuses the name `claude`. A script can still run the stand-in or
write to the socket. It gets an answer of the small model to its own text, in the limits of section 7. The owner accepted
this cost on 2026-12-26. It cannot choose a flag, a folder, a variable or a model, and no answer has the token.

| Process | Has the token today | After the change |
|---|---|---|
| The two processes of the core | yes | yes |
| The launch shell, which becomes `claude` | yes | yes |
| The service | not there | yes, for the life of the member |
| The model call | not there with a token | yes, for one call |
| A hook, the stand-in, a Bash command, an MCP server | no | no |

The new holders are processes of the same user, as `claude` of the member is today. A program of the user can read the
environment of all of them, and the guard refuses that in a direct call. So T3 holds: the number of the processes grows,
and the kind of the way does not. The token is in no file, no argument and no log.

## 6. The end of the service

The service compares its parent with `--parent` each 0.5 seconds. The number changes when the member ends, on Linux and
on macOS, and a member that ended before the first look is seen too. The service leaves the session of the terminal
(`setsid`), so a key such as ctrl+z in the member does not stop it.

The real call runs in a process group of its own. A small shell in this group reads a pipe that the service holds. When
the pipe closes, for any reason, the shell kills the group:

```sh
(read -r _ <&3; kill -s KILL -- "-$$") </dev/null >/dev/null 2>&1 & exec "$@" 3<&-
```

| End | What happens |
|---|---|
| The member ends, or `claude` is killed | The parent changes. The service ends its call and itself. |
| The member starts again | The old service ends as above. The new one removes the old `socket` and makes its own. The old one never removes a socket. |
| `agent-team stop`, or the core dies | The terminal closes, the member ends, and the first row holds. If the holder of the terminals lives, the member and its judge live too. |
| The service is killed | The pipe closes, and the group of the call ends. The stand-in fails with a message. The member goes on, with no judge until its next start. One dead process entry stays until the member ends, because `claude` does not wait for it (*inference*). |
| Both are killed at one moment | The pipe closes too. An empty folder in `TMPDIR` can stay. |

Nothing here needs `/proc`, a parent-death signal or systemd. `stop` needs no change.

## 7. The limits

| Limit | Value | Why this value | What the caller gets past it |
|---|---|---|---|
| The text | 32 KiB | The largest digest of this team had 3062 bytes, and the plugin adds about 1.3 KB | `the text is longer than 32 KiB` |
| The time for the text | 10 s | The stand-in has the whole text before it connects | `the text did not come in 10 seconds` |
| The answer | 256 KiB | The plugin uses at most 1200 characters of a redirect | `the answer is too long` |
| One call | 150 s | With the time for the text, it ends before the 180 s of the plugin | `no answer in the time limit` |
| The stand-in in all | 170 s | The same | `the service of the judge ended with no answer` |
| Calls at one time | 1 for each member | A job of the plugin makes its two calls one after the other | `another call runs` |
| Calls in one hour | 60 for each member | At most 23 jobs in one clock hour of one session, with at most two calls each | `there were 60 calls in the last hour` |

*Tried on:* the state folder of this team,
`python3 count_judge.py <repo>/.agent-team/state/default/tokeneconomizer`. Result: 452 records, at most 23 in one hour of
one session, 63 digests, the largest with 3062 bytes.

A new start of a member sets its count to zero. This limits a mistake, and is no boundary.

**The texts of errors.** The plugin writes a pause when a text matches `To authenticate|/login\b|\b[Nn]ot (?:logged|signed) in`.
The service never passes on the text of a failed call. It gives `Not logged in` only when the real `claude` said so, and
`claude gave no answer` for each other failure. A test compares each error text with this pattern.

## 8. The old pause

`start` lifts the pause, after it checked the login and before it starts the core. At that point there is a login, and no
hook of the new members runs. A step of the service would race with the first hook, which shows the warning.

- The file is `hosts/claude/sidecall.json` in the `TOKENECONOMIZER_HOME` of a member that gets the judge.
- `start` removes it only when it is a regular file of at most 64 KiB, with a JSON object whose `reason` is a text with
  `Not logged in`. The pause of this team has that text.
- A file that is a link, no JSON, or of another reason stays. `start` opens the state folder with `os.OpenRoot`, so a link
  in the path does not lead out of it. A failure to remove is a warning, and `start` goes on.
- When `start` removes the file, it prints `lifted the pause of the judge`.

**An older session of the same team that still runs** shares the state folder. Its judge has no login, so its next call
writes the pause again, and the judge of the new session is off too. The next `start` lifts it. The service does not lift
it again, because the two sessions would then make failed calls in turn. The docs say: stop the older session first.

## 9. The commands

A new group stands last in the top help, "Started by the generated files":

```text
  judge serve   make the model call of the loop guard for one member
  judge ask     pass one text to judge serve
```

```text
usage: agent-team judge serve --parent PID --claude PATH <folder>
The launch script of a member runs it. It waits for judge ask and runs claude
with one fixed call. It ends when the process PID is no longer its parent.
  --parent PID   the process of the member
  --claude PATH  the claude to run
  <folder>       the judge folder of the member
usage: agent-team judge ask <folder> [<argument>...]
The program claude in the judge folder of a member runs it. It passes the text
on standard input to judge serve, when the arguments are those of the loop
guard. It refuses each other call but --version and --help.
```

`judge ask` takes each word after the folder with no change, as `hc` does after `--`.

## 10. Tests

| Criterion | Test | The case that it must fail on | Target |
|---|---|---|---|
| T2 | `TestJudgeWithRealHook` in `internal/sourcescheck`: a real `PostToolUseFailure` hook starts the job of the plugin, with a fake `claude`. The verdict is stored. | the launch script of today, which gives the pause | `make sources-check` |
| T1, A2 | `TestAskForms`: the fixed form passes, and 16 other forms are refused, counted | a form with one word more or less | `make test` |
| T3, A3 | `TestServeCall`: arguments, folder, config folder, input and names of the variables of the real call | a service that passes on an argument or its whole environment | `make test` |
| T3 | `TestTokenNowhere`: a made-up token is in no file, argument, log or answer | a log line with the environment | `make test` |
| A4 | `TestServeLongPath`: a judge folder with a path over 108 bytes, and the modes | a socket with an absolute path | `make test` |
| A5 | `TestServeEnds`: each end of section 6, idle and in a call, counted | a service that does not look at its parent, and a call with no pipe | `make test` |
| A6 | `TestServeLimits`: each row of section 7, and each error text against the pattern of the plugin | each limit removed | `make test` |
| T4, A7 | `TestStartLiftsPause`: the reason, a link, a linked folder, no JSON, another reason, another type, no file, counted | a lift with no look at the reason | `make test` |
| A1 | `TestLaunchJudge`: the member starts in each row of the table of section 2, in `sh` and `bash`, with its arguments | a script that uses the name `claude` after the change of the `PATH` | `make test` |
| A8 | `TestNoJudgeWithoutTool`: a persona with `core_tools: {tokeneconomizer: false}` | a build that adds the stand-in for each member | `make test` |
| T5 | the golden files, `TestHelp` cases for the two commands, and `make mdlint` | an old golden file | `make test` |

The fake `claude` of the tests is a program of the test, as in `internal/session/testdata`. No test runs the real one.
The fixed form is one constant in `internal/judge`. `make sources-check` compares it with the plugin at its tested version
and at the newest one, so a changed plugin shows there first.

**Mutants.** One for each row above, and one for each of these: each condition of the launch end, the order of the search
for `claude` and the change of the `PATH`, the check of `--parent`, the kill of the group, the unlink rule of the socket,
each limit, each condition of the lift, and each word of the fixed form.

**The live run of the user** (T1), after the code. It was not tried with the fake `claude`:

```sh
agent-team start "$(agent-team build)"
# Let a member run one failing test ten times in one turn. Then:
cat .agent-team/sessions/<id>/machines/local/<member>/judge/log
ls .agent-team/state/<team>/tokeneconomizer/hosts/claude/
```

The log has a line with `answer`. The second folder has no `sidecall.json`. The member shows no warning about a login.

## 11. Files and commits

| Commit | Files |
|---|---|
| 1. The commands | the new package `internal/judge` (service, stand-in, lift), `cmd/agent-team/commands.go` and `help.go` with their tests, `CLAUDE.md` (package map), ADR 0062 with its index row and the notes in ADR 0002 and ADR 0053, `docs/20-config-generator.md` (section 10) |
| 2. The members use them | `internal/session/launch.go`, `session.go` and `open.go` (a member names its TokenEconomizer state), `internal/teamcore/start.go`, `host.go` and `variables.go`, `internal/project/project.go` and `internal/resolve/capability.go` (the reserved name `AGENT_TEAM_PROGRAM`), the tests, the golden files, `internal/sourcescheck`, the docs below, and `B-274` to `done/` with `make index` |

The golden files change with `AGENT_TEAM_UPDATE_GOLDEN=1 go test ./internal/session/`: each `launch`, its hash in
`manifest.json`, and one new `judge/bin/claude` for each member. An older session has no judge and still starts.

**The sentences that change.** The searches are those of the brief, without `testdata`, research, plans and closed items.

| Search | Change | Keep, with the reason |
|---|---|---|
| `claude\s+-p\s+--safe-mode`, 3 hits | `docs/20-config-generator.md:834` | `0002-core-tools.md:76`: decision text, so its status line gets the note. The plan of 2026-12-09 is a record. |
| `CLAUDE_CODE_OAUTH_TOKEN` | `docs/20-config-generator.md:355` (`start` also sets `AGENT_TEAM_PROGRAM`), `docs/40-orchestrator.md:289` (the lift), `internal/resolve/capability.go:259`, `B-274` | `README.md:26`, `docs/07-user-guide.md:107`, `help.go:155`: the user gives the token as before. `docs/20-config-generator.md:743`, `docs/40-orchestrator.md:1189`, `B-007`, `B-238`: other rules. `0053-start-and-stop.md:62`: decision text. The constant in `host.go:32`, the comment in `start.go:102` and the tests stay true. |
| `launch\s+script` | `docs/20-config-generator.md:359` and section 9.2 (the service and the `PATH`), the tree of section 9, `launch.go:62` and `:108` | `docs/20-config-generator.md:720`, `:1683`, `:3749`, `README.md:55`, `:62`, `docs/30-team-workflow.md`, `docs/35-member-messages.md`, `B-011`, `B-014`, `B-029`, `internal/claude/claude.go:66`, `launch.go:20` and `:25`, `start.go:301`: the script still does this. The ADRs are records. The tests stay. |
| `\bB-274\b` | the index, by `make index` | `B-216.md:122` and `B-287` stay true. |

The status lines of `docs/20-config-generator.md` and `docs/40-orchestrator.md` name ADR 0062.

### ADR 0062 in short

**Title:** A service makes the model call of the loop guard. **Amends:** ADR 0002 (how the judge logs in) and ADR 0053
(what the launch script starts, and what `start` changes in the state folder).

**Decision:** sections 1 to 8 of this plan, in short, with the accepted cost.

| Choice | Reason |
|---|---|
| A service with the token, and a stand-in with none | Claude Code removes the token from a hook. The plugin finds `claude` on the `PATH`, so it needs no patch. |
| One fixed form, compared word by word | A list of allowed flags can grow into a wider call with the next plugin. |
| A new empty config folder for each call | The settings of a shared folder can change where the call sends its login. |
| A relative socket in the session folder | A path in a temporary folder can be too long too, and a file there stays behind. |
| The service looks at its parent | It works on Linux and macOS. An open file that `claude` inherits can also pass to its children. |
| `start` lifts the pause | It runs before each hook, one time for each start. |
| The path of `agent-team` comes from `start` | The `PATH` can have another version, and the build output must not depend on the computer. |

**Rejected ideas:**

- A helper that gives the login or an API key to the call (`apiKeyHelper`): a member could use it too.
- A hook of the type `prompt`: it asks the model at each event, and it changes the upstream project.
- To turn the model calls off: the owner wants no function turned off.
- The token on the standard input of the service: its environment would not have it, but each call needs it there.
- A service in Python in the session folder: a second language for a program with processes and limits.
- One service for the team: its end would need the state of all members.

## 12. Open points

1. **The trial.** The automatic check of the permission mode refused its run on 2026-12-29. It gave the reason
   "Undermining Oversight". The user decides if it runs. Without it, D2 and D3 of the brief are not met.
2. **The real `claude` with the call of section 4.** No member may run it. Before the code, the user runs this block in a
   terminal that has the token. The answer must have `"is_error":false`:

   ```sh
   d=$(mktemp -d) && mkdir "$d/config" "$d/cwd" && printf '{"mcpServers":{}}' >"$d/mcp.json" &&
   (cd "$d/cwd" && echo 'Answer with the word yes.' | CLAUDE_CONFIG_DIR="$d/config" claude -p --output-format json \
     --max-turns 1 --tools "" --strict-mcp-config --mcp-config "$d/mcp.json" --model haiku \
     --no-session-persistence --safe-mode --setting-sources user)
   ```

3. **An interactive member** with the stand-in first on its `PATH`: does Claude Code show a warning about its own
   installation, or start `claude` from the `PATH` itself? The live run shows it.
4. **macOS.** The parent check, `setsid` and the kill of the group are in POSIX, but no run on macOS shows them. A start of
   `platforms.yml` needs the approval of the owner.

## Self-check

| Item | Result |
|---|---|
| Each rule has one home | The behavior goes to sections 9.2 and 10 of the generator design, the lift to section 5.2 of the orchestrator design, and the reasons to ADR 0062. The fixed form and the limits are constants in `internal/judge`. |
| Each task has a criterion and a test that fails first | Section 10 has a row for each of T1 to T5 and A1 to A8, with its failing case. T1 also needs the live run. |
| Each count is computed | The counts of section 7 come from `count_judge.py`. The 3 hits of the first search come from `scripts/same-kind.sh`. The 16 refused forms are counted in the trial code, which did not run. |
| Each changed file and its dependents are listed | Section 11, with the four searches of the brief. |
| Not done | The trial, so each statement about a run of the new parts is open (section 12). |

Where each point of the brief is: A1 in section 2, A2 in 3, A3 in 4, A4 in 5, A5 in 6, A6 in 7, A7 in 8, A8 in 1, and A9 in
9 to 11.
