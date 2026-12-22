# ADR 0011: agent-team writes `.agent-team/.gitignore`

- Status: Accepted
- Date: 2026-12-12
- Amends: [ADR 0002](0002-core-tools.md) (how git ignores `state/`)

## Decision

agent-team writes `.agent-team/.gitignore`, so that git ignores the session
folders and the tool state without a step of the user. The owner decided
these points on 2026-12-12:

- `lock`, `update` and `build` write the file. These commands write into
  `.agent-team/`. `validate`, `explain`, `fetch` and `version` do not write
  it.
- If the file exists, the command keeps the lines of the user. It appends
  only the entries that are missing. A second run changes nothing.
- If the write fails, the command fails with an error that names the file.
- A read-only `.agent-team/.gitignore` is refused with an error that names
  the file. It is not replaced.
- If the command appends to an existing file, it writes the comment line
  once, before the new entries.
- A new file has a first comment line, `# Written by agent-team.`, then
  `/sessions/` and `/state/`. The paths are relative to `.agent-team/`.

The lead of the task added these rulings:

- An entry is present when a line, with its line ending and its trailing
  spaces removed, is `sessions/` or `/sessions/`. The same rule applies to
  `state/`. Other forms, for example `sessions` or `!sessions/`, do not
  count.
- The command reads a line as git does. A line ends at a line feed. One
  carriage return before the line feed, or at the end of the file, is part
  of the line ending. A second carriage return is part of the line. A UTF-8
  byte order mark at the start of the file is not part of the first line.
  The owner confirmed the byte order mark rule on 2026-12-12.
  Leading spaces are part of the line, so a line with spaces before
  `sessions/` does not count.
- The match differed from git two times, for leading spaces and for two
  carriage returns. So the owner decided on 2026-12-12 to fix the match and
  to add a test that compares it with `git check-ignore`. The test makes
  many variants of each entry, and the match must agree with git.
- A later line that negates an entry, for example `!sessions/`, does not
  make the entry missing. The command counts the entry as present and adds
  nothing, and git does not ignore the folder. The lines of the user win.
  The owner accepted this on 2026-12-12.
- If the file does not end with a newline, the command adds one before the
  new lines. It does not look for an earlier comment line, so each append
  adds one comment line.
- The read-only check applies only when the command must change the file. A
  read-only file with both entries is not an error. Read-only means that the
  process cannot open the file for writing.
- A process that runs as root can open a read-only file for writing. So the
  command replaces the file and does not refuse it. The owner accepted this
  on 2026-12-12.
- If `.agent-team/.gitignore` is not a regular file, for example a symbolic
  link or a folder, the command fails. It does not follow the link.
- The command writes `.gitignore` after the checks that run before its first
  write. For `build`, these checks include the session ID and the team. The
  command writes `.gitignore` before the lock file and the `sessions/` folder.
  So if this write fails, both stay as they were. A check that fails after
  this write can leave `.gitignore` and `sessions/`. The owner decided this
  reading on 2026-12-12.

The command replaces the file with a rename, like the lock file. An existing
file keeps its mode bits. A file that has both entries is not written.

If the command replaces an existing file, it keeps only the mode bits. The
file owner, the group, the ACLs and the extended attributes of the old file
can be lost. The owner accepted this on 2026-12-12.

## Rejected alternatives

- Tell the user to add the folders to the `.gitignore` of the project. A
  user who does not do this can commit session folders and tool state.
- Change the `.gitignore` at the root of the project. That file belongs to
  the user.
- Write the file only when it does not exist. An existing file without the
  entries does not protect the folders.

## Rationale

The folders are in `.agent-team/`, which agent-team owns. A `.gitignore`
there covers them and changes no other file of the project.

## Related

- [Configuration generator, section 7.2](../20-config-generator.md#72-project-files)
- [ADR 0002](0002-core-tools.md)
