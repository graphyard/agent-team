# Overview

> **Status:** Partly implemented (S1, S3).
> Built: the configuration generator. Of the personas and workflows, the
> [team workflow](30-team-workflow.md) and the
> [messages between members](35-member-messages.md).
> Not yet: the orchestrator and message broker, the other personas and
> workflows.

## What agent-team is

agent-team runs a team of coding agents under an orchestrator. Each team
member is a **persona**: a fixed provider, model, tool set and base prompt.
Agents talk only in fixed patterns, whatever their provider. The team runs on
herdr v2: one herdr core (`hc`) for each team, with a private config and state
folder.

agent-team is a Go command. The module is `github.com/graphyard/agent-team`.
The license is Apache-2.0.

## The three projects

The work has three projects. Each project is a slice of the
[roadmap](95-roadmap.md).

1. **Configuration generator.** Turns persona and team definitions into the
   exact files and commands that start each agent and the herdr core of the
   team. Each session gets a known, reviewable configuration. The design is in
   [Configuration generator](20-config-generator.md).
2. **Orchestrator and message broker.** Starts the session, starts the
   personas, and closes the second path between members through `hc`. The
   rules of who can send a message to whom are a hook that the
   configuration generator writes and Claude Code enforces
   ([Messages between members](35-member-messages.md)).
3. **Personas and workflows.** The personas, teams and workflows that the
   core library ships, added a step at a time.

## Goals

1. Define personas and teams once, in a provider-neutral format, and use them
   again across projects and sessions.
2. No agent picks up the personal Claude settings or the global herdr setup
   of the user. Agents may read `CLAUDE.md` files
   ([ADR 0001](90-decisions/0001-claude-isolation-for-team-members.md)), but
   Claude Code 2.1.345 does not load the user `CLAUDE.md` for them
   ([ADR 0010](90-decisions/0010-team-workflow.md)).
3. Each session has a record of what each agent got, and where each piece
   came from.
4. The same lock file and inputs give the same output.
5. The core library is general. It serves any project, so the text of one
   project stays in that project. Otherwise each user of agent-team reads
   the rules of another project, and patches them out. See
   [General core](20-config-generator.md#78-general-core),
   [ADR 0019](90-decisions/0019-general-core.md) and
   [ADR 0020](90-decisions/0020-replies-and-general-core.md). The check and
   the rank of this goal are rules of the project layer of this repository.

## Document map

1. [Overview](05-overview.md)
2. [User guide](07-user-guide.md)
3. [Glossary](08-glossary.md)
4. [Research: herdr baseline](10-research/10-herdr-baseline.md)
5. [Configuration generator](20-config-generator.md)
6. [Tool sources](25-tool-sources.md)
7. [Team workflow](30-team-workflow.md)
8. [Messages between members](35-member-messages.md)
9. [Orchestrator and team runs](40-orchestrator.md)
10. [Parallel developers](45-parallel-developers.md)
11. [Development](80-development/README.md)
12. [Decisions](90-decisions/README.md)
13. [Roadmap](95-roadmap.md)
