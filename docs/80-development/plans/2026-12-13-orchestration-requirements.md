# Requirements: orchestration, task files and enforcement

Date: 2026-12-13. Status: draft. The owner decided the open questions on
2026-12-13 (section 12).

These requirements are for the next steps of agent-team: the templates task,
the S2 orchestrator, the persona format and the CLI. Each requirement has an
ID, a statement, a reason, and a check that shows it is met. The **Target**
line names the plan or backlog item that it belongs to.

Words: *must* is a requirement. *Should* is a requirement that the owner can
defer. *Coordinator* means the orchestrator, or the lead until S2 lands.

## 1. Coordination and gates

### R1 Routing table

The coordinator prompt must have a table that maps each kind of request to
an ordered list of personas. A stage can be optional or run in parallel.
Example kinds: a feature, a bug, a docs change, a review of existing work, a
research question, a trivial change.

- **Why:** the coordinator then picks the members in a way that the user
  and a reviewer can predict and check.
- **Check:** for each kind in the table, a dogfood brief shows the
  coordinator dispatching the listed personas in order. A skipped stage is
  written in `log.md` with its reason.
- **Target:** S2 orchestrator design.

### R2 A light path that names what it skips

The routing table must have a row for a trivial change (docs only, a few
backlog rows, a one-line fix). The coordinator must write each stage that it
skips, and why.

- **Why:** a small change does not need the full review cycle. Skipping
  stages without a record hides risk.
- **Check:** a dogfood run of a docs-only change finishes with fewer stages,
  and its `log.md` lists each skipped stage.
- **Target:** S2; backlog row "Lighter paths for small changes".

### R3 Named gates

The coordinator must use numbered gates, each with a written pass
condition. Minimum set: requirements, design, implementation, review, docs,
ready to land. The coordinator must not pass a gate until its condition is
met. It must write each gate that it passes, with its evidence, in the
status file (R9).

- **Why:** one loop of "brief, report, review" has no checkpoints. A
  reviewer cannot tell which conditions were checked.
- **Check:** after a run, each passed gate in the status file has a line of
  evidence (a path, a command and its output, or a commit id).
- **Target:** S2 orchestrator design.

### R4 A limit on review rounds

A producer must get at most 3 scoped review rounds for one piece of work.
After the last round, the coordinator must stop and give the user the open
disagreement with both positions.

The merge verdict of a fresh reviewer (`quality.md` section 5) is a gate,
not a round, and does not count toward the limit. If 2 merge verdicts in a
row are not "ready to merge", the coordinator must stop and give the user
the decision.

- **Why:** today the lead repeats rounds until no defect is open, with no
  limit. Dogfood runs had long review loops.
- **Check:** a test run in which the reviewer always finds a defect stops
  after 3 scoped rounds with a question to the user. A run with 2 failed
  merge verdicts in a row stops with a question to the user.
- **Target:** core lead prompt now; S2 orchestrator.

### R5 Verify before passing a gate

Before it passes a gate, the coordinator must open the file that a report
points to and check at least one claim against the source (run the command,
read the line). A report without evidence goes back to its member.

- **Why:** a report is a claim. Relaying it unchecked lets errors through.
- **Check:** the status file entry for each gate names the claim that the
  coordinator checked.
- **Target:** S2.

### R33 A run ends with a hand-off

A team run must end after its task lands, is archived and is cleaned up.
Then the coordinator must write the hand-off file
`.agent-team/feedback/handoffs/<date>.md` in the project, and land it on
main as the last commit of the run. It holds:

- what landed, with the commit ids;
- the build commit that the team ran on;
- the open queue: pointers to backlog rows and register rows, each with
  its ID. It holds no new work;
- the decisions that wait for the user.

Then the team must stop. No new task starts in the same team session. The
next run is a new team, built from main, with new contexts. Its first brief
is the hand-off file and the one task that the user picks from the queue.

During a run:

- one task runs at a time;
- a new request of the user goes to the queue of the next hand-off file,
  not into the current task, unless the user says that it is for now;
- process notes go to the register, but no member acts on them in the
  run. A scheduled process review acts on them (section 13).

- **Why:** in the dogfood runs of 2026-12-12 to 2026-12-14, one team
  session ran for days. New tasks and new requests went into the running
  session, the context of the lead filled up, and each task made a
  `-process` task that made more register rows. The work did not end.
- **Where:** the hand-off file is in git, not in the team work folder.
  The work folder has no history, a member with an `Edit` rule for it can
  change the file, and its path depends on the absolute path of the
  project, so a new clone gets an empty work folder.
- **Check:** after a dogfood run, main has the hand-off file with
  each field, the team session is stopped, and the next run starts from a
  new build with the hand-off file as its first brief. A request that the
  user makes during a run is in the queue of the hand-off file, not in a
  commit of
  the run.
- **Target:** S2 orchestrator design; backlog row "Member lifecycle in a
  team run".

Changed by ADR 0031: the hand-off is `.agent-team/feedback/handoff.md`, the current state only, which each run overwrites, and its queue and notes name lessons in place of register rows ([ADR 0031](../../90-decisions/0031-lesson-files-for-process-feedback.md)).

Changed by ADR 0042: an improve step can also run during a run, between two tasks, and the steward acts on the process notes there ([ADR 0042](../../90-decisions/0042-short-improve-steps.md)).

### R34 An improve step between runs

Between two runs, after the hand-off (R33) and before the next build, the
workflow must have one short improve step:

1. The process steward turns the process notes of the run into at most 5
   proposed changes, ranked by how often each mistake happened. The notes
   come from the member reports and the hand-off file.
2. The user decides all of them in one batch.
3. The approved changes land in one commit. The check is the light check
   of the coordinator and a smoke start of the rebuilt team (R19), not a
   chain of whole-branch verdicts.
4. The next run is built from main with the changes, and is the first run
   that counts for each change. The next improve step retires a change
   that did not help.
5. The improve step keeps the register
   (`.agent-team/feedback/improvements.md`) in the same commit as the
   changes, so that each run counts (owner decision of 2026-12-15):
   - it writes the run record of the run in `.agent-team/feedback/runs/`;
   - it adds an entry to the Runs column of each `trial`, `adopted` and
     `core candidate` row: used, not used, or not in the build, with the
     evidence;
   - it sets each approved change to `trial`, and proposes to retire each
     trial that did not help;
   - it lists the `core candidate` rows that wait for a backport.
   The backport run sets its rows to `backported` and removes the project
   copies.

The improve step replaces the `-process` task after each task.

- **Why:** a `-process` task got the full review cycle and ran in the same
  long session as the work. Task `2026-12-12-developer-report-name-process`
  took 22 fix rounds and 7 verdicts. A change then reached the members only
  after days.
- **Check:** in a dogfood cycle, the improve step proposes at most 5
  changes, the user decides them in one batch, the approved changes land in
  one commit with the run record and the register entries of the run, and
  the next run starts from a build that has them.
- **Target:** S2 orchestrator design; the process feedback design
  (`docs/80-development/50-process-feedback.md`).

Changed by ADR 0031: item 5 is replaced, and the improve step keeps one file for each lesson in place of the register and the run records ([ADR 0031](../../90-decisions/0031-lesson-files-for-process-feedback.md)).

Changed by ADR 0042: the step runs after every two or three landed tasks, and not only between two runs. A change is counted by its theme. An approved change that waits for a task is `planned`, and `core candidate` is only for a rule that moves to the core. After a step that changes a prompt, the team starts again between two tasks, so the next run of item 4 is the next task on the new build ([ADR 0042](../../90-decisions/0042-short-improve-steps.md)).

## 2. The user's goal

### R6 GOAL and DONE WHEN as written

The coordinator must accept a prompt with labeled parts: GOAL, CONTEXT,
PERSONAS, CONSTRAINTS, STOP AT, DONE WHEN, REPORT. Only GOAL and DONE WHEN
are expected each time; the coordinator finds the rest in a free-form
prompt. The coordinator must copy GOAL and DONE WHEN, word for word, into
the task brief and into each member brief.

- **Why:** a goal that is restated in each brief drifts from the user's
  words.
- **Check:** a diff of the user's GOAL and DONE WHEN text against each brief
  of a run shows the same text.
- **Target:** S2.

### R7 DONE WHEN adds to the gates

DONE WHEN must add conditions to the gates (R3), never replace them. If the
user's condition ends earlier than the last gate, the coordinator must stop
there and say which gates are not passed. If a condition cannot be checked
by any command or file, the coordinator must propose a condition that can be
checked, before work starts.

- **Check:** a run with "done when the design is written" stops after the
  design gate and lists the gates it did not pass.
- **Target:** S2.

### R8 Persona selection and stop points

The PERSONAS part must support `Use:` (add), `Skip:` (leave out) and
`Only:` (run only these). A prompt must not give a persona more access than
its class (R13). Each STOP AT point must be written in the status file, so
that a resumed coordinator keeps it.

- **Check:** a run with `Skip: reviewer` writes the skip and its reason in
  `log.md`. A run with a STOP AT point stops there after a
  restart.
- **Target:** S2.

## 3. Task files

### R9 A status file next to `log.md`

Each task folder must have:

- a task brief: the user's ask, written once and not changed;
- `status.md` (new): the stage, which members run, the gates passed with
  evidence, the open findings, the STOP AT points. Only the coordinator
  writes it. It rewrites the file after each hand-off, so the file always
  shows the current state;
- `log.md` (kept): the coordinator's append-only history of dated
  decisions with their author, and the order of landing. Only the
  coordinator writes it. It does not hold the current state any more.

Each member keeps its own rulings in its own report, as
`Ruling: what — why — cost if wrong` (`quality.md` section 2). The
coordinator copies each ruling into `log.md`. No file is shared between
writers, so the per-member write rules of ADR 0012 hold.

- **Why:** a fresh coordinator must be able to resume from the task folder
  alone.
- **Check:** stop the coordinator in the middle of a task, start a new one
  with only the task folder path, and it continues at the right stage.
- **Target:** templates task; backlog row "Member lifecycle".

### R10 One brief header

Each member brief must start with the same fields: task id, member,
coordinator address, GOAL (the task's, R6), the member's own goal,
worktree and branch, files to read first, SCOPE, OUT OF SCOPE, task DONE
WHEN (R6), member DONE WHEN (R32), file to write, and how to report.

- **Why:** a fixed header makes a missing field easy to see, for the
  member and for a reviewer of the run.
- **Check:** a template in `library/templates/` has these fields. A lint or
  test refuses a brief that is missing one.
- **Target:** templates task.

### R11 One report shape with a fixed verdict

Each member report must start with `VERDICT`, `SUMMARY`, `EVIDENCE`,
`FILE`, `OPEN` and `NEXT`. `VERDICT` must be one of: done, blocked,
needs-decision, failed. A review verdict must be one of: approve,
approve-with-nits, changes-requested, blocked, with a count of findings by
severity.

- **Why:** the coordinator routes on the verdict without reading prose.
- **Check:** templates exist for both. The coordinator prompt routes on
  each verdict value.
- **Target:** templates task.

### R32 A DONE WHEN for each member brief

Each member brief must have its own DONE WHEN: the conditions that end that
member's part of the task. The task DONE WHEN (R6) says when the whole task
is done; the member DONE WHEN says when this brief is done. The coordinator
writes it, and:

- each condition must be observable: a command and its expected result, a
  file with given content, or a commit on the task branch;
- each condition must have an ID (`D1`, `D2`, ...), so that the report and
  the review can refer to it;
- the conditions must, together, move the task toward the task DONE WHEN
  and the next gate (R3). They must not weaken a task condition;
- a condition that no command or file can show must be replaced by one
  that can, before the brief is sent (as in R7).

The member's report must give, for each condition ID, met or not met and
its evidence. `VERDICT: done` (R11) is allowed only when each condition is
met. A member that finds a condition it cannot meet, or that conflicts
with the SCOPE, must stop and report `needs-decision`, not change the
condition.

- **Why:** the task DONE WHEN is too broad for one member. Without its own
  conditions, a member decides for itself when to stop, and the coordinator
  cannot check the report against the brief.
- **Check:** the brief template has the member DONE WHEN with condition
  IDs. The report template has one line for each ID. In a dogfood run, the
  coordinator sends back a report that marks a condition as met without
  evidence.
- **Target:** templates task; S2.

### R12 Per-member file names stay

Each file that a member writes must keep its member name (ADR 0012). The
templates must not use names per role or per persona.

- **Target:** templates task (constraint).

## 4. Persona access and build checks

### R13 Access class on each persona

The persona format should have an access class: `coordinator`,
`read-only` or `read-write`. The class must:

- add the standard allow and deny rules for the class, so that personas do
  not copy them;
- make the build fail when a persona's rules conflict with its class. At
  minimum: `Agent` or a send-to-all rule on a persona that is not a
  coordinator; an `Edit` allow rule outside the persona's own task files on
  a `read-only` persona; an auto-accept edit mode on a persona that is not
  `read-write`.

- **Why:** today the reviewer's lack of edit access depends on a list that
  nothing checks.
- **Check:** build tests with a persona that breaks each rule above, each
  failing with a clear error.
- **Order (owner, 2026-12-13):** build the additive list merge first, as
  planned; it removes the copies of each rule, project rules too. The
  access class comes after it as a **build check only**: it refuses rules
  that conflict with the class and adds no rules. So the first bullet of
  this requirement is dropped, and rules are inherited in one way only.
- **Target:** an ADR for the access class, after the additive list merge.

### R14 No cross-member file access

The build should refuse a team in which the `Edit` allow rule of one member
matches a file that another member owns. This extends R13.

- **Target:** backlog row "Design a check that refuses a team where the Edit
  allow rule of one member reaches an own task file of another member".

## 5. Hooks

### R15 Hooks fail closed

Each generated hook must block the tool call when the hook cannot run: the
script is missing or crashes, `python3` is missing, or the hook times out.
The hook command must be wrapped so that any failure gives the blocking
exit code.

- **Why:** a hook that fails open turns a rule into a suggestion without
  any sign.
- **Check:** live tests that delete the script, put a failing `python3`
  first on `PATH`, and make the hook sleep past its timeout. Each call must
  be refused.
- **Target:** the send-message hook backlog rows (timeout, `python3`
  choice, managed settings).

### R16 A log of refusals

Each refusal by a generated hook must be appended to a log in the team's
`state/` folder: time, member, tool, reason, and the first 100 characters of
the input.

- **Why:** run reports can count refusals, and do not have to find them on
  screens.
- **Check:** a refused `SendMessage` in a live test adds one line to the log.

### R17 Allow the form of a command

A future Bash rule or hook that guards a git or gh command (for example
I-20/I-21) must allow the exact forms that are permitted and refuse
everything else. It must not try to list the forbidden forms. git accepts
shortened options, options after positional arguments, and other spellings,
so a list of bad forms always misses one.

- **Target:** constraint for when the owner takes up I-20/I-21 again.

## 6. CLI

### R18 `agent-team doctor`

A new command should check what a team run needs and say how to fix each
gap: `claude` and `hc` on `PATH`, git 2.38 or later, `python3`, a codegraph
index when a member uses codegraph, the characters of the data folder, and
the trust of the project folder.

- **Why:** most gaps from the fresh-clone run are checks that a command can
  make.
- **Check:** each check has a test with the tool present and absent.
- **Target:** its own task after the README starting-instructions task,
  with one ADR for R18 and R19. The README task stays docs only and records
  each gap; this task builds the checks from that list.

### R19 `agent-team smoke`

A new command should start each member of a built session headless with
one cheap turn, and check that it loads its settings, its hooks and its
prompt.

- **Check:** a session with a broken hook path fails `smoke` and names the
  member.
- **Target:** same as R18.

## 7. Running members in herdr

The coordinator prompt must hold these rules:

- **R20** Put the first task in the `hc run` command, not in a later `send`.
  A send to a member that is still starting can be lost. If the task was not
  sent, read the member's screen first, because a trust prompt may be open.
  (Backlog row on the trust prompt.)
- **R21** Never answer a permission prompt of a member. A blocked member
  needs the user.
- **R22** Wait with one `hc wait` per tool call. Do not use sleep loops.
- **R23** Run at most 3 members at once, unless the task prompt gives
  another number. Run heavy builds and full test runs (for example
  `make check` and `go test -race`) one at a time. Reading, design and
  review can run in parallel.
- **R24** Ask the user for decisions (scope, risk, cost), not for
  permission to follow the rules.

- **Target:** S2.

## 8. Models

### R25 A model policy with reasons

The persona docs must have one table: the model and effort of each core
persona, and the reason. Use the strongest model where judgment is the
product (coordinator, architect, adversarial reviewer, diagnosis). Use a
cheaper model for work done against a written design or checklist. A member
must not move to a costlier model without a reason in `log.md`.

- **Target:** persona docs; S2.

## 9. Personas

### R26 Adversarial reviewer additions

The adversarial reviewer should add, to its requirements → facts → compare
method:

- an attack checklist for each kind of work: code, tests, designs, docs;
- at most five minor findings, grouped;
- a list of what it checked and what it did not, in each verdict. It must
  not approve after a read alone.

- **Target:** the backport of I-1.

### R27 Diagnosis persona

A new persona should take an issue to a reproduced root cause, give at
least two fixes with their cost and benefit, and a way to prevent it. It
reads only, and writes only its own report.

- **Target:** after the product-manager persona.

### R28 Architect persona

A new persona should write a design with options, the decision, the
interfaces, and a list that keeps what it verified apart from what is
unknown. Its design is the input to the design gate (R3).

- **Target:** after R27.

### R29 Separate tester (trial)

The parallel-developer trial should test a tester member that writes tests
in the same worktree as the developer, on files that the brief assigns to
it.

- **Target:** parallel-developer trial.

## 10. Later

### R30 Subagent mode (should)

A built session could also give its personas as Claude Code agents for the
coordinator, so that a light path runs without herdr. The agents must be
generated into the session folder, not the user's Claude home. Before this
work, probe that the persona's deny rules and hooks apply in a subagent.

### R31 Provider capability matrix

Before a second provider, each provider must declare what it can enforce
(hooks, deny rules, tool lists). The build must refuse a persona whose
access class needs enforcement that its provider does not have. A
`read-only` persona must never run on a provider that cannot enforce
read-only.

## 11. Constraints

- **C1** Members are not installed into the user's Claude home. The session
  folder stays the whole contract.
- **C2** Rules are enforced with native allow and deny rules and small
  generated hooks, not with a hook that parses shell text.
- **C3** Organization-specific rules (ticket systems, PR tools, CI rules)
  go in a project layer or an extension library, not in core fragments.
- **C4** Personas are added one at a time, each with a dogfood run.
- **C5** The landing rule stays: land only a tip that a review of the whole
  branch names.

## 12. Owner decisions of 2026-12-13

1. **R13 and the additive list merge.** The additive list merge comes
   first. The access class comes later, as a build check only.
2. **R4.** At most 3 scoped review rounds. The merge verdict of a fresh
   reviewer is a gate, not a round. After 2 failed merge verdicts in a row,
   the user decides.
3. **R9.** Add `status.md`, written only by the coordinator. Keep `log.md`
   as the coordinator's append-only history. Members keep their rulings in
   their reports.
4. **R18 and R19.** A task of their own after the README task, with one ADR
   for both commands.
5. **R23.** 3 members at once by default; heavy builds and full test runs
   one at a time.
6. **R33.** Added on 2026-12-14: a run ends with a hand-off file, committed
   in `.agent-team/feedback/handoffs/`, and the next run is a new team.
7. **R34.** Added on 2026-12-14: an improve step between runs replaces the
   `-process` task. The trials that the user approved on 2026-12-14 still
   wait for the S2 design review (section 13).

## 13. Questions for the S2 design review

The owner decided on 2026-12-14 that the design review of S2 runs on Fable
and answers these questions. The inputs are the run records, the process
notes in `log.md`, the notes from outside the team, and the register.

1. How can the members be made more foolproof? They repeat process
   mistakes: a `cd` sent in the same batch as the commands that need it,
   cleanup with relative paths, no stop on a wrong check output, fixes that
   break an owner decision, and two rules that conflict. Prefer mechanisms
   (hooks, scripts, build checks, the broker) to more prompt text.
2. How can the process feedback workflow of the process steward and the
   lead be made leaner? A `-process` task follows each task, and process
   text gets the full review cycle. For example, task
   `2026-12-12-developer-report-name-process` took 22 fix rounds and 7
   verdicts. The register has 57 rows in `proposed` that no one decided
   (count of 2026-12-15): say how each is decided, merged or closed.
3. How do proposed trials fit the workflow with smaller vertical slices:
   when a trial starts, which slice carries it, how its runs are counted,
   and how its text is reviewed?
4. How does the hand-off of R33 fit the workflow: who writes it, what the
   next team reads, and how the queue is ordered?
5. How does the improve step of R34 fit the workflow: who proposes the
   changes, how they are checked, and how a change that did not help is
   retired?
