# Configuration Generator Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the `agent-team` Go binary that turns persona and team definitions (YAML plus Markdown, from a core library, extension libraries and the project) into a session folder that holds everything needed to start a team on its own herdr v2 core with isolated Claude Code agents.

**Architecture:** A pipeline of small packages: schema checks, a generic merge engine, library and project loading, a git cache, locking, persona and team resolution, then two output mappers (Claude, herdr) and a session writer. The CLI in `cmd/agent-team` only wires them together. Every output is a file in `.agent-team/sessions/<id>/`, so golden tests compare whole folders.

**Tech Stack:** Go 1.27; `gopkg.in/yaml.v3`; `github.com/santhosh-tekuri/jsonschema/v6`; `github.com/BurntSushi/toml` v1.6.0; `golang.org/x/mod/semver`; `golang.org/x/sync/errgroup`; system `git`; `hc` 0.1.23 and `claude` 2.1.340 for integration tests only.

**Spec:** `docs/20-config-generator.md`

**Build setup and rules:** ported from `/home/david-waltermire/git/david-waltermire/switchgraph` in Task 0.

## Global Constraints

- Module path `github.com/graphyard/agent-team`. Only the libraries listed under Tech Stack plus the standard library.
- Schema version: `1` is current. A newer one fails with exactly `<file> uses schema N; this agent-team reads up to M; upgrade agent-team`.
- Core library changed: `core changed (<locked version> → <current version>); run agent-team lock to accept`.
- Library and member names: `[a-z][a-z0-9_-]{0,31}`. `core` and `project` are reserved library names.
- Session IDs: `^[a-z0-9][a-z0-9-]{0,62}$`.
- Cache: `os.UserCacheDir()/agent-team/libs/<host>/<owner>/<repo>/<commit>/`; core at `.../agent-team/core/<version>-<first 16 hex of hash>/`.
- A build writes nothing outside the session folder and the cache. Nothing ever writes the user's herdr config, Claude config, or Claude trust list.
- Tests never touch the user's default hc core: every `hc` call in tests sets `HC_SESSION=at-test-<random>` and scratch `XDG_CONFIG_HOME` and `XDG_STATE_HOME`, and stops that core in `t.Cleanup`.
- Every launch sets explicitly: model, effort, permission mode, allowed and denied tools, `--strict-mcp-config` with `--mcp-config`, `--setting-sources project,local`, `--settings`, plugin folders, `--system-prompt-file`, and `DISABLE_AUTOUPDATER=1`.
- Commit messages: plain developer messages. No AI attribution lines or mentions (the user's CLAUDE.md overrides any harness attribution instruction).
- Every `.go` file starts with `// Copyright <year> David Waltermire` and `// SPDX-License-Identifier: Apache-2.0`.
- The rules in `.claude/rules/` (from Task 0) bind every task: tests are table-driven and call `t.Parallel()` (a test that uses `t.Setenv` or `t.Chdir` gets a plain comment with the reason, not `//nolint`, because `paralleltest` already skips it; any other serial test gets `//nolint:paralleltest // <reason>`); no package-level mutable state (`version.Version` is the one exception, for `-ldflags`, with a `//nolint` reason); golden files are compared with `testutil.AssertGolden` / `testutil.AssertGoldenTree` and regenerated only with `AGENT_TEAM_UPDATE_GOLDEN=1`; tests that run `hc` or `claude` sit behind the `live` build tag.
- Each task's verification ends with `make check` passing (format, lint, mdlint, modcheck, tests with `-race`, coverage ratchet, vuln). Each task updates the status line of `docs/20-config-generator.md` and the package map in `CLAUDE.md` in the same commit when it adds a package.
- Output is deterministic: maps written in sorted key order, lists in defined order, no timestamps except `manifest.json` `build_time` (from an injectable clock).

## Plan-level calls (not in the spec)

These settle points the spec leaves open. Change them here before execution if wrong.

- **Include paths:** `./x` and `../x` are relative to the file that has them; a bare path `fragments/x.md` is relative to that file's library root; `lib:path` is relative to that library's root. Library files may not reach outside their library root. A session file's root is its own folder. (Spec section 8 is updated to match.)
- **Unqualified refs** (`persona:`, `extends:`) resolve in the library of the file that has them. **Capabilities** without a library prefix are looked up in project, then extension libraries in `project.yaml` order, then core; first match wins.
- **Variables** are filled in in every string of the merged persona and in included fragment text. Only `{{ name }}` with a lowercase dotted name is a variable, so `{{ .Foo }}` stays literal.
- **Several project patches** to the same persona or team apply in file-name order.
- **A capability may declare** `mcp_servers: [name]`; those names, plus the broker's, are the only servers allowed in `mcp__<server>__<tool>`.
- **Lock file** records `kind` (`tag`, `branch` or `commit`) for each library. A ref that is 40 hex characters is a commit and is not looked up.
- **Build checks** that `agent-team.lock` matches `project.yaml` and fails with `project.yaml changed since agent-team.lock was written (<name>); run agent-team lock`.
- **`--bare` is not the fallback.** `claude --help` (2.1.340) says `--bare` reads no OAuth login, so it would break your subscription login. If the isolation check in Task 13 finds that your `CLAUDE.md` or skills still load, stop and bring the result to the user. (Spec section 9.1 is updated to match.)
- **Session ID default:** `<team name>-<YYYYMMDD-HHMMSS>-<4 hex>`.
- **`explain`** prints the merged persona as YAML and then the contributing files, not the source of each value.
- **`claude` is run by name** from `PATH` in `launch`; every file argument is absolute.

## Review Focus

1. **A project path with spaces or quotes** (`/home/u/my repo/it's`): `launch` and template `command` must quote correctly. Test in Task 11.
2. **An interrupted fetch or build**: no half-written cache commit folder or session folder may be used later. Test in Task 6 (fetch) and Task 11 (build).
3. **Two builds sharing one cache at once** (two orchestrator sessions): both succeed, and neither fails because the other created the folder first. Test in Task 6.
4. **An include that escapes its library** (`../../etc/passwd`, `core:../x`): a build error, not a read. Test in Task 4.
5. **An existing session folder for the same ID**: an error, never an overwrite. Test in Task 11.

---

## File Structure

```text
go.mod
cmd/agent-team/main.go          # CLI: run(args, stdout, stderr) int
cmd/agent-team/main_test.go
library/                        # the core library (embedded)
  embed.go  library.yaml  personas/{base,lead,reviewer}.yaml
  teams/default.yaml  fragments/{base,lead,reviewer}.md
internal/version/version.go     # Version
internal/schema/                # schema version rule + JSON Schema validation
  schema.go  schemas/*.json
internal/merge/merge.go         # generic layered merge
internal/library/               # refs, library loading, include paths, core materialization
  ref.go  library.go  core.go
internal/project/               # project.yaml, lock file
  project.go  lock.go
internal/gitcache/              # ref resolution, cache keys, parallel fetch
  gitcache.go
internal/testutil/              # deterministic git fixtures, tree copy and compare
  testutil.go
internal/locking/locking.go     # lock and update
internal/resolve/               # env, personas, teams, variables, prompt, tools
  env.go  persona.go  team.go  vars.go  tools.go
internal/claude/claude.go       # Claude provider mapping
internal/herdr/herdr.go         # config.toml, templates, members.json
internal/session/               # session folder, launch, manifest, build
  session.go  launch.go  manifest.go  testdata/golden/...
internal/integration/           # hc and claude tests (skipped without tools)
```

---

### Task 0: Build setup and Claude rules from switchgraph

Port the Go build setup and the Claude rules of switchgraph
(`/home/david-waltermire/git/david-waltermire/switchgraph`, read-only) to
this repository, tailored to agent-team. Copy files, then change them; do
not rewrite from memory. Keep each mechanism that applies; drop each part
that is about switchgraph's domain (graphs, execution policies `Steps`,
`Single`, `Eager`, frames, routing, cost, LLM providers, differential
seeds, `examples/`).

**Files:**

- Create: `go.mod` (`module github.com/graphyard/agent-team`, `go 1.27`, `toolchain go1.27.4`), `LICENSE` (copy), `.golangci.yml`, `.custom-gcl.yml`, `.markdownlint-cli2.yaml`, `lychee.toml`, `.coverage-baseline.json`, `Makefile`, `.githooks/pre-push`, `.github/workflows/{ci,weekly}.yml`, `.github/dependabot.yml`, `.vscode/{extensions,settings}.json`, `internal/tools/**` (the tools module, `cmd/modcheck`, `cmd/covercheck`, `mdlint/`, `actionlint/`, the doc, docs, comments and lint-config tests, `testdata/`), `internal/testutil/{leakcheck,child}.go` and their tests, `CLAUDE.md`, `.claude/rules/{workflow,go-code,docs,api-consistency,quality}.md`, `docs/05-overview.md`, `docs/95-roadmap.md`, `docs/80-development/{README,10-static-analysis,20-doc-comments,40-backlog}.md`, `docs/90-decisions/README.md`
- Modify: `.gitignore` (switchgraph's list plus `/agent-team`), `docs/20-config-generator.md` (status line format), `docs/10-research/10-herdr-baseline.md` (status line or exemption, as the docs rules need)

**Tailoring decisions (binding):**

- Names: module `github.com/graphyard/agent-team`; lint binary `bin/agent-team-lint`; env vars `AGENT_TEAM_*` instead of `SWITCHGRAPH_*`; nilaway `include-pkgs: github.com/graphyard/agent-team`; goimports and gopls local prefix the module path.
- License header unchanged: `Copyright <year> David Waltermire`, `SPDX-License-Identifier: Apache-2.0`.
- **Dependencies:** agent-team is a command, not a library. The root `go.mod` may require exactly these: `gopkg.in/yaml.v3`, `github.com/santhosh-tekuri/jsonschema/v6`, `github.com/BurntSushi/toml`, `golang.org/x/mod`, `golang.org/x/sync`. depguard allows `$gostd`, the module, and those five. `cmd/modcheck` drops the "root go.mod has no require lines" check and keeps the rest. The go-code rule says: a new dependency needs an ADR. Dependabot also watches `/`.
- **Linters:** same list of linters off, except `ireturn` is on (the switchgraph reason does not apply here). tagliatelle: `json: snake` and `yaml: snake`.
- **Rules kept, tailored:** workflow (ADR criteria with this project's examples: persona/team/library formats, the lock file, generated outputs, Claude flags, the CLI; plan and spec locations; worktrees in `.worktrees/`; version control). go-code (dependencies as above, no package-level mutable state, no `init()` registration, `encoding/json` only, conventions, doc comments, tests incl. `t.Parallel()`, golden files with `testutil.AssertGolden` and `AGENT_TEAM_UPDATE_GOLDEN=1`, `live` build tag for tests that run `hc` or `claude`, leak check for packages that start goroutines, coverage ratchet). docs (layout, status line, ADRs, writing style; do not name other projects of the author). quality (all sections; drop the execution-policy items and the runnable-example items). api-consistency (keep: errors work with `errors.Is`/`As` where a caller branches on them; nil and zero values; enums and tokens; names and signatures; aliasing; concurrency contract; docs and code. Drop: execution policies, the option conventions, records and events, examples and boilerplate. Replace the `<package>:` message prefix with: user-facing error messages use the exact text the design gives and name the file, library or member involved).
- **Rules dropped:** the switchgraph-only hard rules (cost tracking, frames, routing determinism, explicit opt-in list).
- **Docs layout:** numbered as in switchgraph. `docs/05-overview.md` (what agent-team is, the three projects), `docs/10-research/` (research notes, no status line needed: exempt them like plans), `docs/20-config-generator.md` (the design; status line `> **Status:** Designed.`), `docs/80-development/` (static analysis and doc comments pages tailored; backlog), `docs/90-decisions/` (index with no ADRs yet; the design's decision table stays the record of earlier decisions), `docs/95-roadmap.md` (S1 configuration generator, S2 orchestrator and broker, S3 personas and workflows). Plans go in `docs/80-development/plans/YYYY-MM-DD-<topic>-plan.md`.
- **`CLAUDE.md`:** about agent-team, docs as knowledge base, the package map (only `internal/testutil` and `internal/tools` exist now; later tasks add rows), commands, rule files table. Do not import rule files with `@`.
- **Golden helper:** add `testutil.AssertGolden(tb testing.TB, path string, got []byte)` (switchgraph's behavior: read-only unless `AGENT_TEAM_UPDATE_GOLDEN=1`) with tests.
- **Coverage:** `.coverage-baseline.json` starts with `floor: 80`, `tolerance: 0.1`, and no package entries; `COVER_EXCLUDE` is `internal/testutil/`.
- Do not run `make hooks` (it changes git config); do not push.

- [ ] **Step 1:** Copy and tailor the files above.
- [ ] **Step 2:** Run `make tools` (builds the lint binary, installs markdownlint), then `make check`. Expected: PASS. Fix findings in the ported files, not by turning checks off.
- [ ] **Step 3:** Check that `grep -rni switchgraph --exclude-dir=node_modules --exclude-dir=.git .` finds nothing outside `docs/80-development/plans/`.
- [ ] **Step 4: Commit** — `git add -A && git commit -m "Add build setup, lint and docs checks, and contributor rules"`

---

### Task 1: Module, version, core library

**Files:**

- Create: `internal/version/version.go`, `library/embed.go`, `library/library.yaml`, `library/personas/{base,lead,reviewer}.yaml`, `library/teams/default.yaml`, `library/fragments/{base,lead,reviewer}.md`, `cmd/agent-team/main.go`, `cmd/agent-team/main_test.go`, `.gitignore`

**Interfaces:**

- Produces: `version.Version string` (default `"0.1.0"`, overridable with `-ldflags -X`); `corelib.FS embed.FS` (package `corelib`, import `github.com/graphyard/agent-team/library`); `func run(args []string, stdout, stderr io.Writer) int` in `cmd/agent-team`.

- [ ] **Step 1: Write failing tests**

`cmd/agent-team/main_test.go`:

```go
func TestRunNoArgsPrintsUsage(t *testing.T) {
 var out, errb bytes.Buffer
 if code := run(nil, &out, &errb); code != 2 { t.Fatalf("code=%d", code) }
 for _, c := range []string{"lock", "update", "fetch", "validate", "build", "explain"} {
  if !strings.Contains(errb.String(), c) { t.Errorf("usage missing %q", c) }
 }
}
func TestRunVersion(t *testing.T) {
 var out, errb bytes.Buffer
 if code := run([]string{"version"}, &out, &errb); code != 0 || strings.TrimSpace(out.String()) != version.Version {
  t.Fatalf("code=%d out=%q", code, out.String())
 }
}
func TestCoreLibraryEmbedded(t *testing.T) {
 for _, p := range []string{"library.yaml", "personas/base.yaml", "personas/lead.yaml", "personas/reviewer.yaml", "teams/default.yaml", "fragments/base.md"} {
  if _, err := fs.Stat(corelib.FS, p); err != nil { t.Error(p, err) }
 }
}
```

- [ ] **Step 2: Run `go test ./...`** — expect FAIL (undefined).

- [ ] **Step 3: Implement**

`library/embed.go`: `//go:embed library.yaml personas teams fragments`. Core content:

- `library.yaml`: `name: core`, `schema: 1`, `requires: {}` (no `version:`; core's version is `version.Version`).
- `personas/base.yaml`: `provider: claude`, `model: {name: sonnet, effort: medium}`, `permission_mode: default`, `tools: {allow: [Read, Grep, Glob], deny: [Agent]}`, `capabilities: []`, `prompt: [{include: fragments/base.md}]`, `workdir: "{{repo.path}}"`, `herdr: {ready: status}`.
- `personas/lead.yaml`: `extends: base`, `model: {name: opus, effort: high}`, `prompt: [{include: fragments/lead.md}]`.
- `personas/reviewer.yaml`: `extends: base`, `prompt: [{include: fragments/reviewer.md}]`.
- `teams/default.yaml`: `name: default`, members `lead: {persona: personas/lead}` and `reviewer: {persona: personas/reviewer}`, `herdr: {shell: ["/bin/bash"], wait_timeout: 600}`, `broker: null`, `machine: local`.
- Fragments: one or two plain sentences each; `base.md` contains `You are {{persona.name}} on team {{team.name}}. Work in {{member.workdir}}.`

`main.go`: `main()` calls `os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))`. `run` handles `version`; every other known command prints `not implemented` and returns 1 for now; no args or unknown command prints usage (one line per command from spec section 10) to stderr and returns 2.

- [ ] **Step 4: Run `make check`** — expect PASS.

- [ ] **Step 5: Commit** — `git add -A && git commit -m "Add CLI skeleton and core library"`

---

### Task 2: Schemas and schema versions

**Files:**

- Create: `internal/schema/schema.go`, `internal/schema/schemas/{library,project,lock,persona-layer,persona,team-layer,team,capability}.json`, `internal/schema/schema_test.go`

**Interfaces:**

- Produces:
  - `const Current = 1`
  - `func CheckVersion(file string, v int) error` — `v == 0` means 1.
  - `type Kind string` with `Library, Project, Lock, PersonaLayer, Persona, TeamLayer, Team, Capability Kind`
  - `func Validate(k Kind, file string, doc any) error` — round-trips `doc` through `encoding/json` before validating; the error starts with `file` and names the JSON path.

Schema content (all objects `additionalProperties: false`):

- `library`: `name` (required, name pattern), `schema` int, `version` semver string, `requires` map name → `null` or string matching `^>=v?[0-9]+(\.[0-9]+){0,2}$`.
- `project`: `schema`, `libraries` (array of `{name, git, ref}`, all required), `default_team` string.
- `lock`: `schema`, `core {version, content_hash}`, `libraries` array of `{name, git, ref, kind (tag|branch|commit), commit (40 hex)}`.
- `persona-layer`: every persona key optional and nullable, plus `extends`, `patches` strings and `prompt_mode: replace`. Prompt items are `{include: string}` or `{text: string}`, exactly one key.
- `persona` (merged): `provider` (enum `claude`), `model` (required) `{name (required), effort (required; low|medium|high|xhigh|max), fallback}`, `permission_mode` (required; the values `claude --help` lists for `--permission-mode`), `tools {allow, deny}` string arrays, `capabilities`, `prompt`, `workdir`, `add_dirs`, `budget_usd` number > 0, `env` string map, `herdr {ready, submit, stop, paste_gap_ms, labels, outlive_parent, notify, keep, timeout}`. No nulls.
- `team-layer`: `name`, `patches`, `members` map name → `null` or `{persona, with}` (`with` is a persona-layer object without `extends`/`patches`), `herdr {shell (string array), draft_wait, wait_timeout, notes_quiet, restore_screen}` nullable, `broker` (must be `null` for now), `machine` (enum `local`), `schema`.
- `team` (merged): same without `patches`, `schema` and nulls; `members` must have at least one entry.
- `capability`: `description`, `mcp_servers` string array, `claude {plugins: string array}`.

- [ ] **Step 1: Write failing tests**

```go
func TestCheckVersion(t *testing.T) {
 if err := CheckVersion("x.yaml", 0); err != nil { t.Fatal(err) }
 if err := CheckVersion("x.yaml", 1); err != nil { t.Fatal(err) }
 err := CheckVersion("lib/library.yaml", 2)
 want := "lib/library.yaml uses schema 2; this agent-team reads up to 1; upgrade agent-team"
 if err == nil || err.Error() != want { t.Fatalf("got %v", err) }
}
func TestUnknownKeyRejected(t *testing.T)       // Persona doc with "modle" key → error containing "modle"
func TestMergedPersonaRequiresPermissionMode(t *testing.T) // missing permission_mode → error containing "permission_mode"
func TestPersonaLayerAllowsNull(t *testing.T)    // PersonaLayer {"budget_usd": nil} → nil error
func TestPromptItemExactlyOneKey(t *testing.T)   // {include: a, text: b} → error
func TestTeamRejectsBrokerValue(t *testing.T)    // TeamLayer broker: {url: x} → error
func TestRequiresPattern(t *testing.T)           // ">=0.4" ok, "^0.4" error
func TestYAMLIntsValidate(t *testing.T)          // doc decoded by yaml.v3 with wait_timeout: 600 validates as Team
```

- [ ] **Step 2: Run `go test ./internal/schema/`** — FAIL (undefined).
- [ ] **Step 3: Implement** with `//go:embed schemas/*.json` and one compiled `*jsonschema.Schema` per kind, compiled once (`sync.OnceValues`).
- [ ] **Step 4: Run `go test ./internal/schema/`** — PASS.
- [ ] **Step 5: Commit** — `git commit -m "Add schemas and schema version check"`

---

### Task 3: Merge engine

**Files:** Create `internal/merge/merge.go`, `internal/merge/merge_test.go`

**Interfaces:**

- Produces: `func Merge(lower, higher map[string]any, appendKeys ...string) map[string]any` — returns a new map; inputs are not changed. Maps merge key by key; scalars and lists from `higher` replace; a `nil` value in `higher` deletes the key (at any depth); nulls inside values copied from `higher` are dropped; a top-level key named in `appendKeys` whose both sides are lists is `lower ++ higher`.

- [ ] **Step 1: Write failing tests**

```go
func TestMapsMergeKeyByKey(t *testing.T) // {model:{name:a,effort:high}} + {model:{name:b}} = {model:{name:b,effort:high}}
func TestScalarHigherWins(t *testing.T)
func TestListsReplace(t *testing.T)      // tools.allow [a,b] + [c] = [c]
func TestAppendKey(t *testing.T)         // Merge({prompt:[a]}, {prompt:[b]}, "prompt") → [a b]; nested "prompt" under another map is replaced, not appended
func TestNullDeletes(t *testing.T)       // {a:1, m:{x:1,y:2}} + {a:nil, m:{x:nil}} = {m:{y:2}}
func TestNullsDroppedFromNewValues(t *testing.T) // {} + {m:{x:nil,y:1}} = {m:{y:1}}
func TestInputsUnchanged(t *testing.T)   // deep-compare inputs before and after
```

- [ ] **Step 2: Run `go test ./internal/merge/`** — FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** — PASS.
- [ ] **Step 5: Commit** — `git commit -m "Add layered merge"`

---

### Task 4: Refs, libraries, include paths, core materialization

**Files:** Create `internal/library/{ref.go,library.go,core.go}` and tests.

**Interfaces:**

- Consumes: `schema.CheckVersion`, `schema.Validate(schema.Library, ...)`, `corelib.FS`, `version.Version`.
- Produces:
  - `type Ref struct{ Lib, Path string }`, `func (r Ref) String() string` (`lib:path`)
  - `func ParseRef(s, defaultLib string) (Ref, error)` — rejects absolute paths, `..` elements and empty parts.
  - `type Library struct{ Name, Root, Version, Commit, ContentHash, Git, RefName string; Requires map[string]string }`
  - `func Load(root string) (*Library, error)` — reads and checks `library.yaml`.
  - `type Set struct{...}`; `func NewSet(libs ...*Library) (*Set, error)` (duplicate name → error); `func (s *Set) Get(name string) (*Library, error)`; `func (s *Set) Names() []string` (insertion order); `func (s *Set) File(r Ref, ext string) (abs string, lib *Library, err error)` (adds `ext` when the path has none; not found → `<ref> not found`); `func (s *Set) Attribute(abs string) (lib *Library, rel string, ok bool)`
  - `func IncludePath(spec, fileDir string, lib *Library, s *Set) (string, error)` — rules from Plan-level calls; result must exist; library files may not escape their root (`<spec>: outside library <name>`). `lib == nil` means a session file: no root check, `fileDir` is the root.
  - `func CoreHash() (string, error)` — `"sha256:" + hex` over the embedded files sorted by path, each as `path \x00 content \x00`.
  - `func Core(cacheDir string) (*Library, error)` — writes the embedded tree to `<cacheDir>/core/<version>-<hex[:16]>/` once (temp folder + `os.Rename`; if the target exists after a rename failure, use it), returns a Library with `Name "core"`, `Version version.Version`, `ContentHash`.
  - `func CacheDir() (string, error)` — `os.UserCacheDir()` + `/agent-team`.

- [ ] **Step 1: Write failing tests**

```go
func TestParseRef(t *testing.T)            // "core:personas/x"→{core,personas/x}; "personas/x" with default "sec"→{sec,personas/x}; "/abs", "a:../x", "a:" → errors
func TestIncludePathRules(t *testing.T)    // ./x relative to fileDir; bare relative to lib root; "other:fragments/y.md" via set
func TestIncludeEscapeRejected(t *testing.T) // "../../etc/passwd" from personas/ in a library → error contains "outside library"; "core:../x" → error
func TestIncludeMissingFile(t *testing.T)  // error contains the spec text
func TestLoadChecksSchemaVersion(t *testing.T) // library.yaml schema: 2 → the exact message from Global Constraints
func TestSetDuplicateName(t *testing.T)
func TestCoreHashStable(t *testing.T)      // two calls equal; has "sha256:" prefix
func TestCoreMaterializedOnce(t *testing.T) // Core(tmp) twice → same Root; files present; second call writes nothing (mtime unchanged)
```

- [ ] **Step 2: Run `go test ./internal/library/`** — FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** — PASS.
- [ ] **Step 5: Commit** — `git commit -m "Add library refs, include paths and core library cache"`

---

### Task 5: Project and lock files

**Files:** Create `internal/project/{project.go,lock.go}` and tests.

**Interfaces:**

- Consumes: `schema` (Project, Lock kinds, `CheckVersion`).
- Produces:
  - `type LibSpec struct{ Name, Git, Ref string }`
  - `type Project struct{ Root, Dir string; Libraries []LibSpec; DefaultTeam string }` — `Root` holds `.agent-team/`; `Dir` is `Root/.agent-team`.
  - `func Find(start string) (*Project, error)` — walks up; error `no .agent-team/project.yaml found from <start>`. Library names: pattern, not reserved, unique.
  - `type CoreLock struct{ Version, ContentHash string }`; `type LockedLib struct{ Name, Git, Ref, Kind, Commit string }`; `type Lock struct{ Core CoreLock; Libraries []LockedLib }`
  - `func ReadLock(p *Project) (*Lock, error)` — missing file → error `no agent-team.lock; run agent-team lock` that also matches `errors.Is(err, fs.ErrNotExist)`.
  - `func WriteLock(p *Project, l *Lock) error` — `schema: 1`, libraries sorted by name, written atomically.
  - `func (l *Lock) Entry(name string) (LockedLib, bool)`
  - `func (l *Lock) CheckCurrent(p *Project, coreVersion, coreHash string) error` — core hash differs → core-changed message (Global Constraints); a project library missing from the lock or with a different `git` or `ref` → `project.yaml changed since agent-team.lock was written (<name>); run agent-team lock`.

- [ ] **Step 1: Write failing tests**

```go
func TestFindWalksUp(t *testing.T)         // Find(root/a/b) returns Root == root
func TestFindMissing(t *testing.T)
func TestReservedLibraryName(t *testing.T) // name: core → error
func TestLockRoundTrip(t *testing.T)       // Write then Read equal; file text starts with "schema: 1"
func TestReadLockMissing(t *testing.T)     // errors.Is(err, fs.ErrNotExist) and message as above
func TestCheckCurrentCoreChanged(t *testing.T) // locked 0.3.0 vs 0.4.0 → "core changed (0.3.0 → 0.4.0); run agent-team lock to accept"
func TestCheckCurrentProjectChanged(t *testing.T) // ref v1 locked, project says v2 → message names the library
```

- [ ] **Step 2: Run** — FAIL. **Step 3: Implement.** **Step 4: Run** — PASS.
- [ ] **Step 5: Commit** — `git commit -m "Add project and lock files"`

---

### Task 6: Git resolution and the library cache

**Files:** Create `internal/gitcache/gitcache.go`, `internal/gitcache/gitcache_test.go`, `internal/testutil/testutil.go`

**Interfaces:**

- Produces:
  - `func Resolve(ctx context.Context, gitURL, ref string) (commit, kind string, err error)` — 40 hex → `(ref, "commit")` with no network. Otherwise one `git ls-remote <url> refs/tags/<ref> refs/tags/<ref>^{} refs/heads/<ref>`: the peeled tag, then the tag, then the branch. Nothing matches → `ref <ref> not found in <url> (use a tag, a branch, or a full 40-character commit)`.
  - `func Key(gitURL string) (string, error)` — `git@host:o/r(.git)`, `ssh://git@host/o/r(.git)`, `https://host/o/r(.git)` → `host/o/r`; `file://` URLs and local paths → `local/<first 16 hex of sha256(absolute path)>`.
  - `func Path(cacheDir, gitURL, commit string) (string, error)` → `<cacheDir>/libs/<key>/<commit>`
  - `type Item struct{ Name, Git, Commit string }`
  - `func Fetch(ctx context.Context, cacheDir string, items []Item) error` — in parallel (`errgroup`); skips items already cached; clones into `<cacheDir>/libs/<key>/.tmp-<random>`, checks out the commit detached, deletes `.git`, renames into place. When the rename fails and the target exists, removes the temp folder and succeeds. Errors start with the item `Name`.
- `internal/testutil`:
  - `func GitRepo(t *testing.T, src string) (url, commit string)` — copies `src` into a temp repo, commits with fixed author, committer, email and dates (`2026-01-01T00:00:00Z`) so the commit hash is stable; returns a `file://` URL.
  - `func Tag(t *testing.T, url, name string)`; `func Branch(t *testing.T, url, name string)`; `func Commit(t *testing.T, url string, files map[string]string) string`
  - `func CopyTree(t *testing.T, src, dst string)`; `func AssertGoldenTree(tb testing.TB, wantDir, gotDir string, replace map[string]string)` — fails listing missing, extra and differing files; `replace` maps real strings to placeholders before comparing; with `AGENT_TEAM_UPDATE_GOLDEN=1` it rewrites `wantDir` instead (same rule as `AssertGolden` from Task 0).

- [ ] **Step 1: Write failing tests**

```go
func TestResolveTagBranchCommit(t *testing.T) // tag → kind "tag" and tagged commit; annotated tag resolves to the commit, not the tag object; branch → "branch"; 40-hex → "commit"
func TestResolveMissingRef(t *testing.T)
func TestKey(t *testing.T)                     // table: the three remote forms → "github.com/graphyard/x"; file:///tmp/a → "local/..." (16 hex)
func TestFetchPlacesTree(t *testing.T)         // library.yaml present at Path(); no .git inside
func TestFetchSkipsCached(t *testing.T)        // second Fetch with the repo deleted still succeeds
func TestFetchConcurrentSameCommit(t *testing.T) // two goroutines Fetch the same item → both nil, one tree
func TestFetchFailureLeavesNoTree(t *testing.T)  // bad commit → error starting with item Name; Path() does not exist
func TestLeftoverTempIgnored(t *testing.T)     // a stale .tmp-x folder in libs/<key>/ does not break Fetch
```

- [ ] **Step 2: Run `go test ./internal/gitcache/`** — FAIL. **Step 3: Implement.** **Step 4: Run** — PASS.
- [ ] **Step 5: Commit** — `git commit -m "Add git ref resolution and library cache"`

---

### Task 7: Lock and update

**Files:** Create `internal/locking/locking.go`, `internal/locking/locking_test.go`

**Interfaces:**

- Consumes: `project.*`, `gitcache.Resolve/Fetch/Path`, `library.Load/Core/CoreHash`, `version.Version`.
- Produces:
  - `type Result struct{ Lock *project.Lock; Libs []*library.Library; Warnings []string }`
  - `func Lock(ctx context.Context, p *project.Project, old *project.Lock, cacheDir string) (*Result, error)` — keeps each `old` entry whose `name`, `git` and `ref` match `project.yaml`; resolves the rest; drops entries no longer in the project; always records the current core. Then fetches, loads each library, and checks: `library.yaml` name equals the project name (`<git> is library <x>, but project.yaml calls it <y>`), schema version, and `CheckRequires`. Does not write the file.
  - `func Update(ctx context.Context, p *project.Project, old *project.Lock, cacheDir string, names []string) (*Result, error)` — like `Lock` but re-resolves the named entries (all when `names` is empty); an unknown name → `<name> is not in project.yaml`.
  - `func CheckRequires(libs []*library.Library) error` — every entry of every library's `requires`: missing → `<lib> requires <dep>, which is not in project.yaml`; below minimum (compare with `semver.Compare`, adding the `v` prefix) → `<lib> requires <dep> >=<min>; locked <dep> is <version>`. A library with a minimum on it but no `version:` → `<dep> has no version, but <lib> requires >=<min>`.
  - Warnings, one per branch entry in the result: `warning: <name>: ref <ref> is a branch; agent-team update will move it`.

- [ ] **Step 1: Write failing tests** (fixture libraries built with `testutil.GitRepo`)

```go
func TestLockResolvesNewEntries(t *testing.T)
func TestLockKeepsUnchangedEntries(t *testing.T) // branch moves upstream; Lock with old lock keeps the old commit
func TestLockReresolvesChangedRef(t *testing.T)  // project ref v1→v2 → new commit
func TestLockDropsRemovedLibrary(t *testing.T)
func TestUpdateMovesOnlyNamed(t *testing.T)      // two branch libs both moved upstream; Update(names=["a"]) moves a, keeps b
func TestUpdateAllWhenNoNames(t *testing.T)
func TestUpdateUnknownName(t *testing.T)
func TestRequiresUnmetMinimum(t *testing.T)      // exact message
func TestRequiresMissingLibrary(t *testing.T)    // exact message
func TestRequiresCoreUsesBinaryVersion(t *testing.T) // requires core: ">=99" → message with version.Version
func TestNameMismatch(t *testing.T)
func TestNewerSchemaInLibrary(t *testing.T)      // library.yaml schema: 2 → exact schema message
func TestBranchWarning(t *testing.T)             // exact warning text; tags give none
```

- [ ] **Step 2: Run** — FAIL. **Step 3: Implement.** **Step 4: Run** — PASS.
- [ ] **Step 5: Commit** — `git commit -m "Add lock and update"`

---

### Task 8: Persona and team resolution

**Files:** Create `internal/resolve/{env.go,persona.go,team.go,vars.go,tools.go}` and tests, with fixtures in `internal/resolve/testdata/`.

**Interfaces:**

- Consumes: `merge.Merge`, `library.*`, `project.*`, `schema.Validate`, `gitcache.Fetch/Path`, `locking.CheckRequires`.
- Produces:
  - `type Env struct{ Project *project.Project; Lock *project.Lock; Libs *library.Set }`
  - `func Open(ctx context.Context, p *project.Project, l *project.Lock, cacheDir string) (*Env, error)` — `l.CheckCurrent`, fetches locked libraries, loads them plus core plus a `project` library rooted at `p.Dir` (no `library.yaml` needed), runs `CheckRequires`.
  - `func NewEnv(p *project.Project, l *project.Lock, libs *library.Set) *Env` (for tests).
  - `type Source struct{ Library, Path, Version, SHA256, Abs string }` — `Version` is the commit, the core version, or empty for project and session files.
  - `type Member struct{ Name, PersonaRef string; Persona map[string]any; Prompt string; Workdir string; Plugins []string; MCPServers []string; Sources []Source }` — `Persona` is merged, checked and rendered; `Plugins` are absolute folders.
  - `type Team struct{ Ref, Name, Machine string; Herdr map[string]any; Members []*Member; Sources []Source }` — members sorted by name.
  - `type Vars struct{ SessionID, SessionDir string }`
  - `func (e *Env) Team(ref, sessionFile string, v Vars) (*Team, error)` — `ref == ""` means `project.DefaultTeam`, else `core:teams/default`.
  - `func (e *Env) Teams() []string` — every team in every library plus project teams without `patches:`, sorted.
  - `func Render(s string, vars map[string]string) (string, error)` — `\{\{\s*([a-z][a-z0-9_.]*)\s*\}\}`; unknown → `unknown variable {{<name>}}`.
  - `func KnownTools() []string` returning `{"Agent", "Bash", "Edit", "Glob", "Grep", "NotebookEdit", "Read", "Skill", "TodoWrite", "WebFetch", "WebSearch", "Write"}` (no package-level variable; check against the `tools` list in `claude -p --output-format stream-json --verbose` init output; add any missing built-in).
  - `func CheckTools(rules []string, servers []string) error`

Algorithm:

- **Persona `R`** = `merge(persona(parent), file(R), patches(R)...)` where `parent` is `file(R).extends` resolved the same way (so patches apply inside chains). Detect cycles: `extends cycle: a -> b -> a`. Each file is checked as `PersonaLayer` when read. Before merging a layer: turn each `include` into an absolute path (`library.IncludePath`); when the layer has `prompt_mode: replace`, delete `prompt` from the lower side; strip `extends`, `patches`, `prompt_mode`. Merge with `appendKeys "prompt"`.
- **Project persona files**: with `patches: <ref>` they patch `<ref>`; a patch target that does not exist is an error. Without `patches` they are `project:personas/<file name>`.
- **Team**: library team file, then project team files with `patches: <ref>` (file-name order), then the session file, each checked as `TeamLayer`. Team-level keys merge with `merge.Merge`. `members` merge by key; `null` removes the member and forgets its earlier `with` layers. Each layer's `with` for a member is kept in order. The session file's `include` paths resolve from its own folder.
- **Member**: persona(member.persona) then each `with` layer, merged with the same layer rules as above. Then: variables (`session.id`, `session.dir`, `team.name`, `persona.name` = member name, `repo.path` = `p.Root`, `machine`, and `member.workdir`, the rendered `workdir` or `repo.path`; `workdir` itself cannot use `member.workdir`); render every string; check as `Persona`; render prompt items in order (text, or file content rendered), each trimmed of trailing newlines, joined with `"\n\n"`, ending with one newline; resolve capabilities (lookup order in Plan-level calls; no `claude` mapping → `capability <name> has no mapping for provider claude`); `CheckTools(allow++deny, broker servers ++ capability mcp_servers)`.
- **Sources**: every file that contributed (persona files, patches, fragments, capability files, team files, session file), with `SHA256` of its content, deduplicated, in contribution order.

- [ ] **Step 1: Write failing tests** (one per merge rule in spec section 8, plus errors)

```go
func TestExtendsChainBaseFirst(t *testing.T)
func TestExtendsCycle(t *testing.T)                 // message "extends cycle: a -> b -> a"
func TestProjectPatchAppliesInsideChain(t *testing.T) // patch core:personas/base; lead (extends base) sees the patched value
func TestProjectPersonaWithoutPatches(t *testing.T)   // project:personas/x usable from a project team
func TestPromptAppendsInLayerOrder(t *testing.T)      // base, lead, patch, with, session → prompt text in that order
func TestPromptModeReplace(t *testing.T)
func TestNullRemovesKey(t *testing.T)                 // with: {budget_usd: null}
func TestMemberWithAndSessionOverride(t *testing.T)   // model.name: lib with: sonnet; session: haiku → haiku; effort kept
func TestSessionRemovesAndAddsMembers(t *testing.T)   // reviewer: null; tester: {persona: ...}
func TestTeamPatch(t *testing.T)                      // project team patch changes herdr.wait_timeout
func TestVariables(t *testing.T)                      // every variable rendered, in prompt text and fragment text
func TestUnknownVariable(t *testing.T)
func TestLiteralBracesKept(t *testing.T)              // "{{ .Foo }}" unchanged
func TestUnknownKeyInPersonaFile(t *testing.T)        // error names the file
func TestUnknownTool(t *testing.T)                    // "Bsh" → error; "Bash(git:*)" ok
func TestMCPToolNeedsDeclaredServer(t *testing.T)     // mcp__x__y fails; ok when a capability declares x
func TestCapabilityWithoutClaudeMapping(t *testing.T)
func TestCapabilityLookupOrder(t *testing.T)          // project copy wins over core
func TestMissingPermissionModeAfterMerge(t *testing.T)
func TestSourcesListed(t *testing.T)                  // includes fragment and patch files with SHA256
func TestTeamsListsBuildableTeams(t *testing.T)
```

- [ ] **Step 2: Run `go test ./internal/resolve/`** — FAIL. **Step 3: Implement.** **Step 4: Run** — PASS.
- [ ] **Step 5: Commit** — `git commit -m "Add persona and team resolution"`

---

### Task 9: Claude provider mapping

**Files:** Create `internal/claude/claude.go`, `internal/claude/claude_test.go`

**Interfaces:**

- Consumes: `resolve.Member`, `resolve.Team`.
- Produces:
  - `type Output struct{ Args []string; Env map[string]string; Settings, MCP, SystemPrompt []byte; Plugins map[string]string }` — `Args` excludes the `claude` program name; `Plugins` maps a destination folder name to its source folder.
  - `func Map(m *resolve.Member, memberDir string) (*Output, error)` — `memberDir` is the absolute `machines/<machine>/<member>` path.

Args, in this order (omit a flag whose value is unset):
`--name <member>`, `--model <name>`, `--effort <e>`, `--fallback-model <f>`, `--permission-mode <mode>`, `--setting-sources project,local`, `--settings <dir>/claude/settings.json`, `--strict-mcp-config`, `--mcp-config <dir>/claude/mcp.json`, `--system-prompt-file <dir>/claude/system-prompt.md`, `--allowed-tools <comma-joined allow>`, `--disallowed-tools <comma-joined deny>`, `--plugin-dir <dir>/claude/plugins/<name>` (one per plugin, sorted by name), `--add-dir <d>` (one each, in order), `--max-budget-usd <n>` (`strconv.FormatFloat(n, 'f', -1, 64)`).

Files:

- `settings.json`: `{"permissions":{"allow":[...],"defaultMode":"<mode>","deny":[...]}}` with two-space indent and a trailing newline.
- `mcp.json`: `{"mcpServers":{}}` plus a newline (no broker yet).
- `system-prompt.md`: `m.Prompt`.
- `Env`: the persona's `env`, then `DISABLE_AUTOUPDATER=1` (cannot be overridden).
- Plugin destination name is the source folder's base name; two plugins with one name → `plugins <a> and <b> both named <n>`.

- [ ] **Step 1: Write failing tests**

```go
func TestArgsFullPersona(t *testing.T)     // exact []string for a member with every field set
func TestArgsMinimalPersona(t *testing.T)  // no effort, fallback, tools, plugins, add_dirs or budget → those flags absent; isolation flags present
func TestSettingsJSON(t *testing.T)        // exact bytes
func TestMCPEmpty(t *testing.T)            // exactly "{\"mcpServers\":{}}\n"
func TestEnvAutoupdaterForced(t *testing.T) // persona env DISABLE_AUTOUPDATER=0 → "1"
func TestBudgetFormatting(t *testing.T)    // 5 → "5", 2.5 → "2.5"
func TestPluginNameCollision(t *testing.T)
```

- [ ] **Step 2: Run** — FAIL. **Step 3: Implement.** **Step 4: Run** — PASS.
- [ ] **Step 5: Commit** — `git commit -m "Add Claude provider mapping"`

---

### Task 10: herdr outputs

**Files:** Create `internal/herdr/herdr.go`, `internal/herdr/herdr_test.go`

**Interfaces:**

- Consumes: `resolve.Team`, `resolve.Member`.
- Produces:
  - `func ConfigTOML(h map[string]any) ([]byte, error)` — only the team's `herdr` keys, sorted, via BurntSushi/toml.
  - `func Template(teamName string, m *resolve.Member, launchPath string) []byte` — `---` front matter in this order: `description: agent-team <team> member <member> (<persona ref>)`, `command: <launch path, shell-quoted>`, `ready`, then `submit`, `stop`, `paste_gap_ms` when set; closing `---`; empty body.
  - `type RunSpec struct{ Name string; Args []string }`
  - `func Members(t *resolve.Team) []RunSpec` — `Args` (no leading `hc run`): `--name <m>`, `--cwd <workdir>`, `--label team=<team>`, `--label role=<m>`, `--label <k>=<v>` per persona label sorted by key, `--outlive-parent` if set, `--no-notify` if `notify: false`, `--keep` if set, `--timeout <n>` if set, then the template name (the member name).
  - `func MembersJSON(t *resolve.Team) ([]byte, error)` — `{"members":[{"name":..., "args":[...]}]}`, indented, trailing newline.
  - `func ShellQuote(s string) string` — `'...'` with `'` written as `'\''` (also used by `launch`).

- [ ] **Step 1: Write failing tests**

```go
func TestConfigTOML(t *testing.T)        // {shell:[/bin/bash], wait_timeout:600} → exact text
func TestTemplate(t *testing.T)          // exact bytes; optional keys only when set
func TestTemplateQuotesPath(t *testing.T) // "/a b/it's/launch" → command: '/a b/it'\''s/launch'
func TestMembersArgs(t *testing.T)       // exact args, label order
func TestShellQuoteRoundTrip(t *testing.T) // for tricky strings, `sh -c 'printf %s '"$(ShellQuote(s))` prints s
```

- [ ] **Step 2: Run** — FAIL. **Step 3: Implement.** **Step 4: Run** — PASS.
- [ ] **Step 5: Commit** — `git commit -m "Add herdr config, template and member outputs"`

---

### Task 11: Session folder, launch, manifest

**Files:** Create `internal/session/{session.go,launch.go,manifest.go}`, `internal/session/session_test.go`, `internal/session/testdata/golden/{core-only,layered}/...`

**Interfaces:**

- Consumes: `resolve.Env/Team`, `claude.Map`, `herdr.*`, `version.Version`.
- Produces:
  - `type Options struct{ Team, SessionFile, ID string; Now func() time.Time }`
  - `func Build(ctx context.Context, e *resolve.Env, o Options) (dir string, err error)`
  - `func NewID(team string, now time.Time) string`; `func ValidID(id string) bool`

Behavior:

- `ID` empty → `NewID`. Invalid → `invalid session id <id>`. `<project>/.agent-team/sessions/<id>` exists → `session <id> already exists`.
- Writes everything to `sessions/.tmp-<id>-<random>/`, then renames to `sessions/<id>/`. On any error the temp folder is removed. All paths written into files use the final folder.
- Layout exactly as spec section 9, with `machines/<team.Machine>/<member>/`. Plugin folders are copied with file modes kept.
- `launch` (mode 0755):

  ```sh
  #!/bin/sh
  # Generated by agent-team for session <id>, member <member>. Do not edit.
  unset XDG_CONFIG_HOME XDG_STATE_HOME
  export DISABLE_AUTOUPDATER='1'
  export <K>='<v>'            # remaining env, sorted by key
  exec claude '<arg>' '<arg>' ...
  ```

  Every value goes through `herdr.ShellQuote`.
- `manifest.json` (indented, trailing newline): `schema` 1, `session_id`, `team` (ref), `team_name`, `build_time` (RFC 3339, UTC, from `Now`), `agent_team_version`, `libraries` (`[{name: core, version, content_hash}, {name, git, ref, commit}...]`), `members` (map: `persona_ref`, `persona` (merged), `sources`, `outputs` (path relative to the session folder → `sha256:<hex>`, for the member's files and its template)), `trust_paths` (sorted unique member workdirs).

- [ ] **Step 1: Write failing tests**

```go
func TestGoldenCoreOnly(t *testing.T)    // project with no libraries, core default team, --id fixed, fixed clock
func TestGoldenLayered(t *testing.T)     // extension lib (testutil.GitRepo) with capability + plugin; project persona patch; project team patch; session file adding an include and removing a member
// both: testutil.AssertGoldenTree(t, want, got, {projectRoot: "$ROOT", cacheDir: "$CACHE"})
func TestLaunchScriptRuns(t *testing.T)  // replace "claude" by a stub on PATH that prints its argv one per line; run launch with XDG_CONFIG_HOME set; stub sees the expected args and no XDG_CONFIG_HOME
func TestPathWithSpacesAndQuotes(t *testing.T) // project under "my repo/it's": `sh -n launch` passes, the stub sees exact args
func TestExistingSessionRejected(t *testing.T)
func TestInvalidID(t *testing.T)
func TestFailedBuildLeavesNothing(t *testing.T) // force an error (missing fragment) → no sessions/<id> and no .tmp-* left
func TestNewIDValid(t *testing.T)
func BenchmarkBuildFiveMembers(b *testing.B)   // warm cache; report ns/op
func TestBuildUnder200ms(t *testing.T)   // five members, warm cache, best of 5 runs < 200ms; skipped with -short
```

- [ ] **Step 2: Run `go test ./internal/session/`** — FAIL.
- [ ] **Step 3: Implement**, then generate goldens with `AGENT_TEAM_UPDATE_GOLDEN=1 go test ./internal/session/ -run Golden` and **read every generated file** against spec section 9 before accepting it.
- [ ] **Step 4: Run `go test ./internal/session/ && go test -bench . -run ^$ ./internal/session/`** — PASS; record the benchmark number in the commit message body.
- [ ] **Step 5: Commit** — `git commit -m "Add session build, launch script and manifest"`

---

### Task 12: CLI commands, README, remove the v1 launcher

**Files:**

- Modify: `cmd/agent-team/main.go`, `cmd/agent-team/main_test.go`, `README.md`
- Delete: `bin/agent-team`, `providers/claude.sh`, `teams/default.team`

**Interfaces:**

- Consumes: everything above.
- Commands (project found from the working folder with `project.Find`; warnings to stderr; errors to stderr with exit 1; usage errors exit 2):
  - `lock`: `ReadLock` (missing is fine) → `locking.Lock` → `WriteLock` → print warnings.
  - `update [name...]`: `ReadLock` (required) → `locking.Update` → `WriteLock` → warnings → validate every team from `Env.Teams()`; any failure prints `<team>: <error>` and exits 1 (the lock file stays written).
  - `fetch`: `ReadLock` → `gitcache.Fetch` for every locked library.
  - `validate [--team T]`: `resolve.Open` → `Env.Team(T, "", Vars{SessionID: "validate", SessionDir: "<project>/.agent-team/sessions/validate"})`; prints `ok <team ref>`.
  - `build [--team T] [--session-file F] [--id ID]`: `resolve.Open` → `session.Build` → prints the session folder path on stdout.
  - `explain [--team T] --member M`: merged persona as YAML, a blank line, then `sources:` and one line per source `<library>:<path> <version> <sha256>`.

- [ ] **Step 1: Write failing tests** (fixture project in a temp folder, `XDG_CACHE_HOME` set to a temp folder)

```go
func TestCLILockThenBuild(t *testing.T)     // lock → agent-team.lock exists; build → stdout is an existing folder containing manifest.json
func TestCLIBuildWithoutLock(t *testing.T)  // exit 1, stderr "no agent-team.lock; run agent-team lock"
func TestCLIUpdateValidatesTeams(t *testing.T) // upstream branch adds a broken persona used by a team → exit 1, stderr names the team, lock file updated
func TestCLIExplain(t *testing.T)           // stdout has "permission_mode:" and "sources:"
func TestCLIOutsideProject(t *testing.T)    // exit 1, stderr "no .agent-team/project.yaml found"
func TestCLIBranchWarning(t *testing.T)     // stderr has the warning text
```

- [ ] **Step 2: Run `go test ./cmd/...`** — FAIL. **Step 3: Implement**; delete the v1 files; rewrite `README.md` (what it is, install with `go install ./cmd/agent-team`, the commands table from spec section 10, the `.agent-team/` layout, and a note to add `.agent-team/sessions/` to the project's `.gitignore`).
- [ ] **Step 4: Run `go test ./... && go vet ./...`** — PASS.
- [ ] **Step 5: Commit** — `git commit -m "Add CLI commands and replace the v1 launcher"`

---

### Task 13: Integration tests with hc and Claude

**Files:** Create `internal/integration/integration_test.go` with `//go:build live`

Both tests build a one-member team (core `reviewer`, model `haiku`) through the real CLI code path.

- **`TestTeamCoreStartsMember`** — skipped unless `hc` and `claude` are on `PATH` and `AGENT_TEAM_IT_WORKDIR` names a folder Claude already trusts (the session file sets the member's `workdir` to it; the test never changes the trust list). With `HC_SESSION=at-test-<random>`, `XDG_CONFIG_HOME=<session>/herdr/config`, `XDG_STATE_HOME=<session>/herdr/state`: `hc server start`; `hc run` with the member's `members.json` args plus `--bg`; poll `hc get <member> --json` for up to 20 s until the agent reports idle (read the field names from one `hc get --json` output first). `t.Cleanup` runs `hc kill` and `hc server stop` with the same environment. Assert that no `hc` call ran without `HC_SESSION`.
- **`TestClaudeIsolation`** — skipped unless `claude` is on `PATH` and `AGENT_TEAM_IT_WORKDIR` is set. Run `claude` with the member's `claude.Map` args (from the built session) plus `-p --output-format stream-json --verbose "Does your context contain any instructions about git commit messages or about CodeGraph? Answer only YES or NO."` in `AGENT_TEAM_IT_WORKDIR`. From the `system`/`init` message assert: `permissionMode` equals the persona's; `mcp_servers` is empty; no plugin other than the persona's is loaded. From the result assert the answer is `NO`.

- [ ] **Step 1: Write both tests.**
- [ ] **Step 2: Run `go test -tags live ./internal/integration/ -v`** without the variables — both SKIP; `go test ./...` does not build them.
- [ ] **Step 3: Run** `AGENT_TEAM_IT_WORKDIR=$HOME/git/graphyard go test -tags live ./internal/integration/ -v` — expect PASS. Then check `hc ls` shows the user's default core unchanged.
- [ ] **Step 4: If `TestClaudeIsolation` fails on the YES/NO answer or on plugins**, do not switch to `--bare` and do not add a separate Claude config folder. Stop and report the init message and answer to the user: the fix is a decision for them.
- [ ] **Step 5: Commit** — `git commit -m "Add hc and Claude integration tests"`

---

## Spec coverage

| Spec section | Task |
|---|---|
| 7.1 library layout, 7.2 core embedding, names, `requires`, versions 1–5 | 1, 4, 5, 6, 7 |
| 7.3 persona, tool vocabulary | 2, 8 |
| 7.4 team, broker null, members map | 2, 8, 9 |
| 7.5 session overrides | 8, 11 |
| 7.6 capability | 2, 8, 9 |
| 8 merge rules, variables, includes, schema | 3, 4, 8 |
| 9 outputs, 9.1 Claude mapping, 9.2 launch, 9.3 herdr, 9.4 manifest | 9, 10, 11 |
| 10 commands, cache, v1 launcher removed | 6, 12 |
| 11 performance | 6 (parallel fetch), 11 (benchmark) |
| 12 testing | 3, 7, 8, 11, 13 |
