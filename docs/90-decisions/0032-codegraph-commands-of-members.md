# ADR 0032: The codegraph of the commands of members

- Status: Accepted
- Date: 2026-12-16
- Amends: [ADR 0003](0003-tool-sources.md) (which codegraph the members run,
  and its variables)

## Decision

The owner decided these points on 2026-12-16. The design is in
[core tools](../20-config-generator.md#77-core-tools).

- The `env` of the codegraph core tool sets `CODEGRAPH_TELEMETRY: "0"`. The
  MCP server keeps `--no-telemetry`.
- The MCP server of a member runs the codegraph of the locked release from
  the cache. A command that a member runs itself, such as `codegraph sync`,
  runs the `codegraph` on the `PATH`.
- The build fails for a member that has the codegraph core tool and a project
  capability that sets `CODEGRAPH_TELEMETRY` to another value, by the
  [rule for two capabilities](../20-config-generator.md#76-capability).

## Rejected alternatives

- Keep only `--no-telemetry` on the server. The flag does not reach the
  commands that a member runs, so these follow the saved choice of the user.
- Change now which binary the commands run. The owner put this in the
  [backlog](../80-development/40-backlog.md).

## Rationale

The env variable reaches each codegraph that a member starts, and codegraph
reads it before the saved choice of the user. In codegraph 1.6.7, `sync`
records a usage event unless usage data is off.

## Related

- [ADR 0002: Core tools](0002-core-tools.md)
- [ADR 0003: Tool sources](0003-tool-sources.md)
