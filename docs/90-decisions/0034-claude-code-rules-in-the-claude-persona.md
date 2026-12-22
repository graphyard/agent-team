# ADR 0034: The Claude Code rules in the core persona claude

- Status: Accepted; amended by [ADR 0035](0035-auto-mode-and-named-deny-rules.md) (the Claude Code behavior text and the file writes text of the prompt of `claude`)
- Date: 2026-12-16
- Amends: [ADR 0008](0008-provider-neutral-base-persona.md) (the content of
  the prompt of `claude`), [ADR 0010](0010-team-workflow.md) (the git rules
  are in `git-workflow.md` only)

## Decision

The owner decided on 2026-12-16 to run the second backport group as two
tasks. The first task is this decision: it moves the text that is true only
for Claude Code into the prompt of the core persona `claude`. The second task
makes the auto permission mode the default of `claude`, with deny rules for
the boundaries of a member, and has a decision record of its own.

The prompt of `claude` holds, after the line about the `simple-english`
skill:

- **Claude Code behavior.** A plain `cd` to a folder outside the working
  folders resets the shell to the start folder, and a plain `cd` to a folder
  inside them moves the shell. The read-only git commands run without a
  question only in their plain form, in the current folder. These words
  replace "only in this form", because the words that "this form" points at
  stay in the git workflow (owner decision). Git with `-C`, and a command
  that joins `cd` and git with `&&`, ask the user. The git workflow keeps the
  rules that follow from these facts. Its sentence that
  each git command of the lead in another repository asks the user is
  dropped, because the `-C` sentence covers that case (owner decision).
- **File writes** (lesson `I-77` of this repository). A member writes a file
  with the `Write` or `Edit` tool, not with a heredoc or `sed -i` in a Bash
  command. A change in many places runs from a script that the member wrote
  with `Write`. The text is in the persona itself, with no new fragment. It
  is a prompt rule only: this decision adds no guard. The text was cleaned
  when it moved: it states the scratch copy rule once, and it names the
  output file of each member, not only a report (owner decision).

`base` no longer holds these sentences. This ends an exception to
[ADR 0008](0008-provider-neutral-base-persona.md): `base` holds only what
each provider uses, but its git workflow fragment stated how Claude Code
behaves. Two Claude Code texts stay in the fragment (owner decision): the
rule that a `cd` is a tool call of its own, not in a batch of parallel tool
calls, and `/simplify` as an example of a command that acts on the current
folder.

The project layer of this repository removes its copy of the file writes
rule.

## Rejected alternatives

- A core fragment for the file writes rule: it names Claude Code tools and
  only `claude` needs it.
- A core fragment for the Claude Code behavior that `base` includes: each
  provider would get the text.
- Keep the sentences in the git workflow: a persona of another provider
  extends `base` and would get statements that can be false for it.

## Rationale

A statement about one tool belongs in the persona of its provider. Each core
persona that a member uses extends `claude`, so each member still gets each
sentence once.

## Related

- [ADR 0008: Provider-neutral base persona](0008-provider-neutral-base-persona.md)
- [ADR 0013: The lead runs plain git](0013-lead-runs-plain-git.md)
- [ADR 0033: Operating and git rules in the core](0033-operating-and-git-rules-in-core.md)
- [Team workflow](../30-team-workflow.md#7-personas)
- [Orchestrator design, delivery order](../40-orchestrator.md#7-delivery-order)
