# Plan: protocols between members

Date: 2026-12-19. Branch: `task/2026-12-19-protocols`. Start tip:
`0ce57291774c8ef972bf3edd6705bfef1d531098`. The first part of the task is this
plan, the design and ADR 0039, with no code. The owner answered its questions
and added the limits on 2026-12-19 (O5 to O10 and O12 to O26, in ADR 0039).
Each code part gets its own review.

## 1. Goal

Make each contract between members one protocol, with a section for each
role. The build fails when a role that needs another role has no member for
it. Give a protocol limits that a project can change, and use them first for
the review rounds. Move the contract of the review round and the contract of
the brief and the report into protocols of the core, and add a test that fails
on a long phrase that two core texts share.

Design: [configuration generator, section 7.9](../../20-config-generator.md#79-protocols),
and sections 5, 7.1, 7.2, 7.3, 7.4, 7.8, 8 and 9.4. Process:
[process feedback, section 8.2](../50-process-feedback.md#82-backports), item 10.
ADR: [ADR 0039](../../90-decisions/0039-protocols-between-members.md)
(Proposed).

The design rules that the change touches:

| Rule | Design page | ADR |
|---|---|---|
| The forms of an include path | [generator, section 8](../../20-config-generator.md#8-merge-rules) | [0004](../../90-decisions/0004-inline-prompts.md) |
| One layer reaches a fragment at most one time | the same | [0005](../../90-decisions/0005-inline-prompt-follow-ups.md) |
| The home of each review rule, and the pair test | [team workflow](../../30-team-workflow.md) | [0018](../../90-decisions/0018-review-rules-in-core.md) |
| The home of the rules for round files, the reading order and the hand-offs | [team workflow, section 5](../../30-team-workflow.md#5-the-work-folder) | [0036](../../90-decisions/0036-round-files-and-start-of-a-task.md) |
| The home of the rule for the rounds of an output file | [team workflow, section 5.1](../../30-team-workflow.md#51-the-task-file-templates) | [0037](../../90-decisions/0037-task-file-templates.md) |
| The core names no text of one project | [generator, section 7.8](../../20-config-generator.md#78-general-core) | [0019](../../90-decisions/0019-general-core.md) |
| The section Hand-offs does not change | [member messages](../../35-member-messages.md) | [0014](../../90-decisions/0014-member-messages.md) |

## 2. Where each condition and decision goes

| Source | Content | Criteria |
|---|---|---|
| T1 | A role that needs another role and has none fails the build; one that needs none builds | C1, C5, C6, C10 |
| T2 | The include of a role section is the one way a member takes a role | C2, C3, C4, C7, C8, C16 |
| T3 | The two contracts are protocols of the core; `TestReviewRulePairs` is gone | C8, C9, C11, C12, C17 |
| T4 | A test for a shared phrase of 8 words, with an allow list; each copy that can go is cut | C13, C14 |
| T5 | The documentation that the backlog row lists | C15, and the design quality sentence in C9 |
| O1 | Each role says its need | C1, C5, C10 |
| O2 | The include is the declaration | C2, C3 |
| O3 | Review round and brief with report | C8, C9, C11 |
| O4 | The phrase test reads fragments, protocols and personas | C13, C14 |
| O5 | The developer and the adversarial reviewer need a lead | C8, C10 |
| O6 | The name identifies a protocol, so a project can add a role to it | C5, C19 |
| O7 | One member with both roles meets a need | C5 |
| O8 | The section Hand-offs and the messages stay in Go code | C18 |
| O9 | The phrase test reads only the prompt of a persona | C13 |
| O10 | Two phrases stay, each with an allow entry | C14 |
| O12 | A YAML header declares the roles and needs; a list of needs | C1, C19 |
| O13 | Needs only add | C19 |
| O14 | The core, each library of the project and the project layer count | C19 |
| O15 | A file can hold its own text for a role of another file | C2, C19 |
| O16 | A need that no file declares as a role has its own error | C19 |
| O17 | A declared role needs a section in any file; a section needs its declaration in its own file | C1, C19 |
| O18 | The review file rule moves to the `reviewer` section | C9, C15 |
| O19 | Each command that resolves a team refuses a wrong file name in `protocols/` | C6, C24 |
| O20 | 3 rounds for the plan and 3 for the code by default | C8, C9 |
| O21 | A `limits` map in the header, and `{{limit.<name>}}` in the section text | C1, C22, C23 |
| O22 | The value is the project's, then the libraries', then the core's | C22 |
| O23 | Only the text of the lead holds the limit | C9, C26 |
| O24 | At the limit with an open P0 or P1, the lead asks the user | C9 |
| O25 | Any open P0 or P1 finding of the task stops the next round | C9 |
| O26 | `.claude/rules/quality.md`, section 5, names the round limits | C15 |

O11 is replaced by O16. T6 (the work lands only when the user asks) is a rule
of the lead and has no criterion.

## 3. Acceptance criteria

Each test is in `internal/resolve` unless the row says otherwise.

| ID | Criterion | Test |
|---|---|---|
| C1 | One protocol file: each row of the header tables, those of `limits` included, and of the section table of section 7.9 gives its error with its exact text, up to the message of a library, in the order of the page, with one problem in each header. The two bad names are also in a header that has both keys. A header that declares a role with no section, a header with only `limits`, and a file with no section, are valid | `TestProtocolFile` (new `protocol_test.go`), `TestValidateProtocol` (`internal/schema`) |
| C2 | An include of a role gets the text of that section only, with its includes and variables expanded. Each row of the include table has its exact text, and the checks come in the order of section 7.9. `../protocols/x.md`, `fragments/../protocols/x.md` and `protocols/./x.md` name the protocol `x`, with and without a role | `TestIncludeRole` (`protocol_test.go`) |
| C3 | A member has the roles of the sections in its merged prompt: at any include depth, from each persona layer, patch, `with:` and session file; `prompt_mode: replace` and `prompt: null` drop lower roles; `prompt: ""` keeps them | `TestMemberRoles` |
| C4 | One layer: one section one time (the repeat error names `<file>#<role>`), two roles of one file allowed, a section that includes its own file is a cycle; two layers can include one section | `TestIncludeRoleRepeat` |
| C5 | The team check: an unmet need, a role with two needs and one met, the member itself counts, a member removed by `null` does not, `messages: null`, a team with one member, a session file that adds a role and one that drops it, the first error by member, protocol, role and need, and the files of the need in the message | `TestRoleNeeds` |
| C6 | `validate`, `build`, `explain` and `update` fail on an unmet need and on a merge error | `TestRoleNeedFailsCommands` (`cmd/agent-team`) |
| C7 | `explain` and `manifest.json` show `protocol_roles`, an empty list for a member with no role | `TestExplainProtocolRoles` (`cmd/agent-team`), the golden trees of `internal/session` |
| C8 | The core protocols have the roles, needs and limits of section 7.9. Each core file has a section for each role of its header, each need names a role of the same core file, no section matches `\bsteps? [0-9]` or `` `<name>` persona ``, and the embedded core holds `protocols/` | `TestCoreProtocols` |
| C9 | Each rule of section 8 of this plan, the new one of row 30 too, is in the prompt of each member that the table names, one time, and in no other | `TestContractRules` |
| C10 | The core default team builds, also with `reviewer: null`. With `lead: null` it fails with `ErrHub`. With `lead: null` and `messages: null` it fails with `ErrRoleNeed` and the exact text for `developer`. So do a team with only a reviewer, only a developer or only an adversarial reviewer, each with `messages: null` and its exact text. A persona that extends `core:personas/claude` builds alone | `TestCoreTeamNeeds` |
| C11 | `TestReviewRulePairs` is removed, and the 11 pairs are rows of `TestContractRules` | `TestContractRules` |
| C12 | The landing check has one home, the `lead` section of `review-round` | `TestContractRules`, `TestSharedPhrases` |
| C13 | The phrase test of section 9: splitting rules, section text only, only the `prompt` of a persona, allow entry with a reason, an entry that matches nothing fails | `TestSharedPhrases`, `TestSharedPhrasesScan` (new `phrases_test.go`) |
| C14 | Each phrase of section 9 is cut, or is one of the 2 allow entries, each with its reason | `TestSharedPhrases` |
| C15 | The pages of section 7.2 agree with the code; ADR 0039 is Accepted, the older ADRs are marked and ADR 0012 has its note | `TestDocsConsistency` (`internal/tools`), review |
| C16 | The orphan check fails for a role section of a core protocol that no prompt includes | `TestUnusedFragments`, `TestFragmentsAreIncluded` |
| C17 | Each name of a core step or heading in `lead-trial.yaml` exists in the merged lead prompt | `TestTrialRulesFollowTemplates`, with new rows |
| C18 | The section Hand-offs and the send-message hook do not change | `TestHandoffs`, `TestHandoffsEmptyPersona` and `TestHandoffsHubAlone`, with no change to them |
| C19 | The merge of section 7.9: the union of the needs; the core, an extension library and the project layer; the same result in each library order; only the protocols that a member includes are read, and each file of them; a link that leaves its library; text for one role in two files; both merge errors of the roles with their exact texts and files | `TestProtocolMerge` |
| C20 | The `sources` of a member list each protocol file that it includes, each file that gives a need to one of its roles and each file that gives the value of a limit that its sections name | `TestProtocolSources` |
| C21 | Heading lines and fenced blocks have one reader, `taskfile.Headings` | `TestHeadings` (`internal/taskfile`) |
| C22 | Each limit gets the value of the project file, else of the first library in `project.yaml` order, else of the core, with two libraries in both orders. A limit that no file sets and a limit that no section names (a misspelled one) fail with their exact texts and files | `TestProtocolLimits` (`protocol_test.go`) |
| C23 | `{{limit.<name>}}` is filled in a role section, also with blanks inside the braces and in a fenced block, with the merged value in a core section. In a fragment, a persona prompt, a `with:` prompt and another field it is an unknown variable. An included section of another protocol gets the limits of its own. `{{limit.plan-rounds}}` in a section fails | `TestLimitVariables` (`protocol_test.go`) |
| C24 | A wrong name in `protocols/` of the core, a library or the project, a folder, a `README.md` and a `.DS_Store` file fail with the exact text, before the members. A valid name of a file that no member includes passes, also when its content is wrong | `TestProtocolNames` (`protocol_test.go`), `TestRoleNeedFailsCommands` |
| C25 | The core `review-round` has `plan_rounds: 3` and `code_rounds: 3`, its `lead` section names both, and a project file with `limits: {code_rounds: 5}` puts 5 in the prompt of the lead | `TestCoreProtocols` |
| C26 | No command reads a round count: `task check` does not change | the tests of `internal/taskfile`, with no change to them |

The design quality sentence "A contract between members has one home, its
protocol." goes into `library/fragments/design-quality.md`. A row of
`TestContractRules` checks that the developer and both reviewers have it.

## 4. Rulings

Each one is a choice of the plan that the owner did not decide.

| Ruling | Why | Cost if wrong |
|---|---|---|
| A limit name is a lowercase letter, then lowercase letters, digits and `_` | `{{limit.<name>}}` is then a variable of section 8, which allows no `-` | A name with `-`, as a role name has, is refused |
| A limit is at most 999999999, checked in code | The number in the header is then the number in the text; the schema message for a maximum is hard to read | None found |
| `{{limit.<name>}}` works only in the own text of a role section | A fragment and a persona prompt belong to no protocol, and the merge reads only the protocol files, so it can check each limit that a text names | A rule with a limit cannot move into a shared fragment |
| The include fills in the value, before the layers merge | Each section then gets the limits of its own protocol | The merge of a protocol happens at its first include, so its errors come with the errors of that member |
| Each `{{limit.<x>}}` in a section names a limit | A name that no header can have is then an error, not text that stays in the prompt | A section cannot show the text `{{limit.<x>}}` as an example |
| The limit merge errors come after the role errors | One order for the merge errors | None found |
| The file names are checked in the lookup order of a template | The order of `task-templates/`, and one helper for both | None found |
| A review round is a round for the plan when it reviews only the plan and the design; each other round is a round for the code | O20 names the two and no more. A round that reviews code and design is about the code | A docs-only task counts its rounds as code rounds |
| A verdict is not a review round | The limits on verdicts are G4 | The lead can ask for more verdicts with no limit from this rule |
| Rule 4 of `lead-trial.yaml` becomes a pointer to the core section, so the other rules keep their numbers | Other files name the trial rules by number | One rule of the trial list holds no rule |
| A JSON schema, the kind `protocol`, checks the header | As each other YAML file of agent-team | Its messages come from the schema library and change with its version |
| A role is a map (`{}`), and `needs`, when present, has at least one name | One way to say that a role needs nothing, and an empty value is a forgotten entry | A tool that writes `needs: []` or `lead:` gets an error |
| A role that needs itself is an error | With O7 the member that takes the role meets it, so it says nothing | A file with such a need must drop it |
| The build reads a protocol file by its exact path, and only the name check lists the folder, with no glob | A glob fails for a project root with `[` (section 7.1) | None found |
| A number with a zero fraction, such as `3.0`, counts as a whole number | The schema library reads it as 3 | A user who writes `3.0` gets 3 with no error |
| The files of a message are sorted by their display names | The order of the libraries then has no effect | None found |
| The `sources` of a member list the files that give a need to its roles | A reader finds the file that makes a team fail | The manifest changes when such a file changes, also when no prompt changes |
| A role counts from any include depth, a fragment too | It is the rule of each include, and `work-folder.md` can then include the member section where its text is today | A role is declared by a file that the persona does not show |
| A role `member` of `brief-report`, with no need, holds the text that each member reads | A persona of a project that extends `claude` (here `process-steward`) keeps it | The lead has a role that is named for the other members |
| A protocol is the cleaned include path below `protocols/`, before symbolic links are resolved | Each spelling of one path gives one protocol, in the build and the orphan check | A symbolic link from `fragments/` to a protocol includes the whole file with no role |
| The library schema number does not change | An older agent-team checks no role and fails on a `#` include, and no release exists | A later release needs a clearer message |
| `library/protocols/` is out of the Markdown lint | They are prompt text, as fragments are, and the lint refuses them (section 7.1) | A broken table in a core protocol passes the lint |
| A rule moves to a protocol when it says what one member hands to another. A rule of how a member uses git or a tool stays where its procedure is | One test for the rows of section 8 | A reader of a protocol does not see each rule that a hand-over touches |
| "A brief that tells a member to commit is the request of the user" stays in `git-workflow.md` (row 23) | It is one of the iron git rules, and that list is what wins over a rule of a repository | The `brief-report` file does not hold the whole contract of the commit |
| The worktree path in a brief (row 24) and the commit rules on the report and the trailers (row 26) stay in `git-workflow.md` | Each is a step of a git procedure, read where the step is done | The same |
| The record of the developer's checks (row 27) stays in `definition-of-done.md` | It is the checklist of the developer with its record, and `task check` reads the fields of the report from its template | A project persona that commits and does not include the fragment writes no table |
| "Name the script in your output file" (row 28) stays in the persona `claude`, and "Do not commit" of the adversarial reviewer in its persona | Each is a rule of a tool, and holds without a team | None found |
| The method of each reviewer stays in its persona: `reviewer.yaml:22` and `adversarial-reviewer.yaml:24-28` and `:36-91` | It says how one member works, and the lead needs none of it | The `review-round` file does not show how a review is done |
| The review rubric stays a fragment | Both reviewers include it, and it is the writer side of the ranks | The `review-round` file does not show the whole contract |
| The rules of the lead for `merge` and `no merge` stay in the persona `lead` | The verdict gate is G4 | G4 moves them |
| ADR 0039 is Proposed, and the older ADRs are marked when it is Accepted | The templates task did so (commit `0ce57291`) | An old ADR shows no mark for one round |

## 5. Corner cases

Each has a row in `TestProtocolFile`, `TestIncludeRole`, `TestProtocolMerge`,
`TestProtocolLimits`, `TestLimitVariables`, `TestProtocolNames` or
`TestRoleNeeds`.

- Header: each row of the two header tables; a bad role name and a bad limit
  name in a header with both keys; a byte order mark; CRLF; blanks
  after `---`; a first line `----`; a `---` line in a section; an alias
  (`lead: &a {}`, `reviewer: *a`), which is valid; `code_rounds: 3.0`, which
  counts as 3; `999999999` and `1000000000`; a header with only `limits`.
- Limits: a project file with only `limits: {code_rounds: 5}`; the misspelled
  `code_round: 5`; two libraries that set one limit, in both orders of
  `project.yaml`; a library that adds a limit which only its own section names;
  a section that no member includes and that names an unset limit (the team
  fails); `{{ limit.plan_rounds }}`; `{{limit}}` (an unknown variable);
  `{{limit.plan-rounds}}` in a section and in a persona prompt (it stays as
  text there); a session file.
- File names: `protocols/Review.md`, `protocols/review_round.md`,
  `protocols/README.md`, `protocols/.DS_Store`, `protocols/sub/`, `protocols`
  as a file, and a symbolic link with a valid name that no member includes.
- Sections: `##` in a fenced block, a `###` heading and a level-1 heading line
  in a section (text); `##reviewer` with no blank (text); a fenced block that
  does not close; blanks at the end of a heading; `## lead (needs lead)`,
  `## Lead` and `## a role`.
- Include: `{{include "protocols/x.md#"}}` and `"protocols/x.md#a#b"`; a missing
  file below `protocols/` and elsewhere, with and without a role;
  `protocols/./x.md`, `protocols/sub/../x.md`, `../protocols/x.md` with and
  without a role and, on a file system that ignores case, `protocols/X.md`; a symbolic link in `protocols/` to a file of
  the library, and one that leaves it; a path that is a folder; a session file with a qualified
  path and with a bare path.
- Merge: a project file with a header only, which adds a need to a core role;
  an extension library that adds a need and whose personas no member uses; one
  need from two files (both listed); a role whose section is only in another
  file; a declared role with no section anywhere; a misspelled need; a project
  file with its own text for a core role; a bad file of an included protocol
  (the team fails) and of a protocol that no member includes (the team
  builds); a project root with `[`; an include in a layer that a higher layer
  drops (the file is a source, and no role).
- Team: two members on one role; two reviewers; a lead with another member
  name; a role with two needs, one of them met.

## 6. New exported identifiers

All are in `internal/resolve` unless said.

| Identifier | Nil and zero |
|---|---|
| `ErrProtocol`, `ProtocolError{Kind, File, Line, Role, Limit}`, `ProtocolErrorKind` | A nil receiver gives the text of the sentinel; the zero kind is invalid; line 0 means that the message has no line |
| `ErrProtocolMerge`, `ProtocolMergeError{Kind, Protocol, Role, Need, Limit, Files []string}`, `ProtocolMergeErrorKind` | The same; the error holds its own copy of `Files` |
| `ErrProtocolName`, `ProtocolNameError{File}` | As `TaskTemplateNameError` |
| `ErrIncludeRole`, `IncludeRoleError{Kind, File, Spec, Role}`, `IncludeRoleKind` | The same as `ProtocolError` |
| `ErrRoleNeed`, `RoleNeedError{Member, Protocol, Role, Need, Files []string}` | The same as `ProtocolMergeError` |
| `Member.ProtocolRoles []string` | Nil when the member has no role, as `ToolSources` |
| `claude.Effective.ProtocolRoles []string` (`protocol_roles`) | An empty list, not null |
| `library.SplitInclude(spec) (path, role string, found bool)` | An empty spec gives `"", "", false` |
| `schema.Protocol` (the kind `protocol`) | A constant |
| `taskfile.Heading{Level, Line int; Text string}`, `taskfile.Headings(data []byte) []Heading` | Nil and empty data give nil; safe for concurrent use |
| `taskfile.Lines(data []byte) []string` | Nil and empty data give one empty line; safe for concurrent use |

## 7. Dependents

### 7.1 Searches and probes

The searches ran at the start tip.

- Names and statements:
  `git grep -n -I -i -E "protocols? (task|between|fragment|of the|that)|protocols/|as (one|whole) protocols?|as protocols|\bI-97\b|round protocol|pair test|TestReviewRulePairs|two core fragments share|shared long phrase|one home, its protocol" origin/main -- . ':!internal/*/testdata'`.
  It gives the hits of the brief: `docs/30-team-workflow.md:393` and `:500`,
  `docs/40-orchestrator.md:707-716`, backlog rows 68, 86, 97 and 142,
  `docs/80-development/50-process-feedback.md:105` and `:583`,
  `internal/resolve/reviewrules_test.go:141-146`, the lesson files, the
  templates plan and ADRs 0018 and 0037.
- New names: `git grep -n -I -E "IncludeRole|RoleNeed|ErrProtocol|ProtocolError|protocol_roles|ProtocolRoles" origin/main`
  gives no hit.
- The two fragments that change:
  `sh scripts/same-kind.sh 'fragments/(work-folder|git-workflow)\.md'`. Outside
  lesson files, ADRs, dated plans and test data: `docs/20-config-generator.md` (7.3),
  `docs/30-team-workflow.md:248`, `:330`, `:504`, `:670`, `:688`, `:1083-1085`,
  `docs/45-parallel-developers.md:163`, backlog row 143,
  `internal/resolve/helpers_test.go:149-150` and
  `cmd/agent-team/main_test.go:602-603`.
- Links to "Push and merge": `lead-trial.yaml` (3 places), backlog rows 125 and
  143, `docs/80-development/50-process-feedback.md:677`,
  `library/fragments/git-workflow.md:103`, `library/personas/lead.yaml:118`,
  and ADR 0012, lines 42 and 43 (a dated note).
- Statements about a step of the core lead, with this command:

  ```sh
  git grep -n -I -i -E "(core )?lead('s)? step [0-9]|step [0-9] of (the )?(core )?lead|step [0-9] of \`?lead|lead\.yaml|reviewer\.yaml|developer\.yaml" origin/main -- docs/*.md docs/80-development/*.md .agent-team/personas .agent-team/fragments .claude README.md CLAUDE.md
  ```

  The hits that the move makes stale: `docs/30-team-workflow.md:247-248`,
  `docs/35-member-messages.md:496` (step 2 of the lead),
  `docs/80-development/50-process-feedback.md:413` (the form of a round file)
  and backlog rows 125 and 143.
- Places that no test finds: `CLAUDE.md:50` and `:58` (the package map),
  `README.md:336` (the project layout).

- Round limits:
  `git grep -n -i -E 'review rounds|rounds for each|at most 3 rounds|round limit|2 whole-branch' origin/main -- . ':!internal/*/testdata' ':!docs/80-development/plans'`.
  Outside lesson files: `.agent-team/personas/lead-trial.yaml:25` (changes),
  `:43` (verdicts, stays) and `:52`, `process-steward.yaml:69`,
  `reviewer-trial.yaml:3`, backlog rows 76 and 142,
  `docs/40-orchestrator.md:210`, `:367`, `:586` and `:620`,
  `docs/80-development/50-process-feedback.md` lines 397, 421 and 630, ADRs
  0012 and 0018, and the tests `projectlayer_test.go:49` and
  `reviewrules_test.go:24` (`Review rounds:` counts 0 in the core prompts, so
  the new rule does not use these words). Only `lead-trial.yaml:25` states a
  limit of the review rounds there. Backlog row 80 and R4 of the
  [orchestration requirements](2026-12-13-orchestration-requirements.md) state
  "at most 3 scoped review rounds" for the designed orchestrator.
  `docs/40-orchestrator.md` reads no limit from a file: lines 209 and 400 name
  the limits of R4, which a later slice builds.
- The list of variables: only section 8 of `docs/20-config-generator.md` lists
  the set, and `internal/resolve/team.go:428-445` fills it in. `TestVariables`
  and `TestUnknownVariable` (`persona_test.go`) use a few names and repeat no
  list.
- An open loop in the texts:
  `sh scripts/same-kind.sh '(?i)until\s+no\s+review\s+has\s+an\s+open|no\s+review\s+has\s+an\s+open\s+P0|limits?\s+of\s+R4'`
  finds `library/personas/lead.yaml:84` (row 10), its two golden files,
  `docs/30-team-workflow.md` (lines 750, 1030 and 1036),
  `docs/40-orchestrator.md:400`, lead-trial line 27 and this plan.
  `.claude/rules/quality.md:114` says "Repeat until a new reviewer finds no P0
  and no P1 finding". The new rule asks the user at the limit, and this rule
  file is not in the scope of the task.

Probes ran on a copy of the branch, outside the worktree.

- **A crude role check.** The core developer, reviewer and adversarial reviewer
  need a core lead, each found by the first sentence of its prompt, and the
  needs of the headers of each library are merged in. `go test ./...` then
  fails only in `internal/resolve`: `TestLiteralBracesKept`,
  `TestOwnAddDirsReplaceWorkRoot`, `TestPromptLayers` (4 rows),
  `TestTeamRootBadChar` (7 rows) and `TestTeamWorkRootInRoot` (3 rows). Each
  builds a developer with no lead, or removes or replaces the prompt of the
  lead. A first form of the check, which listed the folder with a glob, also
  failed `TestBuildRootBadChar`, whose project root holds `[`.
- **The new folder.** With `protocols` in `go:embed` and the two core files,
  `go test ./...` fails only in `TestCoreLibraryIsGeneral` (20 `.md` files, not
  18). `markdownlint-cli2` refuses the two files with MD041 (no title) and MD024
  (a title and a heading with the same text).

Teams that stop building in code that the probes did not run:
`internal/integration/integration_test.go`, `buildTeam` (only a reviewer, with
`-tags live`).

### 7.2 Places that change in the code round

| Place | Change |
|---|---|
| `library/embed.go` | `protocols` in the `go:embed` line and in the doc comment |
| `internal/library/library.go` | `SplitInclude` |
| `internal/schema/schemas/protocol.json`, `schema.go`, `schema_test.go` | The kind `protocol`, with `limits` |
| `internal/resolve/vars.go` | The form `{{limit.<name>}}` of a section |
| `internal/taskfile/parse.go` and its test | `Headings` |
| `internal/resolve/include.go`, new `protocol.go`, `persona.go`, `team.go` | The format, the include, the merge, the limits, the file names, the roles and the check |
| `internal/claude`, `internal/session`, `cmd/agent-team` | `protocol_roles` |
| `library/protocols/brief-report.md`, `review-round.md` | New |
| `library/fragments/work-folder.md`, `git-workflow.md`, `definition-of-done.md`, `design-quality.md`, new `mutants.md` and `no-worktree-change.md` | Sections 8 and 9 |
| `library/personas/lead.yaml`, `developer.yaml`, `reviewer.yaml`, `adversarial-reviewer.yaml` | Sections 8 and 9 |
| `.agent-team/personas/lead-trial.yaml`, `.agent-team/agent-team.lock` | Section 10, rule 4 included; the lock step of each commit that changes `library/` |
| `.markdownlint-cli2.yaml` | Ignore `library/protocols/**`. The test fixtures are written in temporary folders, so no `testdata` ignore |
| `internal/resolve` tests | `reviewrules_test.go`; `persona_test.go` (also `TestPromptLayers` and `TestLiteralBracesKept`); `taskfiletext_test.go` (`TestPromptTemplateNamesExist` also reads `protocols/*.md`); `generalcore_test.go` (the file counts); `taskfiletext_test.go` also `TestLeadRoutesVerdicts` (row 12); `fragmentorphans_test.go` (protocols, and a path with `#`); `team_test.go`; `helpers_test.go` |
| `internal/integration/integration_test.go` | `buildTeam` drops the prompt of the prober with `prompt_mode: replace`, so the prober has no role. The owner runs the live test |
| Golden trees of `internal/session` | New prompts, `protocol_roles` and sources |
| `CLAUDE.md` | The package map: `internal/resolve`, `library`, `internal/schema` and `internal/taskfile` name section 7.9 |
| `README.md` | A part "Protocols", with the include of a project reviewer (O18), and `protocols/` in "Project layout" |
| Docs | `docs/20` (status line, 7.3), `docs/30` (line 247, sections 5.1, 6 and 7, and the review loop at lines 750, 1030-1036 and 1057), `docs/35` (section 8: step 2 of the lead, and a link to 7.9), `docs/40-orchestrator.md` item 8 and line 400 (the round limits are the `limits` of `review-round`), `docs/45` (line 163), `docs/80-development/10-static-analysis.md` (orphan check and the phrase test), `docs/80-development/50-process-feedback.md` (status line, lines 413 and 677) |
| ADRs | 0039 Accepted; status lines and index rows of 0004, 0005, 0018, 0036 and 0037; a dated note in ADR 0012 |
| `.claude/rules/quality.md` | Section 5: in a team run the round limits of `review-round` hold, and at the limit the lead takes the open findings to the owner (O26) |
| Backlog | Row 86 closes, with the note that the hand-off and the messages stay in Go code (O8), row 143 closes, row 68 and row 142 are narrowed, row 125 names the new place |

The lead writes each other backlog row.

`process-steward` gets the role `member` of `brief-report` from `base`, and no
other. `adversarial-reviewer` gets `member` and `adversarial-reviewer` of
`brief-report`, and no role of `review-round`.

## 8. The rules of the two contracts

The line numbers are of the start tip. `brief-report` is short for
`library/protocols/brief-report.md`, and `review-round` for
`library/protocols/review-round.md`. The column "Read by" names the members
whose prompt has the rule, at the start tip and after the move: L the lead, D
the developer, R the reviewer and A the adversarial reviewer. The
`process-steward` of this repository reads each row that says "all", so it
also loses rows 6, 14 and 16. It lands nothing, and its persona states its own
commit rule.

| # | Rule | Today | Goes to | Stays in the old place | Read by |
|---|---|---|---|---|---|
| 1 | Read the first brief and each round file; the newest wins; a round against an owner decision is an open question | `fragments/work-folder.md:31-37` | `brief-report`, `member` | The include of the section, in place of lines 25-49 | all, then all |
| 2 | Work only in the task folder and the worktrees of the brief | `work-folder.md:38` | `brief-report`, `member` | nothing | all, then all |
| 3 | Write `report-`, `review-` or `verdict-<n>-<member>.md` from its template | `work-folder.md:39-43` | `brief-report`, `member` | nothing | all, then all |
| 4 | Each round of an output file is a new section; an earlier one does not change | `work-folder.md:44-46` | `brief-report`, `member` | nothing | all, then all |
| 5 | The developer writes the code that the lead gives it | `personas/developer.yaml:24` | `brief-report`, `developer` | The include | D, then D |
| 6 | A developer commits on `task/<task id>`; its brief says so | `fragments/git-workflow.md:109-110` | `brief-report`, `developer`. "A member on the `developer` persona commits its work" becomes "You commit your work" | "A member that is not on the `developer` persona commits only when its brief says so. A member other than the lead must never push." (`:110-112`) | all, then D |
| 7 | Write the first brief and each round file from its template, with `ROUND` and the builds-on field | `personas/lead.yaml:45-62` | `brief-report`, `lead`. "a member on the `developer` persona" becomes "a member that changes files" | Step 1 keeps the task folder, `task-brief.md`, `status.md` and `log.md`, and names the heading "Briefs and reports" | L, then L |
| 8 | Run `task check` on a brief, then hand it over with its path and start tip | `lead.yaml:63-76` | `brief-report`, `lead` | Step 2 names the heading | L, then L |
| 9 | Run `task check` on each output file; a bad file or a report that does not meet its brief gets a new round file; copy the rulings | `lead.yaml:77-83` | `brief-report`, `lead` | Step 3 names the two headings | L, then L |
| 10 | A review with an open P0 or P1 gets a new round file; a defect with no rank counts as P1 | `lead.yaml:83-86` | `review-round`, `lead`. "(step 1)" becomes "(see "Briefs and reports")", and "Do this until no review has an open P0 or P1 finding" gets "or the limit of row 30 stops it" | nothing | L, then L |
| 11 | The next step for `done`, `blocked`, `needs-decision` and `failed` | `lead.yaml:86-98` | `brief-report`, `lead` | nothing | L, then L |
| 12 | The next step for `approve`, `approve-with-nits` and `changes-requested` | `lead.yaml:99-103` | `review-round`, `lead`. "step 4" becomes "the landing check", "for the developer" becomes "for the author of the change", and "ask for a new review round" gets "unless the limit of row 30 stops it: then take the open findings to the user" | nothing | L, then L |
| 13 | The next step for `merge` and `no merge` | `lead.yaml:104-107` | stays | `lead.yaml`, step 3 (G4) | L, then L |
| 14 | The landing check, in each repository of the task: a review of the whole branch names the commit, no open P0 or P1, a partial review does not count | `lead.yaml:109-114` and `git-workflow.md:115-120` (two copies) | `review-round`, `lead`. The check keeps "In each repository of the task", the words that led the steps of "Push and merge": "do the landing check in each repository of the task: in the main checkout of that repository". It keeps "give a reviewer a new brief" of its step 1 too | Step 4 keeps the report, the push and no merge. "Push and merge" loses its step 1, and its first line says "only after the landing check of the review round" | all, then L |
| 15 | Before landing, give the user each open P2 finding and each owner question | `lead.yaml:114-117` | `review-round`, `lead` | nothing | L, then L |
| 16 | The review file holds the findings, the verdict, the full commit id and the scope, for each round | `git-workflow.md:134-139` | `review-round`, `reviewer` (O18) | "Review" keeps the `git diff` command and "The reviewer does not commit" (`:132-134`, `:139-140`) | all, then R |
| 17 | Write the findings in `review-<member>.md` | `personas/reviewer.yaml:23` | `review-round`, `reviewer` | The include; "Do not change the files in a worktree." goes to `fragments/no-worktree-change.md`, which the persona includes | R, then R |
| 18 | The brief of a verdict names the worktree, the commits, the design, the owner decisions and `<n>`; write "not given" | `personas/adversarial-reviewer.yaml:30-34` | `brief-report`, `adversarial-reviewer` | "Work in this order:" and the method | A, then A |
| 19 | Write `verdict-<n>-<member>.md` and the probes; write each field of the template | `adversarial-reviewer.yaml:93-96` and `:98` | `brief-report`, `adversarial-reviewer` | The include; the two sentences of row 29 | A, then A |
| 20 | The ranks, the follow-up task of a P2, and a conflict with an owner decision as a question | `fragments/review-rubric.md:4-15`, `:37-39` | stays | The rubric, which both reviewers include | R and A, then R and A |
| 21 | Write each task file from the template of its kind, keep each field line in order, and fence quoted output | `work-folder.md:25-29` | `brief-report`, `member` | nothing | all, then all |
| 22 | The lead writes the briefs, `task-brief.md`, `status.md` and `log.md`, and has no brief | `work-folder.md:48-49` | `brief-report`, `member` | nothing | all, then all |
| 23 | A brief that tells a member to commit is the request of the user to commit there, and no request to push | `git-workflow.md:11-14` | stays | The iron git rules | all, then all |
| 24 | The lead writes the path of each worktree in the brief | `git-workflow.md:30` | stays | The worktree steps of the lead | all, then all |
| 25 | A member works only in the worktrees of its brief | `git-workflow.md:37-38`, and row 2 (two copies) | `brief-report`, `member`, the copy of row 2 | "Members other than the lead do not write in the main checkout of a repository." | all, then all |
| 26 | Quote the output of the checks in the report; a brief sets no commit trailers | `git-workflow.md:94-97` | stays | "Commits" | all, then all |
| 27 | What the report of a developer holds, and a reading with two meanings is an open question | `fragments/definition-of-done.md:3-13` | stays | The definition of done | D, then D |
| 28 | The output file names the script that made a change | `personas/claude.yaml:54-55` | stays | "File writes" | all, then all |
| 29 | The adversarial reviewer changes no file of a worktree and does not commit | `adversarial-reviewer.yaml:96` | "Do not change ..." to `fragments/no-worktree-change.md` | "Do not commit." and the include of the fragment | A, then A |
| 30 | **New (O20 to O25).** The limit of the review rounds, with the text below | none; the trial rule is `.agent-team/personas/lead-trial.yaml:25-27` | `review-round`, `lead` | Rule 4 of `lead-trial.yaml` becomes a pointer (section 10) | none, then L |

The text of row 30:

> Count the review rounds of each reviewer in a task. Each round of a review
> file is one round, also a scoped one. A round is a round for the plan when
> what it reviews is only the plan and the design, such as design pages and
> design records (for example ADRs). Each other round is a round for the code.
> When a reviewer has {{limit.plan_rounds}} rounds for the plan, or
> {{limit.code_rounds}} rounds for the code, and a P0 or P1 finding of the task
> is still open, also one of another reviewer, do not start another round of
> that reviewer: take the open findings to the user. Go on only when the user
> allows more.

The 11 pairs of `TestReviewRulePairs`
(`internal/resolve/reviewrules_test.go:146-214`):

| Pair | The side of the lead is in | The other side is in |
|---|---|---|
| open P0 or P1 finding | `review-round`, `lead` (row 14) | the rubric (row 20) |
| open P2 finding | `review-round`, `lead` (row 15) | the rubric (row 20) |
| commit of a review | `review-round`, `lead` (row 14) | `review-round`, `reviewer` (row 16) |
| review file | `review-round`, `lead` (row 10) | `review-round`, `reviewer` (row 17) |
| owner question | `review-round`, `lead` (row 15) | the rubric (row 20) |
| brief of a review | `review-round`, `lead` (row 14) | `brief-report`, `member` (row 1) |
| brief of a fix | `brief-report`, `lead` (row 9) | `brief-report`, `member` (row 1) |
| round file of a brief | `brief-report`, `lead` (row 7) | `brief-report`, `member` (row 1) |
| round that contradicts an owner decision | `brief-report`, `lead` (row 7) | `brief-report`, `member` (row 1) |
| round file of a review | `brief-report`, `lead` (row 7) | `brief-report`, `member` (row 1) |
| commit of a developer | `brief-report`, `lead` (row 7) | `brief-report`, `developer` (row 6) |

**The proof that no rule is lost.** `TestContractRules` is written first, with
one or more sentences for each row and the members that have each sentence at
the start tip. It passes on the old code for rows 1 to 29, which shows that the
table is right. Then the member sets of rows 6, 14 and 16 change to the new
ones, and row 30 is added, and the test fails. The move makes it pass. A sentence that the move loses fails the
test. Each sentence of the two protocols is in a row in full, so a cut of a
sentence or of a condition of one fails the test too.
`TestContractRulesCoverProtocols` fails for a part of a role section that no
row holds. A row of the test also checks the exception of row 12. A sentence that
the plan rewords (rows 6, 7, 9, 10, 12, 14 and 25) is in the report with its
old and new text.

**No protocol section names a persona or a step of one,** because a persona of
a project can take a role with another name and without the steps of the core
persona (C8). The persona `lead` keeps its steps, and they name the headings of
its two sections. A section can name a kind of member, such as the adversarial
reviewer, where the rule holds only when the team has one.

**What replaces the proof of the pair test.** The pair test showed that each
side of a pair is in a prompt of the core default team. After the move, the
build shows that each role that a role needs has a member, and
`TestContractRules` shows that the text of each side is in that prompt.

## 9. The shared phrases and the test

### 9.1 The test

`TestSharedPhrases` reads the embedded core.

- **Texts.** Each file `fragments/**/*.md`, each role section of each
  `protocols/*.md`, and the `prompt` value of each `personas/*.yaml`. The
  header, the title and the heading lines of a protocol, and the tool lists and
  other keys of a persona, are not read (O9).
- **Includes.** A text is read as written, not expanded. An include ends the
  run of words where it stands, so no phrase crosses it. The included file is
  a text of its own.
- **Words.** A word is a run of letters and digits, in lower case. Each other
  character ends a word, so case, punctuation, quotes, list markers, table
  cells and line ends (CRLF too) make no difference, and `brief-<member>.md`
  is three words. The number of a list item (`<n>.` or `<n>)` at the start of
  a line) and a footnote mark (`[^<id>]`) are not words.
- **Phrase.** A run of 8 or more words that two texts share, taken as long as it
  goes. Two places of one text are not compared.
- **Allow list.** An entry has the phrase, the two texts and a reason. The test
  fails for a shared phrase with no entry, for an entry that matches nothing and
  for an entry with no reason. A phrase that grows no longer matches its entry.
- **Counts.** The test checks the number of texts and of pairs that it compared
  against a fixed number.

`TestSharedPhrasesScan` runs the scan on small texts: 7 and 8 words, case,
digits, punctuation, code marks, quotes, a slash, a lone hyphen, a dash, `&`, CRLF,
list numbers, a footnote mark, table cells, an include in a phrase, a repeat in
one text, a persona whose other keys hold a phrase of its prompt, and each
problem of the allow list.

### 9.2 The phrases at the start tip

Found by this script, run with `python3 -I` at the root of the repository at the
start tip. It ends a word at blanks only, and not at each character that is not
a letter or a digit as section 9.1 does. It ends with `15 texts, 7 phrases`.

```python
import pathlib, re

include = re.compile(r'\{\{\s*include\b[^}]*\}\}')
marker = re.compile(r'^\s*(?:[-*+]\s+|\d+\.\s+|#+\s+)')
texts = {}
for p in sorted(pathlib.Path('library').glob('fragments/*.md')):
    texts[p.name] = p.read_text()
for p in sorted(pathlib.Path('library').glob('personas/*.yaml')):
    body = []
    for line in p.read_text().partition('\nprompt: |\n')[2].splitlines():
        if line and not line.startswith('  '):
            break
        body.append(line[2:])
    texts[p.name] = '\n'.join(body)

runs = {}
for name, text in texts.items():
    text = '\n'.join(marker.sub('', line) for line in text.splitlines())
    runs[name] = []
    for part in include.split(text):
        words = [w.strip('`*_"\'.,:;!?()[]{}|<>').lower() for w in part.split()]
        runs[name].append([w for w in words if w])

found = 0
names = sorted(runs)
for i, a in enumerate(names):
    for b in names[i + 1:]:
        for x in runs[a]:
            for y in runs[b]:
                for s in range(len(x)):
                    for t in range(len(y)):
                        if s and t and x[s - 1] == y[t - 1]:
                            continue
                        n = 0
                        while s + n < len(x) and t + n < len(y) and x[s + n] == y[t + n]:
                            n += 1
                        if n >= 8:
                            found += 1
                            print(a, b, n, ' '.join(x[s:s + n]))
print(len(texts), 'texts,', found, 'phrases')
```

| Phrase | Places | End |
|---|---|---|
| "stop a process that you did not start" (8) | `fragments/codegraph.md:28`, `fragments/git-workflow.md:164` | Allow (O10): two steps, the copy of an index and the removal of a worktree. Each needs the rule where it is read |
| "change the code under test in a way that the test must catch ..." (22) | `fragments/definition-of-done.md:14-15`, `personas/adversarial-reviewer.yaml:58-59` | Cut: a fragment `mutants.md` that both include |
| "a second way to do what the package already does" (10) | `fragments/design-quality.md:17`, `fragments/review-rubric.md:24` | Allow (O10): the rubric names the violations of the standard that it ranks P1. To cut it changes the ranks |
| "a review whose scope is the whole task branch" (9) | `fragments/git-workflow.md:115-116`, `personas/lead.yaml:110-111` | Cut: row 14 of section 8 |
| "as reviewed and no review may have an open p0 or p1 finding ..." (28) | `git-workflow.md:117-119`, `lead.yaml:111-113` | Cut: row 14 |
| "if no review of the whole task branch names it" (10) | `git-workflow.md:119-120`, `lead.yaml:113-114` | Cut: row 14 |
| "do not change the files in a worktree" (8) | `personas/adversarial-reviewer.yaml:96`, `personas/reviewer.yaml:23` | Cut: a fragment `no-worktree-change.md` that both include |

The task templates share phrases with the `adversarial-reviewer` prompt and with
`git-workflow.md`. They are not in the scope of O4.

## 10. The trial rules of the lead

`.agent-team/personas/lead-trial.yaml` names core steps by number. The steps of
the core lead keep their numbers 1 to 5. The same commit that moves a rule
changes these places:

| Line | Today | After |
|---|---|---|
| 9 | "they win over step 3 and step 4 above" | "they win over steps 3 and 4 above, and over "Briefs and reports" and "Review round"" |
| 25-27 | "4. Review rounds: at most 3 rounds for each reviewer member, unless the user allows more. Then take the open findings to the user." | "4. Review rounds: their limit is in "Review round" above." |
| 30 | "(step 1 above)" | "(see "Briefs and reports")" |
| 51 | "that step 4 above and step 1 of "Push and merge" require" | "that the landing check of "Review round" requires" |
| 172-173 | the same words | the same change |
| 267-268 | "This replaces step 3 of "Push and merge"" | "This replaces step 2 of "Push and merge"" |

The two protocol sections of the lead have the headings "Briefs and reports" and
"Review round".

## 11. Steps of the code round

The code work has two parts. Part 1 is the mechanism, steps 0 to 5. Part 2 is
the move of the rules, the new rule, the docs and the ADRs, steps 6 to 9. Each
part gets its own review on the same branch, and the task lands one time, after
part 2.

Each step is one commit that passes `make check`. Each commit that changes
`library/` also runs `agent-team lock`, `agent-team validate` and the
["General core" check](../../../.agent-team/fragments/general-core-check.md)
on the text that it adds. Steps 1 to 3 change behavior of section 7.9, so each
one also updates the status line of `docs/20-config-generator.md`. The file
counts are estimates, without golden files.

| Step | Content | Test that fails first | Files |
|---|---|---|---|
| 0 | Save the merged prompt of each member of this repository's team with `agent-team explain --member <member>`, outside the repository | none (no change) | 0 |
| 1 | The protocol file and the include of a role: the schema with `limits`, `taskfile.Headings`, the header, the sections, `SplitInclude` | `TestValidateProtocol`, `TestHeadings`, `TestProtocolFile`, `TestIncludeRole`, `TestIncludeRoleRepeat` | 13 |
| 2 | The merge with the limits, `{{limit.<name>}}`, the file names, the roles of members, the team check and the sources | `TestProtocolMerge`, `TestProtocolLimits`, `TestLimitVariables`, `TestProtocolNames`, `TestMemberRoles`, `TestRoleNeeds`, `TestProtocolSources`, `TestRoleNeedFailsCommands` | 11 |
| 3 | `protocol_roles` | `TestExplainProtocolRoles`, the golden tests | 7 |
| 4 | The phrase test, with an entry for each of the 7 phrases, the orphan check for roles, and `docs/80-development/10-static-analysis.md` | `TestSharedPhrases` with an empty allow list; a new row of `TestUnusedFragments` | 3 |
| 5 | The fragments `mutants.md` and `no-worktree-change.md`; the file counts of `TestCoreLibraryIsGeneral` | `TestSharedPhrases` without the 2 entries | 9 |
| 6 | `brief-report`, `embed.go`, the lint ignores, rows 1-9, 11, 18, 19, 21, 22, 25 and 29, section 10, the tests of section 7.1, `TestPromptTemplateNamesExist`, the file count, the docs of these rules | `TestContractRules` (the new member sets), `TestCoreProtocols`, `TestCoreTeamNeeds` (developer) | 22 |
| 7 | `review-round` with its limits, rows 10, 12, 14-17 and 30, `TestReviewRulePairs` removed, `TestLeadRoutesVerdicts`, `buildTeam`, section 10, the file count, the docs of these rules | `TestContractRules` (row 30 first), `TestCoreProtocols` (the limits), `TestCoreTeamNeeds`, `TestSharedPhrases` without the 3 landing entries | 14 |
| 8 | The design quality sentence, the README, `CLAUDE.md`, `.claude/rules/quality.md` (O26), the ADRs, the progress lines and backlog rows | `TestContractRules` (the sentence) | 14 |
| 9 | Save the merged prompts again, put the difference for each member in the report, then `/simplify` and `make check` | none | 0 |

Part 1 is about 40 files, and part 2 about 45, with some files in both and the
golden trees apart. Each part fits one developer context, one step at a time.

## 12. Questions for the owner

None. The owner answered the last one with O25.
