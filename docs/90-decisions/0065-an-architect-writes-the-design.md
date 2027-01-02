# ADR 0065: An architect writes the design of a task

- Status: Accepted
- Date: 2027-01-01
- Amends: [ADR 0035](0035-auto-mode-and-named-deny-rules.md) (a core persona
  with boundaries), [ADR 0037](0037-task-file-templates.md) (a template, the
  brief of an output file, and the change of the task brief),
  [ADR 0039](0039-protocols-between-members.md) (a sixth core protocol,
  `design-file`), [ADR 0050](0050-lead-files-and-task-design.md) (a design
  question after the batch goes to the architect, and the plan of a task can be
  a design)

## Decision

- The core library gets the persona `architect` on opus with high effort, the
  protocol `design-file` and the template `design`. No core team and no other
  core persona includes the protocol. The team of this repository gets the
  member `architect`.
- A task that changes product code or a rule gets a design before any code,
  except a small one. In this repository, the lead judges for each improve step
  if it gets a design (owner decision, 2027-01-01).
- The design is `outputs/design-<member>.md` of the task folder. Only its member
  writes it. It is one current document with a list of changes.
- The owner approves the requirements of the design. The acceptance criteria
  become items of `DONE WHEN` of the task brief.
- The check that the build matches the design is a review of that member.
- `agent-team task check` checks a design against its template, and its
  `CHANGE KINDS` as it checks `DEPENDENTS`. It refuses a second round section
  in a design, and a design that is `done` with a field left open, a word for
  none with no reason, or no approval.
- A report, a review and a design answer the newest brief of the member whose
  `FILE TO WRITE` does not name another task file of the member.
- The architect has the boundaries of a reviewer: the deny rules for the main
  checkout, the instruction files and the files that other members write.

## Rejected alternatives

- The roles in the core personas `lead`, `developer` and
  `adversarial-reviewer`: each team with no architect gets text on one.
- A design in rounds, as a report: a reader must merge the rounds to know the
  design, and the developer builds from one text.
- A design in the repository: the design of a private fault goes into a public
  repository, and two members write one file of a worktree.
- A new kind of output for the fit check: the template `review` has the values
  and the form of findings already.
- A new template for the brief of the architect: `review-brief` fits. A
  `change-brief` asks for acceptance criteria and `DEPENDENTS`, which the design
  produces.
- A number field that picks the brief, as for a verdict: each brief of the
  architect needs a number that no other member needs.
- A check in `task check` for a silent change of a design: it reads one folder
  and has no earlier version of a file.
- A role `reviewer` of the protocol now: only this repository uses the persona,
  and its team has an adversarial reviewer. `B-320` decides the rest.

## Rationale

The owner: "While an architect persona might spend more tokens, the intent is
force documenting the design in a more complete way that will save tokens in
development." A template with required fields forces it: the check refuses an
empty field, the text of the template, a field left `open` and a word for none
with no reason. Only this team uses the persona until `B-320` compares rounds
and tokens.

Each choice and its reason:

| Choice | Reason |
|---|---|
| A protocol of its own | One home for the contract of the architect. The protocol `task-design` is about each task |
| Opus at high effort | The owner chose opus. The architect judges and designs, as the reviewers do, and they run on opus at high effort. The lead runs at medium effort to use less quota ([ADR 0064](0064-the-lead-runs-with-medium-effort.md)) |
| A small task gets no design | A design of a small task cannot save rounds of development, which is the goal of the persona |
| Only the architect writes the design | With one author, each change of a design shows in its copy and in `CHANGES` |
| Above about 1,500 changed lines, a design names its landings, or why the change is one landing | The owner set no fixed split. A large task needs a plan for its landings, but a fixed split did not save rounds: large tasks had more rounds for each task, and fewer for each line (change 28 of [`B-216`](../80-development/backlog/B-216.md)) |
| A new context for each task, kept through the task | The context of an earlier task costs tokens and can bring its decisions into the new design. Inside one task, the context saves a second read of the design |
| Two open tasks of this repository share the one architect, with a new process at each switch | The same reason: one context would mix the decisions of the two tasks. The cost is one more restart |
| The architect reads the pages before the requirements go to the owner | A conflict with a page is then in the same batch, so the owner stops one time |
| The owner approves the requirements, and only the owner changes them | A requirement is the ask of the user, not a design choice |
| The approved criteria become items of `task-brief.md`, and this is its only change | Each brief serves the items of that file, and `task check` refuses an ID that the file lacks |
| A criterion that the owner takes away stays an item of `task-brief.md`, marked, and a new one gets the next free ID | Older briefs serve these IDs. `task check` refuses an ID that the file lacks, and an ID that is used again gives an older brief another criterion with no sign |
| No brief for a change before the approval and the review of the design | A conflict with a page or a gap in a requirement goes to the owner before any code |
| One copy of the design, made at its first hand-over to the review, in the data folder of the lead | A silent change must show against a text that the architect does not write. A copy that is made after the fixes of the review, also a new copy at a further round, does not show a removal with a fix. Its name, `reviewed-copy.md`, does not start with `design`, which `task check` reads as a design file |
| The comparison with the copy starts at `GOALS` | The fields before it change at each hand-over, so each of them is a false difference |
| The plan review compares `ACCEPTANCE CRITERIA` with the `DONE WHEN` of the task brief. In the direction from the brief to the design, it asks only for an item that the design does not serve | A criterion that the architect changes between the approval and the review of the design is in the copy too, so it would show only at the verdict. The lead writes the first items before the design exists, and they are no criteria of the design. An item of a criterion that somebody dropped in silence still shows, but not when another part of the design serves it |
| A design question goes to the architect, not to the lead. The architect decides one that the pages do not answer, inside the approved requirements | The owner wants an architect that answers the design questions, and the lead is the one hub of the messages |
| A change of the design in the build stops the parts that it touches | A member that builds from the old text makes work that the fit check then rejects |
| An answer that changes no field goes into the evidence of `DONE WHEN` of the design | The lead sends each answer on from the hand-over of the design, so the answer needs a place in it |
| The fit check runs with the first review, and again before a verdict only if the code changed | The owner decided it |
| The fit check is not a review that a landing needs, and no limit of review rounds counts it | It runs with the first review, and again only after a change, before a verdict or a landing check, so the limits on the review rounds and on the `no merge` verdicts bound it already |
| With no adversarial reviewer, the fit check runs again before the landing check when the code changed | Such a team has no verdict, so nobody would read the code that fixes a finding of a fit check |
| The architect does not change the design in a fit check | A fit check is a review. The lead asks for each change, so each change has a finding and an item of `CHANGES` |
| In a task across repositories, the design names the repository with each search and file | The worktrees of the task share one branch name, so a search or a path with no repository can be read against the wrong one |
| Findings of a fit check have the IDs `FIT<n>-<k>` | They differ from the IDs of a review of the code |
| A difference that only the design follows is P2, and the verdict verifies it | No code changes, so an extra round would only read the same code |
| No finding ID and no words of a review in the design | The member that gives the verdict reads it, and judges from the files alone |
| `private` before a text that must not go into the repository | The repository of a project can be public |
| The developer moves what lasts into the docs, and stops on a design choice that the design lacks | The owner decided that the developer builds from the design. A choice made in the build is in no design and no test |
| `outputs/design-<member>.md`, one current document | See "Rejected alternatives" |
| Each field of the template answers one duty of the item of the task | A field that the check refuses when empty makes the architect answer it |
| The design starts with the header of a report, with no `TEMPLATE`, `TASK ID` or `MEMBER` | Nothing reads these fields of an output file: its name gives the kind and the member, and its folder gives the task. A value that nothing checks can be wrong with no sign |
| `CHANGE KINDS` has the form of `DEPENDENTS`, and the brief of a developer points to it | One form and one check for a search, and one home for the search of each kind of change |
| A `done` design with a field left `open` is refused | The architect writes `open` in a field that it did not fill, so without this rule an empty design passes as `done` |
| From `GOALS` on, a `done` design gives a reason with each word for none, and `APPROVAL` is no word for none and does not start with `open` | A bare `none` answers no duty of the item, and `APPROVAL: none` or `open: waits for the owner` says that the owner approved nothing |
| A design with a second round section is refused | A check reads only the newest round, so a later section hides what the top part left open |
| A report, a review and a design answer the newest brief that does not name another task file of the member | The architect has two output files. Without this rule, the brief of a fit check changes which conditions the design must answer. A name of another member is a slip of the lead: if the brief were skipped for it, an older brief would count, and a condition of the newest one would go unanswered. A brief with no file name, or a value in another form, keeps today's rule |
| The brief of the architect is a `review-brief` | See "Rejected alternatives" |
| Guard `worktree` and the deny rules of a reviewer | The architect reads a worktree and writes only its task files |
| A deny rule for design files in the project patches | Only the architect writes a design. The core personas do not know the file, and a team with no architect needs no rule |
| In this repository, the process steward takes the role `developer` | It changes rules, so a task of it can have a design to build from |
| An improve step gets a design only when the lead asks for one | Owner decision of 2027-01-01: the lead judges each one, with the reason logged |
| A slice of the roadmap that a team run with an architect builds has a design and no plan file | Two plans of one slice would say two things. Older plans stay |

## Related

- [`B-316`](../80-development/backlog/done/B-316.md), `B-319`, `B-320`,
  [ADR 0046](0046-rules-of-a-task.md),
  [ADR 0047](0047-subfolders-of-a-task-folder.md),
  [ADR 0051](0051-recorded-design-reasons.md).
