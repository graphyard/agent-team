# Probes for starting and stopping a team

Probe date: 2026-12-23. hc 0.1.23, herdr-app 0.1.21, Claude Code 2.1.357,
Linux. The probes settle P4b and P10 of the
[facts note](20-orchestrator-facts.md) and the question of `B-148`, for step
S2a1 of the [orchestrator design](../40-orchestrator.md). The last probe tried one
window of the app for several cores.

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

## What stays open

- macOS: no probe ran there. macOS has no `/proc`.
- The time from `hc server stop` to the end of the core process.
- The delivery of a first message to a member that waits on the trust prompt.
