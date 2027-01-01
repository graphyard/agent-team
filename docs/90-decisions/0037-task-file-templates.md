# ADR 0037: Task file templates and the task check command

- Status: Accepted; amended by [ADR 0039](0039-protocols-between-members.md) (the home of the rule for the rounds of an output file), [ADR 0040](0040-superpowers-skills-and-test-first.md) (the red run rule, check 10 of the definition of done, and the steps of the coding workflow), [ADR 0047](0047-subfolders-of-a-task-folder.md) (where `task check` looks, and its problem kinds), [ADR 0049](0049-merge-gate-in-core.md) (the finding IDs and the check of each fix are core text), [ADR 0050](0050-lead-files-and-task-design.md) (`ROUND` of a verdict brief, the text of `DEPENDENTS`, the template `findings`, and the check of the three files of the lead), [ADR 0051](0051-recorded-design-reasons.md) (the field `DESIGN CHOICES` of a report), [ADR 0054](0054-help-and-first-steps.md) (a flag after the task folder), [ADR 0065](0065-an-architect-writes-the-design.md) (the template `design`, the brief of an output file, and the change of the task brief)
- Date: 2026-12-17
- Amends: [ADR 0007](0007-core-developer-persona.md) (the core developer
  prompt gets a definition of done), [ADR 0010](0010-team-workflow.md) (the
  work folder, the steps of the lead), [ADR 0018](0018-review-rules-in-core.md)
  (the review rubric asks for a red run; the ruling D15 that kept the whole
  review round protocol in the project layer: the round sections of an output file
  and "an earlier round stays as written" are now core text, and the finding IDs
  and the check of each fix stay in the project; and the core lead now asks for
  a new verdict from a new process after `no merge`, T-31),
  [ADR 0019](0019-general-core.md) (the General core rule covers templates),
  [ADR 0036](0036-round-files-and-start-of-a-task.md) (the field `ROUND` of a
  brief, not its title, names the kind of a round, and at the start of a task
  the lead reads `status.md` for the current state and no longer continues from
  the last status entry of `log.md`)

Each of these ADRs names this ADR in its status line and in the
[index](README.md).

## Decision

The owner decided (decisions T-1 to T-8 and S10 of the templates task, and the
answers T-9 to T-68 of 2026-12-17 and 2026-12-18) that the core library gets templates for the
task files of the team workflow, and a command that checks them. The design is in the
[team workflow](../30-team-workflow.md#51-the-task-file-templates) and in the
[configuration generator design](../20-config-generator.md).

- **A `task-templates/` folder in the library format.** A library has
  `task-templates/<name>.md`. The folder is not called `templates`, because the
  session folder already has the herdr templates of the members (T-27, which
  replaces the names of T-2). The core library ships the templates of the table
  below. A project or an extension library replaces a template by giving a
  file of the same name in its own `task-templates/` folder. A replacement must
  keep each field line of the core template of that name, in the same order
  (`validate` and `build` fail with a `*TaskTemplateFieldsError` that matches
  `ErrTaskTemplateFields`). A library can also add a template with a new name. A
  new name that ends in `-brief` must start with the header fields of the core
  member briefs, with the same failure, in the library loader, so that `validate`,
  `build` and `task check` refuse it (T-28, T-32). The
  lookup is the lookup of capabilities: the project first, then the extension
  libraries in `project.yaml` order, then the core; the first match wins (T-9).
- **A variable `{{team.task_templates_dir}}`.** The build copies the templates that
  win into the session folder, `machines/<machine>/task-templates/<name>.md`, and
  lists them in the field `task_templates` of `manifest.json`. The variable is the absolute path of that
  folder. `explain` and `validate` write no session, so they show
  `{{session.dir}}/machines/<machine>/task-templates`, as they do for
  `{{session.dir}}`. The prompts of the core name a template by this variable.
- **The templates.** They are named by the kind of file, never by a member or a
  persona (R12). The task file that a template produces keeps its member name
  (ADR 0012).

  | Template | Task file | Written by |
  |---|---|---|
  | `task-brief` | `task-brief.md`, the ask of the user, once for each task (T-14) | lead |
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
  it can be observed, and must name the `TASK DONE WHEN` items that it serves
  (`serves T1, T2` or `serves gates`; `task check` refuses an item without the
  clause, T-15). It adds to the gates of the lead and never replaces them. The
  change brief has the field `DEPENDENTS`. A value that is only `none`, `n/a`,
  `na`, `-`, `nothing` or `no` is refused there (case, blanks and a final full
  stop ignored, also as one list item). Such a word needs a reason in the form `<word>: <reason>`
  (T-11, T-18).
- **A task brief (R6, R9).** The lead writes `task-brief.md` once for each task,
  from the template `task-brief`, with the parts of R6: `GOAL`, `CONTEXT`,
  `PERSONAS`, `CONSTRAINTS`, `STOP AT`, `DONE WHEN` and `REPORT`. The items of
  its `DONE WHEN` have the IDs `T1`, `T2`, ...; the ID is part of the text and
  of its copy in each member brief. `CONTEXT`, `PERSONAS` and `CONSTRAINTS` may
  be `none`. `task check` checks the file (T-14, T-16). It reports a missing
  `task-brief.md` only for a folder with a brief that has the field `TEMPLATE`,
  so that older folders are not flagged (T-22). When the files to check include
  such a brief, the command also checks `task-brief.md` and counts it, so that
  a run that names only the brief does not pass over a bad task brief. An ID
  that `task-brief.md` lacks is reported also when the file has no valid item
  (T-66). The lead prompt stays as it is: its command names one file.
- **One report shape (R11) with a fixed verdict.** A report, a review and a
  verdict start with `VERDICT`, `SUMMARY`, `EVIDENCE`, `FILE`, `OPEN`, `NEXT`
  and `DONE WHEN`. The values of `VERDICT` are: for a report `done`, `blocked`,
  `needs-decision` or `failed`; for a review `approve`, `approve-with-nits`,
  `changes-requested` or `blocked`, with `FINDINGS` as counts of P0, P1 and P2;
  for a verdict `merge` or `no merge`. The `DONE WHEN` of a report gives `met`
  or `not met` with evidence for each condition ID of the brief that the file
  answers: the newest brief of the member, and for a verdict file the brief with
  its `VERDICT NUMBER`. `VERDICT: done` needs each condition met. The value of `VERDICT` must
  fit the counts of `FINDINGS`: `approve` needs P0, P1 and P2 at 0;
  `approve-with-nits` and `merge` need P0 and P1 at 0; `changes-requested` needs
  P0 plus P1 of at least 1; `no merge` needs P0 plus P1 of at least 1, or a
  section `## Not checked` with at least one list item (T-17); `blocked` has no
  rule (T-12). The kind of this problem is `verdict-fit`. A report with
  `needs-decision` or `blocked` and `OPEN: none` (also as `- none`) has its own kind, `open-fit`
  (T-20).
- **A round file has the full header.** A round file
  (`brief-<member>-fix-<n>.md`) is written from the same template as the first
  brief, with every field filled in, and two fields that say which round it is
  and which file it builds on. The field `ROUND` names the kind of the round,
  not the title. The newest round is complete in itself.
- **An output file has one section for each round.** A field value ends at the
  next field line or the next heading line. A heading line and a fenced block are
  defined once in the team workflow, and one level-1 title line may come before
  the header (T-36). A file with several rounds has a `## Round <n>` section (or
  the round heading of its kind) for each round, and each section starts with its
  own field lines. `task check` checks the newest round. An earlier round stays as
  written. A header at the top counts as round 1, and later round sections may
  follow it (T-25, T-45). A file with no header and no round section that has a
  heading line other than the title gets one problem of its own kind,
  `heading-before-header`, and no `missing-field` problem (T-41, T-46, T-47). The
  rule that a member writes each round as a new section has one home, the
  fragment `work-folder.md`, which each member reads.
- **Older files are skipped with a note.** A brief with no `TEMPLATE` field, and
  an output file whose brief has none, get no template check.
  `task check` checks their names and rounds, prints a note line, and counts them
  as checked. `task-brief.md` is never skipped (T-24, T-26). The round checks
  stay, so an archived folder with a real gap in its round numbers fails; the
  command is meant for open task folders (T-34).
- **A command `agent-team task check <task folder> [<file>...]`.** It checks
  the task brief and the brief, report, review and verdict files of a task
  folder against the templates in effect for the project: the file names (R12),
  the field lines, the values that have a fixed set, the IDs of `DONE WHEN`, and
  the rounds. It prints each problem and exits 1 when it finds one or when it
  checked no file. The lead runs it before each hand-off. The orchestrator design
  names a command `task check` too (section 5.2). It is one command with two
  groups of checks: this task builds the checks of the templates on
  `<task folder>`, and the orchestrator task adds the form with a session and a
  task ID and its gate checks, and updates section 5.2 (T-10).
- **The developer definition of done moves into the core.** A fragment
  `fragments/definition-of-done.md`, included by the core `developer`, asks for
  a table in the report of the standard checks. The results of the `DONE WHEN`
  items of the brief go only in the report field `DONE WHEN`, which
  `task check` reads (T-53). A check that searches (docs agree, same kind) gives the exact
  search command and its hits. The red run rule has one home, the fragment
  `fragments/red-run.md`, which step 1 of `fragments/claude-coding.md` and the
  review rubric include (T-29, as T-52 amends it), and its cases (T-13, T-19,
  T-23, T-62, T-64) are in the
  [team workflow, section 6](../30-team-workflow.md#6-fragments). Steps 3 and 4 of
  the same fragment are the one home of the order of the checks (T-37). Checks 7
  and 10 of the definition of done ask only for the evidence in the report: for
  check 10, the quoted run or the line with its reason (T-35, T-62). The rubric
  of the core reviewers ranks a change that needs a red run as P1 when its report
  has no run and no reason that the rule allows, and a change that needs none by
  the rule and has no reason line as P2. The parts that
  name this repository (its tools, its paths, its `make` targets, the lock
  step) stay in its project layer.
- **Mechanical checks become commands.** The check of the `DONE WHEN` items is
  part of `task check` (general). A commit message check and a same-kind search script
  are scripts of this repository, because the rules for commit messages and
  the search tool differ between projects.
- **`status.md` and `log.md` have templates (R9).** The core lead keeps
  `status.md` current. Its deny rules and its use by the orchestrator stay in
  the orchestrator task. The log template shows one example entry that a task
  log leaves out, so that the dated entry shape is clear (T-51).
- **Small gaps of the checks and the prompts are closed (T-54).** The number in
  `ROUND` is the number of the round file. A round file does not build on itself
  or on a later round of its member. A flag after the task folder is a usage
  error. A member puts quoted output in a fenced block, and the messages of the
  problems that quoted output causes say so. The lead names the file that it
  checks before it hands it over, and uses the change brief for each member that
  changes files.
- **A verdict brief has its own number (T-55, T-56).** `VERDICT NUMBER` is a
  number from 1 with no leading zero, and no two briefs of a member have the
  same one. `task check` reports another form, and the later brief of two with
  one number, as `bad-value`. So the round file that sends a verdict file back
  has the next `VERDICT NUMBER` (T-59).
- **The lead resumes a task from `status.md` (T-60).** When the task folder
  exists, the lead reads `status.md` for the current state and `log.md` for the
  history. In an older folder that has `log.md` and no `status.md`, it
  continues from the last entry of `log.md`, then writes `status.md`. A folder
  with no `log.md`, or a branch or a worktree with the task ID and no folder,
  stops the lead: it asks the user (G3-9 of ADR 0036).
- **The red run covers each change of behavior (T-62).** A change of behavior
  that no test covers, not only of a prompt or a template, gets a test that
  fails without it. When no test can run the change, the report quotes a run
  that shows the old and the new behavior, or says why no run is possible.
- **The lead needs `agent-team` on its `PATH` (T-57)**, in a version that has
  `task check`. When it does not have one, it tells the user, and does not
  report the check as passed.
- **The lead has a rule for each `VERDICT` value.** The core lead says what it
  does next for each value of a report, a review and a verdict (T-30). The
  orchestrator uses the same rule.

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
