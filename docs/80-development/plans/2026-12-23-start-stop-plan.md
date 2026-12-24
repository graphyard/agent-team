# Plan: start and stop a team

Date: 2026-12-23. Step S2a1 of the
[orchestrator design](../../40-orchestrator.md#72-s2a1-start-and-stop). Branch:
`task/2026-12-23-start-stop`, on start tip
`ce3aebc220f0fb288277a3b9166b4326a206416a`. The items are `B-195`, `B-148`,
`B-119`, `B-226`, `B-041`, `B-055` and `B-144`.

This plan holds no product code. "Tried on" lines come from read-only commands
and from throwaway programs. Facts with a P or U number are in the
research pages [30](../../10-research/30-orchestrator-probes.md),
[40](../../10-research/40-readme-probes.md) and
[50](../../10-research/50-start-stop-probes.md). "Manual" is the manual
text in the binary of hc 0.1.23, read with `strings` and without a run of the program. PR1 to
PR6 are the probes of section 6.

## 1. The landings

| Landing | Ships | Items that it closes | Criteria | Leaves out |
|---|---|---|---|---|
| 1. Popup and texts | The setting that turns `/auto-mode-setup` off. The text on `sessions/` and `state/`. The rule for two lanes in the design. ADR 0053. | `B-148`, `B-226` | T4 | Each command |
| 2. Start, stop, hc | `start` with `--task` and `--hc-prefix`, `stop`, `hc` with `--print-env`. `stop` keeps the session folder and says so. | `B-041`, `B-055` | T1, T3, T2 without the folder | The app, the removal, the hold |
| 3. Removal | `stop` removes the session folder. `--keep`. | `B-119` | T2 | `prune` |
| 4. App and hold | `start --app`: window, team space, labels, `work` tab. The hold that keeps the machine awake. | `B-195`, `B-144` | The rest of part 3 of S2a1-W | Task spaces (S2h) |

T5 is a part of each landing: its docs go in the same commit as its code. ADR 0053
lands whole with landing 1, because the owner decides it with this plan. The status
lines of the design pages say what is built.

- **Why not one landing.** The removal deletes files, and it relies on the check
  that the core is gone. That check must run in real use before a deletion
  trusts it. The app needs probes that the core commands do not need.
- **Why landing 1 is first.** It needs no probe and no `hc`. It closes a safety
  item, and the text of `B-226` must be there before the removal.
- **Order.** 1, 2, 3, 4. Landing 4 can go before landing 3.
- **`Closes:`** Each landing is one deliverable (section 13.1 of the process
  page). If this task lands only landing 1, its line is `B-148, B-226`.

## 2. Rules for each command

The form is `agent-team <command> [flags] <session> ...`. A flag goes before the
folder, as in `task check`. The design page has flags after it: change the page.

**The session.** `<session>` is the folder that `build` printed.

| Check, in this order | If it fails |
|---|---|
| The folder exists, and it is a folder and not a link | Exit 1: `<path> is not a session folder` |
| `manifest.json` is readable, with `schema` 1 | Exit 1, with the cause |
| `session_dir` is in the manifest (a new field) | Exit 1: `built by an older agent-team: build again` |
| `session_dir` is the same folder (`os.SameFile`) | Exit 1: `the folder was moved or copied from <session_dir>: build again` |
| `session_id` is valid and is the name of the folder | Exit 1, with both names |

The scripts and templates of a session hold absolute paths. So a copy runs with
the files of the original, and the fourth check refuses it.

**The environment of `hc`.** The commands take the environment of the caller and
change it:

| Variable | Rule | Reason |
|---|---|---|
| `HC_SESSION`, `XDG_CONFIG_HOME`, `XDG_STATE_HOME` | Set to the core and the session | P1 |
| Each other `HC_*` | Removed | `HC_SOCKET` wins over `HC_SESSION` (P15). A kept `HC_TERMINAL_ID` can name a wrong terminal (P1). |
| `CLAUDE_CONFIG_DIR` | Passed. `start` prints its value, or `not set`. | S2a1-W, part 1 |
| `AI_AGENT`, and each `CLAUDE*` but `CLAUDE_CONFIG_DIR` | Removed only when `CLAUDECODE` is set. `start` prints the names. | The caller is a Claude session, and these variables tie a child to it. In a plain shell they are choices of the user, such as a provider. |
| Each other one, also `PATH` | Passed | An explicit `hc server start` gives the core the environment of the caller (manual, PR1). |

`start` prints no value but that of `CLAUDE_CONFIG_DIR`, because another
variable can hold a secret.

`CLAUDE_CONFIG_DIR` must be absolute and must name a folder. Else `start` exits
1 before it starts anything. Not set is valid.

**The core name.** `<prefix><session id>`, as in the design. The commands do not
check its length. The socket path has a limit that depends on the system, so
`hc` decides, and `start` prints its error (PR1).

**Exit codes.** 0: done. 1: failed or refused. 2: usage. `hc` returns the code of
`hc` itself.

**The lock.** `start` and `stop` hold an exclusive `flock` on `run.lock` in the
session folder, and do not wait for it. The second caller exits 1:
`another start or stop runs for this session`. The system frees the lock when the
process ends. Each command reads the manifest again after it has the lock.

**The start record.** `run.json`, next to `manifest.json`: `schema`, `core`,
`started`, and the `model` and `effort` of each member. The design has
`state/run.json`. A folder `state/` in the session would be the third thing with
that name (`B-226`).

## 3. States and their sources

### 3.1 The core

On Linux, the commands find a core in `/proc`. They look for a process whose
program is `herdr-core` with the first argument `serve` or `hold`. They read
`HC_SESSION` and `XDG_CONFIG_HOME` from its environment. They never call `hc` to
find out, because `hc` starts a stopped core (U2).

*Tried on:* a read-only script on the machine of the owner,
`python3 cores.py`, 2026-12-23. It read 16 processes of `herdr-core`, `hc` and
`herdr-app`, and 0 were unreadable. Each team had one `serve` and one `hold` with
the `HC_SESSION` and the `XDG_CONFIG_HOME` of its session. Two other processes had
no `HC_SESSION`: the default core and its holder.

| State | How it looks | Source | `start` | `stop` |
|---|---|---|---|---|
| Down | No process has the name or the folder | U2, P11 | Goes on | Ends no core. Goes to the folder. |
| Ours | `serve` with our name and our folder | P11, the script | Refuses: `the team runs already` | Ends it |
| Name taken | Our name with another folder | P11 (both values are readable) | Refuses, and prints the folder | Refuses, and prints the folder |
| Other name | Our folder with another name, such as a team that a person started with `hc` | The script | Refuses, and prints the name | Ends the core with that name |
| Holder only | `hold` and no `serve` | Not known if it occurs: PR2 | Refuses, and prints the PID | Waits, then fails |
| Unreadable | A `herdr-core` process of this user, with no readable environment | Not seen | Refuses, and prints the PID | Refuses, and prints the PID |
| No `/proc` | macOS | P11 | Section 5, macOS | Section 5, macOS |

A match needs the folder. So `stop` cannot end the core of another team, also
when both have the same name.

### 3.2 A member

`start` reads `hc get --json <member>` every 250 ms, for all members in one loop.
The limit is 120 seconds for the whole team. The loop is in one process with one
end. The rule against polling (R22) is about the turns of a member.

| State | How it looks | Source | `start` |
|---|---|---|---|
| Starting | `live`, status `null` | P4b, P4a | Waits |
| Ready | `live`, status `idle` of `claude-code`. For the mode `auto`, the screen also has `auto mode on`. | P4b | Counts it as ready |
| Ready with a task | `first_message.sent` is true, and the status is `idle`, `working` or `done` | Manual | Counts it as ready |
| Task not sent | `first_message.sent` is false | Manual, PR3 | Fails. Prints the reason and the screen. Never sends again. |
| Trust prompt | `blocked`, `permission`, `trust this folder` | P4a, P4b, U1 | Section 3.3 |
| Another dialog | `blocked` with other values | U6 | Fails with the name and the screen |
| A dialog with no status | `null` until the limit, for example an MCP dialog | P4a | Fails with the name and the screen |
| Error | Status `error` | Manual | Fails with the name and the screen |
| Ended | `finished` | U11, PR2 | Fails with the exit code and the last screen |
| Gone | `hc get` exits 3 | Manual, U2 | Fails: `the core ended during the start` |

`start` goes on to the end of the loop, so one run names each member that is not
ready. The words `auto mode on` are text of Claude Code. If a new version changes
them, `start` fails and shows the screen.

**What the check misses.** A popup that leaves the status `idle` and the footer on
the screen. If the popup of `B-148` does this is not known. Landing 1 turns it off
before landing 2 needs the check. A popup that comes after "ready" is for the check
before each `send` (`B-040`).

### 3.3 The answer to the trust prompt

`start` presses a key only when each check passes. Else the member counts as
blocked, and the prompt stays open.

1. The status is `app: claude-code`, `kind: permission`,
   `msg: trust this folder`.
2. `start` did not accept a prompt for this member before.
3. It reads the visible screen (`hc read --lines 0`). Exactly one line, without
   its spaces, starts with `/`.
4. That line is the working folder of this member, and it is in `trust_paths`. The
   real path of the folder (links resolved) is valid too.
5. Exactly one line starts with `❯`, and it is `❯ No, exit` or
   `❯ Yes, I trust this folder`.
6. On `No, exit`, it presses `down` and reads the screen again. Checks 3 to 5
   must pass again, now with the cursor on `Yes, I trust this folder`.
7. It presses `enter`, and prints
   `<member>: accepted the trust prompt for <path>`.

A path that is cut or wrapped fails check 4, so the prompt stays open (PR4). The
accept writes the path to the Claude config of the user, so the README says it.

## 4. The commands

### 4.1 `agent-team start [--task <file>] [--hc-prefix <prefix>] <session>`

| Step | Action | When it fails, what is there | What `start` does |
|---|---|---|---|
| 1 | Check the arguments: the session, the prefix (`[a-z0-9-]`), `CLAUDE_CONFIG_DIR`, and the task file (not empty, at most 100 KiB). Find `hc` on the `PATH`. | Nothing | Exit 1. A bad flag is exit 2. |
| 2 | Take the lock. Look for the core (3.1). | `run.lock` | Exit 1 |
| 3 | Write `run.json` through a temporary file and a rename | `run.lock` | Exit 1 |
| 4 | `hc server start`. Its output must have the core name and `live: 0`. | The record, and possibly a core | Exit 1 with the error of `hc` |
| 5 | `hc run --bg <args>` for each member, in the order of `members.json`. The first one gets the text of `--task` as its last argument. | The core and the members before this one | Starts no other member. Goes to step 7. |
| 6 | Wait for each member (3.2), and answer trust prompts (3.3) | The core and all members | Prints each member that is not ready |
| 7 | Print the result | | Exit 0, or exit 1 with the two ways to go on |

- **`start` never ends what it started.** A person can answer the dialog and go
  on with the team, as the design asks ("with the prompt still open").
- **The record comes before the core.** So after a crash at any step, `stop` and
  `hc` know the core name. The design writes it last.
- **All members start before the wait.** One member that waits does not stop the
  others, and one run shows each problem.
- **Ctrl+c** ends the running `hc` command and goes to step 7, with exit 1.

Output, when it succeeds:

```text
core agent-team-default-20261224-021043-ffac (hc 0.1.23)
CLAUDE_CONFIG_DIR=/home/user/.claude-work
lead: accepted the trust prompt for /home/user/project
lead: ready
developer: ready
attach: agent-team hc '/home/user/project/.agent-team/sessions/default-20261224-021043-ffac' -- attach lead
stop:   agent-team stop '/home/user/project/.agent-team/sessions/default-20261224-021043-ffac'
```

On a failure, stderr has one part for each member that is not ready:

```text
agent-team: reviewer is not ready: blocked (permission: <message>)
    <the visible screen, indented>
The core still runs. Answer the dialog with the attach command, or run the stop command.
```

### 4.2 `agent-team stop [--keep] <session>`

| Step | Action | When it fails, what is there | What `stop` does |
|---|---|---|---|
| 1 | Check the session. Take the lock. Find the core by the folder, and by the name in `run.json`. | Everything as before | Exit 1 |
| 2 | Refuse when the caller is a terminal of this core (`HC_SESSION`) | Everything as before | Exit 1: `run stop from a terminal outside the team` |
| 3 | Refuse when a `herdr-app` process has the `HC_SESSION` of this core | Everything as before | Exit 1 with the PID: `close the window first` |
| 4 | Landing 3, without `--keep`: do the checks of section 4.4 | Everything as before | Exit 1 with the entries: `move them, or use --keep` |
| 5 | If the core runs: `hc server stop` | Possibly the core | Goes to step 6, which decides |
| 6 | Wait up to 10 seconds until no `serve` and no `hold` has the folder. Then look for 3 seconds more. | The core, or a new one | Exit 1 with the PIDs. The folder stays. |
| 7 | Landing 3, without `--keep`: remove the folder (4.4). Else print that it stays. | A part of the folder | Exit 1 with the path of the rest |

- **No `hc kill` for each member.** `server stop` ends each terminal with its
  program (manual). A loop of `hc` calls can start a core that ended in between
  (U2). The design page has the loop: change it.
- **After step 5, `stop` never calls `hc`.** It would start the core again.
- **Step 3 is before the end of the core.** An open window starts the core again
  (U3), on a folder that step 7 removes.
- The two times are choices, not measured values. PR2 measures the first one.
- A program that a member detached can survive (manual). `stop` does not look for
  it.

Output: `stopped <core>` or `<core> was not running`, then
`removed <folder>` or `kept <folder>`.

### 4.3 `agent-team hc <session> -- <args>` and `agent-team hc --print-env <session>`

1. Check the session. Read the core name from `run.json`. With no record, exit 1:
   `the team did not start: run agent-team start`.
2. With `--print-env`, print and exit 0. No core is necessary.
3. Look for the core (3.1). If it is not ours, exit 1. Without this check, `hc`
   starts an empty core with the default environment (U2, manual).
4. Run `hc <args>` with the environment, and with the stdin, stdout and stderr of
   the caller. Exit with its code. No `<args>` is a usage error.

`--print-env` prints lines for `eval`, with each value in shell quotes:

```text
unset HC_SCOPE HC_SOCKET HC_TERMINAL_ID HC_TERMINAL_SOCKET
export HC_SESSION='agent-team-default-20261224-021043-ffac'
export XDG_CONFIG_HOME='<session>/herdr/config'
export XDG_STATE_HOME='<session>/herdr/state'
```

The `unset` line has the `HC_*` names of the caller, and is not there when it has
none. The README tells the reader to use `eval` only in a subshell, because
`git` and `gh` read `XDG_CONFIG_HOME`.

### 4.4 The removal of a session folder (landing 3)

This part has the highest cost if it is wrong. It removes one thing: the folder
`<project>/.agent-team/sessions/<session id>`. It never touches
`.agent-team/state/`, the work folder, or another session.

| Check | Refuses |
|---|---|
| The checks of section 2 | A link, a moved or copied folder, a folder with another ID |
| The parent folder is `sessions`, in `.agent-team` | A session folder in an unknown place |
| The core is confirmed down (4.2, step 6) | A running team, and each system with no `/proc` |
| Each entry is known (the next table) | A file of a person or of another program |

| Folder | Known entries |
|---|---|
| The session folder | `herdr`, `machines`, `manifest.json`, `run.json`, `run.lock` |
| `herdr/` | `config`, `state`, `members.json` |
| `herdr/config/` | `herdr-core` |
| `herdr/state/` | `herdr-core`, `claude` |

How it removes:

1. Open `sessions/` with `os.OpenRoot`. Each later path is relative to it, so no
   `..` and no link leads out.
2. `Lstat` the session ID. It must be a folder.
3. Do the check of the entries again, now that the core is down.
4. Rename the folder to `.tmp-removed-<session id>`. `ValidID` refuses that name,
   so no command takes a folder that is removed in part.
5. `RemoveAll` in the root. It removes a link and not its target.

If step 5 fails, `stop` prints the path that is left and exits 1.

*Tried on:* a throwaway program with these steps, `go run ./rm`, go1.27.5, in a
folder with a space in its path:

```text
folder with links: <nil> gone: true
session is a link: linked is not a folder: L--------- link stays: true
id with dots: statat ../../../outside: path escapes from parent
read-only part: RemoveAll .tmp-removed-ro: permission denied
left: true
outside kept: true other session kept: true
```

*Tried on:* the known entries, with `ls -A` on the 14 session folders of this
project. 11 pass. 3 have one unknown entry, `herdr/config/Code`, of 23 to 25 MB.
VS Code wrote it: a program that starts in a shell terminal of the core gets
`XDG_CONFIG_HOME` of the session. It holds a session database, so `stop` must not
remove it with no word (question Q2).

**What the check misses.** It does not look below `machines/` or `herdr-core/`. A
file that a person puts there is removed. Python writes `__pycache__` folders
below `machines/`, so a check of each file there would refuse real folders.

### 4.5 The app and the hold (landing 4)

The core name is new for each build. So no window can be open on the core before
`start`, and the text "when the herdr app runs for the team core" of section 5.10
never holds. `start` must open the window (question Q1).

`start --app` does these steps after step 6 of 4.1, so an app problem never stops
the team. When one fails, `start` prints it, says that the team runs, and exits 1.

1. Find `herdr-app` on the `PATH`. This check is in step 1 of 4.1, so a missing
   app starts nothing.
2. Take `HERDR_APP_HOME` of the caller, or make a folder `herdr-app.*` in the
   temporary folder. If the socket path has more than 100 bytes, exit 1, also in
   step 1 of 4.1 (U9).
3. If `herdr-app status` exits 0, a window is open in that home. It is on another
   core, so `start` does not use it (P10, U12).
4. Start `herdr-app` with the environment of the core, detached. Wait up to 30
   seconds until `status` exits 0.
5. `space.new` on the project folder. Label each member `herdr.space=<id>` (U4,
   U5).
6. `tab.new` with the name `work` in that space, on the work folder, with
   `focus: false`. The manifest gets the field `work_root`.
7. Write the app home to `run.json` and print it. `stop` does not remove it.

**The hold.** `start` adds one more terminal to the core, `keep-awake`, with
`systemd-inhibit --what=idle:sleep --who=agent-team --why=<core> --mode=block sleep infinity`,
or `caffeinate -i` on macOS. The hold ends with the core, so `stop` has nothing
to do and a crash leaves no hold. `start` prints one line when the program is
missing or the hold ends at once, and does not fail. The name `keep-awake` must
not be the name of a member: then `start` prints this and makes no hold.

*Tried on:* `systemd-inhibit --what=idle:sleep --who=plan-probe --why=probe --mode=block systemd-inhibit --list --no-legend`
on Linux: the list had 1 line of `plan-probe`. In an hc terminal: PR5.

## 5. Edge cases

| Case | Answer |
|---|---|
| A core with this name runs | 3.1: `start` refuses. It never joins a core. |
| `start` two times at once | The lock: the second one exits 1. |
| Ctrl+c in the middle | 4.1: the core stays, and `start` prints the stop command. |
| A member ends at once | 3.2, Ended |
| A member never gets ready, or is `null` for long | 3.2: after 120 seconds, fail with the screen |
| A trust prompt for a path outside `trust_paths` | 3.3, check 4: no key. Fail with the screen. |
| The app is not installed | Only `--app` needs it: exit 1 before the start |
| The app is closed | `--app` opens it. |
| The app is open on another core | 4.5, step 3: `start` does not use that window. |
| The socket path of the app is too long | 4.5, step 2 |
| A window that starts the core again after `stop` | 4.2, step 3 refuses first. Step 6 sees a new core and keeps the folder. |
| A session folder that is moved or copied, a link, or from an older build | The checks of section 2 |
| A read-only session folder | `run.lock` cannot be written: exit 1 before anything starts |
| A path with a space | Arguments go to `hc` as a list, with no shell. Printed commands use `herdr.ShellQuote`. |
| `hc` is missing | `start`, `hc`: exit 1 in step 1. `stop`: only when a core runs. |
| Another version of `hc` | `start` prints the version and goes on. If a field that it needs is missing, it exits 1 and names the field and the version. |
| `CLAUDE_CONFIG_DIR` not set, relative, or missing | Section 2 |
| `stop` on a core that is gone | 4.2: calls no `hc`, handles the folder, exit 0 |
| `stop` on a session that never started | The same |
| `stop` from a terminal of its own core | 4.2, step 2. Step S2c decides about the orchestrator (P14). |
| A file of a user in the session folder | 4.4: refuses before the core ends |
| macOS | `start` relies on the output of `hc server start`: with `live` above 0 it refuses. `hc` runs without the check of 4.3, step 3. `stop` runs `hc server stop`, keeps the folder, says that it cannot confirm the end of the core, and exits 1. (Question Q4) |

## 6. Live probes for the owner

One batch, on Linux, in bash, outside the team. Landing 2 needs PR1 to PR4.
Landing 4 needs PR5 and PR6.

> **WARNING.** PR3 and PR4 start Claude Code with a throwaway config folder that
> has a copy of your credentials file. Your settings and your trust list do not
> change. If Claude Code renews the login during the probe, your other sessions
> can lose their login (*inference*). Each running Claude session with the same
> config folder is affected: close them first, or log in again after the probe.
> The last command of PR4 deletes the copy. If you stop earlier, run that command.

```bash
base=$(mktemp -d /tmp/at-probe.XXXXXX); mkdir "$base/c" "$base/s"
core() { env -u HC_SOCKET -u HC_SCOPE -u HC_TERMINAL_ID -u HC_TERMINAL_SOCKET \
  HC_SESSION="$name" XDG_CONFIG_HOME="$base/c" XDG_STATE_HOME="$base/s" "$@"; }
procs() { for p in $(pgrep -x herdr-core; pgrep -x herdr-app); do
  grep -qzx "HC_SESSION=$name" "/proc/$p/environ" && ps -o pid=,pgid=,sid=,args= -p "$p"; done; date +%T.%N; }

# PR1: the output of server start, two times, and the environment of a terminal
name=at-test-pr1
AT_PROBE=yes core hc server start; echo "exit $?"
core hc run --bg --name m1 -- sleep 600
core hc server start; echo "exit $?"
core hc run -- sh -c 'echo "probe=$AT_PROBE"; echo "$PATH"'; echo "$PATH"
name=at-test-$(printf 'x%.0s' $(seq 90)); core hc server start; echo "exit $?"; procs

# PR2: the end of the core, a member that ends at once, a name that is used again
name=at-test-pr1
core hc run --bg --name m2 -- sh -c 'echo bye; exit 3'; sleep 1
core hc get --json m2; core hc read --lines 0 m2; echo "exit $?"
procs; core hc server stop; for i in 1 2 3 4 5 6; do procs; sleep 0.5; done
core hc server start; core hc run --bg --name m1 -- sleep 5; echo "exit $?"; core hc server stop

# PR3: a first message to a member on the trust prompt
name=at-test-pr3; mkdir "$base/claude" "$base/home" "$base/w1"
cp "${CLAUDE_CONFIG_DIR:-$HOME/.claude}/.credentials.json" "$base/claude/"
echo '{"hasCompletedOnboarding":true}' > "$base/claude/.claude.json"
export_claude=(env "CLAUDE_CONFIG_DIR=$base/claude" "HOME=$base/home")
mkdir -p "$base/c/herdr-core/templates"
printf -- '---\nname: m\ndescription: probe\ncommand: claude --strict-mcp-config\n---\n' > "$base/c/herdr-core/templates/m.md"
core "${export_claude[@]}" hc server start
time core hc run --bg --name m3 --cwd "$base/w1" m "Say only: ready"
core hc get --json m3; core hc read --lines 0 m3
core hc keys m3 down; core hc keys m3 enter; sleep 15; core hc get --json m3; core hc read --lines 0 m3

# PR4: the path on the screen, for a long path and for a link
long="$base/$(printf 'd%.0s' $(seq 220))"; mkdir "$long"; ln -s "$base/home" "$base/link"
core hc run --bg --name m4 --cwd "$long" -- claude --strict-mcp-config
core hc run --bg --name m5 --cwd "$base/link" -- claude --strict-mcp-config; sleep 5
core hc read --lines 0 m4; core hc read --lines 0 m5; core hc server stop
rm -f "$base/claude/.credentials.json"

# PR5: the hold in a terminal of the core
name=at-test-pr5; core hc server start
core hc run --bg --name keep-awake -- systemd-inhibit --what=idle:sleep --who=at-probe --why=probe --mode=block sleep infinity
sleep 1; systemd-inhibit --list | grep at-probe; core hc server stop; sleep 1; systemd-inhibit --list | grep at-probe

# PR6: the app. Close the window at the end.
name=at-test-pr6; app=$(mktemp -d /tmp/herdr-app.XXXXXX); core hc server start
core hc run --bg --name m6 -- sleep 600
core env "HERDR_APP_HOME=$app" setsid herdr-app >/dev/null 2>&1 &
sleep 10; a() { core env "HERDR_APP_HOME=$app" herdr-app "$@"; }
a ls; a do space.new --name probe --folder "$base"; read -rp 'space ID: ' id
core hc label m6 "herdr.space=$id"
a do tab.new --name work --space "$id" --folder "$base/w1" --focus false; echo "exit $?"; a ls
core hc server stop; for i in 1 2 3 4 5 6; do procs; sleep 0.5; done
```

| Probe | If the result differs from the plan |
|---|---|
| PR1 | If the core does not get the environment of the caller, `start` cannot use `server start`, and part 1 of S2a1-W needs a new design. If the second `start` fails or has other fields, step 4 of 4.1 changes. |
| PR2 | If a `hold` stays, 4.2 waits only for `serve`, and the removal needs a new rule. If the end takes more than 5 seconds, the limit of 10 seconds increases. If a used name is refused, `start` runs `hc rm` first. |
| PR3 | If `run --bg` waits for the delivery, `start` must run it next to the loop of 3.2. If the message is lost after the accept, a first start with `--task` needs a trusted folder, and the README says so. |
| PR4 | If a long path is on more than one line, the prompt stays open for such a path, and the README says so. If the screen shows the link and not its target, check 4 of 3.3 loses a part. |
| PR5 | If the hold stays after `server stop`, `start` must not make it in a terminal. |
| PR6 | If a form fails, 4.5 takes the form that works. If the core comes back later than 3 seconds, step 6 of 4.2 looks longer. |

No probe changes your personal settings. Nothing in landings 1 and 3 waits for a
probe of its own.

## 7. Tests

**The fake `hc`.** The test binary runs again under the name `hc`: a test links it
into a scratch folder that is first on the `PATH`. It keeps its state in a file.
It behaves as the records say, also where that hurts: each command but
`server stop` starts a stopped core (U2). It writes a proc folder with `cmdline`
and `environ` for its `serve` and `hold`. The code takes the proc folder as a
parameter, as `procsWithEnv` does now.

**How it stays true.** Three parts:

1. Its answers are files in `testdata/hc/`, copied from the outputs of the probes,
   with the version. No answer is typed from memory.
2. One contract test has a list of calls and the facts that the plan uses, with a
   fixed count. `make test` runs it on the fake. `go test -tags live` runs the same
   list on the real `hc`. The owner runs it before each of the landings 2 to 4, and
   when `hc` gets a new version.
3. `start` fails when a field that it needs is missing, so a change of the real
   `hc` gives an error and not a wrong answer.

"Fake" is `make test`. "Live" is run by the owner. Each fake test fails first,
because the command does not exist or the text is not there.

| Criterion | Test | Where | Mutant that it must catch |
|---|---|---|---|
| T4 | `TestSettingsTurnOffAutoModeSetup`: each member has the override | `make test` | Remove the key |
| T1 | `TestStartStartsEachMember`: the calls, in order, with the environment | Fake | Skip the last member. Keep `HC_SOCKET`. |
| T1 | `TestStartPassesClaudeConfigDir`: set, not set, relative, missing | Fake | Drop the variable. Skip each check. |
| T1 | `TestStartPrintsNoOtherValue`: a marked value is not in the output | Fake | Print the environment |
| T1 | `TestTrustAnswer`: one case for each check of 3.3, with a fixed count | Fake | Remove each check, one at a time |
| T1 | `TestTrustAnswerOutside`: no `keys` call, and exit 1 with the screen | Fake | Accept each path |
| T1 | `TestMemberStates`: one case for each row of 3.2, with a fixed count | Fake, `testing/synctest` | Count `null` as ready. Skip the screen check. |
| T1 | `TestStartRefuses`: one case for each core state of 3.1 | Fake | Match the name only. Match `serve` only. |
| T1 | `TestStartFailsAtEachStep`: a failure in each step of 4.1. Compare what is left. | Fake | Write the record last. End the core after a failure. |
| T1 | `TestStartTwice`: the second one gets the lock error. Channels force the order. | Fake | Remove the lock |
| T1 | `TestLiveStart`: each member is idle, and a second build gets a second core | Live | Not a mutant: the control is a member with an untrusted folder |
| T2 | `TestStopCallsNoHCAfterServerStop`: the fake core is down at the end | Fake | Add an `hc get` after the stop |
| T2 | `TestStopOtherCore`: the same name with another folder is not ended | Fake | Match the name only |
| T2 | `TestStopRefuses`: own terminal, open window, unreadable process | Fake | Remove each refusal |
| T2 | `TestStopCoreComesBack`: exit 1, and the folder stays | Fake, `testing/synctest` | Skip the second look |
| T2 | `TestRemove`: links, a link as the session, unknown entries on each level, a read-only part, a neighbor session, `state/` | `make test` | Remove each check. Use `os.RemoveAll` on the path. |
| T2 | `TestRemoveKnowsTheBuild`: a fresh build and the files of the fake core pass the check of the entries | Fake | Remove one known entry |
| T2 | `TestLiveStop`: no process has the folder, and the folder is gone | Live | The control is `--keep` |
| T3 | `TestHCPassesThrough`: arguments, stdin, stdout and exit code | Fake | Return 1 for each failure |
| T3 | `TestHCStartsNoCore`: a stopped core stays stopped | Fake | Remove the check |
| T3 | `TestPrintEnv`: `sh` reads the output back, with a space and a quote in the path | `make test` | Remove the quotes |
| T5 | `TestCommandsInDocs`: each synopsis is in the README and in the design. It extends the test of `task check`. | `make test` | Remove one line of the README |

Landing 4 adds `TestStartApp` (a fake `herdr-app`, one case for each step of 4.5)
and `TestHold` (the call, a missing program, a member with that name). Its live
test needs a display.

## 8. Changed files and their dependents

| Landing | File | Change | Dependents |
|---|---|---|---|
| 1 | `internal/claude/claude.go` | `skillOverrides` in the settings | `claude_test.go` (`isolationSettings`), and each `settings.json` in the goldens of `internal/session/testdata` |
| 1 | `docs/20-config-generator.md` | Section 9, and the isolation row of 9.1 | `B-119`, `B-175` (they point to section 9), the status line |
| 1 | `docs/40-orchestrator.md` | The two lanes (section 9.4 of this plan) and the row of section 8 | `B-216` writes the rule on the process page |
| 1 | `docs/90-decisions/0053-start-and-stop.md`, its index | New | Section 8 of the design |
| 2 | `internal/session/manifest.go`, `session.go` | `session_dir`, and `Open`, which does the checks of section 2 | The goldens of `manifest.json`, section 9.4 of the generator page |
| 2 | `internal/teamcore` | New package: environment, name, process check, start, stop, hc | Package map in `CLAUDE.md`, `.coverage-baseline.json` |
| 2 | `cmd/agent-team/commands.go`, `main.go` | Three commands | `main_test.go`, section 10 of the generator page, the README table |
| 2 | `internal/integration` | Live tests. `procsWithEnv` gives way to the product function. | `checks_test.go`, and the TokenEconomizer check that uses it |
| 2 | `README.md`, `docs/40-orchestrator.md` | Section 9 of this plan | `B-122` (names the README section, which stays) |
| 3 | `internal/session` | `Remove`, next to the code that writes the folder | Landing 2 texts that say "keeps" |
| 4 | `internal/teamcore`, `internal/session/manifest.go` | App, hold, `work_root` | The goldens of `manifest.json`, section 5.10 of the design |

The hits of the searches of the brief, run again on the start tip with the same
counts (20, 5, 4 and 8):

| Place | Do |
|---|---|
| `docs/40-orchestrator.md:258`, `:260`, `:295`, `:298`, `:304`, `:305`, `:307`, `:793`, `:794`, `:814` | Change, landing 2 |
| `docs/40-orchestrator.md:118`, `:388`, `:470`, `:477`, `:491` | Keep: work of the past, or a later step |
| `README.md:79`, `:265` | Change, landing 2. The heading stays, so the links stay valid. |
| `docs/10-research/20-orchestrator-facts.md:79`, `:130`, `:131`, `:134`, `30-orchestrator-probes.md:35`, `40-readme-probes.md:45` | Keep: a research note is a record |
| `docs/30-team-workflow.md:50`, `:99`, ADR 0010`:187` | Keep: still true |
| `B-040:18`, `B-122:14` | Keep |
| `B-119:14`, `:18`, `B-144:14`, `B-195:14`, `B-226:18`, `B-041:1`, `:14` | Change: each closes with its landing |

Added searches: `git grep -n 'autoMemoryEnabled' -- internal docs` (where the
settings are fixed), `git grep -n 'trust_paths'` (the generator page `:2576` says
that the owner of the answer is open: change, landing 2), and
`git grep -n 'queue item\|One task\|one task' -- docs/40-orchestrator.md`
(section 9.4).

## 9. New texts

### 9.1 ADR 0053

```markdown
# ADR 0053: Start and stop a team with agent-team

- Status: Accepted
- Date: <the date of landing 1>

## Decision

- **Three commands.** `agent-team start`, `stop` and `hc` take a session folder.
  They replace the shell functions that each user wrote.
- **A core for each build.** The core name is a prefix and the session ID. The
  commands identify a core by the session folder in the environment of its
  process, and not by its name alone. They never ask `hc` if a core runs, because
  `hc` starts a stopped core.
- **The environment.** `start` gives the core the environment of the caller
  without the `HC_*` variables. It prints `CLAUDE_CONFIG_DIR` and no other value.
- **One answer.** `start` accepts the trust prompt of Claude Code, only for the
  working folder of the member, and only when that folder is in `trust_paths`. It
  answers no other dialog.
- **Ready.** `start` returns 0 only when each member is ready. After a failure, the
  core stays, so that a person can answer the dialog.
- **The end.** `stop` ends the core and confirms by its process that it is gone.
  Then it removes the session folder. `--keep` keeps it. It refuses to remove a
  folder with an entry that neither the build nor the core wrote.
- **The setup of the auto mode.** The settings of each member turn the skill
  `auto-mode-setup` off, so that its popup does not take the input of a member.

## Consequences

- A change of a persona reaches a member only with a new build and a new start.
- On a system with no `/proc`, `stop` cannot confirm the end of the core, so it
  removes nothing.
- The accepted folder is in the trust list of the user.
- That the setting also turns off the popup rests on the docs of Claude Code. A
  probe showed it only for the command.

## Rejected alternatives

- **`hc server status` as the check.** It starts the core that it looks for.
- **The core name as the only check.** Another folder can use the same name, and
  `stop` would end the wrong core.
- **End the core when a member is not ready.** The dialog is then lost, and the
  next start meets it again.
- **Trust entries in the Claude config, written by agent-team.** It would write in
  the Claude home of the user.
- **`hc kill` for each member before the stop.** `hc server stop` ends them, and
  each `hc` call can start a core again.
- **Remove each entry of the session folder.** Other programs can write there,
  because a shell in the core has the XDG folders of the session.
- **"Don't show again" in the popup.** It writes to the Claude config that all
  members share.
```

### 9.2 `docs/20-config-generator.md`

Section 9, after the paragraph on the session ID (landing 1). The text is that of
`B-226`:

```markdown
**Two folders.** `.agent-team/sessions/<id>/` belongs to one build. The build
writes it, and a new build makes a new folder. Its `herdr/state/` is empty at the
build, and the core writes in it while the team runs. When the core is gone, the
folder can be removed as a whole.

`.agent-team/state/<team>/` belongs to the team, not to a session. The build never
creates or writes it: the members and their hooks do. It holds the state of
TokenEconomizer and `refusals-<member>.log`, which must outlive a session. It also
holds `cd-<member>.json`, which is only of use to the run that wrote it. With this
state in the session folder, each build would start with empty state
(ADR 0002, `90-decisions/0002-core-tools.md`).

So a removal of a session folder never touches the state. The `herdr/state/` of a
session and `.agent-team/state/` are two different things.
```

- Section 9.1, isolation row (landing 1): add ", `skillOverrides` with
  `auto-mode-setup` off (ADR 0053, `90-decisions/0053-start-and-stop.md`)".
- Section 9.4 (landing 2): "- `session_dir`: the absolute path of the session
  folder. `start`, `stop` and `hc` refuse a folder that was moved or copied."
- The open point at line 2576 (landing 2): remove it. `start` answers the prompt.
- Section 10 (landing 2; the landing 3 form of `stop` is in brackets):

```markdown
| `agent-team start [--task F] [--hc-prefix P] <session>` | Starts the herdr core and the members of a session, and returns when each member is ready ([design](40-orchestrator.md#52-commands)) |
| `agent-team stop [--keep] <session>` | Ends the team and its core [, then removes the session folder, except with `--keep`] |
| `agent-team hc [--print-env] <session> [-- <args>]` | Runs `hc` against the core of a session, or prints its environment |
```

### 9.3 `docs/40-orchestrator.md`, section 5.2 (landing 2)

Replace the texts of `start`, `stop` and `hc`. The parts `--check` and
`stop <member>` stay as they are, for S2b. The refusals of step 2 stay, for S2f.

```markdown
**The start record.** `start` writes `run.json` in the session folder before it
starts the core: the core name, the start time, and the model and effort of each
member.

**Is the core running?** The commands look for a process `herdr-core serve` or
`herdr-core hold` whose environment holds the config folder of the session. They
do not ask `hc`, which starts a stopped core
([U2](10-research/40-readme-probes.md#u2-commands-that-start-a-stopped-core)). On
a system with no `/proc`, `stop` cannot confirm the end of the core.

`agent-team start [--task <file>] [--hc-prefix <prefix>] [--check] <session>`:

1. Refuse when a core runs with the name or the folder of this session.
2. (as today)
3. Write the start record. Run `hc server start` with the environment of the
   caller, without its `HC_*` variables. Print `CLAUDE_CONFIG_DIR`.
4. (as today)
5. Wait until each member is ready: its status is `idle`, and in the `auto` mode
   its screen has "auto mode on". A member with a task is ready when
   `first_message.sent` is true. Accept the trust prompt of Claude Code when its
   path is the working folder of the member and is in `trust_paths`. Read the
   screen before each key. Never accept another path (owner decision of
   2026-12-15), and never answer another dialog (R21).
6. If a member is not ready, print its name and its screen, and fail. The core
   stays, so that a person can answer the dialog. Else print the command that
   attaches to the first member.

A change of a persona or a fragment reaches a member only with a new build and a
new `start`.

`agent-team stop [--keep] <session>`: refuse from a terminal of the core, and
while a window of the herdr app is open on it, because the window starts the core
again (U3). End the core of this session with `hc server stop`. Then confirm that
its processes are gone.
```

- Landing 3 adds: "Then remove the session folder, except with `--keep`. Refuse
  before the core ends when the folder has an entry that neither the build nor the
  core wrote. Never follow a link." `agent-team prune` stays a proposal.
- `hc`: put the flags before the folder, and add "It refuses when the core does
  not run, because `hc` would start an empty one."
- Section 5.10 (landing 4): "With `--app`, `start` opens a window of the herdr app
  on the team core, and makes one team space on the main checkout." The rest
  stays. Add the hold of 4.5 to section 5.2.
- Section 7.2: name the four landings, and remove what is built.
- Section 8: the row `0021` becomes `0053`. The sentence "0021 is the next free
  number" goes away. The numbers of the later rows are old too: write `later` in
  place of each number that another ADR has.

### 9.4 The two lanes (`B-195`, part 5, landing 1)

| Place in `docs/40-orchestrator.md` | New text |
|---|---|
| Section 2, goal, line 67 | "A run has at most two lanes with one task each. It ends when the lanes meet, with a hand-off file on main (R33)." |
| Section 2, non-goal, line 88 | "Parallel developers on one task." The members of a task work in order. |
| Section 5.3, line 389, and 5.7, line 529 | "the queue item of each lane" |
| Section 6.1, M11, line 605 | "At most one task in each of two lanes (R33)" |
| Section 6.4, line 673 | "names it and the queue item of each lane" |

`docs/40-orchestrator.md:1230` ("One task for") is an old owner decision: keep.

### 9.5 README, "Run a team under herdr" (landing 2)

Steps 1 and 2 stay. The paragraphs of step 5 about the modes, the deny rules and
the options of a dialog stay, below the new steps. The new steps 3 to 5 replace
the function `team()`, the member loop, the keys of the trust prompt, the kill
loop and the `/proc` loop:

````markdown
3. Start the team:

   ```bash
   agent-team start "$dir"
   ```

   The team runs in its own herdr core, so it does not touch your default core.
   The command returns when each member is ready. It passes your environment to
   the members, and prints the `CLAUDE_CONFIG_DIR` that they use.

   Claude Code asks whether you trust the project folder. `start` accepts this
   prompt for the working folders of the build, and Claude Code saves the answer
   in your Claude config. `start` answers no other dialog: it prints the member
   and its screen, and fails. The core then still runs. Attach to the member and
   answer, or stop the team.

4. Watch or talk to a member:

   ```bash
   agent-team hc "$dir" -- attach lead   # ctrl+\ detaches
   agent-team hc "$dir" -- send lead "Review the open changes."
   ```

5. Stop the team. Close the window of the herdr app first.

   ```bash
   agent-team stop "$dir"
   ```

   To change a persona, stop the team, build again and start the new session.
````

- Landing 3 adds to step 5: "`stop` removes the session folder. Use `--keep` to
  keep it."
- "Watch the team in the herdr app": the function `app()` becomes
  `(eval "$(agent-team hc --print-env "$dir")"; HERDR_APP_HOME="$apphome" herdr-app)`.
  With landing 4, the section becomes `agent-team start --app "$dir"` and the text
  on `HERDR_APP_HOME`.
- The introduction loses "agent-team does not start the team".
- The command table gets the three rows of 9.2.

## 10. Design choices

ADR 0053 has the choices that users see. The others:

| Choice | Rejected | Reason |
|---|---|---|
| One new package, `internal/teamcore` | Code in `cmd/agent-team` | The commands stay thin, and S2b uses the same functions |
| The removal in `internal/session` | In `teamcore` | The package that writes the folder knows its entries |
| `--task` text as an argument of `hc run` | `hc send` after the member is ready | Decided in the design (R20) |
| One limit of 120 seconds, with no flag | A limit for each member, or a flag | A trusted member was idle within 2 seconds (P4a). No case needs a flag. |
| Refuse a moved folder | Repair its paths | A new build is one command |
| `PATH` of the caller | A setting for a `bin/` folder | The caller has it already, and no project rule goes into the command (question Q5) |

## Self-check

| Item (section 13.2) | Result |
|---|---|
| Each rule has one home | The behavior: section 5.2 of the design. The reasons: ADR 0053. The two folders: section 9 of the generator page. The steps of a user: the README. The plan names the old sentence that each new text replaces. |
| Each task has a criterion and a test that fails first | Section 7. Exceptions: the docs of `B-226` and section 9.4 are docs only. The live tests have a control in place of a mutant. |
| Each count is computed | The hits: `git grep -c` of the four searches. 14 folders and 3 with `Code`: `ls -A` and `uniq -c`. 16 processes: the script counts them. |
| Each changed file and its dependents are listed | Section 8 |

Not done: no run of `hc`, `herdr-app` or `claude`, and nothing on macOS. What
rests on the manual or on an inference has a probe in section 6 or fails with the
screen.

## Questions for the owner

| ID | Question | Recommendation |
|---|---|---|
| Q1 | S2a1-W says that `start` makes the space of the app. Each build has a new core, so no window is open on it. Does `start` open one each time, or only with `--app`? | Only with `--app`. A start over SSH has no display. |
| Q2 | 3 of 14 real session folders hold data of VS Code. Does `stop` refuse to remove such a folder, or remove it too? | Refuse and name the entry. You decide with `--keep` or by hand. |
| Q3 | Does the hold keep the machine awake while the core runs, or only while a member works? (`B-144`) | While the core runs. "Works" needs `watch` (S2b). |
| Q4 | On macOS, `stop` cannot confirm the end of the core. Is it acceptable that it keeps the folder and says so? | Yes, until a probe on a Mac gives a form of the check. |
| Q5 | "The `bin/` folder of the environment on the `PATH`": is it enough that members get the `PATH` of the caller? | Yes. Then landing 2 has this part. |
| Q6 | `B-119` also has the proposal `prune`. Does it become an item of its own when landing 3 closes `B-119`? | Yes. |
