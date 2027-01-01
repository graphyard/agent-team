# ADR 0018: Review rules and orphan checks in the core

- Status: Accepted; amended by [ADR 0019](0019-general-core.md) (the check of project text in the core, and the rank of a project-specific statement), [ADR 0031](0031-lesson-files-for-process-feedback.md) (the improvements register and the run records as the record of the trials and their runs), [ADR 0037](0037-task-file-templates.md) (the review rubric ranks a missing red run, and the round sections of an output file are core text, which amends the ruling D15), [ADR 0039](0039-protocols-between-members.md) (the home of the tip and the scope of a review, of the landing rules of the lead and of the file rules of the adversarial reviewer, and the pair test), [ADR 0040](0040-superpowers-skills-and-test-first.md) (what the rubric ranks for the red run), [ADR 0047](0047-subfolders-of-a-task-folder.md) (the place of the verdict and probe files, and what cleanup does with them), [ADR 0049](0049-merge-gate-in-core.md) (the rulings D15, D20 and D21, and the follow-up task of a P2 finding), [ADR 0050](0050-lead-files-and-task-design.md) (the lead decides an owner question after the batch, and lists its rulings before a landing), [ADR 0051](0051-recorded-design-reasons.md) (the rank of a design choice with no recorded reason, and the reason as a part of the design quality standard), [ADR 0052](0052-task-cleanup-command.md) (what the cleanup does with a probe folder), [ADR 0064](0064-the-lead-runs-with-medium-effort.md) (the words "like the lead" in the line on the model of the core `reviewer`)
- Date: 2026-12-15
- Amends: [ADR 0007](0007-core-developer-persona.md) (the prompt of the core
  `developer`), [ADR 0010](0010-team-workflow.md) (the workflow of the lead:
  the gate of an open P0 or P1 finding, the proposed follow-up tasks and the
  owner questions before a landing; the model of the core `reviewer`; the
  verdict and probes files in the task folder),
  [ADR 0012](0012-review-files-by-member.md) (the verdict file is written by a
  core persona, and the check before landing reads an open P0 or P1 finding),
  [ADR 0014](0014-member-messages.md) (the hand-off text
  names the verdict)

## Decision

The owner decided these points on 2026-12-15. The first dogfood runs tried
the review rules as project personas of this repository (register rows `I-1`,
`I-2` and `I-11`). Each had at least two runs that count, so they move into
the core library, and the project copies go away
([process feedback](../80-development/50-process-feedback.md#82-backports)).
The review round protocol of `I-2` is the exception (see the first ruling
below).

- **The adversarial reviewer is a core persona.** It is not a member of the
  default team (see the reversal below).
  `library/personas/adversarial-reviewer.yaml` has the method of the
  project persona (requirements, facts, compare, judge, findings, verdict),
  its file rules (`verdict-<n>-{{persona.name}}.md`,
  `probes-{{persona.name}}/`, no commit, no change of a worktree, no reading
  of reviews, `log.md`, other notes of the lead or earlier verdicts), and the
  rule to confirm or refute each suspicion. It runs on opus with high effort.
  Its tool rules allow the verdict file and the probes folder, and no more.
- **The core `lead` has no verdict gate.** The review gate of ADR 0012 is the
  only gate of the core lead (see the reversal below).
- **The core `reviewer` runs on opus with high effort**, like the lead.
- **Both reviewers share one rubric and one design quality standard.** The
  rubric (P0 to P3, the evidence rule, the test scaffolding rule, and the
  ranking of design quality violations) is the fragment
  `fragments/review-rubric.md`. The `reviewer` and the
  `adversarial-reviewer` include it. The design quality standard is
  `fragments/design-quality.md`. The `developer`, the `reviewer` and the
  `adversarial-reviewer` include it. The ranking of a violation of the
  standard (P1 for a violation that the change adds, P2 for an old one) has
  one home, the rubric.
- **The adversarial reviewer has the additions of R26** of the
  [orchestration requirements](../80-development/plans/2026-12-13-orchestration-requirements.md):
  an attack checklist for each kind of work (code, tests, designs, docs), at
  most five P2 findings in a verdict, grouped, and the sections Checked and
  Not checked in each verdict. It does not write `merge` after a read alone.
  "Minor" in R26 means P2, because P3 is not reported.
- **`.claude/rules/quality.md` uses P0 to P3** in place of Critical,
  Important and Minor. It links to the two core fragments and copies no rule
  text.
- **Orphan checks** run in `make test` and `make lint`
  ([static analysis](../80-development/10-static-analysis.md), the section
  on orphan checks): a fragment that no persona, team, capability or used
  fragment includes; a docs page that no file links to; a function that
  nothing calls (`golang.org/x/tools/cmd/deadcode`, a new tool of the tools
  module); and a function of the product that no test covers (0.0%), except
  the entries of an allow list that each have a reason.
- **`deadcode` runs with `-test`**, so code that only tests reach counts as
  live. It runs with the build tags of the lint run (`live` and
  `sourcescheck`), so code that only a live test or the source checks use
  counts as live too. On `0ce57291` it found no unreachable function, so the
  change removes no dead code.
- **The function coverage check measures each package through the tests of
  all packages** (`-coverpkg=./...`), so that the helpers of
  `internal/testutil` count as covered when a test of another package uses
  them. It uses a second profile, so the numbers of the coverage ratchet do
  not change. It found one function of the product with no test,
  `ValueError.Error` of `internal/claude`, and a test now covers it. The
  allow list `.coverage-funcs.json` has one entry, `main` of
  `cmd/agent-team`.

The owner reversed one decision on 2026-12-15 (D21, which reverses D1). The
first version of this ADR made the adversarial reviewer a member of the core
default team and gave the core lead a rule to land only after a verdict
`merge`. Seven findings of one kind (`R1-1`, `V1-1`, `R3-1`, `R4-1`, `R4-2`,
`V2-1`, `V2-2`) showed that this core text needed a rule of the project
lead. So the member leaves the core default team, the verdict part of lead
step 4 is removed, and the persona stays in the library for a team that has
its own lead rules. This project gets the member back in
`.agent-team/teams/default.yaml`, on `core:personas/adversarial-reviewer`,
and its lead rules (`lead-trial.yaml`, rules 5 to 7) keep the verdict gate.
The member and the verdict gate go into the core with the lead rules of
register row `I-3`. The decisions that followed in this task:

- D19. The core lead gives the user each owner question of a review before it
  lands, and lands only after the user answers each one. The rubric turns a
  conflict with a decision of the owner into "a question for the owner", so
  without this rule a landing could pass over it. The lead rule is in step 4,
  next to the P2 rule.
- D20. The persona says what is true without a restart of its process: judge
  each verdict from the files alone, and do not use an earlier verdict, also
  one in your own context. A new process for each verdict stays a trial rule
  of the project lead (`I-92`, `I-76`).
- The persona reads items from its brief: the worktree, the commits, the
  design pages, the plan, the design records, the decisions of the owner and
  the verdict number `<n>`. For an item that the brief does not give, it
  writes "not given" under "Not checked". The lead rule that gives these items
  is a rule of the team that uses the persona, and
  [the team workflow](../30-team-workflow.md#7-personas) names it.
- D22. A whole-branch verdict 3 from a restarted adversarial reviewer is an
  exception to the limit of two whole-branch verdicts of this project.

The builder made these rulings inside the decisions above:

- The review round protocol stays in the project layer as trial text of
  `I-2` (owner decision D15 of 2026-12-15). It is the paragraph "Review
  rounds:" of the reviewer: `## Round <n>`, no change of an earlier round,
  the finding IDs `R<round>-<number>`, the check of each open finding in
  round 2 and later, and the state of each one (closed, with evidence, or
  still open). It lives in `.agent-team/personas/reviewer-trial.yaml`. Five
  review rounds of this task found a rule of one kind (`R1-1`, `V1-1`,
  `R3-1`, `R4-1`, `R4-2`): text that moved to the core still needed a rule
  that only the project lead persona (`lead-trial.yaml`, register row `I-3`)
  makes, such as a list of open IDs in a brief, the state "closed" or the
  verify, defer or waive rule for a P2 finding. The protocol moves to the
  core together with the lead rules of `I-3`. The core reviewer is the text
  of `origin/main`, the model, the rubric and the design quality standard.
  The tip and the scope of a review have one home, the Review section of
  `fragments/git-workflow.md`, which each member includes through `base`.
- The core lead's gate reads "an open P0 or P1 finding", in the words of the
  rubric ("Only P0 and P1 findings stop the merge"), and a defect that a
  review gives no rank counts as P1, so that a team without the rubric
  blocks on each defect (owner decision D16). Before it lands, the lead
  gives the user each open P2 finding as a proposed follow-up task, as the
  rubric asks. The verify, defer or waive rule of lead rule 7 stays in `I-3`.
- The two test rules of the attack checklist of the adversarial reviewer (a
  loop counts its cases and fails on zero, each skip and exclusion has its own
  test) stay as general rules (owner decision D17). A verdict that cannot run
  a probe is `no merge`, and the reviewer names the probe that it needs under
  "Not checked". It does not ask the lead, because no core rule answers an
  ask.
- `TestReviewRulePairs` pins each pair of a reader and a writer that the
  audit of the review rules found (the lead reads, another member writes):
  both phrases must be in the prompt of their member. It does not find a new
  pair; the test for that was a row of the backlog (owner decision of
  2026-12-15). Later the same day the owner replaced it with protocols in
  the templates task (the backlog row of the task file templates, register
  row `I-97`).
- The core serves any project, so a core rule names a convention of one
  project only as an example (owner decision of 2026-12-15). The review rules
  say "design records (for example ADRs)", not "the ADRs", and have no mention
  of the Go standard library or of a package map.
  `TestCorePromptsNeedNothingOfOthers` checks these phrases only. The general check is the follow-up of that
  decision.
- The section Hand-offs of each member names the output file as "report,
  review or verdict" (`outputKinds` in `internal/resolve/handoffs.go`), because
  the adversarial reviewer persona writes a verdict, and the text is one for
  each team. The default team has no such member, and the text stays
  general. This
  changes the text that [ADR 0014](0014-member-messages.md) gave for the
  hand-offs of a member, and [Messages between members](../35-member-messages.md)
  has the new text.
- The process notes rule (`fragments/process-notes.md`) stays in the project
  layer, as a patch of each reviewer persona. The notes are a feature of the
  process loop of this repository, not of the core
  ([process feedback](../80-development/50-process-feedback.md#2-goals-non-goals-and-anti-goals)).
- What stays in the project layer for the reviewers is the trial text of
  register row `I-89` (`fragments/probes-no-cleanup.md`) and the process
  notes. The patches are `personas/reviewer-trial.yaml` and
  `personas/adversarial-reviewer-trial.yaml`. The old name `reviewer-rubric`
  would mislead, because the rubric is in the core.
- Core text names no register row and no trial. A test reads each core
  persona, fragment and team file for that.
- The core work folder fragment lists `verdict-<n>-<member>.md` and
  `probes-<member>/`, which the persona in the library writes. Cleanup step 5 of the core removes files and empty
  folders only, so a `probes-<member>/` folder stops its `rmdir`, and the
  lead reports it and asks the user. The core has no `find -delete` step for
  it, because operating rule 1 forbids it; register row `I-10` is a trial.
- A fragment counts as used for the orphan check when a chain of includes
  from a persona, team or capability file reaches it. The test reads
  `library/` and `.agent-team/` of this repository.
- A docs page needs a link from another file. The `README.md` index pages
  are the only exemption. The files whose links count are in the section on
  orphan checks.

## Rejected alternatives

- **Keep the adversarial reviewer in the project layer.** The rule would stay
  a trial of one repository, and a user of agent-team would get no merge
  verdict from a reviewer that did not write the code.
- **A member of the default team, and a verdict gate in the core lead.** The
  first version of this ADR did so. It was reversed (D21), because the gate
  needed rules of the lead that only this project has.
- **A `find -delete` step in the core cleanup for `probes-<member>/`.**
  Operating rule 1 forbids it on a built path.
- **`deadcode` without `-test`.** It reports each helper that only tests
  call, and a fix would add code to the product for the sake of the tool.
- **One run with `-coverpkg` for the ratchet and the function check.** The
  numbers of each package would count the tests of other packages, and the
  ratchet would need a new baseline.
- **A function coverage check with no allow list.** `main` can never be
  covered by a test, because it ends with `os.Exit`.

## Rationale

The reviewers found P1 findings in each run that the earlier steps had
missed, so the review rules belong to each user of the core team, and the
persona of the merge verdict is in the library for each team that has the lead
rules for it. The orphan
checks find the same kind of problem that the design quality standard
names, so a tool can find it before a reviewer has to. The cost: a new tool
dependency in the tools module, a second test run in `make test`, and a
page of the docs index that must name each plan.

## Related

- [Team workflow](../30-team-workflow.md#7-personas): the personas.
- [Configuration generator](../20-config-generator.md#73-persona): the core
  library.
- [Static analysis](../80-development/10-static-analysis.md): the orphan
  checks.
- [ADR 0012](0012-review-files-by-member.md): the files by member.
- [Process feedback](../80-development/50-process-feedback.md): the backport.
