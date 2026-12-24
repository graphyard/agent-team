# Probes for starting and stopping a team

Probe date: 2026-12-23. hc 0.1.23, herdr-app 0.1.21, Claude Code 2.1.357,
Linux. These probes settle P4b and P10 of the
[facts note](20-orchestrator-facts.md) and the question of `B-148`, for step
S2a1 of the [orchestrator design](../40-orchestrator.md).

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

## What stays open

- macOS: no probe ran there. macOS has no `/proc`.
- The time from `hc server stop` to the end of the core process.
- The delivery of a first message to a member that waits on the trust prompt.
