# Run record: 2026-12-15-general-core

- Date: 2026-12-15 (landed, `log.md:243-250`)
- Steward task: none (R34 improve step)
- Archive: `{{team.work_dir}}/archive/2026-12-15-general-core/`

The session outside the team wrote this record at the improve step after
the third dogfood run, not the process steward. The steward was in the
build, but it got no brief (R34 of
[the orchestration requirements](../../../docs/80-development/plans/2026-12-13-orchestration-requirements.md)).
The [hand-off of this run](../handoffs/2026-12-15-general-core.md) lists
what this step does (queue item 1).

The team ran on the build of `main` at `e7f4499`, with no local patches
(`log.md:9-11`). The team used the project personas of that commit. A trial
is "in the build" in this record when its rule text is in `.agent-team/` at
`e7f4499`. Each row in `trial` that names a file of `.agent-team/` was in
the build, `I-98` included. This build is the first with the core versions
of `I-1`, `I-2` and `I-11` ([ADR 0018](../../../docs/90-decisions/0018-review-rules-in-core.md)).
Section 4.3 checks that they work
([process feedback design](../../../docs/80-development/50-process-feedback.md),
section 8.2 step 7).

The archive is complete. It has the 23 Markdown files at the top of the
task folder and the 31 files of `probes-adversarial-reviewer/` (`cmp`:
"compared=31 differ=0", `log.md:254-277`). This record cites the probe
files and does not quote them.

## 1. Task

- Goal: generality as a principle of the core library, part 1 of the docs
  run (`log.md:5-7`, `:26`; D1). The task added goal 5 of the overview,
  [ADR 0019](../../../docs/90-decisions/0019-general-core.md) (it amends
  ADR 0018), section 7.8 "General core" of the configuration generator
  design, the generality step and the record of a partial backport in
  section 8.2 of the process feedback design, a rank in the review rubric,
  the "General core" check of the design quality standard, and
  `TestCoreLibraryIsGeneral` with a deny list and an allow list.
- Outcome: landed
- Commits: `2848b74`..`efcf682` (11), landed as `efcf682` on `main` by a
  fast-forward push from `e7f4499` from the task worktree
  (`log.md:243-250`: "`e7f4499..efcf682  HEAD -> main`"). The whole diff:
  `23 files changed, 679 insertions(+), 111 deletions(-)`
  (`git diff --shortstat e7f4499 efcf682`). The status line of `log.md:288`
  says "10 commits"; `git log --oneline e7f4499..efcf682` lists 11.
- Members: lead (opus, high), developer (sonnet, high), reviewer (opus,
  high), adversarial-reviewer (opus, high), process-steward (opus, high;
  no task in this run). The models are in `log.md:19-22`.
- First brief: 2026-12-15 14:05 -0500, sent to the developer
  (`log.md:83-84`)
- Landing: 2026-12-15 15:51 -0500 (`log.md:243`)

## 2. Measures

| Measure | Value | Source |
|---|---|---|
| Fix briefs | developer: 7 (`brief-developer-fix-1.md` to `brief-developer-fix-7.md`, each titled "Fix round" and its number). reviewer: 0 (`brief-reviewer-fix-1.md` to `-fix-4.md` are "Review round 2" to "Review round 5"). adversarial-reviewer: 0 (`brief-adversarial-reviewer-fix-1.md` and `-fix-2.md` are verdicts 2 and 3). | the brief files; design section 7.1 |
| Review rounds | reviewer: 5, with a limit of 3. Round 1 whole branch at `f41d961`, "not ready"; rounds 2 to 5 scoped, at `cd07160` ("not ready": R1-4 open), `6d64060`, `cdcac3c` and `6160eb5` (each "ready"). Rounds 4 and 5 by owner exception (D11, D19). | `review-reviewer.md:14`, `:272`, `:432`, `:534`, `:693`; `log.md:93-99`, `:106-111`, `:118-124`, `:145-153`, `:201-206` |
| Verdicts | adversarial-reviewer: 3, with a limit of 2. Verdict 1 `no merge` at `6d64060`; verdict 2 `no merge` at `c69f37e`; verdict 3 `merge` at `6160eb5`. Each on the whole branch. Verdict 3 by owner exception (D19). | `verdict-1-adversarial-reviewer.md`, `verdict-2-…`, `verdict-3-…`; `log.md:125-136`, `:180-192`, `:212-220` |
| P0 findings | 0 | `findings.md` |
| P1 findings | 6 (review 4: R1-1, R1-2, R1-3, R1-4; verdicts 2: V1-P1-1, V2-P1-1) | `findings.md` |
| Findings that a developer check should have found | 4: R1-2 (check 5, docs agree: the search list had `projectText` but not the test that ADR 0018 names; developer Fix round 1 note 3, reviewer round 1 note 3); R1-3 (check 5: the status table of the same page, `50-process-feedback.md:503`); R1-4 in round 2 (check 6, same kind: a search that matches one line at a time; developer Fix round 2 note 1); V2-P1-1 (check 9, design quality "One home"; verdict 2 note 1). Also the P2 V3-P2-1 (check 2: a negative case that is a form of the denied term; verdict 3 note 1). Not counted: R1-1 and V1-P1-1. They came from the first brief: A5 set a rank with no precedence, and the Limits forbade `.agent-team/` (lead notes 3 and 7, verdict 1 note 1). | verdicts, reviews |
| Owner questions before the first brief | 1 question set (D1 to D4), with the split of the docs run | `log.md:24-48` |
| Owner questions after the first brief | 7 stops: (1) review round 1: Q1, Q2, the two P2 (D5 to D7), `:95-98`; (2) verdict 1: the systematic fix, two P2 and the round limit (D8 to D11), `:125-136`; (3) review round 4: R4-1 and Q3 (D12, D13), `:145-151`; (4) the restart for verdict 2, with D14, `:164-172`; (5) verdict 2: the systematic fix, a P2, V2-Q1 and the limits (D15 to D19), `:180-190`; (6) the restart for verdict 3, `:205-211`; (7) verdict 3: the P2 and the landing (D20), `:212-220` | `log.md` |
| Exceptions to the limits that the user allowed | 3: review round 4 (D11), review round 5 and verdict 3 (both D19). D15 is not an exception: in `log.md`, it applies the fix text of verdict 2 (the hand-off is corrected at this improve step). | `log.md:134-135`, `:189-190` |
| Time from the first brief to the landing | 1 h 46 min: 2026-12-15 14:05 -0500 to 15:51 -0500. | `log.md:83`, `:243` |

More counts from `findings.md`, for the analysis: 15 rows. P1: 6, each
verified. P2: 7 (R1-5, R1-6, V1-P2-1, V1-P2-2, R4-1, V2-P2-1, V3-P2-1): 4
verified, 3 deferred with a backlog row (V1-P2-1, D9; R4-1, D13; V3-P2-1,
D20). Owner questions: 4 (Q1 and Q2 in row R1-1, R4-Q3, V2-Q1), each
answered before the landing. The archived `findings.md` still shows
V3-P2-1 as "open (owner: fix or defer)"; D20 deferred it and the landing
gate counts it as deferred (`log.md:238-242`). The log has 20 owner
decisions, D1 to D20, and 7 lead rulings, L1 to L7.

The owner stops of this run, from the outside session: the outside
session relayed 6 dialogs of the lead to the owner, one of them with a
typed answer (D2). It restarted the adversarial reviewer twice, for
verdicts 2 and 3 (fresh context, same session name; `log.md:166-167`,
`:207-208`). No reply was refused for a `uds:` sender address: each member
replied by session name, and the lead noted one reply that came as
`uds:` with the session in its from-name (`log.md:90`). After the landing,
the outside session pushed `main` to GitHub from a clean worktree, because
the pages check of `TestDocsConsistency` reads git-ignored files in the
main checkout ([hand-off](../handoffs/2026-12-15-general-core.md), "Found
and not fixed").

### Tokens

The token measure of each member (P17 of
`docs/10-research/20-orchestrator-facts.md`). herdr gives no count for each
member, and probe P17 has not run.

| Member | Model and effort | Input | Output | Cache read | Cache write | Source |
|---|---|---|---|---|---|---|
| lead | opus, high | — | — | — | — | not measured: P17 open |
| developer | sonnet, high | — | — | — | — | not measured: P17 open |
| reviewer | opus, high | — | — | — | — | not measured: P17 open |
| adversarial-reviewer | opus, high | — | — | — | — | not measured: P17 open |
| process-steward | opus, high | — | — | — | — | not measured: P17 open (no task) |

The developer wrote one count: `/simplify` with three agents "cost about
175k subagent tokens for a diff of about 570 lines" (first report note 4).

## 3. Process notes

Each note as its member wrote it, with no change. The process steward is
the last one.

### lead

From `log.md:295-383`.

> - **Observation:** I sent a `cd` and the commands that needed it in one
>   parallel batch two times (the env folder read, and the check of the new
>   worktree). The commands ran in the old folder; `git rev-parse
>   --show-toplevel` printed the main checkout. I also sent one `cd` inside a
>   compound command, which moved the shell to the work folder.
>   **Evidence:** the batch with `cd '<worktree>'` and `git rev-parse
>   --show-toplevel` printed `/home/david-waltermire/git/graphyard/agent-team-dogfood`;
>   a rerun alone printed the worktree path.
>   **Suggested change:** the lead prompt already has `I-15` and `I-94`; the
>   slip is mine. A tool rule that refuses `cd` in a parallel batch would
>   stop it.
>   **Destination:** project.
> - **Observation:** the queue named "the docs follow-up of the
>   split-development decisions" in three hand-offs, but no backlog row,
>   docs page or ADR defined it. It cost one owner question.
>   **Evidence:** `grep -rIl -i "split.development"` over the repositories
>   found the term only in the three hand-offs and `docs/40-orchestrator.md:721`.
>   **Suggested change:** a hand-off queue item that has no backlog row
>   names its source (decision IDs and file).
>   **Destination:** project.
> - **Observation:** my first brief caused R1-1 and R1-2. Criterion A5 set a
>   rank with no word on how it relates to the rubric's existing P2 rule for
>   old violations. The Dependents list did not name
>   `TestCorePromptsNeedNothingOfOthers`, the test that ADR 0018 names as the
>   narrow check that ADR 0019 follows up.
>   **Evidence:** `brief-developer.md`, A5 and "Dependents";
>   `docs/90-decisions/0018-review-rules-in-core.md:145-148`;
>   `review-reviewer.md` process notes 3 and 4.
>   **Suggested change:** a brief that amends an ADR lists in Dependents each
>   test and check that the ADR names; a brief that adds a rank to the
>   rubric asks how it relates to the existing rank rules.
>   **Destination:** core (the templates task, field "Dependents").
> - **Observation:** I wrote a scratch script with a heredoc in a Bash
>   command, against the file-write trial (`I-77`). I did not use the
>   script; I wrote the file with `Write`.
>   **Evidence:** the Bash call that wrote
>   `/tmp/claude-1000/s/917189160662/scratchpad/fr1.py` and printed `skip`.
>   **Suggested change:** none new; `I-77` covers it. The developer asks the
>   same question (report, first round, note 3): whether scratch files are
>   in scope.
>   **Destination:** project.
> - **Observation:** R1-4 took two fix rounds. Fix brief 1 said "search for
>   each other sentence" but gave no search command, and the developer's
>   search for "project layer" missed four hits that the reviewer's `grep`
>   found.
>   **Evidence:** `brief-developer-fix-1.md`, R1-4; `review-reviewer.md`
>   round 2, R1-4 and process note 1.
>   **Suggested change:** a fix brief for a "same kind" finding gives the
>   exact search command, and the report quotes its output before and after
>   (done in `brief-developer-fix-2.md`).
>   **Destination:** core (fix brief template).
> - **Observation:** I ran one more no-op Bash call with `cd ... &&`, which
>   moved my shell to the task folder (`I-94`). I moved it back with a plain
>   `cd` of its own.
>   **Evidence:** the environment notice after the call that printed `noop`.
>   **Suggested change:** none new.
>   **Destination:** project.
> - **Observation:** my first brief caused V1-P1-1 too. Its Dependents list
>   named only docs, personas and goldens of the rubric. Its limits
>   forbade all of `.agent-team/`, where two copies of the backport rule
>   live. Three P1 findings (R1-3, R1-4, V1-P1-1) were stale copies of a
>   rule that the branch changed.
>   **Evidence:** `brief-developer.md`, "Dependents" and "Limits";
>   `verdict-1-adversarial-reviewer.md`, V1-P1-1 and process note 1.
>   **Suggested change:** for each rule that a design page changes, the
>   lead runs a line-joined search over the whole repository, the project
>   layer included, before the first brief, and lists each hit in
>   Dependents. A limit that excludes a folder names the files that may
>   still change.
>   **Destination:** core (the templates task, field "Dependents").
> - **Observation:** criterion A5 of my first brief asked for "a rule" in the
>   rubric and did not say "rank only; the standard has its home in
>   design-quality.md". The developer wrote the standard into the rubric,
>   and four review rounds and verdict 1 did not see the duplicate
>   (V2-P1-1).
>   **Evidence:** `brief-developer.md` A5; `verdict-2-adversarial-reviewer.md`
>   V2-P1-1 and process note 1.
>   **Suggested change:** a criterion that adds a rule to one of two
>   related fragments names the home of each part (rank, standard,
>   evidence). The owner queued a shared-phrase test (D16).
>   **Destination:** core.
> - **Observation:** the core versions of the review rules (ADR 0018) load
>   for the lead: the gate "no open P0 or P1" and the open P2 and owner
>   question steps are in the lead prompt, next to the project trial rules.
>   No conflict seen at the start.
>   **Evidence:** the lead system prompt of this session, steps 3 and 4 and
>   trial rules 1 to 7.
>   **Suggested change:** none yet; the run record checks it at the end.
>   **Destination:** project.

### developer

First report, `report-developer.md:470-476`.

> 1. **Observation:** The brief says "Do not change `.agent-team/`" and also asks for a passing `agent-team validate`, which needs a new `.agent-team/agent-team.lock` after any `library/` change. **Evidence:** brief "Limits"; `agent-team explain` output `agent-team: core changed (0.1.0 → 0.1.0); run agent-team lock to accept`. **Suggested change:** the brief template names the lock file as allowed under "Limits" for a task that touches `library/`. **Destination:** project.
> 2. **Observation:** The shell started in the main checkout, and a later `cd` into a scratch folder reset it there again (the harness printed "Shell cwd was reset to .../agent-team-dogfood"). **Evidence:** the last tool result before this report. **Suggested change:** none; `I-94` already names this. **Destination:** core.
> 3. **Observation:** I used `sed -i` and a heredoc on scratchpad scripts (`fix1.py` edit, `sed -i` on scratch output) although the file-write trial says to use Write or Edit. **Evidence:** my commands in this session. **Suggested change:** the rule could say whether scratch files are in scope. **Destination:** project.
> 4. **Observation:** `/simplify` ran as three agents (the skill says four) and cost about 175k subagent tokens for a diff of about 570 lines; most findings repeated the brief's own requirements (fixed counts, an allow list). **Evidence:** the subagent usage notices. **Suggested change:** hand `/simplify` agents the brief's criteria so they do not report required items. **Destination:** project.
> 5. **Observation:** `make lint` found `gocognit` and `goconst` issues only after the tests were written; the tests had a 26-point function. **Evidence:** `make lint` output, `generalcore_test.go:80`. **Suggested change:** run `make lint` on the first test draft. **Destination:** project.
> 6. **Observation:** The first draft of my own negative test text held a deny term ("make tools"), so the first run failed for the wrong reason. **Evidence:** `general text: problems = ["b.md names \"make tools\" ..."]`. **Suggested change:** none; the mutants then showed the right failures. **Destination:** project.
> 7. Permission prompts, refused tools and dialogs: none.

Fix round 1, `report-developer.md:462-466`.

> 1. **Observation:** the first mutant run left two survivors (N3, N5): a loop that I wrote with `\s+` terms had one wrapped-line case for one term only. **Evidence:** `mutants3.out`, "N3 ... MUTANT SURVIVED". **Suggested change:** the brief for a regex deny list asks for a wrapped-line example for each phrase term. **Destination:** project.
> 2. **Observation:** the old test read each prompt after `words()` removed line breaks. A move of its phrases into a raw file scan would have lost every phrase that a line break splits, with no failure. **Evidence:** `reviewrules_test.go` (`words(personaPrompt(...))`). **Suggested change:** the "Dependents" check of a move of a test names how the input is normalized. **Destination:** core.
> 3. **Observation:** the report of the round 1 review, finding R1-2, named the second list that my first search list did not have; see the note of the reviewer. My search used `projectText` and did not look at the test that ADR 0018 names. **Evidence:** `review-reviewer.md` R1-2. **Suggested change:** when a change amends an ADR, search for each test that the ADR names. **Destination:** project.
> 4. **Observation:** a script (`fr1b.py`) with a multi-line old string failed on a tab count, and it stopped before its other edits. **Evidence:** `0 of '\t\t\tscan, err := ...'`. **Suggested change:** none; the script fails on a missing old text, as the file-write rule asks. **Destination:** project.
> 5. Permission prompts, refused tools and dialogs: none.

Fix round 2, `report-developer.md:229-231`.

> 1. **Observation:** the search command of the brief matches one line at a time, so a sentence that wraps (`stays in its` + `project layer`) is not found. In round 1 my own search missed the same four sentences for this reason. **Evidence:** the hits in the before output do not list `docs/90-decisions/0019-general-core.md:16`. **Suggested change:** give a same-kind search as `rg -U` with `\s+` between the words. **Destination:** project.
> 2. **Observation:** I wrote the section of this round with a shell heredoc and a Python script, which the file-write rule forbids. **Evidence:** the command that appended "## Fix round 2". **Suggested change:** none; I should have used `Edit`. **Destination:** project.
> 3. Permission prompts, refused tools and dialogs: none.

Fix round 3, `report-developer.md:319-321`.

> 1. **Observation:** the brief's two searches found the two project-layer texts, and also the "Status values" mention in `docs/40-orchestrator.md`, which the verdict did not list. **Evidence:** `rg` for "Status values" over `docs .agent-team .claude` found `docs/40-orchestrator.md:748`. **Suggested change:** a Dependents search for the name of a table that a change removes, not only for its words. **Destination:** project.
> 2. **Observation:** `sed -i` in a Bash command on scratch output files again (not a file of the repository). **Evidence:** the command that normalized the `explain` outputs. **Suggested change:** the rule could say that scratch outputs are out of scope. **Destination:** project.
> 3. Permission prompts, refused tools and dialogs: none.

Fix round 4, `report-developer.md:345-347`.

> 1. **Observation:** a flaky test (`text file busy`, the known race of executing a file that was just written) failed `make check` on a docs-only change. **Evidence:** `session_test.go:725` in the first run; `-count=5` passes. **Suggested change:** the test writes the launch script and runs it in one process; it needs a fix or a retry (a backlog row, not this task). **Destination:** project.
> 2. **Observation:** I chained check and commit with `;`, so a failed check did not stop the commit. **Evidence:** `make check rc=2` followed by the commit. **Suggested change:** none to the rules; use `&&`. **Destination:** project.
> 3. Permission prompts, refused tools and dialogs: none.

Fix round 5, `report-developer.md:366`.

> 1. None. No permission prompt, refused tool or dialog.

Fix round 6, `report-developer.md:432-434`.

> 1. **Observation:** I ran the scratch probes with a plain `cd` in a compound command; the shell cwd was reset to the main checkout afterwards. **Evidence:** "Shell cwd was reset to /home/david-waltermire/git/graphyard/agent-team-dogfood" after the probe loop. **Suggested change:** none to the rule (`I-94`); use `(cd ... && ...)`. **Destination:** project.
> 2. **Observation:** the brief asked for `/simplify` with four agents for a test diff of 40 lines, and the skill text asks for four agents in parallel, while the earlier rounds used one agent. **Evidence:** the skill call of this round. **Suggested change:** the brief could say "inline" or "one agent" for a small diff. **Destination:** project.
> 3. Permission prompts, refused tools and dialogs: none.

Fix round 7, `report-developer.md:456`.

> 1. None. No permission prompt, refused tool or dialog.

### reviewer

Round 1, `review-reviewer.md:231-258`.

> 1. **Observation:** a plain `cd` into the scratch copy, joined with
>    `&&` to a test command, reset the shell to the main checkout after the
>    command. Later commands used subshells. **Evidence:** the tool result
>    "Shell cwd was reset to /home/david-waltermire/git/graphyard/agent-team-dogfood"
>    after `cd /tmp/claude-1000/s/208388365587/scratchpad/copy && go test ...`.
>    **Suggested change:** none new; `I-94` already says to use a subshell.
>    I broke it once. **Destination:** project.
> 2. **Observation:** I ran `git -C '<worktree>' archive ...` once to make the
>    second copy. The git workflow says git with `-C` asks the user for each
>    command. It ran with no prompt. **Evidence:** the command
>    `git -C '.../worktrees/agent-team-dogfood' archive task/2026-12-15-general-core | tar -x -C .../copy2`
>    ran and printed the file. **Suggested change:** a live check of which
>    git forms prompt in auto mode, so the rule states a fact (`I-91`).
>    **Destination:** project.
> 3. **Observation:** the developer's checks did not find R1-2. Its search
>    list (`report-developer.md:96`) had `projectText` but not the test that
>    ADR 0018 names as the narrow check. The brief's "Dependents" did not
>    name that test. **Evidence:** `docs/90-decisions/0018-review-rules-in-core.md:147`
>    names `TestCorePromptsNeedNothingOfOthers`. **Suggested change:** when a
>    brief amends an ADR, its Dependents list names each test that the ADR
>    names. **Destination:** project.
> 4. **Observation:** criterion A5 set a flat P1 with no word on pre-existing
>    statements, and the rubric already had a P2 rule for them. The brief did
>    not ask the developer to state precedence. **Evidence:** brief A5,
>    `library/fragments/review-rubric.md:26-27`. **Suggested change:** a
>    brief that adds a rank to the rubric asks for its precedence against
>    the existing rank rules. **Destination:** core.
> 5. Permission prompts, refused tools and dialogs: none.

Round 2, `review-reviewer.md:407-420`.

> 1. **Observation:** the fix brief asked each fix to cover "every case of
>    the same kind". The developer's search for R1-4 used "project layer" and
>    reported one hit. The same search on the tip prints four lines.
>    **Evidence:** `report-developer.md`, Fix round 1, row R1-4; my `grep`
>    command in R1-4 above. **Suggested change:** the report gives the exact
>    search command and its output for each "same kind" search, as `I-91`
>    asks for live facts. **Destination:** project.
> 2. **Observation:** round 1 named step 5 and 7.8 only. It did not list the
>    ADR, the overview and the fragment as more cases of the same sentence.
>    A full list in the finding would have saved this round. **Evidence:**
>    R1-4 of round 1 ("Fix: in step 5 (and in the same sentence of 7.8)").
>    **Suggested change:** a reviewer runs the "same kind" search itself and
>    lists each hit in the finding. **Destination:** core.
> 3. Permission prompts, refused tools and dialogs: none.

Round 3, `review-reviewer.md:511-519`.

> 1. **Observation:** in round 2, my `grep` for R1-4 found the four open
>    sentences only because each line held enough of the phrase. A line
>    break could have hidden one more, as the developer's note says. This
>    round used a search that joins lines, with a control run on the old
>    tip. **Evidence:** `r3search-cd07160.txt` finds the four lines.
>    **Suggested change:** a "same kind" search over prose joins lines, or
>    matches `\s+` between words with a multiline tool, and runs one control
>    on a tip where the case is known. **Destination:** core.
> 2. Permission prompts, refused tools and dialogs: none.

Round 4, `review-reviewer.md:659-676`.

> 1. **Observation:** I sent `cd '<worktree>'` and `git rev-parse
>    --show-toplevel` in one batch of parallel tool calls. The check ran in
>    the task folder and failed with
>    `fatal: not a git repository (or any of the parent directories): .git`.
>    The `git` commands in the same batch ran in the worktree only because
>    the `cd` finished first. **Evidence:** the tool results of the batch.
>    **Suggested change:** none to the rule (`I-15` states it). This is
>    another case for a hook that refuses a batch with a plain `cd`, as
>    verdict 1 note 2 also asks. **Destination:** project.
> 2. **Observation:** the fix brief told the developer to run the two
>    searches of the brief. Those searches did not look for restatements of
>    steps 1 to 4 ("two runs that count", "Backport `I-<number>`"), so R4-1
>    came up only in my wider search. **Evidence:** the two `rg` commands of
>    `brief-developer-fix-3.md`, and `<scratch>/r4search.txt`.
>    **Suggested change:** a one-home search takes one pattern for each step
>    of the home section, not only the words of the finding.
>    **Destination:** project.
> 3. Permission prompts, refused tools and dialogs: none.

Round 5, `review-reviewer.md:838-852`.

> 1. **Observation:** I ran a command with a plain
>    `cd <scratch> && python3 - <<EOF` (a heredoc on stdin, not a file). It
>    reset the shell to the main checkout. Later commands used subshells
>    again. **Evidence:** the tool result "Shell cwd was reset to
>    /home/david-waltermire/git/graphyard/agent-team-dogfood". **Suggested
>    change:** none new; `I-94` states it. This is my second break of it
>    in this task (round 1 note 1). **Destination:** project.
> 2. **Observation:** a shared-phrase search (8 words, with line breaks
>    joined) found the V2-P1-1 kind of duplicate in one command, and shows
>    how much each pair shares. The D16 test can start from this script.
>    **Evidence:** `<scratch>/r5shared.py`, outputs `r5shared-tip.txt` and
>    `r5shared-cdcac3c.txt`. **Suggested change:** name this script in the
>    D16 backlog row as the first draft of the test. **Destination:**
>    project.
> 3. Permission prompts, refused tools and dialogs: none.

### adversarial-reviewer

Verdict 1, `verdict-1-adversarial-reviewer.md:198-233`.

> - **Observation:** V1-P1-1 comes from the brief. Its Dependents list named
>   the docs, personas and goldens of the rubric, but not the project-layer
>   texts that state the backport rule, and its Limits forbade
>   `.agent-team/`. The developer could not fix it, and the review round had
>   no prompt to look there.
>   **Evidence:** `brief-developer.md:134-149`; `improvements.md:16`;
>   `process-steward.yaml:103-105`.
>   **Suggested change:** the lead runs the Dependents search over the
>   project layer too, for each rule that a design page changes, and a Limit
>   that excludes a folder names the files that may still change.
>   **Destination:** project (and the core Dependents field of the templates
>   task).
> - **Observation:** I sent a `cd` and a `grep` in one batch of parallel
>   tool calls. The `grep` ran in the main checkout and showed the base
>   version of a page.
>   **Evidence:** the batch printed `docs/20-config-generator.md:625:## 8. Merge rules`;
>   in the worktree, line 625 is `### 7.8 General core`.
>   **Suggested change:** none to the rule (trial row `I-15` states it); this
>   is evidence that the rule is needed. A hook that refuses a batch with a
>   plain `cd` would make it hold.
>   **Destination:** project.
> - **Observation:** `make mdlint` outside a git repository lints one file and
>   passes.
>   **Evidence:** in a `git archive` copy, `make-static.out` shows
>   `Linting: 1 file`, `Summary: 0 issues in 0 files`, exit 0. After
>   `git init` and a commit, `Linting: 90 files`.
>   **Suggested change:** make the target fail when `git ls-files` lists no
>   Markdown file, or when it runs outside a work tree.
>   **Destination:** project.
> - **Observation:** no permission prompt, refused tool or open dialog
>   stopped this verdict. The rule to run probes in a copy cost a `git init`
>   and a copy of `bin/` and `node_modules/` to run `make` there.
>   **Evidence:** `make-static.out`, `make-mdlint.out`.
>   **Suggested change:** a documented probe recipe ("archive, copy tools,
>   git init") in the adversarial reviewer guidance of this project.
>   **Destination:** project.

Verdict 2, `verdict-2-adversarial-reviewer.md:194-222`.

> - **Observation:** V2-P1-1 (duplicate rule text in two core fragments) passed
>   the developer checks and earlier review rounds. The new test checks the
>   content of the core, not the agreement between fragments.
>   **Evidence:** `library/fragments/review-rubric.md:31-36`,
>   `library/fragments/design-quality.md:30-37`.
>   **Suggested change:** the brief criterion for a rubric rule (A5) should say
>   "rank only; the standard is in `design-quality.md`", so the developer does
>   not restate the standard. The developer `/simplify` and the review rounds
>   are the earlier steps that should have found it.
>   **Destination:** project.
> - **Observation:** I broke trial rule `I-94` one time: I sent
>   `cd <scratch copy> && ls && (go run ...)`. The shell reset to the start
>   folder, and nothing ran in a wrong folder.
>   **Evidence:** the tool result "Shell cwd was reset to
>   /home/david-waltermire/git/graphyard/agent-team-dogfood".
>   **Suggested change:** none for the rule. The subshell form of `I-94` worked
>   in each later command.
>   **Destination:** project.
> - **Observation:** a full `make test` in a `git archive` copy fails two tool
>   tests because `bin/deadcode` is missing with `CI` set. To run the checks
>   without changing `.coverage-baseline.json`, I ran `CI=1 make ...` in the
>   worktree.
>   **Evidence:** `verdict-2/make-test-ci.out`: "binary missing in CI: stat
>   ../../bin/deadcode".
>   **Suggested change:** the adversarial reviewer persona could name `CI=1 make
>   check` in the worktree as the safe form of the checks for a reviewer that
>   must not change tracked files.
>   **Destination:** project.
> - No permission prompt, refused tool or open dialog stopped me.

Verdict 3, `verdict-3-adversarial-reviewer.md:160-178`.

> - **Observation:** P2-1 is a test case that was chosen to prove the word
>   boundary, and the case itself is a form of the denied convention. It
>   came with the owner's wider deny list in the last fix round.
>   **Evidence:** `generalcore_test.go:207`; commit `6160eb5` message: "each
>   with an example and a general text". **Suggested change:** the developer
>   checks, for each negative ("general") case of a deny term, that the text
>   is not a form of the same convention (plural, hyphen, singular).
>   **Destination:** project. Earlier step that should have found it: the
>   developer checks.
> - **Observation:** `make test` writes `.coverage-baseline.json` unless `CI`
>   is set, so the adversarial reviewer cannot run the repository's main check
>   in the worktree without changing a tracked file. I built a scratch copy
>   and ran the parts by hand. **Evidence:** `Makefile:96-98`
>   (`$(if $(CI),,-write)`). **Suggested change:** the adversarial reviewer
>   brief names `CI=1 make check` as the check to run in the worktree, or
>   says to run it in a scratch copy. **Destination:** project.
> - **Observation:** no permission prompt, refused tool or open dialog stopped
>   this verdict. **Evidence:** this session. **Suggested change:** none.
>   **Destination:** project.

### process-steward

None. The process steward had no task in this run (R34). The outside
session wrote this record. Its candidates for the improve step are in
a scratch file of the outside session, outside git. This record does not
quote them.

## 4. Analysis

The run took 7 fix rounds, 5 review rounds (2 by owner exception) and 3
verdicts (1 by owner exception). Five of the 6 P1 findings are of two
kinds, and both kinds break the "One home" rule of
`.claude/rules/quality.md` section 4. Section 4.1 is a change that moves
one home of a rule and leaves the old copies. Section 4.2 is a change that
adds a second home. The hand-off names both patterns ("Patterns of this
run"). Four of the 6 P1 findings started in the first brief (lead notes 3,
7 and 8).

### 4.1 A changed rule with copies left elsewhere

The task changed the backport rule in section 8.2 of the process feedback
design: a backport can keep a project part, and the project part stays in
the project, in `.agent-team/` or in the rules that the repository already
has. Copies of the old rule were in other files. Three findings, all P1,
are of this kind. Each row says what changed, where the copy was, and how
it was found.

| Finding | What changed | Where the copy was | How found |
|---|---|---|---|
| R1-3 | Step 7 and the record of a partial backport: the change removes the project copy "except the project part of step 5" (`50-process-feedback.md:541`, `:571`). | The status table of the same page: "`backported` \| In the core library. The project copy is removed." (`:503`, not changed by the branch). | Review round 1, by reading the status table against the new steps (`review-reviewer.md:110-128`). |
| R1-4 | Where the project part stays. The new step 5 said "in `.agent-team/` as a patch", and the worked split of the same section kept it in `CLAUDE.md` and `.claude/rules/docs.md`. The fix says "stays in the project". | Section 7.8 of the configuration generator design (round 1). After the first fix: ADR 0019 (`:16-17`, `:20-21`), goal 5 of `docs/05-overview.md` (`:50-51`) and `library/fragments/design-quality.md:35` (round 2). | Review round 1 named step 5 and 7.8. Review round 2 found the four other sentences with a `grep`. Review round 3 confirmed the fix with a search that joins lines and a control run on the old tip (`review-reviewer.md:451-494`). |
| V1-P1-1 | The same backport rule (8.2). | `.agent-team/feedback/improvements.md:16` ("The project copy is removed.") and `.agent-team/personas/process-steward.yaml:103-105` ("The backport task also removes the project copy"). The merged steward prompt had no rule for a partial backport (`probes-adversarial-reviewer/explain-steward.out:421-422`). | Verdict 1, by a search of the project layer and the merged prompt of the steward (`verdict-1-adversarial-reviewer.md:87-118`). |

Rule 6 of the lead stopped the loop at the third P1 of the kind
(`log.md:125-136`). The owner decided the systematic fix, D8: the
register and the steward persona link section 8 and do not copy it, and
the developer runs a search that joins lines over the whole repository.
The search of fix round 3 found one more copy that the verdict did not
list: `docs/40-orchestrator.md` section 7.1 named the "Status values"
table that D8 removed (developer Fix round 3 note 1). Review round 4 found
one more with a wider search: the steward persona still restates steps 1
to 4 and step 8 of 8.2 (R4-1, P2, there before the branch; deferred as
D13 to the backlog row "Cut the text of the process steward persona",
target "Next improve step").

**Why the searches missed the copies.** Three causes, each with notes:

- **Scope.** The Dependents section of the first brief named the docs,
  personas and goldens of the rubric, not the project layer, and its
  Limits said "Do not change `.agent-team/`" (`brief-developer.md:134-149`).
  The developer could not fix V1-P1-1, and the review rounds had no prompt
  to look there (lead note 7, verdict 1 note 1).
- **Form.** A `grep` matches one line at a time, so a sentence that wraps
  is not found. The developer's search for R1-4 used "project layer" and
  missed four sentences (developer Fix round 2 note 1, reviewer round 2
  note 1, reviewer round 3 note 1, lead note 5).
- **Words.** A search for the words of the finding misses a copy that
  says the rule in other words, and a mention of a removed table by its
  name (reviewer round 4 note 2, developer Fix round 3 note 1).

**The fix queued.** The brief field "Dependents" of the templates task
(backlog row "Templates for the task files of the team workflow", part
(a); hand-off, queue item 4). The lead's brief of this run already had a
"Dependents" section, the early form of the field. The pattern adds two
needs to part (a): each copy of a rule that the change changes, found by a
search that joins lines over the whole repository with the project layer;
and a limit that excludes a folder names the files in it that may still
change. Register row `I-99` (new) tracks the pattern. This is not the
pattern of `I-97`: no rule here is a contract between two members, and
the task moved no rule between personas.

### 4.2 One rule with two homes

Two findings, both P1, are a rule that the branch stated in a second
place.

| Finding | The two homes | How found | Fix |
|---|---|---|---|
| R1-2 | The new deny list of `TestCoreLibraryIsGeneral` (`generalcore_test.go:50-66`), and four convention phrases in `TestCorePromptsNeedNothingOfOthers` (`reviewrules_test.go:111-123`), which ADR 0018 names as the narrow check that ADR 0019 follows up. ADR 0019 claimed "so each term has one home". | Review round 1, probe 2: "the package map" in the rubric passed the new test (`review-reviewer.md:67-108`). | The four phrases moved into the deny list, with a line-break form of each example (`c6fe14d`). |
| V2-P1-1 | The rubric paragraph "General core" restated the allowed forms of the "General core" check of `design-quality.md` and the evidence rule of the rubric. Both fragments are in the prompts of both reviewers. | Verdict 2 (`verdict-2-adversarial-reviewer.md:88-115`). Four review rounds and verdict 1 did not see it. | The paragraph is the rank alone (`6160eb5`, D15). |

Both started in the first brief. It did not name the test that ADR 0018
names (lead note 3; reviewer round 1 note 3; developer Fix round 1 note
3). Criterion A5 asked for "a rule" in the rubric and did not say "rank
only; the standard has its home in `design-quality.md`" (lead note 8,
verdict 2 note 1). The checks of the developer did not find either: the
new test checks the text of the core, not the agreement between fragments
(verdict 2 note 1).

**The fix queued.** D16 (`log.md:186-187`): the brief criterion for a
rubric rule says that the rubric ranks only and links the standard, and a
test fails when two core fragments share a long phrase (eight or more
words in a row), with an allow list. Both are in part (a) of the backlog
row "Templates for the task files of the team workflow". Reviewer round 5
note 2 names a first draft of the test: a shared-phrase script that found
the duplicate of V2-P1-1 in one command. This record adds no register row
for D16: the owner decision put it in the backlog row.

### 4.3 The first run of the core review rules (ADR 0018)

This build is the first with the core versions of `I-1` (the adversarial
reviewer persona), `I-2` (the rubric, without the round protocol) and
`I-11` (the test scaffolding rule), with the design quality standard and
the core lead steps for an open P0 or P1 finding, a P2 and an owner
question (`library/personas/lead.yaml:34-46`). The project still holds the
member and the verdict gate (`I-3`, D21 of run 2) and the review round
protocol (`personas/reviewer-trial.yaml`, D15 of run 2). They worked.
The evidence:

- **They load with the project trials.** Lead note 9: "the gate 'no open
  P0 or P1' and the open P2 and owner question steps are in the lead
  prompt, next to the project trial rules. No conflict seen at the start."
  No note of a member names a conflict between a core rule and a trial.
- **The rubric.** Each of the 15 rows of `findings.md` has a rank. The P2
  rule for an old violation ranked R1-5 ("was there before") and R4-1
  ("there before the branch"). The test scaffolding rule ranked V3-P2-1:
  "the rubric's test scaffolding rule makes it P2"
  (`verdict-3-adversarial-reviewer.md:107-108`). The design quality ranks
  decided R1-2 ("One home" and "Not disjoint") and V2-P1-1 ("The design
  quality rules rank added duplication P1").
- **Owner questions.** 4, each in its own section of a review or verdict
  (Q1, Q2, Q3, V2-Q1). The lead asked the owner each one, and each had an
  answer before the landing (D5, D6, D12, D18).
- **The gate and the follow-ups.** The landing gate counted no open P0 or
  P1, and each P2 closed or deferred with the approval of the owner
  (`log.md:238-242`). Each deferred P2 became a backlog row (D9, D13, D20).
- **The core adversarial reviewer.** 3 verdicts, each with the sections of
  the core method (requirements, facts, comparison, findings, owner
  questions, checked, not checked). Each verdict brief gave no review,
  `findings.md` or `log.md` (`log.md:123-124`). The probes stayed in
  `probes-adversarial-reviewer/`, and the worktree stayed clean (verdict 3,
  "Checked": "`git status --porcelain` printed nothing"). Verdicts 1 and 2
  each found a P1 that the review rounds missed (V1-P1-1, V2-P1-1).

One friction is in the project, not in a core rule. The core adversarial
reviewer changes no worktree, and `make test` writes
`.coverage-baseline.json` unless `CI` is set (`Makefile:96-98`). So each
verdict built its own copy for the checks: verdict 1 needed `git init` and
copies of `bin/` and `node_modules/` (note 4), verdicts 2 and 3 ran parts
in a copy or `CI=1` targets in the worktree (verdict 2 note 3, verdict 3
note 2). The candidates of this improve step hold it.

The limits of the project rules needed 3 exceptions again (D11, D19), and
each later verdict needed a restart by the owner (`I-92`, `I-76`). These
are project trials, not core rules.

### 4.4 The trials widened or started at the run 2 improve step

- **`I-94` (widened, C1).** 7 slips by 4 members, against 11 by 4 in run 2:
  lead notes 1 and 6, developer first report note 2 and Fix round 6 note
  1, reviewer round 1 note 1 and round 5 note 1, verdict 2 note 2. Five
  reset the shell to the main checkout. Two moved it inside the working
  folders: to the work folder (lead note 1) and to the task folder (lead
  note 6). Each note says that the subshell form worked after the slip,
  and no note reports a command that changed a wrong folder.
- **`I-15` (with `I-94`).** 4 slips by 3 members: a `cd` and a check in
  one parallel batch (lead note 1, twice; reviewer round 4 note 1; verdict
  1 note 2). Each was found by its check. Three notes ask for a hook that
  refuses the batch; the backlog row "Add a guard for the folder of each
  git command" (`I-20`, held by the owner) holds that mechanism.
- **`I-77` (widened, C2).** 5 writes against the rule by 2 members,
  against 9 by 3 in run 2. One write went into a task file: a heredoc that
  appended a section of `report-developer.md` (developer Fix round 2 note
  2). Four went into scratchpad files: a heredoc script of the lead (lead
  note 4), a heredoc and a `sed -i` of the developer (first report note
  3), and a `sed -i` on scratch outputs (Fix round 3 note 2). The script
  form was used: `fr1b.py` stopped at a missing old text before its other
  edits, "as the file-write rule asks" (Fix round 1 note 4), and the report
  names its mutant scripts (`mutants.py`, `mutants3.py`). Three notes ask
  whether scratch files are in scope (developer first report note 3 and
  Fix round 3 note 2, lead note 4). The reviewer's `python3 - <<EOF` of
  round 5 note 1 fed a script on stdin and wrote no file.
- **`I-98` (started, C3).** Used. The developer ran `agent-team lock` and
  committed the lock file with each change under `library/` (first report
  check 5 and ruling, `report-developer.md:107`, `:186`; Fix round 1
  ruling, `:160`; Fix round 2, `:186`), and quoted `agent-team validate`:
  `ok core:teams/default`. No `validate` failure for the lock, against one
  in run 2. The brief Limits said "Do not change `.agent-team/`", so the
  developer named the conflict (first report note 1), and the lead
  accepted the lock as ruling L5 (`log.md:88-89`).
- **`I-10` (widened, C4).** The probe folder held 31 files in 2 folders,
  196 KB, against 726 files and 91 MB in run 2. No clone, `git archive`
  copy or binary was in it (`log.md:258-269`). The copies were in scratch
  folders (verdict 1 note 4; verdict 3, "Not checked"). The listing had
  fewer than 50 files, so it went into `log.md`, and no
  `probes-find-output.txt` was needed.
- **`I-19` (widened, C5).** 21 status entries, each with a time, in order
  from 14:05 to 15:52. No note reports a time not from `date`, against one
  in run 2 and one in run additive-list-merge. One count in a status line
  is wrong ("10 commits", `log.md:288`; 11 in git); it is not a time.

### 4.5 Other causes

1. **The search of a "same kind" fix.** 6 notes of 3 members (lead note 5;
   developer Fix round 2 note 1; reviewer round 2 notes 1 and 2, round 3
   note 1, round 4 note 2), and 2 notes of run 2 (a search list that
   skipped `README.md`). A search that matches one line at a time, or only
   the words of the finding, misses cases. R1-4 took two fix rounds for
   this reason. The search that worked joins lines (`rg -U` with `\s+`
   between words), names its exact command, quotes its output before and
   after, and has a control run on a tip where the case is known.
2. **The first brief.** Lead notes 3, 7 and 8: it caused R1-1, R1-2,
   V1-P1-1 and V2-P1-1. Sections 4.1 and 4.2 cover them.
3. **Checks in a copy for the adversarial reviewer.** Verdict 1 notes 3
   and 4, verdict 2 note 3, verdict 3 note 2 (section 4.3); run 2 had
   verdict 1 note 3 (`CI=1 make check` rewrote ignored coverage files).
   Verdict 1 note 3 also found that `make mdlint` outside a git work tree
   lints one file and passes.
4. **The cost of `/simplify`.** Developer first report note 4 (three
   agents, about 175k tokens, most findings repeated required items) and
   Fix round 6 note 2 (four agents asked for a 40-line test diff). The
   lead skipped it for text-only rounds (ruling L6).
5. **Lint after the tests.** Developer first report note 5; the same as
   three notes of run 2.
6. **A commit after a failed check.** The developer chained `make check`
   and `git commit` with `;`, so the commit ran after a failure of the
   flaky test `TestPathWithSpacesAndQuotes` (Fix round 4 note 2,
   `log.md:161-162`). The flaky test is a backlog row (D14).
7. **One commit with three logical changes.** `6160eb5` holds D15, D17 and
   D18 (`log.md:196-197`, git rule 1; the lead noted it, not a blocker).
8. **A queue item with no source.** Lead note 2: "the split-development
   decisions" had no backlog row, docs page or ADR, and cost one owner
   question (D2). Run 2 lead note 1 had the same for "CI orphan checks".
9. **Test cases of a deny list.** Developer Fix round 1 note 1 (a
   wrapped-line example for each phrase term) and verdict 3 note 1 (a
   negative case that is a form of the denied convention, V3-P2-1).
10. **The records of the lead.** The status line says "10 commits"
    (`log.md:288`; 11 in git), and the archived `findings.md` keeps
    V3-P2-1 "open" after D20.

The candidates for the owner batch of this improve step, ranked, are in
the scratch file of the outside session, not in this record. The owner
decides them in one batch (R34).

## 5. Proposals

This record adds one register row. The other notes wait for the owner
batch of this improve step.

| Register ID | Change | Destination | From note | Recommendation |
|---|---|---|---|---|
| I-99 | A changed rule with copies left elsewhere: the brief field "Dependents" lists each copy of each rule that the change changes, found by a search that joins lines over the whole repository with the project layer, and a limit that excludes a folder names the files in it that may still change. | core | lead notes 5 and 7; verdict 1 note 1; developer Fix round 2 note 1, Fix round 3 note 1; reviewer round 2 note 1, round 3 note 1, round 4 note 2 | Core candidate, with the Dependents field of the templates task. 3 P1 findings of one kind (section 4.1), a rule 6 stop (D8), 2 fix rounds for R1-4. |

## 6. Trial evidence

The table has each register row in `trial`, `core candidate` or
`adopted` before this improve step. A row counts a run only when its rule
text was in the build and the task used it.

| Register ID | Rules or files | Used in this task | Evidence: a quote, or why not used | Backlog row and part | Runs that count |
|---|---|---|---|---|---|
| I-3 | `personas/lead-trial.yaml` rules 1 to 7 | yes | `findings.md`: 15 rows, each with a status. Rule 4 and the verdict limit: 3 exceptions (D11, D19). Rule 6 stopped the loop on the same kind twice (`log.md:127-135`, `:180-190`). Rule 7: "Landing gate (rule 7): verdict 3 merge on the whole branch at `6160eb5`, plus the rule 13 change `efcf682`" (`:238-240`). | "Backport the review round protocol of the reviewer" | 6 |
| I-4 | `personas/developer-done.yaml` | yes | The table "Definition of done" in the first report (`report-developer.md:84-97`). Check 2: "14 mutants and 2 loop mutants, all killed". Checks 5, 6 and 9 missed R1-2, R1-3, R1-4 (round 2) and V2-P1-1 (section 2). | none | 4 |
| I-5 | `fragments/commit-messages.md`, `personas/claude-commits.yaml` | yes | 0 attribution lines in the 11 commits (`git log --format=%B e7f4499..efcf682`); developer check 8: "no trailers, no attribution" (`report-developer.md:95`). | none | 5 |
| I-7 | `personas/lead-trial.yaml` rule 13 | yes | The light check of the backlog commit `efcf682`, items a to e (`log.md:221-237`), approved by the owner with D20. | none | 3 |
| I-9 | `personas/lead-trial.yaml` rules 9 to 12 | yes, rules 9 and 10 | Rule 9: E1 to E10 and D1 to D4 before the first brief (`log.md:32-79`). Rule 10: a "Same kind" part in 5 of 7 fix briefs (not `-fix-4` and `-fix-7`, which add backlog rows only). Rules 11 and 12: each verdict was on the whole branch. | none | 5 |
| I-10 | `personas/lead-trial.yaml` rule 8, `personas/adversarial-reviewer-trial.yaml` | yes | `log.md:258-273`: 31 files and 2 folders (196 KB), each listed; `test -L`, the `find` checks, `-delete` and `rmdir` (`:283-284`). | none | 3 |
| I-13 | `personas/lead-trial.yaml` rule 8 (the copy, the archive check, the last copy) | yes | `log.md:254-277`: 23 Markdown files, `cmp` "compared=31 differ=0", the two `ls -A`, the process notes sections counted. | none | 3 |
| I-14 | `personas/process-steward.yaml`: `Bash(git add:*)`, `Bash(git commit:*)` | not used | The steward had no task (R34). | none | 0 |
| I-15 | `fragments/cd-in-sequence.md`, `personas/claude-cd-in-sequence.yaml` | yes, with 4 slips | Lead note 1: "I sent a `cd` and the commands that needed it in one parallel batch two times"; reviewer round 4 note 1; verdict 1 note 2. Each found by its check. | "Add a guard for the folder of each git command" (`I-20`) | 3 |
| I-16 | `personas/lead-trial.yaml` rule 14 | yes | `log.md:16-18`: "Old tasks: ... None open." | none | 3 |
| I-18 | `personas/lead-trial.yaml` rule 15 | not shown | The owner chose fixes in the task for four P2 (D7, D10, D17). `log.md` does not record the cost that each question stated. | none | 2 |
| I-19 | `personas/lead-trial.yaml` rule 16 and `Bash(date:*)` | yes | Start facts (`log.md:5-22`); 21 status entries, each with a time; no note of a time not from `date`. | none | 3 |
| I-23 | `personas/lead-trial.yaml` rules 5, 8 and 17 | yes | 13 round files, each with its kind and number in the title: 7 "Fix round", 4 "Review round", 2 verdicts. | "Backport `I-23`" | 3 |
| I-25 | `personas/lead-trial.yaml` rule 13 item d and rule 19 | yes | Rule 19: `make tools` in the new worktree (`log.md:14-15`). Rule 13 item d: `check-commit.sh` of `origin/main`, `exit=0` and "check-commit: passed" (`:231-236`). | none | 3 |
| I-26 | `personas/lead-trial.yaml` rule 18 | not used | The lead offered the user no options for a task file name, a docs page or an ADR. The heading of section 7.8 was a lead ruling (L1). | none | 0 |
| I-27 | `personas/lead-trial.yaml` rule 17 | yes | Each hand-off names the start tip, for example `log.md:98-99`, `:104`. | none | 3 |
| I-32 | backlog row "`agent-team explain` in a worktree" | not in the build | A backlog row. The developer ran `agent-team explain` in a `git archive` copy with the old binary and in the worktree with the new one (`report-developer.md:50-60`). | "`agent-team explain` in a worktree" | 0 |
| I-36 | `fragments/task-file-kinds.md` and the table of design section 7.1 | not used | No change of a task file kind. | none | 1 |
| I-42 | `docs/80-development/50-process-feedback.md` section 5 | not in the build | A design page, not a prompt or a setting. | none | 0 |
| I-60 | backlog row "`agent-team explain` in a worktree" | not in the build | A backlog row. See `I-32`. | "`agent-team explain` in a worktree" | 0 |
| I-75 | backlog row "A reviewer reads its brief, the diff and the design pages first" | not in the build | A backlog row. The reviewer brief named `report-developer.md` as claims to check (`brief-reviewer.md:25`); each verdict brief gave no review, `findings.md` or `log.md` (`log.md:123-124`). | "A reviewer reads its brief, the diff and the design pages first" | 0 |
| I-76 | `personas/lead-trial.yaml` rule 5 | yes | "the adversarial reviewer had a message in this run (verdict 1), so I asked the owner to restart it" (`log.md:164-165`); 2 owner stops before a verdict (`:166`, `:207`). | "Member lifecycle in a team run", part (2) | 2 |
| I-77 | `fragments/file-writes.md`, `personas/claude-file-writes.yaml` | yes, broken | 5 writes against the rule (section 4.4): 1 into a task file, 4 into scratchpad files. The script form stopped at a missing old text (developer Fix round 1 note 4). | none | 2 |
| I-82 | `personas/claude-auto.yaml` (`Bash(go clean*)`) | not used | No member ran `go clean`. `scripts/check-commit.sh` ran in the light check (`log.md:231-236`). | none | 0 |
| I-83 | `personas/lead-trial.yaml` rule 8 | yes | `log.md:270-271`: "Copied with `cp -pR` ... `cmp` of each listed file and its copy: `compared=31 differ=0`." | none | 2 |
| I-86 | `fragments/commit-messages.md`, `personas/claude-commits.yaml` | yes | No process word in the 11 commit messages (`git log --format=%B e7f4499..efcf682`), for example "Queue two gaps of the general text in the deny list test". | none | 2 |
| I-87 | backlog row "A live-probe command" | not in the build | A backlog row. Reviewer round 1 note 2 asks for a live check of which git forms prompt. | "A live-probe command, `agent-team probe`" | 0 |
| I-88 | backlog row "The orchestrator reads back the summary tab" | not in the build | A backlog row. The outside session relayed 6 dialogs, one with a typed answer (D2); no wrong answer is recorded. | "The orchestrator reads back the summary tab" | 0 |
| I-89 | `fragments/probes-no-cleanup.md` | yes | No probe ran a cleanup step in a task worktree. Review round 1: "`git status --porcelain` in the worktree printed nothing after each run" (`review-reviewer.md:20-22`). Verdicts 2 and 3 ran checks in copies or with `CI=1` (verdict 2 note 3, verdict 3 note 2). | none | 2 |
| I-91 | `fragments/live-facts.md`, `personas/claude-live-facts.yaml` | yes | Verdict 1 note 3 gives its probe: "`Linting: 1 file` ... After `git init` and a commit, `Linting: 90 files`". Reviewer round 1 note 2 gives the command that ran with no prompt and asks for a live check before a rule. No claim wider than its probe. | none | 2 |
| I-92 | `personas/lead-trial.yaml` rules 5 and 6 | yes | "`I-92`: that member had no message in this run, so no restart" (`log.md:122-123`). Verdicts 2 and 3 needed a restart by the owner. | "Member lifecycle in a team run", part (2) | 2 |
| I-93 | `personas/developer-done.yaml` check 7 | yes | Check 7: `make lint`, `/simplify` (3 agents), `make check` (`report-developer.md:94`). Fix round 1: one agent on the fix diff; Fix round 6: inline; 5 text-only rounds with no `/simplify` (L6). | none | 2 |
| I-94 | `fragments/cd-in-sequence.md` | yes, broken | 7 slips by 4 members (section 4.4), for example verdict 2 note 2: "I sent `cd <scratch copy> && ls && (go run ...)`. The shell reset to the start folder". | none | 2 |
| I-95 | `personas/claude-auto.yaml`, `personas/developer-done.yaml` | yes | Only the developer ran `/simplify`. Each member note says that no refused tool stopped it. | none | 2 |
| I-96 | `personas/lead-trial.yaml` rule 20 | yes | `log.md:243-250`: "`git push origin HEAD:main` ran the pre-push checks ... `pre-push: exit 0` ... `e7f4499..efcf682  HEAD -> main`", from the task worktree. | none | 2 |
| I-97 | backlog row "Templates for the task files of the team workflow", part (b) | not in the build | A backlog row. The task moved no rule between members, and no finding is a contract split across two personas. | "Templates for the task files of the team workflow", part (b) | 0 |
| I-98 | `personas/developer-done.yaml` check 5 | yes | "`agent-team lock` run; `agent-team validate`: `ok core:teams/default`" (`report-developer.md:186`); the lock committed with each `library/` change. | none | 1 |

For each row with at least two runs that count:

- I-3: continue the trial. It moves to the core with the round protocol of
  `I-2`, as one protocol (`I-97`). 6 runs; the limits needed 3 exceptions
  in run 2 and in this run.
- I-4: continue the trial. 4 runs; checks 5, 6 and 9 missed four findings
  of this run.
- I-5: adopted; no change. 5 runs with no attribution line.
- I-7, I-10, I-13, I-25, I-83: continue until their mechanisms land (`task
  check`, `task archive`, `task clean`; design section 6.2 item 4).
  `I-10` shows its effect: 31 probe files against 726.
- I-9: backport rules 9 and 10, as proposed in run additive-list-merge.
  Rules 11 and 12 have no use in 5 runs.
- I-15, I-94: continue. The slips fell from 11 to 7, and each note says
  that the subshell form worked. A guard is the mechanism (`I-20`).
- I-16, I-18, I-19, I-23, I-27: continue. `I-19` had no time slip in this
  run.
- I-76, I-92: continue until `restart` lands (S2b). 2 owner stops before a
  verdict in each of the two runs.
- I-77: continue, with the scope of scratch files decided. The breaks fell
  from 9 to 5, and only 1 of the 5 went into a task file.
- I-86, I-89, I-91, I-93, I-95, I-96: continue. 2 runs each, used as
  written.

## 7. Decisions

Added after the decisions of the user.

| Item | Decision | Date | Action |
|---|---|---|---|
| I-100 | approved, trial (N1, all three changes) | 2026-12-15 | `personas/developer-done.yaml` check 6, `personas/lead-trial.yaml` rule 10, `personas/reviewer-trial.yaml` |
| I-101 | approved, trial (N2) | 2026-12-15 | `personas/lead-trial.yaml` rule 9 |
| I-77 | widened, trial (N3) | 2026-12-15 | `fragments/file-writes.md` |
| I-10 | widened, trial (N4) | 2026-12-15 | `personas/adversarial-reviewer-trial.yaml` |
| R4-1 | approved (D13) | 2026-12-15 | `personas/process-steward.yaml` links section 8.2 and does not restate its steps; the backlog row "Cut the text of the process steward persona" is removed |
| C6 | not approved; waits | 2026-12-15 | none |
