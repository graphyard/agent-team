# Probes for starting and stopping a team

Probe date: 2026-12-23. hc 0.1.23, herdr-app 0.1.21, Claude Code 2.1.357,
Linux. The probes settle P4b and P10 of the
[facts note](20-orchestrator-facts.md) and the question of `B-148`, for step
S2a1 of the [orchestrator design](../40-orchestrator.md). Later probes tried one window of
the app for several cores, the start and the end of a core, and, on 2026-12-24, a first
message to a member on the trust prompt, members with a Claude config of their own, members with a private herdr name
and listed variables, and `claude auth status`. The last ones ran `agent-team start` and `stop` with real members. On
2026-12-25 the quick start of the README ran three times, two probes asked when `hc send` accepts a message, and two
live checks tried the changed `start`. On 2026-12-29 a probe showed that a member does not
read the settings file of its session config folder.

The user ran these probes outside the team. Each probe had its own core with an
`at-test-*` name and scratch XDG folders. The cores are stopped. The running
team was not touched, but P10 ran the read-only `ls` and `status` on its window.

## P4b: the accept of the trust prompt

Setup: the core `at-test-p4b`, a throwaway `CLAUDE_CONFIG_DIR` and a throwaway
`HOME`. The member ran in an empty folder that Claude Code did not trust:
`hc run --bg --name m1 --cwd <dir> -- claude --strict-mcp-config`.

1. Before the keys, the status was
   `{"app":"claude-code","kind":"permission","msg":"trust this folder","state":"blocked"}`.
2. The screen had "Trust this folder?", the path on a line of its own, and
   "Files here can run code without asking.". The options were `❯ No, exit` and
   `Yes, I trust this folder`. The footer was
   `enter to confirm · esc to cancel`.
3. `hc keys m1 down` moved the cursor to `Yes, I trust this folder`.
4. `hc keys m1 enter` accepted the prompt.

| Time after `enter` | Status |
|---|---|
| about 0.02 s | `null` |
| about 0.11 s | `{"app":"claude-code","state":"idle"}` |
| up to 10 s | `idle`, with no change |

No second dialog came. The screen then had the banner, a notice about the
default permission mode (text only), an empty prompt, and the footer
"auto mode on". No settings were in the config, so `auto` was the default mode.

Result: `down`, then `enter`, accepts the prompt. The status is `null` for a
short time and then `idle`.

The text differs from the prompt of Claude Code 2.1.346, which had
"Accessing workspace:"
([P4a](30-orchestrator-probes.md#p4a-the-status-of-a-member-that-waits-on-the-trust-prompt)).
The status is the same in both versions.

## P10: the herdr app of a core

`herdr-app ls` and `herdr-app status` only read.

| State | Command | Exit | Output |
|---|---|---|---|
| An app is open on the core of the running team | `ls`, `status` | 0 | JSON. `ls` has the spaces, their tabs and their terminals. |
| An app is open on the core `at-test-p10`, with its own `HERDR_APP_HOME` | `ls`, `status` | 0 | The same shape, with one space `~` and the terminal `t1` |
| That app is killed, and its socket file is still in the folder | `ls`, `status`, `do tab.next` | 2 | `herdr-app: no Herdr window at <home>/herdr-app.sock: Connection refused (os error 111)` |

- No output names the core. The socket in `HERDR_APP_HOME` selects the window.
  `ls` gave the same answer with the `HC_SESSION` of another core.
- On Linux, `/proc/<pid>/environ` of a `herdr-app` process holds `HC_SESSION`
  and `HERDR_APP_HOME`.
- When the app opens on a core with no terminals, it makes a space with a new
  shell terminal in that core.

Result: the exit code tells an open window from a closed one. Only the
environment of the process tells the core of a window.

## B-148: the command `/auto-mode-setup`

Both runs used
`claude --strict-mcp-config --setting-sources project,local --settings <json>`
in a trusted folder. Both reached `idle` with "auto mode on".

| Settings | `/auto-mode`, with no Enter | `/auto-mode-setup`, then Enter |
|---|---|---|
| `{}` | Lists `/auto-mode-setup` | Not run |
| `{"skillOverrides":{"auto-mode-setup":"off"}}` | `No commands match "/auto-mode"` | `Skill "auto-mode-setup" is disabled via skillOverrides. Re-enable it in /skills or remove the override from your settings to run it.` The status stays `idle`. |

Result: the override through `--settings` turns the command off, with no change
of the user settings.

Not shown: that the override also keeps the popup "Teach auto mode about your
environment?" away. This is a statement of the
[docs of Claude Code](https://code.claude.com/docs/en/auto-mode-config), not a
result of the probe.

## One window for several team cores

hc 0.1.23, herdr-app 0.1.21, with an own `HERDR_APP_HOME`. V1 to V5 ran with the core
`at-test-pm-a` as the viewer and `at-test-pm-b` as a team. Both used the same scratch XDG
folders. V6 to V9 ran with the viewer `at-test-pr-view`, which had its own XDG config, and
the team cores `at-test-pr-t1` and `at-test-pr-t2` for two builds.

| ID | Action | Result |
|---|---|---|
| V1 | `hc machine add --via 'sh -c' --name team-b --session at-test-pm-b` in the viewer | `hc machine ls` shows `team-b`, `connected`, `via: true`. A second local core is a machine of the viewer. |
| V2 | `hc ls` and `hc read team-b/bm` in the viewer | They list and read the terminals of the team, for example `team-b/t1`. |
| V3 | `herdr-app do space.new '{"name":"team-b","machine":"team-b"}'`, then `do terminal.show '{"terminal":"team-b/t1"}'` | A space on `team-b`, with a new shell `t2` in the team core. The window shows the terminal that was there. The sidebar has a group for each machine. |
| V4 | `hc server stop` of the team, with the link in place | The link started the team core again within seconds. Only `hc machine rm team-b` in the viewer, then `hc server stop`, left it stopped. |
| V5 | A look at the machine list | It is in the XDG config of the core that adds the machine. |
| V6 | The app quits and opens again, on the same team core | The space with its tabs `work` and `lead` and its terminals came back. |
| V7 | `hc machine rm team`, then the team core stops | The space left the window. `herdr-app ls` was empty, with no errors. |
| V8 | A new core under the same machine name | No space came back. |
| V9 | The same core removed and added again | The space came back. `view.json` of the app has it as `team/sp...`. |

Result: one window can show several cores. A link starts a stopped core again. A space
belongs to the machine and its core, so a new core needs a new space.

Not shown: the label `herdr.space` on a terminal of another machine, because the probe
used `terminal.show`.

## The start and the end of a core

hc 0.1.23, Linux. No Claude Code ran. N1 to N7 ran in the core `at-test-pr1`, and N8 in
`at-test-pr5`. `<runtime>` is `/run/user/1000/herdr-core`.

| ID | Action | Result |
|---|---|---|
| N1 | `hc server start` on a stopped core, then again with one terminal | Both exit 0 and print one JSON object. `core` has an `id` and a `name`, and the name is the host name, not the name of the core. First: `live` 0, `holder` null, `uptime_ms` 5. Then: the same `pid`, `live` 1, `holder` with its own `pid`, `uptime_ms` 103. Other fields: `finished`, `holders`, `installed_by`, `keeps_running_after_logout`, `logout_linger_user` (a user name) and `version`. |
| N2 | A terminal prints a variable of the shell that ran `hc server start`, and compares `PATH` | The variable is there, and `PATH` is the same. |
| N3 | `hc server start` with a core name of 100 characters | Exit 2, `kind: usage`: "the socket path for session ... is too long here (147 bytes; this system allows 107)". The hint is "use a shorter HC_SESSION (or socket in the config)". No core process was there. `hc server stop` gave the same error. |
| N4 | `ps` on the core | `herdr-core serve`, and `herdr-core hold --socket <runtime>/at-test-pr1.holder.d82100f2.sock`. Each one leads its own process group and session. |
| N5 | `hc run --bg --name m2 -- sh -c 'echo bye; exit 3'` | `hc run` printed `state: live`. One second later, `hc get` had `state: finished`, `exit_code: 3`, `reason: exited`, `status: null`, `keep: false`, `cols: 200` and `rows: 120`. `hc read` still printed the screen, `bye`. |
| N6 | `hc server stop` with two live terminals, then a look at the processes 6 times | `{"stopped":true}`. At the first look, about 0.2 seconds after the look before the stop, `serve` and `hold` were both gone. None came back until the last look, 3.4 seconds later. |
| N7 | `hc server start` again, then `hc run --bg --name m1` with a name of the first start | The same `core.id`, a new `pid`, `live` 0, `finished` 3. The name was free: exit 0, with the new address `t4`. |
| N8 | `systemd-inhibit --what=idle:sleep ... sleep infinity` in a terminal | `systemd-inhibit --list` had the hold. One second after `hc server stop` it was gone. |
| N9 | The length in N3 | Computed: `<runtime>/<name>.sock` has 131 bytes, and `<runtime>/<name>.holder.<8 hex>.sock` has 147. So `hc` counts the path of the holder. With the limit of 107, a core name has at most 60 characters. No probe ran a name of 60 or 61. |

N6 ran on an idle machine with two small terminals. It does not say how long a core with
a real team takes.

## The first message and the path on the trust prompt

hc 0.1.23, Claude Code 2.1.358, Linux, 2026-12-24. The core was `at-test-pr3`, with a throwaway
`CLAUDE_CONFIG_DIR` and a throwaway `HOME`. Claude Code trusted none of the folders. The
template `m` had the command `claude --strict-mcp-config` and no text.

| ID | Action | Result |
|---|---|---|
| X1 | `hc run --bg --name m3 --cwd <folder> m "<message>"` | It came back after 1.1 seconds with `state: live` and `first_message: {"sent":false,"reason":"t1 is blocked (permission); typing would answer its dialog; read its screen first (hc read t1), or --force"}`. The probe did not record the exit code. |
| X2 | `hc get` and `hc read`, 5 seconds later | The status of P4b, with `kind: permission` and `msg: trust this folder`. `first_message` is the same as in X1. The screen is the prompt of P4b, with the cursor on `No, exit`. |
| X3 | `hc keys m3 down`, then `enter` | `down` moved the cursor to `Yes, I trust this folder`. The status was `idle` about 0.09 seconds after `enter`. |
| X4 | `hc get` and `hc read`, 15 seconds after `enter` | Still `idle`, with `turn: 0`. `first_message.sent` is still false, and the prompt of the member is empty: herdr did not send the message later. The footer has "auto mode on". No second dialog came. |
| X5 | The trust prompt for a path of 266 characters, in 200 columns | The path is on two lines, with 196 and 70 characters. Each line starts with `│` and a space, which a path on one line does not have. |
| X6 | `--cwd` with a link to a folder | The prompt shows the target of the link. |
| X7 | The target of X6 was the `HOME` of the member | The prompt has one more line: "This is your home folder, so Yes lasts for this session only." |

Result: herdr does not type a first message into the trust prompt, and does not send it after
the prompt is answered. The path on the prompt has its links resolved, and can be on two lines.

## A Claude config of its own

hc 0.1.23, Claude Code 2.1.358, Linux, 2026-12-24. The core had a throwaway `HOME`, and each
config was a new folder that `CLAUDE_CONFIG_DIR` named. Y1, Y2 and Y12 ran a bare `claude` with
`--strict-mcp-config`. Y3 to Y11 ran two members of a real build of the core team, `lead` and
`developer`, with their generated launch and one shared config. The settings of each member had
`skillOverrides` with `auto-mode-setup` off. The token was one of `claude setup-token`, in
`CLAUDE_CODE_OAUTH_TOKEN` of `hc server start`, and not in the environment of `hc run`.

| ID | Action | Result |
|---|---|---|
| Y1 | An empty config, with the token | The member stopped at the first-run screen, "Let's get started. Choose the text style". The status was `null`. |
| Y2 | A config with a `.claude.json` of three keys: `hasCompletedOnboarding` true, `lastOnboardingVersion` with the version of `claude --version`, and `hasTrustDialogAccepted` true in `projects.<real path of the working folder>`. A `settings.json` with `skillOverrides`, `auto-mode-setup` off. The token, and one plugin with `--plugin-dir`. | No trust prompt and no other dialog. The first message was answered. The trust entry was still there after the run, and no `.credentials.json` was written. |
| Y3 | The start of a built member with the `.claude.json` of Y2, no `settings.json` in the config, and the token | `idle` after 2.1 seconds, with "auto mode on" and no dialog. The model and the effort were those of the persona. |
| Y4 | `hc run --bg` of the second member with a first message | Exit 0. The member worked on the message at once. The probe did not print the output of `hc run`. |
| Y5 | `hc get` of that member, after its message went in | `first_message` is `null`. |
| Y6 | Each member sends a message to the other one with `SendMessage` | Both arrived. |
| Y7 | A Bash command of a member looks at its environment | `CLAUDE_CONFIG_DIR` is there. `CLAUDE_CODE_OAUTH_TOKEN` is not. |
| Y8 | The environment of each process of the core | The two `herdr-core` processes have the token, and the `sh` and the `claude` of each member. A process `MainThread` of each member does not. |
| Y9 | `/status` and `/usage` in a member | "Auth token: CLAUDE_CODE_OAUTH_TOKEN". The weekly limit for all models shows, and "Other limits and usage credits aren't shown for this sign-in." |
| Y10 | A search for the token in the files of the throwaway folder | It is in no file. |
| Y11 | The entries of the config after the run | Claude Code wrote its own state there, for example `projects`, `sessions`, `file-history`, `history.jsonl` and `plugins`. |
| Y12 | The config of Y2 with a copy of the login file, and no token | The same as Y2. The access token of the copy was still valid, so no refresh ran. |

Result: a config with three keys and a token in the environment of the core give a member that is
ready with no dialog. After a success, `hc get` does not say that the first message went in.

## Listed variables and a private herdr name

hc 0.1.23, Claude Code 2.1.358, Linux, 2026-12-24. The setup was that of Y3 to Y11, with two changes. The core got
14 variables: `CLAUDE_CONFIG_DIR`, `COLORTERM`, `HC_SESSION`, `HOME`, `LANG`, `LOGNAME`, `PATH`, `SHELL`, `TERM`, `USER`,
`XDG_CONFIG_HOME`, `XDG_RUNTIME_DIR`, `XDG_STATE_HOME` and the token. Each launch removed `HC_TERMINAL_SOCKET`,
`HC_TERMINAL_ID`, `HC_SCOPE` and `HC_SOCKET`, and set `HC_SESSION` to `<core>-<member>`.

| ID | What ran | What happened |
|---|---|---|
| Z1 | The start of `developer` | `idle` with "auto mode on" after 2.1 seconds, at a load of 125. The status reached the team core. |
| Z2 | The start of `lead` with a first message, which asks for a message to `developer` and its reply | Both messages arrived. The team core showed `working`, `idle` and `done`. The output of `hc run --bg` had `"first_message":{"sent":true,"started":true,"turn":0}`. |
| Z3 | The `HC_*` variables of the processes | The `sh` that herdr starts for a member has the name of the team core and the other three. `claude` and its process `MainThread` have only the private name. |
| Z4 | `hc ls --json` with the private name | Exit 0, and no terminal. With the name of the team core, the same command showed both members. The probe found no process of a core with the private name after the call. `hc server stop` with that name then gave exit 0 and `"stopped":true`. |
| Z5 | The screen of a member that is `idle` | A part of the banner is an animation. The last line is the footer. |

Result: a member needs none of the four removed variables of herdr and none of the other variables of the user. That the core
got 14 variables does not say what a member has: [LC5](#live-checks-of-start-and-stop) found more. Whether the
call of Z4 left a core for a time is not settled.

## What `claude auth status` says

Claude Code 2.1.358, Linux, 2026-12-24. Each of the 15 cases had a throwaway config and a JSON answer on stdout, and nothing on stderr.

| ID | Case | Exit | `loggedIn`, `authMethod`, `apiProvider` |
|---|---|---|---|
| Q1 | No login | 1 | false, `none`, `firstParty` |
| Q2 | A real token of `claude setup-token`, also with an empty `ANTHROPIC_API_KEY` | 0 | true, `oauth_token`, `firstParty` |
| Q3 | A made-up token | 0 | The same as Q2 |
| Q4 | The token and `ANTHROPIC_AUTH_TOKEN` | 0 | The same as Q2 |
| Q5 | The token and another login | 0 | `ANTHROPIC_API_KEY`: `api_key`. `apiKeyHelper` in `.claude/settings.json` or `.claude/settings.local.json` of the folder: `api_key_helper`. Each of the six names of W8, and `CLAUDE_CODE_USE_BEDROCK` in `env` of `.claude/settings.json`: `third_party`, with the provider. |
| Q6 | The time of a call, and a search for the token in the files of the throwaway folder | | 0.1 to 0.2 seconds. It is in no file. |

Result: the command shows which login wins, except `ANTHROPIC_AUTH_TOKEN`. It does not say if a token is valid.

## Live checks of start and stop

hc 0.1.23, Claude Code 2.1.358, Linux, 2026-12-24, at a load of about 124. The checks ran `agent-team start`, `status` and
`stop` in scratch projects.

**LC5: the variables of a member.** A member ran a script that writes the names of its variables, and no value. It had 84.
The caller of `start` had not passed 34 of them, and `start` had said so for `SSH_AUTH_SOCK`.

| From where | How many | Which |
|---|---|---|
| The list, from the caller | 12 | `PATH`, `HOME`, `TERM` and others |
| The launch script | 13 | The four `GIT_CONFIG_*`, `HC_SESSION` and others |
| `start` | 2 | `CLAUDE_CONFIG_DIR`, `AGENT_TEAM_USER_CLAUDE_DIR` |
| Claude Code, by the prefix `CLAUDE` | 13 | `CLAUDE_CODE_SESSION_ID`, `CLAUDE_PID` and others |
| A shell | 3 | `PWD`, `SHLVL`, `_` |
| The service manager of the user | 34 | `SSH_AUTH_SOCK`, `DBUS_SESSION_BUS_ADDRESS`, `DISPLAY`, `DOCKER_HOST`, `XAUTHORITY` and others |
| Claude Code, for its commands (*inference*) | 4 | `AI_AGENT`, `COREPACK_ENABLE_AUTO_PIN`, `GIT_EDITOR`, `NoDefaultCurrentDirectoryInExePath` |
| herdr, for a terminal (*inference*) | 3 | `OSC7577_TOKEN`, `TERM_PROGRAM`, `TERM_PROGRAM_VERSION` |

How it was found: each of the 34 names is in the output of `systemctl --user show-environment`. Two marked variables
that only the caller had did not reach the member. That herdr starts its core through this manager is an *inference*.

Result: the environment of `hc server start` does not limit what a member has. The launch script must do it
([ADR 0053](../90-decisions/0053-start-and-stop.md)).

**LC1: a token that is not valid.** `start --task` with a made-up token gave exit 0 after 2.3 seconds and said `ready`. The
status right after it was `working`. 15 seconds later, `status` showed `blocked` with
`auth: Not logged in · Please run /login`. Result: `start` does not see a wrong token, and `status` does after the first turn.

**The quick start and the restart of one member.** Two runs on 2026-12-25 with hc 0.1.23, in a scratch project with the
team `default`. Run 1 used the commit `d7ff6f3b`, and run 2 the commit `320d69c7`, with Claude Code 2.1.358. The log of
run 1 does not have the version of Claude Code.

| Step | Run 1 | Run 2 |
|---|---|---|
| `agent-team init`, then `dir=$(agent-team build)` | Exit 0. `$dir` has the path of the session | The same output, and exit 0 of `build`. The log has no exit code of `init` |
| `agent-team start "$dir"` | Exit 0, and `ready` for each of the four members | The same |
| `agent-team hc "$dir" -- send lead "<task>"` right after it | Exit 5: `t4 is still starting: its output has not settled`, with the hint `nothing was typed`. About 10 seconds later: accepted, exit 0 | Accepted at the first try. The lead asked which program the task means |
| The restart of `adversarial-reviewer` | Not run | The table below |
| `agent-team stop "$dir"` | Exit 0. It kept the session folder and the Claude config | The same |
| `start` and `stop` of the same session again | Exit 0, and `ready` for each member | Not run |

The restart ran the block of [A small task](../07-user-guide.md#a-small-task) while the team ran:

| Command | Result |
|---|---|
| `agent-team hc "$dir" -- kill adversarial-reviewer` | Exit 0. JSON with `state: finished` and `reason: killed`, for the address `t1` |
| `agent-team hc "$dir" -- run --bg "${args[@]}"`, with the same name | Exit 0 at the first try. JSON with `state: live` and the new address `t5` |
| `agent-team status "$dir"` | The new process is `idle` with no turn. The lead is `done`, and the other two are `idle` as before |
| A message to the new process | It answered, so its login works. It wrote: "I also have no memory of other sessions" |

Result: a member starts again under its name with its arguments from `members.json`, and the team goes on. On that day,
`ready` did not always mean that `send` works (`B-265`).

**The first task in the terminal of the lead.** Run 3 on 2026-12-25, of the commit `92dd761a` with hc 0.1.23. The log
has `start` and then `attach`, and no `send`. It has no line of `init` or `build`, and no version of Claude Code.

| What | Result | Source |
|---|---|---|
| `agent-team start "$dir"` | `ready` for each of the four members. The log has no exit code | The log |
| `agent-team hc "$dir" -- attach lead` | Exit 0 | The log |
| The screen of the lead after it | The lead asks which command line gets the `--version` flag, so it has the task. It says that `git remote -v` prints nothing, and that each task needs a commit on the default branch of a remote. It ends with a question, and the log shows no work on a task | The log |
| The task was typed right after `attach`, and arrived | Yes | Only a message about the run. The log does not show the typing or its time |

The prompt line at the end of the log has the text `create a small new CLI here, work without a remote`. The log does not
show if a person typed it.

Not tried: a second restart of the same member, and `attach` by name after a second `start` of the same session.
Nothing ran on macOS or in bash 3.2.

## When a member accepts a message

Probe of 2026-12-25 for `B-265`, with hc 0.1.23 and Claude Code 2.1.358 on Linux. It started a team of four members 5
times, looked at each member from its first `idle`, and sent a real message with `hc send` again and again. The `start`
of that day says `ready` at `idle` with "auto mode on" on the screen.

| What | Result |
|---|---|
| `start` came back | 0.1 to 2.1 seconds after the first `idle` of a member |
| The first `send` after it, to two members of each start | Refused for 10 of 10: exit 5, "is still starting: its output has not settled", and nothing was typed |
| How long a refused `send` took | 5.00 to 5.06 seconds, 11 of 11 |
| The `send` right after a refusal | Accepted, 11 of 11, after 1.9 to 3.6 seconds. It ended when the terminal was 10.24 to 10.41 seconds old (`created_ms` of `hc get`) |
| From the first `idle` to the end of that `send` | 7.6 to 9.8 seconds |
| Two members of each start, ended and started again, with a `send` at the first `idle` | Accepted at the first try for 9 of 10, after 0.99 to 1.17 seconds |
| The screen of the two members with no message | It never stood still for longer than 0.3 seconds, in about 10 seconds |
| `hc wait` | It comes back at `idle`, so it tells nothing |
| `hc send --if <status>` | Takes only `idle` and `working`. Another word is a usage error |
| The fields of `hc get --json` | None changes between a refused and an accepted `send` |

**What moves on the screen.** Claude Code draws its logo in the first second after `idle`. From about 1.2 seconds on it
snows: small dots move through the banner, for as long as the probe looked. This line stands on the screen meanwhile:

```text
/snow to turn off
```

**A second probe** on the same day, with the same versions, started the team 9 times in three ways. "Age" waits after
`start` until each member is idle, says "auto mode on", and has a terminal that is 6 seconds old. "Reduced motion" has
[`"prefersReducedMotion": true`](https://code.claude.com/docs/en/accessibility#accessibility-settings) in the settings
file of each member.

| Way | Starts | A `send` right after it | Seconds from the start to ready | Seconds of an accepted `send` |
|---|---|---|---|---|
| As `start` was | 2 | Refused, 4 of 4, at an age of 1.6 to 4.7 seconds | 2.2 and 6.8 | None |
| Age | 5 | Accepted, 20 of 20, at an age of 6.1 to 6.3 seconds | 6.6 to 7.0 | 3.9 to 4.2 |
| Reduced motion | 2 | Accepted, 4 of 4, at an age of 1.6 to 2.2 seconds | 2.1 and 2.6 | 0.2 to 0.9 |

With reduced motion, the screen of the four members with no message did not change in 5 seconds, and no snow line came.
Four members that started again snowed, from 0.8 to 1.3 seconds after their first `idle`.

*Inference* from both probes: `hc send` types when the output was quiet for about 1 second, or when the terminal is
about 10 seconds old. It waits 5 seconds for one of the two, and then refuses. The snow keeps the output moving, so only
the age ends the wait. A `send` that begins at an age of 6 seconds reaches it in time. The manual text in the `hc`
program names a "startup age limit" of `send`, with no number. The members that started again in the first probe got the
message at their first `idle`, and so before the snow.

**The live check of the changed `start`** ran on the same day, with the same versions, on commit `268614f0` ("Say that
a member is ready only when it accepts a message"). `start` waited until the screen of each member stood still for 1.5
seconds, or the member was 6 seconds old
([ADR 0056](../90-decisions/0056-ready-accepts-a-message.md)). Right after each start, `agent-team hc <session> -- send`
went to the members at one time.

| Way | Starts | A `send` right after it | Seconds of `start` | Seconds of an accepted `send` |
|---|---|---|---|---|
| With reduced motion | 5 | Accepted, 20 of 20, at an age of 2.8 to 3.8 seconds | 3.1 to 4.0 | 0.24 to 0.27 |
| The setting taken out, so that the member snowed | 2 | Accepted, 8 of 8, at an age of 6.0 to 6.1 seconds | 6.3 | 4.2 |
| With reduced motion and `--task`, to the three members with no task | 1 | Accepted, 3 of 3, at an age of 3.8 to 3.9 seconds | 4.1 | 0.24 |
| Control: `agent-team` of `origin/main` before the change | 2 | Refused, 8 of 8, at an age of 0.8 to 2.2 seconds | 1.1 and 2.8 | None |

No member with no task worked while `start` waited in this check.

**The second live check** ran on the same day, with the same versions, on commit `6cb29b40` ("Read the
state of a member in one place, for start and for status"). It asked what happens when a
member with no task works while `start` waits. Each of the 6 starts had a task that told the hub to send one message to
`developer` at once. Right after each start, a `send` went to all four members at one time.

| Way | Starts | A `send` to the three members with no task | A `send` to the hub, which worked | Seconds of `start` |
|---|---|---|---|---|
| With reduced motion | 2 | Accepted, 6 of 6, at an age of 3.1 to 3.6 seconds | Accepted, 2 of 2, at an age of 3.1 and 3.6 seconds | 3.4 and 3.8 |
| The setting taken out | 4 | Accepted, 12 of 12, at an age of 10.3 to 10.5 seconds | Accepted, 4 of 4, at an age of 10.3 to 10.4 seconds | 10.5 to 10.7 |

The check did not show its case: its verdict was `NOT SHOWN`. No member with no task worked while `start` waited, in any of
the 6 starts. The hub begins its task late in the start, and `developer` was still `idle` when `start` came back.

Why `start` took 10.5 to 10.7 seconds with no reduced motion and a task:

- *Measured:* `hc get` says that the hub was `working` since an age of 10.2 to 10.3 seconds, and `start` came back 0.02 to 0.08
  seconds after that. With reduced motion, the hub was `working` since an age of 1.5 and 1.8 seconds, and `start` came back 1.5
  and 1.8 seconds after that.
- *Measured:* the four terminals of a team began within 0.06 seconds. So each one was older than 6 seconds when the hub took
  its task.
- *Inference:* `hc run` with a first message waits for a quiet output, as `hc send` does, and comes back when the message is in.
  With the snow, this is at an age of about 10 seconds. `start` looks at the members only after that, and then the age makes
  each one ready at once. The log has no line for the calls that `start` makes.

## The settings file of the config folder

A member does not read `settings.json` of its session config folder. The user probed this
on 2026-12-29 with Claude Code 2.1.358 and `claude -p` on Linux. Not probed: an
interactive session, and macOS.

## What the docs and the schema say

Read on 2026-12-24, and not run. The pages of Claude Code are
[authentication](https://code.claude.com/docs/en/authentication) and
[environment variables](https://code.claude.com/docs/en/env-vars).

| ID | Source | What it says |
|---|---|---|
| W1 | Authentication, "Authentication precedence", the whole list | 1: the cloud providers. 2: `ANTHROPIC_AUTH_TOKEN`. 3: `ANTHROPIC_API_KEY`. 4: `apiKeyHelper`. 5: `CLAUDE_CODE_OAUTH_TOKEN`. 6: the profiles with `ANTHROPIC_PROFILE`. 7: the login of `/login`. |
| W2 | The same section, on the API key | "In interactive mode, you are prompted once to approve or decline the key, and your choice is remembered." |
| W3 | Authentication | The token of `claude setup-token` lives for one year, and "authenticates with your Claude subscription". It allows no Remote Control and no claude.ai connectors. |
| W4 | Environment variables, on a refresh token in a variable | "A refresh token works once, because the exchange replaces it". For the login file, this is an *inference*. |
| W5 | Environment variables | `CLAUDE_CODE_SUBPROCESS_ENV_SCRUB` also removes `CLAUDE_CONFIG_DIR` from hooks. |
| W6 | `hc schema` of hc 0.1.23, `Terminal` and `RunResult` | In `Terminal`, which `hc get` prints, `first_message` is "A template first message that was not sent; retained for later inspection." In `RunResult`, which `hc run` prints, it says "whether the first message went in". |
| W7 | Authentication, on a login of its own for each config folder | The login ends at a fixed time, and use does not extend it. |
| W8 | Environment variables (read up to character 200000 of 201816), and the settings page of the same docs | Seven names start with `CLAUDE_CODE_USE_`. Six select a provider: `BEDROCK`, `VERTEX`, `FOUNDRY`, `ANTHROPIC_AWS`, `ANTHROPIC_GOOGLE_CLOUD` and `MANTLE`. The seventh, `POWERSHELL_TOOL`, is no login. That the last two of the six belong to item 1 of W1 is an *inference*. `apiKeyHelper` can stand in any settings file. |

## Probes to run before landing C

The [plan of S2a1](../80-development/plans/2026-12-23-start-stop-plan.md#6-live-probes-for-the-owner-before-the-task-of-landing-c)
says what each result changes. They run on Linux, in one bash shell outside the team.

```bash
base=$(mktemp -d /tmp/at-probe.XXXXXX); mkdir -p "$base"/{v,t}/{c,s} "$base/app" "$base/w"; echo "$base"
on() { local n=${1:?} d=${2:?}; shift 2; env -u HC_SOCKET -u HC_SCOPE -u HC_TERMINAL_ID -u HC_TERMINAL_SOCKET \
  HC_SESSION="$n" XDG_CONFIG_HOME="$d/c" XDG_STATE_HOME="$d/s" "$@"; }
view() { on at-test-pc-view "$base/v" "$@"; }; team() { on at-test-pc-team "$base/t" "$@"; }
app() { view env "HERDR_APP_HOME=$base/app" herdr-app "$@"; }
cores() { for p in $(pgrep -x herdr-core); do grep -qzE '^HC_SESSION=at-test-pc-' "/proc/$p/environ" 2>/dev/null &&
  { ps -o pid=,args= -p "$p"; tr '\0' '\n' <"/proc/$p/environ" | grep -E '^(HC_SESSION|XDG_CONFIG_HOME)='; }; done; date +%T; }
watch30() { for i in $(seq 10); do cores; sleep 3; done; }
cat > "$base/link" <<EOF
#!/bin/sh
echo "\$(date +%T) \$1" >> '$base/link.log'
for p in \$(pgrep -x herdr-core); do
  grep -qzx serve "/proc/\$p/cmdline" && grep -qzx HC_SESSION=at-test-pc-team "/proc/\$p/environ" &&
    exec env HC_SESSION=at-test-pc-team XDG_CONFIG_HOME='$base/t/c' XDG_STATE_HOME='$base/t/s' sh -c "\$1"
done
exit 1
EOF
chmod +x "$base/link"; long=agent-team-dogfood-project-default-ab12

# PC1: a link with a guard, and a machine name of more than 32 characters
view hc server start; team hc server start; team hc run --bg --name m1 -- sleep 3600
view hc machine add --via "$base/link" --name "$long" --session at-test-pc-team; echo "exit $?"
sleep 3; view hc machine ls --json; cat "$base/link.log"

# PC2: the team core stops with the guarded link in place, then starts again
team hc server stop; watch30; view hc machine ls --json; cat "$base/link.log"
team hc server start; team hc run --bg --name m1 -- sleep 3600; sleep 30; view hc machine ls --json

# PC3: the same with a plain link, as a person makes it: how soon, and with which folders
view hc machine rm "$long"; echo "exit $?"; view hc machine rm "$long"; echo "exit $?"
view hc machine add --via 'sh -c' --name plain --session at-test-pc-team; sleep 3
team hc server stop; watch30
view hc machine rm plain; team hc server stop; sleep 5; cores

# PC4: the window, the space, the labels and the shell without the folders of the session
team hc server start; team hc run --bg --name m1 -- sleep 3600; team hc run --bg --name m2 -- sleep 3600
view hc machine add --via "$base/link" --name "$long" --session at-test-pc-team
app status; echo "exit $?"; (app >/dev/null 2>&1 &); sleep 10; app status; echo "exit $?"
sh='["env","-u","XDG_CONFIG_HOME","-u","XDG_STATE_HOME","bash"]'
app do space.new "{\"name\":\"probe\",\"machine\":\"$long\",\"folder\":\"$base/w\",\"argv\":$sh}"; echo "exit $?"
read -rp 'space ID without the part before "/": ' id
team hc label m1 "herdr.space=${id:?}"; team hc label m2 "herdr.space=$id"; sleep 2; app ls
read -rp 'tab ID of m1, as ls shows it: ' tab; app do tab.rename "{\"id\":\"${tab:?}\",\"name\":\"m1\"}"; echo "exit $?"
app do tab.new "{\"name\":\"work\",\"space\":\"$long/$id\",\"folder\":\"$base/w\",\"argv\":$sh,\"focus\":false}"; echo "exit $?"
app ls; team hc ls --json; view hc ls --json
# In the new shell in the window, type: env | grep -E '^(HC_SESSION|XDG_)'
# Close the window, then open it again: one space, with the same tabs?
(app >/dev/null 2>&1 &); sleep 10; app ls

# PC5: the order of stop with the window open, and what comes back in the same session
view hc machine rm "$long"; team hc server stop; watch30; app ls
team hc server start; team hc ls --json; team hc run --bg --name m1 -- sleep 5; echo "exit $?"
team hc server stop
# Close the window, then:
view hc server stop; sleep 5; cores
```

## What stays open

- macOS: no probe ran there. macOS has no `/proc`.
- The end of a core on a loaded machine, or with a real team.
- A `herdr-core hold` with no `herdr-core serve`, for example after a crash.
- An `hc send` to a member after its trust prompt was accepted, and the exit code of X1.
- What a member with an expired token does. A wrong one: LC1.
- Whether `status_ms` of `hc get` is the time of the last change of the status.
- Whether a `Read` deny rule of Claude Code covers `/proc/<pid>/environ` and a login file through a link.
- A second start with the config that the first one left, and a refresh of the login of Y12.
- Whether a hook gets each variable of the core. Y7 is a Bash command.
- The longest path that the trust prompt shows on one line.
