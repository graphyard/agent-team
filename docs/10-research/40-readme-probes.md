# Probes U1 to U6 for the README

Probe date: 2026-12-15. hc 0.1.23, herdr-app 0.1.21, Claude Code 2.1.348.
The user ran these probes in the outside session, in the scratch core
`at-test-udsprobe` with scratch XDG folders. They give the facts that the
starting instructions in the [README](../../README.md) use. U1 answers a
part of probe P4b and U4 a part of probe P10 of the
[facts note](20-orchestrator-facts.md). The last section lists what stays
open. In the commands, `<t>` is a terminal.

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

## What stays open

- P4b: the accept by `enter` was not probed (U1), and so the status after
  the accept is not known.
- P10: how a command finds out that the herdr app runs for this core was
  not probed.
  [Section 5.10 of the orchestrator design](../40-orchestrator.md#510-spaces-in-the-herdr-app)
  relies on it.
