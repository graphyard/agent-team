# Roadmap

> **Status:** Partly implemented (S1, S3).
> Built: S1, the configuration generator. Of S3, the
> [team workflow](30-team-workflow.md) and the
> [messages between members](35-member-messages.md).
> Not yet: S2, and the other personas and workflows of S3.

## Slices

agent-team is delivered in slices. Each slice is one of the
[three projects](05-overview.md#the-three-projects). Each slice gets its own
implementation plan in `docs/80-development/plans/`. The plan for a slice is
written when the slice starts, not before. A slice that a team run with an
architect builds has a design file and no plan file.

The slices run in order: S1 → S2 → S3.

| Slice | Scope | Exit criteria |
|---|---|---|
| **S1: Configuration generator** | The build setup, lint and docs checks; the persona, team and library formats; the lock file; the merge rules; the Claude and herdr outputs; the session folder and `manifest.json`; the commands of the [design](20-config-generator.md). The legacy Bash launcher goes away. | `agent-team build` writes a session folder from the core library, an extension library and a project. The same inputs give the same bytes. `make check` passes. |
| **S2: Orchestrator and message broker** | Start the herdr core of a team and its personas from a session folder; the broker that closes the second path between members through `hc`. The members send their hand-offs by [message](35-member-messages.md), not through the broker. | To be planned when the slice starts. |
| **S3: Personas and workflows** | The personas, teams and workflows of the core library, added a step at a time. The first step is the [team workflow](30-team-workflow.md): the lead delegates and does not write code, the members share a work folder, and each task has its own git worktrees. | Each step has its own plan. The team workflow is in ([ADR 0010](90-decisions/0010-team-workflow.md)). The members hand over briefs and reports by [message](35-member-messages.md). |
