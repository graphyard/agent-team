# Run record: 2026-12-14-additive-list-merge

- Date: 2026-12-15 (landed, `log.md:132-139`)
- Steward task: none (R34 improve step)
- Archive: `{{team.work_dir}}/archive/2026-12-14-additive-list-merge/`

The session outside the team wrote this record after the improve step of
2026-12-15, not the process steward. There was no `-process` task in this
run: the owner decided on 2026-12-14 that the improve step between runs
replaces it (R33 and R34 of
[the orchestration requirements](../../../docs/80-development/plans/2026-12-13-orchestration-requirements.md)).
The lead wrote this in `log.md:155-156`: "No `-process` task (owner,
2026-12-14, R33 and R34): rule 8 of `lead-trial` asks for one; the owner
decision wins." The process steward was in the build, but it got no brief.

The team ran on the build of the session
`default-20261215-044616-7d14`, built from `main` at `daf3111` with no
local patches ([hand-off of 2026-12-15](../handoffs/2026-12-15.md),
"The build the team ran on"). A trial is "in the build" in this record
only when its rule text is in the `system-prompt.md` or the
`settings.json` of a member of that session. The lead rules in the build
stop at rule 19. The rows `I-91` to `I-96` came after this run.

The archive is not complete. It has the 12 Markdown files at the top of
the task folder and one probe file, `probes-adversarial-reviewer/cli-probes.md`
(`log.md:157-167`). Lead rule 8 of the build copies only Markdown files of
a probe folder. The cleanup then deleted the 26 entries of
`probes-adversarial-reviewer/` (`log.md:179-184`). So the probe files that
the verdict cites as evidence are missing: `ac4/{old,new}-*.tools`,
`mutants.py`, `mutants.out`, `maketest.log` and `makecheck.log`
(`verdict-1-adversarial-reviewer.md:51-57`). The reviewer kept its probes
in its scratchpad, as its brief said (`brief-reviewer.md:21-22`), and the
archive has none of them. This is the loss that the proposed row `I-83`
is about.

## 1. Task

- Goal: "Add an additive merge form for the persona lists `tools.allow`
  and `tools.deny`. Then each rule of the core library, such as
  `Bash(git * --output*)`, has one home: the `claude` persona."
  (`brief-developer.md:5-7`)
- Outcome: landed
- Commits: `a6c795a`..`3094c76` (5), landed as `3094c76` on `main` by a
  fast-forward push from `daf3111` (`log.md:132-139`: "`daf3111..3094c76
  task/2026-12-14-additive-list-merge -> main`"). The whole diff:
  `34 files changed, 1196 insertions(+), 297 deletions(-)`
  (`git diff --shortstat daf3111 3094c76`). The decision is
  [ADR 0017](../../../docs/90-decisions/0017-additive-tool-lists.md).
- Members: lead (opus, high), developer (sonnet, high), reviewer (opus,
  high), adversarial-reviewer (opus, high), process-steward (opus, high;
  no task in this run). The models are in `log.md:17-23` and in the
  `manifest.json` of the session.
- First brief: 2026-12-14 23:52 -0500, sent to the developer after the
  owner approved the plan (`log.md:55-58`)
- Landing: 2026-12-15 00:52 -0500 (`log.md:132-139`)

## 2. Measures

| Measure | Value | Source |
|---|---|---|
| Fix briefs | developer: 2 (`brief-developer-fix-1.md` "Fix round 1", `brief-developer-fix-2.md` "Fix round 2"). reviewer: 0 (`brief-reviewer-fix-1.md` "Review round 2" and `brief-reviewer-fix-2.md` "Review round 3" count in no measure). adversarial-reviewer: 0. | the brief files; design section 7.1 |
| Review rounds | reviewer: 3 of 3. Round 1 whole branch at `a6c795a`, ready to merge. Round 2 scoped to `a6c795a..cdf5711`, not ready to merge (R2-1). Round 3 scoped to `cdf5711..3094c76`, nothing blocks. | `review-reviewer.md:3-13`, `:175-188`, `:265-279` |
| Verdicts | adversarial-reviewer: 1, merge, whole task branch at `3094c76`. | `verdict-1-adversarial-reviewer.md:3-6`, `:123-125` |
| P0 findings | 0 | `findings.md` |
| P1 findings | 1 (review 1: R2-1, in round 2; verdict 0) | `findings.md:10` |
| Findings that a developer check should have found | 1: V1-1, by check 1 of the definition of done (requirements): AC3 asks that "Tests assert the message" for E6, and E9 names five layers, but the E6 test uses only the persona layer (`verdict-1-adversarial-reviewer.md:153-157`). Not counted: R1-1, because no check of the definition of done names `.claude/rules/api-consistency.md` (check 9, "Not disjoint", asks to follow the error types and tests of the package, so it is a near case); R2-1, because its wide text came from the fix brief (`brief-developer-fix-2.md:18-20`: "the fault is in the brief, not in your work"). | verdicts, reviews |
| Owner questions before the first brief | 1 round, 4 subjects: D1 to D4 (`log.md:44-51`). Also 1 approval of the plan and of the edge rules E1 to E12 (`log.md:53-55`). The lead asked for it only because the first message of the outside session told it to show the plan before the work. | `log.md` |
| Owner questions after the first brief | 3 rounds, 5 subjects: (1) R1-O1, and whether to fix R1-1 and R1-2 in the task (rule 15), `:82-86`; (2) the start of a fresh adversarial reviewer for verdict 1 (rule 5), `:118-120`; (3) V1-1 (defer or fix) and the landing, `:130-133`. | `log.md` |
| Exceptions to the limits that the user allowed | 1: no `-process` task, against lead rule 8 (owner, 2026-12-14, R33 and R34; `log.md:155-156`). No round or verdict limit was passed: 3 of 3 review rounds, 1 verdict. | `log.md` |
| Time from the first brief to the landing | 1 h 0 min: 2026-12-14 23:52 -0500 to 2026-12-15 00:52 -0500. One status time did not come from `date` (`log.md:47`, the lead's note 1), but the two times of this measure did. | `log.md:55`, `:132` |
| Tokens of each member | not measured: herdr gives no count for each member, and the archive has none. | — |

More counts from `findings.md`, for the analysis: 5 rows. P2: 3 (R1-1,
R1-2, V1-1). Owner question: 1 (R1-O1). Status: 4 verified, 1 deferred
with a backlog row (V1-1).

The owner stops of this run, from the outside session: (a) D1 to D4,
before the first brief; (b) the approval of the developer brief and of
E1 to E12; (c) the question of rule 5 to start a fresh adversarial
reviewer for verdict 1, which waited until the owner saw it in the pane,
because the outside session had stopped watching; (d) defer V1-1 and
land; (e) the question on R1-O1 and the fixes of R1-1 and R1-2
(`log.md:82-86`), which the owner also answered in the pane while the
outside session was not watching. The record cannot tell how long each stop held the work: the
log gives the time of the answer, not the time when the owner saw the
question.

## 3. Process notes

Each note as its member wrote it, with no change. The process steward is
the last one.

### lead

From `log.md:201-223`.

> - **Observation:** I wrote a status time (23:58) by guess, not from
>   `date`, so it came after a later entry (23:52).
>   **Evidence:** this `log.md`, status entries 2 and 3; `date '+%F %R %z'`
>   printed `2026-12-14 23:52 -0500` before the hand-off.
>   **Suggested change:** run `date` in the same turn as each status entry;
>   a lint of `log.md` could check that the times go up.
>   **Destination:** project.
> - **Observation:** my fix brief for R1-2 copied a live fact from a review
>   ("refuses any `--output` in an argument") without checking how wide the
>   probe was, and the fix then put a false statement in the docs (R2-1, P1).
>   **Evidence:** `brief-developer-fix-1.md`, section R1-2;
>   `review-reviewer.md` round 2, R2-1.
>   **Suggested change:** a fix brief that puts a live result in the docs
>   quotes the exact probed commands, and claims no wider class.
>   **Destination:** project.
> - **Observation:** my first draft of `brief-developer.md` had a garbled
>   line about the branch name, fixed before the hand-off.
>   **Evidence:** the branch section of `brief-developer.md` (fixed by Edit
>   before `SendMessage`).
>   **Suggested change:** read the brief once before the hand-off.
>   **Destination:** project.

### developer

First report, from `report-developer.md:219-251`.

> - **Observation:** AC5 ("goldens change only by D3") cannot be met as
>   written. **Evidence:** the goldens hold persona file hashes and the order
>   of the persona record, which change with any edit of a persona file.
>   **Suggested change:** a brief states such a criterion on the effective
>   rules, not on golden bytes. **Destination:** project.
> - **Observation:** the brief did not name the lock file, which must change
>   with the core library. **Evidence:** `.agent-team/agent-team.lock` core
>   `content_hash` in the diff. **Suggested change:** add to the brief
>   template or a repo rule: a change in `library/` needs
>   `agent-team lock`. **Destination:** project.
> - **Observation:** check 7 ("`/simplify` runs after your last edit") and the
>   lint step conflict: `make check` found 20 lint issues that needed edits
>   after `/simplify`. **Evidence:** first `make check` of this task, `make:
>   *** [Makefile:36: lint] Error 1`. **Suggested change:** run `make lint`
>   before `/simplify`, and allow lint-only fixes after it. **Destination:**
>   project.
> - **Observation:** the mutants found a weak test row, and an exact message
>   check (from `/simplify`) found a wrong expected text that a suffix check
>   hid. **Evidence:** M09 survived with remove `[Read, Read]`;
>   `TestToolListChangeShape` had a `member solo:` prefix that the error never
>   has. **Suggested change:** none; both checks worked. A test rule "compare
>   the whole error message" would have prevented the second.
>   **Destination:** project.
> - **Observation:** the shell folder went back to the main checkout after a
>   `cd` outside the working folders inside one compound command. **Evidence:**
>   the next `git rev-parse --show-toplevel` showed the main checkout; `git
>   status` there was clean. **Suggested change:** the persona says to use a
>   subshell, `(cd <folder> && ...)`, for scratch folders. **Destination:**
>   unsure.
>
> No permission prompt, refused tool or open dialog stopped the work.

Fix round 1, from `report-developer.md:357-379`.

> - **Observation:** round 1 missed the plain-list case below the core
>   personas. **Evidence:** my layer tests ran each `remove` above the core
>   files; none put a plain list under a shipped `remove`. **Suggested
>   change:** for a new build error, the definition of done asks for a case
>   from a layer below each shipped file that can raise it. **Destination:**
>   unsure.
> - **Observation:** the fix brief put the full live result in a backlog row,
>   but section 4 of the member messages page is the home of live facts.
>   **Evidence:** two `/simplify` agents reported the copy. **Suggested
>   change:** a brief names the one home of a fact and asks for links from the
>   other places. **Destination:** project.
> - **Observation:** "write the failing test first" cannot apply to a test of
>   behavior that exists. **Evidence:** all new tests passed on their first
>   run. **Suggested change:** for such a test, the brief asks for a mutant run
>   in place of a failing run. **Destination:** project.
> - **Observation:** `make lint` before `/simplify` worked: no lint edit came
>   after `/simplify` this time. **Evidence:** `make check` passed on its first
>   run after it. **Suggested change:** keep this order in each brief.
>   **Destination:** project.
>
> No permission prompt, refused tool or open dialog stopped the work.

Fix round 2, from `report-developer.md:437-452`.

> - **Observation:** the deny rule of the developer persona refused a docs
>   search whose pattern starts with `--output`. **Evidence:** the refused
>   `git grep` command in this section. **Suggested change:** a brief that asks
>   for a search for this text names the `Grep` tool. The backlog row of the
>   rule covers the rule itself. **Destination:** project.
> - **Observation:** a live fact from one probe became a claim about a wider
>   class in a finding, a brief and the docs, and I copied it without a second
>   probe. **Evidence:** R2-1; `git log --grep=--output` runs. **Suggested
>   change:** the developer persona says: before a live fact of another member
>   goes into the docs, the writer states only the probed command, or runs one
>   probe that must pass. **Destination:** core.
>
> No open dialog stopped the work. The one refused tool call is in the first
> note.

### reviewer

Round 1, from `review-reviewer.md:129-173`.

> - **Observation:** a deny rule of the reviewer persona refused a read-only
>   search command, because the search text held `--output`.
>   **Evidence:** `git grep -n -F 'Bash(git * --output*)'` was refused with
>   "Permission to use Bash with command ... has been denied." The `Grep`
>   tool ran the same search.
>   **Suggested change:** in the reviewer and developer briefs, or in
>   `fragments/codegraph.md`, say that a member uses the `Grep` tool, not
>   `git grep`, to search for text that holds `--output`. Add the live result
>   to backlog row 60.
>   **Destination:** core.
> - **Observation:** the shell folder went back to the main checkout two times
>   after a command with `cd` into the scratchpad. A later `git rev-parse`
>   in a parallel batch also ran before the `cd`.
>   **Evidence:** the tool results said "Shell cwd was reset to
>   /home/david-waltermire/git/graphyard/agent-team-dogfood". My first
>   `git rev-parse --show-toplevel`, sent in the same batch as the `cd`,
>   printed the main checkout. When I sent it alone, it printed the worktree.
>   **Suggested change:** the rule of register row `I-15` worked when I
>   followed it. Add to the persona prompt: "run commands in a scratch folder
>   in a subshell, `(cd '<folder>' && ...)`, so that the shell stays in the
>   worktree". The developer report has the same note.
>   **Destination:** unsure.
> - **Observation:** the brief asked for AC4 evidence "from each commit", but
>   the binary of `daf3111` needs the project files of `daf3111` and a lock
>   file with the old core hash. I used `git archive daf3111` into the
>   scratchpad, and a scratch project for the core team with the lock of each
>   commit.
>   **Evidence:** the scratch projects `core-old` and `core-new`, and the
>   `explain` output, in my scratchpad.
>   **Suggested change:** a brief that asks for a before and after
>   comparison names the method: `git archive <base>` into the scratchpad,
>   and a scratch project with the lock of each commit for the core team.
>   **Destination:** project.
> - **Observation:** the brief did not say whether the reviewer may run
>   `make check`. `make test` raises `.coverage-baseline.json` in the
>   worktree, which the reviewer must not change.
>   **Evidence:** CLAUDE.md, the `make test` row ("raise the baseline if
>   coverage went up. When `CI` is set, only check").
>   **Suggested change:** the reviewer brief says to run `CI=1 make test`,
>   which only checks.
>   **Destination:** project.
> - No permission prompt or open dialog stopped me. The one refused tool call
>   is in the first note.

Round 2, from `review-reviewer.md:243-263`.

> - **Observation:** a finding of my own (round 1) stated a live result wider
>   than the one probe that I ran, and two later steps copied it into the
>   docs.
>   **Evidence:** round 1, "P2 found in passing": "refuses a command that has
>   `--output` only in an argument text", from one `git grep` refusal.
>   `brief-developer-fix-1.md:60-61` and `docs/35-member-messages.md:131`
>   repeat the wide form. The probes of R2-1 show the narrower truth.
>   **Suggested change:** the reviewer persona says: a live fact in a
>   finding states the exact command that was probed, and no wider class
>   without a second probe that tests the class, for example one probe that
>   must pass and one that must be refused.
>   **Destination:** core.
> - **Observation:** the deny rule refused one more of my probe commands in
>   this round, as I expected it to.
>   **Evidence:** `git log --oneline -1 --grep='x --output'`, refused. It was
>   a deliberate probe for R2-1.
>   **Suggested change:** none.
>   **Destination:** project.
> - No permission prompt or open dialog stopped me.

Round 3, from `review-reviewer.md:311-328`.

> - **Observation:** a three-round cap with a scoped last round leaves the
>   landing check without a review of the whole branch at the final tip.
>   **Evidence:** the git workflow rule "A review whose scope is the whole
>   task branch ... must name this commit id". My round 1 names `a6c795a`,
>   and rounds 2 and 3 are scoped.
>   **Suggested change:** the lead plans the final review of the whole
>   branch by a new reviewer as a separate step after the last fix round,
>   and says so in the last scoped brief.
>   **Destination:** project.
> - **Observation:** the narrow live claim of R2-1 needed one probe that
>   must pass and one that must be refused. With both, one round fixed it.
>   **Evidence:** the probes of round 2 and the text of section 4.
>   **Suggested change:** none beyond the round 2 note.
>   **Destination:** core.
> - No permission prompt, refused tool or open dialog stopped me in this
>   round.

### adversarial-reviewer

From `verdict-1-adversarial-reviewer.md:127-158`.

> - **Observation:** I broke the `I-15` trial at the start: I sent `cd` and
>   `git rev-parse --show-toplevel` in one batch of parallel calls, and
>   `rev-parse` printed the main checkout. Later, a `cd` into the scratchpad
>   inside a compound command reset the shell to the main checkout, and the next
>   `cd` plus check needed a second check.
>   **Evidence:** first `git rev-parse --show-toplevel` printed
>   `/home/david-waltermire/git/graphyard/agent-team-dogfood`; a later one gave
>   `fatal: not a git repository` before the cwd update arrived.
>   **Suggested change:** none to the rule; it worked when followed. Note in the
>   persona that a `cd` into another folder in a compound command resets the shell
>   to the start folder.
>   **Destination:** project.
> - **Observation:** a live probe of the deny rule was refused, as expected.
>   **Evidence:** `Permission to use Bash with command git log --oneline -1 --grep='x --output' has been denied.`
>   **Suggested change:** none; this was the probe.
>   **Destination:** project.
> - **Observation:** to compare effective tools before and after (AC4), I had to
>   extract `origin/main` with `git archive` into the scratchpad and build a second
>   binary, because members do not create worktrees.
>   **Evidence:** `probes-adversarial-reviewer/ac4/`.
>   **Suggested change:** the lead puts a saved `explain` output of the base for
>   each member in the task folder when a brief has an "effective rules do not
>   change" criterion.
>   **Destination:** project.
> - **Observation:** V1-1 (P2) is a test gap that the developer checks could have
>   found: AC3 says "tests assert the message" for E6, and E9 names five layers.
>   **Evidence:** `toollists_test.go:255-286` uses only the persona layer.
>   **Suggested change:** a brief that lists layers (E9) and errors (E6) asks for
>   a test matrix of both.
>   **Destination:** project.

### process-steward

None. The process steward had no task in this run (R34). The outside
session wrote this record. Its candidates for the improve step are in
`~/git/graphyard/agent-team-dogfood-env/improve-candidates.md`, outside
git ([hand-off of 2026-12-15](../handoffs/2026-12-15.md), "Open queue",
item 1). This record does not quote them.

## 4. Analysis

1. **A live fact was stated wider than its probe.** The one P1 of the
   run, R2-1, is a docs sentence that said the deny rule
   `Bash(git * --output*)` refuses any `--output` in an argument. One
   refused `git grep` was the only probe. The reviewer wrote the wide form
   in round 1 (`review-reviewer.md:78-89`), the lead copied it into the
   fix brief (`brief-developer-fix-1.md:56-63`), and the developer copied
   it into the docs. A probe that must pass,
   `git log --oneline -1 --grep=--output`, showed the narrower truth
   (`review-reviewer.md:212-227`). Three members wrote the same note
   (lead note 2, developer Fix round 2 note 2, reviewer round 2 note 1).
   It started in the review round. Row `I-91`.
2. **Verdict 1 waited for the owner.** Lead rule 5 of the build says
   "Ask the user to start a fresh adversarial reviewer for each verdict."
   The lead asked at 00:41 and got the answer at 00:44 (`log.md:113-124`).
   The question waited until the owner saw it in the pane. The
   adversarial-reviewer member had no earlier message in the run
   (`log.md:122`), so it was already fresh. It started in the lead rule.
   Row `I-92`.
3. **Check 7 of the definition of done conflicted with lint.** The first
   `make check` found 20 lint issues after `/simplify`, so check 7 was
   "Partly" (`report-developer.md:135`), and the lead had to rule on it
   (L2, `log.md:79-81`). In Fix round 1 the brief asked for `make lint`
   before `/simplify`, and it worked (`report-developer.md:374-377`). It
   started in check 7 of `developer-done.yaml`. Row `I-93`.
4. **The folder of the shell.** Three members hit it. The reviewer and
   the adversarial reviewer each sent a `cd` and a check in one parallel
   batch at the start, against `I-15`, and each says the rule worked when
   they followed it (`review-reviewer.md:141-152`,
   `verdict-1-adversarial-reviewer.md:129-140`). The developer and both
   reviewers also saw a reset after a `cd` into a scratch folder inside a
   compound command, a case that `I-15` does not cover
   (`report-developer.md:244-249`). Row `I-94`.
5. **The deny rule `Bash(git * --output*)` refused read-only searches.**
   The reviewer (`review-reviewer.md:131-140`) and the developer
   (`report-developer.md:401-404`) were each refused a `git grep` for the
   text of the rule, and each used the `Grep` tool. The backlog row
   "Narrow the deny rule `Bash(git * --output*)` of the core personas"
   now holds the live result. No register row.
6. **The probe evidence of the verdict is lost.** See the top of this
   record. Lead rule 8 (`I-13`) worked as written: it copied the one
   Markdown probe file and checked it with `cmp`. But the rule copies
   only Markdown files, so the verdict's `ac4/`, mutant and log files were
   deleted at cleanup. This is the second run in a row with this loss.
   Row `I-83` (proposed, approved on 2026-12-14 as a trial that waits for
   the Fable review).
7. **Briefs had gaps that the members worked around.** AC5 was stated on
   golden bytes, not on the rules (developer note 1, lead ruling L1); the
   brief did not name the lock file (developer note 2); the first draft
   of the brief had a garbled line (lead note 3); the reviewer brief did
   not say how to make the "before" binary for AC4, and both reviewers
   used `git archive` (reviewer round 1 note 3, adversarial-reviewer note
   3); the first reviewer brief did not say `CI=1 make test` (reviewer
   round 1 note 4; the later briefs did). The cause is that the lead
   writes each brief from scratch. Row `I-73` (proposed) is near; no new
   row.
8. **A scoped last review round and the landing check.** The reviewer
   noted that its round 3 was scoped, so no review of the whole branch
   names the tip (`review-reviewer.md:313-321`). Lead rule 7 of the build
   already makes the verdict the tip check, and the verdict named
   `3094c76`, so the landing was correct (`log.md:133-136`). The reviewer
   does not see lead rule 7. No row.

The task itself went well against the measures: 2 fix briefs, 3 of 3
review rounds, 1 verdict with merge, 1 P1 (docs only), and 1 h from the
first brief to the landing.

### Trials: proposals for the owner

These are proposals, not decisions. The counts are in section 6.

- **Promote `I-3` (lead rules 1 to 7) to a backport, after `I-92` has
  one run.** 4 runs that count. In this run, `findings.md` had a status
  for each row, the limits held without an exception, and rule 7 held the
  landing to the verdict tip. Rule 5 changed after this run (`I-92`), so
  the backport waits for one run of the new text.
- **Split `I-9`: promote rules 9 and 10, and retire or park rules 11
  and 12.** 3 runs that count, and each used rules 9 and 10 only. Rules
  11 and 12 have 0 uses in 3 runs: they apply only after a verdict with
  tested code or after a verdict on unchanged product code, and no run
  had that. In this run the lead read rule 12 and found that it did not
  apply (`log.md:101-103`).
- **Retire or park the rules of the steward task: `I-14`, `I-17`, `I-22`,
  `I-24`, `I-28`.** R34 replaces the `-process` task, so these rules have
  no way to get a run. Each is in the build (`process-steward`
  `settings.json` and `system-prompt.md`, and lead rule 8), and each has
  0 runs. The parts of `I-7` (rule 13 for a `-process` branch), `I-25`
  (the tests of the steward) and `I-36` (in the steward persona) for the
  steward are in the same place.
- **Continue `I-4`.** 2 runs that count. Check 2 (mutants) found a weak
  test row (M09, `report-developer.md:237-243`); check 7 needed the
  change of `I-93`, which needs a run first.
- **Continue `I-15`, with `I-94`.** 1 run, and two of the four members that
  worked broke it at their start.

## 5. Proposals

The improve step of 2026-12-15 (R34) turned the notes of this run and
the candidates of the outside session into these register rows. The
owner approved them as trials on 2026-12-15. This record adds no row.

| Register ID | Change | Destination | From note | Recommendation |
|---|---|---|---|---|
| I-91 | A live fact gives the exact probed command; a wider class needs one probe that must pass and one that must be refused. | project | lead note 2; developer Fix round 2 note 2; reviewer round 2 note 1, round 3 note 2 | Trial. R2-1, the one P1 of the run. Count claims wider than the probe in the next run. |
| I-92 | The lead sends verdict 1 to an adversarial reviewer member with no message in the run; later verdicts need a restart by the user. | project | owner stop (c), from the outside session | Trial. One owner stop before verdict 1 in this run. Count owner stops before verdict 1. |
| I-93 | `make lint` before `/simplify`; lint and `/simplify` edits need only `make check`; in a fix round, `/simplify` on the fix diff only. | project | developer first report note 3, Fix round 1 note 4; lead ruling L2 | Trial. Check 7 was "Partly" in the first round and passed in Fix round 1 with the new order. Count `/simplify` runs for each round. |
| I-94 | Widen `I-15`: a command in another folder runs in a subshell, `(cd '<folder>' && ...)`. | project | developer first report note 5; reviewer round 1 note 2; adversarial-reviewer note 1 | Trial. Three members saw a reset of the shell. Count resets in the next run. |
| I-95 | Deny `Skill(simplify)` for each member except the developer. | project | candidate of the outside session | Trial. In the build, only the developer allows `Skill(simplify)` (`developer/claude/settings.json:42`), and auto mode enforces only deny rules. Keep it if no member is refused by mistake. |
| I-96 | The lead pushes the landing from the task worktree with a 10-minute timeout; the dogfood origin refuses a branch update without a tested note. | project | outside session, 2026-12-15, after this run | Trial. `e94ab9d` of the improve step reached the dogfood origin with a failing test. Not from a note of this run. |

The register holds the current text of each row.

## 6. Trial evidence

The table has each register row in `trial`, `core candidate` or
`adopted`. A row counts a run only when its rule text was in the build
and the task used it.

| Register ID | Rules or files | Used in this task | Evidence: a quote, or why not used | Backlog row and part | Runs that count |
|---|---|---|---|---|---|
| I-1 | `personas/adversarial-reviewer.yaml` | yes, verdict 1 | `verdict-1-adversarial-reviewer.md:123-125`: "**merge**"; each suspicion has a probe, for example F4 and F6 (`probes-adversarial-reviewer/cli-probes.md` items 1 to 5). | "Backport `I-1`: ...", part (1) of "Move the review rules of the first dogfood run into the core library" | 3 |
| I-2 | `personas/reviewer-rubric.yaml`, `personas/adversarial-reviewer.yaml` | yes, review rounds 1 to 3, verdict 1 | `review-reviewer.md:186-188`: "Not ready to merge. ... The fix of R1-2 adds a false statement to the docs (R2-1, P1)." | "Move the review rules of the first dogfood run into the core library", part (2) | 4 |
| I-3 | `personas/lead-trial.yaml` rules 1 to 7 | yes | `log.md:113-119`: "All rows of `findings.md` are verified; no P0 or P1 open. Review rounds of `reviewer`: 3 of 3 used." Rule 7: `log.md:133-136`, the tip check before the push. Rule 6 was not needed (no `no merge`). | none | 4 |
| I-4 | `personas/developer-done.yaml` | yes, first report | `report-developer.md:125-137`: the table "Definition of done", checks 1 to 9; check 7 "Partly". The fix rounds gave their checks in the round sections, not in the table. | none | 2 |
| I-5 | `fragments/commit-messages.md`, `personas/claude-commits.yaml` | yes | `log.md:60-61`: "the message has no trailer"; the same at `:94-95` and `:109`; `verdict-1-adversarial-reviewer.md:61` (F17). | none | 3 |
| I-7 | `personas/lead-trial.yaml` rule 13 | not used | In the build, but the task landed on a `merge` verdict, and there was no `-process` branch. | none | 1 |
| I-9 | `personas/lead-trial.yaml` rules 9 to 12 | yes, rules 9 and 10 only | Rule 9: `log.md:44-46`: "Edge cases listed; owner questions asked before the first developer brief (rule 9)." Rule 10: each fix brief has a "Same kind" search (`brief-developer-fix-1.md:28-32`, `:43-49`, `:64-65`; `brief-developer-fix-2.md:41-45`). Rule 11: no verdict gave tested code. Rule 12: `log.md:101-103`: "Rule 12 does not apply (no verdict yet), so P1 stays." | none | 3 |
| I-10 | `personas/lead-trial.yaml` rule 8, "Probe folders" | yes, first use | `log.md:179-184`: "`test -L` exit 1; `find -maxdepth 0 -type d` printed the base only; `find -mindepth 1` count 26, each path under the base." Then `-delete` and `rmdir`, exit 0. | none | 1 |
| I-11 | the "Test scaffolding" rule of `personas/reviewer-rubric.yaml` and `personas/adversarial-reviewer.yaml` | yes, review round 1 and verdict 1 | `review-reviewer.md:61-64`: "the code is correct. ... A test gap is P2 when the product code is correct." `verdict-1-adversarial-reviewer.md:99-101`: V1-1 is P2, "so no defect gets through". | "Move the review rules of the first dogfood run into the core library", part (2) | 3 |
| I-13 | `personas/lead-trial.yaml` rule 8 (the copy of the probe files, the archive check, the last copy) | yes, first use | `log.md:157-169`: the `find` of one `.md` probe file, "`cmp` exit 0 for all 13", and the two `ls -A` outputs; `:185-186`, the last copy. The rule copies only Markdown files, so the other probe files of the verdict are lost (see the top of this record). | none | 1 |
| I-14 | `personas/process-steward.yaml`: `Bash(git add:*)`, `Bash(git commit:*)` | not used | In the build (`process-steward/claude/settings.json:30-31`), but the steward had no task (R34). | none | 0 |
| I-15 | `fragments/cd-in-sequence.md`, `personas/claude-cd-in-sequence.yaml` | yes, by each member | `verdict-1-adversarial-reviewer.md:129-137`: "I broke the `I-15` trial at the start ... Suggested change: none to the rule; it worked when followed." The reviewer made the same slip once (`review-reviewer.md:141-148`). | none | 1 |
| I-16 | `personas/lead-trial.yaml` rule 14 | yes | `log.md:27`: "No task folder with this ID existed (rule 14)." | none | 1 |
| I-17 | `personas/process-steward.yaml` ("Notes of your own task") | not used | In the build, but there was no `-process` task (R34). | none | 0 |
| I-18 | `personas/lead-trial.yaml` rule 15 | yes | `log.md:82-86`: "(rule 15) ... fix R1-1 and R1-2 in this task (costs stated: two comment lines and one token test; one backlog sentence)." | none | 1 |
| I-19 | `personas/lead-trial.yaml` rule 16 and `Bash(date:*)` | yes, with one slip | `log.md:11-23`: the commit of the main checkout and the model of each member. Each status entry has a time, but `log.md:47` says "time not taken from `date`", and the lead's note 1 names the slip. The time measure was counted for the first time (section 2). | none | 1 |
| I-22 | `personas/lead-trial.yaml` rule 8 and `personas/process-steward.yaml` ("Decisions outside a brief") | not used | In the build, but there was no steward task (R34). | none | 0 |
| I-23 | `personas/lead-trial.yaml` rules 5, 8 and 17; `personas/process-steward.yaml` | yes, rules 5 and 17 | 4 round files, each with its kind in the title and the brief it builds on: `brief-developer-fix-1.md:1-3` "# Fix round 1: developer ... Builds on `brief-developer.md`", `brief-reviewer-fix-1.md:1` "# Review round 2", `brief-reviewer-fix-2.md:1` "# Review round 3", `brief-developer-fix-2.md:1` "# Fix round 2". The parts for the steward were not used. | none | 1 |
| I-24 | `personas/process-steward.yaml` ("Cutoff") | not used | In the build, but there was no `-process` task (R34). | none | 0 |
| I-25 | `personas/lead-trial.yaml` rule 13 item d and rule 19; `personas/process-steward.yaml` ("Tests before a commit") | yes, rule 19 only | `log.md:35`: "`make tools` passed in it (rule 19)." Rule 13 item d and the steward part were not used (no light check, no steward task). | none | 1 |
| I-26 | `personas/lead-trial.yaml` rule 18 | not used | In the build, but the lead offered the user no options for a task file name, a docs page or an ADR. The brief set the ADR number as "next free number" (`brief-developer.md:114`). | none | 0 |
| I-27 | `personas/lead-trial.yaml` rule 17 | yes | Each hand-off in `log.md` names the start tip, for example `:56-58`: "Sent `brief-developer.md` to `default-developer-ceeda9` ... Start tip `daf311132ecf74bf453847b80fd7dc836518e738`." The same at `:68`, `:89`, `:99`, `:105`, `:112` and `:124`. | none | 1 |
| I-28 | `personas/process-steward.yaml`, the paragraph of `I-17` | not used | In the build, but there was no `-process` task (R34). | none | 0 |
| I-36 | `fragments/task-file-kinds.md` and the table of design section 7.1 | not used | In the build (`developer/claude/system-prompt.md:385`), but no change of this task widened or narrowed a task file kind. | none | 0 |
| I-42 | `docs/80-development/50-process-feedback.md` section 5 | not in the build | A design page, not a prompt or a setting. | none | 0 |
| I-75 | backlog row "A reviewer reads its brief, the diff and the design pages first" | not in the build | A backlog row. The reviewer brief named `report-developer.md` before the review, as "claims to check" (`brief-reviewer.md:37-40`). | "A reviewer reads its brief, the diff and the design pages first" | 0 |
| I-87 | backlog row "A live-probe harness" | not in the build | A backlog row. The members probed the deny rule in their own sessions (R2-1). | "A live-probe harness" | 0 |
| I-88 | backlog row "The orchestrator reads back the summary tab" | not in the build | A backlog row. No evidence in the archive of a dialog answer. | "The orchestrator reads back the summary tab" | 0 |
| I-91 | `fragments/live-facts.md`, `personas/claude-live-facts.yaml` | not in the build | The improve step after this run added it (`e94ab9d`). | none | 0 |
| I-92 | `personas/lead-trial.yaml` rules 5 and 6 | not in the build | The improve step after this run added it (`e94ab9d`). Lead rule 5 of the build still asks the user (`log.md:118-119`). | none | 0 |
| I-93 | `personas/developer-done.yaml` check 7 | not in the build | The improve step after this run added it (`e94ab9d`). Check 7 of the build: "`/simplify` runs after your last edit". | none | 0 |
| I-94 | `fragments/cd-in-sequence.md` | not in the build | The improve step after this run added it (`e94ab9d`). | none | 0 |
| I-95 | `personas/claude-auto.yaml`, `personas/developer-done.yaml` | not in the build | The improve step after this run added it (`e94ab9d`). No member of the build denies `Skill(simplify)`. | none | 0 |
| I-96 | `personas/lead-trial.yaml` rule 20; the hooks of the dogfood environment | not in the build | Added after this run (`76e6368`). The lead rules of the build stop at rule 19. | none | 0 |

For each row with at least two runs that count:

- I-1: backport, as decided on 2026-12-13 (after `I-10` is decided;
  `I-10` has its first run here). This run adds a third run: a
  fresh verdict with a probe for each suspicion, and `merge` with one P2.
- I-2: backport together with `I-11`, as decided on 2026-12-14. This run
  adds a fourth run: the review rounds found the one P1 (R2-1).
- I-3: continue the trial until `I-92` has a run, then backport. Measures:
  4 runs; in this run 3 of 3 review rounds, 1 verdict, no exception, and
  rule 7 held the landing to the verdict tip.
- I-4: continue the trial, because check 7 changes with `I-93`. Measures:
  2 runs; check 2 found a weak test row (M09), and V1-1 passed check 1.
- I-5: adopted; no change. 3 runs with no attribution line.
- I-9: backport rules 9 and 10, and retire or park rules 11 and 12.
  Measures: 3 runs, rules 9 and 10 used in each, rules 11 and 12 in none.
- I-11: backport together with `I-2`, as decided on 2026-12-14. This run
  adds a third run: R1-1 and V1-1, both test gaps ranked P2 with the
  product code correct.

## 7. Decisions

Added after the decisions of the user.

The owner decided the improve step of this run on 2026-12-15. No
decision on the proposals of sections 4 and 6 yet.

| Item | Decision | Date | Action |
|---|---|---|---|
| I-91 | approved, trial | 2026-12-15 | `fragments/live-facts.md`, `personas/claude-live-facts.yaml` (`e94ab9d`) |
| I-92 | approved, trial | 2026-12-15 | `personas/lead-trial.yaml` rules 5 and 6 (`e94ab9d`) |
| I-93 | approved, trial | 2026-12-15 | `personas/developer-done.yaml` check 7 (`e94ab9d`) |
| I-94 | approved, trial | 2026-12-15 | `fragments/cd-in-sequence.md` (`e94ab9d`) |
| I-95 | approved, trial | 2026-12-15 | `personas/claude-auto.yaml`, `personas/developer-done.yaml` (`e94ab9d`) |
| I-96 | approved, trial | 2026-12-15 | `personas/lead-trial.yaml` rule 20 (`76e6368`); the hooks of the dogfood environment, outside git |
