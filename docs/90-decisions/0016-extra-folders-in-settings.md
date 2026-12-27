# ADR 0016: Extra folders in the settings of the member

- Status: Accepted
- Date: 2026-12-14
- Amends: [ADR 0001](0001-claude-isolation-for-team-members.md) (the
  launch environment: the `CLAUDE.md` files of added folders),
  [ADR 0002](0002-core-tools.md) (the reserved env variables),
  [ADR 0010](0010-team-workflow.md) (the `--add-dir` of the work root,
  `CLAUDE_CODE_ADDITIONAL_DIRECTORIES_CLAUDE_MD` and the work root in
  `trust_paths`)

## Decision

The owner decided on 2026-12-14 that the build gives each `add_dirs`
folder of a Claude member as `permissions.additionalDirectories` in the
member's `claude/settings.json`, in the order of the persona. The launch
command has no `--add-dir` flag.

- A member with no `add_dirs` folder has no `additionalDirectories` key.
- The fixed launch environment no longer sets
  `CLAUDE_CODE_ADDITIONAL_DIRECTORIES_CLAUDE_MD`. A capability can set it,
  but it has no effect on these folders.
- `trust_paths` in `manifest.json` holds the working folder of each member
  only. The work root is not in it.
- The launch script still creates the work root with `mkdir -p` before it
  starts the agent.

These are the facts of the probes with Claude Code 2.1.346, in print runs
and in interactive runs in a private herdr core, with a throwaway config
folder, on 2026-12-13 and 2026-12-14:

- `--add-dir <dir>` asks the trust prompt at each launch. It asks also when
  `<dir>` is in `additionalDirectories` too.
- `additionalDirectories` in a `--settings` file asks no prompt, and
  writes nothing to the trust list of the user.
- Both give read access to the folder and the same `Edit` allow rules:
  `Edit(//<dir>/*/*.md)` lets `Write` create `<dir>/task1/a.md` and
  refuses `<dir>/task1/sub/b.md`.
- Neither loads the `.claude/settings.json` or
  `.claude/settings.local.json` of the folder.
- `--add-dir` loads the skills, commands and agents of the `.claude/`
  folder of `<dir>` (probed without the variable), and with
  `CLAUDE_CODE_ADDITIONAL_DIRECTORIES_CLAUDE_MD=1` its `CLAUDE.md`.
  `additionalDirectories` loads none of them. Its `CLAUDE.md` does not load
  also with the variable.
- A `CLAUDE.md` in a subfolder of the folder did not load with either
  form, also after a `Read` of a file next to it (print run).
- A member can `cd` into a folder of `additionalDirectories` in Bash.
  Without the folder in the settings, Claude Code refuses the `cd`.
- In the first probe folder, below `/tmp/claude-1000/`, Claude Code loaded
  no `CLAUDE.md`, also not the one of the start folder. The same files
  loaded from a folder below `~/.cache`. The cause is not known, so the
  probes of `CLAUDE.md` ran below `~/.cache`.

## Rejected alternatives

- **Keep `--add-dir`.** Each member asks the trust prompt at each launch,
  and nothing can accept it ahead of time. A `send` into the prompt presses
  keys there, and a team does not start without the user.
- **The work root in `additionalDirectories`, other `add_dirs` folders
  with `--add-dir`.** It keeps the `CLAUDE.md` of the other folders, but
  the build then has two ways to give a folder, and each other folder
  still asks the prompt.
- **Both forms for the same folder.** The prompt still comes.
- **Pre-accept the folder in the trust list of the user.** agent-team does
  not change the Claude config of the user (an anti-goal of the
  [configuration generator design](../20-config-generator.md)).

## Rationale

The members start with no dialog, so a team starts without the user, and
an orchestrator can send the first task. The extra folders give file
access only: a member that can write in the work root, such as the lead,
cannot add a `CLAUDE.md`, a skill, a command or an agent that the other
members then load. The cost: the `CLAUDE.md`, skills, commands and agents
of an extra folder no longer load. The owner was told this cost when
deciding on 2026-12-14, and chose this mapping. The build puts no
`CLAUDE.md` in the work root, and the `CLAUDE.md` deny rules of the lead
(ADR 0010) stay, so a change of this decision does not open that path
again.

## Related

- [ADR 0001](0001-claude-isolation-for-team-members.md)
- [ADR 0002](0002-core-tools.md)
- [ADR 0010](0010-team-workflow.md)
- [Configuration generator, section 9.1](../20-config-generator.md)
- [Team workflow, sections 5 and 7](../30-team-workflow.md)

## Notes

- 2026-12-16: "A `send` into the prompt presses keys there" does not hold for each `send`: `team send lead hi` to a member on the trust prompt is refused (exit 9) and the screen does not change, and `team send --force lead hi` presses the selected answer (U7 and U11 of the [README probes](../10-research/40-readme-probes.md)). The alternative stays rejected, by commits `0ce57291` and `0ce57291`.
