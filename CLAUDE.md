# CLAUDE.md

This file gives instructions for work in this repository.

## About the project

agent-team is a Go command that generates the configuration for a team of
coding agents that runs on herdr v2. The module path is
`github.com/graphyard/agent-team`. The Go version is 1.27.

The design and the knowledge about the implementation are in `docs/`. `docs/` is
the source of truth.

## Docs are the knowledge base

Use `docs/` as the knowledge base for all development. Keep it correct.

### Before you change code

- Find the docs pages for the package in the package map below.
- Read the status line at the top of each page. It tells you what exists in code.
  The format is in `.claude/rules/docs.md`.
- Read the ADRs that the page links to.

### When you change code

- Update the docs pages that the change affects, in the same commit as the code.
- Update the status line of each page that the change affects.
- If the code does not agree with the design, change the design page first, or
  add an ADR. Do not let code differ from `docs/` without a record.
- Update the package map below when you add or remove a package.

### When to write an ADR

Write an ADR for each significant change. The criteria are in
`.claude/rules/workflow.md`.

### Package map

| Package | Docs |
|---|---|
| `cmd/agent-team` | `docs/20-config-generator.md` (section 10) |
| `internal/version` | `docs/20-config-generator.md` |
| `internal/merge` | `docs/20-config-generator.md` (section 8) |
| `internal/library` | `docs/20-config-generator.md` (sections 7.1, 7.2, 7.7, 7.9, 8) |
| `internal/sources` | `docs/25-tool-sources.md` |
| `internal/gitcache` | `docs/20-config-generator.md` (sections 7.2, 10) |
| `internal/locking` | `docs/20-config-generator.md` (sections 7.2, 10) |
| `internal/project` | `docs/20-config-generator.md` (section 7.2) |
| `internal/resolve` | `docs/20-config-generator.md` (sections 7.3–7.9, 8) |
| `internal/claude` | `docs/20-config-generator.md` (section 9.1) |
| `internal/herdr` | `docs/20-config-generator.md` (section 9.3) |
| `internal/session` | `docs/20-config-generator.md` (sections 9, 11) |
| `internal/judge` | `docs/20-config-generator.md` (section 9.2), `docs/90-decisions/0062-a-login-for-the-judge.md` |
| `internal/teamcore` | `docs/40-orchestrator.md` (section 5.2) |
| `internal/schema` | `docs/20-config-generator.md` (sections 7, 7.9) |
| `internal/integration` | `docs/20-config-generator.md` (sections 9.1, 12) |
| `internal/sourcescheck` | `docs/25-tool-sources.md` (section 12) |
| `internal/taskclean` | `docs/20-config-generator.md` (sections 7.2, 10.2) |
| `internal/taskfile` | `docs/20-config-generator.md` (sections 7.9, 10.1), `docs/30-team-workflow.md` (section 5.1) |
| `library` | `docs/20-config-generator.md` (sections 7.3, 7.4, 7.6, 7.7, 7.8, 7.9) |
| `internal/testutil`, `internal/tools` | `docs/80-development/10-static-analysis.md` |

## Commands

Run each command from the repository root. Before the first build, run
`make tools` and then `make hooks`.

| Command | Purpose |
|---|---|
| `make tools` | Build the lint binary `bin/agent-team-lint` (golangci-lint with NilAway). Make rebuilds it when `.custom-gcl.yml` or `internal/tools/go.sum` changes. Also build `bin/deadcode` from the version in `internal/tools/go.mod`. Also install `markdownlint-cli2` with `npm ci` from `internal/tools/mdlint/package-lock.json`. Needs Node.js 22 or later and npm. |
| `make hooks` | Turn on the pre-push hook. The hook refuses a push while a `.go`, `go.mod`, `go.sum`, or `.md` file, the markdownlint configuration, a package file of `internal/tools/mdlint`, or `scripts/clean-env.sh`, has uncommitted changes. Then it runs `fmt-check`, `lint`, `mdlint`, `modcheck`, and `test`. When the push changes a file in `internal/claude/`, or the hook cannot tell, it also runs the two live git tests of the guard. If `test` raised the coverage baseline, the hook stops the push: commit `.coverage-baseline.json` and push again. It does not run `vuln`. It runs `make` and `go` in a clean environment, so the settings of the shell, the values saved with `go env -w` and a `go.work` file do not change the checks. It saves its output in `pre-push.log` in the git directory, and a failed run also in `pre-push-failed.log`. After a pass on a clean working tree, it writes a git note on the tested commit in `refs/notes/tested` and pushes it, so that a later run of the hook, also in another clone, can skip the checks. If that note already matches the tree, the Go version and the platform, the hook skips the checks and only pushes the note, if the remote does not have it yet. The conditions are in `docs/80-development/10-static-analysis.md`. |
| `make index` | Write the lesson index (`.agent-team/feedback/lessons-index.md`) and the backlog index again from the files. Run it after each change of a lesson file or an item file. `make test` fails when a committed index differs from the files. The details are in `docs/80-development/60-backlog-and-indexes.md` (section 6). |
| `make fmt` | Format the code. |
| `make fmt-check` | Show the format changes. Fail if a file is not formatted. |
| `make lint` | Lint the core module and the tools module, then run `deadcode -test` on the core module. It fails on a function that nothing calls. |
| `make mdlint` | Lint all Markdown files with `markdownlint-cli2`. CI's `docs` job runs the same target. |
| `make modcheck` | Check that `go.mod` and `go.sum` are tidy and verified, and that `.custom-gcl.yml` names the golangci-lint version of the tools module. |
| `make test` | Run the tests of both modules with `-race` and `-shuffle=on`. Then run the coverage ratchet against `.coverage-baseline.json`, and raise the baseline if coverage went up. When `CI` is set, only check. Then fail on a function of the product with 0.0% coverage that `.coverage-funcs.json` does not allow. Also run the tests of `LINK_TESTS` with a `TMPDIR` that is a link. Uses no network: the tests that lock the core use a fixture core with local sources. |
| `make sources-check` | Fetch and prepare each real source of the core library at its `tested` version and at the newest version of its track, then run its checks: the TokenEconomizer hook, the judge of its loop guard in a member, the `te toolprune` refusal, the file modes, the content of the `superpowers` copy, and `codegraph --version`. A failure at `tested` fails the target; a failure at the newest version prints a `warning:` line. Needs the network, git and `python3` 3.10 or later. The [CI](#ci) section says where CI runs it. |
| `make vuln` | Run `govulncheck` on both modules. |
| `make check` | Run the checks of the pre-push hook but the live git tests, and then `vuln`. |
| `sh scripts/check-commit.sh <commit>` | Run `make tools`, `CI=1 make test`, `make mdlint` and `agent-team validate` on one commit in a new detached checkout, with an empty home folder and empty caches, then remove the checkout and the Go caches of the run. Needs the network. The details are in `docs/80-development/10-static-analysis.md`. |
| `sh scripts/check-messages.sh <base>` | Check the commit messages in `<base>..HEAD` and exit 1 for each refused message. The refusals are in `docs/80-development/10-static-analysis.md` (section 14). |
| `sh scripts/check-closes.sh <base> <file>` | Compare the item IDs of the one `Closes:` line of `<file>` with the item files that the branch adds to `done/` or `closed/` of the backlog folder, and exit 1 when they differ. The details are in `docs/80-development/60-backlog-and-indexes.md` (section 7). |
| `sh scripts/same-kind.sh '<pattern>'` | Print `file:line` for each hit of a search with the lines of each tracked file joined (`\s+` between words matches a line end). Needs `perl`. The details are in `docs/80-development/10-static-analysis.md` (section 14). |
| `sh scripts/bounded.sh <memory> <processes> <seconds> <command>` | Run a command in limits on the memory, the processes and the time of all processes in its scope, for example `4G 400 600`, and kill each process that is left in the scope. Needs systemd: without it, the command does not run. The details are in `docs/80-development/10-static-analysis.md` (section 14). |
| `make push` | Run the checks of the pre-push hook and write a local tested note, then `git push`. The hook of the push finds the note and skips the checks, so the connection to the remote is not open during the tests. Stops first if the hook is not on or the working tree has changes. |
| `go test -tags live ./...` | Run the live tests. Most of them run `hc` or `claude`, so both must be installed. They lock the real core sources, so they need the network and `python3`. The two live git tests of the guard (`-run '^TestLiveGuardGit(Commands\|Forms)$' ./internal/claude`) need only git and `python3`. |

## CI

CI only advises. The pre-push hook is the gate. The CI checks are in three
files of `.github/workflows/`:

| Workflow | When it runs | System | What runs |
|---|---|---|---|
| `ci.yml` | Each push and each pull request | Linux | Format check, lint, module checks, tests, the coverage baseline check, `govulncheck`, workflow checks and docs checks. Fuzz runs only for a push to `main`. |
| `scheduled.yml` | Each Monday at 06:00 UTC, and when a person starts it | Linux | `make sources-check`, `make vuln` and the link check |
| `platforms.yml` | Only when a person starts it | macOS | The tests of the root module, the timing test alone, and `make sources-check`. |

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

## Rule files

More rules are in `.claude/rules/`. Claude Code loads them automatically.

| File | Loads | Content |
|---|---|---|
| `.claude/rules/workflow.md` | Always | When to write an ADR, superpowers plan locations, worktrees, version control |
| `.claude/rules/go-code.md` | When a `.go`, `go.mod`, or `go.sum` file is read or changed | Hard rules (dependencies, state, JSON), Go conventions, doc comments, test rules |
| `.claude/rules/docs.md` | When a file in `docs/` is read or changed | Docs layout, status line format, ADR format, writing style |
| `.claude/rules/api-consistency.md` | When a `.go` file is read or changed | Consistency of the API: errors, nil values, enums, names, aliasing, concurrency, docs and code |
| `.claude/rules/quality.md` | Always | Checklists for acceptance criteria, tests, independent review, fixes, and merge |

Do not import these files with `@` in this file. An import loads a rule at the
start of each session and removes its path scope.
