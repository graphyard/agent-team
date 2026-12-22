# Trust fix: extra folders in the settings of the member

Date: 2026-12-14. Branch: `trust-fix`.

## Goal

Members start with no trust prompt. The build gives each `add_dirs` folder
to Claude Code as `permissions.additionalDirectories` in the member's
`settings.json`, not as `--add-dir`. Owner decision of 2026-12-14: all
`add_dirs` folders use this setting.

## Facts from the probes

Claude Code 2.1.346, print runs and interactive runs in a private herdr core,
with a throwaway config folder, on 2026-12-13 and 2026-12-14:

- F1. `--add-dir <dir>` asks the trust prompt at each launch, also when
  `<dir>` is also in `additionalDirectories`.
- F2. `additionalDirectories` in a `--settings` file asks no prompt and
  writes nothing to the trust list.
- F3. Both give read access to the folder, and the same `Edit` allow
  rules: `Edit(//<dir>/*/*.md)` lets `Write` create `<dir>/task1/a.md` and
  refuses `<dir>/task1/sub/b.md`.
- F4. Neither loads the `.claude/settings.json` or
  `.claude/settings.local.json` of the folder (a deny rule and an `env`
  there had no effect).
- F5. `--add-dir` loads the skills, commands and agents of the `.claude/`
  of the folder (probed without the variable), and with
  `CLAUDE_CODE_ADDITIONAL_DIRECTORIES_CLAUDE_MD=1` its `CLAUDE.md`.
  `additionalDirectories` loads none of them; its `CLAUDE.md` does not load
  also with the variable.
- F6. In the first probe folder, below `/tmp/claude-1000/`, Claude Code
  loaded no `CLAUDE.md`, also not the one of the start folder; the same
  files loaded below `~/.cache`. The cause is not known.
- F7. A `CLAUDE.md` in a subfolder of the added folder did not load with
  either form, also after a `Read` next to it (print run).
- F8. A member can `cd` into a folder of `additionalDirectories`; without
  it, Claude Code refuses the `cd`.

## Acceptance criteria

- A1. A member with `add_dirs` gets `permissions.additionalDirectories`
  with the same folders, in order, in `settings.json`. Test: `claude`
  package, settings golden and `TestAddDirsKeepOrderAndRepeats`.
- A2. The launch command has no `--add-dir`. Test: `claude` package.
- A3. A member without `add_dirs` has no `additionalDirectories` key.
  Test: `claude` package.
- A4. The launch environment does not set
  `CLAUDE_CODE_ADDITIONAL_DIRECTORIES_CLAUDE_MD`, and it is no longer a
  fixed variable. Test: `resolve` and `claude` packages.
- A5. `trust_paths` of `manifest.json` holds the working folders of the
  members only, not the work root. Test: `session` package.
- A6. The goldens show A1 to A5.
- A7. Live: a built member starts in a private core and reaches idle with
  no prompt. Test: `TestTeamCoreStartsMember` accepts idle only.
- A8. The docs and ADR 0016 state F1 to F5 and the new mapping. The
  backlog rows on the trust prompt and on the settings of added folders
  change.

## Corner cases

- An empty `add_dirs` list and a `null` one give no key (A3).
- Repeated folders stay as the persona gives them; the build does not
  sort them, as with `--add-dir`.
