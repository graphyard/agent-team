# Roadmap

> **Status:** Partly implemented (S1).
> Built: S1, the configuration generator.
> Not yet: S2 and S3.

## Slices

agent-team is delivered in slices. Each slice is one of the
[three projects](05-overview.md#the-three-projects). Each slice gets its own
implementation plan in `docs/80-development/plans/`. The plan for a slice is
written when the slice starts, not before.

The slices run in order: S1 → S2 → S3.

| Slice | Scope | Exit criteria |
|---|---|---|
| **S1: Configuration generator** | The build setup, lint and docs checks; the persona, team and library formats; the lock file; the merge rules; the Claude and herdr outputs; the session folder and `manifest.json`; the commands of the [design](20-config-generator.md). The legacy Bash launcher goes away. | `agent-team build` writes a session folder from the core library, an extension library and a project. The same inputs give the same bytes. `make check` passes. |
| **S2: Orchestrator and message broker** | Start the herdr core of a team and its personas from a session folder; the broker that enforces the communication rules. | To be planned when the slice starts. |
| **S3: Personas and workflows** | The personas, teams and workflows of the core library, added a step at a time. | To be planned when the slice starts. |
