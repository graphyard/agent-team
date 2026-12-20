# ADR 0041: Three built-in plugins are on for each member

- Status: Proposed
- Date: 2026-12-19
- Amends: [ADR 0001](0001-claude-isolation-for-team-members.md) (the built-in
  plugins), [ADR 0002](0002-core-tools.md) (the built-in plugins stay out),
  [ADR 0035](0035-auto-mode-and-named-deny-rules.md) (the files that members
  must not edit, only with the second proposed point),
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

Two points are proposed, and the user has not decided them.

- `settings.json` sets the option `instructionFiles` of
  `cc-plugin-agents-md` to `claude-md-or-agents-md`, in `pluginConfigs`. It
  sets no option of the other two.
- `lead`, `developer`, `reviewer` and `adversarial-reviewer` deny an `Edit` of
  `AGENTS.md` in the three folders of the work folder where they deny
  `CLAUDE.md`. No rule names `.claude/AGENTS.md`.

### Boundaries and rules

This table has the rules of the second proposed point. It reads as the table
of [ADR 0035](0035-auto-mode-and-named-deny-rules.md#boundaries-and-rules),
whose decision text stays as it is.

| Persona | Boundary | Rule or reason |
|---|---|---|
| `lead`, `developer`, `reviewer`, `adversarial-reviewer` | an `AGENTS.md` above a worktree | `Edit(/{{team.work_dir}}/AGENTS.md)`, `Edit(/{{team.work_dir}}/*/AGENTS.md)` and `Edit(/{{team.work_dir}}/*/worktrees/AGENTS.md)`. No rule uses `**`, which also names the `AGENTS.md` of a repository in a worktree |
| `lead`, `developer`, `reviewer`, `adversarial-reviewer` | an `AGENTS.md` in another folder of a task folder | not expressible: a pattern cannot say "not in `worktrees/`" |
| `process-steward` (this project) | an `AGENTS.md` above a worktree | the three rules of the four core personas |

## Rejected alternatives

- Leave the three out of `enabledPlugins`. Each is on by default, but a
  project file is then expected to turn one off.
- Keep `cc-plugin-flag` on too. ADR 0038 rejected the two flag plugins
  together, because each member then loads two built-in plugins. The gate
  guards something. The other plugin only keeps the value of a flag the same
  for a session, for a plugin that reads a flag.
- Keep `cc-plugin-flag-gate` off, as ADR 0038 does. By its description, a
  plugin that a project loads can then read feature flags.
- Set no option of `cc-plugin-agents-md`. The debug log of a probe names the
  user settings as one place of the options, and the file of Claude Code has a
  value, `managed-only`, that drops the project instructions. Whether a member
  reads its user settings there is not shown.
- Add the rows to the table of ADR 0035. An accepted ADR keeps its decision
  text.
- Deny `.claude/AGENTS.md` too. No rule denies `.claude/CLAUDE.md` in the work
  folder, so the two go together or not at all.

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

The cost: a project with an `AGENTS.md` that is for other tools only cannot
turn the plugin off, because the generated settings are to win over a project
file. Its way out is a `CLAUDE.md`.

The deny rules keep a closed path closed. Claude Code loads no `CLAUDE.md`
from the work root, which a member gets from `additionalDirectories` (a probe,
[team workflow design, section 7](../30-team-workflow.md#7-personas)), and the
`CLAUDE.md` rules hold if that changes. The new rules do the same for an
`AGENTS.md`.

Probes with Claude Code 2.1.353 on 2026-12-19:

- With `cc-plugin-privacy` on, the three hooks of `tokeneconomizer` ended with
  exit 0, as they did with it off.
- With `cc-plugin-agents-md` on, a member-like run in a git repository below
  the home folder loaded the `AGENTS.md` of the repository. Its search for
  `CLAUDE.md` found none, although the home folder holds `.claude/CLAUDE.md`.
  Why is not shown.
- A run in a folder below `/tmp` that is not a git repository did not report
  the `AGENTS.md`. No run changed only one thing, so the cause is not shown.
- The debug log says that the plugin reads its options from the user
  settings, the `--settings` file and the managed settings, not from a project
  file.

A live check must still show each of these:

- the `--settings` file wins over a project file and over the user settings;
- the option has an effect;
- the plugin reads parent folders, and a `CLAUDE.md` there stops the load;
- the configuration folder of the user and an added folder give no
  `AGENTS.md`.

The checks and what follows from each result are in the plan. When a check
shows that the option has no effect, the option goes.

## Related

- [Plan, section 13](../80-development/plans/2026-12-19-tdd-skill-plan.md#13-built-in-plugins-o5)
- [Plan, section 13.6](../80-development/plans/2026-12-19-tdd-skill-plan.md#136-live-checks-of-the-user),
  the live checks
- [Configuration generator design, section 9.1](../20-config-generator.md#91-claude-provider-mapping)
