# Hand-off: dogfood run 2 of 2026-12-15

Written by the outside session at the end of the run (R33 of
[the orchestration requirements](../../../docs/80-development/plans/2026-12-13-orchestration-requirements.md)).
The next team is built from main. Read this file first. Paths such as
`archive/` are in the team work folder
`~/.local/share/agent-team/work/agent-team-dogfood-ae45a8b5/default/`.
The earlier hand-off is [2026-12-15](2026-12-15.md); this file has the
task in its name because a second run ended on the same date.

## What landed

| Task | Archive | Landed as |
|---|---|---|
| `2026-12-15-review-rules-backport` (queue item 3, the backport) | `archive/2026-12-15-review-rules-backport/` | `78b4ec9`..`1754211`, 18 commits on top of `8b66680`, fast-forward; [ADR 0018](../../../docs/90-decisions/0018-review-rules-in-core.md) |

Before the run, outside the team: the "Before S2" step of
[the orchestrator design](../../../docs/40-orchestrator.md), section 7.1
(the register reference test and the first improve batch, main
`8b66680`).

What the task put in the core library: the `adversarial-reviewer`
persona, the review rubric (P0 to P3) and the design quality standard as
fragments, the core reviewer on opus/high, the core lead gate "no open P0
or P1 finding" with open P2 findings and owner questions given to the
user, and the orphan checks (unused fragments, unlinked docs pages,
`deadcode -test`, and the function coverage check with
`.coverage-funcs.json`). `.claude/rules/quality.md` links to the core
fragments. The review round protocol and the verdict gate stay in the
project layer (D15, D21): the core default team has no
`adversarial-reviewer` member.

## The build the team ran on

`8b66680`, with no local patches. The team ran on the project personas of
that commit; the next build is the first with the core versions, and its
run record checks that they work (process feedback design, section 8.2).
The adversarial reviewer was restarted by the outside session for
verdicts 2 and 3 (fresh context, same session name).

## Owner decisions of this run

D1 to D25 are in `archive/…/log.md`. The ones that change later work:

- D15 and D21: the backport was narrowed twice. The review round protocol
  and the verdict gate go to the core only together with the lead's side
  (`I-3`), as protocols (see the queue).
- D23: "a defect that a review gives no rank counts as P1" is an owner
  decision.
- D24: four P2 findings deferred as backlog rows (commit `1754211`);
  `V2-P2-1` waived.
- Generality is a core principle: the core library serves any project;
  text, tools, paths and conventions of one project stay in its project
  layer. Verdict 3 checked each added line of `library/` for it.

## Open queue, in the owner's order

1. Improve step (R34). Inputs: the archived reports, reviews, verdicts
   and `log.md`, and the outside-session list
   `~/git/graphyard/agent-team-dogfood-env/improve-candidates.md`. It
   also: marks `I-1`, `I-2` and `I-11` as backported (and the Files
   cells of `I-2`, `I-11` and `I-89`); writes the run record with a
   section "A contract split across two personas" (findings `R1-1`,
   `V1-1`, `R3-1`, `R4-1`, `R4-2`, `V2-1`, `V2-2`); updates section 7 of
   the orchestrator design with the new order below; and commits the
   queue changes of this hand-off into the backlog.
2. Docs run. The docs follow-up of the split-development decisions and
   the README starting instructions (`readme-gaps.md` G1 to G9), plus:
   - the `uds:` reply fix: a received member message shows the sender as
     `uds:<socket path>`, and the send-message hook refuses a reply to
     it. One sentence in the core member-messages text ("reply by session
     name"), and a hook refusal that names the session to use. The hook
     never allows a `uds:` address.
   - generality as a core principle: a goal in `docs/05-overview.md` and
     an ADR; a "General core" section in the library design; a
     generality step in the backports (process feedback design, section
     8.2); a P1 rank in the rubric; a test that fails when `library/`
     names this repository's paths or tools.
   The run may need two slices; plan it first.
3. Templates task, moved up by the owner: before S2a1, with one
   developer (the parallel-developer trial stays after the orchestrator).
   R10, R11, R32: core templates for each task file in
   `library/templates/`, each brief with the GOAL and DONE WHEN of the
   task and a member DONE WHEN, and a lint that refuses a brief with a
   missing field. Plus:
   - a generic, required brief field "Dependents": for each thing the
     change adds, moves, renames or removes, what depends on it, and
     where each change goes;
   - protocols: each contract between members is one fragment with a
     section for each role; a persona declares its roles; the build
     fails when a role has no member for the other side; a backport
     moves whole protocols;
   - for this repository: the merged prompt of each affected member
     before and after (`agent-team explain`) in each backport.
   Design update and ADR. It may need two slices.
4. S2a1, then the rest of the orchestrator design in its order.

Each of the three patterns (protocols, a general core, Dependents) is
documented where its rule lives, with its evidence in the run 2 run
record (owner, 2026-12-15).

## Found and not fixed

- The docs page check of `TestDocsConsistency` reads each Markdown file
  on disk, also git-ignored ones. A checkout with ignored local pages
  (here, the run 1 copies in `docs/80-development/plans/`) fails
  `make test` and the pre-push hook; a clean checkout passes. The check
  should read tracked files only. Main reached GitHub with the tested
  note of the lead's clean run.
- The run took 8 fix rounds, 5 review rounds (2 by owner exception) and
  3 verdicts (1 by owner exception). The cause is the pattern of the
  queue item "protocols".

## Rules for the next run

- One task per run (R33). New requests go to this queue.
- Process notes go in member reports; the improve step acts on them (R34).
- Code changes go through the team; the outside session runs only the
  improve batches and the probes that need `hc` (owner, 2026-12-15).
