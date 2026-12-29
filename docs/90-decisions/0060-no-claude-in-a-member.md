# ADR 0060: No member runs claude, and start checks the config of a session

- Status: Accepted
- Date: 2026-12-29
- Amends: [ADR 0044](0044-guard-hook-and-member-boundary.md) (one more rule of the guard),
  [ADR 0053](0053-start-and-stop.md) (what `start` refuses in the Claude config of a session)

## Decision

The owner decided the scope on 2026-12-29: refuse `claude` for each member, except
`claude --version`, and check the config of a session before a start.

- **The rule `claude` of the guard.** It refuses the program `claude` for each member,
  and each change of `CLAUDE_CONFIG_DIR`, also its removal. Only the exact call
  `claude --version` passes. The
  [design of the guard](../20-config-generator.md#the-guard-and-the-member-boundary)
  has the forms, and the known kinds of forms that the rule does not cover.
- **The check of `start`.** `start` refuses a Claude config of the session that has an MCP
  server, a hook, a plugin, or a trusted folder that the build did not name, and an older
  config file `.config.json`, which Claude Code can take in place of `.claude.json`. The
  [design of `start`](../40-orchestrator.md#52-commands) has the keys. The
  error names the file and the key, and no value, because a server entry can hold a
  secret. The user then builds a new session, which gets a new config.
- **Exact keys.** The check reads the keys with their exact case.
- **No rule of the guard for `settings.json` of the session config.** A member does
  not read this file ([probe](../10-research/50-start-stop-probes.md#the-settings-file-of-the-config-folder)).

## Rejected alternatives

- **A list of allowed keys in the config.** Claude Code adds keys of its own. The configs of
  six sessions of one team had 33 different keys at the top. A new version with one more
  key would stop each second start.
- **A new config at each start.** It drops what Claude Code wrote there since the first
  start, and it hides a change that a person has to see.
- **Also let `claude -v` and `claude --help` pass.** In 12183 past Bash calls of one team,
  `claude --version` came five times and `claude --help` one time. One form is easier to
  check than a list.
- **A Go struct for the keys.** `encoding/json` takes two keys that differ only in case as
  one field. So `mcpservers` with `null` behind a full `mcpServers` would hide the server,
  and `hastrustdialogaccepted` with `false` behind `hasTrustDialogAccepted` with `true`
  would hide a trust.

## Rationale

`claude mcp add -s user` writes a program into a Claude config, and the next session that
reads this config starts it. With `CLAUDE_CONFIG_DIR` set to the folder of the user, or
with no value, that is the config of the user. The guard protected these files only from a
direct write, and the program `claude` writes them itself.

A second start of a session keeps the config of the first one. So a server that a member
wrote there would come back with the next start. A member has the flag
`--strict-mcp-config`. Nobody checked with a run whether that flag stops such a server, so
the check does not rely on it.

`start` also checks `settings.json`. A second start keeps this file with the rest of the
config. A member does not read it, but a `claude` that a hook or a plugin starts gets the
same folder, and nothing makes it start with the flags of a member.

Both parts stop a mistake or a wrong text. They are no boundary: a script that a member
runs can still call `claude`.

## Related

- [Generator design](../20-config-generator.md#the-guard-and-the-member-boundary): section 9.1
- [Orchestrator and team runs](../40-orchestrator.md#52-commands): section 5.2
- [Security review of 2026-12-24](../10-research/50-reviews-2026-12-24/security-review.md): P1-4 and P2-5
