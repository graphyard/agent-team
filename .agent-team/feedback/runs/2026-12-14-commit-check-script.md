# Run record: 2026-12-14-commit-check-script

- Date: 2026-12-14 (landed, `log.md:196-205`)
- Steward task: 2026-12-14-commit-check-script-process
- Archive: `{{team.work_dir}}/archive/2026-12-14-commit-check-script/`

The archive is not complete. It has only the 12 Markdown files at the top
of the task folder. The probe folders `probes-reviewer/` and
`probes-adversarial-reviewer/` were deleted at cleanup, so the evidence
files that the two reviewers cite are missing:

- `review-reviewer.md` names 22 probe files: `make-test.log`,
  `make-lint.log`, `make-mdlint.log`, `p1-porcelain-quoting.out`,
  `p3-hook-sources-before-refusal.sh`, `p4-mutants.py`, `p4-mutants.out`,
  `p5-busybox-ash-v.out`, `p6-race-count5.out`, `p7-npm-compile-cache.sh`,
  `p7-npm-compile-cache.out` and `e2e.out` (round 1), and
  `r2-make-test.log`, `r2-make-lint.log`, `r2-make-mdlint.log`,
  `p3-round2.out`, `p7-round2-npm-compile-cache.sh`,
  `p8-e2e-outside-files.sh`, `p8-e2e-outside-files.out`,
  `p8-e2e-quiet.out`, `p9-round2-mutants.py` and `p9-round2-mutants.out`
  (round 2).
- `verdict-1-adversarial-reviewer.md` names 17 probe files in its "Probe
  index": `e2e.sh`, `e2e.out`, `e2e-newer-files.txt`, `args.sh`,
  `args.out`, `forced-removal.sh`, `forced-removal.out`,
  `tmpdir-names.sh`, `tmpdir-names.out`, `mutants.sh`, `mutants.out`,
  `signal-in-cleanup.sh`, `signal-in-cleanup.out`, `make-test.out`,
  `make-lint.out`, `make-fmt-check.out` and `race-count5.out`.

The counts are the file names in backticks with the extensions `.out`,
`.sh`, `.py`, `.log` and `.txt`, less `clean-env.sh`, `mdlint.log` and
`trim.txt`, which are not probe files. The lead's note 30 of the task
`2026-12-12-developer-report-name-process` gives 23 files for the
verdict. The lead counted wrong: at the cleanup, the lead deleted 17
files in `probes-adversarial-reviewer/` and 26 files in
`probes-reviewer/`, each by name, with `rm -f` commands of 2026-12-14
that are not archived (`brief-process-steward-fix-1.md` of the `-process`
task, section "A fact from the lead: the count of 23"). *Inference:*
`probes-reviewer/` held 4 files that `review-reviewer.md` does not name.

The task was landed and cleaned up while the task
`2026-12-12-developer-report-name-process` was open, so its landing and
cleanup are in the archived `log.md` of that task (`log.md:920-931`), and
not in the `log.md` of this task.

The commit ids in this record are the ids that the archive gives, for
example `8772ef7`, `64abdc6` and `af1450f`. They are not on the new `main`:
the owner rebased the commits of this task and of the task
`2026-12-12-developer-report-name-process` onto `1a8788b`, and `main` is
now `374f324` (`git merge-base --is-ancestor af1450f 374f324` fails).

## 1. Task

- Goal: "Build one script that runs the checks of a given commit in a
  fresh, isolated checkout, so that a person or an agent can check a
  commit without running the checks in a worktree that someone else can
  write." (`brief-developer.md:19-21`)
- Outcome: landed
- Commits: `8772ef7`..`af1450f` (7), landed as `af1450f` on `main` by a
  fast-forward push from `35204d0` (`log.md:196-202`; `git log --oneline
  35204d0..af1450f` prints 7 lines). The whole diff: `7 files changed,
  1389 insertions(+), 30 deletions(-)` (`git diff --stat 35204d0
  af1450f`).
- Members: lead (opus, high), developer (sonnet, medium), reviewer
  (sonnet, medium, or opus, high: see below), adversarial-reviewer (opus,
  high). The models come from the session folders of the main checkout,
  not from the archive. The herdr state of the session
  `default-20261213-064555-4fc9` changed on 2026-12-14, so the team ran
  in it. A later build, `default-20261213-155741-e55f`, has the same
  prompts for each member, but gives the reviewer opus, high. The archive
  does not say which build the reviewer ran.
- First brief: 2026-12-14, no time (`log.md:29`: "Wrote
  `brief-developer.md`.")
- Landing: 2026-12-14, no time (`log.md:196-202`)

## 2. Measures

| Measure | Value | Source |
|---|---|---|
| Fix briefs | developer: 3 (`brief-developer-fix-1.md` to `brief-developer-fix-3.md`, titles "Fix round 1" to "Fix round 3"). reviewer: 0 (`brief-reviewer-fix-1.md` has the title "Review round 2", so it counts in no measure). adversarial-reviewer: 0. | the brief files; design section 7.1 |
| Review rounds | reviewer: 2. Round 1 whole branch at `9f413f1`, not ready to merge. Round 2 scoped to the fixes of Fix round 2 at `64abdc6`, ready to merge for the fixes. | `review-reviewer.md:3-12`, `:208-218` |
| Verdicts | adversarial-reviewer: 1, merge, whole task branch at `64abdc6`. | `verdict-1-adversarial-reviewer.md:4-9`, `:160-162` |
| P0 findings | 0 | `findings.md` |
| P1 findings | 3 (review 1: R1-1; verdict 0). The other 2 come from the open questions of the developer: D-1 and D-2. | `findings.md:8-9`, `:13` |
| Findings that a developer check should have found | 2: R1-1, by the acceptance run (AC7), which ran with `TMPDIR` set to `/tmp`, where a `node-compile-cache` already was (`review-reviewer.md:197-205`); V1-1, by check 2 of the definition of done (mutants): no mutant removed the `trap` line of `finish` (`verdict-1-adversarial-reviewer.md:205-213`). The verdict says that V1-2 needed one more argument form in the edge cases of the brief, so it is not counted for the developer. | `review-reviewer.md`, `verdict-1-adversarial-reviewer.md` |
| Owner questions before the first brief | 1 round, 4 subjects: the environment, the removal, the form, and one real run of the script by the developer. `log.md` gives the answers, not the questions. | `log.md:25-28` |
| Owner questions after the first brief | 5 rounds, 10 subjects: (1) the 3 open questions of the developer, D-1 to D-3, `:42-48`; (2) Fix round 1, question 1 (the hook refuses each change: deferred as D-4), `:71-73`; (3) Fix round 1, question 2 (the folders left in `/tmp`), which the user and the owner handled, `:69-70`, `:79-83`; (4) D-R1 to D-R3 of review round 1, `:101-104`; (5) V1-1 and V1-2 of verdict 1, and the landing plan, `:153-161`. Also 7 approvals of a brief before its hand-off (`:31`, `:51`, `:84`, `:105`, `:120`, `:135`, `:167`), and the landing on the request of the owner (`:196`). | `log.md` |
| Exceptions to the limits that the user allowed | 3: one real run of the script by the developer (`log.md:27-28`); `go clean -cache -modcache` behind a guard, an approval under operating rule 1 (`log.md:43-45`); the light check in place of a new verdict for the commit of the two backlog rows of V1-1 and V1-2 (`log.md:157-159`). Departures that no one allowed before: verdict 1 went to an existing session that was not cleared (`log.md:135-141`); the reviewer put its clone in its scratchpad, not in `probes-reviewer/` as the brief said, and the lead agreed after (`log.md:91-94`); the developer used a heredoc in Bash in Fix round 3, against its brief (`log.md:171-175`). | `log.md` |
| Time from the first brief to the landing | not measured: `log.md` gives dates only (2026-12-14). Lead rule 16 (`I-19`), which writes the time, was not in the build of this task. For scale only, not this measure: git gives `8772ef7` at 2026-12-14 14:38:45 -0500 and `af1450f` at 2026-12-14 20:48:29 -0500, 6 h 10 min between the first and the last commit. | `log.md`; `git log --no-walk --format='%h %ci'` |
| Tokens of each member | not measured: the archive has no token count, and herdr gave none to the steward. The developer gives one number: about 380,000 subagent tokens for five `/simplify` agents in its first round (`report-developer.md:188-191`). | — |

More counts from `findings.md`, for the analysis: 10 rows. P2: 7 (D-3,
L1-1, D-4, R1-2, R1-3, V1-1, V1-2). Status: 6 verified, 4 deferred with a
backlog row (D-4, R1-3, V1-1, V1-2). The reviewer used 2 of its 3 rounds.
The lead's light check of `af1450f` (trial rule 13) is the first use of
`I-7` in a run record (`log.md:171-195`).

## 3. Process notes

Each note as its member wrote it, with no change. The process steward is
the last one.

### lead

From `log.md:232-316`.

> - **Observation:** The owner wrote "backlog row 99"; the backlog rows have
>   no numbers. Line 99 of the page on the process branch is the row, and
>   the row is not on `main`.
>   - **Evidence:** `git show 63e0ba8:docs/80-development/40-backlog.md |
>     sed -n '99p'`; the page on `35204d0` has 93 lines.
>   - **Suggested change:** Give backlog rows a stable ID, or name a row by
>     its first words.
>   - **Destination:** project
>
> - **Observation:** My first brief forbade any run of the hook (edge case
>   10), to keep tested notes out of the real repository. That also
>   forbade a run in a fixture repository, so the move of `clean()` got
>   only a text test (row L1-1).
>   - **Evidence:** `brief-developer.md`, edge case 10; `report-developer.md`,
>     "`/simplify` findings not applied" and process note 4.
>   - **Suggested change:** When a brief forbids a command for its side
>     effects, it names the place where the effect is harmful, so that a
>     safe place (a fixture) stays allowed.
>   - **Destination:** project
>
> - **Observation:** I wrote the fix brief first without the design quality
>   quote, against the owner standard of 2026-12-13, and added it before the
>   hand-off.
>   - **Evidence:** `brief-developer-fix-1.md`, section "Design quality",
>     added after the first write.
>   - **Suggested change:** A brief template with the quote section in
>     place.
>   - **Destination:** project
>
> - **Observation:** My reviewer brief put the end-to-end clone in the task
>   folder, and used the wrong heading for the process notes. The reviewer
>   had to depart from it twice.
>   - **Evidence:** `brief-reviewer.md`, "What to do" step 4 and section
>     "Review"; `review-reviewer.md`, process notes 1 and 3.
>   - **Suggested change:** Before the lead names a folder for member
>     output, it checks that the task cleanup can remove it without a
>     recursive delete; a brief takes the process-notes heading from the
>     member's persona.
>   - **Destination:** project
>
> - **Observation:** A brief that "does not give" `findings.md` and the
>   reports does not stop a reviewer from reading them: they are in the
>   task folder it reads.
>   - **Evidence:** `review-reviewer.md`, process note 2; `.claude/rules/quality.md`
>     section 4.
>   - **Suggested change:** The brief says which files of the task folder
>     the reviewer reads, and that it reads `findings.md` and the reports
>     only after it writes its own findings.
>   - **Destination:** core
>
> - **Observation:** Verdict 1 went to an existing `adversarial-reviewer`
>   session without a clear of its context, where trial rule 5 asks the
>   lead to "start a fresh adversarial reviewer for each verdict". The
>   session has not seen this task's rounds, but it can hold context from
>   other tasks. The verdicts of task
>   `2026-12-12-developer-report-name-process` were about item d, which is
>   the subject of this script.
>   - **Evidence:** the user's hand-off message of 2026-12-14 ("without
>     clearing its context. It has not seen this task's rounds");
>     `.agent-team/personas/lead-trial.yaml:40`, rule 5.
>   - **Suggested change:** The rule says what "fresh" means: a new
>     session, or a cleared one, or one that has not seen this task. The
>     hand-off step names the command that clears the context.
>   - **Destination:** project
>
> - **Observation:** The developer used a Bash heredoc again in Fix round 3,
>   against a limit of its brief, after the near miss of Fix round 1.
>   - **Evidence:** `report-developer.md`, "Fix round 3", last paragraph
>     and its process note; `brief-developer-fix-3.md`, "Limits".
>   - **Suggested change:** A sentence in a brief does not stop it. A
>     hook or a permission rule that refuses a heredoc in Bash for members,
>     as the developer proposes.
>   - **Destination:** unsure
>
> - **Observation:** I sent `cd` to the task worktree and
>   `git rev-parse --show-toplevel` in one response. The rev-parse printed
>   the main checkout, so the two did not run in order. I ran it again
>   alone, and it printed the worktree before any other git command. I also
>   joined `cd` and `git status` with `&&` once, in my scratch checkout.
>   - **Evidence:** this session, the light check of `af1450f`.
>   - **Suggested change:** The lead prompt says that the `cd` and the
>     check are two responses, not two calls in one response.
>   - **Destination:** project

The notes are rows `I-71` to `I-77` (section 5). The last note is a case
for `I-61`, not a new row.

### developer

From `report-developer.md`: the first report (`:179-216`), Fix round 1
(`:377-412`), Fix round 2 (`:555-566`) and Fix round 3 (`:608-616`).

First report:

> - **Observation:** a mutant run on a failing test suite reports each mutant
>   as killed.
>   **Evidence:** I added a test case that failed, and the next run said "54
>   mutants, 0 survived". The result meant nothing, and I ran it again.
>   **Suggested change:** definition of done check 2 says to show a passing
>   run of the unchanged code before the mutants.
>   **Destination:** core.
> - **Observation:** definition of done check 7, "`/simplify` runs after your
>   last edit", has no end when `/simplify` or the linter leads to edits.
>   **Evidence:** 4 agents, then fixes and 28 lint fixes, then a fifth agent.
>   The five used about 380,000 subagent tokens.
>   **Suggested change:** say that edits which only apply review or lint
>   findings need `make check`, not a new `/simplify`.
>   **Destination:** unsure.
> - **Observation:** the main cause of rework was lint on the new test file.
>   I ran `make lint` only as part of `make check`, after the mutants, so the
>   mutants had to run again twice.
>   **Evidence:** "28 issues" from `make check` on
>   `internal/tools/scripts_test.go`.
>   **Suggested change:** run `make lint` after the first green test run,
>   before mutants and `/simplify`.
>   **Destination:** project.
> - **Observation:** the brief forbids running the hook, so AC1 has only a
>   text test of the hook. A run in a fixture repository would write no note
>   in the real repository.
>   **Evidence:** brief, edge case 10; the altitude review raised the gap.
>   **Suggested change:** the lead allows a run of the hook inside a
>   temporary fixture repository.
>   **Destination:** project.
> - **Observation:** fixed case counts make a run of one subtest fail.
>   **Evidence:** `go test -run 'TestCleanEnv/set'` reports "compared 2
>   cases, want 3" (run at the tip; `set` also matches `unset`).
>   **Suggested change:** none needed if the team accepts it; else the check
>   compares only when all subtests run.
>   **Destination:** core.
> - Permission prompts, refused tools, open dialogs: none that I saw.

Fix round 1:

> - **Observation:** A heredoc that wrote a script had a line equal to its own
>   delimiter, and the shell ran the rest, `go clean -cache -modcache` included.
>   - **Evidence:** `/bin/bash: line 46: clean: command not found`.
>   - **Suggested change:** A member rule: write a script file with the Write
>     tool, never with a heredoc in Bash.
>   - **Destination:** core
>
> - **Observation:** A mutant that changes where a script writes left 243 folders
>   outside the test folders, and nothing in the definition of done made me look.
>   - **Evidence:** `ls -d /tmp/check-commit.* | wc -l` gave 244 at the start of
>     this round.
>   - **Suggested change:** Add to the mutant check: a mutant stays inside its
>     copy, and the member compares the temporary folder before and after.
>   - **Destination:** project
>
> - **Observation:** DoD check 7 asks for `/simplify` after the last edit, but a
>   lint finding after `/simplify` means an edit again, and each run costs 4
>   agents.
>   - **Evidence:** this round: `/simplify`, then `make check` failed at lint
>     with 6 findings.
>   - **Suggested change:** Run the lint before `/simplify`, and allow lint-only
>     fixes after it without a second run.
>   - **Destination:** project
>
> - **Observation:** The shell started a call in the main checkout several times,
>   after a command that ended outside the working folders and after agent
>   notices.
>   - **Evidence:** "Shell cwd was reset to
>     /home/david-waltermire/git/graphyard/agent-team-dogfood".
>   - **Suggested change:** Each command of a member starts with `cd` to the
>     worktree. I did so.
>   - **Destination:** unsure
>
> - Permission prompts, refused tools and open dialogs: none that stopped me.

Fix round 2:

> - **Observation:** A mutant was caught for another reason than the one it was
>   written for, and the count "85 of 85" does not show that.
>   - **Evidence:** "tmpdir: not set | exit 1, want 143": `mkdir` failed on the
>     folder of the caller. The comparison of `TMPDIR` is proven by the failing
>     run before the change, not by this mutant.
>   - **Suggested change:** DoD check 2 asks that the quoted failure is the one
>     that the mutant targets.
>   - **Destination:** project
>
> - Permission prompts, refused tools and open dialogs: none that stopped me.

Fix round 3:

> - **Observation:** I used a Bash heredoc to append to the report, against the
>   brief, and after the same near miss in Fix round 1.
>   - **Evidence:** The call `cat >> .../report-developer.md <<'EOF'` of this
>     round.
>   - **Suggested change:** A hook or a permission rule that refuses a heredoc in
>     Bash. A sentence in a brief did not stop it.
>   - **Destination:** unsure

The notes on mutants (first report note 1, Fix round 1 note 2, Fix round
2 note 1) are row `I-78`. The notes on the order of lint and `/simplify`
(first report notes 2 and 3, Fix round 1 note 3) are row `I-79`. The note
on case counts is row `I-80`. The heredoc notes (Fix round 1 note 1, Fix
round 3) are row `I-77`, with the lead's note. The note on the hook run
is row `I-72`, with the lead's note. The note on the shell folder is a
case for `I-33`.

### reviewer

From `review-reviewer.md`, round 1 (`:158-206`) and round 2 (`:342-380`).

Round 1:

> - **Observation:** the brief and my persona name a different heading for the
>   process notes.
>   - **Evidence:** the brief, section "Review": "End it with
>     `## Process notes`". My persona: "Use the heading `### Process notes` at
>     the end of each round, not `## Process notes`", with each round under
>     `## Round <n>`. I followed the persona.
>   - **Suggested change:** the template of a reviewer brief says
>     `### Process notes` at the end of each round.
>   - **Destination:** project.
> - **Observation:** I read the lead's `findings.md` and the developer's
>   report before my own review, so this review is less independent than
>   `.claude/rules/quality.md` section 4 asks.
>   - **Evidence:** quality.md section 4: "Do not give it earlier findings or
>     your own conclusions." `log.md` says the brief gives "not `findings.md`
>     or the reports", but both files are in the task folder that I read.
>   - **Suggested change:** the brief names the files of the task folder that
>     the reviewer reads before its own review, and says to read `findings.md`
>     and the reports only after it.
>   - **Destination:** core.
> - **Observation:** I put the clone for the end-to-end run in my scratchpad,
>   not in `probes-reviewer/` as the brief says.
>   - **Evidence:** brief, "What to do" step 4: "use a clone of the repository
>     in your probes folder". The lead's cleanup removes a task folder with
>     `rm -f` on each file and `rmdir`, so a clone, and the scratch folder of
>     its run, would be a tree that only a recursive delete can remove
>     (operating rule 1). `probes-reviewer/` has only files.
>   - **Suggested change:** the brief puts a clone and its runs in the
>     member's scratchpad, and only the probe scripts and outputs in the task
>     folder.
>   - **Destination:** project.
> - **Observation:** I used `git -C` once, against the git workflow rule.
>   - **Evidence:** the background command of the end-to-end run ended with
>     `git -C "$E/clone" worktree list`, on the clone in my scratchpad. It did
>     not prompt.
>   - **Suggested change:** none for the rules; my own slip, the second one
>     (also in an earlier task).
>   - **Destination:** unsure.
> - **Observation:** a finding the developer's checks could have found: the
>   developer's acceptance run printed nothing about `TMPDIR`, because its
>   `TMPDIR` was `/tmp`, where `node-compile-cache` already existed.
>   - **Evidence:** R1-1; only a run with a new, empty `TMPDIR` showed the new
>     folder (`e2e.out`).
>   - **Suggested change:** an acceptance check of an isolation claim runs
>     with a new, empty `TMPDIR`, and lists each file that the run leaves
>     outside its own folder.
>   - **Destination:** project.
> - Permission prompts, refused tools and open dialogs: none that stopped me.

Round 2:

> - **Observation:** my first end-to-end run of this round could not show
>   whether the check writes to the user's Go cache, because my own tests ran
>   at the same time.
>   - **Evidence:** `p8-e2e-outside-files.out` lists new files in
>     `~/.cache/go-build` while `CI=1 make test`, `make lint` and the mutants
>     ran in parallel. The rerun alone (`p8-e2e-quiet.out`) lists none.
>   - **Suggested change:** a brief that asks for an isolation probe says to
>     run it alone, with no other Go or npm command of the member running.
>   - **Destination:** project.
> - **Observation:** the round 1 process note about clones worked. This brief
>   put the clones in the scratchpad and only probe files in
>   `probes-reviewer/`.
>   - **Evidence:** brief, "Limits": "Put clones and their runs in your
>     scratchpad". `probes-reviewer/` holds only files.
>   - **Suggested change:** none; keep it in the reviewer brief template.
>   - **Destination:** project.
> - **Observation:** the scope of a fix round and the final verdict rule do
>   not meet. The lead's landing rule needs a review of the whole task branch
>   that names the tip, and `quality.md` section 5 needs a new reviewer for
>   the final verdict. A fix round with the same reviewer gives neither.
>   - **Evidence:** this brief, "Scope: the fixes of Fix round 2"; quality.md
>     section 5; the git workflow, "Push and merge" step 1.
>   - **Suggested change:** the lead plans a last review by a new reviewer of
>     the whole branch at the final tip, as its own step after the fix rounds.
>   - **Destination:** core.
> - **Observation:** the shell went back to the main checkout once, after a
>   command that ran `cd` into my archive copy in the scratchpad.
>   - **Evidence:** "Shell cwd was reset to
>     /home/david-waltermire/git/graphyard/agent-team-dogfood" after the
>   N2 rerun. I ran `cd` to the worktree again, and `git rev-parse
>   --show-toplevel` printed the worktree. No command ran in the main
>   checkout.
>   - **Suggested change:** run a command in another folder in a subshell
>     `( cd ... && ... )`, as my round 1 notes of the earlier task say. I did
>     not this time.
>   - **Destination:** unsure.
> - Permission prompts, refused tools and open dialogs: none that stopped me.

The notes on the heading and the clone (round 1 notes 1 and 3, round 2
note 2) are row `I-74`, with the lead's note. Round 1 note 2 is row
`I-75`, with the lead's note. The notes on isolation probes (round 1 note
5, round 2 note 1) are row `I-81`. Round 2 note 3 asks for what lead rule
5 (`I-3`) already does in this project, and the backlog row "Move the
review rules of the first dogfood run into the core library" holds its
core part, so it has no new row. Round 1 note 4 has no suggested change.
Round 2 note 4 is a case for `I-33`.

### adversarial-reviewer

From `verdict-1-adversarial-reviewer.md:203-239`.

> - **Observation:** both findings are small, and an earlier step could have
>   found each. V1-1 needs a mutation of each guard, which a developer check
>   or a review round could have run. V1-2 needs one more argument form in
>   the table of `TestCheckCommitArguments`, which the brief's list of
>   argument forms could have named.
>   **Evidence:** `mutants.out` M15; `args.out` `:/first`.
>   **Suggested change:** in a brief for a shell script with traps, ask the
>   developer to remove each `trap` line once and show that a test fails.
>   **Destination:** project.
> - **Observation:** the isolation probe had to run alone, so the probes ran
>   one after another. The end-to-end run took about 45 minutes, and the file
>   search over the home folder took about 15 minutes more.
>   **Evidence:** `e2e.out`, start `07:41:57 PM`, the `date` after the search
>   `08:26:50 PM`; the search ended after a 7-minute wait.
>   **Suggested change:** search only the folders that the tools can write
>   (`~/.cache`, `~/.config/go`, `~/go`, `~/.npm`, `/tmp`, `/var/tmp`), and
>   start the other probes after the run and before the search.
>   **Destination:** project.
> - **Observation:** 97% of the changed paths in the search were the cache of
>   a browser. The signal of the search was weak.
>   **Evidence:** `e2e-newer-files.txt`, 3245 of 3471 lines under
>   `~/.cache/google-chrome`.
>   **Suggested change:** the same as the note above.
>   **Destination:** project.
> - **Observation:** a `cd` into the scratchpad in a Bash call reset the
>   shell to the main checkout afterwards. No command ran in the wrong
>   folder, because each later git command did its own `cd` first.
>   **Evidence:** the tool printed `Shell cwd was reset to /home/david-waltermire/git/graphyard/agent-team-dogfood`.
>   **Suggested change:** none needed. Keep one `cd` per command for each
>   folder outside the worktree.
>   **Destination:** unsure.
> - **Observation:** no permission prompt, refused tool or dialog stopped me.
>   **Evidence:** none.
>   **Suggested change:** none.
>   **Destination:** unsure.

Note 1 is part of row `I-78`. Notes 2 and 3 are part of row `I-81`. Note
4 is a case for `I-33`.

### lead (of the task 2026-12-14-commit-check-script-process)

This member is the lead of the steward task, not a member of the task
under study. Its notes are quoted as records (register rows `I-17` and
`I-28`), from the section "Process notes" of `log.md` of the `-process`
task folder. Cutoff (rule `I-24`): the file as it stood when the steward
started its first commit, with 1 note. Later notes are only in the
archive of the `-process` task.

> - **Observation:** I sent `cd` to the worktree, `git rev-parse
>   --show-toplevel`, and the status and reset commands in one response.
>   The check printed the main checkout, so it ran before the `cd` took
>   effect. The reset still ran in the worktree: the branch reflog shows
>   it, and the reflog of local `main` has no new entry. I did not stop on
>   the wrong output, as the rule says. This is the third time in this
>   session (`log.md` of the earlier tasks has the first two).
>   - **Evidence:** this session; `git reflog -n 5 main` (last entry `pull
>     -q --ff-only`), `git reflog -n 3
>     task/2026-12-14-commit-check-script-process`.
>   - **Suggested change:** The `cd` check is a hard stop that the lead
>     reads before it sends the next call. A guard hook (register row
>     `I-20`) would refuse git in the wrong folder.
>   - **Destination:** project

This note is a case for `I-61` and `I-20`, not a new row.

### Notes from a session outside the team (2026-12-13)

These notes come from a session outside the team, on the member-messages
run and on the manual relay between members. The owner gave them to this
record by the brief of the `-process` task. They are quoted from the
section "Process notes (session outside the team, 2026-12-13)" of
`outside-notes/2026-12-13-outside-session-notes.md` in the work folder.
Their evidence, the paths in `/tmp/...` that the notes name, is not in an
archive.

> Evidence is in the SDD workspace copy (/tmp/claude-1000/s/261779498108/scratchpad/mm-sdd-archive: progress.md, fix*-findings.md, fix*-report.md, liveprobe-report.md).
>
> ### Member messages run (subagent-driven, 8 fresh merge verdicts)
>
> - P-1. Boundary facts of Claude Code were not probed before the code. Verdicts 3 to 6 found them one at a time: the git `--output` write path of pre-allowed rules (verdict 5), parentheses in Edit rules, subagent inheritance, commas in flags, redirection and env-prefix forms. One live probe run (about 8 minutes) settled four questions at once. Improvement: a plan that touches a permission boundary has a live-probe task before implementation: for each pre-allowed tool and rule, list its write and exec paths and probe them in manual and auto mode.
> - P-2. A keyword sweep of docs against code (fix wave 4: 160 rows) missed sentences outside its search terms; verdict 5 found two (I-2, I-3). Reading whole sections sentence by sentence worked (verdict 8 had no docs blocker). The dogfood team learned the same (R5-1). Improvement: a docs fix reads each touched section end to end, not a word list.
> - P-3. Fixers were told not to dispatch subagents, so `/simplify` (which dispatches its own reviewers) was skipped in fix waves 4 to 6. One run at the end found 6 cleanups and dead persona deny entries. Improvement: the fixer brief allows the `/simplify` skill, or the controller runs it after each wave.
> - P-4. A fixer wrote the commit message "Fix wave 7: …"; process words leaked into history (fixed by amend). Improvement: the brief says "no process words in commit messages".
> - P-5. Fixes that extended a list of limits produced new false claims; fixes that removed or narrowed a claim ended the series. Same lesson as the dogfood V2-1 decision ("no boundary claims").
> - P-6. The fresh verdict reviewers could not run `claude`; their boundary items stayed suspicions. A probe agent ran `claude -p` with a throwaway config and a credentials copy without the refresh token. Improvement: a reusable live-probe harness (backlog candidate).
> - P-7. Cost: 8 whole-branch verdicts (about 200k tokens each) and 8 fix waves. The owner's design-quality standard raised docs duplication to P1, which drove several of those rounds. It caught real drift; the cost is the open question.
>
> ### Dogfood relay (manual relay between team members)
>
> - P-8. A fresh verdict in the same terminal needed `/clear` from the relay; the team has no way to give a member a fresh context (the orchestrator backlog row covers it).
> - P-9. In a multi-tab question dialog, a stray "Type something else" text ("(owner standard of 2026-12-13)") was selected as the answer to one tab; the relay caught it on the summary tab and re-selected. Improvement for the orchestrator: read back the summary tab before submit.
> - P-10. The lead reached "4% until auto-compact" mid-task, after many rounds. A task with many fix rounds exhausts the lead's context.
> - P-11. Round limits were extended by the owner several times (reviewer 3 to 6 rounds, verdicts 2 to 4); each scoped round found the next same-kind sentence. The limits worked as an escalation trigger; whole-branch verdicts were the better check once the series started.
> - P-12. A verdict probe emptied a git-ignored folder of the task worktree (`node_modules`). Probes must not run cleanup steps in a worktree.

The routing of each note:

- P-1: new row `I-84`.
- P-2: matches `I-45`. This record adds it to that row.
- P-3: new row `I-85`.
- P-4: new row `I-86`, a widening of `I-5`.
- P-5: no suggested change. It agrees with the "no boundary claims"
  decision of the task `2026-12-12-developer-report-name-process`.
- P-6: new row `I-87`.
- P-7: no suggested change. The tokens of each member are not measured
  (section 2), so this record cannot add to it.
- P-8: matches the new row `I-76` (what "fresh" means), and this record
  adds it there. The note says that the orchestrator backlog row covers
  the tool for it.
- P-9: new row `I-88`.
- P-10: no suggested change.
- P-11: no suggested change. It matches `I-48` (one sentence check of the
  whole document after a second finding of the same kind), and this
  record adds it to that row.
- P-12: new row `I-89`.

### process-steward

- **Observation:** Most rows in `trial` were not in the build of this
  task, so they have no run here. The team ran on the build of
  2026-12-13, which has lead rules 1 to 13 only. Rows `I-10`, `I-13` to
  `I-19`, `I-22` to `I-28` and `I-36` landed later with the task
  `2026-12-12-developer-report-name-process`. The lead followed some of
  them by habit (round files, the start tip in each hand-off), and no file
  tells a reader which rules the build had.
  - **Evidence:** the manifests of the sessions
    `default-20261213-064555-4fc9` and `default-20261213-155741-e55f` in
    the main checkout: equal prompts, and the lead rules stop at rule 13
    ("Light check"); `log.md:16-24` names no build commit.
  - **Suggested change:** None new: `I-57` (the lead writes which trial
    rules its build has). This record adds the case to it.
  - **Destination:** project
- **Observation:** Row `I-70`, which I added in Fix round 22 of the task
  `2026-12-12-developer-report-name-process`, repeats row `I-58`: both
  say how a brief treats a rebase conflict where a later commit changes a
  row that an earlier commit added. I did not read the register for the
  same change before I added the row.
  - **Evidence:** `.agent-team/feedback/improvements.md`, rows `I-58` and
    `I-70`.
  - **Suggested change:** Merge `I-70` into `I-58` (a question in the
    batch of this record). Before the steward adds a row, it searches the
    register for the same change.
  - **Destination:** project
- **Observation:** The archive lost the probe files of both reviewers, so
  this record cannot check the evidence that the review and the verdict
  cite, and it cannot count how many probe files there were.
  - **Evidence:** the list of missing files at the top of this record;
    the lead's count of 23 for the verdict, against 17 names in its probe
    index.
  - **Suggested change:** None new: the owner approved row `I-83`
    (archive the probe folders).
  - **Destination:** project
- **Observation:** A `cd` of mine into the archive persisted, so my shell
  left the worktree. Only read commands ran there. I went back with a `cd`
  of its own and checked the folder with `git rev-parse --show-toplevel`.
  - **Evidence:** this session: after `cd` into
    `archive/2026-12-14-commit-check-script` to list the briefs, the
    session named the archive as its working folder.
  - **Suggested change:** None. A case for `I-33`.
  - **Destination:** project
- **Observation:** The brief of this task asks for each edit with the Edit
  or Write tool, not a heredoc. The register has 91 long table rows, so
  each change of a row is its own Edit call with a long unique string.
  - **Evidence:** `brief-process-steward.md`, "Limits".
  - **Suggested change:** None. The rule removes the risk of the near
    miss of the developer (`report-developer.md:242-247`).
  - **Destination:** project
- **Observation:** To check the quotes of this record, I ran a read-only
  Python check from a heredoc in Bash, with a `cd` to my scratchpad. The
  brief forbids a heredoc only for an edit, but the habit is the same one
  that the developer's near miss shows. The `cd` left the working folders,
  so the shell went back to the main checkout after the call. No file
  changed; I went back to the worktree with a `cd` of its own and the
  toplevel check. The check found 3 quoted lines that I had wrapped again,
  and I fixed them.
  - **Evidence:** this session: "Shell cwd was reset to
    /home/david-waltermire/git/graphyard/agent-team-dogfood", and the
    check output "10 blocks 323 lines 3 missing".
  - **Suggested change:** A case for `I-77` and `I-33`. A check script goes
    in a file that the Write tool makes, and runs with absolute paths.
  - **Destination:** project
- No permission prompt, refused tool or open dialog stopped me before the
  first commit.

## 4. Analysis

1. **A sentence in a brief does not stop a shell habit.** The developer
   wrote files with a heredoc in Bash. In Fix round 1, a heredoc that
   ended early ran `go clean -cache -modcache`, and it failed only because
   `clean` was not a command in that shell (`report-developer.md:242-247`,
   `log.md:62-70`). In Fix round 3, the developer used a heredoc again,
   against its brief (`report-developer.md:602-606`). The cause started
   in the definition of the member: no rule of the persona or the core
   says how a member writes a file, and no guard refuses a dangerous
   command. Rows `I-77` and `I-82`, and the core candidate `I-21`, are
   about this.
2. **An isolation claim was checked in a place that could not show the
   leak.** R1-1, the one P1 of a review, was a claim that the check used
   no cache of the user. The acceptance run of the developer used
   `TMPDIR=/tmp`, where the cache already was, so it showed nothing
   (`review-reviewer.md:197-205`). Later probes of isolation had to run
   alone and took about 60 minutes (`verdict-1-adversarial-reviewer.md:214-222`).
   The cause started at the acceptance criteria: AC7 asked for a run, not
   for a run in a new, empty `TMPDIR` with a list of what it left. Row
   `I-81`.
3. **The mutant check of the definition of done counts kills, not
   evidence.** A run on a failing suite killed each mutant; a mutant
   left 243 folders in `/tmp`; a mutant was killed for the wrong reason;
   and no mutant removed the `trap` line that V1-1 names
   (`report-developer.md:181-187`, `:386-392`, `:557-564`;
   `verdict-1-adversarial-reviewer.md:111-121`). The cause is check 2 of
   the persona `developer-done.yaml` (`I-4`), which asks for mutants but
   not for a passing baseline, a clean temporary folder, the targeted
   failure or each guard line. Row `I-78`.
4. **The briefs of the lead had defects that the member had to work
   around.** The reviewer brief put a clone in the task folder and named
   the wrong heading for the notes; the first developer brief forbade a
   run of the hook also in a fixture; the fix brief first had no design
   quality quote; the review brief said that it "does not give"
   `findings.md`, but the file was in the folder the reviewer read
   (`log.md:91-100`, `:243-282`). The cause is that the lead writes each
   brief from scratch. Rows `I-72` to `I-75`.
5. **"Fresh" has no meaning that a member can check.** Verdict 1 went to
   an existing session that was not cleared (`log.md:135-141`). The
   outside session had the same need (P-8). Row `I-76`.
6. **Each member hit the folder of the shell.** The lead sent a `cd` and
   its check in one response. The developer, the reviewer, the
   adversarial reviewer and the steward each had a shell that went back
   to the main checkout or stayed in another folder. No command ran in the
   wrong place. The rows `I-15` (trial, not in this build), `I-33` and
   `I-61` and the guard of `I-20` are about this. This record adds the
   cases.
7. **The order of the checks of the developer cost rework.** Lint ran
   last, so mutants ran three times, and `/simplify` ran twice in a
   round, about 380,000 subagent tokens in the first round
   (`report-developer.md:188-201`). Row `I-79`, next to `I-29` and `I-30`.

The task itself went well against the measures: 3 fix briefs, 2 of 3
review rounds, 1 verdict with merge, and no P1 after the review rounds.

## 5. Proposals

| Register ID | Change | Destination | From note | Recommendation |
|---|---|---|---|---|
| I-71 | Give each backlog row a stable ID, or name a row by its first words, not by a line number. | project | lead, note 1 | Approve as a trial. The owner named "backlog row 99", a line of a page on another branch. |
| I-72 | When a brief forbids a command for its side effects, it names the place where the effect is harmful, so that a safe place such as a fixture repository stays allowed. | project | lead, note 2; developer, first report note 4 | Approve as a trial. The ban on a hook run left a text test only, and L1-1 cost a fix round. |
| I-73 | The lead writes each brief from a template that already holds the section with the design quality quote. | project | lead, note 3 | Approve as a trial. One fix brief was first written without the quote. |
| I-74 | A reviewer brief puts each clone and its runs in the member's scratchpad and only probe scripts and outputs in `probes-<member>/`, and takes the heading of the process notes from the persona of the member. | project | lead, note 4; reviewer, round 1 notes 1 and 3, round 2 note 2 | Approve as a trial. The reviewer departed from the brief twice in round 1; the corrected brief of round 2 worked. |
| I-75 | A reviewer brief names the files of the task folder that the reviewer reads before its own review, and says to read `findings.md` and the reports only after it writes its own findings. | core | lead, note 5; reviewer, round 1 note 2 | Approve as a backlog row. Round 1 was less independent than `quality.md` section 4 asks. |
| I-76 | Lead rule 5 says what a fresh adversarial reviewer is (a new session, a cleared one, or one that has not seen the task), and the hand-off names the command that clears the context. | project | lead, note 6; outside note P-8 | Approve as a trial. Verdict 1 went to a session that was not cleared. |
| I-77 | A member writes a file with the Write or Edit tool, never with a heredoc in Bash, and a guard refuses a heredoc in a Bash call of a member. | unsure | lead, note 7; developer, Fix round 1 note 1, Fix round 3 note | The user decides the route: a prompt rule (project) or a guard (core, with `I-21`). A heredoc ran `go clean -cache -modcache` once, and a brief rule did not stop a second heredoc. |
| I-78 | Check 2 of the definition of done (mutants): show a passing run of the unchanged code first; keep each mutant inside its copy and compare the temporary folder before and after; quote the failure that the mutant targets; for a script with traps, remove each `trap` line once. | project | developer, first report note 1, Fix round 1 note 2, Fix round 2 note 1; adversarial-reviewer, note 1 | Approve as a trial. The four gaps each happened in this task, and V1-1 is the last one. |
| I-79 | The developer runs `make lint` after the first passing test run, before the mutants and `/simplify`, and an edit that only applies lint or review findings needs `make check`, not a second `/simplify`. | project | developer, first report notes 2 and 3, Fix round 1 note 3 | Approve as a trial, decided together with `I-29` and `I-30`. Lint at the end made the mutants run again twice, and `/simplify` ran twice in two rounds. |
| I-80 | A test that counts its cases compares the count only when all subtests run, so a run of one subtest with `-run` does not fail. | unsure | developer, first report note 5 | The user decides: accept the behavior, or a backlog row for the test helper `countCases`. |
| I-81 | An isolation probe or acceptance run uses a new, empty `TMPDIR`, runs alone, searches only the folders that the tools can write, and lists each file that it leaves outside its own folder. | project | reviewer, round 1 note 5, round 2 note 1; adversarial-reviewer, notes 2 and 3 | Approve as a trial. R1-1 (P1) needed it, and a search of the whole home folder took about 15 minutes with 97% browser noise. |
| I-82 | A deny rule for `go clean -modcache` and `go clean -cache` outside `scripts/check-commit.sh`. | project | owner decision, 2026-12-14 (`log.md:216-224`) | Owner approved the row. The near miss of Fix round 1; the guard in the script does not cover shell that an agent writes. |
| I-83 | The task archive keeps the probe folders too, not only Markdown files. | project | owner decision, 2026-12-14 (archived `log.md` of the task 2026-12-12-developer-report-name-process, `:1074-1080`) | Owner approved the row. The archive of this task lost the probe files of both reviewers. It widens the second option of `I-64`. |
| I-84 | A plan that touches a permission boundary has a live-probe task before the code: for each pre-allowed tool and rule, list its write and exec paths and probe them in the manual and the auto mode. | project | outside note P-1 | Approve as a trial. Four verdicts found boundary facts one at a time; one probe run of about 8 minutes settled four. |
| I-85 | A brief for a fixer that may not start subagents allows the `/simplify` skill, or the controller runs `/simplify` after each wave. | project | outside note P-3 | Approve as a trial. `/simplify` was skipped for three waves, and one run at the end found 6 cleanups. |
| I-86 | Widen `I-5`: commit messages have no process words, such as "Fix wave 7". | project | outside note P-4 | Approve as a trial. One commit needed an amend. |
| I-87 | A reusable live-probe harness that runs `claude` with a throwaway configuration. | core | outside note P-6 | Approve as a backlog row. The verdict reviewers could not run `claude`, so their boundary items stayed suspicions. |
| I-88 | The orchestrator reads back the summary tab of a question dialog before it submits the answers. | core | outside note P-9 | Approve as a backlog row with the orchestrator work. A stray text was selected as one answer. |
| I-89 | A probe never runs a cleanup step in a task worktree. | project | outside note P-12 | Approve as a trial. A verdict probe emptied `node_modules` of a task worktree. |

The register holds the current text of each row.

## 6. Trial evidence

The team ran on the build of 2026-12-13 (see section 1). Its lead rules
stop at rule 13. A row whose rules or files were not in that build has no
run here, also when the lead followed the same practice.

| Register ID | Rules or files | Used in this task | Evidence: a quote, or why not used | Backlog row and part | Runs that count |
|---|---|---|---|---|---|
| I-2 | `personas/reviewer-rubric.yaml`, `personas/adversarial-reviewer.yaml` | yes, review rounds 1 and 2, verdict 1 | `review-reviewer.md:11-12`: "Verdict: **not ready to merge**, because of R1-1 (P1, a small fix: three sentences, or one line of code). There is no P0. R1-2 and R1-3 are P2." | "Move the review rules of the first dogfood run into the core library", part (2) | 3 |
| I-3 | `personas/lead-trial.yaml` rules 1 to 7 | yes, in the text of the build (before the `I-23` change of rule 5) | `log.md:130-131`: "Trial rule 5: wrote `brief-adversarial-reviewer.md` for verdict 1 by a fresh adversarial reviewer on the whole branch"; `log.md:153-154`: "Trial rule 7 needs each P2 verified, deferred or waived before the landing." | none | 3 |
| I-4 | `personas/developer-done.yaml` | yes, in each round | `report-developer.md:86-97`: the table "Definition of done", checks 1 to 8, each with a result and evidence | none | 1 |
| I-5 | `fragments/commit-messages.md`, `personas/claude-commits.yaml` | yes | `log.md:37-38`: "0 attribution lines"; the same check at `log.md:57`, `:113` and `:191-192` | none | 2 |
| I-7 | `personas/lead-trial.yaml` rule 13 | yes, for the commit of the rows of V1-1 and V1-2 | `log.md:175`: "Light check (trial rule 13) on `af1450f`:", then items a to e | none | 1 |
| I-9 | `personas/lead-trial.yaml` rules 9 to 12 | yes, rules 9 and 10 only | Rule 9: `log.md:25`: "Owner answers (2026-12-14), before the brief (trial rule 9)". Rule 10: Fix rounds 1 and 2 of the developer each give a same-kind search (`report-developer.md:338-341`, `:501-529`). Fix round 3 changed only backlog rows and has none. Rules 11 and 12: no verdict gave tested code, and no finding came after a verdict on unchanged product code. | none | 2 |
| I-10 | `personas/lead-trial.yaml` rule 8, "Probe folders" | not used | Not in the build. The cleanup of the probe folders is in the archived `log.md` of the task `2026-12-12-developer-report-name-process` (`:928-929`: "each file deleted by name, the probe folders ... removed with `rmdir`"). | none | 0 |
| I-11 | the "Test scaffolding" rule of `personas/reviewer-rubric.yaml` and `personas/adversarial-reviewer.yaml` | yes, verdict 1 | `verdict-1-adversarial-reviewer.md:121-122`: "Rank: P2, under the rule for test scaffolding. The product code is correct by the probe, and the gap lets no defect through today." | "Move the review rules of the first dogfood run into the core library", part (2) | 2 |
| I-13 | `personas/lead-trial.yaml` rule 8 (the copy of the probe files and the archive check) | not used | Not in the build. Rule 8 of the build copies "each Markdown file of the task folder"; the archive has 12 files and no probe file. | none | 0 |
| I-14 | `personas/process-steward.yaml`: `Bash(git add:*)`, `Bash(git commit:*)` | not used | Not in the build: the tools of the steward in the manifest have no `git add` rule. | none | 0 |
| I-15 | `fragments/cd-in-sequence.md`, `personas/claude-cd-in-sequence.yaml` | not used | Not in the build. The slip happened: `log.md:308-310`: "I sent `cd` to the task worktree and `git rev-parse --show-toplevel` in one response." | none | 0 |
| I-16 | `personas/lead-trial.yaml` rule 14 | not used | Not in the build. | none | 0 |
| I-17 | `personas/process-steward.yaml` ("Notes of your own task") | not used | Not in the build of the running session. This record follows the text of the persona in the worktree (section 3, the lead of the `-process` task), but the steward did not run with it. | none | 0 |
| I-18 | `personas/lead-trial.yaml` rule 15 | not used | Not in the build. | none | 0 |
| I-19 | `personas/lead-trial.yaml` rule 16 and `Bash(date:*)` | not used | Not in the build. `log.md` gives no time, so the time measure is not measured (section 2). | none | 0 |
| I-22 | `personas/lead-trial.yaml` rule 8 and `personas/process-steward.yaml` ("Decisions outside a brief") | not used | Not in the build. The brief of the `-process` task brings the owner decisions ("These decisions reach you through this brief (`I-22`)"), as option A says. | none | 0 |
| I-23 | `personas/lead-trial.yaml` rules 5, 8 and 17; `personas/process-steward.yaml` | not used | Not in the build. The lead wrote round files anyway, with the kind in the title: `brief-developer-fix-1.md` "Fix round 1", `brief-reviewer-fix-1.md` "Review round 2". | none | 0 |
| I-24 | `personas/process-steward.yaml` ("Cutoff") | not used | Not in the build of the running session; see `I-17`. | none | 0 |
| I-25 | `personas/lead-trial.yaml` rule 13 item d and rule 19; `personas/process-steward.yaml` ("Tests before a commit"); design sections 6.3 and 9 | not used | Not in the build. The lead ran `CI=1 make test` in its light check anyway (`log.md:188-190`). | none | 0 |
| I-26 | `personas/lead-trial.yaml` rule 18 | not used | Not in the build. | none | 0 |
| I-27 | `personas/lead-trial.yaml` rule 17 | not used | Not in the build. The lead's hand-offs named the start tip anyway, for example `log.md:31-32`: "The user handed it to `developer`, start tip `35204d0`." | none | 0 |
| I-28 | `personas/process-steward.yaml`, the paragraph of `I-17` | not used | Not in the build of the running session; see `I-17`. | none | 0 |
| I-36 | `fragments/task-file-kinds.md` and the table of design section 7.1 | not used | Not in the build. | none | 0 |

For each row with at least two runs that count:

- I-2: backport, together with `I-11` (part (2) of the backlog row),
  because each of the 3 runs used the rubric and the review rounds, and
  each found P1 findings in review rounds: 3, 3 and 1 (R1-1 here). Here
  the reviewer used 2 of its 3 rounds, and the verdict ranked its two
  findings P2 with a reason (`verdict-1-adversarial-reviewer.md:121-122`,
  `:149-151`). The reason to continue in the last record (`I-11` had 1
  run) is gone.
- I-3: continue the trial, because the text of rule 5 changed after the
  build of this task (the `I-23` change), and the lead's note 6 asks what
  "fresh" means (`I-76`). Measures: `findings.md` has 10 rows, each with
  a status, 2 of 3 review rounds, 1 verdict under the limit, and rule 7 held
  the landing until each P2 was deferred (`log.md:153-161`).
- I-5: adopt for the project only, because it states the preference of
  this project for its commit messages, not a defect of the framework.
  Measures: 0 attribution lines in each lead check of this run (`log.md:37-38`,
  `:57`, `:113`, `:191-192`) and in 20 commits of the last run.
- I-9: continue the trial, because rules 11 and 12 have 0 runs in both
  runs. Rules 9 and 10 were used in both.
- I-11: backport, together with `I-2` (see above). Measures: 2 runs, and
  each ranked a test gap P2 with a probe that showed the product code
  correct (V1-1 and V3-1 in the last run, V1-1 here). The probe of V1-1
  (`signal-in-cleanup.out`) is not archived.

## 7. Decisions

Added after the decisions of the user.

The owner gave these decisions before this record, through the brief of
the steward task (`brief-process-steward.md`, "Approved by the owner",
items 1 to 4). The decisions on the proposals of section 5 come later.

| Item | Date | Decision | What changed |
|---|---|---|---|
| 1 | 2026-12-14 | Add a `proposed` register row for a deny rule on `go clean -modcache` and `go clean -cache` outside `scripts/check-commit.sh`, because of the near miss of Fix round 1. | Register row `I-82` (first commit). |
| 2 | 2026-12-14 | Add a `proposed` register row: the archive keeps the probe folders too, because this archive lost the probe files of both reviewers. | Register row `I-83` (first commit). |
| 3 | 2026-12-13 | "`I-20` and `I-21` (the Bash guards: the git folder hook and the guard against destructive commands) are not core candidates for now. Consider them for a future core candidate after more refinement." | Register rows `I-20` and `I-21` go back to `proposed`, with the decision in the column Decided. Their two backlog rows keep their place and point to the row that starts "When the Bash guards of register rows `I-20` and `I-21` are taken up", which already states the decision. |
| 4 | 2026-12-14 | Write a row for each of 13 deferred P2 findings of the task 2026-12-12-developer-report-name-process. | 8 new backlog rows (V1-3, R4-P2e, F16-1, V5-4, V6-3, F18-1, V7-1, and one row for A3-3, V6-2 and V7-2), the reason of the backlog row of V3-1 corrected (V2-5), and register row `I-90` (V4-2). No row for V4-1: lead rule 13 item d runs `scripts/check-commit.sh` "in a fresh checkout of the commit, never in the worktree of a member" (`.agent-team/personas/lead-trial.yaml:189`), so an untracked file in a worktree cannot run. |

The owner decided the batch of section 5 and section 6 on 2026-12-14
(`brief-process-steward-fix-1.md` of the `-process` task, section
"Decisions of the owner (2026-12-14) on your batch"). The owner started
no trial in this branch. The approved trials start after this branch
merges and after the Fable review of the process workflow, which is
planned with the S2 design. Until then, these rows stay `proposed`, and
no persona, fragment, template or lead rule changes.

| Item | Date | Decision | What changed |
|---|---|---|---|
| 5 | 2026-12-14 | `I-76`, `I-86` and `I-89` are approved as trials that start after that review. `I-71` to `I-74`, `I-78`, `I-79`, `I-81`, `I-84`, `I-85` and `I-90` have no decision. | The Decided cells of `I-76`, `I-86` and `I-89`. The other 10 rows do not change. |
| 6 | 2026-12-14 | `I-82` and `I-83` are approved as trials that start after that review. | The Decided cells of `I-82` and `I-83`. |
| 7 | 2026-12-14 | `I-75`, `I-87` and `I-88` become backlog rows. `I-77` takes the route `project`, as a fragment trial that starts after that review. `I-80` is declined: the team accepts the behavior, with no row. | 3 new backlog rows, and `I-75`, `I-87`, `I-88` are `core candidate`. `I-77` has the destination `project`. `I-80` is `retired`. |
| 8 | 2026-12-14 | Accept the recommendations: `I-2` and `I-11` are backported together, as part (2) of the backlog row "Move the review rules of the first dogfood run into the core library". `I-5` is adopted for the project only. `I-3` and `I-9` continue their trials. `I-70` is merged into `I-58`. | `I-2` and `I-11` are `core candidate`. Part (2) of that backlog row already names them, so the row does not change. `I-5` is `adopted`. The Decided cells of `I-3` and `I-9`. `I-58` holds the text and the evidence of `I-70`, and `I-70` is `retired`. |

Two corrections of the light check of `0c6eede`, in the same round: the
section name in the Origin cell of `I-83` ("Decisions", not "Status"),
and the facts of the count of 23 at the top of this record.
