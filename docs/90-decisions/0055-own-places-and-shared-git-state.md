# ADR 0055: A member removes files only in its own places

- Status: Accepted
- Date: 2026-12-25
- Amends: [ADR 0044](0044-guard-hook-and-member-boundary.md) (the session
  environment), [ADR 0053](0053-start-and-stop.md) (the help of the commands that
  control the team)

## Decision

The guard gets new rules for these cases. The
[generator design](../20-config-generator.md#the-guard-and-the-member-boundary)
is the one home of their behavior and limits.

- **The session environment.** A command that prints each variable of the session
  into a file is refused. A dump that is only shown passes. A filter after a dump
  counts as a dump.
- `agent-team start --help` passes, and so does the help of `stop`, `hc` and
  `status`.

## Rejected alternatives

- **A list of the filters that make a dump harmless.** The list has no end, and no
  past call used such a filter.

## Rationale

A session environment went into a probe file on 2026-12-20, and the user had to
replace the secrets in it.

The tests make their forms from the help of the programs, run them in throwaway
folders, and compare what they did with the decision.

The guard still catches slips and is no security boundary.

## Related

- [Generator design](../20-config-generator.md#the-guard-and-the-member-boundary)
- [Plan of this change](../80-development/plans/2026-12-25-guard-rules-plan.md):
  each design choice with its reason
