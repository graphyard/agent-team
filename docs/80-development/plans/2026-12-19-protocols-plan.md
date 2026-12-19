# Plan: protocols between members

Date: 2026-12-19. Branch: `task/2026-12-19-protocols`. Start tip:
`bd5e09807bbf85b877a7d1c955ed31fd272ddad6`. Round 1 of the task is this plan,
the design and ADR 0039, with no code. A reviewer checks them, and the owner
answers the questions of section 12, before the code round.

## 1. Goal

Make each contract between members one protocol file with a section for each
role. The build fails when a role that needs the other side has no member for
it. Move the contract of the review round and the contract of the brief and the
report into protocols of the core, and add a test that fails on a long phrase
that two core texts share.

Design: [configuration generator, section 7.9](../../20-config-generator.md#79-protocols),
and sections 7.1, 7.2, 7.3, 7.4, 8 and 9.4. Process:
[process feedback, section 8.2](../50-process-feedback.md#82-backports), item 10.
ADR: [ADR 0039](../../90-decisions/0039-protocols-between-members.md)
(Proposed).

The design rules that the change touches:

| Rule | Design page | ADR |
|---|---|---|
| The forms of an include path | [generator, section 8](../../20-config-generator.md#8-merge-rules) | [0004](../../90-decisions/0004-inline-prompts.md) |
| One layer reaches a fragment at most one time | the same | [0005](../../90-decisions/0005-inline-prompt-follow-ups.md) |
| The home of each review rule, and the pair test | [team workflow](../../30-team-workflow.md) | [0018](../../90-decisions/0018-review-rules-in-core.md) |
| The home of the rule for the rounds of an output file | [team workflow, section 5.1](../../30-team-workflow.md#51-the-task-file-templates) | [0037](../../90-decisions/0037-task-file-templates.md) |
| The core names no text of one project | [generator, section 7.8](../../20-config-generator.md#78-general-core) | [0019](../../90-decisions/0019-general-core.md) |
| The section Hand-offs does not change | [member messages](../../35-member-messages.md) | [0014](../../90-decisions/0014-member-messages.md) |

## 2. Where each condition and decision goes

| Source | Content | Criteria |
|---|---|---|
| T1 | A role that needs the other side and has none fails the build; one that does not need it builds | C1, C5, C6, C10 |
| T2 | The include of a role section is the one declaration | C2, C3, C4, C7, C8, C16 |
| T3 | The two contracts are protocols of the core; `TestReviewRulePairs` is gone | C8, C9, C11, C12, C17 |
| T4 | A test for a shared phrase of 8 words, with an allow list; each copy that can go is cut | C13, C14 |
| T5 | The documentation that the backlog row lists | C15, and the design quality sentence in C9 |
| O1 | Each role says its need | C1, C5, C10 |
| O2 | The include is the declaration | C2, C3 |
| O3 | Review round and brief with report | C8, C9, C11 |
| O4 | The phrase test reads fragments, protocols and personas | C13, C14 |

T6 (the work lands only when the user asks) is a rule of the lead and has no
criterion.

## 3. Acceptance criteria

Each test is in `internal/resolve` unless the row says otherwise.

| ID | Criterion | Test |
|---|---|---|
| C1 | The file format of section 7.9 of the design: each of the 5 problems gives its `*ProtocolError` with its exact text | `TestProtocolFile` (new `protocol_test.go`) |
| C2 | An include of a role gets the text of that section only, with its includes and variables expanded; each of the 3 include errors has its exact text; a missing file gives the error of each include | `TestIncludeRole` (`protocol_test.go`) |
| C3 | A member has the roles of the sections in its merged prompt: at any include depth, from each persona layer, patch, `with:` and session file; `prompt_mode: replace` and `prompt: null` drop lower roles; `prompt: ""` keeps them | `TestMemberRoles` |
| C4 | One layer: one role one time (the repeat error names `<file>#<role>`), two roles of one file allowed, a section that includes its own file is a cycle; two layers may include one role | `TestIncludeRoleRepeat` |
| C5 | The team check of section 7.9: unmet need, the member itself counts, a member removed by `null` does not, `messages: null`, a team with one member, a project protocol of the same name, the first error by member, protocol and role | `TestRoleNeeds` |
| C6 | `validate`, `build`, `explain` and `update` fail on an unmet need | `TestRoleNeedFailsCommands` (`cmd/agent-team`) |
| C7 | `explain` and `manifest.json` show `protocol_roles`, an empty list for a member with no role | `TestExplainProtocolRoles` (`cmd/agent-team`), the golden trees of `internal/session` |
| C8 | The core has the 6 roles of the table of section 7.9, with those needs, each included from that place, and the embedded core holds `protocols/` | `TestCoreProtocols` |
| C9 | Each rule of section 8 of this plan is in the prompt of each member that the table names, one time, and in no other | `TestContractRules` |
| C10 | The core default team builds, also with `reviewer: null`; with `lead: null`, and as a team with only a reviewer, it fails | `TestCoreTeamNeeds` |
| C11 | `TestReviewRulePairs` is removed, and the 11 pairs are rows of `TestContractRules` | `TestContractRules` |
| C12 | The landing check has one home, the `lead` section of `review-round` | `TestContractRules`, `TestSharedPhrases` |
| C13 | The phrase test of section 9: splitting rules, allow entry with a reason, an entry that matches nothing fails | `TestSharedPhrases`, `TestSharedPhrasesScan` (new `phrases_test.go`) |
| C14 | Each phrase of section 9 is cut or has its allow entry | `TestSharedPhrases` |
| C15 | The pages of section 7.2 agree with the code; ADR 0039 is Accepted and the older ADRs are marked | `TestDocsConsistency` (`internal/tools`), review |
| C16 | The orphan check fails for a role section of a protocol that no prompt includes | `TestUnusedFragments`, `TestFragmentsAreIncluded` |
| C17 | Each name of a core step or section in `lead-trial.yaml` exists in the merged lead prompt | `TestTrialRulesFollowTemplates`, with new rows |

The design quality sentence "A contract between members has one home, its
protocol." goes into `library/fragments/design-quality.md`. A row of
`TestContractRules` checks that the developer and both reviewers have it.

## 4. Rulings

Each one is a choice of the plan that the owner did not decide. The questions of
section 12 are apart.

| Ruling | Why | Cost if wrong |
|---|---|---|
| The need is in the heading, `## <role> (needs <role>)`, and names one role | One home for the list of roles; each need of today is one role | A protocol that needs two roles takes a format change |
| A role counts from any include depth, a fragment too | It is the rule of each include, and `work-folder.md` can then include the member section where its text is today, so the prompt keeps its order | A role is declared by a file that the persona does not show |
| A role `member` of `brief-report`, with no need, holds the text that each member reads | A persona of a project that extends `claude` (here `process-steward`) keeps it, and no member gets a new or a smaller rule | The lead has a role that is named for the other members |
| A protocol is what the include path names as `protocols/<name>.md`, as written | The same rule for the build and the orphan check | A symbolic link from `fragments/` to a protocol includes the whole file with no role |
| The library schema number does not change | An older agent-team fails on a `#` include with `not found`, and no release exists | A later release needs a clearer message |
| The method of each reviewer stays in its persona: `reviewer.yaml:22` and `adversarial-reviewer.yaml:24-28` and `:36-91` | It says how one member works, and the lead needs none of it | The `review-round` file does not show how a review is done |
| The review rubric stays a fragment | Both reviewers include it, and it is the writer side of the ranks | The `review-round` file does not show the whole contract |
| The rules of the lead for `merge` and `no merge` stay in the persona `lead` | The verdict gate is G4 | G4 moves them |
| The sentences on the review file move from "Review" of `git-workflow.md` to the `reviewer` section, so the lead, the developer and the adversarial reviewer no longer read them | None of them writes a review file. The adversarial reviewer's `COMMIT` and `REVIEW SCOPE` fields are in the `verdict` template, and `task check` reads them | A persona of a project that reviews but does not extend `core:personas/reviewer` loses them |
| ADR 0039 is Proposed, and the older ADRs are marked when it is Accepted | The templates task did so (commit `586b267`) | An old ADR shows no mark for one round |

## 5. Corner cases

Each has a row in `TestProtocolFile`, `TestIncludeRole` or `TestRoleNeeds`.

- A title only, and a file with no role section: the include fails with "has no
  role".
- `##` in a fenced block, a `###` heading and a level-1 heading line in a
  section: text.
- `##reviewer` with no blank: not a heading line, so it is text, and an include
  of `#reviewer` fails.
- A fenced block that does not close: the headings after it are text.
- CR before each line end, a byte order mark, and blanks at the end of a heading.
- `## lead (needs lead)`, `## lead (needs )`, `## Lead` and `## a role`.
- `{{include "protocols/x.md#"}}` and `{{include "protocols/x.md#a#b"}}`.
- A symbolic link in `protocols/` to a file of the library, and one that leaves
  the library (the existing outside error).
- A protocol path that is a folder.
- A session file with a qualified path, and with a bare path (not a protocol).
- A project protocol with the name of a core one.
- A team with two members on one role, and two reviewers.
- A lead with another member name: the role counts, the name does not.

## 6. New exported identifiers

All are in `internal/resolve` unless said.

| Identifier | Nil and zero |
|---|---|
| `ErrProtocol`, `ProtocolError{Kind, File, Line, Role, Needs}`, `ProtocolErrorKind` | A nil receiver gives the text of the sentinel; the zero kind is invalid |
| `ErrIncludeRole`, `IncludeRoleError{Kind, File, Path, Role}`, `IncludeRoleKind` | The same |
| `ErrRoleNeed`, `RoleNeedError{Member, Protocol, Role, Needs}` | The same |
| `Member.ProtocolRoles []string` | Nil when the member has no role, as `ToolSources` |
| `claude.Effective.ProtocolRoles []string` (`protocol_roles`) | An empty list, not null |
| `library.SplitInclude(spec) (path, role string, found bool)` | An empty spec gives `"", "", false` |

## 7. Dependents

### 7.1 Searches

Run at the start tip.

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
  `library/fragments/git-workflow.md:103`, `library/personas/lead.yaml:118`.
- Statements about a step of the core lead, with this command:

  ```sh
  git grep -n -I -i -E "(core )?lead('s)? step [0-9]|step [0-9] of (the )?(core )?lead|step [0-9] of \`?lead|lead\.yaml|reviewer\.yaml|developer\.yaml" origin/main -- docs/*.md docs/80-development/*.md .agent-team/personas .agent-team/fragments .claude README.md CLAUDE.md
  ```

  The hits that the move makes stale: `docs/30-team-workflow.md:247-248`,
  `docs/35-member-messages.md:496` (step 2 of the lead),
  `docs/80-development/50-process-feedback.md:413` (the form of a round file)
  and backlog rows 125 and 143.
- Teams that stop building with the needs of section 7.9:
  `internal/integration/integration_test.go`, `buildTeam` (only a reviewer);
  `internal/resolve/team_test.go:567` and `:665` (only a developer);
  `internal/resolve/persona_test.go:484` (a persona that extends
  `core:personas/developer`, alone).

### 7.2 Places that change in the code round

| Place | Change |
|---|---|
| `library/embed.go` | `protocols` in the `go:embed` line and in the doc comment |
| `internal/library/library.go` | `SplitInclude` |
| `internal/resolve/include.go`, new `protocol.go`, `persona.go`, `team.go` | The format, the include, the roles and the check |
| `internal/claude`, `cmd/agent-team` | `protocol_roles` |
| `library/protocols/brief-report.md`, `review-round.md` | New |
| `library/fragments/work-folder.md`, `git-workflow.md`, `definition-of-done.md`, `design-quality.md`, new `mutants.md` and `no-worktree-change.md` | Sections 8 and 9 |
| `library/personas/lead.yaml`, `developer.yaml`, `reviewer.yaml`, `adversarial-reviewer.yaml` | Sections 8 and 9 |
| `.agent-team/personas/lead-trial.yaml`, `.agent-team/agent-team.lock` | Section 10; the lock step of each commit that changes `library/` |
| `internal/resolve` tests | `reviewrules_test.go`, `persona_test.go`, `taskfiletext_test.go` (the file count of `TestPromptTemplateNamesExist`), `generalcore_test.go` (the file counts), `fragmentorphans_test.go` (protocols, and a path with `#`), `team_test.go`, `helpers_test.go` |
| `internal/integration/integration_test.go` | `buildTeam` drops the prompt of the prober with `prompt_mode: replace`, so the prober has no role. The owner runs the live test |
| Golden trees of `internal/session` | New prompts and `protocol_roles` |
| Docs | `docs/20` (status line, 7.3), `docs/30` (line 247 and sections 5.1, 6, 7), `docs/35` (section 8: step 2 of the lead, and a link to 7.9), `docs/40-orchestrator.md` item 8, `docs/45` (line 163), `docs/80-development/10-static-analysis.md` (orphan check and the phrase test), `docs/80-development/50-process-feedback.md` (status line, lines 413 and 677), `README.md` (a part "Protocols"), ADR status lines and the index |
| Backlog | Row 86 closes, row 143 closes, row 68 and row 142 are narrowed, row 125 names the new place |

The lead writes each other backlog row.

`process-steward` gets the role `member` of `brief-report` from `base`, and no
other. `adversarial-reviewer` gets `member` and `adversarial-reviewer` of
`brief-report`, and no role of `review-round`.

## 8. The rules of the two contracts

The line numbers are of the start tip. `brief-report` is short for
`library/protocols/brief-report.md`, and `review-round` for
`library/protocols/review-round.md`. The column "Read by" names the members
whose prompt has the rule, at the start tip and after the move: L the lead, D
the developer, R the reviewer and A the adversarial reviewer.

| # | Rule | Today | Goes to | Stays in the old place | Read by |
|---|---|---|---|---|---|
| 1 | Read the first brief and each round file; the newest wins; a round against an owner decision is an open question | `fragments/work-folder.md:31-37` | `brief-report`, `member` | The include of the section, at the same place | all, then all |
| 2 | Work only in the task folder and the worktrees of the brief | `work-folder.md:38` | `brief-report`, `member` | nothing | all, then all |
| 3 | Write `report-`, `review-` or `verdict-<n>-<member>.md` from its template | `work-folder.md:39-43` | `brief-report`, `member` | nothing | all, then all |
| 4 | Each round of an output file is a new section; an earlier one does not change | `work-folder.md:44-46` | `brief-report`, `member` | nothing | all, then all |
| 5 | The developer writes the code that the lead gives it | `personas/developer.yaml:24` | `brief-report`, `developer` | The include | D, then D |
| 6 | A developer commits on `task/<task id>`; its brief says so | `fragments/git-workflow.md:109-110` | `brief-report`, `developer` | "A member that is not on the `developer` persona commits only when its brief says so. A member other than the lead must never push." (`:110-112`) | all, then D |
| 7 | Write the first brief and each round file from its template, with `ROUND` and the builds-on field | `personas/lead.yaml:45-62` | `brief-report`, `lead` | Step 1 keeps the task folder, `task-brief.md`, `status.md` and `log.md`, and names the section | L, then L |
| 8 | Run `task check` on a brief, then hand it over with its path and start tip | `lead.yaml:63-76` | `brief-report`, `lead` | Step 2 names the section | L, then L |
| 9 | Run `task check` on each output file; a bad file or a report that does not meet its brief gets a new round file; copy the rulings | `lead.yaml:77-83` | `brief-report`, `lead` | Step 3 names the two sections | L, then L |
| 10 | A review with an open P0 or P1 gets a new round file; a defect with no rank counts as P1 | `lead.yaml:83-86` | `review-round`, `lead` | nothing | L, then L |
| 11 | The next step for `done`, `blocked`, `needs-decision` and `failed` | `lead.yaml:86-98` | `brief-report`, `lead` | nothing | L, then L |
| 12 | The next step for `approve`, `approve-with-nits` and `changes-requested` | `lead.yaml:99-103` | `review-round`, `lead` | nothing | L, then L |
| 13 | The next step for `merge` and `no merge` | `lead.yaml:104-107` | stays | `lead.yaml`, step 3 (G4) | L, then L |
| 14 | The landing check: a review of the whole branch names the commit, no open P0 or P1, a partial review does not count | `lead.yaml:109-114` and `git-workflow.md:115-120` (two copies) | `review-round`, `lead` | Step 4 keeps the report, the push and no merge. "Push and merge" loses its step 1, and its first line says "only after the landing check of the review round" | all, then L |
| 15 | Before landing, give the user each open P2 finding and each owner question | `lead.yaml:114-117` | `review-round`, `lead` | nothing | L, then L |
| 16 | The review file holds the findings, the verdict, the full commit id and the scope, for each round | `git-workflow.md:134-139` | `review-round`, `reviewer` | "Review" keeps the `git diff` command and "The reviewer does not commit" (`:132-134`, `:139-140`) | all, then R |
| 17 | Write the findings in `review-<member>.md` | `personas/reviewer.yaml:23` | `review-round`, `reviewer` | The include; "Do not change the files in a worktree." goes to `fragments/no-worktree-change.md` | R, then R |
| 18 | The brief of a verdict names the worktree, the commits, the design, the owner decisions and `<n>`; write "not given" | `personas/adversarial-reviewer.yaml:30-34` | `brief-report`, `adversarial-reviewer` | "Work in this order:" and the method | A, then A |
| 19 | Write `verdict-<n>-<member>.md` and the probes; write each field of the template | `adversarial-reviewer.yaml:93-96` and `:98` | `brief-report`, `adversarial-reviewer` | The include | A, then A |
| 20 | The ranks, the follow-up task of a P2, and a conflict with an owner decision as a question | `fragments/review-rubric.md:4-15`, `:37-39` | stays | The rubric, which both reviewers include | R and A, then R and A |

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
the start tip. It passes on the old code, which shows that the table is right.
Then the member sets of rows 6, 14 and 16 change to the new ones, and the
test fails. The move makes it pass. A sentence that the move loses fails the
test. A sentence that the plan rewords (rows 6, 9, 10 and 14) is in the report
with its old and new text.

**What replaces the proof of the pair test.** The pair test showed that each
side of a pair is in a prompt of the core default team. After the move, the
build shows that each role that a role needs has a member, and
`TestContractRules` shows that the text of each side is in that prompt.

## 9. The shared phrases and the test

### 9.1 The test

`TestSharedPhrases` reads the embedded core.

- **Texts.** Each file `fragments/**/*.md`, each role section of each
  `protocols/*.md`, and the `prompt` value of each `personas/*.yaml`. Tool
  lists and other keys are data and are not read (question 5).
- **Includes.** A text is read as written, not expanded. An include ends the
  run of words where it stands, so no phrase crosses it. The included file is
  a text of its own.
- **Words.** A leading list marker (`-`, `*`, `+` or `<n>.`) and a heading mark
  are dropped from each line. A word is a run of characters that are not
  blanks, in lower case, without the punctuation and code marks at its start
  and end (`` ` * _ " ' . , : ; ! ? ( ) [ ] { } | < > ``). An empty word is
  dropped. So `brief-<member>.md` is one word, and case, punctuation and line
  ends (CRLF too) make no difference.
- **Phrase.** A run of 8 or more words that two texts share, taken as long as it
  goes. Two places of one text are not compared.
- **Allow list.** An entry has the phrase, the two texts and a reason. The test
  fails for a shared phrase with no entry, for an entry that matches nothing and
  for an entry with no reason. A phrase that grows no longer matches its entry.
- **Counts.** The test checks the number of texts and of pairs that it compared
  against a fixed number.

`TestSharedPhrasesScan` runs the scan on small texts: 7 and 8 words, case,
punctuation, code marks, CRLF, list numbers, an include in a phrase, a repeat in
one text, and each problem of the allow list.

### 9.2 The phrases at the start tip

Found by this script, run with `python3 -I` at the root of the repository at the
start tip. It applies the rules of section 9.1 and ends with
`15 texts, 7 phrases`.

```python
import pathlib, re

include = re.compile(r'\{\{\s*include\b[^}]*\}\}')
marker = re.compile(r'^\s*(?:[-*+]\s+|\d+\.\s+|#+\s+)')
texts = {}
for p in sorted(pathlib.Path('library').glob('fragments/*.md')):
    texts[p.name] = p.read_text()
for p in sorted(pathlib.Path('library').glob('personas/*.yaml')):
    body = p.read_text().partition('\nprompt: |\n')[2]
    texts[p.name] = '\n'.join(line[2:] for line in body.splitlines())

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
| "stop a process that you did not start" (8) | `fragments/codegraph.md:28`, `fragments/git-workflow.md:164` | Allow: two steps, the copy of an index and the removal of a worktree. Each needs the rule where it is read (question 6) |
| "change the code under test in a way that the test must catch ..." (22) | `fragments/definition-of-done.md:14-15`, `personas/adversarial-reviewer.yaml:58-59` | Cut: a fragment `mutants.md` that both include |
| "a second way to do what the package already does" (10) | `fragments/design-quality.md:17`, `fragments/review-rubric.md:24` | Allow: the rubric names the violations of the standard that it ranks P1. To cut it changes the ranks (question 6) |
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
| 30 | "(step 1 above)" | "(see "Briefs and reports")" |
| 51 | "that step 4 above and step 1 of "Push and merge" require" | "that the landing check of "Review round" requires" |
| 172-173 | the same words | the same change |
| 267-268 | "This replaces step 3 of "Push and merge"" | "This replaces step 2 of "Push and merge"" |

The two protocol sections of the lead have the headings "Briefs and reports" and
"Review round".

## 11. Steps of the code round

Each step is one commit that passes `make check`. Each commit that changes
`library/` also runs `agent-team lock`, `agent-team validate` and the
["General core" check](../../../.agent-team/fragments/general-core-check.md)
on the text that it adds. The file counts are estimates, without golden files.

| Step | Content | Test that fails first | Files |
|---|---|---|---|
| 0 | Save the merged prompt of each member of this repository's team with `agent-team explain --member <member>`, outside the repository | none (no change) | 0 |
| 1 | The protocol format and the include of a role | `TestProtocolFile`, `TestIncludeRole`, `TestIncludeRoleRepeat` | 6 |
| 2 | Roles on members and the team check | `TestMemberRoles`, `TestRoleNeeds`, `TestRoleNeedFailsCommands` | 6 |
| 3 | `protocol_roles` | `TestExplainProtocolRoles`, the golden tests | 5 |
| 4 | The phrase test, with an entry for each of the 7 phrases, and the orphan check for roles | `TestSharedPhrases` with an empty allow list; a new row of `TestUnusedFragments` | 3 |
| 5 | The fragments `mutants.md` and `no-worktree-change.md` | `TestSharedPhrases` without the 2 entries | 8 |
| 6 | `brief-report`, `embed.go`, rows 1-9, 11, 18 and 19, section 10, the docs of these rules | `TestContractRules` (the new member sets), `TestCoreProtocols` | 15 |
| 7 | `review-round`, rows 10, 12 and 14-17, `TestReviewRulePairs` removed, `buildTeam`, section 10, the docs of these rules | `TestContractRules`, `TestCoreTeamNeeds`, `TestSharedPhrases` without the 3 landing entries | 12 |
| 8 | The design quality sentence, the README part, ADR 0039 Accepted and the older ADRs, the progress lines and backlog rows | `TestContractRules` (the sentence) | 10 |
| 9 | Save the merged prompts again, put the difference for each member in the report, then `/simplify` and `make check` | none | 0 |

About 45 files and the golden trees. One developer context can hold it, so the
plan proposes one landing. If it does not fit, the split is after step 4: steps
1 to 4 change no prompt and can land alone.

## 12. Questions for the owner

1. **Do the developer and the adversarial reviewer need a lead?** O1 names the
   reviewer and the lead. (a) Both need a lead. A team with only a developer
   stops building, and two tests change. (b) Only the reviewer roles need one. A
   developer alone builds, and the build does not check its side of the brief.
   (c) The `member` role needs a lead too. Then each team with no lead whose
   personas extend `base` stops building, `process-steward` alone too.
   Recommended: (a).
2. **What identifies a protocol?** (a) Its name: a project can add to a side of
   a core contract with a file of the same name, but two unrelated libraries
   with one name share a contract. (b) Its file: no clash, but a project that
   changes one side copies the whole file and changes each persona that includes
   it. Recommended: (a).
3. **Can one member with both roles meet a need?** O1 says "on the other side".
   (a) Yes: a persona that includes both sides of a contract builds, also as a
   team of one. (b) No: another member must have the role. Then such a persona
   needs a second member, and the check has one more rule. No core persona has
   both sides of a need today. Recommended: (a).
4. **Do the hand-off and the messages stay in Go code?** The backlog row lists
   them among the contracts, and O3 moves two others. (a) Keep them in Go:
   no change, and the row closes with this note. (b) Make their fixed text a
   protocol: the session names still come from Go, a persona that includes no
   section gets no hand-off text, and the task grows by one format for data in
   a protocol. Recommended: (a).
5. **Does the phrase test read a persona file or its prompt?** (a) The prompt.
   (b) The whole file: the persona files share 6 more runs of 8 or more words,
   3 in the tool lists and 3 in the keys above them, which need allow entries
   or a change of the lists.
   Recommended: (a).
6. **Keep two copies with allow entries?** (a) Keep the two "Allow" phrases of
   section 9.2. (b) Cut them: the cleanup step loses its process rule or the
   code search text must cover it, and the rubric loses or widens one rank.
   Recommended: (a).
