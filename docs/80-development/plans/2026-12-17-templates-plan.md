# Plan: task file templates, the task check command and the definition of done

Date: 2026-12-17. Branch: `task/2026-12-17-templates`. Round 1 of the task is
this plan, the design and ADR 0037. Fix round 1 puts the answers of the owner to
the six questions (T-9 to T-14) into the plan, the design pages and the ADR. Fix
round 2 does the same for the answers T-15 to T-22 to the eight points that fix
round 1 left open (N1 to N8). No code is written in any round. The owner decided (T-1) that a reviewer checks
this plan before the code.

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
ADR: [ADR 0037](../../90-decisions/0037-task-file-templates.md) (Proposed).
Requirements: [R9 to R12 and R32](2026-12-13-orchestration-requirements.md).

## 2. Where each owner decision and requirement goes

| Source | Decision or requirement | Criteria |
|---|---|---|
| T-1 | This task: templates, the brief check command, Dependents, the developer definition of done with S10, the red run rule, ADR 0037. A later task: protocols. The reviewer checks the plan before code. | All; A21 (the order of rounds) |
| T-2 | Templates in `library/templates/<name>.md`, copied into the session folder, named by `{{team.templates_dir}}`; replaced by name by a project or extension library | A1, A2, A3, A4 |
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
| T-20 (N6) | A separate kind `open-fit` for `needs-decision` or `blocked` with `OPEN: none`; `verdict-fit` only for the count fit; 15 kinds | A10, A12, A27, C12 |
| T-21 (N7) | The rows `task-brief.md` and `status.md` stay in the table of task files (50 §7.1) | section 7.2 |
| T-22 (N8) | `no-task-brief` applies only when a brief has the field `TEMPLATE`; older folders are not flagged for it | A25, C29 |
| T-6 | Templates for `status.md` and `log.md`; a lead rule to keep `status.md` current. The deny rules stay in S2c2 | A7, A14 |
| T-7 | The test for a long phrase shared by two fragments is not in this task | Out of scope; A21 |
| T-8 | Mechanical checks become commands: commit message check, same-kind search, done-table check | A12 (done table), A18, A19 |
| S10 (a) | Each brief template has a DONE WHEN; the done table lists DONE WHEN items first | A5, A15, A24 |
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
| A1 | The core library has `templates/` with the 9 templates `task-brief`, `change-brief`, `review-brief`, `verdict-brief`, `report`, `review`, `verdict`, `status`, `log`. The embedded core and its content hash include them. | `TestCoreHasTemplates` (counts 9), `TestCoreHashCoversTemplates` (a changed byte in a template changes the hash) | 20 §7.1; 30 §5.1 | 0037 |
| A2 | A project or extension library replaces a template by name; the first match wins in the order of the lookup of capabilities (T-9): project, extension libraries in `project.yaml` order, core. A replacement keeps each core field line, in order, and may add fields. A bad file name in `templates/` fails. | `TestTemplatesOverrideByName`, `TestTemplatesLookupOrder`, `TestTemplateFieldsError` (kinds missing and out-of-order, `errors.Is`, `errors.As`, message), `TestTemplateNameError` (folder, `.txt`, upper case, `.md` with no name) | 20 §7.1, §8 | 0037 |
| A3 | `{{team.templates_dir}}` is `<session.dir>/machines/<machine>/templates` for each member; `explain` and `validate` show `{{session.dir}}/machines/<machine>/templates`. | `TestTeamTemplatesDir`, `TestExplainTemplatesDirPlaceholder`, `TestValidateTemplatesDirPlaceholder` | 20 §8 | 0037 |
| A4 | The build copies each template in effect to `machines/<machine>/templates/<name>.md` (mode 0644, same bytes) and lists it in `manifest.json` (`templates`, sorted). | Golden session test `TestBuildCopiesTemplates`; `TestManifestTemplates`; a test that a project override is in the copy and in the manifest | 20 §9, §9.4 | 0037 |
| A5 | Each brief template has the 17 common header fields of R10, in the same order, then the fields of its kind; `change-brief` has `DEPENDENTS`; each has `MAY NOT READ` and a `DONE WHEN` with the item form of R32 (`- D<n> [<kind>] serves <T-IDs>: <condition>`, A24). | `TestBriefTemplatesShareHeader` (3 templates, 17 fields each), `TestChangeBriefFields`, `TestReviewBriefFields`, `TestVerdictBriefFields` | 30 §5.1 | 0037 |
| A6 | `report`, `review` and `verdict` start with `VERDICT`, `SUMMARY`, `EVIDENCE`, `FILE`, `OPEN`, `NEXT`, `DONE WHEN`; review and verdict add `COMMIT`, `REVIEW SCOPE`, `FINDINGS`. The fixed values of `VERDICT` in the code equal the placeholders of the core templates. | `TestOutputTemplatesHeader`, `TestVerdictValuesMatchTemplates` (3 files, 4 + 4 + 2 values) | 30 §5.1 | 0037 |
| A7 | `status` and `log` templates exist; `status` has the fields `STAGE`, `MEMBERS`, `GATES PASSED`, `OPEN FINDINGS`, `STOP AT`, `OWNER DECISIONS`. | `TestStatusTemplateFields`, `TestLogTemplate` | 30 §5.1 | 0037 |
| A8 | No template name holds a member or a persona name, and none has the form of a task file. `task check` reads a task file name by the forms of the work folder. | `TestTemplateNamesAreKinds` (counts 9; `task-brief.md` is a task file name that no template name equals), `TestParseTaskFileName` (table with fixed count) | 30 §5.1 | 0037 |
| A9 | `agent-team task check <task folder> [<file>...]`: arguments, project opening, output, exit codes 0, 1, 2. It is the one command `task check` with the template group of checks (T-10); the usage text names the form with a session and a task ID as not built. | `TestTaskCheckCommand` (exit codes, stdout, stderr), `TestTaskCheckUsage`, `TestTaskCheckNoProject` | 20 §10, §10.1 | 0037 |
| A10 | `task check` finds each problem kind of 20 §10.1 in a fixture task folder, and passes a correct folder. | `TestCheckFixtures` (one fixture for each of the 15 kinds, and 1 that passes; counts the problems of each) | 20 §10.1 | 0037 |
| A11 | `task check` checks no file and exits 1 for an empty folder, and a folder with only `status.md`, `log.md` or other files. | `TestCheckNoFiles`, `TestTaskCheckCommandNoFiles` | 20 §10.1 | 0037 |
| A12 | The `DONE WHEN` table: the report has exactly the IDs of the newest brief, each `met` or `not met` with text; `done` needs all met; `needs-decision` and `blocked` need an `OPEN` that is not `none`; the problem kind of that rule is `open-fit` (T-20). | `TestDoneWhenTable` (cases counted: missing ID, extra ID, bad status, empty evidence, done with a not met, each fails; a correct table passes), `TestOpenFit` (`needs-decision` and `blocked` with `OPEN: none` give `open-fit` and not `verdict-fit`; the other values with `OPEN: none` pass; counted) | 20 §10.1; 30 §5.1 | 0037 |
| A13 | A round file has the full header; `ROUND` and `BUILDS ON` fit the file name; the first brief must exist; the round numbers have no gap. | `TestCheckRounds` | 30 §5.1; 20 §10.1 | 0037 |
| A14 | The core lead writes each brief from its template, runs `agent-team task check` before each hand-off and on each report, keeps `status.md` current (rewrites it after each hand-off), and copies the rulings of each report into `log.md`. The lead has the allow rule `Bash(agent-team task check:*)`. | `TestLeadPromptTemplates` (the prompt names each template once and the command), `TestLeadAllowsTaskCheck` | 30 §5.1, §7 | 0037 |
| A15 | The core `developer` includes `fragments/definition-of-done.md`: the table with `DONE WHEN` rows first, checks 1 to 9 in the order of the trial text, and check 10, the red run. Checks 5 and 6 ask for the exact search command and its hits. | `TestDefinitionOfDone` (the prompt has the 10 checks once each, in order; the fragment is included by `developer` only) | 30 §5.2 | 0037 |
| A16 | The core reviewer rank text ranks a change of behavior (code, prompt or template) with no red run in its report as P1 (T-13, T-19). A prompt or template change that a golden test covers is such a change; so is one that no test covers (the developer adds the test first, A17); a change of docs only needs no red run. | `TestRubricRedRun` (the rubric has the sentence once; `reviewer` and `adversarial-reviewer` get it through the fragment; no other member has it) | 30 §5.2, §7 | 0037 |
| A17 | The core developer text asks the report to quote, for each change that a test covers (a golden test of a prompt or template included), the test command and its failing output before the fix. For a prompt or template change that no test covers, it asks the developer to add or extend a test (golden or text) that fails without the change first (T-19). It says that a change of docs only has no red run. | `TestDefinitionOfDone` (check 10 text: the golden case, the no-test case and the docs case) | 30 §5.2 | 0037 |
| A18 | A commit message check script of this repository fails on an attribution trailer, a "Generated with" line and a process word, on a merge commit, on a base that git cannot resolve, and when it checked no commit. | `TestCheckMessagesScript` in `internal/tools/scripts_test.go`, against `git` on temporary repositories (counts the commits that git lists and the commits that the script checked) | 50 §4.1; 10-static-analysis | 0037 |
| A19 | A same-kind search script of this repository prints `file:line` for each hit of the joined-line search over `git ls-files`. | `TestSameKindScript` (against a fixture repository; the hits equal the lines that Perl prints for the same patterns, counted) | 50 §4.1 | 0037 |
| A20 | The new core text, templates included, passes the General core tests and holds no trial word, no lesson word or ID and no `.agent-team/` path. A template holds no `{{...}}`. | `TestCoreLibraryIsGeneral` (existing, counts the new files), `TestGeneratedTextIsGeneral`, `TestTemplatesHaveNoVariables` (counts 8) | 20 §7.8 | 0019, 0037 |
| A21 | The plan, the design and ADR 0037 exist in round 1 and fix round 1, and no code. | `make mdlint`; the commits have only the files of section 9 | this plan | 0037 |
| A22 | This repository's project layer: `developer-done.yaml` keeps only the project parts (50 §4.1); the lead patch adds `explain` and the General core check to the guidance for `DEPENDENTS`; the report of the code round shows the merged prompt of each affected member before and after (`agent-team explain`). | `TestProjectPatchesBuild` (the core team of this repository builds), `agent-team lock` and `agent-team validate` output in the report; the before and after files in the task folder | 50 §4.1 | 0037 |
| A23 | The docs, the package map and the status lines agree with the code (section 7 lists the pages). | The checks of section 8 | all | 0037 |
| A24 | The `DONE WHEN` item of a brief is `- D<n> [<kind>] serves <T-IDs>: <condition>`, where `<T-IDs>` is `gates` or a list of IDs of `task-brief.md`. A `T` ID that `task-brief.md` lacks and a missing `serves` clause are problems (`done-when`; the clause is required for each item, T-15). A brief that has the field `TEMPLATE` and no `task-brief.md` in its folder is a problem too (`no-task-brief`, A25). | `TestCheckDoneWhenItems` (counts the bad items, `serves` cases included), `TestCheckServes` (known `T` ID, unknown `T` ID, `gates`, a list, no clause) | 20 §10.1; 30 §5.1 | 0037 |
| A25 | The template `task-brief` has the field lines `TASK ID`, `GOAL`, `CONTEXT`, `PERSONAS`, `CONSTRAINTS`, `STOP AT`, `DONE WHEN`, `REPORT`. The lead writes `task-brief.md` once for each task. `task check` reads it by the default file set and checks its fields, `TASK ID`, and its `DONE WHEN` items `- T<n>: <condition>` (no ID twice, no leading zero). The ID is part of the text of the item and of its copy in each brief (T-16). `CONTEXT`, `PERSONAS` and `CONSTRAINTS` may be `none`. A task folder with a brief that has the field `TEMPLATE` and no `task-brief.md` gives `no-task-brief`; a folder whose briefs have no `TEMPLATE` field is not flagged for it (T-22). The core lead names the template and the file. | `TestTaskBriefTemplateFields`, `TestCheckTaskBrief` (present and correct, missing with a templated brief, missing with only briefs that have no `TEMPLATE`, a field missing, `none` in the three parts that allow it, `T0`, `T01`, `T1` twice, wrong `TASK ID`), `TestLeadPromptTemplates` | 20 §10.1; 30 §5, §5.1 | 0037 |
| A26 | In `DEPENDENTS` a value that is only one of `none`, `n/a`, `na`, `-`, `nothing`, `no` is refused, with any letter case, blanks around the value and a final full stop ignored (T-18). The form `<word>: <reason>` passes when the reason is not empty and is not one of the words. Other text passes, also text that starts with a word (`no callers`, `nonexistent`). Another field is refused only when empty or the placeholder. | `TestCheckDependents` (counts the cases: each refusal and each pass) | 20 §10.1; 30 §5.1 | 0037 |
| A27 | `task check` checks that `VERDICT` fits `FINDINGS`: `approve` P0 = P1 = P2 = 0; `approve-with-nits` P0 = P1 = 0; `changes-requested` P0 + P1 at least 1; `merge` P0 = P1 = 0; `no merge` P0 + P1 at least 1 or a section `## Not checked` with at least one list item (T-17); `blocked` no rule. The problem kind is `verdict-fit`. A report with `needs-decision` or `blocked` and `OPEN: none` is another kind, `open-fit` (T-20, A12). | `TestVerdictFit` (each value with a fitting and a non-fitting count, counted; `blocked` with any counts passes) | 20 §10.1; 30 §5.1 | 0037 |

## 4. Design rulings in the plan

The brief asks the plan to say where each mechanical check lives (T-8) and to
answer the edge cases of the lead. The rulings below are mine. A reviewer or the
owner can change one; the cost if wrong is the last part of each.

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
- **Ruling R-5: where each mechanical check lives (T-8).** The done table check
  is part of `task check` (core, general). The commit message check is a script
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
  `task check` runs on the files of this task as a smoke test, and the
  brief is expected to fail it. Cost if wrong: one task without the new shape.
- **Ruling R-9: the check does not read `status.md`, `log.md` or `findings.md`.**
  Why: T-3 names the briefs and the report header. T-5 adds the review and the
  verdict. R9 has no check in the brief of the lead. Cost if wrong: a later task
  adds the check.
- **Ruling R-10: a template is copied for each machine, as plugins are.** Why:
  the layout has the `machines/<machine>/` level for more than one machine.
  Cost if wrong: one copy more for each machine.

## 5. Corner cases

Each has a test in the code round. The first column has the case of the brief of
the lead (edge cases 1 to 8) or a case that the design implies.

| ID | Case | Result | Test |
|---|---|---|---|
| C1 | A brief with a field missing, empty, in another order, with an unknown field line, or with the placeholder text of the template | `missing-field`, `empty-field`, `field-order`, `unknown-field`, `unfilled-field` | `TestCheckFixtures` |
| C2 | A brief that follows a project template that adds a field and keeps the core fields | passes; the added field is required | `TestCheckProjectTemplate` |
| C3 | `TEMPLATE` names a template that no library has, or one whose name does not end in `-brief` | `unknown-template` | `TestCheckFixtures` |
| C4 | A round file: full header, `ROUND` that does not fit `-fix-<n>`, `BUILDS ON` of a file that does not exist | `bad-value` | `TestCheckRounds` |
| C5 | A round file without its first brief; rounds 1 and 3 without 2 | `no-first-brief`, `round-gap` | `TestCheckRounds` |
| C6 | A `DONE WHEN` condition with no kind, an unknown kind, an empty text, `D0`, `D01`, `D-1`, an ID that overflows, an ID twice | `done-when` | `TestCheckDoneWhenItems` (counts 8 bad items; the `serves` cases are C30) |
| C7 | A report with `VERDICT: done` and a condition not met | `done-when` | `TestDoneWhenTable` |
| C8 | A report with an ID that the brief does not have (a member changed or added a condition), or that lacks an ID | `done-when` | `TestDoneWhenTable` |
| C9 | A report `VERDICT` outside the set (`finished`, `Done`, `done` with a trailing blank, a review value) | `bad-value` | `TestCheckFixtures` |
| C10 | A review with a verdict of a report, a verdict file with `approve`, `FINDINGS` of another form | `bad-value` | `TestCheckFixtures` |
| C11 | A review or a verdict whose counts do not fit its `VERDICT` | `verdict-fit` | `TestVerdictFit` (A27) |
| C12 | `needs-decision` or `blocked` with `OPEN: none` | `open-fit` (T-20) | `TestOpenFit` |
| C13 | A task folder with no task file, only `log.md` and `worktrees/`, or an unreadable folder | `ErrNoFiles`, exit 1; an unreadable folder, exit 1 | `TestCheckNoFiles` |
| C14 | A file `report.md`, `brief.md`, `review.md` with no member, `brief-developer-fix-0.md`, `-fix-01.md`, `-fix-99999999999999999999.md`, `verdict-0-x.md`, an upper case member, a symbolic link | `file-name` | `TestParseTaskFileName` (counts 12 names) |
| C15 | `brief-developer-fix-1.md` and the member `developer`; the name `developer-fix-1` as a member (refused by `validate`) | the file is a round of `developer` | `TestParseTaskFileName` |
| C16 | A report without a brief of the same member; a review without a brief | `no-brief` | `TestCheckFixtures` |
| C17 | An unknown file that does not start with a task file word (`notes.md`, `findings.md`) | not read, not counted | `TestCheckFixtures` |
| C18 | A named file that does not exist, or is `log.md` | `file-name` problem, exit 1 | `TestTaskCheckCommand` |
| C19 | A file with CRLF line ends, a BOM, a field name in lower case, a field line in a fenced block, a field line twice | the parser handles each; a lower case line is text; a repeated field is a problem (`field-order`) | `TestParseFields` (counts 7 inputs) |
| C20 | A file of 0 bytes, or not valid UTF-8 | `empty-field` for the first field; no panic | `TestParseFields` |
| C21 | A template that holds `{{...}}`, a template with no field line, an override with a field out of order | `TestTemplatesHaveNoVariables` fails for the core; an override of `log` with no field passes; `ErrTemplateFields` | `TestTemplateFieldsError` |
| C22 | Override by name in the project and in two extension libraries | the first match wins (T-9) | `TestTemplatesLookupOrder` |
| C23 | A prompt that names `{{team.templates_dir}}/<name>.md` of a template that the core lacks | the test fails for the core prompts | `TestPromptTemplateNamesExist` (counts the names) |
| C24 | `explain` and `validate` of a team: the variable shows the placeholder, `build` fills it | | `TestExplainTemplatesDirPlaceholder` |
| C25 | The commit message check: zero commits (the base is the tip), a merge commit, a base that is not a ref, a repository that is not this one, each attribution form in a different case, a message with a CR, a very long message | exit 1 for the first three; the script works in any git repository | `TestCheckMessagesScript` |
| C26 | The same-kind search: no pattern, a pattern that Perl rejects, a hit that spans two lines, a binary file, no hit | usage error; error; the line of the first word; skipped; exit 0 and no output | `TestSameKindScript` |
| C27 | The hand-off text of a generated prompt, and a team with a member on `verdict` files | the generated text says "report, review or verdict" where a member can write a verdict | `TestGeneratedTextIsGeneral`, `TestHandoffTextNamesVerdict` |
| C28 | `DEPENDENTS` of each word `none`, `n/a`, `na`, `-`, `nothing`, `no` alone (6); `NONE`, `None.` and `n/a` with blanks around it (3); each of the six words followed by a colon and no reason (6); `none: none` (1); then `none: no name is added`, `no callers in the repo`, `nonexistent` and `nap` (4) | the first 16 give `empty-field` (counted: 16 refused); the last 4 pass (counted: 4 pass) | `TestCheckDependents` |
| C29 | A task folder with `task-brief.md` only; with a brief that has a `TEMPLATE` field and no `task-brief.md`; with a brief that has no `TEMPLATE` field and no `task-brief.md`; with `task-brief.md` that lacks `STOP AT`, has a `T0`, `T01` or `T1` twice, or a `TASK ID` that is not the folder name | `ErrNoFiles` is not raised for the first; `no-task-brief` for the second; no `no-task-brief` for the third (its brief gets `missing-field` for `TEMPLATE`); `missing-field`; `done-when` (3 cases); `bad-value` | `TestCheckTaskBrief` |
| C30 | A member `DONE WHEN` item with no `serves` clause, `serves T9` when `task-brief.md` has T1 and T2, `serves` with no ID, `serves gates, T1`, `serves T1,T2` and `serves T1, T2` | `done-when` for the first three; the last two forms are in the list form and pass; `gates` mixed with an ID is refused (counted: 4 refused, 2 pass) | `TestCheckServes` |
| C31 | `VERDICT` and counts: each pair of A27 at the border (`approve` with P2 1; `approve-with-nits` with P1 1; `changes-requested` with 0, 0; `merge` with P1 1; `no merge` with 0, 0 and no `## Not checked` section; `no merge` with 0, 0 and the section with one item; `blocked` with each count) | `verdict-fit` for the non-fitting pairs; the others pass | `TestVerdictFit` |
| C35 | The `## Not checked` section of a `no merge` verdict with 0, 0 findings: a section with no item; a section whose only item is `- none`; the heading `## Not checked` inside a fenced block; the heading `### Not checked`; the heading `## not checked`; the section with an item of `-`, `*` and `1.`; an item after a later `## Verdict` heading | the first five give `verdict-fit`; the three markers pass; the item after another heading does not count and gives `verdict-fit` (counted: 6 refused, 3 pass) | `TestVerdictFit` (the section cases) |
| C32 | A brief with `TEMPLATE: task-brief` for a member | `unknown-template` | `TestCheckFixtures` |
| C33 | A change of a prompt that a golden test covers, in a report with no red run; a change of a prompt or a template that no test covers, in a report with no new or extended test and no red run; a change of docs only, with no red run | the first two are P1 in the rubric text (for the second, the developer text asks for the test first, T-19); the third is not | `TestRubricRedRun`, `TestDefinitionOfDone` |
| C34 | `task-brief.md` named in `task check <folder> task-brief.md`; `task-brief-2.md`; `Task-Brief.md` | the first is checked; the second is a `file-name` problem (it starts with `task-brief` and is not the form); the third is not read | `TestParseTaskFileName`, `TestTaskCheckCommand` |

## 6. New exported identifiers: nil, zero, negative and repeated values

`.claude/rules/api-consistency.md` applies. The doc comment of each identifier
states the row.

| Identifier | Nil | Zero | Negative or out of range | Repeated |
|---|---|---|---|---|
| `taskfile.Field` (struct: `Name`, `Value`, `Line`) | n/a | empty field; safe for concurrent reads | `Line` 0 means unknown | n/a |
| `taskfile.ParseFields(data []byte) []Field` | nil and empty data give nil | | not UTF-8 is read byte by byte, no panic | a repeated name gives two fields, in order |
| `taskfile.ProblemKind` (`iota + 1`, `String()` is kebab-case; 15 values: the 13 of round 1, `no-task-brief` and `open-fit`) | | zero is invalid, `String()` gives `unknown` | a value above the last gives `unknown` | |
| `taskfile.Problem` (`File`, `Kind`, `Message`) | | an empty problem has the zero kind | | |
| `taskfile.Result` (`Checked`, `Problems`) | | no file checked, no problem | | |
| `taskfile.Check(folder string, names []string, templates map[string][]byte) (*Result, error)` | nil `names` checks the default set; nil or empty `templates` returns `ErrNoTemplates` | an empty folder name is the current folder | an empty name in `names`, a name with `/` or a name of another kind returns a problem, not a panic | a repeated name is checked once; the result counts it once |
| `taskfile.ErrNoFiles`, `taskfile.ErrNoTemplates` | | | | |
| `resolve.Template` (`Name`, `Library`, `Path`, `Data`) | | empty template; safe for concurrent reads | | |
| `resolve.Templates(env *Env) ([]Template, error)` | nil `env`, `env.Libs` or `env.Project` returns `ErrNilArgument`; no library with `templates/` gives an empty list | | | the result is sorted, one entry for each name, a deep copy |
| `resolve.ErrTemplateFields`, `*TemplateFieldsError`, `TemplateFieldsKind` | a nil `*TemplateFieldsError` has the text of the sentinel | the zero kind is invalid | | |
| `resolve.ErrTemplateName`, `*TemplateNameError` | as above | empty `File` | | |
| session `Templates` of the manifest | nil gives `"templates": []` | | | |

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

Command, with the pattern in `P`:

```text
P='<pattern>' perl -0777 -ne 'BEGIN{$r=qr/$ENV{P}/i} while(/$r/g){$l=1+(substr($_,0,$-[0])=~tr/\n//);print "$ARGV:$l\n"}' $(git ls-files)
```

The result is in section 10, with the counts before this commit and after it.

### 7.2 Places that change

| Place | What changes | When |
|---|---|---|
| `docs/20-config-generator.md` (status, 7.1, 7.2, 7.8, 8, 9, 9.4, 10, 10.1, 12) | the design of the folder, the variable, the copy, the manifest, the command | round 1 (done); the status line after the code |
| `docs/30-team-workflow.md` (status, 5, 5.1, 5.2, 6, 7) | the templates, the shapes, the lead steps, the definition of done | round 1 (done); the status line after the code |
| `docs/80-development/50-process-feedback.md` (status, 4.1) | the split of the trial text | round 1 (done) |
| `docs/80-development/50-process-feedback.md` section 7.1, table of task files | add `task-brief.md` and `status.md` (written by the lead, no round, no process notes); keep the other rows. The search for each form of a kind (I-36) is in section 10 | fix round 1 (done) |
| `docs/90-decisions/0037-task-file-templates.md`, `README.md` | the ADR and its index row | round 1 (done); Accepted in the code round |
| ADR 0007, 0010, 0018 | status line and index row get "amended by ADR 0037" when 0037 is Accepted | code round, same commit as the status change |
| `docs/40-orchestrator.md:351` (section 5.2) | the command `task check <session> <task id>` and its three checks: a pointer says that it is the one command `task check` (T-10). The orchestrator task adds the form and the gate checks and updates this section | fix round 1 (pointer, done); the rest in the orchestrator task |
| `docs/40-orchestrator.md:94`, `:697-711` (delivery order item 7), `:859`, `:1216-1251`, `:1286` | progress lines: item 7 "done"; the prerequisite of S2c2 holds | code round (lead or developer, owner decides) |
| `docs/40-orchestrator.md:1318` | "once the report shape of R11 exists": it exists | code round |
| `docs/40-orchestrator.md:464-482`, `:563`, `:570` | `status.md` and `log.md`, R12, M4, M11: still true; the deny rules stay in S2c2 | no change |
| `docs/45-parallel-developers.md:161` | links `developer-done.yaml`; the file stays as the project patch | no change; check the text |
| `docs/80-development/40-backlog.md:64` (part 4 and "part (4) in the templates task"), `:72`, `:76` | part (4) done; R9 part of the member lifecycle row; the rows that name the templates task | the lead writes the rows after the landing |
| `docs/80-development/40-backlog.md:81` (the templates row) | the row is split: done (a), (c), DONE WHEN, R9 to R12, R32; open: (b) protocols and the test for a long phrase | lead |
| New backlog rows (lead) | the superpowers `test-driven-development` skill (T-4); the `findings.md` template; a check of `status.md` by `task check`; the byte check of `TASK GOAL` and `TASK DONE WHEN` against `task-brief.md`, and the deny rules for `task-brief.md` (orchestrator task) | lead |
| `.agent-team/feedback/handoff.md:41` | the queue item "Templates task" | steward, after the landing |
| `.agent-team/feedback/lessons/*` (`I-4`, `I-43`, `I-72`, `I-73`, `I-97`, `I-99`, `I-102`) | `Home`, `Measure`, status after the backport | steward; I do not change them |
| `internal/resolve/lessonrefs_test.go:101`, `:113`; `memberfiles_test.go:276` | test literals `I-4` and `personas/developer-done.yaml`: unchanged while the file keeps its name | no change; run the tests |
| `library/embed.go` | add `templates` to the embed list and the comment | code round |
| `library/templates/*.md` (9 files) | new, `task-brief.md` included | code round |
| `library/fragments/definition-of-done.md` | new; included by `library/personas/developer.yaml` | code round |
| `library/fragments/work-folder.md` | the tree (`task-brief.md`, `status.md`), the templates sentence, `{{team.templates_dir}}` | code round |
| `library/fragments/review-rubric.md` | the red run rule (P1) | code round |
| `library/fragments/claude-coding.md` | step 1: keep the red run; the rule has one home, the definition of done | code round |
| `library/personas/lead.yaml` | steps 1 to 3 (the lead writes `task-brief.md` once, before the first brief), the allow rule | code round |
| `library/personas/reviewer.yaml`, `adversarial-reviewer.yaml` | the review and verdict files come from the templates; the section list of the verdict file moves into the `verdict` template (one home) and the prompt points to it; `MAY NOT READ` agrees with the read denies of ADR 0035 | code round |
| `internal/resolve/handoffs.go` and its tests | the text "report or review" in the hand-off sections; the text of a member that writes a verdict | code round (C27) |
| `internal/resolve/memberfiles_test.go:26-27` (`TestMembersNameOwnTaskFiles`, the `taskFile` pattern) | a prompt now names `{{team.templates_dir}}/<name>.md`; the test must not read a template name as a task file of another member. `task-brief.md` is a task file with no member name: the test accepts it | code round |
| `internal/resolve/fragmentorphans_test.go` | a new fragment must be included | code round |
| `internal/resolve/team.go`, `vars.go` | the variable and its doc comment; `PlaceholderVars` | code round |
| `internal/resolve/templates.go` (new), `internal/taskfile` (new) | lookup, errors, parser, checks | code round |
| `internal/session`, `internal/schema/schemas/*.json` | the copy, the manifest field, the manifest schema if it lists fields | code round |
| `cmd/agent-team` (`main.go` usage text, `commands.go`) | the command `task` with the subcommand `check`; the usage text | code round |
| `CLAUDE.md` package map | add `internal/taskfile` with `docs/20-config-generator.md` (section 10.1) | code round |
| `internal/session/testdata`, `internal/resolve/testdata`, goldens | the new copy and manifest | code round |
| `.agent-team/personas/developer-done.yaml` | keep the project parts only (50 §4.1) | code round |
| `.agent-team/personas/lead-trial.yaml` | the lead briefs from the templates; the project guidance for `DEPENDENTS` (explain, General core); no trial word moves to the core | code round |
| `scripts/check-messages.sh`, `scripts/same-kind.sh`, `internal/tools/scripts_test.go`, `docs/80-development/10-static-analysis.md`, `CLAUDE.md` commands table (if a make target) | new scripts and their docs | code round |
| `.agent-team/agent-team.lock` | `agent-team lock` after the change under `library/`; its output and the output of `agent-team validate` go in the report | code round |
| `README.md` | the section that lists commands and the library layout, if it has one | code round (check) |

### 7.3 Progress lines that the landing makes stale

- `docs/40-orchestrator.md:697-698` (delivery order item 7 "The templates task"),
  `:706-711` (the paragraph "The templates task runs with one developer"), and
  `:1318`.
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

1. **Templates in the core library (A1, A5, A6, A7, A8, A20, A25).** Tests:
   `TestCoreHasTemplates`, `TestCoreHashCoversTemplates`,
   `TestBriefTemplatesShareHeader`, the field tests, `TestTaskBriefTemplateFields`,
   `TestTemplateNamesAreKinds`, `TestTemplatesHaveNoVariables`. Code:
   `library/embed.go`, the 9 files.
2. **The field line parser (`internal/taskfile`) (A8, C19, C20).** Tests:
   `TestParseFields`, `TestParseTaskFileName`. Code: `ParseFields`, the name
   parser.
3. **Lookup, override and errors in `internal/resolve` (A2, C21, C22).** Tests:
   `TestTemplatesOverrideByName`, `TestTemplatesLookupOrder`,
   `TestTemplateFieldsError`, `TestTemplateNameError`. Code: `templates.go`;
   `validate` and `build` call it.
4. **The variable (A3, C24).** Tests: `TestTeamTemplatesDir`,
   `TestExplainTemplatesDirPlaceholder`, `TestValidateTemplatesDirPlaceholder`.
   Code: `team.go`.
5. **The session copy and the manifest (A4).** Tests: the golden build test,
   `TestManifestTemplates`. Code: `internal/session`, the manifest schema.
6. **The checks (A10, A11, A12, A13, A24 to A27, C1 to C20, C28 to C32, C34).**
   Tests: `TestCheckFixtures`, `TestCheckRounds`, `TestCheckDoneWhenItems`,
   `TestDoneWhenTable`, `TestOpenFit`, `TestCheckServes`, `TestCheckTaskBrief`,
   `TestCheckDependents`, `TestVerdictFit`, `TestCheckNoFiles`,
   `TestVerdictValuesMatchTemplates`. Code: `Check` and its helpers.
7. **The command (A9).** Tests: `TestTaskCheckCommand`, `TestTaskCheckUsage`,
   `TestTaskCheckNoProject`, `TestTaskCheckCommandNoFiles`. Code:
   `cmd/agent-team`.
8. **The text of the core members (A14, A15, A16, A17, A25, C23, C27, C33).** Tests:
   `TestLeadPromptTemplates`, `TestLeadAllowsTaskCheck`, `TestDefinitionOfDone`,
   `TestRubricRedRun`, `TestPromptTemplateNamesExist`, the hand-off test. Code:
   the persona and fragment files, `handoffs.go`; fix `memberfiles_test.go` and
   `fragmentorphans_test.go`.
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
  to the one command `task check` (T-10), and no other line. Fix round 2 changes
  only the files above it.

## 10. Search results

Filled in from the commands of section 7.1. The "before" column is the start tip
`4732fd1`. The "after" column is the tree of fix round 2. Both columns leave out
this plan, because the plan holds the patterns and their counts in its own text,
and a search that counts the table in itself changes the table. A cell is hits,
then the number of files. The new hits are in the files of section 9 (this plan
excepted). The old hits stay: they are in dated
plans, in the orchestrator design, in the backlog and in lesson files, which this
task may not change (section 7.2) or which record history.

| Pattern | Before | After | Why the remaining hits stay |
|---|---|---|---|
| `team\.templates_dir` | 1 / 1 | 10 / 4 | The one old hit is the backlog row 81, which the lead rewrites |
| `library/templates` | 2 / 2 | 2 / 2 | Both hits are old: the requirements and the backlog row 81 (the design pages do not name the path) |
| `task\s+check` | 15 / 3 | 48 / 7 | The old hits are in the orchestrator design (section 5.2, now with a pointer) and two history files |
| `(change\|review\|verdict)-brief` | 0 / 0 | 10 / 2 | All new |
| `brief\s+templates?` | 7 / 5 | 12 / 7 | Old hits: backlog row 81, requirements, lessons `I-43`, `I-72`, `I-73` (steward) |
| `report\s+(shape\|template)` | 4 / 3 | 6 / 5 | Old hits: requirements R11, the orchestrator design, row 81 |
| `status\.md` | 24 / 4 | 35 / 7 | Old hits: orchestrator design sections 5.6 and 7 (S2c2 keeps the deny rules), backlog, requirements |
| `DONE\s+WHEN` | 27 / 4 | 59 / 8 | Old hits: requirements R6, R7, R32, the orchestrator design, the backlog |
| `red\s+run` | 0 / 0 | 12 / 3 | All new |
| `definition\s+of\s+done` | 12 / 8 | 20 / 10 | Old hits: `developer-done.yaml`, lessons, process feedback table 5, backlog rows |
| `task\s+file\s+templates?` | 3 / 3 | 11 / 7 | Old hits: ADR 0018 history, the backlog, the orchestrator design |
| `templates\s+task` | 40 / 13 | 43 / 14 | Old hits are progress lines of section 7.3 and history |
| `Dependents` | 27 / 13 | 33 / 16 | Old hits: lessons (`I-99`, `I-102`), `lead-trial.yaml` (project guidance, A22) and the backlog |
| `taskfile` | 20 / 4 | 21 / 5 | Case-insensitive hits of the test variable `taskFile` in `internal/resolve/memberfiles_test.go:26`. It is not in package `taskfile`, so it does not clash. |
| `task-brief` | 0 / 0 | 29 / 4 | All new |
| `task\s+brief` | 4 / 2 | 11 / 5 | Old hits: `docs/40-orchestrator.md:353` and `:371` and the requirements `:180` and `:218` (R6 and R9); the new hits say "task brief" for `task-brief.md` and agree with them |
| `verdict-fit` | 0 / 0 | 4 / 3 | All new: 20 §10.1, 30 §5.1 and ADR 0037; `open-fit` is the kind of the `OPEN` rule (T-20) |
| `open-fit` | 0 / 0 | 3 / 3 | All new: the same three files |
| `verdict-fit\|open-fit` | 0 / 0 | 7 / 3 | All new. Each hit that names `verdict-fit` is about the counts; each hit about `OPEN: none` names `open-fit` |
| `no-task-brief` | 0 / 0 | 1 / 1 | All new: 20 §10.1 (30 §5.1 and ADR 0037 say it in words) |
| `fit\s+(rule\|check)` | 0 / 0 | 0 / 0 | None outside this plan; the design pages say "must fit" |
| `question\s+(Q\|N)[1-8]` | 1 / 1 | 1 / 1 | The old hit is the backlog row 126 (a question of an older plan); no design page has a "question Qn" or "question Nn" text |
| `bare\s+\W?none\|n/a` | 41 / 22 | 44 / 24 | Old hits: `n/a` in tables of the lessons, `library/library.yaml` and test files. The new hits are the `DEPENDENTS` rule (T-18) in 20 §10.1, 30 §5.1 and ADR 0037 |
| `code\s+change` | 12 / 11 | 12 / 11 | No change: the design pages now say "change of behavior" where they name the red run. The old hits are general sentences in the rules, `claude-coding.md` and the lessons |
| `change\s+of\s+behavior` | 1 / 1 | 8 / 4 | The old hit is `docs/40-orchestrator.md:833` (a different sense); the new hits are the red run rule (T-19) in 30 §5.2 and §7, ADR 0037 and 50 §4.1 |
| `serves` | 17 / 13 | 25 / 15 | Old hits are the word "serves" in other senses. The new hits are the `serves <T-IDs>` clause of A24 |
| `Not\s+checked` | 38 / 16 | 43 / 17 | Old hits: the adversarial reviewer prompt and design (the sections "Checked" and "Not checked" of a verdict file, which agree with the section `## Not checked` of T-17), the lead trial prompt, ADRs 0010, 0018 and 0035. The new hits: 30 §5.1 and ADR 0037 |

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
