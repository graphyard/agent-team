# Probes for starting and stopping a team

Probe date: 2026-12-23. hc 0.1.23, herdr-app 0.1.21, Claude Code 2.1.357,
Linux. The probes settle P4b and P10 of the
[facts note](20-orchestrator-facts.md) and the question of `B-148`, for step
S2a1 of the [orchestrator design](../40-orchestrator.md). Later probes tried one window of
the app for several cores, the start and the end of a core, and, on 2026-12-24, a first
message to a member on the trust prompt.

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

## What stays open

- macOS: no probe ran there. macOS has no `/proc`.
- The end of a core on a loaded machine, or with a real team.
- A `herdr-core hold` with no `herdr-core serve`, for example after a crash.
- An `hc send` to a member after its trust prompt was accepted, and the exit code of X1.
- The longest path that the trust prompt shows on one line.
