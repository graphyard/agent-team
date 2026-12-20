# ADR 0041: Three built-in plugins are on for each member

- Status: Proposed
- Date: 2026-12-19
- Amends: [ADR 0001](0001-claude-isolation-for-team-members.md) (the built-in
  plugins), [ADR 0002](0002-core-tools.md) (the built-in plugins stay out),
  [ADR 0038](0038-built-in-plugins.md) (which built-in plugins the settings
  turn off)

## Decision

The user decided on 2026-12-19 which plugins are on.

- `settings.json` sets `cc-plugin-privacy@builtin`,
  `cc-plugin-flag-gate@builtin` and `cc-plugin-agents-md@builtin` to `true` in
  `enabledPlugins`, for each member.
- Each other ID of the list of ADR 0038 stays `false`, `cc-plugin-flag` too.
  `cc-plugin-keep-awake` stays off until a later task.
- The two guards, `cc-plugin-sec-default` and `cc-plugin-hipaa-default`, stay
  out of `enabledPlugins`.
- `settings.json` sets the option `instructionFiles` of
  `cc-plugin-agents-md` to `claude-md-or-agents-md`, in `pluginConfigs`. It
  sets no option of the other two.

## Rejected alternatives

- Leave the three out of `enabledPlugins`. Each is on by default, but a
  project file can then turn one off.
- Keep `cc-plugin-flag` on too. ADR 0038 rejected the two flag plugins
  together, because each member then loads two built-in plugins. The gate
  guards something. The other plugin only keeps the value of a flag the same
  for a session, for a plugin that reads a flag.
- Keep `cc-plugin-flag-gate` off, as ADR 0038 does. A plugin that a project
  loads can then read feature flags.
- Set no option of `cc-plugin-agents-md`. The plugin reads its options also
  from the user settings, which a member does not load for its other settings.
  `instructionFiles` can drop the project instructions.

## Rationale

The descriptions below are text of the Claude Code 2.1.353 file. No run
showed what each plugin refuses or limits.

- `cc-plugin-privacy`: "refuses a call that sends the signed-in account's or
  git's email address as a client's identity, and a user-tier plugin's own
  read of the session's identity". A member keeps the login of the user, so
  this guards it.
- `cc-plugin-flag-gate`: "limits `$.flag.value` to built-in and official
  plugins".
- `cc-plugin-agents-md`: it loads `AGENTS.md` as project instructions, by
  default where the project has no `CLAUDE.md`. A project that has only an
  `AGENTS.md` then gives a member its instructions.

Probes with Claude Code 2.1.353 on 2026-12-19:

- With `cc-plugin-privacy` on, the three hooks of `tokeneconomizer` ended with
  exit 0, as they did with it off.
- With `cc-plugin-agents-md` on, a member-like run in a git repository below
  the home folder loaded the `AGENTS.md` of the repository. Its search for
  `CLAUDE.md` found none, although the home folder held `.claude/CLAUDE.md`.
- A run in a folder below `/tmp` that is not a git repository did not report
  the `AGENTS.md`. No run changed only one thing, so the cause is not shown.
- The debug log says that the plugin reads its options from the user
  settings, the `--settings` file and the managed settings, not from a project
  file.

That `--settings` wins over a project file is not shown by a run. It is a live
check of the plan.

## Related

- [Plan, section 13](../80-development/plans/2026-12-19-tdd-skill-plan.md#13-built-in-plugins-o5)
- [Configuration generator design, section 9.1](../20-config-generator.md#91-claude-provider-mapping)
