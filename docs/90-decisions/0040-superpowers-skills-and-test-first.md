# ADR 0040: Superpowers skills in the core, and the test comes first

- Status: Proposed
- Date: 2026-12-19
- Amends: [ADR 0003](0003-tool-sources.md) (the format of a git source gets
  `include`), [ADR 0007](0007-core-developer-persona.md) (the core `developer`
  works with the `test-driven-development` skill),
  [ADR 0010](0010-team-workflow.md) (the gates of the core lead, and the path of
  an exception), [ADR 0018](0018-review-rules-in-core.md) (what the rubric ranks
  for the red run), [ADR 0037](0037-task-file-templates.md) (the red run rule,
  check 10 of the definition of done, and the steps of the coding workflow), and
  ADR 0039, protocols between members, which lands before this decision (a third
  core protocol, `red-run-exception`)

The amended ADRs get their mark when this decision is accepted.

## Decision

The owner decided these points on 2026-12-19:

- **O1. Three skills, no hook.** The core takes `test-driven-development`,
  `systematic-debugging` and `verification-before-completion` of
  [superpowers](https://github.com/obra/superpowers), and no session start hook.
  `brainstorming` and `writing-plans` are later work.
- **O2. Lead and developer only.** In the words of the owner: "Lead and
  developer only: the superpowers capability on the core personas lead and
  developer (the lead uses verification-before-completion and
  systematic-debugging at its gates). Name the silent-loss risk for a project
  persona with its own capabilities list in the docs."
- **O3. A stricter red run rule.** In the words of the owner: "Stricter, with
  lead-approved exceptions: test first, and no code before its failing test (the
  reviewer checks commit order or a quoted red run); a refactoring needs a test
  that covers the code and passes before and after; a docs-only change stays
  exempt; a change that no test can run needs a quoted run of old and new
  behavior that the lead approves. 'Your human partner' in the skill is the
  lead. Update red-run.md, the reviewer rubric, the definition of done, the
  report reason lines, a new ADR that amends ADR 0037, and their text tests."
- **O4. A design verdict first.** An adversarial reviewer judges the design
  before any code, and the owner gets its findings and questions.

The design follows these points. The points that wait for an answer of the
owner carry the question ID of the
[plan](../80-development/plans/2026-12-19-tdd-skill-plan.md#10-owner-questions).

- A tool source `superpowers` (`track: releases`, `min` and `tested` `v7.1.0`)
  and a capability `superpowers`. The source names what the copy holds with a
  new key, `include`: the plugin manifest, the license and the three skill
  folders (`Q1`). The capability gives the plugin and an allow rule for each
  skill. It is not a core tool.
- The core personas `lead` and `developer` name the capability. A list of a
  higher layer drops it without an error. The design page says so.
- The developer writes each test and its code with `test-driven-development`.
  "Your human partner" is the lead for the developer and the user for the lead.
  The lead uses `verification-before-completion` before it states that work
  passes, and `systematic-debugging` when a check fails with no known cause.
  Each prompt says how to go on without the skill. A fragment says that a skill
  changes no rule of the prompt or of the repository.
- The red run rule: no code of a change of behavior before its failing test; a
  refactoring with a test that passes before and after, also for unused code
  and a new dependency version with no change of behavior, and a test-only
  change with a mutant (`Q7`); docs only with a reason line; a change of text with no change of
  behavior with a reason line (`Q4`); a change that no test can run with a
  quoted run, or the reason when no run is possible (`Q2`), and the approval of
  the lead. A golden file written after the code is not the failing test (`Q3`).
- The approval of an exception is one contract, the protocol
  `red-run-exception` (`Q6`). The member names the exception in its report. The
  lead approves it after the work and before the review, or before the work
  (`Q5`). It writes the approval in the brief of the review or the verdict, so
  that a reviewer does not need `log.md`.

## Rejected alternatives

- **All of superpowers, with its session start hook.** The hook puts its own
  rule in the context of each member: use a skill before each response. It works
  against the prompts of the team. O1 refused it.
- **The capability as a core tool, for each member.** It gives the skills to
  reviewers, which write no code. O2 refused it.
- **The red run rule of today.** O3 refused it.
- **Copies of the three skills in the core library.** Tools are locked sources,
  and the binary holds no third-party code
  ([ADR 0003](0003-tool-sources.md)).
- **A long `exclude` list.** A new upstream skill or folder then reaches the
  members in silence.
- **`path: .claude-plugin` with `add` and `exclude`.** It works with no new key,
  but the recipe reads as if `.claude-plugin` were the tool (`Q1`).
- **A commit of the failing test as the only evidence.** The git workflow asks
  for passing checks before a commit, and a rebase can lose the order.
- **A new field in the review brief for the approval.** A project template must
  keep each field line of the core one, so each project template would fail.
- **The approval only in `log.md`.** A reviewer does not read it.

## Rationale

The owner asked that the core developer works test first with the skill, and
that the skill and the red run rule agree. The skill is stricter than the rule
of [ADR 0037](0037-task-file-templates.md). That rule asks for a failing
test, but it lets the code come first when a golden test covers the change,
and it says nothing of a refactoring. The new rule takes the order of the
skill. It keeps the few cases where a test before the change is not possible
or not useful, and a second member checks each one.

The cost: the lead and the developer get three more skill descriptions at the
start of a session, and the text of a skill when they use it. A project that
sets `capabilities` in its own list loses the
skills without an error. A change that no test can run now needs the lead. A
project with its own lead persona must include one more protocol section. Each
project fetches the superpowers repository at `lock`, also when no member uses
it.

## Related

- [Tool sources](../25-tool-sources.md)
- [Configuration generator design, section 7.6](../20-config-generator.md#76-capability)
- [Team workflow, section 6](../30-team-workflow.md#6-fragments)
- [Plan of the task](../80-development/plans/2026-12-19-tdd-skill-plan.md)
- [ADR 0037: Task file templates and the task check command](0037-task-file-templates.md)
