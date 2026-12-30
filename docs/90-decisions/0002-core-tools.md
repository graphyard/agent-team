# ADR 0002: Core tools

- Status: Accepted; amended by [ADR 0003](0003-tool-sources.md) (plugin copies, updates, the codegraph command), [ADR 0008](0008-provider-neutral-base-persona.md) (the tool rules of capabilities), [ADR 0010](0010-team-workflow.md) (the reserved env variables), [ADR 0011](0011-generated-gitignore.md) (how git ignores `state/`), [ADR 0014](0014-member-messages.md) (the deny list of each member: the build adds `SendMessage`, `ListAgents` and the `Edit` rules), [ADR 0016](0016-extra-folders-in-settings.md) (the reserved env variables), [ADR 0041](0041-built-in-plugins-that-stay-on.md) (the built-in plugins), [ADR 0062](0062-a-login-for-the-judge.md) (which program makes the model call of the loop guard, and with which login; the reserved env variables)
- Date: 2026-12-09
- Amends: [ADR 0001](0001-claude-isolation-for-team-members.md) (MCP servers
  of capabilities)

## Decision

Every generated agent gets the plain-english and TokenEconomizer plugins and
the codegraph MCP server, from the core library. TokenEconomizer state is
separate for each team. These are decisions of the owner, made on
2026-12-09. A review of the plan found defects, and the owner decided the
points of the section "Core tools" below on 2026-12-10.

The capability format grows so that a capability can give these tools:

- `mcp_servers` changes from a list of names to a map of server name to
  `{command, args, env, always_load}`. `command` is required. The servers
  go into `claude/mcp.json`, with `always_load` written as `alwaysLoad`.
  The flags stay `--mcp-config` and `--strict-mcp-config`.
- Two capabilities that define the same server name with different settings
  fail the build. The error names both capabilities.
- `env` adds variables to the launch script. `{{...}}` variables are filled
  in, also in the `command`, `args` and `env` of the MCP servers. A
  persona's `env` wins over a capability's. Neither can set
  `DISABLE_AUTOUPDATER` or `CLAUDE_CODE_DISABLE_AUTO_MEMORY`: a capability
  `env` that sets one fails the build, and a persona value for one is
  replaced by the fixed value.
- Two capabilities of one member that set the same `env` variable to
  different values fail the build. The error names both capabilities.
- `tools.allow` and `tools.deny` merge into the lists of the persona: the
  union, sorted. This also sorts the lists of a persona without
  capabilities. An `mcp__<server>__<tool>` rule is valid when a capability
  of the persona defines `<server>` or the broker does. A bad rule of a
  capability names the capability file.
- A capability with no mapping for the provider of the persona is valid
  when it has `mcp_servers`, `env` or `tools`. These keys do not depend on
  the provider. A capability with none of them and no mapping fails the
  build, as before.
- `manifest.json` and `agent-team explain` show the effective configuration
  of each member: the capabilities, tool rules, env and MCP servers as the
  member gets them from its persona and its capabilities together.
- A new variable `{{team.state_dir}}` is
  `<repo.path>/.agent-team/state/<team name>`. `state/` is git-ignored like
  `sessions/`. The build does not create or write it.
- `explain` and `validate` write no session. They show `{{session.id}}` and
  `{{session.dir}}` as these placeholders, not as an empty or made-up path.

### Core tools

The core library copies the two plugins at fixed commits and ships three
capabilities, `plain-english`, `tokeneconomizer` and `codegraph`.

- The core tools are always on. The core `library.yaml` lists
  `core_tools: [plain-english, tokeneconomizer, codegraph]`, and only a
  library named `core` can list `core_tools`. The generator adds these
  capabilities to each member as `core:<name>`, after the capabilities of
  the persona, whatever list a layer sets. The `base` persona does not list
  them.
- A persona layer turns one off by name with a map:
  `core_tools: {codegraph: false}`. The map merges like other maps. A name
  that is not a core tool fails the build with `unknown core tool <name>`.
- A core tool is known by its file in the core library, not by the name
  that a list uses. A persona that lists a core tool itself, as
  `codegraph` or `core:codegraph`, gets it once, as a core tool. The
  opt-out removes it also from such a list, so `core_tools` is the only way
  to drop a core tool, and a persona can never load one without the env
  precedence of a core tool.
- The `env` of a core tool wins over the persona `env`. A persona value for
  such a variable is replaced, as for the two fixed variables.
- TokenEconomizer keeps its state for each team in
  `{{team.state_dir}}/tokeneconomizer`, so it builds up across sessions. It
  sets `TE_MICROSKILLS: envfacts` (facts from the environment, no model
  call), keeps the loop guard on (the upstream default; its judge makes
  small `claude -p --safe-mode` calls on `haiku`), sets
  `TE_TOOLPRUNE: "off"` and `PYTHONDONTWRITEBYTECODE: "1"`.
- plain-english gives skills only. No output style is set.
- codegraph runs as `codegraph serve --mcp --no-telemetry` with
  `always_load: true`.
- The TokenEconomizer plugin is the upstream `plugin/` folder, copied with
  symbolic links followed, with the root `LICENSE` added. Its slash commands
  `toolprune` and `untool` are left out. plain-english keeps `LICENSE` and
  `THIRD_PARTY_NOTICES.md`. `library/plugins/SOURCES.md` records each change
  to upstream and the file count. `README.md` gets a third-party section.
  Windows launchers are out of scope.
- The session folder has one copy of each plugin folder for each machine,
  `machines/<machine>/plugins/<library>/<name>/`, which the members of the
  machine share. A copy keeps the mode of each source file. `manifest.json`
  records one hash for each copy, under `plugins`: the SHA-256 of its
  listing (path, mode and SHA-256 of each file, sorted). So a project
  plugin, which has no version, is recorded too.
- The core cache writes a file that starts with `#!` as `0755`, and each
  other file as `0644`. The name of the core cache folder ends with a
  format tag (`f2`), so that a folder that an older rule wrote is not used.
- A golden tree shows each plugin folder as one listing file of path, mode
  and SHA-256, not the files. A test shows that the listing changes when a
  file changes.
- `.gitignore` lists `__pycache__/`, `*.pyc` and `.DS_Store`. A test checks
  that the embedded core holds none of them. `.gitattributes` sets `-text`
  on `library/plugins/**`, so that git does not change their line endings.

This ADR amends ADR 0001 in one point. ADR 0001 says that the live test must
show no MCP server. A member now has exactly the MCP servers of its
capabilities, and the live test expects exactly those servers. The rest of
ADR 0001 holds: user plugins, user skills, user MCP servers, the built-in
plugins and auto memory stay out.

## Rejected alternatives

- Fetch the plugins from GitHub at `lock` time: not offline, and it needs a
  new kind of library source for repositories that are not agent-team
  libraries.
- Share the user's `~/.tokeneconomizer`: the owner chose separate state.
- Load the user's installed plugins: breaks the isolation of section 3 of
  the design and ADR 0001.
- The core `base` persona lists the three capabilities: a persona that sets
  its own `capabilities` list replaces the list and silently loses all
  three, because lists replace (section 8 of the design).
- A union merge for `capabilities` with a removal form: it changes a merge
  rule for one key, and a removal form is a new syntax. A map of core tools
  merges with the rules that exist.
- TokenEconomizer state in the session folder: each build starts with
  empty state, so the loop guard and the facts never build up.
- One plugin copy for each member: five members copy about 1.5 MB five
  times, and the build of section 11 misses its 200 ms target with
  `-race`. Hard links from the cache depend on the file system; a new
  target needs a new measurement rule.
- Golden trees with the full plugin files: about four copies of the plugins
  in the goldens, and each plugin update changes all of them.
- Let a persona turn tool pruning back on: pruning writes the repository's
  `.claude/settings.local.json`.

## Rationale

The tools must be the same for each agent and each machine, so they come
from the core library and not from the user's setup. A copy at a fixed
commit works offline and gives the same bytes in each build. To update a
plugin, copy the new version and release agent-team.

A capability is the unit that a persona lists and a project layer can
remove. An MCP server, its environment and the tool rules that it needs
belong together, so one capability defines all of them. A conflict between
two server definitions, or two values of one variable, is a build error,
because a silent choice depends on the order of the capabilities and could
start the wrong program.

The approved `codegraph` capability has no provider mapping. It gives only
an MCP server and a tool rule, so it needs no `claude:` key.

The persona alone no longer tells what a member gets. The manifest and
`explain` show the effective values, so that a reader can see each tool
rule, variable and server without reading `launch`, `settings.json` and
`mcp.json`.

TokenEconomizer tool pruning writes deny rules into the repository's
`.claude/settings.local.json`, which the user's own sessions also read, so
it is off, and a core tool env wins over the persona env so that a persona
cannot turn it on.

The core tools are a separate list, not part of the `capabilities` list, so
that the ordinary way to add a capability does not remove them. The opt-out
names the tool, and an unknown name fails, so a typing error does not keep a
tool silently on.

`go:embed` keeps no file modes, and a hook script that is not executable
fails at each session start. The core cache sets the modes, and the format
tag makes sure that a cache from an older rule is written again. `all:`
embeds files that git ignores, such as `__pycache__`, so one version could
have two core hashes and give a false "core changed" error; the ignore list
and the test prevent this.

## Related

- [Configuration generator design](../20-config-generator.md), sections
  7.2, 7.6, 7.7, 8, 9, 9.1, 9.2, 9.4, 10, 11 and 12
- [ADR 0001](0001-claude-isolation-for-team-members.md): Claude isolation for
  team members

## Notes

- 2026-12-23: the test of the 200 ms target measures without `-race` since this change (the time of the rejected alternative "One plugin copy for each member" was not measured again), by `B-230`.
