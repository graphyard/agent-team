---
paths:
  - "**/*.go"
  - "**/go.mod"
  - "**/go.sum"
---

# Go code rules

These rules apply to all Go code in the repository.

## Hard rules

Each rule below is a recorded decision. Do not change a rule unless a new ADR in
`docs/90-decisions/` changes it.

### Dependencies

- agent-team is a command, not a library. The root `go.mod` can require only
  these modules:
  - `gopkg.in/yaml.v3`
  - `github.com/santhosh-tekuri/jsonschema/v6`
  - `github.com/BurntSushi/toml`
  - `golang.org/x/mod`
  - `golang.org/x/sync`
- A new dependency needs an ADR. Add it to the `depguard` list in
  `.golangci.yml` in the same commit.
- The development tools are in the tools module `internal/tools`. The core
  module never imports it.

### State and configuration

- Do not add package-level mutable state.
- Do not register components in `init()` functions.
- The caller creates each component and passes it in.

### JSON encoding

- Use `encoding/json`.
- Do not use `encoding/json/v2`. In Go 1.27, it is available only with a
  GOEXPERIMENT flag.

## Conventions

- Start each `.go` file with the license header:

  ```go
  // Copyright <year> David Waltermire
  // SPDX-License-Identifier: Apache-2.0
  ```

- Document the concurrency contract of each public type.
- Make errors work with `errors.Is` and `errors.As`.
- Give each sentinel error a matching typed error.
- Put a `//sumtype:decl` comment on each closed interface (an interface with an
  unexported method). `gochecksumtype` then makes sure that type switches handle
  each implementation.
- Fix each lint finding. If a fix is not correct for one line, suppress only that
  line with `//nolint:<linter> // <reason>`.
- Do not turn off a linter. The list of linters that are off is closed. The
  reasons are in `docs/80-development/10-static-analysis.md`.
- Go doc comments and package docs describe the current behavior only. Do not
  name slices (S1, S2, ...), plans or the roadmap, and do not use time words
  such as "for now", "not yet", "later" or "currently". Progress belongs in the
  status lines of `docs/`. The test `TestNoSliceReferencesInGoComments` in
  `internal/tools` checks this rule.

## Doc comments

- Follow [Doc comments](../../docs/80-development/20-doc-comments.md) for each
  exported identifier.
- State what the identifier does, in the present tense and plain technical
  English. Write short sentences. Do not use "should", "may" or "could".
- Give the unit of each parameter that has one, for example bytes or seconds.
- Tell what it returns and which errors. Name the sentinel and the typed error,
  for example "returns a `*DuplicateNameError` that matches `ErrDuplicateName`".
- Tell what a zero value or a nil input means, where it applies.
- For each exported type, state "safe for concurrent use" or "not safe for
  concurrent use". A plain value can state "safe for concurrent reads".
- Link related API with `[Name]` or `[pkg.Name]`.
- Never promise a panic. The API does not panic.
- The test `TestDocComments` in `internal/tools` checks the links, the
  concurrency contracts and the errors. To turn off one rule for one
  identifier, write `//doccheck:ignore <rule> <reason>`. The reason is
  required.

## Tests

- Write table-driven tests.
- Run all tests with `-race`, except the timing test `TestBuildUnder200ms`.
- Make each test run in parallel:
  - Call `t.Parallel()` as the first statement of each test and each subtest.
  - If a test runs many independent cases in a loop (table rows, fixtures),
    make each case a subtest that calls `t.Parallel()`.
  - Give each case its own state. Cases do not share a variable that one of
    them changes.
  - If a test reports a total of its cases, collect the total after the
    subtests end. For example, put the subtests in a group
    `t.Run("cases", ...)`, and log the total after that call returns.
  - A test that cannot run in parallel gives the reason in a comment.
    Valid reasons: the test counts the allocations or the goroutines of
    the whole process, it uses `t.Setenv` or `t.Chdir`, or it changes
    other state of the process.
    - A test that uses `t.Setenv` or `t.Chdir` gets a plain comment, for
      example `// Not parallel: t.Setenv changes the environment.`
      `paralleltest` already skips such a test, so a `//nolint` directive
      on it is unused, and `nolintlint` reports it.
    - Each other serial test gets `//nolint:paralleltest // <reason>`.
    - `TestMain` is not a test and needs no comment.
  - If one test takes more than 30 seconds with `-race`, split its work into
    parallel subtests, or put the long part behind an environment variable.
  - Check: the linters `paralleltest` and `tparallel` check the calls of
    `t.Parallel()`. No linter finds a serial loop of independent cases, so
    the reviewer looks for one.
- Use `testing/synctest` for behavior that depends on time.
- Tests do not run `hc` or `claude`. Put each test that runs one of them
  behind the `live` build tag. `make test` does not run live tests.
- If a package starts goroutines, call `testutil.VerifyTestMain` from its
  `TestMain`. The function fails the tests if goroutines leak.
- Golden files are the expected output of a test, stored in the `testdata/`
  folder of the package, for example the expected session folder of a build.
  Commit them. They are not build artifacts.
  `testdata/` also holds input fixtures, which you write by hand. The rules
  below apply only to golden files.
  - Compare output with `testutil.AssertGolden(tb, path, got)`. Do not write a
    new comparison helper.
  - Make the output deterministic: no times, absolute paths or random values
    that change from run to run, so that each run gives the same bytes.
  - A normal test run only reads golden files. Never write them by hand.
  - If a change of output is intended, regenerate the files with
    `AGENT_TEAM_UPDATE_GOLDEN=1 go test ./<package>/`. Then read the diff with
    `git diff -- '*testdata*'`, and commit the files in the same commit as
    the change that caused them.
  - Do not regenerate golden files to make a failing test pass. First find out
    why the output changed.
- Coverage must not drop. When `make test` raises `.coverage-baseline.json`, the
  pre-push hook stops the push. Commit the raised baseline and push again. To
  lower a number on purpose, put the trailer `Coverage-Lower: <reason>` in the
  commit message.
- No function of the product has 0.0% coverage. `make test` fails for one,
  unless `.coverage-funcs.json` allows it with a reason. Add a test, not an
  entry, for a function that a test can call.
- No function is unreachable. `make lint` runs `deadcode -test` and fails for
  one. Remove it, or call it from a test that checks its behavior.
