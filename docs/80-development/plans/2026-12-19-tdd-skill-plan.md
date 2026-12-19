# Plan: three superpowers skills in the core and the stricter red run rule

Date: 2026-12-19. Branch: `task/2026-12-19-tdd-skill`, from `3d24a14`. Round 1
of the task is this plan, the design pages and
[ADR 0040](../../90-decisions/0040-superpowers-skills-and-test-first.md)
(Proposed). Round 1 writes no code. An adversarial reviewer judges the design,
and the owner answers the questions of section 10, before the code (O4). The
code round starts after a rebase onto the protocols task, when that task has
landed. The texts of this plan are for that order. Section 7.3 lists what
differs if this task lands first.

Each text of this plan that depends on an open question uses the recommended
answer and names the question (`Q1` to `Q7`).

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
| O1 | Three skills, `test-driven-development`, `systematic-debugging` and `verification-before-completion`, with no hook. `brainstorming` and `writing-plans` get a backlog row. | C1 to C6 |
| O2 | The capability is on the core personas `lead` and `developer` only. The docs name the risk that a project persona with its own `capabilities` list loses it without an error. | C7 to C9 |
| O3 | The stricter red run rule, with exceptions that the lead approves. "Your human partner" in the skill is the lead. | C10 to C17 |
| O4 | An adversarial design verdict before any code, and the findings and questions to the owner first. | C19 |

## 3. Acceptance criteria and the tests that prove them

The names of the tests are the names that the code round gives them.

| ID | Criterion | Test (package) |
|---|---|---|
| C1 | The core declares the source `superpowers`: `git`, `track: releases`, `min` and `tested` `v7.1.0`. | `TestCoreSources`, changed (`internal/library`) |
| C2 | The prepared copy holds the plugin manifest, `LICENSE` and the three skill folders, and no other file. | `TestPrepareInclude` (`internal/sources`), with a fixture repository that also has a fourth skill, `hooks/` and a `commands/` folder |
| C3 | An `include` entry that matches nothing fails the preparation, names the source, the entry and the version, and `update` keeps the lock file. A file entry that names a folder, and the reverse, match nothing. | `TestPrepareIncludeMissing` (`internal/sources`), and one case of the failed update test (`internal/locking`) |
| C4 | A source with no `include` has the same prepare hash as before, so no `lock` moves it. | `TestPrepareHashNoInclude` (`internal/sources`), with a hash written in the test |
| C5 | The schema accepts `include` on a git source only, and refuses an empty list and a bad path. | cases in the library schema tests and in the spec tests |
| C6 | The real source gives the three skill folders, no `hooks/` folder, and a manifest that declares no component (`hooks`, `mcpServers`, `commands`, `agents`). `find-polluter.sh` keeps its mode. | the checks of `superpowers` in `internal/sourcescheck` (`make sources-check`) |
| C7 | `lead` and `developer` of the core have the capability, and no other core persona has it. Each gets the plugin and the three allow rules. | `TestSuperpowersMembers` (`internal/resolve`), over the core members |
| C8 | A persona layer that sets its own `capabilities` list loses the capability, and the build passes. | `TestSuperpowersLostByList` (`internal/resolve`) |
| C9 | The docs name that risk. | read of section 7.6 of the generator design (no test) |
| C10 | `red-run.md` holds the cases of section 4.4, each one time. | `TestCodingWorkflowRedRun` and `redRunCases`, changed |
| C11 | Step 1 and step 2 of the coding workflow ask for a run before the change and a passing run after it. | `TestCodingWorkflowRedRun`, changed |
| C12 | The rubric ranks a missing run, code before its test, and an exception with no approval as P1, and a missing reason line as P2. | `TestRubricRedRun`, with the new sentences |
| C13 | Check 10 of the definition of done asks for each quoted run or the reason line, and states no case. | `TestDefinitionOfDone` |
| C14 | The developer prompt names the skill, says who "your human partner" is, and says what to do with no skill. The lead prompt does the same for its two skills. | `TestSkillPrompts` (`internal/resolve`) |
| C15 | The developer and the lead prompt have the skill rule one time, and no reviewer has it. | `TestSkillPrompts` |
| C16 | The approval path is in one protocol, `red-run-exception`, with the roles `lead`, `developer` and `reviewer`, each one time in its member prompt. | `TestCoreProtocols`, `TestContractRules` |
| C17 | A team with a member of the role `developer` or `reviewer` of that protocol and no `lead` role fails with the role error. | cases of the role need tests (`internal/resolve`) |
| C18 | A stale lock file of an older agent-team fails `build` with the core changed error, and `lock` adds `superpowers` at `v7.1.0`. | the lock tests that exist, over a lock with no `superpowers` |
| C19 | No code before the design verdict and the answers of the owner. | the log of the lead |
| C20 | `make check` and `make sources-check` pass, the golden sessions change only by the plugin, the rules and the texts, and each changed prompt is shown before and after. | `agent-team explain --member <member>` for `lead`, `developer`, `reviewer` |

## 4. Design

### 4.1 How the prepared copy gets three skills (A1)

Upstream `v7.1.0` has 31 entries at its root and 15 skill folders
(`git ls-tree --name-only v7.1.0` and `git ls-tree --name-only v7.1.0 skills/`).
The copy needs `.claude-plugin/plugin.json`, `LICENSE` and nine files in three
skill folders.

| Way | How | A newer release adds a skill or a folder | A newer release renames or removes | Cost |
|---|---|---|---|---|
| A. A long `exclude` list | Leave out each other root entry and each other skill, about 40 entries. | **It comes in without a sign.** A new skill, or a new `commands/`, `agents/` or `.mcp.json`, goes to the members. | `update` fails for each removed entry, also one that does not matter, such as a folder of `docs/`. | No code. The list breaks often, and it does not keep O1. |
| B. `path` with `add` and `exclude` | `path: .claude-plugin`, `add` the manifest, `LICENSE` and the three folders, `exclude` the two files that `path` copied to the root. | It does not come in. | `update` fails when an added entry, or `marketplace.json`, is gone. | No code. The recipe reads as if `.claude-plugin` were the tool. It uses `add` for folders, and the design says `add` is for files. |
| C. A new key, `include` | The recipe lists the paths that the copy gets. | It does not come in. | `update` fails when an included entry is gone. | A new key in the source format: schema, spec, preparation, hash, docs and tests. |

A probe in a scratch copy of the repository prepared `v7.1.0` from a local
clone with recipe B. The copy held the eleven files of the list above, and
`find-polluter.sh` kept its mode `0755`. An `add` entry that upstream lacks
failed with `superpowers: statat skills/renamed-upstream: no such file or
directory`. So B works with no code change.

**Recommendation: C (`Q1`).** The recipe then says what the copy holds, and no
key works against another. B is the choice if the owner wants no format change.

The recipe with `include`:

```yaml
  superpowers:
    git: https://github.com/obra/superpowers.git
    track: releases
    min: v7.1.0
    tested: v7.1.0
    include:
      - .claude-plugin/plugin.json
      - LICENSE
      - skills/systematic-debugging/
      - skills/test-driven-development/
      - skills/verification-before-completion/
```

Rules of `include`:

- Git sources only. Each entry is a path below `path`. A path that ends with
  `/` is a folder, as for `exclude`.
- With `include`, the copy gets only these entries of `path`. `add` and
  `exclude` work as before, after it.
- An entry that matches nothing fails the preparation.
- An empty list, an absolute path, a `..` part, a `\`, a path that is not clean
  and `.` fail the validation of `library.yaml`.
- The prepare hash holds `include` only when the source has it, so the recipe
  of the other sources does not change.

With a newer release: a new skill or folder does not reach a member. A removed
or renamed included entry fails `update`, and the lock file does not change.
A new file inside one of the three folders is copied. The manifest is copied as
upstream has it, so a future manifest that declares a hook or an MCP server
would give it to the members. `make sources-check` fails for that at `tested`,
and warns at the newest version. `update` does not check it, as for the other
sources.

### 4.2 Version, license and README (A2)

- `track: releases`, `min: v7.1.0`, `tested: v7.1.0`, as `plain-english` does.
  The tag `v7.1.0` is the commit `522986dabe61efd8bee711a6ffe30df679cf6195`
  (`git ls-remote --tags`).
- License MIT, `Copyright (c) 2025 Jesse Vincent` (file `LICENSE` of `v7.1.0`).
- The new row of the table "Third-party code" of `README.md`:

  `| superpowers | github.com/obra/superpowers | git, tagged releases | MIT, Copyright (c) 2025 Jesse Vincent |`

- A new sentence below the table: "agent-team takes three skills of
  superpowers (`test-driven-development`, `systematic-debugging` and
  `verification-before-completion`), its plugin manifest and its license, and
  no hook."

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

### 4.4 The texts, old and new (D2)

#### `library/fragments/red-run.md`

Old (the whole file, the same on the protocols branch):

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
  - A change of behavior: the test comes first, and no code of the change is
    written before its failing test. This holds for a new feature, a fix and
    each other change of what the code or a member does, or of what a check
    accepts, also in a prompt or a template. A test that covers the change is
    first changed to expect the new behavior, or runs and fails as it is. Else a
    test is added (for a prompt, a golden test or a text test). Code written
    before its failing test, also to explore, is removed and written again.
  - A refactoring (the code changes, its behavior does not), also the removal of
    code that nothing uses and a new version of a dependency that is to change
    no behavior: a test covers the code, and it passes before and after the
    change. When no test covers the code, add one before the change and see it
    pass.
  - A change of tests only: no run before it. A run of the new test against code
    that it must reject (a mutant) shows that the test can fail.
  - A change of docs only: no red run. The report of the change lists it with its
    reason in a few words, for example `docs only`.
  - A change of text that changes no behavior and is no refactoring (a typo, a
    rewording with the same meaning, a comment): no red run. The report lists it
    with its reason, for example `same-meaning reword`.
  - A change that no test can run (for example a CI file): the report quotes a
    run that shows the old and the new behavior, or says why no run is possible,
    and the lead approves it.
  - A tool can make files from the change, such as generated code or a golden
    file. Such a file needs no run of its own, and a golden file that is written
    again after the code is not the failing test of the change.
```

`Q2` (no run is possible), `Q3` (golden files), `Q4` (text with no change of
behavior) and `Q7` (tests only, unused code, dependency versions) change these
lines.

#### `library/fragments/review-rubric.md`

Old:

```text
Red run: a change that needs a red run by the rule below is P1 when its report
has no run and no reason that the rule allows. A change that needs none by that rule, and has no line in the
report with its reason, is P2. The rule:
```

New:

```text
Red run: a change is P1 when it needs a run by the rule below and its report has
no such run and no reason that the rule allows in its place, when its code was
written before its failing test, or when no test can run it and the lead did not
approve it. A commit with the test and without the code, at which the test
fails, shows the run too. A change that needs no run by the rule, and has no
line in the report with its reason, is P2. The rule:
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
    each quoted run, or the line with the reason.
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
2. Make the change. When step 1 ran a test, run it again after the change: it
   must pass.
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
skill to find the cause before you write the brief of the fix. Where a skill
says "your human partner", it means the user. If you do not have one of these
skills, do the step without it: run the command and read its output before you
state a result, and find the cause before you ask for a fix.
```

The lead prompt already says that the lead writes no code, and gives each code
change to a member in a brief. So a skill step that changes code goes to a
member, by the rule of `skills.md`.

#### New protocol `library/protocols/red-run-exception.md`

See section 4.6.

### 4.5 A member without the skill (A3)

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

### 4.6 The approval of an exception (A4, `Q5`, `Q6`)

An exception is a change that no test can run. The contract is between the lead,
the member that changes files and the member that reviews. Its one home is a new
protocol.

The path:

1. The member that changes files makes the change and quotes the runs, or gives
   the reason why no run is possible. It names the change in the field `OPEN` of
   its report.
2. The lead reads the report before it hands the work to a reviewer. It refuses
   an exception that a test can run, in a round file, and asks for the test. It
   approves the others.
3. The lead writes each approval in `log.md`, and in the brief that asks for
   the review or the verdict, under `REQUIREMENT SOURCES`. Each core template of
   a review or verdict brief has that field. So no template changes.
4. The reviewer reads the approval in its own brief. An exception that its brief
   does not name has no approval, and the rubric ranks it P1. A reviewer does
   not need `log.md`.

The lead can approve an exception before the work, in the field `LEAD RULINGS`
of the brief of the member that changes files. Then it names it for the
reviewer in the same way.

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

The report of a member that changes files names each change that no test can
run, with its runs or its reason. Before you give the work to a member that
reviews it, approve or refuse each one. Refuse one that a test can run: write a
round file that asks for the test. Write each approval in `log.md`. Name it,
with the report that shows it, in the brief that asks for the review or the
verdict, under `REQUIREMENT SOURCES`. You can approve one before the work, under
`LEAD RULINGS` of the brief of the member that changes files. Name it for the
reviewer in the same way.

## developer

A change that no test can run needs the approval of the lead. Name each one in
the field `OPEN` of your report, with its runs or its reason, also when the lead
approved it before the work.

## reviewer

Your brief names each change with no test that the lead approved. A change with
no test that your brief does not name has no approval.
```

`lead.yaml` includes the `lead` section, `developer.yaml` the `developer`
section, and `reviewer.yaml` and `adversarial-reviewer.yaml` the `reviewer`
section.

A consequence: a team with its own lead persona that includes the sections of
`brief-report` but not `red-run-exception.md#lead` fails to build with the role
error, when it has a core developer or a core reviewer. The error names the
file. This is the price of one home (`Q6`).

### 4.7 Statements of the skills against the rules of the core (D3)

The line numbers are of `v7.1.0`, below `skills/`. "Prompt" names the sentence
of section 4.4 that settles the point. "Skill rule" is the second and third
sentence of `skills.md`.

| Skill statement | Core rule | Which wins | Prompt |
|---|---|---|---|
| `test-driven-development/SKILL.md:24-27`: exceptions for throwaway prototypes, generated code and configuration files, when "your human partner" agrees | Red run rule: a change of configuration that a test can run is test first; generated files need no run of their own; a change that no test can run needs the approval of the lead. A prototype that is thrown away is not part of the change. | Core | Skill rule; "your human partner" sentence |
| `SKILL.md:37-45` and `:231`: code before the test is deleted | Red run rule: it is removed and written again. Operating rule 6: a member changes only what its brief gives it. | Both agree; rule 6 limits what is deleted | red run rule |
| `SKILL.md:18-22` and `:195`: refactoring is done under TDD, after green | Red run rule: a refactoring needs a test that passes before and after, and no red run | Core | red run rule |
| `SKILL.md:126`: a new test that passes at once is wrong | Red run rule: a test of a refactoring, and a test-only change, pass at once; the mutant shows that they can fail | Core | red run rule |
| `SKILL.md:183-191`: run the whole suite of the project before "done" | Coding workflow step 4: the full checks, after the linter and `/simplify` | Both agree | none needed |
| `SKILL.md:321` and `:330`: no fix without a test; no exception without "your human partner" | Red run rule: the lead approves a change that no test can run; the cases with a reason line need no approval | Core | Skill rule |
| `SKILL.md:312`: ask "your human partner" when you do not know how to test | Operating rule 6: stop and say what you need | Both agree; the partner is the lead | "your human partner" sentence |
| `writing-good-tests.md:41-51` and `:177`: no test of the text of a prompt or a document; an agent document is tested by the behavior of the agent | Red run rule: a golden test or a text test for a prompt | Core | Skill rule |
| `writing-good-tests.md:150-154`: trivial code earns no test | Red run rule: each change of behavior has a test first | Core | Skill rule |
| `writing-good-tests.md:157-160`: think of mutations | Definition of done, check 2: run each mutant and quote the failure | Core, which asks for more | definition of done |
| `writing-good-tests.md:51`: see `superpowers:writing-skills` | The member does not have that skill | Core | Skill rule, third sentence |
| `systematic-debugging/SKILL.md:74-80`: add diagnostic instrumentation; `root-cause-tracing.md:74-85`: print the stack and the environment | Design quality: no leftover debug output. Operating rule 2: no secrets in artifacts | Core | Skill rule |
| `systematic-debugging/SKILL.md:172-182`: a failing test case before the fix, a one-off script when there is no test framework | Red run rule: a test comes first | Both agree. A one-off script is the run of a change that no test can run, with the approval of the lead | red run rule; protocol |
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

### 4.8 Facts about Claude Code that no member may check (A6)

Each member may not run `claude`. The owner or the user runs these probes
before or after the code round. The copy of the three skills is made by hand
from a clone, in empty folders:

```bash
d=$(mktemp -d)
git clone -q --depth 1 --branch v7.1.0 https://github.com/obra/superpowers "$d/src"
mkdir "$d/plugin" "$d/project"
git -C "$d/src" archive HEAD .claude-plugin/plugin.json LICENSE \
  skills/systematic-debugging skills/test-driven-development \
  skills/verification-before-completion | tar -x -C "$d/plugin"
(cd "$d/project" && DISABLE_AUTOUPDATER=1 CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 \
  claude -p 'Say ok.' --setting-sources project,local --strict-mcp-config \
  --plugin-dir "$d/plugin" --output-format stream-json --verbose)
```

The command keeps the flags and variables of a member that can change what
loads. It differs from a member in these ways: it has no `--settings` file (so
the built-in plugins that agent-team turns off stay on), no system prompt file
and no tool rules. It runs with the home folder of the user, because F4 asks
what the personal setup adds. After the code round, the launch script of a
built session runs a member with each flag, and it is the better probe for F1 to
F4.

In the first message of the output (`"type":"system","subtype":"init"`):

- F1: `plugins` names `superpowers` one time, with the path `$d/plugin`.
- F2: the skills of that message hold exactly three names that start with
  `superpowers:`, and `superpowers:test-driven-development` is one of them.
- F3: no message of the output is a hook of `SessionStart` of that plugin, and
  no text of `using-superpowers` is in the context.
- F4: when the user has superpowers installed, it does not show a second time.

F5, a second plugin of the same name. Copy the plugin folder to `"$d/other"`,
and add `--plugin-dir "$d/other"` to the command. Record which copy gives the
skills and whether Claude Code warns. A project that has its own plugin folder
of the name `superpowers` gets this case.

F6, a project setting that turns on the superpowers plugin of a marketplace.
A repository can set `enabledPlugins` in `.claude/settings.json`, and
`--setting-sources project,local` reads it. Record whether a member of such a
project then gets the plugin with its `SessionStart` hook, next to the three
skills. This is a setting of the project, not of agent-team.

The fact that `--setting-sources` and `--plugin-dir` are the flags of a member
is in `internal/claude/claude.go`. The names of the fields of the init message
are from memory and from [ADR 0038](../../90-decisions/0038-built-in-plugins.md),
which names the loaded plugins there.

## 5. Rulings of this plan

| Ruling | What | Why | Cost if wrong |
|---|---|---|---|
| R-1 | The allow rules of the three skills are in the capability file, not in the persona. | They follow the capability, and no core member allows a bare `Skill`. | A persona that gets the capability also gets the rules. |
| R-2 | The capability has the name `superpowers`, the name of the source and of the plugin. | One name for one thing. | A rename changes the core, the project patches and the docs. |
| R-3 | The skill rule is a fragment that only `lead` and `developer` include. | Two personas state it, and the phrase test refuses a repeat. | A project that gives the capability to another persona adds the include. |
| R-4 | The evidence of the red run stays the quoted run of the report. A commit is accepted too. | The git workflow asks for passing checks before a commit. O3 says "commit order or a quoted red run". | A reviewer can refuse a squashed branch only when the report has no run. |
| R-5 | A new dependency version that is to change no behavior is a refactoring. Else it is a change of behavior. | The brief asks the plan to decide it. O3 does not name it, so the owner confirms it (`Q7`). | One line of the rule. |
| R-6 | A test-only change has no run before it; a mutant shows that the test can fail. | No code changes, and check 2 already asks for the mutant. The owner confirms it (`Q7`). | One line of the rule. |
| R-7 | The removal of code that nothing uses is a refactoring. | No behavior changes. The owner confirms it (`Q7`). | One line of the rule. |
| R-8 | No new field in a task template for the approval. | A project template must keep each field line of the core one, so a new field breaks project templates. | The approval is less visible in the brief. |
| R-9 | The ADRs that ADR 0040 amends get their mark in the commit of the code round that sets ADR 0040 to Accepted. | The status of ADR 0040 is Proposed now, and the rule of the docs marks an old ADR when the change is decided. This reads "in the same commit" of `.claude/rules/docs.md` as the commit that accepts the ADR. | The index is stale for one round. |

## 6. Corner cases

| Case | What happens | Test |
|---|---|---|
| Code written to explore before its test | Removed and written again (the first line of the rule). A prototype that is thrown away is not part of the change. | C10 |
| A covering test that exists | It is changed first to the new behavior, or it fails already. A refactoring: it passes before and after. | C10 |
| A rewording of a prompt with the same meaning, a typo, a comment | No red run; a reason line (`Q4`). | C10 |
| A configuration or CI file | A test first when a test can run it, else an exception. | C10, C16 |
| Generated code and golden files | No run of their own; a golden file written again is not the failing test (`Q3`). | C10 |
| A change that only removes code | A removal of behavior is a change of behavior; the removal of code that nothing uses is a refactoring. | C10 |
| A new dependency version | R-5. | C10 |
| No run at all is possible | The reason, with the approval of the lead (`Q2`). | C10, C16 |
| Commits squashed or rebased | The quoted run of the report stands. | C12 |
| A fix round that changes only tests | R-6. | C10 |
| A project patch that sets `capabilities` | The member loses the skills, and its prompt says what to do. | C8, C14 |
| A project capability or plugin folder of the name `superpowers` | The project capability wins. A project plugin folder and the source copy have different paths in the session, and F5 says what Claude Code does with two plugins of one name. | C8; probe F5 |
| A skill names a skill that the copy lacks | The skill rule of `skills.md`. | C15 |
| `find-polluter.sh` and its mode | Copied with `0755`, as upstream has it. | C6 |
| A lock file of an older agent-team | `build` fails with the core changed error; `lock` adds the source at `v7.1.0`. | C18 |
| A project that uses no core `lead` and no core `developer` | `lock` still adds and prepares the source, as for each source of the core. | C18 |

## 7. Dependents

### 7.1 Searches

Run on this branch at `3d24a14`, without `docs/80-development/plans/`, with
`sh scripts/same-kind.sh '<pattern>'`:

| Pattern | Hits outside golden files |
|---|---|
| `red[\s-]+run` | `docs/20-config-generator.md`, `docs/30-team-workflow.md` (5.2, 6, 7), `docs/80-development/40-backlog.md:98`, `docs/80-development/50-process-feedback.md:148`, ADRs 0007, 0018, 0037, `library/fragments/claude-coding.md`, `definition-of-done.md`, `review-rubric.md`, `red-run.md`, `internal/resolve/taskfiletext_test.go`, `helpers_test.go`, `fragmentorphans_test.go`, `projectlayer_test.go`, `internal/tools/scripts_git_test.go:183` (not about the rule) |
| `reason\s+line\|line\s+with\s+(the\|its)\s+reason` | `docs/30-team-workflow.md`, `docs/80-development/50-process-feedback.md:148`, ADR 0037, `definition-of-done.md`, `taskfiletext_test.go` |
| `failing\s+test\|test\s+first\|test-first` | also `.claude/rules/go-code.md:134`, `.claude/rules/quality.md:27` and `:104`, `docs/40-orchestrator.md:569`, ADR 0007, `.agent-team/feedback/lessons/I-96.md:8` |

The rules of this repository: `.claude/rules/quality.md:27` ("Write the failing
test first") and `:104` (a failing test before each fix) already ask what the
stricter rule asks, so they stay. `.claude/rules/go-code.md:134` is about
golden files that a test must not regenerate to pass, so it stays.
`docs/40-orchestrator.md:569` is a sentence about the fix flow of the
orchestrator design, and it stays. Line 45 of ADR 0007 is the reason of an
earlier decision, and the text of an accepted ADR stays. The lesson `I-96` and
`internal/resolve/denyrules_test.go:33` are about other things.

The same searches ran on a copy of the protocols branch at `710173d`. They find
the same rule files, and no new place outside the test files of
`internal/resolve` and the design pages that the branch moved. The backlog row
of this task is at line 97 there, and item 9 of the orchestrator design at
line 712. On that branch, `library/fragments/red-run.md`, `claude-coding.md`
and `review-rubric.md` are the same as on this branch (`diff` of `git show` of
each). `definition-of-done.md` differs only in check 2.

The rebase of this branch onto the protocols branch conflicts in
`docs/20-config-generator.md`, `docs/80-development/README.md` and
`docs/90-decisions/README.md`
(`git merge-tree --write-tree --name-only task/2026-12-19-protocols HEAD`). The
code round keeps both sides of each.

### 7.2 Places that change in the code round, on the protocols branch

| Place (its text on the protocols branch) | Change |
|---|---|
| `library/library.yaml`, `sources` | the source `superpowers` |
| `library/capabilities/superpowers.yaml` | new |
| `library/personas/lead.yaml`: "You lead the team." and the include lines at the end | `capabilities`, the lead text of section 4.4, the include of `skills.md` and of `red-run-exception.md#lead` |
| `library/personas/developer.yaml`: `{{include "protocols/brief-report.md#developer"}}` | `capabilities`, the developer text, the includes of `skills.md` and of `red-run-exception.md#developer` |
| `library/personas/reviewer.yaml`: `{{include "protocols/review-round.md#reviewer"}}` | the include of `red-run-exception.md#reviewer` |
| `library/personas/adversarial-reviewer.yaml`: the include of `fragments/review-rubric.md` | the same include |
| `library/fragments/red-run.md`, `review-rubric.md`, `definition-of-done.md`, `claude-coding.md`, `skills.md` (new) | section 4.4 |
| `library/protocols/red-run-exception.md` | new (section 4.6) |
| `internal/sources/spec.go` (`Spec`, `specDoc`, `PrepareHash`), `prepare.go`, `internal/schema/schemas/library.json` | `include` |
| `internal/testutil/sourcecore.go` (`FixtureCore`) | a fixture source `superpowers` with a fourth skill, `hooks/` and `commands/` |
| `internal/sourcescheck/sourcescheck_test.go` | the checks of C6 |
| `internal/resolve/taskfiletext_test.go` (`redRunCases`, `TestCodingWorkflowRedRun`, `rubricP1`, `rubricP2`, `checkDoneFragment`), `helpers_test.go`, `fragmentorphans_test.go` (`wantCore` 17 to 21: `skills.md` and three role sections), `coreprotocols_test.go` (a third protocol), `contractrules_test.go`, `phrases_test.go` if it finds a repeat | the new texts |
| `internal/library/sources_test.go` (`TestCoreSources`) and `internal/resolve/persona_test.go` (the allow lists of the core members) | the source and the allow rules |
| `internal/session/session_test.go` (the effective tool and plugin lists), `internal/session/testdata/golden/`, `internal/integration/integration_test.go` (the plugin names of a member), `cmd/agent-team/main_test.go` (`TestCoreLibraryEmbedded`) | the plugin, the rules and the new files |
| `.agent-team/agent-team.lock` | `agent-team lock` (trial `I-98` of this repository) |
| `README.md`, table "Third-party code" | section 4.2 |
| `docs/20-config-generator.md`, section 7.9, table "The core protocols" | a row for each role of `red-run-exception` |
| `docs/80-development/50-process-feedback.md:148` | "the quoted run" becomes "each quoted run" |
| `docs/80-development/40-backlog.md:98` | narrowed to the skills that stay (the lead writes it) |

Progress lines that the landing makes stale: the backlog row at
`docs/80-development/40-backlog.md:98`, item 9 of section 7 of
`docs/40-orchestrator.md`, and the line of ADR 0037 that says that loading a
test-driven-development skill is a later task. ADR 0037 keeps its decision
text; its status line gets the mark (R-9).

For each change under `library/`, the code round shows the merged prompt of
`lead`, `developer` and `reviewer` before and after
(`agent-team explain --member <member>`), and checks the General core rule.

### 7.3 When this task lands first

Then no protocol and no `mutants.md` exist. These places differ:

- The three role texts of section 4.6 go into `lead.yaml`, `developer.yaml`
  and `review-rubric.md` as paragraphs, not a protocol. The rubric then holds
  "Your brief names each change with no test that the lead approved".
- No team gets a new role error.
- `wantCore` of `fragmentorphans_test.go` goes from 9 to 10, and no
  `coreprotocols_test.go` change is needed.
- Section 7.9 of the generator design has no row to add.
- The lead lines that the developer and lead text refer to stay as they are
  on `main`.

The protocols task then has to move the three paragraphs into the protocol.
The lead ruled that the code round waits for the protocols task, so this
section is the fallback.

## 8. Steps of the code round

Each step starts with its failing test, and quotes its output.

1. `include` in the source format: C3, C4, C5, then C2. Change
   `spec.go`, `prepare.go` and the schema.
2. The fixture source and the source declaration: C1, C18.
3. The capability and the personas: C7, C8.
4. The red run rule, the rubric, check 10 and the coding workflow: change the
   text tests first (C10 to C13), then the fragments.
5. The skill texts: C14, C15.
6. The protocol and its includes: C16, C17.
7. `make sources-check` checks: C6. It needs the network.
8. The golden sessions, `README.md`, the lock file and the docs status lines.
   C20.

## 9. Files of round 1

- this plan;
- [ADR 0040](../../90-decisions/0040-superpowers-skills-and-test-first.md) and
  its row in the ADR index;
- `docs/25-tool-sources.md`, `docs/20-config-generator.md`,
  `docs/30-team-workflow.md`, with their status lines;
- `docs/80-development/README.md`, the link to this plan.

## 10. Owner questions

| ID | Question | Options | Recommendation | Cost of a wrong choice |
|---|---|---|---|---|
| Q1 | How does the recipe name the three skills? | (a) a new key `include` in the source format; (b) no new key: `path: .claude-plugin` with `add` and `exclude` (recipe B of section 4.1); (c) a long `exclude` list | (a) | (a) later removed: a format change. (b): a recipe that is hard to read and that fails when upstream removes `marketplace.json`. (c): a new upstream skill or folder reaches members in silence. |
| Q2 | O3 names a quoted run for a change that no test can run. What when no run is possible at all? `red-run.md` allows a reason today. | (a) a reason in place of the run, with the approval of the lead; (b) not allowed: the lead asks the user; (c) a reason with no approval, as today | (a) | (b): the user gets a question for each such change. (c): an exception that no one checks. |
| Q3 | Can a golden test that covers a change count as its failing test, when the code comes first and the golden file is written again after it? | (a) no: a test fails before the code (a text test, or a golden file changed by hand where the repository allows it), and the golden file is written after; (b) yes, as today: change, see the golden test fail, write the golden file | (a) | (a) wrong: one more text test for each prompt change. (b) wrong: the code comes before its test, which O3 forbids. |
| Q4 | Does a change of text that changes no behavior (a typo, a rewording with the same meaning, a comment) stay with no red run and a reason line? O3 names only docs. | (a) yes, as today; (b) only comments and docs; a reworded prompt needs a run; (c) it needs the approval of the lead | (a) | (a) wrong: a rewording that changes behavior passes with a reason line, and a reviewer must see it. (c): an approval for each typo. |
| Q5 | When does the lead approve an exception? | (a) after the work, when it reads the report, and before the reviewer; the lead can also approve before; (b) only before the change: the member asks first and waits | (a) | (a) wrong: the member makes a change that the lead then refuses, and does it again with a test. (b): each CI change stops the member for one round. |
| Q6 | Where does the approval contract live? | (a) a new protocol `red-run-exception`; (b) sections of `brief-report` and a sentence in the rubric | (a) | (a): a project lead persona of its own must include one more section, or the team fails to build. (b): the contract has two homes. |
| Q7 | O3 does not name a change of tests only, the removal of code that nothing uses, or a new dependency version. Which case does each one get? | (a) tests only: no run before, a mutant; unused code and a version with no change of behavior: a refactoring; (b) each one is a change that no test can run first, with the approval of the lead | (a) | (a) wrong: a removal or an update that changes behavior passes with no failing test. (b): an approval for each small change. |

## 11. When the older ADRs get their mark

ADR 0040 amends [ADR 0003](../../90-decisions/0003-tool-sources.md) (the source
format, if `Q1` is (a)), [ADR 0007](../../90-decisions/0007-core-developer-persona.md),
[ADR 0010](../../90-decisions/0010-team-workflow.md),
[ADR 0018](../../90-decisions/0018-review-rules-in-core.md),
[ADR 0037](../../90-decisions/0037-task-file-templates.md) and ADR 0039, which
is on the protocols branch. Their status lines and the index rows get the mark
in the commit that sets ADR 0040 to Accepted (R-9).

## 12. Not in this task

- `brainstorming`, `writing-plans` and the other skills of superpowers (the
  backlog row of the lead).
- The verdict gate and the finding IDs (G4).
- A build check for two plugins of one name, and a setting that turns off a
  marketplace plugin of superpowers (F5, F6).
