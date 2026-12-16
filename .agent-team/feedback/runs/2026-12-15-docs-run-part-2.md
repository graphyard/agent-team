# Run record: 2026-12-15-docs-run-part-2

- Date: 2026-12-15 (landed, `log.md:199-203`)
- Steward task: none (R34 improve step)
- Archive: `{{team.work_dir}}/archive/2026-12-15-docs-run-part-2/`

The session outside the team wrote this record at the improve step after
the fourth dogfood run, not the process steward. The steward was in the
build, but it got no brief (R34 of
[the orchestration requirements](../../../docs/80-development/plans/2026-12-13-orchestration-requirements.md)).
The [hand-off of this run](../handoffs/2026-12-15-docs-run-part-2.md) lists
what this step does (queue item 1).

The team ran on the build of `main` at `e9fffa2`, with no local patches
(`log.md:5-9`; hand-off, "The build the team ran on"). The team used the
project personas of that commit. A trial is "in the build" in this record
when its rule text is in `.agent-team/` at `e9fffa2`. This build is the
first with the trials of the run 3 improve step: `I-100` and `I-101`
(new), and `I-77` and `I-10` (widened).

The archive is complete. It has the 11 Markdown files at the top of the
task folder and the 10 files of `probes-adversarial-reviewer/` (`cmp` exit
0 for each of the 21 files, `log.md:209-230`). This record cites the probe
files and does not quote them.

## 1. Task

- Goal: docs run part 2 (`log.md:5-6`, `:23-33`), with one change of scope
  by the owner (D1). Three parts (`brief-developer.md`, "Goal"): each
  member with recipients gets one sentence, "reply by the session name in
  the `from-name` of a message, never by the `uds:` address in `from`",
  and the send-message hook refuses a `uds:` address with a reason that
  says so; a test scans the text that Go code writes for a member with
  the deny list of `TestCoreLibraryIsGeneral`; the General core check and
  its rank move out of the core into the project fragments
  `general-core-check.md` and `general-core-rank.md`.
  [ADR 0020](../../../docs/90-decisions/0020-replies-and-general-core.md)
  records the three parts.
- Outcome: landed
- Commits: `9832a45`..`7ca31ce` (11), landed as `7ca31ce` on `main` by a
  fast-forward push from `e9fffa2` from the task worktree (`log.md:199-203`:
  "`e9fffa2..7ca31ce HEAD -> main`"). The whole diff: `50 files changed,
  728 insertions(+), 236 deletions(-)` (`git diff --shortstat e9fffa2
  7ca31ce`).
- Members: lead (opus, high), developer (sonnet, high), reviewer (opus,
  high), adversarial-reviewer (opus, high), process-steward (opus, high;
  no task in this run). The models are in `log.md:14-16`.
- First brief: 2026-12-15 17:51 -0500, sent to the developer
  (`log.md:106-108`)
- Landing: 2026-12-15 19:52 -0500 (`log.md:199`)

## 2. Measures

| Measure | Value | Source |
|---|---|---|
| Fix briefs | developer: 2 (`brief-developer-fix-1.md`, `brief-developer-fix-2.md`, each titled "Fix round" and its number). reviewer: 0 (`brief-reviewer-fix-1.md` is "Review round 2"). adversarial-reviewer: 0. | the brief files; design section 7.1 |
| Review rounds | reviewer: 2, with a limit of 3. Round 1 whole branch at `b473947`, no P0 or P1; round 2 scoped at `a0e587a`, each open ID closed, no new finding. The lead skipped a scoped round for fix round 2 (one backlog row) and named the cost (`log.md:166-169`). | `review-reviewer.md:3`, `:220`; `log.md:128-139`, `:157-163` |
| Verdicts | adversarial-reviewer: 1, with a limit of 2. Verdict 1 `merge` at `7ca31ce`, on the whole branch. | `verdict-1-adversarial-reviewer.md:177-185`; `log.md:178-189` |
| P0 findings | 0 | `findings.md` |
| P1 findings | 0 | `findings.md` |
| Findings that a developer check should have found | 1: R1-1 (check 5, docs agree: the package map row of `internal/testutil` names `10-static-analysis.md`, which did not name `CountCases`; reviewer round 1 note 3). The developer named R1-2 and V1-P2-1 in its first report and did not change them: R1-2 as an adjacent finding (`report-developer.md:178-183`), V1-P2-1 in ruling R5 (`:159-162`). Verdict 1 note 5 says that check 9 ("Clean as you go") should have reported V1-P2-1 as a finding. | reviews, verdict, report |
| Owner questions before the first brief | 1 question set (D2 to D5), after the owner's scope change D1. The first set of the lead was cancelled (section 4.1). | `log.md:66-104`; lead note 7 |
| Owner questions after the first brief | 5 stops: (1) Q1, the "Templates" backlog row against D1 (D6), asked at 18:08 and answered at 19:22, `:128-134`; (2) Q2, Q3 and the fix of R1-1 and R1-2 (D7 to D9), `:137-145`; (3) the probe of D8 by the outside session, `:143-150`; (4) Q4 and Q5 (D10, D11), `:157-161`; (5) V1-P2-1, the live probe and the landing (D12 to D14), `:184-193` | `log.md` |
| Exceptions to the limits that the user allowed | 0 | `log.md` |
| Time from the first brief to the landing | 2 h 01 min: 2026-12-15 17:51 -0500 to 19:52 -0500. The answer to Q1 came about 1 h 12 min after the question (outside session). Review round 1 ran in that time; `log.md` does not show when it ended. | `log.md:106`, `:199` |

More counts from `findings.md`, for the analysis: 8 rows. P2: 3 (R1-1,
R1-2, V1-P2-1): 2 fixed in the task with the approval of the owner (D9),
1 deferred with a backlog row at this improve step (V1-P2-1, D12). Owner
questions: 5 (R1-Q1, R1-Q2, R1-Q3, dev-Q4, dev-Q5), each closed before
the landing. The log has 14 owner decisions, D1 to D14, and 4 lead
decisions, L1 to L4. The developer wrote 9 rulings (R1 to R7, R12, R13).

The owner stops of this run, from the outside session: the outside
session relayed 6 dialogs of the lead to the owner. One dialog waited
about 1 h 12 min for the owner. The outside session cancelled the first
question set of the lead, because the owner changed the scope (D1). It
probed the hook input of a `uds:` reply live (D8, section 4.2). The
adversarial reviewer needed no restart: verdict 1 was the first verdict
of the run, and the member had no message before it (`I-92`,
`log.md:174-177`).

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

The developer wrote one count: `/simplify` on fix round 1 "cost about
269,000 subagent tokens and gave no edit" (Fix round 1 note 2).

## 3. Process notes

Each note as its member wrote it, with no change. The process steward is
the last one.

### lead

From `log.md:261-312`. The notes have no numbers. This record counts
them in order, notes 1 to 10.

> - Observation: I sent `cd` inside compound commands and once as a
>   parallel call with `git rev-parse` (I-94, I-15). The parallel
>   `git rev-parse --show-toplevel` ran before the `cd` and failed with
>   "not a git repository"; I ran it again alone. Evidence: this session,
>   the `make tools` setup. Suggested change: none to the rule; it caught
>   the slip. Destination: project.
> - Observation: my D2 question to the owner stated the planned ADR numbers
>   wrongly (0020 to 0024; the table plans 0018 to 0027). I took them from
>   a grep for `ADR 002[0-4]`, not from the table. The developer found it.
>   Evidence: `docs/40-orchestrator.md:1019-1032`; developer message of
>   17:53. Suggested change: before an option names numbers or a range from
>   a page, read the whole table (rule 18 says read the rules; it could also
>   say read the source table). Destination: project.
> - Observation: in the same session, my second parallel `cd` plus
>   `git rev-parse --show-toplevel` printed the worktree path although the
>   `cd` went to the main checkout (`I-15`). Evidence: this session, after
>   `make tools`. Suggested change: none; the rule already says to wait.
>   Destination: project.
> - Observation: I ran `git -C . rev-parse` once in the main checkout,
>   against the rule that git runs without `-C`. Evidence: this session,
>   the check of the developer tip. Suggested change: none. Destination:
>   project.
> - Observation: Q1 (the Templates row) came after the question set. My
>   search for D1 dependents covered the docs that the owner named, not the
>   backlog rows that plan later work. Evidence: report-developer.md Q1.
>   Suggested change: for a scope change that removes a rule, search the
>   backlog for the rule name before the brief. Destination: project.
> - Observation: I broke `I-77`: I sent a `python3` heredoc to edit
>   `findings.md`. Its first assert failed, so it wrote nothing; I then
>   rewrote the file with `Write`. Evidence: this session, 19:23, the
>   `AssertionError` output. Suggested change: the guard that refuses a
>   heredoc in a Bash call. Destination: core.
> - Observation: the owner changed the scope (D1) after my first question
>   set was ready, so I asked again. Evidence: the first
>   `AskUserQuestion` was rejected; the owner message added D1. Suggested
>   change: none; one set held both parts. Destination: project.
> - Observation: the `SendMessage` tool description tells the model "To
>   reply to an incoming message, copy its `from` attribute as your `to`."
>   This is the likely cause of the `uds:` replies (*inference*: the
>   `from` of a member message is the `uds:` address). Evidence: the
>   `SendMessage` schema loaded by `ToolSearch` in this session. Suggested
>   change: the A1 sentence must win over this tool text; the verdict
>   brief should ask for a check of that. Destination: core.
> - Observation: `rg` is not installed, but `I-100` (developer check 6)
>   names `rg -n -U -i` as the example. Evidence: `which rg` printed
>   nothing. Suggested change: give a `perl -0777` form in the rule, as
>   this brief does. Destination: project.
> - Observation: fragments cannot be patched (`docs/20-config-generator.md:676-683`),
>   but the owner's scope change said "patches of those fragments". The
>   question set caught it (D3). Destination: project.

The status entries of `log.md` name three more slips of the lead: a stray
file `scratch-findings-rows.md` in the task folder, removed
(`log.md:187-189`); a `cd` and two checks sent as parallel calls at the
landing (`:205-208`); and shell variables in the archive copy command,
against the rule to write literal paths (`:229-230`).

### developer

First report, from `report-developer.md:199-229`.

> 1. **Observation:** D2 and A9 of the brief gave wrong ADR numbers.
>    **Evidence:** the brief says "plans the numbers 0020 to 0024";
>    `docs/40-orchestrator.md:1019-1032` at `e9fffa2` planned 0018 to 0027, and
>    0018 and 0019 were already taken. **Suggested change:** the lead pastes the
>    current lines of a table that a decision renumbers. **Destination:**
>    project.
> 2. **Observation:** I broke `I-77`. I wrote `search.sh`, `e1.py` and `e2.py`
>    with heredocs, and made an empty `internal/testutil/count.go` with a
>    heredoc, then removed it with `rm -f` and wrote it with `Write`. I also ran
>    a no-op `mv /dev/null /dev/null`. **Evidence:** my first Bash calls of the
>    task. **Suggested change:** the guard that the `I-77` row names, which
>    refuses a heredoc in a Bash call. **Destination:** core.
> 3. **Observation:** the edits of `internal/resolve/handoffs_test.go` and of
>    the mutation script failed once each, because I typed old text from memory
>    of the code. **Evidence:** `String to replace not found`; `old text found
>    0 times`. **Suggested change:** none needed; both failed loudly.
>    **Destination:** unsure.
> 4. **Observation:** the harness asks for a `Co-Authored-By:` trailer, and the
>    team rules forbid it. I followed the team rules. **Evidence:** the system
>    reminder of the session against "Commit messages". **Suggested change:**
>    turn the trailer off in the member settings. **Destination:** core.
> 5. **Observation:** the order "`/simplify`, then commit" of
>    `.claude/rules/workflow.md` does not fit a task with three logical commits
>    that share golden files. I committed each part after `make check` and ran
>    `/simplify` once on the branch. **Evidence:** `be6185e`. **Suggested
>    change:** say that one run over the branch before the report is enough.
>    **Destination:** project.
> 6. **Observation:** no permission prompt, refused tool or open dialog stopped
>    me.

Fix round 1, from `report-developer.md:312-334`.

> 1. **Observation:** a search pattern of the brief matches the old and the new
>    sentence, so it cannot show that the old one is gone. **Evidence:**
>    `never\s+by\s+the\s+.?uds:.?\s+address` has 18 hits before and after.
>    **Suggested change:** a brief gives a pattern of the old text only.
>    **Destination:** project.
> 2. **Observation:** `/simplify` on a small fix (one sentence, one test case,
>    docs) cost about 269,000 subagent tokens and gave no edit. **Evidence:** the
>    usage of the four reviewers: 49291, 63287, 73384 and 82598. **Suggested
>    change:** a fix round with such a diff uses one reviewer, or none.
>    **Destination:** project.
> 3. **Observation:** I broke `I-94`: one command started with a plain
>    `cd <scratchpad> && ...`, and the shell went back to the main checkout. No
>    later command ran in the wrong folder. **Evidence:** `Shell cwd was reset to
>    /home/david-waltermire/git/graphyard/agent-team-dogfood`. **Suggested
>    change:** the guard that refuses such a command. **Destination:** core.
> 4. **Observation:** two changes touched the same two files, and `git add -p` is
>    interactive, so I staged hunks with a script. **Evidence:**
>    `/tmp/claude-1000/s/487508489069/scratchpad/stage_hunks.py`. **Suggested
>    change:** none needed. **Destination:** unsure.
> 5. **Observation:** no permission prompt, refused tool or open dialog stopped
>    me.

Fix round 2, from `report-developer.md:377-379`.

> None new. No permission prompt, refused tool or open dialog stopped me.

### reviewer

Round 1, from `review-reviewer.md:189-218`.

> 1. **Observation:** I broke trial `I-94` twice. I sent `cd <scratchpad> && ...`
>    as one command. The shell went back to the start folder, the main
>    checkout. Later commands did not run in the wrong folder, because I
>    checked the next result.
>    **Evidence:** the tool results said "Shell cwd was reset to
>    /home/david-waltermire/git/graphyard/agent-team-dogfood" after my
>    `awk`/`grep` and `diff` commands.
>    **Suggested change:** none beyond the rule. A guard that refuses a plain
>    `cd` inside a compound command would make the rule hold.
>    **Destination:** core.
> 2. **Observation:** the brief asks me to check the prompts with
>    `agent-team explain`, but `explain` leaves out the Hand-offs section, so
>    it cannot show A1. I used the goldens.
>    **Evidence:** `grep -n -i 'Hand-offs\|session name\|SendMessage' explain/after-developer.txt`
>    printed nothing.
>    **Suggested change:** when a criterion touches the Hand-offs section, the
>    brief names the goldens as the proof, not `explain`.
>    **Destination:** project.
> 3. **Observation:** the developer checks should have found R1-1. The check
>    "docs agree" of the definition of done looked at the design pages of the
>    behavior. It did not look at the package map row of the changed test
>    helper package.
>    **Evidence:** `report-developer.md:116` ("5 Docs agree | done").
>    **Suggested change:** the "docs agree" check walks the package map row of
>    each package that the diff touches, test helpers included.
>    **Destination:** project.
> 4. **Observation:** no permission prompt, refused tool or open dialog
>    stopped me.

Round 2, from `review-reviewer.md:327-345`.

> 1. **Observation:** the fix brief gave the probe result of D8 word for
>    word, and the developer brief named the exact object for the test. So I
>    could check "one case is exactly the probe object" by comparing the two,
>    with no need to reach the outside session.
>    **Evidence:** `brief-developer-fix-1.md:36` and
>    `internal/claude/hook_test.go:220-223`.
>    **Suggested change:** none. Keep this practice for live facts that a
>    member cannot reproduce.
>    **Destination:** project.
> 2. **Observation:** I waited for the background checks with a `sleep` loop
>    in a foreground command, against the harness advice not to poll.
>    **Evidence:** my command `while ! grep -q '^exit ' make-check-r2.txt; do sleep 10; done`.
>    **Suggested change:** none. The harness sends a notice when the command
>    ends.
>    **Destination:** unsure.
> 3. **Observation:** no permission prompt, refused tool or open dialog
>    stopped me.

### adversarial-reviewer

Verdict 1, from `verdict-1-adversarial-reviewer.md:187-222`. The notes
have no numbers. This record counts them in order, notes 1 to 6.

> - **Observation:** A plain `cd` inside a compound command reset my shell to
>   the start folder twice, so the next command ran in the main checkout.
>   **Evidence:** "Shell cwd was reset to
>   /home/david-waltermire/git/graphyard/agent-team-dogfood" after
>   `cd $S/tip && $S/at-tip explain ...` and after `cd $S/tip && grep ...`. Both
>   commands were read-only, so nothing changed. **Suggested change:** none to
>   the rule (I-94 already says to use a subshell); I broke it. A hook that
>   refuses a compound `cd` outside the working folders would catch it.
>   **Destination:** project.
> - **Observation:** In my first batch, I sent `cd '<worktree>'` and
>   `git rev-parse --show-toplevel` as parallel calls, and `rev-parse` ran in the
>   old folder (it printed the main checkout). **Evidence:** the first
>   `rev-parse` printed `/home/david-waltermire/git/graphyard/agent-team-dogfood`.
>   **Suggested change:** none; I-15 says this. I re-ran it alone, and it
>   printed the worktree. **Destination:** project.
> - **Observation:** The developer brief and my brief differ on two owner
>   decisions (the D7 sentence and the D2 numbers: 0020 to 0024 become 0021 to
>   0025, against 0018 to 0027 become 0021 to 0030). My brief says the owner
>   decision wins, and the code follows it. **Evidence:**
>   `brief-developer.md:42-43,102-103` against
>   `brief-adversarial-reviewer.md:38-40,55-57`. **Suggested change:** when an
>   owner decision changes an acceptance criterion, the lead also edits the
>   criterion in the developer brief, or adds a fix section that names it, so
>   the two briefs do not state two rules. **Destination:** project.
> - **Observation:** `agent-team explain` does not print the section Hand-offs,
>   so it cannot show the D7 sentence. I used the goldens for that.
>   **Evidence:** `grep -c 'from-name'` on the eight explain outputs: 0 each.
>   **Suggested change:** say in the brief template that `explain` shows the
>   persona prompt without Hand-offs, and that the goldens show the Hand-offs.
>   **Destination:** core.
> - Finding V1-P2-1 is older than this task. The step that should have reported
>   it is the developer check of "Clean as you go" when it moved `countCases`
>   to `testutil`.
> - No permission prompt, refused tool or open dialog stopped me.

### process-steward

No brief in this task (R34). No notes.

## 4. Analysis

The run took 2 fix rounds, 2 review rounds and 1 verdict, with no
exception to the limits and no P0 or P1 finding. The run before took 7
fix rounds, 5 review rounds and 3 verdicts. The cost of this run came from
the owner questions: 5 owner questions, 3 of them from one scope change
(section 4.1). Each P2 was small: a docs line (R1-1), a fact of Claude Code
(R1-2), and an older copy of a test helper (V1-P2-1).

### 4.1 The scope change of the owner (D1)

**What happened.** The run started on the scope of the backlog: the
`uds:` reply and the scan of the text that Go code writes
(`log.md:23-33`). The lead wrote its first question set. Before the owner
answered it, the owner added D1: move the General core check and its rank
out of the core. This reverses D18 of the run before (`log.md:68-75`). The
outside session cancelled the first set, and the lead asked again with one
set that held both parts (lead note 7). The brief grew from two parts to
three (`brief-developer.md`, "Goal").

**The cost.** The direct work was small: one commit (`450289e`), two
project fragments, three persona patches and the lock file, and part of
ADR 0020. The follow-on cost was larger. The backlog row "Templates for
the task files of the team workflow" (`40-backlog.md:78`) still said that
the core brief template holds the General core check. That one row
caused:

- 3 of the 5 owner questions: Q1 (D6), Q4 (D10) and Q5 (D11);
- part of fix round 1 (R1-Q1, `a0e587a`) and all of fix round 2 (one line
  of the backlog, `7ca31ce`);
- the longest owner wait of the run: Q1 waited about 1 h 12 min
  (18:08 to 19:22 in `log.md`).

The owner message also said "patches of those fragments", and fragments
cannot be patched (`docs/20-config-generator.md:676-683`). The question
set caught it, and D3 named two project fragments that the persona
patches include (lead note 10).

**Why the copy was found late.** The lead searched for the dependents of
D1 in the docs that the owner named, not in the backlog rows that plan
later work (lead note 5). The developer's line-joined search of `I-100`
found the row before the review (report, Q1, and "Trials": "The joined
search found the `quality.md` 'one home' sentence area and Q1"). So the
trial worked, but only after the first brief. This is the pattern of
`I-99` of the run before, "a changed rule with copies left elsewhere": a
change removes a rule, and a copy stays in a file that the first search
did not cover. Here the copy cost owner questions and not a P1, because
the search of `I-100` found it before a review did.

**What would have cut it.** The lead's note: "for a scope change that
removes a rule, search the backlog for the rule name before the brief"
(lead note 5). The Dependents field of the templates task (`I-99`) will
hold this rule. Until then, `I-101` asks the lead to name the copies "that
the search of the Dependents part found", but no rule says that the lead's
search covers the whole repository. The candidates of this improve step
hold the interim rule.

### 4.2 The reply to a `uds:` address (D13)

D13 asks this record to count the `uds:` replies that the hook refuses,
and to check whether the new sentence wins over the text of the
`SendMessage` tool: "To reply to an incoming message, copy its `from`
attribute as your `to`." (lead note 8; developer first report, "Open
questions"; finding R1-2).

**This run cannot answer the second part.** The team ran on `e9fffa2`.
That build has the old hook, which refuses a `uds:` address with the old
reason, and no reply sentence. The sentence and the new reason landed with
the run, at `7ca31ce`. The next run is the first one with them.

**The count.** 0 refused `uds:` replies in this run. The evidence:

- No status entry of `log.md` names a refused message.
- Each member note says that nothing was refused: developer first report
  note 6, Fix round 1 note 5 and Fix round 2; reviewer round 1 note 4 and
  round 2 note 3; the last note of verdict 1.
- The lead replied by session name to a message whose sender was a
  `uds:` address (`log.md:109-118`), and again after a reminder that said
  "reply via SendMessage to the `from=` address" (`:137-140`).

One fact makes the count weaker: the lead added "Reply to me by session
name" to its messages by hand (`verdict-1-adversarial-reviewer.md`, "Not
checked"). So the members of this run had a rule from the lead in each
message.

The count over the runs: run 2 had 2 refused replies, both by the
adversarial reviewer (D5, the two transcripts of `log.md:86-97`). Run 3
had 0, and the lead noted one received message with a `uds:` sender
(`archive/2026-12-15-general-core/log.md:90`). Run 4 had 0.

**The live probe.** The outside session first read the two transcripts of
run 2 (D5). They show two recorded forms of the input, and not which form
reaches the hook. Then it probed live on 2026-12-15 with Claude Code
2.1.348: a scratch session `at-test-udsprobe` with a logging hook
(`log.md:147-150`, D8). The `PreToolUse` input holds both forms in one
object: `to`, `message` and `summary` of the model, and `type`,
`recipient`, `recipient_kind: session` and `content`. The hook refused the
call. Section 4 of `docs/35-member-messages.md` records it (`dfa25d1`), and
the test case "merged form of Claude Code 2.1.348" of `TestHookScriptUDS`
uses the probed object (report, Fix round 1). The lead session ran Claude
Code 2.1.346 (`log.md:146`).

**For the next run record.** Count the refused `uds:` replies again, and
say whether the lead still adds its own line about session names to each
message. When it does, the count does not show the effect of the sentence
alone.

### 4.3 The trials of the run 3 improve step

- **`I-100` (new).** Used by each member. The developer ran the
  line-joined search for 8 patterns before and after, with the command and
  the hits (`report-developer.md:124-142`); the reviewer ran it for 9
  patterns (`review-reviewer.md:87-99`); the verdict for 7
  (`verdict-1-adversarial-reviewer.md:137-140`). It found Q1 and the
  sentence in `quality.md` (developer "Trials"). Two gaps: `rg` is not
  installed, so the example of the rule fails (lead note 9; each brief
  gave a `perl -0777` form, `brief-developer.md:174-180`); and a pattern
  that matches the old and the new text cannot show that the old text is
  gone (developer Fix round 1 note 1).
- **`I-101` (new).** Neutral: "The limits named the excluded folders, and
  the brief named the lock file. I needed no file in an excluded folder"
  (developer "Trials"). No lead ruling allowed a file against a limit.
- **`I-77` (widened).** 5 writes against the rule by 2 members, against 5
  by 2 in run 3 and 9 by 3 in run 2. The developer wrote three scratchpad
  scripts and one worktree file (`internal/testutil/count.go`, empty, then
  removed and written with `Write`) with heredocs (first report note 2).
  The lead sent a `python3` heredoc to edit `findings.md`; its first assert
  failed, so it wrote nothing (lead note 6). The script form worked: "the
  replace scripts fail on a missing old text, which caught three stale
  mutants" (developer "Trials").
- **`I-10` (widened).** 10 probe files in 1 folder, against 31 in run 3
  and 726 in run 2 (`log.md:209-217`). The copies of the base and the tip
  were in the scratchpad (`verdict-1-adversarial-reviewer.md:9-11`). The
  verdict ran `CI=1 make check` in a `git archive` copy after `make tools`
  ("check exit 0", `:133-134`), as the widened rule asks.
- **`I-15` and `I-94`.** Each member broke one of them at least once.
  `I-15`: 4 slips by 2 members, a `cd` and a check in parallel calls (lead
  notes 1 and 3, `log.md:205-208`; verdict 1 note 2). `I-94`: at least 6
  slips by 4 members, a plain `cd` in a compound command (lead note 1,
  which gives no count; developer Fix round 1 note 3; reviewer round 1 note
  1, twice; verdict 1 note 1, twice). Each slip was found by its check,
  and no note reports a command that changed a wrong folder.

### 4.4 Other causes

1. **Numbers from a grep, not from the table.** Lead note 2, developer
   first report note 1, verdict 1 note 3. The D2 question named the planned
   ADR numbers 0020 to 0024 from a grep for `ADR 002[0-4]`; the table
   planned 0018 to 0027. The developer found it 2 minutes after the brief
   (`log.md:109-118`). The lead corrected it by a ruling, but did not edit
   A9 of the developer brief, so the developer brief and the verdict brief
   stated two rules (verdict 1 note 3). The developer adds that the plan
   reserves numbers for unwritten ADRs, so each new ADR outside the plan
   renumbers the table (report, "Open questions").
2. **`/simplify` on a small diff.** Developer Fix round 1 note 2 (about
   269,000 subagent tokens, no edit, for one sentence, one test case and
   docs) and first report note 5 (one run over the branch, not one before
   each commit). Run 3 had two notes of the same kind, and run 2 one.
3. **`agent-team explain` does not show the Hand-offs section.** Reviewer
   round 1 note 2 and verdict 1 note 4. Both used the goldens to check the
   sentence.
4. **The docs check of a moved helper.** Reviewer round 1 note 3 (R1-1:
   check 5 did not walk the package map row of `internal/testutil`) and
   verdict 1 note 5 (V1-P2-1: check 9 did not report the two older copies
   of `countCases`).
5. **The attribution trailer.** Developer first report note 4: the
   harness asks for a `Co-Authored-By:` trailer, and the team rules forbid
   it. The developer followed the team rules (0 attribution lines in the
   11 commits). Run developer-report-name had the same note.
6. **Lint after the tests.** The definition of done of the first report:
   "lint found 7 issues in the new test, fixed"
   (`report-developer.md:120`). It is not a process note this time.

The candidates for the owner batch of this improve step, ranked, are in
the scratch file of the outside session, not in this record. The owner
decides them in one batch (R34).

## 5. Proposals

This record adds no register row. The notes wait for the owner batch of
this improve step. The owner decision D12 adds a backlog row for V1-P2-1
("Use one test helper to count the cases of a test loop").

## 6. Trial evidence

The table has each register row in `trial`, `core candidate` or
`adopted` before this improve step. A row counts a run only when its rule
text was in the build and the task used it. No row moved to the core in
this run. The run moved core text the other way: the General core check
and its rank left the core (D1). They have no register row.

| Register ID | Rules or files | Used in this task | Evidence: a quote, or why not used | Backlog row and part | Runs that count |
|---|---|---|---|---|---|
| I-3 | `personas/lead-trial.yaml` rules 1 to 7 | yes | `findings.md`: 8 rows, each with a status. Rule 4 and the verdict limit: 2 review rounds and 1 verdict, no exception. Rule 6: no stop on the same kind. Rule 7: "No P0 or P1 open or only claimed; each P2 closed or deferred" (`log.md:194-198`). | "Move the review rules of the first dogfood run into the core library", part (3) | 7 |
| I-4 | `personas/developer-done.yaml` | yes | The table "Definition of done" in the first report (`report-developer.md:110-122`) and in Fix round 1 (`:269-281`). Check 5 missed R1-1 (reviewer round 1 note 3); check 9 did not report V1-P2-1 as a finding (verdict 1 note 5). | "Move the review rules …", part (4) | 5 |
| I-5 | `fragments/commit-messages.md`, `personas/claude-commits.yaml` | yes | 0 attribution lines in the 11 commits (`git log --format=%B e9fffa2..7ca31ce`); developer check 8: "`git log` has 0 hits for `co-authored`, `generated with`, `claude code`" (`report-developer.md:121`). | none | 6 |
| I-7 | `personas/lead-trial.yaml` rule 13 | not used | No light check: the run landed on verdict 1 on the whole branch. | none | 3 |
| I-9 | `personas/lead-trial.yaml` rules 9 to 12 | yes, rules 9 and 10 | Rule 9: the edge cases and L1 to L4 before the first brief (`log.md:35-64`). Rule 10: a "Same kind" part in both fix briefs (`brief-developer-fix-1.md:63`, `brief-developer-fix-2.md:25`). Rules 11 and 12 not used. | "Move the review rules …", part (3) | 6 |
| I-10 | `personas/lead-trial.yaml` rule 8, `personas/adversarial-reviewer-trial.yaml` | yes | 10 probe files in 1 folder, `test -L`, the `find` checks, `-delete` and `rmdir` (`log.md:209-232`). Copies in the scratchpad; `CI=1 make check` in a `git archive` copy after `make tools` (`verdict-1-adversarial-reviewer.md:9-11`, `:133-134`). | none | 4 |
| I-13 | `personas/lead-trial.yaml` rule 8 (the copy, the archive check, the last copy) | yes | `log.md:209-230`: 11 Markdown files and 10 probe files copied, `cmp` exit 0 for each of the 21 files, the two `ls -A`, the process notes headings counted. | none | 4 |
| I-14 | `personas/process-steward.yaml`: `Bash(git add:*)`, `Bash(git commit:*)` | not used | The steward had no task (R34). | none | 0 |
| I-15 | `fragments/cd-in-sequence.md`, `personas/claude-cd-in-sequence.yaml` | yes, broken | 4 slips by 2 members: lead notes 1 and 3, `log.md:205-208` ("I sent the `cd` to the worktree and the two checks as parallel calls again"), verdict 1 note 2. Each found by its check. | "Move the review rules …", part (3) (backport queued, owner, 2026-12-15) | 4 |
| I-16 | `personas/lead-trial.yaml` rule 14 | yes | `log.md:10-13`: "Rule 14: no task folder with this ID existed ... Nothing to clean up." | none | 4 |
| I-18 | `personas/lead-trial.yaml` rule 15 | not shown | The owner chose fixes in the task for two P2 (D9). `log.md:137-145` does not record the cost that the question stated. | none | 2 |
| I-19 | `personas/lead-trial.yaml` rule 16 and `Bash(date:*)` | yes | Start facts (`log.md:5-21`); 14 status entries, each with a time, in order from 17:23 to 19:53; no note of a time not from `date`. | none | 4 |
| I-23 | `personas/lead-trial.yaml` rules 5, 8 and 17 | yes | 4 round files, each with its kind and number in the title: 2 "Fix round", 1 "Review round", 1 verdict. | "Backport `I-23`" | 4 |
| I-25 | `personas/lead-trial.yaml` rule 13 item d and rule 19 | yes, rule 19 | Rule 19: `make tools` in the new worktree (`log.md:20-21`). Rule 13 item d: no light check. | none | 4 |
| I-26 | `personas/lead-trial.yaml` rule 18 | yes | The D2 question offered the user options for an ADR (`log.md:76-79`). The number of the new ADR was right, but the planned numbers came from a grep, not from the table: "rule 18 says read the rules; it could also say read the source table" (lead note 2). | none | 1 |
| I-27 | `personas/lead-trial.yaml` rule 17 | yes | Each hand-off names the start tip, for example `log.md:106-108`, `:151-152`, `:164-165`. | none | 4 |
| I-32 | backlog row "`agent-team explain` in a worktree" | not in the build | A backlog row. The verdict ran `agent-team explain` with the base and tip binaries in the base and tip copies (`verdict-1-adversarial-reviewer.md:128-130`). | "`agent-team explain` in a worktree" | 0 |
| I-36 | `fragments/task-file-kinds.md` and the table of design section 7.1 | not used | No change of a task file kind. | none | 1 |
| I-42 | `docs/80-development/50-process-feedback.md` section 5 | not in the build | A design page, not a prompt or a setting. | none | 0 |
| I-60 | backlog row "`agent-team explain` in a worktree" | not in the build | A backlog row. See `I-32`. | "`agent-team explain` in a worktree" | 0 |
| I-75 | backlog row "A reviewer reads its brief, the diff and the design pages first" | not in the build | A backlog row. The verdict brief gave no review, `findings.md` or `log.md`. | "A reviewer reads its brief, the diff and the design pages first" | 0 |
| I-76 | `personas/lead-trial.yaml` rule 5 | not used | No restart: the run had 1 verdict, and the member had no message before it (`log.md:174-177`). | "Member lifecycle in a team run", part (2) | 2 |
| I-77 | `fragments/file-writes.md`, `personas/claude-file-writes.yaml` | yes, broken | 5 writes against the rule by 2 members (section 4.3): 3 scratchpad scripts and 1 worktree file of the developer (first report note 2), 1 task file of the lead that wrote nothing (lead note 6). The script form caught three stale mutants (developer "Trials"). | "Move the review rules …", part (3) (backport queued, owner, 2026-12-15) | 3 |
| I-82 | `personas/claude-auto.yaml` (`Bash(go clean*)`) | not used | No member ran `go clean`, and no light check ran `scripts/check-commit.sh`. | none | 0 |
| I-83 | `personas/lead-trial.yaml` rule 8 | yes | `log.md:209-218`: 10 probe files copied to the archive, `cmp` exit 0 for each. | none | 3 |
| I-86 | `fragments/commit-messages.md`, `personas/claude-commits.yaml` | yes | No process word in the 11 commit messages (`git log --format=%B e9fffa2..7ca31ce`), for example "Record the hook input of a reply to a uds: address". | "Move the review rules …", part (3) (backport queued, owner, 2026-12-15) | 3 |
| I-87 | backlog row "A live-probe command" | not in the build | A backlog row. The live probe of D8 ran outside the team, in a scratch session with a logging hook (`log.md:147-150`). The verdict did not check the D7 sentence live: "It needs `hc` and a live team" ("Not checked"). | "A live-probe command, `agent-team probe`" | 0 |
| I-88 | backlog row "The orchestrator reads back the summary tab" | not in the build | A backlog row. The outside session relayed 6 dialogs of the lead; one waited about 1 h 12 min for the owner; no wrong answer is recorded. | "The orchestrator reads back the summary tab" | 0 |
| I-89 | `fragments/probes-no-cleanup.md` | yes | No probe ran a cleanup step in a task worktree. Review rounds 1 and 2: "After the run, `git status --porcelain` printed nothing" (`review-reviewer.md:27`, `:245-247`). The verdict ran its checks in copies. | none | 3 |
| I-91 | `fragments/live-facts.md`, `personas/claude-live-facts.yaml` | yes | D5 and D8 give their sources: the transcript files and tool use IDs, and the scratch session with Claude Code 2.1.348 (`log.md:86-97`, `:147-150`). The developer and the verdict mark the cause of the `uds:` replies as an *inference*. No claim wider than its probe. | "Move the review rules …", part (3) (backport queued, owner, 2026-12-15) | 3 |
| I-92 | `personas/lead-trial.yaml` rules 5 and 6 | yes | "sent to `default-adversarial-reviewer-5e379c`, which had no message in this run (I-92)" (`log.md:174-177`). No later verdict, so no restart. | "Member lifecycle in a team run", part (2) | 3 |
| I-93 | `personas/developer-done.yaml` check 7 | yes | First report: lint, `/simplify` once on the branch, `make check` (`report-developer.md:120`). Fix round 1: `/simplify` with four agents, about 269,000 subagent tokens, no edit (Fix round 1 note 2). Fix round 2: no `/simplify`, ruling R12. | none | 3 |
| I-94 | `fragments/cd-in-sequence.md` | yes, broken | At least 6 slips by 4 members (section 4.3), for example reviewer round 1 note 1: "I sent `cd <scratchpad> && ...` as one command. The shell went back to the start folder". | "Move the review rules …", part (3) (backport queued, owner, 2026-12-15) | 3 |
| I-95 | `personas/claude-auto.yaml`, `personas/developer-done.yaml` | yes | Only the developer ran `/simplify`. Each member note says that no refused tool stopped it. | none | 3 |
| I-96 | `personas/lead-trial.yaml` rule 20 | yes | `log.md:199-203`: "`git push origin HEAD:main` printed `pre-push: exit 0` ... `e9fffa2..7ca31ce HEAD -> main`", from the task worktree. | none | 3 |
| I-97 | backlog row "Templates for the task files of the team workflow", part (b) | not in the build | A backlog row. No rule moved between members. Verdict 1 note 3 names two briefs that stated two rules; that is a stale criterion, not a contract split across two personas. | "Templates for the task files of the team workflow", part (b) | 0 |
| I-98 | `personas/developer-done.yaml` check 5 | yes | "`agent-team validate` prints `ok core:teams/default`" after `agent-team lock` (`report-developer.md:45`); the lock committed with the `library/` change. No `validate` failure for the lock. | none | 2 |
| I-99 | backlog row "Templates for the task files of the team workflow", part (a) | not in the build | A backlog row. The pattern again: the "Templates" row kept the General core check that D1 removed. It caused Q1, Q4 and Q5 and fix round 2 (section 4.1). The search of `I-100` found it before the review. | "Templates for the task files of the team workflow", part (a) | 0 |
| I-100 | `personas/developer-done.yaml` check 6, `personas/lead-trial.yaml` rule 10, `personas/reviewer-trial.yaml` | yes | The developer, the reviewer and the verdict ran the line-joined search with the command and the hits (section 4.3). "The joined search found the `quality.md` 'one home' sentence area and Q1" (developer "Trials"). The example `rg` is not installed (lead note 9). | none | 1 |
| I-101 | `personas/lead-trial.yaml` rule 9 | yes | "neutral. The limits named the excluded folders, and the brief named the lock file" (developer "Trials"). No lead ruling or owner stop allowed a file against a limit. | none | 1 |

For each row with at least two runs that count:

- I-3, I-9: the owner queued their backport on 2026-12-15 (part (3) of
  the backlog row "Move the review rules of the first dogfood run into
  the core library", right after the templates task), so the register
  sets them to `core candidate`. They stay in `.agent-team/` until it
  lands.
  No exception to the limits in this run, against 3 in each of the two
  runs before.
- I-4: continue the trial. 5 runs; check 5 missed R1-1, and check 9 did
  not report V1-P2-1.
- I-5: adopted; no change. 6 runs with no attribution line.
- I-7, I-10, I-13, I-25, I-83: continue until their mechanisms land (`task
  check`, `task archive`, `task clean`; design section 6.2 item 4).
  `I-10` shows its effect again: 10 probe files, against 31 and 726.
- I-15, I-77, I-86, I-91, I-94: the owner queued their backport on
  2026-12-15, after the templates task (section 7 of the
  [orchestrator design](../../../docs/40-orchestrator.md#7-delivery-order);
  part (3) of the backlog row above). The register sets them to `core
  candidate` (section 8.2 step 4). They stay in `.agent-team/` until the
  backport lands. The slips of `I-15`, `I-94` and `I-77` did not fall
  (section 4.3); the backport task may add a guard for heredocs and plain
  `cd`.
- I-16, I-18, I-19, I-23, I-27: continue. `I-19` had no time slip again.
- I-76, I-92: continue until `restart` lands (S2b). This run needed no
  restart, because it had 1 verdict.
- I-89, I-93, I-95, I-96, I-98: continue. Each was used as written.
  `I-93`: the cost of `/simplify` on a small fix is a candidate of this
  step.

The `core candidate` rows that wait for a backport: `I-3`, `I-9`, `I-15`, `I-77`,
`I-86`, `I-91` and `I-94` (part (3) of "Move the review rules …", after
the templates task); `I-97` and `I-99` (the templates task); `I-32`,
`I-60`, `I-75`, `I-87` and `I-88` (their backlog rows).

## 7. Decisions

Added after the decisions of the user.

| Item | Decision | Date | Action |
|---|---|---|---|
| D12 | owner decision of the run | 2026-12-15 | backlog row "Use one test helper to count the cases of a test loop" |
| I-93 | widened, trial (N5) | 2026-12-15 | `personas/developer-done.yaml` check 7 |
| I-100 | widened, trial (M3: the `perl -0777` command) | 2026-12-15 | `personas/developer-done.yaml` check 6 |
| I-102 | approved, trial (M1) | 2026-12-15 | `personas/lead-trial.yaml` rule 9 |
| I-103 | approved, trial (M2) | 2026-12-15 | `personas/lead-trial.yaml` rule 18 |
| C6 | not approved; waits | 2026-12-15 | none |
| I-3, I-9 | backport queued (lead rules and verdict gate), `core candidate` | 2026-12-15 | register only |
| I-15, I-77, I-86, I-91, I-94 | backport queued (Claude rules), `core candidate` | 2026-12-15 | register only |
