# ADR 0058: Stricter project files

- Status: Accepted
- Date: 2026-12-26
- Amends: [ADR 0006](0006-tool-source-follow-ups.md) (what `update` checks before it writes the lock file, and that `lock`
  checks it too)

## Decision

A review of the code found places where agent-team read less than a file says, or wrote more than the design says. These
rules close them.

- **One document.** A YAML file that a user writes, and the lock file, has one document. A second one is an error, also an
  empty one, and so is an error in the text behind the first. Before, agent-team read only the first document. The keys of the
  others were lost with no message, and a lost key can be one for safety, such as a rule in `deny`.
- **The project folder.** A relative path in `git:` of a library counts from the folder that holds `.agent-team/`, with its links
  resolved. The owner decided this on 2026-12-26. Before, it counted from the folder where the command ran. The same project
  then gave an error in a subfolder, or locked another repository. The lock file keeps the value as the user wrote it.
  A `..` behind a link is the parent of the folder that the link names, as in git. So agent-team looks at the folders of such a
  path, and one that is not there is an error, also when the library is in the cache.
  A lock file that an older version wrote from a subfolder can name a commit of that other repository. The commands then stop
  with an error of git, and `lock` does too, because it keeps a locked commit. `agent-team update <library>` repairs the file.
- **The check before the lock file.** `lock`, `update` and `init` check every team, the `default_team` and the task file
  templates with the new lock, before the first write. When one fails, they name each failure, exit with 1, and leave the lock
  file and `.gitignore` as they were. The owner decided this on 2026-12-26. Before, `lock` checked no team and `update` no
  template. Both could write a lock file that `validate` and `build` then refused, over one that worked. Every team counts,
  because `--team` can name each one, and `update` had this rule already. A team shows its first fault, and a library
  its first template with a wrong file name.
  So a team that the project does not use can stop `lock` too. For a broken team of a library, use a `ref` of the library that
  works, or repair the team with a patch in the project. `core:teams/default` fails when the path of the project has one of
  `*`, `?`, `[`, `]` or `\`: rename or move the project. A lock file that is already there still works.
- **The commands that only look.** `validate`, `explain` and `task check` still download a locked library that is not in the
  cache. They write nothing into the project. The owner decided this on 2026-12-26. The design said that they write nothing,
  and the page is now right. The lock file names the commit, so the download cannot change what the command says, and a user
  can check a project just after the clone.

## Rejected alternatives

| Rejected | Reason |
|---|---|
| Read the first document and print a warning | The command goes on with less than the user wrote, and a script does not see the warning |
| Merge the documents | No rule says which one wins, and nobody asked for it |
| Accept a second document that is empty | One rule is simpler: one `---` line at the top. The headers of the protocols have this rule already |
| Refuse a relative path | A library next to the project, or in it, then needs the absolute path of one user in a file that all share |
| Count from `.agent-team/`, the folder of `project.yaml` | A lock file that an older version wrote in the root of the project would name other repositories |
| Remove each `..` from the text of the path | Behind a link, the path then names another folder than git uses, and `lock` takes another repository with no message |
| Write the absolute path into the lock file | It differs on each computer, so the shared file would change with each user |
| `lock` writes the file and prints a warning | The project then has a lock file that no command accepts, and the good one is gone |
| `lock` checks only the default team | `build --team` can then fail just after `lock` |
| `init` writes the lock file of a broken team | The next command that it names, `build`, fails |
| `validate`, `explain` and `task check` stop when a library is not in the cache | A user has to run `agent-team fetch` first, and then gets the same answer |

## Rationale

With `{}` and then `default_team: nope` in `project.yaml`, `validate` said `ok` for the built-in team.

## Related

- [Inputs](../20-config-generator.md#7-inputs)
- [Review of the Go code](../10-research/50-reviews-2026-12-24/go-code-review.md)

## Notes

- 2026-12-26: The characters in the path of the project are not the only case in which `core:teams/default` stops `lock`. It
  also fails when the project holds the data folder, for example when the project is your home folder: set `XDG_DATA_HOME` to
  a folder outside the project, or replace the members of `core:teams/default` with a patch. The decision does not change, by
  commit `c8892d36`.
