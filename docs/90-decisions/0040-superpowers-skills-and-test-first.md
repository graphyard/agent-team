# ADR 0040: Superpowers skills in the core, and the test comes first

- Status: Proposed
- Date: 2026-12-19
- Amends: [ADR 0007](0007-core-developer-persona.md) (the core `developer`
  works with the `test-driven-development` skill),
  [ADR 0010](0010-team-workflow.md) (the gates of the core lead, and the
  approval of the exception "no test can run"),
  [ADR 0018](0018-review-rules-in-core.md) (what the rubric ranks for the red
  run), [ADR 0037](0037-task-file-templates.md) (the red run rule, check 10 of
  the definition of done, and the steps of the coding workflow), and
  [ADR 0039](0039-protocols-between-members.md) (a third core protocol,
  `red-run-exception`)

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

The owner answered the questions of the first design verdict on the same day.
The IDs are those of the
[plan](../80-development/plans/2026-12-19-tdd-skill-plan.md#10-owner-answers).

- **Q1.** No new key in the source format. The recipe uses `path` and `add`,
  with no `exclude` entries. Two more manifest files in the copy are accepted.
- **Q2.** When no run is possible, the report gives a reason in place of the
  run, and the lead approves it.
- **Q3.** A golden file that is written again after the code is not the failing
  test.
- **Q4.** A change of text that changes no behavior (a typo, a rewording with
  the same meaning, a comment) needs a reason line and no red run.
- **Q5.** The lead approves a change that no test can run after the work and
  before the review, or earlier.
- **Q6.** The approval is a protocol between members, `red-run-exception`.
- **Q7.** A short rule for each. Tests only: the report shows that each new
  case fails on wrong code. A test that checks the repository itself still goes
  test first. Unused code and plain version updates: a test passes before and
  after. A version that fixes a fault: the report quotes the check that found
  it, before and after.
- **N1.** A test that does not compile is not the failing test. The developer
  can first add an empty declaration, with no behavior. The failing test is the
  run that fails on its result.
- **N2.** A project that turns on the superpowers plugin of a marketplace:
  "leave it to the project; document it, no code".
- **O6.** A test case that is removed or turned off needs a reason in the
  report, and no approval of the lead.
- **O7.** "A change where no test can fail on the old code may use the 'no test
  can run' exception with the lead's approval."

The design follows these points:

- A tool source `superpowers` (`track: releases`, `min` and `tested` `v7.1.0`)
  and a capability `superpowers`. The source takes the folder of the plugin
  manifest as `path`, and adds the manifest, the license and the three skill
  folders with `add`. The capability gives the plugin and an allow rule for
  each skill. It is not a core tool.
- The core personas `lead` and `developer` name the capability. A list of a
  higher layer drops it without an error. Their list also replaces a list of
  `base` or `claude`, so a capability that a project gives there does not reach
  them. The design page says both.
- The developer writes each test and its code with `test-driven-development`.
  "Your human partner" is the lead for the developer and the user for the lead.
  The lead uses `verification-before-completion` before it states that work
  passes, and `systematic-debugging` when a check fails with no known cause.
  Each prompt says how to go on without the skill. A fragment says that a skill
  changes no rule of the prompt or of the repository.
- The red run rule gives each part of a change one case, the first that fits:
  docs only; a typo, a rewording with the same meaning or a comment that
  changes no behavior, also in a message that no program parses, with the
  text tests that take the new words; a file that a tool makes from the change
  or from the tests; tests only; a new version that fixes a fault that a check
  shows; a change that no test can run or fail on; a refactoring, with the
  removal of unused code and a plain version update; and each other change,
  where the test comes first. A new test of the repository itself fails first
  on a text that it must refuse. Each case says what the report holds. The
  words of the rule have one home, `library/fragments/red-run.md`.
- A new version to fix a fault that no check shows changes behavior, so it is
  no plain version update.
- The approval of the exception "no test can run" is one contract, the protocol
  `red-run-exception`. The member names the change in its report. The lead
  approves it when it reads the report, also when no member reviews the work.
  It writes the approval in the brief of the review or the verdict, so that a
  reviewer does not need `log.md`.

A project can turn on the superpowers plugin of a marketplace in its own
`.claude/settings.json`. Each member that has no copy of agent-team, such as a
reviewer, then gets that plugin with its session start hook. A member with the
copy does not. agent-team leaves it to the project (`N2`).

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
- **A new key, `include`, that lists what the copy gets.** The recipe would say
  it more directly. It needs a change of the source format, of the preparation
  and of its hash, and no other source needs it. The owner refused it (Q1).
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
or not useful, and the reviewer checks what each one says the report holds.

The cases are in an order, so that no part of a change falls in two cases, and
the last case takes what no other case takes.

The cost: the lead and the developer get three more skill descriptions at the
start of a session, and the text of a skill when they use it. A project that
sets `capabilities` in its own list loses the skills without an error. A change
that no test can run or fail on now needs the lead. A project with its own
lead persona must include one more protocol section. Each project fetches the
superpowers repository at `lock`, also when no member uses it. A newer release
that puts a new entry in its `.claude-plugin/` folder gives it to the members,
and only
`make sources-check` finds that, not `update`.

## Related

- [Tool sources](../25-tool-sources.md)
- [Configuration generator design, section 7.6](../20-config-generator.md#76-capability)
- [Team workflow, section 6](../30-team-workflow.md#6-fragments)
- [Plan of the task](../80-development/plans/2026-12-19-tdd-skill-plan.md)
- [ADR 0037: Task file templates and the task check command](0037-task-file-templates.md)
