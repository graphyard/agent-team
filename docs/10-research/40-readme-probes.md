# Probes U1 to U12 for the README

Probe date: 2026-12-15. hc 0.1.23, herdr-app 0.1.21, Claude Code 2.1.348.
The user ran these probes in the outside session. They give the facts that the
starting instructions in the [README](../../README.md) use. U1 answers a
part of probe P4b and U4 a part of probe P10 of the
[facts note](20-orchestrator-facts.md). The last section lists what stays
open.

U1 to U6 ran in the scratch core `at-test-udsprobe` with scratch XDG
folders. In their commands, `<t>` is a terminal.

U7 to U9 ran on a scratch copy of the commit
`0ce57291774c8ef972bf3edd6705bfef1d531098`, in the core `at-test-p3`, with
the shell function of README step 3 and the loop of step 4 as written there,
with bash 5. bash 3.2 was not tested. All 5 members waited on the trust
prompt. In their commands, `team` and `app` are the shell functions of the
README, and `<dir>` is the session folder.

U10 ran with hc 0.1.23 and herdr-app 0.1.21, on the scratch copy whose 5
members ran. The trust prompt was not accepted.

U11 and U12 ran after the docs run part 3, with hc 0.1.23, herdr-app 0.1.21
and Claude Code 2.1.348, in the core `at-test-p3`, on a scratch copy of
`0ce57291`.

## U1: the trust prompt and its keys

On the trust prompt, the status of the member is
`{app: claude-code, kind: permission, msg: 'trust this folder', state: blocked}`.
The options are `❯ No, exit` and then `Yes, I trust this folder`.

`hc keys <t> down` moves the cursor to `Yes, I trust this folder`. Then
`enter` confirms.

Result: `down`, then `enter`, accepts the prompt. The accept is an
inference from the screen text "enter to confirm": the user did not press
enter, because the accept writes the trust list of the Claude config of the
user.

## U2: commands that start a stopped core

The first command was `hc server stop`. Then:

- `hc server status` started the core again. It printed `live 0` and
  `uptime_ms 9`, and the core process was back.
- `hc get t1` also started the core. It printed `not_found` for `t1`, and
  the core was up after the command.

Result: a check with `hc` that the core is down starts the core again. A
check must look for the core process, not use `hc`.

## U3: an open herdr-app window

Not probed again. The observation of 2026-12-13 stands (G6 and H4 of the
[facts note](20-orchestrator-facts.md)): an open herdr-app window for the
core starts the core again after `server stop`.

## U4: making and closing a space

`herdr-app do space.new --name probe-u4 --folder <dir>` printed JSON over
several lines, with the keys `space`, `tab` and `terminal`:
`{"space": "sp71b8...", "tab": "tb33...", "terminal": "t7"}`. The command
also opened a shell terminal (`t7`) in the core, in that space.
`jq -r .space` gets the space ID.

`herdr-app do space.close --id <space> --confirmed true` printed
`{"ok":true}` and removed `t7`. The arguments are `id` and `confirmed`.
`--space` is refused.

## U5: the labels of a member

- On a running member: `hc label <t> herdr.space=<id>`.
- At the start: `hc run --label herdr.space=<id>`. `--label K=V` can be
  given more than one time.
- `hc ls` does not show labels. `hc get <t>` shows them.

## U6: a permission dialog in the `manual` mode

A `Bash` permission dialog of a member in the `manual` mode lists these
options:

1. `Yes`
2. `Yes, and always allow access to <folder> from this project`
3. `Yes, and switch to auto mode`
4. `No`

The dialog also offers "tab to amend", and esc cancels.

Not probed: where option 2 saves its rule. Inference of the user: it saves
the rule in the local settings of the project
(`.claude/settings.local.json`). Each member loads this file, so the rule
reaches each member of the project.

## U7: a `send` to a member on the trust prompt

`team send lead hi` refused:

```text
{error: {kind: blocked, message: 't3 is blocked (permission)', hint: 'typing would answer its dialog; read its screen first (hc read t3), or --force'}}
```

The exit code was 9, and the screen did not change.

Result: a plain `send` does not answer the dialog. `keys` (U1) answers it.
`send --force` answers it with the selected answer (U11).

## U8: the label loop

The label loop of the README, a `while read` loop over the member names that
runs `team label`, labelled all 5 members. `team get` showed
`herdr.space=<space>` on each.

## U9: the folder of the herdr app

With `HERDR_APP_HOME="$dir/herdr/app"`, the app logged
`cannot serve <dir>/herdr/app/herdr-app.sock: path must be shorter than SUN_LEN`.
Then `app do space.new` failed with `no Herdr window at ...herdr-app.sock`,
so `space` was empty and the labels were `null`. In the layout of this
repository, the socket path
`~/git/graphyard/agent-team-dogfood/.agent-team/sessions/default-20261216-022443-c656/herdr/app/herdr-app.sock`
is 130 characters. The limit is about 108 bytes.

With a short `HERDR_APP_HOME`, a scratch folder of 50 characters, the same
block worked: the window opened on the team core, `space.new` printed
`{space, tab, terminal}`, `jq -r .space` gave the ID, the label loop labelled
all 5 members, and `app &` worked.

Result: the folder of the app must have a short path.

## U10: the herdr app block with a short folder

`README.md` lines 263 to 276 of the commit
`0ce57291774c8ef972bf3edd6705bfef1d531098` ran as written, in one shell, with
`HC_SESSION=at-test-p3` in place of `agent-team-default`. The space and the
labels were then made in the same shell.

- `apphome` was `/tmp/herdr-app.qj0p1d`, with mode 700. `app &` started with
  no warning or error line in its log, and `herdr-app.sock` was in `apphome`.
- `space=$(app do space.new ... | jq -r .space)` gave
  `spa2962901b83a621ee75c5c98cbaac27c`. Then `team ls` showed a new shell
  terminal in the team core, so the window was on the team core.
- The label loop labelled all 5 members: `team get` showed
  `herdr.space=<that space>` on each.
- The app filled `apphome` with its whole home (settings, mods, themes,
  telemetry: 8.6M). The folder and the socket file stayed after the app quit.
  A new `mktemp` at each start gives a new app home each time.

Result: with a short folder, the app, the space and the labels work.

## U11: `send --force` to a member on the trust prompt

`team send --force lead hi` exited 0 and printed
`{"started":false,"status":"blocked"}`. The Enter chose the selected
`No, exit`: the member printed "Claude Code didn't start because this
folder isn't trusted", and its state became `finished`.

Result: `send --force` answers the prompt with the selected answer, and
the member ends.

## U12: a second start of the herdr app

A second start of the app with the same `apphome` worked: the old
`herdr-app.sock` was still there, the app started with no socket error,
`space.new` printed a space, and a label on a member took it. A start of a
second app on the same folder while the first ran exited 0 at once, with no
output, and left one app process.

Result: the README advice to reuse the folder works.

## What stays open

- P4b: the accept by `enter` was not probed (U1), and so the status after
  the accept is not known.
- P10: how a command finds out that the herdr app runs for this core was
  not probed.
  [Section 5.10 of the orchestrator design](../40-orchestrator.md#510-spaces-in-the-herdr-app)
  relies on it.
