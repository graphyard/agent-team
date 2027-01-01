# ADR 0064: The core lead runs with medium effort

- Status: Accepted
- Date: 2027-01-01
- Amends: [ADR 0018](0018-review-rules-in-core.md) (the words "like the lead"
  in its line on the core `reviewer`)

## Decision

The owner decided on 2027-01-01: "move all leads to Opus with medium effort, to
save quota".

- The core persona `lead` runs on opus with medium effort. A comment at its
  `model` line names this decision.
- The change is in the core library, which is part of the `agent-team` program.
  A project locks the hash of the core. With the new program,
  `agent-team build` refuses the old lock, so the project first accepts the new
  core with `agent-team lock`. Each team then gets the change at its next build
  and restart.
- The core `reviewer` and the core `adversarial-reviewer` stay on opus with high
  effort.

## Rejected alternatives

- A patch of the lead in each project. Each team then needs its own change, and a
  new project starts with high effort.
- A model other than opus. The decision keeps opus. A cheaper model for a lead
  has a recorded risk: in run additive-list-merge, a fix brief of the lead
  carried the only P1
  ([question 6 of the orchestrator design](../40-orchestrator.md#question-6-which-models-do-the-two-coordinators-use)).

## Rationale

The reason is the quota: the owner wants each team to use less of it.

The cost is not known. Nobody measured whether a lead with medium effort needs
more rounds for a task than a lead with high effort.

## Related

- [Personas of the team workflow](../30-team-workflow.md#7-personas)
- [Roles of the orchestrator design](../40-orchestrator.md#51-roles)
- [ADR 0018: Review rules and orphan checks in the core](0018-review-rules-in-core.md)
