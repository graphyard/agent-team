<!-- markdownlint-disable -->
# agent-team: usability and user-experience review (2026-12-24)

## Summary

1. **New user: there is no help and no first step.** `agent-team --help`, `-h` and `help` all give `unknown command` with exit 2. `build --help` gives `flag: help requested` and one synopsis line. No command creates `.agent-team/project.yaml` (there is no `init`), and an empty file fails with `/: got null, want object`.
2. **New user: starting a team today is about 40 lines of README shell** (a `team()` function, a nested `jq` loop, trust prompts whose default answer ends the member, a `pgrep` loop to check the stop). The S2a1 plan replaces this with `start`/`stop`/`hc`. That is the largest single UX gain in the roadmap.
3. **S2a1 adds new friction of its own:** a pasted token in every new shell, a token that `start` does not check, a refusal when `ANTHROPIC_API_KEY` is set, a long `<session>` path as a required argument of every command, and a `stop` that always exits 1 on macOS.
4. **Owner: most questions are approvals of the recommended answer.** In the logs read, each recorded answer was the recommended option (8 of 8 in the first two dialogs of improve step 7; 8 of 8 in the coordinator session). One plain "go" waited 4 h 20 min while the team was idle.
5. **Owner: questions are written in the team's private codes** (`V1-1..V1-8`, `N1`, `SS-12`, `tip 17bf74b8`, `S2a1`). The owner must decode before deciding.
6. **Owner: there is no status view.** The state is one 1,200-character line in `status.md`, plus an 835-line run file. The owner asks an outside session "What is the status and what is next?".
7. **Owner: live probes and member restarts are manual work.** The start-stop task alone has about 12 owner-run probes and live checks, run or owed; the adversarial reviewer "needs a restart before each next brief"; `team.sh` holds a hard-coded session path that changes at every build.
8. **Names:** "core", "session", "state" and "lock" each have three meanings. `--team default` fails, although the team is called `default`.
9. **Quick wins:** real `--help`; `init`; next-step lines after `lock` and `build`; candidates in "not found" errors; a fixed question format for the lead; a `WAITING ON OWNER` field in `status.md`.
10. **Three bigger changes:** (a) commands that find the session themselves, so `start`, `stop`, `hc` need no path (S2a1); (b) `agent-team status` as the owner's inbox (S2b); (c) standing approvals with a default and a veto, in place of go/no-go dialogs (S2c2, with a trial now through the lead rules).

Method: read-only. The CLI was built from `/home/david-waltermire/git/graphyard/agent-team` (main checkout) to `/tmp/claude-1000/at-ux/agent-team` and run in a throwaway repo `/tmp/claude-1000/at-ux/proj`. Quoted outputs are from those runs. "Plan" is the S2a1 plan, `docs/80-development/plans/2026-12-23-start-stop-plan.md` in the task worktree. `<W>` is the work folder `~/.local/share/agent-team/work/agent-team-dogfood-ae45a8b5/default`. *Inference* marks a claim that was not run or read.

Not checked: no `hc`, `herdr`, `claude`, `start` or `stop` ran. The S2a1 commands were reviewed from the plan text only. `docs/30-team-workflow.md` was read in part (sections 1 to 5). No macOS run.

---

## 1. Top friction points

### User A: a new user in another project

Ranked by how early and how hard they stop the user.

**A1. No help.** Evidence, from the built CLI:

```text
$ agent-team --help
agent-team: unknown command "--help"        (exit 2; the same for -h and help)
$ agent-team build --help
agent-team build: flag: help requested
usage: agent-team build [--team T] [--session-file F] [--id ID]      (exit 2, on stderr)
```

No flag has a description. The user cannot learn from the CLI what `--session-file F` is, what form `T` takes, or what `--id` names. `agent-team task` alone gives `unknown command "task"` (`cmd/agent-team/main.go:68-80`). The usage text (`main.go:21-31`) is one line per command in the words of the design ("merge and check the schema without writing a session").

**A2. No first step.** The owner's task text names `agent-team init`, but the CLI has no such command. The user must know to write `.agent-team/project.yaml` with the content `{}` (`README.md:86-93`). The errors on the way:

```text
agent-team: no .agent-team/project.yaml found from /tmp/claude-1000/at-ux/proj
agent-team: /tmp/.../.agent-team/project.yaml: /: got null, want object     (empty file)
```

Neither says what to write. After that, `lock` is silent on success except for a warning the user did not cause (A5).

**A3. Starting, watching and stopping a team is a shell exercise today.** `README.md:140-285`: define `team()` with three environment variables, run a nested `while`/`jq` loop to start the members, answer one trust prompt per member where the selected answer is `No, exit` and "that answer ends the member" (`README.md:170-178`), then stop with a second loop and check with a `pgrep`/`/proc` loop. The README warns about four traps in this flow (do not export the variables; do not use `send --force`; do not press ctrl+c twice; close the app window before the stop). The 2026-12-13 README trial in `agent-team-dogfood-env/readme-gaps.md` (G1 to G9) found the same pain. S2a1 landing A removes most of it.

**A4. The S2a1 flow has new first-run friction.** From the plan:

- **A token in every shell.** `claude setup-token`, then `read -rs CLAUDE_CODE_OAUTH_TOKEN`, then `export` (plan:805-812). "Each new shell needs it" (plan:814). The token is shown once, so the user must store it somewhere, and the docs do not say where.
- **A user who is already logged in still needs the token.** `start` never uses the login of the caller's Claude config, also when `CLAUDE_CONFIG_DIR` is set; that folder is only protected by the guard (plan:57-58, 68). The reason (a copied login is not safe, because a refresh token works once: `<W>/2026-12-23-start-stop/log.md:124`) is not in the planned README text or the error. The owner already asked this exact question in the coordinator session, so new users will too.
- **The token is not checked.** "A wrong or expired token shows at the first turn of a member" (plan:814; plan:174 is marked *inference* there). `start` exits 0, and the failure appears later in a pane the user may not watch.
- **`start` refuses a common setup.** A shell with `ANTHROPIC_API_KEY` set is refused, with the hint `env -u <name> agent-team start ...` (plan:69). *Inference:* many developers export that variable in their shell profile, so this is a likely first-run stop. The message is good; the README should name it before the user hits it.
- **`<session>` is a required long path on every command.** `agent-team start "$dir"`, `agent-team hc "$dir" -- attach lead`, `agent-team stop "$dir"` (plan:811-834). `$dir` lives in one shell. In a new terminal the user must find `.agent-team/sessions/default-20261224-162323-a17c` by hand. A moved or copied folder is refused (plan:46).
- **A persona change costs three commands**: "stop the team, build again and start the new session" (plan:837).
- **`hc` pass-through keeps herdr's vocabulary in the user's face.** The two things every user does, attach and send, are `agent-team hc "$dir" -- attach lead` and `... -- send lead "..."` (plan:827-828).
- **macOS:** `stop` "says that it cannot confirm the end of the core, and exits 1" on every run (plan:401). A Mac user sees a failure each time they stop a team.
- **The app:** `stop` refuses while a window is open (`close the window first`, plan:216), and ending the viewer needs a 150-character hand command (plan:848).

**A5. Small first-run surprises** (all run in the scratch repo):

- `agent-team lock` on a project with `{}` prints `warning: tokeneconomizer: track branch; agent-team update will move it` (`internal/locking/sources.go:90`). The user configured nothing and cannot act on it.
- `agent-team build` prints only the path. No line says what to do with it.
- `agent-team validate --team default` fails with `project:teams/default not found`, while plain `validate` prints `ok core:teams/default`, and the README uses `--team core:teams/default`.
- No command lists the teams or the members. `explain` needs `--member M`, and the error for a wrong name does not list the right ones.
- `explain --member lead` prints 927 lines. It is the only view of "what will this agent be told", and it has no short form.

**A6. Nine prerequisites, checked late.** Go 1.27, git 2.38, `hc`, `claude`, `agent-team`, `codegraph`, `jq`, `python3`, bash (`README.md:12-26`). No command checks them (`doctor` is backlog item `B-086`, target "later"). The codegraph index step is `"$(jq -r '.mcpServers.codegraph.command' "$dir/machines/local/lead/claude/mcp.json")" init` (`README.md:133`), which reaches into the session's internals.

**A7. The docs do not say what the user does after the start.** The README explains how to start and stop, the permission modes and the protocols. It does not show one worked example: "tell the lead X; it will ask you these kinds of questions; you approve the landing; the result is a push to your default branch". `docs/05-overview.md:12` says "agent-team runs a team of coding agents under an orchestrator", while `README.md:81` says "agent-team does not start the team", and the status box uses slice names ("Partly implemented (S1, S3)"). `docs/30-team-workflow.md` is a 1,446-line design page with 60 ADR or backlog references; it is the only description of the workflow.

### User B: the owner who runs a team day to day

**B1. Most dialogs are approvals of the recommended answer.**

- Improve step 7: "Owner questions, stage batch: 16 in 4 dialogs" (`<W>/archive/2026-12-24-improve-step-7/log.md:35`). For dialogs 1 and 2 the log says "Each is the recommended option" (lines 42-43). Dialog 1 was asked at 02:43 and answered by 04:24.
- The coordinator session context holds 8 dialog answers; 7 are marked "(Rec.)" and the eighth is "Both are right".
- Question lines in recent logs: improve-step-6 21, process-changes 11, backport-g4b 11, improve-step-4 10, improve-step-5 10, subfolders 8 (count of lines that match "owner question" or "questions to the owner"; a line can hold several questions, so the real count is higher).

*Inference:* when the owner picks the recommendation nearly every time, the question costs attention and waiting time and adds little control. The few questions where the owner changed the design (SS-5, one app window for all teams; SS-11/SS-12, a Claude config per session) came from the owner's own probes, not from a dialog.

**B2. Pure "go" gates stop the team.** One task has these go/no-go stops: start the plan, start the code, land, push, and often "start the next task". Evidence: "Owner decision (dialog of 06:25, answered before 10:45): 'Start the code'" (`<W>/2026-12-23-start-stop/log.md:186`): a wait of up to 4 h 20 min on a question with a recommended answer and no listed risk. Both open tasks have `STOP AT: ... the go of the owner to land` (`status.md:7`).

**B3. Questions are written in private codes.** A real dialog, as the owner saw it:

> "S2a1 plan is ready (tip 17bf74b8). The plan review said 'no merge' with 3 P1 and 5 P2 findings (V1-1..V1-8) plus one more P2 (N1); all are now fixed in the plan text, and there is no second plan review: the first code review checks those fixes. May developer-2 write the code of landing A: agent-team start, stop and hc, a Claude config per session (token login), the guard change, ADR 0053 and the docs?"

The owner must decode a slice name, a commit, two ID series and a process rule before the actual question ("may the coding start?"). The start-stop task uses at least 12 ID series: `SS-`, `L`, `V1-`, `N`, `PR`, `PC`, `CF`, `LC`, `T`, `B-`, `Q`, `D`. The words "no merge" alarm, although here they are a normal step.

**B4. The owner is the probe runner.** Members may not run `hc`, the herdr app or `claude` (`.agent-team/personas/lead-trial.yaml:80-86`). For start-stop the owner ran PR1 to PR5, CF and CF2 (`status.md:5`) and still owes `TestLiveStart`, `TestLiveStop`, the contract test, LC1 and LC2 (`status.md:7`), then PC1 to PC5 before landing C (plan:415-428). The cleanup task adds three more (`<W>/2026-12-24-task-cleanup/status.md:7`). Each one means: read a script, run it outside the team, carry a result file back. One script "had a call that could reach his default core and one that could use his real Claude config" (`log.md:214`), and one check gave "a FAIL that was none" (`log.md:192`).

**B5. Restarting a member is hand work.** "`adversarial-reviewer`: ... needs a restart before each next brief" (both `status.md:4`). The rule tells the lead to explain "how the outside session starts one: `hc kill` on the member, then `hc run` with the brief" (`lead-trial.yaml:25-27`). `team.sh` is one line of about 310 characters with `HC_SESSION=at-test-dogfood` and a hard-coded path `.../sessions/default-20261224-070325-e0db/...`, so it must be rewritten at every build. The owner's memory notes list four more hand steps at each restart (PATH, `CLAUDE_CONFIG_DIR`, version and model check, the "work" GUI tab). `restart` is planned for S2b; S2a1 only shortens the prefix to `agent-team hc "$dir" --`.

**B6. No status view.** `status.md` is six labelled lines; the `OWNER DECISIONS` line of start-stop is about 1,200 characters of IDs and file names. Nothing in it says "waiting on the owner since 06:25". The run file `<W>/2026-12-16-run-r34/status.md` has 835 lines and starts with "The newest state is item 23 below ... Read it first, then points 2, 4 and 8 of item 22". The coordinator context shows the owner asking "What is the status and what is next?" and "let me know when it's done" twice.

**B7. The same decision comes back as a second question.** The recorded-reasons rule makes the lead ask later why the owner decided something: "The B-197 ADR records why you made two earlier decisions ... Are these your reasons?" (coordinator context), and "Questions to the owner, stage: the plan, about 02:00. Answers: both reasons are confirmed" (`log.md:78`). The owner answers once for the choice and once for the reason.

**B8. Dialogs are relayed, and some are urgent.** An outside session relays each dialog of the lead (removed in S2c2, `docs/40-orchestrator.md:907-924`). One relayed safety prompt had about 1.5 minutes before auto-block and asked about `rm -f $X/$n/.codegraph/daemon.pid` with "possibly-empty variable path". The owner had to judge shell quoting under a timer.

---

## 2. Confusing names, jargon and inconsistent terms

Ranked by how many users they reach.

| Term | Meanings found | Where | Suggestion |
|---|---|---|---|
| **core** | (1) the core library, as in `core:teams/default`; (2) the herdr core, the `hc` server ("team core", "a core ran already"); (3) in `core changed (0.1.0 → 0.1.0)` | `README.md:81-83`, plan:102-143, `internal/project/lock.go:57` | Say "built-in library" for (1) and "herdr server" for (2) in user text. Keep `core:` as the reference prefix. |
| **session** | (1) the session folder that `build` writes; (2) `HC_SESSION`, the name of a herdr core; (3) a Claude Code session; (4) `--session-file F`, an input layer and not the session folder | usage text, `README.md:141`, plan:38-47 | Call (1) "build" or "team build" in messages. Rename `--session-file` to something like `--overrides`. |
| **state** | `.agent-team/state/`, `<session>/herdr/state`, and a rejected `state/run.json`; the plan itself notes "a third folder with the name `state`" | plan:119-121 | Already an item (`B-226`). |
| **lock** | the `lock` command and `agent-team.lock`; `run.lock`, a file lock on `start`/`stop`; `viewer.lock` | plan:115, 316 | In messages say "another start or stop is running" and not "lock". |
| `lock` / `update` / `fetch` | "resolve library refs", "move libraries and sources", "make sure each locked commit ... is in the cache" | `main.go:23-25` | One plain line each: "pin versions", "move to newest versions", "download what is pinned". *Inference:* a new user needs only `lock` once; `fetch` could leave the top-level list. |
| `--team T` | needs `core:teams/default`; the name `default`, which `validate` and the work folder use, fails | scratch run | Accept the bare name. |
| **hub / lead / orchestrator / coordinator** | `messages.hub` gets the task; the persona is `lead`; the guard says `git: coordinator`; S2c2 adds an `orchestrator` | plan:192, `library/personas/lead.yaml:4`, `docs/40-orchestrator.md:907` | In user text use "lead" until the orchestrator ships; keep "hub" in the config key only. |
| **work folder / work root / task folder / home project / main checkout / project** | 19 / 34 / 46 / 7 / 32 uses over README and docs 30 and 40; "work folder" and "work root" name the same place | counted with `grep -o` | Pick "work folder"; define the others once in a glossary. |
| **land / landing / merge verdict / push** | A "landing" is a fast-forward push. The verdict words are `merge` and `no merge`, but nothing is merged. A plan can also get `no merge`. | `README.md:380-382`, `lead.yaml:68-71` | In owner text say "ready to push" / "not ready: N findings". |
| **viewer / app / window / machine / link / space / hold / holder** | Eight nouns for landing C, most of them herdr's | plan:307-330 | The user needs two: "the window" and "a team in the window". Keep the rest out of messages. |
| **user / owner** | The core personas say "the user"; the project layer and logs say "the owner" | `lead.yaml:32`, `lead-trial.yaml` | Fine internally; user docs should say "you". |
| **IDs in owner text** | `S2a1`, `SS-12`, `TC-1`, `V1-1`, `N1`, `L32`, `PR3`, `CF2`, `LC1`, `PC4`, `B-197`, `R33`, `I-76`, `L-20261222-70fa32`, `G4b` | dialogs, `status.md`, plan | IDs go at the end of a sentence, in brackets, never as its subject. |
| Slice names in user docs | "Partly implemented (S1, S3)", "(S2g)" | `docs/05-overview.md:3`, `docs/40-orchestrator.md:3` | Say what works: "Builds the config. Does not start the team yet." |
| `flag: help requested`, `/: got null, want object`, `/libraries/0: missing properties` | Go and JSON-schema wording passed through | scratch run | See section 3. |
| "a flag goes before the task folder" | Flags must come before positional arguments, in every command (plan:38) | `cmd/agent-team/commands.go:55` | *Inference:* users type `agent-team stop "$dir" --keep`. Accept flags in any position. |

---

## 3. Error messages that do not say what to do next

The model to copy is already in the code: `no agent-team.lock; run agent-team lock` (`internal/project/lock.go:28`). The plan's messages mostly follow it (`built by an older agent-team: build again`; `close the window first`; `--task needs a hub: set messages.hub in the team, and build again`).

| # | Message today (exact) | Problem | Better |
|---|---|---|---|
| 1 | `agent-team: unknown command "--help"` | Help is an error | Print the usage on stdout, exit 0 |
| 2 | `agent-team build: flag: help requested` | Go's internal text; no flag descriptions | Per-command help with one line per flag |
| 3 | `no .agent-team/project.yaml found from <dir>` | No way forward | Add: `run agent-team init here, or create the file with the content {}` |
| 4 | `<path>/project.yaml: /: got null, want object` | Says nothing a user can map to "the file is empty" | `project.yaml is empty; the smallest valid content is {}` |
| 5 | `project:teams/default not found` | The team exists as `core:teams/default` | Fall back to the built-in library, or add `did you mean core:teams/default?` and list the teams |
| 6 | `no such member: "nobody" in team core:teams/default` | Does not list the members | Add `members: adversarial-reviewer, developer, lead, reviewer` |
| 7 | `invalid session id Bad ID` | No rule given | Add the allowed characters and the maximum length |
| 8 | `session x already exists` | No path, no way out | Add the path and `choose another --id` |
| 9 | `unknown library or source nope` | Does not list the names | List the names that `update` accepts |
| 10 | `core changed (0.1.0 → 0.1.0); run agent-team lock to accept` | Two equal versions; seen in the field (`<W>/2026-12-23-start-stop/log.md:77`) | When the versions are equal: `the built-in library of this agent-team differs from the locked one (same version, other content)` |
| 11 | `warning: tokeneconomizer: track branch; agent-team update will move it` | A warning for a default the user did not choose; "track branch" is jargon | Drop it for built-in sources, or: `note: tokeneconomizer has no releases; it stays at the locked commit until you run agent-team update` |
| 12 | `<path> is not a session folder` (plan:43) | Does not say what a session folder is | Add `pass the path that agent-team build printed (.agent-team/sessions/<id>)` |
| 13 | `the team runs already` (plan:137) | No next step | Print the attach and stop commands, as the success output does |
| 14 | `a core ran already` (plan:187) | "core" jargon, no next step | `a herdr server with this name was already running: run agent-team stop <session>, then start again` |
| 15 | Missing token: "The name, and `claude setup-token`" (plan:68) | A logged-in user will ask why | Add one sentence: `the team cannot share your login; it needs its own token` |
| 16 | Wrong or expired token: no error at `start` (plan:174) | The failure shows later, in a member pane | In the success output print `the token was not checked`; better, check it once with a cheap call (*inference*: not probed; LC1 will show what the member prints) |
| 17 | `stop` on macOS: exit 1 at every run (plan:401) | A routine action reports failure | Exit 0 with a warning line, or a distinct exit code |
| 18 | `a flag goes before the task folder: "--landing"` | Correct, but it punishes a common habit | Accept the flag in any position |

*Inference:* messages 12 to 17 are from the plan text; the code can differ.

---

## 4. Where the owner's attention goes, and what could save it

Ranked by attention saved.

**4.1 Replace go/no-go dialogs with standing approvals.** For each gate, the owner sets once what happens without a question. Example policy, as a key in `project.yaml` or a lead rule:

| Gate | Default today | Proposed default |
|---|---|---|
| Start the plan of the next queued task | ask | go, and tell the owner |
| Start the code after a plan review whose findings are all fixed | ask | go, and tell the owner |
| Start a second task when the files do not overlap | ask | go, and tell the owner |
| Land and push | ask | ask (keep) |
| Change of scope, safety, or an earlier owner decision | ask | ask (keep) |

"Tell the owner" is one line in the status view, with a way to stop it. This would have removed the 4 h 20 min idle wait of B2. *Inference:* about half of the dialogs in the two open tasks are of the first three kinds (start of the task, of the plan, of the code, of the cleanup task).

**4.2 A fixed question format.** Every question to the owner, in this order:

1. One plain sentence: what you decide. No ID, no commit.
2. Why it comes to you now (one sentence).
3. Each option: what happens next, what it costs, what cannot be undone.
4. The recommendation and its reason.
5. What happens if you do not answer (the team waits, or goes on with the recommendation at a named time).
6. Last line, in brackets: the IDs and files for the record.

The B3 example becomes: "May the developer start coding `start`, `stop` and `hc`? The plan was reviewed; its 9 findings are fixed in the text and get checked again in the first code review. Nothing is pushed without a separate go from you. Recommended: yes. (S2a1 landing A; V1-1 to V1-8, N1; tip 17bf74b8)".

**4.3 Fewer questions per decision.**

- Ask for the reason together with the choice: put the reason into the option text ("Add `--keep-branch`, because you keep such branches on purpose"). The owner then confirms choice and reason in one click, and B7 goes away.
- In the improve batch, the 16 questions in 4 dialogs could be one screen: "12 changes, all as recommended; open the ones you want to change". The owner opens a question only to differ.
- Group by consequence and not by ID: "these 4 change a prompt (the team restarts)", "these 8 only close records".

**4.4 A status view.** `agent-team status` (planned in S2b, `docs/40-orchestrator.md:860-866`) should answer three questions on one screen:

```text
WAITING ON YOU (2)
  start-stop     run 5 live checks before the code review      since 10:46   <path of the script>
  task-cleanup   run 3 live probes                              since 11:13   <path>
WORKING
  start-stop     developer-2      fix round 11        22 min
  task-cleanup   developer        fix round 2          9 min
IDLE            reviewer, reviewer-2, process-steward; adversarial-reviewer (restarts before its next brief)
LAST LANDED     improve-step-7   4e78abfc   05:25
```

A small step before the command exists: a `WAITING ON OWNER:` field at the top of the `status.md` template, with the time and the exact ask. `task check` can require it.

**4.5 One command to restart a member.** `agent-team restart <member> [--task <file>]` (S2b). It should also do the hand steps that the owner keeps in memory today: the environment, the version check, the app tab. Until then, `agent-team hc` with a session it finds itself removes the need to rewrite `team.sh` at each build. The lead could restart the adversarial reviewer without the owner once the lead may run that one command (*inference*: needs a guard rule; S2c2 gives this to the orchestrator).

**4.6 A probe runner.** The owner should run one command per probe set, not a pasted script: `agent-team probe <file>` that (a) runs in a throwaway herdr server with a test prefix, (b) refuses when the server name is empty or is the user's default, (c) uses a throwaway Claude config, (d) writes the raw result into the task folder itself, (e) cleans up. These are the rules the lead already learned by hand (`log.md:214-216`). *Inference:* with `start --check` and `smoke` (S2b, `B-086`), most "does a member start with no dialog" probes become one command that a member could be allowed to run.

**4.7 Urgent prompts.** A relayed safety prompt with a timer is the worst question format. Two changes: the member rules ask for `${X:?}` or literal paths in `rm` (the prompt itself names this fix), and the relay shows "safe to ignore: it auto-blocks, and the member goes on another way" when that is true.

**4.8 Push notice instead of pull.** The owner asked "let me know when it's done" twice. `watch` (S2b) should end with one desktop or terminal notice for exactly two events: "waiting on you" and "landed".

---

## 5. Quick wins and bigger changes

### Quick wins (each small)

| # | Change | Fits |
|---|---|---|
| 1 | `--help`, `-h`, `help` and `<command> --help` print help on stdout with exit 0; one line per flag | Now; before landing A adds three commands |
| 2 | `agent-team init`: write `project.yaml` (`{}` with comments), run `lock`, print the next command | Now (config generator); *inference:* under 100 lines |
| 3 | A next-step line on stderr after `lock` ("next: agent-team build") and `build` ("next: agent-team start <path>") | Now; the `build` one with landing A |
| 4 | `--team default` works; "not found" errors list the candidates (teams, members, sources) | Now |
| 5 | `explain` with no `--member` lists the members with model and effort; `explain --member M --summary` prints the header without the prompt | Now |
| 6 | Reword errors 3, 4, 7, 8, 10 and 11 of section 3 | Now |
| 7 | README: a 10-line "Quick start" at the top; move permission modes, protocols and app details below or to docs | With landing A (the plan rewrites these README steps anyway, plan:799-850) |
| 8 | README landing A text: say why a logged-in user needs a token; name `ANTHROPIC_API_KEY` before the user hits the refusal; say where to keep the token | Landing A |
| 9 | `start` success output: add "the token was not checked" | Landing A |
| 10 | Errors 12 to 14 of section 3 get a next step | Landing A |
| 11 | The lead's question format of 4.2, as a lead rule | Process lane, next improve step |
| 12 | The reason inside the option text (4.3) | Process lane, next improve step |
| 13 | `WAITING ON OWNER:` field in the `status.md` template, checked by `task check` | S2a2 (task commands), or the process lane |
| 14 | A one-page glossary (core, session, work folder, landing, hub) linked from the README | Docs, any time |
| 15 | Flags accepted after positional arguments | Landing A or B |
| 16 | macOS `stop`: exit 0 with a warning when `hc server stop` succeeded | Landing A or B (needs an owner decision: the plan chose exit 1 on purpose) |

### Three bigger changes

**1. Commands that find the session themselves (S2a1; best in landing A or B).**
Inside a project, `agent-team start`, `stop`, `hc` and later `status` work with no path:

- `start` with no argument builds the default team and starts it. With a running team it says so and prints the attach command.
- `stop`, `hc` and `status` with no argument use the one session of this project whose start record names a running core. With two, they list them and ask for `--team` or the path.
- `agent-team attach [member]` and `agent-team send <member> <text>` as named commands for the two daily actions; `hc --` stays for the rest.
- A persona change becomes `agent-team restart` (stop, build, start).

This removes `$dir` from every README step, makes a new terminal work, and makes `team.sh` unnecessary. *Inference:* `run.json` and the `/proc` look of plan section 3.1 already give the data needed; the open design point is the rule for "which session" with several teams.

**2. `agent-team status` as the owner's inbox (S2b: `status`, `watch`; the one-channel part in S2c2).**
The view of 4.4, built from `status.md` of each task plus `hc get` of each member, with `watch` sending a notice for "waiting on you" and "landed". The `WAITING ON OWNER` field (quick win 13) is the data source, so the file format can be tried in the process lane before the command exists. It replaces the outside session as the answer to "what is the status and what is next".

**3. Standing approvals with a default and a veto (S2c2 gates; trial now through the lead rules, measured in the improve phase, S2e).**
The policy table of 4.1 as configuration: each gate is `ask`, `go` or `go after <time>`. The lead (later the orchestrator) logs each automatic go in `log.md` as it logs owner decisions today, and the status view shows it with a stop command. The existing measure "Owner dialogs, and the questions in them" (`docs/80-development/50-process-feedback.md:586`) already counts the effect. Add one measure: minutes a task waited on the owner. Start with the three lowest-risk gates (start plan, start code after a clean plan review, start a non-overlapping task); keep land and push on `ask`.

### Suggested order

1. Quick wins 1 to 6 (pure CLI, no dependency on `hc`).
2. Quick wins 7 to 10 and 15 with landing A, and bigger change 1 as the last part of landing A or as landing B.
3. Quick wins 11 to 13 in the next improve step; they prepare bigger changes 2 and 3.
4. Bigger change 2 in S2b, bigger change 3 as a trial now and as config in S2c2.
