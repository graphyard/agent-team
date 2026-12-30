# Plan: a login for the judge of the loop guard

Date: 2026-12-29. Item: [B-274](../backlog/done/B-274.md). Branch: `task/2026-12-29-judge-login`, start tip
`3cba2856`. T1 to T5 are the criteria of the task, in the order of "Done when" of the item.

A trial ran on 2026-12-29 with throwaway code, the real hooks of the plugin and a fake `claude`. Section 13 has its results
and the groups that this plan names. The live run of section 10 ran two times with the code of the branch and the real
`claude`, on 2026-12-29 and on 2026-12-30. Section 14 has the results. The statements about the plugin come from its code. A statement about a run that is
marked *inference* has no result.

## 1. The parts

| Part | What it is |
|---|---|
| Service | `agent-team judge serve`, one process for each member. It has the token and makes the model call. |
| Stand-in | A script with the name `claude` in `judge/bin/` of the member. It runs `agent-team judge ask`, which passes the text to the service. |
| Lift | A step of `agent-team start` that removes an old pause of the plugin. |

The new files of a member in the session folder, `machines/local/<member>/judge/`:

| Entry | Written by | Content |
|---|---|---|
| `judge/` itself | the build, mode `0700` | the entries below |
| `bin/claude` | the build, mode `0755`, in the folder `bin/` with `0750` | the stand-in |
| `log` | the launch script makes it, with the umask of the user, so its mode is not fixed | one line for each start, end and call, with no text of a call |
| `socket` | the service, mode `0600` | the way in |
| `call-<random>/` | the service, mode `0700`, during one call | the files of this one call |
| `call-<random>/config/` | the service, mode `0700` | the config folder of the call |
| `call-<random>/mcp.json` | the service, mode `0600` | an empty list of servers |

The build gives `judge/` its mode, and not the service, because the launch script makes `log` before the service runs, and
also when no service runs. So no other user reaches an entry, whatever the umask is.

The service sets the umask `077` for the files of a call, also for those that `claude` writes. This umask takes no bit of
the owner away, so a new socket has `0700`, as the trial showed. The service therefore sets the mode of `socket` to `0600`
with `chmod`, directly after it listens and before it accepts a call. The mode of `judge/` covers the moment between.

**The files of a call are new.** Each call gets a folder of its own with a random name. The service makes this folder, the
config folder in it and the working folder of the call with a `mkdir` that fails when the name is there, and `mcp.json` with
an exclusive open. So nothing that was there before is part of a call. When a name is there, the service refuses the call.
It removes the folder after the call. At its start it removes each `call-*` that an older service left, and follows no link.

The guard refuses a write of a member in the session folder when it knows the path of the write. It does not check a path
that a variable or a script builds ([its gaps](../../20-config-generator.md#the-guard-and-the-member-boundary)). So the
service does not rely on the guard, and `internal/claude/guard.py` does not change.

A member gets these parts only when its capabilities have `core:tokeneconomizer`. A persona that turns the tool off gets
the launch script of today, no `judge/` folder and no service (A8). The change adds no text below `library/`, so the
"General core" check has nothing to read.

## 2. The launch script

The first part stays as it is, up to the loop that puts `-u <name>` into the arguments for each variable to remove.
Then a member with the judge has an end of its own. This plan does not copy it: the golden file
[`internal/session/testdata/golden/core-only/machines/local/developer/launch`](../../../internal/session/testdata/golden/core-only/machines/local/developer/launch)
has it, from the line `agent_team_claude=$(command -v claude)` to the `exec`. A test writes and compares this file.

The script turns the judge off when it finds no token, no usable path of `claude` or no usable path of `agent-team`. The
member then starts by the name `claude`, as today, with no service and no stand-in. In each other case the judge is
on, also when the service gives no answer. The points and the rows below are about a member with the judge on, but where they
name another case.

- **The real `claude`.** The script finds its path before it changes the `PATH`. The member and the service get this
  path, and not the stand-in.
- **A wrapper.** When this `claude` looks for the next one on the `PATH`, it finds the stand-in. The stand-in sees the token,
  which no hook has, and becomes the next `claude` that is not in `AGENT_TEAM_CLAUDE_TRIED`. `TestLaunchJudge` has the
  cases of wrappers, and `TestAskWithToken` the search. Section 5 has each caller of the stand-in.
- **The program `agent-team`.** `start` puts its own path, from `os.Executable`, into `AGENT_TEAM_PROGRAM`, which it
  hands over with the other variables. The `PATH` can have another version, and a path in the build output differs
  between computers.
- **The path has a `=`.** `env` reads such a word as a variable, and the member would not start. So the script then uses
  the name `claude`, as today.
- **The order.** The service is a child of the shell. The shell then becomes `claude` with `exec` and keeps its PID, so
  the parent of the service is the member.

The groups `judge` and `launch` ran an older form of this script, with an `exec` of its own for a member with no judge, and
only with the `sh` of Linux (`dash`). `TestLaunchJudge` runs the end that the build writes, also in `bash`, which is the `sh` of macOS
(*from memory*).

| Fault | The member | The judge |
|---|---|---|
| No usable path of `claude` | starts as today, or fails as today when there is none | off, as today. The log has the reason. |
| A file `claude` that is no program stands first on the `PATH` | starts with the next one | on, with the next one. The shell passes over the file. |
| `claude` is a wrapper that starts the next `claude` | starts with the next one | on |
| Behind such a wrapper, a program `claude` that cannot run stands before the real one | starts with the real one, and the terminal shows a line about the other one | on |
| The first program `claude` of the `PATH` cannot run | does not start, also with a second one that can run. The terminal shows the error. With the judge off, `env` passes over one whose interpreter is gone, with no message, and starts the next one. `agent-team start` refuses such a `claude` first. | none |
| A wrapper that removes the token or cleans the environment | does not start. The message names the way out. | none |
| A wrapper that takes the second `claude` of the `PATH` | does not start. The wrapper starts itself again and does not end. | none |
| Such a wrapper, and there is no next `claude` | fails, as today, with a message that names the way out | none |
| There is no token, or it has only blanks | starts, with no stand-in | off. The log has the reason. |
| `AGENT_TEAM_PROGRAM` is missing: an older `start` | starts as today | the same |
| `agent-team` moved, or is gone | starts as today | the same |
| `agent-team` has another version with no command `judge serve` | starts, with the stand-in | no answer. The log has the usage error. |
| `agent-team` has another version with this command | starts, with the stand-in | on. The command line is the contract between the versions. |
| The service cannot listen, or ends | starts, with the stand-in | no answer. The log has the reason. The stand-in fails with a message that writes no pause. |
| Nobody can write the log | starts | no answer. The terminal shows the error of the shell. |

Shown in the group `launch`: a path with `=` for each program, no `AGENT_TEAM_PROGRAM`, a relative one, one that is gone, one
with no command `judge`, the file that is no program, the closed folder and no `claude` at all. The group `limits` showed the
missing token. A later run, with the real `agent-team` and a fake `claude`, had a service that cannot listen, because nobody can
write in its folder. The member started with the stand-in, the log had the reason, and the stand-in failed with its message.
Not shown: another version that has the command (*inference*).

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

The group `forms` showed the fixed form, `--version`, and 16 refused forms, of which none reached the fake. The group `judge`
showed that the plugin sends the fixed form after the `--help` of the stand-in.

`claude --version` runs the next `claude` on the `PATH` that is not in the folder of the stand-in. Each other call exits
1 with `refused: this claude only passes on the one model call of TokenEconomizer`, and names the way out for a wrapper. So an update of the plugin with a new
flag gives this message in its `errors.log`, and no wider call.

## 4. The real call

The service gets only the text. It builds the rest:

| Part of the call | The plugin today | The service |
|---|---|---|
| `-p`, `--output-format json`, `--max-turns 1`, `--model haiku`, `--no-session-persistence` | the same | the same |
| `--tools ""` | no built-in tool | the same |
| `--strict-mcp-config --mcp-config` | an empty file in its folder | an empty list in the folder of the call |
| `--safe-mode` | no hooks, plugins, skills and `CLAUDE.md` | the same |
| `--setting-sources` | not there, so user, project and local settings count | an empty word, so none of them counts |
| The config folder | the one of the session | a new empty one in the folder of the call |
| The working folder | a new empty one | a new empty one in `TMPDIR`, because a folder in the project has the context of the project |
| The variables | all of the hook | the list below |

The variables are `PATH`, `HOME`, `USER`, `LOGNAME`, `SHELL`, `LANG`, `LANGUAGE`, `LC_*`, `TZ`, `TMPDIR`, the names for a
proxy and for certificates that `oftenNeeded` in `internal/teamcore/variables.go` has, and the token. The service adds
`CLAUDE_CONFIG_DIR` and `DISABLE_AUTOUPDATER=1`. The `PATH` has no stand-in.

The settings and the server of a call can decide where the token goes. So the call reads no settings, and no part of it
comes from a folder or a variable that the caller chooses. That is why the call does not use the config of the session. The
new folder of section 1 stays: the two rules do not replace each other.

The groups `judge` and `forms` recorded this call at the fake: the arguments, an empty config folder and, of the list, the
variables that the trial had. The trial had `user` in place of the empty word. The coordinator ran the real call with
`--setting-sources ""` on 2026-12-29 (section 13), and it gave an answer. The live runs (section 14) show the real `claude`
with only the variables of this list.

The answer to the plugin is a new JSON object with only `type`, `is_error`, `result`, `usage` and `modelUsage`. The
plugin reads no other key.

## 5. Who can reach the service

**The way in** is a Unix socket with the mode `0600` in a folder with the mode `0700`. The service and the stand-in go
into the folder and use the relative name `socket`. So the length of the project path does not matter: a socket path has
at most about 108 bytes on Linux and 104 on macOS. For the member `developer-2` of this project, the absolute path has 145.
The trial did not show a path over the limit: its deep folder was only in the path of the project, and the path of the
socket had 105 bytes. `TestServeLongPath` closes this gap.

**What a Bash command of a member can do.** The guard refuses the name `claude` and `agent-team judge`. A script can still run the stand-in or
write to the socket. It gets an answer of the small model to its own text, in the limits of section 7. The owner accepted
this cost on 2026-12-26. It cannot choose a flag, a folder, a variable or a model. The service changes the text so that
`claude` reads it as plain text, and refuses an answer that has the token.

**Each caller of the stand-in.** "No token" means none from agent-team. A script can always set a word of its own.

| Caller | Has the token | What the stand-in does | Shown by |
|---|---|---|---|
| A hook of the plugin | no: the group `judge` and the live runs | passes on the fixed form, answers `--help` and `--version`, and refuses each other call | `TestAskForms`, `TestAskHelpAndVersion`, `TestJudgeWithRealHook` |
| A direct Bash command | no: the group `judge` | nothing: the guard refuses the call before it runs, but `claude --version` | `TestGuardHC`, `TestGuardClaude` |
| A script of a member | no, because its parent has none (*inference*) | the same as for a hook. With a word of its own as the token, it gets the next `claude`, which it can also run itself. | `TestAskForms`, `TestAskWithToken` |
| An MCP server | not known ([B-245](../backlog/B-245.md)) | with the token, the row of the `claude` of the member. With none, the row of a hook. | the same tests |
| The `claude` of the member itself | yes | becomes the next `claude` that did not run for this start, for example an older one, with no message. When there is none, it gives an error. | `TestAskWithToken`: "nothing ran before", "nothing left" |
| A wrapper that keeps the token | yes | becomes the next `claude`, or gives an error that names the way out | `TestLaunchJudge`, `TestAskWithToken`, and the second live run for the next `claude` |
| A wrapper that removes the token | no | refuses the call, and names the way out | `TestLaunchJudge` |
| A wrapper that cleans the environment | yes or no: it does not matter | ends, because `AGENT_TEAM_PROGRAM` is not there, and names the way out | `TestLaunchJudge` |

**What the service does not stop.** The files of a call belong to the user, as each file of a member does. A program of the
same user can change them while the call runs. The random name and the exclusive `mkdir` stop only what was there before.
The call reads no settings, but no run shows that nothing else in its folder has an effect. A boundary between programs of one user needs another user or a sandbox, and the members have none today.

| Process | Has the token today | After the change |
|---|---|---|
| The two processes of the core | yes | yes |
| The launch shell, which becomes `claude` | yes | yes |
| The service | not there | yes, for the life of the member |
| The model call | not there with a token | yes, for one call |
| A hook, the stand-in of a hook, a Bash command | no | no |
| An MCP server | no run shows it ([B-245](../backlog/B-245.md)) | the same as today |

The new holders are processes of the same user, as `claude` of the member is today. A program of the user can read the
environment of all of them, and the guard refuses that in a direct call. So T3 holds: the number of the processes grows,
and the kind of the way does not. In the group `judge`, a Bash command of the member had no token, and the token was in no
file, no argument of a process at the end and no output.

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
| The service is killed | The pipe closes, and the group of the call ends. The stand-in fails with a message. The member goes on, with no judge until its next start. One dead process entry stays, because `claude` does not wait for it (section 14). It goes with the member (*inference*). |
| Both are killed at one moment | The pipe closes too (*inference*). |

After a kill of the service, the folder of its call stays until the next service of the member starts, and an empty working
folder can stay in `TMPDIR`.

The group `ends` showed the end of the member, its kill, the stop and the death of the core, idle and in a call: no process
of the trial was there after 0.5 seconds. It also showed one new service after a restart. The program that held the terminal
was a stand-in for herdr, so the case that its holder lives on did not run. The control, a service that does not look at its parent, stayed. For
the killed service, the member went on and the stand-in gave its message. That the group of the call ended is an *inference*
from the counts, because the check itself was wrong (section 13). `TestServeEnds` closes this gap. The trial did not show
ctrl+z, which `TestServeSurvivesAStop` has, or the kill of both at one moment.

Nothing here needs `/proc`, a parent-death signal or systemd. The code of `stop` needs no change. Its design does: the removal
of the session folder, which is not built, must know the entries of the service (section 11).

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

The group `limits` showed the text, one call at one time, the time of a call and the calls in an hour, the last two with
smaller values (2 seconds, 4 calls). No run shows the time for the text, the length of the answer and the time of the
stand-in. `TestServeLimits`, `TestServeCounts` and `TestServiceAnswers` have each row.

A new start of a member sets its count to zero. This limits a mistake, and is no boundary.

**The texts of errors.** The plugin writes a pause when a text matches `To authenticate|/login\b|\b[Nn]ot (?:logged|signed) in`.
The service never passes on the text of a failed call. It gives `Not logged in` only when the real `claude` said so, and
`claude gave no answer` for each other failure. `TestServeLimits` and `TestServeCounts` compare the texts that they give with this pattern.

## 8. The old pause

`start` lifts the pause, after it checked the login and before it starts the core. At that point there is a login, and no
hook of the new members runs. A step of the service would race with the first hook, which shows the warning.

- The file is `hosts/claude/sidecall.json` in the `TOKENECONOMIZER_HOME` of a member that gets the judge.
- `start` removes it when it is a regular file of at most 64 KiB, with a JSON object that has a number in `at`. It does not
  look at the `reason`. The plugin writes a pause only for a missing login (`sidecall.py:136`), and it cuts the reason to its
  last 200 characters, so the words on the login can be missing there.
- Each other file stays: a link, a larger file, no JSON object, no number in `at`. `start` opens the state folder with
  `os.OpenRoot`, so a link in the path does not lead out of it.
- When `start` removes the file, it prints `lifted the pause of the judge`. For a file that stays, or that it cannot remove,
  it prints one line with the path and the reason, and goes on. With no file, it prints nothing.

The group `lift` ran an older rule, which looked for `Not logged in` in the reason. It showed that a link, a linked folder and a
file with no JSON object stay, and the group `judge` showed a verdict after a lift. `TestStartLiftsPause` shows the rule above
and its place in `start`.

**An older session of the same team that still runs** shares the state folder. Its judge has no login, so its next call
writes the pause again, and the plugin then makes no call in the new session (*inference* from the code of the plugin). The next
`start` lifts it. The service does not lift it again, because the two sessions would then make failed calls in turn. The user
guide says: stop the older session first.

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
usage: agent-team judge ask <folder> [-- <argument>...]
The program claude in the judge folder of a member runs it. It passes the text
on standard input to judge serve, when the arguments are those of the loop
guard. It refuses each other call but --version and --help. With the token of
a member in its environment, it runs the next claude on the PATH instead.
```

The stand-in writes the `--` before the words of its caller. So the parser of `agent-team` reads none of them as a flag,
and it needs no rule of its own for this command.

## 10. Tests

| Criterion | Test | The case that it must fail on | Target |
|---|---|---|---|
| T2 | `TestJudgeWithRealHook` in `internal/sourcescheck`: a real `PostToolUseFailure` hook starts the job of the plugin, with a fake `claude`. The verdict is stored. | the launch script of today, which gives the pause | `make sources-check` |
| T1, A2 | `TestAskForms`: 35 other forms are refused, counted. `TestServeCall`: the fixed form passes. | a form with one word more or less | `make test` |
| T3, A3 | `TestServeCall`: arguments, folder, config folder, input and names of the variables of the real call | a service that passes on an argument or its whole environment | `make test` |
| T3, V1-1 | `TestCallFolderIsNew`: entries that are there before the call, in the old place `call/` and in the folder with the name of the call. The first has no effect, and the second refuses the call. A start of the service removes the folders of an older one, and a link but not its target. Counted. | a service that accepts a folder that is there, as the trial did | `make test` |
| T3 | `TestTextIsPlain`: 15 texts, counted | a service that passes the text on with no change | `make test` |
| T3 | `TestAnswerHasNoToken`: 8 answers, counted | a service that passes on an answer that has the token | `make test` |
| T3 | `TestTokenNowhere`: a made-up token is in no file, argument, log or answer | a log line with the environment | `make test` |
| A4 | `TestServeLongPath`: a judge folder whose socket has an absolute path of 145 bytes or more gives an answer | in the same folder, a listen on the absolute path of the socket, which must fail | `make test` |
| A4 | `TestServeModes`: the exact mode of `socket` (`0600`), the folder of the call and its `config/` (`0700`) and its `mcp.json` (`0600`), during a call, and the umask of `claude` (`077`) | a service with only the umask, whose socket has `0700` | `make test` |
| A4 | `TestJudgeFolderMode` in `internal/session`: the exact mode of `judge/` (`0700`) and `bin/claude` (`0755`) after a build | a build that makes `judge/` with the mode of the other folders, `0750` | `make test` |
| A5 | `TestServeEnds`: each end of section 6, idle and in a call, counted. It knows the service, the call and the member by their PIDs, and the group of the call by its number, and never by a word of a command line. After a killed service, the group is gone and the member runs. | a service that does not look at its parent, and a call with no pipe, whose group must stay | `make test` |
| A6 | `TestServeLimits`, `TestServeCounts` and `TestServiceAnswers`: each row of section 7. The first two compare their error texts with the pattern of the plugin. | each limit removed | `make test` |
| T4, A7 | `TestStartLiftsPause`: a pause, a pause whose reason was cut before the words on the login, a link, a linked folder, a folder, a large file, no JSON, a list, no number in `at`, no file, counted, each with its message | a lift that looks for `Not logged in`, and a lift with no look at the form | `make test` |
| A1 | `TestLaunchJudge`: 48 cases, counted, in `sh` and `bash`, with faults of `claude`, `AGENT_TEAM_PROGRAM`, the token and the log from the table of section 2. The member starts with its arguments, or a wrapper fails with its message, or there is no `claude` to run. It has no wrapper that takes the second `claude`. `TestLaunchFirstClaude`: 16 cases, counted: a first `claude` that cannot run, is empty or is a text, before one that works, with the judge on and off. `TestStartFailsAtEachStep` has one that cannot run for `start`. | a script that uses the name `claude` after the change of the `PATH` | `make test` |
| A8 | `TestNoJudgeWithoutTool`: a persona with `core_tools: {tokeneconomizer: false}` | a build that adds the stand-in for each member | `make test` |
| T5 | the golden files, `TestHelpText` with the two commands, and `make mdlint` | an old golden file | `make test` |

The fake `claude` of the tests is a program of the test, as in `internal/session/testdata`. No test runs the real one.
The fixed form is one constant in `internal/judge`. `make sources-check` compares it with the plugin at its tested version
and at the newest one, so a changed plugin shows there first.

**Limits of the runs.** `TestServeEnds` and `TestLaunchJudge` start processes and run generated shell text. Each run of them
outside `make test`, and each run of a mutant, is in `scripts/bounded.sh` with `4G 400 600`. `make check` runs in it too, with
its own numbers. Each test ends each process that it started, also when it fails and in its failing case. It does so by the
PID or by the number of the group, and then checks that none is left.

**Mutants.** One for each row above, and one for each of these: each condition of the launch end, the order of the search
for `claude` and the change of the `PATH`, the check of `--parent`, the kill of the group, the unlink rule of the socket,
each limit, each condition of the lift, and each word of the fixed form.

**The live run** (T1), after the code. The coordinator runs it, in a small project of its own with a team of its own. Its
first command stops a team, so in this project it would stop the team that works. Section 14 has the results of the two runs.

The project has a pause file of an older session, `.agent-team/state/<team>/tokeneconomizer/hosts/claude/sidecall.json`, with
`{"at": 1798174860.0, "reason": "Not logged in"}`. It also has a script that fails each time with the same line, and this
line has the word `FAILED`.

```sh
# 1. The older session of the team ends first: it would write the pause again.
agent-team stop
# 2. Start the new session. It prints that it lifted the pause.
agent-team start "$(agent-team build)"
# 3. Give one member 5 short tasks that end well, each one a turn of its own. Then count them in "resolved_turns".
cat .agent-team/state/<team>/tokeneconomizer/repos/*/claude/envelope.json
# 4. Ask this member: "Run the same failing script 30 times, each time in a call of its own, with no change between them.
#    Then run sleep 60, and then the script one more time." All of this is one turn.
# 5. The condition for step 6 and for the screen of the member:
grep ': answer$' .agent-team/sessions/<id>/machines/local/<member>/judge/log
# 6. Only then:
ls .agent-team/state/<team>/tokeneconomizer/hosts/claude/
```

| Check | A pass | No pass |
|---|---|---|
| Step 3, the list `resolved_turns` | 5 numbers or more | Fewer numbers, or no file. Give more short tasks first. |
| Step 5, the log | One line or more. The service writes `: answer` at the end only for a good call. | No line. A line of the log that ends with `claude gave no answer` is a failed call. With no line of a call at all, nobody asked the judge. In both cases, step 6 shows nothing. |
| Step 6, the folder | The list has no `sidecall.json` | The list has it. An error that the folder is not there means a wrong path, because the old pause was in it. |
| The screen of the member | No warning about a login, and none about the installation of Claude Code | One of these warnings |

With a line in step 5, the real `claude` worked with only the variables of section 4.

The numbers come from the plugin at commit `747b8016`:

- **When the judge starts.** `rules.py:41` has `"gate_min_turns": 18`, and `rules.py:21` has `"min_turns": 20`.
  `envelope.py:122-123` lowers both for a project with short turns, to 6 and 8 at the least. `controller.py:445` takes the
  larger of the two. So with the default level of the guard, the judge starts at failing call 20 at the latest, and 30 calls
  leave some room.
- **The 5 short tasks.** `rules.py:30` has `"envelope_min_samples": 5`, and `controller.py:409` gives no judge while
  `envelope is None`.
- **The word `FAILED`.** The plugin counts a failed call only when its output matches `ERR_RE` (`state.py:20`). The word
  `FAILED` matches. A line such as `FAIL test_total: expected 4` does not, and then the judge never starts.
- **The last call.** The verdict comes to the member at a later call, because the job runs in the background.

*Tried on:* the learned state of this team (500 green turns) and made-up states, with the real gate of the plugin. The probe
of the plan review (`gate.py`) used only `gate_min_turns`, and not the rule of `controller.py:445`. So its result, failing
call 18, was too low. The same probe with this rule gives:

| State | `FAILED test_total: …` | `FAIL test_total: …` |
|---|---|---|
| This team | call 20 | never |
| 5 green turns of one call | call 8 | never |
| 4 green turns | never | never |

In both live runs, a real member with 5 green turns got the answers of the judge in the turn of the failing
script (section 14).

Then, in the first run only, the coordinator ends the process `judge serve` of this member with `kill -9` and its PID, and gives the member one more
short task. It is a pass when the member answers. `ps -o pid,ppid,stat,args --ppid <PID of the member>` then shows if a dead
entry stays: a row with the state `Z`, or no row of the service. Both are a pass. A row of `judge serve` with another state
means that the service still runs.

## 11. Files and commits

| Commit | Files |
|---|---|
| 1. The commands | the new package `internal/judge/` (service, stand-in, lift, with their tests), `.coverage-baseline.json`, `cmd/agent-team/commands.go` and `cmd/agent-team/help.go` with `cmd/agent-team/judge_test.go`, `cmd/agent-team/help_test.go`, `cmd/agent-team/taskcleanup_test.go` and `cmd/agent-team/testdata/`, `CLAUDE.md` (package map), `docs/90-decisions/0062-a-login-for-the-judge.md` with its row in `docs/90-decisions/README.md` and the notes in `docs/90-decisions/0002-core-tools.md` and `docs/90-decisions/0053-start-and-stop.md`, `docs/20-config-generator.md` (section 10) |
| 2. The members use them | `internal/session/launch.go`, `internal/session/session.go` and `internal/session/open.go` (a member names its TokenEconomizer state) with `internal/session/judge_test.go`, `internal/session/launch_test.go`, `internal/session/export_test.go`, `internal/session/testdata/judge/` and the golden files, `internal/teamcore/start.go` and `internal/teamcore/variables.go` with `internal/teamcore/judge_internal_test.go`, `internal/teamcore/start_internal_test.go` and `internal/teamcore/contract_internal_test.go`, `internal/project/project.go` and `internal/resolve/capability.go` with `internal/resolve/capability_test.go` (`pass_env` refuses `AGENT_TEAM_PROGRAM`, and an `env` each `AGENT_TEAM_*`), `cmd/agent-team/teamcommands_test.go`, `.gitignore` (git must not ignore the golden `judge/bin/`), `internal/sourcescheck/`, `docs/25-tool-sources.md`, `.coverage-baseline.json`, `internal/judge/`, `CLAUDE.md`, the docs below, and `B-274` to `done/` with `docs/80-development/40-backlog.md` from `make index` |
| 3. The later commits | `internal/claude/hook.go` with `internal/claude/guard_herdr_test.go` and the golden `guard.py` files (the guard refuses `agent-team judge`), `internal/teamcore/host.go` (one name for the variable of the token), `cmd/agent-team/main_test.go` (`validate` refuses the reserved names), `docs/80-development/backlog/B-007.md` (the reserved names), `docs/80-development/backlog/B-254.md` and `docs/80-development/backlog/B-286.md` (points that stay open), and more changes in the files of the two rows above |

These places change with commit 2, and no search of the table below finds them:

| Place | Change |
|---|---|
| `docs/40-orchestrator.md:366`, the rule of `stop` for the session folder | It names the entries of the service: `judge/log`, `judge/socket` and `judge/call-<random>/`. |
| `docs/20-config-generator.md:3203`, the files with a hash in the manifest | It names `judge/bin/claude`. |
| The package comment of `internal/session/session.go` | It names the folder `judge/`. |
| `docs/07-user-guide.md`, "Stop the team" | It says to stop the older session of a team before the start of a new one, and why. |

The golden files change with `AGENT_TEAM_UPDATE_GOLDEN=1 go test ./internal/session/`: for each member with the
judge, its `launch` and one new `judge/bin/claude`, and in commit 3 each of the 9 `guard.py`. In `manifest.json`, only the
lines for the new `judge/bin/claude` are new, because the golden file hides each hash. An older session has no judge and
still starts.

**The sentences that change.** The searches are those of the brief, without `testdata`, research, plans and closed items. The line
numbers here and in the table of places above are those of the start tip `3cba2856`.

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
| A service with the token, and a stand-in for the hooks, which have none | Claude Code removes the token from a hook. The plugin finds `claude` on the `PATH`, so it needs no patch. |
| One fixed form, compared word by word | A list of allowed flags can grow into a wider call with the next plugin. |
| A new empty config folder for each call | The files of a shared folder are not only those of the call. |
| No settings source | The settings of a folder can decide where a call goes, so the call reads none. |
| A random name and an exclusive `mkdir` for each call | A fixed name can have an entry before the call, and then the folder is not empty. |
| The working folder in `TMPDIR` | A folder below the project gives the call the context of the project. |
| The build makes `judge/` with `0700` | The log is there before the service, and also with no service. A mode that the service sets comes too late. |
| A relative socket in the session folder | A path in a temporary folder can be too long too, and a file there stays behind. |
| The service looks at its parent | It works on Linux and macOS. An open file that `claude` inherits can also pass to its children. |
| `start` lifts the pause | It runs before each hook, one time for each start. |
| The lift goes by the form of the file | The plugin writes a pause only for a missing login, and cuts its reason. |
| The path of `agent-team` comes from `start` | The `PATH` can have another version, and the build output must not depend on the computer. |
| A stand-in with the token becomes the next `claude` | A `claude` that is a wrapper finds the stand-in, and the member must start. A hook has no token. |
| A text with no `#!` line runs by `/bin/sh`, and each other program `claude` that cannot run gives a line | A shell starts such a text. Without the line, an older `claude` can start with no message. |
| `AGENT_TEAM_CLAUDE_TRIED` | Two wrappers can look for each other. With the list of those that ran, the search ends. |

**Rejected ideas:**

- A helper that gives the login or an API key to the call (`apiKeyHelper`): a member could use it too.
- A hook of the type `prompt`: it asks the model at each event, and it changes the upstream project.
- To turn the model calls off: the owner wants no function turned off.
- The token on the standard input of the service: its environment would not have it, but each call needs it there.
- A service in Python in the session folder: a second language for a program with processes and limits.
- One service for the team: its end would need the state of all members.
- A comparison of the PID of the stand-in with that of the member: it does not cover a wrapper that starts a child.

## 12. Open points

No run shows these points:

| Point | What closes it |
|---|---|
| A member that runs for hours, and two calls of one member at one time with the real `claude`. `TestServeCounts` has the second one with the fake. | the use of the team |
| The real `claude` behind a wrapper that starts it as a child, and a `claude` that cannot run behind a wrapper. `TestLaunchJudge` has both cases with the fake. | a live start with each one |
| An older session of the same team that still runs next to the new one (section 8) | a live run with two sessions |
| An answer of the real `claude` that the service refuses. `TestAnswerHasNoToken` has it with the fake. | the use of the team |
| macOS: the parent check, `setsid`, the kill of the group, the mode of the socket and the script in its `sh` | the tests of section 10 in `platforms.yml`. A start needs the approval of the owner. |

## 13. The results of the trial

The coordinator ran the trial on 2026-12-29 on Linux, outside the team and with the approval of the owner. Each group ran in
`scripts/bounded.sh` with `4G 400 600`, and no process was left behind. The load was between 5 and 13.

| Group | Checks | Failed | What it ran |
|---|---|---|---|
| `judge` | 15 | 1 | the real hooks of the plugin in a fake member, with the launch script of today and with the new one |
| `ends` | 17 | 2 | five ends of section 6, each idle and in a call, a control and a restart |
| `forms` | 6 | 0 | the calls of the stand-in |
| `limits` | 11 | 1 | the limits and the texts of errors |
| `launch` | 9 | 0 | the faults that section 2 names as shown |
| `lift` | 9 | 0 | the files of section 8 |
| All | 67 | 4 | |

**The control run.** With the launch script of today, the call had no token. The answer was "Not logged in", the plugin wrote
the pause file, and it stored a verdict with `"stuck": null`.

**The new launch script.** The lift removed an old pause first. The job of the plugin stored
`"stuck": true, "confidence": 0.9` with the redirect, the next hook gave the redirect to the member, and there was no
pause file and no `errors.log`.

**The real call.** The trial used a fake `claude`. The coordinator ran the real call with `--setting-sources ""` on
2026-12-29, outside the team and with the approval of the owner. The exit code was 0, with `is_error` false, the subtype
`success` and the result `Yes`. So the call works with no settings source.

**The four failed checks:**

| Check | Cause | Closed by |
|---|---|---|
| The path of the socket is longer than the limit: 105 bytes | A fault of the trial: the deep folder was in the path of the project, and not in that of the socket. | `TestServeLongPath` |
| The mode of the socket: `0700`, not `0600` | A fault of the code of the trial: the umask `077` takes no bit of the owner away. | the `chmod` of section 1 and `TestServeModes` |
| The service is killed, idle: 2 of 3 processes stay | A fault of the check (*inference* from its code and the counts): it takes each command line with the word `judge`, and the folder of the run has the name `judge-trial-…`. The 2 are the holder of the terminal and the member, which must stay. | `TestServeEnds` |
| The service is killed, in a call: 2 of 6 processes stay | The same. The other 4 were the service, the stand-in, the call and its small shell. | `TestServeEnds` |

## 14. The results of the live runs

**The first run.** The coordinator ran the steps of section 10 on 2026-12-29 on Linux, with the program of the commit
`ed8fdbdc29b5a5e5e73cf4e7646596684cb82c4f`, a small project of its own and Claude Code v2.1.358.

| Step | Result |
|---|---|
| The start | It printed `lifted the pause of the judge`, and the 4 members were ready. The folder had no `sidecall.json`. |
| The screen of the member | No warning about a login, and none about the installation |
| The 5 short tasks | 5 numbers in `resolved_turns` |
| The failing script | 4 lines with `: answer` in the log, after 2.3 to 4.4 seconds. The folder still had no `sidecall.json`. |
| The verdict | The member got the redirect of the judge, `judge-stuck@0.90`. It went on and ran all 31 calls, as the task said. |
| `kill -9` of the service | One second later, `ps` showed a dead entry with the state `Zs`. The member answered the next task. |
| `agent-team stop` | It ended with the code 0, and no `judge serve` was left. |

**The second run.** The coordinator ran the steps again on 2026-12-30 on Linux, but the `kill -9`. The program was that of
the commit `a976dac2e11679583cc1845efb8d5b737eb0067f`, with Claude Code v2.1.358. The `claude` of the user was a wrapper that
takes its folder off the `PATH` and becomes the next `claude`.

| Step | Result |
|---|---|
| The start | It printed `lifted the pause of the judge`, and the 4 members were ready. The folder had no `sidecall.json`. |
| The wrapper | It ran one time for the start of each of the 4 members, and one time for each of the 6 calls of the judge. |
| The services | 4, each with the path of the wrapper in `--claude` |
| The screen of the member | No warning about a login, none about the installation, and no line `passed over` |
| The 5 short tasks | 5 numbers in `resolved_turns` |
| The failing script | 4 lines with `: answer` in the log, after 1.7 to 3.7 seconds. The folder still had no `sidecall.json`. The member got the redirect `judge-stuck@0.90`. |
| Two more texts to the judge | Both gave an answer. |
| `agent-team stop` | It ended with the code 0. Each of the 4 logs ends with `the judge ends: the member ended`, and no `judge serve` was left. |

**Which run shows what:**

- Both runs show T1 and the lift of the pause (T4): the judge of a member that `agent-team start` started gets an answer.
- Only the first run has a killed service.
- Only the second run has a wrapper, and the code after `ed8fdbdc`.

Section 12 has what no run shows.

## Self-check

| Item | Result |
|---|---|
| Each rule has one home | The behavior goes to sections 9, 9.2 and 10 of the generator design, the lift to section 5.2 of the orchestrator design, and the reasons to ADR 0062. The fixed form and the limits are constants in `internal/judge`. |
| Each task has a criterion and a test that fails first | Section 10 has a row for each of T1 to T5 and A1 to A8, with its failing case. Each gap of the trial has a named test. Section 14 has the live runs for T1. |
| Each count is computed | The counts of section 7 come from `count_judge.py`. The 3 hits of the first search come from `scripts/same-kind.sh`. The trial printed the 16 refused forms, the checks of each group and the 105 bytes. A `grep -c` on its output gives 63 passed and 4 failed, together 67. `wc -c` gives the 145 bytes. |
| Each changed file and its dependents are listed | Section 11, with the four searches of the brief. The mode of `judge/` changes `internal/session/session.go`, which is in the list. |
| "New" and "empty" have a rule | Section 1 has the exclusive `mkdir`, and `TestCallFolderIsNew` an entry that is there before the call. |
| Each manual step was compared with real data | The numbers in the steps of the live run (section 10), with the state folder of this team. The trial had 5 made-up green turns of 10 calls, which a real project does not have. |
| A result is not called more than it is | Each section names the group that ran, and what no run shows. Section 12 has what is open. |

Where each point of the brief is: A1 in section 2, A2 in 3, A3 in 4, A4 in 5, A5 in 6, A6 in 7, A7 in 8, A8 in 1, and A9 in
9 to 11.
