# Plan: the rules of a task

Date: 2026-12-22. Branch: `task/2026-12-22-process-changes`, on `main` at
`1bdb8b5a`. The first two commits of the branch are the two items that the owner
deferred from the governance task and the lessons of the new rules.

The item is `B-209`. The owner decided the rules on 2026-12-21 and 2026-12-22
(GV-15, GV-16, GV-17, GV-18). Each rule is a trial lesson, which the process
steward wrote before this plan.

## 1. Goal

Put the six process rules of GV-15 and the two-task rule of GV-17 in one home,
with each prompt pointing to it, so that the next tasks run under them. Add the
four measures of GV-15 to the report of the improve step. Move two older rules
that are written in two homes (which change to a backlog item needs the owner,
and which file the closes check reads) to one home each.

Design pages: [process feedback](../50-process-feedback.md), [backlog
design](../60-backlog-and-indexes.md) (section 7).

## 2. Rules, homes, pointers and tests

The page is `docs/80-development/50-process-feedback.md`. "Section 13" is its
new section "The rules of a task", with one subsection for each rule. The tests
are in `internal/resolve`.

| Rule | One home | Places that point to it | Test that fails when the home or a pointer is lost |
|---|---|---|---|
| A1: GV-15 parts 1 to 6 and GV-17, one section | section 13 (13.1 to 13.7) | the rows A2 to A6 | `TestRulesOfATask` |
| A2: each persona reads its parts | section 13 | `lead-trial.yaml` rules 27 to 31, `developer-done.yaml`, `reviewer-trial.yaml`, `adversarial-reviewer-trial.yaml`, `process-steward.yaml` | `TestProjectPatchesBuild` (marks), `TestProjectRulesHaveMarks` |
| A3: P2 findings (part 3) | section 13.3 | lead rules 2, 5, 7, 12, 15 and 21; the developer, reviewer and adversarial-reviewer patches; `.claude/rules/quality.md` section 5 and `.claude/rules/docs.md` section "Layout"; section 6.4 "Small review findings" | `TestRulesOfATask`, the marks, `TestRulePointers` |
| A4: owner decisions (part 5) | section 13.5 | lead rules 7, 9 and 15 | `TestRulesOfATask`, the marks |
| A5: plan review (part 6) | section 13.6; the list in `.agent-team/feedback/plan-attack-list.md` | lead rules 6 and 30; the adversarial-reviewer and steward patches; the table of task files (7.1); section 9 | `TestRulesOfATask`, the marks, `TestPlanAttackList`, `TestMeasureRows`, `TestRulePointers` |
| A6: two tasks at one time (GV-17) | section 13.7 | lead rule 31; section 4; the team file member `reviewer-2` | `TestRulesOfATask`, the marks, `TestProjectPatchesBuild` (7 members), `TestRulePointers` |
| A7: the measures | the table of section 7.1 | steward step 4 and step 6 (the parts of section 6.2); section 6.2 | `TestMeasureRows`, the marks |
| A8a: which change of an item needs the owner | section 9 | section 6.4 ("Each improve step", items 1 and 2, and the expiry); section 8.3; steward step 6 and "Before the decision of the user" | `TestRuleHomeTexts`, `TestRuleOneHome`, `TestRulePointers`, the marks |
| A8b: which file the closes check reads | section 6.4 "What a task closes" | section 9 item 7; backlog design section 7; lead rules 21 and 24 | `TestRuleHomeTexts`, `TestRuleOneHome`, `TestRulePointers`, the marks |
| GV-18: a prompt points and does not restate | section 13, first paragraphs | the developer and steward patches and the head of the lead patch | `TestRulesOfATask`, the marks, `TestRuleOneHome` |
| A9: the decision record | `docs/90-decisions/0046-rules-of-a-task.md` | the index; ADR 0042 and ADR 0045 (status lines) | none: docs only |

## 3. Choices of this plan

- The subsections of section 13 carry the part numbers of GV-15 (13.1 to 13.6);
  13.7 is GV-17. The numbers of the other sections do not change.
- A new numbered rule of the lead for each part that no older rule covers: 27
  (part 1), 28 (part 2), 29 (part 4), 30 (part 6), 31 (GV-17). Parts 3 and 5
  change the older rules 2, 5, 7, 9, 12, 15 and 21, and part 6 changes rule 6.
- The test of the attack list checks its form and not its five questions,
  because the improve step adds and prunes them: one question or more, four
  cells in each row, no empty cell and no ID two times. Its checker has small
  fixtures, counted with a fixed number, with each fault in the second row.
- A change of the attack list is a change of the process, so the steward puts it
  in the batch and makes it after the approval (open question 1).

## 4. Edge cases and their rulings

| Case | Ruling, on the page |
|---|---|
| A finding with no rank | It counts as P1, as the core protocol `review-round` says (13.3) |
| A P2 that a `merge` verdict of the whole branch finds | The lead defers it with a backlog item, which goes in the next task of the run, or in a backlog-only task before the run ends (13.3, LR-5) |
| A review with only P2 findings | A fix round and no further review round (13.3) |
| Two tasks that both wait for the one adversarial reviewer | Plan reviews and verdicts run one at a time (13.7) |
| Two file lists that start to overlap after the second task started | One of the two waits until the other lands (13.7), because GV-17 allows two tasks only while their files do not overlap |
| A task with no plan | No plan review (13.6, LR-6) |
| A plan review that says `no merge` | The developer fixes the plan; no second plan review (13.6, LR-6) |
| `reviewer-2` in a run with one task | It waits. Nothing sends to it (no rule) |

## 5. Files and dependents

Changed:

- `docs/80-development/50-process-feedback.md` (the status line, sections 4, 6.2,
  6.4, 7.1, 8.3, 9 and the new 13)
- `docs/80-development/60-backlog-and-indexes.md` (section 7)
- `.agent-team/personas/`: `lead-trial.yaml`, `developer-done.yaml`,
  `reviewer-trial.yaml`, `adversarial-reviewer-trial.yaml`,
  `process-steward.yaml`
- `.agent-team/teams/default.yaml`
- `.agent-team/feedback/plan-attack-list.md` (new)
- `.agent-team/feedback/lessons/`: the eight files `L-20261222-*` (new) and
  `I-18.md`, which the process steward wrote
- `.claude/rules/quality.md` (section 5) and `.claude/rules/docs.md` (section
  "Layout")
- `docs/80-development/README.md` (the list of plans)
- `docs/80-development/plans/2026-12-22-process-changes-plan.md` (new), this
  plan
- `docs/90-decisions/0046-rules-of-a-task.md` (new), `README.md`, the status
  lines of ADR 0042 and ADR 0045
- `docs/80-development/backlog/B-209.md` (to `done/`), `B-162.md`, `B-206.md`,
  `B-210.md` to `B-214.md` (new), and the two generated indexes
- `internal/resolve/`: `projectlayer_test.go`, `taskrules_test.go` (new),
  `lessons_test.go` (`minLessons`)

Dependents of each change, found with `sh scripts/same-kind.sh` and
`git grep` on the start tip `bdb471fa`:

| What depends on a changed text | Where |
|---|---|
| The member list: count, marks and member table | `projectlayer_test.go` (`wantMembers`, the mark count, `TestProjectRulesHaveMarks`), section 4 of the page, `B-206` (names the fixed count) |
| `otherReviewer = "reviewer-2"` in `denyrules_test.go` | a fixture team of the core; the new member of this repository is not in it, so no case compares a member with itself |
| The deny rules of the adversarial reviewer for a review of `reviewer-2` | the core persona denies `review-*.md` by glob |
| The marks of the steward for the moved rules | `stewardOwnerList`, `stewardLimit`; the `Closes:` marks of rule 21 and rule 24 of the lead |
| The named steps of the lead rules | `TestTrialRulesNameCoreSections` (4 phrases, which name 5 steps; no new rule names a step) |
| The core texts that the trial rules override | `library/protocols/review-round.md` ("`approve-with-nits` ... follow-up task"), which stays: rule 2 of the lead points to 13.3 for each P2 |
| The templates of the plan review | core `verdict-brief` and `verdict` (field `REVIEW SCOPE`), unchanged |
| The test that reads the page | `TestProcessPageRules`, `designSection` users, `TestBacklogDesignValues` |

## 6. Tests and mutants

The red run comes first for each change of behavior: the new tests and the new
marks fail on the start tip, then pass after the text. The mutants run on the
last tip, one for each sentence that a new test pins and one for each new
condition of a test, with all tests of `internal/resolve` and no filter, from
one script with a `-timeout`.

## 7. Open questions

1. GV-15 part 6 says that "the improve step prunes" the attack list and that
   the list "grows only from a finding that escaped a plan review". This plan
   reads that the steward proposes each change in the batch and makes it after
   the owner approves it, because section 9 and the anti-goal of section 2 let
   no change of the process happen without the owner. The other reading is that
   the change is a record.
2. Lead rule 9 (trial `I-104`) sends the owner each open question of the
   developer report that a probe can settle, with the probe request, during a
   task. Part 5 allows a question during a task only for safety or scope. This
   plan keeps the sentence, because the owner answers it by running a probe and
   decides nothing.

## Self-check

1. **Each rule has one home.** The table of section 2 names one home for each
   rule. `TestRuleOneHome` fails when a phrase of the two moved rules appears a
   second time in the process page, the backlog design, the lead prompt or the
   steward prompt. After the change, `sh scripts/same-kind.sh
   'first\s+brief\s+of\s+the\s+steward'` prints one line, in section 6.4 of the
   process page.
2. **Each task has a criterion and a test that fails first.** Section 2 gives
   the test of each rule. A9 is docs only, so it has no test.
3. **Each count is computed.** At `99fff12a`, the commit of this plan, `find
   .agent-team/feedback/lessons -name '*.md' | wc -l` printed `220`, the new
   value of `minLessons`, and `ls docs/80-development/backlog
   docs/80-development/backlog/done docs/80-development/backlog/closed |
   grep -c '^B-'` printed `211`. The counts of the tests (cases, marks, rules)
   are the lengths of their tables, and a run that prints a different number
   fails.
4. **Each changed file and its dependents are listed.** Section 5.
