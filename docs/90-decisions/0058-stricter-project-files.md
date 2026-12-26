# ADR 0058: Stricter project files

- Status: Accepted
- Date: 2026-12-26

## Decision

A review of the code found places where agent-team read less than a file says, or wrote more than the design says. These
rules close them.

- **One document.** A YAML file that a user writes, and the lock file, has one document. A second one is an error, also an
  empty one, and so is an error in the text behind the first. Before, agent-team read only the first document. The keys of the
  others were lost with no message, and a lost key can be one for safety, such as a rule in `deny`.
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
| `validate`, `explain` and `task check` stop when a library is not in the cache | A user has to run `agent-team fetch` first, and then gets the same answer |

## Rationale

With `{}` and then `default_team: nope` in `project.yaml`, `validate` said `ok` for the built-in team.

## Related

- [Inputs](../20-config-generator.md#7-inputs)
- [Review of the Go code](../10-research/50-reviews-2026-12-24/go-code-review.md)
