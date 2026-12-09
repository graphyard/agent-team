# herdr baseline capabilities

Research date: 2026-12-09. Sources: herdr.dev docs (v0.9.5), the `herdrdev/herdr`,
`herdrdev/herdr-core` and `herdrdev/herdr-app` repositories, the `herdr-plugin`
GitHub topic, and `yigitkonur/awesome-herdr`. Star counts are from GitHub on
the research date. Plugin descriptions come from their authors. We did not
install or test the plugins.

## 1. There are two herdr generations

| | herdr v1 ("classic") | herdr v2 |
|---|---|---|
| Parts | `herdr` TUI and server | `herdr-core` (`hc`), headless; `herdr-app` desktop UI; iOS and Android apps |
| Version | 0.9.5 (2026-10-14) | core 0.1.23 (2026-12-01); API "preview, protocol generation 1" |
| Repo | `herdrdev/herdr` (~55k stars) | `herdrdev/herdr-core` (~1.2k), `herdrdev/herdr-app` (~4k) |
| Control surface | `herdr` CLI and JSON socket API | `hc` CLI and JSON-RPC API (OpenRPC schema from `hc schema`) |
| Agent state | Screen detection and per-agent integration hooks | Only what the program reports through OSC 7501. Core never guesses. |
| Agent roles | None built in | Templates: a command and opening instructions in one Markdown file |
| Agent hierarchy | Flat. Any pane can address any agent. | Parent/child tree. Children report to their parent. |
| Extension | Plugins (`herdr-plugin.toml`) | App mods, layouts and themes. Core is driven through its API. |

The community catalog (awesome-herdr) now lists only v2 projects. It moved v1
projects to an archive. Our current scaffold (`bin/agent-team`) uses v1.

## 2. Configuration

### v1: `~/.config/herdr/config.toml`

Reload with `herdr server reload-config`. Some startup settings need a restart.
`herdr --default-config` prints every setting.

| Area | Settings |
|---|---|
| Server | `server.headless_cols`, `server.headless_rows` (size when no client is attached), `server.allow_unelevated_clients` |
| Terminal | `terminal.default_shell`, `terminal.shell_mode`, `terminal.new_cwd`, `terminal.kitty_graphics` |
| Session restore | `session.resume_agents_on_restore`, `session.startup_per_agent_delay_ms` |
| Worktrees | `worktrees.directory` |
| Remote | `remote.manage_ssh_config`, saved machines (`herdr machine add`) |
| Keys | about 60 `keys.*` actions, prefix key, indexed jumps, custom command keybindings |
| UI | `ui.*` (sidebar, tab bar, pane borders, mouse, `ui.agent_panel_sort`, window title, confirm close) |
| Sidebar rows | `agents.rows`, `spaces.rows` |
| Look | `theme.*` (built-in, custom, light and dark switching) |
| Alerts | `ui.toast`, `ui.sound`, notifications |
| Other | `update.*`, `experimental.*`, `onboarding` |

Named sessions (`--session NAME`) each get their own server and socket,
for example `~/.config/herdr/sessions/<name>/herdr.sock`.

Agent integrations: `herdr integration install <agent>` for 18 agents
(including claude, codex, opencode, copilot, cursor, gemini-family CLIs). An
integration lets herdr resume the agent's session after a restart. Some also
report state directly.

### v2: herdr-core

| File | Contents |
|---|---|
| `~/.config/herdr-core/config.toml` | `shell`, `restore_screen`, `notes_quiet`, `draft_wait`, `wait_timeout`, `socket` |
| `~/.config/herdr-core/templates/<name>.md` | Agent templates (below) |
| `~/.config/herdr-app/` | App keys (`keys.json`), layouts, mods, themes, `programs.json` (known agent programs) |

A template is one Markdown file. The header is a simple line format (not YAML):

| Field | Meaning |
|---|---|
| `command` | Required. The shell command that starts the agent, including model and options. |
| `description` | Text shown in `hc templates` |
| `ready` | Default: wait for an OSC 7501 status report. `quiet`: wait for output to settle. |
| `submit`, `stop`, `paste_gap_ms` | Key handling overrides |

The body is the agent's opening instructions. `hc run --bg --name review reviewer "task"`
starts the template and appends the task to those instructions.

`HC_SESSION` selects a separate core. State is in `~/.local/state/herdr-core/<session>/`.
The socket is in `$XDG_RUNTIME_DIR/herdr-core/`.

## 3. Control surface

Both generations can do these things, and the orchestrator needs all of them:

- Create and lay out terminals (v1: workspace, tab, pane; v2: terminals with labels, placed by the app).
- Start an agent and wait until it is ready (v1 `agent start`; v2 `hc run <template>`).
- Send work to an agent (v1 `agent prompt --wait`; v2 `hc send --wait`, `--if idle`).
- Wait for state (v1 `agent wait --until blocked`; v2 `hc wait`, `hc wait --children all|any`).
- Read output (v1 `agent read --source recent-unwrapped`; v2 `hc read --lines`).
- Subscribe to events (v1 `events.subscribe`; v2 `hc events`, filtered by `--terminal`, `--children-of` or `--label`).
- Drive agents on other machines over SSH.

Only v1 has:

- Plugins with `[[build]]`, `[[startup]]`, `[[actions]]`, `[[events]]` (hooks that run after an event), `[[panes]]` and `[[link_handlers]]`.
- `agent.view` queries that filter and sort the agent panel.
- Built-in git worktree commands.

Only v2 has:

- Templates.
- The parent/child tree. A parent gets a note when a child blocks, fails or ends. Children end with their parent unless started with `--outlive-parent`.
- Labels on terminals, usable as event filters.
- Shared documents with change events.
- `hc exec` and `hc file` for remote commands and files.

## 4. Enforcement: neither generation restricts agents

- v1: any process running as the same user can use the socket. Plugin event hooks run after the event, so they cannot block it. Plugins are not sandboxed.
- v2: the security doc says core "is not a sandbox or a permission broker for agents". There is "no separate API password or per-client permission check". Sessions "are not security boundaries". A blocked status "is not an access boundary".

So herdr can show and record communication, but it cannot stop an agent
from going around the allowed routes. agent-team must enforce the rules
itself, and herdr becomes its transport.

## 5. Commonly used plugins and tools

From the `herdr-plugin` topic, sorted by stars, and the awesome-herdr catalog.

| Category | Projects |
|---|---|
| Review and feedback to agents | `persiyanov/herdr-reviewr` (1.1k), `plannotator/herdr-annotate` (0.8k), `jhochenbaum/herdr-hunk-diff` |
| Remote and mobile control | `AltanS/collie` (1.7k), `ZingerLittleBee/Heeler` (1.0k), `dcolinmorgan/herdr-remote`, `0cv/herdr-mobile-relay`, `ovis-sh/ovis` (2.4k) |
| Workspace and layout | `yuk1ty/herdr-spreader` (workspace from YAML), `cloudmanic/herdr-plus`, `devashish2203/herdr-worktrunk`, `kryptamine/herdr-auto-title`, `thanhdat77/herdr-navigator` |
| Visibility | `furkankly/zoetrope` (session as a live graph, 1.2k), `hhdebb/herdr-radar`, `aemrebarut/herdr-dagr` (agent swarm as a live DAG with review gates), `levi-qiao/herdr-agent-usage` |
| Task boards | `smarzban/tsk`, `nelsonPires5/herdr-board` |
| Sandboxing (outside herdr) | `madarco/agentbox` (agents in sandboxed VMs), `openclaw/crabbox` |
| Files and editors | `smarzban/herdr-file-viewer`, `alexarthurs/herdr-sidebar`, `ChmaraX/herdr-nvim` |

### Prior art closest to agent-team

| Project | What to learn from it |
|---|---|
| `kunchenguid/firstmate` (9.2k) | The most-used launcher. Starts Claude, Codex, OpenCode and Pi agents in tabs and worktrees through shell skills, with "ship/scout contracts". |
| `aimpact-inc/repo-harness` (435) | Coordinates Claude, Codex and Pi through `hc`, with "typed guard hooks" and PR acceptance checks. Closest to enforced rules. |
| `quangdang46/herdr_cross_session_messaging` | A router daemon with a SQLite store: peer discovery, 1:1 threads, retries, dead-lettering, inbox pulls. A broker model. |
| `alepar/herdr-threads` | Channels, ACK deadlines and priority wakes across agent CLIs. |
| `nicobailon/pi-intercom` (631) | An IPC broker for 1:1 messages and handovers (Pi only). |
| `rarce/herdr-crew`, `WeightForge/herdr-agent-org`, `zanuartri/herdr-rig` | Roles defined in TOML, JSON or Markdown: coordinator, PM, reviewer, worker. |
| `robi42/factory`, `romiluz13/mifal` | Phase pipelines with approval gates and brief/receipt validation. |

These projects show two common patterns. Agents call herdr directly and
follow a skill or prompt (rules by convention). Or a broker sits between
agents (rules a program can check). None of them claims real isolation from
the herdr socket.

## 6. Proposed baseline for agent-team

What we take from herdr:

- Persistent terminals for each persona, viewable and attachable by a person.
- Starting an agent with a provider command, model and opening instructions.
- Sending a message to an agent and waiting for it to settle or block.
- Reading an agent's output.
- Event streams for state changes.
- Optional remote machines over SSH.

What agent-team must build:

- The persona definition: provider, model, tools and base prompt. v2 templates cover command and prompt, but not tools.
- The communication rules and the broker that enforces them. Only the orchestrator talks to herdr.
- Removing each agent's direct herdr access. This depends on how strict enforcement must be (open question).
- A message log for auditing.

## 7. Open questions

1. ~~Build on v1 (`herdr` TUI) or v2 (`hc` plus the desktop app)?~~ Decided 2026-12-09: v2.
2. Does Claude Code emit OSC 7501 status by itself in v2, or does it need a hook? Probably by itself: herdr-core's own smoke tests run real Claude Code agents (its `AGENTS.md`). Confirm with an installed `hc`. v2 shows no status for programs that do not report one.
3. How strict must enforcement be? (Asked earlier. The answer decides between tool-permission blocking and OS-level isolation.)
