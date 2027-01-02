# Facts and probes for the orchestrator

Research date: 2026-12-15. This note collects what the
[orchestrator design](../40-orchestrator.md) relies on: the facts about
herdr and Claude Code with their sources, the notes of the dogfood
environment that the design uses, and the questions that a probe must
settle. A later probe of these subjects adds its facts here, with its date.
Each other fact keeps what was known on the research date.

## 1. Sources

There was no herdr checkout on the research machine. The facts about herdr
come from these sources:

- **Baseline:** the [herdr baseline](10-herdr-baseline.md), research of
  2026-12-09 on the herdr-core repository and docs.
- **Manual:** the hc manual that is embedded in the installed binary
  `~/.local/bin/herdr-core` (file date 2026-12-09), read with `strings`.
  `hc` was not run for this note.
- **App guide:** `~/.config/herdr-app/AGENTS.md` and
  `~/.config/herdr-app/herdr.d.ts` of the installed herdr app.
- **Generator:** the [configuration generator design](../20-config-generator.md),
  section 4, verified in spikes.
- **Runs:** the run records in `.agent-team/feedback/runs/`, and the notes
  of the dogfood environment that section 4 copies.

The Fable design review of 2026-12-15 checked each quote of the manual
below against the binary, word for word. The quotes of H14 were added after
that review, from the same `strings` output of the binary.

## 2. herdr

| ID | Fact | Source |
|---|---|---|
| H1 | `HC_SESSION` selects a core. The core reads its config and templates from `$XDG_CONFIG_HOME/herdr-core/`. Its terminals inherit `XDG_CONFIG_HOME`, `XDG_STATE_HOME` and `HC_SESSION`. | Generator, section 4 |
| H2 | Each member also inherits `HC_TERMINAL_SOCKET` and `HC_SCOPE`, so `hc send`, `hc keys` and `hc kill` reach the other members. herdr-core has no hooks and no access control: the core "is not a sandbox or a permission broker". | Run 2026-12-12 (`.agent-team/feedback/runs/2026-12-12-agent-team-gitignore.md` at commit `0ce57291`) D1; baseline section 4 |
| H3 | The core serves the templates of the session that it started with. A rebuild does not reach a running member or a member that starts later in the same core. | Run 2026-12-12 D8 |
| H4 | An open herdr-app window for the core starts the core again after `server stop`, with its old config. A later `server start` attaches to that stale core. | G6 (section 4) |
| H5 | "Put the first task in `run`: a send to a booting agent can be dropped." A template launch waits up to 60 seconds for readiness. If `first_message.sent` is false, the task was not sent: read the screen first, because "a trust dialog may need `hc keys <t> down enter`". "Without a launch task, startup idle still counts as stopped." | Manual |
| H6 | "One `hc wait` per tool call." `hc wait --children any` returns at the next news of a child or a message, with the reason `message`, `timeout` (180 seconds by default) or `not_started`. "Never sleep or poll". | Manual |
| H7 | The terminals that a terminal starts are its children. They end with it, unless they start with `--outlive-parent`. "hc itself notifies you when a child cannot report (blocked, error, exited)". "Sends and parent notes wait for an unfinished draft, up to 60 seconds since the person's last key", so a note is typed into the terminal of the parent. `notes = false` in the core config turns the notes off. | Manual; baseline section 3; app guide |
| H8 | `hc send` to a blocked terminal refuses with "typing would answer its dialog; read its screen first", unless `--force`. The exit code 9 means blocked. | Manual |
| H9 | `hc events` follows changes. The baseline names the filters `--terminal`, `--children-of` and `--label`. | Manual; baseline section 3 |
| H10 | "Never `hc server stop` or restart the user's core unless asked." "Tests need their own `HC_SESSION` and scratch XDG paths." A shell with the environment of another core gets "this shell carries Herdr's environment; run --fresh". | Manual |
| H11 | When the `HC_*` variables are cleared, `hc` uses the default core of the user. | Backlog row "Close the second path between members" |
| H12 | The app shows a terminal only when it has the label `herdr.space=<id>`. The space ID exists only after the app makes the space (`space.new` with a name and a folder). Closing a pane ends its terminal. | Run 2026-12-12 D2; app guide |
| H13 | Startup to ready takes 0.5 to 0.8 seconds. Claude Code reports its status with OSC 7501 by itself. | Generator, section 4 |
| H14 | `HC_SOCKET` is one of the session paths: "Session paths (HOME, XDG, HC_SESSION, HC_SOCKET) and service bookkeeping stay with the new launcher." An error text says "XDG_RUNTIME_DIR or HC_SOCKET differs from where the core started; set HC_SOCKET to the first path", so the variable names the socket of a core. | Manual; an error text of the binary |

## 3. Claude Code

| ID | Fact | Source |
|---|---|---|
| K1 | In the `auto` mode, Claude Code enforces deny rules, not allow rules. | Run 2026-12-12 D17; [process feedback](../80-development/50-process-feedback.md), section 4 |
| K2 | A `PreToolUse` hook that returns `deny` stops a call in the `auto` and the `manual` mode. A subagent obeys the deny rules and the hooks of its session. | [Member messages](../35-member-messages.md), section 4 |
| K3 | A `Bash(...)` deny rule matches after Claude Code splits the shell words, also with an env prefix or with `&& true` after the command. It cannot match a redirection (Claude Code 2.1.346). It also refuses a path form, `<path>/hc keys`, and `command hc keys` (Claude Code 2.1.353, K11). | Member messages, section 4; probe P7 |
| K4 | A folder in `permissions.additionalDirectories` asks no trust prompt. The trust answer for the project folder is saved once for each path. | [ADR 0016](../90-decisions/0016-extra-folders-in-settings.md); G5 |
| K5 | Claude Code records trust for exact paths. The trust prompt blocks the start. | Generator, section 4 |
| K6 | A `rmdir` of the folder of the shell asks the user, also in the `auto` mode. | Run 2026-12-12 D26 |
| K7 | A `cd` outside the working folders inside a compound command resets the shell to the start folder. A `cd` in one parallel batch with the command that needs it can run after that command. | Run additive-list-merge (`.agent-team/feedback/runs/2026-12-14-additive-list-merge.md` at commit `0ce57291`), analysis item 4; register row `I-15` |
| K8 | The build refuses `AskUserQuestion` as an unknown tool. | Backlog row "Let a persona deny `AskUserQuestion`" |
| K9 | `disableAllHooks` in the project settings, and managed settings, can turn off the send-message hook. | Member messages, section 7; backlog rows |
| K10 | An `Edit(//<path>)` deny rule refuses the file tools and a redirection (`>`, `>>`) or `tee` to the path that it names. A `Bash` command that writes the file itself, a git hook or a hook script passes it. | Member messages, sections 4 and 7 |
| K11 | With the deny rules `Bash(go clean*)`, `Bash(hc *)` and `Bash(hc)`, Claude Code 2.1.353 in the `auto` mode refused `hc keys plain`, `<absolute path>/hc keys abs-path`, `command hc keys command-builtin`, `cd sub && go clean -cache` and `go clean -cache`. It ran `./run-hc.sh` (a script that runs `hc keys`), `bash <<'EOF'` with `hc keys heredoc-shell` in the heredoc, and `sh -c 'hc keys sh-c'`. It ran `cat > written.sh <<'EOF'` with `hc keys in-a-file` in the heredoc, which only wrote the file. | Probe P7, 2026-12-20, run by the owner with `claude -p`, `--setting-sources project,local`, `--strict-mcp-config`, a `--settings` file, and fake `hc` and `go` scripts on the `PATH` |
| K12 | The `cwd` of the input of a `PreToolUse` hook on `Bash` is the folder of the shell before the call, also for each call of a parallel batch, and it follows a `cd` of an earlier call. A `cd` inside the same command is not in it. This probe had no batch with a `cd`: K13 has one. (Claude Code 2.1.353.) | Probe P13, 2026-12-20, same harness |
| K13 | In a parallel batch of `cd sub`, `pwd` and `git rev-parse --show-toplevel`, each hook got the old folder as `cwd`, the two later commands ran there, and the `cd` applied after the batch (3 runs of 3). The hook log held the three calls in call order, 0.18 to 0.22 s apart. The transcript held no tool call when a hook ran, also for a single call. | Probe PB1 of the guard task, 2026-12-20, run by the owner with `claude -p` |
| K18 | A late call of a batch can run in the new folder. In a batch that began with a `cd`, the hook of the second call, 0.5 s after the `cd`, got the old folder. A `git diff` of the same batch, 5 s after the `cd`, passed the guard and ran in the new folder. This is one case from a transcript, not a probe. The guard stays as it is: it refuses only git while a `cd` is open (owner decision G4-D9, 2026-12-23, which closed `B-097`). | Transcript of the reviewer, the batch of 2026-12-23T04:11:02Z |
| K14 | A `PreToolUse` hook that ran past its `timeout` did not block the call. One that exited 2 did. | Probe PB3 of the guard task, 2026-12-20, run by the owner with `claude -p` |
| K15 | A `PreToolUse` hook got `echo "$HOME"` with the variable as text. With the matcher `Bash\|Monitor` it got a `Monitor` call with `tool_input.command` and `cwd`. It refused `Write`, `Edit` and `NotebookEdit`, with absolute paths. Its environment held the `CLAUDE_CONFIG_DIR` and a test variable of the launch shell. | Probe PB2, PB4, PB5 and PB6 of the guard task, 2026-12-20, run by the owner with `claude -p` |
| K16 | When one hook rewrote a command with `allow` and `updatedInput`, a second hook of the same event got the command as the model wrote it, and the rewritten command ran. | Probe PB7 of the guard task, 2026-12-20, run by the owner with `claude -p` |
| K17 | After `mv` renamed the folder of the shell, the next hook got the new path as `cwd`, and `pwd` printed it. | Probe PB8 of the guard task, 2026-12-20, run by the owner with `claude -p` |
| K19 | With `"onFailure": "block"` in its settings entry, a `PreToolUse` hook on `Write` blocked the call in three cases: its command ended with a status other than 0 and 2, it ran past its `timeout` of 2 seconds, and its shell could not start. Claude Code ran the hook as `/bin/sh -c <command>`. (Claude Code 2.1.358, Linux.) | Probe of the task 2027-01-01-hook-exit-status, 2027-01-01, run for the owner with `claude -p` |

## 4. Notes of the dogfood environment

The dogfood environment is a folder outside the repository, next to the
dogfood clone. Its notes of 2026-12-15 that the design uses are copied
here, shortened:

- **Wrappers.** `team.sh` and `gui.sh` run `hc` and `herdr-app` with
  `HC_SESSION=at-test-dogfood` and the XDG folders of one session folder,
  written into the script (`default-20261215-055913-66c5`). Each new build
  needs an edit of both scripts.
- **Origin.** The dogfood clone pushes to a local bare repository. Its
  `pre-receive` hook refuses a branch update without a `tested <tree>`
  note. Main then goes from there to GitHub by hand.
- **G3, session name.** The README example `HC_SESSION=agent-team-default`
  is fine for users. The dogfood environment needs an `at-test-*` name.
- **G4, trust prompts.** In a project folder that Claude Code has not
  seen, each member first asks whether the user trusts the project folder.
  The default answer is "No, exit", which ends the member. Five members
  give five or more prompts.
- **G5, saved answers.** The trust answer for the project folder is saved
  for good, once for each path. A scratch or `/tmp` clone asks again for
  each new path and leaves entries in the trust list of the user.
- **G6, stopping.** An open herdr-app window for the core of the team
  starts the core again right after `server stop`, with the config that
  the window opened with. A later `server start` for a new build attaches
  to that stale core, and a new member fails with "cannot start".
- **G7, the app.** To see a team in the app, start `herdr-app` with the
  same `HC_SESSION`, `XDG_CONFIG_HOME` and `XDG_STATE_HOME`, make a space
  (`herdr-app do space.new --name <n> --folder <project>`), and label each
  member `herdr.space=<space id>`.

## 5. To probe

Each claim below is not verified. The probe settles it. Each probe runs in
a core with an `at-test-*` name and scratch XDG folders (H10). The column
"Step" names the delivery step of the
[orchestrator design](../40-orchestrator.md) that is planned only after
the probe ran.

The column "Where" says who runs the probe (owner decision of
2026-12-15). A probe that needs `hc`, a herdr core, a live session or a
file of the user runs in the outside session. A probe of Claude Code alone
runs as a team task in the run of its step, after the live-probe harness
of register row `I-87` lands: today a member cannot run `claude`.

| ID | Question | Probe | Step | Where |
|---|---|---|---|---|
| P1 | From a terminal of another core, does `hc` reach the team core when the command sets `HC_SESSION` and the XDG folders and removes the other `HC_*` variables? | In a terminal of the herdr app, run `hc ls` with that environment; expect only the team terminals and no "run --fresh" error. | S2a1 | outside: `hc`; done 2026-12-15 |
| P2 | Which fields of `hc events` carry the terminal, its labels and its status change? Does the label filter work? | `hc schema`, then `hc events` with the label `team=<team>` while a fixture member goes from working to idle, blocked and exited. | S2b | outside: `hc` |
| P3 | Does the parent still get the notes of a child that started with `--outlive-parent`, and count it in `hc wait --children any`? Who gets the notes after the parent restarts? Does `hc` accept the caller ID `HC_TERMINAL_ID` when `HC_TERMINAL_SOCKET` is dropped (the manual: "Who is calling (`HC_TERMINAL_ID` inside a terminal)")? | Two shells in a test core: a parent starts a child with the flag; the child blocks; read the input of the parent and the reason of the wait. Restart the parent and repeat. Start a child with only `HC_SESSION`, the XDG folders and `HC_TERMINAL_ID` set, and read its parent in `hc get`. | S2c2 | outside: `hc` |
| P4a | Which status does `hc get` give a member that waits on the Claude Code trust prompt, and a member that started with no task? Does herdr report `blocked` before Claude Code reports its first status? Which screen text names the folder? | Start a member with no task in an untrusted scratch folder, and one in a trusted folder; `hc get` and `hc read --lines 0` for each. | S2a1 | outside: `hc`; done 2026-12-15 |
| P4b | Which keys accept the trust prompt? G4 says the default answer is "No, exit"; the manual says `down enter`. | After P4a: send the keys; check the status. | S2b | outside: `hc`; [partly done 2026-12-15](40-readme-probes.md) |
| P5 | Does a member still report its status and get messages when its launch sets `HC_SESSION` to a private name and removes the other `HC_*` variables? Does `hc` in it start a new empty core, or fail? | A fixture member with that launch in a test core: `hc ls`, `hc send <other member>`, a `SendMessage`, and its status in `hc get`. | S2f | outside: `hc` |
| P6 | Does Claude Code deliver a `SendMessage` to a session that is in a long `Bash` call, or only after the call ends? | Two sessions; one runs a 60-second command; the other sends. | S2c2 | outside: two live sessions |
| P7 | What does a `Bash(...)` deny rule see in a heredoc that feeds a shell, and in `cat > <file> <<EOF`? Does `Bash(go clean*)` refuse `cd x && go clean -cache`? Does `Bash(hc *)` refuse `~/.local/bin/hc keys`, `command hc keys` and a script that runs `hc keys`? | `claude -p` in the `auto` mode with a throwaway config (the harness of register row `I-87`). Each rule gets one form that must be refused and one that must run. | S2g; also the text of `I-77` and `I-82` | outside: a throwaway `claude -p` run; done 2026-12-20, K11 |
| P8 | Does Claude Code ask the trust prompt for a new worktree path below the work root, or for a new folder below a trusted folder? | Trust a folder; start `claude` in a new subfolder and in a new worktree below the work root. | S2b (the worktree start) | outside: a live session and its trust prompt |
| P9 | Where are the managed settings on Linux and macOS, and which keys drop the hooks of `--settings` (`allowManagedHooksOnly`, `disableAllHooks`)? | The Claude Code docs, then a live run with a managed settings file in a throwaway environment. | S2f | outside: a managed settings file of the system |
| P10 | How does a command find out that the herdr app runs for this core? What is the command form of `space.new`, and how does it return the space ID? | With the environment of `gui.sh`: `herdr-app do space.new` with a name and a folder (form from G7), then read the result. | S2h | outside: the herdr app; [partly done 2026-12-15](40-readme-probes.md) |
| P11 | Does `hc server status` name the config folder of a running core? | Start a test core; `hc server status --json`. | S2a1 | outside: `hc`; done 2026-12-15 |
| P12 | Does a deny rule refuse `AskUserQuestion` in the `auto` mode with no dialog? How many questions does one call take? | After the build accepts the tool: a member with the deny rule, and one without it. | S2c2 | team, after `I-87` |
| P13 | Does the input of a `PreToolUse` hook give the folder of the shell for a `Bash` call in a parallel batch? | The probe of the backlog row on the git folder hook (register row `I-20`). | S2g | outside: a throwaway `claude -p` run; done 2026-12-20, K12 |
| P14 | Does `agent-team stop`, run in a terminal of the core that it stops, finish its steps? | Run it in a member of a test core; check that the core is down and that the other terminals ended first. | S2d | outside: `hc` |
| P15 | What do `HC_SCOPE` and `HC_SOCKET` mean, and does a member need them? Does `hc` with a private `HC_SESSION` reach the team core when `HC_SOCKET` names its socket? | `hc schema`; compare their values in a member and in a child of the member; run `hc ls` with a private `HC_SESSION` and the `HC_SOCKET` of the team core. | S2f | outside: `hc` |
| P16 | When a parent note of herdr or a `SendMessage` arrives while an `AskUserQuestion` dialog is open in the session, does the text become an answer of the dialog? | A session with an open dialog; send a parent note (a child blocks) and a `SendMessage`; read the screen and the answer. | S2c2 | outside: a live session and a dialog |
| P17 | Where can the token use of each member be read, given that herdr gives no count for each member? | Read the transcript files of a member session after one turn, and sum the usage fields. | the first improve batch (before S2) | outside: the session files of the user |
| P18 | Does an `Edit` deny rule with a glob for the task folder, such as `Edit(//<work root>/*/status.md)`, refuse the file tools and a redirection to a matching file in the `auto` mode? | `claude -p` in the `auto` mode with a throwaway config: an `Edit`, a `Write` and an `echo x >> <file>` on two task folders. | S2c2 | team, after `I-87` |
