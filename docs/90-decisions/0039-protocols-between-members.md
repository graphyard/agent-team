# ADR 0039: Protocols between members

- Status: Proposed
- Date: 2026-12-19
- Amends: [ADR 0004](0004-inline-prompts.md) (an include path with `#` names a
  role section), [ADR 0005](0005-inline-prompt-follow-ups.md) (one layer
  reaches each role section of a protocol at most once),
  [ADR 0018](0018-review-rules-in-core.md) (the home of the tip and the scope
  of a review, and the pair test),
  [ADR 0037](0037-task-file-templates.md) (the home of the rule for the rounds
  of an output file)

The status lines of these ADRs and their rows in the [index](README.md) change
when the owner accepts this ADR.

## Decision

The owner decided these points on 2026-12-19:

- **Each role says its need.** A protocol file says for each role if it needs
  the other side. A reviewer without a lead fails the build. A lead without a
  reviewer still builds, so `reviewer: null` keeps working. The owner saw the
  cost: a team with only a reviewer stops building.
- **The include is the declaration.** A prompt has
  `{{include "protocols/review-round.md#lead"}}`, and the build reads the role
  from it. A project can drop a role only with `prompt_mode: replace`.
- **The review round and the brief with its report** are protocols of the core.
  The pair test of the review rules goes.
- **The phrase test** reads fragments, protocols and personas. The task cuts
  each copy that can go and gives each other one an allow entry with a reason.

The design is in the
[configuration generator design, section 7.9](../20-config-generator.md#79-protocols):

- A protocol is `protocols/<name>.md` of a library, with one section for each
  role: `## <role>`, or `## <role> (needs <role>)` for a role that needs the
  other side.
- `{{include "<path>#<role>"}}` gets one section and gives the member that
  role. No key of a persona or a team declares a role.
- Each command that resolves a team checks that each need is met by some
  member, the same member included. The error names the member, the protocol,
  the role and the missing role (`ErrRoleNeed`).
- A protocol is identified by its name, in each library.
- The effective configuration of a member lists its roles (`protocol_roles`),
  in `explain` and in `manifest.json`.
- The section Hand-offs and the send-message hook stay in Go code, and so does
  `ErrHub`.
- The core has the protocols `brief-report` and `review-round`. The library
  schema number does not change.

## Rejected alternatives

- **A declaration key in the persona** (`protocols: [review-round:lead]`).
  It is a second home of what the include already says, and the two can differ.
  The owner chose the include.
- **The needs in front matter.** It is a second list of the roles, which must
  agree with the section headings.
- **One need for the whole protocol** (every role needs every other role). Then
  a team without a reviewer fails, which the owner refused.
- **A need that must be met by another member.** A persona that includes both
  sides of a contract is a choice of the user, and such a rule needs a second
  member for it.
- **The protocol identified by its file** (library and path). Then a project
  cannot add to a side of a core contract without a copy of the whole file and
  a change of each persona that includes it.
- **The member text of `brief-report` in each persona but the lead.** A persona
  of a project that extends `claude` then loses it, with no error.
- **A protocol for the section Hand-offs.** Its text depends on the session
  names and the `messages` setting of the team, and each persona must get it,
  also one that includes nothing.
- **A new library schema number.** An older `agent-team` fails on an include
  with `#`, because it finds no such file. No release of agent-team exists.

## Rationale

Before this decision, a rule of one member read a file or a word that a rule of
another member made, and nothing checked that both were in the team. Review
rounds found rules that named an item of another member again and again, and
the pair test of [ADR 0018](0018-review-rules-in-core.md) found only the pairs
that someone listed in it. A protocol keeps both sides of a contract in one
file, and the build checks that the team has both. It does not check that the
two texts agree: a change of one section still needs a read of the others.

The cost: a team with a reviewer or a developer and no lead stops building, and
a project with its own lead persona must include the `lead` sections.

## Related

- [Configuration generator design, section 7.9](../20-config-generator.md#79-protocols)
- [Plan of the protocols task](../80-development/plans/2026-12-19-protocols-plan.md)
- [ADR 0014: Messages between members](0014-member-messages.md)
- [ADR 0018: Review rules and orphan checks in the core](0018-review-rules-in-core.md)
- [ADR 0037: Task file templates and the task check command](0037-task-file-templates.md)
