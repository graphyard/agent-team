# Messages between members

> **Status:** Partly implemented (S3).
> Not yet: the changes of the [guard design](20-config-generator.md#the-guard-and-the-member-boundary)
> to the hook command: the default `python3`, the time limit and the refusal
> log.

This page describes how the members of a team hand work to each other by
message, and how a hook limits who can send a message to whom.

## 1. Intent

The lead writes a brief for each member, and each member writes a report,
a review or a verdict (see [Team workflow](30-team-workflow.md)). The members
send the path of each brief and each report, review or verdict by message, so
the user does not pass them between the lead and the members. A hook, not the
prompt, enforces who can send a message to whom (owner decision of 2026-12-13,
[ADR 0014](90-decisions/0014-member-messages.md)).

## 2. Goals, non-goals and anti-goals

Goals:

- The lead sends a member the path of its brief. The member sends the lead
  the path of its report, review or verdict. The user does not pass them.
- A hook in each member with recipients checks each `SendMessage` call. It
  allows a call only to a recipient that the rules of the team give that
  member, and refuses every other call with a reason that the member sees.
  Each other member has `SendMessage` denied.
- The rules of the team are a setting of the team. The default is a hub:
  the lead sends to each member, and each other member sends only to the
  lead.
- No member sends a message outside its team, for example to a Claude
  session of the user.

Non-goals:

- The second path between members: `hc send`, `hc keys` and `hc kill`
  through the `HC_*` variables of the team core. The hook does not close
  it. The broker of the team closes it ([backlog](80-development/40-backlog.md)).
- Messages between members of two teams.
- Two runs of the same team at the same time (ADR 0010). They have the same
  member names (section 5).
- Two different teams in one project at the same time (owner decision of
  2026-12-13). The `Edit` rules of a member cover only its own session
  folder, so a member of the other team has no `Edit` rule that keeps it
  from changing the hook or the settings of this team ([backlog](80-development/40-backlog.md)).
- A message as the record of a hand-off. The files in the task folder stay
  the record.

Anti-goals:

- A rule that only the prompt enforces. ADR 0010 rejects it.
- A hand-off that only a message carries. If a message is lost, the lead
  sends it again; no work is lost.
- `ListAgents` for members. It would show each Claude session of the user.

## 3. Approaches that were considered

1. **A generated hook script for each member (chosen).** `agent-team build`
   writes a small script into the folder of each member with recipients.
   The script holds the names that the member can send to. It needs only
   `python3`, which the core tools already need. The session folder stays
   the whole contract: each run keeps the rules that it was built with.
2. **An `agent-team hook` command.** The hook runs the agent-team binary,
   which reads `manifest.json`. All logic is in Go, but each member then
   depends on the binary at run time, so a rebuilt or moved binary changes
   a running team. It also adds a CLI command.
3. **A fixed hub with no team setting.** The smallest change, but an
   orchestrator or a product-manager persona needs another shape, so the
   work is done again for them.

The owner chose approach 1 on 2026-12-13.

## 4. Facts from Claude Code

From the Claude Code documentation, checked on 2026-12-13 (cross-session
messaging, hooks, permissions):

- `SendMessage` reaches subagents, teammates and the other local Claude
  sessions of the user. Its recipient field and values are not documented.
- `claude --name <name>` sets the name of a session. When one session has
  the name, a message goes to it by the name alone. When several sessions
  share a name, Claude Code adds a short identifier to the address.
- A received message arrives as text, marked as from another session. An
  idle session starts a new turn with it.
- `crossSessionInbound` (`accept`, `hold` or `refuse`) sets what a session
  does with an incoming message. With `hold`, the message waits for the
  user in a dialog and is dropped after `dialogExpiry`.
- A `PreToolUse` hook that returns `permissionDecision: "deny"` with a
  `permissionDecisionReason` stops the call, and the model sees the reason.
  A hook that returns `allow` lets a message skip the review of auto mode.
- No permission rule limits the recipients of `SendMessage`.

Checked live on 2026-12-13 with Claude Code 2.1.345 (steps 2 and 3) and
2.1.346 (the other steps; Claude Code updated itself during the check):

- The model sends `to`, `message` and `summary`. Before the hook runs,
  Claude Code adds `type: "message"`, `recipient`, `recipient_kind: "name"`
  and `content`. The hook sees all seven keys. `to` and `recipient` have
  the same value.
- A message to a session with a unique name: `to` and `recipient` are
  `"at-probe-b"`, the name alone. The receiving idle session starts a turn
  with the text "Message from @at-probe-a: ...", with no dialog.
- A hook `deny` with a reason: the sender sees `Error: <reason>`. The
  recipient gets nothing and starts no turn.
- The results are the same with `--permission-mode auto` and
  `--permission-mode manual`. The hook input shows `permission_mode`
  `"auto"` and `"default"`. With the hook `allow`, no permission dialog
  shows in either mode.
- Two live sessions with the same name `at-probe-b`: the hook sees the name
  alone, `"at-probe-b"`. After the hook allows it, Claude Code does one of
  two things. If the conversation sent to one of the two sessions before,
  the message goes to that session, with a note that another session has
  the name. Else, Claude Code does not send the message, and it lists the
  sessions as `at-probe-b [704c0b]` and `at-probe-b [aba80f]`. When the
  model sends again to the name with its identifier, `to` and `recipient`
  are `"at-probe-b [aba80f]"`, and `recipient_kind` is still `"name"`.
- `SendMessage` is a deferred tool. The model loads its schema with
  `ToolSearch` before the first call.

Seen in the member transcripts of the second dogfood run, on 2026-12-15:

- A received message shows its sender as `uds:<socket path>`. The
  adversarial reviewer replied twice to such an address.
- The input of the model was `{to:
  'uds:/run/user/1000/cc-socks/3133398.sock', message, summary}`. The
  transcript also has a second form of the same input: `type: 'message'`,
  `recipient: 'uds:/run/user/1000/cc-socks/3133398.sock'`,
  `recipient_kind: 'session'` and `content`.
- In both forms, `to` or `recipient` starts with `uds:`. The probe that
  follows the transcripts shows the input that reaches the `PreToolUse`
  hook.
- The hook denied both calls with the reason
  `default-adversarial-reviewer-df2147 can send messages only to
  default-lead-df2147`, which did not say why.

The transcripts are `c6044576-1b81-4db0-a4cb-31e43beec22c.jsonl` (at
2026-12-15T14:59:59Z, tool use `toolu_0188Eabarh9fiphFXkVR4LA3`) and
`78c0cb0e-9539-478a-bda4-79ee516dbab5.jsonl` (at 17:44:43Z, tool use
`toolu_019CZCoNPs5Pk3ZzzjK9zyTe`), in
`~/.claude-personal/projects/-home-david-waltermire-git-graphyard-agent-team-dogfood/`.
The owner read them.

Checked on 2026-12-15 with Claude Code 2.1.348 (`claude --version`):

- A scratch session (`hc` core `at-test-udsprobe`) had a `PreToolUse` hook
  on `SendMessage`, added with `--settings`, that logs its stdin and exits
  2. The session was asked to call `SendMessage` with `to`
  `uds:/run/user/1000/cc-socks/999999.sock`. The hook refused the call.
- The hook stdin had `hook_event_name` `PreToolUse`, `tool_name`
  `SendMessage` and `tool_input` `{to:
  'uds:/run/user/1000/cc-socks/999999.sock', summary: 'probe', message:
  'probe', type: 'message', recipient:
  'uds:/run/user/1000/cc-socks/999999.sock', recipient_kind: 'session',
  content: 'probe'}`. So the hook gets both forms in one object: `to`,
  `summary` and `message` of the model, and `type`, `recipient`,
  `recipient_kind` and `content`. For a `uds:` address, `recipient_kind`
  is `"session"`.
- The description of `SendMessage` that `ToolSearch` loads with the query
  `select:SendMessage` says: "To reply to an incoming message, copy its
  `from` attribute as your `to`."
- A member message arrives as `<cross-session-message from="uds:<socket
  path>" from-name="<session name>" ...>`. The lead of a team sent one to a
  developer with `SendMessage`, and it arrived with `from`
  `uds:/run/user/1000/cc-socks/3142469.sock` and `from-name`
  `default-lead-5e379c`.

So Claude Code tells a member to copy `from`, and the hook denies that
address. The sentence in the section Hand-offs names `from-name` (section 8).

Checked live on 2026-12-13 with Claude Code 2.1.346 and git 2.53.0, with
`claude -p`, for the permission rules of the members:

- With `Bash(git log:*)`, `Bash(git show:*)` and `Bash(git diff:*)`
  allowed, `--output=<file>` and `--output <file>` of these commands write
  a file with no question, in the `manual` and the `auto` mode. The deny
  rule `Bash(git * --output*)` refuses each of these forms, also with
  the option first or last, with quotes, a backslash, extra spaces or
  tabs, a line continuation, an env prefix, `&& true`, or `-c` or
  `--no-pager` before the command. Claude Code matches the rule after it
  splits the shell words. The plain commands still run with no question.
  git refuses an abbreviation, such as `--outp=<file>`, and writes no file.
- The same deny rule also refuses some git commands that have the text
  `--output` only inside an argument. Probed live on 2026-12-15 with Claude
  Code 2.1.346, in members of this project:

  - `git log --oneline -1 --grep=--output` runs;
  - `git log --oneline -1 --grep='x --output'` is refused;
  - `git grep -n -F 'Bash(git * --output*)'` is refused.

  In both refused commands, a space comes before `--output` inside the
  quotes. Other forms were not probed
  ([backlog](80-development/40-backlog.md)).
- An `Edit(//<absolute path>)` deny rule refuses exactly the named file or
  folder also when the path has parentheses or braces, such as
  `proj (old)` or `proj {a,b}`.
- Deny rules with a glob (`*` for the task folder, `**` below it) refused
  `Write` of a new file and `Read` of a file in the `auto` mode (Claude Code
  2.1.351, `claude -p --permission-mode auto`, 2026-12-16). The same rules
  stopped some Bash commands and not others. The commands, the cases that only
  the model refused, the cause that is not known, and what the probes did not
  check are in
  [ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md).
- A comma inside `Edit(...)` stays part of one rule, in `settings.json`
  and in `--disallowed-tools`, also with parentheses in the path.
  `--allowed-tools` was not checked
  ([backlog](80-development/40-backlog.md)).
- A subagent of the `Agent` tool obeys the deny rules of the session (an
  `Edit` rule, and a deny of `SendMessage`, which removes the tool) and
  runs the `PreToolUse` hooks of the session, the `SendMessage` hook
  included. Its hook input has the extra keys `agent_id` and
  `agent_type`. A deny rule decides before the hook: the hook does not see
  a call that a deny rule refuses.
- A teammate of an agent team was not checked: headless Claude Code
  2.1.346 has no tool that starts one.

Checked live on 2026-12-13 with Claude Code 2.1.346 and git 2.53.0, with
`claude -p`, `Bash(git log:*)`, `Bash(git show:*)` and `Bash(git diff:*)`
allowed and `Bash(git * --output*)` denied, for the other ways that these
commands write a file or run code:

- In the `manual` mode, Claude Code asks before each redirection of a
  command to a file (`>`, `>>`, `1>`, `2>`, `&>`, `>|`, `| tee <file>`).
  The allow rule does not cover the redirection. `> /dev/null` runs with
  no question.
- In the `auto` mode, each of these redirections runs and writes the
  file. A `Bash(...)` deny rule cannot match a redirection: Claude Code
  takes the redirection off the command before it matches `Bash` rules.
  Claude Code checks the target of a redirection, and the file of `tee`,
  against the `Edit` deny rules: an `Edit(//<path>)` deny rule refuses a
  redirection to the path that it names.
- In the `manual` mode, Claude Code asks before each env prefix
  (`VAR=... git ...`, `env VAR=... git ...`, `export VAR=...; git ...`),
  each `git -c <key>=<value>` and each `git --config-env` form. In the
  `auto` mode, each of these forms runs. `GIT_EXTERNAL_DIFF=<program>`,
  `GIT_CONFIG_COUNT` with `GIT_CONFIG_KEY_0` and `GIT_CONFIG_VALUE_0`,
  `git -c diff.external=<program>` and `git -c core.fsmonitor=<program>`
  run the program.
- In both modes, when the `.git/config` of the repository sets
  `diff.external`, a plain `git diff` and `git log -p --ext-diff` run that
  program with no question. When it sets `core.fsmonitor`, a plain
  `git status` and `git diff` run that program with no question.
- The pager forms (`GIT_PAGER`, `PAGER`, `git -c core.pager`, `git -p`)
  run nothing: the `Bash` tool has no terminal, so git starts no pager.
  An interactive session was not checked.

The live check of section 9 confirms the facts that the code depends on
before the code depends on them.

## 5. Names

Each member of each team runs as the Claude session
`<team>-<member>-<run>`, for example `default-lead-3fa2c1`: the launch
script passes `--name` with this name. `<run>` is the first 6 hex digits
of the SHA-256 of the session id, so each build has its own names, and the
same session id always gives the same names. This holds also for a team
without `messages`: the launch script of each member passes `--name`. The
herdr terminal keeps the member name. The team prefix keeps a member apart from
a member of another team and from a session of the user with a short name
(owner decision of 2026-12-13).

The run part is a guard (owner decision of 2026-12-13, after the live
check of section 4). When two sessions share a name, the hook sees only
the bare name, and Claude Code can deliver a message to the session of
that name that the sender wrote to before. With the run part, two live
sessions share a name only in these cases:

- the same session folder runs twice at the same time;
- two builds use the same session id, for example with `build --id`, and
  run at the same time, also in two projects;
- a hyphen makes two names equal, for example team `a-b` with member `c`
  and team `a` with member `b-c`, and the two teams run at the same time.

Each case is two runs or two teams at the same time, a non-goal of
section 2. A recipient with the identifier that Claude Code adds to a shared
name, such as `default-lead-3fa2c1 [aba80f]`, does not match the list, so
the hook refuses it.

## 6. The team setting

A team gets the key `messages`:

```yaml
messages:
  hub: lead        # a member name of this team
```

- `hub: <member>`: that member can send to each member of the team, and
  each other member can send only to it.
- No `messages` key, or `messages: null`: no member can send a message.
  The build adds `SendMessage` and `ListAgents` to the deny list of each
  member (section 7).
- The hub must be a member of the merged team, and `messages: {}`
  without a `hub` is an error. The build returns a `*HubError` that
  matches `ErrHub`. The error names the hub and the file that last set
  `hub` (the team file, a project patch or the session file), for
  example `project:teams/t.yaml: messages: hub nobody is not a member`.
  When a later layer removed the hub member with `<name>: null`, the
  error also names that layer (`Removed`), for example
  `core:teams/default.yaml: messages: hub lead is not a member (removed by project:teams/default.yaml)`.
  When no layer sets `hub`, the error names the file that set `messages`,
  for example `project:teams/t.yaml: messages: no hub`.
- The core team `default` sets `messages: {hub: lead}`.
- `messages` merges like other team keys. A higher layer can change the
  hub, or turn messages off with `messages: null`. A later
  `messages: {}` merges into the map and keeps the hub below it.

The hub shape also fits an orchestrator that alone talks to the other
members and coordinates them (owner note of 2026-12-13), so the generated
text names the hub member, not "the lead". The key is a map, so that
other shapes, such as a list of pairs, can join the hub.

## 7. Generated output

For each member with recipients, the build writes:

- `claude/hooks/send-message.py`: the hook. It holds the sorted list of
  session names that the member can send to, and the session name of the
  member in its reason text. It reads the hook input from stdin and checks
  the keys of `tool_input` that Claude Code sets (section 4): `type` must
  be `"message"`, `recipient_kind` must be `"name"`, and `to` and
  `recipient` must both be strings and equal. It prints a `PreToolUse`
  decision: `allow` when these hold and the recipient is in the list, else
  `deny` with the reason
  `<session name> can send messages only to <session names>`, for example
  `default-developer-3fa2c1 can send messages only to default-lead-3fa2c1`.
  Input that it cannot read, a missing key, or a recipient that is not a
  string, gives `deny`. It always exits 0.
- A `uds:` address: the hook denies each call whose `to` or `recipient` is
  a string that starts with `uds:`, after leading white space and in any
  case, also when the list of the hook holds that string. The reason is
  "Reply to a member by its session name (the `from-name` of a message),
  never by the `uds:` address in `from`.", then the text above. So a member
  that is not the hub sees the one session to use, and the hub sees its
  list. The hook cannot map a socket path to a member
  ([ADR 0020](90-decisions/0020-replies-and-general-core.md)).
- In `claude/settings.json`: a `hooks.PreToolUse` entry with the matcher
  `SendMessage` and the command `python3 -I '<absolute path of the
  script>' || exit 2`, and `crossSessionInbound: "accept"`. Claude Code
  blocks a call only when a hook exits 0 with `deny` or exits 2. Without
  `|| exit 2`, a missing `python3` (exit 127) or a crash of the interpreter
  (exit 1) lets the call through. With it, each failure of `python3` blocks
  the call.
- The [guard](20-config-generator.md#the-guard-and-the-member-boundary)
  gives this hook the same command form as its own: `command -p python3`, a
  time limit, and one line in the refusal log of the member for each `deny`.
- A build filter on the deny list, after the persona and capability lists
  are joined: it removes `SendMessage`, and adds `ListAgents` if it is not
  there (owner decision of 2026-12-13). The settings and
  `--disallowed-tools` show the result. Each member with recipients takes
  part, also a member whose persona denies `SendMessage`; the hook is the
  only limit. No core persona names `SendMessage` or `ListAgents`, because
  the build sets both for each member (owner decision of 2026-12-13).
- In the same deny list: `Edit(/<absolute path of the session folder>/**)`,
  the folder `.agent-team/sessions/<id>` that holds the files of each
  member. An absolute path starts with `/`, so the rule starts with `//`,
  the form of an absolute path in a Claude Code rule, for example
  `Edit(//home/u/proj/.agent-team/sessions/<id>/**)`. In Claude Code, an
  `Edit` rule applies to each built-in tool that edits files. So the member
  cannot change the hook or the settings of any member of the session, its
  own or the hub's, with `Edit`, `Write` or `NotebookEdit` (owner decision
  of 2026-12-13).
- In the same deny list: an `Edit` rule for `.claude/settings.json` and
  for `.claude/settings.local.json` in the project root, for example
  `Edit(//home/u/proj/.claude/settings.json)`, and in each worktree of the
  work root, `Edit(/<work root>/*/worktrees/*/.claude/settings.json)`. The
  launch loads these files (`--setting-sources project,local`), and
  `disableAllHooks` in one of them turns off the hook. So the member cannot
  turn off the hook with a built-in edit tool (owner decision of
  2026-12-13).
- A project root with a character that a rule cannot hold, `*`, `?`, `[`,
  `]` or `\`, is an error of `build`, `validate`, `explain` and `update`
  (`ErrRootChar`, `*RootCharError`) when a member has recipients or a tool
  rule that holds the project root, for example the main checkout deny
  `Edit(/{{repo.path}}/**)` of the core `developer`
  ([ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md)). These
  glob characters change the meaning of the `Edit` rules. The work root
  cannot hold them either ([team workflow](30-team-workflow.md)). A comma,
  parentheses and braces are allowed: the `Edit` rules hold with them
  (section 4).

A member without recipients gets no `SendMessage` hook and no inbound
setting, and the build adds `SendMessage` and `ListAgents` to its deny list.
It gets the [guard](20-config-generator.md#the-guard-and-the-member-boundary), which protects the settings
files and the session folder of each member. This holds for
each member of a team without `messages` and for a hub without other
members. A plain persona deny list replaces the list of a lower layer, so a
persona or a project patch that names neither tool, such as
`tools: {deny: [Agent]}`, still gets both denies from the build (owner
decision of 2026-12-13). A member
without recipients gets no `Edit` rule of this section either.

Accept for incoming messages lets each local Claude session send to a
member, also a session of the user. The other members of the team can send
only what their hooks allow. A member of another team is held by its own
hook to its own team.

Limits of the hook:

- If a settings file of the project sets `disableAllHooks` before the
  launch, the hook does not run, and each `SendMessage` call goes through.
  The build does not check for this key ([backlog](80-development/40-backlog.md)).
- The `Edit` rules hold against the built-in file tools of Claude Code and
  against a redirection (`>`, `>>`) or `tee` to a named path (section 4).
  Each other way that a member runs code can change the files of the
  session folder and the settings files: a `Bash` command that writes the
  file itself, a git hook, a hook script of the project, or the cache that
  an MCP server runs from ([backlog](80-development/40-backlog.md)).
- The read-only git commands that each core member allows are held so
  (section 4):
  - Each core persona denies the git commands with the `--output` option
    ([ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md#boundaries-and-rules)),
    so `--output` writes no file in either mode.
  - In the `manual` mode, Claude Code asks before a redirection to a file
    and before an env prefix, `git -c`, `--config-env` or `export` form.
  - In the `auto` mode, these forms run. The `Edit` rules still refuse a
    redirection to the session folder and to the settings files (see the
    limit above).
  - In the `auto` mode, a git env prefix such as `GIT_EXTERNAL_DIFF`, and
    `git -c diff.external=...` or `git -c core.fsmonitor=...`, run code. In
    both modes, the `.git/config` of the repository can run code under a
    plain `git status` or `git diff` (section 4). This is the limit above:
    a member that runs code can change these files. The owner accepted
    that a team in the `auto` mode relies on this limit. A stricter
    boundary is open ([backlog](80-development/40-backlog.md)).
  - A pager form runs nothing: the `Bash` tool has no terminal.
- A subagent of the `Agent` tool gets the deny rules and the hook of its
  member (section 4). A teammate of a Claude Code agent team was not
  checked ([backlog](80-development/40-backlog.md)).
- The hook ignores each key of `tool_input` that it does not check.
  Claude Code adds keys between versions, so a hook that refuses an
  unknown key would refuse each message after an update. If Claude Code
  routes a message by a new key, the live test of section 9 shows it.
- The `Edit` rules cover the settings files of the project root and of the
  worktrees of the work root only. A settings file in another folder, such
  as the working folder of a persona with its own `workdir`, is not
  covered.
- The rules hold the project root as `filepath.Abs` gives it, without
  symlinks resolved. If the project is opened through a symlink, and Claude
  Code matches a rule against the real path, the settings rules do not
  match ([backlog](80-development/40-backlog.md)).
- The `Edit` rules compare paths with case. On a file system that ignores
  case, such as the default of macOS, an edit of `.Claude/Settings.json`
  can change the settings file and not match the rule ([backlog](80-development/40-backlog.md)).
- The hook command runs the first `python3` on the `PATH` of the member.
  Another `python3` earlier on that `PATH` runs instead of the system one
  ([backlog](80-development/40-backlog.md)). The
  [guard design](20-config-generator.md#the-guard-and-the-member-boundary)
  closes this limit.
- If the hook does not end before the hook timeout of Claude Code, the call
  goes through ([facts K14](10-research/20-orchestrator-facts.md#3-claude-code),
  [backlog](80-development/40-backlog.md)). The guard design
  closes this limit too.
- Managed settings can drop the hook: `allowManagedHooksOnly` runs only the
  hooks of the managed settings, and a managed `disableAllHooks` turns off
  each hook. The hook comes from the `--settings` file of the launch, so
  each `SendMessage` call then goes through, because the deny list of a
  member with recipients does not hold `SendMessage`
  ([backlog](80-development/40-backlog.md)).
- The deny rules and the hook name the tool `SendMessage`. If a new version
  of Claude Code renames it, or adds another tool that sends a message,
  that tool is neither denied nor hooked. Two things reduce the risk:
  `DISABLE_AUTOUPDATER` keeps the version of a running member, and the
  live test of section 9 fails when `SendMessage` no longer sends a
  message. The live test does not find a new tool that sends messages.

## 8. Prompts

The build adds a generated section "Hand-offs" to the prompt of each
member of each team, after the text of its persona (owner decision of
2026-12-13). The persona text says how to hand work over only through this
section. So each persona gets the rules, also a persona of a project or of
an extension library, and the persona format does not change.

With `messages`, the section of the hub says:

- the session name of each member of the team;
- send each member the path of its brief and the start tip of its round by
  message, for example "Your brief is `<path>`. Its start tip is
  `<commit>`.", and do not ask the user to pass a brief or a report.

The section of each other member says:

- the session name of the hub, by name, not as "the lead";
- when the report, review or verdict is written, send the hub one message with its
  path, and send no other message unless the brief says so.

For each member with recipients, the section also says:

- `SendMessage` is a deferred tool, so load it with the tool search
  (`select:SendMessage`) before the first message (section 4).
- Reply to a member by its session name (the `from-name` of a message),
  never by the `uds:` address in `from`.
- Do not send a message that the hook refuses by another path, such as
  `hc send`. Report the refusal.

A hub without other members has no recipients and keeps `SendMessage`
denied (section 7). Its section gives its session name and says that the
team has no other member, and leaves out the text about `SendMessage`.

Without `messages`, the section says that members do not send messages:
the lead tells the user the path of each brief, the start tip of its round
and the member that it is for, and the user passes them.

The text of a persona that names the hand-off points at the section. For
example, the role `lead` of the core protocol `brief-report`
([protocols](20-config-generator.md#79-protocols)) says "Hand each brief to
its member, for example `developer` or `reviewer`, as the section Hand-offs
says." The lead reports
to the user, and lands and asks owner questions only as the
[team workflow](30-team-workflow.md) says.

## 9. Live check

Before the code depends on them, a live test (build tag `live`, an
`at-test-*` core) checks with two members of a small team:

1. the name of the recipient field of `SendMessage`, and that the name
   `<team>-<member>-<run>` reaches the member;
2. that the hook refuses a recipient outside the list, and that the
   sender sees the reason;
3. that an allowed message arrives without a dialog and starts a turn of
   an idle member.

The test records the Claude Code version. If a fact differs from section 4,
the design changes first.

The test is `TestMembersSendMessages`. Its team `t` has the members `lead`,
the hub, and `developer`, on haiku in the `auto` mode, the core default
(owner decision G2b-40). The developer sends `probe-no` to `t-other-<run>`
and then `probe-ok` to `t-lead-<run>`. The test passes when the screen of the lead shows `probe-ok` and never
`probe-no`, and the screen of the developer shows the reason of the hook.
It sets no permission mode, so it runs in the `auto` mode only; the probe of
section 4 checked the `auto` mode too. The members get the work root in
`additionalDirectories`, which asks no trust
([ADR 0016](90-decisions/0016-extra-folders-in-settings.md)): the test
answers no dialog. The team has only two members, so the test cannot tell the
hub apart from the other member: each can send only to the other.

The test skips unless `hc`, `claude` and `python3` are on `PATH` and
`AGENT_TEAM_IT_WORKDIR` names a work folder for the members. Run it from the
repository root:

```sh
AGENT_TEAM_IT_WORKDIR=$HOME/git/graphyard go test -tags live -run TestMembersSendMessages -v -count=1 ./internal/integration
```

Result (owner, 2026-12-17, one run): Claude Code 2.1.351 on the commit
`fa77d4e` of task `2026-12-16-backport-g2b`, in the `auto` mode. Both member
screens showed `auto mode on (shift+tab to cycle)`. The screen of the
developer showed `Error: t-developer-7d9544 can send messages only to
t-lead-7d9544`. The test passed in 12.04 s. The owner reports that the lead got
`probe-ok` and not `probe-no`, and that no permission dialog came. This is one
run of one version.

## 10. Left to the builder

- The names of the Go types and functions, and where the build generates
  the section Hand-offs.
- The test layout: golden files for a team with and without `messages`,
  and a test that runs the script on sample inputs.

Calls made in the design, which the owner can change:

- The hook holds session names, `<team>-<member>-<run>`, not member
  names, so the comparison is exact (section 5).
- `messages: {}`, a map without `hub`, is an error of the build, like a hub
  that is not a member.
- [ADR 0014](90-decisions/0014-member-messages.md) records this design.
  It amends ADR 0001 (inbound messages), ADR 0002 (the deny list of a
  team with messages), ADR 0004 (the empty final prompt) and ADR 0010 (the
  deny of `SendMessage`, the relay by the user, and the git `--output`
  deny).
