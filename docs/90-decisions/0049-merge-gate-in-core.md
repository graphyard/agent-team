# ADR 0049: The merge gate in the core

- Status: Accepted; amended by [ADR 0050](0050-lead-files-and-task-design.md) (the columns of the findings register, what confirms a claimed fix, and the lists before the landing), [ADR 0052](0052-task-cleanup-command.md) (the cleanup, and the rules for the archive)
- Date: 2026-12-23
- Amends: [ADR 0012](0012-review-files-by-member.md) (the form of the finding
  IDs, and the verdict that names the tip),
  [ADR 0018](0018-review-rules-in-core.md) (the rulings D15, D20 and D21, and the
  follow-up task of a P2 finding),
  [ADR 0035](0035-auto-mode-and-named-deny-rules.md) (the rules for `findings.md`,
  and the removal of a probe folder),
  [ADR 0037](0037-task-file-templates.md) (the finding IDs and the check of each
  fix are core text), [ADR 0039](0039-protocols-between-members.md) (the merge
  verdict has a protocol), [ADR 0046](0046-rules-of-a-task.md) (the home of the
  rule for P2 findings), [ADR 0047](0047-subfolders-of-a-task-folder.md) (step 5
  of the cleanup)

## Decision

The owner decided on 2026-12-23 that the merge gate is part of the core library.

- **The member.** The core default team has the member `adversarial-reviewer`. A
  team that does not want it sets `adversarial-reviewer: null`.
- **The gate.** The members of a team decide which check a landing needs. With an
  adversarial reviewer, it is a `merge` verdict on the whole task branch. With a
  reviewer only, it is a review of the whole task branch. With neither, the lead
  says that no member checked the work, and lands only on the word of the user.
- **The verdict.** The new core protocol `merge-verdict` holds the rules of the
  lead and of the adversarial reviewer. Each verdict comes from a fresh context. A
  fix that a verdict gives as tested code gets one scoped verdict, which does not
  count for the landing.
- **The limit.** After 2 `no merge` verdicts in a row, the lead asks the user
  before each further verdict. A project changes the number with the limit
  `no_merge_verdicts`.
- **The register.** The lead keeps each finding in `findings.md` of the task
  folder, with an ID, a rank and one of five states. Only a review or a verdict
  sets the state `verified`.
- **P2 findings.** The author fixes a P2 finding in the same round, and no review
  round runs only for P2 findings. The lead can defer one, and the user sees the
  list of all of them before the landing.
- **Own findings first.** A reviewer and an adversarial reviewer write their own
  findings before they read a report. The adversarial reviewer cannot read the
  register.
- **The cleanup.** The lead copies `findings.md` to `archive/<task id>/` of the
  work folder and compares the two files. Then it removes each file by its name
  and each folder with `rmdir`. No text tells a member to use `find -delete`.

The texts are in the core library. The
[protocols of the generator](../20-config-generator.md#79-protocols) and the
[team workflow](../30-team-workflow.md) say how they fit together.

### Restart of a member

The lead cannot restart a member. The user does it, with the steps in
[A small task](../07-user-guide.md#a-small-task) of the user guide. They run the
member with its arguments from `members.json`, because `agent-team start` uses the
same ones. `jq` quotes the arguments and the shell reads them into an array, so an
argument with a blank stays one argument, in bash and in zsh.

### Upgrade of a project

- A project that wants the old team takes the new member away. A review of the
  whole task branch is then its gate.
- A project with its own lead persona gets a build error, because the new member
  needs a lead with the protocol `merge-verdict`. The project includes
  `core:protocols/merge-verdict.md#lead` in that persona, or takes the member away.
- A persona that includes `brief-report.md#adversarial-reviewer` gets a build
  error. It includes `merge-verdict.md#adversarial-reviewer` instead.

### Boundaries and rules

The table holds the deny rules that this record adds. A `*` stays in one path
part, so the copy in the archive needs a rule of its own. No rule names a
`findings.md` in a worktree, which is a file of a repository.

| Persona | Boundary | Rule |
|---|---|---|
| `developer`, `reviewer`, `adversarial-reviewer` | an edit of the findings register, and of its copy in the archive | `Edit(/{{team.work_dir}}/*/findings.md)`, `Edit(/{{team.work_dir}}/archive/*/findings.md)` |
| `adversarial-reviewer` | reading the findings register, and its copy in the archive | The `Read` rule that ADR 0035 names for this project is in the core persona now. `Read(/{{team.work_dir}}/archive/*/findings.md)` is new |
| `process-steward` (this project) | an edit of the findings register | The `Edit` rule of the first row |

## Rejected alternatives

- **A verdict member with no gate, as before.** A team then adds the member, and
  no core rule asks for its verdict.
- **A role of the lead with no need.** The build then passes for a project with its
  own lead persona. That lead has no verdict rules, and nobody sees it.
- **A review round and a scoped verdict after a tested fix.** Both check the same
  fix.
- **No limit on fix rounds with only P2 findings.** In a team with no adversarial
  reviewer, each review of the whole branch can find a new P2 finding and start the
  next round.
- **A prompt rule only for `findings.md`.** An adversarial reviewer that reads the
  register is not independent.
- **A removal with `find -delete`.** It removes a file that nobody listed.

## Rationale

This repository ran the gate as a trial for its own tasks. The rules are the same
for each project, so they have one home in the core. The parts that need a backlog
or an outside session stay in the project layer.

A protocol for the verdict puts the two sides of the contract in one file. The
build then checks that a team with an adversarial reviewer has a lead that knows
the rules.

## Related

- [Team workflow](../30-team-workflow.md): sections 3, 5, 6.2 and 7.
- [Plan of this change](../80-development/plans/2026-12-23-backport-g4a-plan.md).
