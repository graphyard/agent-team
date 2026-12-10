# Backlog

> **Status:** Maintained. Updated when an item is added, done or moved.

This page lists the outstanding work that is smaller than a slice, or that
waits for a slice. The slices and their order are in the
[roadmap](../95-roadmap.md). Each slice plan takes the items of its target
slice from this page.

## How to use this page

- Add an item when a review, a decision of the owner or a report defers work.
- Give each item one row: what the work is, why it waits, its source and its
  target.
- The source is a decision of the owner, a review finding, an ADR or a
  report. Write it so that a reader can find it, for example "S1 Task 3
  review" or "ADR 0001".
- When a slice takes an item, its plan names the item. When the item is done,
  remove its row in the same commit as the work.

## Open items

| Item | Why it waits | Source | Target |
|---|---|---|---|
| Move the tested note into one script with two commands: `record` for the pre-push hook and `check` for CI. One function builds the line `tested <tree> <Go version> <GOOS>/<GOARCH>`, and a test records a note in a temporary repository and checks it. Today the hook writes the line and `ci.yml` reads it, and no test covers the pair. A change to one side makes CI run `make test` on each push, with no failing check. | The hook and CI work. The risk is only lost CI time. | Known gap of the build setup, 2026-12-09 | Tooling (no slice) |
| Small gaps of `make mdlint`: with no Markdown file, GNU `xargs` still runs `markdownlint-cli2`, which fails with `EISDIR`. A failure of `git ls-files` shows only that error, because the pipe has no `pipefail`. Each run prints a `Finding:` line with all the file names. | Both cases fail, and do not pass by mistake, and the repository always has Markdown files. `xargs -r` does not work the same on macOS. | Known gap of the build setup, 2026-12-09 | Tooling (no slice) |
| Measure the times of [section 11](../20-config-generator.md#11-performance) in tests: a build of a five-member team with a warm cache, including `resolve.Open`, and a cold fetch of several libraries in parallel. `TestBuildUnder200ms` times only `session.Build` with the libraries already open. | The warm build meets its target. The cold-fetch test needs a fixture with several git libraries. | S1 Task 11 review (M5), S1 final review (M1) | S1 follow-up |
| Re-check `builtinPlugins` in `internal/claude/claude.go` on each Claude Code update. The list is pinned to the built-in plugins of Claude Code 2.1.341. A new built-in plugin loads in each member until the list names it. | The list is correct for the tested version. Only a new Claude Code release can change it. | [ADR 0001](../90-decisions/0001-claude-isolation-for-team-members.md), S1 Task 13 review (M4) | Each Claude Code update |
| Reserve more env names in the persona `env`: refuse `XDG_CONFIG_HOME`, `XDG_STATE_HOME`, `CLAUDE_CONFIG_DIR`, `HOME` and `HC_*`, as for the two forced Claude variables. Today a persona can undo the first step of `launch`. | Owner decision D3. Extension libraries can already ship plugins with hooks, so this is consistency, not a new hole. | S1 final review (M3, D3) | Owner decision |
| Decide on the `local` setting source. `--setting-sources project,local` also loads `.claude/settings.local.json`, the personal file of the user for the repository, which can add hooks, allow rules and `enabledPlugins`. | Owner decision D2. A live check must show whether a user-installed plugin loads this way. | S1 final review (D2) | Owner decision |
| Live checks that the final review could not run: `--fallback-model` together with `--strict-mcp-config`, `permissions.defaultMode: "manual"` in `settings.json` without a warning, and `--allowed-tools` rules that hold a comma or a space. | They need `claude`. No core persona sets `fallback`. | S1 final review (cannot verify) | S1 follow-up |
| Reject a relative rendered `workdir` or `add_dirs` entry, or resolve it against `repo.path`. Today `workdir: sub` goes as is into `members.json` (`--cwd sub`) and into `trust_paths`. | The core personas use `{{repo.path}}`, which is absolute. | S1 final review (M2) | S1 follow-up |
| File modes in the session folder: write `launch` with mode 0750 or 0700 instead of 0755, because it holds the persona env values. Give plugin copies 0600 or 0700 by the exec bit, so that the modes do not depend on the umask of the cache fill. | The folders are 0750, and the bytes are stable. | S1 final review (M4, M6) | S1 follow-up |
| Embed `capabilities/` and `plugins/` in the core library (`library/embed.go`). The design example in section 7.6 puts capabilities in core. `CoreHash` changes with the embed. | Owner decision D4. Core ships no capability yet. | S1 final review (M7, D4) | S3 |
| Turn off git hooks (`core.hooksPath`) for library cache checkouts, so that a fetch or checkout of a library runs no hook from the git config of the user. | The cache works. This is a hardening step, found while the core tools were planned. | Core tools plan, 2026-12-09 | S1 follow-up |
| Tooling tests and rule text: a test for the `statusExempt` exemption, a test of the argument handling of `cmd/modcheck`, and the leftover phrase "Records store that token" in `.claude/rules/api-consistency.md`. | The tools work. The gaps are in their tests and in one sentence. | S1 Task 0 review (M-2, M-3, M-4) | Tooling (no slice) |
| `internal/schema` polish: clearer library error texts than "validation failed" and "false schema", a table-driven `TestCheckVersion`, a `TestNilReceiverErrors` that asserts behavior, the concurrency phrase on the error methods, `ErrInvalid` for encode and decode failures, and tests for a persona prompt `$ref` and `with: {patches}`. | The checks are correct. Only texts and tests are missing. | S1 Task 2 review | S1 follow-up |
| `internal/merge`: document and test nil elements in a lower list and the delete of a key that is absent. | The behavior is correct, and only the record is missing. | S1 Task 3 review | S1 follow-up |
| `internal/library` polish: `IncludePath` accepts an empty spec, `.` or a folder; `ParseRef` accepts `a:x/./y` and `a:.`; stale `.tmp-` core cache folders are never removed; the core rename race has no test; any `Stat` error, not only "not exist", makes the core cache again; a non-string `name` or `schema` gives a raw YAML error; one doc line of `CacheDir` breaks oddly. | Each case fails later with a clear error, or only leaves clutter. | S1 Task 4 review (M5, M7, M8 and others) | S1 follow-up |
| `internal/locking` and lock checks: fsync before the rename in `WriteLock`; review the exported errors beyond the plan; table-driven `TestNilArguments` and `TestTypedErrors`; a test of core-versus-library precedence in `CheckCurrent`; a non-semver version gives a misleading "too old"; a test of `Update` on a changed entry; the message `core changed (0.1.0 → 0.1.0)` when only the hash differs. | The lock file is correct. These are durability, test and message gaps. | S1 Task 5 and Task 7 reviews, S1 final review (M8) | S1 follow-up |
| `internal/gitcache`: a test that forces the rename-conflict branch of two fetches of the same commit, and a shorter doc line on `Key`. | The branch is simple and the concurrent test passes. | S1 Task 6 review (M2) | S1 follow-up |
| `internal/resolve` tests and dead code: "project copy wins over core" for a capability, a `TestResultIsNotShared` that can fail, the library attribution of session-file includes under `.agent-team/`, and the dead `ok` check in `team.go`. | The behavior is correct. The tests do not prove all of it. | S1 Task 8 review, S1 final review (M9) | S1 follow-up |
| `internal/claude` test gaps: a nil member, tools with only `allow` or only `deny`, and an `int64` budget. | The code handles each case. Only the tests are missing. | S1 Task 9 review | S1 follow-up |
| `internal/herdr` value checks: the same bounds in `asInt` for `int`, `int64` and `float64`, checks of label keys and values (for example a `=` in a key), and front matter values checked for more than line breaks. | The core personas use safe values. | S1 Task 10 review | S1 follow-up |
| Session build leftovers: a build killed by a signal leaves `sessions/.tmp-*`; an empty folder can appear between the existence check and the rename (a fix needs `RENAME_NOREPLACE` from `x/sys`, which needs an ADR); the template command quoting has only a unit test in `internal/herdr`; session-file sources have no anchor in the manifest. | `ValidID` rejects the leading `.`, so a leftover is never taken for a session. The race needs two builds with the same ID. | S1 Task 11 review | S1 follow-up |
| CLI tests: stronger assertions in `TestCLIBranchWarning` and `TestFailureModes`, a cancel test that cancels during the call, not before it, and a clearer condition in `TestZeroEnvironment`. | The commands work. Only the tests are weak. | S1 Task 12 review | S1 follow-up |
| Integration test polish: the probe appends `DISABLE_AUTOUPDATER` twice, and the scrub of `CLAUDE*` variables may be too broad. | The live tests pass, and they do not run in `make test`. | S1 Task 13 review (M3, M6) | S1 follow-up |
