# Hand-off: dogfood run 5 of 2026-12-15

Written by the outside session at the end of the run (R33 of
[the orchestration requirements](../../../docs/80-development/plans/2026-12-13-orchestration-requirements.md)).
The next team is built from main. Read this file first. Paths such as
`archive/` are in the team work folder
`~/.local/share/agent-team/work/agent-team-dogfood-ae45a8b5/default/`.
The earlier hand-off is
[2026-12-15-docs-run-part-2](2026-12-15-docs-run-part-2.md).

## What landed

| Task | Archive | Landed as |
|---|---|---|
| `2026-12-15-docs-run-part-3` (docs run, part 3) | `archive/2026-12-15-docs-run-part-3/` | `e71b83c..263d2b5`, 12 docs-only commits, fast-forward; no ADR (owner, Q4) |

Before the run, outside the team: the improve step after run 4 (main
`e71b83c`).

The task:

- The README has the starting instructions for `readme-gaps.md` G1 to G8:
  prerequisites, both install forms, the trust prompt, the stop step that
  checks the core by its process, the herdr app with a short `mktemp`
  folder, and manual mode. The start loop has no `mapfile`.
- [`docs/45-parallel-developers.md`](../../../docs/45-parallel-developers.md)
  holds D18, D21 and D22 of run 1 and the rest of backlog row 76. Slice
  branches are `task/<id>--<slice>`, because git refuses `task/<id>/<slice>`
  next to `task/<id>`. Two developers on one persona do not collide:
  `persona.name` is the member name since ADR 0012.
- [`docs/10-research/40-readme-probes.md`](../../../docs/10-research/40-readme-probes.md)
  records the probes U1 to U10.
- New backlog rows: `start` checks a core by its process (before the plan
  of S2a1); codegraph usage data of the members (before the templates
  task); usage data of the herdr app (S2).

## How it was checked

5 fix rounds (2 widened by the owner), 3 review rounds, and verdict 1
`merge` by a fresh adversarial reviewer on `2fc2ad9`. The owner chose a
light check for the last commit `263d2b5` (V1-1 and V1-2, two sentences):
diff scope and `scripts/check-commit.sh`, which passed. No reviewer read
that commit. All 11 findings are closed.

## Probes after the run (outside session)

hc 0.1.23, herdr-app 0.1.21, Claude Code 2.1.348, scratch core
`at-test-p3`, a scratch copy of `544891c`:

- U11: `team send --force lead hi` to a member on the trust prompt exited
  0 and printed `{"started":false,"status":"blocked"}`. Its Enter chose
  the selected `No, exit`: the member printed "Claude Code didn't start
  because this folder isn't trusted" and its state became `finished`. So
  `send --force` answers the prompt, but with the default answer, and the
  member ends. README step 5 says only that it "answers the prompt".
- U12: a second start of the app with the same `apphome` worked: the old
  `herdr-app.sock` was still there, the app started with no socket error,
  `space.new` printed a space, and a label on a member took it. A start of
  a second app on the same folder while the first runs exited 0 at once,
  with no output, and left one app process.

Not probed, and why: `enter` on the trust prompt and the "always allow"
option of a permission dialog write the user's Claude config; `@latest`
with `GOPRIVATE` uses the user's credentials and Go settings; bash 3.2 is
not installed.

## Owner decisions of this run

Q1 to Q6, R1 to R15 and the later answers are in `archive/…/log.md`. The
ones that change later work:

- Q1: the README gives both install forms; `@latest` needs read access,
  and `GOPRIVATE` for a private repository.
- Q4: no ADR for the parallel developer design until its trial plan.
- Q5: slice branches are `task/<id>--<slice>`.
- R1-4 and the telemetry answers: the three backlog rows above.

Outside the run, the owner decided:

- O1: the improve step merges the five project patches of
  `core:personas/claude` (`claude-auto`, `claude-cd-in-sequence`,
  `claude-commits`, `claude-file-writes`, `claude-live-facts`) into one
  `.agent-team/personas/claude.yaml`, with the same merged prompt for each
  member.
- O2: when the backport moves `I-91` (live facts) to the core, it goes
  into rule 5 (Fact vs. belief) of `library/fragments/operating-rules.md`,
  not into its own core fragment.
- O3: think about a persona that can run the probes that today only the
  outside session runs: live `hc` and herdr app probes in an `at-test-*`
  core, and probes that write Claude config, in a throwaway `HOME`. This
  is not the R29 tester of the parallel developer trial, which writes
  tests. The improve step puts it in the backlog for the owner to place.

## Open queue, in the owner's order

1. Improve step (R34) of this run. Inputs: the archive, the candidates in
   `~/git/graphyard/agent-team-dogfood-env/improve-candidates-run5.md`
   (O1, O2, the lead's plain-text question set), O3, U11 and U12 for the
   README and the research note.
2. The event log task: feedback as one JSON file per event, with
   compaction rules that never drop an event without a verified home
   (owner, 2026-12-15; backlog row).
3. Templates task (R10, R11, R32), with one developer. The codegraph usage
   data row comes before it.
4. The verdict and Claude rules backport, with auto mode in the core (O2,
   O4). When it lands, tell the session that sets up a team for another
   project.
5. S2a1, then the rest of section 7 of the orchestrator design.

## Trials of the run (for the run record)

- `I-102` helped, but missed text that names the task itself ("Part 3 is
  next").
- `I-103` helped, but a pasted backlog row carried a wrong claim (the
  `persona.name` collision).
- `I-100` helped: the line-joined search found that sentence.
- `I-93` added nothing on a docs-only change.
- `I-15`, `I-94` and `I-77`: each broken once by the lead.
- D13: no member had a `uds:` reply refused by the hook.
- The lead asked its first question set as plain text, not with a dialog,
  so the outside session found it only in the transcript.

## Found and not fixed

- ADR 0016:58 still says a `send` into a prompt presses keys (accepted ADR
  text, left by the owner).
- Section 9.2 of the orchestrator design plans "this page and the
  research note" for the overview (planned change, left by the owner).
- The docs page check reads git-ignored files (backlog row). Push from a
  clean checkout until it is fixed.

## Rules for the next run

- One task per run (R33). New requests go to this queue.
- Process notes go in member reports; the improve step acts on them (R34).
- Code changes go through the team; the outside session runs only the
  improve batches and the probes that need `hc` (owner, 2026-12-15).
- A README block or doc claim that needs `hc` or the herdr app goes to the
  outside session for a probe before the review, not after (lead note).
