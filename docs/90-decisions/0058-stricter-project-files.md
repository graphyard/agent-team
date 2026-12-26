# ADR 0058: Stricter project files

- Status: Accepted
- Date: 2026-12-26

## Decision

A review of the code found places where agent-team read less than a file says, or wrote more than the design says. These
rules close them.

- **One document.** A YAML file that a user writes, and the lock file, has one document. A second one is an error, also an
  empty one, and so is an error in the text behind the first. Before, agent-team read only the first document. The keys of the
  others were lost with no message, and a lost key can be one for safety, such as a rule in `deny`.

## Rejected alternatives

| Rejected | Reason |
|---|---|
| Read the first document and print a warning | The command goes on with less than the user wrote, and a script does not see the warning |
| Merge the documents | No rule says which one wins, and nobody asked for it |
| Accept a second document that is empty | One rule is simpler: one `---` line at the top. The headers of the protocols have this rule already |

## Rationale

With `{}` and then `default_team: nope` in `project.yaml`, `validate` said `ok` for the built-in team.

## Related

- [Inputs](../20-config-generator.md#7-inputs)
- [Review of the Go code](../10-research/50-reviews-2026-12-24/go-code-review.md)
