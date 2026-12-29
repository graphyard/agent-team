# Tool sources: design

> **Status:** Implemented (S1).
> Built: the source format, the lock file, `lock`, `update`, `fetch`, the
> preparation and the core sources, `superpowers` among them
> ([ADR 0040](90-decisions/0040-superpowers-skills-and-test-first.md)).

Date: 2026-12-10.
Changes: [configuration generator design](20-config-generator.md), sections
7.2, 7.7, 9.4, 10, 11 and 12, and [ADR 0002](90-decisions/0002-core-tools.md).

## 1. Intent

The core tools come from other projects: two plugins (plain-english and
TokenEconomizer) and one program (codegraph). Today the core library holds a
copy of each plugin at a fixed commit, and codegraph is whatever program is on
the `PATH` of the machine. To update a plugin, a developer copies the new
version by hand, applies the changes of agent-team again, updates
`SOURCES.md`, and releases agent-team. Nothing pins or records the version of
codegraph. The core capability `superpowers` also takes a tool from another
project. It is not a core tool.

This design replaces both with **tool sources**. The core library declares
where each tool comes from. `lock` resolves each source to an exact version
and writes it into `agent-team.lock`. `fetch` puts that version into the
cache. One command, which the user chooses to run, moves the tools to their
newest versions: `agent-team update`. *(Owner decision.)*

## 2. Decisions of the owner

| Decision | Source |
|---|---|
| Tools are locked sources (approach A), not submodules, not the installer of each tool, and not "always the newest" without a lock. | Owner, 2026-12-10 |
| Updates happen only when the user runs one command. | Owner, 2026-12-10 |
| `update` moves a source to its newest release. A project can pin a source to an exact version. | Owner, 2026-12-10 |
| Each source says what it tracks: `releases` (the newest semver tag, the default) or `branch` (the newest commit of the default branch). TokenEconomizer tracks its branch, because its only tag (`v0.1.0`) is 398 commits older than the commit that agent-team uses today. | Owner, 2026-12-10 |
| agent-team installs codegraph: it locks a codegraph release, downloads the bundle of the release for the platform into its cache, and the members run that copy. | Owner, 2026-12-10 |
| `lock` locks the version that the agent-team release was tested with (`tested`), not the newest. Only `update` moves a source to its newest version. | Owner, 2026-12-10 |
| agent-team will support more providers than Claude. A source is the whole upstream tool, not the part that one provider uses. | Owner, 2026-12-10 |

## 3. Goals, non-goals, anti-goals

Goals:

- One command moves the core tools to their newest versions. The diff of
  `agent-team.lock` shows what moved.
- The same lock file and inputs give the same session folder, as before.
- The changes that agent-team makes to a tool (left-out files, the
  TokenEconomizer patch) are data in the core library, and apply to each
  new version without a person.
- A change of upstream that breaks a change of agent-team stops `update`,
  and the lock file stays as it was.
- The version of each tool shows in `agent-team.lock` and `manifest.json`.

Non-goals:

- Sources in extension libraries and in the project layer. The format is a
  library format, so they can come later; the first version accepts
  `sources` only in the core library. *(Builder call.)*
- Machines other than the machine that runs `build`. The build installs
  codegraph for its own platform. Remote machines come with the
  orchestrator.
- Windows. The platforms are Linux and macOS, on `amd64` and `arm64`.
- Version ranges other than one minimum for each source.

Anti-goals:

- A tool that changes version without the user running `update`.
- An update that silently drops a change of agent-team, for example the
  TokenEconomizer refusal of tool pruning.
- Writing to the config of the user: the Claude config, `~/.codegraph`
  installs, or the codegraph that the user installed.

## 4. Approaches considered

| Approach | Result |
|---|---|
| **A. Locked sources** (chosen) | Each source resolves into the lock file and the cache, as libraries do. One command updates. The first build needs the network or a full cache. |
| B. The installer of each tool (Claude marketplace, codegraph `install.sh`) | Writes into the config of each tool and of the user, which breaks the isolation of ADR 0001. A different mechanism for each tool and each provider. Nothing is locked. |
| C. Always the newest, no lock | Breaks "the same inputs give the same output". An upstream release could drop a change of agent-team without notice. |
| Git submodules | `go install` does not download submodules, so the embedded plugins would be missing. A changed tool needs a fork. |
| Copies in the repository (today) | Each update is a manual copy, a manual patch and a release of agent-team. |

## 5. Concepts

| Term | Meaning |
|---|---|
| Source | A tool that comes from outside agent-team, declared in `library.yaml` under `sources`. |
| Git source | A source that is a git repository. Its files, after the changes of agent-team, are copied into the session like a plugin folder. |
| Release source | A source whose releases are archives, one for each platform, attached to a GitHub release. The archive is unpacked into the cache, and members run it from there. |
| Track | How `lock` and `update` choose a version: `releases` or `branch`. |
| Pin | An exact version of a source, set in `project.yaml`. `update` does not move a pinned source. |
| Prepared copy | The files of a git source after the changes of agent-team, in the cache. |

## 6. The format

### 6.1 Sources in the core library

```yaml
# core library: library.yaml
name: core
schema: 2
core_tools: [plain-english, tokeneconomizer, codegraph]
sources:
  plain-english:
    git: https://github.com/b1rdmania/claude-plain-english-skill.git
    track: releases            # default
    min: v0.6.1
    tested: v0.6.1
    exclude: [.github/]
  tokeneconomizer:
    git: https://github.com/microsoft/TokenEconomizer.git
    track: branch
    tested: 747b8016538c13da7ba9d455b89e5e6595bf5294
    path: plugin               # the part of the repository that is the tool
    add: [LICENSE]             # files from the repository root
    exclude: [slash-commands/toolprune.md, slash-commands/untool.md]
    patches: [patches/tokeneconomizer/toolprune-off.patch]
  superpowers:
    git: https://github.com/obra/superpowers.git
    track: releases
    min: v7.1.0
    tested: v7.1.0
    # path is the folder of the plugin manifest, so that the copy gets no
    # other folder of the repository. add takes the manifest at its own place,
    # the license and the three skill folders. A second copy of the manifest
    # files of the folder stays at the root of the copy.
    path: .claude-plugin
    add:
      - .claude-plugin/plugin.json
      - LICENSE
      - skills/systematic-debugging
      - skills/test-driven-development
      - skills/verification-before-completion
  codegraph:
    release: https://github.com/colbymchenry/codegraph
    track: releases
    min: v1.6.7
    tested: v1.6.7
    assets:
      linux/amd64: codegraph-linux-x64.tar.gz
      linux/arm64: codegraph-linux-arm64.tar.gz
      darwin/amd64: codegraph-darwin-x64.tar.gz
      darwin/arm64: codegraph-darwin-arm64.tar.gz
    checksums: SHA256SUMS
    strip: 1
```

Rules:

- A source has `git` or `release`, not both. The name is a capability-style
  name: lowercase letters, digits and `-`.
- `track` is `releases` or `branch`. The default is `releases`.
  - `releases`: the newest tag whose name is a semver version with an
    optional `v` (`v1.6.7`, `0.6.1`). Pre-release tags (`v1.7.0-rc.1`) and
    other tags are ignored. Tags are read with `git ls-remote --tags`; no
    GitHub API call, so no token and no API rate limit.
  - `branch`: the newest commit of the default branch (`HEAD` of the
    remote).
- `min` is a semver version. It applies only to `track: releases` and to
  pins that are tags. A version below `min` fails `lock`, `update` and
  `build` with a message that names the source, the version and the
  minimum. A source with `track: branch` has no `min`; a `min` on it is a
  schema error.
- `tested` (required): the version that this release of agent-team was
  tested with: a tag for `track: releases`, a full commit for
  `track: branch`. It must not be below `min`. `make sources-check`
  (section 12) proves that the recipe applies to it. `lock` uses it
  (section 7).
- `path` (git sources): the folder of the repository that is the tool. The
  default is the root.
- `add` (git sources): files and folders of the repository root that the
  prepared copy also gets, at the same path. A folder is copied whole. For
  what is outside `path`, such as license files.
- A `path` or an `add` entry is a relative slash path inside the
  repository, such as `plugin` or `docs/NOTICE`. An absolute path, a path
  with a `..` part or a `\`, a path that is not clean, and the `add` entry
  `.` fail the validation of `library.yaml`.
- `exclude` (git sources): paths relative to `path`. A path that ends with
  `/` is a folder. `.git/` is always left out. An `exclude` entry that
  matches nothing fails the preparation, so that a renamed upstream file
  does not silently come back in.
- `patches` (git sources): files of the core library, in unified diff
  format, relative to `path`. They apply in list order with
  `git apply` (git is already required). A patch that does not apply fails
  the preparation (section 8).
- `assets` (release sources): the archive name for each `<os>/<arch>`, as Go
  names them (`runtime.GOOS`, `runtime.GOARCH`). `.tar.gz` only.
- `strip` (release sources): the number of leading folders to remove from
  each path in the archive. The default is 0. Each codegraph archive holds
  one top folder, for example `codegraph-linux-x64/bin/codegraph`, so the
  core sets `strip: 1`. An entry with fewer folders than `strip` fails the
  unpacking. (Checked on the v1.6.7 archives, 2026-12-10.)
- `checksums` (release sources): a file of the release in the format of
  `sha256sum` (codegraph publishes `SHA256SUMS` in this format). The archive must have a line in it, and its SHA-256 must
  match.
- The schema version goes to 2 for all file kinds, as one number, as
  today. A binary reads its own version and older ones (section 7.2 of the
  generator design). A schema 1 `agent-team.lock` reads as a lock with no
  sources, and `lock` adds them. A schema 1 `project.yaml` has no pins.
  *(Builder-check call.)*

agent-team takes a small part of the source `superpowers`. Its copy holds
the plugin manifest files, the license and the skills
`test-driven-development`, `systematic-debugging` and
`verification-before-completion`. It holds no hook, so nothing of the plugin
runs at the start of a session. A newer release that adds a skill or a folder
of the repository root adds nothing to the copy, and one that renames or
removes an `add` entry fails `update`. A new entry in `.claude-plugin/` goes
to the root of the copy, also a folder of hooks, agents or commands.
`make sources-check` fails for it at `tested` (section 12), and `update` does
not check it. The capability that gives the skills to members is in
[section 7.6 of the generator design](20-config-generator.md#76-capability).

### 6.2 Capabilities refer to sources

```yaml
# core library: capabilities/tokeneconomizer.yaml
description: Repository facts from the environment, and a loop guard.
claude:
  plugins: [source:tokeneconomizer]
env: { ... as today ... }
```

```yaml
# core library: capabilities/codegraph.yaml
description: Code search over a codegraph index of the repository.
mcp_servers:
  codegraph:
    command: "{{source.codegraph}}/bin/codegraph"
    args: [serve, --mcp, --no-telemetry]
    always_load: true
env:
  CODEGRAPH_NO_UPDATE_CHECK: "1"
  CODEGRAPH_TELEMETRY: "0"
tools:
  allow: [mcp__codegraph__codegraph_explore]
```

- In `claude.plugins`, `source:<name>` names the prepared copy of a git
  source. It is copied into the session like a plugin folder of a library,
  to `machines/<machine>/plugins/source/<name>/`.
- A new variable `{{source.<name>}}` is the absolute path of the unpacked
  release, or of the prepared copy, in the cache. An unknown source name is
  a build error, like an unknown variable.
- A capability can refer only to sources of its own library. With sources
  only in core, that is core.
- `CODEGRAPH_NO_UPDATE_CHECK=1` stops codegraph from asking GitHub for a
  newer release and from telling the agent to run `codegraph upgrade`.
  The `env` of a core tool wins over the persona `env` (section 7.7 of the
  generator design), so a persona cannot turn the check back on. The other
  codegraph variable is in
  [section 7.7](20-config-generator.md#77-core-tools).
- `library/plugins/` and `library/plugins/SOURCES.md` go away. The patch
  files are in `library/patches/<source>/`.

### 6.3 Pins in the project

```yaml
# project.yaml
sources:
  tokeneconomizer: { ref: 747b8016538c13da7ba9d455b89e5e6595bf5294 }
  codegraph: { ref: v1.6.7 }
```

- `ref` is a tag or a full commit for a git source, and a tag for a release
  source. A branch name is not allowed: a pin does not move.
- A pin of a name that no library declares fails `lock` with
  `unknown source <name>. Sources: <the names that exist>`.
- A pin below `min` fails `lock`. The pin is a choice of the user, and
  `min` is what the core needs, so the pin does not win.

### 6.4 The lock file

`agent-team.lock` gets a `sources` list, sorted by name:

```yaml
sources:
  - name: codegraph
    release: https://github.com/colbymchenry/codegraph
    version: v1.6.7
    assets:                    # the SHA-256 of each archive, from SHA256SUMS
      darwin/amd64: <sha256>
      darwin/arm64: <sha256>
      linux/amd64: <sha256>
      linux/arm64: <sha256>
  - name: plain-english
    git: https://github.com/b1rdmania/claude-plain-english-skill.git
    version: v0.6.1
    commit: 1e1501e0e4da21d63b6611e2f258cf28c356a86c
  - name: tokeneconomizer
    git: https://github.com/microsoft/TokenEconomizer.git
    track: branch
    commit: <commit>
```

- The lock records the checksums of all platforms, so that a lock file
  written on Linux builds on macOS without a new `lock`.
- `pinned: true` marks a source that a pin set.
- `recipe` is a hash that `lock` compares with the core, to find a source
  whose declaration changed. It is the SHA-256 of the prepare hash
  (section 8), `kind`, the URL, `track`, `min`, `tested`, `assets`,
  `checksums` and `strip`.
- The lock file goes to the next schema version.

## 7. Commands

| Command | Change |
|---|---|
| `lock` | Also resolves each source that is new, whose pin changed, or whose declaration in the core changed (its `recipe` in the lock file differs, for example after an upgrade of agent-team). Such a source goes to its pin, or else to its `tested` version, never to the newest. Locked sources that did not change keep their version, as libraries do. Checks `min`, and prepares each source that it resolves, so that a pin that the recipe does not fit fails here. Then it checks the teams and the task file templates, as `update` does. An upgrade of agent-team is a deliberate step (section 7.2 of the generator design), so `lock` after it can move a source to the `tested` version of the new release. When that, or a removed pin, takes an unpinned source to a version that is not newer than the locked one (for a branch source, a commit that does not contain the locked commit), `lock` prints a line. When the two versions cannot be compared, for example because git no longer knows the locked commit, it prints none. The line is `codegraph v1.6.9 → v1.6.8 (tested version)` ([ADR 0006](90-decisions/0006-tool-source-follow-ups.md)). |
| `update [<name>...]` | A name is a library or a source. Without names, it moves all libraries and all sources that are not pinned. A source goes to the newest version of its track. Then it fetches and prepares each moved source (section 8). If one of these steps fails, the lock file does not change. Then it checks every team and the task file templates with the new lock. If one fails, it prints each failure and `agent-team: lock file not changed`, and the lock file does not change. Else it writes the lock file ([ADR 0006](90-decisions/0006-tool-source-follow-ups.md), [ADR 0058](90-decisions/0058-stricter-project-files.md)). A source that it does not move but re-resolves because its declaration changed, as `lock` does, prints the `(tested version)` line of `lock` when it goes back. It prints one line for each source that moved: `tokeneconomizer 747b801 → 7993da5 (branch)`, `codegraph v1.6.7 → v1.6.8`. When a changed declaration or a removed pin takes a source to a newest version that is older than the locked one, the line ends with `(older than locked)`. For the same cases `lock` prints its `(tested version)` line instead, because `lock` goes to the tested version, not the newest ([ADR 0006](90-decisions/0006-tool-source-follow-ups.md)). A named pinned source prints `pinned` and does not move. |
| `fetch` | First checks that the lock file is current, as `build` does. A stale lock file fails with the message of `build`, and nothing is fetched. Also fetches each locked source: a git source into the git cache, a release archive into the download cache. Then it prepares each git source and unpacks each release. Fetches in parallel. |
| `build` | Runs `fetch` as before, so a build after a fresh clone of a project needs the network once. It never resolves a version that is not in the lock file. |
| `validate`, `explain` | Show `{{source.<name>}}` as its cache path, also when the source is not in the cache yet. |

`update` never moves a source to an older version. If the newest version
of the track is older than the locked one (for example, an upstream tag was
deleted, or the branch was reset), `update` keeps the locked version and
prints a warning. *(Builder call.)* The warnings are:

- `warning: <name>: newest <v> is older than the locked <locked>; kept <locked>`
- `warning: <name>: the branch history changed; kept <locked>`, when the
  history of the branch no longer has the locked commit, for example after
  a force-push. `<locked>` is the first 7 hex digits of the commit.

`lock` and `update` print a note for each source with `track: branch` that is
not pinned: `note: <name> has no releases: it stays at the locked commit until
you run agent-team update`. It is no warning, because the built-in library chose
the branch and not the user. A branch ref of a library stays a warning.

## 8. Fetching and preparing

**Git sources.** The fetch uses the git cache of libraries
(`libs/<host>/<owner>/<repo>/<commit>/`). The preparation writes the
prepared copy to `sources/<name>/<commit>-<prepare hash>/`. The prepare
hash is the first 16 hex digits of the SHA-256 of `path`, `add`, `exclude`
and the content of each patch. A changed recipe gives a new hash, so it
writes a new copy and an older copy is not used. The checkout of the
cache reads no system or global git configuration, and it turns off the
line-ending conversion (`core.autocrlf=false`, `core.eol=lf`). So a setting
of the user does not change the bytes of the checkout. Only the
`.gitattributes` of the repository applies. The clone keeps the
configuration of the user, for credentials and `insteadOf`. Steps:

1. Copy `path` and the `add` files out of the checkout.
2. Follow symbolic links. A link whose target is outside the repository
   fails the preparation. (Upstream, the TokenEconomizer
   `plugin/lib/tokeneconomizer` is a link to the package folder of the
   repository.)
3. Remove the `exclude` paths. An entry that matches nothing fails. An
   entry that is not a path inside the copy, such as `.` or `../x`, fails.
4. Apply the patches with `git apply`, in a scratch folder. `git apply`
   reads no system or global git configuration, so a setting of the user
   such as `apply.whitespace` does not change the copy. A patch that
   does not apply fails, with a message that names the source, the patch
   file and the version, and says how to pin the source to the locked
   version.
5. Write each file with the mode of git (`0755` or `0644`), and move the
   folder into place in one rename.

**Release sources.** The fetch downloads the archive of the platform from
`<release>/releases/download/<version>/<asset>`, and checks its SHA-256
against the lock file. A download over HTTPS with the Go standard library;
no new dependency. The archive is unpacked to
`releases/<name>/<version>-<platform>/`. An entry with an absolute path, a
`..` part, or a link that points outside the folder fails the unpacking.
A PAX global header entry, as `git archive` writes it, is skipped. A file
gets the mode 0755 when the archive gives it an executable bit, else 0644.
Setuid and setgid bits are removed. Each folder gets 0755. A download larger
than 1 GiB fails, and an archive whose files are larger than 4 GiB in total
fails the unpacking. The folder is moved into place in one rename.

At `lock` and `update`, `SHA256SUMS` of the release is downloaded to get
the checksums for the lock file. If a release has no archive for one of the
platforms of `assets`, `lock` fails for that version. *(Builder call:
`update` then keeps the locked version and prints a warning, so that a
release whose archives are still being uploaded does not break `update`.)*

A release is not complete when its `SHA256SUMS` is missing (HTTP 404) or has
no line for a platform. `update` skips such a tag and tries the next lower
tag, so it moves to the newest complete release. It prints
`warning: <error>; skipped` for each tag that it skips, for example
`warning: codegraph: v1.6.9 has no archive for linux/arm64; skipped`. It
tries at most 3 tags. If none of them is complete, it keeps the locked
version and prints
`warning: <name>: no complete release in <v>, <v>, <v>; kept <locked>`.
Another HTTP error, such as a 500 or a network failure, stops `update`.

Network failures and HTTP errors name the source, the URL and the status.
Each request times out when the connection, the TLS handshake or the
response headers take more than 30 seconds. A download has no overall time
limit, because an archive can be large.

## 9. The TokenEconomizer patch

Upstream `te toolprune apply` and `te toolprune restore` write the
repository's `.claude/settings.local.json` whatever `TE_TOOLPRUNE` says.
The patch makes them refuse when tool pruning is off, as the copy does
today. The patch is the guard: when upstream changes the code around it,
`update` fails and the lock file keeps the version that works.

The owner may also send the change upstream, so that the patch can go. That
is not part of this design.

`make sources-check` runs both commands from the prepared copy with the
member env, and checks that they refuse and that the settings file of the
repository does not change (section 12).

## 10. codegraph

- The codegraph release bundle holds its own Node runtime: about 300 MB
  unpacked, once for each version in the cache.
- The MCP server of each member runs `{{source.codegraph}}/bin/codegraph`
  from the cache. The `codegraph` of the user, and `~/.codegraph/versions/`,
  stay as they are. The commands that members run themselves are in
  [section 7.7](20-config-generator.md#77-core-tools) of the generator
  design.
- codegraph keeps shared state in `~/.codegraph/` (the daemon registry,
  telemetry consent, the update check), and the index of the repository in
  `.codegraph/`. The user's own codegraph and the one of agent-team use the
  same files. If they are different versions, the index format can differ.
  A live test runs the codegraph of agent-team on a project that the
  codegraph of the user indexed, and records the result. *(Open: see
  section 14.)*

## 11. Outputs

- `manifest.json` gets `sources`: for each source that a member uses, its
  name, kind, track, version or commit, and the checksum of the archive of
  the platform. The plugin copies keep their listing hash.
- The README section "Third-party code" changes: the binary holds no
  third-party code. It names the sources, their licences, and the patch.

## 12. Testing

- No test of `make test` uses the network. The core library gets a seam
  for tests only: the functions that open the core take the file system of
  the core as a parameter, and tests pass a core whose sources are local
  fixtures. There is no production override of source URLs.
  *(Builder-check call.)*
- So `make test` no longer checks that the real TokenEconomizer patch and
  `exclude` list apply to the real upstream, and the TokenEconomizer hook
  test moves to the live tests. A new target, `make sources-check`, fetches
  and prepares each real source at its `tested` version and runs the hook
  test, the test of the judge in a member and the `te toolprune` test; a
  failure fails the target. Then it does
  the same for the newest version of each track, and reports a failure there
  as a warning: an `update` would fail. For `superpowers` it also checks that
  the root of the copy holds only `.claude-plugin/`, `LICENSE`,
  `marketplace.json`, `plugin.json` and `skills/`, that `skills/` holds
  exactly the three skill folders, that the plugin manifest has none of the
  keys `agents`, `commands`, `hooks` and `mcpServers`, and that
  `find-polluter.sh` keeps its mode. It needs the network. CI runs it each
  week, so a broken upstream release can go unseen for up to a week
  ([where the checks run](80-development/10-static-analysis.md#where-the-checks-run)).
  To raise `tested`, a developer changes it, runs `make sources-check`, and
  releases agent-team. *(Builder-check call.)* Tests of `lock`, `update` and
  `fetch` use local git repositories as git sources, and an `httptest`
  server for release sources: tags, a branch, `SHA256SUMS`, archives.
- Version choice: the newest semver tag, pre-release tags left out, tags
  that are not versions left out, `v` and no `v`; `track: branch`; a pin of
  a tag and of a commit; a pin below `min`; a branch name as a pin.
- `update`: moves only the named sources; a pinned source does not move;
  never moves back; a failed patch writes no lock file and names the
  patch; the printed lines.
- Preparation: each step of section 8, with a link inside and a link
  outside the repository, an `exclude` that matches nothing, the recipe
  hash changing with a patch.
- Release: a checksum that does not match, an archive with `..`, with an
  absolute path, with a link outside; a missing platform.
- Golden session folders keep the listing of each plugin copy. The fixture
  sources are small local repositories.
- Live tests (`-tags live`) fetch the real sources of the lock file of a
  test project. The isolation test runs the TokenEconomizer hooks through
  Claude, and checks that the codegraph MCP server runs from the cache. The
  hook test, the test of the judge and the `te toolprune` test run in
  `make sources-check`, on the
  prepared copy, with the env of the core capability.

## 13. Left to the builder

- Package layout. A likely split: `internal/sources` for resolution,
  preparation and unpacking, next to `internal/gitcache`.
- The exact wording of the messages, within the rules above.
- How `update` prints a source and a library that have the same name.

## 14. Open questions

- Not blocking. The codegraph of the user and the one of agent-team share
  `~/.codegraph/` and the `.codegraph/` index of the repository (section
  10). If the live test shows a conflict, the options are a separate
  `CODEGRAPH_DIR` for members (then each team indexes the repository
  again), or a check that the two versions are the same. The live test
  comes first; the choice waits for its result. Neither option changes the
  format of this design: a `CODEGRAPH_DIR` is one more `env` value of the
  capability.
