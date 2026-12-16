# Hand-off: dogfood run 4 of 2026-12-15

Written by the outside session at the end of the run (R33 of
[the orchestration requirements](../../../docs/80-development/plans/2026-12-13-orchestration-requirements.md)).
The next team is built from main. Read this file first. Paths such as
`archive/` are in the team work folder
`~/.local/share/agent-team/work/agent-team-dogfood-ae45a8b5/default/`.
The earlier hand-off is [2026-12-15-general-core](2026-12-15-general-core.md);
this file has the task in its name because a fourth run ended on the same
date.

## What landed

| Task | Archive | Landed as |
|---|---|---|
| `2026-12-15-docs-run-part-2` (docs run, part 2) | `archive/2026-12-15-docs-run-part-2/` | `055f576..cd3086e`, 11 commits, fast-forward; [ADR 0020](../../../docs/90-decisions/0020-replies-and-general-core.md) |

Before the run, outside the team: the improve step after run 3 (main
`96c35d9`) and the backlog row of the improve phase of the orchestrator
(`055f576`). After the run, outside the team: the order of the verdict and
Claude rules backport (`460c37a`).

The task:

- A member with recipients gets one sentence: reply by the session name in
  the `from-name` of a message, never by the `uds:` address in `from`. The
  send-message hook refuses a `uds:` address with a reason that says so
  and names the sessions to use.
- A test scans the generated prompt and the generated hook of each member
  with the deny list of `TestCoreLibraryIsGeneral`.
- The owner moved the General core check and its rank out of the core
  (D1, reverses D18 of the general-core run): they are the project
  fragments `general-core-check.md` and `general-core-rank.md`, included
  by the persona patches of this repository.
- The planned S2 ADRs are now 0021 to 0030 (D2).

## The build the team ran on

`055f576`, with no local patches: the first build with the trials of the
run 3 improve step (`I-100`, `I-101`, and the widened `I-77` and `I-10`).
The outside session probed the hook input of a `uds:` reply live (D5): the
`PreToolUse` input holds `to`, `message` and `summary` of the model and
`type`, `recipient`, `recipient_kind: session` and `content`
(Claude Code 2.1.348). Section 4 of the member messages design records it.

## Owner decisions of this run

D1 to D14 are in `archive/…/log.md`. The ones that change later work:

- D1: the General core check is project text, not core text.
- D2: the planned S2 ADRs are 0021 to 0030.
- D12: the duplicate `countCases` test helper of the tools module
  (V1-P2-1) gets a backlog row at the improve step.
- D13: the run record of the next run counts the `uds:` replies that the
  hook refuses. It checks whether the new sentence wins over the
  `SendMessage` tool text "copy its `from` attribute as your `to`".

Outside the run, the owner set the order of the next backport (section 7
of the orchestrator design): right after the templates task and before
S2a1, one task moves the `adversarial-reviewer` member and the verdict
gate of the lead into the core as whole protocols, moves the general
Claude Code rules (`I-15`, `I-94`, `I-77`, `I-91`, `I-86`) into the core,
and makes the auto permission mode the default of the core persona
`claude`, with an ADR. When it lands, the outside session tells the
session that sets up a team for another project.

## Open queue, in the owner's order

1. Improve step (R34) of this run. Inputs: the archive, the waiting
   candidates of run 2 and run 3, and the row of D12.
2. Docs run part 3: the README starting instructions (`readme-gaps.md`
   G1 to G8) and the docs of the split-development decisions.
3. Templates task (R10, R11, R32), with one developer.
4. The verdict and Claude rules backport, with auto mode in the core.
5. S2a1, then the rest of section 7 of the orchestrator design.

## Trials of the run (for the run record)

- `I-100` helped: the line-joined search found the templates row (Q1)
  and a sentence in `quality.md`. `rg` is not installed; the rule needs a
  form that works without it.
- `I-101` neutral. `I-10` worked (10 probe files).
- `I-77`: broken with heredocs by the developer and by the lead.
- `I-15` and `I-94`: broken by each member at least once.
- The run took 2 fix rounds, 2 review rounds and 1 verdict, with no
  owner exception.

## Found and not fixed

- V1-P2-1: two copies of the test helper `countCases` in the tools module
  (D12, backlog row at the improve step).
- The docs page check reads git-ignored files (backlog row). Push from a
  clean checkout until it is fixed.

## Rules for the next run

- One task per run (R33). New requests go to this queue.
- Process notes go in member reports; the improve step acts on them (R34).
- Code changes go through the team; the outside session runs only the
  improve batches and the probes that need `hc` (owner, 2026-12-15).
