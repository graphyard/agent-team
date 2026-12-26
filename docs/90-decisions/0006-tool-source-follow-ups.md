# ADR 0006: Tool source follow-ups

- Status: Accepted; amended by [ADR 0048](0048-macos-runs-only-by-hand.md)
  (when the scheduled CI runs, and on which systems), [ADR 0058](0058-stricter-project-files.md)
  (what `update` checks before it writes the lock file, and that `lock` checks it too)
- Date: 2026-12-11
- Amends: [ADR 0003](0003-tool-sources.md) (when `update` writes the lock
  file, the output of `lock`)

## Decision

The owner decided the open questions of the tool sources review on
2026-12-11.

- `update` checks every team against the new lock before it writes the lock
  file. If a team fails, `update` prints the error of each team that fails,
  then `agent-team: lock file not changed`, and exits with 1. The lock file
  and the output of moved sources stay as they were. The warnings of
  `update` print before the check. This changes the Go-style `lock` and
  `update` of the decision table of the
  [design](../20-config-generator.md#2-decisions-already-made) (section
  7.2), which wrote the lock file before the check.
- `lock` prints a line when it moves an unpinned source back to a version
  that is not newer than the locked one, for example to the `tested`
  version of a new release of agent-team after `update` moved the source to
  a newer version, or after a pin is removed. For a branch source, a commit
  that does not contain the locked commit counts as not newer. When the
  versions cannot be compared, for example because git no longer knows the
  locked commit, no line is printed. `update` prints the same line for a
  source that it re-resolves for the same reason without a move to the
  newest version:

  ```text
  codegraph v1.6.9 → v1.6.8 (tested version)
  ```

- When `update` moves a source whose declaration changed, or whose pin was
  removed, to a newest version that is older than the locked one, for
  example because the newest tag was removed upstream, its move line ends
  with
  `(older than locked)`: `codegraph v1.6.9 → v1.6.8 (older than locked)`.

  `lock` still goes to the pin or to `tested`, as ADR 0003 says. Setting or
  changing a pin prints no line, because the user chose that version.
- The limits and file modes of a release source stay as built: a download
  of at most 1 GiB, at most 4 GiB of unpacked files, mode 0755 for a file
  with an executable bit and 0644 for another file, 0755 for a folder, and
  no setuid or setgid bit.
- A persona of each library, extension libraries too, can use
  `{{source.<name>}}`.
- `build` prepares only the sources that the members of the team use. This
  change needs its own short design, which the owner approves before the
  code. Until it lands, `build` prepares each locked source. The backlog
  holds the item.
- The scheduled CI runs once a day on macOS too: the tests of the root
  module and `make sources-check`.

## Rejected alternatives

- Write the lock file, then check the teams (the earlier order). A failed
  check left a lock file that the next `build` used.
- Keep a newer locked version when `lock` would go back to `tested`. The
  locked version is then one that the release was not tested with.
- Move back with no output. The change shows only in the diff of the lock
  file.
- Smaller limits, or the modes of the archive. Smaller limits stop a large
  release of a future tool. The modes of the archive make the prepared files
  differ between machines.
- Refuse `{{source.<name>}}` in extension libraries. An extension persona
  can need a core tool too.
- macOS on each push. It costs about ten times the minutes of Linux on each
  push.

## Rationale

A failed `update` must not change what the next `build` uses. A move back
is allowed, but the user sees it. The limits stop only a broken or hostile
server. One daily macOS run finds a break of the supported platform within
a day, for few minutes.

## Related

- [ADR 0003: Tool sources](0003-tool-sources.md)
- [Tool sources](../25-tool-sources.md), sections 7 and 12
