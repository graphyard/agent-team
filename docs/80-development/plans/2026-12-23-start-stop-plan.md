# Plan: start and stop a team

Date: 2026-12-23. Step S2a1 of the
[orchestrator design](../../40-orchestrator.md#72-s2a1-start-and-stop). Branch:
`task/2026-12-23-start-stop`.

This plan holds no product code. "Tried on" lines come from read-only commands and from
throwaway programs. Facts with a P or U number are in the research pages
[30](../../10-research/30-orchestrator-probes.md),
[40](../../10-research/40-readme-probes.md) and
[50](../../10-research/50-start-stop-probes.md), which also has V1 to V9 (the viewer), N1 to N9 (the start and the
end of a core), X1 to X7 (the first message and the trust prompt), Y1 to Y12 (a Claude config of its own) and
W1 to W8 (what the docs of Claude Code, "the docs" below, and `hc schema` say: read, not run).
"Manual" is the text in the binary of hc 0.1.23, and "app guide" is the guide of herdr-app
0.1.21: both were read, not run. PC numbers are the probes of section 6.

**Owner decisions of 2026-12-23.** SS-1: the landings (section 1). SS-2: `stop` always ends
the team (4.2, 4.4). SS-3: `--app`. SS-4: `PATH` (section 2). SS-5 to SS-10: the viewer (4.5).
**Of 2026-12-24.** SS-12: a Claude config for each session, and a login with a token (section 2).

## 1. The landings

| Landing | Ships | Items that it closes | Criteria | Leaves out |
|---|---|---|---|---|
| A. Start, stop, hc | The setting that turns `/auto-mode-setup` off. The Claude config of a session, and the guard for the one of the user. The texts on `sessions/` and `state/`, and on two lanes. `start` with `--task` and `--hc-prefix`, `stop`, `hc` with `--print-env`. `stop` says that the folder stays. | `B-148`, `B-226`, `B-041`, `B-055` | T1 to T5 | The removal, the app, the hold |
| B. Removal | `stop` removes the session folder. `--keep`. | `B-119` | SS-2 | `prune`, which gets an item of its own |
| C. App and hold | `start --app`: the viewer, the window, the team space, the `work` tab. The hold that keeps the machine awake. | `B-195`, `B-144` | SS-5, and part 3 of S2a1-W | Task spaces (S2h) |

- **A lands with this task**, with ADR 0053, the popup and the texts: they are small, and a
  landing of their own costs a review and a verdict (SS-1). B and C are tasks of their own,
  which need A and not each other. The docs go in the same commit as their code.
- **Why the removal is not in A.** It trusts the check that the core is gone, which must run
  in real use first.
- **Why the app is not in A.** Its probes (PC1 to PC5) do not block a team with no window.

## 2. Rules for each command

The form is `agent-team <command> [flags] <session> ...`, with the flags first, as in
`task check`. `<session>` is the folder that `build` printed.

| Check, in this order | If it fails |
|---|---|
| The folder exists, and it is a folder and not a link | Exit 1: `<path> is not a session folder` |
| `manifest.json` is readable, with `schema` 1 | Exit 1, with the cause |
| `session_dir` is in the manifest (a new field) | Exit 1: `built by an older agent-team: build again` |
| `session_dir` is the same folder (`os.SameFile`) | Exit 1: `the folder was moved or copied from <session_dir>: build again` |
| `session_id` is valid and is the name of the folder | Exit 1, with both names |

The files of a session hold absolute paths, so a copy runs with the files of the original.

**The environment of `hc`** is that of the caller, with these changes:

| Variable | Rule | Reason |
|---|---|---|
| `HC_SESSION`, `XDG_CONFIG_HOME`, `XDG_STATE_HOME` | Set to the core and the session | P1 |
| Each other `HC_*` | Removed | `HC_SOCKET` wins over `HC_SESSION` (P15). A kept `HC_TERMINAL_ID` can name a wrong terminal (P1). |
| `CLAUDE_CONFIG_DIR` | `start` sets it to the Claude config of the session, and prints that path | SS-12 |
| `AGENT_TEAM_USER_CLAUDE_DIR` | `start` keeps its value when it has one. Else it sets it to the `CLAUDE_CONFIG_DIR` of the caller, or to `~/.claude` when that has no value. | The guard protects this folder too (below). In a shell of a core that `start` made, `CLAUDE_CONFIG_DIR` names the config of that session, and only this variable still names the folder of the user. |
| `CLAUDE_CODE_OAUTH_TOKEN` | Passed only to `hc server start`, also when `CLAUDECODE` is set. In each text that `start` prints from `hc`, from `claude` or from a screen, `<token>` stands in place of its value, also when line ends, blanks or frame characters (`│`) stand between its characters, as on a screen that wraps it. A screen that shows only a part of the token is not covered: `start` prints that part. | The login of the members (Y3) |
| `AI_AGENT`, and each other `CLAUDE*` | `start` removes them only when `CLAUDECODE` is set, and prints the names | The caller is a Claude session, and these variables tie a child to it. In a plain shell they are choices of the user. |
| Each other one, also `PATH` | Passed | An explicit `hc server start` gives the core the environment of the caller, with the same `PATH` (N2). |

`start` prints no other value, because it can be a secret. The terminals get the environment of
the core, so `stop` and `hc` need no token. Before it writes or starts anything, `start` exits 1 when:

| Case | What it prints | Why |
|---|---|---|
| `CLAUDE_CODE_OAUTH_TOKEN` has no value | The name, and `claude setup-token` | Without it, each member stops at the login |
| One of these 8 names has a value: `ANTHROPIC_AUTH_TOKEN`, `ANTHROPIC_API_KEY`, and `CLAUDE_CODE_USE_` with `BEDROCK`, `VERTEX`, `FOUNDRY`, `ANTHROPIC_AWS`, `ANTHROPIC_GOOGLE_CLOUD` or `MANTLE` | Each name, never a value, and `env -u <name> agent-team start ...` | Claude Code takes each one before the token (W1, W8), so the members would use another account. For the API key, a new config also asks a question (W2). |
| `.claude/settings.json` or `.claude/settings.local.json` of a working folder has `apiKeyHelper`, or one of the 8 names with a value in `env` | The file and the name, never a value | The members load both files, and Claude Code takes these logins first too (W1, W8) |
| The folder that `AGENT_TEAM_USER_CLAUDE_DIR` gets by this rule is relative, or `HOME` has no value and it is needed | The variable that gave the value, and the value | It names another folder in each working folder, so the guard would protect a wrong one |
| A path in `trust_paths` is relative or not there | The path | It has no real path to trust (`B-010`) |

A settings file that is missing or is no valid JSON is no reason to refuse: Claude Code reads it, and a dialog makes
`start` fail. `start` does not look at settings that an administrator manages, or at a sign-in to a gateway.

**The Claude config of the session** (SS-12) is the folder
`<project>/.agent-team/state/<team>/claude/<session id>/`. `start` makes it in step 3 of 4.1:

1. If this folder, or `claude/` above it, is a link, exit 1. If it has a `.claude.json`, leave its text as it is: Claude Code wrote it since.
   Set the modes of step 2 and 3 again. Exit 1 with the path when it is a link or no regular file, is no JSON, or does not trust each folder of
   `trust_paths`: else each later `start` stops at the trust prompt, and nothing says why.
2. Make the folder with mode 0700. Run `claude --version` with this folder as its config, and without the token.
   The version is the first word of the output: three numbers with dots between them. Else exit 1, with the output.
3. Write `.claude.json` with mode 0600, through a temporary file and a rename. It has three keys (Y2):
   `hasCompletedOnboarding`, `lastOnboardingVersion` (that version), and in `projects`
   `hasTrustDialogAccepted` for the real path of each folder of `trust_paths`, and for no other.

With it, a built member had no dialog (Y3). With an empty config, it stopped at the first-run screen (Y1).
The docs do not name the three keys. If they change, a dialog comes, and `start` fails with the screen.

**The guard** protects the folder that `CLAUDE_CONFIG_DIR` names, which is now the config of the
session. So it protects the folder of `AGENT_TEAM_USER_CLAUDE_DIR` in the same way. Without this
variable, as in a team that a person starts with `hc`, it works as today. That a hook gets the
variable is an *inference* from `CLAUDE_CONFIG_DIR` (Y7): `TestLiveStart` shows it.

- `start` passes on a folder that does not exist, as on a new machine with only a token: the guard compares
  paths as text, no member reads the folder, and Claude Code can make it later.
- The guard also protects `claude/` below its constant `STATE`, so the configs of all sessions of the team, and that path
  itself when it is a link. Reading stays allowed, because the improve step reads the transcripts.
- `~/.claude.json` is not in `~/.claude`. As today, only the rule `Edit(~/.claude.json)` covers it, and
  a redirection to it passes. `B-180` stays open for that, and for a team that `hc` starts.

**The core name.** `<prefix><session id>`, as in the design. `hc` refuses a name that is too
long, and starts no core (N3). It counts the socket path of the holder, the longest one (N9).
With the folder `/run/user/1000/herdr-core/` and the limit of 107 bytes, a core name has at
most 60 characters (for the path of the core alone: 76). The prefix `agent-team-` and the end
of an ID from `build` take 32, so a **team name has at most 28** (for the core alone: 44).
The schema allows 32, so 29 to 32 fail. With `--hc-prefix at-test-` it is 31.

`start` finds this in step 4 of 4.1, prints the error of `hc`, and adds `use a shorter
--hc-prefix, or build with a shorter --id`. `start` alone is enough: `build` does not know
the prefix or the socket folder, and a new build takes one command.

**Exit codes.** 0: done. 1: failed or refused. 2: usage. `hc` returns the code of `hc`.

**The lock.** `start` and `stop` hold an exclusive `flock` on `run.lock` in the session
folder, and do not follow a link with this name. The second caller does not wait, and exits 1 with the way to go on. The system frees the lock when the
process ends. A command that ends in a living process frees the lock with `LOCK_UN` and does not only close the file:
a program that starts at the same time has a copy of the open file until its `exec`, and the copy would keep the lock.
Each command reads the manifest again after it has the lock, and uses what it read then.

**The start record.** `run.json`, next to `manifest.json`: `schema` and `core`. C adds
`machine`. The design has more fields (D1 of section 10), and the place `state/run.json`: a
third folder with the name `state` (`B-226`).

## 3. States and their sources

### 3.1 The core

On Linux, the commands find a core in `/proc`: a process `herdr-core serve` or
`herdr-core hold`, with its `HC_SESSION` and `XDG_CONFIG_HOME`. They never ask `hc`, which
starts a stopped core (U2).

*Tried on:* a read-only script, `python3 cores.py`: 16 processes of `herdr-core`, `hc` and
`herdr-app`, 0 unreadable. Each team had one `serve` and one `hold` with its own values.

| State | How it looks | Source | `start` | `stop` |
|---|---|---|---|---|
| Down | No process has the name or the folder | U2, P11 | Goes on | Ends no core. Goes to the folder. |
| Ours | `serve` with our name and our folder. It has no `hold` before its first terminal (N1). | P11, the script | Refuses: `the team runs already`, with the commands to attach and to stop | Ends it |
| Name taken | Our name with another folder | P11 (both values are readable) | Refuses, and prints the folder | Refuses, and prints the folder |
| Other name | Our folder with another name, such as a team that a person started with `hc` | The script | Refuses, and prints the name | Ends the core with that name |
| Holder only | `hold` and no `serve` | Not seen after a stop (N6). Not known after a crash. | Refuses, and prints the PID | Waits, then fails |
| Unreadable | A `herdr-core` process of this user, with no readable environment | Not seen | Refuses, and prints the PID | Refuses, and prints the PID |
| No `/proc` | macOS | P11 | Section 5, macOS | Section 5, macOS |

A match needs the folder. So `stop` cannot end the core of another team, also when both have the same name.
"Our folder" means that `XDG_CONFIG_HOME` of the process and `herdr/config` of the session are the same folder
(`os.SameFile`), also through a link. When a folder is gone, the paths are compared as text.

### 3.2 A member

`start` reads `hc get --json <member>` every 250 ms, for all members in one loop, and for at
most 120 seconds. The rule against polling (R22) is about the turns of a member.

| State | How it looks | Source | `start` |
|---|---|---|---|
| Starting | `live`, status `null` | P4b, P4a | Waits |
| Ready | `live`, status `idle` of `claude-code`. In the mode `auto`, the screen also has `auto mode on`, with a word end after it. | P4b, Y3 | Counts it as ready. Without the words, it waits until the limit, and fails with the screen. |
| Ready with a task | The same rule for the screen. The status can also be `working` or `done`, and the output of `hc run --bg` had `first_message.sent` true. | Y4, Y5, W6, the look below | The same |
| Task not sent | In that output, `first_message.sent` is false, or there is no `first_message`, with any exit code | X1, manual | Fails with the reason, or with the missing field and the version of `hc`, and the screen. It never sends the task again: the text can be there already (manual). |
| A dialog | `blocked`, also on the trust prompt for a path that is not in the config | P4a, U6 | Fails with the name and the screen. It presses no key, so the prompt stays open. |
| A dialog with no status | `null` until the limit, for example an MCP dialog | P4a | Fails with the name and the screen |
| Error | Status `error` | Manual | Fails with the name and the screen |
| Ended | `finished`, with `exit_code`. `hc run --bg` can still say `live` (N5). | U11, N5 | Fails with the exit code and the last screen |
| Gone | `hc get` exits 3, and the core has the PID that `hc server start` printed | Manual | Only this member fails: `its terminal is gone`. The others go on. |
| The core ended | `hc get` exits 3 or shows an ended program, and no core of ours has that PID. The name and the folder do not tell it: the `hc get` starts a new, empty core with both (U2). | U2 | Each member fails: `the core ended during the start`. `start` calls `hc` no more, and names only `agent-team stop`. With no `/proc` it cannot know this, and takes the member as gone. |

One run names each member that is not ready. *Tried on:* a member with the status `working` in `hc get developer --json`.
`hc read developer | grep -n -i 'auto mode'` gave `33:  ⏵⏵ auto mode on (shift+tab to cycle) · esc to interrupt`.
**Why not `hc get`.** Its `first_message` is only a message that was not sent (W6). After a success
it is `null` (Y5), so a `start` that waits for `sent` there fails for each task.

**What the check misses:**

- A popup that leaves the status `idle` and the footer on the screen. Landing A turns that of
  `B-148` off. A popup after "ready" is for the check before each `send` (`B-040`).
- A token that is expired or wrong: `start` does not check it. LC1 (section 7) will show what happens. *Inference:* the member is `idle` as with a good one, so
  without a task `start` exits 0, and the first turn fails. With a task, `sent` is true. Then `start` fails
  if it sees the status `error`, and exits 0 if it sees `working` or `done`.

## 4. The commands

### 4.1 `agent-team start [--task <file>] [--hc-prefix <prefix>] [--app] <session>`

| Step | Action | When it fails, what is there | What `start` does |
|---|---|---|---|
| 1 | Check the arguments: the session, the prefix (`[a-z0-9-]`), the variables, the settings files and `trust_paths` (section 2), and the task file (not empty, at most 100 KiB). With `--task`, find the member that gets it (below). Find `hc` and `claude` on the `PATH`. `--app` comes with landing C (4.5). | Nothing | Exit 1. A bad flag is exit 2. |
| 2 | Take the lock. Look for the core (3.1). | `run.lock` | Exit 1 |
| 3 | Make the Claude config (section 2). Write `run.json` through a temporary file and a rename. | `run.lock`, and possibly the config, which the next `start` completes | Exit 1 |
| 4 | `hc server start`. The process with the `pid` of its output must be ours (3.1), and `live` must be 0. | The record, and possibly a core | Exit 1 with the error of `hc`, or `a core ran already` |
| 5 | `hc run --bg <args>` for each member, in the order of `members.json`, but the hub last (O3). The member of the task gets its text as the last argument. An output with an `address` is a start, with any exit code. | The core and the members before this one | Starts no other member. Goes to step 7. |
| 6 | Wait for each member (3.2) | The core and all members | Prints each member that is not ready |
| 7 | Print the result | | Exit 0, or exit 1 with the two ways to go on |

- **The task goes to the hub** of the team (`messages.hub`), which is the field `hub` of the
  manifest. With no hub, a team of one member gives it to that member. Each other team refuses
  `--task` in step 1: `--task needs a hub: set messages.hub in the team, and build again`.
- **`start` never ends what it started**, so a person can answer the dialog and go on.
- **The record comes before the core**, so after a crash, `stop` and `hc` know its name.
- **The output of `hc server start` does not name the core.** Its `core.name` is the host
  name. It exits 0 also when the core ran before (N1), so only `live` and the process count.
- **`start` keeps the `address` that `hc run` prints** (for example `t4`) and uses it in
  each later call. A finished terminal of an earlier start can have the same name (N7).
- **The exit code of `hc run` does not decide**, because no probe recorded it for a task that
  was not sent (X1). `start` keeps `first_message` of the output for step 6.
- **Ctrl+c** ends the running `hc` command and goes to step 7, with exit 1. The core has a
  session of its own (N4), so ctrl+c does not reach it.

Output: the core and the version of `hc`, the path of the Claude config of the session, one line for each
ready member, and the commands to attach to the hub (with no hub: to the first member) and to stop.
On a failure, stderr has the name, the status and the screen of each such member, and says that the core runs.

### 4.2 `agent-team stop [--keep] <session>`

| Step | Landing | Action | When it fails, what is there | What `stop` does |
|---|---|---|---|---|
| 1 | A | Check the session. Take the lock. Find the core by the folder, and by the name in `run.json`. | Everything as before | Exit 1 |
| 2 | A | Refuse when the caller is a terminal of this core (`HC_SESSION`) | Everything as before | Exit 1: `run stop from a terminal outside the team` |
| 3 | A | Refuse when a `herdr-app` process has the `HC_SESSION` of this core. The window of the viewer has another one. | Everything as before | Exit 1 with the PID: `close the window first` |
| 4 | C | Remove the link of the viewer (4.5) | The core, and possibly the link | Prints the error, goes on, and exits 1 at the end |
| 5 | A | If the core runs: `hc server stop` | Possibly the core | Goes to step 6, which decides |
| 6 | A | Wait up to 10 seconds until no `serve` and no `hold` has the folder or the name. Then look for 5 seconds more. | The core, or a new one | Exit 1 with the PID and the folder of the core. The session folder stays. |
| 7 | B | Without `--keep`: remove the folder (4.4) | A part of the folder | Exit 1 with the path of the rest |

- **After step 5, `stop` never calls `hc` on the team core.** It would start it.
- **The two times.** 10 seconds are for a loaded machine or a real team, which nobody
  measured: with two terminals on an idle one, the end took about 0.2 seconds (N6). 5 seconds
  are for a link, which starts the core again "within seconds" (V4). PC3 measures it.
- A program that a member detached can survive (manual). `stop` does not look for it.

Output: `stopped <core>` or `<core> was not running`. Then `kept <folder>` or `removed <folder>`,
and `kept <path>` for the Claude config of the session, if there is one. No landing removes that one: it holds the
transcripts, which the improve step counts.

**A link that a person made by hand, in landing A.** Another core can have a link to
the team core (`hc machine add`). `stop` does not see it. After step 5, the link starts
the core again within seconds (V4), with the name of the team and the folders of the
other core. Step 6 looks for the name too, finds it, and prints:

```text
agent-team: the core <name> runs again (PID <n>, config <folder>).
Another herdr core has a link to it, or an app window is open on it.
Remove the link there (hc machine rm <its name>), then end this core:
  HC_SESSION='<name>' XDG_CONFIG_HOME='<folder>' XDG_STATE_HOME='<its folder>' hc server stop
```

A second `stop` refuses (3.1, name taken), because this core has the folders of
another one. If the link takes more than 5 seconds, `stop` reports success by mistake.
The next `start` of the session then refuses.

### 4.3 `agent-team hc <session> -- <args>` and `agent-team hc --print-env <session>`

1. Check the session. Read the core name from `run.json`. With no record, exit 1:
   `the team did not start: run agent-team start`.
2. With `--print-env`, print and exit 0. No core is necessary.
3. If the core is not ours (3.1), exit 1. Without this check, `hc` starts an empty one.
4. Run `hc <args>` with the environment and the terminal of the caller. Exit with its
   code. No `<args>` is a usage error.

`--print-env` prints lines for `eval`, with each value in shell quotes:

```text
unset HC_SCOPE HC_SOCKET
export HC_SESSION='agent-team-default-20261224-021043-ffac'
export XDG_CONFIG_HOME='<session>/herdr/config'
export XDG_STATE_HOME='<session>/herdr/state'
```

The `unset` line has the `HC_*` names of the caller. The README uses `eval` only in a
subshell, because `git` and `gh` read `XDG_CONFIG_HOME`.

### 4.4 The removal of a session folder (landing B)

It removes one thing: the folder `<project>/.agent-team/sessions/<session id>`. It never
touches `.agent-team/state/`, with the Claude configs, the work folder, the viewer, or another session.

| Check, after the core is down | If it fails, the whole folder stays |
|---|---|
| The checks of section 2 | They ran in step 1 of 4.2: exit 1, and the core runs |
| The core is confirmed down (4.2, step 6) | Exit 1. On a system with no `/proc`, always. |
| The parent folder is `sessions`, in `.agent-team` | Exit 0, with the reason |
| Each entry is known (the list below) | Exit 0: `kept <folder>: not from agent-team: <entries>` |

The last two rows exit 0: the team ended, and a person decides about the data
(SS-2). To remove the folder later, move the entry and run `stop` again.

Known entries: in the session folder `herdr`, `machines`, `manifest.json`, `run.json` and
`run.lock`. In `herdr/` `config`, `state` and `members.json`. In `herdr/config/`
`herdr-core`. In `herdr/state/` `herdr-core` and `claude`.

How it removes, with each path relative to an `os.OpenRoot` of `sessions/`, so that no
`..` and no link leads out:

1. `Lstat` the session ID. It must be a folder. Then check the entries.
2. Rename it to `.tmp-removed-<session id>`. `ValidID` refuses that name, so no command
   takes a folder that is removed in part.
3. `RemoveAll`, which removes a link and not its target. If it fails, print the path that
   is left and exit 1.

*Tried on:* a throwaway program, `go run ./rm`. It kept the targets of two links, and refused
a session that is a link and an ID with dots. After a read-only part, the renamed folder stayed.

*Tried on:* the known entries, with `ls -A` on the 14 session folders of this project. 11
pass. 3 have `herdr/config/Code`, of 23 to 25 MB, with a session database. VS Code wrote
it: a program that starts in a shell of the core gets `XDG_CONFIG_HOME` of the session.

**What the check misses.** A file that a person puts below `machines/` or `herdr-core/` is
removed. Python writes `__pycache__` there, so a check of each file would keep real folders.

### 4.5 The viewer and the hold (landing C)

**The viewer** is one herdr core for each user. Its window shows only the
teams that started with `--app`, each one as a machine (V1 to V3). `start --app` on a running
team adds it. The app opens a shell in an empty viewer (P10). That shell is no agent.

| Part | Value |
|---|---|
| Core name | `agent-team-viewer`. `start` refuses a team core with this name, which `--id viewer` gives. |
| Folders | `<data home>/agent-team/viewer/`: `config/`, `state/`, `app/` (the `HERDR_APP_HOME`), `links/`, `viewer.lock`. Mode 0700, because its config reaches the core of each team. Next to `work/`, so no project owns them, and no removal reaches them. |
| Start and end | `start --app` starts it when it does not run. It gets no token and no config of a team, because it has no agent. The user ends it, with the command in the README (SS-8). It stays when the last team stops: its window can be open, its shell can hold work, and an open window starts it again (U3). |
| Machine name | `<project folder>-<team>-<4 hex of the hash of the session path>` (SS-7): each team can have the name `default`, and `stop` must remove only its own link |
| Link record | `links/<machine name>` holds the path of the session. One file for each team, so two teams never write one file. |

**The link** is `hc machine add --via "'<agent-team>' link '<session>'" --name <machine> --session <core>`
in the viewer. `hc` gives the `--via` command one shell line as its last argument
(manual). `agent-team link` checks the session and looks for its core (3.1). If the core
is down, it exits 1. Else it runs the line with the environment of the core.

- **Why a guard, and not only the folders** (L18). With the folders alone, the link still
  starts an empty core after a crash, after a `stop` that ended in the middle, or for a
  deleted folder. The guard starts none. It sets the folders too, so if the core ends
  between the look and the line, `stop` knows the new core as its own.
- On a system with no `/proc`, it checks only that the session folder is there.

**`start --app`** does these steps after each member is ready, so an app problem never
stops the team. On a team that runs, it does only these steps, and skips what is there.

| Step | Action | When it fails, what is left |
|---|---|---|
| 0 | With step 1 of 4.1: `herdr-app` is on the `PATH`, the socket path has at most 100 bytes (U9), and a window is open or a display is set (`DISPLAY`, `WAYLAND_DISPLAY`; not checked on macOS) | Nothing started |
| 1 | Take `viewer.lock`, and wait up to 30 seconds | The team |
| 2 | If the viewer is down: make its folders, and `hc server start` | Possibly the viewer |
| 3 | For each record in `links/` whose core is down (with no `/proc`: whose folder is gone): `machine rm`, then delete the record | Old links, which the guard makes harmless |
| 4 | Write the link record, add the link, and wait up to 30 seconds for `connected` | The record and possibly the link: `stop` removes both |
| 5 | If `herdr-app status` exits 2: start the app on the viewer, detached, and wait up to 30 seconds for exit 0 | The link. The team shows when the window opens. |
| 6 | Look in `herdr-app ls` for the team space: its name, on this machine. If it is not there, `space.new` on the project folder. | The link and the window |
| 7 | If the space has no tab `work`, `tab.new` on the work folder. The manifest gets `work_root`. | A space with no `work` tab |
| 8 | Label each member in the team core, in the order of `members.json`: `herdr.space=<id>`, without the prefix `<machine>/`. Name its tab after it with `tab.rename`. | A space with some members |

After a failure, `start` prints the step and `the team runs`, and exits 1. The shell of the space and of the tab starts with
`env -u XDG_CONFIG_HOME -u XDG_STATE_HOME -u CLAUDE_CODE_OAUTH_TOKEN CLAUDE_CONFIG_DIR=<folder of the user> <shell>`: a program
in it does not write into the session folder or get the token, and `claude` uses the config of the user, which
`AGENT_TEAM_USER_CLAUDE_DIR` names. When that is `~/.claude`, `-u CLAUDE_CONFIG_DIR` stands there instead: with the variable
set, Claude Code would not read `~/.claude.json` (*inference* from Y2).

**A new build gets a new space** (SS-6): a space comes back for the same core (V6, V9), and
not for a new one (V8). Steps 6 to 8 look first, so a second run makes no second space.

- **One tab for each member, with its name** (SS-10): a member that is blocked is one click
  away. What the label alone does is not known (PC4).
- `view.json` of the app can keep entries of old builds, which show nothing after
  `machine rm` (V7). agent-team never writes that file: its format belongs to the app.

**`stop`, step 4.** With no link record it does nothing. Else it takes `viewer.lock`.

| State | What `stop` does |
|---|---|
| The viewer runs | `hc machine rm <machine>` in the viewer, then deletes the record. The space leaves the window (V7). |
| The viewer is down | Calls no `hc`, which would start it. No link can act now. The record stays, and step 3 of the next `start --app` removes the link. |
| `machine rm` fails | Goes on. The guard does not start the core again. Step 6 of 4.2 looks. |

**The limit.** The viewer reaches every team. A member gets the `HC_SESSION` of its own
core, and `start` removes the one of the caller, so no member inherits the name of the
viewer, and a test pins it (SS-9). A member that sets it on purpose reaches the viewer (H2).

**The hold** lasts while the core runs. `start` adds one terminal to the team core,
`keep-awake`, with
`systemd-inhibit --what=idle:sleep --who=agent-team --why=<core> --mode=block sleep infinity`,
or `caffeinate -i` on macOS. It ends with the core. If the program is missing, or a
member has that name, `start` prints a line and does not fail.

*Tried on:* `systemd-inhibit --what=idle:sleep --who=plan-probe --why=probe --mode=block systemd-inhibit --list --no-legend`
on Linux: the list had 1 line of `plan-probe`. In a terminal of a core, the hold was there,
and was gone 1 second after `hc server stop` (N8).

## 5. Edge cases

| Case | Answer |
|---|---|
| Answered in the section of the step | A core with this name runs: 3.1. Two starts at once: section 2, the lock. Ctrl+c: 4.1. A member that ends at once or never gets ready: 3.2. A trust prompt: 3.2. A window that starts the core again: 4.2, steps 3 and 6. `stop` from a terminal of its own core: 4.2, step 2 (step S2c decides about the orchestrator, P14). A file of a user in the session folder: 4.4. |
| The user logs out | Not tried. `hc` reports `keeps_running_after_logout: true` (N1). |
| A core name that is too long | Section 2: step 4 of `start` fails, and no core starts. |
| A session that starts again after `stop` | It keeps its Claude config (2), which only `TestLiveStart` runs. It starts: `live` is 0, `finished` counts the old terminals, and a used name is free (N7). But the app sets `keep` on the terminals that it shows (app guide), and kept ones come back as shells (manual). Then `live` is not 0, and step 4 of 4.1 fails: `build again`. |
| A read-only session folder | `run.lock` cannot be written: exit 1 before anything starts |
| A path with a space | Arguments go to `hc` as a list, with no shell. Printed commands use `herdr.ShellQuote`. |
| `hc` or `claude` is missing | `start`: exit 1 in step 1. For `hc` also `agent-team hc`, and `stop` only when a core runs. |
| A persona `env` sets `CLAUDE_CONFIG_DIR` | That member reads another config. If a dialog comes, `start` fails with the screen. `B-007` is to refuse such a persona. |
| The working folder is the home folder | Claude Code keeps a trust answer there for one session only (X7). Whether the entry in the config works there is not known. If not, `start` fails with the screen. |
| `start` from a member of a team | Its shell has no token (Y7), so `start` refuses. Today a person starts the team. |
| The caller is a shell that an earlier `start` made | `HC_*` and the two `XDG_*` folders name the old session: `start` replaces or removes them. `CLAUDE_CONFIG_DIR` names the old config: not used, because `AGENT_TEAM_USER_CLAUDE_DIR` has a value, which stays. `CLAUDE_CODE_OAUTH_TOKEN` is there in a plain shell of the core (*inference*), and it is the same login. It is not there in the shells of landing C: `start` refuses, and the user exports it again. The 8 names of other logins have no value from the old `start`, which refused them: one that has a value now is new, and refused. `CLAUDECODE` and `AI_AGENT` are not there, because the old `start` removed them. `PATH` and each other one are those of the first caller. |
| Another version of `hc` | `start` prints the version and goes on. If a field that it needs is missing, it exits 1 and names the field and the version. |
| A session folder that is moved, copied, a link, or from an older build; the `CLAUDE_CONFIG_DIR` of the caller not set, relative, or missing; no token; another login | Section 2 |
| `stop` on a core that is gone, or that never started | 4.2: calls no `hc` on it, handles the folder, exit 0 |
| macOS | `start` relies on the output of `hc server start`: with `live` above 0 it refuses. `hc` runs without the check of 4.3, step 3. `stop` runs `hc server stop`, keeps the folder, says that it cannot confirm the end of the core, and exits 1. |

For landing C:

| Case | Answer |
|---|---|
| Answered in 4.5 | The viewer is down at `stop`, or `machine rm` fails: the `stop` table. The last team stops: "Start and end". A second `start --app` while the window is open: step 5 uses the window. The shell of the space has the folders of the session: `env -u`, and PC4 shows if the form works. |
| Two projects whose teams have the same name; two sessions of one team | The machine name has the hash of the session path. The space name is `<project folder> <team>`. |
| `stop` ended in the middle, or a deleted session folder | The guard starts no core. The next `start --app` removes the link (step 3). |
| The window is closed, and the viewer runs | The teams go on. `start --app` on a running team does only the app steps: it opens the window, and the spaces come back (V6). A plain `start` still refuses. |
| `herdr.space` on a member with the ID of a space of the viewer | The app guide has two texts: the label works without the prefix, and terminals of another machine stay out unless the app started them. PC4 decides. |
| The socket path is too long; no display; the app is not installed | Step 0. A start without `--app` needs none of them. |
| macOS | A link, a window and a display were never probed there. `stop` calls `machine rm` with no look at the viewer. |

## 6. Live probes for the owner, before the task of landing C

Landing A waits for LC1 and LC2 of section 7, and for none of these. PC1 to PC5 run on Linux, in one bash shell outside the team, with
no Claude Code and no change of personal settings. PC4 opens a window. No command can reach your
default core: each function fails when the core name is empty. The script is in the research page,
[Probes to run before landing C](../../10-research/50-start-stop-probes.md#probes-to-run-before-landing-c).

| Probe | If the result differs from the plan |
|---|---|
| PC1 | If the long name is refused, the project part of the name gets shorter. If the line has other parts than a shell command, `agent-team link` changes. |
| PC2 | If the core comes back, the process of the link starts it and not a new link. Then the guard does not help, and `stop` must fail when `machine rm` fails. If the link does not come back after the start, `start --app` removes and adds it. |
| PC3 | The time decides the 5 seconds of 4.2, step 6. The folders decide the text for a link by hand. |
| PC4 | If the label does not show the member, step 8 uses `terminal.show` (V3), or `tab.new` with `hc attach`. If two members share one tab, step 8 also sets `herdr.tab`. If `argv` fails, the shells keep the folders, and SS-2 protects the data. |
| PC5 | If the core comes back after `machine rm`, SS-5 needs a new order. If `m1` comes back as a shell, the row on a second start in section 5 is confirmed. |

## 7. Tests

**The fake `hc`** behaves as
the records say: each command but `server stop` starts a stopped core (U2). It writes a
proc folder for its `serve` and `hold`. The code takes the proc folder as a parameter.
It has two forms with the same code. In most tests it runs in the test process, in place of the function that
runs a program: a case that waits to the limit of `start` has about 480 calls, and it needs the clock of
`testing/synctest`, which a second process does not see. For the contract test and for the dry run of the live tests, the
test binary is the fake under the names `hc`, `claude` and `herdr-core`, and starts real processes.

**How it stays true.**

1. Its answers are files in `testdata/hc/`, copied from the outputs of the probes, with
   the version. No answer is typed from memory. The outputs hold the host name, the user
   name and paths of the owner: the files have other values there.
2. One contract test has the calls and the facts that the plan uses, with a fixed count.
   `make test` runs it on the fake, and `go test -tags live` on the real `hc`. The owner
   runs it before each landing, and when `hc` gets a new version. Two of the facts: after a
   success, `hc run --bg` prints `first_message.sent` true, which no probe printed, and `hc get`
   has `null`. A member that works has `auto mode on` on its screen. Two facts of `claude`: `claude --version`
   leaves no `.claude.json` in a new config, and its output has the form of section 2.
3. The owner runs two live checks before the review of the code. LC1: a start with a made-up token, with a task
   and without one. Its result corrects 3.2. LC2: an `hc server restart` of a scratch core that has a made-up value in
   its environment, then a search for the value in the files of herdr.

"Fake" is `make test`. "Live" is run by the owner. Each fake test fails first.

| Criterion | Test | Where | Mutant that it must catch |
|---|---|---|---|
| T4 | `TestSettingsTurnOffAutoModeSetup`: each member has the override | `make test` | Remove the key |
| T1 | `TestStartStartsEachMember`: the calls, in order, with the environment. The record has `schema` and `core`, and no other field. | Fake | Skip the last member. Keep `HC_SOCKET`. Add `started` to the record. |
| T1 | `TestSessionConfig`: 8 cases, counted. A new config: its path, the modes 0700 and 0600, exactly the three keys, and the target of a linked trust path. A `.claude.json` that is there keeps each byte. The folder is a link, `claude/` above it is a link, `claude --version` fails, it exits 0 with a line that is no version, a trust path is relative, a trust path is missing: exit 1, and no file. | Fake | Use mode 0755. Use mode 0644. Put it in the session folder. Trust the link. Trust the parent too. Write over the file. Follow the link. Look for a link only at the last folder. Take each output as a version. Drop each other refusal. |
| T1 | `TestStartNeedsToken`: not set and empty (2 cases, counted). Exit 1 with the name and `claude setup-token`, no file written, no call of `hc` or `claude`. | Fake | Remove the check. Check after the lock. |
| T1 | `TestStartRefusesOtherLogins`: each of the 8 names of section 2, all 8 at once, and all 8 empty, which starts (10 cases, counted). Each name is in the error, and no value. | Fake | Remove each name, one at a time. Print the value. Refuse an empty one. |
| T1 | `TestStartRefusesLoginSettings`: 8 cases, counted. Exit 1 with the file and the name, and no value: `apiKeyHelper` and a name in `env`, each in both files, and `apiKeyHelper` in the folder of the second member. It starts: an empty value in `env`, no file, a file that is no JSON. | Fake | Read only `settings.json`. Read only the first folder. Skip `env`. Print the value. Refuse a file that is no JSON. |
| T1 | `TestTokenNowhere`: a marked token. 6 cases, counted: a success, the fake prints its environment in an error of `hc server start`, of `hc run` and of `claude`, and on the screen of a member that fails, and that screen wraps the token, with `│` before each line. No part of the token is in stdout, in stderr or in a file of the project. The control: the core has it. | Fake | Print the text as it is, for each of the 5 places. Search only for the token on one line. Give the token to `claude --version` and drop the replacement. Write the environment into `run.json`. |
| T1 | `TestOldSessionConfig`: 6 cases, counted, for a `.claude.json` that is there. Open modes: 0700 and 0600 after the start, and each byte as before. Exit 1 with the path, and no record: it does not name the working folder, it names it with no trust, it is no JSON, a link, or a folder. | Fake | Keep the modes. Drop each refusal. Write the file again. |
| T1 | `TestStartCoreEnds`: 4 cases, counted. Exit 3 with the same core: only that member fails. A new core with our name and folder, with exit 3 and with an ended program: each member fails, no `hc` call follows, and the text names only `stop`. No `/proc`: only that member fails. | Fake | Take exit 3 as the end of the core. Do not compare the PID. Look only at exit 3. |
| T1 | `TestLockReadsAgain`, `TestLockRefusesLink`, and `TestStartUsesLockedSession`: the hub changes between the two reads, and the new one gets the task. `TestStartRefusesChangedSession`: the new manifest has no hub, or another schema: exit 1, and only `run.lock` is there. | Fake | Return the session of the caller. Follow the link. Start with the members of the first read. |
| T1 | `TestStartNamesUserConfig`: 9 cases, counted. The `CLAUDE_CONFIG_DIR` of the caller is set, not set, empty, missing on the disk, and relative (exit 1). `HOME` is relative, or has no value (exit 1). Each error names the variable that gave the value. The caller is a shell of an earlier `start`: the old `AGENT_TEAM_USER_CLAUDE_DIR` stays, and it is relative (exit 1). The core gets the right folder, and the config of the session as `CLAUDE_CONFIG_DIR`. | Fake | Pass the config of the session in both. Drop the default. Refuse the missing one. Pass a relative one. Ignore the value that is there. |
| T1 | `TestGuardProtectsUserConfig`: a member writes with `Write`, a redirection and `cp`. Refused in the folder of the user and in that of the session (6 cases). Without the new variable, the folder of the user passes, as today (3 cases). Both counted. | `make test`, the real `guard.py` | Remove the new condition. Read the new variable in place of `CLAUDE_CONFIG_DIR`. Refuse without the variable. |
| T1 | `TestGuardProtectsSessionConfigs`: 6 cases, counted. Refused: `Write`, a redirection and `cp` into the config of another session, `ln -s` in the place of `state/<team>/claude`, and a write on that path when it is a link. A `cp` from there passes. | `make test`, the real `guard.py` | Remove the condition on `STATE`. Look only at the resolved path. Refuse a source. |
| T1 | `TestStartPrintsNoOtherValue`: a marked value is not in the output | Fake | Print the environment |
| T1 | `TestStartReadsFirstMessage`: the fake answers as in Y5, with `null` from `hc get` after a success. 7 cases, counted: `sent` true with `idle`, `working` and `done`, and the footer, is ready. `sent` true and `done` with no footer, and with `auto mode only`, `sent` false, and no `first_message` with exit 0, are exit 1 with the screen, and no `send`. | Fake, `testing/synctest` | Read `first_message.sent` from `hc get`. Take a missing field as sent. Send the task again. Skip the screen for a task. |
| T1 | `TestStartGivesTaskToHub`: 3 cases, counted. The hub is not the first name: it starts last, also without a task, and only it gets the text. One member and no hub: it gets the text. More members and no hub: exit 1, `messages.hub` in the error, no `hc` call and no `run.json`. | Fake | Give the task to the first name. Start the hub in the order of the names. Drop the refusal. |
| T1 | `TestManifestHub`: a build writes the hub, and an empty `hub` for a team with no `messages` | `make test` | Leave the field out. Write the first name. |
| T1 | `TestMemberStates`: 12 cases, counted: one for each of the 9 rows of 3.2 before `The core ended`, `idle` in the mode `auto` with no footer and with `auto mode only` (both exit 1), and `idle` in the mode `manual` with no footer (ready). On the trust prompt: exit 1 with the name and the screen, and no `keys` call. | Fake, `testing/synctest` | Count `null` as ready. Skip the screen check. Drop the word end. Ask for the footer in each mode. Press `enter`. |
| T1 | `TestStartRefuses`: one case for each core state of 3.1 | Fake | Match the name only. Match `serve` only. |
| T1 | `TestStartFailsAtEachStep`: a failure in each step of 4.1. Compare what is left. | Fake | Write the record last. End the core after a failure. |
| T1 | `TestStartReadsServerStart`: `live` above 0 with exit 0, a `pid` of another core, a name that is too long | Fake | Trust the exit code. Compare `core.name`. |
| T1 | `TestStartTwice`: the second one gets the lock error. Channels force the order. | Fake | Remove the lock |
| T1 | `TestLiveStart`: the caller has the token, and a scratch folder as its own config. Two members in one folder that Claude Code never saw get ready with no prompt. The hub gets a task: a write into the scratch folder, which the guard refuses, as its log shows. A second start of the session gets ready too, and a second build gets a second core. | Live | Not a mutant: the control is a member in a folder outside `trust_paths`. `start` fails with its name and the trust prompt, which stays open. |
| T2 | `TestStopCallsNoHCAfterServerStop`: the fake core is down at the end | Fake | Add an `hc get` after the stop |
| T2 | `TestStopOtherCore`: the same name with another folder is not ended | Fake | Match the name only |
| T1, T2 | `TestCoreFolder`: 4 cases, counted. A core that a person started through a link to our folder: `start` refuses, and `stop` ends it. Our core, when somebody deleted `herdr/config`: `stop` ends it. A core with our name and another folder, which is gone: `stop` refuses, and does not end it. | Fake | Compare the text only. Take no folder that is gone as ours. Take each one as ours. |
| T2 | `TestStopRefuses`: own terminal, open window, unreadable process | Fake | Remove each refusal |
| T2 | `TestStopCoreComesBack`: a core with our folder, and one with our name and another folder (a link by hand). Exit 1 with its PID and folder. | Fake, `testing/synctest` | Skip the second look. Look for the folder only. |
| SS-2 (B) | `TestStopKeepsUnknownEntry`: the core is down, exit 0, the folder is whole, and the output names the entry | Fake | Check before step 5. Remove the known part. |
| SS-2 (B) | `TestRemove`: links, a link as the session, unknown entries on each level, a read-only part, a neighbor session, `state/` | `make test` | Remove each check. Use `os.RemoveAll` on the path. |
| SS-2 (B) | `TestRemoveKnowsTheBuild`: a fresh build and the files of the fake core pass the check of the entries | Fake | Remove one known entry |
| T2 | `TestLiveStop`: no process has the folder or the name, and the output says that the folder stays | Live | The control is a core that a second one links |
| T3 | `TestHCPassesThrough`: arguments, stdin, stdout and exit code | Fake | Return 1 for each failure |
| T3 | `TestHCStartsNoCore`: a stopped core stays stopped | Fake | Remove the check |
| T3 | `TestPrintEnv`: `sh` reads the output back, with a space and a quote in the path | `make test` | Remove the quotes |
| T5 | `TestCommandsInDocs`: each synopsis is in the README and in the design. It extends the test of `task check`. | `make test` | Remove one line of the README |

More tests of landing A than the table has: `TestOpen` and `TestOpenRefuses` (the checks of section 2, 12 cases),
`TestStartInClaudeSession` (`AI_AGENT` and `CLAUDE*`), `TestStartPrefix`, `TestStartChecksTask`, `TestStartExitCodeOfRun`,
`TestStartInterrupted`, `TestStartStopsAtMember`, `TestStartLooksAgain`, `TestStopInterrupted`, `TestStopBadRecord`, `TestOutputFails`, `TestNoHC`, `TestBadProcFolder`, `TestRelativePath`, `TestConfigFolderFails`, `TestInterruptProgram`,
`TestStartOnNoProc` and `TestStopOnNoProc` (macOS), `TestStopNeverStarted`, `TestStopHolderOnly`,
`TestLockEndsWithACopy`, `TestCommandsCheckTheSession`, `TestProcesses`, `TestProcessesOfOthers`, `TestZeroHost`, `TestContract`,
and in `cmd/agent-team` `TestTeamCommandUsage`, `TestStartCommand`, `TestStopCommand`, `TestHCCommand`, `TestExitError` and
`TestSystemEnvironment`. The control of `TestLiveStart` is a test of its own, `TestLiveStartTrustPrompt`.
`TestHCPassesThrough` runs a small shell program under the name `hc`.

Landing C, with a fake `herdr-app` and a fake viewer that starts a stopped core through its
link (V4). The mutant is in parentheses:

- `TestStartApp`: a failure in each step of 4.5 (write the link record after the link).
- `TestStartAppAgain`: a closed window, an open one, a second team, a new build. It counts
  the spaces and the tabs (skip the look before `space.new`).
- `TestStopRemovesLinkFirst` (swap steps 4 and 5 of 4.2), and `TestStopViewer`: each row of
  the `stop` table of 4.5 (call `hc` on a viewer that is down).
- `TestLink`: a core that runs, one that is down, a deleted folder, and the environment of
  the line (remove the look; keep the folders of the viewer).
- `TestMemberDoesNotInheritViewer` (SS-9): `start --app` from a shell of the viewer. No
  process of the team has its `HC_SESSION` (keep the value of the caller).
- `TestSpaceShell`: 2 cases, counted. The shell gets the folder of the user as `CLAUDE_CONFIG_DIR`, and no such variable when that
  is `~/.claude`. It gets no token (keep the value of the core; set the variable in both cases).
- `TestMachineName`: two projects with the same folder name and team (leave out the hash).
- `TestTeamConfigHasNoMachines` (add the machine in the team core), `TestHold` (fail with no
  program), and `TestStartRefusesViewerName` (remove the check).

## 8. Changed files and their dependents

| Landing | File | Change | Dependents |
|---|---|---|---|
| A | `internal/claude/claude.go` | `skillOverrides` in the settings | `claude_test.go` (`isolationSettings`), and each `settings.json` in the goldens of `internal/session/testdata` |
| A | `internal/session/manifest.go`, `session.go` | `session_dir`, `hub` (from `resolve.Team.Hub`), and `Open`, which does the checks of section 2 | The goldens of `manifest.json`, section 9.4 of the generator page |
| A | `internal/claude/guard.py` | `protected` also reads `AGENT_TEAM_USER_CLAUDE_DIR`, and covers `claude/` below `STATE` | `guard_test.go`, the `guard.py` in the goldens, "Protected files" of the generator page, ADR 0044 |
| A | `internal/project` | `TeamStateDir`, the one home of the path `state/<team>`, and `WriteFile`, the write through a temporary file and a rename, which `start` uses too | `internal/resolve/team.go`, `internal/session` |
| A | `internal/tools/readme_test.go` | Goes away: it checks the loop with `team kill` in the README, which `agent-team stop` replaces | None |
| A | `internal/teamcore` | New package: environment, Claude config, name, process check, start, stop, hc. The path `state/<team>` comes from the function that the build uses (`B-175`). | Package map in `CLAUDE.md`, `.coverage-baseline.json` |
| A | `cmd/agent-team/commands.go`, `main.go` | Three commands | `main_test.go`, section 10 of the generator page, the README table |
| A | `internal/integration` | Live tests, which need `CLAUDE_CODE_OAUTH_TOKEN`. `procsWithEnv` gives way to the product function. | `checks_test.go`, and the TokenEconomizer check that uses it |
| A | `docs/90-decisions/0053-start-and-stop.md`, its index, the status lines of ADR 0001 and 0044 | New, amended | Section 8 of the design |
| A | `README.md`, `docs/20-config-generator.md`, `docs/30-team-workflow.md`, `docs/40-orchestrator.md`, `docs/80-development/50-process-feedback.md` | Section 9 of this plan | `B-119`, `B-175` (they point to section 9 of the generator page), `B-122`, `B-216` |
| B | `internal/session` | `Remove`, next to the code that writes the folder | The texts of A that say "keeps" |
| C | `internal/teamcore`, `internal/session/manifest.go`, `cmd/agent-team` | Viewer, `link`, hold, `work_root` | The goldens of `manifest.json`, sections 5.10 and 7.11 of the design, `B-056` |

The hits of the first six searches (22, 5, 4, 8, 24 and 8):

| Place | Do |
|---|---|
| `docs/40-orchestrator.md:258`, `:260`, `:284`, `:295`, `:298`, `:301`, `:304`, `:305`, `:306`, `:307`, `:572`, `:573`, `:793`, `:794`, `:808`, `:809`, `:814`, `:828`, `:1035` | Change, A |
| `docs/40-orchestrator.md:118`, `:388`, `:470`, `:477`, `:491`, `:570`, `:1083`, `:1107` | Keep: work of the past, a heading, or a later step |
| `README.md:261`, `:265`, `:289`, `:290`, `:297`, `:302`, `:303`, `:317`, `:323`, `:327` | Change, A: the functions `team` and `app` go away. C replaces the section on the app. |
| `README.md:79`, `:244`, `:287` | Keep: headings and a link |
| `docs/10-research/20-orchestrator-facts.md:79`, `:130`, `:131`, `:134`, `30-orchestrator-probes.md:35`, `40-readme-probes.md:45` | Keep: a research note is a record |
| `B-237:14`, `B-238:14`, `docs/30-team-workflow.md:52`, `:101`, ADR 0010`:187`, `B-040:18`, `B-122:14`, `B-058:1`, `:14`, `B-105:14`, `B-056:1` | Keep: still true |
| `B-119:14`, `:18`, `B-144:14`, `B-195:14`, `:18`, `B-226:18`, `B-041:1`, `:14` | Change: each closes with its landing |
| `B-056:14` | Change, C (section 9.3) |

Added searches: `git grep -n -i 'start record' -- docs` (`docs/40-orchestrator.md:251`, `:621` and
`:1425`: change, A; the others: keep), `git grep -n 'autoMemoryEnabled' -- internal docs`,
`git grep -n 'queue item\|One task\|one task' -- docs/40-orchestrator.md` (9.4).

The hits of the three searches for SS-12 (47, 69 and 18), and of `first_message` in the design (3). Added:
`trust\s+answer` (`docs/40-orchestrator.md:866`), and `state/` in the generator page (`:219`, `:225`): change, A.

| Place (SS-12) | Do |
|---|---|
| `README.md:172`, `:178`, `:183`, `:190`, `:221` | Change, A (9.5) |
| `docs/20-config-generator.md:1660`, `:2025`, `:2028`, `:2284`, `:2285`, `:2584`, `:81` | Change, A (9.2) |
| `docs/30-team-workflow.md:1141`, `docs/80-development/50-process-feedback.md:588`, `:600` | Change, A (9.2) |
| `docs/40-orchestrator.md:120`, `:276`, `:278`, `:279`, `:280`, `:801`, `:803`, `:804`, `:807`, `:821`, `:823`, `:824`, `:825`, `:827`, `:874`, `:1075` | Change, A (9.3) |
| `0001-claude-isolation-for-team-members.md:8`, `:29`, `0044-guard-hook-and-member-boundary.md:6`, `:54`, `:72`, `:163`, `:70` | The status line changes. Keep the body: it is the record of its date. |
| `internal/claude/guard.py:618`, `internal/claude/guard_test.go:39`, `:272`, `:463` | Change, A |
| `B-159.md:14`, `B-195.md:14`, `:18` | Change, by the lead: the place of the transcripts, and parts 1 and 2 |
| `docs/20-config-generator.md:96`, `:1427`, `:1571`, `:1636`, `:2039`, `:2040`, `:2537` | Keep: still true. The build writes no trust entry, and `$CLAUDE_CONFIG_DIR` in a redirection still passes. |
| `docs/30-team-workflow.md:121`, `:1064`, `:1400`, `:1401`, `:1406`, `docs/40-orchestrator.md:327`, `:332`, `:594`, `:1305`, `:1307` | Keep: the work folder and a worktree, which are not in `trust_paths` |
| `docs/40-orchestrator.md:796`, `:1101`, `:1232`, `:1233`, `docs/35-member-messages.md:119`, `:135`, `:139`, `docs/80-development/50-process-feedback.md:364`, `docs/80-development/40-backlog.md:65`, `handoff.md:86`, `lessons-index.md:271`, `L-20261219-204da3.md:10`, `L-20261220-e2030b.md:1`, `:4`, `:10` | Keep: still true, a file that a tool writes, or a record of its date |
| `B-004.md:14`, `B-007.md:14`, `B-010.md:14`, `B-029.md:14`, `B-040.md:14`, `B-149.md:14`, `B-180.md:1`, `:14`, `B-181.md:14`, `B-196.md:14`, `B-237.md:14`, `0010-team-workflow.md:3`, `:155`, `:207`, `0016-extra-folders-in-settings.md:10`, `:23`, `:32`, `:35`, `:57`, `:65`, `:92`, `0035-auto-mode-and-named-deny-rules.md:3`, `:122`, `:159`, `:290`, `:406`, `0041-built-in-plugins-that-stay-on.md:75`, `:117`, `:119` | Keep: open work and decisions that SS-12 does not change |
| `claude.go:273`, `manifest.go:35`, `session_test.go:1319`, `:1322`, `:1358`, `checks_test.go:68`, `:77`, `:254`, `:255`, `:471`, `:474`, `:879`, `integration_test.go:256`, `:640`, `:643` | Keep: the build, and live tests that run `hc` or `claude` without `start` |

## 9. New texts

### 9.1 ADR 0053

```markdown
# ADR 0053: Start and stop a team with agent-team

- Status: Accepted
- Date: <the date of landing A>
- Amends: ADR 0001 (the login, and a config folder of its own), ADR 0044 (the folder of the user's Claude config)

## Decision

- **Three commands.** `agent-team start`, `stop` and `hc` take a session folder. They replace the shell
  functions that each user wrote.
- **A core for each build.** The core name is a prefix and the session ID. The commands know a core by the
  session folder in the environment of its process, not by its name alone, and never ask `hc`, which starts a
  stopped core.
- **The environment.** `start` gives the core the environment of the caller without the `HC_*` variables, and
  prints no value that can be a secret. There is no setting for the `PATH`: the one of the caller has the `bin/`
  folder of the environment already, and no rule of a single project goes into the command.
- **The record.** `run.json` has the core name. The start time, the model and the effort of each member, which
  the design asked for, are not in it: `manifest.json` has the model and the effort, and no command reads the
  three. A field can come with the command that reads it.
- **A Claude config for each session**, in `.agent-team/state/<team>/claude/<session id>/`. It says that the
  onboarding is done, and it trusts the `trust_paths` of the build and nothing else. So no trust prompt comes
  for them, and `start` presses no key: the words of the prompt change between versions, herdr does not type a
  first task into it, and the answer would go into the config of the user.
- **The members log in with a token** of `claude setup-token`, in `CLAUDE_CODE_OAUTH_TOKEN`, because a new
  config has no login. agent-team writes it into no file and prints it nowhere. `start` refuses when it is
  missing: the members would stop at a dialog. It also refuses when the environment or the project settings of a
  working folder have a login that Claude Code takes first, because the members would use another account. The
  list is in section 5.2 of the design. `start` does not check the token: a wrong or expired one shows at the first turn.
- **ADR 0001 is amended.** It rejected a config folder of its own, because that drops the login and each team
  would need one. One token is the login of each team.
- **ADR 0044 is amended.** `CLAUDE_CONFIG_DIR` now names the config of the session, so the guard would lose a
  folder of the user such as `~/.claude-work`. `start` names it in `AGENT_TEAM_USER_CLAUDE_DIR`, and the guard
  protects both. `start` keeps a value that is there: in a shell of a core, `CLAUDE_CONFIG_DIR` names an old session.
  The guard also protects the configs of all sessions of the team, which hold their transcripts.
- **The first task.** It goes into the launch, because herdr can drop a message to an agent that starts. The
  output of `hc run` says if it went in. `start` never sends it again.
- **The hub gets the task**, because it hands out the work. The manifest names it. With no hub, only a team of
  one member takes a task. The hub starts last: with a task it works at once, and it hands work to members that
  must exist by then.
- **Ready.** `start` returns 0 only when each member is ready. In the mode `auto`, this needs the words of the footer,
  with a task too: the status does not show the mode. After a failure, the core stays, so a person can answer the dialog.
- **The end.** `stop` ends the core, confirms by its process that it is gone, and removes the session folder.
  Each build makes a new folder, and if the removal needed a flag, they would pile up. `--keep` is for looking
  at a session that failed. `stop` always ends the team. When the folder has an entry that neither the build nor
  the core wrote, it keeps the whole folder and names the entry, so no data is lost without the word of the
  user.
- **One window.** The herdr app opens only with `start --app`. One window shows each team that started so, in
  all projects, and each team keeps its own core. The window is open on a viewer core with its own folders and
  no agents. Each team is a machine of it, and the machine entries are only in its config. The viewer stays when
  the last team stops, because its window can be open and its shell can hold work of the user.
- **The link.** `stop` removes the team from the viewer before it ends the core, because the link starts a
  stopped core again. The link runs `agent-team link`, which refuses when the core is down. The machine name has
  the project folder, the team and a hash of the session path, so `stop` removes only its own link.
- **A space for each build.** `start --app` makes the team space again for each new build, because the app keeps
  a space by the machine and its core. Each member has a tab with its name, so a member that is blocked is one
  click away. The conversations do not come back: the hand-off carries the work.
- **The popup of the auto mode.** The settings of each member turn the skill `auto-mode-setup` off, so that its
  popup does not take the input of a member.

## Consequences

- A change of a persona reaches a member only with a new build and a new start.
- With no `/proc`, `stop` cannot confirm the end of the core, so it removes nothing.
- The three keys of the config are not in the docs of Claude Code. When they change, `start` fails with the screen.
- Each process of the same user can read the token from the environment of the core or of a member, as it can read
  the login file today. The token lives for one year. A Bash command of a member did not have it. A plain shell of the
  core has it (*inference*). It allows no Remote Control and no claude.ai connectors (the docs of Claude Code).
- `hc server restart` and `hc update` keep the environment of the core through a private handoff (the manual of `hc`), so a file can have the token.
- `start` works only for a subscription. An API key or a cloud provider is a later task. It does not see a login in
  settings that an administrator manages, or a sign-in to a gateway: the members then use that account.
- The transcripts of a session are in its config. `stop` keeps them, so the configs grow until a person removes them.
- Sessions outside the team have another config, so they do not find the members by name (*inference*).
- The viewer reaches every team. No member inherits its `HC_SESSION`. herdr has no access
  control, so a member that sets that name on purpose reaches every team.
- That the setting turns off the popup rests on the docs of Claude Code. A probe showed it
  only for the command.

## Rejected alternatives

- **`hc server status` as the check.** It starts the core that it looks for.
- **The core name as the only check.** `stop` could end the core of another folder.
- **End the core when a member is not ready.** The next start meets the dialog again.
- **Write the trust entries into the Claude config of the user.** It is the home of the user.
- **A copy of the login file.** *Inference:* its first refresh logs the other one out, because a refresh token works once (the docs).
- **A login of its own.** The user logs in by hand for each config, and it ends at a date that use does not extend.
- **One config for each team.** `start` and a member that runs could write `.claude.json` at the same time.
- **A config in the session folder.** The removal would delete the transcripts, which the improve step counts.
- **`CLAUDE_CODE_SUBPROCESS_ENV_SCRUB`, to hide the token.** The guard would lose `CLAUDE_CONFIG_DIR` too (the docs).
- **The first member gets the task.** It is only the first name of the alphabet: a silent choice gives the work to a wrong member.
- **`hc kill` for each member.** Each `hc` call can start a core again.
- **One window for each team core.** Each build then needs a new window.
- **One shared core with labels.** The orchestrators of the teams have no isolation.
- **`HC_SCOPE` as the boundary between teams.** It is none.
- **Take over the last core, to keep its space.** Its members and its config are old.
- **Remove each entry of the session folder.** Other programs can write there.
- **"Don't show again" in the popup.** Each session has a new config, so the popup would come again.
```

### 9.2 `docs/20-config-generator.md` (landing A)

- Section 9, after the paragraph on the session ID: a paragraph "**Two folders.**" with the four points of `B-226`
  ("The text says"). Points 1 and 4 stay word for word. The two others:
  - Point 2: "`.agent-team/state/<team>/` belongs to the team, with one part that belongs to a session:
    `claude/<session id>/`, the Claude config that `agent-team start` writes. The build never creates or writes the
    folder: the members and their hooks write the rest. It holds the state of TokenEconomizer and
    `refusals-<member>.log`, which must outlive a session, and `cd-<member>.json`, which is only of use to the run that
    wrote it. With this state in the session folder, each build would start with empty state."
  - Point 3: "So the removal of a session folder never touches `state/`. The Claude config of the session stays too,
    because its transcripts must outlive the session folder." Then a link to `90-decisions/0002-core-tools.md`.
- Section 9.1, isolation row: add ", `skillOverrides` with `auto-mode-setup` off", with a link
  to `90-decisions/0053-start-and-stop.md`.
- Section 9.4: "- `session_dir`: the absolute path of the session folder. `start`, `stop` and
  `hc` refuse a folder that was moved or copied." And: "- `hub`: the hub of the team, or empty
  when the team has no `messages`. `start --task` gives the task to this member."
- The open point at line 2584 goes away. Line 81: "answering trust prompts" becomes "making a Claude config".
  Section 7.2, lines 219 and 225: `state/` also has the Claude configs, which `start` writes.
- Line 1660: "`agent-team start` gives each session a Claude config folder of its own, and the members log in with
  a token (ADR 0053)." The ADR gets a link. It replaces "A separate ... drops the login."
- "Protected files", line 2025: "the folders that `CLAUDE_CONFIG_DIR` (the config of the session, from `start`) and
  `AGENT_TEAM_USER_CLAUDE_DIR` (the config of the user) name, and `claude/` in the state folder of the team, each with its files". Line 2028: "reads both".
- `trust_paths`, line 2284: "`agent-team start` trusts them in the Claude config of the session, so no prompt comes."
- `docs/30-team-workflow.md:1141`: the guard "protects that folder, the Claude config folder of the user, and the configs of all sessions of the team".
- `docs/80-development/50-process-feedback.md`, after line 600: "The transcripts of a session that `agent-team start`
  started are in `.agent-team/state/<team>/claude/<session id>/projects/`. The others are in the config of the user."
- Section 10 (the text of landing B is in brackets):

```markdown
| `agent-team start [--task F] [--hc-prefix P] <session>` | Starts the herdr core and the members of a session, and returns when each member is ready. The hub gets the text of the file `F` ([design](40-orchestrator.md#52-commands)) |
| `agent-team stop [--keep] <session>` | Ends the team and its core [, then removes the session folder, except with `--keep`] |
| `agent-team hc [--print-env] <session> [-- <args>]` | Runs `hc` against the core of a session, or prints its environment |
```

### 9.3 `docs/40-orchestrator.md` (landing A)

Section 5.2: replace the texts of `start`, `stop` and `hc`. The parts `--check` and
`stop <member>` stay as they are, for S2b. The refusals of step 2 stay, for S2f.

```markdown
**The start record.** `start` writes `run.json` in the session folder before it starts the
core: the core name. `manifest.json` has the model and the effort of each member.

**Is the core running?** The commands look for a process `herdr-core serve` or
`herdr-core hold` with the config folder of the session in its environment, also through a link. They do not
ask `hc`, which starts a stopped core
([U2](10-research/40-readme-probes.md#u2-commands-that-start-a-stopped-core)). With no
`/proc`, `stop` cannot confirm the end of the core.

`agent-team start [--task <file>] [--hc-prefix <prefix>] [--app] [--check] <session>`:

1. Refuse when a core runs with the name or the folder of this session. Refuse `--task` for
   a team with no hub (`messages.hub`), except a team of one member.
2. (as today)
3. Make the Claude config of the session, which trusts the `trust_paths` of the build, and write the start
   record. Run `hc server start` with the environment of the caller, without its `HC_*` variables, and with
   `CLAUDE_CONFIG_DIR` set to that config. The members log in with `CLAUDE_CODE_OAUTH_TOKEN`: refuse without it.
   Refuse with a login that Claude Code takes first: a value of `ANTHROPIC_AUTH_TOKEN`, `ANTHROPIC_API_KEY`, or
   `CLAUDE_CODE_USE_` with `BEDROCK`, `VERTEX`, `FOUNDRY`, `ANTHROPIC_AWS`, `ANTHROPIC_GOOGLE_CLOUD` or `MANTLE`, in the
   environment or in `env` of the project or local settings of a working folder, or `apiKeyHelper` there (ADR 0053). Refuse when the output has live terminals, or a process
   that is not the core of this session.
4. Start the members. In a team with an orchestrator, start only the orchestrator: it starts
   the others as its children (section 5.3), and it gets the task of `--task`. In a team with
   no orchestrator, start each member in the order of `members.json`, but the hub last, because
   it hands work to the others. The task goes to the hub, or to the only member. It goes into
   the `hc run` command of that member (R20, H5).
5. Wait until each member is ready: its status is `idle`, and in the `auto` mode its screen has "auto mode on", with a
   word end after it. With a task, the same rule holds for the screen, the status can also be `working` or `done`, and
   `first_message.sent` is true in the output of `hc run`. `hc get`
   shows this field only for a message that was not sent. Never answer a dialog (R21). A trust prompt
   comes only for a path that is not in `trust_paths` (owner decision of 2026-12-15).
6. If a member is not ready, print its name and its screen, and fail. The core stays, so
   that a person can answer. Else print the command that attaches to the hub,
   or with no hub to the first member.

A change of a persona or a fragment reaches a member only with a new build and a
new `start`.

`agent-team stop [--keep] <session>`: refuse from a terminal of the core, and
while a window of the herdr app is open on it, because the window starts the core
again (U3). Remove the link of the viewer (section 5.10). End the core of this session
with `hc server stop`. Then confirm that its processes are gone, and remove the session
folder, except with `--keep`. Never follow a link out of the folder. When it has an entry
that neither the build nor the core wrote, keep the whole folder and name the entry: one
command always ends the team, and no data is lost without the word of the user. The Claude config of the
session stays: it holds the transcripts, which the improve step counts.
```

For `hc`, put the flags first, and add "It refuses when the core does not run, because `hc`
would start an empty one." The status line says that the removal and the app are not built.
`agent-team prune` stays a proposal. Section 5.10:

```markdown
One window of the herdr app shows the teams of the user, and each team keeps its own core.
The window is open on a viewer core, `agent-team-viewer`, with its own folders in
`<data home>/agent-team/viewer/`. The viewer has no agents, belongs to no project, and
stays when the last team stops. Each team that starts with `--app` is a machine of it, with
the name `<project folder>-<team>-<4 hex of the hash of the session path>`. The machine
entries are only in the config of the viewer, and no member inherits its `HC_SESSION`.

`start --app` adds the team to the viewer, opens the window when none is open, and makes the
team space on the main checkout: the tab `work` on the work folder, and one tab for each
member, with its name and its label `herdr.space=<id>`, the orchestrator first (H12). A new
build gets a new space, and the same core gets its old one. `stop` removes the team from the
viewer before it ends the core, because the link starts a stopped core again. The reasons
are in ADR 0053. Each task gets one space on its worktree, on the machine of its team (S2h), ...
```

- Section 5.2: the hold of 4.5, and in step 6 of `start` no app text. The sentence on the build
  commit in `manifest.json` stays after the text on the start record.
- Section 6.2, item 4: "(the start record and the manifest)" becomes "(the manifest)". Section
  12: "The format of the start record and of the improve state file" loses the start record.
- Section 7.2: "Ships" names the three landings. In "Checks", "with `--task`, `first_message.sent` is true"
  gets "in the output of `hc run`" (in section 7.4 too, line 874), "is accepted" becomes "does not come", and the core
  "has the Claude config of the session". Parts 1 and 2 of the widening get "Replaced on 2026-12-24 (SS-12): see
  ADR 0053". Lines 120, 866 and 1075: "the trust answer" becomes "the Claude config of a session".
  In "Checks" and in part 3 of the widening, the team space is in the window of the viewer, and
  "the `bin/` folder of the environment" becomes "the `PATH` of the caller" (SS-4).
- Section 7.11, S2h: "Ships: the task spaces of section 5.10, on the machine of the team
  in the viewer." "Checks: a live test with the viewer: ..."
- `B-056` (landing C): "The app shows a terminal only when it has the label" gets "in the
  core of its team, with the space ID without the machine name".
- Section 8: the row `0021` becomes `0053`, with "one window through a viewer core". The
  sentence "0021 is the next free number" goes away. The numbers of the later rows are old
  too: write `later` in place of each number that another ADR has.

### 9.4 The two lanes (`B-195`, part 5, landing A)

| Place in `docs/40-orchestrator.md` | New text |
|---|---|
| Section 2, goal, line 67 | "A run has at most two lanes with one task each. It ends when the lanes meet, with a hand-off file on main (R33)." |
| Section 2, non-goal, line 88 | "Parallel developers on one task." The members of a task work in order. |
| Section 5.3, line 389, and 5.7, line 529 | "the queue item of each lane" |
| Section 6.1, M11, line 605 | "At most one task in each of two lanes (R33)" |
| Section 6.4, line 673 | "names it and the queue item of each lane" |

`docs/40-orchestrator.md:1230` ("One task for") is an old owner decision: keep.

### 9.5 README, "Run a team under herdr" (landing A)

Steps 1 and 2 stay, and so do the paragraphs of step 5 on the modes, the deny rules and the
options of a dialog. The new steps 3 to 5 replace the function `team()` and each loop:

````markdown
3. Make a token for the members, one time, with your Claude subscription. Then start the team:

   ```bash
   claude setup-token                 # prints a token that lives for one year
   read -rs CLAUDE_CODE_OAUTH_TOKEN   # paste the token: it does not show
   export CLAUDE_CODE_OAUTH_TOKEN
   agent-team start "$dir"
   ```

   Keep the token like a password, and in no file of a repository. Each new shell needs it. `start` does not check it: a
   wrong or expired token shows at the first turn of a member. `start` refuses when your environment or the project
   settings have another login, such as an API key, and names it. The team runs in its own herdr core, so it does not
   touch your default core. The command returns when each member is ready. The members get your environment. With
   `--task <file>`, the hub of the team (`messages.hub`, here `lead`) gets the text of the file as its first message.

   The members do not use your Claude config. Each session has one of its own, which trusts the working
   folders of the build, so no trust prompt comes for them. `start` answers no dialog: it prints the
   member and its screen, and fails. The core still runs. Attach to the member and answer, or stop the team.

4. Attach to a member (ctrl+\ detaches), or send it a message:

   ```bash
   agent-team hc "$dir" -- attach lead
   agent-team hc "$dir" -- send lead "Review the open changes."
   ```

5. Stop the team. Close the window of the herdr app first.

   ```bash
   agent-team stop "$dir"
   ```

   To change a persona, stop the team, build again and start the new session. The transcripts stay in
   `.agent-team/state/<team>/claude/<session id>/`. Remove that folder when you do not need them.
````

- Landing B adds to step 5: "`stop` removes the session folder. Use `--keep` to
  keep it. It keeps a folder with files that are not from agent-team, and names them."
- "Watch the team in the herdr app": the function `app()` becomes
  `(eval "$(agent-team hc --print-env "$dir")"; HERDR_APP_HOME="$apphome" herdr-app)`.
  With landing C, the section becomes: "`agent-team start --app "$dir"` opens one window
  for all your teams. Run it again to open a closed window, or to add a team that runs."
  It also has the command that ends the viewer, after the window is closed:
  `(v=<data home>/agent-team/viewer; HC_SESSION=agent-team-viewer XDG_CONFIG_HOME="$v/config" XDG_STATE_HOME="$v/state" hc server stop)`.
- The paragraph on the `auto` mode, line 221: the guard refuses "the edit of your Claude config folder and of those of the sessions".
- The introduction loses "agent-team does not start the team". The command table gets the three rows of 9.2.

## 10. Design choices

Each choice has its reason here, or in the place that a row "Stands" names. ADR 0053 gets the
reasons of A with its text, and those of B and C with their code.

| ID | Choice | Why, or what fails with the other way |
|---|---|---|
| **Files** | Stands | `run.json` next to the manifest (2); the place of the viewer folder (4.5); one link record for each team (4.5); the name and place of a folder in removal (4.4); a Claude config for each session, and its place (ADR 0053) |
| F1 | `run.lock` is in the session folder. The second caller does not wait. | Two teams can start at the same time: a lock for the project would stop the second one. After a wait, a second `start` could only say that the team runs. |
| F2 | `viewer.lock` | Two teams that start with `--app` at one time would both start the viewer and the window. |
| F3 | The app has its own `HERDR_APP_HOME`, in the data home | In the session folder its socket path is too long (U9), and the app of the user would share its windows with the teams. |
| F4 | The guard is a command, and not a script in the session folder | A script has the process check a second time, and is gone with the folder. |
| F5 | The process check, `start`, `stop` and `hc` are in one new package. The removal is in `internal/session`. | S2b uses the same functions. The package that writes the session folder knows its entries. |
| **Flags** | Stands | `--app` only on request: a plain `start` needs no display (SS-3, section 5); `agent-team link` as a guard (4.5); no eval in the main shell (4.3) |
| A1 | `<session>` is a folder that the user gives, and not "the newest" | After a new build, "the newest" is another session than the one that runs, so `stop` would miss the team. |
| A2 | `--task` takes a file | A brief has many lines, and a text in a shell line needs quotes. |
| A3 | The task goes into `hc run`, not into a later `send` | herdr can drop a send to an agent that starts (R20, H5). |
| A4 | `--hc-prefix`, with the default `agent-team-` | A test environment needs its own names, such as `at-test-` (G3). With a fixed prefix it has none. The default says in a list of cores that agent-team made this one. |
| A5 | `--` before the arguments of `hc`, and its exit code unchanged | A flag or a code of `hc` must not be read as one of agent-team. The other codes are those of each command. |
| A6 | `--print-env` | A program that is not `hc`, such as `herdr-app`, needs the environment too. The user would copy the names by hand. |
| A7 | `stop` removes the folder by default, and `--keep` keeps it (`B-119`) | Each build makes a new folder. If the removal needed a flag, the folders would pile up as they do today (14 folders, 53 MB on 2026-12-16). `--keep` is for looking at a session that failed. |
| A8 | The hub gets the task. With no hub, only a team of one member takes one. | The hub hands out the work. "The first member" is only the first name of the alphabet: in the core team, `adversarial-reviewer`. |
| **Fields** | Stands | `session_dir`: a copy runs with the files of the original (2); `core`: the prefix is not in the manifest, so `stop` and `hc` cannot compute the name (4.1); the three keys of `.claude.json` (2) |
| D1 | `run.json` has no start time, model or effort, which section 5.2 of the design asks for | `manifest.json` has the model and the effort of each member, and no command reads the three. A field can come with the command that reads it. |
| D2 | `machine` in `run.json` (C) | `stop` removes the link that `start` made, also when a later version makes the name in another way. |
| D3 | `work_root` in the manifest (C) | The build knows the work folder. `start` can run with another data home, and would open the wrong one. |
| D4 | `hub` in the manifest | `start` reads only the session folder. The team files can change after the build. |
| **Names** | Stands | The machine name (4.5) |
| N1 | Core name: prefix and session ID | An old core of another build is never used (H4). |
| N2 | `agent-team-viewer` | It says what the core is in a list of cores. No project and no team is in it, because it serves all of them. |
| N3 | Space `<project folder> <team>` | A person reads it in the sidebar, and the machine name with its hash is long. |
| N4 | The tab `work` | The file browser of the app follows the pane, and each member starts in the main checkout. So no pane shows the briefs and reports (`B-057`). |
| N5 | `AGENT_TEAM_USER_CLAUDE_DIR`, and a value that is there stays | In a shell of a core, `CLAUDE_CONFIG_DIR` is that of an old session (2). The name says whose folder it is. With a name in `CLAUDE*` or `HC_*`, the rules of section 2 for these would need an exception. |
| **Limits** | Stands | 28 characters of a team name, refused by `start` only (2); 10 and 5 seconds of `stop` (4.2) |
| L1 | 120 seconds for the whole team, and no flag | 60 times the 2 seconds in which a trusted member was idle (P4a, Y3), for a slow machine. All start at one time, so a limit for each one adds nothing. No known case needs a flag. |
| L2 | A look every 250 ms. 30 seconds for `viewer.lock`, for the link and for the window. | A person sees no delay, the calls are few, and a window can open slowly. No time is measured: PC1 and PC4 show the times. |
| L3 | A task of at most 100 KiB | Linux passes one argument of at most 131071 bytes. *Tried on:* `arglimit.py`: 131071 passes, and 131072 gives `Argument list too long`. |
| L4 | A socket path of at most 100 bytes | The system allows about 108. Over it, the app starts, and a later step fails with `no Herdr window` (U9). |
| **Order** | Stands | The record before the core (4.1); the look for 5 seconds after the end (4.2); the app after the team is ready, and its failure ends no team (4.5); the look at the spaces before a new one (4.5) |
| O1 | The manifest is read again after the lock | A `stop` of another caller can remove the folder in between. |
| O2 | All members start before the wait | One run shows each problem. One after the other, each dialog needs a new run. |
| O3 | The order of `members.json`, but the hub last | With a task, the hub works at once, and it hands work to members that must exist by then. The others need no order, so they keep the one of the file. |
| O4 | `stop`: the link first, then the core, then the folder | A link starts the core again (V4). A core that runs still writes into the folder. |
| O5 | The link record before the link, and deleted after it | After a crash, `stop` finds each link. In the other order, a link has no record. |
| O6 | The config after the look for the core, and before the core. One that is there stays. | Members that run write this file. A second write would drop what Claude Code keeps there. |
| **Refusals** | Stands | No token, another login in the environment or in the settings, a relative config of the caller, a trust path that is not there (2); a core that runs, with our name or folder (3.1); a moved session or an old build: a new build is one command (2); `hc` on a core that is down (4.3); a window on the core (ADR 0053, 9.3); a guard with no core (4.5); an unknown entry (4.4, SS-2); macOS, exit 1 for an end that nobody confirmed (5) |
| R1 | The session is a link | The removal would act on the link, and the session would stay. |
| R2 | An unknown `schema`, or an ID that is not the name of the folder | The core name comes from the ID, so a wrong one can name the core of another team. |
| R4 | An empty task file | The hub would start with no task, and the user believes that it works. |
| R5 | A process with an environment that nobody can read | It can be the core of this session. `start` would make a second one, and `stop` would report an end that it did not see. |
| R6 | `stop` from a terminal of the team | The stop ends this terminal and `stop` with it, before the look at the processes and the removal. |
| R7 | The core name of the viewer for a team | `stop` of that team would end the window of all teams. |
| R9 | "Ready" needs `auto mode on` in the mode `auto`, with a task too (3.2) | A member in another mode stops at each permission prompt, and no status shows the mode. |
| R10 | `--task` in a team of more members with no hub, before anything starts | A silent choice gives the work to a wrong member. The user can set `messages.hub`. |
| R12 | A link in the place of the config, or of `claude/` above it | `start` would write into a folder that another program chose. |
| R13 | An output of `hc run` with no `first_message`, when there is a task | "Sent" would be a guess. The user sees the version of `hc` and the screen (3.2). |
| R14 | An output of `claude --version` with another form | The text would go into the config, and nobody knows what Claude Code does with it. |
| **Boundaries** | Stands | The `HC_*` and Claude variables (2); no value printed that can be a secret (2); the folder decides, as a folder and not as text, and not the name (3.1); the paths of the removal (4.4); no `HC_SESSION` of the viewer, and the mode 0700 of its folder (4.5); the popup turned off (ADR 0053); the token as the login (ADR 0053); the guard for the folder of the user and for the configs of all sessions (2, ADR 0053) |
| B1 | `start` and `stop` print the path of the Claude config of the session | The transcripts are there, and a person removes the folder. Its name has the session ID, which nobody types from memory. |
| B2 | Members get the `PATH` of the caller, with no setting (SS-4) | The `PATH` of the caller already has the `bin/` folder of the environment, so no setting is needed, and no rule of a single project goes into the command. |
| B5 | One hold for each team, of `idle` and `sleep`, while the core runs | An idle machine goes to sleep, and the team stops. The user can still shut down. One hold is enough (`B-144`). "While a member works" needs `watch`, which comes with S2b. With no program for it, `start` goes on: the team works without it. |
| B7 | The token is replaced in each text that `start` prints | An error of `hc` or a screen can hold it, and the output of `start` goes into logs. |
| B8 | Mode 0700 for the config, and 0600 for its file | It holds the transcripts, and Claude Code trusts what its config says. |
| B9 | The viewer and the shells of a space get no token, and the shells get the config of the user back | No agent of the team runs there, and each program of a shell could read the token. A `claude` of the user would else write into the config of the session. |
| **Rejected** | Stands | The 17 ways of ADR 0053 (9.1). The others are in the rows of their kind. |

## Self-check

| Item (section 13.2) | Result |
|---|---|
| Each rule has one home | The behavior: sections 5.2 and 5.10 of the design. The reasons: ADR 0053. The two folders: section 9 of the generator page. The steps of a user: the README. Compared word for word with the code tables: "ready" (3.2, 9.1, 9.3, R9), the refused logins (2, 9.1, 9.3, `B-238`), the folder of a core (3.1, 9.3). |
| Each task has a criterion and a test that fails first. Each changed file and its dependents are listed. | Sections 7 and 8. The docs of `B-226` and section 9.4 are docs only. The live tests have a control in place of a mutant. |
| Each count is computed | The choices: `choices.py`. The hits: two scripts run the searches of section 8 and look for each hit there. 14 folders and 3 with `Code`: `ls -A` and `uniq -c`. |

Not done: PC1 to PC5, and nothing on macOS. No probe ran a second start with one config, a hook that reads the
new variable, or a look at the output of `hc run` after a success: `TestLiveStart` and the contract test do.
A wrong token waits for LC1, and the files after a restart for LC2. The order of the other logins rests on the docs.

## Questions for the owner

none
