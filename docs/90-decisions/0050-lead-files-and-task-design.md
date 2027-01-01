# ADR 0050: The files of the lead and the design of a task

- Status: Accepted; amended by [ADR 0065](0065-an-architect-writes-the-design.md) (a design question goes to the architect, and the plan of a task can be a design)
- Date: 2026-12-23
- Amends: [ADR 0018](0018-review-rules-in-core.md) (the lead decides an owner question
  after the batch, and lists its rulings before a landing),
  [ADR 0037](0037-task-file-templates.md) (`ROUND` of a verdict brief, the
  text of `DEPENDENTS`, a template for `findings.md`, and `task check` reads the
  three files of the lead), [ADR 0039](0039-protocols-between-members.md) (a fifth
  core protocol, `task-design`), [ADR 0046](0046-rules-of-a-task.md) (the home of the
  rules for the top risks, the owner decisions and the plan review),
  [ADR 0049](0049-merge-gate-in-core.md) (the columns of the findings register, what
  confirms a claimed fix, and the lists before the landing)

## Decision

The core protocol `task-design` (`library/protocols/task-design.md`) is the one home of
the rules for the start of a task and for the review of a plan.

- **The start.** The lead lists the edge cases and the 2 or 3 top risks in `log.md`, then
  asks the user all questions of the design in one batch.
- **After the batch.** The lead decides each open point as a lead ruling. A question goes to
  the user at once only for the safety or the scope of the task, for an input that only the
  user can give, or when another rule says so. Before the landing, the user gets the list of
  the rulings and can change each one.
- **The plan review.** Each plan gets its review before any code. The members of the team
  decide who does it, and each value of its `VERDICT` has its own rule.
- **The questions.** The six questions for a plan are in the core fragment
  `plan-questions`. A project keeps only the questions that it adds.
- **The same kind.** Each fix round file asks for each other case of the same kind.
- **The follow-up items.** A member reports an item, and the lead records it.
- **The answers of the user.** The member that gets them reports each point with more than
  one reading as an open question, not as a ruling.

The command `agent-team task check` checks more of the rules that a member can
forget. The [team workflow, section 5.1](../30-team-workflow.md#51-the-task-file-templates)
is the one home of the rules of the checks.

- **The register.** The core has the template `findings` for `findings.md`, with the
  columns ID, Rank, Kind, Finding, State and Evidence.
- **The files of the lead.** `task check` reads `findings.md`, `status.md` and
  `log.md`. It has six new kinds of problem: `register-form`, `repeated-kind`,
  `stale-status`, `log-order`, `no-control` and `not-verified`.
- **A kind that comes back.** When a kind of finding has 2 or more rows from earlier
  rounds, the fix round names a generated test for it.
- **The landing.** `agent-team task check --landing` refuses a finding that is `open`
  or `fix claimed`, and a `verified` one whose evidence names no review and no
  verdict. The lead runs it before each landing.
- **The confirmation of a fix.** A review names the ID of the finding. A verdict gets no
  finding IDs, so its `met` for the item of `DONE WHEN` of that fix confirms it.
- **`ROUND` of a verdict brief** has the `VERDICT NUMBER`, not the number of the file.
- **The searches of `DEPENDENTS`.** Each one names a place that it must find.

### The choices

| Choice | Why this one | The other way, and what fails with it |
|---|---|---|
| A new file `protocols/task-design.md` with three roles | A plan review has other rules for the words `merge` and `no merge` than a verdict on the change. Each has its own section, so one word has one rule | More text in `merge-verdict`: two rules for one `VERDICT` in one section. A fragment: it cannot say that a reviewer needs a lead. The cost is one more include for a project with its own lead persona |
| Edge cases and risks before the first brief of a member that changes files | A case that the lead finds late changes the design and the brief again. The risks tell the reviewers where to look first | A list from the first review: the code is written then, and each case is a fix round |
| Risks in the field `MEMBER GOAL` | Each brief has the field, so no format changes | A new field `RISKS`: each template of a project that replaces a core one would fail until it has the field |
| One batch of questions, then lead rulings | Each late question stops the task until the user answers. The list before the landing keeps the last word with the user | Ask each question when it comes: many stops. Never ask: the lead would change the safety or the scope alone |
| A plan review only when there is a plan, and the lead decides if there is one | The review finds a wrong design before code depends on it. A small task has no design to attack | A plan for each task: a small fix would need a plan, a fresh context and a review |
| One plan verdict, and none after `no merge` | The first review of the change reads the same places again, so it can check the fixes | A verdict until `merge`: rounds on a text before any code runs, and each needs a new process |
| With no adversarial reviewer, the reviewer gets rounds for the plan up to `plan_rounds` | A reviewer needs no new process for the next round, and it knows its findings. So a round costs less than wrong code | One round only: the limit `plan_rounds` would have no use. No rule for this team: an approved plan would lead to the landing check |
| The rules for a plan say `(plan)`, also for the values of a review | The lead reads one value and finds one rule | The rules of "Review round" for a plan too: `approve` there means "go on to the landing check" |
| The questions are a fragment that two roles include | Both can review a plan, and the questions have one home | The questions in each role: two copies. Only in the role of the adversarial reviewer: a team without it asks none |
| The plan review is a `verdict-brief` with `REVIEW SCOPE: the plan` | The template, the output file and its deny rules are there already | A template of its own: a new kind of file, with new names, checks and permissions for the same fields |
| A plan review does not count for `no_merge_verdicts` | The limit is about a branch that does not get ready. A plan has no such history | Counting it: one bad plan and one bad verdict would stop the task at the user |
| Six questions in the core, and a project file that can be empty | They hold for each plan. The file is the place where this project adds a question after a finding escapes | All in the project file: a core team has no questions. No project file: a new question of one project would need a change of the core |
| Each fix round file asks for each case of the same kind | A fix of one place leaves the other places for the next round | Only the developer has the rule: a brief that limits the fix to one file then says something else |
| A member reports a follow-up item, and the lead records it as a row | One writer, so no two members change one list. The row is there in each team, and a backlog page is not | Each member writes the list of the project: edits of one file on two branches, and a page that a core team may not have |
| Answers of the user: more than one reading is an open question | A ruling of the member on an answer replaces the decision of the user | A ruling in the report: the lead sees it after the work is done |
| The steward of this repository needs the owner to change a protocol | A protocol file of the project changes the prompts of several members, as a persona does | No rule: the three lists would allow a change of a prompt as a record |
| A template `findings` with six columns | The form was only a sentence, so a command could not read it. A table is one line for each finding | The eight columns of the older registers: Source repeats the ID, and three columns say what Finding and Evidence can say. A file for each finding: only the lead writes them, so there is no conflict to avoid |
| The column Kind, in free words | A count of a mistake is only possible when the row names it. In one task a kind had 4 rows in 3 rounds, and two written rules did not stop it | A fixed list of kinds: the core cannot know the mistakes of a project |
| The limit of 2 earlier rows, from one or more other rounds | Two earlier rows show that the mistake was in two places, and the new one shows that the fixes did not find each place. It does not matter if one round or two rounds found the first two | 1 row: the first time that a mistake comes back would already ask for a generated test. Rounds in place of rows: two finds in the first review and one in the second would pass. Rows of the same round too: the first review alone could ask for it |
| The member name does not count for the round | The first reviews of two reviewers look at the same commit, so the fix round after them is the first one | The member name counts: the check refuses a good first fix round of a team with two reviewers |
| All `N<n>` rows are one round | The ID names no round. Three rows of one report are one look at the work | Each `N` row is a round: the check refuses a good brief after one report. A column for the round: the lead fills it for each row, only for this case |
| All states and ranks count | A deferred row or a P2 row is the same mistake | Only open P0 and P1 rows: a kind with deferred rows would start at 0 |
| The line `Generated test for <ID>:` in `OPEN FINDINGS` | The field is there, and it names the findings already | A new field: each older brief and each project template would lack it |
| The flag `--landing` | `fix claimed` is right in the middle of a task and wrong at its end. Only the caller knows which it is | A stage in `status.md`: the lead can forget to change it, and the check then passes. A refusal in each run: it stops good files. A new command: it reads the same files |
| `verified` needs the name of a review or verdict file that is there | One task landed with three fixes that were only claimed. A command can check a name | The finding ID in the verdict: the brief of a verdict gives no ID, so that an earlier review does not lead the member |
| `--landing` fails when there is nothing to check | A run over no file is no check | Exit 0: a wrong path of the folder would look like a pass |
| A run without `--landing` reads the three files too | They are task files, and a run with no name checks each task file. The lead can also name one of them after a change | Only with `--landing`: the lead has no way to see a wrong row before the end |
| The smallest checks for `status.md` and `log.md` | Each one finds a real mistake: a status that was not updated, and an entry that is not at the end | A check of each template field: all status files of this repository have the fields, so it would find nothing |
| `stale-status` lets a value name its open findings after `none` | 12 of 24 archived status files write it so, for example `none of rank P0 or P1`. A named finding is not lost | Only the exact word `none` counts: a real stale status has more text, and would pass. Each value that starts with `none` counts: it refuses good files |
| Messages with lines, IDs and states only | The adversarial reviewer can run the command, and it may not read the findings | The text of the finding in a message: the command goes around a deny rule |
| A line that names a finding is a row or a problem, whatever table it is in (owner decision G4b-D5) | A row that the command does not read lets an open finding land. An ID and a state in two cells are what a reader takes for a finding. The cost: `findings.md` can have no table of another kind with an ID and a state in one row | Leave the body of another table free: the command and Markdown do not agree on where a table starts and ends, so an open row can be lost. Read only the lines of one table: a blank line, a text or a line of dashes hides the rows near it. Refuse each line with a pipe outside a table: it stops a text that has a pipe |
| A note for a line in a closed fenced block that names a finding | A register can quote an old row. But a fence in a fence can end a block at another line than in Markdown, and then a real row is in it | A problem: it stops a good file. Nothing: an open row lands with no message |
| With no register, `--landing` reads each `FINDINGS` of a review or a verdict | A later round with a text above its fields is no round for the command, and it can count an open finding | Only the rounds: such a round lands with no message |
| A note in the other checks when the register has a problem | The lead can check `status.md` or a brief alone, and does not see then that a row is not read | A problem: a good brief fails for a mistake in another file. Nothing: the check passes and can miss a finding |
| A fenced block that does not end is a problem in `findings.md` and `log.md`, and a note in each other file | It hides each line below it: a row, an entry or a round. The rows and the entries are what the check of these two files reads. In another file, the newest round can be above the block and be good | A problem in each file: it can stop a good file. Nothing: a newer round is not read, and the older one passes |
| A note for a register with no column Kind | An open task still lands with its older register | A refusal: it stops each open task at the upgrade |
| `ROUND` of a verdict follows `VERDICT NUMBER` | One brief showed two numbers, and a reader had to find out which one was right. That is so in 19 archived briefs | The number of the file for both: a plan review, and a file that failed the form check, make the two numbers differ |
| `Search:` and `must find:` as fixed words | A search with a wrong pattern finds nothing and looks like "no dependents". A known place shows that it works | A guess from free text: a first draft refused good briefs. No check: the rule is a sentence that nobody tests |
| `DEPENDENTS` asks for "change" or "keep" for each hit, and `LIMITS` for the files that may still change | A bare list of hits does not say what the developer does with them. A folder that is out of bounds can hold a dependent | The old text: each hit is a question, and a limit can forbid a change that the task needs |
| No new permission or deny rule | The lead may run `agent-team task check` with any argument already, and no file gets another place | A rule for `--landing` alone: it repeats a rule that is there |

### What the checks miss

- `register-form`: a wrong rank, a wrong kind, and a finding with no row. More text in the
  cell of the ID can hide an ID or make one: `R1-1 (P1)` has the IDs `R1-1` and `P1`,
  `R3-1:2 places` has the ID `R3-1:2`, and `_R3-1_` has the ID `_R3-1_`. A line
  with the ID or the state in no cell of its own, for example a list item with no pipe. A
  real row in a closed fenced block: its note does not stop a landing. A header with a
  column two times: the last one counts. With no column Kind, a row that a line break
  cuts between the ID and the state, and a state that is not one of the five words or is
  in underscores, also when another cell of the row starts with a state. With or without
  the column Kind, a line whose state is not written as one of the five words, when the
  line is in another table, or is below a blank line and has no pipe at its start. Two
  such states are `reopened`, and `fix claimed` with two blanks between its words. The
  form of a table below a first table that has no column Kind: the register gets the note
  of an older one.
- `repeated-kind`: a kind with other words. A finding that `OPEN FINDINGS` does not name
  by its whole ID, for example in the range `R1-1 to R1-4`, or without the member name
  that the register has. A named test that does not exist. A register with no column
  Kind. The `N<n>` rows of two reports count as one round. The member name does not
  count for the round, so the first review of a second reviewer that comes after a fix
  counts as round 1. A row with IDs from two rounds counts for the round of the first ID
  only.
- `no-control`: a search with another command that is not in an item `Search:`. A place
  that the search does not find. One search for two lists, and two searches in one item.
  A search in the text of an item `none: <reason>`, for example a line `Search: ...`
  right below the item, with no list mark. A hit with no "change" and no "keep". The check can also
  refuse an item that is no search, when a dependent itself calls such a command. The
  lead then names the place and leaves out the command.
- `stale-status`: a value that does not start with `none` and lacks an open finding, a
  wrong rank or owner of a named finding, and the other fields. It refuses a value that
  starts with `none` and names a finding in a range or without its member name.
- `log-order`: an entry with a wrong time, an entry that was changed later, and an entry
  whose date is not at the start of a level-2 heading.
- `not-verified`: a named file that does not confirm the fix, a state word of an older
  register that is not one of the five, and a row that is missing. A P0 or P1 finding
  that is `deferred` or `waived` passes: the command does not read if the user decided
  that. It also does not read the commit, the scope or the `VERDICT` of a verdict. The
  lead does that in the landing check. With no register, a round with no `FINDINGS` next
  to a round that has it. With no register, also a round of a review or a verdict between
  two fenced blocks that Markdown ends at another line than the command, or between two
  lines that start with inline code in three backticks. The command reads the round as
  text in a block, and gives no message (`B-063`).
- The newest round of a report, a review or a verdict: a later section that is no round,
  because a text is above its fields or its heading is not of level 2. A run without
  `--landing` then checks the round before it, with no message.
- `--landing` with no register: a file whose name starts like a review or a verdict and is
  not in the form of its name. A run without `--landing` reports such a name.
- Each check of a file that is not named: a symbolic link has no message.
- The words for none: a word in underscores (`_none_`), and in `OPEN FINDINGS` of
  `status.md` also a word after a number (`1. none`). An item `- none` or
  `- none:` with no reason, next to a real item of `DEPENDENTS`.

### Upgrade of a project

- A project whose own lead persona does not extend `core:personas/lead` gets an error at
  `validate`: a member with the role `reviewer` or `adversarial-reviewer` of `task-design`
  needs a member with the role `lead`. The repair is one more include,
  `core:protocols/task-design.md#lead`.
- A register without the column Kind gets a note. `--landing` still refuses its `open`
  and `fix claimed` rows.
- A brief from before this change can fail `no-control`, or `bad-value` for its `ROUND`,
  when the lead checks the whole folder. The lead names the file that it hands over, so
  a new brief passes alone.

## Rejected alternatives

The third column of "The choices" has each one, with what fails.

## Rationale

The rules for the risks, the owner decisions and the plan review hold for each project, so
they are core text, and each has one home. The parts that name a page, an item file or a
trial of this repository stay in its project layer.

The rules for the register, for a repeated kind and for a claimed fix were sentences in
a prompt, and each one was broken in a real task. A check of the form costs one command
and does not depend on the memory of the lead. The checks read only forms: a member still
judges the content.

## Related

- [Team workflow](../30-team-workflow.md): sections 5.1 and 7.
- [Generator design](../20-config-generator.md): sections 7.9 and 10.1.
- [Process feedback](../80-development/50-process-feedback.md): sections 13.4 to 13.6.
- [Plan of this change](../80-development/plans/2026-12-23-backport-g4b-plan.md).
