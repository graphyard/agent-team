# ADR 0001: Claude isolation for team members

- Status: Accepted; amended by [ADR 0002](0002-core-tools.md) (MCP servers of capabilities), [ADR 0010](0010-team-workflow.md) (the launch environment: the `CLAUDE.md` files of added folders, the user `CLAUDE.md`), [ADR 0014](0014-member-messages.md) (inbound messages), [ADR 0016](0016-extra-folders-in-settings.md) (the launch environment: the `CLAUDE.md` files of added folders), [ADR 0038](0038-built-in-plugins.md) (the built-in plugins), [ADR 0041](0041-built-in-plugins-that-stay-on.md) (the built-in plugins), [ADR 0053](0053-start-and-stop.md) (the login, and a config folder of its own)
- Date: 2026-12-09

## Decision

A generated Claude team member keeps the login of the user, but not the
personal setup of the user:

- Agents may read `CLAUDE.md` files, the user's and the repository's. This is
  a decision of the owner, made on 2026-12-09.
- `--setting-sources project,local` excludes the user settings, user plugins
  and user skills.
- `settings.json` turns off each built-in plugin of Claude Code in
  `enabledPlugins`. The list is fixed in the binary and checked against
  Claude Code 2.1.341.
- `settings.json` sets `autoMemoryEnabled: false`. The launch environment
  sets `CLAUDE_CODE_DISABLE_AUTO_MEMORY=1`. The persona `env` cannot change
  this variable.
- The live test `TestClaudeIsolation` checks the init message of Claude Code.
  It must show no plugin other than the persona's, no MCP server, no auto
  memory and no skill of the user.

## Rejected alternatives

- `--bare`: it reads no OAuth login, only `ANTHROPIC_API_KEY` or an
  `apiKeyHelper`. The user would need an API key for each team.
- A separate Claude config folder (`CLAUDE_CONFIG_DIR`): it also drops the
  login. Each team would need its own login.
- Keep `CLAUDE.md` files out: Claude Code loads them under the `project`
  source, and the project source holds the project settings that a team
  needs. The owner accepts the `CLAUDE.md` files.

## Rationale

Before this decision, a live run with Claude Code 2.1.341 showed what loads
with `--setting-sources project,local`:

- the `CLAUDE.md` files of the user and the repository;
- six built-in plugins;
- auto memory from the user's config folder.

User plugins and user skills stayed out. The settings and the variable
above remove the built-in plugins and the auto memory, and the login still
works. A later version of Claude Code can add a built-in plugin. The live
test then fails and names the plugin.

## Related

- [Configuration generator design](../20-config-generator.md), sections 3
  and 9.1
