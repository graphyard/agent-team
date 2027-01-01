# Orchestrator and team runs

> **Status:** Partly implemented (S2g).
> Built: the [guard and the member boundary](20-config-generator.md#the-guard-and-the-member-boundary)
> of section 7.11, and the commands `agent-team task cleanup`, and `agent-team
> start`, `stop`, `hc` and `status` of section 5.2
> ([ADR 0053](90-decisions/0053-start-and-stop.md),
> [ADR 0054](90-decisions/0054-help-and-first-steps.md),
> [ADR 0056](90-decisions/0056-ready-accepts-a-message.md),
> [ADR 0057](90-decisions/0057-start-lists-the-sessions.md),
> [ADR 0060](90-decisions/0060-no-claude-in-a-member.md),
> [ADR 0062](90-decisions/0062-a-login-for-the-judge.md)).
> Not yet: of section 5.2, the removal of the session folder with `stop --keep`,
> `start --app`, `start --check`, step 2 of `start`, `stop` of one member and the
> hold; the viewer and the spaces of section 5.10; the other delivery steps, and
> the live test of each deny rule that S2g names.

This page describes how a team run starts and stops, how the state of each
member reaches a person or the orchestrator, who talks to the user, how a run
ends with a hand-off, and how a short improve step runs after every two or
three landed tasks. It also describes how the members lose the second path to
each other through `hc`.

Sections 1 to 5 describe the design. Sections 6 to 11 answer the
questions of the design review and plan the delivery. These sections name
delivery steps `S2a1` to `S2h`. The docs rules keep slice names out of the
body of a design page (`.claude/rules/docs.md`). These sections are a
plan: when the owner accepts them, they move to the
[roadmap](95-roadmap.md), the slice plans and the
[backlog](80-development/40-backlog.md), the owner decisions go to the
homes that section 9.3 names, and this page keeps sections 1 to 5 and 12.

The facts about herdr and Claude Code (H1 to H14, K1 to K10), the notes of
the dogfood environment (G3 to G7) and the open probes (P1 to P18) are in
the research note
[Facts and probes for the orchestrator](10-research/20-orchestrator-facts.md).
The results of probes P1, P11 and P4a are in
[Probes P1, P11 and P4a for the orchestrator](10-research/30-orchestrator-probes.md).
This page cites them by ID.

## 1. Intent

In the dogfood runs of 2026-12-12 to 2026-12-15, a Claude Code session
outside the team did the work of an orchestrator by hand. It built the
team, started the core and each member, watched each member for turn ends
and dialogs, relayed the questions of the lead, gave members a fresh
context, restarted the team after a persona change, wrote the hand-off
files, ran the improve step and pushed main to GitHub. Section 3 lists the
evidence.

The members also repeated process mistakes that only prompt text guards:
a `cd` in the same batch as the command that needs it, cleanup with
relative paths, no stop on a wrong check output, fixes that break an owner
decision, and two rules that conflict
([orchestration requirements](80-development/plans/2026-12-13-orchestration-requirements.md),
section 13).

This design moves that work into commands of agent-team, into an
orchestrator member and into native rules of Claude Code. Each part
removes work from the owner or the outside session, or removes a class of
mistakes.

## 2. Goals, non-goals and anti-goals

Goals:

- One command starts a team from its session folder, and one command
  stops it. The session folder stays the whole contract (C1).
- A command does each step of the run end that members typed by hand: the
  archive, the cleanup and the landing push.
- A person or the orchestrator learns at once when a member waits on a
  dialog, fails, exits, or ends its turn with no message.
- A member gets a fresh context from a new process, not from `/clear`.
- Only the orchestrator talks to the user. The other members cannot open a
  question dialog.
- A run has at most two lanes with one task each. It ends when the lanes meet,
  with a hand-off file on main (R33). A short
  improve step runs after every two or three landed tasks (R34,
  [ADR 0042](90-decisions/0042-short-improve-steps.md)).
- Each repeated mistake of the lessons gets a mechanism: a command, a
  script, a test, a native deny rule or a herdr feature. A prompt rule is
  the last choice, and a deny rule that lists forbidden forms keeps its
  prompt rule next to it.
- Only the orchestrator reaches the team core through `hc`.
- The constraints C1 to C5 of the requirements hold. C1: the commands read
  only the session folder, and nothing goes into the Claude home of the
  user. C2: guards are native deny rules and small generated hooks. C3: the
  push to GitHub and the tested note of the dogfood origin stay outside the
  core. The push to GitHub stays with the owner until two runs with the
  orchestrator land with no defect found after the landing; then a hook of
  the dogfood origin pushes main, and no member holds the credential (owner
  decision of 2026-12-15). C4: the orchestrator is the one new core persona, with a
  dogfood run. C5: `land` pushes only the commit that the coordinator
  names from the verdict, and refuses another tip.

Non-goals:

- [Parallel developers](45-parallel-developers.md) on one task (`B-059`, R29). The members of a
  task work in order.
- Two teams in one project at the same time. The start refuses it.
- A hard security boundary between the members. herdr has no access
  control ([baseline](10-research/10-herdr-baseline.md), section 4). The
  owner decided on 2026-12-15 to close the inherited path only (section
  5.8).
- `agent-team doctor` and `agent-team smoke` (R18, R19). They are a task of
  their own (owner decision of 2026-12-13, item 4). `start --check`
  (section 5.2) is a smaller check that runs no turn.
- The task file templates (R10, R11, R32). They belong to the templates
  task. The orchestrator uses them.
- Subagent mode (R30), the provider capability matrix (R31), and the
  access class (R13, R14).

Anti-goals:

- A hook that parses shell text (C2).
- A file in the user's Claude home (C1), for example a trust answer that
  agent-team writes into the user's Claude config, or a trust answer for a
  path that exists only during a run (owner decision of 2026-12-15).
- An orchestrator that answers a permission prompt of a member (R21).
- A broker process that looks like a boundary but that each process of the
  user can go around (baseline section 4).
- A sleep or poll loop (R22).

## 3. Work done by hand in the runs

| Work | Evidence | Removed by |
|---|---|---|
| Edit the wrappers `team.sh` and `gui.sh` with the path of each new session, and start each member with the loop of the README. | Research note, section 4 ("Wrappers"); README, "Run a team under herdr" | `start`, `hc`, `hc --print-env` (section 5.2) |
| Find a stale core after a rebuild while the app is open. | G6 | a core name for each build (section 5.2) |
| Answer the trust prompts by a click, for each member. | Run 2026-12-12 D5; G4 | the Claude config of a session, from `start` (section 5.2) |
| Watch each member for turn ends and dialogs. Two owner questions waited until the owner saw them in a pane. | Run additive-list-merge (`.agent-team/feedback/runs/2026-12-14-additive-list-merge.md` at commit `0ce57291`), owner stops (c) and (e) | `watch` (section 5.2), and the notes of `hc` to the orchestrator (section 5.3) |
| Give a member a fresh context with `/clear`, or stop for the owner before a verdict. | Run 2026-12-12 (`.agent-team/feedback/runs/2026-12-12-agent-team-gitignore.md` at commit `0ce57291`) D15; run commit-check-script (`.agent-team/feedback/runs/2026-12-14-commit-check-script.md` at commit `0ce57291`) P-8; run additive-list-merge, analysis item 2 | `restart` (section 5.2) |
| Answer the multi-tab question dialogs of the lead by keyboard. A stray text became the answer of one tab. | Run 2026-12-12 D6; run commit-check-script P-9 | one user channel (section 5.5) |
| Route each hand-off and each dialog. | Run 2026-12-12, analysis "Manual orchestration" | the orchestrator (section 5.1) |
| Restart the whole team after a persona change. | Run 2026-12-12 D8 | changes land in an improve step, after every two or three landed tasks, and the restart is between two tasks (R34, [ADR 0042](90-decisions/0042-short-improve-steps.md)) |
| Archive and clean up a task with typed steps. The probe files were lost in two runs in a row. | Run 2026-12-12 D12, D26; run additive-list-merge, top of the record | `task cleanup` (section 5.2) |
| `cd` into the task worktree for the landing push. | Run developer-report-name (`.agent-team/feedback/runs/2026-12-12-developer-report-name.md` at commit `0ce57291`), lead notes; lessons `I-61`, `I-96` | `land` (section 5.2) |
| Write the hand-off file. | Hand-off 2026-12-14 and hand-off 2026-12-15 (`.agent-team/feedback/handoffs/2026-12-14.md` and `2026-12-15.md` at commit `0ce57291`) | the orchestrator (section 5.4) |
| Run the improve step and update the lessons. | Run additive-list-merge, top of the record | the improve phase (section 5.4) |
| Push main from the dogfood origin to GitHub. | Hand-off 2026-12-14, "What landed" | stays with the owner, then a hook of the dogfood origin after two runs with the orchestrator that land with no defect (owner decision of 2026-12-15) |
| Make app spaces and label the members. | Run 2026-12-12 D2, D3; G7 | spaces (section 5.10) |

## 4. Approaches that were considered

### 4.1 Where the start lives

- **Commands of agent-team (chosen).** The rules for the environment of
  `hc` have one home with unit tests. The README loop with `jq` goes away.
  The commands read only the session folder (C1).
- A script that the build writes into the session folder. It also keeps
  C1, but it is a second home for the environment rules and is harder to
  test on each platform.
- The orchestrator starts the team. Something must start the orchestrator
  first, so this needs the command anyway.

### 4.2 How the orchestrator learns about the members

- **Notes and `watch` together (chosen).** The members are children of the
  orchestrator, so herdr notes it when a member is blocked, fails or exits
  (H7). While a stage runs, the orchestrator also waits with one `watch`
  call for each tool call (R22). `watch` returns when a member ends a turn
  after work, which no note reports: a member that stops and sends no
  message (a stalled hand-off) is found. If P16 shows that a note can
  answer an open question dialog, the team core runs with `notes = false`
  (H7), and `watch` alone serves. If P3 shows that a restarted orchestrator
  gets no notes of the old members, `watch` serves too.
- Notes alone. They miss a member that ends its turn idle with no message.
- The reports of the lead alone. They miss a member that waits on a dialog,
  which is the case of owner stop (c) of run additive-list-merge.

### 4.3 How the second path closes

- **The launch of each member points `HC_SESSION`
  to a private empty core, and removes the other `HC_*` variables (chosen,
  owner decision of 2026-12-15; built in S2a1).** The inherited path of run 2026-12-12 D1
  closes. `hc` does not fall back to the default core of the user (H11).
- A broker process that holds the core and gives the members a filtered API
  through `hc connect`. herdr checks no client (H2), so each process of the
  user can still open the core socket. It adds a process and a protocol,
  and it gives no boundary. The members also need no `hc` call: they hand
  off by `SendMessage` ([ADR 0014](90-decisions/0014-member-messages.md)).
- OS isolation for each member, for example another Unix user or a
  sandbox. It is a hard boundary for `hc` and for files, but it is new
  platform work for each OS.

### 4.4 Orchestrator and lead

- **Two members (chosen, owner decisions of 2026-12-12 D23 and
  2026-12-13).** The orchestrator owns the run, the user channel and the
  gates. The development lead owns the briefs, the findings and the review
  loop.
- The orchestrator replaces the lead. One context then holds the run and
  each fix round. In run commit-check-script, the context of the lead alone
  reached "4% until auto-compact" (P-10).

The [owner decision of 2026-12-20](#owner-decision-on-the-two-coordinators-2026-12-20)
changes this split.

### 4.5 Message routes

- **Keep `messages: {hub: development-lead}` (chosen).** The orchestrator is
  a member that the hub reaches. It gives each first task through the
  `hc run` command of `restart` (R20), and it reads the report file of a
  member that it started itself, such as the steward (section 5.4). The
  team format does not change.
- A list of hubs, so that each member reaches the orchestrator directly.
  The key is a map so that such a shape can join
  ([member messages](35-member-messages.md), section 6). Take it if the
  relay through the development lead costs time or context in the runs.

### 4.6 The landing push

- **A command (chosen).** `land` checks the tip and pushes from the
  worktree by its absolute path, so no coordinator runs `cd` for it, and a
  wrong tip is refused.
- A prompt rule, as lead rule 20 (lesson `I-96`) holds it: `cd` into
  the task worktree, push, `cd` back. It is the mistake of K7, and the
  lead made it three times in run developer-report-name.

## 5. The design

### 5.1 Roles

The owner changed this split on 2026-12-20
([owner decision](#owner-decision-on-the-two-coordinators-2026-12-20)). The
table and the sections that follow from it still show the split of 2026-12-13.

| Member | Owns | Talks to |
|---|---|---|
| `orchestrator` | The run: it starts and stops members, gives fresh contexts and stops the team. The user channel. Routing (R1, R2), gates with evidence (R3, R5), the limits on rounds and verdicts (R4), GOAL and DONE WHEN (R6 to R8), `status.md` and `log.md` (R9). The run end after the landing: `task cleanup`, the hand-off (R33), and the improve phase (R34). | The user, with `AskUserQuestion`. The development lead, with `SendMessage`. |
| `development-lead` | The "how" of the task: briefs and fix briefs, `findings.md`, the review rounds, the verdict briefs, and the landing with `land` (C5). It writes its rulings in `report-development-lead.md` (R9). | Each member, as the hub. The user only through the orchestrator. |
| Each other member | Its brief. | Its hub. Its questions for the user go to the hub, which sends them to the orchestrator. |

The orchestrator runs on opus (owner decision D23 of 2026-12-12) with high
effort (owner decision of 2026-12-15). The development lead is a lead, so it
runs on opus with medium effort
([ADR 0064](90-decisions/0064-the-lead-runs-with-medium-effort.md)). The
[measures](80-development/50-process-feedback.md#71-measures) give the tokens of each member (owner decision of 2026-12-15). The model table of
R25 gives the effort and the reason of each core persona.

The name `development-lead` says which work the member leads, next to the
orchestrator and a later `product-manager` (owner decision of 2026-12-13).
A developer, not the development lead, merges parallel parts (D21, option
b), so the development lead stays a member that does not write code.

### 5.2 Commands

Each command but `task cleanup` takes the session folder that `agent-team build` printed.

**The environment of `hc`.** The commands run `hc` with `HC_SESSION` of the
team core, `XDG_CONFIG_HOME` and `XDG_STATE_HOME` of the session, no
other `HC_*` variable of the caller (H10, P1), and no token. The live tests use the same
rule (`internal/integration/checks_test.go`). `start` passes only listed variables, and the launch of a member removes each other
one that its terminal has ([the variables of the members](20-config-generator.md#72-project-files)). One exception comes with the
orchestrator: the commands keep the `HC_TERMINAL_ID` of a member that keeps the team core, so that each member
that it starts is its child (H7, P3).

**The core name.** The name is a prefix and the session ID. The prefix is
`agent-team-` by default, and `--hc-prefix <prefix>` sets another one, for
example `at-test-` for the dogfood environment (G3). Each build gets its
own core, so a stale core of an older build is never used (H4).

**The start record.** `start` writes `run.json` in the session folder before it starts the
core: the core name. After each `hc run`, it adds the address of the terminal of that member, so the record is right when a later member fails.
An address is old when somebody starts the member again. `manifest.json` has the model and the effort of each member.
The build writes into `manifest.json` the commit of the project
checkout and whether it had changes, because R33 asks for "the build
commit that the team ran on", and the hand-off of 2026-12-14 found a build
with two untracked patches.

**Is the core running?** The commands look for a process `herdr-core serve` or
`herdr-core hold` with the config folder of the session in its environment, also through a link. They do not
ask `hc`, which starts a stopped core
([U2](10-research/40-readme-probes.md#u2-commands-that-start-a-stopped-core)). With no
`/proc`, as on macOS, `stop` cannot confirm the end of the core. When the user names the session and
`hc server stop` exits 0, `stop` prints a warning on stderr that says so, prints `stopped <core>` and the `kept`
lines, and exits 0. When `hc` does not accept the stop, `stop` exits 1
([ADR 0054](90-decisions/0054-help-and-first-steps.md)).

`agent-team start [--task <file>] [--hc-prefix <prefix>] [--app] [--check] <session>`, with a session folder:

1. Refuse when a core runs with the name or the folder of this session. Refuse `--task` for
   a team with no hub (`messages.hub`), except a team of one member.
2. Except with `--check`: refuse when the start record of another session
   of the same project names a core that is running. Refuse when a setting
   can turn the send-message hook off: `disableAllHooks` in
   `.claude/settings.json` or `.claude/settings.local.json` of the
   project, or managed settings with `allowManagedHooksOnly` or
   `disableAllHooks` (P9).
3. Make the Claude config of the session, which trusts the `trust_paths` of the build, and write the start
   record. The text of a config that is there stays, and `start` refuses one that the list below names. Run `hc server start` with the listed variables and the token, with
   `CLAUDE_CONFIG_DIR` set to that config, and with all of these in `AGENT_TEAM_MEMBER_ENV` for the launch scripts. The members log in with `CLAUDE_CODE_OAUTH_TOKEN`: refuse without it.
   Before the record, run `claude auth status` one time in each working folder, with
   the environment of the members and the token, and refuse each login but `oauth_token`. Refuse also a value of `ANTHROPIC_AUTH_TOKEN` or
   `ANTHROPIC_BASE_URL` in `env` of the project or local settings of a working folder, which that command does not show (ADR 0053). Refuse when the output has live terminals, or a process
   that is not the core of this session.

   Between the check of the login and the record, lift the old pause of
   [the judge](20-config-generator.md#the-judge-of-the-loop-guard)
   ([ADR 0062](90-decisions/0062-a-login-for-the-judge.md)). TokenEconomizer writes the file `hosts/claude/sidecall.json`
   in its state folder when a model call has no login, and then makes no more calls. `start` removes this file for each
   member with the judge, and prints `lifted the pause of the judge`. It goes by the form of the file: a regular file of
   at most 64 KiB, with a JSON object that has a number in `at`. Each other file stays, and one line on stderr has its
   path and the reason. `start` then goes on.

   `start` refuses these Claude configs of the session
   ([ADR 0060](90-decisions/0060-no-claude-in-a-member.md)). It reads the keys with their exact case, and
   takes the last one of two equal keys. Claude Code is expected to do the same, but no run checked it:

   - a `.config.json` in the same folder, whatever is in it. The build writes none. A message in the program file of
     Claude Code 2.1.358 says that MCP servers go into this older file when it is there and not empty, and else into
     `.claude.json`. The text was read on 2026-12-29, and not run;
   - a `.claude.json` or a `settings.json` that is no regular file with a JSON object, or that it cannot read;
   - a `.claude.json` that does not trust each of the `trust_paths`;
   - in `.claude.json`, an entry in `mcpServers`, at the top or in an entry of `projects`;
   - in `.claude.json`, an entry of `projects` with `hasTrustDialogAccepted` for a folder that is not in the `trust_paths`.
     `false`, `null` and no key pass;
   - in `settings.json`, an entry in `hooks` or `enabledPlugins`, also when there is no `.claude.json`. The build writes no
     `settings.json` there.

   A value of another type is refused too, because Claude Code can read it in its own way. Each other key passes, because Claude Code
   adds keys of its own. The error names the file and the key, and shows no value, because a server can hold a secret. The
   user then builds a new session, which gets a new config.
4. Start the members. In a team with an orchestrator, start only the orchestrator: it starts
   the others as its children (section 5.3), and it gets the task of `--task`. In a team with
   no orchestrator, start each member in the order of `members.json`, but the hub last, because
   it hands work to the others. The task goes to the hub, or to the only member. It goes into
   the `hc run` command of that member (R20, H5).
5. Wait until each member is ready: its status is `idle`, `working` or `done`, and in the `auto` mode its
   screen has "auto mode on", with a word end after it. A member with no task can be `working` or `done` too, because
   `start` must not fail for a member that works, whoever wrote to it. With a task, `first_message.sent` is true in the
   output of `hc run`. `hc get`
   shows this field only for a message that was not sent. Never answer a dialog (R21). A trust prompt
   comes only for a path that is not in `trust_paths` (owner decision of 2026-12-15).
   When the status is `idle` and the words are missing for 10 seconds while the last line of the screen stays the same, fail and name the
   version of `claude`: its words can be new, and nobody should wait two minutes for that.
   A member with no task must also accept a message, and `hc send` refuses one while the output of a new terminal moves.
   So its screen did not change for 1.5 seconds, or 6 seconds passed since `hc run` came back for it. A member stood
   still for up to 1.1 seconds before an animation began, and `hc send` to an idle member works from an age of 6 seconds, also while the screen moves. So a member that never settles is ready then
   ([ADR 0056](90-decisions/0056-ready-accepts-a-message.md)).
   All members must be ready in one round of looks: one that stood still can move again, or show a dialog, while `start` waits for another one.
   The limit for all members is 2 minutes: 60 times the 2 seconds after which a member was `idle` in a probe, for a slow computer.
6. If a member is not ready, print its name and its screen, and fail. Members with the same screen and the same reason share one text. The core stays, so
   that a person can answer. When the process of the core is gone, say so, name only `stop`, and call `hc` no more: its next
   call starts an empty core with the same name. Else print the command that attaches to the hub,
   or with no hub to the first member. It has the address of the terminal, because an old one can have the name too.

A change of a persona or a fragment reaches a member only with a new build and a
new `start`.

With `--check`, `start` starts each member with no task in a core of its
own, runs step 5 for each one, and stops that core. It shows that each
launch runs, that the settings and the files of the session load with no
dialog, and that each member reaches idle. It runs no turn, so it does not
show that a prompt says what it should, or that a hook script path works:
R19 asks `agent-team smoke` for that, with one cheap turn.

With a member, `agent-team stop <session> <member>` ends that member only (`hc kill`,
`hc rm`).

`stop`, `hc` and `status` also run without `<session>`. They then use the one team of the project that runs. The project is the one of
the working folder. A running team is a core, or a holder of terminals, whose `XDG_CONFIG_HOME` is `herdr/config` in a session folder of the
project. Its name plays no part. `stop` and `status` print `session: <folder>` first, and `hc` does not, because its output can go into a
program. With no such team, with more than one, or with a core whose environment cannot be read, the command does nothing and lists the
teams that it found: a guess could end the wrong team.

`start` always needs the folder, because no core tells which build to start. With none, or with an empty name, it starts nothing.
It lists the sessions of the project on stderr, and exits 2. Each line has the path as a shell word, the team, the time of the build and the mark `runs`
for a team that runs. The newest build stands last, and the usage line follows. The folders that `start` refuses stand before the sessions: one line
with the count of the sessions of an older agent-team, and a line with the reason for each other folder. With no session, the text names `agent-team build`
([ADR 0057](90-decisions/0057-start-lists-the-sessions.md)).

`agent-team stop [--keep] [<session>]`: refuse from a terminal of the core, which the chain of parents of the command shows, and
while a window of the herdr app is open on it, because the window starts the core
again (U3). Remove the link of the viewer (section 5.10). End the core of this session
with `hc server stop`. Then confirm that its processes are gone, and remove the session
folder, except with `--keep`. Never follow a link out of the folder. When it has an entry
that neither the build, the core nor the judge of a member wrote (`judge/log`, `judge/socket` and `judge/call-<random>/`
in the folder of the member), keep the whole folder and name the entry: one
command always ends the team, and no data is lost without the word of the user. The Claude config of the
session stays: it holds the transcripts, which the improve step counts. The command also ends the cores that members started with a
private name (section 5.8), after the core of the team is gone.

`agent-team hc [<session>] -- <hc arguments>`: run `hc` against the team core
with the environment above. It refuses when the core does not run, because `hc`
would start an empty one. It does not change the output of `hc`, because `attach` shows a whole window. So a token on a
screen stays there, while `start`, `stop` and `status` put `<token>` in its place. The `--` is required: without it, `agent-team hc ls` would name a session. `agent-team hc --print-env [<session>]` prints
the variables, so that a shell function or the start of the herdr app can
use them. It also unsets the token of the members, which a shell of the app does not need.

`agent-team status [<session>]`: print one line for each member with a fixed word, the time since when, and a detail, and the
screen of each member that waits, failed or ended. The words are `idle`, `working`, `done`, `blocked`, `error`, `no status`, `ended`, `gone`,
`not started` and `unknown`. A time on another day has its date. The detail `no turn yet` shows a new process: a member that somebody started again
has no brief. `status` sends nothing. The user and the lead run it.

`agent-team read <session> <member>` prints the visible screen of one member (S2b).
With both, a member that must not run `hc` can still see the team (section
5.5).

`agent-team watch <session> [--timeout <seconds>]`: one call waits until
the next event that needs attention, or until the timeout (180 seconds by
default, as `hc wait`). An event is a member that is blocked, fails or
exits, or a member that ends a turn after work. The command prints one line
for each event, with the member and its status, and the visible screen of
a blocked member. It reads `hc events` with the label `team=<team>` (H9,
P2). It never presses a key. One call is one wait (R22, H6).

`agent-team restart <session> <member> [--task <file>] [--cwd <worktree>]`:
end the process of the member if it runs. Start it again with its
arguments from `members.json` and the task in the `hc run` command (R20).
Check it as `start` step 5. A new process is a fresh context (run
2026-12-12 D15). The work folder asks no trust prompt (K4). `restart` also
starts a member that does not run.

- `--cwd` starts the member in a task worktree. The command checks that
  the folder is a git worktree below the work root. This option exists
  only if P8 shows no trust prompt for a new worktree path; if it shows
  one, the members start in the main checkout (owner decision of
  2026-12-15).
- `restart` refuses to start a fourth member that works on the task at
  once, unless `--max <n>` gives the number of the task (R23). The limit
  counts the members that the development lead briefs, not the two
  coordinators or the steward of the improve phase. The coordinators also
  run full checks at a landing, so the second sentence of R23 has its own
  mechanism (section 5.9).

`agent-team task cleanup [--apply] [--keep-branch] <task folder>`: archive a
finished task, and remove its folder, its worktrees and its branch
([configuration generator design, section 10.2](20-config-generator.md#102-agent-team-task-cleanup)).
It is built. The step S2h adds the close of the app space of the task before
the removal (section 5.10).

`agent-team land <session> <worktree> <commit>`: refuse when the head of
the worktree is not `<commit>`, or when the worktree has changes. Push
`<commit>` to main of the remote from the worktree, by its absolute path,
as a fast-forward only. The pre-push hook of the project runs, within a
time limit (lesson `I-96`). Then fast-forward the main checkout when
it is on main and has no changes, and say so when it is not. The
development lead lands a task with it; the orchestrator lands the hand-off
and the improve commit with it.

`agent-team task check <session> <task id>` prints three checks for a gate. It is
the same command as `agent-team task check` of the templates task,
which checks the task files against the templates
([configuration generator design, section 10.1](20-config-generator.md#101-agent-team-task-check),
[ADR 0037](90-decisions/0037-task-file-templates.md)). The orchestrator task
adds this form, which finds the folder from the session and the task ID, and
updates this section. The three checks of the gate are:

- R6: each brief holds the GOAL and DONE WHEN text of the task brief, byte
  for byte.
- The removed lines: each line that the commits of the task branch remove
  or rewrite, when it names an owner decision ID of `status.md`, holds the
  words "owner decision", or is in the Decision section of an ADR. The
  review gate needs an entry of the fix report for each listed line. This
  is the check that found V5-1 and two more removed texts in run
  developer-report-name (lesson `I-62`).
- The rounds: the count of review rounds and verdicts of each member, from
  the field `ROUND` of each brief file ("Fix round", "Review round",
  "Verdict"; the title of a brief from before the templates) and the verdict
  files (R4).

### 5.3 A run

1. The owner runs `agent-team build`, then `agent-team start` with a task
   file. The task file names the hand-off (`handoff.md`) and the queue item
   of each lane, or holds a new request with GOAL and DONE WHEN (R6).
2. The orchestrator reads the task file and the hand-off only. It asks
   the user for each missing part (R6 to R8), writes the task brief and
   `status.md` (R9), and passes the requirements gate (R3).
3. The orchestrator starts the development lead with `restart`, with the
   first brief as its task. The development lead writes the briefs. For the
   first brief of a member, and for each fresh verdict, it asks the
   orchestrator to start the member with `restart` and the brief as its
   task (R20). Later rounds go to a running member by message (ADR 0014).
   The members that the orchestrator starts are its children (section
   5.2), and they run with `--outlive-parent` (P3), so that a restart of
   the orchestrator keeps them.
4. While a stage runs, the orchestrator waits with one `watch` call for
   each tool call (R22). A herdr note (H7) or a message also starts its
   next turn (P6).
5. Each member reports to the development lead by message. The development
   lead tells the orchestrator when a stage ends. The orchestrator runs
   `task check`, checks one claim of the report against the source (R5),
   passes the gate with its evidence in `status.md` (R3), and copies the
   rulings into `log.md` (R9).
6. A question for the user goes from a member to the development lead, to
   the orchestrator and to the user. The answer goes back the same way.
7. For a blocked member, the orchestrator reads its screen with
   `agent-team read` and tells the user which pane waits (R21).
8. The orchestrator stops at the limits of R4, with the counts of
   `task check`, and asks the user. The limits on review rounds of the core
   team are the `limits` of the protocol `review-round`
   ([configuration generator design, section
   7.9](20-config-generator.md#79-protocols)).
9. The development lead lands the tip that the verdict names, with `land`
   (C5). The run end follows (section 5.4).

### 5.4 The run end and the improve phase

The owner decided on 2026-12-15 that the improve step runs as the last
phase of the team that ends: after the hand-off, no new task starts, and
the team stops after the improve phase.

Changed by ADR 0042: the improve step runs after every two or three landed
tasks, and not one time for each run
([process feedback](80-development/50-process-feedback.md#61-when-it-runs),
section 6.1; [ADR 0042](90-decisions/0042-short-improve-steps.md)). Steps 3 to 7
are the improve step. When a step is due at the end of a run, it runs there, as
the list says. When it is due earlier, it runs between two tasks, and the
hand-off, step 8 and step 9 wait for the end of the run. After a step that
changes a prompt, the team starts again from the new build, also between two
tasks.

1. After the landing, the orchestrator writes its last entries in
   `status.md` and `log.md`. Then it runs `task cleanup`.
   The cleanup is the last step that reads the task folder.
2. The orchestrator adds a detached worktree of main at
   `improve/<date>/main` of the work root, by its absolute path. It writes
   [`handoff.md`](80-development/50-process-feedback.md#10-the-hand-off)
   there, commits it with
   `git -C <worktree>`, and lands it with `land` (section 5.2, R33). It is
   the last commit of the run. Steps 7 and 8 commit in the same worktree,
   after they move it to the new main with `git -C`. The orchestrator
   removes the worktree with `git worktree remove` before step 9.
3. The orchestrator stops the members that still run (`stop` with a
   member), except itself. It writes the state of the improve phase in
   `improve/<date>/status.md` of the work root, outside the task folder, so
   that a fresh orchestrator can resume it.
4. It starts the process steward with `restart` and the improve brief. The
   steward updates the lesson files, writes at most 5 proposals in a
   worktree and its report file, and ends its turn. The
   orchestrator learns of the end from `watch`, and reads the report file
   (section 4.5).
5. The orchestrator asks the owner one batch question (R34). It starts the
   steward again with the decisions as its task. The steward makes the
   approved changes as one commit, and ends its turn.
6. The orchestrator checks the commit, not the steward. It first checks the
   paths of the diff (item 1 of the light check of the
   [process feedback design](80-development/50-process-feedback.md),
   section 9), and runs no command of the branch before that. Then it runs
   the copy of `scripts/check-commit.sh` of the remote main on the commit,
   so that the author of the commit cannot change the script that checks
   it.
7. The orchestrator lands the commit with `land`, which also updates the
   main checkout. It builds a session from main and runs
   `agent-team start --check` on it. When the check fails, it reverts the
   commit with a second commit, lands that, and tells the owner.
8. The orchestrator adds one line to `handoff.md` with the
   result of the improve step: the commit that landed, or why none did. The
   result is known only after step 7, so the line is a commit of its own,
   and the orchestrator lands it alone with `land`. The next team reads the
   line.
9. The orchestrator runs `agent-team stop` as its last call (P14).

### 5.5 One user channel

- The build knows `AskUserQuestion`. Each core persona except the
  orchestrator denies it (K8, P12). A deny rule binds in the `auto` mode
  (K1).
- The owner answers only in the pane of the orchestrator. No one relays a
  dialog. Whether a herdr note or a message that arrives while a dialog is
  open becomes an answer is P16 (section 4.2).
- The orchestrator asks for decisions, not for permission to follow the
  rules (R24). It writes each answer in the owner decisions of `status.md`
  before it acts on it.
- The orchestrator does not run `hc`. It uses `agent-team status` (built in S2a1), `read`,
  `watch`, `restart` and `stop`. A rule of the
  [guard](20-config-generator.md#the-guard-and-the-member-boundary) refuses `hc` and `agent-team hc`,
  but a script passes it, so the prompt rule "never type into a
  member" (R21) stays next to them.

### 5.6 Task files

- `status.md`: only the orchestrator writes it (R9). It holds the stage,
  the running members, each passed gate with its evidence, the count of
  open findings, the STOP AT points, and the owner decisions with an ID and
  a reason each (lesson `I-31`). A fresh orchestrator resumes from
  it.
- `log.md`: only the orchestrator writes it. It is append-only, and holds
  the dated decisions with their author and the order of landing.
- Each member except the orchestrator has native `Edit` deny rules for
  `status.md` and `log.md` of each task folder, with a glob for the task
  folder, whose name exists only at run time (K1, P18). They are a guard
  for the plain form: they stop the file tools and a redirection or `tee`
  to the file, not a `Bash` command that writes the file itself, such as
  `cp` or `sed -i` (K10). The design of the deny rules is in
  [ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md). So the
  prompt rule "only the orchestrator writes `status.md` and `log.md`" stays
  next to them.
- `report-development-lead.md`: the rulings of the development lead, as
  `Ruling: what — why — cost if wrong`.
- Each other task file keeps its member name (ADR 0012, R12).
- The improve phase keeps its state in `improve/<date>/status.md` of the
  work root (section 5.4).

### 5.7 The hand-off and the queue

- [Section 10 of the process feedback
  design](80-development/50-process-feedback.md#10-the-hand-off) says what
  the hand-off holds. Each field has a source that a command gives: the
  landed commits from `git log` of the landed range, the
  build commit from `manifest.json`, the open queue from the last
  hand-off, and the decisions that wait from `status.md`.
- The next team reads the task file of `start`, which names the hand-off
  and the queue item of each lane, which the user picked. The orchestrator reads
  them and the docs that they name, not the archive of the old run, so the
  context is new (R33). With no item picked, it asks the user, with the
  queue as the options.
- The queue is in the order of the owner. The orchestrator never changes
  it. A request that the user makes during a run goes to the end of the
  queue with its date. At the hand-off, the orchestrator asks the user once
  where each new item goes.
- Each queue item is an ID: a lesson, a backlog item with its ID
  `B-<number>`, or a step name of the roadmap. The queue holds no new work (R33).

### 5.8 The second path

The owner decided on 2026-12-15 to cut the inherited path, to add the
refusals of `start`, and to run no broker process.

- The launch of each member sets `HC_SESSION` to a private name of its own and removes each other variable of herdr, such as
  `HC_TERMINAL_SOCKET`, `HC_TERMINAL_ID`, `HC_SCOPE` and `HC_SOCKET` (H14, P5, P15). `hc` in such a member reaches an empty core or none, never the team
  core and never the default core of the user (H11). The guard refuses a direct call of `hc` and of the commands that control the team or can start `claude`, and a
  change of an `HC_*` variable ([the guard](20-config-generator.md#the-guard-and-the-member-boundary)). Built in S2a1.
- With the orchestrator, a persona setting names the member that keeps the team core. The build refuses `HC_*` in a persona `env`.
- A script of a member that sets `HC_SESSION` to the name of the team core on purpose
  still reaches it (H2). This design closes the inherited path, not a
  deliberate one.
- `start` refuses a project that turns the hook off and a second running
  team (section 5.2, step 2). A member that writes `disableAllHooks` into a
  settings file during a run stays an open limit
  ([member messages](35-member-messages.md), section 7).

### 5.9 Heavy checks one at a time

R23 says to run heavy builds and full test runs one at a time. In this
repository, the pre-push hook and `scripts/check-commit.sh` take one lock
(`flock` on a file in the git common folder), so two full test runs cannot
overlap, also when the coordinators land. The lock is a rule of this
project's scripts (C3). The core states the rule in the prompts of the
coordinators.

### 5.10 Spaces in the herdr app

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
are in ADR 0053. Each task gets one space on its worktree, on the machine of its team (S2h), with no
member in it, so that its Changes panel shows the work of the task.
`task cleanup` closes the task space before it removes the worktree, because
the close of a space ends its terminals (run 2026-12-12 D3).

## 6. Answers to the questions of the design review

These are the five questions of section 13 of the
[orchestration requirements](80-development/plans/2026-12-13-orchestration-requirements.md).

### 6.1 More foolproof members

Each repeated mistake gets a mechanism. A deny rule that lists forbidden
forms is "a guard for the plain form": it stops the form that happened, but
R17 says that a list of bad forms always misses one, and K1 and C2 rule out
the allow form with native rules. So each such guard keeps its prompt rule.

| ID | Mistake | Evidence | Mechanism | Step |
|---|---|---|---|---|
| M1 | A `cd` in the same batch as its check; a shell reset after a `cd` outside the working folders. | Three members in run additive-list-merge (analysis item 4); the lead three times in run developer-report-name; K7 | For the members that write or review: they start in the task worktree (`restart --cwd`), if P8 shows no trust prompt; a reset then lands in the right folder. The [guard](20-config-generator.md#the-guard-and-the-member-boundary) refuses git in a folder that the member may not use, with one allowed git form (R17). For the coordinators: `land` pushes by absolute path, and the orchestrator commits with `git -C <worktree>` in the run-end worktree (section 5.4, step 2), so it needs no `cd`. The `cd` rules of the core git workflow hold until then. | S2b; S2a2; S2g for the hook |
| M2 | Cleanup with relative paths; a `rmdir` of the shell folder; probe files lost in the archive. | Run 2026-12-12 D12, D26; run additive-list-merge, top | `task cleanup` copies the whole folder, compares it, and then removes it. The [guard](20-config-generator.md#the-guard-and-the-member-boundary) refuses the destructive commands of its table on a path that can be wrong for each member, with the prompt rule kept. | S2a2; S2g |
| M2b | A probe emptied `node_modules` of a task worktree through a link from its copy. | Run commit-check-script P-12; lesson `I-49` | No mechanism: `npm ci` is not a destructive command. The rule stays text (`I-89`, with `I-49` merged into it). | — |
| M3 | No stop on a wrong check output: light checks passed a failing `make test`; an improve commit reached the dogfood origin with a failing test (`0ce57291`). | Run developer-report-name, lead notes; `improve-candidates.md` item 6 of the dogfood environment | Each check is a script that exits non-zero: the copy of `scripts/check-commit.sh` of the remote main, the pre-push hook that `land` runs, and the tested note that the dogfood origin requires. The orchestrator runs the improve check, not the author. | S2a2; S2e |
| M4 | A fix removes an owner decision. | Run developer-report-name V5-1; lesson `I-62` | `task check`: the byte check of R6 and the list of removed lines that hold a decision, which the review gate must account for. | S2c2 for the removed lines; S2c3 for R6 |
| M5 | Two rules conflict; a trial rule against an owner decision; a retired rule still in a prompt. | Lessons `I-63`, `I-67`; run additive-list-merge, `log.md:155-156` (lead rule 8 against R34); `lead-trial.yaml` rules 8 and 13 still name the `-process` task | A test: each lesson that a file of `.agent-team/` outside `feedback/` names is in `trial`, `adopted` or `core candidate` ([process feedback](80-development/50-process-feedback.md#8-the-lesson-files)). The one-home test of the tool lists ([ADR 0017](90-decisions/0017-additive-tool-lists.md), `0ce57291`). The first improve batch removes the `-process` text. A conflict between two prompt rules has no test; the owner batch shows each changed rule with the whole member prompt from `agent-team explain`. | before S2 |
| M6 | A heredoc in `Bash`; `go clean -cache -modcache` ran from one. | Run commit-check-script; lessons `I-77`, `I-82` | A guard for the plain form of `go clean`, with two probes (lesson `I-82`). The [guard](20-config-generator.md#the-guard-and-the-member-boundary) refuses each heredoc; a deny rule cannot match a redirection (K3) and does not see a heredoc to a shell (K11). | first improve batch; S2g |
| M7 | A member asks the user directly; dialogs in member panes. | Run 2026-12-12 D6, D23; backlog item on `AskUserQuestion` | `AskUserQuestion` denied for each member except the orchestrator. | S2c2 |
| M8 | A fresh verdict by `/clear`, or a stop for the owner. | Run 2026-12-12 D15; run commit-check-script P-8; run additive-list-merge, analysis item 2 | `restart`. | S2b |
| M9 | A missed relay; a member that stops with no message. | Run additive-list-merge, owner stops (c) and (e) | `watch` for each member that ends a turn, and the notes of herdr to the orchestrator. | S2b; S2c2 |
| M10 | A stale core; a rebuild that does not reach the members. | G6; run 2026-12-12 D8 | A core for each build; `stop` checks that the core is down. | S2a1 |
| M11 | The context of the lead fills up; one session runs for days. | Run commit-check-script P-10; R33 "Why" | At most one task in each of two lanes (R33); resume from `status.md` (R9). | S2c2; S2d |
| M12 | A member types into another member through `hc`. | Run 2026-12-12 D1 | The launch cuts the inherited `hc` path, and the guard refuses a direct call. | S2a1 |

### 6.2 A leaner process workflow

The process work shrinks in six ways:

1. No `-process` task (R34). The task `2026-12-12-developer-report-name-process`
   took 22 fix rounds and 7 verdicts; that path no longer exists.
2. Process text gets no review rounds. The owner decides the exact text in
   one batch, and the check is mechanical (section 5.4, steps 6 and 7).
3. No member acts on a process note outside an improve step. Notes go into the
   reports, and the next improve step reads them.
4. Lead rules retire when their mechanism lands: rule 5 (`restart`),
   rule 8 (`task cleanup` is built, and the check of the process notes is left), rule 13 and rule 19 (the improve
   check of the orchestrator), rule 14 (`status.md`), the build commit of
   rule 16 (the manifest), and rule 20 (`land`). Four
   trials of the steward task have no path under R34, and retire in the
   first batch: `I-17`, `I-22`, `I-24` and `I-28`. `I-14` continues,
   because the steward makes the one improve commit. The parts of `I-7` and
   `I-25` for the steward are replaced by the improve check.
5. The owner batch is bounded, and the lessons stay short. [Section 8.3 of
   the process feedback
   design](80-development/50-process-feedback.md#83-the-batch-of-the-owner)
   has the limits, the ranking and the retirement rules. The owner decided the
   dispositions of the rows of 2026-12-15 in one batch; each lesson file
   holds its `Status` and `Decided`.

### 6.3 Trials and small vertical slices

- **When a trial starts.** In the improve step in which the owner approves it.
  It counts from the first build that has its text (R34, item 4). A trial is
  project text or a native rule in `.agent-team/`, so the improve commit
  carries it. No delivery step carries a trial.
- **When a trial needs code.** It becomes a backlog item and a `planned`
  lesson, and the delivery step that names the item carries it (section
  7). Its project text, if any, runs as a trial until then.
- **How runs count.** Small vertical slices give more runs, so a trial
  reaches the two runs of a backport sooner. [Process
  feedback](80-development/50-process-feedback.md#82-backports) says which
  runs count, and what happens to a trial that no run uses: it is adopted or
  retired.
- **How its text is reviewed.** The owner decides the exact text in the
  batch, and the improve check runs (section 5.4). The full cycle of a
  design update, an ADR, review rounds and a verdict runs once, at the
  backport (process feedback design, section 8.2).
- **No Go code in an improve step.** The tool-list test
  `TestPersonaListsAddToTheLower` pins the counts of the project layer
  (`internal/resolve/toollists_test.go:611`), so a deny rule of an improve
  step needs a Go change, as `0ce57291` did. The owner decided on 2026-12-15
  that the test keeps the one-home check for the project files but pins
  counts only for the core files. A small change before S2 carries it,
  with the lesson reference test of M5 (done on 2026-12-15, with
  the pin of the tool-list counts of the core only).

The six trials that the owner approved on 2026-12-14, and the retirements
of section 6.2, landed before any delivery step. The lesson files hold
them, with their rules and measures.

### 6.4 The hand-off (R33)

[Section 10 of the process feedback
design](80-development/50-process-feedback.md#10-the-hand-off) says what the
hand-off holds. Open work:

- The orchestrator writes it, after the landing and after `task cleanup`
  (section 5.4). Until the orchestrator exists, the lead gives
  its text.
- The task file of `start` names it and the queue item of each lane (section 5.7).
- Queue items are IDs. The hand-offs up to the first one that the
  orchestrator writes may name a step of the roadmap, such as `S2a1`. The
  backlog IDs exist (`B-<number>`, from the governance task of lessons and
  backlog).

### 6.5 The improve step (R34)

[Sections 6 and 8.3 of the process feedback
design](80-development/50-process-feedback.md#6-the-process-steward)
have the job of the steward, the batch of the owner and the retirement rules.
Open work of the orchestrator:

- It runs the step after every two or three landed tasks
  ([ADR 0042](90-decisions/0042-short-improve-steps.md)), with a fresh
  process steward and one brief (section 5.4).
  The inputs are the archives of these tasks, the hand-off, the measures of the
  process feedback design
  ([section 7.1](80-development/50-process-feedback.md#71-measures)), the
  tokens of each member (P17) and, when it exists, the log of refusals (R16).
- It asks the owner one question, bounded as section 8.3 of the process
  feedback design says.
- It checks the changes itself, not the steward: the paths first, then the
  copy of `scripts/check-commit.sh` of the remote main, then `land`, a build
  from main and `start --check` (section 5.4, steps 6 and 7).
  `scripts/check-commit.sh` runs `CI=1 make test`, which catches the failure
  of `0ce57291`. `start --check` shows that each member loads with no dialog.
  It does not test a prompt change, which waits for `agent-team smoke` (R19).

## 7. Delivery order

Each step is useful alone. Section 7.12 names the probes that must run
before a step is planned.

The owner set this order. Items 1, 2 and 7 come from the hand-off after the
second dogfood run on 2026-12-15
(`.agent-team/feedback/handoffs/2026-12-15-review-rules-backport.md` at
commit `0ce57291`, "Open queue"). The owner decided on 2026-12-16 that the
backport of the trial rules into the core library runs in groups, each with
its own review and merge, before S2a1: G1 to G4.

1. The improve step of the second dogfood run (R34).
2. A docs run, in three parts: generality as a principle of the core (done:
   [ADR 0019](90-decisions/0019-general-core.md)); the reply to a member by
   its session name, and the check of the text that agent-team writes into a
   prompt (done:
   [ADR 0020](90-decisions/0020-replies-and-general-core.md)); the starting
   instructions of the README and the docs of the split-development
   decisions (done: the starting instructions of the [README](../README.md)
   and [Parallel developers](45-parallel-developers.md)).
3. The task of the lesson files
   ([ADR 0031](90-decisions/0031-lesson-files-for-process-feedback.md)),
   which replaces the event log that the owner decided on 2026-12-15.
4. G1, the general operating rules and git workflow
   ([ADR 0033](90-decisions/0033-operating-and-git-rules-in-core.md)).
5. G2, the Claude persona and the auto permission mode, in the two tasks G2a
   and G2b (owner decision of 2026-12-16; done:
   [ADR 0034](90-decisions/0034-claude-code-rules-in-the-claude-persona.md)
   and [ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md)).
6. G3, the names of the task files and the start of a task (owner decision
   of 2026-12-16; done:
   [ADR 0036](90-decisions/0036-round-files-and-start-of-a-task.md)).
7. The templates task (R10, R11, R32), which also takes the developer
   definition of done (`I-4`); done:
   [ADR 0037](90-decisions/0037-task-file-templates.md).
8. The protocols task; done:
   [ADR 0039](90-decisions/0039-protocols-between-members.md).
9. The task of the `test-driven-development` skill of the developer; done:
   [ADR 0040](90-decisions/0040-superpowers-skills-and-test-first.md).
10. G4, the review and lead rules, moved as protocols, in two tasks. The merge
    gate is done: the `adversarial-reviewer` member of the core default team, the
    verdict, the findings register and the rule for P2 findings
    ([ADR 0049](90-decisions/0049-merge-gate-in-core.md)). The other lead rules and the
    checks of the task files are done
    ([ADR 0050](90-decisions/0050-lead-files-and-task-design.md)).
11. S2a1 and the other steps of this section, in their order.

The templates task ran with one developer. It no longer carried the
parallel-developer trial, which stays after the orchestrator (S3, section
9.1). Its scope grew by two parts: the brief field "Dependents", and the
merged prompts before and after each backport. It is done before S2c2, so
the prerequisite of section 7.6 holds when S2c2 starts.

G1 and G2 move the general rules of the project patch of
`core:personas/claude` (`.agent-team/personas/claude.yaml`) into the core.
G1 moved `cd` in its own call and no plain `cd` in a compound command
(`I-15`, `I-94`), live facts (`I-91`) and commit messages without process
words (`I-86`)
([ADR 0033](90-decisions/0033-operating-and-git-rules-in-core.md)). G2a
moved file writes with the Write or Edit tool (`I-77`) and the Claude Code
sentences of the git workflow
([ADR 0034](90-decisions/0034-claude-code-rules-in-the-claude-persona.md)).
G2b moved the core persona `claude` to the auto permission mode, with the
core deny rules as a guard for each boundary that a pattern can name
([ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md)). The deny
rules for `go clean` (`I-82`) and `/simplify` (`I-95`) stay in this
repository.

### 7.1 Before S2

- Goal: improve steps touch no Go code, and a retired rule cannot stay in a
  prompt.
- Ships: the test change of section 6.3 and the lesson reference test of M5.
- Removes: a Go change in each improve commit with a tool rule (owner
  decision of 2026-12-15).
- Checks: the tool-list test passes when a project persona adds a deny rule.
  The reference test reads each lesson ID in the files of `.agent-team/`
  outside `feedback/`, and the `Status` of its
  [lesson file](80-development/50-process-feedback.md#8-the-lesson-files).
  It fails for a persona file that names a lesson that is not live, and when
  it read no reference.

### 7.2 S2a1: start and stop

- Goal: one command starts a team from its session folder, and one command
  stops it.
- Ships: `start` (with `--task` and `--hc-prefix`, without the refusals of
  step 2 and `--check`), `stop` of the whole team, `hc`
  with `--print-env`, `status`; the listed variables, without the exception for a
  caller inside the team core; the core name; the start record; the private herdr name of each
  member (section 5.8); the three rules of the
  [guard](20-config-generator.md#the-guard-and-the-member-boundary) on secrets, the git config and herdr. The user guide
  has these commands in [Run a team](07-user-guide.md#run-a-team). The step has three
  landings: the four commands, then the removal of the session folder, then the
  viewer of section 5.10 and the hold.
- Removes: the edits of `team.sh` and `gui.sh` for each session, the member
  loop of the README, the stale core (G6), the team space and the labels
  by hand (D2, G7), and the trust prompts (D5). A member that is blocked at the start is named with its screen,
  not found by a look at each pane (G4).
- Checks: unit tests of the environment (the core and `claude` get only the listed variables,
  and `HC_SESSION` and the XDG folders are set) and of the
  core name. Live tests: each member of a fixture session is idle after
  `start`; with `--task`, `first_message.sent` is true in the output of `hc run`; after `stop`, the
  core is down; a second build starts a second core and does not touch the
  first; a trust prompt for a path in `trust_paths` does not come; a member
  that waits on a trust prompt for a path outside `trust_paths` makes
  `start` fail with its name and screen, with the prompt still open
  (P4a). Live tests of the other three parts of the widening below: the
  core that `start` makes has the Claude config of the session, and
  `start` prints its path (part 1); in the window of the viewer, the
  team space has each member with the label `herdr.space` and the tab
  `work` on the work folder, and a member has the `PATH`
  of the caller (part 3); `start` returns only when each member
  is ready (auto mode on), and a member that stops at a dialog makes it
  fail with its name and screen (part 4). The next dogfood run starts with
  `agent-team start --hc-prefix at-test-`.
- R-IDs: R20, R22; R33 (the first brief by `--task`). Items: `B-195`,
  `B-055` (part (1) of the member lifecycle).
- Probes: P1, P11, P4a, P4b, P10 (for part 3).
- Widened on 2026-12-21 (`B-195`, owner decision S2a1-W), after what failed
  at the restart of the team that day. `start` also does four things:
  1. It passes the agent environment of the caller into the herdr core
     explicitly, at least `CLAUDE_CONFIG_DIR`, and later the variables of
     other providers, and prints it. On 2026-12-21 the core started without
     `CLAUDE_CONFIG_DIR`, so each member read `~/.claude.json` and stopped at
     "Trust this folder?". Replaced on 2026-12-24 (SS-12): see
     [ADR 0053](90-decisions/0053-start-and-stop.md).
  2. It answers the trust prompt for the `trust_paths` of the build (section
     5.2, step 5 of `start`). This moves into S2a1 from S2b, because a team of
     a new project meets the trust prompt at each new clone. Replaced on
     2026-12-24 (SS-12): see [ADR 0053](90-decisions/0053-start-and-stop.md).
  3. It makes the GUI space in the window of the viewer, gives each member the
     label `herdr.space`, opens the `work` tab on the work folder (section 5.10),
     and gives the members the `PATH` of the caller (SS-4).
  4. It waits until each member shows that it is ready (auto mode on), and
     names each member that stops at a dialog, with its screen.
- Leaves: the member commands, the refusals, the
  orchestrator.

### 7.3 S2a2: task commands

The owner decided on 2026-12-15 that the commands for the archive and the
cleanup ship as a step of their own, next to S2a1. The owner made one command
of the two on 2026-12-23. `land` joins it, because it also
needs no `hc` and no probe, and it removes the `cd` of both coordinators
(M1).

- Goal: no member types a landing step.
- Ships: `land`. Until the orchestrator exists, the lead runs it; lead rule 20
  then retires. The cleanup part of this step is built
  ([ADR 0052](90-decisions/0052-task-cleanup-command.md)).
- Removes: the `cd` of the landing push (`I-61`, `I-96`).
- Checks: `land` refuses a head that is not the named commit and a worktree
  with changes, and pushes only as a fast-forward.
- R-IDs: C5. Items: `B-197`.
- Probes: none. It can be planned before S2a1.
- Leaves: the closing of an app space (S2h).

### 7.4 S2b: member commands

- Goal: a person learns of each dialog and each silent turn end at once,
  and a member gets a fresh context, or starts in its task worktree, with
  one command.
- Ships: `watch`, `restart` (with `--cwd` if P8 allows it, and the R23
  count), `stop` of one member, `read`, and `start --check`. The Claude
  config of a session and `status` are in S2a1 (section 7.2). The
  owner decided on 2026-12-15 that the worktree start moves here from
  S2g.
- Removes: the watch loop of the outside session (`improve-candidates.md`
  item 5), `/clear` and the owner stop before a verdict (`I-76`, `I-92`),
  and the `cd` mistakes of the members that start in the worktree (M1).
- Checks: live tests: after `restart`, the member is a new process with
  `first_message.sent` true in the output of `hc run`; `watch` returns the blocked member and its
  screen, returns a member that went idle after work, and returns a
  timeout when nothing happens; `watch` presses no key; `restart --cwd`
  refuses a folder that is not a worktree below the work root. In the next dogfood run, the
  owner answers no question in a pane that `watch` did not report.
- R-IDs: R20, R21, R22, R23. Items: `B-040`, `B-196`, and the guard of
  the folder of each git command (ADR 0044) for the members that start in
  the worktree.
- Probes: P2, P8.
- Leaves: the orchestrator.

### 7.5 S2c1: the rename

- Goal: the core names the development lead, and the build knows
  `AskUserQuestion`, with no other change of behavior.
- Ships: the rename of `lead` to `development-lead` (the persona file, the
  `patches` references, the team files, the prompts and fragments, the
  docs, the goldens, the live tests and a release note);
  `AskUserQuestion` in the known tools, so that a project persona such as
  the steward can deny it; the project patches of `lead` move to
  `development-lead`.
- Why the rename is here: the orchestrator steps that follow change the
  persona, the prompts and the team entry of the lead. The rename first
  keeps those diffs small, and a rename in a later step would change the
  same files twice.
- Removes: nothing of the owner's work; it opens the way for S2c2.
- Checks: build tests: a project patch of `core:personas/lead` fails with
  an error that names `development-lead`; a persona that denies
  `AskUserQuestion` builds.
- R-IDs: items `B-052` and `B-072` (the tool list part).
- Probes: none.
- Leaves: the orchestrator.

### 7.6 S2c2: the orchestrator and one user channel

- Goal: the owner talks to one member, and the run is coordinated without
  the outside session.
- Ships: the core persona `orchestrator` and the core team `default` with
  it; `AskUserQuestion` denied for each member except the orchestrator;
  `start` starts only the orchestrator, which starts the others as its
  children (the exception of the environment rule); `status.md` and
  `log.md` with the `Edit` deny rules of section 5.6; the gates and the
  limits (R3 to R5); `task check` with the removed lines and the rounds;
  the deny rules of section 5.5; the model
  table of R25; and, in this repository, the lock of section 5.9.
- Prerequisites: the templates task (R10, R11, R32), and the round file
  names in the core work folder fragment (done in group G3,
  [ADR 0036](90-decisions/0036-round-files-and-start-of-a-task.md)).
- Removes: the relay of questions and dialogs (D6, P-9), and the outside
  session as the router of the run.
- Checks: build tests: each member except the orchestrator denies
  `AskUserQuestion` and has the `Edit` deny rules for `status.md` and
  `log.md`. `task check` tests on fixture task folders: a removed line
  with an owner decision is listed, and the rounds are counted by the
  field `ROUND`.
  Dogfood run: the owner answers only in the pane of the orchestrator;
  `status.md` has evidence for each gate (R3 check); an orchestrator that
  is stopped in the middle of the task and started again with only the
  task folder continues at the right stage (R9 check); a reviewer that
  always finds a defect stops the task after 3 scoped rounds with a
  question to the user (R4 check); a report with no evidence goes back
  (R5 check).
- R-IDs: R3, R4, R5, R9, R20 to R25. Items: `B-051`
  (with the summary tab of `I-88`), `B-072`, `B-198`.
- Probes: P3, P6, P12, P16, P18.
- Leaves: the routing table, R6 to R8 and the R6 check of `task check`.

### 7.7 S2c3: routing and the goal of the user

- Goal: the orchestrator picks the members in a way that the user can
  predict, and keeps the words of the user.
- Ships: the routing table with its light path (R1, R2); the parts GOAL,
  DONE WHEN, `Use:`, `Skip:`, `Only:` and STOP AT (R6 to R8); the R6
  check of `task check` (section 5.2).
- Removes: briefs that drift from the words of the user, and the full
  review cycle for a trivial change.
- Checks: `task check` tests on fixture task folders: a brief with a
  changed GOAL or DONE WHEN fails. The checks of R1, R2, R6, R7 and R8 in
  dogfood runs. The check of
  R8 that a prompt gives no persona more access than its class waits for
  R13.
- R-IDs: R1, R2, R6, R7, R8. Item: `B-073`.
- Probes: none.
- Leaves: R13 and R14.

### 7.8 S2d: the hand-off

- Goal: the run ends with a hand-off on main, written by the orchestrator.
- Ships: the commit of `handoff.md` ([process
  feedback](80-development/50-process-feedback.md#10-the-hand-off)) by the
  orchestrator with `land`; the orchestrator runs `task cleanup` after its
  last write (section 5.4); the project commit in `manifest.json`. The stable
  backlog IDs `B-<number>` exist, so this step adds none.
- Removes: the hand-off by the outside session.
- Checks: dogfood run: main has `handoff.md` with each of its fields as the
  last commit of the run (R33 check); its build commit is the one of the
  manifest; its queue names only IDs.
- R-IDs: R33. Items: `B-199`.
- Probes: P14.
- Leaves: the improve phase.

### 7.9 S2e: the improve phase

This is not a delivery step. The improve phase is a project trial, which
an improve commit carries after S2c2 and S2d, as each trial (section 6.3).
It gets an ADR at its backport, not before. The updates of the
[process feedback design](80-development/50-process-feedback.md)
(sections 6, 9 and 11) also wait for the backport: the path check of an
improve commit allows only Markdown and YAML of `.agent-team/` and the
backlog page.

- Content: a patch of the orchestrator in `.agent-team/` for the phase of
  section 5.4; the improve brief of the steward, which asks for the
  tokens in its report
  ([section 7.1](80-development/50-process-feedback.md#71-measures)); and a
  rewrite of
  `process-steward.yaml` for the orchestrator.
- Removes: the improve step that the lead starts and brings to the user.
- Checks: the check of R34 in a dogfood cycle.
- R-IDs: R34. Lessons: `I-14`, and the parts of `I-7` and `I-25` for
  the steward.

### 7.10 S2f: close the second path

- Goal: only the orchestrator reaches the team core, and no start runs with
  the hook off.
- Ships: the persona setting for the team core, and the refusals of `start`
  step 2. The private name of section 5.8 is in S2a1.
- Removes: no owner work. It removes the risk of D1 and of the backlog items
  on `disableAllHooks`, managed settings and two teams.
- Checks: live tests: `start` refuses each setting with an error that names
  the file; a second team in the same project is refused; `start --check`
  still runs next to a running team.
- R-IDs: C1, C2. Items: `B-053`, `B-054`
  (in part), `B-078`, `B-080`.
- Probes: P5, P9, P15.
- Leaves: a deliberate bypass.

### 7.11 S2g and S2h

**S2g: hooks that fail closed, and guards for the plain form.** The owner
decision of 2026-12-15 (question 7) kept two targets for its rows, "S2
follow-up" and "Team workflow follow-up". Since the sort of 2026-12-21 the
guard rows have the target `shellwarden`. The worktree start moved to S2b.

- Goal: a guard that fails says so, and the plain forms of the destructive
  mistakes cannot run.
- Ships: the [guard and the member boundary](20-config-generator.md#the-guard-and-the-member-boundary)
  ([ADR 0044](90-decisions/0044-guard-hook-and-member-boundary.md)): the
  wrapper of R15, the refusal log of R16 in `state/`, the guards of M2 and M6
  with their prompt rules, and the git folder hook of `I-20`. The owner
  brought this step forward on 2026-12-20 and added the member boundary.
- Checks: the checks of R15 and R16; a live test for each deny rule, with
  one form that must be refused and one that must run (lesson
  `I-91`).
- R-IDs: R15, R16, R17. Lessons: `I-20`, `I-21`, `I-77`, `I-82`.
- Probes: P7, P13.

**S2h: the task spaces in the herdr app.**

- Goal: the work of each task shows in the app with no setup by hand. The
  team space is part 3 of the widening of S2a1 (section 7.2).
- Ships: the task spaces of section 5.10, on the machine of the team in the viewer.
- Removes: the task spaces by hand (D3).
- Checks: a live test with the viewer: each task has a space on its worktree,
  with no member in it; `task cleanup` closes the task space before the
  worktree goes.
- R-IDs: `B-056` (the task spaces).
- Probes: P10 (run before S2a1).

### 7.12 Probes before planning

A step is planned only after its probes ran. The questions are in section 5
of the [research note](10-research/20-orchestrator-facts.md). This table wins
over the column "Step" of that note: probe P4b moved from S2b to S2a1 with the
owner decision S2a1-W, and the note, a dated record, still says S2b.

| Step | Probes |
|---|---|
| Before S2 (the first improve batch) | P17 |
| S2a1 | P1, P11, P4a, P4b, P10 |
| S2a2 | none |
| S2b | P2, P8 |
| S2c1 | none |
| S2c2 | P3, P6, P12, P16, P18 |
| S2c3 | none |
| S2d | P14 |
| S2e | none |
| S2f | P5, P9, P15 |
| S2g | P7, P13 |
| S2h | P10 (run before S2a1) |

## 8. ADRs that the steps need

| ADR | Decision | Step | Changes |
|---|---|---|---|
| [0060](90-decisions/0060-no-claude-in-a-member.md) | A rule of the guard for `claude`; the check of the Claude config of a session. | S2a1 | amends [ADR 0044](90-decisions/0044-guard-hook-and-member-boundary.md) and [ADR 0053](90-decisions/0053-start-and-stop.md) |
| [0057](90-decisions/0057-start-lists-the-sessions.md) | `start` with no session folder lists the sessions. | S2a1 | amends [ADR 0053](90-decisions/0053-start-and-stop.md) |
| [0056](90-decisions/0056-ready-accepts-a-message.md) | A member is ready when it accepts a message; reduced motion in the settings of each member. | S2a1 | amends [ADR 0053](90-decisions/0053-start-and-stop.md) |
| [0055](90-decisions/0055-own-places-and-shared-git-state.md) | Rules of the guard for removals, the session environment, what git worktrees share, and `gh`. | S2a1 | amends [ADR 0044](90-decisions/0044-guard-hook-and-member-boundary.md) and [ADR 0053](90-decisions/0053-start-and-stop.md) |
| [0053](90-decisions/0053-start-and-stop.md) | The commands `start`, `stop`, `hc` and `status`; the listed variables; the private herdr name of each member; three rules of the guard; a core for each build; the start record; the Claude config of a session; one window through a viewer core. | S2a1 | amends [ADR 0001](90-decisions/0001-claude-isolation-for-team-members.md) and [ADR 0044](90-decisions/0044-guard-hook-and-member-boundary.md) |
| [0052](90-decisions/0052-task-cleanup-command.md) | The command `task cleanup`. `land` gets its own ADR. | S2a2 | amends [ADR 0010](90-decisions/0010-team-workflow.md), [ADR 0013](90-decisions/0013-lead-runs-plain-git.md), [ADR 0018](90-decisions/0018-review-rules-in-core.md), [ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md), [ADR 0047](90-decisions/0047-subfolders-of-a-task-folder.md) and [ADR 0049](90-decisions/0049-merge-gate-in-core.md) |
| later | The commands `watch`, `restart` and `read`, `stop` of one member, `start --check`; a fresh context is a new process; the worktree start. | S2b | amends ADR 0010 (where a member starts), if the worktree start ships |
| later | Rename `lead` to `development-lead`; `AskUserQuestion` is a known tool. | S2c1 | amends ADR 0010 and ADR 0013 (the name) |
| later | The orchestrator member: the user channel, `AskUserQuestion` for it alone, the members as its children, the writers of `status.md` and `log.md`, `task check`. | S2c2 | amends ADR 0010 |
| later | The commit of the hand-off by the orchestrator, and the project commit in `manifest.json`. | S2d | — |
| later | The member that keeps the team core; the refusals of `start`. | S2f | — |
| 0044 | A guard hook and a member boundary: hooks that fail closed, the refusal log, the guards. | S2g | amends [ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md) |
| later | The task spaces in the herdr app. | S2h | — |

S2c3 changes prompt text within R1, R2 and R6 to R8, and needs no ADR. The
improve phase gets its ADR at its backport (section 7.9).

## 9. Backlog items and other docs

### 9.1 Backlog items

This revision adds two backlog items: "Stop pinning the tool-list counts
of the project layer", for the owner decision of 2026-12-15 on the
tool-list test (section 6.3), and "Push main to GitHub from a hook of the
dogfood origin", for the second half of the decision on question 5. It
changes no other item. When the owner accepts the
plan, the slice plan of each step names its items, and these moves apply:

| Row (first words) | Today | Proposed |
|---|---|---|
| "The orchestrator answers the trust prompt" | S2 | S2a1 and S2b |
| "The orchestrator member" | S2 | S2c2 |
| "Rename the core persona `lead`" | S2 | S2c1 |
| "Close the second path between members" | S2 | S2f |
| "Keep the send-message hook on when the project turns hooks off" | S2 | S2f for the start check; the rest stays a documented limit |
| "Member lifecycle in a team run" | S2 | parts (1) S2a1, (2) and (5) S2b, (3) S2a2, (4) S2c2, (6) S2d |
| "Spaces of the herdr app for a team" | S2 | S2h |
| "Parallel developers on vertical slices" | S2, then S3 | S3 (owner decision of 2026-12-15) |
| "Let a persona deny `AskUserQuestion`" | S2 | S2c1 and S2c2 |
| "Guard the files of a team against a member of another team" | S2 | S2f |
| "Keep the send-message hook on under managed settings" | S2 | S2f |
| "A stricter `auto` mode boundary" | S2 | a documented limit (owner decision of 2026-12-15) |
| "Generated hooks fail closed" | S2 follow-up | done ([ADR 0044](90-decisions/0044-guard-hook-and-member-boundary.md)), so the row is closed |
| "Add a guard for the folder of each git command" | Team workflow follow-up | the hook is done ([ADR 0044](90-decisions/0044-guard-hook-and-member-boundary.md)); S2b for the members that start in the worktree |
| "Add a guard against the destructive commands" | Team workflow follow-up | done ([ADR 0044](90-decisions/0044-guard-hook-and-member-boundary.md)), so the row is closed |
| "The orchestrator reads back the summary tab" | S2 | S2c2; it closes, because no one relays a dialog |
| "Lighter paths for small changes" | Team workflow follow-up | S2c3 (R2) |
| "Reserve more env names in the persona `env`" | an owner decision | S2a1, for `HC_*`, `CLAUDE_CONFIG_DIR` and `CLAUDE_CODE_OAUTH_TOKEN` |
| "Backport `I-23`" | Team workflow follow-up | done in group G3, so the row is closed ([ADR 0036](90-decisions/0036-round-files-and-start-of-a-task.md)); it was before S2c2 |
| "The commands `agent-team doctor` and `agent-team smoke`" | Team workflow follow-up | unchanged; `start --check` is the smaller check until then |

### 9.2 Other docs

When the owner accepts the plan, these pages change with it:

- The [roadmap](95-roadmap.md) row of S2 and the
  [overview](05-overview.md) say "message broker". With the owner decision
  on the second path, there is no broker process: the scope is the start,
  the orchestrator, the run end and the closing of the inherited path.
- R33 of the
  [orchestration requirements](80-development/plans/2026-12-13-orchestration-requirements.md)
  says "Then the team must stop". With the owner decision on the improve
  step, it means that no new task starts, and the team stops after the
  improve phase.
- The document map of the [overview](05-overview.md) gets this page and
  the research note.

### 9.3 Where the owner decisions go

| Decision of 2026-12-15 | Home |
|---|---|
| Question 1: no broker process; the inherited path is cut | ADR 0027; the roadmap row of S2 |
| Question 2: the improve step runs in the team that ends | the process feedback design (sections 6 and 11), at the backport of the improve phase (section 7.9); R33 (section 9.2). [ADR 0042](90-decisions/0042-short-improve-steps.md) changes when the step runs |
| Question 3: the triage table and the "not ranked" rule | the process feedback design (section 8.3) and each lesson file. [ADR 0042](90-decisions/0042-short-improve-steps.md) replaces the "not ranked" rule with the expiry |
| Question 4, and answers 2 and 4 to the review: the worktree start | ADR 0023 |
| Question 5: the push to GitHub stays with the owner, then a hook of the dogfood origin after two runs with the orchestrator that land with no defect | the process feedback design (section 4, the project layer of this repository); `B-108` |
| Question 6: opus for both coordinators, and a token measure | the model table of R25; the token measure (process feedback design, section 7.1) |
| Question 7, and answer 1 to the review: scope and order | the roadmap |
| Answer 3 to the review: the tool-list test | the backlog item of section 9.1 |

## 10. Questions for the owner

### Question 1: how strict is the closing of the second path?

The roadmap names "the broker that closes the second path". herdr has no
access control, so no broker process is a boundary (section 4.3).

- (a) Cut the inherited path in the launch, add the refusals of `start`,
  and run no broker process. Small, and it closes the path that run
  2026-12-12 saw (D1). A member that names the team core on purpose still
  reaches it. The rows on the `auto` mode boundary and on writes during a
  run stay documented limits.
- (b) A broker process through `hc connect` with a filtered API. More code
  and a process for each team. No boundary gain, because each process of
  the user can still open the core.
- (c) OS isolation for each member (another user, a container or a
  sandbox). A hard boundary for `hc`, for files and for code that a member
  runs (the rows on the `auto` mode boundary and on two teams). New
  platform work for each OS, and a setup for git and credentials.

Recommendation: (a) now. Keep (c) for a later need, such as members from
an untrusted source.

Owner decision of 2026-12-15: (a).

### Question 2: where does the improve step run?

R33 says that the team stops after the hand-off, and R34 says that the
improve step runs between the hand-off and the next build.

- (a) As the last phase of the team that ends: after the hand-off commit,
  the orchestrator restarts the steward as a fresh process, runs the step,
  and then stops the team. "The team stops" then means that no new task
  starts. No extra start; the orchestrator has the user channel and the run
  in context.
- (b) A small team of its own (orchestrator and steward), built from main
  after the hand-off. It keeps the words of R33. One more build and start
  (seconds, H13). Its orchestrator knows only the hand-off and the archive.
- (c) The outside session or the owner, as on 2026-12-15. No work; the work
  by hand stays.

Recommendation: (a).

Owner decision of 2026-12-15: (a).

Changed by ADR 0042: the step runs after every two or three landed tasks
([ADR 0042](90-decisions/0042-short-improve-steps.md)).

### Question 3: how do the 57 `proposed` rows close?

- (a) The owner decides the table of section 6.2 (at commit `0ce57291`) in
  one batch. After that,
  a `proposed` row that is not in the top 5 of two improve steps in a row
  retires as "not ranked", and a later note raises it again with its count.
  The register (at commit `0ce57291`) stays short, and no row
  waits for years.
- (b) The table only. Rows still wait for the user (process feedback,
  section 8). The list grows again with each run.
- (c) Retire all 57 rows as "not decided", and keep their evidence in the
  run records (at commit `0ce57291`). Fast, but the merges into
  trials are lost.

Recommendation: (a).

Owner decision of 2026-12-15: (a).

Changed by ADR 0042: a `proposed` lesson expires after six landed tasks with
no new note, and the "not ranked" rule ends
([ADR 0042](90-decisions/0042-short-improve-steps.md)).

### Question 4: do members start in the task worktree?

The `cd` mistakes (M1) come from members that start in the main checkout
and work in a worktree.

- (a) Keep the start in the main checkout, keep the trials `I-15` and
  `I-94`, and add the git folder hook of `I-20` with allow forms (R17)
  after P13. The hook reads the command, which is close to the shell
  parsing that C2 rules out.
- (b) Members that write or review start in the task worktree. One task for
  each run makes this possible, and a reset of the shell then lands in the
  right folder. It needs P8: a new path can ask a trust prompt, which
  `start` answers only for `trust_paths` (owner decision D5). The
  development lead keeps the main checkout
  ([ADR 0013](90-decisions/0013-lead-runs-plain-git.md)).
- (c) Both.

Recommendation: (b) if P8 shows no new prompt, or a prompt that `start`
can answer under D5; else (a).

Owner decision of 2026-12-15: (b) if P8 shows no new prompt, or a prompt that `start` can answer under D5; else (a).

### Question 5: who pushes main to GitHub?

- (a) As today: the owner or the outside session pushes main of the
  dogfood origin to GitHub after the hand-off. One command for each run; no
  member has GitHub access.
- (b) A hook of the dogfood origin pushes main to GitHub after each update
  that its tested-note check accepts. No member holds the credential, but
  each landing reaches GitHub with no look by the owner.
- (c) The orchestrator pushes to GitHub after the hand-off. A member then
  has GitHub access.

Recommendation: (a), until two runs with the orchestrator land with no
defect found after the landing; then (b).

Owner decision of 2026-12-15: (a), then (b) after two runs with the orchestrator that land with no defect found after the landing.

Changed by the [owner decision of 2026-12-20](#owner-decision-on-the-two-coordinators-2026-12-20):
the orchestrator pushes to GitHub after the yes of the owner, and it is open if
the hook still follows.

### Question 6: which models do the two coordinators use?

The run records (at commit `0ce57291`) do not measure the
tokens of each member (run
additive-list-merge, measures).

- (a) Opus with high effort for both the orchestrator and the development
  lead. The highest cost; the judgment of the lead does not change.
- (b) Opus for the orchestrator and Sonnet for the development lead, as R25
  allows for work against a written design. Cheaper, but a fix brief of
  the lead carried the only P1 of run additive-list-merge (R2-1).
- (c) Opus for the orchestrator, and no development lead on the light path:
  the orchestrator briefs the developer itself. Cheaper for small tasks; it
  needs a list of hubs (section 4.5).

Recommendation: (a) for the first runs, with a token measure added to the
run record (at commit `0ce57291`); then decide with the R25 table.

Owner decision of 2026-12-15: (a), with a token measure added to the run record
(at commit `0ce57291`).

Changed by [ADR 0064](90-decisions/0064-the-lead-runs-with-medium-effort.md):
the development lead runs with medium effort.

### Question 7: what is in S2, and in which order?

- (a) S2a to S2f and S2h in S2; S2g keeps its follow-up targets; the
  templates task (R10, R11, R32) before S2c; parallel developers move to
  S3.
- (b) The same, but the templates task after S2c. The orchestrator then
  routes on reports in prose first, and changes when the templates land.
- (c) S2a to S2d only; the improve step, the second path, the guards and
  the spaces become follow-ups.

Recommendation: (a).

Owner decision of 2026-12-15: (a).

### Owner answers to the design review (2026-12-15)

The design review on Fable asked four questions. The owner answered them
on 2026-12-15:

1. **Order.** `task archive` and `task clean` ship as a step of their own,
   next to S2a (now S2a1 and S2a2). The hand-off stays in S2d.
2. **Trust for a task worktree.** If P8 shows a trust prompt for a task
   worktree path, `start` and `restart` do not accept it: no new entry in
   the trust list of the user for each task. The members then start in the
   main checkout (question 4, option (a)).
3. **The pinned count.** `TestPersonaListsAddToTheLower` stops counting the
   project layer. It keeps the one-home check for the project files (the
   map form, no repeated rule), and pins counts only for the core files, so
   that improve steps touch no Go code. A small change before S2 carries it
   (section 7.1).
4. **The worktree start.** If P8 allows it, the worktree start moves from
   S2g to S2b. The rest of S2g is unchanged.

After the split of S2a and S2c (section 7), "S2a" in the decisions above
means S2a1 and S2a2, and "S2c" means S2c1 to S2c3. The owner decided on
2026-12-15 that S2c1 goes before the templates task, because it does not
need it. The templates task stays before S2c2.

The owner moved the templates task up on 2026-12-15, after the second
dogfood run: it runs before S2a1, with one developer, and the
parallel-developer trial stays after the orchestrator (section 7).

The design review also found that the "not ranked" rule of question 3
would retire rows that the owner holds on purpose. Section 8.3 of the
process feedback design exempts them. Changed by ADR 0042: the "not ranked"
rule ended. Section 8 of that page says when an owner decision holds a lesson
([ADR 0042](90-decisions/0042-short-improve-steps.md)).

### Owner decision on the two coordinators (2026-12-20)

The owner decided on 2026-12-20 that the development lead keeps the management
of the development process. The orchestrator does not replace it.

The orchestrator owns these parts:

- the user channel: each question and dialog to the owner, and the answers
  back;
- the lifecycle of the members and the team: start, stop, a restart with a
  fresh context, and a restart of the team;
- the watch for stuck members and open dialogs;
- the push to GitHub after the yes of the owner.

The development lead owns these parts:

- the briefs, the findings and the review loop;
- the routing (R1, R2), and the gates and the limits on rounds and verdicts
  (R3 to R5);
- GOAL and DONE WHEN (R6 to R8), and `status.md` and `log.md` (R9);
- `task archive`, `task clean` and the hand-off (R33);
- the improve phase with the steward (R34).

The development lead sends each question for the owner to the orchestrator.

The decision covers the two reasons of the old split:

- Context: the orchestrator restarts the lead with a fresh context between
  tasks, and `status.md` lets the lead resume.
- Checks of the gates: `agent-team task check` must check the limits and the
  evidence of the gates in code. No other member judges them.

The [backlog](80-development/40-backlog.md) has an item for this decision, `B-167`. The
item names the places that must change and the open questions. The other
sections of this page still show the split of 2026-12-13.

## 11. Review responses

The Fable design review of 2026-12-15 gave the verdict "ready after
changes", with 14 Important and 12 Minor findings.

| Finding | Response |
|---|---|
| I-1 | Done. The research note gives each probe its step; section 7.12 lists them; S2a1 waits for P1, P11, P4a, P4b and P10. |
| I-2 | Done. `--check` moved to S2b, the project commit in the manifest to S2d, and the exception of the environment rule to S2c2. |
| I-3 | Done. `restart --cwd` in S2b (owner answer 4); no trust answer for a worktree path (owner answer 2); `land` in S2a2 for the push of both coordinators. |
| I-4 | Done. The deny rules are called guards for the plain form, with their prompt rules kept; P7 has the path and wrapper forms; `status` and `read` let the orchestrator run no `hc` at all. |
| I-5 | Done. `I-89` has no later mechanism and takes `I-49`; `I-82` lands with its two probes, and the heredoc case waits for P7. |
| I-6 | Done, with one change. `task check` lists the removed lines that hold a decision (S2c2) and does the byte check of R6 (S2c3, N-4). It does not check that a decision ID is named in the newest brief: naming an ID does not show that a fix kept the decision, and the removed-line list is the check that found V5-1. `I-62` merges into `I-9` until then. |
| I-7 | Done. The register reference test (at commit `0ce57291`) is in the change before S2 (section 7.1), and the first batch removes the `-process` text. |
| I-8 | Done. P16; `watch` returns on each member that ends a turn after work; the orchestrator waits with `watch`; `notes = false` and `watch` are the fallbacks (section 4.2). |
| I-9 | Done in part. Rows that an owner decision holds, or that a backlog item or a delivery step names, are exempt, and the rank counts the evidence of all runs. Not done: the status `core candidate` for `I-20` and `I-21`, because the owner decided on 2026-12-14 that they are not core candidates until refined more. |
| I-10 | Done. Section 6.2, item 5. |
| I-11 | Done. Section 6.3 names the check of the first batch; the owner decided the coupling (answer 3). |
| I-12 | Done. Section 5.4: the orchestrator archives after its last write; the improve phase keeps its state in the work root; the hand-off gets the result line. |
| I-13 | Done. Section 5.4, step 7, gives the order; `--check` is exempt from step 2 of `start`; section 5.2 says what `--check` shows. |
| I-14 | Done. The orchestrator runs the check with the copy of the remote main and the path check first; the R23 count names the members that the development lead briefs; section 5.9 adds a lock in this repository; `stop` takes one member. |
| M-1 | Done. `I-30`, `I-39` and `I-53` merge into trials; `I-40` stays in `proposed`. The count stays 57 (at commit `0ce57291`). |
| M-2 | Done. S2e is not a delivery step and gets its ADR at the backport; it rewrites `process-steward.yaml`. |
| M-3 | Done. The table of the six trials (at commit `0ce57291`) has a measure column. |
| M-4 | Done. A roadmap step name is an ID; the stable backlog IDs `B-<number>` shipped in the governance task. |
| M-5 | Done. The steward writes its report file, and the orchestrator reads it after `watch` (section 5.4). |
| M-6 | Done. `task check` counts by the kind of the round (the field `ROUND`, ADR 0037); the backport of `I-23` is done in group G3 ([ADR 0036](90-decisions/0036-round-files-and-start-of-a-task.md)). |
| M-7 | Done in part. S2c is split into S2c1, S2c2 and S2c3. The owner decided on 2026-12-15 that S2c1 goes before the templates task; the templates task stays before S2c2. Later on 2026-12-15, after the second dogfood run, the owner moved the templates task before S2a1, with one developer and without the parallel-developer trial (section 7). |
| M-8 | Done. Section 5.6. |
| M-9 | Done. `--hc-prefix` and `hc --print-env`. |
| M-10 | Done for (1) to (3): the token measure is in the run record template (at commit `0ce57291`) of the first improve batch with P17 (N-6), the R25 table in S2c2, and the task commands take the session. (4): listed in section 9.2 and not edited here, because the requirements page holds the owner's requirements. (5): agreed; S2c3 says that the class check of R8 waits for R13. |
| M-11 | Done for (1) to (3): sections 1 to 5 no longer point to sections 6 to 11 and hold no progress text; the facts moved to the research note, with the G items; section 9.3 gives each owner decision a home. (4): listed in section 9.2, for the acceptance of the plan. |
| M-12 | Done. P3, P4a and P7 hold the three probes; P16 is new. |

The scoped re-review of 2026-12-15 found each finding above fixed or
rejected with a reason that holds, and 9 new Minor problems. The owner
approved their fixes on 2026-12-15.

| Finding | Response |
|---|---|
| N-1 | Done. Section 5.4, step 2, names the run-end worktree and who adds and removes it; the orchestrator commits with `git -C`; the M1 row says so. |
| N-2 | Done. Section 5.4, step 8: the result line is a commit of its own after step 7. |
| N-3 | Done. Section 5.6 calls the `Edit` deny rules a guard for the plain form and keeps the prompt rule; K10 says what they stop; P18 probes the glob. |
| N-4 | Done. The R6 check of `task check` moved to S2c3; S2c2 keeps the removed lines and the rounds. |
| N-5 | Done. Sections 2, 3 and 9.3 hold both halves of question 5; a new backlog item holds the hook. |
| N-6 | Done. The first improve batch adds the token section of the run record template (at commit `0ce57291`); P17 moved to it. |
| N-7 | Done. The update of the process feedback design waits for the backport of the improve phase (section 7.9). |
| N-8 | Done. H14 cites the manual for `HC_SOCKET`; P15 asks what it selects. |
| N-9 | Done. Section 7.1 (at commit `0ce57291`) names the files and the Status column that the test reads, and says why it passes on main when it lands. |

## 12. Left to the builder

- The exit codes and the output format of `watch`, and the event fields
  (P2).
- The name of the persona setting for the team core (section 5.8).
- The format of the improve state file.
- The remote, the branch and the time limit of `land`, and whether it reads
  the commit from the verdict file (the `COMMIT` field of the `verdict`
  template, see the
  [task file templates](30-team-workflow.md#51-the-task-file-templates), holds it).
- The exact deny rules of sections 5.5 and 5.6 and of M2 and M6, each with
  a live test.
- The routing table of the orchestrator (R1), within R2.
