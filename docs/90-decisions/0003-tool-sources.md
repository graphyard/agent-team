# ADR 0003: Tool sources

- Status: Accepted; amended by [ADR 0006](0006-tool-source-follow-ups.md) (when `update` writes the lock file, the output of `lock`), [ADR 0032](0032-codegraph-commands-of-members.md) (which codegraph the members run, and its variables)
- Date: 2026-12-10
- Amends: [ADR 0002](0002-core-tools.md) (plugin copies, updates, the
  codegraph command)

## Decision

The core tools come from sources. The core library declares each source in
`library.yaml`. The owner made these decisions on 2026-12-10. The design is
in [tool sources](../25-tool-sources.md).

- A tool is a locked source. It is not a submodule, not the installer of the
  tool, and not "always the newest" without a lock.
- A source is a git repository or a release. A git source is prepared:
  agent-team takes a part of the repository, leaves files out and applies
  patches. A release source is a download of one archive for each platform.
- `lock` pins each new or changed source to its pin, or else to `tested`, the
  version that this release of agent-team was tested with. It never picks the
  newest version.
- Only `agent-team update` moves a source to its newest version. It never
  moves a source back.
- `fetch` checks that the lock file is current, as `build` does. A stale lock
  file fails `fetch`, for libraries and sources alike, and nothing is
  fetched.
- A source tracks `releases` (the newest semver tag, the default) or `branch`
  (the newest commit of the default branch). TokenEconomizer tracks its
  branch, because its only tag is far behind the commit that agent-team uses.
- A project can pin a source to a tag or a full commit in `project.yaml`. A
  pin is never a branch.
- agent-team installs codegraph. It locks a release, downloads the archive for
  the platform into its cache, and the members run that copy, not the
  codegraph on the `PATH` of the machine. They run it with
  `CODEGRAPH_NO_UPDATE_CHECK=1`.
- A source is the whole upstream tool, not the part that one provider uses,
  because agent-team will support more providers than Claude.
- Only the core library can declare sources.
- The changes that agent-team makes to a tool are data in the core library.
  They apply to each new version. A change of upstream that breaks one stops
  `update` and keeps the lock file.
- The schema version goes to 2 for all file kinds. A binary reads versions 1
  and 2. A schema 1 `agent-team.lock` reads as a lock with no sources, and
  `lock` adds them.
- The plugin copies in `library/plugins/` go away. The patch files move to
  `library/patches/<source>/`.

## Rejected alternatives

- Git submodules. They need a manual step for each update and give no
  platform downloads.
- Run the installer of each tool. Each tool installs in its own way, and the
  version is not recorded.
- Always use the newest version, without a lock. A build would change without
  a user action.
- Keep copies of the plugins in the core library. Each update needs a manual
  copy, and the version is not recorded.

## Rationale

The lock file records the exact version of each tool, so a build is
reproducible and the diff of the lock file shows each move. One command, which
the user runs on purpose, moves the tools. `tested` gives a known good start
for `lock`, and `update` stops when a patch no longer applies.

## Related

- [Tool sources: design](../25-tool-sources.md)
- [ADR 0002: Core tools](0002-core-tools.md)
