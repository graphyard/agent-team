# Quality rules

These rules apply to each slice, each plan task, and each fix. A change is
done only when each item of these checklists is true. The goal is code that
meets each acceptance criterion and agrees with the design.

## 1. Before you write code

- List the acceptance criteria. Take them from the roadmap row of the slice,
  the plan, the design pages in `docs/`, and the ADRs.
- Give each criterion an ID, and write the IDs in the plan.
- For each criterion, name the test that proves it.
- For each design rule that the change touches, name its docs page and its ADR.
- List the corner cases that the design implies but no criterion names. Give
  each corner case a test. Examples:
  - a missing file, an empty file, and a file with an unknown key;
  - a failure in each position;
  - empty input, nil input, and each limit;
  - each order in which concurrent work can complete.
- For each new exported identifier, state what it does with nil, zero,
  negative and repeated values. The rules are in
  `.claude/rules/api-consistency.md`.
- Find the open questions. Ask the owner. Do not choose for the owner.

## 2. While you write code

- Write the failing test first. Run it and make sure that it fails. Then write
  the code.
- Make each test prove the behavior. Assert the result, the state, the events,
  and the error type. A test that asserts only "no error" is not sufficient.
- Make sure that each test can fail:
  - Each exclusion, skip, redraw, or filter in a test or a test harness has its
    own test. That test gives a case that the exclusion must not excuse, and
    shows that the check rejects it.
  - A check that loops over cases, filters them, or excludes them counts the
    cases that it compared. It fails when it compared no case, or when it
    excused each case.
  - For a fix, run the new test on the old code and make sure that it fails.
    Put the output of that run in the report.
- If timing can change a result, force each order with channels or
  `testing/synctest`. Do not use sleeps to force an order.
- Put the docs, status lines, ADRs, and roadmap changes in the same commit as
  the code.
- If the code must differ from the design, stop. Change the design page or
  write an ADR first. If the change is significant, get the decision of the
  owner.
- Write each ruling in the report as `Ruling: what — why — cost if wrong`.

## 3. Before you report a task as done

- [ ] Each acceptance criterion maps to code and to a test that passes. Write
      this map in the report.
- [ ] Each plan step is done. If a step is not done, write it and the reason
      in the report. Do not remove a step without a record. The owner must
      approve each step that is not done.
- [ ] `make check` passes, and coverage did not decrease.
- [ ] No new test depends on real time or on a goroutine order that the test
      does not control. Each test forces its order with channels or
      `testing/synctest` (section 2). `make test` with `-race` finds the data
      races. A test that fails one time in a run is a defect.
- [ ] Each new or changed test that starts goroutines passes 5 runs with
      `-race -count=5`. Select the tests with `-run`. A test that uses
      `testing/synctest` needs only the run of `make test`.
- [ ] The hard rules of `.claude/rules/go-code.md` hold. For example: no
      package-level mutable state, no panics from the API, no dependency in
      the root module outside the list.
- [ ] Each rule of `.claude/rules/api-consistency.md` holds for each exported
      identifier that the change adds or changes.
- [ ] Each new test and subtest calls `t.Parallel()`, or has a
      `//nolint:paralleltest` comment with the reason. A loop of independent
      cases is a set of parallel subtests (`.claude/rules/go-code.md`).
- [ ] Each new `//nolint` or `//doccheck:ignore` line has a reason. The report
      lists each one.
- [ ] A change under `library/` passes the
      ["General core" check](../../.agent-team/fragments/general-core-check.md)
      of the project layer.
      [General core](../../docs/20-config-generator.md#78-general-core)
      lists the checks.
- [ ] `/simplify` ran, and its fixes are applied.

## 4. Independent review

- A reviewer that did not write the code reviews the whole branch. For
  example, use a new subagent.
- Give the reviewer the diff, the plan, the design pages, the ADRs, and the
  decisions of the owner. Do not give it earlier findings or your own
  conclusions.
- The reviewer compares the code with each acceptance criterion and each
  design rule. A search for bugs alone is not sufficient.
- The reviewer writes a probe test for each claim.
- The reviewer ranks each finding P0 to P2 and gives it the evidence that the
  [review rubric](../../library/fragments/review-rubric.md) asks for, and
  judges the design with the
  [design quality standard](../../library/fragments/design-quality.md). These
  two fragments of the core library are the one home of the ranking, of the
  evidence rule and of the standard. For a change under `library/`, the
  reviewer also uses the
  [General core rank](../../.agent-team/fragments/general-core-rank.md) of
  the project layer. The reviewer reports the findings, the
  decisions for the owner, and a verdict: ready to merge or not.
- The merge verdict comes from a reviewer that follows the persona
  [adversarial reviewer](../../library/personas/adversarial-reviewer.yaml), also
  in work outside a team run.

## 5. Fixes

- For each P0 and P1 finding, write a failing test before the fix. Keep the
  test in the suite. For a P2 finding, follow "P2 findings" of the core protocol
  [review-round](../../library/protocols/review-round.md).
- Fix each P0 and P1 finding before the merge.
- When a change makes a test pass where it failed before, find out why. If an
  exclusion, a skip, or a wider acceptance makes it pass, the change is not a
  fix. Section 2 has the rules for exclusions.
- After the fixes of the P0 and P1 findings, a scoped re-review examines each of
  them. When a verdict gave the fixes as code that it tested, a scoped verdict
  examines them instead (the core protocol
  [merge-verdict](../../library/protocols/merge-verdict.md)).
- The merge verdict comes from a new reviewer that follows the persona of section
  4. A reviewer that saw earlier rounds cannot give the final verdict.
- Repeat until a new reviewer finds no P0 and no P1 finding. In a team run,
  the limits of the core protocols `review-round` and `merge-verdict` hold
  (`library/protocols/`, and a project file that changes them). At a limit, the
  lead takes the open findings to the owner.
- If each new review finds a new case of the same kind, stop the loop. Add a
  systematic test, and tell the owner. Examples: an enumeration of all small
  inputs, a golden test over a set of fixtures, a fuzz target.

## 6. Before the merge

- [ ] A new reviewer that follows the persona of section 4 gave the verdict
      `merge` on the commit that lands.
- [ ] Each decision of the owner is in a docs page or an ADR.
- [ ] Each earlier ADR that a new ADR of the branch changes is marked as
      superseded or amended, in its status line and in the index
      (`.claude/rules/docs.md`).
- [ ] The report lists each ruling, each deferred item, and each name that
      differs from the plan.
- [ ] The merge happens only when the owner asks for it.
