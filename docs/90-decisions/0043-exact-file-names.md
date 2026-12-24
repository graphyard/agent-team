# ADR 0043: A name finds a file only by its exact name

- Status: Accepted; amended by [ADR 0051](0051-recorded-design-reasons.md) (`task check` calls `Set.Exact` for a path in the field `DESIGN CHOICES`, and there a folder that does not list counts as a missing one)
- Date: 2026-12-20

## Decision

A name that a user or a file writes finds a file only when the name on the disk
is the same, byte for byte, also on a disk that ignores case.
[Section 7 of the configuration generator design](../20-config-generator.md#7-inputs)
is the one home of the rule: the names that it covers and its errors.

The owner decided on 2026-12-20 that the rule covers written names and the fixed
folders of a library, that a root folder stays as the disk finds it, and that a
name of another case gives only the error of a missing file. The lead decided
that a folder that a lookup has to list, and cannot, is an error, and that the
target of a symbolic link is not compared.

`Set.Exact` of `internal/library` is the one function that compares the names of
a lookup in a library or from the folder of a session file. It compares each
name of the path from that root to the file, except a leading `..`, with the
listing of its folder. `task check` does not call it: it compares a name with
the listing of the task folder that it reads already.

## Rejected alternatives

- Name the right case in the error. The owner chose only "not found".
- Compare the root folders too. A root is a path on one machine, not a name that
  a library carries.
- Ask the disk if it ignores case, and compare names only then. A library would
  build by the rules of the disk, and no test on Linux could show the check.
- Compare names in each caller. One function keeps one rule.

## Rationale

The default disk of macOS ignores case. So `{{include "PROTOCOLS/x.md"}}` opened
`protocols/x.md` there and failed on Linux. A check that reads the written path,
such as the check that a protocol needs a role, then saw another path than the
file that the build read. With the exact name, a library builds the same on each
disk.

The cost is one listing for each name that a lookup compares. A build that has
to list a folder that its user can open but not list, for example of mode 0711
for another user, stops, also on Linux.

## Related

- [Configuration generator, section 7](../20-config-generator.md#7-inputs),
  [section 7.9](../20-config-generator.md#79-protocols) and
  [section 10.1](../20-config-generator.md#101-agent-team-task-check)
- [ADR 0039](0039-protocols-between-members.md): the protocols
- [ADR 0037](0037-task-file-templates.md): `agent-team task check`
