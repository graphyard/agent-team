# ADR 0033: Operating and git rules in the core

- Status: Accepted
- Date: 2026-12-16
- Amends: [ADR 0010](0010-team-workflow.md) (the rules of
  `fragments/git-workflow.md`: the `cd` rules for each member, the commit
  message and the checks before a commit)

## Decision

The owner decided on 2026-12-16 to move the general operating rules and git
workflow rules of the project layer of this repository into the core library,
and to remove the project copies.

- **The `cd` rules** are in the Worktrees part of `git-workflow.md`, for each
  member and each command: a `cd` is a tool call of its own, not in a batch
  with other calls, and the member checks the folder before it continues. No
  member sends a plain `cd` inside a compound command. The check of the lead
  after a `cd` into a worktree, and its stop, stay as before
  ([ADR 0013](0013-lead-runs-plain-git.md)). The owner moved these rules
  before the `PreToolUse` hook of the backlog lands.
- **Live facts** are part of operating rule 5 (Fact vs. belief): give the
  exact command and its result, claim no wider class, and state a class only
  with two probes (owner decision of 2026-12-15).
- **Commit messages** have no process words.
- **Hotspot files** are operating rule 11: where possible, each record of
  several writers has its own file in a folder, and a shared file holds the
  content that one owner edits (owner decision of 2026-12-15). This ADR moves
  no hotspot of this repository.
- **Operating rule 8** (Repo rules first): the rules of a repository override
  operating rules 9 to 11, not 1 to 8 (owner decision of 2026-12-16).
- The commit step of the git workflow no longer names a step of the coding
  workflow, which only the `developer` has.
- The core no longer says that the codegraph index ignores itself. The
  `.gitignore` in `.codegraph/` ignores each file there but itself, so a
  repository also ignores `.codegraph/`. This repository does so.

The core text names no project tool, path or lesson. It names a command of
one tool, such as `go -C`, only as an example.

## Rejected alternatives

- A core fragment for live facts: rule 5 already states what counts as a
  fact.
- Keep the `cd` rules in the project layer until the hook lands: a team of
  another project meets the same slips now.
- Keep the claim that the index ignores itself: in a repository without a
  rule for `.codegraph/`, `git status` shows the folder and
  `git worktree remove` refuses the worktree.

## Rationale

The rules are general, and a team of each project needs them. One home in the
core ends the two copies, and each member gets each rule once. The order of
the later groups is in the
[orchestrator design](../40-orchestrator.md#7-delivery-order).

## Related

- [ADR 0010: Team workflow](0010-team-workflow.md)
- [ADR 0013: The lead runs plain git](0013-lead-runs-plain-git.md)
- [ADR 0019: The core library is general](0019-general-core.md)
- [Team workflow](../30-team-workflow.md#6-fragments)
- [Process feedback, backports](../80-development/50-process-feedback.md#82-backports)
