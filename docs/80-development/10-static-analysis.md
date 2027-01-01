# Static analysis and code quality

> **Status:** Implemented (S1).
> Built also: the [commit check](#9-commit-check), the
> [orphan checks](#13-orphan-checks) and the [phrase test](#15-phrase-test),
> which are not part of a slice.

This page is the design for the static analysis, test checks, and supply-chain
checks of agent-team. The checks are in place before the code of the generator
exists.

## Intent

The project wants good code quality from the first commit. The checks find
common programming errors at build time, before a change is pushed or merged.
Nil dereferences are a specific concern, because Go has no compile-time null
safety.

## Goals

- Find nil dereferences and other common errors before a change is merged.
- Turn on every lint rule that is a best practice. Turn a rule off only for a
  documented reason.
- Enforce the project rules mechanically where a tool can do it.
- Run the same checks in three places: on demand, in a pre-push hook, and in CI.
- Keep the dependencies of the core module to a closed list. A new dependency
  needs an ADR.

## Non-goals

- Analysis that needs a paid service.
- A baseline of accepted findings. The code base is new, so every finding is fixed.

## Constraints

- Go 1.27. The root `go.mod` can require only these modules:
  `gopkg.in/yaml.v3`, `github.com/santhosh-tekuri/jsonschema/v6`,
  `github.com/BurntSushi/toml`, `golang.org/x/mod` and `golang.org/x/sync`.
- All Go-based tools are pinned in a separate module, `internal/tools`, with its
  own `go.mod`. The tools run with `go tool`.
- Contributors need Go, git, `make`, and Node.js 22 or later with npm on their
  computer.
  Node.js runs `markdownlint-cli2`, which is pinned in
  `internal/tools/mdlint/package-lock.json`. The other tools that are not
  written in Go run only in CI.
- The repository is public since 2026-12-25. Before, it was private on the free
  plan of GitHub, with no required status checks and a monthly quota of Actions
  minutes. [Decided by the user](#decided-by-the-user) says which choices of that
  time stay.

## Approaches

| Approach | Trade-off | Status |
|---|---|---|
| golangci-lint v2 with NilAway built in as a module plugin | One tool, one configuration, one report. A project-specific binary must be built and cached. | **Chosen** |
| golangci-lint, with NilAway as a separate command | No custom binary. Two tools and two reports. | Rejected: the user wants nil checks in the same framework. |
| The Python `pre-commit` framework for the hook | Good hook management. Every contributor must install Python. | Rejected: conflicts with the minimal-dependency rule. |

## Where the checks run

| Place | What runs | Blocks |
|---|---|---|
| `make check` (on demand) | The checks of the pre-push hook but the [live git tests](#8-pre-push-hook), and `govulncheck` | Nothing. It reports. |
| [Commit check](#9-commit-check) (on demand) | Tool build, tests with the coverage ratchet, Markdown lint and `agent-team validate`, on one commit in a new checkout | Nothing. It reports. |
| Pre-push hook | Format check, lint, Markdown lint, module checks, tests with the coverage ratchet. For a change of the guard, also its [live git tests](#8-pre-push-hook) | The push. **The hook is the enforced gate.** |
| CI on each push and pull request | Lint, module checks, tests, `govulncheck`, workflow checks, docs checks | Nothing. CI is advisory: `main` requires no status check. A failed run shows on the commit. |
| CI on pushes to `main` only | Fuzz runs | Nothing |
| CI weekly schedule, and `scheduled.yml` started by hand | `make sources-check`: the real sources of the core library at their tested and newest versions. `govulncheck`, external link check. All on Linux | Nothing. A failure shows as a failed run. |
| CI on macOS, only by hand (`platforms.yml`) | The [tests](#5-tests) of the root module, without the coverage ratchet, and `make sources-check` | Nothing. A failure shows as a failed run. |

CI is light ([Decided by the user](#decided-by-the-user)).
Fuzz runs only on pushes to `main`. The weekly jobs are small, and they are in
`.github/workflows/scheduled.yml`. When the owner chose where macOS runs, a
minute on macOS counted more than a minute on Linux. So the checks of macOS are
in `.github/workflows/platforms.yml`, which only a person starts
([ADR 0048](../90-decisions/0048-macos-runs-only-by-hand.md)). The
[CI section of CLAUDE.md](../../CLAUDE.md#ci) says when a person starts it.
A test of `internal/tools` pins the events, the permissions, the jobs and
the steps that run checks of the three workflows. It also refuses a job off Linux
that an event other than a start by hand can start, a workflow that reads a
secret, a condition on the step of `ci.yml` that runs the tests, a second such
step, and a second YAML document.

### Tested notes

The checks of the pre-push hook take several minutes. So the hook writes a note on
a commit that passed them, and does not run them again for that commit.

- Before the checks run, the pre-push hook saves the commit of `HEAD`. After
  the checks pass, the hook writes a git note on that commit in the notes ref
  `refs/notes/tested`.
- The hook runs `make` and `go` in a clean environment. The function `clean`
  in `scripts/clean-env.sh` makes this environment, and the
  [commit check](#9-commit-check) uses the same function. It keeps only `PATH`,
  `HOME`, `TMPDIR`, `XDG_CACHE_HOME`, `GOPATH`, `GOCACHE`, `GOMODCACHE` and
  `GOTOOLCHAIN`, the module download variables `GOPROXY`, `GOPRIVATE` and
  `GONOSUMDB`, and the proxy variables `HTTP_PROXY`, `HTTPS_PROXY` and
  `NO_PROXY` (also in lowercase). It keeps each one only when it is set and
  not empty. It sets `GOENV=off` and `GOWORK=off`. The kept variables find the
  tools and the caches, or set how modules download. `go.sum` still checks
  each download, so they do not change the result of the checks. So the
  settings of the shell, for example `GOFLAGS`, `GNUMAKEFLAGS` or
  `MAKEFLAGS`, the values saved with `go env -w`, and a `go.work` file do not
  change the checks. The checks run in module mode, as in CI.
- As a result, a variable such as `AGENT_TEAM_UPDATE_GOLDEN` does not reach
  the tests of the hook. To run the tests with such a variable, run `make test`
  yourself.
- The hook writes no note, and the push continues, in each of these cases:
  - `HEAD` is not the same commit as before the checks, for example because
    of a commit during the checks.
  - The working tree has changes before or after the checks, untracked files
    included.
  - A file is marked assume-unchanged or skip-worktree. Git does not show
    the changes of such a file.
- Without a remote, for example in a manual run or a run by `make push`, the
  hook writes the note only in the local repository. It does not fetch or push
  the notes. If it writes no note in such a run, it fails, because the push
  would run the checks again.
- Before the checks, the hook looks for a `tested` line for `HEAD` with the
  tree of `HEAD`, the Go version and the platform of the run, in the local
  notes ref. That ref also holds the notes that earlier pushes fetched from
  the remote, so a run on another machine with the same Go version and
  platform also lets the hook skip. Like the checks, the skip looks at
  `HEAD`, not at the pushed commits. If the line is there, the hook skips the
  checks, because the same tree passed them with the same Go version on the
  same platform. With a remote, it merges and pushes the notes, so that another
  clone gets them. The skip applies to each push, also to a plain
  `git push` and a manual run. So a push that failed on the network, after
  the checks passed, needs no second run of the checks. To run the checks
  again on such a commit, run `make check`.
  The skip holds also for the [live git tests](#8-pre-push-hook), and the note does
  not say if they ran, or with which version of git. So a push to another branch can
  skip them for a change that they never tested, and a push after an update of git can
  skip them for the new version.
  The hook still refuses a push while a file of the list in
  [section 8](#8-pre-push-hook) has uncommitted changes. It adds a line to
  `pre-push.log` and keeps the log of the run that passed. If the remote
  already has the same notes, the hook does not push them.
- The hook does not check git-ignored files. A git-ignored file can change
  the result of the tests, and the note does not show it.
- The hook checks the working tree before and after the checks. A change that
  is made and reverted while the checks run is not seen.
- The hook pushes the notes ref before the branch. So a push that also names
  `refs/notes/tested`, for example `git push --mirror`, can fail for that ref
  the first time. Push again.
- Each run adds the lines `tested <tree> <Go version> <GOOS>/<GOARCH>` and
  `time <UTC time>` to the note. When the note already has lines, a blank line
  comes before the new lines. The tree is the tree of
  the tested commit. The version is `go env GOVERSION`. The hook appends the
  lines (`git notes append`), so the note keeps the runs of other machines on
  the same commit. A second run on one machine adds a second copy of its
  lines. This does no harm. A merge sorts the lines of the note, so a `time`
  line can move away from its `tested` line. Nothing reads the `time`
  lines.
- One line holds the whole run, because a merge of two notes for one commit
  keeps the lines of both notes. So each `tested` line is one real run.
- The hook pushes the notes ref to the same remote, before the push of the
  branch. After it writes the note, it fetches the notes of the remote and
  merges them with the `cat_sort_uniq` strategy, so that the push of the notes
  is a fast-forward.
- The note only saves a second run of the hook. If the hook cannot write or push
  the note, it prints a warning and the push of the branch continues. The errors
  of git are in `pre-push.log`. If `go env` fails, the hook stops the push,
  because the checks need Go too.
- `git push --dry-run` also writes and pushes a note. Git does not tell the
  hook that the push is a dry run. The note is true, because the checks passed.
- CI does not read the notes. It runs `make test` for each commit.
  [ADR 0059](../90-decisions/0059-ci-always-runs-the-tests.md) has the reason.
- A skipped run of the hook does not add a new random sample of the tests. So the
  hook does not run a test that fails only now and then again for a tree that
  passed once. `-shuffle=on` gives a new sample on each run, and the run of CI
  adds one more sample.
- Anyone with push access can write a note, so the skip trusts the people who
  push.

## Components

### 1. Tools module

- The path is `internal/tools/go.mod`, with the module path
  `github.com/graphyard/agent-team/internal/tools`.
- The module declares these tools with `tool` directives:
  - `github.com/golangci/golangci-lint/v2/cmd/golangci-lint`
  - `golang.org/x/vuln/cmd/govulncheck`
  - `golang.org/x/tools/cmd/deadcode` at the `golang.org/x/tools` version of
    the module. `make tools` builds it to `bin/deadcode`
    ([section 13](#13-orphan-checks)).
  - `github.com/rhysd/actionlint/cmd/actionlint`, in its own module
    `internal/tools/actionlint`. actionlint builds only with some versions of
    the YAML library `go.yaml.in/yaml/v4`. In one module, an update of
    golangci-lint can choose another version of it.
- The `go.mod` files of the two modules hold the versions. This page names
  none, so that an update by Dependabot does not make it wrong.
- The core module never imports the tools module.

### 2. Custom golangci-lint binary with NilAway

- `.custom-gcl.yml` at the repository root declares the golangci-lint version of
  the tools module and the plugin module `go.uber.org/nilaway/cmd/gclplugin`.
  NilAway has no tagged releases, so the plugin is pinned to a commit.
- `golangci-lint custom` builds the binary to `bin/agent-team-lint`. The `bin/`
  folder is in `.gitignore`.
- The Makefile rebuilds the binary only when `.custom-gcl.yml` or
  `internal/tools/go.sum` changes.
- CI caches the binary. The cache key is a hash of those two files. After a
  cache hit, CI touches the binary, so that make does not rebuild it.

### 3. Lint configuration (`.golangci.yml`)

- `version: "2"`. Linters start from `default: all`.
- `run.build-tags: [live, sourcescheck]`, so the lint also checks the live
  tests and the source checks.
- **Linters turned off.** This list is closed. Each entry has a documented reason:

  | Linter | Reason |
  |---|---|
  | `exhaustruct`, `exhaustruct_v5` | It forces every struct field to be set. Zero values are a deliberate Go idiom. `exhaustruct_v5` is the new major version of the same linter. |
  | `varnamelen` | Style only. Short names are idiomatic in small scopes. |
  | `wsl`, `wsl_v5` | Whitespace style only. The formatters handle layout. |
  | `nlreturn` | Whitespace style only. |
  | `godox` | It flags TODO comments. Open work is tracked in the docs. |
  | `gomodguard` | Deprecated upstream. `depguard` covers imports. `gomodguard_v2` stays on. |

- `ireturn` stays on. A function returns a concrete type. Where an interface
  result is necessary, suppress the line with a reason.
- **No other linter is turned off.** If a linter reports a finding, fix the code.
  If a fix is not correct for that line, suppress only that line with
  `//nolint:<linter> // <reason>`. This rule also applies when a golangci-lint
  upgrade adds new linters.
- **Linter settings**:
  - `govet`: enable all analyzers except `fieldalignment`. This includes `nilness`
    and `shadow`.
  - `nilaway`: include only packages under `github.com/graphyard/agent-team`.
  - `staticcheck`: set `checks: ["all"]` explicitly, because the default leaves out
    some checks. This includes SA5011 (nil dereference after a nil check).
  - `errcheck`: set `check-blank: true` and `check-type-assertions: true`. The
    linter then also reports errors that `_ =` discards and type assertions
    without the `ok` result.
  - `wrapcheck`: skip errors from packages under
    `github.com/graphyard/agent-team/internal/`. Those packages return
    user-facing messages, so the command prints them as they are.
  - `gocritic`: enable the `diagnostic`, `performance`, and `style` tags. The
    default runs only a small stable set of checks.
  - `revive`: enable all rules. The default runs only about 23 rules.
    - This includes the `exported` rule, which requires a doc comment on each
      exported identifier.
    - A rule that duplicates a dedicated linter uses the same threshold as that
      linter, so that the two never disagree. Examples are line length and
      cognitive complexity.
    - A rule that needs arguments gets them in the configuration. No rule is
      turned off.
  - `exhaustive`: check `switch` statements and map literals.
  - `gochecksumtype`: report a type switch over a closed interface that does not
    handle each implementation.
    - Each closed interface has the `//sumtype:decl` comment.
    - A closed interface is an interface that has an unexported method, so that
      only its own package can implement it.
    - This comment is a code-review rule. `CLAUDE.md` states it.
  - `depguard`: two rules.
    - In the core module, allow only standard-library imports, imports from
      the module itself, and imports from the five modules of the
      [constraints](#constraints). A new dependency needs an ADR and a change
      of this list.
    - Deny `encoding/json/v2` everywhere. The code uses `encoding/json`.
  - `gochecknoglobals` and `gochecknoinits` stay on. They enforce the rule of
    no package-level mutable state and no registration in `init()`.
    Sentinel errors named `Err...` are allowed by the linter.
  - `goheader`: every `.go` file starts with this header:

    ```go
    // Copyright {{ YEAR }} David Waltermire
    // SPDX-License-Identifier: Apache-2.0
    ```

    The year is the year that the file was created. The linter accepts any
    four-digit year.
  - `tagliatelle`: JSON and YAML tags use `snake` case. This matches the file
    formats of the [design](../20-config-generator.md).
  - `nolintlint`: every `//nolint` directive must name the linter and give a reason.
  - Complexity limits: `gocognit` 20, `cyclop` 15, `funlen` 80 lines and
    50 statements, `nestif` 5.
  - `lll`: maximum line length 120.
  - `mnd`: off in `_test.go` files.
  - `misspell`: American English.
- **Formatters**: `gofumpt` and `goimports`. Imports of the module itself are in a
  separate group.
- **Output**: no limit on the number of issues for each linter. No baseline.
- **Another run on the same computer.** golangci-lint holds a lock in the
  temporary folder, `golangci-lint.lock`, so only one run works at a time. With
  `run.allow-serial-runners: true`, a run waits for the lock. Without it, a run
  fails after 5 seconds with "parallel golangci-lint is running", for a reason
  that is not in the change.
  - The wait of golangci-lint has no limit, and `run.timeout` starts only after
    it. So `scripts/lint.sh`, which `make lint` runs, gives the wait and the two
    runs of the linter 900 seconds together (`LINT_LIMIT` in the `Makefile`).
    `TestLintConfigCatchesSeededViolations` has 5 minutes, because a plain
    `go test` ends a package after 10. At the limit the check fails and names this
    section.
  - The 900 seconds are for the wait for one whole run of another project and then for
    the own run, both on a busy computer. They leave much room: on 2026-12-28, one
    `make lint` took 17 seconds with empty caches and 5 seconds with full ones, at a
    load of about 20 on a computer with 24 processors.
  - `scripts/lint.sh` needs `timeout`, which macOS does not have. Without it, the
    linter runs with no limit, and the script says so.
  - **When a check fails at the limit**, look which run holds the lock:
    `ps -eo pid,etime,args | grep -E '[g]olangci-lint|[a]gent-team-lint'`. When the
    other run works, wait for its end and run the check again. When it hangs, tell
    its owner. In a team, a member tells the lead, and the lead asks the user. Stop
    only a run that you started. Do not remove the lock file: a new run then makes
    another file, and two runs work at the same time.

### 4. Module checks

- `go mod tidy` must produce no change, for the core module and the tools module.
- `go mod verify` must pass.
- The golangci-lint version that `internal/tools/go.mod` requires must be equal to
  the `version:` in `.custom-gcl.yml`. The script `internal/tools/cmd/modcheck`
  checks this. `depguard` checks the imports of the core module (see above). Dependabot
  updates only `go.mod`, so a golangci-lint update must also change
  `.custom-gcl.yml`. `.github/dependabot.yml` has a comment about this.

### 5. Tests

- Tests run with `go test -race -shuffle=on -count=1 ./...`. `make test`
  skips the timing test `TestBuildUnder200ms` in that run, and runs it alone
  after it, because tests of other packages that run at the same time
  distort its measurement. The run of the timing test has no `-race`
  ([Performance](../20-config-generator.md#11-performance) gives the reason).
- Each run of `go test` in `make test` has a limit of 30 minutes for each test
  package (`TEST_LIMIT` in the `Makefile`). The default of `go test` is 10 minutes.
  - On 2026-12-29, `internal/claude` reached the 10 minutes in CI: 600 seconds in
    run 52489287131 of `ci.yml`, in the first run of `make test`, which runs all
    packages with the race detector. The job failed with no failed check, and the
    runs after it did not start.
  - Later that day, with the limit of 30 minutes, run 52531090341 took 438 seconds
    in that run, and 272 seconds in the second run of `make test`, which runs all
    packages without the race detector. The load of the runners is not known. The
    times of CI vary much, so the limit is three times the 600 seconds at which the
    first run was stopped.
  - The cost: a test that hangs fails after 30 minutes, and not after 10.
  - A plain `go test` keeps the limit of 10 minutes.
  - On a slow machine, a person can give each package more time with
    `make test TEST_LIMIT=60m`.
- `cmd/agent-team` and `internal/claude` together run fewer than 500 processes at
  a time, threads counted. On 2027-01-01,
  `go test -race -count=1 -shuffle=on ./cmd/agent-team ./internal/claude` on 21
  processors took 27 and 101 seconds, and had at most 131 processes, or 384 with
  their threads. On 4 processors it had at most 92 processes, or 169 with their
  threads, and `internal/claude` took 390 seconds with a high load.
- The macOS job of the Platforms workflow runs the tests of the root module in
  the same two runs, so that the timing test runs alone there too. It runs the
  second one also after a failed first one. A test of `internal/tools` fails when
  the job and the `Makefile` name the timing test differently, or when the name
  matches no test.
  - macOS has bash 3.2, and tests compare the guard with forms of a newer bash.
    So the job first installs the bash of Homebrew, puts it first on the `PATH`
    and prints its version. The version is not pinned: a new bash can break the
    job, and the person who starts the job sees that.
  - Each package has a limit of 60 minutes, `TEST_LIMIT` in the job, and the job
    has 75. The packages run at the same time, so the job needs the time of the
    longest one and of all its other work, such as the build of the tests. A
    test of `internal/tools` checks that the limit of a package ends before
    that of the job.
  - A run on macOS does not compare the guard with bash in these nine tests of
    `internal/claude`, which skip there:
    - The removal forms, which need the GNU programs:
      `TestGuardEmptyValueNamesTheFolder`, `TestGuardPlainRemovalAgreesWithBash`,
      `TestGuardRecursiveRemovalAgreesWithBash`,
      `TestGuardRemovalFormsAgreeWithBash`, `TestGuardRemovalNotCovered`,
      `TestGuardRemoversComeFromHelp` and `TestGuardTarFoldersAgreeWithBash`.
    - The reads of a secret, which need `/proc`:
      `TestGuardSecretFormsAgreeWithBash` and
      `TestGuardSecretReadAgreesWithBash`.
  - Some forms of the other comparisons use a program or an option that macOS
    lacks, such as `timeout` or `cp -t`, or can refuse, as `nohup` does when it
    cannot leave the console. `programNeeds` in
    `internal/claude/guard_programs_test.go` lists them. A comparison probes
    each one, leaves out the forms of a program or an option that the system
    refuses, and logs their number. The guard still decides these forms. On
    Linux the number is 0, and the test fails if it is not.
  - The job runs its tests with `-v`. Without it, `go test` prints one `ok` line
    for a package that passes. With it, the log of the test step shows each
    number of left out forms in a line with `forms left out`, and each test that
    skips in a line with `--- SKIP`, next to its reason.
  - The `~` of a bash can keep the `HOME` of the environment of the process, and
    not the one that a call sets. This explains the word lists of the bash of
    Homebrew in the two runs of 2027-01-01. `TestGuardValuesAgreeWithBash` asks
    bash which `HOME` its `~` takes. With a bash that keeps the first one, the
    test excuses a list of words that only such a `~` explains. It logs the
    number of these lists, and each of its two comparisons fails with more than
    10 of them.
  - The first step of the job prints what the machine is: the processors, the
    limits on processes, the architecture, and where `timeout`, `gtimeout`,
    `cp` and `install` are. It cannot fail the job.
  - The run 53186069002 of 2027-01-01 passed on `5f00e503`. It tested all
    packages with the race detector, on 3 processors with a limit of 1333
    processes. `internal/claude` took 1716 seconds and `cmd/agent-team` 431
    seconds. The test step ran from 19:13 to 19:42 UTC, and the whole job from
    19:13 to 19:43 UTC. The first run of that day, 53166230925, failed, and
    `internal/claude` took 1798 seconds there.
  - [ADR 0063](../90-decisions/0063-bash-and-time-limit-of-the-macos-job.md)
    has the reasons for the bash and the limits.
- `make test` runs the tests that compare the paths of their folders also with a
  `TMPDIR` that is a link to a folder outside `/tmp`, in one more run without the
  race detector (`LINK_TESTS` in the `Makefile`). `TMPDIR` can be such a link, as
  on macOS, and the code resolves links. A test of `internal/tools` pins the link
  and the names of the tests.
- A test that starts bash calls `testutil.NeedBash` with the version that it
  needs: the first of the releases 3.2, 4.4, 5.0, 5.1, 5.2 and 5.3 from which it
  passed with each later one. With an older bash, or with none, the test fails
  and names both versions. It does not skip: the other tests still run, and a run
  with a bash that is too old cannot pass, in the macOS job too. All tests pass
  with bash 5.3. Two tests give bash the forms with `${ command; }` only from
  bash 5.3, and with an older one they check these forms with the guard alone. So
  they name an older version.
- The tests need `python3` 3.10 or later on `PATH`. A test of `internal/session`
  runs the hooks and the `te` command of the TokenEconomizer plugin copy in
  the core library, and fails when `python3` is missing. The tests only run
  Python; contributors install no Python package or tool.
- A coverage ratchet keeps coverage high and stops it from dropping.
  - A committed file, `.coverage-baseline.json`, holds a floor (80%), a tolerance
    (0.1 percentage points), the total coverage of the core module, and the
    coverage of each package.
  - The totals exclude `internal/testutil`.
  - A check fails if the total is less than the floor, or if the total or any
    package drops by more than the tolerance. A gain in one package cannot hide a
    drop in another package.
  - A new package starts with its first measured value. A removed package leaves
    the baseline. CI reports a removed package, so the commit that removes it
    needs the `Coverage-Lower` trailer.
  - If the module has no statements to cover, the check passes with a note.
  - **`make test` raises the baseline.** After the check passes, `make test`
    writes each higher number to the file. It never lowers a number. When the
    environment variable `CI` is set, `make test` only checks and does not write
    the file.
  - The pre-push hook runs `make test`. If the baseline went up, the hook stops
    the push. Commit `.coverage-baseline.json`, then push again.
  - CI runs the same check. CI never writes or commits the file.
  - CI compares the baseline file at the head with the baseline file at the base.
    For a push, the base is the commit before the push. If that commit is not
    available (a new branch or a force-push), the base is the parent commit. For
    a pull request, the base is the base branch.
  - CI fails if the baseline file at the head weakens the ratchet: a lower floor,
    a higher tolerance, a lower total, a lower package, or a removed package. To
    allow this on purpose, put the trailer `Coverage-Lower: <reason>` in the
    message of one of the pushed commits.
- A function coverage check fails `make test` for a function of the product
  that no test covers ([section 13](#13-orphan-checks)).
- A small goroutine-leak checker in `internal/testutil` replaces `goleak`. The
  `goleak` module is not on the dependency list of the core module.
  - The checker is built with this work, with its own tests.
  - The checker records the IDs of the goroutines that exist before the tests.
    A goroutine with a new ID that still runs after the grace period is a leak.
    The checker ignores goroutines whose top function is in the `testing` or
    `runtime` packages.
  - Each package that starts goroutines calls the checker from `TestMain`. This
    rule is a documented convention. No tool enforces it.
- `testutil.RunChild` runs a test again in a child process of the test binary,
  with one environment variable set. A test of a check uses it: the child
  gives the check a wrong input, and the test checks that the child fails.
  - The child reads the variable with `testutil.ChildValue`. That function
    ignores a value that the parent inherits from its own environment.
  - The child gets the time that is left before the deadline of the parent as
    its `-test.timeout`, so a hung child does not outlive the parent.
- `testutil.AssertGolden` compares the output of a test with a golden file in
  `testdata/`. A normal run only reads the file. With
  `AGENT_TEAM_UPDATE_GOLDEN=1`, it writes the file first.
- `testutil.CountCases` counts the cases of a test that loops over cases. Each
  case calls the function that it returns after it compared its result. When
  the test ends, it fails if the count is not the wanted number.
- `testutil.PagePart` returns a part of a page of the repository, for a test that
  compares the page with the code. It fails when the start or the end of the part
  is not on the page.
- `testutil.IgnoreCase` gives a test a disk that ignores case, also on Linux. It
  links each name of another case that the test passes to the entry on the disk,
  and it returns a folder listing without these links. On a disk that ignores
  case, it makes no link.
- `testutil.GitEnv` gives an environment for a git command of a test. It drops
  each `GIT_` variable of the caller (`testutil.WithoutGitVars`), so that the
  command does not take its repository from a variable such as `GIT_DIR`. A git
  hook and `git rebase --exec` set `GIT_DIR` in a linked worktree, so a test run
  below one of them needs this. It also ignores the git configuration files of
  the user and fixes the author, the committer and the dates. `testutil.Git` and
  `testutil.GitCommand` run git with it. The tools module does not require the
  core module, so its tests give git fixed lists of variables, with no `GIT_`
  variable of the caller.
- `internal/testutil/testdata/gitconfig` turns off the automatic maintenance of
  git for the git commands of the tests. `git commit`, `git merge`, `git fetch`
  and `git push` else start it in the background, where it makes and removes
  `objects/maintenance.lock` while a test compares the files of the repository.
  The file sets `maintenance.auto=false`, the setting that stops this process.
  `testutil.GitEnv` and the lists of the tools module name this file in
  `GIT_CONFIG_GLOBAL`. It is a file, because git does not give the settings of
  `GIT_CONFIG_COUNT` and of `git -c` to the process that receives a push.
  - `TestGitStartsNoMaintenance` asks git which processes it starts, with the
    file and, as a control, without it.
  - The setting is not in the configuration of a test repository, and a test does
    not give `testutil.GitEnv` to a git command of the product. Else
    `TestPlanChangesNoRepository` could not see that `agent-team task cleanup`
    starts the maintenance. The control of that test, a plain `git fetch` with
    the git command of the product, then packs no objects and fails.
  - `TestSetupsUseTheGitOfTests` fails when a setup of `internal/taskclean` uses
    the git command of the product. It passes these forms, each a case of
    `TestGitUses`:
    - a call through the field, `taskclean.Hooks{Git: gitCommand}.Git(...)`;
    - `internal/gitcache` imported under another name;
    - a setup inside the function that is the value of `Hooks.Git`.
  - The template of the guard tests in `internal/claude` uses the file for its
    setup. The forms of git that run in a copy do not, because the tests examine
    what git does. Their home folder sets `maintenance.autoDetach=false`, so that
    a form waits for its maintenance. `TestGitTemplateMaintenance` checks both.
  - In each other package, no test checks that a setup uses this file.
  - `go test -trimpath` removes the path of the source, so git does not find the
    file, and `TestGitStartsNoMaintenance` fails.
- `TestTestsStartGitWithoutCallerVariables` in `internal/tools` reads the syntax
  of each function of a test file or of `internal/testutil`. A function starts
  git here when it calls `exec.Command` or `exec.CommandContext` with the
  program written as `"git"`. The sources of an environment are
  `testutil.GitEnv`, `testutil.WithoutGitVars`, `childEnv`, `gitFormEnv` and
  `scriptEnv`. For each such start, the function needs one value for an `Env`
  field that is a call of a source, a list written in the function, a variable
  that `:=` or `=` set to one of these, or an `append` to one of them. The test
  also fails when a function that starts git, or a source, calls `Environ`
  outside the arguments of a source. It trusts the names of the sources and the
  lists. It passes at least these forms, each a case of `TestGitStartsPasses`:
  - the program `git` from a shell or a variable, or as a path;
  - `os/exec` imported under another name;
  - an `exec.Cmd` written as a literal, and a start at package level;
  - a list or an `append` that takes a variable of the caller, for example with
    `os.Getenv`;
  - a function with one of the trusted names that keeps the variables of its
    argument;
  - in one function: two commands where one gets two `Env` values and the other
    none, an `Env` set after the start, and an `Env` set in one branch only.
- When fuzz targets exist, CI runs each target for 30 seconds.
- Tests that run `hc` or `claude` have the `live` build tag. `make test` does
  not run them. They give each `hc` and `claude` that they start an environment
  with no `GIT_` variable of the caller.

### 6. Security and supply chain

- `govulncheck ./...` runs on each push and every week.
- `gosec` runs as a golangci-lint linter.
- Dependabot opens update requests for the Go modules, `markdownlint-cli2` and
  GitHub Actions, once a week. The version updates of all Go modules come in one
  pull request, because separate ones change the same `go.mod` and `go.sum` and
  conflict. A security update still gets a pull request of its own: the group
  does not set `applies-to`, so it is only for version updates.
- Each GitHub Action is pinned to a full commit SHA, with the version in a comment.
- Workflows request the minimum permissions: `contents: read`.
- `actionlint` and `zizmor` check the workflow files. `zizmor` runs only in CI.

### 7. Docs checks

- The Go test `TestDocsConsistency` in `internal/tools` checks the docs. `make test`
  runs it, so it runs in the pre-push hook and in CI. It fails in these cases:
  - A file in `docs/90-decisions/` has no row in the ADR index, or a row of the
    index names a file that does not exist.
  - A content page has no `> **Status:**` line below its title. ADRs, research
    notes, plans, reports, the item files of the backlog
    (`docs/80-development/backlog/`) and `README.md` index pages need no status
    line.
  - A relative link or a `#anchor` in `docs/`, `CLAUDE.md`, `README.md` or
    `.claude/rules/` does not resolve.
  - A Go package of the core module is not in the package map of `CLAUDE.md`, or
    the package map names a docs path that does not exist.
  - A page in `docs/` has no link from another file
    ([section 13](#13-orphan-checks)).
- The Go tests of the lesson files, the item files and the two generated
  indexes are in `internal/resolve` and run with `make test`. They are in
  [Backlog items and generated indexes](60-backlog-and-indexes.md), the one home
  of their rules. A failure of an index test names `make index`.
- The Go test `TestDocComments` in `internal/tools` checks the doc comments of
  the exported API. The standard and the rules of the check are in
  [Doc comments](20-doc-comments.md).
- `make mdlint` runs `markdownlint-cli2` on all Markdown files. The pre-push
  hook and the CI `docs` job run the same target, so they use the same version.
  - `internal/tools/mdlint/package.json` names the exact version, and
    `package-lock.json` locks it and each of its dependencies by hash. `make`
    installs them with `npm ci --ignore-scripts`. Dependabot updates them.
  - `make mdlint` lints the files that `git ls-files` gives: the tracked files
    and the untracked files that git does not ignore. So it skips
    `.worktrees/`, `node_modules/` and each other ignored path.
  - The CI `docs` job installs Node.js 22 with `actions/setup-node`.
  - The configuration file is `.markdownlint-cli2.yaml`. All default rules
    are on, except two rules that conflict with the docs style:

  | Rule | Reason |
  |---|---|
  | MD013 (line length) | Many docs put a paragraph or a list item on one line. The docs style does not wrap lines at a fixed width. |
  | MD060 (table column style) | The docs use compact delimiter rows (`\|---\|---\|`) with padded cells. The rule reports this as a mixed style. |

- The checks below run only in CI.
- `lychee` checks all links in Markdown files. It checks local links on each run.
  It checks external links only in the weekly run, so that a slow site cannot
  block a merge.

### 8. Pre-push hook

- The hook is `.githooks/pre-push`, a POSIX shell script.
- `make hooks` turns on the hook with `git config core.hooksPath .githooks`.
- The checks run on the working tree. The working tree must agree with the pushed
  commits. If a file of this list has uncommitted changes, or such a file is
  untracked, the hook lists the files and stops the push: the `.go`, `go.mod`,
  `go.sum` and `.md` files, the markdownlint configuration files, the
  `package.json` and `package-lock.json` of `internal/tools/mdlint`, and
  `scripts/clean-env.sh`. The list does not have each file that the checks read.
  For example, it has no workflow file.
- The hook builds the lint binary and installs `markdownlint-cli2` with
  `make tools`. If this fails, the hook stops the push.
- The hook runs the format check, the lint, the Markdown lint, the module
  checks, and the tests with the coverage ratchet
  (`make fmt-check lint mdlint modcheck test`). A push that drops
  coverage is refused.
- After these checks pass, the hook runs the two live git tests of the guard,
  `TestLiveGuardGitCommands` and `TestLiveGuardGitForms`, when the push changes a
  file in `internal/claude/`. They compare the guard with the installed git, take
  minutes, and need no `hc` and no `claude`. No other check runs them, and before
  2026-12-28 one of them was red for three days and nobody saw it.
  - The hook reads the refs of the push from its input, as git gives them, and
    compares the commit of the remote with the pushed one. It takes the whole
    folder, so that no list of files can miss one.
  - It also runs the two tests when it cannot tell what the push changes: for a new
    branch, and for a commit of the remote that the clone does not have. A push that
    only deletes refs does not need them.
  - Without a remote, as in `make push`, it has no input, and compares `HEAD` with
    the upstream of the branch. With no upstream, it runs them.
  - `go test` passes when its pattern matches no test, and when a test skips itself.
    So the hook also stops the push unless the two tests passed.
  - The two tests have 30 minutes (`-timeout 30m`). `go test` ends a package after 10
    minutes, and the two took 94 seconds at a load of 4 and 166 seconds at a load of
    about 35. So 30 minutes is about ten times the run on a busy computer.
- If `make test` raised the baseline, the hook stops the push and tells you to
  commit `.coverage-baseline.json`. The hook does not stage files. It does not run
  the live git tests first, because the next push runs each check again.
- The hook compares files with `git diff --no-ext-diff`. With `diff.external` and
  `diff.trustExitCode` in the settings of the user, a plain `git diff --quiet` can say
  that nothing changed. The hook then left out the live git tests and did not see a
  raised baseline.
- The hook does not run `govulncheck`, because its result depends on a remote
  database and not on the change.
- If a check fails, the hook stops the push and shows the findings.
- The hook saves the output of the checks in `pre-push.log` in the git
  directory (`git rev-parse --git-path pre-push.log`). Each run replaces the
  file. If a check fails, the hook also copies the file to
  `pre-push-failed.log`, so that a failure can be diagnosed after later runs.
- Each log starts and ends with the time, the commit and the load of the
  machine, because the time of the tests depends on the load.
- The hook runs `make` and `go` in a clean environment (see
  [Tested notes](#tested-notes)). It reads the function for this from
  `scripts/clean-env.sh` of the working tree, after it has refused uncommitted
  changes. The settings of the shell and the
  values saved with `go env -w` do not change the checks.
- If a tested note matches, the hook skips the checks (see
  [Tested notes](#tested-notes)).
- After the checks pass, the hook writes a tested note on the commit that it
  tested, and pushes `refs/notes/tested` to the remote (see
  [Tested notes](#tested-notes)). It pushes the notes with `--no-verify`, so
  the hook does not run again. If a condition for the note is not true, for
  example the working tree has changes, the hook prints why it writes no note,
  and the push continues.

### 9. Commit check

`scripts/check-commit.sh` runs checks on one commit in a new checkout, in a
temporary folder of its own. A person or an agent uses it to check a commit
without a worktree that someone else works in. Run it from a checkout or a
worktree of the repository:

```sh
sh scripts/check-commit.sh <commit>
```

- `<commit>` is one name that git resolves to a commit, for example a full or
  short id, a branch or a tag.
- The script that runs is the file that you name, not the file of the checked
  commit. Run a copy of the script, with `clean-env.sh` beside it, that the
  author of the checked commit cannot change.
- The script makes a scratch folder with `mktemp -d`, in the `TMPDIR` of the
  caller or in `/tmp`. It sets `HOME`, `XDG_CACHE_HOME` and `TMPDIR` to folders
  in it, and unsets `GOPATH`, `GOCACHE` and `GOMODCACHE`. So the Go caches, the
  Go telemetry, the npm cache and the temporary files of the checks are in the
  scratch folder, not in the folders of the user. The checks run the tools that
  `PATH` names.
- The caches start empty. So the run needs the network, and it takes longer
  than a run in a worktree.
- The script prints the path of the scratch folder. At the end, also after a
  failure or a signal, and after it removes the checkout, it runs
  `go clean -cache -modcache` in the clean environment of the run. So the Go
  build cache and module cache do not stay. The rest of the folder, for example
  the npm cache and the node compile cache, stays for the operating system to remove.
- `go clean` removes the folders that `go env` names. So the script runs it only
  when `go env GOCACHE` and `go env GOMODCACHE` both name a folder in the
  scratch folder. If not, it removes nothing and prints a warning with the
  paths. It runs both commands in `/`, with `GOTOOLCHAIN=local`. So the go on
  `PATH` runs itself, and not a toolchain in the module cache that it removes.
- The script runs `git`, `make` and `go` in the
  [clean environment](#tested-notes). It runs `git` with the hooks off, so the
  checked commit does not run a git hook.
- The checkout is a detached git worktree in the scratch folder. Before the
  checks, the script stops if `git status --porcelain --ignored
  --untracked-files=all` prints a line, or if `HEAD` is not the commit.
- The checks run in this order, and the first failure stops the run:
  `make tools`, `CI=1 make test`, `make mdlint` and
  `go run ./cmd/agent-team validate`. The script does not run `fmt-check`,
  `lint`, `modcheck` or `vuln`.
- The run also fails if `make mdlint` does not print `Linting: <n> files` with
  `<n>` above 0.
- After the checks, the run fails if they changed a tracked file or left an
  untracked file. Ignored files are permitted.
- The script removes its checkout after success, after a failure and after
  `HUP`, `INT` or `TERM`. It uses `git worktree remove`. If git refuses, it uses
  `--force`, only on the path that this run made, and only when `git worktree
  list` names that path. The script deletes files only with `git worktree
  remove` and `go clean`.
- A signal that only the script receives takes effect when the running command
  ends. After `KILL` or a loss of power, the checkout stays. Then remove it with
  `git worktree remove`.
- The exit status is 0 only when each check passed and the checkout is removed.
  A Go cache that stays gives a warning and does not change the exit status.
- The script is not a sandbox. The `Makefile` and the tests of the checked
  commit run with the rights of the user.

### 10. Makefile

| Target | Purpose |
|---|---|
| `make tools` | Build the custom lint binary and `bin/deadcode`, and install `markdownlint-cli2` with `npm ci`. |
| `make fmt` | Format the code. |
| `make lint` | Run golangci-lint with NilAway on both modules, in the [limit of its time](#3-lint-configuration-golangciyml), then `deadcode` on the core module. |
| `make mdlint` | Run `markdownlint-cli2` on all Markdown files. |
| `make modcheck` | Run the module checks. |
| `make test` | Run the tests with race detection, shuffle, and coverage, then the coverage ratchet and the function coverage check. |
| `make vuln` | Run `govulncheck`. |
| `make hooks` | Turn on the pre-push hook. |
| `make index` | Write the lesson index and the backlog index again from the files. |
| `make check` | Run `fmt` in check mode, `lint`, `mdlint`, `modcheck`, `test`, and `vuln`. |
| `make push` | Run the checks of the pre-push hook, then `git push`. |

`make push` runs the hook without a remote before the push starts. A run that
passes writes a local tested note. Then `git push` runs the hook again. The
hook finds the note, skips the checks and pushes the note (see
[Tested notes](#tested-notes)). So the connection to the remote is not open
while the tests run, and a long run cannot make it time out. `make push` stops
before the checks if the pre-push hook is not on, or if the working tree has
changes, untracked files included, because such a tree gets no note.
`make push` runs `git push` with no arguments, so a new branch needs an
upstream. If the push fails for that reason, run `git push -u origin <branch>`.
The hook skips the checks, because the note is already written.

### 11. Editor integration

- The repository has a committed `.vscode/settings.json`. It sets the Go extension
  to use `bin/agent-team-lint` as the lint tool, with the repository
  `.golangci.yml`.
- The settings also turn on `gofumpt` formatting and the `staticcheck` analyzers in
  `gopls`.
- As a result, VS Code shows the same findings as the hook and CI while you type.
- If the lint binary is not built yet, run `make tools` once.

### 12. First package

- The first Go package is `internal/testutil`, with the leak checker, the
  child runner, the golden-file helper, the case counter and the git fixtures.
  It gives the tools a package to analyze.

### 13. Orphan checks

Four checks find a thing that nothing uses: a fragment or a role section of
a protocol, a docs page, a function that nothing calls, and a function that no
test covers. They run in
`make lint` and `make test`, so they run in the pre-push hook and in CI
([ADR 0018](../90-decisions/0018-review-rules-in-core.md)).

- **Fragments.** `TestFragmentsAreIncluded` in `internal/resolve` reads two
  folders of this repository: `library/` and `.agent-team/`. In each it reads
  the persona, team and capability files (`personas/*.yaml`, `teams/*.yaml`
  and `capabilities/*.yaml`), the fragments (`fragments/*.md`) and the role
  sections of the protocols (`protocols/*.md`). It fails for a fragment that
  no `{{include "path"}}` reaches, and for a section that no
  `{{include "path#role"}}` reaches. The test finds the includes with the
  patterns of the expander (`resolve.IncludeMatches` in `export_test.go`), so
  text that starts like an include and is not one is an error. It takes each
  include as the build does (`resolve.IncludeTarget`), so an include that the
  build refuses, for example a protocol with no role, is an error too. A
  fragment counts as used
  when a chain of includes that starts in a persona, team or capability file
  reaches it. So a fragment that only a used fragment includes is used, and
  a fragment that only an unused fragment includes is not: two fragments that
  include each other, and nothing else includes them, are both unused. A core
  fragment that only a project persona includes (`core:fragments/x.md`) is
  used. A role section is used in the same way, and the includes of a section
  count only when the section is used. The test counts the fragments and
  sections that it checked. It fails if that count for the core library is not
  the number that the test gives, or if it checked no fragment of the project
  layer. It does not read the project of a user of agent-team: it is a test
  of this repository.
- **Docs pages.** The check "pages linked" of `TestDocsConsistency` fails for a
  page below `docs/` that no other file links to. These files are the sources
  of links: the Markdown files that the other docs checks read (`docs/`,
  `README.md`, `CLAUDE.md` and `.claude/rules/`) and the Markdown files of
  `.agent-team/`, except the folders that `.agent-team/.gitignore` lists
  (`sessions/` and `state/`), which a build writes. Only
  an inline link `[text](path)` outside a code span and a code block counts.
  A link with an anchor counts as a link to the file. A link from a page to
  itself does not count. The check has one exemption: a `README.md` page is
  the index of its folder and needs no link, and no other page of the folder
  is excused by it. An ADR needs its row in the ADR index (the ADR index check
  already asks for it), and a plan or a research note needs a link like each
  other page: the `README.md` of `docs/80-development/` lists the plans, and a
  research note is linked from the page that uses it. The check reads
  the files of these folders, and skips only the reports that git ignores,
  `docs/80-development/plans/*-report.md` (a line of `.gitignore`, which a
  test checks), so a local report cannot link a plan. A page named
  `*-report.md` anywhere else needs a link like each other page. The check
  fails if it finds fewer than 30 pages.
- **Dead code.** `make lint` runs
  `sh scripts/deadcode-check.sh bin/deadcode -test -tags live,sourcescheck ./...`
  on the core module. The tools module has no product code. `deadcode`
  exits 0 when it finds dead code, so the script fails on any output, and on
  a failure of `deadcode`. `-test` makes a function that only a test calls
  count as used. The tags are the `build-tags` of `.golangci.yml`
  (`TestLintTagsAgree` checks that the two lists are equal), so a function
  that only a live test or the source checks call counts as used too.
  `deadcode` reports functions only: not a constant, a type, a variable or an
  unused parameter (the linters report these). `make tools` builds
  `bin/deadcode` from the version that the tools module pins, as it builds the
  lint binary. So `make lint` needs no network after `make tools`: the
  pre-push hook and the commit check run `make tools` first.
- **Function coverage.** `make test` fails for a function of the product with
  0.0% coverage, except the functions that `.coverage-funcs.json` names. The
  check reads a second profile, in which each package is measured through the
  tests of all packages (`-coverpkg=./...`), so that a helper that other
  packages use, such as one of `internal/testutil`, counts as covered. The
  ratchet keeps its own profile, so its numbers do not change.
  `covercheck -funcs` reads the output of `go tool cover -func` for that
  profile.
  - Each entry of the allow list has a file (relative to the module), a
    function name and a reason. An entry covers each function of that name in
    that file. The list holds `main` of `cmd/agent-team` only: it ends with
    `os.Exit`, so a test cannot call it.
  - The check fails for an entry with no reason, for an entry that names no
    function, and for an entry whose function a test covers, so the list
    holds no stale entry.
  - It fails if the report has no function, because a check that compared
    nothing proves nothing, and it prints how many functions it checked.
  - It never writes a file, so it also runs when `CI` is set.
  - A file that has a build tag that `make test` does not set (`live`,
    `sourcescheck`) is not in the profile, so the check does not see its
    functions. The linters and `deadcode` read those files.

### 14. Message check, same-kind search and limits

Three scripts of this repository serve the definition of done of the developer
([process feedback design, section 4.1](50-process-feedback.md#41-the-definition-of-done-of-the-developer),
checks 6 and 8) and the landing of a task. They are not part of `make check`.
Each runs in the git repository of the current folder, prints its error as
`<script>: <message>` on standard error, and exits 1 for each failure. The fourth,
`bounded.sh`, runs a command in limits, and has exit codes of its own.

```sh
sh scripts/check-messages.sh <base>
sh scripts/same-kind.sh '<pattern>'
sh scripts/check-closes.sh <base> <file>
sh scripts/bounded.sh <memory> <processes> <seconds> <command> [argument...]
```

- `check-messages.sh` checks each commit in `<base>..HEAD`. It fails for a
  `Co-Authored-By` line in any letter case, a "Generated with" line, a process
  word (`wave`, `round`, `slice`, `phase`, `batch` or `stage` with a number, or
  an owner decision ID such as `T-44`), the line `# Conflicts:`, a merge commit, a
  base that is not a commit, a range with no commit, and a message that it cannot
  read or search. After a conflict in a rebase, `git commit --no-edit` keeps the
  line `# Conflicts:` in the message. `git commit --no-edit --cleanup=strip`
  removes it, and with `--amend` also from the last commit. The script allows a
  step of a document, such as `step 3`, and a lesson ID, such as `I-77` or `L-20261216-e03781`, because a
  commit that updates a lesson names it. A carriage return ends a line, so a
  CRLF message is read as lines. It prints
  `check-messages: checked <n> commits` when it passes. The words of the rule
  are a project choice, so the script is not in the core library.
- `same-kind.sh` prints `<file>:<line>` for each hit of the pattern in the files
  that `git ls-files` lists, with the lines of each file joined, so that
  `\s+` between two words matches a line end. `<line>` is the line of the first
  character of the hit. It ignores letter case, skips a binary file, a file that
  git does not list and a file that is deleted in the working tree, and exits 0
  after a search, with hits or with none. A tracked file that it cannot open, for
  example one that the user may not read or a link to a missing file, is a failed
  search, because a search that did not read a tracked file must not look
  complete. So is a list of files that git cannot give, and a run outside a work
  tree. It runs from any folder of the work tree and searches all of it. It opens each file by its exact name, so that no name runs a command,
  opens another file or is read as a switch of Perl. `<file>` is the name as it
  is, so a name with a newline gives a hit on two lines. It needs `perl` 5.22 or
  later, for the `<<>>` operator: the tool `rg` is not installed in the dev
  environment.
- `check-closes.sh` compares the item IDs of the `Closes:` line of one file with
  the item files that the branch adds to `done/` or `closed/`. The rules, the
  output and the exit codes are in
  [Backlog items and generated indexes](60-backlog-and-indexes.md#7-the-checks).
  `scripts_closes_test.go` of `internal/tools` runs it against `git` in
  temporary repositories, for 21 cases and the arguments.
- `scripts_git_test.go` of `internal/tools` runs the other two scripts against `git` in
  temporary repositories. For `same-kind.sh` it compares the hits with those of
  the Perl command that the definition of done gave before the script. That
  command opens a name as Perl's two-argument `open` reads it, so it is run only
  on the fixed names of the test.
- `bounded.sh` runs a command with a limit on the memory, on the number of
  processes and on the time of all processes in its scope together, for
  example `sh scripts/bounded.sh 4G 400 600 <command>`. The memory is a number of
  bytes, or a number with `K`, `M`, `G` or `T`. The number of processes is 2 or
  more, because the shell that reports is one process of the scope: with 1, the
  command cannot start.
  [Section 13.8 of the process page](50-process-feedback.md#138-the-briefs-of-the-lead)
  says when a member uses it. The reason is a probe with no limit, which probably
  stopped the whole team on 2026-12-28. `ulimit -v` is no way to do this, because it
  counts for each process and not for the group.
  - The command runs in a scope of the user manager of systemd, in a group of its
    own below the scope. When the scope reaches the memory limit, the kernel kills
    each process of that group (`memory.oom.group`). When the time limit is reached,
    systemd ends each process of the scope. The limit on the processes kills
    nothing: a new process then does not start.
  - The scope has the property `Delegate=yes`, so that systemd leaves the groups of the
    script in the scope alone. Without it, a probe that changed a property of the scope
    made systemd turn off the memory controller of the groups below it, and with it the
    kill of the whole group. The command can make groups below its own. The limits of the
    scope hold for them too, and the end of the run kills their processes.
  - The script turns on the memory limit for that group with a write of `+memory`. The
    kernel refuses the write while the scope has a process outside the groups below
    it. For a moment it still counts the `mkdir` of the script that just ended, and 4
    of about 9,400 runs did not start for that reason. So the script tries again each
    0.1 seconds, for 5 seconds. The longest delay in a probe was 6.44 ms. The wait
    costs time only when the command would else not run.
  - The command gets no swap (`MemorySwapMax=0`). With swap, the kernel can move the
    memory of the command there, and the command passes its limit with no kill. This
    is how the memory limit of a control group works. Nobody tried it here.
  - A command that starts a scope of its own, also with this script, is outside the
    limits of the outer run. The limits of the inner run still hold. For example,
    `make check` in this script runs `TestBounded`, which starts more scopes.
  - The scope has the policy `OOMPolicy=continue`. With `kill`, systemd gives the
    scope the result `oom-kill`, and GNOME shows an alert for it. Each `make test`
    reaches the memory limit one time, so each run on such a desktop would alert.
    With `continue` alone, the kernel kills only one process, and the rest of the
    command goes on. So the command has its own group.
  - At the end, and after `HUP`, `INT` or `TERM` to the script, it kills each
    process that is left in the scope, and then stops the scope. The kill is not enough:
    `systemd-run` can end before it is in the scope, and systemd then keeps the empty
    scope until its time limit, or starts it later and lists it as failed.
  - When a signal came before the command ran, the message says so. The script sets its
    traps before it makes its file and the scope. A signal before the traps, in the first
    few milliseconds, ends the script with no message. Then there is no scope and no
    file, and the command did not run. A signal to each process of the group, such as
    Ctrl-C, can also end the `mktemp` of the script after it made the file and before it
    gave the name. Then the empty file stays. `TestBoundedSignalSweep` sends signals at
    many moments, from the traps to a time when the command runs.
  - After a `KILL` of the script, nothing kills the processes of the scope before its
    time limit. systemd then still lists the failed scope, and the file of the report
    stays in the temporary folder. The same can happen to an inner run when the outer
    run ends.
  - A closed input of the script is an empty input for the command. The script gives its
    input to the command, and with a closed one the command would else not run.
  - A caller can ignore signals, and its programs then ignore them too. The script sets
    `INT`, `QUIT` and `TERM` back for the command. A shell ignores the first two for a
    command in the background, and the script starts the scope there. With `TERM`
    ignored, a run would end up to 90 seconds after its time limit, because systemd
    waits before it kills. `HUP` stays as the caller has it, so a run below `nohup`
    goes on after the end of the terminal.
  - It prints the peak of the memory and of the processes, how often a limit was
    reached, and the number of processes that were left, also in groups that the
    command made below its own. The part of the script that
    reads the numbers is outside the group of the command, so it reports after a kill
    by the memory limit too. It says that this limit was reached only when the kernel
    killed a process, and then gives no number of the processes left, because a
    killed process can still be there for a moment. A number that it did not read is
    `unknown`, for example after the time limit. A command can remove the file of the
    report, for example with `rm /tmp/tmp.*`. The script then does not say that the
    command did not run.
  - It exits with the code of the command. A run that systemd ended has the code of
    the signal, 137 or 143. The code is 2 with the usage for wrong arguments. It is 1
    when there is no scope with these limits, for example with no `systemd-run` or no
    user manager, or when the scope gets no group for the command. The message says
    which of the two it is. The command then does not run, because a run with no limit
    is what the script must prevent. So the script does not work on macOS.
  - It does not use `--collect` of `systemd-run`. systemd then forgets the scope
    after the time limit, and nothing can name that limit. The script removes the
    failed scope itself.
  - The numbers have limits of their own. A command can end with 137 or 143 for
    another reason, so read the text and not only the code. The peak of the
    processes includes the shell that reports.
  - `bounded_test.go` of `internal/tools` reaches each limit, and looks for processes
    in the group itself. It skips the cases with a scope only on a system with no
    user manager.

### 15. Phrase test

`TestSharedPhrases` in `internal/resolve` checks that the core library states
each rule in one place. It reads the embedded core library: each fragment
(`fragments/**/*.md`), each role section of each protocol and the `prompt` of
each persona. It reads a text as written: an include ends the run of words
where it stands, and the included file is a text of its own. The titles and
headings of a protocol and the other keys of a persona are not read.

A word is a run of letters and digits, in lower case. Each other character ends
a word. The number of a list item and a footnote mark are not words. A phrase
is a run of 8 or more words that two texts share, taken as long as it goes.

The test fails for a shared phrase that its allow list does not have. An
entry gives the phrase, the two texts and a reason. The test also fails for an
entry with no reason and for an entry that matches nothing. So a phrase that
grows or goes needs a change of its entry. The test counts the texts and the
pairs that it compared against fixed numbers. `TestSharedPhrasesScan` shows
each rule of the scan on small texts.

## Decided by the user

- Orphan checks, with the decisions of the owner of 2026-12-15 in
  [ADR 0018](../90-decisions/0018-review-rules-in-core.md): the four checks
  of [section 13](#13-orphan-checks), `deadcode` with `-test`, and a function
  coverage check with an allow list.
- The checks block in three places: on demand, in a pre-push hook, and in CI.
- NilAway runs inside golangci-lint as a module plugin.
- Every best-practice rule is on. A rule is off only for a documented reason.
- The setup includes source hygiene, test hardening, security and supply chain,
  and docs checks.
- Every Go file has the short SPDX header with the copyright of David Waltermire.
- CI is advisory, and the pre-push hook is the enforced gate.
- No more linters are turned off. Each finding is fixed, or suppressed on its
  line with `//nolint` and a reason.
- Coverage has a per-package ratchet. `make test` raises the baseline locally.
  The pre-push hook stops the push until the raised file is committed. CI only
  checks.
- The checks run before a push, not before each commit.
- Four decisions on CI (2026-12-28), after the repository became public:
  - No code scanning of GitHub. `zizmor` uploads no SARIF file, and the default
    setup, which runs CodeQL, stays off. A finding of `zizmor` then fails its job.
    With an upload it would not, and the job would need the permission
    `security-events: write`.
  - No required status check. CI advises, and the pre-push hook is the gate. Each
    landing is a direct push of a commit that has no run of CI yet, and a required
    check could stop such a push. Nobody has tested that.
  - Fuzz runs only on pushes to `main`, the checks of the sources run one time each
    week, and macOS runs only when a person starts it. These runs were left out to
    save minutes of Actions, and the owner kept the choice.
  - CI always runs `make test`. Before, it skipped the tests for a commit with a
    tested note. The reason for the change is in
    [ADR 0059](../90-decisions/0059-ci-always-runs-the-tests.md).
- The clean environment of the hook sets `GOWORK=off`, so the checks of the
  hook run in module mode, as in CI, also when a `go.work` file exists. Plain
  `make` commands do not change.
- The hook skips its checks only for the exact Go version of the note, not for
  another patch release. Each `go.mod` (the root module, the tools module
  and the actionlint module) has the same `toolchain` line, so the local Go
  command (with the default `GOTOOLCHAIN=auto`) and `setup-go` in CI use the
  same patch release for all the tests. Update the three lines together for
  each new patch release.
- The note gives the platform (`GOOS/GOARCH`). The hook skips its checks only when
  the platform of the note is its own platform.
- The hook runs `make` and `go` in a clean environment. It ignores the
  settings of the shell and the values saved with `go env -w`. It keeps the
  proxy and module download variables, because they do not change the
  result.
- CI runs `govulncheck` after the tests, also when the tests fail.
- The hook appends each run to the note, so the note keeps the runs of other
  machines.
- The pre-push hook skips its checks on each push when a tested note
  matches, not only in `make push`.
- The pre-push hook runs `make mdlint`, from a package that npm locks, so a
  Markdown error stops the push. Without Node.js and npm, the hook stops the
  push.
- Four limits are accepted. `git push --dry-run` still pushes a true note. A
  skipped run does not add a new random sample of the tests. The hook does not
  check git-ignored files. The skip trusts the people who push.
- The pre-push hook and the commit check source one script,
  `scripts/clean-env.sh`, for the clean environment.
- The commit check is a script and not a make target, because `make` runs a
  variable from its command line as a shell command. So an allow rule for a
  make target with an argument is not safe.
- The commit check uses an empty scratch home, so it needs the network. It
  also sets `TMPDIR` to a folder of the run, so that a tool does not use a
  cache of the user there. At the end, it removes the Go caches in that folder with `go clean`, only when both
  are in the folder. The rest of the folder stays for the operating system.
- The commit check always removes its checkout, and the script itself never
  runs a recursive delete. See [section 9](#9-commit-check) for the `--force`
  rule and for `go clean`.
- The commit check refuses a checkout that is not clean or not at the commit,
  and fails when `make mdlint` lints no file.

## Decided by the designer (reviewed)

- The leak checker is built now. Its use is a convention.
- The first package is `internal/testutil`.
- The strict settings for `errcheck`, `gocritic`, `revive`, `exhaustive`, and
  `staticcheck`. These settings follow the user decision to turn on every
  best-practice rule.
- `gochecksumtype` with a `//sumtype:decl` comment on each closed interface.
- The committed VS Code settings for in-editor findings.

## Left to the builder

- The exact NilAway commit, and the SHA pins for each GitHub Action.
- The exact `markdownlint` rule set. Start from the defaults and turn off a rule
  only when the existing docs show that it conflicts with the docs style.
- The CI job layout: separate jobs or one job with steps.
