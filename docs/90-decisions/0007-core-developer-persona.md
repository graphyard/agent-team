# ADR 0007: Core developer persona and prompt fragments

- Status: Accepted; amended by [ADR 0008](0008-provider-neutral-base-persona.md) (the parent and the tool lists of the core personas), [ADR 0010](0010-team-workflow.md) (the git step of the coding workflow, the tool lists of the core personas), [ADR 0018](0018-review-rules-in-core.md) (the prompt of the core `developer` also includes the design quality standard), [ADR 0037](0037-task-file-templates.md) (the prompt of the core `developer` also includes the definition of done, and the coding workflow has a red run rule and an order of the checks), [ADR 0039](0039-protocols-between-members.md) (the text of a contract between members is in a protocol file, not in the persona file), [ADR 0040](0040-superpowers-skills-and-test-first.md) (the core `developer` works with the `test-driven-development` skill)
- Date: 2026-12-11

## Decision

The owner decided these changes to the core library on 2026-12-11.

- The core library has a `developer` persona, and the default team has a
  `developer` member next to `lead` and `reviewer`. The lead splits and
  assigns the work, the developer writes the code, and the reviewer
  reviews it.
- `developer` extends `base`. It allows `Read`, `Grep`, `Glob`, `Edit` and
  `Write` without a prompt, and it denies no tool. So `Agent`, which
  `/simplify` needs to start its review subagents, is not refused. It is
  not in the allow list either, so with `permission_mode: manual` each
  subagent start asks the user, as each `Bash` command does. `lead` and `reviewer` keep
  the lists of `base`, which deny `Agent`.
- The prompt of `developer` includes `fragments/claude-coding.md`, the
  generic coding workflow for Claude, based on the workflow of this
  repository, with `/simplify` after each change. The rules of the repository being worked on come first.
- `base` includes `fragments/operating-rules.md` and then
  `fragments/codegraph.md`, so each member gets the operating rules and the
  code search guidance.
- The core personas write their own prompt text in the persona file. Only
  text that more than one persona uses, or long text, is a fragment.

## Rejected alternatives

- The lead writes the code too. The lead then checks its own work, and the
  split of the work between members gets lost.
- Only a fragment, with no core persona that uses it. Each project would
  then write the same developer persona.
- Keep `Agent` denied and tell the developer to do the review of
  `/simplify` alone. It is cheaper, but it is not the real skill.
- Allow `Bash` without a prompt. Tests and git run faster, but each shell
  command runs without the eyes of the user.
- Put the code search text in the codegraph capability. A capability
  cannot add prompt text. The cost of the choice: a persona that turns the
  core tool off with `core_tools: {codegraph: false}` still gets the text.

## Rationale

The workflow of this repository (a failing test first, `/simplify` after
each change, the checks, the docs in the same commit) gives better code. A
member that writes code gets it in its prompt, so each project gets it
without its own copy.

## Related

- [ADR 0002](0002-core-tools.md): the core tools, which include codegraph.
- [ADR 0004](0004-inline-prompts.md): the prompt syntax and the includes.
- [Configuration generator design](../20-config-generator.md), section 7.3.
