# Core Tools Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Give every generated agent the plain-english and TokenEconomizer
plugins and the codegraph MCP server, from the core library.

**Architecture:** The capability format grows: MCP server definitions,
environment variables and tool rules, besides plugin folders. The core library
embeds two plugins, copied at fixed commits, and three capabilities that the
`base` persona lists.

**Tech Stack:** as in `2026-12-09-config-generator-plan.md`. No new
dependency.

**Spec:** `docs/20-config-generator.md`, changed by the design below
(approved by the owner on 2026-12-09).

## Approved design change

Owner decisions (2026-12-09): every agent gets plain-english, TokenEconomizer
and codegraph; TokenEconomizer state is separate for each team.

### Capability format (design section 7.6)

```yaml
# core library: capabilities/codegraph.yaml
description: Code search over a codegraph index of the repository.
mcp_servers:
  codegraph: {command: codegraph, args: [serve, --mcp]}
tools:
  allow: [mcp__codegraph__codegraph_explore]
```

```yaml
# core library: capabilities/tokeneconomizer.yaml
description: Repository facts learned from earlier sessions, and a loop guard.
claude:
  plugins: [plugins/tokeneconomizer]
env:
  TOKENECONOMIZER_HOME: "{{session.dir}}/tokeneconomizer"
  TE_TOOLPRUNE: "off"
```

- `mcp_servers` changes from a list of names to a map of server name to
  `{command, args, env}` (`command` required). The servers go into
  `claude/mcp.json`. The flags stay `--mcp-config` and `--strict-mcp-config`.
- Two capabilities that define the same server name with different settings
  fail the build. The error names both capabilities.
- `env` adds variables to the launch script. `{{...}}` variables are filled in
  (also in `mcp_servers` args and env). A persona's `env` wins over a
  capability's. Neither can set the variables that section 9.1 fixes
  (`DISABLE_AUTOUPDATER`, `CLAUDE_CODE_DISABLE_AUTO_MEMORY`).
- `tools.allow` and `tools.deny` merge into the persona's lists (union, sorted,
  as the persona lists are written today). An `mcp__<server>__<tool>` rule is
  valid when a capability of the persona defines `<server>` or the broker
  does.

### Core capabilities (new design section 7.7)

| Capability | What it is | Source |
|---|---|---|
| `plain-english` | Plugin with the `plain-english` and `simple-english` skills | `github.com/b1rdmania/claude-plain-english-skill` v0.6.1, commit `1e1501e0e4da21d63b6611e2f258cf28c356a86c`, MIT |
| `tokeneconomizer` | Plugin of hooks: repository facts, a loop guard | `github.com/microsoft/TokenEconomizer` 0.1.0, commit `747b8016538c13da7ba9d455b89e5e6595bf5294`, MIT |
| `codegraph` | MCP server `codegraph serve --mcp` | the `codegraph` command on the machine |

- The core `base` persona lists all three. A project layer can remove one.
- The plugins are copied into `library/plugins/<name>/` at those commits, with
  their licence files. `library/plugins/SOURCES.md` records the repository,
  version, commit and licence of each. To update one, copy the new version and
  release agent-team.
- Copied plugins are not checked by `make mdlint`, the link checker, or the
  doc tests.
- TokenEconomizer keeps its state in the session folder. Tool pruning is off
  because it writes deny rules into the repository's
  `.claude/settings.local.json`, which the user's own sessions also read. It
  needs `python3`. Its proposer runs extra `claude -p` calls on `haiku`.
- codegraph needs the `codegraph` command and a `.codegraph/` index in the
  repository. The build checks neither (section 4).

### Claude mapping (design section 9.1, changed rows)

| Merged persona field | Claude Code output |
|---|---|
| `capabilities` | one `--plugin-dir` for each plugin folder; MCP servers into `claude/mcp.json`; `env` into the launch script; `tools` into the allow and deny lists |
| broker and capability MCP servers | `claude/mcp.json`, with `--mcp-config` and `--strict-mcp-config` |

The integration test expects the loaded plugins to be exactly the persona's
plugins, and the MCP servers to be exactly its capabilities' servers.

### Rejected alternatives (for ADR 0002)

- Fetch the plugins from GitHub at `lock` time: not offline, and it needs a new
  kind of library source for repositories that are not agent-team libraries.
- Share the user's `~/.tokeneconomizer`: the owner chose separate state.
- Load the user's installed plugins: breaks the isolation of section 3 and
  ADR 0001.

### Amendments after the plan review (owner decisions, 2026-12-10)

An adversarial review of this plan found defects in the original Task 2. The
owner decided four points, and these amendments replace the parts of the
design above that they contradict.

- **Core tools are always on.** The core `library.yaml` lists
  `core_tools: [plain-english, tokeneconomizer, codegraph]`. The generator
  adds these core capabilities to every member, after the persona's own
  `capabilities`, whatever list a layer sets. A layer turns one off by name
  with `core_tools: {codegraph: false}` (a map, so it merges like other
  maps). The `base` persona does not list them. An unknown name in
  `core_tools` is a build error.
- **TokenEconomizer state is kept per team.** New variable `team.state_dir`
  = `<repo.path>/.agent-team/state/<team name>`. The capability sets
  `TOKENECONOMIZER_HOME: "{{team.state_dir}}/tokeneconomizer"`. `state/` is
  git-ignored like `sessions/`. The build does not create or write it.
  `explain` and `validate` show unknown runtime variables as the literal
  placeholder (for example `{{session.dir}}`), not an empty string.
- **TokenEconomizer features:** `TE_MICROSKILLS: envfacts` (facts from the
  environment, no model call), the loop guard on (upstream default),
  `TE_TOOLPRUNE: "off"`, `PYTHONDONTWRITEBYTECODE: "1"`. The loop guard's
  judge makes small `claude -p --safe-mode` calls on `haiku`. A core tool's
  `env` wins over a persona's `env`, so a persona cannot turn tool pruning
  back on.
- **plain-english:** skills only. No output style is set.
- **Plugin copies (controller calls):** the TokenEconomizer plugin is the
  upstream `plugin/` folder, copied with symlinks followed (`cp -rL`); its
  Python package is a symlink and `go:embed` skips symlinks. The root
  `LICENSE` is copied into it. plain-english keeps `LICENSE` and
  `THIRD_PARTY_NOTICES.md`. The TokenEconomizer slash commands `toolprune`
  and `untool` are left out, because `te toolprune apply` writes deny rules
  into the repository's `.claude/settings.local.json` whatever
  `TE_TOOLPRUNE` says. `library/plugins/SOURCES.md` records each change to
  upstream and the file count. `README.md` gets a third-party section.
  Windows launchers are out of scope.
- **codegraph (controller calls):** args `[serve, --mcp, --no-telemetry]`.
  The MCP server format gains `always_load` (written as `alwaysLoad`), and
  codegraph sets it, so its tools are not deferred.
- **One plugin copy per machine (controller call):** plugin folders go to
  `machines/<machine>/plugins/<library>/<name>/`, shared by the members on
  that machine, not once per member. This keeps the build under the 200 ms
  target of section 11.
- **File modes (controller call):** the core cache writes a file as `0755`
  when it starts with `#!`, else `0644`. The core cache folder name gains a
  format tag, so a cache written by an older rule is not reused. The session
  copy keeps the source mode.
- **Goldens (controller call):** a golden tree shows each plugin folder as one
  generated listing file of path, mode and SHA-256, not the files. The
  listing has its own test that shows a changed file changes the listing.
- **Embed hygiene (controller call):** `.gitignore` gets `__pycache__/`,
  `*.pyc` and `.DS_Store`. A test checks that the embedded core holds none of
  them and that each plugin's file list matches `SOURCES.md`.

## Global Constraints

- Every Global Constraint of `2026-12-09-config-generator-plan.md` still holds
  (module, licence header, deterministic output, test rules, live-test safety,
  commit messages with no AI attribution).
- Live tests: `HC_SESSION=at-test-*` only, no other `HC_*`, never touch the
  default core, never call an hc status command after stopping a core, never
  change `~/.claude-personal`, never use `--bare` or a separate Claude config
  folder. Run the live tests at most twice per task.
- `go:embed` skips files and folders whose names start with `.` or `_` unless
  the pattern uses `all:`. The plugins need `.claude-plugin/`.
- `embed.FS` has no file modes: see "File modes" above.

## Review Focus

1. A plugin script that is not executable in the session folder: its hook
   fails at every session start.
2. A `.claude-plugin/` folder that the embed leaves out: Claude ignores the
   plugin with no error.
3. The core content hash changes with the plugins; existing lock files must
   ask for `agent-team lock` with the exact core-changed message.
4. Two capabilities with one server name and the same settings: not an error.
5. A persona `env` that sets a capability's variable wins, except for a core
   tool's variable, and a reserved variable in a capability `env` fails the
   build.
6. A layer that sets its own `capabilities` list still gets the three core
   tools; only `core_tools: {x: false}` removes one.
7. A TokenEconomizer hook that cannot import its package prints `{}` and
   exits 0, so it looks healthy. Only a run that checks its state files
   proves it works.
8. A leak of the user's own plain-english, tokeneconomizer or codegraph is
   masked by name by the core copies. The live test needs another canary.

---

### Task 1: Capability format

Done (commits `4c7cd3d..7ae3d07`).

### Task 2: Core tool mechanism

Done (commits `e2d25ca..324ef21`).

**Files:** `internal/schema` (library and persona schemas), `internal/library`
(core cache: modes, format tag), `internal/resolve` (`core_tools`,
`team.state_dir`, placeholders, core env precedence), `internal/claude`
(`alwaysLoad`), `internal/session` (per-machine plugin folder, golden
listing), `library/library.yaml`, `library/capabilities/codegraph.yaml`,
`.gitignore`, goldens, `docs/20-config-generator.md` (sections 7.1, 7.6, 7.7,
8, 9, 9.1, 9.4, 11), ADR 0002.

- [ ] Write failing tests: a persona with `capabilities: [x]` gets x and the
      three core tools in that order; `core_tools: {codegraph: false}` in a
      patch removes only codegraph; an unknown `core_tools` name fails;
      `{{team.state_dir}}` is `<project>/.agent-team/state/<team>`; `explain`
      shows `{{session.dir}}` literally; a core tool env wins over persona
      env; `always_load: true` writes `"alwaysLoad": true`; two members on one
      machine share one plugin folder; a core cache file starting with `#!`
      is `0755` and others `0644`, and the cache folder name carries the
      format tag; the golden listing changes when one plugin byte changes.
      Use test fixture plugins and a test core library for the plugin parts.
- [ ] Run them and see them fail.
- [ ] Implement. Add `capabilities/codegraph.yaml` and the `core_tools` list in
      `library.yaml` with `codegraph` only (Task 3 adds the other two when
      their plugins exist). Update goldens and read the diff.
- [ ] Docs and ADR 0002: the amendments above (drop "the base persona lists
      all three"). `make check` passes. Commit.

### Task 3: Copy the plugins

Done (commits `324ef21..072417d`).

**Files:** `library/plugins/plain-english/`, `library/plugins/tokeneconomizer/`,
`library/plugins/SOURCES.md`, `library/capabilities/{plain-english,tokeneconomizer}.yaml`,
`library/library.yaml`, `library/embed.go`, `README.md`, lint configs, tests,
`internal/integration`, `docs/20-config-generator.md` (section 7.7, status
line).

- [ ] Clone each repository at its pinned commit into a scratch folder. Copy
      plain-english's plugin tree (without `.git/`, `.github/`) and
      TokenEconomizer's `plugin/` with `cp -rL`, plus its root `LICENSE`.
      Leave out the `toolprune` and `untool` command files. Write
      `SOURCES.md` (repository, version, commit, licence, changes, file
      count) and the README third-party section.
- [ ] Write failing tests: the embedded core holds both
      `.claude-plugin/plugin.json` files, TokenEconomizer's
      `hooks/hooks.json` and `lib/tokeneconomizer/plugin/hook.py`; every file
      that is `100755` upstream (`scripts/te`, `scripts/te-hook`, the
      `scripts/*.sh`) is `0755` in the core cache and the session folder; no
      `__pycache__`, `*.pyc` or `.DS_Store` is embedded; each file list
      matches `SOURCES.md`; a SessionStart run of `te-hook` from a session
      copy, with `TOKENECONOMIZER_HOME` in a temp folder, writes its state
      files there and nothing in the plugin folder (needs `python3`; the
      test fails, not skips, when it is missing).
- [ ] Run them and see them fail.
- [ ] Implement: `all:` embed pattern; the two capability files and the
      `core_tools` list; exclude `library/plugins/` from mdlint and the link
      checker; check that the licence-header and doc tests do not reach it.
- [ ] Live isolation test: the probe member gets the three core tools plus
      its `probe` plugin. Assert plugins by name and path, MCP servers by
      name with `source == "dynamic"` and `status == "connected"`. Keep a
      leak canary that the core copies cannot mask. Put the probe's
      `TOKENECONOMIZER_HOME` outside `t.TempDir()` and wait (bounded) for
      TokenEconomizer's background `fold` to end before removing it. Run the
      live tests once.
- [ ] Docs: section 7.7, status line. `make check` passes. Commit.
