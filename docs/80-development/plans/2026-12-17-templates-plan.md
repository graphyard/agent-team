# Plan: task file templates, the task check command and the definition of done

Date: 2026-12-17. Branch: `task/2026-12-17-templates`. Round 1 of the task is
this plan, the design and ADR 0037. Fix round 1 puts the answers of the owner to
the six questions (T-9 to T-14) into the plan, the design pages and the ADR. Fix
round 2 does the same for the answers T-15 to T-22 to the eight points that fix
round 1 left open (N1 to N8). Fix round 3 answers the plan review (R1-1 to R1-11)
and puts the answers T-23 to T-30 into the plan, the design pages and the ADR.
Fix round 4 answers the second plan review (R2-1 to R2-10 and the rest of R1-5 and
R1-6) and puts the answers T-31 to T-39 into the plan, the design pages and the
ADR. Fix round 5 starts the code (T-44). Its first commit answers the third plan
review (R3-1 to R3-7) and puts the answers T-40 to T-43 and T-45 to T-47 into the
plan, the design pages and the ADR; the later commits build the plan in the order
of section 8. Rounds 1 to 4 wrote no code. The owner decided (T-1) that a reviewer
checks this plan before the code. Rounds of this plan review do not count toward
the limit of review rounds; the code gets the usual three (T-38), a fourth one
that is scoped to fix round 11 (T-63) and a fifth one that is scoped to fix round
14 (T-68). From fix round 5 a review looks at the code and the plan together
(T-44).

## 1. Goal

Give the core team workflow templates for its task files, so that each brief and
each report has a fixed shape that a member and a command can check: one brief
header (R10), one report shape with a fixed verdict (R11), per-member file names
(R12) and a DONE WHEN for each brief (R32). Fold in the decided content of the
developer definition of done of this repository and the owner rule of test-driven
development (T-4).

Design pages: [team workflow, sections 5.1 and 5.2](../../30-team-workflow.md#51-the-task-file-templates),
[configuration generator, sections 7.1, 8, 9, 9.4, 10 and 10.1](../../20-config-generator.md),
[process feedback, section 4.1](../50-process-feedback.md#41-the-definition-of-done-of-the-developer).
ADR: [ADR 0037](../../90-decisions/0037-task-file-templates.md) (Accepted).
Requirements: [R9 to R12 and R32](2026-12-13-orchestration-requirements.md).

## 2. Where each owner decision and requirement goes

| Source | Decision or requirement | Criteria |
|---|---|---|
| T-1 | This task: templates, the brief check command, Dependents, the developer definition of done with S10, the red run rule, ADR 0037. A later task: protocols. The reviewer checks the plan before code. | All; A21 (the order of rounds) |
| T-2 | Templates in `library/templates/<name>.md`, copied into the session folder, named by `{{team.templates_dir}}`; replaced by name by a project or extension library. This is the original text of the owner; T-27 replaces the names (`task-templates/`, `{{team.task_templates_dir}}`, manifest `task_templates`) | A1, A2, A3, A4 |
| T-3 | `agent-team task check <task folder>` checks each brief and the report header; the lead runs it before each hand-off; ADR 0037 records it | A9, A10, A11 |
| T-4 | The core developer text asks for the red run of each code change (T-13 says which changes); the core reviewer text checks it. No skill is loaded in this task | A16, A17 |
| T-5 | Report, review and verdict start with the R11 header; the values of `VERDICT` for each; counts of P0, P1, P2 | A6, A10, A27 |
| T-9 (Q1) | The lookup of capabilities: project, then extension libraries in `project.yaml` order, then core; the first match wins | A2 |
| T-10 (Q2) | One command `task check` with two groups of checks; this task builds the template group on `<task folder>`; the orchestrator task adds the session form and its gate checks and updates `docs/40-orchestrator.md` section 5.2; a pointer in that section now | A9 |
| T-11 (Q3) | In `DEPENDENTS` a bare `none` is refused; the value reads `none: <reason>`; other fields need text that is not empty and not the placeholder (T-18 widens the refused words) | A26 |
| T-12 (Q4) | The full fit check of `VERDICT` to the counts; problem kind `verdict-fit` (T-17 and T-20 refine it) | A27 |
| T-13 (Q5) | The red run for a change that a test covers, a prompt or template change that a golden test covers included; a pure docs change has none (T-19 adds the case that no test covers) | A16, A17 |
| T-14 (Q6) | A template `task-brief`, written by the lead once for each task as `task-brief.md`, with the parts of R6, checked by `task check`; the member conditions refer to the task conditions (R32) | A24, A25 |
| T-15 (N1) | The clause `serves <T-IDs>` or `serves gates` is required in each member `DONE WHEN` item; `task check` refuses an item without it | A24, C30 |
| T-16 (N2) | The `T<n>` IDs are part of the task `DONE WHEN` text and of its copy in each member brief; the later byte check compares with the IDs. `CONTEXT`, `PERSONAS` and `CONSTRAINTS` may be `none` | A25 |
| T-17 (N3) | A `Not checked` item is at least one list item under a `## Not checked` section of the verdict | A27, C31, C35 |
| T-18 (N4) | In `DEPENDENTS` each of `none`, `n/a`, `na`, `-`, `nothing`, `no` is refused (any case, blanks and a final full stop trimmed) unless followed by `: <reason>`; an empty reason is refused | A26, C28 |
| T-19 (N5) | A prompt or template change that no test covers: the developer first adds or extends a test that fails without the change, so that each change of behavior has a red run | A16, A17, C33 |
| T-20 (N6) | A separate kind `open-fit` for `needs-decision` or `blocked` with `OPEN: none`; `verdict-fit` only for the count fit; 15 kinds (T-41 adds `heading-before-header`, 16) | A10, A12, A27, C12 |
| T-21 (N7) | The rows `task-brief.md` and `status.md` stay in the table of task files (50 §7.1) | section 7.2 |
| T-22 (N8) | `no-task-brief` applies only when a brief has the field `TEMPLATE`; older folders are not flagged for it | A25, C29 |
| T-23 | A change that does not change what a member does or what a check accepts (a typo, a rewording with the same meaning) has no red run, like a docs change; the report says why. T-35 sets the rank of a missing reason (it replaces "a missing red run and a missing reason is P1"). T-64 replaces the words of this row that say which change has no red run | A16, A17, C33 |
| T-24 | `task check` skips the template checks for a brief with no `TEMPLATE` field: it checks only the file name and the rounds, prints a note line, and exits 0 when nothing else fails. Older task folders pass | A25, A28, C29, C36 |
| T-25 | Each round of an output file with several rounds is a `## Round <n>` section (or the round heading of the file kind) that starts with its own field lines; a field value ends at the next field line or the next heading; `task check` checks the newest round; earlier rounds stay as written; a file with one round may have its header at the top | A6, A13, A28, C19, C37 |
| T-26 | An output file of a member whose newest brief has no `TEMPLATE` field gets the same skip as T-24 (name and rounds only, a note line). `task-brief.md` is always checked. A skipped file counts as checked for exit code 0 | A25, A28, C36 |
| T-27 | New names: library folder `task-templates/`, session folder `machines/<machine>/task-templates/`, variable `{{team.task_templates_dir}}`, manifest field `task_templates` (replace the names of T-2). T-33 renames the Go names too | A1 to A4 |
| T-28 | A project template with a new name that ends in `-brief` must hold the header fields of the core member briefs; the check refuses it otherwise. T-32 puts the check in the library loader | A2, A29, C38 |
| T-29 | Step 1 of `library/fragments/claude-coding.md` is the one home of the red run rule, with the cases of T-13, T-19 and T-23. Check 10 of the definition of done asks only for the evidence and links step 1. A test checks that the developer prompt states the rule once | A16, A17, A30 |
| T-30 | The core lead has a rule for each `VERDICT` value of a report, a review and a verdict: what it does next. The orchestrator uses it in S2 | A31 |
| T-31 | The table of lead actions for each `VERDICT` (30 §7) is confirmed as written | A31 |
| T-32 | The T-28 check runs in the library loader: `validate`, `build` and `task check` all refuse a project `-brief` template without the core brief header | A2, A29, C38; R-11 |
| T-33 | The internal Go names rename too (`Template` to `TaskTemplate`); this replaces plan ruling R-14 | A2, A29, C21, C38; section 6, R-14 |
| T-34 | A skipped (older) brief keeps the round checks of T-24; an archived folder with a real round gap fails. `task check` is meant for open task folders | A28, C41 |
| T-35 | The report lists each change that has no red run with its reason in a few words ("docs only", "same-meaning reword"). A missing line is P2; a missing red run for a change of behavior stays P1 | A16, A17, C33 |
| T-36 | One level-1 `#` title line may come before the header; the templates show it. Any other heading before the fields is a problem with a clear kind (T-41 gives the kind) | A5, A28, A32, C19, C42 |
| T-37 | Steps 3 and 4 of `library/fragments/claude-coding.md` are the one home of the order of the checks (as T-29 for the red run); check 7 of the definition of done asks only for the evidence and links them | A15, A30 |
| T-38 | Rounds of the plan review do not count toward the limit of review rounds; the code gets the usual three | Plan header |
| T-39 | A rule-home table in the plan lists each rule that the design states, its one home and the joined-line search that shows no other full statement; each later round keeps it current and the reviewer checks it | Section 13 |
| T-40 | Steps 3 and 4 of `library/fragments/claude-coding.md` give the order: the linter and its fixes, then the simplify review and its fixes, then all checks of the repository (this is the order of the text of T-37) | A15, A30 |
| T-41 | A heading before the fields, other than the one level-1 title (T-36), is a problem of a new kind `heading-before-header`; 16 kinds (T-20 had 15) | A10, A28, C42, R-16 |
| T-42 | A file is an optional `#` title, then either the header, or round sections that each have their own header; so `# Title`, `## Round 1`, the fields passes | A28, C42 (d) |
| T-43 | The T-33 rename covers the Go names that mean a task file template: the 7 names in `internal/resolve`, `templates.go` and the 2 tests named for an error type, as R-14 lists; the names of `taskfile` stay | R-14, section 6 |
| T-44 | The code starts now. The first commit of fix round 5 fixes the third plan review (R3-1 to R3-7) and adds T-40 to T-43 and T-45 to T-47; the code follows in the order of section 8, with a red run for each change of behavior. Review rounds look at the code and the plan together | Plan header; section 8 |
| T-45 | A file may have a header at the top and later round sections. The header at the top counts as round 1, each later round is a section with its own header, and `task check` checks the newest | A28, C37, C44 |
| T-46 | `heading-before-header` applies only when the file has no header at all: no field line at the top and no round section with field lines. A round section with no field line before a later one with field lines is not a problem | A28, C42, C44 |
| T-47 | A file that gets `heading-before-header` gets that one problem only, not `missing-field` for each field | A28, C42 |
| T-48 | The commit message check refuses `wave`, `round`, `slice`, `phase`, `batch` and `stage` with a number, and an owner decision ID (`T-<n>`). It allows `step <n>`, a step of a document, and lesson IDs, because a commit that updates a lesson names it. The attribution refusals stay | A18, C25 |
| T-49 | Before the review of the whole branch, each message of `origin/main..HEAD` that the check refuses is reworded. The content of the commits does not change | A18 |
| T-50 | This task does not refuse the member name `task-templates`. The lead adds it, with `plugins`, to the backlog row on the machine folder layout | out of scope |
| T-51 | The template `log` has one short example entry under a heading that marks it as an example, with no name, path or decision of a project. It shows that the dated entry shape is meant, not topic sections | A7 |
| T-52 | The red run rule moves into a core fragment of its own, `fragments/red-run.md`, which step 1 of the coding workflow and the review rubric include. This amends T-29: the fragment is the one home | A16, A17, A30 |
| T-53 | The results of the `DONE WHEN` items are only in the field `DONE WHEN` of the report. The table of the definition of done holds only the 10 checks | A15 |
| T-54 | All six P2 findings of review round 4 are fixed in this task | A12, A14, A27 |
| T-55 | Two briefs of one member with one `VERDICT NUMBER`: `task check` reports the later one as `bad-value`, and the message names the other | A12 |
| T-56 | A wrong form of `VERDICT NUMBER` is `bad-value`, and the test of the hint for an older round is completed; the four weak hints go to the backlog | A12 |
| T-57 | The core lead needs `agent-team` on its `PATH`, in a version that has `task check`; README and the design name it, and the lead does not report a check that the command did not do as passed | A14 |
| T-58 | The sentence of check 1 about an answer or a ruling with more than one reading stays in the core: an exception of the owner to the two-run rule of 50 section 8.2. It changes decision G3-4 for the trial `L-20261216-e03781` | A15 |
| T-59 | R6-1 is fixed now: the lead prompt and 30 section 5.1 give the next `VERDICT NUMBER` to the round file that sends a verdict back. No review round follows; the adversarial reviewer judges it with the whole branch | A14 |
| T-60 | (V1-1 of verdict 1) The lead resumes from `status.md`: it reads `status.md` for the current state and `log.md` for the history. In an older folder that has `log.md` and no `status.md`, it continues from the last entry of `log.md`, then writes `status.md`. A folder with no `log.md`, or a branch or a worktree with the task ID and no folder: it stops and asks the user, as before (G3-9) | A14 |
| T-61 | (V1-2 to V1-5 of verdict 1) All four P2 findings are fixed in this task | A23, A26, C19, C28 |
| T-62 | The second case of the red run rule covers each change of behavior that no test covers, not only a prompt or a template: a test is first added or extended, so that it fails without the change. When no test can run the change (for example a CI file), the report quotes a run that shows the old and the new behavior, or says why none is possible. It extends T-19 | A16, A17, C33 |
| T-63 | A fourth code review round, scoped to fix round 11, then verdict 2 on the whole branch by a fresh reviewer | plan header |
| T-64 | (the first open question of fix round 11) The third case of the red run rule exempts only a change that does not change behavior (what the code or a member does, or what a check accepts). This replaces the words of T-23 | A16, A17, C33 |
| T-65 | (the second open question of fix round 11) `DEPENDENTS` is refused only when the whole value is one list item that says none. An item `- none` next to a real item, or two such items, passes | A26 |
| T-66 | (V2-1 of verdict 2) The command checks `task-brief.md` itself. When the files to check include a brief that has the field `TEMPLATE`, `task check` also checks `task-brief.md`, when the folder has it and it is not named, and reports its problems. It counts in `checked <n> files`, one time. An ID that `task-brief.md` lacks is reported also when `task-brief.md` has no valid item. The lead prompt does not change | A9, A24, A25, C29, C30, C47 |
| T-67 | V2-2 and V2-3 of verdict 2 are fixed in this task | C14, C26 |
| T-68 | A fifth code review round, scoped to fix round 14, then verdict 3 on the whole branch by a fresh reviewer | plan header |
| T-6 | Templates for `status.md` and `log.md`; a lead rule to keep `status.md` current. The deny rules stay in S2c2 | A7, A14 |
| T-7 | The test for a long phrase shared by two fragments is not in this task | Out of scope; A21 |
| T-8 | Mechanical checks become commands: commit message check, same-kind search, done-table check | A12 (done table), A18, A19 |
| S10 (a) | Each brief template has a DONE WHEN; the done table lists DONE WHEN items first (amended by T-53: the results go in the report field `DONE WHEN`, not in the table) | A5, A15, A24 |
| S10 (b) | The search checks give the exact command and its hits | A15 |
| S10 (c) | Mechanical checks move to scripts or make targets | A12, A18, A19 |
| Trial mechanism | The core has no trial word, no lesson word or ID, no `.agent-team/` path | A20 |
| Backlog part (a) | Dependents: a generic, required field of the core change brief; this repository adds `explain` and the General core check with a persona patch | A5, A22 |
| Backlog part (c) | This repository shows the merged prompts before and after each backport | A22 |
| Backlog: "the files a member may not read" | `MAY NOT READ` in each brief template | A5 |
| R9 | `status.md` next to `log.md`; each member keeps rulings in its report; the lead copies them into `log.md` | A7, A14 |
| R10 | One brief header | A5 |
| R11 | One report shape with a fixed verdict | A6 |
| R12 | File names keep the member name; templates have no member or persona name | A8 |
| R32 | A DONE WHEN for each brief, with IDs; the report gives met or not met with evidence for each ID | A5, A12 |

## 3. Acceptance criteria

Each criterion has an ID. The test names are the names that the code round
creates. Each test is parallel, and each loop counts its cases against a fixed
number (`.claude/rules/quality.md`, section 2). The design page and the ADR of
each criterion are in the last two columns. In the column "Design", 20, 30 and
50 are the pages `docs/20-config-generator.md`, `docs/30-team-workflow.md` and
`docs/80-development/50-process-feedback.md`, and `§` is a section.

| ID | Criterion | Proof | Design | ADR |
|---|---|---|---|---|
| A1 | The core library has `task-templates/` with the 9 templates `task-brief`, `change-brief`, `review-brief`, `verdict-brief`, `report`, `review`, `verdict`, `status`, `log`. The embedded core and its content hash include them. | `TestCoreHasTemplates` (counts 9), `TestCoreHashCoversTemplates` (a changed byte in a template changes the hash) | 20 §7.1; 30 §5.1 | 0037 |
| A2 | A project or extension library replaces a template by name; the first match wins in the order of the lookup of capabilities (T-9): project, extension libraries in `project.yaml` order, core. A replacement keeps each core field line, in order, and may add fields. A new name that ends in `-brief` holds the header fields of the core member briefs (A29). A bad file name in `task-templates/` fails. | `TestTemplatesOverrideByName`, `TestTemplatesLookupOrder`, `TestTaskTemplateFieldsError` (kinds missing and out-of-order, `errors.Is`, `errors.As`, message), `TestTaskTemplateNameError` (folder, `.txt`, upper case, `.md` with no name) | 20 §7.1, §8 | 0037 |
| A3 | `{{team.task_templates_dir}}` is `<session.dir>/machines/<machine>/task-templates` for each member; `explain` and `validate` show `{{session.dir}}/machines/<machine>/task-templates`. | `TestTeamTaskTemplatesDir`, `TestExplainTaskTemplatesDirPlaceholder`, `TestValidateTaskTemplatesDirPlaceholder` | 20 §8 | 0037 |
| A4 | The build copies each template in effect to `machines/<machine>/task-templates/<name>.md` (mode 0644, same bytes) and lists it in `manifest.json` (`task_templates`, sorted). | Golden session test `TestBuildCopiesTemplates`; `TestManifestTaskTemplates`; a test that a project override is in the copy and in the manifest | 20 §9, §9.4 | 0037 |
| A5 | Each brief template starts with a level-1 title line (T-36), then has the 17 common header fields of R10, in the same order, with no heading line between two fields, then the fields of its kind; `change-brief` has `DEPENDENTS`; each has `MAY NOT READ` and a `DONE WHEN` with the item form of R32 (`- D<n> [<kind>] serves <T-IDs>: <condition>`, A24). | `TestBriefTemplatesShareHeader` (3 templates, 17 fields each, the title line first), `TestTemplatesStartWithTitle` (counts 9: each of the 9 core templates starts with one level-1 title line, T-36, R3-6), `TestChangeBriefFields`, `TestReviewBriefFields`, `TestVerdictBriefFields` | 30 §5.1 | 0037 |
| A6 | `report`, `review` and `verdict` start with `VERDICT`, `SUMMARY`, `EVIDENCE`, `FILE`, `OPEN`, `NEXT`, `DONE WHEN`; review and verdict add `COMMIT`, `REVIEW SCOPE`, `FINDINGS`. The fixed values of `VERDICT` in the code equal the placeholders of the core templates. The `report` template has a section `## Rulings` and the `review` and `verdict` templates their sections. | `TestOutputTemplatesHeader` (the field lines, and the `## Rulings` section of `report`), `TestVerdictValuesMatchTemplates` (3 files, 4 + 4 + 2 values) | 30 §5.1 | 0037 |
| A7 | `status` and `log` templates exist; `status` has the fields `STAGE`, `MEMBERS`, `GATES PASSED`, `OPEN FINDINGS`, `STOP AT`, `OWNER DECISIONS`; `log` has one example entry that a task log leaves out, and one entry to fill (T-51). | `TestStatusTemplateFields`, `TestLogTemplate` | 30 §5.1 | 0037 |
| A8 | No template name holds a member or a persona name, and none has the form of a task file. `task check` reads a task file name by the forms of the work folder. | `TestTemplateNamesAreKinds` (counts 9; `task-brief.md` is a task file name that no template name equals), `TestParseTaskFileName` (table with fixed count) | 30 §5.1 | 0037 |
| A9 | `agent-team task check <task folder> [<file>...]`: arguments, project opening, output, exit codes 0, 1, 2. It is the one command `task check` with the template group of checks (T-10); a named `<file>` that is not a regular file is a `file-name` problem, and the default scan does not read a symbolic link: it is not in the count of checked files and has no note (20 §10.1). A run that checks a brief with the field `TEMPLATE` also checks `task-brief.md` and counts it (T-66, A25). | `TestTaskCheckCommand` (exit codes, stdout, stderr), `TestTaskCheckUsage`, `TestTaskCheckNoProject` | 20 §10, §10.1 | 0037 |
| A10 | `task check` finds each problem kind of 20 §10.1 in a fixture task folder, and passes a correct folder. | `TestCheckFixtures` (one fixture for each of the 16 kinds, and 1 that passes; counts the problems of each) | 20 §10.1 | 0037 |
| A11 | `task check` checks no file and exits 1 for an empty folder, and a folder with only `status.md`, `log.md` or other files. | `TestCheckNoFiles`, `TestTaskCheckCommandNoFiles` | 20 §10.1 | 0037 |
| A12 | The `DONE WHEN` items: the report has exactly the IDs of the brief that it answers (30 section 5.1), each `met` or `not met` with text; `done` needs all met; `needs-decision` and `blocked` need an `OPEN` that is not `none`; the problem kind of that rule is `open-fit` (T-20). The `VERDICT NUMBER` of a brief is a number from 1 with no leading zero that no earlier brief of its member has (T-55, T-56). | `TestDoneWhenTable` (cases counted: missing ID, extra ID, bad status, empty evidence, done with a not met, each fails; a correct table passes), `TestOpenFit` (`needs-decision` and `blocked` with `OPEN: none` give `open-fit` and not `verdict-fit`; the other values with `OPEN: none` pass; counted), `TestCheckVerdictNumber` | 20 §10.1; 30 §5.1 | 0037 |
| A13 | A round file has the full header; `ROUND` names the kind of the round, not the title; `ROUND` and `BUILDS ON` fit the file name; the first brief must exist; the round numbers have no gap. An output file with several rounds has a section for each round, and the newest is checked (A28). | `TestCheckRounds` | 30 §5.1; 20 §10.1 | 0037 |
| A14 | The core lead writes each brief from its template, runs `agent-team task check` before each hand-off and on each report, keeps `status.md` current (rewrites it after each hand-off), and copies the rulings of each report into `log.md`. The lead has the allow rule `Bash(agent-team task check:*)`, and does not report the check as passed when `agent-team` is missing or does not know `task check` (T-57). The round file that sends a verdict back has the next `VERDICT NUMBER` (T-59). For a task folder that exists, it reads `status.md` for the current state and `log.md` for the history, and continues from `status.md`; with no `status.md`, from the last entry of `log.md` (T-60). | `TestLeadPromptTemplates` (the prompt names each template once and the command, says that the lead rewrites `status.md` after each hand-off and copies the rulings into `log.md`, has the rule for a missing command, the next number of a verdict and the resume rules, and has no "last status entry"), `TestLeadAllowsTaskCheck` | 30 §5.1, §7 | 0037 |
| A15 | The core `developer` includes `fragments/definition-of-done.md`: the table of the 10 checks, with the results of the `DONE WHEN` in the report field only (T-53), checks 1 to 9 in the order of the trial text, and check 10, the red run. Checks 5 and 6 ask for the exact search command and its hits. Checks 7 and 10 ask only for the evidence; check 7 links steps 3 and 4 of the coding workflow, and check 10 names the red run rule (T-37, T-52). | `TestDefinitionOfDone` (the prompt has the 10 checks once each, in order; the fragment is included by `developer` only; checks 7 and 10 hold no rule text and name their steps or rule) | 30 §5.2 | 0037 |
| A16 | The core reviewer rank text ranks a change that needs a red run by the rule (the first two cases of A17) and whose report has no run and no reason that the rule allows as P1, and a change that needs none by the rule and has no reason line in the report as P2 (T-13, T-19, T-23, T-35, T-62, T-64). It does not say again what has a red run: it includes the rule (A17, T-52). | `TestRubricRedRun` (the rubric has the P1 sentence and the P2 sentence once each and includes the rule; `reviewer` and `adversarial-reviewer` get them through the fragment; no other member has them), `TestRedRunRuleInPrompts` (the merged prompts of `developer` and of both reviewers hold each case once, `lead` none) | 30 §6, §7 | 0037 |
| A17 | The red run rule has one home, `library/fragments/red-run.md` (T-52), which step 1 of `library/fragments/claude-coding.md` and the rubric include. It has four cases: a change that a test covers (a golden test of a prompt or template included) quotes the test command and its failing output before the change (T-13); each change of behavior that no test covers, a prompt or template change included, needs a test that fails without the change first, and a change that no test can run quotes a run of the old and the new behavior or says why none is possible (T-19, T-62); a change of docs only, and a change that does not change behavior: what the code or a member does, or what a check accepts (a typo, a rewording with the same meaning) have no red run, and the report lists each such change with its reason in a few words (T-23, T-13, T-35, T-64). Check 10 of the definition of done asks only for the evidence in the report (the quoted run, or the reason line) and names the rule; it states no case. | `TestCodingWorkflowRedRun` (step 1 includes the fragment, which has the four cases, once), `TestDefinitionOfDone` (check 10 has no case text and names the rule), `TestCodingRulesOnce` (A30) | 30 §5.2, §6 | 0037 |
| A18 | A commit message check script of this repository fails on an attribution trailer, a "Generated with" line and a process word (T-48), on a merge commit, on a base that git cannot resolve, and when it checked no commit. It passes a step of a document and a lesson ID (T-48). | `TestCheckMessagesScript` in `internal/tools/scripts_git_test.go`, against `git` on temporary repositories (counts the commits that git lists and the commits that the script checked) | 50 §4.1; 10-static-analysis | 0037 |
| A19 | A same-kind search script of this repository prints `file:line` for each hit of the joined-line search over `git ls-files`. | `TestSameKindScript` (against a fixture repository; the hits equal the lines that Perl prints for the same patterns, counted) | 50 §4.1 | 0037 |
| A20 | The new core text, templates included, passes the General core tests and holds no trial word, no lesson word or ID and no `.agent-team/` path. A template holds no `{{...}}`. | `TestCoreLibraryIsGeneral` (existing, counts the new files), `TestGeneratedTextIsGeneral`, `TestTemplatesHaveNoVariables` (counts 9) | 20 §7.8 | 0019, 0037 |
| A21 | The plan, the design and ADR 0037 exist in round 1 and the fix rounds, and no code. | `make mdlint`; the commits have only the files of section 9 | this plan | 0037 |
| A22 | This repository's project layer: `developer-done.yaml` keeps only the project parts (50 §4.1); the lead patch adds `explain` and the General core check to the guidance for `DEPENDENTS`; the report of the code round shows the merged prompt of each affected member before and after (`agent-team explain`). | `TestProjectPatchesBuild` (the core team of this repository builds), `agent-team lock` and `agent-team validate` output in the report; the before and after files in the task folder | 50 §4.1 | 0037 |
| A23 | The docs, the package map and the status lines agree with the code (section 7 lists the pages). | The checks of section 8 | all | 0037 |
| A24 | The `DONE WHEN` item of a brief is `- D<n> [<kind>] serves <T-IDs>: <condition>`, where `<T-IDs>` is `gates` or a list of IDs of `task-brief.md`. A `T` ID that `task-brief.md` lacks, also when the file has no valid item (T-66), and a missing `serves` clause are problems (`done-when`; the clause is required for each item, T-15). A checked brief that has the field `TEMPLATE`, in a folder with no `task-brief.md`, is a problem too (`no-task-brief`, A25). | `TestCheckDoneWhenItems` (counts the bad items, `serves` cases included), `TestCheckServes` (known `T` ID, unknown `T` ID, `gates`, a list, no clause), `TestCheckTaskBriefStates` | 20 §10.1; 30 §5.1 | 0037 |
| A25 | The template `task-brief` has the field lines `TASK ID`, `GOAL`, `CONTEXT`, `PERSONAS`, `CONSTRAINTS`, `STOP AT`, `DONE WHEN`, `REPORT`. The lead writes `task-brief.md` once for each task. `task check` reads it by the default file set and checks its fields, `TASK ID`, and its `DONE WHEN` items `- T<n>: <condition>` (no ID twice, no leading zero). The ID is part of the text of the item and of its copy in each brief (T-16). `CONTEXT`, `PERSONAS` and `CONSTRAINTS` may be `none`. A checked brief that has the field `TEMPLATE`, in a task folder with no `task-brief.md`, gives `no-task-brief`. A run that checks only brief files with no `TEMPLATE` field, or no brief file, does not report it (30 section 5.1). A brief with no `TEMPLATE` field is skipped with a note (T-22, T-24). `task-brief.md` is never skipped (T-26). A run that checks a brief with `TEMPLATE` and does not name `task-brief.md` checks it too, when the folder has it, and counts it one time (T-66). The core lead names the template and the file. | `TestTaskBriefTemplateFields`, `TestCheckTaskBrief` (present and correct, missing with a templated brief, missing with only briefs that have no `TEMPLATE`, a field missing, `none` in the three parts that allow it, `T0`, `T01`, `T1` twice, wrong `TASK ID`, `task-brief.md` next to briefs that are skipped), `TestCheckTaskBriefStates`, `TestCheckTaskBriefOfNamedBriefs`, `TestLeadPromptTemplates` | 20 §10.1; 30 §5, §5.1 | 0037 |
| A26 | In `DEPENDENTS` a value that is only one of `none`, `n/a`, `na`, `-`, `nothing`, `no` is refused, with any letter case, blanks around the value and a final full stop ignored (T-18), alone or as one list item (T-61). An item `- none` next to a real item, or two such items, passes (T-65). The form `<word>: <reason>` passes when the reason is not empty and is not one of the words. Other text passes, also text that starts with a word (`no callers`, `nonexistent`). Another field is refused only when empty or the placeholder. | `TestCheckDependents` (counts the cases: each refusal and each pass) | 20 §10.1; 30 §5.1 | 0037 |
| A27 | `task check` checks that `VERDICT` fits `FINDINGS`: `approve` P0 = P1 = P2 = 0; `approve-with-nits` P0 = P1 = 0; `changes-requested` P0 + P1 at least 1; `merge` P0 = P1 = 0; `no merge` P0 + P1 at least 1 or a section `## Not checked` with at least one list item (T-17); `blocked` no rule. The problem kind is `verdict-fit`. A report with `needs-decision` or `blocked` and `OPEN: none` is another kind, `open-fit` (T-20, A12). | `TestVerdictFit` (each value with a fitting and a non-fitting count, counted; `blocked` with any counts passes) | 20 §10.1; 30 §5.1 | 0037 |
| A28 | The parser and the checks follow the rules of 30 §5.1 for field lines, heading lines, fenced blocks, the header with its optional title line, and the round sections of an output file (T-24, T-25, T-26, T-34, T-36). A field value ends at the next field line or heading line; a heading line or a field line in a fenced block is text; `#123` is not a heading line; a title line may come before the header; the newest round of an output file is checked and an earlier round is not, and a header at the top counts as round 1 before later round sections (T-45); a value line that starts with a capital word and a colon is a field line (`unknown-field`); a file with no header and no round section that has a heading line other than the title gets the one problem `heading-before-header` and no `missing-field` (T-41, T-46, T-47), and a file with no such heading gets `missing-field` for each field. A brief with no `TEMPLATE` field, and an output file whose brief (30 section 5.1) has none, are skipped: the command checks the file name, the rounds and (for an output file) the brief of the member, prints one note line `<file>: note: <message>` to the error output, counts the file as checked, and exits 0 when nothing else fails. The round checks stay for a skipped brief, so a gap in the round numbers of skipped briefs fails. | `TestParseFields` (the inputs of C19), `TestCheckRounds`, `TestCheckOutputRounds` (two rounds with the first wrong and the newest right passes; the reverse fails; counted), `TestCheckHeader` (C42, C43, C44), `TestCheckSkipsOlderFiles` (fixtures: the folder of this task, whose briefs have no `TEMPLATE` field, counts the notes and 0 problems; the same files with a round gap, C41; an older first brief with a templated round, C40) | 20 §10.1; 30 §5.1 | 0037 |
| A29 | A project or library template with a new name that ends in `-brief` holds the header fields of the core member briefs (the field lines of `change-brief` up to and including `HOW TO REPORT`, same order). `validate`, `build` and `task check` refuse it otherwise, with the error of A2, from the library loader (T-28, T-32). | `TestTaskTemplateNewBriefHeader` (counts: a new `-brief` with the header passes, without it, with a field out of order, a new name that does not end in `-brief` with no header passes; run through `validate`, `build` and `task check`) | 20 §8; 30 §5.1 | 0037 |
| A30 | The developer prompt states the red run rule once (T-29) and the order of the checks once (T-37). Step 1 of `claude-coding.md` includes the first, and steps 3 and 4 hold the second; checks 7 and 10 of the definition of done hold no rule text. | `TestCodingRulesOnce` (the merged prompt of `developer` holds the case text of A17 once and the order text of steps 3 and 4 once; checks 7 and 10 have none; the fragment `definition-of-done.md` names the red run rule and links steps 3 and 4), `TestCodingWorkflowCheckOrder` (steps 3 and 4 give the order: linter, simplify, full checks) | 30 §5.2, §6 | 0037 |
| A31 | The core lead has a rule for each `VERDICT` value of a report, a review and a verdict (T-30): `done`, `blocked`, `needs-decision`, `failed`, `approve`, `approve-with-nits`, `changes-requested`, `merge`, `no merge` (9 distinct values; `blocked` is shared by a report and a review). The actions are the table of 30 §7, confirmed as written (T-31). The orchestrator uses the same rule in S2. | `TestLeadRoutesVerdicts` (counts 9 values, each in the lead prompt with its next step, once) | 30 §7 | 0037 |
| A32 | The rule that a member writes each round of its output file as a new level-2 section that starts with its own field lines, and does not change an earlier round (T-25), has one home, `fragments/work-folder.md`, which `base` includes for each member. The prompt of each core member that writes a file (`developer`, `reviewer`, `adversarial-reviewer`) holds it once; `reviewer.yaml` and `adversarial-reviewer.yaml` do not state it again. The IDs `R<round>-<number>` and the check of each open finding stay in the project (D15, R3-1). | `TestRoundRuleOnce` (the merged prompt of each of the 4 core members, `lead`, `developer`, `reviewer` and `adversarial-reviewer`, holds the rule once; the persona files `reviewer.yaml` and `adversarial-reviewer.yaml` do not hold it) | 30 §5.1, §6, §7 | 0037 |

## 4. Design rulings in the plan

The brief asks the plan to say where each mechanical check lives (T-8) and to
answer the edge cases of the lead. The rulings below are mine, but for those
marked (lead). A reviewer or the owner can change one; the cost if wrong is the
last part of each.

- **Ruling R-1: round files have the full header.** Why: the newest file is then
  complete and `task check` has one rule; a merge of the first brief and the
  rounds would be a second format. Cost if wrong: the lead copies more text in
  each round, and a lead can drop a condition quietly. The list of removed
  lines of the orchestrator task finds that later.
- **Ruling R-2: the checks read the templates in effect, not the session
  folder.** Why: a lead can run the command before a build, and a project
  override applies at once. Cost if wrong: a template changed after the build
  differs from the copy that the members read until the next build.
- **Ruling R-3: the fixed values of `VERDICT` and the status words are in the
  code and in the placeholders of the core templates, with a test that compares
  them.** Why: the routing and the fit rules need the values in code, and the
  members read them in the template. Cost if wrong: a project that changes a
  placeholder text changes nothing in the check.
- **Ruling R-4: a replacing template must keep the core fields; it may add
  fields.** Why: R10, R11 and R32 stay true in each project. Cost if wrong: a
  project cannot remove a field it does not want.
- **Ruling R-5: where each mechanical check lives (T-8).** The check of the
  `DONE WHEN` items is part of `task check` (core, general). The commit message check is a script
  of this repository, `scripts/check-messages.sh`, because the rules for trailers
  and process words are project rules (the harness of a project can even ask for
  a trailer). The same-kind search is a script of this repository,
  `scripts/same-kind.sh`: the core text asks for "a search that joins lines, with
  its exact command and hits", and the tool (Perl, `rg` missing) is a fact about
  this repository. Cost if wrong: another project writes its own script.
- **Ruling R-6: the lead is the only member with the allow rule for
  `agent-team task check`.** Why: T-3 says the lead runs it. A member can run it
  in the `auto` mode, as any command. Cost if wrong: in the `manual` mode a member
  asks the user before it checks its own report.
- **Ruling R-7: the new check of the definition of done is number 10.** Why:
  lessons and reports say "check 5" and "check 6". Cost if wrong: the red run is
  last in the table.
- **Ruling R-8: the briefs of this task do not switch to the templates.** The
  templates do not exist until the code round lands, so the code brief of this
  task keeps the old form. Its first use is the next task. After the landing,
  `task check` runs on the files of this task as a smoke test. The briefs have
  no `TEMPLATE` field, so the command skips their template checks with a note
  line and exits 0 (T-24, T-26; test C36). Cost if wrong: one task without the
  new shape.
- **Ruling R-9: the check does not read `status.md`, `log.md` or `findings.md`.**
  Why: T-3 names the briefs and the report header. T-5 adds the review and the
  verdict. R9 has no check in the brief of the lead. Cost if wrong: a later task
  adds the check.
- **Ruling R-10: a template is copied for each machine, as plugins are.** Why:
  the layout has the `machines/<machine>/` level for more than one machine.
  Cost if wrong: one copy more for each machine.
- **Ruling R-11: the check of a new `-brief` template (T-28) is in the loader of
  the templates (T-32 confirms it).** Why: `validate`, `build` and `task check`
  all load the templates in effect, so one rule serves the three, and a bad
  template fails before a build. Cost if wrong: if the owner wants it only in
  `task check`, a bad template would pass `validate` and `build`.
- **Ruling R-14: the internal Go names rename with T-27 (T-33 replaces the first
  R-14, which kept `Template`).** The owner decided that the names say "task
  template". In `internal/resolve`: `Template` to `TaskTemplate`, `Templates` to
  `TaskTemplates`, `ErrTemplateFields` to `ErrTaskTemplateFields`,
  `ErrTemplateName` to `ErrTaskTemplateName`, `TemplateFieldsError` to
  `TaskTemplateFieldsError`, `TemplateNameError` to `TaskTemplateNameError` and
  `TemplateFieldsKind` to `TaskTemplateFieldsKind`; the file `templates.go` to
  `tasktemplates.go`; the tests named for an error type to
  `TestTaskTemplateFieldsError` and `TestTaskTemplateNameError`. The names of the
  package `taskfile` and the other tests keep their words, because that package
  knows only task file templates and the tests name the concept (the lead may
  widen this). The herdr templates are in `internal/herdr` and keep their names. Cost if
  wrong: a rename in the code round, with no change of behavior.
- **Ruling R-12: a note line goes to the error output, as
  `<file>: note: <message>`.** Why: it is not a problem, and the standard output
  stays the summary of a clean run. Cost if wrong: a script that reads the
  standard output does not see the note.
- **Ruling R-13: the default scan does not read a symbolic link or other file that
  is not regular; a named `<file>` that is not regular is a `file-name`
  problem.** Not read means: the file is not in `Checked`, it has no note and it
  gives no problem. This is not the "skip" of T-24, which counts the file and
  gives a note. Why: a link could point out of the folder. Cost if wrong: a task
  folder that holds a link as a brief would not be checked unless it is named.
- **Ruling R-15: a gap in the round numbers of a member is one `round-gap`
  problem for that member, and its message names each missing number.** Why: one
  fault of a member is one problem, as one missing field is one problem of its
  field. Cost if wrong: the counted test of C41 expects another number. The
  problem names the first round file after the gap, and 30 §5.1 states it (R3-5).
- **Ruling R-16: the kind of T-41 is named `heading-before-header`.** T-41 gave
  this name as an example. Why: it says what the file does wrong. Cost if wrong:
  a rename of one constant, its `String()` text and the rows of the docs.

- **Ruling R-17 (lead): the `/dev/null` argument of `same-kind.sh` stays.** Why:
  it ends the switches of Perl, so that a first name such as `--version` is read
  as a file (`TestSameKindScriptNames` fails without it), and it keeps Perl from
  reading the standard input where `xargs` passes it on. Cost if wrong: one
  argument too many.
- **Ruling R-18 (lead): an item such as `- T1:`, with no condition, gives its
  ID.** Why: the ID is there, so the one right message is that `T1` has no
  condition, and the run fails. Cost if wrong: a brief that serves `T1` gets no
  unknown ID until the condition is written.
- **Ruling R-19 (lead): a tracked link to a missing file fails `same-kind.sh`.**
  Why: a search that did not read a tracked file must not look complete. Cost if
  wrong: a repository with such a link cannot use the search until it is removed.
- **Ruling R-20 (lead): `task check` of a report does not report the bad items of
  its brief, and reads an older brief when the newest round file is a link.**
  Why: the check of the brief, which the lead runs before the hand-off, reports
  the item, and a link is not a file of the folder (R-13). Cost if wrong: a
  report passes although its brief has a problem.

## 5. Corner cases

Each has a test in the code round. The first column has the case of the brief of
the lead (edge cases 1 to 8) or a case that the design implies.

| ID | Case | Result | Test |
|---|---|---|---|
| C1 | A brief with a field missing, empty, in another order, with an unknown field line, or with the placeholder text of the template | `missing-field`, `empty-field`, `field-order`, `unknown-field`, `unfilled-field` | `TestCheckFixtures` |
| C2 | A brief that follows a project template that adds a field and keeps the core fields | passes; the added field is required | `TestTaskCheckProjectTemplate` |
| C3 | `TEMPLATE` names a template that no library has, or one whose name does not end in `-brief` | `unknown-template` | `TestCheckFixtures` |
| C4 | A round file: full header, `ROUND` that does not fit `-fix-<n>`, `BUILDS ON` of a file that does not exist | `bad-value` | `TestCheckRounds` |
| C5 | A round file without its first brief; rounds 1 and 3 without 2 | `no-first-brief`, `round-gap` | `TestCheckRounds` |
| C6 | A `DONE WHEN` condition with no kind, an unknown kind, an empty text, `D0`, `D01`, `D-1`, an ID that overflows, an ID twice | `done-when` | `TestCheckDoneWhenItems` (counts 8 bad items; the `serves` cases are C30) |
| C7 | A report with `VERDICT: done` and a condition not met | `done-when` | `TestDoneWhenTable` |
| C8 | A report with an ID that the brief does not have (a member changed or added a condition), or that lacks an ID | `done-when` | `TestDoneWhenTable` |
| C9 | A report `VERDICT` outside the set (`finished`, `Done`, a review value) | `bad-value` | `TestCheckFixtures` |
| C10 | A review with a verdict of a report, a verdict file with `approve`, `FINDINGS` of another form | `bad-value` | `TestCheckFixtures` |
| C11 | A review or a verdict whose counts do not fit its `VERDICT` | `verdict-fit` | `TestVerdictFit` (A27) |
| C12 | `needs-decision` or `blocked` with `OPEN: none`, or `OPEN: - none` | `open-fit` (T-20) | `TestOpenFit` |
| C13 | A task folder with no task file, only `log.md` and `worktrees/`, or an unreadable folder | `ErrNoFiles`, exit 1; an unreadable folder, exit 1 | `TestCheckNoFiles` |
| C14 | A file `report.md`, `brief.md`, `review.md` with no member, `brief-developer-fix-0.md`, `-fix-01.md`, `-fix-99999999999999999999.md`, `verdict-0-x.md`, an upper case member, `brief-a-fix-1-fix-2.md` (a member name that ends in a round suffix) | `file-name` | `TestParseTaskFileName` (counts 9 names: `report.md`, `brief.md`, `review.md`, the three `-fix-` forms, `verdict-0-x.md`, the upper case member and `brief-a-fix-1-fix-2.md`) |
| C14b | A symbolic link in the task folder, found by the default scan; the same link named as a `<file>` (R-13) | the scan does not read it: it is not in `Checked`, has no note and gives no problem; the named link is a `file-name` problem | `TestCheckFixtures` (counts: the scan checks 0 files of the link and gives 0 notes and 0 problems for it; the named link gives 1 problem) |
| C15 | `brief-developer-fix-1.md` and the member `developer`; the name `developer-fix-1` as a member (refused by `validate`) | the file is a round of `developer` | `TestParseTaskFileName` |
| C16 | A report without a brief of the same member; a review without a brief | `no-brief` | `TestCheckFixtures` |
| C17 | An unknown file that does not start with a task file word (`notes.md`, `findings.md`) | not read, not counted | `TestCheckFixtures` |
| C18 | A named file that does not exist, or is `log.md` | `file-name` problem, exit 1 | `TestTaskCheckCommand` |
| C19 | A file with CRLF line ends (a field line with no text after its colon among them), a BOM, a field name in lower case, a field line in a fenced block, a field line twice, a heading line after the last field, a `NOTE:` line in a value, a fenced `# comment` line inside `EVIDENCE`, a fenced `# comment` line inside a `DONE WHEN` item, a `#123` line in a value, a line of seven `#` characters and a blank | the parser handles each; a lower case line is text; a repeated field is a problem (`field-order`); a heading line ends a value; a `NOTE:` line is a field line (`unknown-field`); the two fenced `#` lines, `#123` and the seven-`#` line are not heading lines, so the value goes on and the later fields stay in the header | `TestParseFields` (counts 11 inputs) |
| C20 | A file of 0 bytes: an output file of a member whose newest brief has a `TEMPLATE` field, a `task-brief.md`, a first brief; a file that is not valid UTF-8 | the output file: one `missing-field` for each field of its template (the parser finds no field line; 7 for `report`); `task-brief.md`: 8; the first brief has no `TEMPLATE` field, so it is skipped with a note; the invalid file is read byte by byte, no panic | `TestParseFields`, `TestCheckFixtures` (counts the problems of each file) |
| C21 | A template that holds `{{...}}`, a template with no field line, an override with a field out of order | `TestTemplatesHaveNoVariables` fails for the core; an override of `log` with no field passes; `ErrTaskTemplateFields` | `TestTaskTemplateFieldsError` |
| C22 | Override by name in the project and in two extension libraries | the first match wins (T-9) | `TestTemplatesLookupOrder` |
| C23 | A prompt that names `{{team.task_templates_dir}}/<name>.md` of a template that the core lacks | the test fails for the core prompts | `TestPromptTemplateNamesExist` (counts the names) |
| C24 | `explain` and `validate` of a team: the variable shows the placeholder, `build` fills it | | `TestExplainTaskTemplatesDirPlaceholder` |
| C25 | The commit message check: zero commits (the base is the tip), a merge commit, a base that is not a ref, a repository that is not this one, a `git log` that fails, a `grep` that fails, each attribution form in a different case, each of the six words with a number, an owner decision ID, a step of a document, a lesson ID, a message with a CR, a very long message | exit 1 for the first three, each attribution form, each word and the owner decision ID; exit 0 for a step and a lesson ID; the script works in any git repository; exit 1 when a command fails | `TestCheckMessagesScript`, `TestCheckMessagesScriptFailedReads` |
| C26 | The same-kind search: no pattern, a pattern that Perl rejects, a hit that spans two lines, a binary file, no hit, a tracked file with no read right, in a folder with no search right, a tracked link to a missing file, a tracked file that is deleted (also with its folder), no tracked file with text on the standard input, a name that ends or starts with `\|`, starts with `>`, `<` or a blank, ends with a blank, is `-` or `--version`, or holds a newline; a run from a subfolder; a run outside a work tree (no repository, the `.git` folder); an index that git cannot read | usage error; error; the line of the first word; skipped; exit 0 and no output; error; error; error; skipped; no output; each name is searched as it is, and none runs a command or writes a file; the whole repository; error; error | `TestSameKindScript`, `TestSameKindScriptErrors`, `TestSameKindScriptNames` (counts 9), `TestSameKindScriptSubfolder`, `TestSameKindScriptNoList` (counts 3) |
| C27 | The hand-off text of a generated prompt, and a team with a member on `verdict` files | the generated text says "report, review or verdict" where a member can write a verdict | `TestGeneratedTextIsGeneral`, `TestHandoffs` |
| C28 | `DEPENDENTS` of each word `none`, `n/a`, `na`, `-`, `nothing`, `no` alone (6); `NONE`, `None.` and `n/a` with blanks around it (3); each of the six words followed by a colon and no reason (6); `none: none` (1); `- none`, `* none`, `12. None.`, `- -`, `- none:`, `- none: none`, and `none:` with `- none` on the next line (7); then `none: no name is added`, `- none: no name is added`, `no callers in the repo`, `nonexistent` and `nap` (5); and, for T-65, a `- none` item before a real item, one after a real item, and `- none` two times (3) | the first 23 give `empty-field` (counted: 23 refused); the last 8 pass (counted: 8 pass) | `TestCheckDependents` |
| C29 | A task folder with `task-brief.md` only; with a brief that has a `TEMPLATE` field and no `task-brief.md`; with a brief that has no `TEMPLATE` field and no `task-brief.md`; with `task-brief.md` that lacks `STOP AT`, has a `T0`, `T01` or `T1` twice, or a `TASK ID` that is not the folder name | `ErrNoFiles` is not raised for the first; `no-task-brief` for the second; no `no-task-brief` for the third (its brief is skipped with a note, T-24); `missing-field`; `done-when` (3 cases); `bad-value` | `TestCheckTaskBrief`, `TestCheckTaskBriefStates` |
| C30 | A member `DONE WHEN` item with no `serves` clause, `serves T9` when `task-brief.md` has T1 and T2, `serves` with no ID, `serves gates, T1`, `serves T1,T2` and `serves T1, T2` | `done-when` for the first three; the last two forms are in the list form and pass; `gates` mixed with an ID is refused (counted: 4 refused, 2 pass) | `TestCheckServes` |
| C47 | A brief that serves `T9`, and `task-brief.md` in each state: missing, a symbolic link, a folder, not readable, 0 bytes, no `DONE WHEN`, an item with no ID, with no colon or with placeholders, one good and one bad item, correct without `T9`, correct with `T9`. Each state with three runs: the brief named, the whole folder, only the report named. Then: `task-brief.md` named too, two briefs, a brief with no `TEMPLATE`, a brief with an unknown template, a named file that sorts after `task-brief.md`, and an earlier verdict brief that cannot be read | missing, a link or a folder: `no-task-brief`; not readable: `file-name` and no claim about the ID; correct with `T9`: no problem; each other state: the problems of `task-brief.md` and the unknown ID on the brief. A report run does not read `task-brief.md`. The task brief counts one time, and the problems are in the order of the files. The unreadable earlier brief gives `file-name` on the brief that is checked | `TestCheckTaskBriefStates` (counts 36), `TestCheckTaskBriefOfNamedBriefs` (counts 6), `TestCheckVerdictNumberUnreadable` |
| C31 | `VERDICT` and counts: each pair of A27 at the border (`approve` with P2 1; `approve-with-nits` with P1 1; `changes-requested` with 0, 0; `merge` with P1 1; `no merge` with 0, 0 and no `## Not checked` section; `no merge` with 0, 0 and the section with one item; `blocked` with each count) | `verdict-fit` for the non-fitting pairs; the others pass | `TestVerdictFit` |
| C35 | The `## Not checked` section of a `no merge` verdict with 0, 0 findings: a section with no item; a section whose only item is `- none`; the heading `## Not checked` inside a fenced block; the heading `### Not checked`; the heading `## not checked`; the section with an item of `-`, `*` and `1.`; an item after a later `## Verdict` heading | the first five give `verdict-fit`; the three markers pass; the item after another heading does not count and gives `verdict-fit` (counted: 6 refused, 3 pass) | `TestVerdictFit` (the section cases) |
| C32 | A brief with `TEMPLATE: task-brief` for a member | `unknown-template` | `TestCheckFixtures` |
| C33 | Eight reports: (1) a change of a prompt that a golden test covers, with no red run; (2) a change of a prompt or a template that no test covers, with no new or extended test and no red run; (3) a change of docs only, with no red run and a reason line (`docs only`); (4) a change of docs only, with no red run and no reason line; (5) a rewording with the same meaning (a typo fix), with no red run and a reason line (`same-meaning reword`); (6) the same rewording with no reason line; (7) a change of behavior that no test can run (a CI file), with a quoted run of the old and the new behavior; (8) the same with no run and no reason | (8), (1) and (2) are P1 (for (2), the coding workflow asks for the test first, T-19); (3), (5) and (7) are no finding (T-13, T-23, T-62); (4) and (6) are P2 (T-35) | `TestRubricRedRun` (the P1 sentence and the P2 sentence, once each), `TestCodingWorkflowRedRun` (four cases, once), `TestDefinitionOfDone` (check 10 asks for the reason line), `TestRedRunRuleInPrompts` |
| C36 | The task folder of this task (briefs with no `TEMPLATE` field, a report with no `TEMPLATE` brief) as a fixture | exit 0, one note line for each skipped file, 0 problems; `task-brief.md`, if present, is checked | `TestCheckSkipsOlderFiles` (counts the notes) |
| C37 | A report with two rounds, `## Round 1` and `## Round 2`, each with its own field lines; the same with the newest round wrong; the same with blank lines between `## Round 2` and its first field line; a report whose rulings and process notes follow its last field; a verdict whose `## Not checked` follows `FINDINGS`; a value line that starts with `NOTE:` | the newest round is checked and an older round is not; the newest wrong gives its problems; the blank lines do not matter; a heading line ends the value, so the body is not part of the last field (counted: 6 cases); the `NOTE:` line gives `unknown-field` and the fix is lower case text | `TestCheckOutputRounds`, `TestParseFields` |
| C38 | A new template `release-brief` with the core member brief header; the same with a field removed; the same with two fields swapped; a new template `notes` with no header (name does not end in `-brief`) | the first and the last pass; the second and the third fail with `ErrTaskTemplateFields` in `validate`, `build` and `task check` (counted: 2 refused, 2 pass) | `TestTaskTemplateNewBriefHeader` |
| C39 | A skipped output file of a member whose newest brief has no `TEMPLATE` field, with and without a brief of the member | with the brief: a note line and counted as checked; without: `no-brief` | `TestCheckSkipsOlderFiles` |
| C40 | A task folder with `brief-developer.md` (no `TEMPLATE` field), `brief-developer-fix-1.md` (has `TEMPLATE`, builds on the first brief) and a templated `report-developer.md`; once with no `task-brief.md`, once with a correct one | the first brief is skipped with 1 note and counted; the round file is checked against its template; the report is checked against the round file; with no `task-brief.md`: 1 `no-task-brief` problem; with it: 0 problems (counted: 1 note, 1 or 0 problems) | `TestCheckSkipsOlderFiles` |
| C41 | An archived folder as the owner described it: `brief-process-steward.md` with no `TEMPLATE` field, then `brief-process-steward-fix-3.md` and later round files, with no `-fix-1` and no `-fix-2` | the briefs are skipped with notes and the round checks stay (T-34): 1 `round-gap` problem for the member (not one for each missing number; R-15), exit 1 | `TestCheckSkipsOlderFiles` (counts the notes and 1 problem) |
| C42 | The header and the title line (T-36): (a) `# Title`, then the fields; (b) `# Title`, a blank line, a sentence, then the fields; (c) the fields at the top with no title; (d) `# Title`, then `## Round 1`, then the fields; (e) `# Title`, then `## Overview` and a paragraph, then the fields; (f) `# Title`, then a second `# Second title`, then the fields | (a), (b), (c) pass; (d) passes, as a file whose only round is the section (T-25, T-42); (e) and (f) give one problem `heading-before-header` each, with a message that names the heading line (`## Overview`, the second `# Second title`), and no `missing-field` (T-41, T-47) (counted: 4 pass, 2 fail with 1 problem each) | `TestCheckHeader` |
| C43 | A heading line between two fields of a header (R3-2): (a) a replacement template for `report` with `## Notes` between `SUMMARY:` and `EVIDENCE:`; (b) a `report` file with the fields `VERDICT` and `SUMMARY`, then `## Notes`, then `EVIDENCE` and the other fields; (c) the same with `### Notes`; (d) the same with `# Notes` as a second level-1 line | (a) `ErrTaskTemplateFields` with the kind missing and the field `EVIDENCE`, in `validate`, `build` and `task check` (the message is the plain "lacks the field"); (b) `## Notes` is followed by a field line, so it is a round section and the newest round: `missing-field` for `VERDICT` and `SUMMARY` (2 problems); (c) the header ends at `### Notes`: `missing-field` for each field from `EVIDENCE` on (5 problems for `report`); (d) the same as (c) (counted: 2 + 5 + 5 problems and 1 error) | `TestCheckHeader`, `TestTaskTemplateFieldsError` |
| C44 | Rounds with a header at the top (T-45, T-46): (a) the header at the top, then `## Round 2` with its own fields (the newest is round 2); (b) the header at the top and `## Round 2` wrong, `## Round 3` right (passes: only the newest is checked); (c) `## Round 1` that holds only text, then `## Round 2` with fields (passes, T-46: the file of this task's review has this form); (d) `## Round 1`, a sentence, then the fields (the fields are not the first line of the section: no round section and no header); (e) a `## Round 1` section with fields, and `## Rulings` after it | (a), (b), (c), (e) pass; (d) gives 1 problem `heading-before-header`; the 0-byte file stays `missing-field` for each field (C20) (counted: 4 pass, 1 fail with 1 problem) | `TestCheckHeader`, `TestCheckOutputRounds` |
| C45 | Verdict files and verdict briefs: (a) the second brief has other condition IDs and each verdict matches its brief; (b) two verdict briefs and only verdict 1 written; (c) a verdict file with the conditions of the other brief; (d) two briefs with one number; (e) no brief with the number; (f) no brief with the number and a brief with no `TEMPLATE` field | (a) and (b) pass; (c) `done-when`; (d) `bad-value` on the later brief, and the verdict is compared with that brief; (e) `no-brief` with the number in the message; (f) a note, no template check | `TestCheckVerdictBriefs` |
| C46 | The `VERDICT NUMBER` of a brief: `01`, `one`, `1.`, `1 (second try)`, `0`, `-1`, a number that does not fit; two briefs of one member with one number; two members with one number | `bad-value` on the brief for each form and on the later of the two briefs; two members pass | `TestCheckVerdictNumber` |
| C34 | `task-brief.md` named in `task check <folder> task-brief.md`; `task-brief-2.md`; `Task-Brief.md` | the first is checked; the second is a `file-name` problem (it starts with `task-brief` and is not the form); the third is not read | `TestParseTaskFileName`, `TestTaskCheckCommand` |

## 6. New exported identifiers: nil, zero, negative and repeated values

`.claude/rules/api-consistency.md` applies. The doc comment of each identifier
states the row.

| Identifier | Nil | Zero | Negative or out of range | Repeated |
|---|---|---|---|---|
| `taskfile.Field` (struct: `Name`, `Value`, `Line`) | n/a | empty field; safe for concurrent reads | `Line` 0 means unknown | n/a |
| `taskfile.ParseFields(data []byte) []Field` | nil and empty data give nil | | not UTF-8 is read byte by byte, no panic | a repeated name gives two fields, in order |
| `taskfile.ProblemKind` (`iota + 1`, `String()` is kebab-case; 16 values: the 13 of round 1, `no-task-brief`, `open-fit` and `heading-before-header`) | | zero is invalid, `String()` gives `unknown` | a value above the last gives `unknown` | |
| `taskfile.Problem` (`File`, `Kind`, `Message`) | | an empty problem has the zero kind | | |
| `taskfile.Problem.String()` | | an empty problem gives `": unknown: "` | | |
| `taskfile.Note` (`File`, `Message`) and `Note.String()` | | an empty note gives `": note: "` | | |
| `taskfile.Result` (`Checked`, `Problems`, `Notes` as `[]Note`; a skipped file is in `Checked` and has one note, T-24) | | no file checked, no problem, no note | | |
| `taskfile.HeaderFields(data []byte) []Field` | nil and empty data give nil | | not UTF-8 is read byte by byte, no panic | a repeated name gives two fields, in order |
| `taskfile.HasRoundSuffix(name string) bool` (the rule of the member name check and of the task file names) | | the empty name gives false | | |
| `taskfile.IsBriefTemplate(name string) bool` (the rule of `task check` and of the check of a new template) | | the empty name gives false | | |
| `taskfile.Check(folder string, names []string, templates map[string][]byte) (*Result, error)` | nil `names` checks the default set; nil or empty `templates` returns `ErrNoTemplates` | an empty folder name is the current folder | an empty name in `names`, a name with `/` or a name of another kind returns a problem, not a panic | a repeated name is checked once; the result counts it once |
| `taskfile.ErrNoFiles`, `taskfile.ErrNoTemplates` | | | | |
| `resolve.TaskTemplate` (`Name`, `Library`, `Path`, `Version`, `Data`; `Version` is the version that the manifest records, as for a `Source`) | | empty template; safe for concurrent reads | | |
| `resolve.TaskTemplateFolder` (the constant `"task-templates"`, the folder of a library and of a machine of a session) | | | | |
| `resolve.TaskTemplates(env *Env) ([]TaskTemplate, error)` | nil `env`, `env.Libs` or `env.Project` returns `ErrNilArgument`; no library with `task-templates/` gives an empty list | | | the result is sorted, one entry for each name, a deep copy |
| `resolve.ErrTaskTemplateFields`, `*TaskTemplateFieldsError`, `TaskTemplateFieldsKind` | a nil `*TaskTemplateFieldsError` has the text of the sentinel | the zero kind is invalid | | |
| `resolve.ErrTaskTemplateName`, `*TaskTemplateNameError` | as above | empty `File` | | |
| session `TaskTemplates` of the manifest (JSON `task_templates`; each entry has `name`, `library`, `path`, `version` (left out when empty) and `content_hash`) | nil gives `"task_templates": []` | | | |

## 7. Dependents

The lead searched at the start tip (trial `I-102`) with this command, which gave
90 hits:

```text
git grep -n -I -i -E "templates task|templates_dir|library/templates|task check|DONE WHEN|definition of done|developer-done|\bI-4\b|\bI-97\b|\b(R9|R10|R11|R12|R32)\b" origin/main -- . ':!.agent-team/feedback/lessons' ':!internal/*/testdata'
```

I ran the same command on the start tip, and the searches in section 7.1 for the
names that this change adds. The tables below list each place that the change
updates, and the place of each update (this round, or the code round).

### 7.1 Searches (joined lines)

The search is the joined-line search over all tracked files,
`sh scripts/same-kind.sh '<pattern>'`; it ran as a Perl command before the script
existed. The result is in section 10, with the counts before this commit and
after it.

### 7.2 Places that change

| Place | What changes | When |
|---|---|---|
| `docs/20-config-generator.md` (status, 7.1, 7.2, 7.8, 8, 9, 9.4, 10, 10.1, 12) | the design of the folder, the variable, the copy, the manifest, the command | round 1 (done); the status line after the code |
| `docs/30-team-workflow.md` (status, 5, 5.1, 5.2, 6, 7) | the templates, the shapes, the lead steps, the definition of done | round 1 (done); the status line after the code |
| `docs/80-development/50-process-feedback.md` (status, 4.1) | the split of the trial text | round 1 (done) |
| `docs/80-development/50-process-feedback.md` section 7.1, table of task files | add `task-brief.md` and `status.md` (written by the lead, no round, no process notes); keep the other rows. The search for each form of a kind (I-36) is in section 10 | fix round 1 (done) |
| `docs/90-decisions/0037-task-file-templates.md`, `README.md` | the ADR and its index row | round 1 (done); Accepted in the code round |
| ADR 0007, 0010, 0018, 0019 | status line and index row get "amended by ADR 0037" when 0037 is Accepted (0018: the rubric asks for a red run, and the ruling D15 (`0018:108-112`) moves in part to the core, see the `reviewer.yaml` row; 0019: the General core rule covers templates; `docs/20-config-generator.md` section 7.8 and the tests of A20 say the same) | code round, same commit as the status change |
| `docs/40-orchestrator.md:351` (section 5.2) | the command `task check <session> <task id>` and its three checks: a pointer says that it is the one command `task check` (T-10). The orchestrator task adds the form and the gate checks and updates this section | fix round 1 (pointer, done); the rest in the orchestrator task |
| `docs/40-orchestrator.md` section 9 (the delivery order: item 7 "The templates task" and the paragraph "The templates task runs with one developer", tip lines `:703` and `:712-717`), the prerequisite of S2c2 (tip line `:865`), the options of the owner decision (`:1216-1260`) and the line `:94` | progress lines: item 7 "done"; the prerequisite of S2c2 holds. The lines are at the tip `0ce57291`; the lines of the base tip differ, so the code round searches for the words | code round (lead or developer, owner decides) |
| `docs/40-orchestrator.md` open items (tip line `:1324`) | "once the report shape of R11 exists": it exists | code round |
| `docs/40-orchestrator.md` delivery order item 8 (tip line `:708-709`) | "the first backport with the protocols of the templates task": the templates task does not build the protocols (T-1), so the sentence says that the protocols come after it | code round |
| `docs/40-orchestrator.md:464-482`, `:563`, `:570` | `status.md` and `log.md`, R12, M4, M11: still true; the deny rules stay in S2c2 | no change |
| `docs/45-parallel-developers.md:161` | links `developer-done.yaml`; the file stays as the project patch | fix round 11: the text says what the patch keeps |
| `docs/80-development/40-backlog.md:64` (part 4 and "part (4) in the templates task"), `:72`, `:76` | part (4) done; R9 part of the member lifecycle row; the rows that name the templates task | the lead writes the rows after the landing |
| `docs/80-development/40-backlog.md:81` (the templates row) | the row is split: done (a), (c), DONE WHEN, R9 to R12, R32; open: (b) protocols and the test for a long phrase | lead |
| `docs/80-development/40-backlog.md:127` (the row "Backport the review round protocol of the reviewer") | the protocol of the row no longer holds `## Round <n>` and "no change of an earlier round": they are core text (T-25). The IDs and the check of each open finding stay in the row | lead |
| `internal/resolve/reviewrules_test.go:13-17` | the comment says that the review round protocol is not in the core and that the mark `Review rounds:` counts 0. After T-25 the round sections are core text; the mark of the project paragraph still counts 0 in the core. The code round rewrites the comment | code round |
| New backlog rows (lead) | the superpowers `test-driven-development` skill (T-4); the `findings.md` template; a check of `status.md` by `task check`; the byte check of `TASK GOAL` and `TASK DONE WHEN` against `task-brief.md`, and the deny rules for `task-brief.md` (orchestrator task) | lead |
| `.agent-team/feedback/handoff.md:41` | the queue item "Templates task" | steward, after the landing |
| `.agent-team/feedback/lessons/*` (`I-2`, `I-4`, `I-43`, `I-72`, `I-73`, `I-97`, `I-99`, `I-102`) | `Home`, `Measure`, status after the backport; `I-2` says that the round sections of an output file are core text and that the IDs and the check of each fix stay in the project (D15 amended) | steward; I do not change them |
| `.agent-team/personas/reviewer-trial.yaml:3-4` | the sentence "write each round as a new section, `## Round <n>`. Do not change an earlier round" is now core text (T-25); the code round drops it and keeps the IDs `R<round>-<number>`, the check of each open finding and the state of each | code round |
| `internal/resolve/lessonrefs_test.go:101`, `:113`; `memberfiles_test.go:276` | test literals `I-4` and `personas/developer-done.yaml`: unchanged while the file keeps its name | no change; run the tests |
| `library/embed.go` | add `task-templates` to the embed list and the comment | code round |
| `library/task-templates/*.md` (9 files) | new; each starts with a level-1 title line and keeps all its field lines in one header, with no heading line between two of them (T-36) | code round |
| `library/fragments/definition-of-done.md` | new; included by `library/personas/developer.yaml`; checks 7 and 10 ask only for the evidence; check 7 links steps 3 and 4 of the coding workflow, and check 10 names the red run rule (T-37, T-35, T-52) | code round |
| `library/fragments/work-folder.md` | the tree (`task-brief.md`, `status.md`), the templates sentence, `{{team.task_templates_dir}}`; it also says that a member writes its output file from the template of its kind, and it is the one home of the member rule for rounds: each round is a new level-2 section that starts with its own field lines, and an earlier round stays as written (T-25, R3-1, A32). `base.yaml` includes it for each member, so the developer, the reviewer and the adversarial reviewer all read it | code round |
| `library/fragments/review-rubric.md` | the rank of a missing red run (P1) and of a missing reason line (P2); it includes `red-run.md` and does not state the cases itself (A16) | code round |
| `library/fragments/red-run.md` | the one home of the red run rule, with the four cases of A17 (T-35, T-52, T-62) | fix rounds 8 and 11 |
| `library/fragments/claude-coding.md` | step 1 includes `red-run.md`; its text and step 2 ask for a test only when that rule does. Steps 3 and 4 are the one home of the order of the checks: the linter and its fixes, then `/simplify` and its fixes, then the full checks, with the rules of 30 §6 (T-37). `definition-of-done.md` check 7 asks only for the evidence and links them; check 10 names the red run rule. `docs/20-config-generator.md:401` and `docs/30-team-workflow.md` section 6 name this fragment | code round, fix round 13 |
| `library/personas/lead.yaml` | steps 1 to 3 (the lead writes `task-brief.md` once, before the first brief), the allow rule, the use of the templates and `task check` before each hand-off and on each report (A14), the rewrite of `status.md` after each hand-off and the copy of the rulings into `log.md` (A14), the rule for a missing command (T-57), and the action for each `VERDICT` value (A31, T-30, T-31); the resume of a task from `status.md` (T-60) | code round, fix round 11 |
| `library/personas/reviewer.yaml`, `adversarial-reviewer.yaml` | the review and verdict files come from the templates; the section list of the verdict file moves into the `verdict` template (one home) and the prompt points to it; they do not state the round rule: `work-folder.md` holds it (T-25, A32, the amended ruling D15 of ADR 0018); `MAY NOT READ` agrees with the read denies of ADR 0035 | code round |
| `internal/resolve/handoffs.go` and its tests | the text "report or review" in the hand-off sections; the text of a member that writes a verdict | code round (C27) |
| `internal/resolve/memberfiles_test.go:26-27` (`TestMembersNameOwnTaskFiles`, the `taskFile` pattern) | a prompt now names `{{team.task_templates_dir}}/<name>.md`; the test must not read a template name as a task file of another member. `task-brief.md` is a task file with no member name: the test accepts it | code round |
| `internal/resolve/fragmentorphans_test.go` | a new fragment must be included | code round |
| `internal/resolve/team.go`, `vars.go` | the variable and its doc comment; `PlaceholderVars` | code round |
| `internal/resolve/tasktemplates.go` (new), `internal/taskfile` (new) | lookup, errors (the `TaskTemplate` names of T-33, R-14), the check of a new `-brief` template (T-32), parser, checks | code round |
| `internal/session`, `internal/schema/schemas/*.json` | the copy, the manifest field, the manifest schema if it lists fields | code round |
| `cmd/agent-team` (`main.go` usage text, `commands.go`) | the command `task` with the subcommand `check`; the usage text | code round |
| `CLAUDE.md` package map | add `internal/taskfile` with `docs/20-config-generator.md` (section 10.1) | code round |
| `internal/session/testdata`, `internal/resolve/testdata`, goldens | the new copy and manifest | code round |
| `.agent-team/personas/developer-done.yaml` | keep the project parts only (50 §4.1) | code round |
| `.agent-team/personas/lead-trial.yaml` | the lead briefs from the templates; the project guidance for `DEPENDENTS` (explain, General core); no trial word moves to the core | code round |
| `scripts/check-messages.sh`, `scripts/same-kind.sh`, `internal/tools/scripts_git_test.go`, `docs/80-development/10-static-analysis.md`, `CLAUDE.md` commands table (the scripts are standalone, no make target; the table lists them) | new scripts and their docs | code round |
| `.agent-team/agent-team.lock` | `agent-team lock` after the change under `library/`; its output and the output of `agent-team validate` go in the report | code round |
| `README.md` | the section that lists commands and the library layout, if it has one; `agent-team` in the requirements (T-57) | code round (check) |

### 7.3 Progress lines that the landing makes stale

- `docs/40-orchestrator.md`, section 9 (the delivery order): item 7 "The
  templates task" (tip line `:703`), item 8, which says "the first backport with
  the protocols of the templates task" (tip lines `:708-709`), the paragraph "The
  templates task runs with one developer" (tip lines `:712-717`), and the open
  item "once the report shape of R11 exists" (tip line `:1324`). The tip lines
  are those of commit `0ce57291`; the base tip had these at `:697-698`,
  `:706-711` and `:1318`.
- `docs/80-development/40-backlog.md:64` ("Part (4) is in the templates task",
  "Part (4) in the templates task, then part (3) as G4") and `:81`.
- `.agent-team/feedback/handoff.md:41` (queue item 1).
- The status lines of `docs/20-config-generator.md`, `docs/30-team-workflow.md`
  and `docs/80-development/50-process-feedback.md`, which say "Not yet" for this
  work.

Changes that I need and that are not mine to write: the backlog rows of
`40-backlog.md` (lead), the lesson files and `handoff.md` (steward).

## 8. Plan steps (code round)

Each step starts with a failing test that I run and quote (the red run), then the
code, then the test again. The tests of one step run with `go test -race
-count=5 -run '<names>'` where they start goroutines. A step that touches
`library/` ends with `agent-team lock` and `agent-team validate`.

1. **The field line parser (`internal/taskfile`) (A8, A28, C19, C20).** The
   parser comes first, because the template tests of step 2 use it. Tests:
   `TestParseFields`, `TestParseTaskFileName`. Code: `ParseFields`, the name
   parser.
2. **Templates in the core library (A1, A5, A6, A7, A8, A20, A25).** Tests:
   `TestCoreHasTemplates`, `TestCoreHashCoversTemplates`,
   `TestBriefTemplatesShareHeader`, `TestTemplatesStartWithTitle`, the field tests,
   `TestOutputTemplatesHeader`,
   `TestTaskBriefTemplateFields`, `TestTemplateNamesAreKinds`,
   `TestTemplatesHaveNoVariables`. Code: `library/embed.go`, the 9 files.
3. **Lookup, override and errors in `internal/resolve` (A2, A29, C21, C22, C38).**
   Tests: `TestTemplatesOverrideByName`, `TestTemplatesLookupOrder`,
   `TestTaskTemplateFieldsError`, `TestTaskTemplateNameError`,
   `TestTaskTemplateNewBriefHeader`. Code: `tasktemplates.go` (the loader, with
   the check of a new `-brief` template, T-32); `validate`, `build` and
   `task check` call it.
4. **The variable (A3, C24).** Tests: `TestTeamTaskTemplatesDir`,
   `TestExplainTaskTemplatesDirPlaceholder`,
   `TestValidateTaskTemplatesDirPlaceholder`. Code: `team.go`.
5. **The session copy and the manifest (A4).** Tests: the golden build test,
   `TestManifestTaskTemplates`. Code: `internal/session`, the manifest schema.
6. **The checks (A10, A11, A12, A13, A24 to A28, C1 to C20, C28 to C32, C34,
   C36 and C37, C39 to C44).** Tests: `TestCheckFixtures`, `TestCheckRounds`,
   `TestCheckOutputRounds`, `TestCheckHeader`, `TestCheckSkipsOlderFiles`,
   `TestCheckDoneWhenItems`,
   `TestDoneWhenTable`, `TestOpenFit`, `TestCheckServes`, `TestCheckTaskBrief`,
   `TestCheckDependents`, `TestVerdictFit`, `TestCheckNoFiles`,
   `TestVerdictValuesMatchTemplates`. Code: `Check` and its helpers.
7. **The command (A9).** Tests: `TestTaskCheckCommand`, `TestTaskCheckUsage`,
   `TestTaskCheckNoProject`, `TestTaskCheckCommandNoFiles`. Code:
   `cmd/agent-team`.
8. **The text of the core members (A14, A15, A16, A17, A25, A30, A31, C23, C27,
   C33).** Tests: `TestLeadPromptTemplates`, `TestLeadAllowsTaskCheck`,
   `TestLeadRoutesVerdicts`, `TestDefinitionOfDone`, `TestCodingWorkflowRedRun`,
   `TestCodingWorkflowCheckOrder`, `TestCodingRulesOnce`, `TestRoundRuleOnce`,
   `TestRubricRedRun`,
   `TestPromptTemplateNamesExist`, the
   hand-off test. Code: the persona and fragment files, `handoffs.go`; fix
   `memberfiles_test.go` and `fragmentorphans_test.go`.
9. **The project layer and the scripts (A18, A19, A22, C25, C26).** Tests:
   `TestCheckMessagesScript`, `TestSameKindScript`, `TestProjectPatchesBuild`.
   Code: the two scripts, `developer-done.yaml`, `lead-trial.yaml`. Evidence: the
   merged prompts before and after (`agent-team explain` for each affected
   member), `agent-team lock`, `agent-team validate`.
10. **Docs and status (A23).** The status lines, the package map, ADR 0037
    to Accepted with the amended ADRs, the table of task files of process
    feedback (I-36). Search results in the report.
11. **The checks of the repository.** `make lint`, `/simplify`, `make check`; the
    mutant of each new test; the counted loops.

The code round does not push and does not land. A new reviewer reviews the whole
branch, and a new adversarial reviewer gives the merge verdict.

## 9. Files of round 1 and the fix rounds

- `docs/80-development/plans/2026-12-17-templates-plan.md` (this file)
- `docs/90-decisions/0037-task-file-templates.md` and its row in
  `docs/90-decisions/README.md`
- `docs/20-config-generator.md`, `docs/30-team-workflow.md`,
  `docs/80-development/50-process-feedback.md`
- Fix round 1 also changes `docs/40-orchestrator.md`: one pointer in section 5.2
  to the one command `task check` (T-10), and no other line. Fix rounds 2 to 4
  change only the files above it.

## 10. Search results

Filled in from the commands of section 7.1. The "before" column is the start tip
`0ce57291`. The "after" column is the tree of fix round 4. Both columns leave out
this plan, because the plan holds the patterns and their counts in its own text,
and a search that counts the table in itself changes the table. A cell is hits,
then the number of files. The new hits are in the files of section 9 (this plan
excepted). The old hits stay: they are in dated
plans, in the orchestrator design, in the backlog and in lesson files, which this
task may not change (section 7.2) or which record history.

| Pattern | Before | After | Why the remaining hits stay |
|---|---|---|---|
| `team\.templates_dir` | 1 / 1 | 1 / 1 | The one hit is the backlog row 81 (the old name, which the lead rewrites). The design pages and ADR 0037 now say `team.task_templates_dir` (T-27) |
| `team\.task_templates_dir` | 0 / 0 | 9 / 3 | All new: 20, 30 and ADR 0037 |
| `library/templates` | 2 / 2 | 2 / 2 | Both hits are old: the requirements and the backlog row 81 (the design pages do not name the path) |
| `library/task-templates` | 0 / 0 | 0 / 0 | The design pages say `task-templates/` of the library, with no `library/` prefix; the plan names the path |
| `task\s+check` | 15 / 3 | 61 / 7 | The old hits are in the orchestrator design (section 5.2, now with a pointer) and two history files |
| `(change\|review\|verdict)-brief` | 0 / 0 | 11 / 3 | All new |
| `brief\s+templates?` | 7 / 5 | 13 / 7 | Old hits: backlog row 81, requirements, lessons `I-43`, `I-72`, `I-73` (steward) |
| `report\s+(shape\|template)` | 4 / 3 | 6 / 5 | Old hits: requirements R11, the orchestrator design, row 81 |
| `status\.md` | 24 / 4 | 38 / 7 | Old hits: orchestrator design sections 5.6 and 7 (S2c2 keeps the deny rules), backlog, requirements |
| `DONE\s+WHEN` | 27 / 4 | 59 / 8 | Old hits: requirements R6, R7, R32, the orchestrator design, the backlog |
| `red\s+run` | 0 / 0 | 15 / 3 | All new: the one home in 30 §6, the pointers in 30 §5.2 and §7, ADR 0037 and 50 §4.1 |
| `definition\s+of\s+done` | 12 / 8 | 22 / 10 | Old hits: `developer-done.yaml`, lessons, process feedback table 5, backlog rows |
| `task\s+file\s+templates?` | 3 / 3 | 12 / 7 | Old hits: ADR 0018 history, the backlog, the orchestrator design |
| `templates\s+task` | 40 / 13 | 43 / 14 | Old hits are progress lines of section 7.3 and history |
| `Dependents` | 27 / 13 | 33 / 16 | Old hits: lessons (`I-99`, `I-102`), `lead-trial.yaml` (project guidance, A22) and the backlog |
| `taskfile` | 20 / 4 | 21 / 5 | Case-insensitive hits of the test variable `taskFile` in `internal/resolve/memberfiles_test.go:26`. It is not in package `taskfile`, so it does not clash. |
| `task-brief` | 0 / 0 | 27 / 4 | All new |
| `task\s+brief` | 4 / 2 | 12 / 5 | Old hits: `docs/40-orchestrator.md:353` and `:371` and the requirements `:180` and `:218` (R6 and R9); the new hits say "task brief" for `task-brief.md` and agree with them |
| `verdict-fit` | 0 / 0 | 4 / 3 | All new: 20 §10.1, 30 §5.1 and ADR 0037; `open-fit` is the kind of the `OPEN` rule (T-20) |
| `open-fit` | 0 / 0 | 3 / 3 | All new: the same three files |
| `verdict-fit\|open-fit` | 0 / 0 | 7 / 3 | All new. Each hit that names `verdict-fit` is about the counts; each hit about `OPEN: none` names `open-fit` |
| `no-task-brief` | 0 / 0 | 2 / 2 | All new: 20 §10.1 and the folder with an older first brief in 30 §5.1 (ADR 0037 says it in words) |
| `fit\s+(rule\|check)` | 0 / 0 | 0 / 0 | None outside this plan; the design pages say "must fit" |
| `question\s+(Q\|N)[1-8]` | 1 / 1 | 1 / 1 | The old hit is the backlog row 126 (a question of an older plan); no design page has a "question Qn" or "question Nn" text |
| `bare\s+\W?none\|n/a` | 41 / 22 | 43 / 24 | Old hits: `n/a` in tables of the lessons, `library/library.yaml` and test files. The new hits are the `DEPENDENTS` rule (T-18) in 30 §5.1 and ADR 0037 (20 §10.1 now links to it) |
| `code\s+change` | 12 / 11 | 12 / 11 | No change: the old hits are general sentences in the rules, `claude-coding.md` and the lessons |
| `change\s+of\s+behavior` | 1 / 1 | 1 / 1 | The one hit is `docs/40-orchestrator.md:833` (a different sense). The design pages no longer say "change of behavior" for the red run (T-23 says what has a red run by its cases) |
| `golden\s+test\s+covers` | 0 / 0 | 1 / 1 | The one hit is the first case of the red run rule in 30 §6 (its one home); the ADR and the other pages link to it |
| `value\s+of\s+a\s+field\|rest\s+of\s+its\s+line\|next\s+field\s+line` | 0 / 0 | 4 / 2 | All new: the value rule in 30 §5.1 (field lines) and ADR 0037; both say that a value ends at the next field line or the next heading (T-25) |
| `expected\s+to\s+fail\|missing-field.{0,10}for\s+.TEMPLATE` | 0 / 0 | 0 / 0 | None: R-8 now says that the briefs of this task pass with a note (T-24), and no design page says that a brief with no `TEMPLATE` field gets `missing-field` |
| `Round\s+<n>\|several\s+rounds\|earlier\s+rounds?` | 23 / 15 | 30 / 17 | Old hits: the orchestrator design and lessons (rounds of a task, other sense). The new hits are the round sections of an output file (T-25) in 30 §5.1, 20 §10.1, ADR 0037 and the split of the round protocol in 30 §7 and 50 §4 |
| `serves` | 17 / 13 | 23 / 15 | Old hits are the word "serves" in other senses. The new hits are the `serves <T-IDs>` clause of A24 |
| `Not\s+checked` | 38 / 16 | 48 / 17 | Old hits: the adversarial reviewer prompt and design (the sections "Checked" and "Not checked" of a verdict file, which agree with the section `## Not checked` of T-17), the lead trial prompt, ADRs 0010, 0018 and 0035. The new hits: 30 §5.1 and §7 (the lead rule for `no merge`) and ADR 0037 |
| `templates_dir` | 1 / 1 | 10 / 4 | The one old hit is the backlog row 81; the nine new hits are `team.task_templates_dir` |
| `templates/` | 14 / 8 | 26 / 10 | See the list of each hit below |
| `\btemplates\b` | 82 / 23 | 165 / 27 | See the list below |
| `fenced\s+block\|heading\s+line` | 0 / 0 | 20 / 2 | All new: the definitions and their use in 30 §5.1 (the one home) and the use in ADR 0037 |
| `before\s+any\s+heading\|first\s+heading\|header\s+at\s+the\s+top` | 0 / 0 | 3 / 2 | All new: the round rule in 30 §5.1 (a file with no round section has its header at the top) and ADR 0037 |
| `round\s+protocol\|Round\s+<n>` | 15 / 7 | 17 / 8 | Old hits: ADR 0018 (the ruling D15, which ADR 0037 amends), the backlog row 127 (the lead updates it), `reviewer-trial.yaml:4` (the code round drops the part that is core) and `internal/resolve/reviewrules_test.go:16` (see section 7.2). New: 30 §5.1 and §7 (the split), 50 §4 and ADR 0037 |
| `docs\s+only\|pure\s+docs\|report\s+says\s+why` | 5 / 3 | 7 / 4 | Old hits: `lead-trial.yaml:156`, `:167` (the project rules of the lead: another sense), the backlog row 84 and the requirements (another sense). New: 30 §6 (the red run rule, the one home) |
| `skipp(ed\|s)` | 51 / 16 | 58 / 18 | Most hits are other senses (code, CI, the tool sources). The new hits are the skip of T-24 in 20 §10.1 and 30 §5.1 and in ADR 0037; a symbolic link is "not read", not "skipped" (R-13) |
| `(?<!Task)(ErrTemplate\|TemplateFieldsError\|TemplateNameError\|TemplateFieldsKind)\|resolve\.Templates?\b` | 0 / 0 | 0 / 0 | None outside this plan: the old Go names of T-33 appear only in R-14 |
| `ErrTaskTemplate\|TaskTemplate(FieldsError\|NameError\|FieldsKind\|s)\b` | 0 / 0 | 9 / 2 | All new: 20 §7.1, §8, §12 and ADR 0037 |
| `Step\s+6` | 17 / 7 | 16 / 6 | The sentence in 30 §6 about a step 6 of `claude-coding.md` is gone (R2-10). The other hits are steps 6 of dated plans and ADR 0010 (history) |

The word `templates` has two senses. The folder of the task file templates is now
`task-templates` (T-27). The herdr templates of the members (section 9.3 of 20)
keep the word. The hits of `templates/` and `\btemplates\b` in the after tree
are of these kinds, and each stays for the reason given:

- The task file templates, spoken of in words ("the templates", "a template of
  the project", "templates in effect"): 20 §7.1, §8, §9, §10.1, 30 §5, §5.1,
  ADR 0037. These name the concept, not the folder, and stay.
- The folder, written `task-templates/`: the paths in 20 §7.1, §7.2 (project
  layer), §9 (session tree) and ADR 0037. The word `templates/` matches inside
  `task-templates/`, so these hits count in the `templates/` row; no hit names
  the old folder `templates/` of the library or the session (see the search
  `[^-]templates/` below).
- The herdr templates (20 §9.3, `docs/10-*`, `docs/35-*`, the herdr files in the
  lessons): another sense, kept.
- The old hits of the base tip (the requirements, the backlog row 81, the
  lessons, the orchestrator design): history or other tasks; the lead and the
  steward change them.

The search `[^-]templates/` over the design pages (20, 30, 50, ADR 0037 and the
ADR index) finds 2 hits, both the herdr folder `templates/<member>.md` in 20 §9
(`docs/20-config-generator.md:919`, `:1038`). No hit names the old folder of the
task file templates.

Also found by reading, not by the search: `internal/resolve/memberfiles_test.go:26`
matches `report.md`, `review.md`, `verdict.md` and `<x>-brief.md` as task file
names of a member, so the test reads a template path in a core prompt as a file of
a member. The code round changes that test (step 8).

## 11. Questions of round 1 and the answers of the owner

This section is a record. Round 1 asked six questions, each with options. The
owner answered them on 2026-12-17 (T-9 to T-14, section 2). The design pages and
ADR 0037 state each answer, and the criteria of section 3 and the cases of
section 5 test it. The question text stays here with its answer.

| Question | Answer | Decision | Where |
|---|---|---|---|
| Q1 lookup | (a) | T-9 | A2, C22; 20 §8 |
| Q2 one name | (a) | T-10 | A9; 20 §10.1; 40 §5.2 (pointer) |
| Q3 `none` | (b) | T-11 | A26, C28; 30 §5.1 |
| Q4 fit | (b) | T-12 | A27, C31; 30 §5.1; 20 §10.1 |
| Q5 red run | (a) | T-13 | A16, A17, C33; 30 §5.2 |
| Q6 task brief | (b) | T-14 | A24, A25, C29, C30, C32, C34; 30 §5.1 |

Fix round 1 left eight points open (N1 to N8). The owner answered them on
2026-12-17 (T-15 to T-22, section 2). The answers that change the text of fix
round 1 are marked.

| Point | Answer | Decision | Where |
|---|---|---|---|
| N1 the `serves` clause | as written | T-15 | A24, C30; 30 §5.1 |
| N2 IDs of the task `DONE WHEN`; `none` in three parts | as written | T-16 | A25; 30 §5.1 |
| N3 a `Not checked` item | changed: a section `## Not checked` with a list item | T-17 | A27, C31, C35; 30 §5.1 |
| N4 the words of a bare `none` | changed: six words refused | T-18 | A26, C28; 30 §5.1 |
| N5 a change that no test covers | new rule: the test comes first | T-19 | A16, A17, C33; 30 §5.2 |
| N6 the kind for `OPEN: none` | changed: the kind `open-fit`, 15 kinds | T-20 | A10, A12, C12; 20 §10.1 |
| N7 the rows of the table of task files | as written | T-21 | section 7.2 |
| N8 `no-task-brief` | changed: only for a brief with `TEMPLATE` | T-22 | A25, C29; 20 §10.1 |

The review of the plan (`review-reviewer.md`, round 1) found 8 P1 and 3 P2
findings (R1-1 to R1-11). The owner answered the open points on 2026-12-17
(T-23 to T-30, section 2). Fix round 3 answers each finding:

| Finding | Answer | Where |
|---|---|---|
| R1-1 value end, rounds, corner cases | a value ends at the next field line or heading; round sections (T-25); C19, C37 | A28; 30 §5.1; 20 §10.1 |
| R1-2 T-24 and T-26 | skip with a note; R-8 changed; R-12 (stream); C36, C39 | A25, A28; R-8, R-12 |
| R1-3 T-23 | the fourth case, one home | A16, A17, C33; 30 §5.2, §6, §7; ADR 0037 |
| R1-4 one home for each rule | 20 §10.1 keeps the command contract and links the shape rules | 20 §10.1; 30 §5.1 |
| R1-5 split of `developer-done.yaml` | a row for each part; the core text of each check has one home in 30 §5.2; fix round 4 adds "(for example git)" to check 4 | 50 §4.1; 30 §5.2 |
| R1-6 T-29 | one home in `claude-coding.md` step 1; `TestCodingRulesOnce`; fix round 4 gives steps 3 and 4 the order of the checks (T-37) | A17, A30; section 7.2 |
| R1-7 A20, C20, C14, A9 | count 9; `missing-field`; R-13; usage claim dropped | A9, A20, C14, C14b, C20 |
| R1-8 ADR 0019 | named in Amends and in section 7.2 | ADR 0037; section 7.2 |
| R1-9 lines of `docs/40-orchestrator.md` | cited by section and by tip line; the stale line `:708-709` added | section 7.2, 7.3 |
| R1-10 steps | the parser first | section 8 |
| R1-11 text checks | A14 and the `## Rulings` section | A6, A14 |

| Owner point | Decision | Where |
|---|---|---|
| T-23 no red run for a change with the same meaning | as written | A16, A17, C33; 30 §6 |
| T-24 skip of a brief with no `TEMPLATE` | as written | A25, A28, C29, C36 |
| T-25 round sections | as written | A28, C37; 30 §5.1 |
| T-26 skip of an output file | as written; `task-brief.md` always checked | A28, C36, C39 |
| T-27 `task-templates` | as written; T-33 renames the Go names too (R-14) | A1 to A4; R-14 |
| T-28 a new `-brief` template needs the header | as written; the check is in the loader (R-11, T-32) | A29, C38; 20 §8 |
| T-29 one home of the red run rule | as written | A17, A30 |
| T-30 the lead rule for each `VERDICT` | as written; T-31 confirms the actions | A31; 30 §7 |

The second review of the plan (`review-reviewer.md`, round 2) closed R1-1 to R1-4
and R1-7 to R1-11 and left 7 P1 and 5 P2 findings. The owner answered on
2026-12-17 (T-31 to T-39, section 2). Fix round 4 answers each finding:

| Finding | Answer | Where |
|---|---|---|
| R1-5 check 4 has no example | "(for example git)" added to check 4 | 30 §5.2 |
| R1-6 two homes of the order of the checks | T-37: steps 3 and 4 of `claude-coding.md` are the home; check 7 asks for the evidence; the once-test covers the order | A30; 30 §5.2, §6; section 7.2 |
| R2-1 heading line and fenced block | defined once in 30 §5.1; C19 has 11 inputs | A28, C19; 30 §5.1 |
| R2-2 title line and the compared fields | T-36: a title line may come first; the templates show it; the header is compared; the false sentence is gone; C42; blank lines after a round heading are allowed (C37) | A5, A28, C37, C42; 30 §5.1 |
| R2-3 the round protocol, three places | 30 §7 rewritten; ADR 0037 amends the ruling D15 of ADR 0018; section 7.2 rows for `reviewer.yaml`, `reviewer-trial.yaml` and lesson `I-2` | 30 §7; ADR 0037; section 7.2 |
| R2-4 no red run and no reason | T-35: the reason line, P2 if missing, P1 for a change that needs a red run and has none; the four places agree; C33 has six cases | A16, A17, C33; 30 §5.2, §6, §7; ADR 0037 |
| R2-5 two homes of the T-28 rule, and of `TASK ID` | the T-28 rule is in 20 §8; 30 §5.1 names the case and links; 20 §10.1 links 30 §5.1 | 20 §8; 30 §5.1; 20 §10.1 |
| R2-6 "skipped" and "not read" | R-13 and C14b say "not read" for a link; the test counts what is not read | R-13, C14b; 20 §10.1; 30 §5.1 |
| R2-7 problems of a 0-byte file | C20 counts one `missing-field` for each field | C20 |
| R2-8 the T-32 failure in 20 §10.1 | named | 20 §10.1 |
| R2-9 a mixed folder | C40 | C40 |
| R2-10 a step 6 that does not exist | the sentence is gone from 30 §6 | 30 §6 |

| Owner point | Decision | Where |
|---|---|---|
| T-31 the lead actions for each `VERDICT` | as written | A31; 30 §7 |
| T-32 the check of a new `-brief` template | in the library loader; replaces the question in R-11 | A29, C38; R-11; 20 §8 |
| T-33 the Go names | rename (`TaskTemplate`); replaces the first R-14 | R-14; section 6; section 8 |
| T-34 skipped briefs keep the round checks | as written; C41 | A28, C41; 30 §5.1 |
| T-35 the reason line for a change with no red run | as written | A16, A17, C33 |
| T-36 a title line before the header | a title line first; the reading for other headings is in C42 | A5, A28, C42 |
| T-37 the order of the checks | steps 3 and 4 of `claude-coding.md` | A15, A30; 30 §6 |
| T-38 plan review rounds | do not count toward the limit | plan header |
| T-39 the rule-home table | section 13 | section 13 |

The third review of the plan (`review-reviewer.md`, round 3) closed R1-5, R1-6
and R2-1 to R2-10 and found 4 P1 and 3 P2 findings. The owner answered on
2026-12-17 (T-40 to T-47, section 2). The first commit of fix round 5 answers each
finding:

| Finding | Answer | Where |
|---|---|---|
| R3-1 the round rule for members reaches only the reviewer | one home, `fragments/work-folder.md`, read by each member; `reviewer.yaml` does not state it; the test `TestRoundRuleOnce` | A32; 30 §6, §7; section 7.2 |
| R3-2 a heading line between two header fields | C43: a template gives `ErrTaskTemplateFields`, an output file with `## Notes` has a newest round that lacks the fields, `### Notes` leaves the later fields out of the header | C43; 30 §5.1 |
| R3-3 the rubric row says "(P1)" | the row names the P1 and the P2 sentence and links step 1 | section 7.2; A16 |
| R3-4 the rule-home table leaves out rules; `30:503-505` restates the replacement rule | the table has a row for each rule of 30 §5.1; the replacement bullet links 20 §8 | section 13; 30 §5.1 |
| R3-5 the home of `round-gap` and the file it names | the edge case states one problem for the member, the file and the missing numbers; 20 §10.1 points to the edge cases | R-15; 30 §5.1; 20 §10.1 |
| R3-6 the title line is tested only for the brief templates | `TestTemplatesStartWithTitle` counts 9 | A5 |
| R3-7 the `lead.yaml` row | names A14 and A31 | section 7.2 |

| Owner point | Decision | Where |
|---|---|---|
| T-40 the order of the checks | linter, simplify, full checks, in steps 3 and 4 | A15, A30 |
| T-41 the kind for a heading before the header | `heading-before-header`; 16 kinds | A10, A28, C42, R-16 |
| T-42 a title, then the header or round sections | confirmed | C42 (d) |
| T-43 the scope of the rename | as R-14 lists | R-14 |
| T-44 start the code | the first commit is this fix; the code follows | plan header; section 8 |
| T-45 a header at the top, then rounds | the header counts as round 1 | A28, C44; 30 §5.1 |
| T-46 the scope of `heading-before-header` | only a file with no header and no round section | A28, C42, C44 |
| T-47 one problem only | no `missing-field` with it | A28, C42 |

**Q1. The order of the template lookup. Answer: (a), T-9.** T-2 says a project or extension library
replaces a template by name, "layer order as for fragments". A fragment has no
replace by name: a bare include path is in the library of the file that includes
it, and a qualified path names the library. A capability without a library is
looked up in the project, then in the extension libraries in `project.yaml`
order, then in core, and the first match wins.

- (a) Use the lookup of capabilities.
- (b) The same, but the last extension library in `project.yaml` order wins over
  the earlier ones (a later layer wins, as in the merge rules of section 8).
- (c) A template is not replaced by name but patched. Not offered: ADR 0037 gives
  the reason.

**Q2. One name `task check`. Answer: (a), T-10.** T-3 fixes `agent-team task check <task folder>`.
The orchestrator design (`docs/40-orchestrator.md:351`, section 5.2) already has
a command `agent-team task check <session> <task id>` for the gates of the
orchestrator, with three checks (R6 bytes, removed lines, rounds).

- (a) One command with two groups of checks. This task builds the group of the
  templates with the argument `<task folder>`. The orchestrator task adds a form
  that finds the folder from a session and a task ID, and its checks. Section 5.2
  of the orchestrator design changes then.
- (b) Two commands: `task check` for the templates and another name, for example
  `task gate`, for the orchestrator.
- (c) The templates command has another name, for example `task lint`, and
  `task check` stays with the orchestrator.

**Q3. May `DEPENDENTS` be `none`? Answer: (b), T-11.** The backlog row says the lint refuses a brief
that leaves the field empty. A value `none` is not empty.

- (a) Any text that is not empty and is not the placeholder. A lead can write
  `none`.
- (b) A bare `none` is refused; the value must say why (`none: <reason>`).
- (c) The same as (b) for `DEPENDENTS`, and the check of other fields stays as in
  (a). This needs a way to mark a field as "no bare none" in a template.

**Q4. The fit of a review or a verdict to its counts. Answer: (b), T-12.** T-5 says a review has
the R11 values with counts of P0, P1 and P2. It does not say if the count must
fit the value.

- (a) No check of the fit; the form of the counts only.
- (b) A check: `approve` needs P0 = P1 = P2 = 0; `approve-with-nits` needs P0 =
  P1 = 0; `changes-requested` needs P0 + P1 at least 1; `merge` needs P0 = P1 =
  0; `no merge` needs P0 + P1 at least 1, or a `Not checked` item. `blocked` has
  no rule. The problem kind is `verdict-fit`.
- (c) The same as (b) but without the rule for `approve-with-nits` and `no
  merge`.

**Q5. What is a code change for the red run (T-4)? Answer: (a), T-13.** T-4 says "for each code
change". The core text has no language.

- (a) A change that a test covers. A change of a prompt or a template covered by
  a golden test counts, so the test must fail first.
- (b) A change of the product code only. A change of docs, prompts or templates
  has no red run.
- (c) Each change that the brief marks as a code change. The lead decides in
  each brief.

**Q6. "Each task brief and developer brief template" (S10 a). Answer: (b), T-14.** The words "task
brief" can mean the brief of a member for a task (the three brief templates, as
the design has them), or the task brief of R9 (the ask of the user, written once
by the orchestrator, with GOAL and DONE WHEN, R6).

- (a) This task has the three member briefs only. The task brief template comes
  with the orchestrator task. (Not chosen.)
- (b) This task also adds a template `task-brief` with the parts of R6 (GOAL,
  CONTEXT, PERSONAS, CONSTRAINTS, STOP AT, DONE WHEN, REPORT) and `task check`
  checks it. It adds the file `task-brief.md` to the task folder.

## 12. Not in this task

Protocols between members (`I-97`, a later task before G4); the test for a long
phrase shared by two fragments (T-7); loading a `test-driven-development` skill
(T-4, a later task); a template and a check for `findings.md`; the deny rules for
`status.md` and `task-brief.md`, and the use of `status.md` by the orchestrator
(S2c2); the byte check of R6 (the copy of `TASK GOAL` and `TASK DONE WHEN` from
`task-brief.md`, which compares the `T<n>` IDs too, T-16) and the form of
`task check` with a session and a task ID (S2c3, T-10).

## 13. The rule-home table (T-39)

Each rule that the design states has one home, and no other place states it in
full. The table lists each rule, its home (`page:line` of the tip that holds this
plan, where `20`, `30` and `50` are the pages of section 3), the pattern of the
joined-line search that shows the other statements of it, and what each other hit
is: a link, a pointer, another sense, or a record. A reviewer runs each pattern.
Each fix round keeps the table current: it adds a row for each new rule, moves the
lines of a home that moved, and lists each new hit.

The search is `sh scripts/same-kind.sh '<pattern>'` (in the table, `\|` stands
for `|`). Keep its hits in `docs/20-config-generator.md`,
`docs/30-team-workflow.md`, `docs/40-orchestrator.md`,
`docs/80-development/50-process-feedback.md`, `library/`, `.agent-team/personas/`
and `.agent-team/fragments/`: the design pages, the core library and the project
layer. This plan, ADR 0037, the dated plans, the backlog and the lessons are records of a
rule, not homes, and may restate it, so the search leaves them out. A pattern
uses `[\s\S]` where it must cross a line end, because `.` does not.

| Rule | Home | Pattern | Other hits |
|---|---|---|---|
| Field line, heading line, fenced block, end of a value | 30:312-330 | `(heading\s+line\s+is\|fenced\s+block\s+is\|three\s+backticks\|next\s+field\s+line)` | none: the 3 hits are in the home |
| Header of a file, title line, a template keeps its fields in its header | 30:334-344 | `(title\s+line\|level-1\|heading\s+line\s+of\s+level\s+1)` | 30:444 (the `## Not checked` rule: another sense, "heading line of level 1 or 2") |
| Rounds of an output file, the newest round is checked, a header at the top is round 1 (T-25, T-45) | 30:469-504 | `(newest\s+round\|level-2\s+heading\|round\s+section)` | 30:340 (pointer to the home), 30:523 (round files of a brief: another sense), 30:1083 (the reviewer text: a link), 20:1236 (Go API: names the round sections), 50:105, 50:107 (the project split: links), 50:421 (the table of task files: the kinds), `library/fragments/work-folder.md:36` (the reading order of round files: another sense) |
| A file with no header and no round section: `heading-before-header` (T-41, T-46, T-47) | 30:490-498 | `heading-before-header` | 20:1201 (the kinds table: names the kind) |
| The member rule for rounds: a new level-2 section with its own field lines, an earlier round stays as written (T-25, R3-1) | 30:679-681; code: `library/fragments/work-folder.md:45-46` | `new\s+level-2\s+section\|earlier\s+round` | 30:479, 30:485 (the check of the newest round: another sense), 30:503, 30:1084, 50:108 (pointers), `reviewer-trial.yaml:4` (the project text: the check of the open findings of "your earlier rounds"; another sense, the code round dropped the core part), `work-folder.md:37` (the reading order: another sense, "an earlier round" of an owner decision) |
| `DEPENDENTS` words and the `<word>: <reason>` form | 30:371-394 | `DEPENDENTS` | 30:445 (the `## Not checked` item reuses the words: a link), 20:1200 (the kinds table: a link), `lead-trial.yaml:128`, `:136`, `:296`, `:297` (project guidance for the Dependents part: another sense), 40:721 (history), `library/task-templates/change-brief.md:26` (the field itself) |
| The task brief: the ask of the user, its fields and its `DONE WHEN` items (R6, R9, T-14, T-16) | 30:297-310 | `ask\s+of\s+the\s+user` | 30:227 (the tree of the work folder: names the file), `library/fragments/work-folder.md:9`, `library/personas/lead.yaml:42` (the core text: names the file and links its template) |
| The header of a brief (R10) and the fields of each brief kind | 30:346-401 | `TASK\s+GOAL` | 30:307 (the task brief: the copy of `GOAL`, by name), `library/task-templates/{change,review,verdict}-brief.md:9` (the field in each template: the code home of the field list) |
| The header of a report, a review and a verdict, and the fixed values of `VERDICT` (R11, R-3) | 30:420-429 | `values\s+of\s+.VERDICT.\s+are\s+fixed` | none: the 1 hit is in the home; old statement `write\s+these\s+sections\|(in\|after)\s+the\s+section\s+Verdict\|one\s+row\s+per\s+check`: no hit (the report shape is in the templates) |
| `VERDICT` fit to `FINDINGS` | 30:431-441 | `approve-with-nits[\s\S]{0,120}P0` | 30:428 (the table of the values and the counts form: another sense) |
| The `## Not checked` section | 30:443-448 | `exactly\s+.##\s+Not\s+checked` | none: the 1 hit is in the home |
| `DONE WHEN` item form and `serves` (R32, T-15) | 30:403-418 | `(serves\s+<T-IDs>\|D<n>\s+\[<kind>\])` | `library/task-templates/{change,review,verdict}-brief.md:17` (the form in each brief template: the code home of the form); the 1 hit in the design is the home |
| Values that `task check` compares (`TASK ID`, `MEMBER`, `ROUND`, `BUILDS ON`, `FINDINGS`, `COMMIT`, `VERDICT`) | 30:510-517 | `name\s+of\s+the\s+task\s+folder` | `library/task-templates/{change,review,verdict}-brief.md:4`, `task-brief.md:3` (the `TASK ID` field line of each template: the field itself); the 1 hit in the design is the home |
| Round files: the full header, `ROUND` and `BUILDS ON` | 30:519-524 | `follows\s+the\s+same[\s\S]{0,30}brief\s+template` | none: the 1 hit is in the home; old statement `title\s+(names\|kind)\|title\s+with\s+the\s+kind\|title\s+is\s+.Fix\|that\s+title\|its\s+title[\s\S]{0,60}(kind\|Fix\s+round)`: 50 line 419 (the title of a brief from before the templates: still true), ADR 0036 and ADR 0037 (the amended decision and its amendment) |
| `status.md` and `log.md` | 30:526-539 | `rewrites\s+it\s+after\s+each\s+hand-off\|append-only` | 40:476 (the orchestrator design: the deny rules of `log.md`, another sense); old statement `status\s+entr(y\|ies)\|last\s+status\|the\s+status\s+and\|read\s+its\s+.log\.md`: this plan and ADR 0037 (they name the old rule), ADR 0036 (the amended decision), internal/resolve/taskfiletext_test.go (the test refuses it), internal/tools/scripts_test.go (a test of git status: another sense) |
| A file with no `TEMPLATE` field is skipped with a note; the round checks stay (T-24, T-26, T-34) | 30:559-573 | `(no\s+template\s+check\|counts\s+the\s+file\s+as\s+checked\|note\s+line)` | 20:1221 (the format and the stream of the note line: the home of the output, a later row) |
| `open-fit`: a report with `needs-decision` or `blocked` and `OPEN: none` (T-20) | 30:574-580 | `open-fit` | 20:1209 (the kinds table: names the kind) |
| A review or a verdict that uses a value of the report, or the reverse | 30:581-582 | `uses\s+a\s+value\s+of\s+the\s+report` | none: the 1 hit is in the home |
| A `T` ID that `task-brief.md` lacks; which run checks `task-brief.md`; `no-task-brief` (T-22, T-66) | 30:585-595 | `no\s+.task-brief\.md.\|T.\s+ID\s+(is\s+reported\|that)\|also\s+checks[\s\S]{0,20}(task-brief\|that\s+file)` | 20:1168 (the arguments of the command: a pointer to the home) |
| `no-first-brief`, `round-gap` (one problem for the member, R-15) and `no-brief` | 30:596-603 | `round-gap\|gap\s+in\s+the\s+round\s+numbers` | 20:1205 (the kinds table: names the kind), 20:1291 (the test bullet: another sense, fixtures) |
| The brief that an output file answers, the `VERDICT NUMBER` of a brief (T-55), and the next number for a verdict that goes back (T-59) | 30:450-458; code: `library/personas/lead.yaml:80` | `newest\s+brief\|VERDICT\s+NUMBER` | 30:399, `library/task-templates/verdict-brief.md:21` (the field `VERDICT NUMBER`), 30:1102, `library/personas/lead.yaml:57`, `library/personas/adversarial-reviewer.yaml:32`, `lead-trial.yaml:32` (the number that the lead gives the member: another sense), 40:1282 (a record), `internal/taskfile/check.go` (the code), ADR 0037 and A12 (they state the same rule) |
| A new `-brief` template needs the header of the core member briefs (T-28, T-32) | 20:890-900 | `ends\s+in\s+.-brief\|HOW\s+TO\s+REPORT` | 20:1178 (names the failure of `task check`: a link), 30:293, 30:295 (the form of a brief template name: another sense), 30:367 (the header table row: the field itself), `library/task-templates/{change,review,verdict}-brief.md:20` (the field `HOW TO REPORT` in each template) |
| A replacement of a template keeps each field of the core template, in order (T-9, R-4) | 20:888-890 | `keeps?\s+each\s+(core\s+)?field\|each\s+field\s+(line\s+)?of\s+the\s+core\s+template` | `library/fragments/work-folder.md:26` (the rule of a member for its own file: another sense); the 1 hit in the design is the home (30:555 links it) |
| Template lookup order (T-9) | 20:884-888 | `first\s+match\s+wins` | 20:880 (the lookup of capabilities: another sense) |
| `file-name`: a name outside the forms of 30 §5; a symbolic link is not read; a named file that is not regular, or a file that the command cannot read, is a problem | 20:1180-1192 | `symbolic\s+link\|cannot\s+read:` | 20:224, 20:642, 20:859, 20:943 (library and plugin paths: another sense); 30:462 (a run that names an output file: a link is not its brief) |
| The problem kinds and the section 5.1 rule of each | 20:1194-1218 | `\b(missing-field\|unknown-field\|field-order\|empty-field\|unfilled-field\|unknown-template\|no-first-brief\|round-gap\|no-brief\|no-task-brief\|verdict-fit\|open-fit\|bad-value\|done-when\|file-name\|heading-before-header)\b` | each kind is named at its rule in 30 (30:432, 30:455, 30:460, 30:591, 30:486, 30:488, 30:493, 30:494, 30:496, 30:517, 30:573, 30:577, 30:596, 30:598, 30:601: pointers) and 20:1180 (the `file-name` rule: the home of that kind), 20:908 (another sense), 20:1191 (the default scan: the kind) |
| The output of the command: note line, summary, streams | 20:1219-1223 | `checked\s+<n>\s+files\|<file>:\s+note` | none: the 2 hits are in the home |
| The red run rule (T-13, T-19, T-23, T-35, T-52, T-62, T-64) | 30:777-796; code: `red-run.md` | `no\s+red\s+run\|needs\s+a\s+red\s+run\|needs\s+none` | 30:1152, 30:1153 (the rank: next row), `review-rubric.md:31`, `:32` (the rank: next row); old statement `write\s+a\s+failing\s+test\|failing\s+test\s+first\|prompt\s+or\s+a\s+template\s+that\s+no\s+test`: quality.md lines 27 and 104 (the rule of this repository for its code: it agrees with the first two cases), 30 line 774 (the first case, in the home), this plan, the plan of the team workflow and ADR 0007 (records) |
| The rank of a missing red run (P1) and of a missing reason line (P2) | 30:1150-1154; code: `library/fragments/review-rubric.md:27-32` | `(P1\|P2)\b[\s\S]{0,160}(red\s+run\|reason\s+line)\|(red\s+run\|reason\s+line)[\s\S]{0,160}\bP[12]\b` | none: the 4 hits (30:1150, 30:1152, `review-rubric.md:27`, `:31`) are in the two homes: the design page and the rubric that it describes; old statement `needs\s+a\s+red\s+run[^.]{0,60}has\s+none\|has\s+none\s+as\s+P1`: 1 hit in this plan (the R2-4 row, a record of an earlier round) |
| The order of the checks (T-37, T-40) | 30:798-807; code: steps 3 and 4 of `claude-coding.md:12-18` | `linter[\s\S]{0,80}simplify\|simplify[\s\S]{0,80}full\s+checks` | 30:643 (check 7 names what to quote: the evidence), 50:134 (the split table: names the topics), `definition-of-done.md:36` (check 7 asks for the evidence), `developer-done.yaml:24` (the project part of check 7: names the two commands, another sense); old statement `run\s+./?simplify.[\s\S]{0,80}before\|After\s+each\s+code\s+change\|then\s+run\s+the\s+(full\s+)?checks\|developer\s+runs\s+.?/?simplify`: workflow.md lines 56 and 57 and 45 line 154 (the rule of this repository, simplify before a commit: it agrees with steps 3 and 4), claude-coding.md step 4 (the home), the plan of the member messages (a record), a test of the order, lessons for the old words of the trial rule of the developer (45 had them too; the patch now only keeps the skill) |
| The core text of each check of the definition of done | 30:607-653; code: `library/fragments/definition-of-done.md:16-22` | `(mutants?[\s\S]{0,60}(missing\s+test\|passes)\|loops?\s+in\s+tests\|another\s+tool\s+decides)` | 50:131 (the split table: names the checks); `developer-done.yaml` no longer hits; old statement `Definition\s+of\s+done\s+\(trial\)\|check\s+[0-9]+\s+of\s+(the\s+)?developer-done\|DONE\s+WHEN[^.]{0,100}table\|table[^.]{0,100}DONE\s+WHEN`: 30 and 50 and definition-of-done.md (the new rule: the results are not in the table), 40 line 897 and two test files of internal/taskfile (another sense), internal/resolve (the tests refuse the trial text and pin the new rule), this plan |
| What the lead does for each `VERDICT` value (T-30, T-31) | 30:1045-1059 | `The\s+lead\s+does\s+next\|a\s+rule\s+for\s+each\s+value\s+of\s+.VERDICT` | `library/task-templates/{report,review,verdict}.md:8` (the `NEXT` field line: another sense, what the member suggests); the 2 hits in the design are the home. The rules of the lead are in `library/personas/lead.yaml` and carry no sentence of the pattern; old statement `gives?\s+its\s+lead\s+the\s+rules\|lead\s+has\s+no\s+rule\s+for\s+it\|asks\s+for\s+it\s+in\s+a\s+trial\s+rule`: no hit |
| Which part of the round protocol is core and which is project (D15 amended) | 30:1082-1093 | `round\s+protocol\|Round\s+<n>` | 30:500 (the core has no other round protocol: a pointer to the home), 50:105 (the project split: a link), 50:583 (history of run 2), `library/personas/lead.yaml:62` (the form `Fix round <n>` of the field `ROUND`: another sense), 50:419 (the table of task files: the form of `ROUND`: another sense); `reviewer-trial.yaml` no longer hits; old statement `core\s+(prompt\s+)?has\s+no\s+round\|is\s+trial\s+text\s+of\s+the\s+project`: no hit |
| The lead needs `agent-team` on its `PATH`; a check that did not run is not reported as passed (T-57) | 30:546-548; code: `library/personas/lead.yaml:69-71` | `does\s+not\s+know\s+.task\s+check` | none: the 2 hits are the home and its code |
| What `scripts/check-messages.sh` refuses (A18) | `docs/80-development/10-static-analysis.md:642` | `process\s+words?` | `scripts/check-messages.sh:68`, `:69` (the code that refuses them), `internal/tools/scripts_git_test.go` (the test names the texts), 30:737, 40:728, `library/fragments/git-workflow.md:89` and `internal/resolve/generalrules_test.go:74` (the general rule "use no process words" of the core and its pin: another sense), 50:135 and `CLAUDE.md:80` link the home and no longer list the refusals. The search covers `scripts/` and the docs of section 80 too: run it with `sh scripts/same-kind.sh` |

A row of a rule that this branch moved also has, in its last column, a pattern
for the old statement of the rule, because a pattern of the new text does not
show an old statement that stayed. Search it over the whole repository:
`sh scripts/same-kind.sh '<pattern>'`. The hits in the lessons are records, and
a hit in a golden file follows its source.

The table found four second statements in fix round 4, and each is now a pointer
to the home above: the rank of a missing red run (check 10, the end of 30 §6 and
the rubric), the `TASK ID` rule and the rule of a link in the default scan (each
had a second statement in 30 §5.1), and the split of the round protocol (30 §5.1
and 30 §7). The third review found a fifth: the replacement rule in the edge cases
of 30 §5.1, which is now a link to 20 §8 (R3-4).

The rules of 30 §5.1 come from a list that a command makes (R3-4), so that no rule
is left out because its author did not list it. Each paragraph or bullet that the
command prints has a row above, or is a pointer to a row (the two edge cases
that link 20 §8):

```text
awk '/^### 5\.1 /{f=1} /^### 5\.2 /{f=0} f && /^\*\*|^- A |^- An |^### /' docs/30-team-workflow.md
```
