# Hand-off: dogfood run 3 of 2026-12-15

Written by the outside session at the end of the run (R33 of
[the orchestration requirements](../../../docs/80-development/plans/2026-12-13-orchestration-requirements.md)).
The next team is built from main. Read this file first. Paths such as
`archive/` are in the team work folder
`~/.local/share/agent-team/work/agent-team-dogfood-ae45a8b5/default/`.
The earlier hand-off is
[2026-12-15-review-rules-backport](2026-12-15-review-rules-backport.md);
this file has the task in its name because a third run ended on the same
date.

## What landed

| Task | Archive | Landed as |
|---|---|---|
| `2026-12-15-general-core` (docs run, part 1) | `archive/2026-12-15-general-core/` | `e7f4499..efcf682`, 11 commits, fast-forward; [ADR 0019](../../../docs/90-decisions/0019-general-core.md) |

Before the run, outside the team: the improve step after run 2 (main
`e7f4499`).

The task made generality a principle of the core: goal 5 of the
overview, ADR 0019 (it amends ADR 0018), section 7.8 "General core" of
the configuration generator design, the generality step and the record
of a partial backport in section 8.2 of the process feedback design, a
rank in the review rubric (P1 when a change adds a project-specific
statement to the core, P2 when it was there before), the "General core"
check in the design quality standard, and `TestCoreLibraryIsGeneral`
with a deny list and an allow list over `library/`.

## The build the team ran on

`e7f4499`, with no local patches: the first build with the core review
rules of ADR 0018. The lead reports that they worked: the lead gate, the
P2 and owner-question step, and the rubric, together with the review
round protocol and the verdict gate of the project layer. The outside
session restarted the adversarial reviewer for verdicts 2 and 3.

## Owner decisions of this run

D1 to D20 are in `archive/…/log.md`. The ones that change later work:

- D1: this run did part 1 of the docs run. Parts 2 and 3 are queued.
- D2: the "split-development decisions" are the owner decisions D18, D21
  and D22 of 2026-12-12 on parallel developers (backlog row "Parallel
  developers on vertical slices"; the run 1 report). Part 3 documents
  them.
- D4: the "General core" check of the brief field "Dependents" moves to
  the templates task.
- D5, D6, D18: a pre-existing project-specific statement is P2; the rule
  covers the core only; the shipped text stays, and the question of
  extension libraries is a backlog row.
- D8, D16: the register and the steward persona link section 8 of the
  process feedback design instead of copying it; the systematic fix of
  "one rule with two homes" is part of the templates task row.
- D11, D19: owner exceptions for review round 4 (D11), and for review
  round 5 and verdict 3 (D19).

## Open queue, in the owner's order

1. Improve step (R34) of this run. Inputs: the archived reports, reviews,
   verdicts and `log.md`, the candidates that wait from run 2
   (C6 to C15 in `~/git/graphyard/agent-team-dogfood-env/improve-candidates-run2.md`),
   and the backlog row of R4-1 (the steward persona restates steps of
   section 8.2). It also adds the Runs entries of the trials that run 2
   started: `I-94`, `I-77`, `I-98`, `I-10` and `I-19`.
2. Docs run part 2: the reply to a member by its session name (the
   `uds:` fix), and the check of the text that Go code writes into a
   prompt (V1-P2-1).
3. Docs run part 3: the README starting instructions (`readme-gaps.md`
   G1 to G8) and the docs of the split-development decisions.
4. Templates task (R10, R11, R32), with one developer, with Dependents,
   protocols, the `explain` diff, and the shared-phrase test of D16.
5. S2a1, then the rest of section 7 of the orchestrator design.

## Patterns of this run, for the run record

- A changed rule with copies left elsewhere: R1-3, R1-4 and V1-P1-1, all
  P1. Evidence for the Dependents field of the templates task.
- One rule with two homes: R1-2 and V2-P1-1, both P1. Evidence for D16.
- Trials started at the run 2 improve step: the developer committed the
  lock file after a core change (`I-98`); the probe folder of the
  adversarial reviewer held 31 files, against 726 in run 2 (`I-10`). The
  lead reports its own slips with `cd` and one heredoc (`I-94`, `I-77`).
- The run took 7 fix rounds, 5 review rounds (2 by owner exception) and
  3 verdicts (1 by owner exception).

## Found and not fixed

- `TestPathWithSpacesAndQuotes` in `internal/session` failed one time
  with "text file busy" (backlog row).
- The docs page check of `TestDocsConsistency` reads git-ignored files
  (backlog row from run 2). Push from a clean checkout until it is fixed.
- V3-P2-1: two gaps of the general text in the deny list test (backlog
  row).

## Rules for the next run

- One task per run (R33). New requests go to this queue.
- Process notes go in member reports; the improve step acts on them (R34).
- Code changes go through the team; the outside session runs only the
  improve batches and the probes that need `hc` (owner, 2026-12-15).
