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
- `embed.FS` has no file modes. Plugin hooks run scripts directly, so the core
  cache and the session copy must write executable files as `0755`.

## Review Focus

1. A plugin script that is not executable in the session folder: its hook
   fails at every session start.
2. A `.claude-plugin/` folder that the embed leaves out: Claude ignores the
   plugin with no error.
3. The core content hash changes with the plugins; existing lock files must
   ask for `agent-team lock` with the exact core-changed message.
4. Two capabilities with one server name and the same settings: not an error.
5. A persona `env` that sets a capability's variable wins, and a reserved
   variable in a capability `env` fails the build.

---

### Task 1: Capability format

**Files:** `internal/schema/schemas/capability.json`, `internal/resolve`,
`internal/claude`, `internal/session` goldens, `docs/20-config-generator.md`
(sections 7.6, 8, 9.1), `docs/90-decisions/0002-core-tools.md` and its index
row, `docs/80-development/40-backlog.md`.

- [ ] Write failing tests: a capability with `mcp_servers`, `env` and `tools`
      gives the expected `claude/mcp.json`, launch env and allow list; the
      conflicting-server error names both capabilities; the same definition
      twice is fine; persona env wins over capability env; a reserved
      variable in a capability env fails; `{{session.dir}}` is filled in;
      an `mcp__x__y` rule fails when no capability defines `x`.
- [ ] Run them and see them fail.
- [ ] Implement. Update the schema, resolution, the Claude mapping and the
      goldens (`AGENT_TEAM_UPDATE_GOLDEN=1`, read the diff).
- [ ] Docs: write the approved design into sections 7.6, 8 (the capability
      rule) and 9.1, and ADR 0002 (decision, the rejected alternatives above,
      rationale, related ADR 0001). Add the backlog row "Turn off git hooks
      (`core.hooksPath`) for library cache checkouts".
- [ ] `make check` passes. Commit.

### Task 2: Core capabilities and plugins

**Files:** `library/plugins/plain-english/`, `library/plugins/tokeneconomizer/`,
`library/plugins/SOURCES.md`, `library/capabilities/{plain-english,tokeneconomizer,codegraph}.yaml`,
`library/personas/base.yaml`, `library/embed.go`, `internal/library` (file
modes), `internal/session` (copy modes), lint configs
(`.markdownlint-cli2.yaml`, `lychee.toml`, doc tests), goldens,
`internal/integration`, `docs/20-config-generator.md` (new section 7.7, status
line).

- [ ] Copy each plugin with `git clone` at the pinned commit into a scratch
      folder, then copy its tree without `.git/` and `.github/` into
      `library/plugins/<name>/`. Keep `LICENSE`. Write `SOURCES.md`.
- [ ] Write failing tests: the embedded core holds
      `plugins/plain-english/.claude-plugin/plugin.json` and
      `plugins/tokeneconomizer/hooks/hooks.json`; `scripts/te-hook` is
      `0755` in the core cache and in the session copy; the `base` persona
      resolves to the three capabilities, two plugin folders, the
      `codegraph` server and the two TokenEconomizer variables.
- [ ] Run them and see them fail.
- [ ] Implement: `all:` embed pattern; write a file as `0755` when its first
      two bytes are `#!`, in the core cache and the session copy; the three
      capability files; `base.yaml` lists them. Exclude `library/plugins/`
      from mdlint, the link checker and the doc tests.
- [ ] Update the goldens and read the diff. Update the live isolation test so
      the expected plugins and MCP servers include the core ones. Run the
      live tests once (`codegraph` is installed on this machine).
- [ ] Docs: section 7.7, status line. `make check` passes. Commit.
