# ADR 0037: Task file templates and the task check command

- Status: Proposed
- Date: 2026-12-17
- Amends: [ADR 0007](0007-core-developer-persona.md) (the core developer
  prompt gets a definition of done), [ADR 0010](0010-team-workflow.md) (the
  work folder, the steps of the lead), [ADR 0018](0018-review-rules-in-core.md)
  (the review rubric asks for the red run of a code change)

The old ADRs get their status note when this ADR becomes Accepted, in the same
commit (`.claude/rules/docs.md`, section ADRs).

## Decision

The owner decided (decisions T-1 to T-8 and S10 of the templates task) that the
core library gets templates for the task files of
the team workflow, and a command that checks them. The design is in the
[team workflow](../30-team-workflow.md#51-the-task-file-templates) and in the
[configuration generator design](../20-config-generator.md).

- **A `templates/` folder in the library format.** A library has
  `templates/<name>.md`. The core library ships the templates of the table
  below. A project or an extension library replaces a template by giving a
  file of the same name in its own `templates/` folder. A replacement must keep
  each field line of the core template of that name, in the same order
  (`validate` and `build` fail with a `*TemplateFieldsError` that matches
  `ErrTemplateFields`). A library can also add a template with a new name.
- **A variable `{{team.templates_dir}}`.** The build copies the templates that
  win into the session folder, `machines/<machine>/templates/<name>.md`, and
  lists them in `manifest.json`. The variable is the absolute path of that
  folder. `explain` and `validate` write no session, so they show
  `{{session.dir}}/machines/<machine>/templates`, as they do for
  `{{session.dir}}`. The prompts of the core name a template by this variable.
- **The templates.** They are named by the kind of file, never by a member or a
  persona (R12). The task file that a template produces keeps its member name
  (ADR 0012).

  | Template | Task file | Written by |
  |---|---|---|
  | `change-brief` | `brief-<member>.md` and its round files, for a member that changes files | lead |
  | `review-brief` | the same, for a member that writes a review | lead |
  | `verdict-brief` | the same, for a member that writes a merge verdict | lead |
  | `report` | `report-<member>.md` | a member that is not a reviewer |
  | `review` | `review-<member>.md` | a reviewer |
  | `verdict` | `verdict-<n>-<member>.md` | an adversarial reviewer |
  | `status` | `status.md` (R9) | lead |
  | `log` | `log.md` | lead |

- **One brief header (R10) with a DONE WHEN (R32).** Each brief template
  starts with the same field lines. Among them are `TASK GOAL` (R6), `MEMBER
  GOAL`, `SCOPE`, `OUT OF SCOPE`, `TASK DONE WHEN`, `DONE WHEN`, `MAY NOT READ`,
  `FILE TO WRITE` and `HOW TO REPORT`. `DONE WHEN` is a list of conditions with
  IDs `D1`, `D2`, ...; each has a kind (`command`, `file` or `commit`), so that
  it can be observed. It adds to the gates of the lead and never replaces them.
  The change brief has the field `DEPENDENTS`, which must not be empty.
- **One report shape (R11) with a fixed verdict.** A report, a review and a
  verdict start with `VERDICT`, `SUMMARY`, `EVIDENCE`, `FILE`, `OPEN`, `NEXT`
  and `DONE WHEN`. The values of `VERDICT` are: for a report `done`, `blocked`,
  `needs-decision` or `failed`; for a review `approve`, `approve-with-nits`,
  `changes-requested` or `blocked`, with `FINDINGS` as counts of P0, P1 and P2;
  for a verdict `merge` or `no merge`. The `DONE WHEN` of a report gives `met`
  or `not met` with evidence for each condition ID of the newest brief of the
  member. `VERDICT: done` needs each condition met.
- **A round file has the full header.** A round file
  (`brief-<member>-fix-<n>.md`) is written from the same template as the first
  brief, with every field filled in, and two fields that say which round it is
  and which file it builds on. The newest round is complete in itself.
- **A command `agent-team task check <task folder> [<file>...]`.** It checks
  the brief, report, review and verdict files of a task folder against the
  templates in effect for the project: the file names (R12), the field lines,
  the values that have a fixed set, the IDs of `DONE WHEN`, and the rounds. It
  prints each problem and exits 1 when it finds one or when it checked no file.
  The lead runs it before each hand-off. The orchestrator design names a
  command `task check` too (section 5.2); the decision on the one name is open
  (question Q2 of the plan).
- **The developer definition of done moves into the core.** A fragment
  `fragments/definition-of-done.md`, included by the core `developer`, asks for
  a table in the report: first the `DONE WHEN` items of the brief, then the
  standard checks. A check that searches (docs agree, same kind) gives the exact
  search command and its hits. For each code change the report quotes the red
  run: the test command and its failing output before the fix. The rubric of the
  core reviewers ranks a code change without a red run as P1. The parts that
  name this repository (its tools, its paths, its `make` targets, the lock
  step) stay in its project layer.
- **Mechanical checks become commands.** The `DONE WHEN` table check is part of
  `task check` (general). A commit message check and a same-kind search script
  are scripts of this repository, because the rules for commit messages and
  the search tool differ between projects.
- **`status.md` and `log.md` have templates (R9).** The core lead keeps
  `status.md` current. Its deny rules and its use by the orchestrator stay in
  the orchestrator task.

Not in this ADR: protocols between members, the test for a long phrase that two
core fragments share, and loading a test-driven-development skill. They are
later tasks of the owner (T-1, T-4, T-7).

## Rejected alternatives

- **An include of the template in each prompt.** It adds the text of each
  template to each prompt, also to members that never write a brief. A variable
  gives a path, and a member reads the file when it needs it.
- **Templates as a list in the Go code.** A project could not change the text of
  a template, and the text would not be next to the personas that use it. The Go
  code knows only the names of the fields that it must read.
- **A template named for each persona.** R12 asks for names by kind of file. A
  member of a team can have any name and any persona.
- **A field table in the code for the brief header.** The fields would have two
  homes, the code and the template. The code reads the field lines of the
  template in effect, and a test compares the fixed values of `VERDICT` with
  the placeholder in the core templates.
- **A round file with only the changed fields.** The reader and the check would
  have to merge the first brief and each round to know which field is in force.
  A full header costs the lead some copying, and `task check` has one rule.
- **Patching a template.** A patch format for Markdown has no merge rule that a
  user can predict. A project that wants a field, or a rule, adds a field to a
  copy of the template, or adds the rule to a persona patch.

## Rationale

R9 to R12 and R32 of the
[orchestration requirements](../80-development/plans/2026-12-13-orchestration-requirements.md)
ask for a fixed shape for the files that the members hand to each other. A
missing field is easy to see in a fixed shape, and a command can see it for the
lead. In the second dogfood run a reviewer read files that its brief did not
give it, and a generated text said "report or review" after a member that writes
a verdict was added. The brief fields `MAY NOT READ` and `DEPENDENTS` answer
these two. The definition of done of the developer was tried in this repository
as a trial rule. Its decided content now moves into the core, split by
generality ([General core](../20-config-generator.md#78-general-core)). The
trial mechanism stays in this repository
([backports](../80-development/50-process-feedback.md#82-backports), item 9).

## Related

- [Team workflow, the task file templates](../30-team-workflow.md#51-the-task-file-templates)
- [Configuration generator design, library layout and commands](../20-config-generator.md)
- [Plan of the templates task](../80-development/plans/2026-12-17-templates-plan.md)
- [ADR 0012: Review and verdict files by member](0012-review-files-by-member.md)
- [ADR 0015: A brief file for each fix round](0015-brief-file-per-fix-round.md)
- [ADR 0036: Round files and the start of a task in the core](0036-round-files-and-start-of-a-task.md)
- [ADR 0019: The core library is general](0019-general-core.md)
- [ADR 0018: Review rules and orphan checks in the core](0018-review-rules-in-core.md)
