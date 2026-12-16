# Run record: 2026-12-15-docs-run-part-3

- Date: 2026-12-15 (landed, `log.md:367-376`)
- Steward task: none (R34 improve step)
- Archive: `{{team.work_dir}}/archive/2026-12-15-docs-run-part-3/`

The session outside the team wrote this record at the improve step after
the fifth dogfood run, not the process steward. The steward was in the
build, but it got no brief (R34 of
[the orchestration requirements](../../../docs/80-development/plans/2026-12-13-orchestration-requirements.md)).
The [hand-off of this run](../handoffs/2026-12-15-docs-run-part-3.md) lists
what this step does (queue item 1).

The team ran on the build of `main` at `051f5de`, with no local patches
(`log.md:10-19`). `051f5de` is the last commit of the improve step after
run 4 (hand-off, "What landed"). The team used the project personas of that
commit. The files under `.agent-team/personas/` and
`.agent-team/fragments/` did not change from `051f5de` to `40f110a`
(`git diff --stat 051f5de 40f110a -- .agent-team/personas
.agent-team/fragments` printed nothing). A trial is "in the build" in this
record when its rule text is in `.agent-team/` at `051f5de`. This build is
the first with the trials of the run 4 improve step: `I-102` and `I-103`
(new), and `I-93` and `I-100` (widened). It is also the first build with
the reply sentence and the new hook reason of run 4: `7ca31ce` is an
ancestor of `051f5de` (`git merge-base --is-ancestor`, exit 0).

The archive is complete. It has the 15 Markdown files at the top of the
task folder and the 25 files of `probes-adversarial-reviewer/` (`cmp ok=40
differ=0`, `log.md:396-402`). This record cites the probe files and does
not quote them.

## 1. Task

- Goal: docs run part 3 (`log.md:3-8`), queue item 2 of the hand-off of
  run 4. Two parts, docs only (`brief-developer.md:5-12`): the README
  starting instructions for the gaps G1 to G8 of `readme-gaps.md`, and a
  new design page `docs/45-parallel-developers.md` for the owner decisions
  D18, D21 and D22 of 2026-12-12 and the rest of backlog row 76. The owner
  chose no ADR (Q4, `log.md:477`).
- Outcome: landed
- Commits: `b552c64`..`0fecc98` (12), landed as `0fecc98` on `main` by a
  fast-forward push from `051f5de` from the task worktree (`log.md:369-376`:
  "`051f5de..0fecc98  HEAD -> main`, exit 0"). The whole diff: `9 files
  changed, 557 insertions(+), 43 deletions(-)` (`git diff --shortstat
  051f5de 0fecc98`).
- Members: lead (opus, high), developer (sonnet, high), reviewer (opus,
  high), adversarial-reviewer (opus, high), process-steward (opus, high;
  no task in this run). The models are in `log.md:14-19`.
- First brief: 2026-12-15 21:10 -0500, sent to the developer
  (`log.md:63-68`)
- Landing: 2026-12-15 23:00 -0500 (`log.md:367-376`; the pre-push line
  says `2026-12-16T04:00:25Z`)

## 2. Measures

| Measure | Value | Source |
|---|---|---|
| Fix briefs | developer: 5 (`brief-developer-fix-1.md` to `brief-developer-fix-5.md`, each titled "Fix round" and its number). reviewer: 0 (`brief-reviewer-fix-1.md` is "Review round 2", `brief-reviewer-fix-2.md` is "Review round 3"). adversarial-reviewer: 0. | the first line of each brief file; design section 7.1 |
| Review rounds | reviewer: 3, with a limit of 3. Round 1 whole branch at `f6c9f3d`: not ready (1 P0, 2 P1, 5 P2). Round 2 scoped `f6c9f3d..497966c`: ready for the scope, R1-1 to R1-8 closed, new P2 R2-1. Round 3 scoped `497966c..57ddc00`: ready for the scope, no new finding. Fix round 4 (two backlog rows) had no review round, because the reviewer had used its 3 rounds; verdict 1 covered it (`log.md:278-279`). Fix round 5 had the light check of rule 13 in place of a review (owner, `log.md:321-324`). | `review-reviewer.md:14-16`, `:287-290`, `:396-399`; `log.md:216`, `:263` |
| Verdicts | adversarial-reviewer: 1, with a limit of 2. Verdict 1 `merge` at `a8ba52f`, on the whole branch, with 2 P2 (V1-1, V1-2). | `verdict-1-adversarial-reviewer.md:3-7`, `:207-211`; `log.md:299-310` |
| P0 findings | 1: R1-1 (the herdr app block fails, because the socket path is longer than the Unix limit; found by the user probe U9) | `findings.md:5` |
| P1 findings | 2: R1-2 (README step 5 said that a `send` into a prompt presses keys; U7), R1-3 (backlog row 76 repeats the new page) | `findings.md:6-7` |
| Findings that a developer check should have found | 2: R1-2 (check 6, same kind: the developer saw the sentence and made it open question 2, but its search terms were only those of the brief; developer Fix round 1 note 1, `report-developer.md:347-348`); R2-1 (check 5 or 6: the developer checked that the new `codegraph init` runs, not what it does by default; developer Fix round 3 note 1; reviewer round 2 note 2). Not counted: R1-1 needed the herdr app, which the brief forbade (reviewer round 1 note 1); R1-3 came from B2 of the brief (lead note 5); V1-1 came from the R8 probe of the brief (verdict note 1); V1-2 came from the probe text U6 (verdict note 2). R1-7 the developer named in its first report "from memory and not checked" (`report-developer.md:354-356`). | reviews, verdict, report, `log.md` |
| Owner questions before the first brief | 1 question set (Q1 to Q6, and the lead's proposals R1 to R9, accepted), with the probes U1 to U6 of the user. The outside session found the set only in the transcript, because the lead asked it as plain text (outside-session note, `improve-candidates-run5.md:17-18`). | `log.md:45-61`, `:468-513` |
| Owner questions after the first brief | 7 stops: (1) the probes U7 to U9, asked at 21:23, results at 21:26, `log.md:145-155`; (2) R1-4 to R1-8 and the Q1 wording, by `AskUserQuestion`, `:164-168`; (3) four same-kind cases outside the limits, `:184-187`; (4) the probe U10 of the fixed block, `:173`, `:188-195`; (5) R2-1, by `AskUserQuestion`, `:227-230`; (6) the follow-ups (a) and (b), asked at 22:07, answered at 22:21, `:256`, `:264-274`; (7) V1-1, V1-2 and the landing, by `AskUserQuestion`, asked at 22:33, answered at 22:55, `:316-324` | `log.md` |
| Exceptions to the limits that the user allowed | 0. The reviewer used 3 of 3 rounds, the verdict 1 of 2. The owner widened the scope of fix rounds 1 and 2 (lead note 9), which is not a limit of rules 4 and 6. | `log.md:216`, `:263`, `:599-606` |
| Time from the first brief to the landing | 1 h 50 min: 2026-12-15 21:10 -0500 to 23:00 -0500. The two longest owner waits: about 13 min (22:08 to 22:21) and about 22 min (22:33 to 22:55). | `log.md:63`, `:258`, `:267`, `:299`, `:319`, `:367` |

More counts from `findings.md`, for the analysis: 11 rows. P0: 1, P1: 2,
P2: 8 (R1-4 to R1-8, R2-1, V1-1, V1-2). Closed by review round 2: 8 (R1-1
to R1-8); by review round 3: 1 (R2-1); by the light check of `0fecc98`: 2
(V1-1, V1-2, which no reviewer verified, owner decision, `log.md:358-360`).
Deferred: 0; R1-4 closed with a new backlog row. The log has the owner
answers Q1 to Q6, the accepted lead proposals R1 to R9, the later owner
answers, and 7 lead rulings, R10 to R16 (`log.md:52-60`, `:78`, `:94`,
`:103`, `:114`, `:196`). The hand-off says "R1 to R15"; the log also has
R16 (`log.md:196-198`). The developer wrote 14 rulings: 9 in the first
report (`report-developer.md:70-97`) and 5 in fix round 1 (`:509-520`).
The user ran the probes U1 to U10 during the run, and the outside session
ran U11 and U12 after it (hand-off, "Probes after the run").

The owner stops of this run, from the outside session: the outside session
ran 4 groups of live probes for the run (U1 to U6, U7 to U9, U10, and U11
and U12 after the landing), because members may not run `hc`, `herdr-app`
or `claude` (`brief-developer.md:354-356`). The adversarial reviewer needed
no restart: verdict 1 was the first verdict of the run, and the member had
no message before it (`I-92`, `log.md:293-297`).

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

No report gives a token count. The developer reviewed each round inline,
with no `/simplify` agents (`report-developer.md:338`, `:488`, `:565`,
`:664`, `:723`, `:812`).

## 3. Process notes

Each note as its member wrote it, with no change. The process steward is
the last one.

### lead

From `log.md:519-606`. The notes have no numbers. This record counts them
in order, notes 1 to 9.

> - **Observation:** I sent `cd '<worktree>'` and `git rev-parse
>   --show-toplevel` in one parallel batch. The check ran in the old folder
>   and printed the main checkout.
>   **Evidence:** the first check printed
>   `/home/david-waltermire/git/graphyard/agent-team-dogfood`; a second check,
>   sent alone, printed the worktree.
>   **Suggested change:** none beyond `I-15`; this is a broken trial rule.
>   **Destination:** project.
> - **Observation:** my brief told the developer to mark P4b and P10 "done"
>   after I had read only the answers of the user, not each question of the
>   two probe rows. The developer caught it before the commit.
>   **Evidence:** `brief-developer.md`, A10; the developer's message of
>   21:14; `docs/10-research/20-orchestrator-facts.md:122` asks two
>   questions, and U4 answers only the second.
>   **Suggested change:** extend `I-103` to probe rows: before a brief marks
>   a probe as done, compare each question of the row with the result.
>   **Destination:** project.
> - **Observation:** my `I-102` search covered the rules that the change
>   touches, but not the progress text that names the task itself. The
>   developer found "Part 3 is next" in `docs/40-orchestrator.md` section 7.
>   The brief's limits did not allow the change, so the developer had to
>   ask, which cost one round trip.
>   **Evidence:** the patterns that `log.md` records at 21:03 do not include
>   `part 3` or `docs run`; brief C2 has `docs run` only as a developer
>   check.
>   **Suggested change:** `I-102` also searches for the name of the task and
>   of its backlog row (for example "part 3", "is next"). The brief allows
>   the progress lines that it finds.
>   **Destination:** project.
> - **Observation:** my rule 9 edge case list had no path length case. A6
>   asked for "its own `HERDR_APP_HOME`" with no place. The developer put
>   it in the session folder, whose socket path is longer than the Unix
>   socket limit (U9). Only a live probe of the user found it.
>   **Evidence:** `brief-developer.md` A6; U9 under "Decisions".
>   **Suggested change:** the edge case list of rule 9 names long paths,
>   for example a Unix socket path under a deep folder, for each new folder
>   that a tool opens a socket in. A README block that needs `hc` or the
>   herdr app goes to the user for a probe before the review, not after.
>   **Destination:** project.
> - **Observation:** B2 of my brief told the developer to keep the text of
>   backlog row 76 while B1 moved the same design into a new page. That made
>   two homes for one fact (R1-3, P1).
>   **Evidence:** `brief-developer.md` B2; `review-reviewer.md` R1-3.
>   **Suggested change:** when a brief moves the design of a backlog row into
>   a page, it tells the developer to cut the row to the open work and link
>   the page.
>   **Destination:** core.
> - **Observation:** I broke `I-77` once: I wrote the script `claim.py` in my
>   scratchpad with a heredoc in a Bash call. I wrote it again with the Write
>   tool before I ran it.
>   **Evidence:** the Bash call "Write status update script to scratchpad"
>   at 21:45.
>   **Suggested change:** none beyond the rule; a guard for the plain form
>   waits for P7 (`docs/40-orchestrator.md` section 6.3).
>   **Destination:** project.
> - **Observation:** I broke `I-94` once: `cd '<main checkout>' && grep …`
>   to read section 7.1 of the process feedback design. It was read-only,
>   and the shell moved back to the main checkout.
>   **Evidence:** the Bash call "Read the task files table of the process
>   feedback design" at about 23:00, and the environment note after it.
>   **Suggested change:** none beyond the rule; a hook that refuses a plain
>   `cd` in a compound command would enforce it.
>   **Destination:** project.
> - **Observation (trials of this run, for the run record):** `I-102`
>   helped: the Dependents part named the rule lines that must not change,
>   and the developer reported that it used them. It missed the progress
>   text "Part 3 is next" (see the note above). `I-103` helped: the pasted
>   rows and lines matched the files, but a pasted row carried a false
>   claim with no mark (the `persona.name` collision). `I-100` (widened)
>   helped: the developer's line-joined search found the stale section 7
>   text. `I-93` added nothing for a docs-only diff (developer note).
>   `I-15` broken once by the lead and once by the adversarial reviewer;
>   `I-94` broken once by the lead and once by the reviewer and the
>   adversarial reviewer; `I-77` broken once by the lead.
>   **Evidence:** the process notes of `report-developer.md`,
>   `review-reviewer.md` and `verdict-1-adversarial-reviewer.md`; this log.
>   **Suggested change:** for the improve step.
>   **Destination:** project.
> - **Observation:** the run took 5 fix rounds (2 owner-widened, 1 for the
>   telemetry rows, 1 for the verdict P2s), 3 review rounds and 1 verdict.
>   Three of the five fix rounds came from findings that only a probe of
>   the user could reach (U7, U9) or from owner follow-ups.
>   **Evidence:** `brief-developer-fix-1.md` to `-fix-5.md`; `findings.md`.
>   **Suggested change:** run the README blocks that need `hc` or the app
>   as user probes on the first tip, before the first review brief.
>   **Destination:** project.

### developer

From `report-developer.md:830-927`. The developer wrote all its notes in
one section at the end, the last round first. This record numbers them by
round: first report notes 1 to 9 (`:888-927`), Fix round 1 notes 1 to 4
(`:869-887`), Fix round 2 notes 1 to 3 (`:855-868`), Fix round 3 notes 1 to
3 (`:842-854`), Fix round 4 note 1 (`:839-841`), Fix round 5 notes 1 and 2
(`:832-838`).

> - **Observation (fix round 5):** A statement that a probe note marks as an
>   inference went into the README as a fact, and my check "docs agree" did not
>   catch it. **Evidence:** "Open point" of fix round 5. **Suggested change:**
>   for each README sentence that cites a probe, the developer check compares
>   its "fact" or "inference" label with the note. **Destination:** core.
> - **Fix round 5:** `uds:` replies refused by the send-message hook: 0.
>   Permission prompts, refused tools, dialogs that stopped me: none.
> - **Fix round 4:** `uds:` replies refused by the send-message hook: 0.
>   Permission prompts, refused tools, dialogs that stopped me: none. No other
>   note.
> - **Observation (fix round 3):** R2-1 came from my round 1: I added a new
>   command of a third-party tool to the README and checked that it runs, not
>   what it does by default. **Evidence:** "R1-6 commands" shows `help init`
>   only. **Suggested change:** when a doc adds a command of a tool, search the
>   design for the flags and settings that agent-team gives that tool.
>   **Destination:** core.
> - **Observation (fix round 3):** Most hits of the brief's first search term
>   are golden files, which only repeat `library/`. **Evidence:**
>   `scratchpad/search4.sh` output. **Suggested change:** a search for docs
>   text leaves out `internal/session/testdata/golden`. **Destination:**
>   project.
> - **Fix round 3:** `uds:` replies refused by the send-message hook: 0.
>   Permission prompts, refused tools, dialogs that stopped me: none.
> - **Observation (fix round 2):** I broke the `I-94` rule in rounds 1 and 2: I
>   sent `cd '<worktree>' && ...` as one compound command, one commit command
>   included. **Evidence:** the shell was already in the worktree, and
>   `git rev-parse --show-toplevel` in the same commands printed the worktree,
>   so nothing ran in another folder. No prompt stopped it. **Suggested
>   change:** a member with its shell in the worktree needs no `cd`; a hook
>   could refuse a `cd` in a compound command. **Destination:** project.
> - **Observation (fix round 2):** The brief gave the probed block of U10 as
>   `README.md:263` to `:276`, and the results also cover the space and label
>   block (:282 to :287). **Evidence:** "Probe U10 of the user" in the brief.
>   **Suggested change:** a probe report names each block that ran.
>   **Destination:** project.
> - **Fix round 2:** `uds:` replies refused by the send-message hook: 0.
>   Permission prompts, refused tools, dialogs that stopped me: none.
> - **Observation (fix round 1):** I saw the R1-2 sentence in round 1 and made
>   it an open question, although H8 was in the facts note. My check 6 terms
>   were only the ones that the brief listed, so backlog row 61 was not found
>   either.
>   **Evidence:** open question 2; the search `presses\s+keys` of the fix brief.
>   **Suggested change:** the developer fixes a sentence that it rewrites and
>   that a recorded fact contradicts, and adds its own search term for it.
>   **Destination:** project.
> - **Observation (fix round 1):** R1-1 was not reachable without the app. A
>   `mkdir` that I added as a precaution did not help: the path length was the
>   defect. **Evidence:** U9.
>   **Suggested change:** as the reviewer note says, the user runs new `hc` and
>   app blocks before the review. **Destination:** project.
> - **Observation (fix round 1):** The fix brief gave a macOS `TMPDIR` literal
>   as 49 characters; it has 47. **Evidence:** "R1-1 counts". No harm.
>   **Suggested change:** the lead counts with `echo ${#p}` before it writes a
>   number. **Destination:** project.
> - **Fix round 1:** `uds:` replies refused by the send-message hook: 0.
>   Permission prompts, refused tools, dialogs that stopped me: none.
> - **Observation:** The brief carried four statements that probes or code did
>   not support: the persona name collision, the R8 method, "done" for P4b and
>   P10, and a change limit that left section 7 stale. Each cost one message and
>   one ruling.
>   **Evidence:** my three questions to the lead and its three replies.
>   **Suggested change:** for a claim of a backlog row that becomes a design
>   fact, the lead checks it in the code, or marks it "not checked" in the
>   brief. **Destination:** core.
> - **Observation:** `I-103` (pasted source lines) helped: rows 76 and 125 and
>   the orchestrator lines matched the files, so the edits needed no search.
>   But the pasted row carried the false collision sentence with no mark.
>   **Evidence:** brief, "Current text of the backlog rows".
>   **Suggested change:** keep it. **Destination:** project.
> - **Observation:** `I-102` (Dependents) helped to see what not to change
>   (the rule lines). It did not find `docs/40-orchestrator.md` section 7: its
>   terms did not include "docs run" or "Part 3".
>   **Evidence:** brief, "Dependents"; check 6 term `docs\s+run` found it.
>   **Suggested change:** for a task that closes a backlog row, the lead also
>   searches the text that says the work is next. **Destination:** core.
> - **Observation:** `I-100` (line-joined search) helped: it found the stale
>   section 7 text. A script with all terms made before and after one command.
>   **Evidence:** "C2". **Suggested change:** ship such a script.
>   **Destination:** project.
> - **Observation:** `I-93`: `make lint` then `/simplify` adds nothing for a
>   docs-only diff; the inline review rule fit.
>   **Suggested change:** the brief or rule can say "no `make lint` for a
>   docs-only diff". **Destination:** project.
> - **Observation:** After `cd` into the worktree, the harness added an
>   "Environment update" that allows `git stash push` "if you must stash". The
>   team rule is that nobody runs `git stash`. I did not stash.
>   **Evidence:** the system message after the first `cd`.
>   **Suggested change:** the git workflow fragment says that its stash rule
>   wins over harness advice. **Destination:** core.
> - **Observation:** The harness reminder also asks for a `Co-Authored-By`
>   trailer. The team rule forbids it, and I followed the team rule.
>   **Suggested change:** the build turns the harness attribution off in the
>   member settings. **Destination:** core.
> - **`uds:` replies refused by the send-message hook (D13):** 0. I sent each
>   message to `default-lead-022307`.
> - **Permission prompts, refused tools, dialogs that stopped me:** none.

### reviewer

Round 1, from `review-reviewer.md:243-274`.

> - **Observation:** The worst defect (R1-1) was out of reach for the
>   developer and for me: the brief forbids `hc` and `herdr-app`, and a
>   README block that only runs with the app needs a user run. The lead got
>   U7 to U9 during the round, and they found R1-1 and confirmed R1-2.
>   **Evidence:** lead message of this round with U7 to U9.
>   **Suggested change:** for a task that adds README blocks that run `hc`
>   or `herdr-app`, the lead asks the user to run each block as written on
>   the tip before the review brief goes out, and puts the results in the
>   brief. **Destination:** project.
> - **Observation:** B2 told the developer to keep the text of backlog row 76
>   and change its branch example, while the same brief created a design
>   page with the same facts. This led to R1-3.
>   **Evidence:** `brief-developer.md:300` to `:304`.
>   **Suggested change:** when a design page takes over a backlog row, the
>   brief says to cut the row to the open work and link the page.
>   **Destination:** core.
> - **Observation:** I broke trial `I-94` once: `cd internal/tools && go test
>   ...` moved my shell into `internal/tools`. I moved back with a `cd` of
>   its own. No file changed.
>   **Evidence:** the "Environment update" after that command.
>   **Suggested change:** none beyond the rule; the harness message made the
>   move visible. **Destination:** project.
> - **Observation:** The developer's open question 2 (send into a prompt)
>   was right and cheap to settle; it became R1-2 only because no probe ran
>   before the review.
>   **Evidence:** `report-developer.md:346`.
>   **Suggested change:** an open question of a report that a user probe can
>   settle goes to the user before the review brief. **Destination:** project.
> - Replies to a `uds:` address that the send-message hook refused: 0.
> - Permission prompts, refused tools and dialogs that stopped me: none.

Round 2, from `review-reviewer.md:367-384`.

> - **Observation:** The user probe U10 ran on `fed0d8f`, and the brief
>   pinned its line numbers. With that, R1-1 closed on a run of the block as
>   written, not on my reading.
>   **Evidence:** `brief-reviewer-fix-1.md:33` to `:43`.
>   **Suggested change:** keep this: for each fix of a README block that
>   needs `hc` or the app, a user run of the fixed block on a named commit
>   comes with the review brief. **Destination:** project.
> - **Observation:** The fix of R1-6 added a run of a third-party tool for
>   the user, and no check asks whether a new command of the README keeps the
>   settings that the design gives that tool (here `--no-telemetry`).
>   **Evidence:** R2-1.
>   **Suggested change:** the developer check of "same kind" also searches
>   the design for the flags that agent-team passes to a tool when a doc adds
>   a new command of that tool. **Destination:** core.
> - Replies to a `uds:` address that the send-message hook refused: 0.
> - Permission prompts, refused tools and dialogs that stopped me: none.

Round 3, from `review-reviewer.md:435-444`.

> - **Observation:** The brief named the scratch `HOME` rule for the cached
>   codegraph. That let me probe the telemetry setting without a write to the
>   user's `~/.codegraph/`.
>   **Evidence:** `brief-reviewer-fix-2.md:25` to `:26`.
>   **Suggested change:** keep it in each brief that asks a member to run a
>   third-party tool with shared user state. **Destination:** project.
> - Replies to a `uds:` address that the send-message hook refused: 0.
> - Permission prompts, refused tools and dialogs that stopped me: none.

### adversarial-reviewer

Verdict 1, from `verdict-1-adversarial-reviewer.md:213-257`. The notes
have no numbers. This record counts them in order, notes 1 to 7.

> - **Observation:** V1-1 came from the R8 probe of the brief, which tested
>   the rebase in the slice worktree and `-d`, not the path "rebase from the
>   task worktree, then fast-forward". The page states the second path
>   without its switch.
>   **Evidence:** `brief-developer.md:278-284`;
>   `docs/45-parallel-developers.md:112-114`; `p12-ff-after-rebase.out`.
>   **Suggested change:** a probe criterion of a brief covers each path that
>   the page then states as working, with the exact command order.
>   **Destination:** project.
> - **Observation:** V1-2 comes from the probe text itself: U6 says "a Bash
>   permission dialog ... lists" for one dialog, and the README turned it into
>   each shell command. The brief said "do not widen", but the source was
>   already wide. A review round could have caught it with the G8 quote.
>   **Evidence:** `brief-developer.md:165-172`; `README.md:216`;
>   `readme-gaps.md` G8.
>   **Suggested change:** a probe result that the lead pastes into a brief
>   names the exact case (here: the command and the folder), as the live
>   facts rule `I-91` asks.
>   **Destination:** project.
> - **Observation:** my brief forbids reading "the other `brief-*.md`
>   files", but names `brief-developer.md` as the plan. I read only that one.
>   **Evidence:** `brief-adversarial-reviewer.md:44-46` and `:108-109`.
>   **Suggested change:** the brief names the allowed files as an exception
>   in the same line as the ban.
>   **Destination:** core (the template of the verdict brief).
> - **Observation:** I broke the folder rules twice: once I sent `cd` and
>   `git rev-parse` in one parallel batch (the check ran in the old folder),
>   and once I joined `cd` and `git show` with `&&` (the shell then moved
>   to the worktree). Both were read-only and did no harm.
>   **Evidence:** the first `git rev-parse --show-toplevel` printed the main
>   checkout; the later environment note showed the shell in the worktree.
>   **Suggested change:** none to the rules; they were clear. A hook that
>   refuses `cd <dir> && git` would enforce `I-94`.
>   **Destination:** unsure.
> - **Observation:** my first fake-core probe used `perl` with `$0`, which
>   clears `/proc/<pid>/environ`, so the check found nothing. A
>   `/bin/sh <dir>/herdr-core serve` script keeps the environment.
>   **Evidence:** `p05-core-check.sh` (second form); a run of the first form
>   showed an empty `environ`.
>   **Suggested change:** none; note for later probes of process checks.
>   **Destination:** project.
> - No permission prompt, refused tool or open dialog stopped me.
> - Replies to a `uds:` address that the send-message hook refused: 0.

### process-steward

No brief in this task (R34). No notes.

### Outside session

From `improve-candidates-run5.md` in the dogfood environment folder (not
in git):

- The lead asked its rule 9 question set as plain text, not with
  `AskUserQuestion`; the outside session found it only in the transcript
  (`:17-18`).
- The lead read the hand-off at the start only because the first message
  of the outside session said so ("Facts read: the hand-off",
  `log.md:33`). No persona tells the lead to read the newest hand-off
  (`:29-34`).

## 4. Analysis

The run took 5 fix rounds, 3 review rounds and 1 verdict, with no
exception to the limits. The run before took 2 fix rounds, 2 review rounds
and 1 verdict, with no P0 or P1 finding. This run had 1 P0 and 2 P1. All
three came before the first review ended, and none came from a check that
the developer could run: R1-1 and R1-2 came from user probes (U9, U7), R1-3
from the brief (sections 4.1 and 4.3).

### 4.1 Facts that only a live probe reached (R1-1, R1-2)

**What happened.** The brief forbade `hc`, `herdr-app` and `claude`
(`brief-developer.md:354-356`). The developer wrote the herdr app block
(A6) and the trust prompt text (A3) from the probes U1 to U6. The lead
asked the user for U7 to U9 at 21:23, when the review brief went out
(`log.md:145-146`). U9 showed that the app block fails, because its socket
path is 130 characters and the limit is about 108 bytes (`log.md:453-465`).
U7 showed that a `send` to a member on a prompt fails with exit 9
(`log.md:443-448`). The reviewer ranked them R1-1 (P0) and R1-2 (P1)
(`review-reviewer.md:14-16`).

**The cost.** Fix round 1 for both; a second user probe U10 of the fixed
block (`log.md:188-195`); and, by the lead's count, 3 of the 5 fix rounds
"came from findings that only a probe of the user could reach (U7, U9) or
from owner follow-ups" (lead note 9).

**Six notes of three members name the fix**: run the README blocks that
need `hc` or the app as user probes on the first tip, before the first
review brief (lead notes 4 and 9; reviewer round 1 notes 1 and 4, round 2
note 1; developer Fix round 1 note 2). The developer had named the R1-2
sentence as open question 2 (`report-developer.md:347-348`), and the
reviewer says it "became R1-2 only because no probe ran before the review"
(reviewer round 1 note 4). The lead adds that its rule 9 edge cases had no
path length case (lead note 4). The archive has no edge case list: a
search for "edge" in the 15 Markdown files finds only the lead note
(`log.md:550`, `:555`).

**After the run.** U11 shows the cost that the developer named in its
ruling on `send --force`: "U7 takes it from the hint of hc; no record shows
a run of it — a wrong statement about --force" (`report-developer.md:515-517`).
`team send --force` on the trust prompt chose the selected `No, exit`, and
the member ended (hand-off, U11). README step 5 still says that
`team send --force` "answers the prompt" (`README.md:162-163`).

### 4.2 Claims in the brief that no one checked

The developer: "The brief carried four statements that probes or code did
not support: the persona name collision, the R8 method, 'done' for P4b and
P10, and a change limit that left section 7 stale. Each cost one message
and one ruling" (developer first report note 1). The lead rulings R12 to
R15 are those four (`log.md:72-120`).

- The collision sentence came from the backlog row that the brief pasted
  under `I-103` (`brief-developer.md:45-51`). The pasted text matched the
  file, so `I-103` worked as written, but the row "carried the false
  collision sentence with no mark" (developer first report note 2). The
  developer disproved it with a build probe (`log.md:87-99`).
- "Done" for P4b and P10: the lead read the answers of the user, not each
  question of the probe rows (lead note 2).
- The R8 method: the brief probe covered the rebase in the slice worktree,
  not the path that the page then stated; this gave V1-1 (verdict note 1).

Run 4 had the same kind with numbers: the planned ADR numbers came from a
grep (run 4 record, section 4.4 item 1), which gave `I-103`. This run
shows that `I-103` covers numbers and lists, but not a claim inside a
pasted text.

### 4.3 Two homes from the brief (R1-3)

B2 of the brief told the developer to keep the text of backlog row 76,
while B1 moved the same design into the new page (lead note 5; reviewer
round 1 note 2; `brief-developer.md:300-304`). The row and the page
already differed ("merges" against rebase and fast-forward,
`review-reviewer.md:80-84`). Both notes ask that a brief that moves a
design into a page cut the row to the open work and link the page. Run 3
had two P1 findings that started in the first brief in the same way (run 3
record, section 4.2), and run additive-list-merge one note (developer Fix
round 1, `runs/2026-12-14-additive-list-merge.md:163-167`).

### 4.4 A new command of a third-party tool (R2-1)

The fix of R1-6 told the user to run `codegraph init` of the cached
binary. The design runs codegraph with `--no-telemetry`, and the cached
binary printed `Telemetry: enabled (default)` with an empty `HOME`
(`findings.md:13`). The developer checked "that it runs, not what it does
by default" (developer Fix round 3 note 1), and the reviewer says that no
check asks whether a new command keeps the settings that the design gives
the tool (reviewer round 2 note 2). The cost: an owner stop, fix round 3,
review round 3, a second owner stop for the follow-ups (a) and (b), and fix
round 4 for two backlog rows (`log.md:227-286`).

### 4.5 The reply to a `uds:` address (D13)

D13 of run 4 asks each run record to count the `uds:` replies that the
hook refuses, and to say whether the lead still adds its own line about
session names.

**The count.** 0 refused `uds:` replies in this run, by each member:
the lead (`log.md:69` and each later status entry, `:432-433`), the
developer (first report note 8 and the note of each fix round), the
reviewer (round 1 note 5, round 2 note 3, round 3 note 2) and the verdict
(note 7). This is the first run with the reply sentence and the new hook
reason in the build (see the top of this record).

**The lead's own line.** Not shown. No brief file has a line about session
names (a search for "session name", "reply to me" and "from-name" in the
15 Markdown files finds none about replies). The messages themselves are
not in the archive. The developer sent each message "to
`default-lead-022307`", a session name (first report note 8).

The count over the runs: run 2 had 2 refused replies, runs 3, 4 and 5 had
0.

### 4.6 The trials of the run 4 improve step

- **`I-102` (new).** Used. The brief has a Dependents part with the lead's
  line-joined search at `051f5de` (`brief-developer.md:320-342`). It
  "helped to see what not to change" (developer first report note 3). It
  missed the progress text "Part 3 is next" of `docs/40-orchestrator.md`
  section 7, because its terms did not name the task (lead note 3;
  developer first report note 3). The developer's check 6 found it, and
  lead ruling R15 allowed the change (`log.md:109-120`). Cost: one round
  trip.
- **`I-103` (new).** Used. The brief pasted rows 76 and 125 with their
  line numbers (`brief-developer.md:45-57`). "the edits needed no search",
  but a pasted row carried a false claim (section 4.2).
- **`I-100` (widened).** Used by each member that searched: the developer
  in its first report and in each fix round, with the `perl -0777` command
  of the rule (`report-developer.md:306-326`, `:455-472`), the reviewer
  (`review-reviewer.md:425-433`) and the verdict ("Stale text: repo
  search", `verdict-1-adversarial-reviewer.md:180-182`). It found the stale
  section 7 text (developer first report note 4). The developer and the
  reviewer left the golden files out of the docs searches (developer Fix
  round 3 note 2; `review-reviewer.md:425`).
- **`I-93` (widened).** Used in each of the 6 rounds: no code in the diff,
  so `/simplify` was reviewed inline, with no agents; one wording fix in
  the first round (`report-developer.md:338`). "adds nothing for a
  docs-only diff" (developer first report note 5).
- **`I-15`.** Broken 2 times by 2 members, a `cd` and a check in one
  parallel batch: lead note 1, verdict note 4 (first part). Each found by
  its check. The hand-off says that the lead broke it once; the verdict
  note adds the second.
- **`I-94`.** Broken at least 5 times by 4 members, a plain `cd` in a
  compound command: lead note 7 (once); developer Fix round 2 note 1 ("in
  rounds 1 and 2", no count, so at least 2; the shell was already in the
  worktree); reviewer round 1 note 3 (once, into `internal/tools`);
  verdict note 4 (second part, once). No note reports a command that
  changed a wrong folder. The hand-off says that the lead broke it once,
  and the lead's own trial note leaves out the developer (lead note 8).
- **`I-77`.** Broken once by the lead: a heredoc wrote the scratchpad
  script `claim.py`, which the lead wrote again with the `Write` tool
  before it ran (lead note 6). The script form ran twice: `claim.py` and
  `verify.py` replace exact old text and exit on a miss (`log.md:182-183`,
  `:225-226`).

### 4.7 Other causes

1. **The plain-text question set.** The lead asked its first question
   set as plain text (outside-session note). Each later owner question
   used `AskUserQuestion` (`log.md:164`, `:227`, `:321`). *Inference*: a
   relay that reads only dialogs misses such a set.
2. **Who reads the hand-off.** The lead read it because the first
   message said so (outside-session note; `log.md:33`). Rule 14 of
   `lead-trial.yaml` does not name it. The newest hand-off is not the last
   file by name: `ls` sorts `2026-12-15-review-rules-backport.md` last,
   while `git log -1 --diff-filter=A --name-only --format= --
   .agent-team/feedback/handoffs/` prints
   `2026-12-15-docs-run-part-3.md` (checked at `40f110a`).
3. **A probe fact copied wider than its probe.** Developer Fix round 5
   note 1 (an inference of U6 went into the README as a fact, at the
   owner's request, `log.md:340-343`) and verdict note 2 (V1-2: one dialog
   became "each shell command"). Both are the rule of `I-91`.
4. **The attribution trailer.** Developer first report note 7: the
   harness asks for a `Co-Authored-By:` trailer, and the team rules forbid
   it. 0 attribution lines in the 12 commits (`git log --format=%B
   051f5de..0fecc98`). Run developer-report-name and run 4 had the same
   note.
5. **Harness advice on `git stash`.** Developer first report note 6: an
   "Environment update" allowed `git stash push`; the team rule forbids
   it. The developer did not stash.
6. **The verdict brief.** Verdict note 3: the brief bans "the other
   `brief-*.md` files" but names `brief-developer.md` as the plan.
7. **A number in a brief.** Developer Fix round 1 note 3: the fix brief
   gave a path length of 49 characters; it has 47. No harm.

The candidates for the owner batch of this improve step, ranked, are in
the scratch file of the outside session, not in this record. The owner
decides them in one batch (R34).

## 5. Proposals

This record adds no register row by itself. The candidates wait for the
owner batch of this improve step. The owner already decided O1 to O4 and
the event log row (section 7).

## 6. Trial evidence

The table has each register row in `trial`, `core candidate` or `adopted`
before this improve step. A row counts a run only when its rule text was
in the build and the task used it. No row moved to the core in this run.

| Register ID | Rules or files | Used in this task | Evidence: a quote, or why not used | Backlog row and part | Runs that count |
|---|---|---|---|---|---|
| I-3 | `personas/lead-trial.yaml` rules 1 to 7 | yes | `findings.md`: 11 rows, each with a status. Rule 4: 3 of 3 review rounds, `log.md:216`, `:263`. Rule 7: the landing basis is verdict 1 `merge` on the whole branch at `a8ba52f` plus the light check of the one commit after it (`log.md:361-364`); V1-1 and V1-2 closed before the landing. | "Move the review rules of the first dogfood run into the core library", part (3) | 8 |
| I-4 | `personas/developer-done.yaml` | yes | The table "Definition of done" (`report-developer.md:328-340`). Check 6 missed R1-2 (developer Fix round 1 note 1); checks 5 and 6 missed R2-1 (developer Fix round 3 note 1). | "Move the review rules …", part (4) | 6 |
| I-5 | `fragments/commit-messages.md`, `personas/claude-commits.yaml` | yes | 0 attribution lines in the 12 commits (`git log --format=%B 051f5de..0fecc98`); developer check 8: "0 lines match `co-authored-by\|generated with\|claude`" (`report-developer.md:339`). | none | 7 |
| I-7 | `personas/lead-trial.yaml` rule 13 | yes | The light check of `0fecc98`, items a to e, owner decision of 22:55 (`log.md:344-357`). | none | 4 |
| I-9 | `personas/lead-trial.yaml` rules 9 to 12 | yes, rules 9 to 11 | Rule 9: the question set before the first brief (`log.md:45-61`); the edge case list is not in the archive (section 4.1). Rule 10: a "Same kind" part in each fix brief (`brief-developer-fix-1.md:107`, `-2.md:61`, `-3.md:38`, `-4.md:46`, `-5.md:43`). Rule 11: "verdict wording as written, rule 11" (`log.md:329-330`). Rule 12 not used. | "Move the review rules …", part (3) | 7 |
| I-10 | `personas/lead-trial.yaml` rule 8, `personas/adversarial-reviewer-trial.yaml` | yes | 25 probe files in 1 folder, `test -L`, the `find` checks, `-delete` and `rmdir` (`log.md:383-398`, `:418-419`). Copies in the scratchpad; `CI=1 make check` in a `git archive` copy (`verdict-1-adversarial-reviewer.md:9-11`, `:173`). | none | 5 |
| I-13 | `personas/lead-trial.yaml` rule 8 (the copy, the archive check, the last copy) | yes | `log.md:396-402`: 15 Markdown files and 25 probe files copied, `cmp ok=40 differ=0`, the two `ls -A`, the process notes headings counted (`:377-382`); the last copy of `log.md` (`:420-421`). | none | 5 |
| I-14 | `personas/process-steward.yaml`: `Bash(git add:*)`, `Bash(git commit:*)` | not used | The steward had no task (R34). | none | 0 |
| I-15 | `fragments/cd-in-sequence.md`, `personas/claude-cd-in-sequence.yaml` | yes, broken | 2 slips by 2 members (section 4.6): lead note 1, verdict note 4. Each found by its check. | "Move the review rules …", part (3) (backport queued, owner, 2026-12-15) | 5 |
| I-16 | `personas/lead-trial.yaml` rule 14 | yes | `log.md:25-27`: "Rule 14: no task folder with this ID existed". | none | 5 |
| I-18 | `personas/lead-trial.yaml` rule 15 | yes | "Rule 15 cost stated in the question: one line or sentence each, no design, ADR or test" (`log.md:166-168`); the same for R2-1 (`:227-229`). | none | 3 |
| I-19 | `personas/lead-trial.yaml` rule 16 and `Bash(date:*)` | yes | Start facts (`log.md:10-19`); 20 status entries, each with a time, in order from 21:03 to 23:00; no note of a time not from `date`. | none | 5 |
| I-23 | `personas/lead-trial.yaml` rules 5, 8 and 17 | yes | 7 round files, each with its kind and number in the title: 5 "Fix round", 2 "Review round". | "Backport `I-23`" | 5 |
| I-25 | `personas/lead-trial.yaml` rule 13 item d and rule 19 | yes | Rule 19: `make tools` in the new worktree (`log.md:32`). Rule 13 item d: `check-commit.sh` of `origin/main` on `0fecc98`, exit 0 (`log.md:351-356`). | none | 5 |
| I-26 | `personas/lead-trial.yaml` rule 18 | not shown | The owner answered Q3 (a new page) and Q4 (no ADR) (`log.md:476-477`), but the log does not record the options of the question. | none | 1 |
| I-27 | `personas/lead-trial.yaml` rule 17 | yes | Each hand-off names the start tip, for example `log.md:67-68`, `:171`, `:200-201`. | none | 5 |
| I-32 | backlog row "`agent-team explain` in a worktree" | not in the build | A backlog row. No member ran `explain` in a worktree in the cited files. | "`agent-team explain` in a worktree" | 0 |
| I-36 | `fragments/task-file-kinds.md` and the table of design section 7.1 | not used | No change of a task file kind. | none | 1 |
| I-42 | `docs/80-development/50-process-feedback.md` section 5 | not in the build | A design page, not a prompt or a setting. | none | 0 |
| I-60 | backlog row "`agent-team explain` in a worktree" | not in the build | A backlog row. See `I-32`. | "`agent-team explain` in a worktree" | 0 |
| I-75 | backlog row "A reviewer reads its brief, the diff and the design pages first" | not in the build | A backlog row. The verdict brief gave "no review, report, `findings.md`, `log.md` or fix brief" (`log.md:290-292`). | "A reviewer reads its brief, the diff and the design pages first" | 0 |
| I-76 | `personas/lead-trial.yaml` rule 5 | not used | No restart: the run had 1 verdict, and the member had no message before it (`log.md:293-297`). | "Member lifecycle in a team run", part (2) | 2 |
| I-77 | `fragments/file-writes.md`, `personas/claude-file-writes.yaml` | yes, broken | 1 write against the rule by 1 member: the lead's heredoc for `claim.py`, written again with `Write` before it ran (lead note 6). The script form: `claim.py` and `verify.py` exit on a missing old text (`log.md:182-183`, `:225-226`). | "Move the review rules …", part (3) (backport queued, owner, 2026-12-15) | 4 |
| I-82 | `personas/claude-auto.yaml` (`Bash(go clean*)`) | not used | No member ran `go clean`. `scripts/check-commit.sh` ran in the light check, exit 0 (`log.md:351-356`). | none | 0 |
| I-83 | `personas/lead-trial.yaml` rule 8 | yes | `log.md:396-398`: 25 probe files copied, none of them Markdown, `cmp` for each. | none | 4 |
| I-86 | `fragments/commit-messages.md`, `personas/claude-commits.yaml` | yes | No process word in the 12 commit messages (`git log --format=%B 051f5de..0fecc98`), for example "Cut the parallel developer backlog row to the open work". | "Move the review rules …", part (3) (backport queued, owner, 2026-12-15) | 4 |
| I-87 | backlog row "A live-probe command" | not in the build | A backlog row. The user ran each live probe in the outside session (U1 to U12); the brief forbade `hc`, `herdr-app` and `claude` (`brief-developer.md:354-356`). | "A live-probe command, `agent-team probe`" | 0 |
| I-88 | backlog row "The orchestrator reads back the summary tab" | not in the build | A backlog row. 3 owner answers came by `AskUserQuestion` (`log.md:164`, `:227`, `:321`); no wrong answer is recorded. | "The orchestrator reads back the summary tab" | 0 |
| I-89 | `fragments/probes-no-cleanup.md` | yes | No probe ran a cleanup step in a task worktree. Review rounds 2 and 3: "`git status --porcelain` printed nothing" (`review-reviewer.md:279-280`, `:389-390`). The verdict ran its checks in copies. | none | 4 |
| I-91 | `fragments/live-facts.md`, `personas/claude-live-facts.yaml` | yes, with two wide copies | The probes U1 to U10 give versions, cores and commands (`log.md:437-441`, `:483-513`); the developer marked the `codegraph sync` cause an inference (`log.md:247-249`). Two copies wider than the probe: V1-2 (verdict note 2) and the U6 inference in the README (developer Fix round 5 note 1, at the owner's request). | "Move the review rules …", part (3) (backport queued, owner, 2026-12-15) | 4 |
| I-92 | `personas/lead-trial.yaml` rules 5 and 6 | yes | "`I-92`: the adversarial reviewer had no message in this run, so the brief went to it with no restart" (`log.md:293-297`). | "Member lifecycle in a team run", part (2) | 4 |
| I-93 | `personas/developer-done.yaml` check 7 | yes | Each of the 6 rounds: `/simplify` reviewed inline, with no agents, because the diff has no code (`report-developer.md:338`, `:488`, `:565`, `:664`, `:723`, `:812`). | none | 4 |
| I-94 | `fragments/cd-in-sequence.md` | yes, broken | At least 5 slips by 4 members (section 4.6). | "Move the review rules …", part (3) (backport queued, owner, 2026-12-15) | 4 |
| I-95 | `personas/claude-auto.yaml`, `personas/developer-done.yaml` | yes | No member other than the developer ran `/simplify`, and the developer reviewed inline. Each member note says that no refused tool stopped it. | none | 4 |
| I-96 | `personas/lead-trial.yaml` rule 20 | yes | `log.md:369-376`: "`git push origin HEAD:main`: the pre-push checks passed ... `051f5de..0fecc98  HEAD -> main`, exit 0", from the task worktree. | none | 4 |
| I-97 | backlog row "Templates for the task files of the team workflow", part (b) | not in the build | A backlog row. No rule moved between members. Verdict note 3 names a verdict brief whose ban and allowed file are in two places. | "Templates for the task files of the team workflow", part (b) | 0 |
| I-98 | `personas/developer-done.yaml` check 5 | not used | No change under `library/`; "`.agent-team/agent-team.lock` does not change" (`brief-developer.md:341-342`; report check 5, `report-developer.md:336`). | none | 2 |
| I-99 | backlog row "Templates for the task files of the team workflow", part (a) | not in the build | A backlog row. The pattern again, in a new form: the progress text "Part 3 is next" (lead ruling R15) and the copy of row 76 that B2 kept (R1-3). | "Templates for the task files of the team workflow", part (a) | 0 |
| I-100 | `personas/developer-done.yaml` check 6, `personas/lead-trial.yaml` rule 10, `personas/reviewer-trial.yaml` | yes | The developer, the reviewer and the verdict ran the line-joined search (section 4.6). The `perl -0777` command of the rule ran as written (`report-developer.md:309`). It found the stale section 7 text (developer first report note 4). | none | 2 |
| I-101 | `personas/lead-trial.yaml` rule 9 | yes | The brief named the lock file and the excluded folders (`brief-developer.md:341-353`). 1 lead ruling (R15, `log.md:114-120`) and 1 owner stop (`log.md:184-187`, two docs files) allowed a file against a limit. | none | 2 |
| I-102 | `personas/lead-trial.yaml` rule 9 | yes | The Dependents part with the lead's search (`brief-developer.md:320-342`). It missed the text that names the task (section 4.6). | none | 1 |
| I-103 | `personas/lead-trial.yaml` rule 18 | yes | Rows 76 and 125 pasted with their line numbers (`brief-developer.md:45-57`). A pasted row carried a false claim (section 4.2). | none | 1 |

For each row with at least two runs that count:

- I-3, I-9: `core candidate`, backport queued. No exception to the limits
  again. `I-9`: rule 11 now has 1 run; rule 12 has 0.
- I-4: continue the trial. 6 runs; check 6 missed R1-2, and checks 5 and
  6 missed R2-1.
- I-5: adopted; no change. 7 runs with no attribution line.
- I-7, I-10, I-13, I-25, I-83: continue until their mechanisms land (`task
  check`, `task archive`, `task clean`; design section 6.2 item 4).
- I-15, I-77, I-86, I-91, I-94: `core candidate`, backport queued. The
  slips of `I-15` (2) and `I-77` (1) fell; `I-94` had at least 5. O2 sets
  where `I-91` goes in the core.
- I-16, I-18, I-19, I-23, I-27: continue.
- I-76, I-92: continue until `restart` lands (S2b).
- I-89, I-93, I-95, I-96, I-98, I-100, I-101: continue. `I-93` gave no
  edit in a docs-only run; this is one counted run with no effect, not two.

The `core candidate` rows that wait for a backport: `I-3`, `I-9`, `I-15`,
`I-77`, `I-86`, `I-91` and `I-94` (part (3) of "Move the review rules …",
after the templates task); `I-97` and `I-99` (the templates task);
`I-32`, `I-60`, `I-75`, `I-87` and `I-88` (their backlog rows).

## 7. Decisions

Added after the decisions of the user. The owner decided these items
before the batch (hand-off, "Owner decisions of this run";
`improve-candidates-run5.md`):

| Item | Decision | Date | Action |
|---|---|---|---|
| O1 | merge the five project patches of `core:personas/claude` into one file, with the same merged prompt for each member | 2026-12-15 | `.agent-team/personas/claude.yaml`; register Files cells |
| O2 | at the backport, `I-91` goes into rule 5 (Fact vs. belief) of `library/fragments/operating-rules.md` | 2026-12-15 | backlog row "Move the review rules of the first dogfood run into the core library" |
| O3 | a member that holds the probe capability runs the probes that today only the outside session runs; on 2026-12-16 the owner chose to widen the row "A live-probe command, `agent-team probe`" in place of a new row, and C4 stays | 2026-12-15 | backlog row "A live-probe command, `agent-team probe`" |
| O4 | a core operating rule: avoid hotspot files where possible; route: the backport, with O2 | 2026-12-15 | backlog row "Move the review rules of the first dogfood run into the core library" |
| Event log | run feedback as a folder of event files, compacted with no data loss; right after this improve step, before the templates task | 2026-12-15 | new backlog row; section 7 of `docs/40-orchestrator.md` |
| Hand-off reading | the lead reads the newest hand-off at the start of a run | 2026-12-15 | `personas/lead-trial.yaml` rule 14 |
| I-104 | approved, trial (E1); retires C10 of run 2 as merged | 2026-12-16 | `personas/lead-trial.yaml` rule 9 |
| I-103 | widened, trial (E2) | 2026-12-16 | `personas/lead-trial.yaml` rule 18 |
| I-105 | approved, trial (E3) | 2026-12-16 | `personas/lead-trial.yaml` rule 9 |
| I-106 | approved, trial (E4) | 2026-12-16 | `personas/developer-done.yaml` check 6 |
| I-102 | widened, trial (E5) | 2026-12-16 | `personas/lead-trial.yaml` rule 9 |
| E6 | waits | 2026-12-16 | none |
| U11, U12 | owner exception: the docs fixes land in the improve commit | 2026-12-16 | `README.md` step 5; `docs/10-research/40-readme-probes.md` |
