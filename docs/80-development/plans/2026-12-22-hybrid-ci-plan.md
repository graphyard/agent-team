# Plan: hybrid CI

Date: 2026-12-22. Branch: `task/2026-12-22-hybrid-ci`. The base is `f5fdaf1a`
(`origin/main`). The first commit of the branch, `1212c8e8`, adds the item
`B-219` for the signed proofs.

Design pages: [static analysis](../10-static-analysis.md) ("Where the checks
run" and section 5). Decision record that this plan amends:
[ADR 0006](../../90-decisions/0006-tool-source-follow-ups.md).

## 1. Goal

Move the macOS checks into a new workflow that only a person starts. Run the
scheduled Linux checks one time each week. Keep the checks of each push as they
are. Add a test of the workflows, a section of `CLAUDE.md` and an ADR. This is
one deliverable.

The owner decided on 2026-12-22:

- The scope above. Each start of `platforms.yml` goes through the owner,
  because of cost.
- The `sources` run on Linux moves from each day to each week: "accepting that
  a broken upstream release can go unseen for up to a week".
- The owner starts `platforms.yml` one time after the push of the landing to
  GitHub. The task is done when that run is green.

Not in this task: the signed proofs (`B-219`), one script for the tested note
(`B-001`), more macOS checks than today (`B-091`), a new job of `ci.yml`, and
Windows.

## 2. Acceptance criteria

`W` is `internal/tools/workflows_test.go`, a new file.

| ID | Criterion | Files | Test that fails first |
|---|---|---|---|
| T1 | `platforms.yml` has the macOS checks of today, starts only by hand and does not read the tested notes. `scheduled.yml` has one weekly run on Linux: `make sources-check`, `vuln` and `links`. | `platforms.yml` (new), `scheduled.yml` | `TestWorkflows` (W): the folder has no `platforms.yml`, and the outline of `scheduled.yml` differs |
| T2 | `ci.yml` keeps Linux on each push and pull request, with the skip by a tested note. | none: `ci.yml` does not change | `TestWorkflows` passes for `ci.yml` before the change. Its control runs are the mutants M15, M16, M21, M22 and M32 to M42 |
| T3 | A test fails when a workflow can start a job off Linux with no person, when a trigger or a runner changes, or when the skip is lost. | W, `timing_test.go`, `internal/tools/go.mod` | `TestOnlyAStartByHandLeavesLinux` names the job `macos` of today's `scheduled.yml`. The fixture tests of section 3.3 fail while their functions have no body |
| T4 | One section of `CLAUDE.md` says where each CI check runs, when a person starts `platforms.yml`, that each start needs the owner, and what a billing refusal looks like. | `CLAUDE.md` | none: docs only. Check: `git grep -c '^## CI$' -- CLAUDE.md` finds no line on the base and `1` after |
| T5 | An ADR records the end of the macOS run of each day and the weekly Linux run, with the accepted cost. No text of the docs promises a run each day. | ADR 0048, ADR 0006 (status line), the texts of section 3.6 | none: docs only. Check: the search of section 3.6 |
| T6 | A backlog item holds the signed proofs, with the decision of the owner on a full run for 5% of the proofs of the team. | `B-219.md` | Done on the start tip: `git log -1 --format=%h -- docs/80-development/backlog/B-219.md` prints `1212c8e8` |
| T7 | After the push to GitHub, the owner starts `platforms.yml` one time, and the run is green. | none | Only a run on GitHub can show it. The owner runs the commands of section 6 |

## 3. Design

### 3.1 The workflows

`ci.yml` does not change. Its events stay `push` and `pull_request`, each of its
five jobs stays on `ubuntu-latest`, and its comments stay true.

`.github/workflows/platforms.yml`, new:

```yaml
# The checks of macOS, which only a person starts. The "CI" section of
# CLAUDE.md says when to start it.
name: Platforms

on:
  workflow_dispatch:

permissions:
  contents: read

jobs:
  # macOS is a supported platform. The tests run without the coverage
  # ratchet, because its baseline comes from Linux. The job does not read the
  # tested notes: a person who starts it wants the checks to run.
  macos:
    runs-on: macos-latest
    # A run takes a few minutes. The limit stops a run that hangs.
    timeout-minutes: 20
    env:
      # As in the Makefile; a test compares the two.
      TIMING_TEST: ^TestBuildUnder200ms$
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version-file: go.mod
          cache-dependency-path: go.sum
      - run: go test -race -shuffle=on -skip "$TIMING_TEST" ./...
      # The timing test runs alone, as in make test: tests that run at the same
      # time distort it. It also runs after a failed test, so that the time of
      # the build is always in the log.
      - if: success() || failure()
        run: go test -race -count=1 -v -run "$TIMING_TEST" ./internal/session/
      # A failed test does not hide the result of the sources on macOS.
      - if: success() || failure()
        run: make sources-check
```

`.github/workflows/scheduled.yml`, the whole new file:

```yaml
# Scheduled checks, on Linux only. Each week: the real sources of the core
# library, new vulnerabilities and broken external links. A manual run does all
# three. platforms.yml has the checks of macOS.
name: Scheduled

on:
  schedule:
    - cron: "0 6 * * 1"
  workflow_dispatch:

permissions:
  contents: read

jobs:
  sources:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version-file: go.mod
          cache-dependency-path: go.sum
      - run: make sources-check

  vuln:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version-file: go.mod
          cache-dependency-path: internal/tools/go.sum
      - run: make vuln

  links:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - name: Check local and external links
        uses: lycheeverse/lychee-action@e7477775783ea5526144ba13e8db5eec57747ce8 # v2.9.0
        with:
          args: --no-progress --config lychee.toml './**/*.md'
```

Tried on: both texts in a scratch folder, `go tool
-modfile=internal/tools/actionlint/go.mod actionlint <two files>`, exit 0. A
control copy with `runs-on: macos-lastest` gives exit 1, `label "macos-lastest"
is unknown`.

### 3.2 Each check of today and its place

The rows are the 17 lines of
`grep -h -E '^ +(- )?run:|uses: (lycheeverse|zizmorcore)/' .github/workflows/ci.yml .github/workflows/scheduled.yml`.
Two of them (C1, C3) prepare a check and are not checks.

| ID | Workflow and job | Step | System and trigger today | After the change |
|---|---|---|---|---|
| C1 | CI, `go` | mark the cached lint binary | Linux, push and pull request | the same |
| C2 | CI, `go` | `make fmt-check lint modcheck` | Linux, push and pull request | the same |
| C3 | CI, `go` | look for a tested note | Linux, push and pull request | the same |
| C4 | CI, `go` | `make test`, unless a note matches | Linux, push and pull request | the same |
| C5 | CI, `go` | `make vuln` | Linux, push and pull request | the same |
| C6 | CI, `coverage-ratchet` | compare the baseline | Linux, push and pull request | the same |
| C7 | CI, `fuzz` | each fuzz target for 30 s | Linux, push to `main` | the same |
| C8 | CI, `workflows` | `actionlint` | Linux, push and pull request | the same |
| C9 | CI, `workflows` | `zizmor` | Linux, push and pull request | the same |
| C10 | CI, `docs` | `make mdlint` | Linux, push and pull request | the same |
| C11 | CI, `docs` | local links | Linux, push and pull request | the same |
| C12 | Scheduled, `sources` | `make sources-check` | Linux, each day 05:00 and by hand | Scheduled, Linux, **each Monday** 06:00 and by hand. Less often: owner decision, "make the daily Linux sources-check run weekly too" |
| C13 | Scheduled, `macos` | tests of the root module | macOS, each day 05:00 and by hand | Platforms, macOS, **only by hand**. Less often: owner decision, TASK GOAL (1) |
| C14 | Scheduled, `macos` | the timing test alone | macOS, each day 05:00 and by hand | the same move as C13 |
| C15 | Scheduled, `macos` | `make sources-check` | macOS, each day 05:00 and by hand | the same move as C13 |
| C16 | Scheduled, `vuln` | `make vuln` | Linux, each Monday 06:00 and by hand | the same |
| C17 | Scheduled, `links` | local and external links | Linux, each Monday 06:00 and by hand | the same |

No check is lost. C12 to C15 run less often.

### 3.3 The test of the workflows

W reads the workflows with `go.yaml.in/yaml/v3`. `internal/tools/go.sum` has it
already, and `internal/tools/go.mod` moves it from an indirect to a direct
requirement. The root module does not change. The reader refuses a file with a
second YAML document, so no job can stand where the other checks do not look.

W has four checks of the folder `.github/workflows/`:

1. **The pin** (`TestWorkflows`). It says that nothing changed. The folder holds
   exactly `ci.yml`, `platforms.yml` and `scheduled.yml`. The outline of each
   file equals the lines in the test.
2. **The runners** (`TestOnlyAStartByHandLeavesLinux`). It holds also after a
   person changes the pin. In each file, when an event other than
   `workflow_dispatch` can start the workflow, each job has a `runs-on` that is
   one text that starts with `ubuntu-`. A start by hand is the map form of `on`
   with that one key.
3. **No secret** (`TestNoWorkflowReadsASecret`). No file of the folder has the
   word `secrets`, in any case (`(?i)\bsecrets\b`). It reads each file, not a
   list of names. A token from a secret can start another workflow, and so a
   macOS job.
4. **One step runs the tests** (`TestOneStepRunsTheTests`). Of all steps of all
   jobs of `ci.yml`, exactly one runs `make` with the target `test` or `check`.
   It is the step of the job `go` with the condition of the skip. The check
   first joins each continued line with the next one, as the shell does. Then
   it removes the text between quotes, so an `echo` of the words does not
   count.

The outline has one line for each key of the file but `name` and `jobs`, one for
each job without its steps, and one for each step of these jobs: `go` of
`ci.yml` (it has the skip), `macos` of `platforms.yml`, and the three jobs of
`scheduled.yml`. A line writes its value as JSON, which quotes each text, so two
different values never give one line. A step has no version of its action, and
a script of several lines is its SHA-256 under the key `run sha256`.

What the test expects for the new files. For `ci.yml`:

```text
on: {"pull_request":null,"push":null}
permissions: {"contents":"read"}
job coverage-ratchet: {"runs-on":"ubuntu-latest"}
job docs: {"runs-on":"ubuntu-latest"}
job fuzz: {"if":"github.ref == 'refs/heads/main' && github.event_name == 'push'","runs-on":"ubuntu-latest"}
job go: {"runs-on":"ubuntu-latest"}
  step {"uses":"actions/checkout","with":{"persist-credentials":false}}
  step {"uses":"actions/setup-go","with":{"cache-dependency-path":"go.sum\ninternal/tools/go.sum\n","go-version-file":"go.mod"}}
  step {"id":"lintcache","name":"Cache the lint binary","uses":"actions/cache","with":{"key":"agent-team-lint-${{ runner.os }}-${{ hashFiles('.custom-gcl.yml', 'internal/tools/go.sum') }}","path":"bin"}}
  step {"if":"steps.lintcache.outputs.cache-hit == 'true'","name":"Mark the cached lint binary as current","run":"touch bin/agent-team-lint"}
  step {"run":"make fmt-check lint modcheck"}
  step {"continue-on-error":true,"name":"Check out the tested notes","uses":"actions/checkout","with":{"path":".tested-notes","persist-credentials":false,"ref":"refs/notes/tested"}}
  step {"env":{"NOTES_DIR":".tested-notes","SHA":"${{ github.sha }}"},"id":"tested","name":"Look for a tested note","run sha256":"7f944e94c2881cb7216ccb259ab5ae760bef89ed3ed0a2c290f422f8932656f3"}
  step {"if":"steps.tested.outputs.skip != 'true'","run":"make test"}
  step {"if":"${{ !cancelled() }}","run":"make vuln"}
job workflows: {"runs-on":"ubuntu-latest"}
```

For `platforms.yml`:

```text
on: {"workflow_dispatch":null}
permissions: {"contents":"read"}
job macos: {"env":{"TIMING_TEST":"^TestBuildUnder200ms$"},"runs-on":"macos-latest","timeout-minutes":20}
  step {"uses":"actions/checkout","with":{"persist-credentials":false}}
  step {"uses":"actions/setup-go","with":{"cache-dependency-path":"go.sum","go-version-file":"go.mod"}}
  step {"run":"go test -race -shuffle=on -skip \"$TIMING_TEST\" ./..."}
  step {"if":"success() || failure()","run":"go test -race -count=1 -v -run \"$TIMING_TEST\" ./internal/session/"}
  step {"if":"success() || failure()","run":"make sources-check"}
```

For `scheduled.yml`:

```text
on: {"schedule":[{"cron":"0 6 * * 1"}],"workflow_dispatch":null}
permissions: {"contents":"read"}
job links: {"runs-on":"ubuntu-latest"}
  step {"uses":"actions/checkout","with":{"persist-credentials":false}}
  step {"name":"Check local and external links","uses":"lycheeverse/lychee-action","with":{"args":"--no-progress --config lychee.toml './**/*.md'"}}
job sources: {"runs-on":"ubuntu-latest"}
  step {"uses":"actions/checkout","with":{"persist-credentials":false}}
  step {"uses":"actions/setup-go","with":{"cache-dependency-path":"go.sum","go-version-file":"go.mod"}}
  step {"run":"make sources-check"}
job vuln: {"runs-on":"ubuntu-latest"}
  step {"uses":"actions/checkout","with":{"persist-credentials":false}}
  step {"uses":"actions/setup-go","with":{"cache-dependency-path":"internal/tools/go.sum","go-version-file":"go.mod"}}
  step {"run":"make vuln"}
```

Each test that loops counts what it compared against a fixed number. The
three tests of the folder that loop count 3 files, so an empty folder fails.

`TestOffLinux` counts 20. "Job" means a job on macOS.

| ID | Fixture | Jobs that the function returns |
|---|---|---|
| F1 | `push` | the job |
| F2 | `pull_request` | the job |
| F3 | `schedule` | the job |
| F4 | `workflow_call` | the job |
| F5 | `workflow_run` | the job |
| F6 | `repository_dispatch` | the job |
| F7 | one event as a text, `on: push` | the job |
| F8 | events as a list, `[push, workflow_dispatch]` | the job |
| F9 | `push` beside a start by hand | the job |
| F10 | no `on` | the job |
| F11 | only `workflow_dispatch`, as a map | none |
| F12 | only `workflow_dispatch`, as a text | the job: the check reads only the map form |
| F13 | a Linux job on `push` | none |
| F14 | a list of labels, `[ubuntu-latest]` | the job: a runner is one text |
| F15 | a runner from a matrix | the job |
| F16 | a runner from another expression | the job |
| F17 | a call of another workflow (`uses`, no `runs-on`) | the job |
| F18 | a Linux job and a macOS job | only the macOS job |
| F19 | a Linux label with a version, `ubuntu-24.04` | none |
| F20 | a label that only starts with `ubuntu`, `ubuntumac` | the job |

`TestSecretsWord` counts 9.

| ID | Text | Refused |
|---|---|---|
| G1 | `secrets.PAT` | yes |
| G2 | `secrets['PAT']` | yes |
| G3 | `SECRETS.PAT` | yes |
| G4 | `fromJSON(toJSON(secrets)).PAT` | yes |
| G5 | `secrets .PAT` | yes |
| G6 | `secrets: inherit` | yes |
| G7 | `github.token` | no |
| G8 | `nosecrets.PAT` | no |
| G9 | `secretsmanager` | no |

`TestTestSteps` counts 14.

| ID | Steps | Found |
|---|---|---|
| R1 | `make test` | yes |
| R2 | `make check` | yes |
| R3 | `CI=1 make -j4 lint test` | yes |
| R4 | `true && make test; echo done` | yes |
| R5 | a script whose second line is `make test` | yes |
| R6 | `make fmt-check lint modcheck` | no |
| R7 | `make testdata` | no |
| R8 | `cmake test` | no |
| R9 | `echo "make test runs"` | no |
| R10 | `echo 'make check'` | no |
| R11 | `make test` in two jobs, one with a condition | both, each with its condition |
| R12 | `make test>out.log` | yes |
| R13 | `make test-data` | no |
| R14 | `make lint \`, then `test` on the next line, and in a second job the same words in double quotes | only the first job |

`TestDecodeWorkflow` counts 6.

| ID | Text | Result |
|---|---|---|
| P1 | one document | read |
| P2 | `---` before the one document | read |
| P3 | an empty text | read, with no key |
| P4 | a second document | refused |
| P5 | an empty second document | refused |
| P6 | a text that is not YAML | refused |

**Other ways to run the tests.** The `run:` lines of the three workflows
(`grep -n -E '^ +(- )?run:' .github/workflows/*.yml`) name these targets:
`fmt-check`, `lint`, `modcheck`, `test`, `vuln`, `mdlint` and `sources-check`.
The last one tests one package behind a build tag, and the fuzz step runs fuzz
targets only. In the `Makefile`, `check` and `push` run `test`, and so do
`.githooks/pre-push` and `scripts/check-commit.sh`. The fourth check covers
`make test` and `make check`. It does not see `make push`, the two scripts, a
`go test` step, another script or action that runs the tests, a target in quotes
or in a variable, or `$(MAKE)`. It also does not see `gmake`, a whole command
in quotes (`bash -c "make test"`), or `make test` between two apostrophes on
one line.

### 3.4 What the test refuses, and what it cannot see

"Pin" is `TestWorkflows`. "Runners" names the jobs that
`TestOnlyAStartByHandLeavesLinux` returns for the mutant.

| ID | File | Mutant | Pin | Runners |
|---|---|---|---|---|
| M1 | platforms | add `push` | fails | `macos` |
| M2 | platforms | add `schedule` | fails | `macos` |
| M3 | platforms | add `pull_request` | fails | `macos` |
| M4 | platforms | add `workflow_call` | fails | `macos` |
| M5 | platforms | add `workflow_run` | fails | `macos` |
| M6 | platforms | add `repository_dispatch` | fails | `macos` |
| M7 | platforms | the event as a text, `on: push` | fails | `macos` |
| M8 | platforms | the events as a list | fails | `macos` |
| M9 | platforms | an input of the start by hand | fails | none |
| M10 | scheduled | runner `macos-latest` | fails | `sources` |
| M11 | scheduled | runner as a list | fails | `sources` |
| M12 | scheduled | runner from a matrix | fails | `sources` |
| M13 | scheduled | runner from an expression | fails | `sources` |
| M14 | scheduled | a job that calls `platforms.yml` | fails | that job |
| M15 | ci | `go` on `macos-latest` | fails | `go` |
| M16 | ci | `docs` on `macos-latest` | fails | `docs` |
| M17 | scheduled | add the cron of each day | fails | none |
| M18 | scheduled | a job condition that names the removed cron | fails | none |
| M19 | scheduled | remove the step `make sources-check` | fails | none |
| M20 | scheduled | remove the start by hand | fails | none |
| M21 | ci | remove `pull_request` | fails | none |
| M22 | ci | `push` only for `main` | fails | none |
| M23 | platforms | permission `actions: write` | fails | none |
| M24 | scheduled | a job with its own permissions | fails | none |
| M25 | platforms | no condition on `make sources-check` | fails | none |
| M26 | platforms | remove `make sources-check` | fails | none |
| M27 | platforms | `if: false` on the job | fails | none |
| M28 | platforms | remove the time limit | fails | none |
| M29 | platforms | checkout of `refs/notes/tested` | fails | none |
| M30 | platforms | a step that fetches the notes | fails | none |
| M31 | platforms | `continue-on-error` on a step | fails | none |
| M32 | ci | remove the condition of `make test` | fails | none |
| M33 | ci | turn the condition around (`==`) | fails | none |
| M34 | ci | remove `make test` | fails | none |
| M35 | ci | a second `make test` with no condition | fails | none |
| M36 | ci | remove the ref of the notes checkout | fails | none |
| M37 | ci | another path for the notes | fails | none |
| M38 | ci | script: `if ! grep` | fails | none |
| M39 | ci | script: always write `skip=true` | fails | none |
| M40 | ci | script: the tree of another object | fails | none |
| M41 | ci | another `id` of the step `tested` | fails | none |
| M42 | ci | a condition on the job `go` | fails | none |

The pin reads no steps of four jobs of `ci.yml`. These changes pass it, and
another check refuses each but the last:

| ID | Change | Refused by |
|---|---|---|
| X1 | `docs` starts `platforms.yml` with `secrets.PAT` | no secret |
| X3 | the same with `SECRETS.PAT` | no secret |
| X4 | the same with `fromJSON(toJSON(secrets)).PAT` | no secret |
| X5 | the same with `secrets .PAT` | no secret |
| X7 | `coverage-ratchet` runs `make test` with no condition | one step runs the tests |
| X11 | the ref of the notes checkout stands inside the text of its path | the pin: JSON quotes each text |
| X12 | a second YAML document with a macOS job | the reader |

Two cases are of the folder: a new file (the set of names differs) and an empty
folder.

Tried on: a scratch module with the functions of the outline and of the
runners, the real `ci.yml` of the base and the two new texts: the pin refuses
42 of 42 mutants M1 to M42. The run of all mutants on the last tip of the change
settles the whole set.

The test cannot see these cases:

- A token that no file names `secrets`: a repository variable (`vars`) that
  holds a token, or the word written with a YAML escape. The token of a workflow
  itself starts no run by hand here: each permission that a workflow does not
  name is `none`, and the pin keeps `contents: read` (as the plan review read in
  the GitHub docs).
- A step of `coverage-ratchet`, `fuzz`, `workflows` or `docs` that is lost or
  gets a condition, for example `docs` without `make mdlint`.
- The other ways to run the tests of section 3.3.
- A push to GitHub of a commit that adds a `push` trigger to `platforms.yml`.
  GitHub starts the run from the pushed file (from memory, not probed). The
  pre-push hook runs `make test` and refuses that push when `HEAD` and the
  working tree have the bad file. It does not refuse when the fix is only in the
  working tree, or when the pushed branch is not `HEAD`: the list of files of
  the hook has no workflow. `B-092` holds that change. A person who skips the
  hook or edits on GitHub is not refused either. Tried on: the real hook in new
  scratch repositories with a stub `make` that refuses the bad file, `git push`
  exit 1 for the plain case, 0 for the fix that is not committed, 0 for a branch
  that is not `HEAD`, and 1 for an uncommitted change of a `.md` file.
- A person or a member who starts or re-runs the workflow without the owner.
  Only the rule of `CLAUDE.md` covers this.
- A setting of the repository on GitHub, or an app, that starts a workflow.
- A change of a make target that a workflow runs.
- Whether the hook writes the line that the CI script looks for. No test covers
  the pair (`B-001`).

### 3.5 The timing test

`TestMacJobRunsTimingTestAlone` reads `scheduled.yml` with a pattern that needs
another job after `macos`. In `platforms.yml` no job comes after it. So the test
reads the parsed file:

```go
platforms := parseWorkflow(t, readText(t, repoRoot+"/.github/workflows/platforms.yml"))
job := mapping(mapping(platforms["jobs"])["macos"])

if job == nil {
    t.Fatal("platforms.yml has no macos job")
}
```

A missing file and a missing job both end with that message, because
`readText` returns `""` for a file that is not there.

The test keeps three cases: the `env` value `TIMING_TEST` of the job equals the
value of the `Makefile`, and the two lines of the `Makefile`. It keeps the check
that the pattern matches one test of `internal/session`. It counts the two
lines that it loops over. It drops the four cases on the text of the job (the
two `run` steps, the count of `go test` and the count of `TIMING_TEST:`),
because the pin holds the whole job and each of its steps.

### 3.6 Texts that change

The new section of `CLAUDE.md`, between "Commands" and "Rule files":

```markdown
## CI

CI only advises. The pre-push hook is the gate. The CI checks are in three
files of `.github/workflows/`:

| Workflow | When it runs | System | What runs |
|---|---|---|---|
| `ci.yml` | Each push and each pull request | Linux | Format check, lint, module checks, tests, the coverage baseline check, `govulncheck`, workflow checks and docs checks. It skips `make test` for a commit with a matching tested note of the pre-push hook. Fuzz runs only for a push to `main`. |
| `scheduled.yml` | Each Monday at 06:00 UTC, and when a person starts it | Linux | `make sources-check`, `make vuln` and the link check |
| `platforms.yml` | Only when a person starts it | macOS | The tests of the root module, the timing test alone, and `make sources-check`. It does not read the tested notes. |

Start `platforms.yml` before a release, and for a change that macOS runs
differently than Linux. A start costs money. Do not start it without the
approval of the owner for that start. A re-run of `platforms.yml` is a start
too.

Start it on GitHub under Actions, or with
`gh workflow run platforms.yml --repo graphyard/agent-team --ref <branch or tag>`.
The branch or tag must be on GitHub. GitHub offers the workflow only when its
file is on the default branch.

GitHub can refuse to start a job for a billing reason. The run then looks like
failed jobs. Before you look for a fault in the code, read the annotations with
`gh run view <run id> --repo graphyard/agent-team`.
```

One row for each sentence that promises a run each day or names the macOS job
of the Scheduled workflow:

| ID | Place | New text |
|---|---|---|
| S1 | `scheduled.yml` 1 to 3, the header | the header of section 3.1 |
| S2 | `scheduled.yml` 29, 30 and 51, comments of the job `macos` | they move to `platforms.yml` (section 3.1) |
| S3 | `CLAUDE.md`, row `make sources-check`: "CI runs it once a day, on Linux and on macOS." | `The [CI](#ci) section says where CI runs it.` |
| S4 | `Makefile` 106: "CI runs it once a day." | "The "CI" section of CLAUDE.md says where CI runs it." |
| S5 | `docs/20-config-generator.md` 2414: "`make test` and the macOS job of the Scheduled workflow run it alone" | "`make test` and the macOS job of the Platforms workflow run it alone" |
| S6 | `docs/20-config-generator.md` 2476: "CI runs it once a day, on Linux and on macOS." | `[Where the checks run](80-development/10-static-analysis.md#where-the-checks-run) says when CI runs it.` |
| S7 | `docs/25-tool-sources.md` 451: "CI runs it once a day, on Linux and on macOS, so that a broken upstream shows before a user runs `update`." | `CI runs it each week, so a broken upstream release can go unseen for up to a week ([where the checks run](80-development/10-static-analysis.md#where-the-checks-run)).` |
| S8 | `10-static-analysis.md`, table rows "CI daily schedule" and "CI weekly schedule" | two new rows, below this table |
| S9 | `10-static-analysis.md` 69 to 71, the paragraph after the table | the paragraph below this table |
| S10 | `10-static-analysis.md` 297: "The macOS job of the Scheduled workflow runs the tests" | "The macOS job of the Platforms workflow runs the tests" |
| S11 | `B-091.md`, the title | done on this branch by the lead (section 3.8) |
| S12 | `B-091.md` 14: "the scheduled macOS job" | done on this branch by the lead |
| S13 | `B-189.md` 18: "the macOS job runs the tests of the guard" | stays: the job runs them. It now runs only by hand |
| S14 | ADR 0006, line 53, decision text | stays. The status line and the index row get "amended by ADR 0048" |
| S15 | ADR 0006, line 76, "One daily macOS run finds a break" | stays: the rationale of an accepted ADR does not change |
| S16 | `timing_test.go` 13, doc comment: "the macOS job of the Scheduled workflow" | "the macOS job of the Platforms workflow" |
| S17 | `timing_test.go` 24 to 31, path, pattern and message | section 3.5 |

The two rows of S8:

```markdown
| CI weekly schedule, and `scheduled.yml` started by hand | `make sources-check`: the real sources of the core library at their tested and newest versions. `govulncheck`, external link check. All on Linux | Nothing. A failure shows as a failed run. |
| CI on macOS, only by hand (`platforms.yml`) | The [tests](#5-tests) of the root module, without the coverage ratchet, and `make sources-check` | Nothing. A failure shows as a failed run. |
```

The paragraph of S9:

```markdown
CI stays light to save Actions minutes. Fuzz runs only on pushes to `main`.
The weekly jobs are small, and they are in `.github/workflows/scheduled.yml`.
A minute on macOS costs more than a minute on Linux. So the checks of macOS are
in `.github/workflows/platforms.yml`, which only a person starts
([ADR 0048](../90-decisions/0048-macos-runs-only-by-hand.md)). That job does not
read the tested notes. The [CI section of CLAUDE.md](../../CLAUDE.md#ci) says
when a person starts it. A test of `internal/tools` pins the events, the
permissions, the jobs and the skip by a tested note of the three workflows. It
also refuses a job off Linux that an event other than a start by hand can
start, a workflow that reads a secret, a second step of `ci.yml` that runs the
tests, and a second YAML document.
```

The search for T5, run on the base and after the change:

```sh
sh scripts/same-kind.sh '(?i)once\s+a\s+day|CI\s+daily\s+schedule|daily\s+and\s+weekly|each\s+day:|macos\s+job\s+of(\s+the)?\s+scheduled|scheduled\s+macos\s+job|0\s5\s\*\s\*\s\*' |
  grep -v -E '^(docs/80-development/plans/|\.agent-team/feedback/lessons/|docs/80-development/backlog/(done|closed)/|docs/80-development/40-backlog\.md)'
```

On the base it prints 16 lines. After the change it must print one line, the
decision text of ADR 0006 (S14).

### 3.7 ADR 0048

File `docs/90-decisions/0048-macos-runs-only-by-hand.md`, title "ADR 0048:
macOS runs only when a person starts it". Status `Accepted`, date 2026-12-22,
`Amends: ADR 0006 (when the scheduled CI runs, and on which systems)`.

**Decision.** The owner decided on 2026-12-22.

- The checks of macOS are in `.github/workflows/platforms.yml`. Its only event
  is `workflow_dispatch`. It runs what the macOS job ran before: the tests of
  the root module without the coverage ratchet, the timing test alone, and
  `make sources-check`. It does not read the tested notes. Its time limit is 20
  minutes.
- A person starts it before a release, and for a change that macOS runs
  differently than Linux. Each start needs the approval of the owner, because
  of cost.
- The scheduled checks run each Monday, on Linux only: `make sources-check`,
  `govulncheck` and the link check. A person can also start them.
- `ci.yml` keeps Linux on each push and pull request, with the skip by a tested
  note.
- Tests of `internal/tools` pin the events, the permissions, the jobs and the
  skip. They refuse a job off Linux in a workflow that any other event can
  start, a workflow that reads a secret, a second step of `ci.yml` that runs
  the tests, and a second YAML document. They read the workflows with `go.yaml.in/yaml/v3`, which becomes a
  direct dependency of the tools module. The root module does not change.

**Rejected alternatives.**

- Keep the run of each day on both systems. It costs macOS minutes each day with
  no person.
- Run macOS each week on a schedule. It still costs money with no person.
- Keep the run of `make sources-check` each day on Linux. The owner chose one
  weekly run.
- Read the tested notes in `platforms.yml`. A person who starts it wants the
  checks to run.
- An input of `platforms.yml` that chooses a system. There is one other system.
- A test that works out the labels of a matrix or of an expression. The test
  refuses each runner that is not one text that starts with `ubuntu-`, so it
  has nothing to work out.

**Rationale.** A minute on macOS costs about ten times a minute on Linux
(ADR 0006). A release, and a change that macOS runs differently, are the points
where a break of macOS matters, so a person starts the checks there. A break of
macOS can stay unseen until the next start. The owner accepted the cost of the
weekly run: "accepting that a broken upstream release can go unseen for up to a
week".

**Related.** ADR 0006, "Where the checks run" of the static analysis page,
section 12 of tool sources, and `CLAUDE.md`.

The change also adds the index row of 0048 and changes the status of 0006 to
"Accepted; amended by ADR 0048", in the file and in the index. The number 0047
belongs to the other open task.

### 3.8 Backlog items

- `B-219` exists (T6).
- The lead changed `B-091` (S11, S12) and added the workflow files to `B-092`
  on this branch, and wrote the backlog index again.

## 4. Events and the text that answers each one

"No rule" means that the text says nothing about the event. CLAUDE means the
new section, SA means `10-static-analysis.md`, ADR means ADR 0048.

| Event | `ci.yml` | `scheduled.yml` | `platforms.yml` | CLAUDE | SA | ADR |
|---|---|---|---|---|---|---|
| A push | `push:` | no rule | no rule | "Each push and each pull request", Linux | "CI on each push and pull request" | "keeps Linux on each push and pull request" |
| A pull request | `pull_request:` | no rule | no rule | the same row | the same row | the same sentence |
| The weekly schedule | no rule | `cron: "0 6 * * 1"` | no rule | "Each Monday at 06:00 UTC", Linux | "CI weekly schedule" | "each Monday, on Linux only" |
| `scheduled.yml` started by hand | no rule | "A manual run does all three." | no rule | "and when a person starts it", Linux | "and `scheduled.yml` started by hand" | "A person can also start them." |
| `platforms.yml` started by hand | no rule | "platforms.yml has the checks of macOS." | `workflow_dispatch:` | "Only when a person starts it", macOS | "CI on macOS, only by hand" | "Its only event is `workflow_dispatch`." |
| A release | no rule | no rule | "The "CI" section of CLAUDE.md says when to start it." | "Start `platforms.yml` before a release" | "The CI section of CLAUDE.md says when a person starts it." | "A person starts it before a release" |
| A change that macOS runs differently | no rule | no rule | the same comment | "and for a change that macOS runs differently than Linux" | the same sentence | "and for a change that macOS runs differently than Linux" |
| A billing refusal | no rule | no rule | no rule | "read the annotations" | no rule | no rule |
| A re-run of `platforms.yml` | no rule | no rule | no rule | "A re-run of `platforms.yml` is a start too." | no rule | no rule |

## 5. Edge cases

| Case | Ruling |
|---|---|
| An event as a text, a list or a map | The rule accepts only the map with the one key `workflow_dispatch` (F7, F8, F11, F12) |
| A runner from a matrix or an expression | Refused (F15, F16) |
| A new workflow file | The pin fails until a person adds its lines (T3) |
| `platforms.yml` started on a branch other than `main` | Allowed. It runs the file and the code of that branch. The branch must be on GitHub |
| A run on a commit with a tested note | The job runs. It has no step that reads notes (M29, M30) |
| A failed test before `make sources-check` | `make sources-check` still runs (`success() \|\| failure()`, M25) |
| A run that hangs | GitHub cancels the job after 20 minutes, and `success() \|\| failure()` is then false, so no later step runs (from memory, not probed) |
| A billing refusal | The run concludes `failure` and each job has no step. The annotations give the reason |
| The Go cache on macOS | `setup-go` restores it as today. After a quiet time the cache can be gone, and the run is slower. This is an inference, not measured |
| Two starts at the same time | Both run and both cost money. No `concurrency` key, as in the other files. Each start has its own approval |
| `permissions` of the new file | `contents: read`, as in the other two (M23) |
| A re-run of `platforms.yml` | It costs money as a start does, so it needs the approval of the owner |
| A second YAML document | Refused by the reader (P4, P5, X12) |

## 6. The proof run

The owner does this, after the lead lands the branch on the local `origin` and
the owner pushes `main` to GitHub. GitHub offers `platforms.yml` only when the
file is on the default branch, so no run can show it before.

```sh
gh workflow run platforms.yml --repo graphyard/agent-team --ref main
gh run list --repo graphyard/agent-team --workflow platforms.yml --limit 1 \
  --json databaseId,headSha,status,conclusion,url
gh run view <run id> --repo graphyard/agent-team
gh run view <run id> --repo graphyard/agent-team --log-failed
```

The third command reads the result, the jobs and the annotations. The run is
green when its conclusion is `success` and its `headSha` is the pushed commit of
`main`. A failed run with annotations and no log did not start: read the
annotations.

Tried on: `gh run list --repo graphyard/agent-team --workflow scheduled.yml
--limit 1 --json databaseId,headSha,status,conclusion,url` prints the last run
with these five fields. `gh run view 51080359094 --repo graphyard/agent-team`,
a refused CI run of 2026-12-22, prints `ANNOTATIONS` with "The job was not started because
recent account payments have failed or your spending limit needs to be
increased". `--log-failed` prints `log not found`.

## 7. Files and dependents

New: `.github/workflows/platforms.yml`, `internal/tools/workflows_test.go`,
`docs/90-decisions/0048-macos-runs-only-by-hand.md`, this plan.

Changed:

- `.github/workflows/scheduled.yml`
- `internal/tools/timing_test.go`, `internal/tools/go.mod`
- `CLAUDE.md`, `Makefile` (one comment)
- `docs/20-config-generator.md` (sections 11 and 12, two sentences),
  `docs/25-tool-sources.md` (section 12, one sentence),
  `docs/80-development/10-static-analysis.md` ("Where the checks run" and
  section 5)
- `docs/90-decisions/README.md`, the status line of ADR 0006
- `docs/80-development/README.md` (the list of plans)
- `docs/80-development/backlog/B-091.md`, `B-092.md` and the generated backlog
  index (the lead)

Dependents, searched on the base:

- Readers of the workflow files: only `timing_test.go`
  (`git grep -n 'workflows/' -- '*.go' '*.sh' Makefile`).
- Readers of the tested note: `ci.yml` and `.githooks/pre-push`. Neither
  changes.
- The other open task also changes `docs/20-config-generator.md`, the ADR index,
  the plan list and the generated indexes. The second branch to land rebases
  these lines.

## 8. Order of the work

1. Tests first: W, the change of `timing_test.go`, and `go.mod`. The functions
   under the fixtures (`offLinux`, `testSteps`, the word of a secret and the
   refusal of a second document) start with no body. First red run, all of
   `internal/tools`: each fixture test fails on its result.
2. Give the functions their bodies. Second red run: the tests of the folder that
   the files of the base break fail, and `TestOnlyAStartByHandLeavesLinux` names
   the job `macos` of `scheduled.yml`. The fixture tests pass.
3. The two workflow files. All tests pass. Run `actionlint`.
4. The docs, the ADR, `CLAUDE.md` and the `Makefile`. Run the search of section
   3.6.
5. Run the mutants on the last tip, then the checks: `make check`,
   `sh scripts/check-messages.sh origin/main`.

The change is one commit after the commits of this plan. `zizmor` runs only in
CI, so no local run checks `platforms.yml` with it.

## Self-check

The four points of section 13.2 of the process page.

**Each rule has one home.**

| Rule | Home | Pointers |
|---|---|---|
| When a person starts `platforms.yml`, and the approval of the owner | the CI section of `CLAUDE.md` | SA paragraph, the header of `platforms.yml`, the `Makefile` comment |
| Where the checks run, as a design | "Where the checks run" of SA | the sentences S6 and S7, and T5's texts |
| The choice and its cost | ADR 0048 | SA paragraph, ADR 0006 status |
| What must stay in the workflows | W | SA paragraph |
| A re-run of `platforms.yml` | the CI section of `CLAUDE.md` | none |

The CI section of `CLAUDE.md` also lists where the checks run, because the task
asks for it (T4). The ADR records the decision. These three texts say the same
thing (the table of section 4).

**Each task has a criterion and a test that fails first.** The table of section
2. T4 and T5 change docs only, so the red run rule asks for no red run. Each has
a search that gives another result on the base. T6 is done. T7 needs GitHub.

**Each count is computed.** Run these from the root of the repository. `PLAN`
is the path of this file.

```sh
PLAN=docs/80-development/plans/2026-12-22-hybrid-ci-plan.md
grep -h -E '^ +(- )?run:|uses: (lycheeverse|zizmorcore)/' \
  .github/workflows/ci.yml .github/workflows/scheduled.yml | wc -l  # 17 check steps (3.2)
grep -c -E '^\| M[0-9]+ \|' "$PLAN"  # 42 mutants (3.4)
grep -c -E '^\| X[0-9]+ \|' "$PLAN"  # 7 changes of the plan review (3.4)
grep -c -E '^\| F[0-9]+ \|' "$PLAN"  # 20 fixtures (3.3)
grep -c -E '^\| G[0-9]+ \|' "$PLAN"  # 9 fixtures (3.3)
grep -c -E '^\| R[0-9]+ \|' "$PLAN"  # 14 fixtures (3.3)
grep -c -E '^\| P[0-9]+ \|' "$PLAN"  # 6 fixtures (3.3)
grep -c -E '^\| S[0-9]+ \|' "$PLAN"  # 17 sentences (3.6)
```

The 16 lines of the base come from the search of section 3.6 with `| wc -l`.
The count 42 of 42 comes from the scratch module of section 3.4.

**Each changed file and its dependents are listed.** Section 7.

## Rulings of the lead on the open points

- The script of the step `tested` is pinned by its SHA-256 (HC-6).
- The pin reads no steps of the four other jobs of `ci.yml`. In their place, a
  workflow that reads a secret is refused, and only one step of `ci.yml` runs
  the tests (HC-7).
- The lead changes `B-091` (HC-8). The change of the hook waits in `B-092`
  (HC-9).
