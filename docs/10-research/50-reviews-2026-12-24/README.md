# Outside reviews and designs of 2026-12-24

The owner had these reviews and designs written outside the team, on 2026-12-24. They are here so that the backlog items and the plans point to files in the repository.

Each file is input, not a decision: the decisions of the owner are in the backlog items, the ADRs and the design pages. The files do not change when the code or the decisions change.

The files are copies with the original text. Four things differ, the first three so that the checks of `docs/` pass:

- The sample pages end with `.md.txt`: the templates, the examples and the proposed README. They are no pages of `docs/`, and their links work only at their real place.
- The links to these samples have the new ending, and the links to an ADR start at the new place.
- Six files start with a line that turns markdownlint off.
- `docs-design/design.md` has no plan for the adoption by other projects: section 12 and two rows of section 19 are left out. Each project plans its own adoption.

## Reviews

| File | Content | Used by |
|---|---|---|
| [s2-design-review.md](s2-design-review.md) | The design of S2 | The order of the next steps of S2 |
| [orchestrator-prior-art.md](orchestrator-prior-art.md) | How other orchestrators work | The order of the next steps of S2 |
| [security-review.md](security-review.md) | The security of a team run | Step S2a1 |
| [s2a1-early-code-review.md](s2a1-early-code-review.md) | An early version of the code of step S2a1 | Step S2a1 |
| [go-code-review.md](go-code-review.md) | The whole Go code | `B-246`, `B-247`, `B-248` |
| [ux-review.md](ux-review.md) | The command line and the first steps of a user | `B-246` |
| [improve-cycle-review.md](improve-cycle-review.md) | The process feedback and the improve step | `B-249` |

## Designs and drafts

| File | Content | Used by |
|---|---|---|
| [docs-design/design.md](docs-design/design.md) | One layout for `docs/`, with a tool that checks it. `docs-design/layout.yaml` is the layout as data | `B-250` |
| [docs-design/questions.md](docs-design/questions.md) | The open questions of that design, with the answers of the owner at the end | `B-250` |
| [skill-framework/design.md](skill-framework/design.md) | Skills and features for more than one provider | `B-252` |
| [new-user-docs/README-proposed.md.txt](new-user-docs/README-proposed.md.txt) | A draft of the README | `B-246` |
| [new-user-docs/quickstart.md](new-user-docs/quickstart.md) | A draft of a quick start | `B-246` |
| [new-user-docs/help-texts.md](new-user-docs/help-texts.md) | Drafts of the help texts | `B-246` |
| [new-user-docs/notes.md](new-user-docs/notes.md) | The notes of the writer | `B-246` |
