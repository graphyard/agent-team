# ADR 0008: Provider-neutral base persona

- Status: Accepted; amended by [ADR 0010](0010-team-workflow.md) (the content of `base`, the tool lists of the core personas), [ADR 0017](0017-additive-tool-lists.md) (the tool lists of the core personas), [ADR 0034](0034-claude-code-rules-in-the-claude-persona.md) (the content of the prompt of `claude`), [ADR 0035](0035-auto-mode-and-named-deny-rules.md) (the permission mode and the tool lists of `claude`)
- Date: 2026-12-11
- Amends: [ADR 0007](0007-core-developer-persona.md) (the parent and the
  tool lists of the core personas), [ADR 0002](0002-core-tools.md) (the
  tool rules of capabilities)

## Decision

The owner decided on 2026-12-11 that the core `base` persona is
provider-neutral.

- `base` holds only what each provider uses: the prompt with the base
  text, the operating rules and the code search text, `capabilities`,
  `workdir` and `herdr`.
- A new core persona `claude` extends `base` and holds the parts that are
  Claude's: `provider: claude`, the model, `permission_mode` (its values
  are Claude Code modes), the tool lists (`Read`, `Grep` and `Glob` are
  Claude Code tools), and a prompt line that asks for the
  `plain-english:simple-english` skill.
- `claude` allows `Read`, `Grep`, `Glob` and `Skill` without a prompt, and
  denies `Agent`. With `Skill`, a member loads a skill, such as `/simplify`,
  without a question. Each action of the skill still goes through the
  permission checks.
- `lead`, `developer` and `reviewer` extend `claude`. `developer` adds
  `Skill` to its own allow list, because its lists replace those of
  `claude`.
- Rule 10 of the operating rules asks for plain, simple English and names
  no skill. The `claude` persona names the skill.
- A later provider adds its own persona next to `claude` that extends
  `base`.
- `provider` is required after the merge of all layers, like `model` and
  `permission_mode`. A persona that names no provider is a build error:
  `missing property 'provider'`. agent-team no longer falls back to
  `claude`.
- Tool rules use the names of the provider of the persona, in the layer
  that sets the provider or above it. Claude's names are not a neutral
  vocabulary that a later provider maps. A later provider has its own
  layer, names and known list. This replaces the builder-check call of
  section 7.3 of the design.
- The `tools` rules of a capability also use the names of the provider. Only
  `mcp_servers` and `env` of a capability do not depend on the provider. A
  capability with `tools` and no mapping for the provider stays valid, as
  ADR 0002 says. Claude is the only provider, so the rules of the core
  capabilities, such as `mcp__codegraph__codegraph_explore` of codegraph,
  are Claude rules. A later provider gives its tool rules in its own
  mapping of the capability.

A persona of another library that extends `core:personas/base` is not
complete any more. Without its own `provider`, it fails to build. It must
extend `core:personas/claude`, or set the provider, the model, the
permission mode and its tool lists itself.

## Rejected alternatives

- Keep the Claude keys in `base`. Each later provider then has to undo
  them, and the operating rules name a Claude skill.
- Keep `Read`, `Grep` and `Glob` in `base` as the shared vocabulary of
  section 7.3 of the design. A second provider needs a mapping table that
  does not exist yet.
- Keep `provider` optional with `claude` as the default. A persona that
  extends `base` and sets its own model and permission mode then builds,
  but silently loses the tool lists and the prompt line of `claude`.

## Rationale

agent-team will support more providers than Claude. A neutral `base` lets
each provider share the prompt and the settings of the team runtime, and
keeps each provider's names in one persona.

## Related

- [ADR 0002](0002-core-tools.md): capabilities without a provider mapping,
  and their tool rules.
- [ADR 0007](0007-core-developer-persona.md): the developer persona and the
  prompt fragments.
- [Configuration generator design](../20-config-generator.md), section 7.3.
