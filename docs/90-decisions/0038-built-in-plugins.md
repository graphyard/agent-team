# ADR 0038: The built-in plugins that the settings turn off

- Status: Accepted; amended by [ADR 0041](0041-built-in-plugins-that-stay-on.md) (which built-in plugins the settings turn off)
- Date: 2026-12-18
- Amends: [ADR 0001](0001-claude-isolation-for-team-members.md) (the built-in
  plugins)

## Decision

The owner decided this on 2026-12-18.

- `settings.json` turns off each built-in plugin that Claude Code 2.1.351 is
  known to have, except the two guards of organizations. The list is fixed in
  the binary.
- The two guards are `cc-plugin-sec-default` and `cc-plugin-hipaa-default`.
  An organization that needs them controls them.
- An interactive session loads more built-in plugins than `claude -p` and
  `claude plugin list` show. So the live test `TestClaudeIsolation`, which runs
  `claude -p`, sees only a part of them.
- A manual check on each Claude Code update looks for later built-in plugins.
  It reads the `/plugin` view of a member, and it searches the Claude Code file
  for `cc-plugin-` names. The steps are in the
  [backlog](../80-development/40-backlog.md).

## Rejected alternatives

- Keep `cc-plugin-flag` and `cc-plugin-flag-gate` on. `cc-plugin-flag-gate`
  then still limits feature flags to official plugins. But each member loads
  two built-in plugins.
- Turn off only the plugins that `claude -p` shows. Members are interactive
  sessions, and they then keep at least the nine plugins that were on and that
  only `/plugin` showed.
- Turn off all seven plugins that no view showed. Two of them are the guards.
- An automatic interactive test. It has to start an interactive session and
  read its `/plugin` view from the screen. The owner chose a manual check.

## Rationale

The probes ran on 2026-12-18, with Claude Code 2.1.351 unless a text names
another version. Each command form shows a different part of the built-in
plugins.

[ADR 0001](0001-claude-isolation-for-team-members.md) says that the live test
fails and names a new built-in plugin. That is true only for a plugin that
`claude -p` loads. So a person also reads the `/plugin` view on each update.
No view showed seven of the IDs that `claude plugin disable` accepted. A search
of the Claude Code file for `cc-plugin-` names shows each of the seven, but not
each built-in plugin: the [backlog](../80-development/40-backlog.md) gives the
command and its limits. So the manual check can miss a plugin that no view
shows and that the search does not show.

### `claude plugin list --json`

It lists eight built-in plugins: `agents-md`, `flag-gate`, `flag`,
`plugin-authoring`, `privacy`, `telemetry`, `verbs` and `you-should-know`.
Only `you-should-know` is off by default. The command does not list `easel`.
It describes the two flag plugins:

- `cc-plugin-flag-gate@builtin`, "Plugin feature flags": "Limits flags to
  official plugins";
- `cc-plugin-flag@builtin`, "Steady feature flags": "Keeps a flag the same all
  session".

### `claude -p`

The init message of `claude -p --output-format stream-json` names the loaded
plugins. The run had `--setting-sources project,local`, `--strict-mcp-config`
and `enabledPlugins` in `--settings`. "The six" are the six plugins that the
settings turned off before this decision.

| Set to `false` | Loaded |
|---|---|
| none | `agents-md`, `telemetry`, `privacy`, `plugin-authoring`, `flag-gate`, `flag`, `verbs` |
| the six | `flag-gate`, `flag` |
| the six and `cc-plugin-flag@builtin` | `flag-gate` |
| the six and `cc-plugin-flag-gate@builtin` | `flag` |
| the six and both of these | none |
| the six, `flag@builtin` and `flag-gate@builtin` | `flag-gate`, `flag` |

So `enabledPlugins` turns off each of the two flag plugins, by its ID with
`cc-plugin-`.

### `/plugin` in an interactive member

The member was idle, and its settings turned off the six. These were on:
Buddy, Example prompts, Spinner tips, Tab title mark, Terminal progress, btw,
Diff, Extras, Claude Platform, Plugin feature flags and Steady feature flags.
The six were off: AGENTS.md, Easel, Plugin authoring, Plugin telemetry,
Privacy and Spinner verbs. You should know, which is off by default, was off
too. Nine of the plugins that were on did not show in the two forms before.

### `claude plugin disable <id> --scope local`

This command accepts the ID of a built-in plugin, and refuses another name
with "not a built-in plugin". It accepted these IDs:

| Display name | ID |
|---|---|
| Buddy | `cc-plugin-buddy@builtin` |
| Example prompts | `cc-plugin-example-prompts@builtin` |
| Spinner tips | `cc-plugin-tips@builtin` |
| Tab title mark | `cc-plugin-title-mark@builtin` |
| Terminal progress | `cc-plugin-terminal-progress@builtin` |
| btw | `cc-plugin-btw@builtin` |
| Diff | `cc-plugin-diff@builtin` |
| Extras | `cc-plugin-promos@builtin` |
| Claude Platform | `claude-platform@builtin` |

The details pages of Extras and Claude Platform show their IDs. Claude
Platform has no `cc-plugin-` prefix, and the command refused the name with the
prefix. The command also accepted seven IDs that no view showed:
`cc-plugin-hipaa-default`, `cc-plugin-keep-awake`, `cc-plugin-mermaid`,
`cc-plugin-mods-guide`, `cc-plugin-plan`, `cc-plugin-responsive-mode` and
`cc-plugin-sec-default`.

### The generated list

The probes of the sections before ran before the change. None of them turned
off the 23 names together, and the interactive member had only the six off.
Later runs used the generated list. The live test built it from the code of the
change, and the other runs took `enabledPlugins` from a golden `settings.json`
of the change.

- In an interactive session, `/plugin` showed no built-in plugin as on, and no
  built-in plugin outside the 23. The list scrolled, so the captures hold only
  17 of the 23 names, each one off. Diff is not one of the 17.
- The plugin check of `TestClaudeIsolation`, which runs `claude -p`, gave no
  error. The test failed on another check, because `resolve.KnownTools` did
  not hold the tool `SavePlugin`. The list holds it now, and members keep the
  tool. The [backlog](../80-development/40-backlog.md) holds the decision on a
  deny rule for it.
- Claude Code 2.1.346 and 2.1.348, with `claude -p` and a new, empty config
  folder, loaded no plugin. They gave no message about the names that they do
  not know.

## Related

- [ADR 0001: Claude isolation for team members](0001-claude-isolation-for-team-members.md)
- [Configuration generator design](../20-config-generator.md#91-claude-provider-mapping)
- [Backlog](../80-development/40-backlog.md)
