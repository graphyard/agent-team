# Team workflow

> **Status:** Implemented (S3).
> Built: everything on this page, including the task file templates, the
> `agent-team task check` command and the definition of done of the developer
> (sections 5.1 and 5.2,
> [ADR 0037](90-decisions/0037-task-file-templates.md)), the `status.md` file
> and the lead steps that use them (sections 5 and 7), and the red run rule
> with the test first, the approval of the exception "no test can run" and the
> skills of `lead` and `developer` (sections 5.2, 6 and 7,
> [ADR 0040](90-decisions/0040-superpowers-skills-and-test-first.md)), and the
> merge gate with the findings register (sections 3 and 7,
> [ADR 0049](90-decisions/0049-merge-gate-in-core.md)), and the checks of
> `findings.md`, `status.md` and `log.md`, with the design of a task and the
> review of a plan (sections 5.1 and 7,
> [ADR 0050](90-decisions/0050-lead-files-and-task-design.md)), and the recorded
> reason for each design choice (sections 5.1 and 7,
> [ADR 0051](90-decisions/0051-recorded-design-reasons.md)), and the cleanup
> command (section 6.2, [ADR 0052](90-decisions/0052-task-cleanup-command.md)).

This page describes how the members of a core team work together on a task:
the lead delegates, the members share a work folder, and each task has its
own git worktrees, also across repos. One run of a team can handle several
tasks, one after another or in turns.

## 1. Intent

The lead runs the work and does not write code. The other members need one
place to hand briefs, reports, reviews and verdicts to each other. A team can
work on more than one repo in one task, and more than one task can run at a
time, without two tasks sharing a checkout.

## 2. Goals, non-goals and anti-goals

Goals:

- The lead splits a task into briefs, gives them to the members, checks the
  results and reports to the user. It does not change code.
- Each task has one folder that holds its briefs, reports, reviews, verdicts, log
  and worktrees.
- One task can change several repos. Each repo of the task has its own
  worktree in the task folder.
- The git rules of the team are written once, in a shared fragment.

Non-goals:

- The rules for messages between members. They are on
  [Messages between members](35-member-messages.md). The files in the work
  folder do not depend on how a brief arrives.
- A command that creates tasks or worktrees. The lead does this with `git`.
- Two runs of the same team at the same time, in one project or in two.
  The name of the herdr core (`HC_SESSION`) and the separation of the work
  root are a matter of `agent-team start`.

Anti-goals:

- The lead changes code without the approval of the user.
- Two tasks write in the same checkout.
- A member deletes a worktree or a task folder that has work in it.

## 3. Approaches that were considered

How the lead is kept from writing code:

1. Prompt and a deny of `Edit`, `Write` and `NotebookEdit`, with `Bash` that
   asks the user (in the `manual` mode). Chosen in principle.
2. Also deny `Bash`. Rejected: the lead cannot run the tests or `git` to
   check the work.
3. Prompt only. Rejected: no limit outside the prompt.

A deny rule of Claude Code wins over each allow rule (the order is deny,
ask, allow, and the first match decides;
[permissions](https://code.claude.com/docs/en/permissions)), so the lead
could not write its briefs with option 1 as is. Of the three ways out,
the owner chose A:

- A. The lead allows `Edit` rules for the work folder, and denies
  neither `Write` nor `Edit`. In the `manual` mode, each other edit asks
  the user. Chosen. The allows cover only the files of the lead in a task
  folder, not the worktrees in it (section 7). `Edit` rules are enough
  because Claude Code matches file writes against `Edit` rules only, and an
  `Edit` rule covers `Write`
  ([permissions](https://code.claude.com/docs/en/permissions#read-and-edit)).
  The core default mode is `auto` ([ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md)).
  That mode enforces deny rules and not allow rules, so each member also has
  deny rules for the paths that its prompt forbids (section 7).
- B. Keep the deny; the lead puts each brief in a message. Rejected: a
  hand-off that only a message carries is an anti-goal of
  [Messages between members](35-member-messages.md#2-goals-non-goals-and-anti-goals).
  A message carries the path of the brief file.
- C. Keep the deny; the lead writes files with `Bash`. Rejected: the user
  approves each brief.

Work on more than one project:

- Reading 1, the same team in several projects at once: out of scope (see
  section 2).
- Reading 2, one run of a team works on several repos together. Chosen.

Who creates the worktrees: the lead, when it writes the briefs. A command
of agent-team is rejected, because it is new CLI work that belongs with
`agent-team start`.

The owner decided these questions on 2026-12-11:

- **Landing is a push only.** When the user asks the lead to land a task,
  the lead runs `git fetch`, then
  `git push <remote> task/<task id>:<default branch>`. The remote accepts
  only a fast-forward. If the push is refused, the lead asks the user, and
  never forces it. The lead never switches branches, merges or
  fast-forwards in the main checkout, so the local default branch can stay
  behind its remote (section 6).
- **Iron git rules.** Whatever the rules of a repo say: a member other than
  the lead never pushes, nobody force-pushes, and nobody runs `git stash`.
  The lead pushes only to land a task, and only when the user asks. The
  rules of a repo win over the rest of the git workflow. For example, in a
  repo that lands work through pull requests, the lead opens a pull request
  only when the user asks.
- **Each team has a work folder.** The launch wrapper creates the work root
  and the manifest trusts it for each team, also when no member uses
  `{{team.work_dir}}` (section 5). [ADR 0016](90-decisions/0016-extra-folders-in-settings.md)
  later took the work root out of `trust_paths`: it needs no trust.
- **A project reached through a symlink** gets a different work root from
  the same project at its real path. This stays a backlog item.

The owner decided these questions later on 2026-12-11:

- **A brief requests commits.** A brief from the lead that tells a member
  to commit on `task/<task id>` is the request of the user to commit
  there. It meets a repo rule such as "commit only when the user asks".
  It is not a request to push. This is an iron git rule.
- **The worktree location wins.** The worktrees of a task are in
  `<task folder>/worktrees/<repo name>/`, also when a rule of the repo puts
  worktrees in another place. This is an iron git rule.
- **Cleanup checks the remote.** A branch goes only when its commits are in
  `<remote>/<default branch>`, and not in the local default branch
  (section 6.2).
- **Land only the reviewed commit.** The verdict or the review that the gate
  of the team asks for names the full commit id of the tip that the lead lands.

[ADR 0010](90-decisions/0010-team-workflow.md) records these decisions.

The members of a team decide which check a landing needs
([ADR 0049](90-decisions/0049-merge-gate-in-core.md)): a `merge` verdict of an
adversarial reviewer, as in the default team, else a review, else the word of
the user. Each round states its scope next to the commit id
([ADR 0012](90-decisions/0012-review-files-by-member.md)). A finding with no rank
counts as P1, so a team without the rubric stops on each finding
([ADR 0018](90-decisions/0018-review-rules-in-core.md)). The core protocols
`review-round` and `merge-verdict` are the one home of these rules, of the
findings register and of the rule for P2 findings
([configuration generator design, section
7.9](20-config-generator.md#79-protocols)).

Two more review rules are in the core library:

- The core `reviewer` runs on opus with high effort.
- The reviewers, and the `architect` in a fit check, rank their findings with
  one rubric (P0 to P3), and the `developer`, the `reviewer`, the adversarial
  reviewer and the `architect` share one design quality standard (section 7).

## 4. The home project

A team run has one home project: the project where the team is built and
started. Its `.agent-team/` gives the libraries, the lock file and the
patches, as before. `repo.path` is the root of the home project.

Other repos enter a run only through a task. The lead creates a worktree of
each repo of the task in the task folder. A repo can be any local git
repository. Its own `.agent-team/` folder, if it has one, is not used.

## 5. The work folder

The work root of a team is:

```text
<data home>/agent-team/work/<home id>/<team name>/
```

- `<data home>` is `$XDG_DATA_HOME`, as the build sees it, or
  `~/.local/share` when that variable is empty or is not an absolute path.
- `<home id>` is the name of the home project folder, then `-`, then the
  first 8 hex digits of the SHA-256 of the absolute path of the home
  project. Two home projects with a team of the same name get different
  work roots. *(Builder call.)* In the name, each character outside
  `[A-Za-z0-9._-]` becomes `_`, so that the id is safe in a path and in
  the glob of the `Edit` rule (section 7). For example, the folder
  `proj[1]` gives `proj_1_-<hash>`. The hash keeps the ids of two such
  names apart.
- The data folder (`<data home>/agent-team`) must not have the characters
  `*`, `?`, `[`, `]`, `\`, `,` or `'`. The first four and `\` change the
  glob of the `Edit` rule. A comma inside `Edit(...)` stays one rule in
  `settings.json` and in `--disallowed-tools`, but `--allowed-tools`,
  which gets the work root, was not checked
  ([live check](35-member-messages.md#4-facts-from-claude-code),
  [backlog](80-development/40-backlog.md)), so `,` stays banned. `'`
  breaks the quoted paths of the cleanup command (section 6.2). The
  build fails with an error that names the data folder and the character,
  for example `data folder /x/a*b/agent-team has the character "*", which
  a tool rule cannot hold`.
- A new variable `{{team.work_dir}}` is the absolute path of the work root.
  It can be used in prompts, in tool rules and in `add_dirs`.
- The work root is outside each repo, so no repo must ignore it, and a task
  across repos has one place. The build checks this when a member has a tool
  rule that holds the project root, for example the main checkout deny
  `Edit(/{{repo.path}}/**)` of `developer`: such a rule can name the files of
  a work root below the project root, and the member could not write its own
  files. The build does not read the rule, so it also fails for an allow rule
  that holds the project root (owner decision G2b-45). The error names the
  work root, the project root, the member and the rule, for example `work root
  /p/data/work/p-1a2b3c4d/t is inside project root /p, and rule
  Edit(//p/**) of member developer holds the project root`. The default data folder
  `~/.local/share/agent-team` is below the project root when the project is
  the home folder.
- The build does not create the work root. The launch wrapper of each
  member creates it (`mkdir -p`) before it starts the agent, and stops
  when `mkdir` fails, because
  a folder in `additionalDirectories` should exist (the Claude Code docs do
  not say what happens when it does not).

Each task has a folder in the work root:

```text
<work root>/<task id>/
  task-brief.md         # the lead: the ask of the user, written once (R6, R9)
  status.md             # the lead: the current state, rewritten after each hand-off
  log.md                # the lead: decisions, the order of landing, the rulings of the members
  findings.md           # the lead: each finding of the task with its state, from the first finding on
  briefs/
    brief-<member>.md   # the lead: goal, acceptance criteria, limits, worktrees
    brief-<member>-fix-<n>.md  # the lead: a later round of that brief, <n> from 1 for each member
  outputs/
    report-<member>.md  # the member: result, evidence, open questions
    review-<member>.md  # a reviewer: findings, verdict, the commits reviewed
    design-<member>.md  # the architect: the design of the task
    verdict-<n>-<member>.md  # the adversarial reviewer: one file for each merge verdict
    data-<member>/      # each other member: its scripts, data and long material
    probes-<member>/    # the adversarial reviewer: its probe scripts, their output and long material
  worktrees/
    <repo name>/        # git worktree of the repo, on the branch task/<task id>
```

- The lead chooses the task ID: lowercase letters, digits and `-`, starting
  with the date, for example `2026-12-11-login-timeout`. The ID is also part
  of a branch name, so it must be a valid git ref part.
- `<repo name>` is the name of the folder of the repo. Two repos with the
  same folder name get a suffix `-2`, `-3` in the order the lead adds them.
- Each member works only in the task folder and in the worktrees that its
  brief names.
- The lead makes `briefs/` and `outputs/` with the task folder.
  `agent-team task check` and a field of a brief name a task file without its
  folder, because the folder follows from the name (section 5.1,
  [ADR 0047](90-decisions/0047-subfolders-of-a-task-folder.md)).
- A member puts its scripts, data and long material in its own
  `outputs/data-<member>/` folder. It reads a probe script of another member
  and runs a copy of it, and it writes nothing in the folder of another
  member. A clone of a repo goes in a scratch folder outside the work folder
  only.
- A run of the team keeps its `status.md` and `log.md` in a folder of its own
  in the work root, which is not a task folder.
- The core protocol `brief-report` (`library/protocols/brief-report.md`,
  [configuration generator design, section
  7.9](20-config-generator.md#79-protocols)) and step 1 of the core lead
  (`library/personas/lead.yaml`) are the one home of
  the rules for the files of a later round of a brief (the line
  `brief-<member>-fix-<n>.md` of the tree), the reading order of a member,
  the start tip of a hand-off and the check for a task folder with the same
  task ID. `validate` and `build` refuse a member name that clashes with a
  round file name ([configuration generator design, section
  7.4](20-config-generator.md#74-team)).
  [ADR 0036](90-decisions/0036-round-files-and-start-of-a-task.md) records
  the decision and amends
  [ADR 0015](90-decisions/0015-brief-file-per-fix-round.md).
- A file that one member writes has its member name, so that two members on
  one persona do not share a file
  ([ADR 0012](90-decisions/0012-review-files-by-member.md)). The
  adversarial reviewer writes its probes in `outputs/probes-<member>/` of the
  task folder, never in a worktree.
- The folder `archive/` of the work root is not a task folder. It keeps a copy
  of each file of a finished task, without its worktrees (section 6.2).

### 5.1 The task file templates

[ADR 0037](90-decisions/0037-task-file-templates.md) records the decisions of
this section. Each task file that has a fixed shape has a template in the
`task-templates/` folder of the core library (the name is not `templates`,
because the session folder already has the herdr templates of the members). The lead copies a template and fills
it in; `agent-team task check` checks the result. A member finds the templates
through the variable `{{team.task_templates_dir}}`: the build copies the winning
templates into the session folder, so a project can replace one
([configuration generator design, sections 7.1 and 8](20-config-generator.md)).
The templates are named by the kind of file. Their names hold no member and no
persona (R12). The file that a template produces keeps the name of its member
(section 5 and ADR 0012).

| Template | Produces | Written by | Read by |
|---|---|---|---|
| `task-brief` | `task-brief.md` | lead, once for each task | each member, `task check` |
| `change-brief` | `brief-<member>.md` and its round files, for a member that changes files | lead | that member, `task check` |
| `review-brief` | the same, for a member that writes a review | lead | that member, `task check` |
| `verdict-brief` | the same, for a member that writes a merge verdict | lead | that member, `task check` |
| `report` | `report-<member>.md` | a member that writes no review, no verdict and no design | lead, `task check` |
| `review` | `review-<member>.md` | a reviewer, and an architect for a fit check | lead, `task check` |
| `verdict` | `verdict-<n>-<member>.md` | an adversarial reviewer | lead, `task check` |
| `status` | `status.md` | lead | lead (to resume), the user, `task check` |
| `log` | `log.md` | lead | lead, `task check` |
| `findings` | `findings.md` | lead | lead, `task check` |
| `design` | `design-<member>.md` | an architect | lead, developer, adversarial reviewer, `task check` |

A brief template ends in `-brief`, so that no template name has the form
`brief-<member>.md` of a task file. The `TEMPLATE` of a brief for a member names
a template that ends in `-brief` and is not `task-brief`.

**The task brief (R6, R9).** The task brief is the ask of the user, written once.
It changes only when the owner approves or changes the acceptance criteria of a
design (core protocol `design-file`). Until an orchestrator exists, the lead writes it, as
`task-brief.md` in the task folder, from the template `task-brief`. Its fields,
in order, are `TASK ID`, `GOAL`, `CONTEXT`, `PERSONAS`, `CONSTRAINTS`,
`STOP AT`, `DONE WHEN` and `REPORT` (the parts of R6). The `DONE WHEN` of the task
brief is a list of items `- T<n>: <condition>`, with `<n>` a number from 1 with no
leading zero. The ID is part of the text of the item, and so of each copy of it
(T-16). The condition of an item is the text of the user. Each part has a value
that is not empty and not the placeholder, as for any field. `CONTEXT`,
`PERSONAS` and `CONSTRAINTS` may be `none`. A brief for a
member copies `GOAL` into `TASK GOAL`, and the items of `DONE WHEN`, each with
its ID, into `TASK DONE WHEN`, word for word (R6). The byte check of that copy
belongs to the orchestrator task, as do the deny rules that keep the other
members from writing `task-brief.md`.

**The design file.** In a team with an architect, the design of a task is
`outputs/design-<member>.md`, from the template `design`
([ADR 0065](90-decisions/0065-an-architect-writes-the-design.md); the core
protocol [`design-file`](../library/protocols/design-file.md) says who writes
and reads it). It starts with the header of a report (R11). It is one document
with no round section: a second round section is `field-order`. `task check`
reads it as it reads a report: the values of `VERDICT`, the conditions of
`DONE WHEN`, and an open question for `blocked` or `needs-decision`. Its field
`CHANGE KINDS` has the form and the check of `DEPENDENTS`.

A design that is `done` gave each field an answer:

- No field has the word `open` as its whole value, which the writer puts into a
  field that is not filled yet (`unfilled-field`).
- From `GOALS` on, a word for none has a reason, as in `DEPENDENTS`
  (`empty-field`).
- `APPROVAL` is no word for none, also with a reason (`empty-field`), and does
  not start with the word `open` (`unfilled-field`), because the owner approved
  the requirements.

**Field lines.** A template is Markdown. `task check` reads three kinds of line:

- A fenced block is the text from a line that starts with three backticks or
  three tildes to the next such line, or to the end of the file. `task check`
  reads no field line, heading line or `## Not checked` line inside a fenced
  block. A block that does not end hides each line below it, for example a new round.
  So `task check` gives a note with its line, and a problem in `findings.md` and
  `log.md`.
- A heading line is a line outside a fenced block that starts, in its first
  column, with 1 to 6 `#` characters and then a blank, such as `## Round 2`. A
  line such as `#123` is not a heading line.
- A field line is a line outside a fenced block that starts with a name in
  capital letters and a colon, and then a blank or the end of the line, such as
  `SCOPE: the parser`. So `SCOPE:the parser` is not a field line.

The value of a field is the rest of its line and the lines up to the next field
line or the next heading line, whichever comes first, so the body of a file after
its header is not part of the last field. A line of a value that starts with a
capital word and a colon, such as `NOTE:`, is a field line, and `task check`
reports it as an unknown field. An author puts quoted output in a fenced block
(the role `member` of the core protocol `brief-report`, section 6), and the messages of
the problems that quoted output causes say so. Text in angle brackets, such as
`<the goal>`, is a placeholder.

**The header of a file (T-36).** The header is the run of field lines at the top
of the file. One heading line of level 1, the title, may come before it, and the
templates show it. The header ends at the next heading line. Text before the
first field line is not checked. The fields of a template are the field lines of
its header, in order, so a template has no heading line between two of its
fields. A file that follows a template has the same fields in the same order in
the header that `task check` reads (the header, or the newest round, as the next
rules say), and each value is not empty and is not the placeholder text of the
template. Text of a template that is not a field line (sections, guidance) is not
checked. A template holds no `{{...}}` variable, because the build copies it as it
is.

**The header of a brief (R10).** The three brief templates start with the same
fields:

| Field | Value |
|---|---|
| `TEMPLATE` | the name of the template that the brief follows, for example `change-brief` |
| `TASK ID` | the task ID |
| `MEMBER` | the member that gets the brief |
| `LEAD` | the session name of the lead, where the member sends its hand-off |
| `ROUND` | `first brief`, or the kind of the round and its number: `Fix round 2` or `Review round 2` in `brief-<member>-fix-2.md`, and `Verdict 3` in the round file whose `VERDICT NUMBER` is 3 (ADR 0036, ADR 0050) |
| `BUILDS ON` | the file that this round builds on, or `none` for a first brief |
| `TASK GOAL` | the `GOAL` of `task-brief.md`, copied word for word (R6) |
| `MEMBER GOAL` | the goal of this brief |
| `WORKTREES` | the path and the branch of each worktree that the member may use, or `none` |
| `READ FIRST` | the files to read first |
| `SCOPE` | what the member may do |
| `OUT OF SCOPE` | what it may not do |
| `TASK DONE WHEN` | the items of the `DONE WHEN` of `task-brief.md`, copied word for word (R6) |
| `DONE WHEN` | the conditions that end this brief (below) |
| `MAY NOT READ` | the files of the task folder that the member may not read, or `none` |
| `FILE TO WRITE` | the name of the output file of the member, without its folder |
| `HOW TO REPORT` | how the member hands off: the message and its content |

After the header, each brief template has the fields of its kind:

- `change-brief`: `ACCEPTANCE CRITERIA` (each with an ID `A1`, `A2`, ...),
  `OWNER DECISIONS`, `LEAD RULINGS`, `OPEN FINDINGS`, `DEPENDENTS`, `CHECKS`
  and `LIMITS`. `DEPENDENTS` is required. A value that is only one of the words
  `none`, `n/a`, `na`, `-`, `nothing` or `no` is refused. The comparison ignores
  the case of letters, the blanks around the value and a final full stop, the
  backticks and the stars around the word, and
  the mark of a value that is one list item (`- none`). So
  an item `- none` next to a real item, or two such items, passes (T-65). The
  value may use such a word only in the form `<word>: <reason>`, for example
  `none: no name is added`. The reason is not empty and is not one of the words
  itself. Each other field of a brief needs only text that is not empty and is not
  the placeholder. For each thing
  that the change adds, changes, moves, renames or removes, it lists what depends on it
  (the other side of each interface, each list or enum that names it, each copy of a
  changed rule, each other use of a name, the callers, the docs, the config and the
  data), with "change", or "keep" and its reason, for each hit. It gives, as evidence, one
  search for one list, each as an item
  `- Search: <command>; hits: <count>; must find: <place>`. `task check` refuses an item
  that starts with `Search:`, or that has a command `git grep`, `grep` or `rg` in
  backticks, when the item has no `must find:` with a place (`no-control`). Each list mark
  starts an item, also an indented one, and the lines of an item are read as one text, so a
  line break changes nothing. A nested item that is no search belongs to the search before
  it. A place that is only such a word, or that starts with `none`, is no place, also in
  backticks or in bold. A search
  that finds nothing needs such a place too, because it can be a wrong search. A list
  in another file is text, and passes. When a dependent itself calls such a command,
  name its place and leave out the command: else the item reads as a search. An
  item `<word>: <reason>`, for example `none: <reason>`, is no search, so its text can
  name a command. Each other item of the value is still checked. For a
  change of generated output (for example
  files that a test compares with golden files), it names the output before and
  after the change. A project adds its own guidance for the field to the prompt
  of its lead with a persona patch. The field exists because of findings R1-1
  and V1-1 of the second dogfood run: a change added a member that writes a
  verdict, and the generated hand-off text in `internal/resolve/handoffs.go`
  still said "report or review". Nobody had listed the text as a dependent. A
  protocol between members
  ([configuration generator design, section
  7.9](20-config-generator.md#79-protocols)) is one kind of dependent that the
  build checks.
- `review-brief`: `REVIEW SCOPE` (the plan, the whole task branch, or which commits or
  finding IDs), `COMMIT` (the full commit id to review, one for each
  repository), `REQUIREMENT SOURCES` (the plan, the design pages, the design
  records and the owner decisions), `OPEN FINDINGS` and `LIMITS`.
- `verdict-brief`: `VERDICT NUMBER`, `REVIEW SCOPE`, `COMMIT`,
  `REQUIREMENT SOURCES` and `LIMITS`. `MAY NOT READ` names the review files,
  `findings.md`, `log.md`, `status.md`, the notes of the lead, each earlier verdict and each
  data folder of a reviewer in `outputs/`.

**DONE WHEN (R32).** The `DONE WHEN` of a brief is a list of conditions, one
item for each condition, in the form
`- D<n> [<kind>] serves <T-IDs>: <condition>`. `<n>` is a number from 1, with no
leading zero, and each ID is used once in a file. The kind is `command` (a
command and its expected result), `file` (a file with given content) or `commit`
(a commit on the task branch). `<T-IDs>` is the list of the IDs of the
`TASK DONE WHEN` items that the condition moves toward, such as `T1, T2`, or the
word `gates` for a condition that serves only a gate of the lead. So a reader and
`task check` can see which condition of the task each condition of the member
serves. A `T` ID must be an item of `task-brief.md`, and each condition has the
clause. The conditions add to
the gates of the lead and never replace them (R7), and they move the task
toward `TASK DONE WHEN` without weakening it. The lead replaces a condition that
no command, file or commit can show before it sends the brief. A member that
finds a condition that it cannot meet, or that conflicts with `SCOPE`, stops and
reports `needs-decision`. It does not change the condition.

**The header of a report, a review and a verdict (R11).** The three output
templates start with `VERDICT`, `SUMMARY`, `EVIDENCE`, `FILE` (the path of a
file with the long material, or `none`), `OPEN` (the open questions for the
lead, or `none`), `NEXT` and `DONE WHEN`. The values of `VERDICT` are fixed:

| File | Values of `VERDICT` | More fields |
|---|---|---|
| report | `done`, `blocked`, `needs-decision`, `failed` | `DESIGN CHOICES` |
| review | `approve`, `approve-with-nits`, `changes-requested`, `blocked` | `COMMIT`, `REVIEW SCOPE`, `FINDINGS` (`P0 <n>, P1 <n>, P2 <n>`) |
| verdict | `merge`, `no merge` | `COMMIT`, `REVIEW SCOPE`, `FINDINGS` |

The `VERDICT` of a review or a verdict must fit its `FINDINGS` (problem kind
`verdict-fit`):

| `VERDICT` | Counts that it needs |
|---|---|
| `approve` | P0, P1 and P2 are all 0 |
| `approve-with-nits` | P0 and P1 are 0 |
| `changes-requested` | P0 plus P1 is at least 1 |
| `blocked` | no rule |
| `merge` | P0 and P1 are 0 |
| `no merge` | P0 plus P1 is at least 1, or the file has a section `## Not checked` with at least one list item |

A `## Not checked` section is a heading line that is exactly `## Not checked`,
followed by at least one list item before the next heading line of level 1 or 2. A list item starts with `-`, `*` or a number and a full stop. Its
text is not empty and is not one of the words of `DEPENDENTS` above, so that
`- none` does not count. A verdict that has no P0 or P1 finding and writes `no
merge` lists in this section what it could not check. The `verdict` template has
the section.

**The brief of an output file.** An output file answers the newest brief of the
member whose `FILE TO WRITE` does not name another task file of the member, and else the newest
brief. So a member with two output files, such as a design and a review, has each
one checked against its own brief. A verdict file `verdict-<n>-<member>.md`
answers a brief whose `VERDICT NUMBER` is `<n>`, so a later verdict brief does not
change the check of an earlier verdict. A `VERDICT NUMBER` is a number from 1 with no
leading zero, and each brief of a member has its own: `task check` reports
another form, and the later brief of two with one number, as `bad-value`
(T-55). So when a verdict file fails the check, the round file that sends it
back has the next `VERDICT NUMBER`. The check of the whole folder still reports
the earlier verdict file, because that file does not change. When an earlier
brief of the member cannot be read, its number is not known, and the brief
that is checked gets a `file-name` problem. A run that names only an output
file reads its brief, but does not report the problems of that brief: the
check of the brief reports them. A symbolic link is not a brief.

The `DONE WHEN` of an output file has one item for each condition ID of the
brief that it answers, in the form `- D<n>: met: <evidence>` or
`- D<n>: not met: <reason>`. It has no other ID. `VERDICT: done` is allowed only
when each item is met.

**DESIGN CHOICES.** Only a report has this field, because only a member that changes
files writes a report. The fragment `recorded-reasons` (section 7) says what a design
choice is. The value has one of two forms:

- `none: <cause>`, for a member with no design choice. The words for none are those
  of `DEPENDENTS`. No list and no `; reason:` comes with it.
- A list with one item `- <choices>; reason: <place>` for each place. One item can name
  more than one choice, and it has one place. Each list mark starts an item, also an
  indented one, and the lines of an item are read as one text.

A place is one of these:

- The path of a file from the root of a repository of the task. After the path, it can
  have `#` and a text with no blank, for example the anchor of a heading. `task check`
  looks for the file by its [exact name](20-config-generator.md#7-inputs) in each
  folder of `worktrees/`, and one worktree that has it is enough. It follows a link in
  this path, and a link in place of `worktrees/` itself, because git makes real worktrees
  behind it. A link in place of one worktree is no worktree. It does not read the text
  after `#`, so a wrong heading passes. A path that holds a `#` itself is not found.
- An `https://` address. `task check` does not open it.
- `open`, for a reason that the member asks for in the field `OPEN`. It does not go with
  `VERDICT: done`.

When the task folder has no worktree, as in an archive, or its `worktrees/` does not
list, `task check` looks for no file and prints a note. A problem is `empty-field` for a
word for none with no cause, and `bad-value` for each other one. The newest round has the
choices of all rounds of the member, because `task check` reads no other round. The
command cannot see if a place gives a reason: the reviewers open it
(`fragments/review-rubric.md`).
[ADR 0051](90-decisions/0051-recorded-design-reasons.md) has the reasons, and the values
that pass and are wrong.

**Rounds of an output file (T-25, T-45).** A round section is a heading line of
level 2 (`## Round 2`, `## Fix round 2`, or the heading that the kind of file
uses) whose first line that is not blank is a field line. Blank lines between the
heading and the first field are allowed. The fields of the round are the field
lines from there to the next heading line, with their own `VERDICT`, `COMMIT`,
scope and the other fields. A level-2 heading that no field line follows is a
section of the body, not a round (for example `## Not checked`, `## Rulings`,
`## Process notes`, or a `## Round 1` that holds only text). A header at the top
of the file counts as round 1, and each later round is a round section with its
own header. `task check` checks the newest round: the last round section, or the
header at the top when the file has no round section. An earlier round stays as
written and is not checked. So the header at the top may be followed by later
round sections, and a file with one round has its header at the top.

A heading line between two fields of a header ends the header (T-36). If it is a
level-2 heading that a field line follows, it starts a round section, and the
fields before it are an earlier round that is not checked: the newest round is
that section, and `task check` reports `missing-field` for each field that it
lacks. Any other heading line leaves the fields after it out of the header, so
`task check` reports `missing-field` for each of them.

**A heading before the header (T-41, T-46, T-47).** A file has no header when a
heading line other than the title comes before its first field line, or when it
has no field line. A file that has no header and no round section, and has a
heading line other than the title, gets one problem `heading-before-header`, and
no `missing-field` problem. The message names the first such heading line. A file
that has no header, no round section and no heading line other than the title (a
file of 0 bytes, or text with no field line) gets `missing-field` for each field
of its template. A round section with no field line before a later round section
with field lines is not a problem, because the file has a round section.

**The three files of the lead.** `agent-team task check` also reads `findings.md`,
`status.md` and `log.md`. Each message gives a line number or a finding ID and never
the text of a finding, so that a member that may not read the register learns
nothing from it. The core protocols `review-round` and `merge-verdict` have the
rules for the content.

- **The form of `findings.md`** (`register-form`). The file has a table with an
  ID and a state. Each such table has the columns of the template `findings`, in any
  order. Each row has as many cells as the header, with `\|` for a `|` in a cell. The
  column ID has an ID (a word with a digit), the column Kind is not empty, no ID is in
  two rows, the rank is `P0`, `P1` or `P2`, and the state starts with `open`, `fix claimed`, `verified`, `deferred` or
  `waived`, with any text after it. A table with no row passes. A register with no
  column Kind is from before the template: it gets a note, and its form and its kinds
  are not checked.
- **No finding is lost in `findings.md`** (`register-form`). A line names a finding when
  it has an ID in one cell and a state at the start of another cell. Outside a fenced
  block, the command reads such a line as a row, or it is a problem with its line number,
  whatever table it is in. So a table of another kind with an ID and a state in one row
  goes in another file. In a fenced block, such a line gets a note and no problem,
  because a register can quote an old row. A fenced block that does not end is a problem.
- **The rows of `findings.md`.** A line with a pipe above a separator (dashes with a pipe)
  is the header of a table, and each further line with a pipe is a row of it, also a row
  of dashes, and with or without a pipe at its start. A line with no pipe, a heading or a
  list item ends the table. Below that, a line is still a row of the register when it
  starts with a pipe or names a finding, up to the header of another table. Each other
  text with a pipe is free there. All this holds also for a register with no column Kind,
  where a row that names a finding and has another number of cells than the header is a
  problem too.
- **A repeated kind** (`repeated-kind`). A round file from `change-brief` names
  findings in `OPEN FINDINGS`. For each kind of these findings, the command counts the
  rows of that kind that are before the last named one and from another round. All
  states and all ranks count. With 2 or more such rows, `OPEN FINDINGS` must have a
  line `Generated test for <ID>: <the test or the check>` for one of the named
  findings of that kind. The test can be on the next line of the same item or in an item nested in it, and a text
  that starts with `none` names no test. Kinds are compared without case and extra blanks. The round
  of a row is its first ID without the member name and without the part after the last
  `-`: `reviewer:R1-1` and `reviewer-2:R1-2` are both in the round `R1`. An ID `N<n>`
  names no round, so all rows with such a first ID are one round.
- **`status.md`** (`stale-status`, `missing-field`). Each field `OPEN FINDINGS` that
  starts with `none` names each finding of `findings.md` that is `open` or `fix claimed`
  by its ID, for example `none of rank P0 or P1. P2: R1-2`. One ID of a
  row with two IDs is enough. The mistake that it finds: a register or a status that was
  not updated. This check and the one for a repeated kind read `findings.md`. When it has a problem,
  they give a note, because they can miss a finding.
- **`log.md`** (`log-order`). The dates of the level-2 headings that start with a date
  do not go back. An entry with no time is compared only by its day, and a time below it
  is compared with the time above it. The mistake that it finds: an entry that is not at
  the end.
- **The landing** (`not-verified`). `agent-team task check --landing <task folder>`
  checks only `findings.md` and `status.md`. In the middle of a task, `open` and
  `fix claimed` are right states, so only this form refuses them. It also refuses a
  `verified` row whose evidence names no review or verdict file that is in the task
  folder. When `findings.md` does not exist, each review and each verdict must have no
  finding. Each field `FINDINGS` of the file counts, also in a section that is no round.
  One that counts a finding or that is not in its form is a problem. These are problems
  too: a fenced block that does not end, a review or a verdict in a wrong folder, and one
  that is not a regular file. A file with no `FINDINGS` gets a note.
  When the folder has no register, no review and no verdict, the command fails
  with `no task file to check`.

An ID in a text is the whole ID, with the member name when the register has one: the
commands do not read a range (`R1-1 to R1-4`) or an ID without its member name. These
are more things that the checks miss: `N` rows of two different reports count as one
round. The first review of a second reviewer that comes after a fix counts as round 1. `--landing` passes a P0 or P1 finding that is `deferred` or `waived`, and does not
read if the user decided that. It also does not read what the named review or verdict
says about the finding. [ADR 0050](90-decisions/0050-lead-files-and-task-design.md) has
the full list.

ADR 0012 asks each review round to name its tip and scope,
and each round has its own `COMMIT` and scope fields for that. The rule that a
member writes each round as a new section and does not change an earlier round
has one home, the role `member` of the core protocol `brief-report`, which
each member reads (R3-1).

The `report` template has a section `## Rulings` for the rulings of the member
(R9): each ruling gives what, why and the cost if it is wrong. The lead copies
each ruling into `log.md`.

**Values that `task check` compares with the file.** `TASK ID` is the name of the
task folder, `MEMBER` is the member of the file name, and `ROUND` and `BUILDS ON`
fit the file name (a file `brief-<member>.md` has `first brief` and `none`; a file
`brief-<member>-fix-<n>.md` names its kind and number, where the number of a verdict
is its `VERDICT NUMBER` and not the number of the file, and the file that it builds
on exists in the folder of its kind, by its
[exact name](20-config-generator.md#7-inputs), and is not that round file or a
later round file of its member). In an
output file, `FINDINGS` has the form `P0 <n>, P1 <n>, P2 <n>`
and `COMMIT` has at least one full commit id. `VERDICT` is one value of the table
above. A value that fails one of these is a `bad-value` problem. The paragraph
"DESIGN CHOICES" has the values of that field.

**Round files.** A round file `brief-<member>-fix-<n>.md` follows the same
brief template as the first brief of the member, with every field filled in.
`ROUND` and `BUILDS ON` say which round it is and which file it builds on.
`ROUND` is the one source of the kind of a round: the title does not name it
(this amends ADR 0036). The newest round file is complete in itself. A member still reads the first brief and
each round in order (section 5 and ADR 0036).

**`status.md` and `log.md` (R9).** Only the lead writes both. `status.md` has the
fields `STAGE`, `MEMBERS`, `GATES PASSED` (each gate with its evidence),
`OPEN FINDINGS`, `STOP AT` and `OWNER DECISIONS`. The lead rewrites it after each
hand-off, so that it shows the current state and a new lead can resume from the
task folder. How the lead resumes is a rule of step 1 of the core lead
(`library/personas/lead.yaml`), its one home
([ADR 0036](90-decisions/0036-round-files-and-start-of-a-task.md), as
[ADR 0037](90-decisions/0037-task-file-templates.md) amends it). `log.md` is append-only: dated entries with their author, the order
of landing, and the rulings of the members. Its template shows one example entry
under a heading that marks it as an example, and a task log leaves it out, so
that a lead writes dated entries and not sections by topic (T-51). "The three files
of the lead" says what `task check` checks in them. Their deny rules for the other members, and
their use by the orchestrator, belong to the
[orchestrator design](40-orchestrator.md#56-task-files).

**The command.** `agent-team task check [--landing] <task folder> [<file>...]`
checks the task files of a task folder against the templates in effect and the
rules for the three files of the lead. The folder of a file follows from its name:
`task-brief.md`, `findings.md`, `status.md` and `log.md` are at the top, a brief is
in `briefs/`, and a report, a review, a verdict and a design are in `outputs/`
([ADR 0047](90-decisions/0047-subfolders-of-a-task-folder.md)). `--landing` is the
form for a landing ("The three files of the lead"). A `<file>` is
the bare name. The lead runs the command on a file before it hands the file
over, and on a report before it accepts the report
([configuration generator design, section 10.1](20-config-generator.md#101-agent-team-task-check)).
The lead needs `agent-team` on its `PATH`, in a version that has `task check`.
When the command is missing, or does not know `task check`, the lead tells the
user, and does not report the check as passed (T-57).

**Edge cases that the design answers.**

- A brief or an output file that is in another of the three places of the task
  folder, also `task-brief.md` in `briefs/` or `outputs/`, gets the problem
  `misplaced`, which says where to move it. It is not checked, and a brief that
  is misplaced is not the brief of an output file. So a task folder with all its
  files at the top fails until the lead moves them. A probe folder or a data
  folder at the top gets `misplaced` too, in a run of the whole folder.
- A project that replaces a template: the file that a brief follows is the
  template in effect for the project, and the library loader checks the
  replacement (the rule is in the
  [configuration generator design, section 8](20-config-generator.md#8-merge-rules)).
- A project that adds a brief template with a new name: the library loader checks
  its header, so that R10, R11 and R32 hold for it too (T-28, T-32). The rule is in
  the [configuration generator design, section 8](20-config-generator.md#8-merge-rules).
- A brief with no `TEMPLATE` field (a brief from before the templates), and an
  output file whose brief has no `TEMPLATE` field (T-24, T-26): `task check`
  skips the file, which means that it makes no template check of it. It checks
  the file name and the rounds, and that the output file has a brief of the same
  member. A verdict file whose number no brief of the member has is skipped in the
  same way when a brief of the member has no `TEMPLATE` field. It prints one note
  line for the file, and counts the
  file as checked, so that a skipped file does not make the command fail.
  The round checks stay for a skipped brief (T-34), so an archived folder with a
  real gap in its round numbers fails: `task check` is meant for open task
  folders. `task-brief.md` has no `TEMPLATE` field and is never skipped.
- A task folder with a first brief with no `TEMPLATE` field and a later round file
  that has one: the first brief is skipped with a note, the round file is checked
  against its template, the output file of the member is checked against the
  brief that it answers, and the rule for `no-task-brief` below applies.
- A condition that conflicts with `SCOPE`, or that a member cannot meet: the
  member reports `needs-decision`, and `OPEN` is not `none`. A report with
  `needs-decision` or `blocked` and `OPEN: none` (also as one list item,
  `- none`) is a problem of its own kind, `open-fit`. The kind `verdict-fit` is only for the counts of a review or a
  verdict. A report with
  `VERDICT: done` and a condition not met fails the check. A member cannot
  change or add a condition: its report may have no ID that the brief lacks.
- A review or a verdict that uses a value of the report, or the reverse, fails
  the check.
- A review or a verdict whose `VERDICT` does not fit its counts fails the check
  (the table above).
- A brief whose condition names a `T` ID that `task-brief.md` lacks is a
  problem, also when `task-brief.md` has no valid item. The conditions of a
  brief that has the field `TEMPLATE` (a brief written from the templates)
  name the items of `task-brief.md`, so `task check` also checks that file
  when a checked brief has the field (T-66). A run that names only the brief
  so reports the problems of both files, and counts `task-brief.md` one time.
  When `task-brief.md` cannot be read, it gets a `file-name` problem, and no
  `T` ID is reported as unknown. In a task folder with no `task-brief.md`,
  such a brief gives a problem. A run that checks only brief files with no
  `TEMPLATE` field, or no brief file, does not read `task-brief.md` and does
  not report that it is missing.
- A round file without its first brief (`no-first-brief`, a problem of the round
  file with the lowest number of the member), a gap in the round numbers of a
  member (`round-gap`, one problem for the member, not one for each missing
  number: it names the first round file after the gap, and its message lists the
  missing numbers), an output file without a brief of the same member, a verdict
  file whose number no brief of the member has (`no-brief` for both, unless the
  file is skipped), and a file name that looks like a task file but does not
  follow the forms of section 5 are problems.

### 5.2 The definition of done of the developer

This section is the one home of the core text of each check. The core
`developer` includes the fragment `fragments/definition-of-done.md`, which holds
this text. It tells the developer that a reviewer will judge the branch with the
checks below, and asks for a table in its report, one row for each standard
check, with its result and its evidence (a command and its output, or
`path:line`). A check that the developer cannot do reads "not done" with the
reason. The results of the `DONE WHEN` of the brief go only in the field
`DONE WHEN` of the report, not in the table (T-53). The standard checks are
these:

1. Requirements: each acceptance criterion, owner decision and ruling of the
   brief is met, with the test that shows it. An answer or ruling that has more
   than one reading is an open question for the lead, not a choice.
2. Mutants: for each new or changed test, a change of the code under test that
   the test must catch (remove a check, flip a condition, change a bound), the
   failing output, and the undo. A mutant that passes is a missing test: the
   developer adds it.
3. Loops in tests: a test that loops over cases, filters them or groups them
   counts the cases that it compared and checks each count against a fixed number
   written in the test. It fails on zero cases and on a wrong count, and a mutant
   that skips cases proves it.
4. Another tool decides: when the behavior must match another tool (for example
   git), the test runs that tool.
5. Docs agree: the developer searches the docs pages, the design records (for
   example ADRs), the doc comments and the test comments for each sentence about
   the changed behavior. Each one agrees with the code, and each owner decision of
   the brief is in a docs page or a design record. The report gives the exact
   search command and its hits.
6. Same kind: when a finding is fixed, the developer searches the branch for each
   other case of the same kind (code, comments, docs, tests), fixes it and lists
   it. The search covers the whole repository, the project layer and the README
   included, and it joins lines. It looks for each statement of the rule, not only
   for the words of the finding, and for the name of each table or section that
   the change removes. The report gives the exact command, what was searched, the
   hits before and after the fix, and the reason that each remaining hit stays.
7. Checks and simplify: the evidence for steps 3 and 4 of the coding workflow
   ([section 6](#6-fragments)): the output of the linter, of the simplify review
   and of the full checks of the repository, each quoted. This check holds no
   rule of its own, so that the order and the way of the runs (the inline review
   of a small diff, and the report that says so) have one home.
8. Commit messages follow the rules of the repository.
9. Design quality: the searches for existing code that the developer ran, and the
   code that it reused or removed.
10. Red run: for each change, the evidence that the red run rule
    ([section 6](#6-fragments)) asks for: each quoted run and each line with a
    reason. This check holds no rule of its own, so that the rule has one home.

The core reviewers rank a broken red run rule by the rubric
([section 7](#7-personas), `fragments/review-rubric.md`). The mechanical parts of
these checks are
commands, not text: the check of the `DONE WHEN` items is part of `task check`.
The project layer of a repository adds its own scripts, for example a check of
the commit messages and a search that joins lines, and names them in its patch
of the developer. The split of the trial text of this repository between the
core and the project layer is in the
[process feedback design](80-development/50-process-feedback.md#41-the-definition-of-done-of-the-developer).

## 6. Fragments

`base` includes two new fragments, after the operating rules. Both are
provider-neutral.

`fragments/work-folder.md`, with the role `member` of the core protocol
`brief-report` that it includes, tells each member:

- where the work root is (`{{team.work_dir}}`), the layout of a task
  folder and the form of a task ID;
- who makes `briefs/` and `outputs/`, how to name a task file, where a run
  keeps its status and log, how to use a probe script of another member,
  what goes in its own folder and where a clone goes
  ([section 5](#5-the-work-folder));
- where the main checkout of the home project is (`{{repo.path}}`);
- to read its first brief and each round file in `briefs/`, and to write its
  report as `report-<member>.md` in `outputs/` (a reviewer writes
  `review-<member>.md` instead, and the adversarial reviewer
  `verdict-<n>-<member>.md`), each from its template
  (`{{team.task_templates_dir}}`, section 5.1);
- to write each new round of its output file as a new level-2 section that
  starts with its own field lines, and not to change an earlier round (T-25,
  section 5.1; R3-1: the protocol is the one home of the rule);
- that rules 2 and 9 of the operating rules mean this task folder when they
  say "the task folder";
- that no member writes a `CLAUDE.md`, `CLAUDE.local.md` or `AGENTS.md` in
  the work folder outside `worktrees/` (section 7). A `CLAUDE.md` or
  `AGENTS.md` of a repo in a worktree is part of the code, and `developer`
  can change it.

`fragments/git-workflow.md` gives the git rules of the team:

- **Worktrees.** The lead creates one worktree for each repo of a task,
  from the default branch after a fetch, on the branch `task/<task id>`,
  and names each worktree in the brief. A task across repos uses the same
  branch name in each repo. Members do not create or remove worktrees. A
  member works only in the worktrees of its brief, never in the main
  checkout of a repo. One member at a time writes in a worktree. A member
  other than the lead runs each command of the task in its worktree: it
  runs `cd '<worktree>'` as a command of its own, then git without `-C`.
  Tests, `/simplify` and `git commit` act on the current folder, each
  member starts in its `workdir`, and the allow rules of the read-only git
  commands match only this form (section 7). Each member sends a `cd` as a
  tool call of its own, not in a batch with other calls, and checks the
  folder before it continues, because calls of one batch can run before the
  `cd`. No member sends a plain `cd` inside a compound command, which would
  reset the shell to the start folder or move it for each later command; a
  command in another folder that is not git runs in a subshell, takes an
  absolute path, or takes the folder option of its tool
  ([ADR 0033](90-decisions/0033-operating-and-git-rules-in-core.md)). The
  lead runs git the same way: it starts in the main checkout of the home repo and runs the git
  commands of the main checkout there. The worktrees of a repo share its
  branches, so `git rev-parse task/<task id>` and `git log` of a task
  branch work in the main checkout. The lead runs `cd '<worktree>'` only
  for a command that must run in the worktree, such as `git status`, and
  runs `cd '<main checkout>'` again when it is done there. After
  each `cd '<worktree>'`, it checks with `git rev-parse --show-toplevel`
  that the shell is in the worktree, and else stops and asks the user,
  because a failed `cd` leaves the shell in the main checkout. In another
  repo the lead does not `cd`: it runs `git -C '<folder>'`, and in the
  `manual` mode each such command asks the user. The main checkout of that repo is outside the
  folders of the lead, and a `cd` that the shell does not keep would run
  git in the home repo without an error
  ([ADR 0013](90-decisions/0013-lead-runs-plain-git.md)). Each path in a command is
  in single quotes, because the work root can have spaces.
- **Repo context.** The rules of the home project load for each member.
  The user `CLAUDE.md` does not load (Claude Code 2.1.345 with
  `--setting-sources project,local`,
  [ADR 0010](90-decisions/0010-team-workflow.md)), so a rule that the team
  must follow goes in the `CLAUDE.md` of the project.
  Before it works in a worktree, a member reads the `CLAUDE.md` and the
  `.claude/rules/` of that worktree, because they do not load by
  themselves. In a worktree of another repo, it follows the rules of that
  repo too. Where the two conflict, the rules of the repo that it changes
  win, except for the iron git rules.
- **Code search in a worktree.** See section 6.1.
- **Stash.** All worktrees of a repo share one stash. Do not use
  `git stash`. Make a WIP commit to put work aside.
- **Commits.** One logical change in each commit, in plain English with no
  process words. Check
  the staged diff for secrets (rule 2). Do not use `--no-verify`. Do not
  amend or rebase a commit that is pushed. Commit only after the checks of
  the repo pass, and quote their output in the report. A brief does not set
  commit trailers or attribution lines; each member follows the rules of
  the repo for them.
- **History.** Rebase onto `<remote>/<default branch>`. Do not make merge
  commits. Resolve a rebase conflict only inside the scope of the brief;
  else stop and report.
- **Push and merge.** A member commits when its brief says so. A member
  other than the lead never pushes. The lead lands a task only when the
  user asks, and only after the landing check in each repo (section 7). Then, in each repo, it runs `git fetch`, then
  `git push <remote> task/<task id>:<default branch>`, a
  fast-forward only. If the push is refused, the lead asks the user and
  never forces it. The lead never switches branches, merges or
  fast-forwards in the main checkout. For a task across repos, the lead
  lands the repos in the order of their dependencies and writes the order
  in `log.md`. Nobody force-pushes.
- **Review.** In each worktree, the reviewer runs `git fetch` and reviews
  `git diff <remote>/<default branch>...task/<task id>`. It does not use the
  local default branch as the base, because that branch can be behind its
  remote and then the diff shows commits of other work. It does not commit.
  What it writes in its review file, with the tip and the scope of each
  round, is the role `reviewer` of the core protocol `review-round`
  ([configuration generator design, section
  7.9](20-config-generator.md#79-protocols)).
- **Cleanup.** It is not in this fragment: only the lead has it (section 6.2).
- **Repo rules first.** The rules of a repo win over this fragment, for
  example a repo that uses pull requests or merge commits, with these
  exceptions, the iron git rules (section 3): a member other than the lead
  never pushes, nobody force-pushes, nobody runs `git stash`, the lead
  pushes only to land a task, when the user asks, a brief that tells a
  member to commit is the request of the user to commit, and the
  worktrees of a task are in the task folder. In a repo that uses pull
  requests, the lead opens one only when the user asks.

The fragment [`fragments/red-run.md`](../library/fragments/red-run.md) is the
one home of the red run rule (owner decisions T-13, T-19, T-23, T-35, T-52,
which amends T-29, T-62, which extends T-19, and T-64, which replaces words of
T-23, and decision O3 of
[ADR 0040](90-decisions/0040-superpowers-skills-and-test-first.md), which makes
the rule stricter). Step 1 of the coding workflow and the review rubric both
include it, so that the developer does the red run and the reviewers rank by
the same text. The rule gives each part of a change one case. The order of the
cases makes them exclusive: a part gets the first case that fits, and the last
case takes each part that no other case takes. The git workflow asks for
passing checks before each commit, so a member does not have to commit a
failing test. The quoted run of the report is the usual evidence.

The approval of the exception "no test can run" is one contract between the
lead, the member that changes files and the member that reviews. Its one home
is the protocol
[`red-run-exception`](../library/protocols/red-run-exception.md). The lead
approves when it reads the report, also when no member reviews the work, so the
approval does not wait for a reviewer. It names each approval in the brief of
the review, so that a reviewer does not need `log.md`.

The fragment `fragments/skills.md` says that a skill changes no rule of the
prompt or of the repository. `lead` and `developer` include it, because they
have the skills of the capability `superpowers`
([generator design, section 7.6](20-config-generator.md#76-capability)).

Steps 3 and 4 of `fragments/claude-coding.md` are the one home of the order of the
checks (owner decision T-37). The order is:
the linter of the repository and its fixes, then the simplify review and its
fixes, then the full checks of the repository (tests, linters and the format
check). In a fix round the review is of the diff of the fix only. The review gets
the acceptance criteria of the brief, so that it does not report a required item.
A diff under 100 lines, or a diff with no code, is reviewed inline in place of the
review agents, and the report says so. For a task with several commits, one review
over the branch before the report is enough. An edit that the linter or the review
asked for needs only a passing run of the full checks.

The definition of done (section 5.2, checks 7 and 10) asks only for the evidence in
the report, and the rubric of the reviewers (section 7) ranks what breaks the red
run rule. A test checks that the prompt of the developer states the order of the
checks and the red run rule once each.

### 6.1 Code search in a worktree

A codegraph index is the folder `.codegraph/` at the root of a repo. Git
does not track it, so a new worktree has no index. The folder holds a
`.gitignore` that ignores each file in it but itself. So a repo also
ignores `.codegraph/` (for example in its root `.gitignore`); else Git shows
`.codegraph/.gitignore` as untracked, and a worktree with a copy of the index
is not clean. The index stores file paths relative to the root, a content
hash of each file, and the commit it was made at; it stores no absolute path
*(read from an index of codegraph 1.6.7)*. So a copy of the index of the
main checkout fits a worktree of the same repo, and `codegraph sync`
updates it to the files of the worktree.

- When the lead creates a worktree, and the main checkout of the repo has a
  complete index, the lead copies `.codegraph/` into the worktree and runs
  `codegraph sync <worktree>`. A repo without an index gets none: nobody
  runs `codegraph init` (the code search fragment).
- A member calls `codegraph_explore` with `projectPath` set to its
  worktree, so that the search sees the task branch, not the main
  checkout.
- After a member changes files, it runs `codegraph sync <worktree>` before
  its next search. `codegraph serve --help` lists a file watcher that
  syncs the index by itself, and `--no-watch` turns it off. The help does
  not say whether the watcher covers a worktree that a call names with
  `projectPath`.
  So the step stays; it costs little (checked with codegraph 1.6.7).
- The copy is made while no codegraph process writes the index of the main
  checkout. If `sync` reports a lock, the member stops and reports; it does
  not run `codegraph unlock`.
- When the main checkout has no index, code search shows nothing for the
  worktree: use `Read` and `Grep` there.

The code search fragment (`fragments/codegraph.md`) gets these rules for
worktrees.

### 6.2 Cleanup

Cleanup is a step of the workflow of the lead (section 7). It runs when a
task ends: after the work is landed, or when the user stops the task. The
lead runs `agent-team task cleanup`
([generator design, section 10.2](20-config-generator.md#102-agent-team-task-cleanup)).
The fragment `fragments/task-cleanup.md` is the one home of its steps, and
only `lead` includes it. A deny rule in `claude` keeps the command from each
other member, because a member could remove a worktree in which someone
works.

The lead applies the plan with no new question only after a landing that the
user approved: the work is then in the remote. A stopped task or an old
folder can hold work that the user still wants. When the command refuses or
is missing, the lead tells the user and removes nothing by hand
([ADR 0052](90-decisions/0052-task-cleanup-command.md)).

## 7. Personas

- `base` sets `add_dirs: ["{{team.work_dir}}"]`, so each member can reach
  every task folder and worktree. The build gives the folder in
  `permissions.additionalDirectories` of the member's `settings.json`, which
  asks no trust prompt ([ADR 0016](90-decisions/0016-extra-folders-in-settings.md)).
  An `add_dirs` list replaces the list below, so a persona that sets its
  own `add_dirs` must keep this entry.
- `claude` sets `permission_mode: auto`, so each core member runs in the
  `auto` mode unless a patch sets another mode ([ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md)).
  In that mode Claude Code enforces deny rules and not allow rules, so the
  core personas name deny rules. The allow rules below name the tools that a
  member needs, and they bind in the `manual` mode. The deny rules are a guard,
  not a security boundary. [ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md)
  is the one home of the design of these rules: which path gets a rule and
  which does not, the exceptions, the table of each boundary of each core
  persona, and the probes.
- The prompt of `claude` names the `plain-english:simple-english` skill,
  states the behavior of Claude Code that the git workflow relies on (what a
  plain `cd` does to the shell, and which git forms have an allow rule),
  and states the file writes rule: a member writes a file with `Write` or
  `Edit`, not with a heredoc or `sed -i`. These texts are true for Claude
  Code only, so the provider-neutral `base` does not hold them
  ([ADR 0034](90-decisions/0034-claude-code-rules-in-the-claude-persona.md)).
- Each core member allows the read-only git commands
  `Bash(git status:*)`, `Bash(git log:*)`, `Bash(git diff:*)`,
  `Bash(git show:*)`, `Bash(git rev-parse:*)` and
  `Bash(git worktree list:*)`, and denies the git commands with the
  `--output` option (below). No
  persona names `SendMessage` or `ListAgents`: the build sets the rules for
  these tools, and a generated hook limits the recipients of each member
  that can send a message
  ([Messages between members](35-member-messages.md#7-generated-output)).
  `git fetch` is not allowed, because `--upload-pack=<command>` makes git
  run a command; in the `manual` mode it asks the user. The audit of the options of the
  allowed commands is in [ADR 0010](90-decisions/0010-team-workflow.md).
  `--output=<file>` of `git diff`, `git log` and `git show` writes a file
  with no question, also the hook of a member, so a deny rule refuses each
  git command with the `--output` option (the rule is in the table of
  [ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md#boundaries-and-rules)).
  The plain commands still run with no question
  ([live check](35-member-messages.md#4-facts-from-claude-code), which also
  names commands that the rule refuses by mistake).
  `claude` lists these git rules, the allow rules `Read`, `Grep` and
  `Glob`, and the deny rule `Agent`. It also has a deny rule for the cleanup
  command, which `lead` removes
  ([ADR 0052](90-decisions/0052-task-cleanup-command.md#boundaries-and-rules)),
  and `Edit` deny rules for the
  git config files and each `.git` path, and for the files of the user that
  change what each later session of the user runs: the default Claude config
  folder and the shell start files. The rules are in the table of
  [ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md#boundaries-and-rules),
  and in `library/personas/claude.yaml`. Two `Read` deny rules, for the
  environment of a process and for the login file of Claude Code, are in
  the table of
  [ADR 0053](90-decisions/0053-start-and-stop.md#boundaries-and-rules).
  `lead`, `developer`, `reviewer`, `adversarial-reviewer` and `architect` add to
  these lists and remove from them
  ([generator design, section 8](20-config-generator.md#8-merge-rules)),
  so each rule of `claude` is written one time. In the `manual` mode, each
  other `Bash` command asks the user. A prefix rule does not match
  `git -C '<folder>' status` or `cd '<folder>' && git status`, so in the
  `manual` mode these forms ask too; a `git status` after a separate `cd`
  into an added folder does not (Claude Code 2.1.345, checked on
  2026-12-11). In the `auto` mode, `git -C '<folder>' status --short` and
  `cd '<folder>' && git status --short` ran with no rules set, and the owner
  kept the prompt rules for both forms
  ([ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md), owner
  decision G2b-18). So no
  member, also not the lead, runs git with `-C`. A rule such as
  `Bash(git -C * status:*)` is not used, because `*` also matches
  `git -C x push origin status`.
- The `.git` deny rules of `claude` mean
  that no core member can write the git config, a hook or the `.git` file of
  a worktree with `Edit` or `Write`. The guard refuses `git config` with a
  write, `git remote add` and the like, and a redirection into these files.
  Without these rules, `developer` could
  set `core.fsmonitor` or `diff.external`, and the allowed `git status` or
  `git diff` would run that command with no question. The rules have no `/`
  at the start, so they match a `.git` path anywhere, also the main checkout
  outside the work root. A deny wins over an allow rule, also in a worktree.
  A persona or patch on top of `claude` keeps these rules, unless it removes
  them or sets a plain `deny` list.
  Two more deny rules name the user git config files, so that a later wider
  allow rule cannot reach them. The eight rules for the Claude config and the
  shell start files of the user do the same for the files that change what
  each later session of the user runs. No rule can name the whole home
  folder, because the work folder is below the home folder by default. The
  two Claude config rules name the default folder `~/.claude/` and the file
  `~/.claude.json`. A session that
  sets `CLAUDE_CONFIG_DIR` keeps its config in another folder, and no deny
  rule names it: the launch script keeps the variable
  ([ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md), owner
  decision G2b-27). The
  [guard](20-config-generator.md#the-guard-and-the-member-boundary) protects
  that folder, the Claude config folder of the user, and the configs of all
  sessions of the team.
  The `.git` rules do not close the whole git config path. Git also uses a
  folder with `HEAD`, `config`, `objects/` and `refs/` as a repository, and
  these names match the worktree rule of `developer`. Two guards close this.
  The launch script sets `safe.bareRepository=explicit` (section 9.2 of the
  [generator design](20-config-generator.md)), so git does not use such a
  folder that it finds, and its `core.fsmonitor` does not run (git 2.38 or
  later). Claude Code 2.1.345 also asks before it writes a file named `HEAD`
  that can make git treat its folder as a repository.
- No core member allows a bare `Skill`. Each allows the skill that its
  prompt names, `Skill(plain-english:simple-english)`, and `developer`
  also allows `Skill(simplify)`. `lead` and `developer` get an allow rule
  for each skill of the capability `superpowers`
  ([generator design, section 7.6](20-config-generator.md#76-capability)).
  The checks of these rules are in
  [ADR 0010](90-decisions/0010-team-workflow.md): both skills also run
  without an allow rule, so no question goes away or comes back.
- `lead` runs on opus with medium effort, to use less quota
  ([ADR 0064](90-decisions/0064-the-lead-runs-with-medium-effort.md)).
- `lead` adds to the lists of `claude` six allow rules,
  `Edit(/{{team.work_dir}}/*/*.md)`, for the Markdown files at the top of
  each task folder, `Edit(/{{team.work_dir}}/*/briefs/*.md)`, for its
  briefs, `Edit(/{{team.work_dir}}/*/outputs/data-{{persona.name}}/**/*)`,
  for its data folder, `Bash(agent-team task check:*)` (section 5.1),
  `Bash(agent-team task cleanup:*)` (section 6.2) and
  `Bash(agent-team status:*)` ([ADR 0053](90-decisions/0053-start-and-stop.md)), and
  fifteen deny rules. They keep it from writing a `CLAUDE.md`,
  `CLAUDE.local.md` or `AGENTS.md` in the folders above a worktree (the work
  folder, each task folder and each `worktrees/` folder), in `briefs/` and
  directly in `outputs/`. The build adds the
  rules for `SendMessage` and `ListAgents`, as above.
  `lead` has no deny rule for the main checkout for now
  ([ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md), owner
  decision G2b-31, with its backlog item). The prompt rule, no edit outside
  the work folder, stays. The lead writes no code, but its workflow writes
  files in a worktree and in a probe folder with commands. That the lead
  changes no file there is a prompt rule, and the ADR says which of these
  paths a deny rule can name (owner decision G2b-6, with its exceptions). In
  the `manual` mode, an edit of a file in
  `worktrees/` asks the user, because the allow rule does not cover it. In
  the `manual` mode, each other edit and each `Bash` command other than the
  read-only git commands asks the user. Its prompt gives the
  delegation workflow:
  1. Look for a task folder with the same task ID, and resume the task that
     it holds (section 5.1, `status.md` and `log.md`). Then create what the
     task lacks: the task folder with its `briefs/` and `outputs/`, and the
     worktrees. Write `task-brief.md`
     once, from its template (section 5.1). Write a first brief for
     each member from its template: fill each field. Write each
     later round as a round file (the pointer in section 5 names the rules).
     Write `status.md` from its template, and keep it current: rewrite it after
     each hand-off.
     Before the first brief of a member that changes files, do what the core protocol
     `task-design` says: the edge cases, the top risks and the one batch of questions
     for the user. Each plan gets its review before any code.
  2. Run `agent-team task check` on each brief that is handed over, and name its
     file: the check of the whole folder can fail on an older output file until
     its member writes the new round. Then give each brief to its member, for
     example `developer` or `reviewer`, as the generated section Hand-offs of the
     prompt says ([Messages between members](35-member-messages.md#8-prompts)).
  3. Check each report against its brief: run `agent-team task check` on the
     report, and compare the evidence of each `DONE WHEN` item. Copy each ruling
     of a report into `log.md`. Write a new round file until
     no review has an open P0 or P1 finding, then ask for the merge verdict.
     Keep each finding with its state in `findings.md`. The core protocols
     `review-round` and `merge-verdict` hold this loop, its limits, the register
     and the landing check of step 4
     ([configuration generator design, section
     7.9](20-config-generator.md#79-protocols)).
  4. Report to the user, and land the work only when the user asks. First do
     the landing check (section 3) in each repo of the task. Then push
     `task/<task id>` to `<default branch>` of the remote (section 6). Do not
     merge or fast-forward in the main checkout.
  5. Clean up the task (section 6.2).

  The prompt gives the lead a rule for each value of `VERDICT` (section 5.1),
  after `task check` passes on the file (owner decision T-30). The orchestrator
  design uses the same rule:

  | `VERDICT` | The lead does next |
  |---|---|
  | `done` (report) | Compare the evidence of each `DONE WHEN` item, run the gates of the task, rewrite `status.md`, and give the work to the next member or reviewer |
  | `blocked` (report or review) | Read `OPEN`, give the member the missing input in a new round file, or ask the user when only the user can give it |
  | `needs-decision` (report) | Answer the question in the next round file. When the brief, the plan and the earlier owner decisions do not answer it, "Questions after the batch" of the core protocol `task-design` says who decides; a question about a design goes to its architect (core protocol `design-file`) |
  | `failed` (report) | Read `EVIDENCE`, write a new round file that changes the approach or the scope, and tell the user when the same task fails twice |
  | a value of a review | What "Review round" of the core protocol `review-round` says |
  | a value of a verdict | What "Merge verdict" of the core protocol `merge-verdict` says |
  | a value of a review or a verdict with `REVIEW SCOPE: the plan` | What "Plan review" of the core protocol `task-design` says |

  The prompt also says: do not write code, do not accept an edit
  outside the work root, and write literal paths in commands, not shell
  variables, because Claude Code cannot match a command with a variable
  against a rule, and in the `manual` mode it asks the user. This rule is about the `Edit` and `Write` tools
  and changes to code; the git and code search steps of the workflow
  (`git worktree add`, the copy of `.codegraph/`, `codegraph sync`) are
  allowed.

  The prompt of `lead` asks for the skill `verification-before-completion`
  before it says that work passes, and for `systematic-debugging` when a check
  fails and no report says why. "Your human partner" in a skill is the user.
  It says how to do each step without the skill. The lead approves or refuses
  each change that takes the exception "no test can run" (section 6).
- `reviewer` adds two `Edit` rules,
  `Edit(/{{team.work_dir}}/*/outputs/data-{{persona.name}}/**/*)` and
  `Edit(/{{team.work_dir}}/*/outputs/review-{{persona.name}}.md)`, so that in
  the `manual` mode it can write its own data folder and review and nothing
  else without a question (owner decisions of 2026-12-12, ADR 0047). It reads the diff of the developer,
  which can hold injected text, so it must not change a brief, a report
  or `log.md` without a question. Its other rules are those of `claude`.
  It also denies each path that its prompt forbids and that a pattern can
  name: the main checkout (where it changes no file), the instruction files
  above a worktree and directly in `outputs/`, `briefs/`, and the other kinds
  of task file (a report, a verdict, `log.md`, `findings.md` and the probe folders). The
  rules, and the boundaries that no rule can name, are in the tables of
  [ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md#boundaries-and-rules)
  and [ADR 0047](90-decisions/0047-subfolders-of-a-task-folder.md#boundaries-and-rules),
  and, for `findings.md`, in the table of
  [ADR 0049](90-decisions/0049-merge-gate-in-core.md#boundaries-and-rules).
  Neither `lead` nor `reviewer` lists a bare `Write`, because it has no
  path limit. It runs on opus with high effort (owner decision of
  2026-12-15). The tip and the scope of a review, the IDs of its findings and the
  check of each open finding are rules of the role `reviewer` of
  the core protocol `review-round`. The round sections of an output file,
  and that an earlier round stays as written, are core text since the templates:
  the one home is the role `member` of the core protocol `brief-report`
  (section 6), which each member reads,
  so the `reviewer` prompt does not state it again
  ([section 5.1](#51-the-task-file-templates), T-25; ADR 0037 amends the ruling D15
  of [ADR 0018](90-decisions/0018-review-rules-in-core.md)). A reviewer writes its
  own findings before it reads a report or the register: the fragment
  [`own-findings-first.md`](../library/fragments/own-findings-first.md) holds the
  part that it shares with the adversarial reviewer and the architect. The prompt also asks for the review
  of a plan, and for the top risks of the brief first: the role `reviewer` of the core
  protocol [`task-design`](../library/protocols/task-design.md) has the rules.
- `adversarial-reviewer` gives the merge verdict of a task, and the review of a plan. Its
  prompt asks for the top risks of the brief first: the role `adversarial-reviewer` of
  the core protocol [`task-design`](../library/protocols/task-design.md) has the rules
  for both. The default team has a
  member on it. The core protocol `merge-verdict` says when the lead asks for a
  verdict and what it does next. The lead gives the persona a brief that names the worktree, the commits, the design
  pages, the plan, the design records (for example ADRs), the decisions of
  the owner and the verdict number `<n>`, and no review, `findings.md`, `log.md` or
  conclusion of the lead. For an item that the brief does not give, the
  verdict says "not given" under "Not checked". The persona runs on opus
  with high effort. It adds two `Edit` rules,
  `Edit(/{{team.work_dir}}/*/outputs/verdict-*-{{persona.name}}.md)` for its
  verdicts and `Edit(/{{team.work_dir}}/*/outputs/probes-{{persona.name}}/**/*)`
  for its probes, and no more. Its other rules are those of `claude`. Its deny
  rules are those of `reviewer`, except that it denies the reviews and not
  the verdicts and probes, because those patterns also match its own files.
  It also denies the read of a review, of `log.md` and of `findings.md`, because its prompt
  forbids it to read them. The rules, what no rule can name, and the probe of
  these rules in the `auto` mode are in
  [ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md#boundaries-and-rules)
  and [ADR 0047](90-decisions/0047-subfolders-of-a-task-folder.md#boundaries-and-rules),
  and, for `findings.md`, in the table of
  [ADR 0049](90-decisions/0049-merge-gate-in-core.md#boundaries-and-rules).
  It judges
  each verdict from the files alone: it does not read a review, `findings.md`, `log.md`,
  other notes of the lead or an earlier verdict, and it does not use an
  earlier verdict that it holds in its own context. The persona does not ask
  for a new process: the lead gives each verdict a fresh context. Its prompt gives this method:
  1. List the requirements from the design, the plan, the design records
     and the owner decisions (`Q1`, `Q2`, ...), each with its source.
  2. Find the facts from the code, by reading, running and probing, without
     the requirements list (`F1`, `F2`, ...), each with its evidence.
  3. Compare: each requirement that no fact meets, and each fact that no
     requirement explains.
  4. Judge, write the findings, and write the verdict `merge` or
     `no merge`.

  Step 2 has an attack checklist for each kind of work: code, tests,
  designs and docs. The prompt limits the verdict to five P2 findings, and
  groups the P2 findings of one cause. It confirms or refutes each
  suspicion with a probe, a test or a read of the source, and lists what it
  could not check under "Not checked", with the probe that would settle it.
  It does not write `merge` after a read alone: at least one probe or test
  that it ran against the changed behavior, with its output, must stand
  behind a `merge`. If it ran none, it writes `no merge` and names the probe
  that it needs under "Not checked". The verdict file `verdict-<n>-<member>.md`
  is written from the `verdict` template (section 5.1): its field lines
  (`VERDICT`, `COMMIT` with the full commit id, `REVIEW SCOPE`) and the sections
  Requirements, Facts, Comparison, Findings, Owner questions, Checked and Not
  checked. It writes no `report-<member>.md`, puts its probes in
  `outputs/probes-<member>/` of the task folder and not in a worktree,
  changes no file in a worktree, and does not commit.
- `architect` writes the design of a task before any code, and checks that the
  build matches it (core protocol
  [`design-file`](../library/protocols/design-file.md),
  [ADR 0065](90-decisions/0065-an-architect-writes-the-design.md)). The default
  team has no member on it. It runs on opus with high effort (owner decision of
  2027-01-01). It adds three `Edit` rules,
  `Edit(/{{team.work_dir}}/*/outputs/design-{{persona.name}}.md)` for its design,
  `Edit(/{{team.work_dir}}/*/outputs/review-{{persona.name}}.md)` for a fit check
  and `Edit(/{{team.work_dir}}/*/outputs/data-{{persona.name}}/**/*)` for its
  data folder. Its deny rules are those of `reviewer`, and it sets the guard
  class `worktree`, so it changes no file of a worktree.
- The rubric that `reviewer`, `adversarial-reviewer` and `architect` share is the
  fragment `fragments/review-rubric.md`. It ranks a finding by its result:
  P0 blocker, P1 must fix, P2 fix or defer (the lead decides), P3
  nit (not reported). Only P0 and P1 stop the merge. A gap in test code is
  P2 when the probes show that the product code is correct, and P1 only
  when a probe shows a product defect that the gap lets through. The fragment
  [`review-rubric.md`](../library/fragments/review-rubric.md) also ranks a
  change that does not keep the red run rule (section 6), and includes that
  rule. A finding needs a requirement or fact, evidence and a fix. It also
  ranks the violations of the design quality standard and a design choice with no
  recorded reason, so the ranking has one home.
- The design quality standard is the fragment `fragments/design-quality.md`.
  `developer`, `reviewer`, `adversarial-reviewer` and `architect` include it. It asks for
  one home for each rule, no conflicts, cohesive and not disjoint code, only
  the complexity that the requirements need, aligned and cohesive docs, no
  orphans and no filler. It includes the fragment
  [`recorded-reasons.md`](../library/fragments/recorded-reasons.md): what a design
  choice is, and where its reason stands. The [user guide](07-user-guide.md#change-the-team) says
  when a persona of a project includes that fragment itself.
- `developer` removes `Agent` from the deny list of `claude`, adds
  `Skill(simplify)`, and adds three `Edit` rules:
  `Edit(/{{team.work_dir}}/*/outputs/data-{{persona.name}}/**/*)` for its data
  folder, `Edit(/{{team.work_dir}}/*/outputs/report-{{persona.name}}.md)` for
  its report (`persona.name` is the member name), and
  `Edit(/{{team.work_dir}}/*/worktrees/*/**/*)` for each file in a
  worktree, also the `CLAUDE.md` of the repo, which is part of the code.
  The last `/*` makes the rule skip a file directly in `worktrees/`, which
  `*/worktrees/*/**` matched in a check. In the `manual` mode, each other
  edit asks the user:
  a file in the work folder outside a worktree (a brief, `log.md`,
  `findings.md`, a review, a `CLAUDE.md` or a `.claude/` file), a file in the main checkout and a file of the user, for
  example a shell start file. It does not allow a bare `Edit` or `Write`,
  because these reach each file of the user with no question (owner
  decisions of 2026-12-12). An `Edit` rule also covers `Write`. It gets the git,
  message and skill rules above. Its prompt includes the coding workflow, the
  definition of done (section 5.2) and the design quality standard. It asks
  for the skill `test-driven-development` for each test and its code, says
  that "your human partner" in a skill is the lead, and says that the red run
  rule holds without the skill.

  In the `auto` mode, only deny rules bind, so `developer` also denies each
  path that its prompt forbids and that a pattern can name: the main
  checkout, `briefs/`, a review, a verdict, `log.md`, `findings.md` and the probe folders.
  It has the same rules for the instruction files above a worktree as the
  `lead`, and three for those files directly in `outputs/`. The rules, and the
  report of another member that no rule can name, are in the tables of
  [ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md#boundaries-and-rules),
  for `AGENTS.md`, of
  [ADR 0041](90-decisions/0041-built-in-plugins-that-stay-on.md#boundaries-and-rules),
  for `briefs/` and `outputs/`, of
  [ADR 0047](90-decisions/0047-subfolders-of-a-task-folder.md#boundaries-and-rules),
  and, for `findings.md`, of
  [ADR 0049](90-decisions/0049-merge-gate-in-core.md#boundaries-and-rules).
- The nine deny rules for the instruction files of `lead`, `developer`,
  `reviewer`, `adversarial-reviewer` and `architect` keep a member from writing
  `CLAUDE.md`, `CLAUDE.local.md` and `AGENTS.md` in the work folder: the allow
  rule `*/*.md` of the lead matches `<task>/CLAUDE.md`, and in the `auto` mode
  no allow rule binds. Claude Code loads no `CLAUDE.md` from a folder in
  `additionalDirectories` (below), and the rules keep that path closed if this
  changes. They do the same for an `AGENTS.md`, which the built-in plugin
  `cc-plugin-agents-md` loads where it finds no `CLAUDE.md`
  ([generator design, section 9.1](20-config-generator.md#91-claude-provider-mapping)).
  A deny wins over an allow. Further rules keep the three files out of
  `briefs/` and `outputs/`. No rule names such a file below a data or a probe
  folder. The tables of ADR 0035, ADR 0041 and ADR 0047 have the rules, why
  they name the folders above a worktree and not `**`, and the project persona
  that has them.

The work root is in `permissions.additionalDirectories` of each member's
`settings.json`, not in `--add-dir`
([ADR 0016](90-decisions/0016-extra-folders-in-settings.md)). With Claude
Code 2.1.346, such a folder asks no trust prompt, is not written to the
trust list, and gives file access only: Claude Code loads no `CLAUDE.md`,
settings, skills, commands or agents from it
([permissions](https://code.claude.com/docs/en/permissions#additional-directories-grant-file-access-not-configuration)).
In a probe, a `CLAUDE.md` in a subfolder of such a folder did not load
either, also after a `Read` of a file next to it. A member can `cd` into
the folder in Bash. So the work root is not in `trust_paths`. The fragment
rule to read the rules of the repo stays, because the `CLAUDE.md` and
`.claude/rules/` of a worktree do not load from the work root.

An absolute path in an `Edit` rule starts with `//`, for example
`Edit(//tmp/scratch.txt)`; a single `/` anchors at the settings source.
`{{team.work_dir}}` is an absolute path that starts with `/`, so the rule is
written `Edit(/{{team.work_dir}}/*/*.md)` and fills to `Edit(//home/...)`.
Claude Code matches file writes against `Edit(...)` rules only, and an
`Edit` rule covers `Write` and `NotebookEdit`; a `Write(path)` rule does not
match ([permissions](https://code.claude.com/docs/en/permissions#read-and-edit)).
The rules use gitignore patterns: `*` stays inside one path segment and
`**` crosses directories, so the allow rule does not cover a file in a
worktree.
The docs say that an `Edit(*)` allow rule pre-approves the tool only in the
working folders; they do not say the same for a rule with a longer path. The
work root is an additional folder of the member in any case. A check with
Claude Code 2.1.345 (`-p`, in the `default` and the `manual` mode,
2026-12-11) shows that the rule lets `Write` create a Markdown file at the
top of a task folder in an `--add-dir` folder without a question, also with
a space or `)` in the path, and that it does not cover a file in
`worktrees/`. A check with Claude Code 2.1.346 (`-p`, `default` mode,
2026-12-14) shows that, for a folder in `additionalDirectories`, the rule
`Edit(//<folder>/*/*.md)` lets `Write` create `<folder>/task1/a.md` and
refuses `<folder>/task1/sub/b.md`. The build fills variables
in the whole persona, tool rules and `add_dirs` included, and
checks only the name part of a tool rule. Only the variable
`team.work_dir` is new; a test proves it in a tool rule and in `add_dirs`.

## 8. Left to the builder

- The text of the two fragments and of the lead prompt, within section 6
  and section 7.
- The tests: the variable, the work root path, the tool rules with a path,
  `add_dirs`, the launch wrapper, and the golden sessions.
- A check, before the fragments are final, that a copied index plus
  `codegraph sync` gives the same search results in a worktree as a new
  index, and whether the codegraph server syncs a worktree by itself.
- The ADR that records these decisions, and the changes to the
  [configuration generator](20-config-generator.md) design (sections 7.2,
  7.3, 7.5 and 9).
