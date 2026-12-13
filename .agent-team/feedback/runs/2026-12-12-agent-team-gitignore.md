# Run record: 2026-12-12-agent-team-gitignore

- Date: 2026-12-12
- Steward task: none. This first record was written by hand from the
  report of the first dogfood run, before the process steward existed.
- Archive: the dogfood work root, `archive/2026-12-12-agent-team-gitignore.md`
  (`findings.md` only), on the machine of the run

## 1. Task

- Goal: write `.agent-team/.gitignore` for `sessions/` and `state/` from
  `lock`, `update` and `build`.
- Outcome: landed
- Commits: `e7f0f83`..`522e0df` (14) on
  `task/2026-12-12-agent-team-gitignore`, landed on the dogfood origin as
  `522e0df`, and on `main` as `89e16a8`..`cae940d` after a rebase. Two follow-up tasks added and corrected four backlog rows
  (`50bac38`, `a61d69b` on `main`).
- Members: lead (opus), developer (sonnet), reviewer (sonnet),
  adversarial-reviewer (opus, project persona). Auto mode, by a project
  patch.
- First brief: not counted: `log.md` was not archived.
- Landing: 2026-12-12, before 09:22 (time of the archive file).

## 2. Measures

| Measure | Value | Source |
|---|---|---|
| Fix briefs | 11 | the run report |
| Review rounds | 3 | the run report |
| Verdicts | 6: verdict 1 merge, verdict 2 no merge, verdict 3 merge, verdicts 4 to 6 no merge | the run report |
| P0 findings | 0 | findings.md |
| P1 findings | 7: review 3 (R1-1, R2-1, R2-2), verdict 3 (V2-1, V4-1, V5-1), owner 1 (O-6). V6-1: P1 by the verdict, P2 by the owner. | findings.md |
| Findings that a developer check should have found | not counted: the run had no definition of done. The run report maps them in D24. | the run report |
| Owner questions before the first brief | not counted: `log.md` was not archived | — |
| Owner questions after the first brief | not counted: `log.md` was not archived | — |
| Exceptions to the limits that the user allowed | 5: verdicts 3, 4, 5 and 6 over the limit of 2, and a landing without a merge verdict | the run report (D13, D16, D25) |
| Time from the first brief to the landing | not counted: `log.md` was not archived | — |
| Tokens of each member | not measured: no source in this run | — |

## 3. Process notes

The members of this run had no rule for process notes. The session that
ran the team recorded these observations. They are quoted as written.

### lead

None.

### developer

None.

### reviewer

None.

### adversarial-reviewer

None.

### process-steward

None. The steward did not exist.

### outside session (the session that ran the team)

```text
D1. Members reach their own core. Each member's Claude process has
HC_SESSION=at-test-dogfood and HC_TERMINAL_SOCKET of the team core, so `hc
send/keys/kill` reaches teammates and bypasses the SendMessage deny. In auto
mode nothing asks. herdr-core has no hooks or access control (API schema has
no policy/allow/deny). Target: S2 broker (filtered API via `hc connect`, or a
dead socket for members); not clearing HC_* (that falls back to the user's
default core).

D2. herdr app shows no member until it is labeled `herdr.space=<id>`.
Terminals from `hc run --bg` stay hidden. The space id only exists after the
app makes it, so the build cannot generate it.

D3. Spaces for team and task (owner asked for standard practice). The Changes
panel follows the space's folder; the default space is `~`, and the agents
work in the task worktree, and commit after each fix. Practice: one space per
team on the main checkout with the members labeled in; one space per task on
its worktree (no member terminals in it: closing a space ends its terminals);
close the task space before `git worktree remove`. Owner by the orchestrator
(S2); until then the starter does it by hand, a `team up` script can do the
team space. Not in the lead prompt (UI side effect, outside the team core).

D4. Commit trailer again. The developer added `Co-Authored-By: Claude Sonnet
5.5` from its harness although the brief set none; the repo rule
(workflow.md: "as the work of the developer") forbids it; the lead did not
catch it. Fix in the project layer: fragment commit-messages.md included by a
claude patch (takes effect at next team start). Candidate for the core.

D5. Trust prompts at start: project-folder prompt (saved) and work-folder
prompt (each launch) for each of 4 members; answered by clicking in the app.

D6. The lead asks owner questions with Claude's multi-tab question dialog;
the user must answer in the member's pane by keyboard (no mouse selection).

D7. The lead caught its own wrong rule (L1, leading spaces) from the
developer's report and verified it with git before review: good.

D8. The fragment/persona change needs a full team restart: the core serves
the templates of the session it started with, so a rebuild does not reach a
running member or a member started later in the same core.

D9. Templates for task files (owner, 2026-12-12). Add a templates folder
to the core library (`library/templates/`) with templates for the task files,
starting with the reviewer brief, and point the relevant personas at them.
Owner: a template for every brief, not only the reviewer brief.
Candidates: brief-developer, brief-reviewer, brief-adversarial-reviewer,
review.md (rounds), verdict-<n>.md, findings.md, log.md, report-<member>.md.
Open design points: how members reach them (prompt include vs. a copy in the
session folder vs. the work folder, and a `{{...}}` path variable), override
by project/extension layers like fragments, and the ADR (new library folder
and generated output). Seed: the lead's briefs from this run (copied to
dogfood/seed-briefs/ before cleanup).

D10. The reviewer read files its brief did not give it (developer report,
log.md, findings.md) and said so. The reviewer persona has no rule against
it; independence rests on the brief. The adversarial-reviewer prompt forbids
it. Candidate: the review brief template (D9) or the reviewer patch says
which task files the reviewer may read.

D11. The adversarial reviewer found what 3 review rounds missed (V1-1: build
writes .gitignore, then a later herdr check fails; two docs claim otherwise),
with a probe and path:line, and ranked it P2 by the rubric. It ran probes in
a `git archive` copy, not the worktree. It gave `merge` and one owner
question. Evidence for promoting the persona to the core.

D12. `probes-<member>/` is a subfolder of the task folder. The cleanup steps
(rm -f each file, rmdir worktrees/, rmdir the task folder) do not cover a
subfolder, so `rmdir` of the task folder will fail until the probe folder is
emptied and removed. The cleanup text or the probe location must change.

D13. The trial rules do not say what happens when a P2 is fixed after a
`merge` verdict: the fix moves the tip past the judged commit (rule 7), but
the review rounds (3) and verdicts (2) are at their caps. The lead caught it
and asked the owner. The rules need a path for a post-verdict docs-only fix.

D14. Verdict 1 passed an unchecked suspicion (EROFS vs fs.ErrPermission,
"from memory of Go") to the owner as a question. Owner: the adversarial
reviewer must confirm or refute each suspicion itself. Added to the project
persona (takes effect at the next team start, D8); for verdict 2 the lead's
brief carries the rule.

D15. A "fresh" member for verdict 2 was made with `/clear` in the same
Claude process (same system prompt, empty conversation), not a relaunch,
which would need the work-folder trust prompt again (D5). The orchestrator
needs a defined way to give a member a fresh context.

D16. Verdict 2 (fresh, with the confirm-suspicions rule) found a P1 that 3
review rounds and verdict 1 missed: CR CR LF counts as a line ending in code
but not in git (V2-1), with a probe against real git and a mutation run
(13 mutants). The same-kind stop rule fired (second line-match defect); owner
chose fix + a git oracle test, and a third verdict as an exception. The
verdict cap of 2 was too low for this task; the rules need an owner-approved
extension path.

D17. Auto mode does not enforce the persona allow lists (probed). The
reviewer's exact launch, run one-shot (`claude -p`) with a throwaway task
folder, edited (A) review.md, (B) brief-developer.md and (C) a file outside
the work folder: in auto mode all three succeeded; with
--permission-mode default, A succeeded and B and C were refused ("you
haven't granted it yet"). Only deny rules bind in auto mode. Any boundary
that must hold under auto mode must be a deny rule (e.g. deny a reviewer's
writes to brief-*.md, findings.md, log.md, verdict-*.md, and writes outside
the work folder), or the member runs in manual mode. Applies to every
member in this run.

D18. Parallel developers (owner idea, 2026-12-12). Several developer members
on separable parts of one task. Needs: the lead splits work into parts with
disjoint files; one worktree and branch per part (task/<id>/<part>); an
integration step onto task/<id>; per-part review rounds and one whole-branch
verdict; per-member names in paths (report-{{persona.name}} collides when two
members share the developer persona: needs a member-name variable); member
names in the team file (developer-2 with persona core:personas/developer);
and real enforcement between developers (D17: in auto mode the allow lists
do not separate them). Natural owner: the S2 orchestrator. Needs a plan and ADR.
Owner decision 2026-12-12: the templates work (D9) is the parallel trial.
Workaround for the report path until a member-name variable exists: project
personas developer-a / developer-b that extend core:personas/developer, so
{{persona.name}} differs per member.

D19. /simplify placement (owner question). /simplify starts 4 agents that
each read the diff and search the codebase, so much of its cost is per run.
In this run the developer ran it on the whole branch after most fixes, and
skipped it after late lint edits 3 times. Proposal: run it once per diff
that review will see - for parallel parts, once on the integrated branch,
before the first whole-branch review (one writer applies the fixes); for
fix rounds, on the fix diff only. Bonus: the Reuse angle sees duplicate
helpers across parts, which per-part runs cannot. Conflicts with the repo
rule "/simplify before commit" (workflow.md): needs a rule change. Savings
not measured: measure in the templates trial.

D20. Convergence. Verdict 4 found a 3rd gap in the same oracle-test guard
(V3-1 -> Fix 8 -> Fix 9 -> V4-1). The task has needed 10 fixes and 5
verdicts; every fix after verdict 1 was test or docs only, the product code
has not changed since Fix 7. Each fix moves the tip and costs a full fresh
verdict. Rules to consider: a fix the verdict supplies as tested code can be
applied verbatim and verified by a scoped check, not a full verdict; a
verdict scope for "tests and docs only since the last merge verdict".

D21. S2 role split (owner question): rename lead to lead-developer, since an
orchestrator agent takes routing and the lead combines parallel work.
Open point: integration (merging part branches, resolving conflicts) means
writing in the task worktree, which the lead may not do today (it edits only
.md files in the task folder). Choose: (a) the lead integrates and becomes a
writer (rename fits; needs worktree write rights, and its rulings then cover
its own code), or (b) a developer integrates and the lead stays non-writing.
The rename is breaking (core:personas/lead in team files, ADR 0010, docs,
prompts): needs an ADR and a migration or alias.
Owner decision 2026-12-12 (D21): option (b). A developer integrates the
parallel parts; the lead stays a non-writer, and keeps its name (no rename).
Applies to S2 and to the templates parallel trial.

D22. Vertical slices (owner, 2026-12-12). For larger efforts, split
developers by vertical slice: each owns one feature end to end (code, tests,
docs), so each part can be tested, reviewed and rejected on its own. Shared
files (e.g. session.Build, a docs page, the ADR) cause conflicts: the lead
names an owner for each shared file, or a first serial "foundation" slice
lands the shared plumbing and interfaces before the fan-out. Templates trial
shape: slice 0 = library/templates plumbing (serial); then slices per
template family (briefs; review/verdict; register/log/report) in parallel,
each with its template, persona pointer, test and doc text; then one
developer integrates.

D23. product-manager persona (owner, 2026-12-12). Drives vertical slices,
is the product expert, manages tickets when a ticketing system is used.
Only the orchestrator talks to the user: the PM (and every other member)
sends needs for user clarification to the orchestrator, never to the user.
Design points for S2:
- Split of work: PM owns "what" (user-facing slices, acceptance criteria,
  priority, product answers to members); lead owns "how" (technical split,
  shared-file owners, foundation slice, briefs, findings register).
- Single user channel enforced by a deny rule on AskUserQuestion for every
  member except the orchestrator (deny rules bind in auto mode, D17). Today
  the lead asks the user directly with AskUserQuestion: that changes.
- PM decisions vs owner decisions: the PM decides within the approved
  intent and design; scope changes, ADR-level choices and changes to an
  owner decision go to the orchestrator for the user. PM rulings are logged
  (P-rulings) so the user can review them, and the adversarial reviewer
  treats them as rulings, not owner decisions.
- Tickets: writing to an external ticketing system is an outward-facing
  action (needs an owner policy and MCP access); decide whether tickets or
  findings.md is the source of truth for findings.
Owner 2026-12-12 (S2): the orchestrator persona uses opus.

D24. Policies to cut cycles (owner question, 2026-12-12). Evidence: 11
fixes, 6 verdicts; product code unchanged since Fix 7; verdicts 3-5 found
gaps in the test added by the previous fix; owner decisions D6, D7, BOM and
!sessions/ surfaced mid-review; narrow fix briefs caused follow-up fixes 4
and 9. Proposals:
1. Pre-mortem: before the first brief, the adversarial reviewer (or lead)
   lists edge cases and suspicions; owner decisions are asked up front.
2. Developer self-attack: before reporting, the developer runs mutants
   against its own tests (the verdicts' main tool) and quotes them.
3. Fix the class, not the instance, at the first finding: every fix brief
   says "fix this and every same-kind case in code, comments, docs, tests".
4. Rank by product impact: a gap in test scaffolding that lets no product
   defect through today is P2, not P1 (rubric change).
5. Verified fix supplied by a verdict: apply verbatim; a scoped check (lead
   or scoped verdict) verifies it, not a full verdict.
6. Stop rule: when product code is unchanged since the last verdict, later
   test-only or docs-only findings default to P2 and the backlog.
Owner 2026-12-12: D24 adopted into the project personas for the next team
start (templates trial): developer-done.yaml (definition of done, 8 checks
with evidence table), lead-trial.yaml rules 9-12 (edge cases up front, fix
the class, apply verdict fixes as written + scoped verdict, test/docs-only
findings P2 when product code is unchanged), and the test-scaffolding rule
in both rubrics. Copies in dogfood/project-personas/.

D25. Landing. The gitignore task landed on the dogfood origin at 522e0df
after 11 fixes and 6 verdicts; the owner applied the new test-scaffolding
rule (V6-1 to P2) and waived rule 7's merge verdict. Owner: group backlog
follow-ups into cleanup batches (one task does a batch) rather than one row
per item; the lead proposed 4 batch rows (oracle test hardening, test
tooling, untested setups, small edges).

D26. Cleanup prompt. The lead's shell was inside the task folder, so its
`rmdir` of that folder hit Claude's "dangerous rmdir on working directory"
prompt, even in auto mode (it would block an unattended session). The
cleanup steps need "cd to the team work folder first". The probe subfolder
(D12) was removed file by file, then rmdir: it worked.

D27. Trivial follow-ups. A four-row docs change would need a review and a
merge verdict under rules 5-7. Needs a light path for docs-only changes.

D28. Lead check on the docs task. The rows landed (9c49c60) and cleanup ran;
the lead then reported two errors in the landed rows (row 3 cites labels
"D6"/"D7" that ADR 0011 does not have; row 2 says "check whether" gitEnv
keeps GIT_ variables, but it does, testutil.go:27-39) and proposed to fix
them "the next time someone edits the page". The lead check either found
them after landing or landed despite them: a lead check needs "no known
error lands" as its pass condition.
```

## 4. Analysis

- **Fix cycles in test code.** 11 fix briefs and 6 verdicts. The product
  code did not change after the 7th fix. Verdicts 3 to 6 found gaps in the
  test that the previous fix added (D20, D24). Causes: no definition of
  done for the developer, fix briefs limited to one instance, and a rubric
  that ranked gaps in test code as P1.
- **Late owner questions.** The decisions on metadata, root, the BOM and
  `!sessions/` came during review, and each one caused a fix (D24).
- **Boundaries held only by prompts.** In auto mode the allow rules did
  not bind (D17), and members could reach each other through `hc` (D1).
- **Manual orchestration.** A session outside the team routed each
  hand-off, answered dialogs and gave members a fresh context (D13, D15,
  D26).
- **Limits without an extension path.** The limit of 2 verdicts was too low
  for this task (D13, D16).

## 5. Proposals

| Register ID | Change | Destination | From note | Recommendation |
|---|---|---|---|---|
| I-1 to I-7, I-9, I-11 | The changes of the first content (design section 10). I-9 (lead rules 9 to 12) and I-11 (the test scaffolding rule) were added after this task, so they are rows of their own | project | D4, D11, D14, D20, D24, D26 to D28 | In trial since this run. |
| I-8 | In a fix round, run `/simplify` on the diff of the fix only, not on the whole branch. It conflicts with the `/simplify` rule of `.claude/rules/workflow.md` | unsure | D19 | Try it in the next run that has a fix round. |
| I-10 | Keep the probes of the adversarial reviewer out of the task folder, or add a cleanup step for `probes-*/`: the cleanup removes files one by one and cannot remove a subfolder | project | D12 | Decide before the next run with a verdict. |

The other observations are backlog rows already (S2, S3 and follow-ups),
or need no change (D7).

## 6. Trial evidence

| Register ID | Rules or files | Used in this task | Evidence: a quote, or why not used | Backlog row and part | Runs that count |
|---|---|---|---|---|---|
| I-1 | `personas/adversarial-reviewer.yaml` | yes, verdicts 1 to 6 | `findings.md`: "V2-1 \| `verdict-2.md`, tip `d488784` (verdict: no merge)" | part (1) of "Move the review rules of the first dogfood run into the core library" | 1 |
| I-2 | `personas/reviewer-rubric.yaml` and `personas/adversarial-reviewer.yaml`: the rubric and the rounds | yes, review rounds 1 to 3 | `findings.md`: "R1-1 \| `review.md` round 1, tip `25e55cf`" | part (2) of the same row | 1 |
| I-3 | lead rules 1 to 7 | yes | `findings.md`: "IDs `O-<n>` are owner decisions" and the columns "ID, Source, Rank, Requirement, Evidence, Change needed, Status, Closed by" | part (3) of the same row | 1 |
| I-4 | `personas/developer-done.yaml` | not used | Added after this task (D24) | part (4) of the same row | 0 |
| I-5 | `fragments/commit-messages.md`, `personas/claude-commits.yaml` | not used | Added after the developer added a trailer (D4, O-6) | part (5) of the same row | 0 |
| I-6 | lead rule 13 | not used | This task made the change: its `rmdir` hit the prompt (D26). A later docs task used it, but that task has no run record. | part (3) of "Member lifecycle in a team run" | 0 |
| I-7 | lead rule 14 | not used | This task had no light check (D27). Two later docs tasks used a lead check (D28), but they have no run record. | "Lighter paths for small changes in the team workflow" | 0 |
| I-9 | lead rules 9 to 12 | not used | Added after this task (D24) | part (3) of "Move the review rules of the first dogfood run into the core library" | 0 |
| I-11 | the "Test scaffolding" rule of `personas/reviewer-rubric.yaml` and `personas/adversarial-reviewer.yaml` | not used | Added after verdict 6. The owner applied it once to V6-1 (D25); no reviewer used it. | part (2) of the same row | 0 |

No row has two runs that count. Only I-1, I-2 and I-3 have one.

## 7. Decisions

| Item | Decision | Date | Action |
|---|---|---|---|
| I-1 to I-7, I-9, I-11 | trial (design section 10, approved) | 2026-12-12 | committed in `.agent-team/` |
| I-8 | proposed at this run. Decided later: declined | 2026-12-13 | see section 7 of [run record 2026-12-12-developer-report-name](2026-12-12-developer-report-name.md#7-decisions) |
| I-10 | proposed at this run. Decided later: trial | 2026-12-13 | see section 7 of [run record 2026-12-12-developer-report-name](2026-12-12-developer-report-name.md#7-decisions) |
