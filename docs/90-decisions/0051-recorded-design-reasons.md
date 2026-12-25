# ADR 0051: A recorded reason for each design choice

- Status: Accepted
- Date: 2026-12-23
- Amends: [ADR 0018](0018-review-rules-in-core.md) (the rubric ranks a design choice
  with no recorded reason, and the design quality standard asks for the reason),
  [ADR 0037](0037-task-file-templates.md) (a report has the field `DESIGN CHOICES`),
  [ADR 0043](0043-exact-file-names.md) (`task check` calls `Set.Exact` for a path in
  that field, and there a folder that does not list counts as a missing one),
  [ADR 0047](0047-subfolders-of-a-task-folder.md) (`task check` follows a link in the path
  of a place in that field)

## Decision

The owner decided these points on 2026-12-23, or on the date that a point names:

- **The rule.** Each design choice of a change has a recorded reason. The fragment
  `library/fragments/recorded-reasons.md` is the one home of what a design choice is,
  what its reason says and where the reason stands.
- **A change of a value counts**, and a bug fix that adds, changes, moves or removes a
  listed thing needs a reason too.
- **A file.** "A change of a file means its name, its place or its form, not each edit of
  its content." Without this sentence, each edit of a docs page or a prompt needs a
  reason, and then nobody reads the lists. Edits of rules, settings, defaults and limits
  still count, because the list names them.
- **The field.** A report lists each choice with the place of its reason, or `none` with
  the cause. `agent-team task check` refuses a report with no such field, and a place
  whose file does not exist. It looks only for the file, and not for a heading.
  [Section 5.1 of the team workflow](../30-team-workflow.md#51-the-task-file-templates)
  has the form.
- **The reviewers** make a list of their own from the diff first, and then compare it with
  the report.
- **The ranks.** A choice of the change with no recorded reason is P1. One from before the
  change is P2.
- **No reason to give.** When the user was asked for a reason and gave none, the record
  says so, with the date, and the rank is P2. When nobody asked, the rank stays P1.
- **A question about a reason has a proposal** (2026-12-24). A finding about a missing
  reason proposes the reason with its basis, and the one who made the choice only confirms
  or corrects it. The user then answers with one word, and does not have to write a reason
  from nothing.
- **Authors propose too** (2026-12-24). An author that does not know a reason does the
  same, or says that it found no basis. An author often knows more than a reviewer.
- **The exceptions** (the reason is of 2026-12-24). Private code names, tests and the use
  of a recorded pattern are no design choice. "The choices" has the reason that the owner
  confirmed.
- **No trial** (the reason is of 2026-12-24). The rule goes into the core library at once,
  because every project needs it. Choices that nobody can explain later exist in each
  project that uses agent-team, and do not depend on how this repository works. A trial
  here would only delay the rule.

### The choices

| Choice | Why this one | The other way, and what fails with it |
|---|---|---|
| The rule is a fragment of its own, and the design quality standard includes it | The three core personas get it through the standard with no new include, and the steward or a persona of a project can take the rule alone | A point only in the standard: a member that writes a report and no code gets the field with no definition, or about 2000 characters on code |
| The word "changes" in the trigger | A limit that goes from 2 to 3 needs a reason as much as a new one | "adds, moves or removes": a new value of a default lands with no reason |
| An edit of the content of a file is no change of that file | The lists stay short enough to read. An edit of a rule, a setting, a default or a limit still counts, because the list names them | Each edit of a docs page or a prompt needs a reason: nobody reads the lists |
| A bug fix counts when it touches a listed thing | A limit that a fix adds is as hard to understand later as another one | Each bug fix is left out: a time limit lands with no reason |
| A field, and not a section of the report | `task check` finds a missing field, and reads its value | A section: the command does not check the body of a file |
| A field in the core template, although it stops a project that replaces `report` | No report can leave the choices out. The build error names the field and the file, and the repair is one line. ADR 0050 rejected a field `RISKS` for this cost, because the brief had a field for risks already. No field of a report holds choices | A section that the template only suggests: a forgotten list looks like "no choice" |
| Only a report has the field | Only its writer changes files. A reviewer writes its list in its own text | The field in all three: a copy of the field of the report would pass as the list of the reviewer |
| A label before the place in each item, `reason:` after a semicolon | A choice can hold a colon, and an address has one. The form is like `; must find: <place>` of `DEPENDENTS` | `<choice>: <place>`: the command cannot tell where the place starts |
| One item can name more than one choice, and has one place | Choices with one reason are one line, so the lists stay short | One item for each choice: 40 lines that name one place. More than one place in an item: the command looks up the last one, and a missing file before it passes |
| Each list mark starts an item | A nested list is a normal way to write, and each place in it is looked up | Only `-` in the first column: a missing file in a nested item passes |
| The newest round has the choices of all rounds | `task check` reads only that round, so a file that moved is refused | Only the new choices: a reviewer has to read each round |
| `none` needs a cause, and no list comes with it | The writer has to look at the change once, and the reviewer can disagree with a cause. A list after it is a second answer | `none` alone: it is the fastest answer, and it looks like a checked one |
| The place `open`, not with `VERDICT: done` | A member that does not know the reason has a true value, so it does not name a page that gives none | No such place: the member leaves the choice out or invents a place. `open` with `done`: a change lands with no reason. A check of the field `OPEN` too: the lead reads that field anyway |
| A place is looked up in the worktrees | The file can be new in the change, and only the worktree has it | The main checkout: it lacks each new file. The commit: the command would have to run git |
| A path from the root, by its exact name | It is right in each folder where the command runs, and on a disk that ignores case (ADR 0043) | A relative link: a report is in no folder of the repository |
| The text after `#` is not read | The reviewers open each place, and see a wrong heading | A lookup of the heading: a simple reader refused 6 of 9 real anchors in a probe, and 305 of 1757 pages of other projects have a heading that such a reader can get wrong |
| An address is not opened, and only `https://` is one | The command uses no network, and a private ticket would fail. A plain address has no protection on its way | Open it: a slow site stops a hand-off |
| A note with no worktree, not a problem | An archive has none, and its reports are good | A problem: each archived report fails. Nothing: the lead believes that the files were looked up |
| The kinds `bad-value` and `empty-field` | They mean this already, for the other fields | A new kind: one more name for the same repair |
| Each message has the form that is right | A report from before the upgrade has a template with no such field, and its message is all that its writer gets | Only the name of the field: the writer finds the form with a second, wrong try |
| The reviewers list the choices before they read the field | A list that they read first hides what it leaves out | Compare only: a choice that is missing in the report is found by luck |
| A place with no reason is P1 | The check cannot see it: 9 of 25 in the trial | Only a missing place is P1: a writer can name any file |
| A choice for which the user gave no reason is P2 | The next change sees that nobody knows a reason, and no work of a member can add one | P1: the change can never land. No record: the next member asks again |
| A missing link, and a choice that only the report leaves out, are P2 | The reason is there, so the next change is not misled | P1: a new round for one line. No rank: the links and the lists get worse |
| "Do not write a proposal as a fact" | A member that does not know why the user chose a thing can write a likely story, and it then looks like a fact. A proposal says what it is and has its basis, and it goes into no record before the one who made the choice confirms it | No sentence: the field pushes a member to fill it. "Do not invent one" alone: a member then proposes nothing |
| A reviewer that finds no reason, and an author that does not know one, propose it with its basis | The user answers with one word, and does not have to write a reason from nothing. An author often knows more than a reviewer | Only the gap is named: the user has to write each reason from nothing. Only reviewers propose: what the author knows is lost |
| Private code names, tests and the use of a recorded pattern are no design choice | A later change can see without a record if it may change them: nothing outside the code depends on a private name, a test shows what it checks, and the reason of a pattern is recorded already. The lists also stay short enough to read | Each of them is listed: the new check of this change and its tests alone add about 30 names, and the choices that matter are hard to find between them. A second reason for a pattern gives one fact two homes |
| No trial before the core | Every project needs the rule: choices that nobody can explain later exist in each project that uses agent-team, and do not depend on how this repository works | A trial here first: it only delays the rule |
| In a project with neither a design record nor a design page, the reason stands in the text that describes the thing | The core library serves each project, also one with no design records and no `docs/` folder | Only a design record or a design page: a member of such a project has no place to name |
| In a round that writes only a plan, the reason stands in the plan | The choice is in the plan, and not yet in a page or in the code. When the code comes, the newest round names the design record | Only a design record: it does not exist yet in that round |
| A blank after `#` is refused, although the text there is not read | It is most often the start of prose or of a second place, and nobody looks up a second place | It passes: in `docs/a.md#x, docs/gone.md`, the missing file is not seen |
| For the process steward of this repository, the place is the lesson file | Its choices are lesson decisions, and a lesson file has the reason | The whole design quality standard in its prompt, with no such sentence: about 2000 characters on code that it does not write |
| A folder that does not list counts as "no file" | The message names the place, and one worktree that cannot be read does not stop the check | An error, as ADR 0043 has it for a library: the command stops at the first such folder |
| Only a whole word for none, or the text of the form, is no choice | A true choice can start with such a word, for example "none, the rule is new" | Each choice that starts with a word for none is refused: a good report fails |
| The lookup follows a link, also out of the worktree | A page can be a link in the repository, and it is then a right place for its reader. The lookup asks only if the file exists, so it shows nothing of a target outside. | A link is refused: a report that names such a page fails, although a reader can open it |
| One worktree that has the file is enough, and the item does not name its repository | Almost each task has one repository, so the name would be one more part in each item that says nothing. | Each item names its repository: the form gets longer for each report. The cost of this choice: with two repositories, a file that exists only in the wrong one passes |
| The field is the last one, after `DONE WHEN` | A new field at the end moves no field that the members know, and a project that replaces the template adds one line at the end. | A place between two other fields: the fields after it move, and the project has to find the place of the line. Such a position would work too |
| A link in place of a worktree is no worktree | The lead makes each worktree of a task with `git worktree add`, which makes a real folder. So a link there is not a worktree of the task | A link is followed: a file in another folder, for example an old checkout, passes as a place |
| `open` is a fixed word: it counts in any case, and a file with this name at the root is no place | The words for none in this field count in any case too, and the word has one meaning | Only `open`: `Open` is looked up as a file, and the message names a missing file. A file with this name is a place: the command cannot tell the two apart |
| A link in place of `worktrees/` itself is followed | `git worktree add` makes a real worktree through such a link, so the folder can be on another disk, for example a larger one. A link in place of one worktree is another case: there the link stands for the worktree itself | The link counts as no worktree: the command looks for no file, although the worktrees are there. The cost of this choice: a link to a folder with old checkouts passes too |
| The path ends at the first `#`, so a file with a `#` in its name is no place | An address on the web has the same rule, so `docs/a.md#heading` reads as each writer expects. A page with a `#` in its name is rare | The longest path that exists: a wrong path and a wrong heading give the same message |
| The label `reason:` counts in any case, and a place can stand in backticks | A writer puts a path in backticks by habit, and starts a word with a capital. Neither one can hide a wrong place | Only the exact form: a good report fails for its form |
| A folder is no place | A reason is a text, and a reviewer opens the place to read it. A folder does not say which of its files has the reason | A folder counts: `docs/90-decisions` passes for each choice |

### What the check misses

These values pass with no message:

- A place that exists and gives no reason. The section Rationale has a count.
- A choice that the list leaves out, and an item that names no choice, such as
  `- all; reason: docs/a.md` or `- ?; reason: docs/a.md`.
- A wrong or weak `none: <cause>`, for example `none: the user chose it` or `none: todo`.
- A heading that does not exist, and each other text after `#`.
- An address that does not exist.
- A file that is in the worktree and in no commit, that git ignores, or that is empty,
  and a link to a file outside the worktree.
- A path that exists in another repository of the task than the one that the writer means.
- `open` with no question about the reason in `OPEN`. For `blocked` and
  `needs-decision`, `open-fit` refuses an `OPEN` that is only a word for none.
- An old place in an earlier round. The newest round has each choice, so it counts.

The reviewers find the first four: they make the list from the diff and open each place.

### Upgrade of a project

1. Run `agent-team lock`, as for each new core.
2. A project that replaces the template `report` gets a build error that names the field
   and the core file. Copy the field line of the core template, after `DONE WHEN`.
3. A persona of the project that writes a report, a review or a verdict and extends no
   core persona with the rule includes the fragment
   ([user guide, "Change the team"](../07-user-guide.md#change-the-team)).
4. A report that is open at the upgrade gets `missing-field`, with the form of the field.
   Its member adds the field to its newest round.

## Rejected alternatives

The third column of "The choices" has each one, with what fails.

## Rationale

Some choices had a reason that nobody could find, for example the limit of 2 verdicts
`no merge`. A later change then cannot know if it may change them. In four finished
tasks, 9 of 25 listed places gave no reason. A command sees only that a file exists, so
the reviewers have to read it.

## Related

- [Team workflow](../30-team-workflow.md): sections 5.1 and 7.
- [Configuration generator design](../20-config-generator.md): sections 7, 7.3 and 10.1.
- [Plan of this change](../80-development/plans/2026-12-23-design-reasons-plan.md).

## Notes

- 2026-12-25: Step 3 of "Upgrade of a project" linked to "Protocols" in the README. That text moved to
  the user guide, so the link goes there, by commit `95cda73c`.
