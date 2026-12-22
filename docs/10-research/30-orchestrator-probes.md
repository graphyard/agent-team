# Probes P1, P11 and P4a for the orchestrator

Probe date: 2026-12-15. hc 0.1.23, Claude Code 2.1.346, Linux. These
probes settle the questions that block the plan of step S2a1 of the
[orchestrator design](../40-orchestrator.md). The questions are in section
5 of the [facts note](20-orchestrator-facts.md). Each probe ran in cores
with `at-test-*` names and scratch XDG folders. The Claude Code members
ran with a throwaway `CLAUDE_CONFIG_DIR` and `HOME`, so the trust list of
the user did not change.

## P1: `hc` from a terminal of another core

Setup: core `at-test-p11` (B) with one terminal `b-member`. Core
`at-test-p1a` (A) ran a script as its terminal `t1`.

- Inside the terminal of core A, the environment held `HC_SCOPE`,
  `HC_SESSION=at-test-p1a`, `HC_TERMINAL_ID=t1` and
  `HC_TERMINAL_SOCKET=/run/user/1000/herdr-core/at-test-p1a.sock`.
- With each `HC_*` variable removed, and `HC_SESSION`, `XDG_CONFIG_HOME`
  and `XDG_STATE_HOME` of core B set, `hc ls` exited 0 and listed only
  `b-member` of core B.
- With the `HC_*` variables of core A kept, and only `HC_SESSION` and the
  XDG folders of core B set, `hc ls` also exited 0 and listed only
  `b-member`. There was no "run --fresh" error.

Result: yes. `HC_SESSION` selects the core, also when the variables of
another core are present. Not probed: a command that uses the caller ID.
The kept `HC_TERMINAL_ID=t1` of core A names the terminal `t1` of core B
too, so a `run` with a parent, or a `wait --children`, can attach to the
wrong terminal. A command of `agent-team` that calls `hc` removes the
`HC_*` variables of the caller before it sets the team core.

## P11: the config folder of a running core

`hc server status --json` of core B printed these keys: `core` (`id`,
`name`), `finished`, `holder`, `holders`, `installed_by`,
`keeps_running_after_logout`, `live`, `logout_linger_user`, `pid`,
`uptime_ms` and `version`. No key names the config or state folder.

The environment of the core process, `/proc/<pid>/environ` with the `pid`
from the status, held `HC_SESSION`, `XDG_CONFIG_HOME` and `XDG_STATE_HOME`
of the start. The process was `herdr-core serve`.

Result: no, the status does not name the config folder. On Linux, the
environment of the core process names it. A check on macOS needs another
source; this probe did not run there.

## P4a: the status of a member that waits on the trust prompt

Setup: three Claude Code members in core B, started with `hc run --bg`
and no task, in scratch folders below `~/.cache`.

| Member | Folder | Launch | `hc get` status | Screen |
|---|---|---|---|---|
| `m-untrusted` | not trusted | `claude` | `blocked`, kind `permission`, msg `trust this folder`, from the first sample at 3 seconds | "Accessing workspace:", then the folder path on its own line, then "Is this a project you created or one you trust?", with "No, exit" selected |
| `m-trusted` | trusted in the throwaway config | `claude` | `null` for 18 seconds | "New MCP server found in this project: codegraph", from `~/.mcp.json` of the user |
| `m-trusted2` | trusted in the throwaway config | `claude --strict-mcp-config` | `idle` from the first sample at 2 seconds | the prompt, with "auto mode on" |

Results:

- A member that waits on the trust prompt reports `blocked` with kind
  `permission` and the message `trust this folder`. The screen names the
  folder on the line after "Accessing workspace:".
- A trusted member with no task reports `idle` within 2 seconds.
- Not every dialog reports a status. The dialog for a new MCP server left
  the status `null`. The members of a team start with
  `--strict-mcp-config`, so this dialog does not reach them, but a check
  for a blocked member must also treat a `null` status after a few seconds
  as "look at the screen".
- The probe did not catch the first second after the start, so it does not
  show whether herdr reports `blocked` before Claude Code reports its
  first status.
