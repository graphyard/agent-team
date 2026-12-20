# ADR 0014: Messages between members

- Status: Accepted; amended by [ADR 0018](0018-review-rules-in-core.md) (the hand-off text names the verdict), [ADR 0020](0020-replies-and-general-core.md) (the reason for a `uds:` address, the reply by session name), [ADR 0035](0035-auto-mode-and-named-deny-rules.md) (the error for a project root with a glob character comes also with a tool rule that holds the root, not only with the message rules), [ADR 0044](0044-guard-hook-and-member-boundary.md) (the command of the send-message hook)
- Date: 2026-12-13
- Amends: [ADR 0001](0001-claude-isolation-for-team-members.md) (inbound
  messages)
- Amends: [ADR 0002](0002-core-tools.md) (the deny list of each
  member: the build adds `SendMessage`, `ListAgents` and the `Edit` rules)
- Amends: [ADR 0004](0004-inline-prompts.md) (the empty final prompt: each
  prompt ends with the generated section Hand-offs)
- Amends: [ADR 0010](0010-team-workflow.md) (the deny of `SendMessage` and
  `ListAgents`, the relay by the user, and the git `--output` deny)

## Decision

The owner decided on 2026-12-13 that members hand work to each other by
message, and that a hook, not the prompt, enforces who can send a message
to whom. The design is in [Messages between members](../35-member-messages.md).

- Approach 1: `agent-team build` writes a hook script for each member with
  recipients in a team with `messages`. The script holds the names that the
  member can send to. It needs only `python3`. The session folder stays the
  whole contract.
- The hub rule: a team key `messages: {hub: <member>}`. The hub can send to
  each member, and each other member can send only to the hub. A hub that is
  not a member, or a `messages` key without a hub, is an error of the build
  (`ErrHub`, `*HubError`). No `messages` key, or `messages: null`, means no
  member can send. The core team `default` sets `messages: {hub: lead}`.
- Session names: each member of each team runs as the Claude session
  `<team>-<member>-<run>`, where `<run>` is the first 6 hex digits of the
  SHA-256 of the session id. The run part keeps two runs of a team apart:
  when two sessions share a name, Claude Code can deliver a message to the
  session that the sender wrote to before. The hook sees only the bare name.
- The hook reads `type`, `recipient_kind`, `to` and `recipient` from
  `tool_input`. `type` must be `"message"` and `recipient_kind` must be
  `"name"`. `to` and `recipient` must be strings and equal, and the value
  must be in the list of allowed names. Each other input is denied. A
  name that Claude Code extends with an identifier, such as
  `default-lead-3fa2c1 [aba80f]`, does not match, so the hook refuses it.
- A section "Hand-offs" ends the prompt of each member of each team and
  says how to hand work over. In a team with `messages`, it names the
  session names. The persona text points at the section.
- A build filter on the deny list of each member of a team with `messages`
  that has recipients removes `SendMessage`, and adds `ListAgents` and an
  `Edit` rule for the session folder, so that the member cannot change the
  hook or the settings of any member with a built-in file tool of Claude
  Code. It also adds an `Edit` rule for `.claude/settings.json` and
  `.claude/settings.local.json` in the project root and in each worktree of
  the work root, so that the member cannot turn off the hook with
  `disableAllHooks` through such a tool. Each other way that a member runs
  code, such as `Bash`, can still change these files. A project root with a
  glob character that changes these rules (`*`, `?`, `[`, `]`, `\`) is then
  an error (`ErrRootChar`, `*RootCharError`). A comma stays allowed: inside
  `Edit(...)` it does not split the rule. No persona names `SendMessage`
  or `ListAgents`: the build sets both for each member, so the core
  personas and the project personas do not list them (owner decision of
  2026-12-13, after the simplify review).
- The build adds `SendMessage` and `ListAgents` to the deny list of each
  member without recipients, also when its persona deny list does not
  name them.
- The settings of each member with recipients have
  `crossSessionInbound: "accept"`. This lets each local Claude session of
  the user send into the member.
- The hook command is `python3 -I '<path>' || exit 2`, so that a failure
  of `python3` blocks the call.
- Each core persona that allows `Bash(git log:*)`, `Bash(git show:*)` and
  `Bash(git diff:*)` also denies `Bash(git * --output*)`. Without it, a
  member writes any file with `--output=<file>`, also the hook, with no
  question. The live check is in
  [Messages between members](../35-member-messages.md#4-facts-from-claude-code).

## Rejected alternatives

- A rule that only the prompt enforces (ADR 0010).
- An `agent-team hook` command: each member then depends on the binary at
  run time, so a rebuilt or moved binary changes a running team.
- A fixed hub with no team setting: the S2 orchestrator and product-manager
  personas need another shape.
- Keep the relay by the user: in the dogfood runs it is most of the work of
  the user.

## Rationale

A hook that checks each `SendMessage` call limits the recipients, which no
permission rule can do. A team setting keeps the shape of the rules in the
team file, so S2 can change the hub or add shapes. The run part of the
session name makes the hook comparison exact.

## Related

- [ADR 0001](0001-claude-isolation-for-team-members.md)
- [ADR 0002](0002-core-tools.md)
- [ADR 0004](0004-inline-prompts.md)
- [ADR 0010](0010-team-workflow.md)
- [Messages between members](../35-member-messages.md)
- [Configuration generator, section 7.4](../20-config-generator.md#74-team)
