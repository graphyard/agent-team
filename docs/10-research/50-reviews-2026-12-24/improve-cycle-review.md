# Review of the improve cycle of agent-team (2026-12-24)

## Summary

1. Seven improve steps in five days: about 13 hours from start to landing, at least 80 owner questions. In all 61 batch answers where the log tells, the owner chose the recommended option: the batch asks for consent, seldom for a decision.
2. Step 7 asked 16 questions in about 4,300 words with 76 ID mentions, and its report says that no option changes a prompt now. Each outcome was a status move or text in a backlog item.
3. Lessons pile up before the work: 42 `planned` lessons wait on backlog items (20 on two items that have not started); the backlog has 205 live items and 21 done.
4. Trials do not end: 15 of 24 have 10 or more counted runs (the rule asks for 2), and 7 have more breaks than helped runs and still say "Continue the trial".
5. The tally is not verified: `helped` means "nobody wrote a `broken` tag", `broken` is a self-report, `runs` is the steward's reading, and about half of the notes carry a wrong tag.
6. The steward writes 16 to 30 throw-away scripts in each step for the same counts; none is in the repository, and the lead checks each tally by hand.
7. Proposal: one committed script makes the counts and writes the tallies; each trial names a signal that a machine can count; a trial gets a forced decision at 4 counted runs.
8. Owner experience: at most 4 questions in a step (3 real decisions, 1 list of rule-driven changes to approve or strike), a question card of at most 120 words in plain words, and a landing card of five fixed lines.
9. The owner keeps the final say on each status change; records (tallies) land without waiting for the answers, if the owner gives one standing decision for that.
10. Faster to the core: write the general wording when the trial starts, and give each step one backport item that runs next in the process lane.
11. Migration in four slices; slice 1 (the script) changes no rule and needs no owner decision.

File and line references are to the repository `agent-team` at `main` (`4e78abfc`), or to the archive
`~/.local/share/agent-team/work/agent-team-dogfood-ae45a8b5/default/archive/` (short: `archive/`).
"process:" means `docs/80-development/50-process-feedback.md`. "report7:" means
`archive/2026-12-24-improve-step-7/outputs/report-process-steward.md`, and "log7:" its `log.md`.
A statement marked **[inference]** is my reading, not a number from a file.

## 1. Where the time and the owner's attention go

### 1.1 The seven steps

| Step | Log span | Hours | Notes counted | Lesson files changed + new | Batch questions | Other owner questions |
|---|---|---|---|---|---|---|
| 1, `2026-12-20-improve-step` | 02:04 to 03:00 | 0:56 | not in the summary | triage of 98 proposed lessons | 8 | 1 (landing) |
| 2, `2026-12-20-improve-step-2` | 12:39 to 13:36 | 0:57 | not read | not read | 6 | 1 (landing) |
| 3, `2026-12-21-improve-step-3` | 10:34 to 14:48 | 4:14 | 138 | 46 + 11 | 7 | 1 (landing) |
| 4, `2026-12-22-improve-step-4` | 16:07 to 18:12 | 2:05 | 216 | 71 + 9 | 8 | 2 |
| 5, `2026-12-23-improve-step-5` | 00:10 to 00:46 | 0:36 | 77 | 65 + 3 | 10 | not found in the log |
| 6, `2026-12-23-improve-step-6` | 21:14 to 22:19 | 1:05 | 148 | 67 + 10 | 12 | 8 |
| 7, `2026-12-24-improve-step-7` | 02:09 to 05:25 | 3:16 | 70 | 58 + 5 | 16 | 2 |
| Sum | | 13:09 | | | 67 | at least 15 |

Sources: the `## <date>` headings of each `log.md` (first and last); line 4 (`SUMMARY`) of each
`report-process-steward.md`; the question lines of each log (step 3 `log.md:66-70`, `:109`; step 4
`log.md:47-55`, `:91-94`; step 5 `log.md:89-98`, `:104`; step 6 `log.md:46-57`, `:68-71`, `:100-107`;
step 7 `log.md:9`, `:35`, `:40-46`, `:62`).

What the table shows:

- **The steward is fast. The wait is the owner.** In step 7 the steward needed 31 minutes for the
  first round (log7:20, :31) and 9 minutes for the second (log7:48, :52). The four dialogs took from
  02:43 to 05:08 (log7:40-46). In step 3 the batch waited from about 10:48 to 14:34 (step 3
  `log.md:44`, `:61`, heading times) **[inference: the gap is the owner's answer time]**. In step 4
  the landing question waited from 16:53 to 18:11 (step 4 `log.md:91-92`).
- **The batch grows**: 8, 6, 7, 8, 10, 12, 16. The process page sets a limit of 5 new changes
  (process:992), but it puts four other kinds of question outside that limit (process:993-997), and
  the owner's own requests add more (8 of the 16 in step 7, report7:4).
- **The owner agrees every time.** Steps 3 to 7: 53 of 53 batch answers are the recommended option
  (the lines above; log7:40-41 says so for dialogs 1 and 2, and each answer in log7:45-46 matches the
  option marked "(Recommended)" in report7:121-177). Step 1: 8 of 8 (step 1 `log.md:50-62`). Step 2
  does not mark the options. So 61 of 61 where the log tells.
- **About 60 of about 105 live lesson files change in each step**, to record tallies. Two landed
  tasks produce that churn.

### 1.2 Sixteen questions and no change of behaviour

Step 7 is the clearest case.

- The report says: "Only questions 9 to 12, 14 and 16 lead to a change of a prompt or a permission.
  No option of this batch changes one now." (report7:45). The lead confirms: "No prompt changed, so no
  restart." (log7:52).
- What the 16 answers did: text into the items `B-216`, `B-218`, `B-212`, `B-234`; two new items,
  `B-235` and `B-236` (log7:47); status moves of lessons; 19 `Seen` dates (log7:53).
- `B-218`, which now holds most of the fixes, is "the last task of the process lane, so nothing stops
  a miss until then" (report7:59).

So the step turns notes into lesson files, and lesson files into backlog text. The behaviour of the
team changes only when a later task lands.

### 1.3 Lessons that never move

Counts from the 247 lesson files (index: `.agent-team/feedback/lessons-index.md:7-14`; details from
the `Status` and `Tally` lines of each file, counted with a read-only script on 2026-12-24).

| Status | Files | What I found |
|---|---|---|
| `retired` | 122 | 116 have `runs 0`: they never ran. 70 are `merged into` another lesson, 38 have `Home: none`, 9 `expired`. Half of all lesson files are bookkeeping for ideas that were never tried |
| `planned` | 42 | 34 have `runs 0`. They point to 15 backlog items and 3 steps of the orchestrator design. 11 point to `B-216` and 9 to `B-218` (report7:445-447 plus the three that step 7 added) |
| `trial` | 24 | 15 have 10 or more counted runs. The rule: a backport or a retirement needs 2 (process:906, :1008) |
| `backported` | 18 | 5 have `runs 0`, so no measure of the core text exists |
| `adopted` | 10 | 4 have `runs 0`; `I-82` has 10 "not used" lines in a row |
| `core candidate` | 7 | all 7 were set in step 7, at the owner's request (log7:21, :26). The count before was 0 (report7:456) |
| `done` | 20 | |
| `proposed` | 4 | |

- **Trials that cannot fail.** `I-13` (archive before cleanup): 34 runs, 34 helped, in `trial` since
  2026-12-13 (`.agent-team/feedback/lessons/I-13.md:6-7`). `I-83`: 26 of 26. `I-10`: 27 of 27. The
  steward counts them in each step and writes "Continue the trial" (`I-13.md:5`).
- **Trials that fail and stay.** `I-102`: 26 runs, 13 helped, 48 breaks (`I-102.md:7`), and its own
  `Measure` line says "More text did not help" (`I-102.md:5`). `I-100`: 14 helped, 31 breaks.
  `L-20261219-29bbac`: 9 runs, 2 helped, 18 breaks, 53 notes (its line 7). Also `I-103`, `I-55`,
  `L-20261219-1dfe4e`, `L-20261221-200dfb`. Seven trials have more breaks than helped runs. The rule
  "a trial retires after two counted runs with no effect" (process:1008) is not applied to any.
- **Backports wait for the owner to ask.** `I-18` had 19 clean runs of 19 (report7:119) and became a
  core candidate only when the owner asked for a recommendation during the round (log7:21).
- **The backlog fills faster than it empties.** 205 live item files, 21 in `done/`, 9 in `closed/`
  (folder listing). The first P3 expiry found 110 of 144 P3 items due and put all of them in one
  question (report7:97).

### 1.4 Work that repeats in each step

- The steward of step 7 left 46 files in `outputs/data-process-steward/`, about 30 of them scripts
  named for the step: `count7.py`, `map7.py`, `notes7.py`, `measures7.py`, `expire7.py`, `report7.py`
  and so on. Step 6 has the same set with a 6 (`count6.py`, `map6.py`, `notes6.py`, ...), step 5 with
  a 5. `scripts/` of the repository has six scripts and none of these.
- The report has 899 lines and about 14,600 words. It prints each tally before and after (report7:569),
  each note (report7:633), and a 31-row table of trials times tasks (report7:371-403).
- The lead then repeats counts by hand or with its own script: `count_p3.py` (log7:33), a read of
  each status line (log7:53), and item 6 of the light check, which matches each tally change with the
  archive (process:1100-1104).
- The step counts the notes of the last improve step too: 12 of the 69 notes of step 7 come from
  step 6 (report7:291). The process measures itself.

## 2. Measures that are not verified

"Verified" here means: a script can compute the number again from files that the member who is judged
did not write for that purpose.

| Number | How it is made today | Why it is weak | Evidence |
|---|---|---|---|
| `helped` | counted runs in which no note says `broken` | It counts silence. A rule that nobody watches is "helped" each time | process:816; `I-13.md:7` (34 of 34) |
| `broken` | the `broken` tags that members write about themselves and each other; two tags for one slip count twice | Self-report, and double counting by rule. `I-77` has 94 breaks in 26 runs | process:813-815; `I-77.md:7` |
| `runs` ("used") | the steward reads the archive and decides if the task used the rule | A judgement. At least 11 of the 53 "used" cells of step 7 cite no place | report7:373-403 (for example `I-103`, both tasks) |
| The lesson tag of a note | the member picks the lesson ID | 36 pairs of a note and a lesson had the tag `new` though a lesson covers them, in a step with 69 notes. A wrong tag adds 1 to `notes` and nothing else | report7:550; process:818-820 |
| `notes` | starts from the `Recent` lines that are left | "the start can be too low" | process:831-834 |
| The `Measure` line | names a count ("Count fix rounds that reopen a finding because a search missed a case") | The count is not in the `Tally`, and its newest value is often old: `I-100` still cites 2026-12-16, `I-13` "the two runs of 2026-12-16" | `I-100.md:5`, `I-13.md:5` |
| Owner questions of a task | a text search of `log.md` for "Owner question" | The lead wrote "Question to the owner", so "a search for the old words finds none". Both task logs of step 7 have 0 hits for the fixed words | report7:282; process:596-598 |
| Review rounds, plan review | `measures7.py`, then "I moved its numbers by hand" | A hand step inside a script result | report7:335-337 |
| Tokens of the lead | transcripts | One session for three tasks, "not measured apart" | report7:351 |
| The tests | check only that `helped` is at most `runs` and `broken` at least `runs - helped` | Arithmetic, not truth | process:879-881 |

Numbers that are already verified, and that the new design should lean on:

- The findings by rank and round, from `findings.md` (process:584).
- The refused calls by rule, from the refusal logs of the guard (report7:353-363). A machine writes
  them. The process page already says that the guard's refusals are the measure after a code fix
  (process:713, :727-733).
- Fix briefs and review rounds, from the file names and the field `ROUND` (process:617-621).
- Hours, from the log headings.

### How to compute them with a script

One committed script (working name `scripts/improve-data`, with tests, like `check-closes.sh`) reads
the archive folders of the step and the lesson files. It prints one data file and the tables of the
report. It needs four small changes of the inputs:

1. **A fixed form for the note tag.** `agent-team task check` already parses the task files
   (`internal/taskfile/`). Let it refuse a `Lesson:` value that is not `new` or an ID of a lesson file
   plus `helped` or `broken [n]`. The script then reads the tags and needs no map by hand.
2. **A fixed form for the owner question line**, checked the same way, so the count is a `grep`.
   (Part of this is already planned in `B-218`; report7:59.)
3. **A column `Missed by` in `findings.md`**: the reviewer names the check or the lesson that should
   have caught the finding. The adversarial reviewer already notes this in prose (process:188). Then a
   break of a rule is reported by the reviewer, not by the member who broke it, and one finding
   counts one time.
4. **A line `Signal:` in each trial lesson**: what the script counts for it. The allowed kinds are
   few: `refusals <rule>` (the guard log), `findings <check or lesson>` (the new column),
   `fix-briefs`, `owner-questions <stage>`, `check <script>` (an exit code in the archive). The script
   prints the signal for each task before and after the build that got the rule.

With these, the script computes: the notes of each task and their lessons; the signal of each trial;
the 7.1 measures; the expiries of lessons and P3 items; the lessons whose item closed; the counts of
each status. It also writes the new `Tally` and `Recent` lines itself. The light check item 6
(process:1100) becomes "run the script of `origin/main` on the archive: the diff of the lesson files
is empty".

A lesson for which no signal can be named is not a trial. It is a judgement of the owner ("keep this
rule" or "drop it"), and the step should ask it one time and stop counting.

## 3. A leaner design

### 3.1 What to drop

| Drop | Why | What replaces it |
|---|---|---|
| `helped`, `streak`, and the question "mark `done`?" | `helped` counts silence (section 2). The `done` question came in steps 5, 6 and 7 for 13, 7 and 9 lessons, and the owner took the recommended set each time | The script lists lessons whose signal is 0 in 3 tasks in a row; they go on the rule list (3.3) |
| The check of each trial against each task ("used", "not used", "used, no note" lines) | 62 hand judgements in step 7 for two tasks | The `Signal` line. No signal data in a task means no line |
| Counting runs for `adopted` and `backported` lessons with no signal | 10 lessons got "no evidence of a use, so no count" in step 7 (report7:409) | Nothing. A break reopens the lesson, as today (process:783) |
| A lesson file for a `planned` change | 42 files that only point to an item; 34 never ran | The notes go into the `Source` line of the backlog item. A lesson file is made when a rule text exists to try |
| The list of single notes and the triage table in the report | The script can print both from the files; the owner does not read them **[inference]** | Script output in the data folder |
| The long history inside `Measure` and `Decided` | The format says "on one line" (process:672-673); the lines of `I-100` hold four decisions and are over 1,000 characters | The newest decision only. Git keeps the rest (the files stay for life, process:66) |
| The notes of the improve step as input to the next step | 12 of 69 notes in step 7 | The steward writes friction of its own step as backlog sources |

### 3.2 What to automate

1. **`scripts/improve-data`** (section 2): counts, tallies, expiries, the report tables. This is the
   steward's own scripts of steps 5 to 7, kept and tested once.
2. **Checks in `agent-team task check`**: the form of the note tag and of the owner question line.
3. **A decision clock in the script.** A trial with 2 counted runs gets a recommendation other than
   "continue" unless the steward writes one reason. A trial with 4 counted runs must go to the owner
   as backport, adopt or retire. The script prints the list; the steward cannot skip it. Today 15
   trials are past 10 runs.
4. **Turn failing text rules into checks.** A trial whose signal does not fall after 2 runs with its
   text gets the proposal "make it a check, or retire it", not more text. The files already say this
   for `I-102` ("a script that makes the list is the guard", `I-102.md:5`) and for the guard lessons
   (process:710-713).

### 3.3 The owner's questions: at most 4 in a step

One dialog, because the tool takes 4 questions (process:1002).

- **Up to 3 real decisions.** A question is real when the steward can write an honest case for a
  second option. If it cannot, the item is not a question.
- **One rule list.** Every change that a rule of the owner already decides goes into one list: the
  expiries of lessons and P3 items, lessons with a clean signal, a `planned` lesson whose item closed,
  corrections of titles and homes. The one question is: "Apply these N changes? Strike any line."
  The answers are "Apply all", "Apply all but the ones I name", "Wait". The owner still approves each
  status change; the difference is one answer and not four to eight.
- **More than 3 real decisions**: the steward ranks them (as process:1000 already says) and the rest
  wait. An owner request during a round, such as the eight backport questions of step 7, is its own
  step or its own dialog, not an addition to the batch.
- **The record commit does not wait for the answers.** Records need no approval (process:1027). Land
  them when the script check passes, and bring the decisions after. This needs one standing decision
  of the owner: "a commit that changes only tallies, and that the script reproduces, may land without
  a question". Until the owner gives it, the landing question stays.

Where the decisions stay visible: the `Decided` line of each lesson, as today, with the words "rule
list of step N, approved" for a list item. I also propose one committed table for each step in the
hand-off (ID, change, answer), so the owner can see a whole step on one screen. **Open point:** the
process page has the anti-goal "a record for each run" (process:87), so this table needs the owner's
yes, or it stays in the round brief as today.

### 3.4 How lessons reach the core faster

Today the path is: note, second note, `proposed`, batch, `trial`, 2 or more runs, batch,
`core candidate`, backlog item, task, `backported`. The seven core candidates of step 7 first appeared
between 2026-12-12 and 2026-12-22, and the task that moves them is "last in the lane" (report7:177).

1. **Sort at the start.** A defect or a tool need goes to a backlog item at once, with no lesson
   file (process:893 already routes it so; only the lesson file goes). A rule text becomes a trial.
2. **Write the general wording when the trial starts.** The steward writes two texts in the lesson:
   the general sentence and the project part (the split of process:918-925). The trial runs the
   project patch. The backport is then a move of a text that the owner has already seen, not a new
   design.
3. **Decide at 2 runs, force at 4** (3.2, item 3). The anti-goal "a change that reaches the core
   because it worked in one run" (process:82) stays true.
4. **One backport item for each step.** Every rule that the owner approves for the core in a step
   goes into one item, as `B-235` did (log7:47), and that item runs as the next task of the process
   lane, not the last. One task, one restart.
5. **The trial mechanism stays in this repository** (owner direction of 2026-12-17, process:934).
   Nothing here moves it.

### 3.5 Targets

| Measure | Now (step 7) | Target |
|---|---|---|
| Owner questions in a step | 16 batch + 2 | at most 4, and 1 landing question until the standing decision |
| Words that the owner must read | about 4,300 (report7:24-189) | under 600 |
| Start to landing of the records | 3 h 16 min | under 45 min, with no wait for the owner |
| Report | 899 lines | under 150 lines plus the script output |
| Trials past 4 counted runs | 21 of 24 | 0 |
| Lesson files changed by hand | 58 | 0 for tallies; only the files of a decision |
| Numbers in a tally that a script can make again | none | all |

## 4. Owner experience

What the owner meets today, from the files of step 7:

- **Length.** The batch section is about 4,300 words. A question is a text of 60 to 100 words and
  three or four options of 40 to 120 words each (for example question 14, report7:157-163). Reading
  it with care is about 20 minutes **[inference]**; the dialogs were open for 2 h 25 min (log7:40-46).
- **IDs in place of plain words.** 76 mentions of `I-`, `L-` and `B-` IDs in the 16 questions, such
  as "Status: `L-20261224-141564` `proposed` to `planned`" (report7:66). The owner must know the ID
  or trust the text.
- **Costs that are bookkeeping.** Options list "Files now: the lesson, a new item, which needs an ID,
  and the two indexes" and "Tried on: a scratch clone ... ok" (report7:121, :85). These tell the lead
  that the change is safe. They do not help the owner choose.
- **Questions that are not choices.** Question 6 asks about five lessons that "expire by our rules"
  (report7:90). Question 8 asks to correct the title of a lesson (report7:109). Question 7 asks for
  one answer about 110 items (report7:97). The third option is often "the same question again"
  (report7:87, :123, :130).
- **Hidden side effects.** Before the landing the lead had to tell the owner two things that the
  options did not say: the merge in question 6 also changed `I-15`, and part of question 15 has an
  open design point (log7:55).
- **Time of day and waiting.** Batches arrived at 00:32, 02:43, 16:41 and 21:44 (step 5 `log.md:89`,
  log7:40, step 4 `log.md:47`, step 6 `log.md:46`). The branch waits for each answer.
- **The landing message.** It is a paragraph with a commit ID, counts and two caveats. The owner
  must find what is new in it.

Proposals:

1. **A question card with a fixed shape**, at most 120 words in all:
   - one sentence: what happened, with one number from the script;
   - one sentence: the decision;
   - two options and "leave it", each one line, in plain words;
   - one line "If you say yes": what changes for the team and when (now, after task X, after a
     restart);
   - IDs only in a last line "Details:" with the path of the report section.
2. **Say first whether behaviour changes.** Each card starts with a mark: "changes how the team works
   now", "queues work" or "bookkeeping". Bookkeeping goes to the rule list, never to a card.
3. **Defaults.** The rule list of 3.3 is the default set. The owner's standing preferences can become
   defaults too, one decision each time, for example: "a trial with a clean signal in 4 tasks and no
   project-only words goes on the list as a backport". 61 of 61 recommended answers say that the
   recommendations are trusted; the list keeps the veto without the reading.
4. **No option that only repeats the question.** "Continue" is the default (process:999) and is not
   listed. When the steward lists it, it names what would be different next time.
5. **Side effects in the card.** Every lesson and item that an option changes is named in the
   "Details" line. The script can check this: the diff of the second commit touches only the files
   that the approved cards and list lines name.
6. **Answer when you want.** The records land without the owner (3.3). The cards wait in one file,
   and the lead asks once, at a meeting point of the lanes, not at the minute the steward is done.
7. **A landing card with five fixed lines:**
   - what lands: "records of step N" or "your N decisions of step N";
   - what changes for the team: "nothing until task X" or "prompts of these members; restart needed";
   - the check: passed, with the commit;
   - anything the answers did not cover (the two caveats of log7:55 belong here), or "none";
   - what starts next.
8. **A view of the whole.** One screen from the script at each step: lessons by status, trials past
   their decision clock, items that hold the most lessons, and the three signals that moved most. The
   owner then sees whether the cycle drains, which no report shows today.

## 5. Migration in four slices

| Slice | Content | Owner decisions | Done when |
|---|---|---|---|
| 1. The script | Commit the counting as `scripts/improve-data` with tests, from the steward's scripts of steps 5 to 7. `task check` refuses a malformed note tag and owner question line. Light check item 6 runs the script. No rule of the process changes | none (a tooling task; it can join `B-218` or `B-159`, which already plan such scripts) | Step 8 makes its tallies with the script, and the lead's check is one command |
| 2. The owner's side | The question card, the limit of 4, the rule list, the landing card, the overview screen. Changes sections 8.3 and 9 of the process page and the steward persona | 2: the limit and the rule list; the standing decision for record commits | A step has at most 4 questions and under 600 words for the owner |
| 3. The lesson diet | The `Signal` line and the `Missed by` column. Drop `helped`, `streak` and the per-task "used" lines. Stop making lesson files for `planned` changes. One clean-up step for today's stock: the 24 trials get the decision of 3.2 item 3 in one table (clean ones: adopt or backport; failing ones: check or retire), and the 42 `planned` lessons fold into their items | 2: the table of the 24 trials as one rule list with strikes; the fold of the `planned` lessons | No trial is past 4 counted runs; each trial has a signal; the live lesson count drops from 105 to about 45 **[inference]** |
| 4. The core path | The general wording at the start of a trial; one backport item for each step, run as the next task of the process lane | 1: the place of the backport item in the lane | A rule approved for the core is in `library/` within one task after its approval |

Slice 1 comes first because every later slice depends on numbers that a script makes. Slices 2 and 3
can run in one task if the owner wants fewer landings. Slice 4 is small text.

## 6. Limits of this review

- I read the logs and reports of steps 3 to 7 in part and of steps 1 and 2 only for times and
  questions. The counts of notes and files for steps 1 and 2 are not in the table.
- I did not read the transcripts, so the tokens that the steward and the lead spend on a step are not
  here. The reports do not measure them for the step itself.
- The owner's reading time and the reason for each wait are inferences from log times.
- I sampled the full text of 8 lesson files and read the `Status`, `Tally`, `First` and `Decided`
  lines of all 247 with a script. I did not check any tally against its archive.
- The `Signal` and `Missed by` ideas are not tried. The first risk is a rule whose effect shows in no
  countable place; section 2 says what to do with it, and slice 3 would show how many there are.
