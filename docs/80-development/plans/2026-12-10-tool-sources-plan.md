# Tool sources implementation plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The core tools come from locked sources that `lock` pins to the
tested version and `agent-team update` moves to the newest version, instead
of copies in the repository and a `codegraph` on the `PATH`.

**Architecture:** A new package `internal/sources` holds the source format,
version choice, the preparation of git sources and the install of release
sources, all in the agent-team cache. `locking` resolves sources next to
libraries and writes them into `agent-team.lock`. `resolve` gives each member
the prepared folders (`source:<name>` plugins, `{{source.<name>}}`), and
`session` copies and records them. The core library declares the sources and
loses its plugin copies.

**Tech Stack:** Go 1.27, `golang.org/x/mod/semver`, `net/http`,
`archive/tar`, `compress/gzip`, the `git` command (`ls-remote`, `clone`,
`apply`).

**Spec:** [Tool sources design](../../25-tool-sources.md) (approved by the
owner, 2026-12-10). Also [configuration generator design](../../20-config-generator.md)
and [ADR 0002](../../90-decisions/0002-core-tools.md).

## Global Constraints

- The root `go.mod` gets no new module. `semver` comes from
  `golang.org/x/mod`, which is already required.
- No test of `make test` uses the network or runs `hc`, `claude` or the real
  upstreams. Network tests carry the build tag `sourcescheck` (real sources)
  or `live` (as today).
- Platforms: `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`.
  Archives are `.tar.gz` only.
- Source names: lowercase letters, digits and `-` (`^[a-z][a-z0-9-]*$`).
- `track` is `releases` (default) or `branch`. A `releases` version is a
  semver tag with an optional `v`; pre-release tags are ignored.
- `lock` resolves a new or changed source to its pin, or else to `tested`,
  never to the newest. Only `update` goes to the newest. `update` never moves
  a source back.
- A pin is a tag or a full commit, never a branch. A pin below `min` fails.
- The schema version is 2 for every kind. A binary reads 1 and 2. A schema 1
  lock reads as a lock with no sources.
- Cache folders: git checkouts in `libs/...` (as today); prepared copies in
  `sources/<name>/<commit>-<prepare hash 16 hex>/`; releases in
  `releases/<name>/<version>-<os>-<arch>/`; downloads in
  `downloads/<sha256>.tar.gz`. Each is written in a temporary folder of the
  same parent and renamed into place.
- Session copy of a git source: `machines/<machine>/plugins/source/<name>/`.
  The library name `source` is reserved, as `core` is.
- Messages (exact):
  - `unknown source <name>`
  - `<name>: version <v> is below the minimum <min>`
  - `<name>: pin <ref> is a branch; pin a tag or a commit`
  - `<name>: patch <file> does not apply to <version>; pin the source in project.yaml to keep <locked>`
  - `<name>: exclude <path> matches nothing in <version>`
  - `<name>: link <path> points outside the repository`
  - `<name>: checksum of <asset> is <got>, want <want>`
  - `<name>: <version> has no archive for <os>/<arch>`
  - update lines: `<name> <old> → <new> (<track>)`, and `<name> pinned`
  - warning: `warning: <name>: newest <v> is older than the locked <locked>; kept <locked>`
- Each user-facing error matches a sentinel with `errors.Is` and a typed error
  with `errors.As` (`.claude/rules/api-consistency.md`).
- Docs, status lines and ADRs go in the same commit as the code they
  describe. `docs/25-tool-sources.md` status line moves to
  `Partly implemented (S1).` in Task 1 and to `Implemented (S1).` in Task 6.

## Acceptance criteria

| ID | Criterion (design section) | Task | Test |
|---|---|---|---|
| AC1 | `library.yaml` `sources` parses and validates; only core may declare them (6.1) | 1 | `TestSourcesFormat` |
| AC2 | Project pins parse; a branch pin fails (6.3) | 1, 2 | `TestProjectPins`, `TestPinIsBranch` |
| AC3 | Lock file round-trips `sources`; schema 1 lock reads with none (6.4) | 1 | `TestLockSourcesRoundTrip`, `TestLockSchema1` |
| AC4 | Version choice: newest semver tag, pre-releases and non-versions ignored; branch HEAD; `min` (6.1) | 2 | `TestNewestVersion`, `TestMinimum` |
| AC5 | `lock` uses pin, else `tested`; never the newest (7) | 4 | `TestLockUsesTested`, `TestLockUsesPin` |
| AC6 | A changed declaration (recipe) or pin re-resolves on `lock` (6.4, 7) | 4 | `TestLockRecipeChanged`, `TestLockPinChanged` |
| AC7 | `update` moves unpinned sources to newest, prints lines, never back (7) | 4 | `TestUpdateSources`, `TestUpdateNeverBack` |
| AC8 | A failing preparation stops `lock`/`update`; no lock written (7, 8) | 4 | `TestUpdatePatchFails` |
| AC9 | Preparation: path, add, links, exclude, patches, modes, hash folder (8) | 3 | `TestPrepare*` |
| AC10 | Release: download, checksum, strip, unsafe entries, missing platform (8) | 2, 3 | `TestInstall*`, `TestReleaseChecksums` |
| AC11 | `source:<name>` plugins and `{{source.<name>}}` (6.2) | 5 | `TestSourcePlugin`, `TestSourceVariable` |
| AC12 | `validate`/`explain` show the cache path without fetching (7) | 5 | `TestExplainSourceNotFetched` |
| AC13 | `manifest.json` `sources` (11) | 5 | golden `sources` |
| AC14 | Core declares the three sources; `library/plugins/` gone; codegraph runs from the cache with `CODEGRAPH_NO_UPDATE_CHECK=1` (6.1, 6.2, 10) | 6 | `TestCoreSources`, live tests |
| AC15 | `make sources-check` checks `tested` (fail) and newest (warn) of the real sources (12) | 6 | `sourcescheck` tests |
| AC16 | No `make test` test uses the network (12) | all | review; `sources.Fetcher` never defaults to the network in tests |

## Review Focus

- A project whose `agent-team.lock` is schema 1 (written before this change):
  `lock` adds the sources at `tested`, and `build` works after it. Test in
  Task 4: `TestLockSchema1AddsSources`.
- An agent-team upgrade raises `min` above a project pin: `lock` fails with the
  minimum message that names the pin. Test in Task 4: `TestPinBelowRaisedMin`.
- A fetch or preparation killed half-way leaves a `.tmp-` folder: the next run
  ignores it and writes the folder. Test in Task 3: `TestPrepareLeftoverTemp`.
- Two builds prepare the same source at once: both succeed and the folder is
  written once. Test in Task 3: `TestPrepareConcurrent` (`-race -count=5`).
- `update` without network: the error names the source and the URL, and the
  lock file is unchanged. Test in Task 4: `TestUpdateUnreachable`.

---

### Task 1: Formats, ADR 0003

**Files:**

- Create: `internal/sources/spec.go`, `internal/sources/spec_test.go`,
  `internal/sources/errors.go`, `docs/90-decisions/0003-tool-sources.md`
- Modify: `internal/library/library.go` (`Library.Sources`),
  `internal/project/project.go` (pins), `internal/project/lock.go`
  (`LockedSource`), `internal/schema/schema.go` (`Current = 2`),
  `internal/schema/schemas/{library,project,lock}.json`,
  `docs/90-decisions/0002-core-tools.md` (status line only),
  `docs/90-decisions/README.md`, `docs/25-tool-sources.md` (status line),
  `CLAUDE.md` (package map row `internal/sources` → `docs/25-tool-sources.md`)

**Interfaces:**

- Produces (package `sources`):
  - `type Track string` with `TrackReleases = "releases"`, `TrackBranch = "branch"`.
  - `type Kind string` with `KindGit = "git"`, `KindRelease = "release"`.
  - `type Spec struct { Name string; Kind Kind; URL string; Track Track; Min, Tested, Path string; Add, Exclude, Patches []string; Assets map[string]string; Checksums string; Strip int }`
    (`URL` holds `git` or `release`; `Patches` are slash paths relative to the
    declaring library root).
  - `func ParseSpecs(doc map[string]any) (map[string]Spec, error)` — from the
    `sources` value of `library.yaml`, after schema validation; fills defaults
    (`TrackReleases`, `Path ""`).
  - `func (s Spec) PrepareHash(root string) (string, error)` — SHA-256 hex of
    `Path`, `Add`, `Exclude` and the bytes of each patch file under `root`.
  - `func (s Spec) DeclHash(root string) (string, error)` — SHA-256 hex of the
    prepare hash plus `Kind`, `URL`, `Track`, `Min`, `Tested`, `Assets`,
    `Checksums`, `Strip`. The lock stores it as `recipe`.
- Produces (package `library`): `Library.Sources map[string]sources.Spec`
  (nil for a library without `sources`). `Load` fails with
  `ErrSourcesNotCore` / `*SourcesNotCoreError` when a library not named
  `core` declares `sources`.
- Produces (package `project`):
  - `Project.Pins map[string]string` (source name → ref).
  - `type LockedSource struct { Name string; Kind sources.Kind; URL string; Track sources.Track; Version, Commit string; Assets map[string]string; Pinned bool; Recipe string }`
    — `Version` is the tag (empty for a branch commit); `Assets` maps
    `<os>/<arch>` to SHA-256 hex.
  - `Lock.Sources []LockedSource`, sorted by name on write;
    `func (l *Lock) Source(name string) (LockedSource, bool)` (nil-safe).

- [ ] **Step 1:** Write `TestSourcesFormat` (table): the three core
  declarations of design 6.1 parse to the expected `Spec`; failures for `git`
  and `release` together, neither, `min` with `track: branch`, an unknown
  track, a bad name, `assets` on a git source, `patches` on a release source,
  `strip` < 0. Each failure matches `schema.ErrInvalid`.
- [ ] **Step 2:** Write `TestSourcesOnlyInCore`, `TestProjectPins`
  (`sources: {x: {ref: v1}}` → `Pins["x"] == "v1"`), `TestLockSourcesRoundTrip`
  (write then read equals, sorted, `pinned` and `recipe` kept),
  `TestLockSchema1` (a schema 1 lock reads, `Sources` empty), and
  `TestPrepareHashChanges` (a changed patch byte, exclude entry or path gives
  a new hash; `Tested` changes `DeclHash` only). Run them; they fail.
- [ ] **Step 3:** Implement the types, the JSON schemas and the parsing.
  `schema.Current = 2`; `CheckVersion` accepts 1 and 2.
- [ ] **Step 4:** Write ADR 0003 "Tool sources" with the decisions of design
  section 2, `- Amends: [ADR 0002](0002-core-tools.md) (plugin copies, updates)`.
  Set ADR 0002 status to
  `- Status: Accepted; amended by [ADR 0003](0003-tool-sources.md) (plugin copies, updates)`
  and its index row. Add the 0003 index row.
- [ ] **Step 5:** `make check` passes. Commit:
  `Add the tool source formats and ADR 0003`.

### Task 2: Version choice and release checksums

**Files:**

- Create: `internal/sources/resolve.go`, `internal/sources/resolve_test.go`,
  `internal/testutil/sources.go` (fixtures)
- Modify: `internal/gitcache/gitcache.go` (`ListRefs`)

**Interfaces:**

- Consumes: Task 1 `Spec`, `LockedSource`.
- Produces:
  - `func gitcache.ListRefs(ctx context.Context, gitURL string) (tags map[string]string, head string, err error)`
    — one `git ls-remote --tags --symref` style call; `tags` maps tag name to
    commit (peeled for annotated tags); `head` is the commit of `HEAD`.
  - `type Fetcher struct { CacheDir string; Client *http.Client; Platform string }`
    — zero `Client` means `http.DefaultClient`; empty `Platform` means
    `runtime.GOOS + "/" + runtime.GOARCH`. Safe for concurrent use.
  - `func (f *Fetcher) Resolve(ctx context.Context, s Spec, ref string) (LockedSource, error)`
    — the exact version `ref` (a tag or a commit; `""` means `s.Tested`);
    checks `min`; a branch name returns `*PinError` (`ErrPin`). For a release
    source it reads `<URL>/releases/download/<tag>/<Checksums>` and fills
    `Assets` for each platform of `s.Assets`; a missing line returns
    `*MissingAssetError` (`ErrMissingAsset`).
  - `func (f *Fetcher) Newest(ctx context.Context, s Spec) (LockedSource, error)`
    — `releases`: the highest semver tag (`semver.Compare` on the tag with a
    `v` added when missing), pre-releases and non-semver tags left out;
    `branch`: `HEAD`.
  - `func Older(s Spec, a, b LockedSource) bool` — `a` is older than `b`: by
    semver for releases; for a branch, `a` is not `b` and git
    `merge-base --is-ancestor b a` fails (needs both commits in the cache;
    callers fetch first).
  - `ErrBelowMin`/`*BelowMinError`, `ErrPin`/`*PinError`,
    `ErrMissingAsset`/`*MissingAssetError`, `ErrUnknownSource`/`*UnknownSourceError`
    with the exact messages of Global Constraints.
  - `testutil.GitSource(tb, files map[string]string, tags ...string) string`
    — a local repository (one commit for each tag, in order, then one more
    commit on the default branch when `files` holds `"+head"`); returns its
    path as the git URL. `testutil.ReleaseServer(tb, releases map[string]map[string][]byte) string`
    — an `httptest` server that serves `/releases/download/<tag>/<asset>` and
    a `SHA256SUMS` built from the assets; returns its URL.

- [ ] **Step 1:** Write `TestNewestVersion` (tags `v0.5.0`, `0.6.1`,
  `v0.7.0-rc.1`, `latest`, `v0.6.0` → `0.6.1`), `TestNewestBranch`,
  `TestMinimum` (tested below min fails with `BelowMinError`), `TestPinIsBranch`,
  `TestResolveCommitPin` (a 40-hex commit with no network call: the fixture URL
  is a path that does not exist), `TestReleaseChecksums` (lock `Assets` from
  `SHA256SUMS`; a missing platform line fails), `TestListRefsAnnotatedTag`.
  Run them; they fail.
- [ ] **Step 2:** Implement. Reuse `gitcache` URL checks and the clean git
  environment; HTTP errors name the source, the URL and the status.
- [ ] **Step 3:** `go test -race ./internal/sources/ ./internal/gitcache/`
  passes; `make check` passes. Commit: `Resolve tool source versions`.

### Task 3: Preparation and install

**Files:**

- Create: `internal/sources/prepare.go`, `internal/sources/release.go`,
  `internal/sources/prepare_test.go`, `internal/sources/release_test.go`

**Interfaces:**

- Consumes: Task 2 `Fetcher`, `gitcache.Fetch`, `gitcache.Path`.
- Produces:
  - `func (f *Fetcher) Dir(s Spec, l LockedSource, root string) (string, error)`
    — the cache folder of the prepared copy or the unpacked release, without
    touching the disk or the network (`root` is the declaring library root,
    for the prepare hash).
  - `func (f *Fetcher) Ensure(ctx context.Context, s Spec, l LockedSource, root string) (string, error)`
    — fetch, then prepare (git) or download, verify and unpack (release), when
    `Dir` does not exist; returns `Dir`. Safe for concurrent calls on the same
    source and across processes (temp folder plus rename; a lost rename race
    is success).
  - `ErrPatch`/`*PatchError`, `ErrExclude`/`*ExcludeError`,
    `ErrLink`/`*LinkError`, `ErrChecksum`/`*ChecksumError`,
    `ErrArchive`/`*ArchiveError` (unsafe entry or too few folders for `strip`).

- [ ] **Step 1:** Write `TestPrepare` (table over one fixture repository with
  `plugin/`, a root `LICENSE`, a link inside the repository, a `#!` script):
  the copy has `Path` content, the `add` files, the link target as a file, no
  `.git/`, excluded paths gone, the patch applied, modes `0755`/`0644`.
  `TestPrepareFailures`: a link outside, an exclude that matches nothing, a
  patch that does not apply — each with its typed error and the exact message.
  `TestPrepareHashFolder`: a changed patch gives a new folder.
  `TestPrepareLeftoverTemp`, `TestPrepareConcurrent` (8 goroutines).
- [ ] **Step 2:** Write `TestInstall` (strip 1, modes kept, `bin/x` exists),
  `TestInstallFailures` (checksum mismatch, `../x`, `/abs`, a link to
  `../../x`, an entry with fewer folders than `strip`, a 404), and
  `TestInstallCachedNoNetwork` (a second `Ensure` with the server closed
  succeeds). Run all; they fail.
- [ ] **Step 3:** Implement. Patches apply with
  `git apply --directory=` unset, run in the temporary folder
  (`git apply -p1 <abs patch>`, cwd the temporary copy, the clean git
  environment of `gitcache`). Downloads go to `downloads/<sha256>.tar.gz`
  through a temporary file and a rename.
- [ ] **Step 4:** `go test -race -count=5 -run 'Concurrent|Leftover' ./internal/sources/`
  passes; `make check` passes. Commit: `Prepare and install tool sources`.

### Task 4: Locking and the commands

**Files:**

- Modify: `internal/library/core.go` (seam), `internal/locking/locking.go`,
  `internal/locking/errors.go`, `internal/project/lock.go` (`CheckCurrent`),
  `cmd/agent-team/commands.go`, `docs/20-config-generator.md` (sections 7.2
  and 10)
- Test: `internal/locking/sources_test.go`, `cmd/agent-team/main_test.go`

**Interfaces:**

- Consumes: Tasks 1–3.
- Produces:
  - `func library.CoreFrom(fsys fs.FS, cacheDir string) (*Library, error)` and
    `func library.HashOf(fsys fs.FS) (string, error)`; `Core` and `CoreHash`
    call them with the embedded files.
  - `type locking.Options struct { Core fs.FS; Fetcher sources.Fetcher }` —
    nil `Core` is the embedded core. `Fetcher.CacheDir` is the cache.
  - `Lock(ctx, p, old, o Options)` and `Update(ctx, p, old, o Options, names)`
    replace the `cacheDir` parameter. `Result.Moves []string` holds the update
    lines; `Result.Warnings` gains the branch-track and never-back warnings.
  - `Update` names: a library or a source; an unknown name returns
    `*UnknownLibraryError` with the message `unknown library or source <name>`.
  - `CheckCurrent` also reports a changed pin, a pin of a source that the lock
    does not have, and a source whose `recipe` differs, as `*StaleLockError`.

- [ ] **Step 1:** Write the tests with a fixture core (`fstest.MapFS` with a
  `library.yaml` that declares a git source on `testutil.GitSource` and a
  release source on `testutil.ReleaseServer`):
  `TestLockUsesTested` (newer tags exist; lock picks `tested`),
  `TestLockUsesPin`, `TestLockKeepsLocked`, `TestLockRecipeChanged` (a changed
  patch in the fixture core moves the source to `tested`),
  `TestLockPinChanged`, `TestLockSchema1AddsSources`, `TestPinBelowRaisedMin`,
  `TestUpdateSources` (moves to newest, `Moves` lines exact, pinned line),
  `TestUpdateNeverBack`, `TestUpdatePatchFails` (newest breaks the patch:
  error matches `sources.ErrPatch`, no lock written by the command),
  `TestUpdateUnreachable`, `TestUpdateNamesSource`, `TestBranchTrackWarning`.
  In `cmd/agent-team`: `update` prints `Moves` to stdout, warnings to stderr;
  `fetch` ensures each locked source. Run them; they fail.
- [ ] **Step 2:** Implement. `lock` ensures each source it resolves (so a pin
  that the recipe does not fit fails at `lock`); `update` ensures each moved
  source before it returns, and the command writes the lock only after
  `Update` returns without error. Update docs 20 sections 7.2 and 10 to the
  new rules (pins, `sources` in the lock, `lock`/`update`/`fetch` rows), with
  links to `25-tool-sources.md`.
- [ ] **Step 3:** `make check` passes. Commit: `Lock and update tool sources`.

### Task 5: Sources in members and sessions

**Files:**

- Modify: `internal/resolve/env.go` (`Open`), `internal/resolve/team.go`
  (variables), `internal/resolve/capability.go` (`source:` plugins),
  `internal/project/project.go` (reserve `source`), `internal/session/session.go`,
  `internal/session/manifest.go`, `cmd/agent-team/commands.go`,
  `docs/20-config-generator.md` (sections 8 and 9.4)
- Test: `internal/resolve/sources_test.go`, `internal/session/session_test.go`
  (new fixture-core golden `sources`)

**Interfaces:**

- Consumes: Task 4 `Options`, Task 3 `Dir`/`Ensure`.
- Produces:
  - `resolve.Open(ctx, p, l, o locking.Options)`; with `Env.Sources map[string]string`
    (name → absolute folder). `Open` ensures each locked source;
    `OpenNoFetch` (for `validate` and `explain`) fills the map from `Dir` only.
  - Variable `source.<name>` for each core source; an undeclared name is an
    `*UnknownVariableError`.
  - In `claude.plugins`, `source:<name>` gives
    `Plugin{Library: "source", Path: <name>, Abs: <dir>}`; an unknown name
    fails with `unknown source <name>` and names the capability file.
  - `manifest.json` `sources`: list sorted by name of
    `{name, kind, track, version, commit, asset_sha256}` for the sources that
    the members of the team use (`asset_sha256` for the build platform).
  - `project` rejects a library named `source` as reserved.

- [ ] **Step 1:** Write `TestSourcePlugin`, `TestSourceVariable`
  (`{{source.tool}}/bin/tool` in an MCP command renders to the cache path),
  `TestUnknownSourcePlugin`, `TestExplainSourceNotFetched` (empty cache;
  `explain` prints the path and creates nothing), `TestReservedSourceName`, and
  the golden test `sources` (a fixture core with one git source plugin and one
  release MCP server; the golden replaces the cache path with `$CACHE`). Run
  them; they fail.
- [ ] **Step 2:** Implement. Update docs 20 sections 8 (variables) and 9.4
  (manifest).
- [ ] **Step 3:** `make check` passes. Commit: `Give members their tool sources`.

### Task 6: Move the core to sources

**Files:**

- Create: `library/patches/tokeneconomizer/toolprune-off.patch`,
  `internal/sourcescheck/sourcescheck_test.go` (`//go:build sourcescheck`)
- Modify: `library/library.yaml`, `library/capabilities/{plain-english,tokeneconomizer,codegraph}.yaml`,
  `library/embed.go`, `.gitattributes`, `Makefile` (`sources-check`),
  `.github/workflows/weekly.yml` (a daily `sources-check` job; rename the file
  to `scheduled.yml` if it holds both), session, resolve, library, locking and
  cmd tests that use the real core (switch to the fixture core of Task 4),
  `internal/integration/*_test.go` (live: real core, codegraph from the cache),
  `README.md`, `CLAUDE.md`, `docs/20-config-generator.md` (7.1, 7.7, 11, 12),
  `docs/25-tool-sources.md` (status), `docs/80-development/40-backlog.md`
- Delete: `library/plugins/` (all), `library/sources_test.go`

**Interfaces:**

- Consumes: everything above.
- Produces: the core of design 6.1 and 6.2, with `tested` values
  `v0.6.1`, `747b8016538c13da7ba9d455b89e5e6595bf5294`, `v1.6.7`; codegraph
  `strip: 1`, `checksums: SHA256SUMS`, the four `assets` of design 6.1; the
  codegraph capability env `CODEGRAPH_NO_UPDATE_CHECK: "1"`.

- [ ] **Step 1:** Write the patch: `git diff` of upstream `cli.py` at
  `747b8016538c13da7ba9d455b89e5e6595bf5294` against today's
  `library/plugins/tokeneconomizer/lib/tokeneconomizer/plugin/cli.py`, with
  paths relative to `plugin/` (the copy path is
  `lib/tokeneconomizer/plugin/cli.py`). Check that the prepared copy of the
  tested commit equals today's `library/plugins/tokeneconomizer/` byte for
  byte, except the Windows `.cmd` files (CRLF), and record the result in the
  report.
- [ ] **Step 2:** Write `TestCoreSources` (the embedded core declares the
  three sources with the values above, and each capability refers to its
  source) and the `sourcescheck` tests: for `tested`, prepare each source,
  run the TokenEconomizer SessionStart hook test and the `te toolprune`
  refusal test (moved from `internal/session/session_test.go`
  `TestTokenEconomizerHookRuns` and `TestTokenEconomizerToolpruneOff`), the
  executable-mode checks (moved from `TestCorePluginModes`), and
  `codegraph --version` from the unpacked release; then the same for
  `Newest`, where a failure is a `t.Log` warning line. Run them with
  `go test -tags sourcescheck ./internal/sourcescheck/`; they fail.
- [ ] **Step 3:** Change the core, delete `library/plugins/` and
  `library/sources_test.go`, switch the `make test` tests to the fixture core,
  regenerate goldens with `AGENT_TEAM_UPDATE_GOLDEN=1` and read the diff.
  `make sources-check` runs `go test -tags sourcescheck ./internal/sourcescheck/`.
- [ ] **Step 4:** Live tests (`go test -tags live ./internal/integration/`)
  run with the real core: the isolation test sees the codegraph MCP server
  with the cache command. Add the codegraph shared-state check of design 10:
  run the cache codegraph on a repository that the `PATH` codegraph indexed,
  and record what happens in the report. The rules of the earlier live tests
  hold: `HC_SESSION=at-test-*` only, no other `HC_*`, no status call after a
  stop, no write to the user's config.
- [ ] **Step 5:** Docs: README "Third-party code" (no third-party code in
  the binary; the sources, their licences, the patch); CLAUDE.md (`make
  test` no longer needs `python3`; `make sources-check`, network and
  `python3`); docs 20 sections 7.1, 7.7, 11, 12; backlog rows: the
  section 14 codegraph question, sources in extension libraries, remote
  machines. `docs/25-tool-sources.md` status `Implemented (S1).`
- [ ] **Step 6:** `make check` and `make sources-check` pass. Commit:
  `Take the core tools from their sources`.
