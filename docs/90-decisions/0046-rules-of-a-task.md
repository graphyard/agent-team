# ADR 0046: The rules of a task

- Status: Accepted; amended by [ADR 0049](0049-merge-gate-in-core.md) (the home of the rule for P2 findings), [ADR 0050](0050-lead-files-and-task-design.md) (the home of the rules for the top risks, the owner decisions and the plan review)
- Date: 2026-12-22
- Amends: [ADR 0042](0042-short-improve-steps.md) (the work of the steward in a
  step: the attack list of the plan review),
  [ADR 0045](0045-governance-of-lessons-and-backlog.md) (which review findings go
  into a batch item, and the section of the page that holds the rule about an
  item change that needs the owner)

## Decision

The owner decided the rules on 2026-12-21 and 2026-12-22 (GV-15, GV-16, GV-17,
GV-18). The [process feedback
design](../80-development/50-process-feedback.md#13-the-rules-of-a-task) is the
one home of the rules, with their details. This record holds the choice.

- **One section for the rules of a task.** Section 13 of the process page holds
  the six rules of GV-15 and the two-task rule of GV-17. Each prompt points to its
  parts and does not restate them (GV-18). The attack list of the plan review is a
  file of its own, `.agent-team/feedback/plan-attack-list.md`, because a member
  reads a file in its worktree as it is now, and a fragment reaches a prompt only
  at a restart.
- **One home for two older rules.** Which change of a backlog item needs the
  owner is in section 9 of the process page. Which file the closes check reads is
  in section 6.4.
- **P2 findings.** Only a P0 or P1 finding forces another review round. The final
  verdict verifies the fixes of the P2 findings, and the lead may defer one.
- **A plan review.** A fresh adversarial reviewer attacks each plan one time,
  before any code.
- **Two tasks at one time.** The team gets a second reviewer member,
  `reviewer-2`.
- **Measures.** The table of section 7.1 of the process page holds the four
  measures of GV-15.
- **Trials.** The rules are trial lessons. They are in the project layer and not
  in the core.

## Rejected alternatives

- **The rules in the prompts only, with no page section.** Each member would have
  its own copy of a rule that more than one member uses. The task of the
  governance rules had four findings of one rule in two homes.
- **A fragment for the rules.** It reaches each prompt at a restart only, and it
  would give each member the rules of the others.
- **A script for the self-check.** The owner chose a checklist (GV-16). A script
  is a backlog item if the measures show the need.
- **A scoped re-review for P2 fixes.** It made review rounds with no P0 or P1
  finding. The final verdict reads the same lines.
- **The rules in the core library now.** The trial mechanism does not move to the
  core, and the group G4 of the backport moves the rules later as protocols.
- **A template of its own for the plan review.** The templates are core files. The
  core template `verdict-brief` has the field `REVIEW SCOPE`, which tells a plan
  review from a verdict.

## Rationale

The governance task took nine review rounds and four verdicts, and four of its
findings were one rule in two homes (R6-3, V1-1, R8-1 and V2-1 of its findings
register). The six rules of GV-15 aim at the number of rounds and the late owner
questions. The section keeps each rule in one place, so a change of a rule
changes one text.

## Related

- [Process feedback](../80-development/50-process-feedback.md#13-the-rules-of-a-task):
  the design.
- [The plan of this task](../80-development/plans/2026-12-22-process-changes-plan.md).
- [Backlog design](../80-development/60-backlog-and-indexes.md): the closes
  check.
