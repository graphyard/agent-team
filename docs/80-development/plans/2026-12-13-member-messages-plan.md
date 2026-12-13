# Member Messages Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Members of a team with `messages` hand briefs and reports to each
other by `SendMessage`, and a generated hook limits each member to the
recipients of the hub rule.

**Architecture:** `internal/resolve` reads the team key `messages`, gives
each member its session name `<team>-<member>` and its list of recipients,
and appends the generated section "Hand-offs" to its prompt.
`internal/claude` turns the recipients into the hook script, the settings
`hooks` and `crossSessionInbound` entries and the deny filter.
`internal/session` writes the script.

**Tech Stack:** Go 1.27, JSON schema (`internal/schema/schemas`), Python 3
for the hook script (run with `python3 -I`).

**Spec:** `docs/35-member-messages.md`. Also read
`docs/30-team-workflow.md`, `docs/20-config-generator.md` (sections 7.4,
9.1) and ADR 0010.

## Global Constraints

- The rules in `CLAUDE.md` and `.claude/rules/*.md` hold. In short: no new
  dependency, no package-level mutable state, the license header on each
  `.go` file, `t.Parallel()` in each test and subtest, table tests, doc
  comments with the concurrency contract, no time words in Go comments.
- Golden files change only through `AGENT_TEAM_UPDATE_GOLDEN=1 go test
  ./internal/session/`; read `git diff -- '*testdata*'` before each commit.
- Docs, status lines, the ADR and the backlog change in the same commit as
  the code that they describe.
- Run `/simplify` before each commit, then `make check`. Coverage must not
  drop.
- Commit messages have no attribution lines.
- Session name: `<team>-<member>-<run>`, `<run>` = first 6 hex digits of
  SHA-256 of the session id, for each team (spec section 5).
- Team key: `messages: {hub: <member>}`; null or absent turns messages off;
  a map without `hub`, or a hub that is not a member, is a build error.
- Hook decision JSON: `{"hookSpecificOutput": {"hookEventName":
  "PreToolUse", "permissionDecision": "allow"|"deny",
  "permissionDecisionReason": "<text>"}}`, exit 0 in each case.
- Deny reason: `<member> can send messages only to <names>`, names sorted
  and joined with a comma and a space.
- Live tests use an `at-test-*` core only, behind the `live` build tag.

## Review Focus

1. A higher layer removes the hub member (`lead: null`) but keeps
   `messages`: the build must fail with the hub error, not build a team
   whose members send to nobody. Test in Task 2.
2. A recipient with the identifier that Claude Code adds to a shared name,
   such as `default-lead-3fa2c1 [a1b2]`, must be refused. Test in Task 4.
3. Empty or broken hook input, or a recipient that is not a string, must
   give `deny`, never a crash or an exit code other than 0. Test in Task 4.
4. A session folder path with a space or a single quote must still give a
   working hook command. Test in Task 4.
5. A member whose persona has no prompt text must still get the section
   Hand-offs. Test in Task 3.

---

### Task 1: Live probe of the Claude Code facts

The code depends on facts that the Claude Code docs do not give (spec
section 4). This task finds them by hand and records them. It writes no
product code.

**Files:**

- Modify: `docs/35-member-messages.md` (section 4)
- Scratch: a folder in the session scratchpad, not in the repository

- [ ] **Step 1: Set up two sessions in an `at-test-*` core.** Run `hc` only
  with `HC_SESSION=at-test-msgprobe`. Start two Claude Code sessions with
  `--name at-probe-a` and `--name at-probe-b`, each with `--settings` of a
  file that sets `crossSessionInbound: "accept"` and a `PreToolUse` hook
  with matcher `SendMessage` whose command appends its stdin to a log file
  in the scratch folder and prints an `allow` decision.
- [ ] **Step 2: Send a message from a to b.** Expected: the log holds one
  JSON object. Record the exact `tool_input` keys and the value of the
  recipient key. Record that b starts a turn with the text, with no
  dialog.
- [ ] **Step 3: Change the hook to print `deny` with a reason, and send
  again.** Expected: a reports the reason; b gets nothing.
- [ ] **Step 4: Repeat steps 2 and 3 with `--permission-mode auto` and
  `--permission-mode manual`.** Expected: the same results.
- [ ] **Step 5: Start a third session also named `at-probe-b`, and send to
  `at-probe-b`.** Record the recipient value that the hook sees.
- [ ] **Step 6: Record the facts.** In spec section 4, add a list "Checked
  live on DATE with Claude Code VERSION" with the recipient key, its
  values in steps 2 and 5, and the results of steps 3 and 4. If a fact
  differs from section 4 or section 7, stop and tell the owner before
  Task 2.
- [ ] **Step 7: Stop the probe core and its sessions, then commit the spec
  change.**

```bash
git add docs/35-member-messages.md
git commit -m "Record the live facts of SendMessage for member messages"
```

### Task 2: The team key `messages`

**Files:**

- Modify: `internal/schema/schemas/team.json`, `internal/schema/schemas/team-layer.json`
- Modify: `internal/resolve/team.go` (`Team`, `team`)
- Modify: `library/teams/default.yaml`
- Create: `docs/90-decisions/0014-member-messages.md`; modify
  `docs/90-decisions/0010-team-workflow.md` (status line only),
  `docs/90-decisions/README.md`, `docs/20-config-generator.md` (section 7.4,
  team example and the `messages` rules)
- Test: `internal/resolve/team_test.go`, `internal/schema/schema_test.go`

**Interfaces:**

- Produces: `Team.Hub string`: the hub member name; empty when the team has
  no messages. `ErrHub` and `*HubError{Team, Hub string}` (message
  `team <ref>: messages: hub <name> is not a member`; a missing hub gives
  `Hub: ""` and the message `team <ref>: messages: no hub`).

- [ ] **Step 1: Write the failing tests.** `TestTeamMessages` in
  `internal/resolve/team_test.go`, a table with these cases, using the
  fixture helpers of that file:
  - `messages: {hub: lead}` with members lead and developer: `Hub == "lead"`;
  - no `messages`: `Hub == ""`;
  - base `messages: {hub: lead}`, project patch `messages: null`: `Hub == ""`;
  - base hub lead, patch `members: {lead: null}`: `errors.Is(err, ErrHub)`,
    and `errors.As` gives `Hub == "lead"`;
  - `messages: {hub: nobody}`: `ErrHub`, `Hub == "nobody"`;
  - `messages: {}`: `ErrHub`, `Hub == ""`.
  In `schema_test.go`, add a case that `messages: {hub: 3}` and
  `messages: {hub: lead, other: 1}` fail the team schema.
- [ ] **Step 2: Run them.** `go test ./internal/resolve/ ./internal/schema/ -run 'TestTeamMessages|Schema'`.
  Expected: FAIL (`Hub` undefined).
- [ ] **Step 3: Implement.** Schema: `"messages": {"oneOf": [{"type":
  "null"}, {"type": "object", "properties": {"hub": {"type": "string"}},
  "additionalProperties": false}]}` in both files. In `team`, after the
  members are merged, read `doc["messages"]`; check the hub against the
  member names; set `t.Hub`. Add `messages: {hub: lead}` to
  `library/teams/default.yaml`.
- [ ] **Step 4: Write ADR 0014** with the spec decisions (approach 1, the
  hub rule, session names for each team, the section Hand-offs, the deny
  filter, `crossSessionInbound: "accept"`), `Amends: ADR 0010 (the deny of
  SendMessage and ListAgents, and the relay by the user)`. Mark ADR 0010's
  status line and the index. Update section 7.4 of
  `docs/20-config-generator.md`.
- [ ] **Step 5: Run the tests and `make check`.** Expected: PASS. Golden
  files do not change in this task.
- [ ] **Step 6: Commit** ("Add the team key messages with a hub").

### Task 3: Session names, recipients and the section Hand-offs

**Files:**

- Modify: `internal/resolve/team.go` (`Member`, `member`, `setPrompt`)
- Create: `internal/resolve/handoffs.go`
- Modify: `library/personas/lead.yaml` (step 2), and each core text that
  tells a member to give its report to the user, if any
- Modify: `internal/resolve/persona_test.go` (`leadPhrases`),
  `internal/session/testdata/golden/**` (regenerated)
- Test: `internal/resolve/handoffs_test.go`

**Interfaces:**

- Consumes: `Team.Hub` (Task 2).
- Produces: `Member.SessionName string` (`<team>-<member>-<run>`, always
  set; `<run>` = `hex(sha256(v.SessionID))[:6]`);
  `Member.Recipients []string` (sorted session names that the member can
  send to; nil when the team has no messages; the hub gets each other
  member, every other member gets the hub). `handoffs(t *Team, m *Member)
  string` returns the section text, ending with one newline.

- [ ] **Step 1: Write the failing tests.** `TestHandoffs` (table):
  - team `t` with hub `lead`, members `lead`, `developer`, `reviewer`:
    `lead.Recipients == ["t-developer-RUN", "t-reviewer-RUN"]`,
    `developer.Recipients == ["t-lead-RUN"]`, and each `SessionName` is
    `t-<member>-RUN`, where RUN is the first 6 hex digits of the SHA-256 of
    the session id of the test; two session ids give two RUN values;
  - the same team without messages: `Recipients == nil`, `SessionName`
    still set;
  - the hub section contains `` `t-developer-RUN` `` and "send each member the
    path of its brief by message"; the developer section contains
    "send `t-lead-RUN` one message"; each section with
    messages contains "Do not send a refused message by another path";
  - without messages, the section contains "Tell the user the path of each
    brief and the member that it is for";
  - a member whose persona has no prompt text still gets a prompt that
    starts with `## Hand-offs` (Review Focus 5).
- [ ] **Step 2: Run them.** Expected: FAIL.
- [ ] **Step 3: Implement.** Set `SessionName` and `Recipients` in `team`
  after all members resolve (the hub list needs every member). `setPrompt`
  appends `handoffs(t, m)` after the persona text, separated by one blank
  line. The exact text, with `<...>` filled in:

  With messages, for the hub:

  ```markdown
  ## Hand-offs

  Your Claude session is `<session>`. The members of your team are
  `<s1>`, `<s2>`.
  Send each member the path of its brief by message, for example
  "Your brief is `<path>`." Do not ask the user to pass a brief or a
  report. Each member sends you the path of its report or review by
  message.
  `SendMessage` is a deferred tool: load it with the tool search
  (`select:SendMessage`) before your first message.
  Do not send a refused message by another path, such as `hc send`.
  Report the refusal.
  ```

  With messages, for another member:

  ```markdown
  ## Hand-offs

  Your Claude session is `<session>`. Your team hands work over through
  `<hub>`. When your report or review is written, send `<hub>` one
  message with its path. Send no other message unless your brief says
  so.
  `SendMessage` is a deferred tool: load it with the tool search
  (`select:SendMessage`) before your first message.
  Do not send a refused message by another path, such as `hc send`.
  Report the refusal.
  ```

  Without messages, for each member:

  ```markdown
  ## Hand-offs

  Members do not send messages. The lead tells the user the path of each
  brief and the member that it is for, and the user passes it. Tell the
  user the path of each brief and the member that it is for, if you are
  the lead.
  ```

  In the third text, "the lead" means the member that the persona text
  calls the lead; the text is the same for each member.

  In `library/personas/lead.yaml` step 2, replace the relay text with
  "Hand each brief to its member as the section Hand-offs says." Keep
  the rest of step 2.
- [ ] **Step 4: Update `leadPhrases` and the golden files.** Regenerate
  with `AGENT_TEAM_UPDATE_GOLDEN=1 go test ./internal/session/`; the
  prompts gain the section, the launch scripts do not change yet.
- [ ] **Step 5: Run `make check`.** Expected: PASS.
- [ ] **Step 6: Commit** ("Give each member a session name, its
  recipients and a section Hand-offs"), with the docs: section 8 of
  `docs/30-team-workflow.md` and its lead workflow text, and the status
  line of `docs/35-member-messages.md` ("Partly implemented").

### Task 4: The hook, the settings and the deny filter

**Files:**

- Modify: `internal/claude/claude.go` (`Map`, `Output`)
- Create: `internal/claude/hook.go`, `internal/claude/hook_test.go`
- Modify: `internal/session/session.go` (`member`), golden files
- Modify: `docs/20-config-generator.md` (section 9.1: `--name`, the hook,
  the settings keys, the session folder layout)

**Interfaces:**

- Consumes: `Member.SessionName`, `Member.Recipients` (Task 3).
- Produces: `Output.Hook []byte` (the script; nil when `Recipients` is
  nil). `hookScript(member string, recipients []string) []byte`.

- [ ] **Step 1: Write the failing tests.**
  - `TestMapMessages` in `claude_test.go`: with recipients, `Args`
    contain `--name t-developer-RUN`; `--disallowed-tools` and the settings
    deny contain `ListAgents` and not `SendMessage`, also when the persona
    denies `SendMessage` and not `ListAgents`; the settings have
    `crossSessionInbound: "accept"` and one `hooks.PreToolUse` entry with
    matcher `SendMessage` and command
    `python3 -I '<memberDir>/claude/hooks/send-message.py'`. Without
    recipients: no `hooks` key, no `crossSessionInbound`, the deny list as
    the persona has it, `Hook == nil`.
  - A case with a member folder path that has a space and a single quote:
    the command quotes it so that `sh -c` gets the exact path (Review
    Focus 4).
  - `TestHookScript` in `hook_test.go` runs `python3 -I` on the script
    from `hookScript("t-developer-RUN", []string{"t-lead-RUN"})` with these stdin
    values and checks the decision JSON and exit code 0:
    `{"tool_input": {"to": "t-lead-RUN", "recipient": "t-lead-RUN"}}` gives
    `allow`;
    `"t-reviewer-RUN"` gives `deny` with `t-developer-RUN can send messages only
    to t-lead-RUN`; `"t-lead-RUN [a1b2]"` gives `deny` (Review Focus 2); `""`,
    `not json`, `{}` and a recipient of `3` give `deny` (Review Focus 3).
    Also: `to` and `recipient` that differ give `deny`; only one of the two
    keys gives `deny`. The keys come from spec section 4. Look for an existing test
    that runs `python3` and follow how it finds the program.
- [ ] **Step 2: Run them.** Expected: FAIL.
- [ ] **Step 3: Implement.** `--name` takes `m.SessionName`. When
  `m.Recipients != nil`: filter the deny list, add the settings keys, and
  set `Output.Hook`. The script embeds the member and the recipients as a
  JSON literal, reads stdin with `json.load`, and prints one decision; any
  exception gives `deny`. The session writer writes `Output.Hook` to
  `claude/hooks/send-message.py` (mode `filePerm`) and records its hash.
- [ ] **Step 4: Regenerate the golden files and read the diff.** Expected:
  each launch script has `--name '<team>-<member>'`; the core-only fixture
  (core team `default`, which has a hub) gains the hook, the settings keys
  and the deny change; a fixture without messages changes only in
  `--name` and the section Hand-offs.
- [ ] **Step 5: Run `make check`.** Expected: PASS.
- [ ] **Step 6: Commit** ("Generate the send-message hook of each member
  of a team with messages").

### Task 5: The live test and the closing docs

**Files:**

- Modify: `internal/integration/integration_test.go`
- Modify: `docs/35-member-messages.md` (status "Implemented"),
  `docs/80-development/40-backlog.md` (close the row "Hand the briefs …
  by message"; keep the `hc` second path row), `docs/95-roadmap.md`
  (S2 text: the broker no longer carries the hand-offs), `README.md`
  (step 4: members hand off by message; the user talks to the lead)

- [ ] **Step 1: Write `TestMembersSendMessages`** (build tag `live`,
  an `at-test-*` core, like `TestTeamCoreStartsMember`): build a fixture
  team `t` with members `lead` (hub) and `developer`; start both; tell
  `developer` (RUN from the session id of the test) to send `t-lead-RUN` the text `probe-ok`, and to send `t-other-RUN`
  the text `probe-no`. Expected: the screen of `lead` shows `probe-ok`;
  the developer's screen shows the deny reason; nothing with `probe-no`
  reaches `lead`. Record the Claude Code version in the test log.
- [ ] **Step 2: Run it.** `go test -tags live -run TestMembersSendMessages
  ./internal/integration/`. Expected: PASS. (It cannot fail first: the
  feature exists. Check that it can fail by setting the hub to
  `developer` in a scratch copy: `probe-ok` must not arrive.)
- [ ] **Step 3: Update the docs** listed above.
- [ ] **Step 4: Run `make check`.** Expected: PASS.
- [ ] **Step 5: Commit** ("Check member messages live and close the relay
  row").
