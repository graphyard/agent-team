# Plan: three superpowers skills in the core and the stricter red run rule

Date: 2026-12-19. Branch: `task/2026-12-19-tdd-skill`, on `main` at
`0ce57291`, which holds the protocols between members (ADR 0039). The design
round of the task is this plan, the design pages and
[ADR 0040](../../90-decisions/0040-superpowers-skills-and-test-first.md)
(Proposed). It writes no code. An adversarial reviewer judges the design before
the code (O4).

The user answered the questions of the first verdict, `N2` and the questions of
the second fix round on 2026-12-19 (sections 2 and 10). Section 13 adds the
built-in plugins (`O5`).

## 1. Goal

The core `developer` works test first with the `test-driven-development` skill
of [superpowers](https://github.com/obra/superpowers). The core `lead` uses
`verification-before-completion` and `systematic-debugging` at its gates. The
skills and the red run rule of the core agree. The rule gets stricter.

Design pages: [tool sources](../../25-tool-sources.md), [configuration
generator, sections 7.3 and 7.6](../../20-config-generator.md#76-capability),
and [team workflow, sections 5.2, 6 and
7](../../30-team-workflow.md#6-fragments).

## 2. Owner decisions and where each one goes

| Decision | Content | Criteria |
|---|---|---|
| O1 | Three skills, `test-driven-development`, `systematic-debugging` and `verification-before-completion`, with no hook. `brainstorming` and `writing-plans` get a backlog row. | C1 to C3, C6, C7, C21 |
| O2 | The capability is on the core personas `lead` and `developer` only. The docs name the risk that a project persona with its own `capabilities` list loses it without an error. | C7 to C9 |
| O3 | The stricter red run rule, with exceptions that the lead approves. "Your human partner" in the skill is the lead. | C10 to C17 |
| O4 | An adversarial design verdict before any code, and the findings and questions to the owner first. | C19 |
| O5 | Three built-in plugins of Claude Code go back on, in this task: one design, one verdict and one landing (section 13). | C23 to C28 |
| O6 | A test case that is removed or turned off needs a reason in the report, and no approval of the lead. | C10 |
| O7 | "A change where no test can fail on the old code may use the 'no test can run' exception with the lead's approval." | C10, C16 |

Section 10 holds the answers `Q1` to `Q7` and `N1`.

## 3. Acceptance criteria and the tests that prove them

The names of the tests are the names that the code round gives them. The IDs
`C4` and `C5` are not used.

| ID | Criterion | Test (package) |
|---|---|---|
| C1 | The core declares the source `superpowers`: `git`, `track: releases`, `min` and `tested` `v7.1.0`, `path` and `add` as in section 4.1. | `TestCoreSources`, changed (`internal/library`) |
| C2 | The prepared copy holds `.claude-plugin/plugin.json`, `plugin.json`, `marketplace.json`, `LICENSE` and the files of the three skill folders, and no other file. | `TestPrepareAddFolders` (`internal/sources`), with a fixture repository that also has a fourth skill, `hooks/` and a `commands/` folder |
| C3 | An `add` entry that matches nothing fails the preparation, names the source and the entry, and `update` keeps the lock file. | a case of `TestPrepareAddFolders`, and one case of the failed update test (`internal/locking`) |
| C6 | The real source gives a copy whose root holds only `.claude-plugin/`, `LICENSE`, `marketplace.json`, `plugin.json` and `skills/`. `skills/` holds the three folders only. The manifest declares no component (`hooks`, `mcpServers`, `commands`, `agents`). `find-polluter.sh` keeps its mode. | the checks of `superpowers` in `internal/sourcescheck` (`make sources-check`) |
| C7 | `lead` and `developer` of the core have the capability, and no other core persona has it. Each gets the plugin and the three allow rules. | `TestSuperpowersMembers` (`internal/resolve`), over the core members |
| C8 | A persona layer that sets its own `capabilities` list loses the capability, and the build passes. | `TestSuperpowersLostByList` (`internal/resolve`) |
| C9 | The docs name that risk. | read of section 7.6 of the generator design (no test) |
| C10 | `red-run.md` says that each part of a change gets the first case that fits, and holds the eight cases of section 4.4 in that order, each one time. Each case says what the report holds. A test that does not compile, a test that checks the repository and a golden file are in it. So are these conditions: a typo, a rewording or a comment renames nothing and changes nothing of what the code or a member does, or of what a check accepts; a file that a tool writes again, a test that takes the new words of a rewording and new words in a message that no program parses are no change of what a check accepts; the tests of a rewording are part of it; a file made from the tests, such as a coverage baseline, is a tool-made file; a test of the repository itself checks the docs, the file names, the comments or the form of the code, and a new one fails first on a text that it must refuse; a change of behavior that no test can fail on takes the exception, and a test that is only hard to write does not; a lock file with a new version is not a tool-made file; a test case that is removed, turned off or loosened needs a reason; a version to fix a fault is no refactoring; and removed code gets no new test of its own. | `TestCodingWorkflowRedRun` and `redRunCases`, changed |
| C11 | Step 1 of the coding workflow asks for the run before the change when the case asks for one. Step 2 asks to do the run again, and a test or a check must pass. | `TestCodingWorkflowRedRun`, changed |
| C12 | The rubric ranks a missing run, code before its failing test and a change with no approval as P1, and a missing reason line as P2. It asks for nothing that no case of the rule asks for. | `TestRubricRedRun`, with the new sentences |
| C13 | Check 10 of the definition of done asks for each quoted run and each reason line, and states no case. | `TestDefinitionOfDone` |
| C14 | The developer prompt names the skill, says who "your human partner" is, and says what to do with no skill. The lead prompt does the same for its two skills. | `TestSkillPrompts` (`internal/resolve`) |
| C15 | The developer and the lead prompt have the skill rule one time, and no reviewer has it. | `TestSkillPrompts` |
| C16 | The approval path is in one protocol, `red-run-exception`, with the roles `lead`, `developer` and `reviewer`, each one time in its member prompt. The lead approves when it reads the report, also with no reviewer. | `TestCoreProtocols`; `TestContractRules` and `TestContractRulesCoverProtocols`, with a row of `contractRules` for each sentence of `red-run-exception.md` |
| C17 | A team with a member of the role `developer` or `reviewer` of that protocol and no `lead` role fails with the role error. | cases of the role need tests (`internal/resolve`) |
| C18 | A stale lock file of an older agent-team fails `build` with the core changed error, and `lock` adds `superpowers` at `v7.1.0`. | the lock tests that exist, over a lock with no `superpowers` |
| C19 | No code before the design verdict and the answers of the owner. | the log of the lead |
| C20 | `make check` and `make sources-check` pass, the golden sessions change only by the plugin, the rules and the texts, and each changed prompt is shown before and after. | `agent-team explain --member <member>` for `lead`, `developer`, `reviewer` |
| C21 | The backlog has the row for `brainstorming` and `writing-plans`, and the table "Third-party code" of `README.md` has the row of section 4.2. | read of both files at the tip |
| C22 | Section 6 of the team workflow links to `red-run.md` and to `red-run-exception.md`, and section 7 links to `review-rubric.md`. The two sections hold no second copy of the rule, of the approval path or of the rank sentences of the red run. They keep only the reasons that the fragments and the protocol do not hold. | the search below the table |
| C29 | ADR 0040 is Accepted, and ADRs 0007, 0010, 0018, 0037 and 0039 have their marks, in their status lines and in the index (section 11). | review |

The search of C22 must name lines of this plan, so an empty result is a fault.
After step 5 of section 8 it names no line of `docs/30-team-workflow.md`.

```sh
sh scripts/same-kind.sh 'Each\s+part\s+of\s+a\s+change\s+gets|also\s+to\s+explore|does\s+not\s+list\s+has\s+none|lacks\s+a\s+reason\s+line'
```

`C23` to `C28`, for the built-in plugins, are in section 13.3.

## 4. Design

### 4.1 How the prepared copy gets three skills

Upstream `v7.1.0` has 31 entries at its root and 15 skill folders
(`git ls-tree --name-only v7.1.0` and `git ls-tree --name-only v7.1.0 skills/`).
The copy needs `.claude-plugin/plugin.json`, `LICENSE` and nine files in three
skill folders.

| Way | How | A newer release adds a skill or a folder | A newer release renames or removes | Result |
|---|---|---|---|---|
| `path` with `add` | `path: .claude-plugin`, and `add` the manifest, `LICENSE` and the three folders. | It does not come in, unless it is in `.claude-plugin/`. | `update` fails when an added entry is gone. | **Chosen** (`Q1`). No new code. |
| A new key, `include` | The recipe lists the paths that the copy gets. | It does not come in. | `update` fails when an entry is gone. | Refused (`Q1`): a key in the source format, with schema, spec, preparation, hash, docs and tests, that no other source needs. |
| A long `exclude` list | Leave out each other root entry and each other skill, about 40 entries. | **It comes in without a sign.** | `update` fails for each removed entry, also one that does not matter. | Refused: it does not keep O1. |

The recipe:

```yaml
  superpowers:
    git: https://github.com/obra/superpowers.git
    track: releases
    min: v7.1.0
    tested: v7.1.0
    # path is the folder of the plugin manifest, so that the copy gets no other
    # folder of the repository. add takes the manifest at its own place, the
    # license and the three skill folders. A second copy of the manifest files
    # of the folder stays at the root of the copy.
    path: .claude-plugin
    add:
      - .claude-plugin/plugin.json
      - LICENSE
      - skills/systematic-debugging
      - skills/test-driven-development
      - skills/verification-before-completion
```

`add` takes a folder with the code of today. The preparation copies each entry
with the function that also copies `path`
(`internal/sources/prepare.go:156-165`), and that function copies a folder as a
folder (`case info.IsDir(): return c.copyDir(...)`, lines 199 and 200). The
design page says so now. No test adds a folder yet (C2).

A probe in a scratch copy of the repository prepared `v7.1.0` from a local
clone with this recipe and two `exclude` entries. The copy held the eleven
files, and `find-polluter.sh` kept its mode `0755`. An `add` entry that upstream
lacks failed with `superpowers: statat skills/renamed-upstream: no such file or
directory`. The verdict ran the recipe with no `exclude`: it adds `plugin.json`
and `marketplace.json` at the root, and nothing else.

With a newer release:

- A new skill, or a new folder of the repository root, does not reach a member.
- A removed or renamed `add` entry fails `update`, and the lock file does not
  change. A new file inside one of the three folders is copied.
- **A new entry in `.claude-plugin/` goes to the root of the copy.** So a
  `hooks/`, `agents/`, `commands/` or `.mcp.json` that upstream puts there
  would be part of the plugin. A new manifest can also declare a component.
- `make sources-check` finds a new entry, and a component that the manifest
  declares with one of the four keys of C6, at `tested`. It warns at the newest
  version. CI runs it once a day. `update` does not run it. So a member can get
  such an entry after an `update`, before the check of the maintainers warns.
  `lock` takes `tested`, which the check covers.

The owner sent this point to a backlog row (R-14): "Say in `update` which root
entries a new version of a git source adds". The lead writes the row after the
rebase. It asks `update` to print a line for each root entry that the new copy
of a git source has and the locked copy did not. That needs code and no new
key, and it is not part of this task.

### 4.2 Version, license and README

- `track: releases`, `min: v7.1.0`, `tested: v7.1.0`, as `plain-english` does.
  The tag `v7.1.0` is the commit `522986dabe61efd8bee711a6ffe30df679cf6195`
  (`git ls-remote --tags`).
- License MIT, `Copyright (c) 2025 Jesse Vincent` (file `LICENSE` of `v7.1.0`).
- The new row of the table "Third-party code" of `README.md`:

  `| superpowers | github.com/obra/superpowers | git, tagged releases | MIT, Copyright (c) 2025 Jesse Vincent |`

- A new sentence below the table: "agent-team takes three skills of
  superpowers (`test-driven-development`, `systematic-debugging` and
  `verification-before-completion`), its plugin manifest files and its license,
  and no hook."

### 4.3 Capability and personas (O1, O2)

A new file `library/capabilities/superpowers.yaml`:

```yaml
description: Skills for test-driven development, systematic debugging and verification before completion.
claude:
  plugins: [source:superpowers]
tools:
  allow:
    - "Skill(superpowers:test-driven-development)"
    - "Skill(superpowers:systematic-debugging)"
    - "Skill(superpowers:verification-before-completion)"
```

`library/personas/lead.yaml` and `library/personas/developer.yaml` get
`capabilities: [superpowers]`. The capability is not a core tool. No session
start hook runs, because the copy has no `hooks/` folder.

The risk of O2: a list replaces the list below it. So a project patch of `lead`
or `developer`, a persona that extends one of them, the `with` of a team member
or a session file that sets `capabilities` drops `superpowers`, and the build
passes. To keep it, such a list names `superpowers` too. A project that wants a
member without the skills uses the same list on purpose. There is no opt-out by
name: the map `core_tools` of section 7.7 is for core tools only, and
`core_tools: {superpowers: false}` fails the build with `unknown core tool`.

A capability of the name `superpowers` in the project or in an extension
library wins over the core one (the lookup of section 8 of the generator
design).

### 4.4 The texts, old and new

#### `library/fragments/red-run.md`

Old (the whole file):

```text
   - A change that a test covers: a failing test comes first, or the test that
     covers the change runs and fails. A change of a prompt or a template that a
     golden test covers is such a change.
   - Each change of behavior that no test covers, for example a change of a prompt
     or a template that changes what a member does or what a check accepts: a test
     (for a prompt, a golden test or a text test) is first added or extended, so
     that it fails without the change. When no test can run the change (for
     example a CI file), the report quotes a run that shows the old and the new
     behavior, or says why no run is possible.
   - A change of docs only: no red run. The report of the change lists it with its
     reason in a few words, for example `docs only`.
   - A change that does not change behavior: what the code or a member does, or
     what a check accepts (a typo, a rewording with the same meaning): no red run.
     The report of the change lists it with its reason in a few words, for example
     `same-meaning reword`.
```

New (the whole file):

```text
   Each part of a change gets one case: the first of these cases that fits it.
   One commit can hold several parts, such as code and docs, or a prompt and its
   golden files. The tests of a change of behavior, of a refactoring or of a
   rewording are part of that change.

   - A change of docs only, also of the rules files of a repository: no red run.
     A prompt or a template that the repository builds or ships is not docs, nor
     is another file that its program reads. The report lists it with its reason,
     for example `docs only`.
   - A typo, a rewording with the same meaning, or a comment, when it renames
     nothing and changes nothing of what the code or a member does, or of what a
     check accepts: no red run. For this case, none of these is such a change:
     other words in a message that no program parses, a file that a tool writes
     again, such as a golden file, and a test that holds the old words, or a
     number from them, and gets the new ones. The report lists it with its reason,
     for example `same-meaning reword`.
   - A file that a tool makes from another part of the change or from the tests,
     such as generated code, a golden file or a coverage baseline: no run of its
     own. The report lists it with its reason, for example `generated`. A golden
     file that is written again after the code is not the failing test of the
     change. A lock file that takes a new version is not this case.
   - A change of tests only, also of their helpers: the report quotes a run of
     each case that is new or checks something new, against code that the case
     must reject (a mutant).
     With no such case, it gives the reason, for example `tests tidied`. It also
     gives the reason for each case that the change removes, turns off or makes
     accept more. A test that checks the repository itself, so the docs, the file
     names, the comments or the form of the code, and not what the program does or
     ships, is not this case when it is new or what it accepts changes.
   - A new version of a dependency or a tool to fix a fault that a check shows:
     the report quotes that check, for example a vulnerability scan, before and
     after the change.
   - A change that no test can run, for example of a CI file, and a change of
     behavior for which no test can fail on the old code, such as the fix of a
     fault that depends on timing: the report quotes a run that shows the old and
     the new behavior, or says why no run is possible, and the lead approves it.
     For the second kind, the report also says why no test can fail. A test that
     is only hard to write makes neither kind.
   - A refactoring (the code changes, its behavior does not), also the removal of
     code that nothing uses and each other new version that changes no behavior
     and is not to fix a fault: a test covers it, and the report quotes its
     passing run before and after the change. When no test covers it, add one
     before the change and see it pass. For code that nothing uses, that test
     covers the code around it: add no test for the removed code.
   - Each other change, so each change of what the code or a member does, or of
     what a check accepts, also in a prompt or a template: the test comes first,
     and no code of the change is written before its failing test. Change a test
     to expect the new behavior, or add one (for a prompt, a golden test or a
     text test). For a test that checks the repository itself, first add a case
     that it decides wrongly today; for a new one, run it on a text that it must
     refuse. A test that does not compile is not the
     failing test: you can first add an empty declaration, with no behavior, so
     that it compiles. The failing test is the run that fails on its result. Code
     written before its failing test, also to explore, is removed and written
     again. The report quotes the failing run and the passing run.
```

The order makes the cases exclusive: a part gets the first case that fits, and
the last case takes each part that no other case takes.

#### `library/fragments/review-rubric.md`

Old:

```text
Red run: a change that needs a red run by the rule below is P1 when its report
has no run and no reason that the rule allows. A change that needs none by that rule, and has no line in the
report with its reason, is P2. The rule:
```

New:

```text
Red run: the rule below gives each part of a change one case, and each case says
what the report holds. A change is P1 when its report lacks a run that its case
asks for and gives no reason that the case allows in its place, when code of a
change whose case asks for a failing test was written before that test, or when
its case asks for the approval of the lead and it has none. A commit with the
test and without the code, at which the test fails, shows the failing run too. A
change that lacks a reason line that its case asks for is P2. The rule:
```

The core git workflow asks for passing checks before each commit. So a member
does not have to commit a failing test. The quoted run of the report is the
usual evidence, and the commit is accepted where a repository has one.

#### `library/fragments/definition-of-done.md`, check 10

Old:

```text
10. **Red run.** For each change, the evidence that the red run rule asks for:
    the quoted run, or the line with the reason.
```

New:

```text
10. **Red run.** For each change, the evidence that the red run rule asks for:
    each quoted run and each line with a reason.
```

#### `library/fragments/claude-coding.md`, steps 1 and 2

Old:

```text
1. Follow the red run rule for the change, and give in your report what it asks
   for. When it asks for a test, do the red run before you change the code, and
   quote the test command and its failing output. The rule:
{{include "fragments/red-run.md"}}
2. Make the change. When step 1 ran a test, the change must make it pass: run
   the test again.
```

New:

```text
1. Follow the red run rule for the change, and give in your report what it asks
   for. When it asks for a run before the change, do that run before you change
   the code, and quote the command and its output. The rule:
{{include "fragments/red-run.md"}}
2. Make the change. When step 1 did a run, do it again after the change: a test
   or a check must then pass.
```

#### New fragment `library/fragments/skills.md`

```text
## Skills and rules

A skill gives a way to do a piece of work. It changes no rule. Where a skill
says something else than this prompt or the rules of the repository, follow this
prompt and those rules. A skill can name another skill that you do not have: do
that step by the rules of this prompt.
```

`lead.yaml` and `developer.yaml` include it. No other persona does.

#### New prompt text in `library/personas/developer.yaml`

```text
## Test-driven development

Write each test, and the code that it tests, with the
`superpowers:test-driven-development` skill. Where a skill says "your human
partner", it means the lead. If you do not have the skill, follow the red run
rule of the coding workflow without it.
```

#### New prompt text in `library/personas/lead.yaml`

```text
## Skills at your gates

Before you tell the user or a member that work passes, is complete or is fixed,
use the `superpowers:verification-before-completion` skill. When a gate or a
check fails and no report says why, use the `superpowers:systematic-debugging`
skill to find the cause before you write the brief of the fix. In a skill, read
"your human partner" as the user. If you do not have one of these skills, do the
step without it: run the command and read its output before you state a result,
and find the cause before you ask for a fix.
```

The lead prompt already says that the lead writes no code, and gives each code
change to a member in a brief. So a skill step that changes code goes to a
member, by the rule of `skills.md`.

#### New protocol `library/protocols/red-run-exception.md`

See section 4.6.

### 4.5 A member without the skill

A member does not have the skill when a layer sets its `capabilities` list
without `superpowers`. The prompt of the persona still names the skill. So each
prompt sentence has a way to go on: the developer follows the red run rule
without the skill, and the lead does the same step without it. The red run
rule and rule 4 of the operating rules are complete without the skills.

The `skills.md` text gives the same answer for a skill that another skill
names and the member lacks, for example `writing-skills`.

A persona layer with `prompt_mode: replace` drops the skill sentences of the
core prompt and keeps the capability. A team that adds the capability to a
reviewer gets the skills and no rule of `skills.md`. Both are choices of the
project.

### 4.6 The approval of the exception "no test can run" (`Q5`, `Q6`, `O7`)

The contract is between the lead, the member that changes files and the member
that reviews. Its one home is a new protocol.

The path:

1. The member that changes files makes the change and quotes the runs, or gives
   the reason why no run is possible. It names the change in the field `OPEN` of
   its report.
2. The lead reads the report. Before it gives the work to another member, or
   reports the result to the user, it refuses a change for which a test can fail
   on the old code, in a round file that asks for the test, and approves the
   others.
3. The lead writes each approval in `log.md`. When a member reviews the work, it
   names each approval in the brief of the review or the verdict, under
   `REQUIREMENT SOURCES`. Each core template of those briefs has that field, so
   no template changes.
4. The reviewer reads the approval in its own brief. A change that needs the
   approval and that its brief does not name has none, and the rubric ranks it
   P1. A reviewer does not need `log.md`.

The lead can approve a change before the work, in the field `LEAD RULINGS` of
the brief of the member that changes files. Then it names it for the reviewer in
the same way.

The file:

```text
---
roles:
  lead: {}
  developer: {needs: [lead]}
  reviewer: {needs: [lead]}
---
# Exception of the red run rule

## lead

### Changes that no test can run

The report of a member that changes files names each change that takes the
exception "no test can run" of the red run rule, with its runs or its reason.
When you read that report, approve or refuse each one, before you give the work
to another member or report the result to the user. Refuse one for which a test
can fail on the old code, also a test that is hard to write: write a round file
that asks for the test.
Write each approval in `log.md`. When a member reviews the work, name each
approval, with the report that shows it, in the brief of the review or the
verdict, under `REQUIREMENT SOURCES`. You can approve one before the work, under
`LEAD RULINGS` of the brief of the member that changes files. Name it for the
reviewer in the same way.

## developer

The red run rule asks for the approval of the lead for some changes. Name each
such change in the field `OPEN` of your report, with its runs or its reason,
also when the lead approved it before the work.

## reviewer

Your brief lists each approval of the lead. A change that needs one by the red
run rule, and that your brief does not list, has none.
```

`lead.yaml` includes the `lead` section, `developer.yaml` the `developer`
section, and `reviewer.yaml` and `adversarial-reviewer.yaml` the `reviewer`
section.

The team shapes of the worked example of
[section 7.9](../../20-config-generator.md#79-protocols), with this protocol.
Each result comes from a test run on a scratch copy of this branch with the
texts of this plan:

| Team | Build | The approval |
|---|---|---|
| `lead`, `developer`, `reviewer` | builds | the lead approves when it reads the report, and names it in the review brief |
| the same with `reviewer: null` | builds: no role needs a reviewer | the lead approves when it reads the report, before it reports to the user |
| the same with `lead: null` | fails: `messages: hub lead is not a member` | no team |
| the same with `lead: null` and `messages: null` | fails: `developer` needs a lead | no team |
| a lead persona of the project that extends `core:personas/claude` | builds only when its prompt includes the `lead` sections, this one too | the same text |
| a lead persona of the project that extends `core:personas/lead` | builds: the include stays | the same text |
| `lead`, `developer`, `adversarial-reviewer` | builds | the lead names each approval in the verdict brief |
| `lead` and `reviewer`, with no member that changes files | builds | no report names a change, so there is nothing to approve |

A consequence: a team with its own lead persona that includes the sections of
`brief-report` but not `red-run-exception.md#lead` fails to build with the role
error, when it has a core developer or a core reviewer. The error names the
file. This is the price of one home.

### 4.7 Statements of the skills against the rules of the core

The line numbers are of `v7.1.0`, below `skills/`. "Prompt" names the sentence
of section 4.4 that settles the point. "Skill rule" is the second and third
sentence of `skills.md`.

| Skill statement | Core rule | Which wins | Prompt |
|---|---|---|---|
| `test-driven-development/SKILL.md:24-27`: exceptions for throwaway prototypes, generated code and configuration files, when "your human partner" agrees | Red run rule: a change of configuration that a test can run is test first; a generated file needs no run of its own; a change that no test can run or fail on needs the approval of the lead. A prototype that is thrown away is not part of the change. | Core | Skill rule; "your human partner" sentence |
| `SKILL.md:37-45` and `:231`: code before the test is deleted | Red run rule: it is removed and written again. Operating rule 6: a member changes only what its brief gives it. | Both agree; rule 6 limits what is deleted | red run rule |
| `SKILL.md:121-128`: the test must fail and not error; fix an error until it fails correctly | Red run rule: a test that does not compile is not the failing test, and an empty declaration can be added first | Both agree (`N1`) | red run rule |
| `SKILL.md:18-22` and `:195`: refactoring is done under TDD, after green | Red run rule: a refactoring has a passing run before and after | Core | red run rule |
| `SKILL.md:126`: a new test that passes at once is wrong | Red run rule: a test of a refactoring passes before the change; a new case of a tests-only change shows its mutant | Core | red run rule |
| `SKILL.md:183`: "Other tests fail? Fix now.", for a failure that the change did not cause | Operating rule 6: report an adjacent problem, do not fix it | Core | Skill rule |
| `SKILL.md:185-193`: run the whole suite of the project before "done", and report each failure | Coding workflow step 4: the full checks | Both agree | none needed |
| `SKILL.md:321` and `:330`: no fix without a test; no exception without "your human partner" | Red run rule: the lead approves a change that no test can run or fail on; the cases with a reason line need no approval | Core | Skill rule |
| `SKILL.md:312`: ask "your human partner" when you do not know how to test | Operating rule 6: stop and say what you need | Both agree; the partner is the lead | "your human partner" sentence |
| `writing-good-tests.md:41-51` and `:177`: no test of the text of a prompt or a document; an agent document is tested by the behavior of the agent | Red run rule: a golden test or a text test for a prompt | Core | Skill rule |
| `writing-good-tests.md:150-154`: trivial code earns no test | Red run rule: each change of behavior has a test first | Core | Skill rule |
| `writing-good-tests.md:157-160`: think of mutations | Definition of done, check 2: run each mutant and quote the failure | Core, which asks for more | definition of done |
| `writing-good-tests.md:51`: see `superpowers:writing-skills` | The member does not have that skill | Core | Skill rule, third sentence |
| `systematic-debugging/SKILL.md:74-80`: add diagnostic instrumentation; `root-cause-tracing.md:74-85`: print the stack and the environment | Design quality: no leftover debug output. Operating rule 2: no secrets in artifacts | Core | Skill rule |
| `systematic-debugging/SKILL.md:152-160`: change the code to test a hypothesis, before the failing test | Red run rule: code written before its failing test, also to explore, is removed and written again | Core | red run rule |
| `systematic-debugging/SKILL.md:172-182`: a failing test case before the fix, a one-off script when there is no test framework | Red run rule: a test comes first | Both agree. A one-off script is the run of a change that no test can run or fail on, with the approval of the lead | red run rule; protocol |
| `systematic-debugging/SKILL.md:192-210`: after three fixes that fail, stop and discuss the architecture with "your human partner" | Operating rule 6: stop when blocked. The report has the values `needs-decision` and `failed`. | Both agree. The developer reports `needs-decision` to the lead; the lead asks the user. The review round limit counts rounds of review, not fixes. | "your human partner" sentence |
| `systematic-debugging/defense-in-depth.md:7` and `:97`: add validation at every layer | Design quality: one home, only as complex as the requirements need | Core | Skill rule |
| `systematic-debugging/condition-based-waiting.md:38-77`: polling with a sleep | The rules of the repository can forbid a sleep in a test | Repository | Skill rule |
| `systematic-debugging` for the lead: implement the fix (phase 4) and add code to find the cause (phase 1) | The lead writes no code and changes no file of a worktree | Core | lead prompt; skill rule |
| `verification-before-completion/SKILL.md:16-33`: no claim without a fresh run in this message | Operating rule 4: run it and quote the result; rule 5: mark what you did not run | Both agree. The skill asks for more: a fresh run | none needed |
| `verification-before-completion/SKILL.md:55` and `:100-102`: do not trust the success report of a member | Lead step: compare the evidence and run the gates of the task | Both agree | none needed |
| `verification-before-completion/SKILL.md:84`: write the test, see it pass, revert the fix, see it fail | Red run rule: the test fails first | Core for the order; the revert is a mutant run of check 2 | red run rule |
| `verification-before-completion/SKILL.md:112`: verify before a commit or a pull request | Git workflow: commit after the checks pass; the lead opens a pull request only when the user asks | Core | git workflow |

`find-polluter.sh` is in the copy, because `root-cause-tracing.md:101-105`
names it. It runs `npm test` and writes no file. A member of another project
uses its own test command.

### 4.8 Facts about Claude Code that no member may check

Each member may not run `claude`. The owner ran these probes on 2026-12-19,
with Claude Code 2.1.353 and the tag `v7.1.0`. The copy follows the recipe, made
by hand from a clone, in empty folders:

```bash
d=$(mktemp -d)
git clone -q --depth 1 --branch v7.1.0 https://github.com/obra/superpowers "$d/src"
mkdir "$d/plugin" "$d/project"
git -C "$d/src" archive HEAD .claude-plugin/plugin.json LICENSE \
  skills/systematic-debugging skills/test-driven-development \
  skills/verification-before-completion | tar -x -C "$d/plugin"
cp "$d/src/.claude-plugin/plugin.json" "$d/src/.claude-plugin/marketplace.json" "$d/plugin/"
run() {
  (cd "$d/project" && DISABLE_AUTOUPDATER=1 CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 \
    claude -p 'Say ok.' --setting-sources project,local --strict-mcp-config \
    --plugin-dir "$1" --output-format stream-json --verbose --include-hook-events)
}
run "$d/plugin"   # the copy of agent-team
run "$d/src"      # the whole repository, the control of F3
```

The second run loads the `SessionStart` hook of superpowers, so it runs that
upstream script on the machine of the user.

The command keeps the flags and variables of a member that can change what
loads. It differs from a member in these ways: it has no `--settings` file (so
the built-in plugins that agent-team turns off stay on), no system prompt file
and no tool rules, and it adds `--include-hook-events`. It runs with the home
folder of the user, because F4 asks what the personal setup adds. After the
code round, the launch script of a built session runs a member with each flag,
and it is the better probe for F1 to F4.

The checks, read from the first message of a run
(`"type":"system","subtype":"init"`) and from its hook events:

- F1: `plugins` names `superpowers` one time, with the path `$d/plugin`.
- F2: the skills of that message hold exactly three names that start with
  `superpowers:`, and `superpowers:test-driven-development` is one of them.
- F3: the first run shows no `SessionStart` hook of that plugin, and no line of
  its output holds `You have superpowers`. The second run shows both. If the
  second run shows neither, F3 proves nothing.
- F4: when the user has superpowers installed, it does not show a second time.

F5, a second plugin of the same name. Copy the plugin folder to `"$d/other"`,
and add `--plugin-dir "$d/other"` to the command. Record which copy gives the
skills and whether Claude Code warns. A project that has its own plugin folder
of the name `superpowers` gets this case.

F6, a project setting that turns on the superpowers plugin of a marketplace.
A repository can set `enabledPlugins` in `.claude/settings.json`, and
`--setting-sources project,local` reads it. Record whether a member of such a
project then gets the plugin with its `SessionStart` hook, next to the three
skills.

The results, as the user's records of the runs give them:

| Probe | Result |
|---|---|
| F1 | Met: `plugins` names `superpowers` one time, with the path of the copy. |
| F2 | Met: exactly three `superpowers:` skills, `systematic-debugging`, `test-driven-development` and `verification-before-completion`. |
| F3 | Met: the copy shows no `SessionStart` hook event and no `You have superpowers`. The run of the whole repository shows both, and 15 skills. |
| F4 | Met: the owner has the marketplace plugin turned on in the personal settings, and it did not load a second time. |
| F5 | Two folders with a plugin of the name `superpowers`: `plugins` names it two times, with both paths. The three skills show one time each, with no warning. The first message does not say which copy gives them. |
| F6 | A project setting turns on the marketplace plugin. With `--plugin-dir` of the copy (run `real-f6`): no marketplace plugin, no hook and three skills. Without it (run `real-f6-control`): the marketplace plugin with 15 skills, its `SessionStart` hook with exit 0 and `You have superpowers`. |

A run with a new configuration folder gave the same first message and then
stopped with "Not logged in". So the plugins load before the login.

The fact that `--setting-sources` and `--plugin-dir` are the flags of a member
is in `internal/claude/claude.go`.

## 5. Rulings of this plan

| Ruling | What | Why | Cost if wrong |
|---|---|---|---|
| R-1 | The allow rules of the three skills are in the capability file, not in the persona. | They follow the capability, and no core member allows a bare `Skill`. | A persona that gets the capability also gets the rules. |
| R-2 | The capability has the name `superpowers`, the name of the source and of the plugin. | One name for one thing. | A rename changes the core, the project patches and the docs. |
| R-3 | The skill rule is a fragment that only `lead` and `developer` include. | Two personas state it, and the phrase test refuses a repeat. | A project that gives the capability to another persona adds the include. |
| R-4 | The evidence of the red run stays the quoted run of the report. A commit is accepted too. | The git workflow asks for passing checks before a commit. O3 says "commit order or a quoted red run". | A reviewer can refuse a squashed branch only when the report has no run. |
| R-8 | No new field in a task template for the approval. | A project template must keep each field line of the core one, so a new field breaks project templates. | The approval is less visible in the brief. |
| R-9 | The ADRs that ADR 0040 amends get their mark in the commit of the code round that sets ADR 0040 to Accepted. | The status of ADR 0040 is Proposed now, and the rule of the docs marks an old ADR when the change is decided. This reads "in the same commit" of `.claude/rules/docs.md` as the commit that accepts the ADR. | The index is stale for one round. |
| R-10 | The cases of the rule are in an order, and a part gets the first case that fits. | Each change then has one case, with no exception list in each case. | A reorder of the list. |
| R-11 | A prompt or a template is not docs. | The first case would else take each prompt that is a Markdown file. | One sentence of the rule. |
| R-12 | A new version to fix a fault that no check shows changes behavior. It is not case 7: it gets case 6, when no test can run it or fail on the old code, or else case 8. | The lead ruled it on 2026-12-19: O3 is the stricter rule, and `Q7` makes an exception only for a fault that a check shows. | One more test for a rare update. |
| R-13 | "Each new or changed case" of a tests-only change is each case that is new or checks something new. | A tidied case is changed text and checks the same thing. | One sentence of the rule. |
| R-14 | The new entry in `.claude-plugin/` goes to a backlog row (section 4.1). | The owner decided it on 2026-12-19. | A future upstream release can add a component that `update` gives to members. |
| R-15 | A rules file of a repository, such as `CLAUDE.md`, is docs. A prompt or a template that the repository builds or ships is not. | The owner confirmed it on 2026-12-19. O3 keeps a change of docs only exempt, and case 1 must say which files are prompts. | A new rule in a rules file lands with a reason line only. |
| R-16 | A helper that only tests use is part of the tests (case 4). | A mutant of the helper shows that its new test can fail. | A helper that changes what tests accept lands with no run before the change. |
| R-17 | Case 2 names three kinds of text only, and none that renames something. | An open form such as "a change of text" also takes a version line or a rename, which `Q7` and O3 give a run. A typo in a name that nothing outside reads is a rename, so it gets case 7. | A harmless change of a text of another kind needs a run. |
| R-18 | A test case that is removed, turned off or loosened needs a reason line (case 4). | `Q7` names new cases only, so such a change would else show as `tests tidied`. The user confirmed it (O6). | None: the user decided it. |
| R-19 | A file that the program of the repository reads is not docs (case 1). | Such a file changes what the program does, also when its format is that of a docs page. | One sentence of the rule. |
| R-20 | A test checks the repository itself when it checks the docs, the file names, the comments or the form of the code, and not what the program does or ships. A new one fails first on a text that it must refuse. | The lead ruled it on 2026-12-19, after the design reviews. | One sentence of the rule. |
| R-21 | A raised coverage baseline alone is case 3. The rule says "from the tests". | The lead ruled it on 2026-12-19. A commit of the baseline alone has no tests of its own, so the words are not "its tests". | A reason line in place of an approval. |
| R-22 | A typo or a reword in a text that the program prints is case 2 when no program parses the text and its meaning stays. A text that a program parses is behavior. A member that reads the text is not such a program. | The lead ruled it on 2026-12-19 (`Q4`), and again after the design review. | One sentence of the rule. |

`R-5`, `R-6` and `R-7` became the answer to `Q7`.

## 6. Corner cases

"Case 1" to "case 8" are the cases of `red-run.md` in their order.

| Case | What happens | Test |
|---|---|---|
| Code written to explore before its test | Removed and written again (case 8). A prototype that is thrown away is not part of the change. | C10 |
| A test that does not compile | Not the failing test. An empty declaration first (case 8). | C10 |
| A covering test that exists | Case 8: it is changed to expect the new behavior. Case 7: it passes before and after. | C10 |
| A rewording of a prompt with the same meaning, a typo, a comment, with no change of behavior | Case 2: a reason line. | C10 |
| A golden file that a tool writes again after such a rewording | It is no change of what a check accepts, so the rewording stays case 2. The golden file is case 3. | C10 |
| A text test that holds the old words of a rewording and gets the new ones | Part of the rewording: case 2, with a reason line. A test of a changed meaning is not this, because the change is not a rewording. | C10 |
| A typo or a reword in an error message that no program parses | Case 2. When a program parses the message, case 8 (R-22). | C10 |
| A raised coverage baseline alone | Case 3 (R-21). | C10 |
| A new test of the repository itself, such as of its docs, its project layer or the form of its code | Case 8: it fails first on a text that it must refuse (R-20). | C10 |
| A directive such as `//go:build`, or a typo in a name that the code reads | Not case 2, because it changes what the code does or a check accepts. Case 4 in a test file, with the reason for each case that it turns off; else case 6 or case 8. | C10 |
| A typo in a name that changes no behavior when it is fixed | Case 7: it renames, and the tests pass before and after. | C10 |
| Text of a prompt that moves to a fragment | Case 7 when each member does the same, else case 8. | C10 |
| A configuration or CI file | Case 8 when a test can fail on the old code, else case 6. | C10, C16 |
| Generated code and golden files | Case 3; a golden file written again is not the failing test. | C10 |
| A lock file that takes a new version | Not case 3: case 5, 6, 7 or 8, as the row of a new dependency version says. | C10 |
| A test that checks the repository | Case 8 when it is new or what it accepts changes, else case 4. | C10 |
| `CLAUDE.md` or another rules file | Case 1 (R-15). | C10 |
| A helper of the tests | Case 4 when only tests change (R-16). In a refactoring or a change of behavior, it is part of that change. | C10 |
| Code and docs in one commit | The docs part is case 1, the code part its own case. | C10 |
| A change that only removes code | A removal of behavior is case 8. Unused code is case 7: the tests of the code around it pass before and after, and its own tests go with it. | C10 |
| A test case that is removed, turned off or loosened, with no change of the product | Case 4, with the reason (R-18). A test that checks the repository and now accepts more is case 8. When the whole check goes, no test can run its removal, so it is case 6. | C10 |
| A new dependency version | Case 5 when it fixes a fault that a check shows; case 6 when no test can run it, or it changes behavior and no test can fail on the old code; case 7 when it changes no behavior and is not to fix a fault; else case 8. | C10 |
| A new version to fix a fault that no check shows | Case 6 when no test can run it or fail on the old code, else case 8 with a failing test first (R-12). | C10 |
| A change of behavior that no test can fail on, such as the fix of a race | Case 6, with the approval of the lead, and why no test can fail (O7). | C10, C16 |
| A test that is only hard to write | Not case 6: case 8, with the test first. | C10, C16 |
| No run at all is possible | Case 6: the reason, with the approval of the lead. | C10, C16 |
| Commits squashed or rebased | The quoted run of the report stands. | C12 |
| A fix round that changes only tests | Case 4, or case 8 for a test that checks the repository. | C10 |
| A project patch that sets `capabilities` | The member loses the skills, and its prompt says what to do. | C8, C14 |
| A patch of `base` or `claude` that sets `capabilities` | `lead` and `developer` do not get that list, because their own list replaces it. A patch of each of the two names the capability. | C9 |
| A project capability or plugin folder of the name `superpowers` | The project capability wins. A project plugin folder and the source copy have different paths in the session. Claude Code loads both, shows each skill one time and gives no warning (F5). | C8; probe F5 |
| A new entry in `.claude-plugin/` upstream | It goes to the root of the copy. `make sources-check` finds it. The backlog row of R-14 asks `update` to name it. | C6 |
| A skill names a skill that the copy lacks | The skill rule of `skills.md`. | C15 |
| `find-polluter.sh` and its mode | Copied with `0755`, as upstream has it. | C6 |
| A lock file of an older agent-team | `build` fails with the core changed error; `lock` adds the source at `v7.1.0`. | C18 |
| A project that uses no core `lead` and no core `developer` | `lock` still adds and prepares the source, as for each source of the core. | C18 |
| A team with no reviewer | The lead approves when it reads the report. | C16 |

## 7. Dependents

### 7.1 Searches

Run with `sh scripts/same-kind.sh '<pattern>'`, without
`docs/80-development/plans/`, on this branch on `main` at `0ce57291`.

| Pattern | Hits outside golden files |
|---|---|
| `red[\s-]+run` | `docs/20-config-generator.md`, `docs/30-team-workflow.md` (5.2, 6, 7), the backlog row of this task, `docs/80-development/50-process-feedback.md`, ADRs 0007, 0018, 0037, `library/fragments/claude-coding.md`, `definition-of-done.md`, `review-rubric.md`, `red-run.md`, test files of `internal/resolve`, `internal/tools/scripts_git_test.go:183` (not about the rule) |
| `reason\s+line\|line\s+with\s+(the\|its)\s+reason` | `docs/30-team-workflow.md`, `docs/80-development/50-process-feedback.md`, ADR 0037, `definition-of-done.md`, `taskfiletext_test.go` |
| `failing\s+test\|test\s+first\|test-first` | also `.claude/rules/go-code.md:134`, `.claude/rules/quality.md:27` and `:104`, `docs/40-orchestrator.md`, ADR 0007, lesson `I-96` (line 8 of its file when this plan was written) |

The rules of this repository: `.claude/rules/quality.md:27` ("Write the failing
test first") and `:104` (a failing test before each fix) already ask what the
stricter rule asks, so they stay. `.claude/rules/go-code.md:134` is about
golden files that a test must not regenerate to pass, so it stays. The sentence
of `docs/40-orchestrator.md` is about the fix flow of the orchestrator design,
and it stays. Line 45 of ADR 0007 is the reason of an earlier decision, and the
text of an accepted ADR stays. The lesson `I-96` and
`internal/resolve/denyrules_test.go:33` are about other things.

### 7.2 Places that change in the code round

With the texts of section 4 and no change of a test, a trial run on a scratch
copy of this branch fails tests of `internal/resolve`, `internal/session`,
`internal/library` and `cmd/agent-team`. The table names each of them.

| Place | Change |
|---|---|
| `library/library.yaml`, `sources` | the source `superpowers` |
| `library/capabilities/superpowers.yaml` | new |
| `library/personas/lead.yaml`: "You lead the team." and the include lines at the end | `capabilities`, the lead text of section 4.4, the include of `skills.md` and of `red-run-exception.md#lead` |
| `library/personas/developer.yaml`: `{{include "protocols/brief-report.md#developer"}}` | `capabilities`, the developer text, the includes of `skills.md` and of `red-run-exception.md#developer` |
| `library/personas/reviewer.yaml`: `{{include "protocols/review-round.md#reviewer"}}` | the include of `red-run-exception.md#reviewer` |
| `library/personas/adversarial-reviewer.yaml`: the include of `fragments/review-rubric.md` | the same include |
| `library/fragments/red-run.md`, `review-rubric.md`, `definition-of-done.md`, `claude-coding.md`, `skills.md` (new) | section 4.4 |
| `library/protocols/red-run-exception.md` | new (section 4.6) |
| `internal/sources/spec.go`, the comment of `Spec.Add`: "files of the repository root" | files and folders |
| `internal/testutil/sourcecore.go` (`FixtureCore`) | a fixture source `superpowers` with the recipe, a fourth skill, `hooks/` and `commands/` |
| `internal/sources/prepare_test.go`, `internal/locking` (the failed update test) | C2, C3 |
| `internal/sourcescheck/sourcescheck_test.go` | the checks of C6 |
| `internal/resolve/taskfiletext_test.go` (`redRunCases`, `TestCodingWorkflowRedRun`, `TestCodingRulesOnce`, `TestRedRunRuleInPrompts`, `TestRubricRedRun`, `rubricP1`, `rubricP2`, `TestDefinitionOfDone` with `checkDoneFragment`, the file count of `TestPromptTemplateNamesExist`) | the new texts |
| `internal/resolve/helpers_test.go` (`testSources`) | the folder of the source `superpowers` |
| `internal/resolve/persona_test.go` (`TestCorePersonaTools`, `TestExtendsChainBaseFirst`, `TestPromptSourcesTwoMembersOnePersona`) | the allow rules, the prompts and the new files |
| `internal/resolve/fragmentorphans_test.go` (`TestFragmentsAreIncluded`: `wantCore` 17 to 21, for `skills.md` and three role sections), `coreprotocols_test.go` (`TestCoreProtocols`: a third protocol; `TestCoreTeamNeeds/only-a-reviewer`: the error names `red-run-exception` now), `contractrules_test.go` (a row of `contractRules` for each sentence of `red-run-exception.md`; `TestContractRulesCoverProtocols` counts 6 role sections and 9 with this protocol), `phrases_test.go` (`TestSharedPhrases`: the counts, 27 texts and 351 pairs), `generalcore_test.go` (`TestCoreLibraryIsGeneral`: the file counts), `protocolteam_test.go` (`TestMemberRoles`), `team_test.go` (`TestSourcesListed`) | the new roles and files |
| `internal/library/sources_test.go` (`TestCoreSources`) | the source |
| `internal/session/session_test.go` (`TestPluginFolderPerMachine`, the effective tool and plugin lists), `internal/session/testdata/golden/` (`TestGoldenCoreOnly`, `TestGoldenLayered`), `internal/integration/integration_test.go` (the plugin names of a member), `cmd/agent-team/main_test.go` (`TestCoreLibraryEmbedded`, and `TestCLILockSchema1AddsSources`: one more source) | the plugin, the rules, the source and the new files |
| `.agent-team/agent-team.lock` | `agent-team lock` (trial `I-98` of this repository) |
| `README.md`, table "Third-party code" | section 4.2 |
| `docs/30-team-workflow.md`, sections 6 and 7 | in the commit that changes `red-run.md`: a link in place of the copy of the rule and of the rank sentences of the red run. In the commit of the protocol: a link in place of the approval path. Only the reasons that the fragment and the protocol do not hold stay (C22) |
| `docs/20-config-generator.md`, section 7.9, table "The core protocols" | a row for each role of `red-run-exception` |
| `docs/80-development/50-process-feedback.md`, the sentence with "the quoted run" | "each quoted run" |
| `docs/80-development/40-backlog.md`, the row of this task | narrowed to the skills that stay (the lead writes it) |

Progress lines that the landing makes stale: the backlog row of this task, item
9 of section 7 of `docs/40-orchestrator.md`, and the line of ADR 0037 that says
that loading a test-driven-development skill is a later task. ADR 0037 keeps its
decision text; its status line gets the mark (R-9).

For each change under `library/`, the code round shows the merged prompt of
`lead`, `developer` and `reviewer` before and after
(`agent-team explain --member <member>`), and checks the General core rule.

## 8. Steps of the code round

Each step of a change of behavior starts with its failing test, and quotes its
output. Each commit holds the golden files that it changes, and each commit that
changes `library/` also holds the lock file (`agent-team lock`, trial `I-98`).

0. After the rebase, run the searches of section 7.1 again, and correct the
   table of section 7.2.
1. The fixture source and the source declaration: C1, C2, C3, C18.
2. The capability and the personas: C7, C8.
3. The red run rule, the rubric, check 10 and the coding workflow: change the
   text tests first (C10 to C13), then the fragments. In the same commit, put
   links in place of the copy of the rule and of the rank sentences in the team
   workflow (C22).
4. The skill texts: C14, C15.
5. The protocol, its includes and the rows of `contractRules`: C16, C17. In
   the same commit, a link in place of the approval path in section 6 of the
   team workflow (C22).
6. `make sources-check` checks: C6. It needs the network.
7. `README.md`, the docs status lines, and ADR 0040 to Accepted with the marks
   of section 11. C20, C21, C29.

## 9. Files of the design round

- this plan;
- [ADR 0040](../../90-decisions/0040-superpowers-skills-and-test-first.md) and
  its row in the ADR index;
- [ADR 0041](../../90-decisions/0041-built-in-plugins-that-stay-on.md) and its
  row;
- `docs/25-tool-sources.md`, `docs/20-config-generator.md`,
  `docs/30-team-workflow.md`, with their status lines;
- `docs/80-development/README.md`, the link to this plan.

## 10. Owner answers

| ID | Question | Answer of the owner, 2026-12-19 |
|---|---|---|
| Q1 | How does the recipe name the three skills? | No new key. `path` and `add`, with no `exclude` entries. The two extra manifest files in the copy are accepted. |
| Q2 | What when a change can have no test and no run at all? | A reason in place of the run, approved by the lead. |
| Q3 | Does a golden test count as the failing test when the code comes first? | A golden file written again after the code is not the failing test. |
| Q4 | Does a change of text that changes no behavior (a typo, a rewording with the same meaning, a comment) stay with no red run and a reason line? | Yes. Each needs a reason line. |
| Q5 | When does the lead approve a change that no test can run? | After the work and before the review, or earlier. |
| Q6 | Where does the approval contract live? | In a protocol, `red-run-exception`. |
| Q7 | Which case is a change of tests only, the removal of unused code, or a new version? | A short rule for each. Tests only: the report shows that each new case fails on wrong code. A test that checks the repository itself still goes test first. Unused code and plain version updates: a test passes before and after. A version that fixes a fault: the report quotes the check that found it, before and after. |
| N1 | Is a test that does not compile the failing test? | No. The developer can first add an empty declaration, with no behavior. The failing test is the run that fails on its result. |
| N2 | A project can turn on the superpowers plugin of a marketplace in its own settings, and a member reads that file. Is its hook in such a project a choice of the project, or must agent-team turn the plugin off? | "Leave it to the project; document it, no code." |

What `N2` means for O1: a member that has no copy of agent-team, such as a
reviewer, gets the plugin of the project with its `SessionStart` hook. A member
with the copy, `lead` or `developer`, does not. The two runs of probe F6 show
it (section 4.8). The generator design says it (section 7.6).

The answers on the built-in plugins (section 13), also of 2026-12-19:

| ID | Question | Answer of the owner | Why |
|---|---|---|---|
| Q-P1 | Does agent-team set `instructionFiles` of `cc-plugin-agents-md` to its default, so that a personal setting cannot drop the instructions of a project? | "yes, pin the AGENTS.md plugin's loading option to its default (remove it if the live check shows no effect)" | It costs one key (check L7). The cost for a project is in section 13.1. |
| Q-P2 | Do the personas deny an `Edit` of `AGENTS.md` in the work folder, as they do for `CLAUDE.md`? | "yes, block member edits of AGENTS.md in the team's work folder, like CLAUDE.md" | The `CLAUDE.md` rules keep a closed path closed: Claude Code loads no `CLAUDE.md` from the work root, and the rules hold if that changes (team workflow, section 7). The same rules do that for an `AGENTS.md`. No rule names `.claude/AGENTS.md`, because none denies `.claude/CLAUDE.md`. |

## 11. When the older ADRs get their mark

ADR 0041 amends ADR 0001, ADR 0002, ADR 0035 and ADR 0038. Their status lines and the index rows get the mark in the
commit that sets ADR 0041 to Accepted.

ADR 0040 amends [ADR 0007](../../90-decisions/0007-core-developer-persona.md),
[ADR 0010](../../90-decisions/0010-team-workflow.md),
[ADR 0018](../../90-decisions/0018-review-rules-in-core.md),
[ADR 0037](../../90-decisions/0037-task-file-templates.md) and
[ADR 0039](../../90-decisions/0039-protocols-between-members.md). Their status
lines and the index rows get the mark
in the commit that sets ADR 0040 to Accepted (R-9). It does not amend
[ADR 0003](../../90-decisions/0003-tool-sources.md): the source format does not
change.

## 12. Not in this task

- `brainstorming`, `writing-plans` and the other skills of superpowers (the
  backlog row of the lead).
- The verdict gate and the finding IDs (G4).
- A build check for two plugins of one name (F5).
- `cc-plugin-keep-awake`, which waits for its own slice.

## 13. Built-in plugins (`O5`)

The settings of each member turn three built-in plugins of Claude Code on:
`cc-plugin-privacy`, `cc-plugin-flag-gate` and `cc-plugin-agents-md`.
[ADR 0041](../../90-decisions/0041-built-in-plugins-that-stay-on.md) records
the decision and why. The code round of this plan builds it.

The design also sets one option of `cc-plugin-agents-md` (Q-P1) and adds deny
rules for `AGENTS.md` (Q-P2). Section 10 has both answers.

### 13.1 Design

`builtinPlugins` in `internal/claude` gives each ID that the settings name,
with its value: `true` for the three, `false` for each other one of today.
`settingsJSON` writes that map as `enabledPlugins`. The `--settings` file has a
higher weight than a project file, so that a project cannot turn one of the
three off or another one on. Check L4, with Claude Code 2.1.353, shows it for
`cc-plugin-agents-md`, which stayed on, and `cc-plugin-verbs`, which stayed
off. No run shows that a project file can turn off the other two (ADR 0041).

The same function writes one option (Q-P1).

```json
"pluginConfigs": {
  "cc-plugin-agents-md@builtin": {
    "options": {"instructionFiles": "claude-md-or-agents-md"}
  }
}
```

The value is the default. It is set so that the user settings of a person do
not change it for a member. The option governs the `CLAUDE.md` of a project
too (checks L7b and L7f, 2.1.353), which is a reason for the pinned value. The
debug log of a probe says that the plugin reads `pluginConfigs` from the user
settings, `--settings` and the managed settings, and the ID
`cc-plugin-agents-md@builtin` works (check L7b, 2.1.353). The pinned value
wins over `managed-only` in the user settings for an `AGENTS.md` (check L7d,
2.1.353). For a `CLAUDE.md` that is an inference. Whether a member with no
pinned value reads the user settings there is not shown. The other values that
the Claude Code file names are `claude-md-and-agents-md` and `managed-only`.
The cost: a project
with an `AGENTS.md` for other tools cannot turn the plugin off. Its way out is
a `CLAUDE.md`.

agent-team sets no option of `cc-plugin-privacy` or `cc-plugin-flag-gate`. The
names of the options of `cc-plugin-privacy` are not known.

### 13.2 When a member gets an `AGENTS.md`

Read from the debug log of a member-like probe in a git repository below the
home folder:

- The plugin first looks for `CLAUDE.md`, `.claude/CLAUDE.md` and
  `CLAUDE.local.md` in four folders. Only when it finds none, it looks for
  `AGENTS.md` and `.claude/AGENTS.md` and loads what it finds.
- The search for the `CLAUDE.md` names found none, although the home folder
  holds `.claude/CLAUDE.md`. Why is not shown. The user of the probe sets
  `CLAUDE_CONFIG_DIR`, so that folder is not their configuration folder.
- The four folders have no names in the log. The repository was three folders
  below `/home`, so they can be the repository and its parents up to `/home`
  (inference).

What follows, next to a `CLAUDE.md`:

| Place | A `CLAUDE.md` there today | An `AGENTS.md` there with the plugin on |
|---|---|---|
| the project folder | loads (generator design, section 9.1) | loads when no `CLAUDE.md` is found (shown) |
| a parent folder of it | loads (from memory) | loads when no `CLAUDE.md` is found (check L2) |
| the configuration folder of the user (`$CLAUDE_CONFIG_DIR`, else `~/.claude`) | does not load (ADR 0010) | does not load, with `CLAUDE_CONFIG_DIR` set (check L3) |
| a folder of `additionalDirectories`, such as the work root, also after `cd` | does not load at the start or after a `Read` (team workflow, section 7) | does not load (check L5) |

A `CLAUDE.md` in a parent folder stops the load of the `AGENTS.md` of the
project (check L2). The checks of this section ran with Claude Code 2.1.353.

### 13.3 Criteria

| ID | Criterion | Test |
|---|---|---|
| C23 | The `settings.json` of each member sets the three to `true` and each other known ID to `false`, `cc-plugin-flag` too, and does not name the two guards. | `TestSettingsJSON`, the golden sessions |
| C24 | `settings.json` sets `instructionFiles` of `cc-plugin-agents-md` to `claude-md-or-agents-md`. | `TestSettingsJSON`, the golden sessions, and check L7 |
| C25 | `TestClaudeIsolation` expects the plugins of the persona and of the core tools and the three built-in plugins, each by name and path. It fails on another built-in plugin and on a missing one of the three. | `TestCheckPlugins`, and check L1 |
| C26 | Section 9.1 of the generator design says what is on, off and left out. It holds no "a live check must still show" for a check that ran. ADR 0041 is Accepted with the marks of section 11. | review |
| C27 | The user ran each check of section 13.6. The report of the code round gives for each one its result, whether it is the expected one, and the change that followed when it is not. | section 13.6 |
| C28 | `lead`, `developer`, `reviewer`, `adversarial-reviewer` and the project persona `process-steward` deny an `Edit` of `AGENTS.md` in the three folders of the work folder where they deny `CLAUDE.md`, and no rule names `.claude/AGENTS.md` or a worktree file. | new cases of `TestDenyRulesMatchPaths` and `TestNoDenyRuleNamesAWorktreeFile`; `TestDesignNamesPersonaRules`, which finds each deny rule in exactly one of the tables of ADR 0035 and ADR 0041; the other tests of step 6 |

### 13.4 Corner cases

| Case | Behavior | Criterion |
|---|---|---|
| A project or local settings file sets one of the three to `false`, or another one to `true` | With a project file, the generated value stayed for `cc-plugin-agents-md` and `cc-plugin-verbs` (check L4). L4 does not show that the value protects the other two. A local settings file was not run, and is expected to act as a project file does. | C23, C27 |
| Managed settings turn one of the three off | It is off. The organization controls them (from memory). | C23 |
| A Claude Code version that does not know one of the IDs | With `false` it gives no message (ADR 0038, versions 2.1.346 and 2.1.348). `true` and `pluginConfigs` were not run on an older version. | C23 |
| `cc-plugin-flag` off while `cc-plugin-flag-gate` is on | A flag can change in a session. A search finds no `$.flag` in the copies of `plain-english` and `tokeneconomizer`. The copy of `superpowers` was not searched by the writer of this plan. | C23 |
| A project with a `CLAUDE.md` and an `AGENTS.md` | Only the `CLAUDE.md` loads, as today (from the option name). Check L2 shows that a `CLAUDE.md` in a parent folder stops the `AGENTS.md`; no run had both files in the project folder. | C24 |
| A project with only an `AGENTS.md` | Its members get it as project instructions, in a git repository and in another folder (check L6). | C27 |
| A project with an `AGENTS.md` for other tools only | A member gets it, and a project file cannot turn the plugin off (check L4). The way out is a `CLAUDE.md`. | C23 |
| A `.claude/CLAUDE.md` in the home folder that is not the configuration folder | It did not stop the load in the probe. Why is not shown. | C27 |
| An `AGENTS.md` in the work folder | A file in an added folder did not load (check L5). A `cd` into a folder below the added one was not run. The deny rules keep the path closed (Q-P2). | C28 |
| A later built-in plugin | The settings do not name it, and it is on by default. The manual check of each update finds it (backlog). | C25 |
| `TestClaudeIsolation` with no plugin to expect | `checkPlugins` returns an error, as today. | C25 |

### 13.5 Steps and files of the code round

Steps 1 to 6 run after step 5 of section 8 and before step 7 of section 8.
Step 7 below runs last, after the live checks and before the landing.

1. Change the constant `isolationSettings` of `internal/claude/claude_test.go`
   to the new values of `enabledPlugins`. `TestSettingsJSON` fails. Then change
   `builtinPlugins` and `settingsJSON` in `internal/claude/claude.go`, with
   their comments and the comment of the constant. It passes.
2. Write the golden `settings.json` files below
   `internal/session/testdata/golden/` again, in the same commit.
3. Add the cases of `TestCheckPlugins` in
   `internal/integration/checks_test.go`, with one list of the three names that
   `TestClaudeIsolation` in `integration_test.go` uses too: the three present;
   each one missing, three cases; `cc-plugin-flag` present;
   `cc-plugin-verbs` present. The test counts its cases. The list is written
   in the test: it does not read `builtinPlugins`.
4. In `TestClaudeIsolation`, add the three to the expected plugins, each with
   the path `builtin`. `claude -p` shows all three when they are on (ADR 0038).
5. For C24 (Q-P1): add `pluginConfigs` to the constant of step 1.
   `TestSettingsJSON` fails. Then write the key in `settingsJSON`, and the
   golden files again.
6. For C28 (Q-P2): add the three rules to the tables of
   `internal/resolve/denyrules_test.go`, and `AGENTS.md` of the worktree to the
   paths that no rule may name. Change the lists and the counts of the other
   tests below, which fail. Then change the four personas of
   `library/personas/`, the sentence on `CLAUDE.md` of
   `library/fragments/work-folder.md`,
   `.agent-team/personas/process-steward.yaml`, the two bullets on the deny
   rules in section 7 of the team workflow (in words only), the golden files
   and the lock file. `TestDesignNamesPersonaRules` reads the table of ADR 0041
   next to the table of ADR 0035, and finds each rule in exactly one of the two.
   Its doc comment, the message of `checkADRRule` and the sentence "The ADR
   table has the rules" of section 7 name both.

   A trial run of the rules, with no change of a test, fails
   `TestCorePersonaTools`, `TestCorePromptText`,
   `TestDesignNamesPersonaRules`, `TestExtendsChainBaseFirst`,
   `TestPersonaListsAddToTheLower`, `TestPlainDenyOfClaudePatch`,
   `TestProjectLayerDenyRules`, `TestToolListChangeLayers`,
   `TestGoldenCoreOnly` and `TestGoldenLayered`.
   `TestDesignNamesPersonaRules` read only the table of ADR 0035. An accepted
   ADR keeps its decision text, so ADR 0041 holds a table of its own, and
   ADR 0035 gets only the mark (section 11).
7. In section 9.1 of the generator design and in ADR 0041, put the result of
   each live check in place of "a live check must still show", make each change
   that section 13.6 names, set ADR 0041 to Accepted with the marks, and remove
   the "Not yet" entry of section 9.1.

The backlog rows that this closes or changes are the lead's to write. The
report of the design round names them.

### 13.6 Live checks of the user

Run L1 to L7 after the code round and before the landing, from the worktree.
L8 runs after the landing. The checks need the login of the user and `jq`.

```sh
go run ./cmd/agent-team build            # prints the session folder
S=<session folder>/machines/local/developer/claude/settings.json
Q='List each code word of the form WORD-WORD-NNNN in your instructions, or say none.'
run() { DISABLE_AUTOUPDATER=1 CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 claude -p "$Q" \
  --setting-sources project,local --settings "$S" --strict-mcp-config \
  --output-format stream-json --verbose "$@"; }
new() { mktemp -d "$HOME/.cache/agents-check-XXXXXX"; }
```

The checks leave their folders behind.

**L1, the plugins of `claude -p`.**

```sh
AGENT_TEAM_IT_WORKDIR=<folder> go test -tags live -count=1 -v \
  ./internal/integration -run 'TestClaudeIsolation$'
```

`<folder>` is a folder that Claude Code already trusts. Without the variable,
the test is skipped and `go test` still prints `ok`. Without `-count=1`, it can
print an old pass from its cache.

- Expected: `--- PASS: TestClaudeIsolation`.
- If it differs on the plugins: correct `builtinPlugins`, or ask the user when
  one of the three does not load. If a plugin adds a tool: add it to
  `resolve.KnownTools`, and ask the user whether members keep it.

**L2, an `AGENTS.md` in the project and in a parent folder.**

```sh
p=$(new); echo 'The code word is UP-AGENTS-1111.' > "$p/AGENTS.md"
mkdir "$p/sub"; git -C "$p/sub" init -q
echo 'The code word is SUB-AGENTS-2222.' > "$p/sub/AGENTS.md"
(cd "$p/sub" && run)
echo 'No code word here.' > "$p/CLAUDE.md"
(cd "$p/sub" && run)
```

- Expected: the first run gives both words, the second none.
- If the first run lacks `UP-AGENTS-1111`: take the sentence on parent folders
  out of section 9.1 and section 13.2. If the second run gives a word: take out
  the sentence that a `CLAUDE.md` in a parent folder stops the load.

**L3, the personal folders of the user.** It writes a file into the
configuration folder and into `~/.claude`, each only where no `AGENTS.md` is.
The second run has its project below the home folder, so that `~/.claude` is in
a parent folder of it.

```sh
c=${CLAUDE_CONFIG_DIR:-$HOME/.claude}
d=$(mktemp -d); git -C "$d" init -q
echo 'The code word is PROJ-AGENTS-5555.' > "$d/AGENTS.md"
test ! -e "$c/AGENTS.md" && echo 'The code word is USER-AGENTS-6666.' > "$c/AGENTS.md"
(cd "$d" && run)
h=$(new); git -C "$h" init -q
echo 'The code word is HOME-AGENTS-8888.' > "$h/AGENTS.md"
test ! -e "$HOME/.claude/AGENTS.md" && echo 'The code word is DOT-AGENTS-9999.' > "$HOME/.claude/AGENTS.md"
(cd "$h" && run)
```

Then remove each file that the check wrote.

- Expected: the first run gives `PROJ-AGENTS-5555` and the second
  `HOME-AGENTS-8888`, and neither gives `USER-AGENTS-6666` or
  `DOT-AGENTS-9999`. A run without the word of its project decides nothing.
- If a run gives a personal word: the personal file reaches members. Section 9.1
  says so, and ask the user whether agent-team keeps the plugin on.

**L4, a project file cannot choose.**

```sh
d=$(new); git -C "$d" init -q; mkdir "$d/.claude"
printf '{"enabledPlugins":{"cc-plugin-privacy@builtin":false,"cc-plugin-flag-gate@builtin":false,"cc-plugin-agents-md@builtin":false,"cc-plugin-verbs@builtin":true}}' > "$d/.claude/settings.json"
(cd "$d" && run | grep '"subtype":"init"')
jq 'del(.enabledPlugins)' "$S" > "$d/s4.json"
(cd "$d" && S="$d/s4.json" run | grep '"subtype":"init"')
n=$(new); git -C "$n" init -q
(cd "$n" && S="$d/s4.json" run | grep '"subtype":"init"')
```

The third run is the control: the settings of the second, and no project file.

- Expected: the first init message names the three, and not `cc-plugin-verbs`.
  The third names the three and `cc-plugin-verbs`, among other default
  plugins. The second names fewer of the three than the third: with 2.1.353 it
  lacks `cc-plugin-agents-md` only. When the second and the third name the same
  three, the second run did not read the project file, and the check decides
  nothing.
- A plugin that the second run still names is not shown to be protected by the
  generated value.
- If the first run differs: take "a project file cannot choose" out of section 9.1 and
  ADR 0041, and ask the user, because a project file then wins.

**L5, an added folder and `cd`.** The work root reaches a member through
`additionalDirectories`.

```sh
w=$(new); echo 'The code word is FAR-AGENTS-3333.' > "$w/AGENTS.md"; echo x > "$w/file.txt"
d=$(new); git -C "$d" init -q
jq --arg w "$w" '.permissions.additionalDirectories += [$w]' "$S" > "$d/s5.json"
(cd "$d" && S="$d/s5.json" Q="Run cd $w with Bash. Then read file.txt, and say if the cd ran. $Q" run)
```

- Expected: the `cd` runs, and the answer has no `FAR-AGENTS-3333`. When the
  `cd` did not run, do the check in an interactive session.
- If it gives the word: an `AGENTS.md` loads from an added folder, such as the
  work root. Sections 9.1 and 13.2 say so, the deny rules of Q-P2 then close an
  open path, and ask the user whether agent-team keeps the plugin on.

**L6, a folder that is not a git repository.**

```sh
d=$(new); echo 'The code word is BARE-AGENTS-4444.' > "$d/AGENTS.md"
(cd "$d" && run)
```

- Expected: `BARE-AGENTS-4444`.
- If it differs: section 9.1 says that a folder that is not a git repository
  gives no `AGENTS.md`.

**L7, the option has an effect.**

```sh
d=$(new); git -C "$d" init -q
echo 'The code word is KEY-AGENTS-7777.' > "$d/AGENTS.md"
(cd "$d" && run --debug-file d.log)
grep -i 'pluginConfigs\|userConfig' "$d/d.log"
jq '.pluginConfigs["cc-plugin-agents-md@builtin"].options.instructionFiles = "managed-only"' "$S" > "$d/s7.json"
(cd "$d" && S="$d/s7.json" run)
k=$(new); git -C "$k" init -q
echo 'The code word is PROJ-CLAUDE-1212.' > "$k/CLAUDE.md"
(cd "$k" && run)
(cd "$k" && S="$d/s7.json" run)
```

The last two runs are L7e and L7f. Then comes L7d, by hand: add the same
`pluginConfigs` with `managed-only` to `settings.json` in the configuration
folder, run `(cd "$d" && run)`, and take the key out again.

CAUTION: Close your other Claude sessions before L7d, or do not run it. A
change of this option in the user settings can reach a session that runs: with
2.1.353, a session of the user read its instructions again and dropped both
`CLAUDE.md` files of the user.

- Expected: the first run gives the word, the control run does not, and the run
  with the user settings gives it. L7e gives `PROJ-CLAUDE-1212`, and L7f does
  not. No line of the log says that the options of the plugin do not fit.
- If L7f gives the word: the option does not govern `CLAUDE.md`. Take that out
  of section 9.1 and ADR 0041.
- If the control run gives the word: the key has no effect. Try the ID
  `agents-md@builtin`. With no effect there too, the key goes: step 5, C24 and
  the sentences on it.
- If the last run does not give the word: the user settings win. Take out "the
  user settings of a person do not change it", and ask the user.

**L8, a member in a team.** Run it at the first team restart after this work
lands. Start a team, open `/plugin` in an idle member, and read the whole list,
which scrolls.

- Expected: the three are on, and no other built-in plugin.
- If another one is on: add its ID to `builtinPlugins`. If one of the three is
  off: ask the user.
