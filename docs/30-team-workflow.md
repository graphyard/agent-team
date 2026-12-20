# Team workflow

> **Status:** Partly implemented (S3).
> Built: everything on this page except the item below, including the task
> file templates, the `agent-team task check` command and the definition of
> done of the developer (sections 5.1 and 5.2,
> [ADR 0037](90-decisions/0037-task-file-templates.md)), and the `status.md`
> file and the lead steps that use them (sections 5 and 7).
> Not yet: what [ADR 0040](90-decisions/0040-superpowers-skills-and-test-first.md)
> proposes: the red run rule with the test first, the approval of the
> exception "no test can run", the skills of `lead` and `developer`, and their texts
> (sections 5.2, 6 and 7). The core has the red run rule of ADR 0037 until
> then.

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

- A. The lead allows one `Edit` rule for the work folder, and denies
  neither `Write` nor `Edit`. In the `manual` mode, each other edit asks
  the user. Chosen. The allow covers only the Markdown files at the top of
  a task folder, not the worktrees in it (section 7). One rule is enough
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
  the same project at its real path. This stays a backlog row.

The owner decided these questions later on 2026-12-11:

- **A brief requests commits.** A brief from the lead that tells a member
  to commit on `task/<task id>` is the request of the user to commit
  there. It meets a repo rule such as "commit only when the user asks".
  It is not a request to push. This is an iron git rule.
- **The worktree location wins.** The worktrees of a task are in
  `<task folder>/worktrees/<repo name>/`, also when a rule of the repo puts
  worktrees in another place. This is an iron git rule.
- **Cleanup deletes the branch without `-D`.** Before the lead removes a
  worktree, it detaches the worktree at `<remote>/<default branch>` and
  runs `git branch -d` there, so `-d` checks the merge against the remote
  branch and not against the local default branch (section 6.2).
- **Land only the reviewed commit.** Before it lands a task, the lead
  checks that a review names the commit of
  `git rev-parse task/<task id>` as reviewed. If not, it gives a reviewer a
  new brief first. The reviewer writes the full commit id of the tip that
  it reviewed.

[ADR 0010](90-decisions/0010-team-workflow.md) records these decisions.

The owner decided on 2026-12-12 which review counts for the landing check
([ADR 0012](90-decisions/0012-review-files-by-member.md)). A review whose
scope is the whole task branch must name the tip of the branch as reviewed,
and no review may have an open defect. The owner decided on 2026-12-15 that
the gate is an open P0 or P1 finding, and that a defect that a review gives
no rank counts as P1, so a team without the rubric blocks on each defect
([ADR 0018](90-decisions/0018-review-rules-in-core.md)). A review of a
slice, or another partial review, does not count for the tip. So that the
lead can apply the rule, each review round states its scope next to the
commit id: the whole task branch, or which commits or finding IDs.

The owner decided on 2026-12-15 that the review rules of the first dogfood
runs move into the core library
([ADR 0018](90-decisions/0018-review-rules-in-core.md)):

- The core library has the `adversarial-reviewer` persona (section 7). The
  default team has no member on it, and the core lead has no verdict gate:
  the review is the only gate of the default team. The core lead has the
  template of the verdict brief and the action for each verdict (section 7).
  A team that wants a merge verdict adds a member on the persona and gives its
  lead the gate. This project does so in `.agent-team/`. The owner decided
  this on 2026-12-15 (ADR 0018, which reverses the first decision of the day
  to put the member in the default team).
- The core `reviewer` runs on opus with high effort, like the lead.
- Both reviewers rank their findings with one rubric (P0 to P3), and the
  `developer`, the `reviewer` and the adversarial reviewer share one design
  quality standard (section 7).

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
  breaks the quoted paths of the cleanup commands (section 6.2). The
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
  brief-<member>.md     # the lead: goal, acceptance criteria, limits, worktrees
  brief-<member>-fix-<n>.md  # the lead: a later round of that brief, <n> from 1 for each member
  report-<member>.md    # the member: result, evidence, open questions
  review-<member>.md    # a reviewer: findings, verdict, the commits reviewed
  verdict-<n>-<member>.md  # the adversarial reviewer: one file for each merge verdict
  probes-<member>/      # the adversarial reviewer: its probe scripts and their output
  status.md             # the lead: the current state, rewritten after each hand-off
  log.md                # the lead: decisions, the order of landing, the rulings of the members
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
  adversarial reviewer writes its probes in `probes-<member>/` of the task
  folder, never in a worktree. Cleanup (section 6.2) removes only files and
  empty folders, so a `probes-<member>/` folder stops its `rmdir`. The lead
  then reports it and asks the user, as step 5 says for any file that is
  left ([ADR 0018](90-decisions/0018-review-rules-in-core.md)).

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
| `report` | `report-<member>.md` | a member that writes no review and no verdict | lead, `task check` |
| `review` | `review-<member>.md` | a reviewer | lead, `task check` |
| `verdict` | `verdict-<n>-<member>.md` | an adversarial reviewer | lead, `task check` |
| `status` | `status.md` | lead | lead (to resume), the user |
| `log` | `log.md` | lead | lead |

A brief template ends in `-brief`, so that no template name has the form
`brief-<member>.md` of a task file. The `TEMPLATE` of a brief for a member names
a template that ends in `-brief` and is not `task-brief`.

**The task brief (R6, R9).** The task brief is the ask of the user, written once
and not changed. Until an orchestrator exists, the lead writes it, as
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

**Field lines.** A template is Markdown. `task check` reads three kinds of line:

- A fenced block is the text from a line that starts with three backticks or
  three tildes to the next such line, or to the end of the file. `task check`
  reads no field line, heading line or `## Not checked` line inside a fenced
  block.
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
| `ROUND` | `first brief`, or the kind of the round and the number of the file name: `Fix round 2`, `Review round 2` or `Verdict 2` in `brief-<member>-fix-2.md` (ADR 0036) |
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
| `FILE TO WRITE` | the output file of the member |
| `HOW TO REPORT` | how the member hands off: the message and its content |

After the header, each brief template has the fields of its kind:

- `change-brief`: `ACCEPTANCE CRITERIA` (each with an ID `A1`, `A2`, ...),
  `OWNER DECISIONS`, `LEAD RULINGS`, `OPEN FINDINGS`, `DEPENDENTS`, `CHECKS`
  and `LIMITS`. `DEPENDENTS` is required. A value that is only one of the words
  `none`, `n/a`, `na`, `-`, `nothing` or `no` is refused. The comparison ignores
  the case of letters, the blanks around the value and a final full stop, and
  the mark of a value that is one list item (`- none`). So
  an item `- none` next to a real item, or two such items, passes (T-65). The
  value may use such a word only in the form `<word>: <reason>`, for example
  `none: no name is added`. The reason is not empty and is not one of the words
  itself. Another field needs only text that is not empty and is not the
  placeholder. For each thing
  that the change adds, moves, renames or removes, it lists what depends on it
  (the other side of each interface, each list or enum that names it, the
  callers, the docs, the config and the data) and where each change goes. It
  gives, as evidence, a search of the repository for the name of the thing, with
  the exact command and its hits. For a change of generated output (for example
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
- `review-brief`: `REVIEW SCOPE` (the whole task branch, or which commits or
  finding IDs), `COMMIT` (the full commit id to review, one for each
  repository), `REQUIREMENT SOURCES` (the plan, the design pages, the design
  records and the owner decisions), `OPEN FINDINGS` and `LIMITS`.
- `verdict-brief`: `VERDICT NUMBER`, `REVIEW SCOPE`, `COMMIT`,
  `REQUIREMENT SOURCES` and `LIMITS`. `MAY NOT READ` names the review files,
  `log.md`, `status.md`, the notes of the lead and each earlier verdict.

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
| report | `done`, `blocked`, `needs-decision`, `failed` | none |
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

**The brief of an output file.** A report and a review answer the newest brief
of the member. A verdict file `verdict-<n>-<member>.md` answers the brief of the
member whose `VERDICT NUMBER` is `<n>`, so a later verdict brief does not change
the check of an earlier verdict. A `VERDICT NUMBER` is a number from 1 with no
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

The core has no rule for finding IDs or for the check of each open finding
([section 7](#7-personas) says which part stays in the project). ADR 0012 asks each review round to name its tip and scope,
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
`brief-<member>-fix-<n>.md` names its kind and number, and the file that it builds
on exists and is not that round file or a later round file of its member). In an
output file, `FINDINGS` has the form `P0 <n>, P1 <n>, P2 <n>`
and `COMMIT` has at least one full commit id. `VERDICT` is one value of the table
above. A value that fails one of these is a `bad-value` problem.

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
that a lead writes dated entries and not sections by topic (T-51). `task check`
does not check these two files. Their deny rules for the other members, and
their use by the orchestrator, belong to the
[orchestrator design](40-orchestrator.md#56-task-files).

**The command.** `agent-team task check <task folder> [<file>...]` checks the
task brief and the brief, report, review and verdict files of a task folder
against the templates in effect. The lead runs it on a file before it hands the file over, and on a
report before it accepts the report
([configuration generator design, section 10.1](20-config-generator.md#101-agent-team-task-check)).
The lead needs `agent-team` on its `PATH`, in a version that has `task check`.
When the command is missing, or does not know `task check`, the lead tells the
user, and does not report the check as passed (T-57).

**Edge cases that the design answers.**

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
  file as checked, so that an older task folder exits 0 when nothing else fails.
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

- where the work root is (`{{team.work_dir}}`) and the layout of a task
  folder;
- where the main checkout of the home project is (`{{repo.path}}`);
- to read its first brief and each round file, and to write its report as
  `report-<member>.md` in the same folder (a reviewer writes `review-<member>.md` instead, and the
  adversarial reviewer `verdict-<n>-<member>.md`), each from its template
  (`{{team.task_templates_dir}}`, section 5.1);
- to write each new round of its output file as a new level-2 section that
  starts with its own field lines, and not to change an earlier round (T-25,
  section 5.1; R3-1: the protocol is the one home of the rule);
- that rules 2 and 9 of the operating rules mean this task folder when they
  say "the task folder";
- that no member writes a `CLAUDE.md` or `CLAUDE.local.md` in the work
  folder outside `worktrees/` (section 7). A `CLAUDE.md` of a repo in a
  worktree is part of the code, and `developer` can change it.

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
  runs `cd '<main checkout>'` again before it removes the worktree. After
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
  user asks, and only after the landing check of the review round in each
  repo (section 7). Then, in each repo, it runs `git fetch`, then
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
- **Cleanup.** Cleanup is a step of each task, not a later job. See
  section 6.2.
- **Repo rules first.** The rules of a repo win over this fragment, for
  example a repo that uses pull requests or merge commits, with these
  exceptions, the iron git rules (section 3): a member other than the lead
  never pushes, nobody force-pushes, nobody runs `git stash`, the lead
  pushes only to land a task, when the user asks, a brief that tells a
  member to commit is the request of the user to commit, and the
  worktrees of a task are in the task folder. In a repo that uses pull
  requests, the lead opens one only when the user asks.

The fragment `fragments/red-run.md` is the one home of the red run rule (owner
decisions T-13, T-19, T-23, T-35, T-52, which amends T-29, T-62, which extends
T-19, and T-64, which replaces words of T-23, and decision O3 of
[ADR 0040](90-decisions/0040-superpowers-skills-and-test-first.md), which makes the
rule stricter). Step 1 of the
coding workflow and the review rubric both include it, so that the developer
does the red run and the reviewers rank by the same text. The rule:

Each part of a change gets one case: the first of these cases that fits it.
One commit can hold several parts, such as code and docs, or a prompt and its
golden files. The tests of a change of behavior, of a refactoring or of a
rewording are part of that change.

- A change of docs only, also of the rules files of a repository: no red run.
  A prompt or a template that the repository builds or ships is not docs, nor
  is another file that its program reads. The report lists it with its reason,
  for example `docs only`.
- A typo, a rewording with the same meaning, or a comment, when it renames
  nothing and changes nothing of what the code or a member does, or of what a
  check accepts: no red run. For this case, none of these is such a change:
  other words in a message that no program parses, a file that a tool writes
  again, such as a golden file, and a test that holds the old words, or a
  number from them, and gets the new ones. The report lists it with its reason,
  for example `same-meaning reword`.
- A file that a tool makes from another part of the change or from the tests,
  such as generated code, a golden file or a coverage baseline: no run of its
  own. The report lists it with its reason, for example `generated`. A golden
  file that is written again after the code is not the failing test of the
  change. A lock file that takes a new version is not this case.
- A change of tests only, also of their helpers: the report quotes a run of
  each case that is new or checks something new, against code that the case
  must reject (a mutant).
  With no such case, it gives the reason, for example `tests tidied`. It also
  gives the reason for each case that the change removes, turns off or makes
  accept more. A test that checks the repository itself, so the docs, the file
  names, the comments or the form of the code, and not what the program does or
  ships, is not this case when it is new or what it accepts changes.
- A new version of a dependency or a tool to fix a fault that a check shows:
  the report quotes that check, for example a vulnerability scan, before and
  after the change.
- A change that no test can run, for example of a CI file, and a change of
  behavior for which no test can fail on the old code, such as the fix of a
  fault that depends on timing: the report quotes a run that shows the old and
  the new behavior, or says why no run is possible, and the lead approves it.
  For the second kind, the report also says why no test can fail. A test that
  is only hard to write makes neither kind.
- A refactoring (the code changes, its behavior does not), also the removal of
  code that nothing uses and each other new version that changes no behavior
  and is not to fix a fault: a test covers it, and the report quotes its
  passing run before and after the change. When no test covers it, add one
  before the change and see it pass. For code that nothing uses, that test
  covers the code around it: add no test for the removed code.
- Each other change, so each change of what the code or a member does, or of
  what a check accepts, also in a prompt or a template: the test comes first,
  and no code of the change is written before its failing test. Change a test
  to expect the new behavior, or add one (for a prompt, a golden test or a
  text test). For a test that checks the repository itself, first add a case
  that it decides wrongly today; for a new one, run it on a text that it must
  refuse. A test that does not compile is not the
  failing test: you can first add an empty declaration, with no behavior, so
  that it compiles. The failing test is the run that fails on its result. Code
  written before its failing test, also to explore, is removed and written
  again. The report quotes the failing run and the passing run.

The approval of the exception "no test can run" is one contract between the
lead, the member that changes files and the member that reviews. The member
names the change in the field `OPEN` of its report. When the lead reads the
report, it approves or refuses the change, before it gives the work to another
member or reports the result to the user. It refuses a change for which a test
can fail on the old code, also a test that is hard to write. It writes each
approval in `log.md`. When a member reviews the work, the lead names each
approval in the brief of the review or the verdict, under `REQUIREMENT
SOURCES`, so that a reviewer does not need `log.md`. The lead can also approve
before the work, under `LEAD RULINGS` of the brief. A change that needs the
approval and that the brief of the reviewer does not list has none. The one
home of this text is a protocol between members, `red-run-exception`, that
`lead`, `developer` and the reviewers include.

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
task ends: after the work is landed, or when the user stops the task.

A shell whose folder is removed fails the next command (checked with git
on 2026-12-11), so the lead runs `cd '<main checkout>'` before it removes
a worktree (section 6).

1. In each repo of the task, the lead checks the worktree: after
   `cd '<worktree>'`, `git rev-parse --show-toplevel` prints the path of
   the worktree, `git status --porcelain` prints nothing, and after
   `git fetch`,
   `git log --oneline <remote>/<default branch>..task/<task id>`
   prints nothing. If it prints commits, the lead stops and asks the user,
   unless the user said to drop them.
2. It deletes the branch from inside the worktree:
   `git switch --detach <remote>/<default branch>`, then
   `git branch -d task/<task id>`. The branch has no
   upstream (`--no-track`), so `-d` checks the merge against `HEAD`, which
   is now `<remote>/<default branch>`. The local default branch, which the
   lead does not update when it lands, does not matter. `-d` refuses a
   branch that is not merged; then the lead stops and asks the user. If the
   user said to drop the commits, the lead asks the user to delete the
   branch. It never uses `-D`.
3. It runs `cd '<main checkout>'`, then removes the worktree with
   `git worktree remove '<worktree>'`. The
   index in `.codegraph/` does not stop the removal when the repo ignores
   `.codegraph/` (section 6.1). The lead does not stop a process that it
   did not start (the code search fragment). If the removal fails, the lead asks the user.
4. It runs `git worktree prune`.
5. It lists the task folder with `ls -A`, so that it also sees files whose
   names start with `.`, removes each file by its name with
   `rm -f` (operating rule 1 allows `rm -f` on literal file names, not a
   glob), then the empty folders with `rmdir`: `worktrees/` if it exists,
   then the task folder. Each path is absolute and starts with
   `{{team.work_dir}}/<task id>`, because the folder where the lead
   starts can have files with the same names. Each path is in
   single quotes, because the work root can have spaces. Never
   `rm -rf` (rule 1). If `rmdir` fails, a file is left: the lead reports
   it and asks the user.

At the start of each new task, the lead lists the task folders in the work
root and the `task/*` worktrees of each repo it uses
(`git worktree list` in the main checkout of each repo).
It reports each one that has no open task, and cleans it up only when the
user says so.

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
  `Glob`, and the deny rule `Agent`. It also has `Edit` deny rules for the
  git config files and each `.git` path, and for the files of the user that
  change what each later session of the user runs: the default Claude config
  folder and the shell start files. The rules are in the table of
  [ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md#boundaries-and-rules),
  and in `library/personas/claude.yaml`.
  `lead`, `developer`, `reviewer` and `adversarial-reviewer` add to these
  lists and remove from them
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
  a worktree with `Edit` or `Write`. Without these rules, `developer` could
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
  sets `CLAUDE_CONFIG_DIR` keeps its config in another folder, and no rule
  names it: the launch script keeps the variable
  ([ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md), owner
  decision G2b-27). A backlog row tracks a build rule for it.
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
- `lead` adds to the lists of `claude` two allow rules,
  `Edit(/{{team.work_dir}}/*/*.md)`, for the Markdown files at the top of
  each task folder, and `Bash(agent-team task check:*)` (section 5.1), and six
  deny rules. They keep it from writing a
  `CLAUDE.md` or `CLAUDE.local.md` in the folders above a worktree: the work
  folder, each task folder and each `worktrees/` folder. The build adds the
  rules for `SendMessage` and `ListAgents`, as above.
  `lead` has no deny rule for the main checkout for now
  ([ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md), owner
  decision G2b-31, with its backlog row). The prompt rule, no edit outside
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
     task lacks: the task folder and the worktrees. Write `task-brief.md`
     once, from its template (section 5.1). Write a first brief for
     each member from its template: fill each field. Write each
     later round as a round file (the pointer in section 5 names the rules).
     Write `status.md` from its template, and keep it current: rewrite it after
     each hand-off.
  2. Run `agent-team task check` on each brief that is handed over, and name its
     file: the check of the whole folder can fail on an older output file until
     its member writes the new round. Then give each brief to its member, for
     example `developer` or `reviewer`, as the generated section Hand-offs of the
     prompt says ([Messages between members](35-member-messages.md#8-prompts)).
  3. Check each report against its brief: run `agent-team task check` on the
     report, and compare the evidence of each `DONE WHEN` item. Copy each ruling
     of a report into `log.md`. Write a new round file until
     no review has an open P0 or P1 finding. A defect that a review gives
     no rank counts as P1. The review rounds have limits, the `limits` of the
     core protocol `review-round`: at a limit, the lead takes the open
     findings to the user
     ([configuration generator design, section
     7.9](20-config-generator.md#79-protocols)). That protocol holds this
     loop and the landing check of step 4.
  4. Report to the user, and land the work only when the user asks. First,
     in each repo of the task, check that a review of the whole task branch
     names the commit of `git rev-parse task/<task id>` in the main checkout
     of that repo as reviewed, and that no review has an open P0 or P1
     finding; if not, give a reviewer a new brief for such a review. Before
     the landing, give the user each open P2 finding as a
     proposed follow-up task, and each owner question of a review, and land
     only after the user answers each owner question (owner decision of
     2026-12-15, [ADR 0018](90-decisions/0018-review-rules-in-core.md)). Then push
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
  | `needs-decision` (report) | Answer the question in the next round file when the brief, the plan or an earlier owner decision answers it; ask the user when it does not |
  | `failed` (report) | Read `EVIDENCE`, write a new round file that changes the approach or the scope, and tell the user when the same task fails twice |
  | `approve` (review) | Rewrite `status.md`; go on to the landing check of step 4 |
  | `approve-with-nits` (review) | As `approve`, and give each P2 finding to the user as a follow-up task in the landing check |
  | `changes-requested` (review) | Write a fix round file for the author of the change with the findings, then ask for a new review round, unless the limit on the review rounds stops it: then take the open findings to the user |
  | `merge` (verdict) | Rewrite `status.md`; go on to step 4. The lead still lands only when the user asks |
  | `no merge` (verdict) | Write a fix round file with the findings and the items under `## Not checked`, then ask for a new verdict from a new process |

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
- `reviewer` adds one `Edit` rule,
  `Edit(/{{team.work_dir}}/*/review-{{persona.name}}.md)`, so that in the
  `manual` mode it can write its own review and nothing else without a
  question (owner decisions of 2026-12-12). It reads the diff of the developer,
  which can hold injected text, so it must not change a brief, a report
  or `log.md` without a question. Its other rules are those of `claude`.
  It also denies each path that its prompt forbids and that a pattern can
  name: the main checkout (where it changes no file), the six `CLAUDE.md`
  rules of the `lead`, and the other kinds of task file (a brief, a report,
  a verdict, `log.md` and the probe folders). The rules, and the boundaries
  that no rule can name, are in the table of
  [ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md#boundaries-and-rules).
  Neither `lead` nor `reviewer` lists a bare `Write`, because it has no
  path limit. It runs on opus with high effort (owner decision of
  2026-12-15). The tip and the scope of a review are the rule of the role
  `reviewer` of the core protocol `review-round`. The round sections of an output file,
  and that an earlier round stays as written, are core text since the templates:
  the one home is the role `member` of the core protocol `brief-report`
  (section 6), which each member reads,
  so the `reviewer` prompt does not state it again
  ([section 5.1](#51-the-task-file-templates), T-25; ADR 0037 amends the ruling D15
  of [ADR 0018](90-decisions/0018-review-rules-in-core.md)). The rest of the round
  protocol (the IDs `R<round>-<number>`, the check of each open finding in
  round 2 and later) is not in the core prompt: it needs lead rules that the core
  does not have, so it stays trial text of the project layer
  (`.agent-team/personas/reviewer-trial.yaml`, lesson `I-2`) until the lead rules
  of `I-3` are backported.
- `adversarial-reviewer` gives the merge verdict of a task. The persona is in
  the core library, but the default team has no member on it, and the core
  lead has no verdict gate (section 3). The core lead has the template of the
  verdict brief and the action for each value of the verdict, the new process
  after `no merge` included (owner decision T-31). A team that uses the persona
  adds the member and gives its lead the gate: when to ask for a verdict, and
  that it lands only after `merge`. The lead gives the persona a brief that names the worktree, the commits, the design
  pages, the plan, the design records (for example ADRs), the decisions of
  the owner and the verdict number `<n>`, and no review, `log.md` or
  conclusion of the lead. For an item that the brief does not give, the
  verdict says "not given" under "Not checked". The persona runs on opus
  with high effort. It adds two `Edit` rules,
  `Edit(/{{team.work_dir}}/*/verdict-*-{{persona.name}}.md)` for its
  verdicts and `Edit(/{{team.work_dir}}/*/probes-{{persona.name}}/**/*)` for
  its probes, and no more. Its other rules are those of `claude`. Its deny
  rules are those of `reviewer`, except that it denies the reviews and not
  the verdicts and probes, because those patterns also match its own files.
  It also denies two reads, of a review and of `log.md`, because its prompt
  forbids it to read them. The rules, what no rule can name, and the probe of
  these rules in the `auto` mode are in
  [ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md#boundaries-and-rules).
  It judges
  each verdict from the files alone: it does not read a review, `log.md`,
  other notes of the lead or an earlier verdict, and it does not use an
  earlier verdict that it holds in its own context. The persona does not ask
  for a new process. The core lead asks for one for the verdict after a
  `no merge`. A new process before each first verdict, and the limits on
  verdicts, are trial rules of the lead of this project (lesson `I-92`). Its prompt gives this method:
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
  `probes-<member>/` of the task folder and not in a worktree, changes no
  file in a worktree, and does not commit.
- The rubric that `reviewer` and `adversarial-reviewer` share is the
  fragment `fragments/review-rubric.md`. It ranks a finding by its result:
  P0 blocker, P1 must fix, P2 follow-up (with a proposed task), P3
  nit (not reported). Only P0 and P1 stop the merge. A gap in test code is
  P2 when the probes show that the product code is correct, and P1 only
  when a probe shows a product defect that the gap lets through. A change is P1
  when its report lacks a run that its case of the red run rule (section 6)
  asks for and gives no reason that the case allows in its place, when code of
  a change whose case asks for a failing test was written before that test, or
  when its case asks for the approval of the lead and it has none. A commit with
  the test and without the code, at which the test fails, shows the failing run
  too. A change that lacks a reason line that its case asks for is P2. A finding
  needs a requirement or fact, evidence and a fix. It also ranks the
  violations of the design quality standard, so the ranking has one home.
- The design quality standard is the fragment `fragments/design-quality.md`.
  `developer`, `reviewer` and `adversarial-reviewer` include it. It asks for
  one home for each rule, no conflicts, cohesive and not disjoint code, only
  the complexity that the requirements need, aligned and cohesive docs, no
  orphans and no filler.
- `developer` removes `Agent` from the deny list of `claude`, adds
  `Skill(simplify)`, and adds two `Edit` rules:
  `Edit(/{{team.work_dir}}/*/report-{{persona.name}}.md)` for its report
  (`persona.name` is the member name), and
  `Edit(/{{team.work_dir}}/*/worktrees/*/**/*)` for each file in a
  worktree, also the `CLAUDE.md` of the repo, which is part of the code.
  The last `/*` makes the rule skip a file directly in `worktrees/`, which
  `*/worktrees/*/**` matched in a check. In the `manual` mode, each other
  edit asks the user:
  a file in the work folder outside a worktree (a brief, `log.md`,
  a review, a `CLAUDE.md` or a `.claude/` file), a file in the main checkout and a file of the user, for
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
  checkout, a brief, a review, a verdict, `log.md` and the probe folders. It
  has the same six `CLAUDE.md` rules as the `lead`. The rules, and the
  report of another member that no rule can name, are in the table of
  [ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md#boundaries-and-rules).
- The six `CLAUDE.md` deny rules of `lead`, `developer`, `reviewer` and
  `adversarial-reviewer` keep a member from writing these files in the work
  folder: the allow rule `*/*.md` of the lead matches `<task>/CLAUDE.md`,
  and in the `auto` mode no allow rule binds. Claude Code loads no
  `CLAUDE.md` from a folder in `additionalDirectories` (below), and the
  rules keep that path closed if this changes. A deny wins over an allow.
  The ADR table has the rules, why they name the folders above a worktree
  and not `**`, and the project persona that has the same six.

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
