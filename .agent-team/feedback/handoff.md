# Hand-off: the run of 2026-12-16 (improve step of the lesson files)

Written by the lead of the task `2026-12-16-lesson-files-process` (R33 of
[the orchestration requirements](../../docs/80-development/plans/2026-12-13-orchestration-requirements.md)),
on the owner's request. The next team is built from main. Read this file
first (lead rule 14). Paths such as `archive/` are in the team work folder
`~/.local/share/agent-team/work/agent-team-dogfood-ae45a8b5/default/`.
Git keeps the earlier hand-offs: `git log -p -- .agent-team/feedback/handoff.md`.

## What landed

| Task | Archive | Landed as |
|---|---|---|
| `2026-12-16-lesson-files` | `archive/2026-12-16-lesson-files/` | `e80ac81..ab60d0e`, fast-forward; verdict 1 `merge`, then a light check of `ab60d0e` |
| `2026-12-16-lesson-files-process` (the improve step) | `archive/2026-12-16-lesson-files-process/` | the commits on top of `ab60d0e` that end with this file; light check of section 9 of [process feedback](../../docs/80-development/50-process-feedback.md) |

The team of this run was built from `ab60d0e`.

- The lesson files: one file for each lesson in
  `.agent-team/feedback/lessons/`, new IDs `L-<yyyymmdd>-<hex>` (ADR 0031). The
  register and the run records are gone.
- The improve step recorded two runs in the lessons:
  `2026-12-16-event-log` and `2026-12-16-lesson-files`. It added 11 new
  `proposed` lessons.
- Owner decisions of the improve step (D1 to D4 in
  `archive/2026-12-16-lesson-files-process/brief-process-steward-fix-1.md`):
  `I-20` (the git folder guard, widened to `cd` in a compound command and
  `cd` in a batch) is a `core candidate`; lead rules 9 and 18 widen
  `I-102`, `I-103` and `I-26`; the trial `L-20261216-e03781` (an open
  reading of an owner answer is a question) starts; `I-101` retires.

## Stopped, not landed

- `2026-12-16-event-log`: stopped by the owner. The branch
  `task/2026-12-16-event-log` is kept at `a7f2768`, with no worktree.
  Archive: `archive/2026-12-16-event-log/`. Its findings R1-1 to R1-8 and
  R1-10 are open, R1-9 is deferred.

## Open queue, in the owner's order

1. Templates task (R10, R11, R32), with one developer. The backlog row
   "Turn off the codegraph usage data for the commands of the members"
   comes before it.
2. The verdict and Claude rules backport: part (3) of the backlog row "Move
   the review rules of the first dogfood run into the core library", with
   O2 (live facts `I-91` into rule 5 of
   `library/fragments/operating-rules.md`), O4 (the hotspot rule) and V1-2
   of the lesson files task (the `I-94` examples of
   `.agent-team/fragments/process-notes.md`), and the auto mode default.
   When it lands, tell the session that sets up a team for another project.
3. S2a1, then the rest of section 7 of the orchestrator design. Before the
   plan of S2a1: the backlog row on `start`, which checks a core by its
   process.

## Decisions that wait for the user

From the report of the steward
(`archive/2026-12-16-lesson-files-process/report-process-steward.md`,
section "Waiting for the next step"), ranked after the five changes of this
step:

- Backport: `I-23` with `I-27`, `I-16`, `I-89`.
- Adopt for the project only: `I-7`, `I-25`, `I-93`, `I-96`.
- Widen: `I-19` (`date` before each dated heading of a brief) and `I-104`
  (a tool fact outside `hc`, herdr and `claude`).
- New `proposed` lessons with one or two notes: `L-20261216-9333d3`,
  `L-20261216-e9a7f5`, `L-20261216-359ba3`, `L-20261216-673ca6`,
  `L-20261216-08c3db`, `L-20261216-9903b1`, `L-20261216-2d2c9b`.

## Found and not fixed

- `docs/40-orchestrator.md` line 1252 says that the status
  `core candidate` for `I-20` is "Not done". It is done since D1 of
  2026-12-16. The light check of the improve step does not cover that
  file.
- No steward reads the process notes of a `-process` task (section 6.1 of
  process feedback). The notes of the steward and of the lead of this step
  are in `archive/2026-12-16-lesson-files-process/`
  (`report-process-steward.md` and `log.md`). The next improve step reads
  them too.
- Section 9.2 of the orchestrator design plans "this page and the research
  note" for the overview (planned change, left by the owner).
- The docs page check reads git-ignored files (backlog row). Push from a
  clean checkout until it is fixed.

## Open probes

Not probed, and why: `enter` on the trust prompt and the "always allow"
option of a permission dialog write the user's Claude config; `@latest`
with `GOPRIVATE` uses the user's credentials and Go settings; bash 3.2 is
not installed.

## Rules for the next run

- One task per run (R33). New requests go to this queue.
- Process notes go in member reports; the improve step acts on them (R34).
- Code changes go through the team; the outside session runs only the
  probes that need `hc`, the herdr app or a write of the Claude config.
- A README block or doc claim that needs `hc` or the herdr app goes to the
  outside session for a probe before the review, not after.
