# ADR 0039: Protocols between members

- Status: Accepted; amended by [ADR 0040](0040-superpowers-skills-and-test-first.md) (a third core protocol, `red-run-exception`), [ADR 0049](0049-merge-gate-in-core.md) (the merge verdict has a protocol), [ADR 0050](0050-lead-files-and-task-design.md) (a fifth core protocol, `task-design`), [ADR 0065](0065-an-architect-writes-the-design.md) (a sixth core protocol, `design-file`)
- Date: 2026-12-19
- Amends: [ADR 0004](0004-inline-prompts.md) (an include path with `#` names a
  role section, and the include fills in the limits of the section before the
  layers merge), [ADR 0005](0005-inline-prompt-follow-ups.md) (one layer
  reaches each role section of a protocol file at most once),
  [ADR 0007](0007-core-developer-persona.md) (the text of a contract between
  members is in a protocol file, not in the persona file),
  [ADR 0010](0010-team-workflow.md) (the git rules are no longer in
  `git-workflow.md` only),
  [ADR 0018](0018-review-rules-in-core.md) (the home of the tip and the scope
  of a review, of the landing rules of the lead and of the file rules of the
  adversarial reviewer, and the pair test),
  [ADR 0036](0036-round-files-and-start-of-a-task.md) (the home of the rules
  for round files, the reading order and the hand-offs),
  [ADR 0037](0037-task-file-templates.md) (the home of the rule for the rounds
  of an output file)

## Decision

The owner decided these points on 2026-12-19:

- **Each role says its need.** A protocol file says for each role if it needs
  the other side. A reviewer without a lead fails the build. A lead without a
  reviewer still builds, so `reviewer: null` keeps working. The owner saw the
  cost: a team with only a reviewer stops building.
- **The include is the declaration.** A prompt has
  `{{include "protocols/review-round.md#lead"}}`, and the build reads the role
  of the member from it. A project can drop a role only with
  `prompt_mode: replace` or `prompt: null`.
- **The review round and the brief with its report** are protocols of the core.
  The pair test of the review rules goes.
- **The phrase test** reads fragments, protocols and personas. The task cuts
  each copy that can go and gives each other one an allow entry with a reason.
  It reads the prompt of a persona, not its tool lists or other keys.
- **Two copies stay,** each with an allow entry and its reason: "stop a process
  that you did not start" and "a second way to do what the package already
  does".
- **The developer and the adversarial reviewer need a lead.** These are the
  roles `developer` and `adversarial-reviewer` of `brief-report`. The owner saw
  the cost: a team with only a core developer stops building, and such a user
  writes a persona that extends `core:personas/claude`.
- **The name identifies a protocol.** A project can add a role, for example
  `security-reviewer`, which needs `lead`, to a core contract, and the core
  lead meets the need. The owner saw the cost: two unrelated libraries with one
  protocol name share a contract.
- **One member can meet a need by itself,** when it has both roles of a
  contract. The cost: a reviewer can be its own lead, and no build error says
  so.
- **The section Hand-offs and the messages stay in Go code.** They are not
  protocols.
- **A YAML header declares the roles and the needs** of a protocol file. The
  role sections hold only text. A role can need more than one role, and a later
  version can add a key to a role with no new heading syntax. Each declared role
  has a section in some file, each section is declared in its own file, and each
  needed role must be in the team.
- **Needs only add.** The needs of a role are all the needs from all the files.
  A project cannot drop a core need. The cost: a team with only a core reviewer
  still needs a persona of its own.
- **All the libraries of the project count:** the core, each library that
  `project.yaml` lists and the project layer. The cost: a library can make a
  team fail that uses none of its personas, until the team gets the role or the
  project removes the library.
- **A file can hold its own text** for a role that another file has. The cost:
  two texts for one role can differ, and the core personas go on with the core
  text.
- **A need that no file declares as a role has its own error.**
- **A declared role needs a section in any file** of the protocol. A section
  that its own file does not declare is an error. The cost: a file with a
  forgotten section passes when another file has that role.
- **The rule for the commit id and the scope of a review moves** to the section
  `reviewer`. So a persona of a project that reviews includes
  `core:protocols/review-round.md#reviewer`.
- **The file names in `protocols/` are checked,** as for `task-templates/`.
  Each command that resolves a team refuses a name of another form, and does
  not read unused files. The cost: one more error, and a `README.md` in that
  folder is refused.
- **A protocol has limits** in its header, a `limits` map from a name that the
  protocol chooses to a whole number from 1. The text of a section names a
  limit as `{{limit.<name>}}`, so that a later limit, such as one for verdicts,
  needs no new code. The cost: a new kind of variable, and the build refuses a
  limit that the text names and no file sets.
- **The value of a limit is the project's, then the libraries', then the
  core's.** The cost: the order of the libraries matters for limits, and not
  for needs.
- **The review rounds have limits:** 3 rounds for the plan and 3 for the code,
  as the default of the core. When the rounds of a reviewer for the plan or for
  the code reach the limit and a P0 or P1 finding of the task is still open,
  the lead takes the open findings to the user, and goes on only when the user
  allows more. This rule of the core lead is new. It is the one exception to
  the rule of this task that no member gets a new rule.
- **Any open finding stops the next round,** also a finding of another
  reviewer. The cost: a reviewer at its limit needs the word of the user also
  to check the fix of a finding that another reviewer gave.
- **The project rule of this repository gets the limit.**
  `.claude/rules/quality.md`, section 5, says that in a team run the round
  limits of the protocol `review-round` hold, and that at the limit the lead
  takes the open findings to the owner. No open P0 or P1 at the merge stays the
  goal.
- **Only the text of the lead holds the limit.** The lead counts the rounds,
  and `agent-team task check` does not check the limit. The cost: a lead can
  miscount, and nothing stops it.

The design is in the
[configuration generator design, section 7.9](../20-config-generator.md#79-protocols):

- A protocol is `protocols/<name>.md` of a library: a YAML header with the keys
  `roles` and `limits`, at least one of them, then a section `## <role>` for
  each role that the file has text for. The JSON schema `protocol` checks the
  header.
- `{{include "<path>#<role>"}}` gets one section and gives the member that
  role. No key of a persona or a team gives a member a role.
- The files of one name, in all the libraries, are one protocol. The build
  merges the headers of the protocols that a member of the team includes, at the
  first include of each. Each limit that a section names must be set by some
  file, and each limit that a file sets must be named by some section, so that
  a misspelled limit fails.
- `{{limit.<name>}}` works only in the text of a role section of the protocol
  that has the limit.
- Each command that resolves a team lists each `protocols/` folder and refuses
  a wrong name (`ErrProtocolName`), before it reads a member.
- Each command that resolves a team checks that each need is met by some
  member, the same member included. The error names the member, the protocol,
  the role, the needed role and each file that gives the need (`ErrRoleNeed`).
- The effective configuration of a member lists its roles (`protocol_roles`),
  in `explain` and in `manifest.json`. Its sources list the protocol files that
  give a need to its roles or the value of a limit that its sections name.
- The section Hand-offs and the send-message hook stay in Go code, and so does
  `ErrHub`.
- The core has the protocols `brief-report` and `review-round`. The library
  schema number does not change.

## Rejected alternatives

- **A declaration key in the persona** (`protocols: [review-round:lead]`).
  It is a second home of what the include already says, and the two can differ.
  The owner chose the include.
- **The need in the role heading,** `## <role> (needs <role>)`. A heading holds
  one need with ease but not a list, and each new key of a role needs new
  heading syntax. The owner chose the header.
- **One need for the whole protocol** (every role needs every other role). Then
  a team without a reviewer fails, which the owner refused.
- **A need that must be met by another member.** A persona that includes both
  sides of a contract is a choice of the user, and such a rule needs a second
  member for it.
- **The protocol identified by its file** (library and path). Then a project
  cannot add to a side of a core contract without a copy of the whole file and
  a change of each persona that includes it.
- **A section in each file for each role that its header declares.** Then a
  project that adds a need to a core role copies the text of that role.
- **A project file that replaces the needs of a role.** Then a project can drop
  a core need, and the team builds with a role that waits for no member.
- **The member text of `brief-report` in each persona but the lead.** A persona
  of a project that extends `claude` then loses it, with no error.
- **A protocol for the section Hand-offs.** Its text depends on the session
  names and the `messages` setting of the team, and each persona must get it,
  also one that includes nothing.
- **A new library schema number.** An older `agent-team` checks no role, and it
  fails on an include with `#`. No release of agent-team exists.
- **A round limit as text of a persona.** Then a project changes it only with a
  replaced prompt, or with a second rule that contradicts the first.
- **Limits filled in after the layers merge,** as the other variables. Then two
  protocols with one limit name need two values for one variable.
- **Limits in a fragment.** A fragment belongs to no protocol, so the build
  cannot say which limit the text means.
- **A check of the limit by `agent-team task check`.** The owner chose the text
  of the lead alone.

## Rationale

Before this decision, a rule of one member read a file or a word that a rule of
another member made, and nothing checked that both were in the team. Review
rounds found rules that named an item of another member again and again, and
the pair test of [ADR 0018](0018-review-rules-in-core.md) found only the pairs
that someone listed in it. A protocol gives the sides of a contract one home,
and the build checks that the team has each role that a role needs. It does not
check that the texts agree: a change of one section still needs a read of the
others.

The cost: a team with a reviewer, an adversarial reviewer or a developer and
no lead stops building, and a project with its own lead persona must include
the `lead` sections. The hand-off and the messages get no role check. The
phrase test does not find a repeat in a tool list. The two phrases that stay
have two places to change. A protocol that no member includes is not read, so a
mistake in its text or its header shows only when a member takes a role of it.
Only its file name is checked. A limit of the review rounds is a rule that a
lead reads and counts by itself, and nothing checks the count.

## Related

- [Configuration generator design, section 7.9](../20-config-generator.md#79-protocols)
- [Plan of the protocols task](../80-development/plans/2026-12-19-protocols-plan.md)
- [ADR 0014: Messages between members](0014-member-messages.md)
- [ADR 0018: Review rules and orphan checks in the core](0018-review-rules-in-core.md)
- [ADR 0036: Round files and the start of a task in the core](0036-round-files-and-start-of-a-task.md)
- [ADR 0037: Task file templates and the task check command](0037-task-file-templates.md)
