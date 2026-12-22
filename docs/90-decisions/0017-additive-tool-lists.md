# ADR 0017: Add and remove entries of a persona tool list

- Status: Accepted; amended by [ADR 0035](0035-auto-mode-and-named-deny-rules.md) (the deny lists of the core `lead` and `reviewer`)
- Date: 2026-12-14
- Amends: [ADR 0008](0008-provider-neutral-base-persona.md) (the tool lists
  of the core personas), [ADR 0010](0010-team-workflow.md) (the deny lists
  of the core `lead` and `reviewer`)

## Decision

The owner decided these points on 2026-12-14.

- In a persona layer, `tools.allow` and `tools.deny` can each be a map
  `{add: [...], remove: [...]}`. A plain list replaces the list of the
  lower layers.
- A `remove` entry that the merged lower layers do not have fails the
  build. The error names the file, the list (`tools.allow` or
  `tools.deny`) and the entry.
- The core `lead` and `reviewer` get the four deny rules of `claude` that
  their own lists did not hold: `Edit(**/.git)`, `Edit(**/.git/**)`,
  `Edit(~/.gitconfig)` and `Edit(~/.config/git/**)`. No other effective
  tool rule of a core member changes.
- The form is only for `tools.allow` and `tools.deny`. `add_dirs` and the
  other lists are replaced as a whole.

The core `developer`, `lead` and `reviewer`, and the project personas of
this repository, use the map form. So each rule of `claude` is written only
in `claude`.

These rules apply to the map. The owner accepted them on 2026-12-14.

- The result is the list of the lower layers without each `remove` entry,
  followed by each `add` entry that this list does not have, in the order
  of `add`. The entries of the lower list keep their order. A `remove`
  takes each copy of its entry.
- Entries match by their exact text, before the `{{...}}` variables are
  filled in.
- The same entry in `add` and `remove` of one layer fails the build.
- Without a lower list, `add` gives the list, and a `remove` entry fails
  the build.
- `{}`, an empty or null `add` and an empty or null `remove` change
  nothing. `null` in place of the map removes the list.
- An unknown key in the map, an entry that is not a string, or a value
  that is not a list or a map fails the schema check, which names the file.
- Each layer that sets persona tools can use the map: the `extends` chain,
  project patches to personas, the member `with:` changes, project patches
  to teams and the session file.
- The tool rules of the capabilities merge after the persona layers, as a
  union. A persona `remove` does not remove a rule of a capability.
- The merged persona holds plain lists.

## Rejected alternatives

- **Keep the copies and compare them in a test.** The test sees only the
  personas of one repository. A persona of another library still misses a
  rule that `claude` adds later.
- **A list that adds to the lower list by default.** Each plain list that
  exists today then changes its meaning without a change of its file.
- **A `remove` of an entry that is not there does nothing.** A spelling
  error then leaves the rule in force, with no message.
- **A `remove` in a library file is not an error when the entry is not
  there.** A patch of a lower layer then never stops the build, but a
  spelling error in a library file gives no message.

## Rationale

A rule of `claude`, such as `Bash(git * --output*)`, then has one home. A
deny rule that `claude` gains later reaches each persona that changes its
lists with the map form. The cost: if a lower layer drops or renames an
entry, each layer that removes it fails to build until the entry is back or
the `remove` is gone. The layer that fails can be a library file that the
user cannot change. Then the user must change the lower layer
([section 8 of the design](../20-config-generator.md#8-merge-rules) gives
the case of the core `developer`). The owner accepted this cost on
2026-12-15 and kept the error.

The merged persona lists the lower entries before the added entries, so the
order in `manifest.json` follows the layers. The rules that Claude gets are
sorted, so their order does not depend on it.

## Related

- [ADR 0002](0002-core-tools.md): the tool rules of capabilities.
- [ADR 0008](0008-provider-neutral-base-persona.md) and
  [ADR 0010](0010-team-workflow.md): the tool lists of the core personas.
- [Configuration generator design](../20-config-generator.md), sections
  7.3 and 8.
- [Team workflow](../30-team-workflow.md), section 7.
