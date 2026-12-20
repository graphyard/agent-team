# ADR 0041: Three built-in plugins are on for each member

- Status: Accepted
- Date: 2026-12-19
- Amends: [ADR 0001](0001-claude-isolation-for-team-members.md) (the built-in
  plugins), [ADR 0002](0002-core-tools.md) (the built-in plugins stay out),
  [ADR 0035](0035-auto-mode-and-named-deny-rules.md) (the files that members
  must not edit),
  [ADR 0038](0038-built-in-plugins.md) (which built-in plugins the settings
  turn off)

## Decision

The user decided each point on 2026-12-19.

- `settings.json` sets `cc-plugin-privacy@builtin`,
  `cc-plugin-flag-gate@builtin` and `cc-plugin-agents-md@builtin` to `true` in
  `enabledPlugins`, for each member.
- Each other ID of the list of ADR 0038 stays `false`, `cc-plugin-flag` too.
  `cc-plugin-keep-awake` stays off until a later task.
- The two guards, `cc-plugin-sec-default` and `cc-plugin-hipaa-default`, stay
  out of `enabledPlugins`.

- `settings.json` sets the option `instructionFiles` of
  `cc-plugin-agents-md` to `claude-md-or-agents-md`, in `pluginConfigs`. The
  option governs the `CLAUDE.md` of a project too, which is a reason for the
  pinned value. It sets no option of the other two.
- `lead`, `developer`, `reviewer` and `adversarial-reviewer` deny an `Edit` of
  `AGENTS.md` in the three folders of the work folder where they deny
  `CLAUDE.md`. No rule names `.claude/AGENTS.md`.
- The work lands before the check L8, which reads the `/plugin` view of a
  member in a team. L8 runs at the first team restart after the landing.

### Boundaries and rules

This table has the deny rules of the last point. It reads as the table
of [ADR 0035](0035-auto-mode-and-named-deny-rules.md#boundaries-and-rules),
whose decision text stays as it is.

| Persona | Boundary | Rule or reason |
|---|---|---|
| `lead`, `developer`, `reviewer`, `adversarial-reviewer` | an `AGENTS.md` above a worktree | `Edit(/{{team.work_dir}}/AGENTS.md)`, `Edit(/{{team.work_dir}}/*/AGENTS.md)` and `Edit(/{{team.work_dir}}/*/worktrees/AGENTS.md)`. No rule uses `**`, which also names the `AGENTS.md` of a repository in a worktree |
| `lead`, `developer`, `reviewer`, `adversarial-reviewer` | an `AGENTS.md` in another folder of a task folder | not expressible: a pattern cannot say "not in `worktrees/`" |
| `process-steward` (this project) | an `AGENTS.md` above a worktree | the three rules of the four core personas |

## Rejected alternatives

- Leave the three out of `enabledPlugins`. Each is on by default, and a
  project file can then turn `cc-plugin-agents-md` off (Claude Code 2.1.353,
  check L4). The same file did not turn off `cc-plugin-privacy` or
  `cc-plugin-flag-gate` (2.1.353, check L4), and why is not shown.
- Keep `cc-plugin-flag` on too. ADR 0038 rejected the two flag plugins
  together, because each member then loads two built-in plugins. The gate
  guards something. The other plugin only keeps the value of a flag the same
  for a session, for a plugin that reads a flag.
- Keep `cc-plugin-flag-gate` off, as ADR 0038 does. By its description, a
  plugin that a project loads can then read feature flags.
- Set no option of `cc-plugin-agents-md`. The debug log of a probe names the
  user settings as one place of the options, and the value `managed-only` drops
  the `AGENTS.md` of a project (2.1.353, check L7b) and the `CLAUDE.md` of a
  project (2.1.353, check L7f). Whether a member with no pinned value reads its user settings there is
  not shown.
- Add the rows to the table of ADR 0035. An accepted ADR keeps its decision
  text.
- Deny `.claude/AGENTS.md` too. No rule denies `.claude/CLAUDE.md` in the work
  folder, so the two go together or not at all.

## Rationale

The descriptions below are text of the Claude Code 2.1.353 file. No run
showed what `cc-plugin-privacy` or `cc-plugin-flag-gate` refuses or limits.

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
turn the plugin off, because the generated settings win over a project file
(2.1.353, check L4). Its way out is a `CLAUDE.md`.

The deny rules keep a closed path closed. Claude Code loads no `CLAUDE.md`
from the work root, which a member gets from `additionalDirectories` (a probe,
[team workflow design, section 7](../30-team-workflow.md#7-personas)), and the
`CLAUDE.md` rules hold if that changes. The new rules do the same for an
`AGENTS.md`, which an added folder did not give either (2.1.353, check L5).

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

### Live checks

The user ran the checks L1 to L7 of the plan with Claude Code 2.1.353 on
2026-12-19. Each result below is of that version. Each run of L2 to L7 is
`claude -p` with the settings of a member, changed where the text says so.

- L1: `TestClaudeIsolation` passes. So `claude -p` loads the three, and no
  other built-in plugin.
- L2: the `AGENTS.md` of a project and of its parent folder load. A
  `CLAUDE.md` in the parent folder stops the load of both.
- L3: the configuration folder that `CLAUDE_CONFIG_DIR` named gave no
  `AGENTS.md`. `~/.claude` gave none either, with the project below the home
  folder. No run had `CLAUDE_CONFIG_DIR` unset.
- L4: a project file set the three to `false` and `cc-plugin-verbs` to `true`.
  With the settings of a member, the three loaded and `cc-plugin-verbs` did
  not. With no `enabledPlugins` in the settings, the same file turned off
  `cc-plugin-agents-md`, and not `cc-plugin-privacy` or `cc-plugin-flag-gate`.
  Why is not shown. So L4 does not show that a project file can turn off one of
  these two, or that the generated value protects them.
- L5: an `AGENTS.md` in an added folder did not load, also after a `cd` into
  the folder and a read there.
- L6: a folder below the home folder that is not a git repository gave its
  `AGENTS.md`.
- L7: the option has an effect, by the ID `cc-plugin-agents-md@builtin`, so it
  stays. `managed-only` in the `--settings` file dropped the `AGENTS.md` of
  one project (L7b) and the `CLAUDE.md` of another (L7f). The generated value in `--settings` won over
  `managed-only` in the user settings for an `AGENTS.md`. That it also wins for
  a `CLAUDE.md` is an inference. What a member gets with no pinned value and
  `managed-only` in the user settings is not shown.
- L7, a side effect: while `managed-only` was in the user settings, a session
  of the user that ran read its instructions again and dropped both `CLAUDE.md`
  files of the user. So a change of this option in the user settings can reach a
  session that runs. Nobody saw what a member that runs does.
- L8 did not run. No run shows which built-in plugins a member in a team loads
  with these settings.

The default plugins, from the control runs of L4: with no `enabledPlugins` and
no project file, `claude -p` loaded `agents-md`, `telemetry`, `privacy`,
`plugin-authoring`, `flag-gate`, `flag`, `verbs` and `easel`, each with the
prefix `cc-plugin-`. [ADR 0038](0038-built-in-plugins.md) lists seven of them
for 2.1.351, without `easel`. The run with the project file had no `easel`,
although the file does not name it, and why is not shown. The generated
settings turn `easel` off.

The commands of the checks are in the plan, section 13.6.

## Related

- [Plan, section 13](../80-development/plans/2026-12-19-tdd-skill-plan.md#13-built-in-plugins-o5)
- [Plan, section 13.6](../80-development/plans/2026-12-19-tdd-skill-plan.md#136-live-checks-of-the-user),
  the live checks
- [Configuration generator design, section 9.1](../20-config-generator.md#91-claude-provider-mapping)
