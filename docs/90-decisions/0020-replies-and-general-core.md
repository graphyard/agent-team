# ADR 0020: Replies by session name, and the General core checks

- Status: Accepted
- Date: 2026-12-15
- Amends: [ADR 0014](0014-member-messages.md) (the reason of the hook for a
  `uds:` address, and the reply by session name)
- Amends: [ADR 0019](0019-general-core.md) (the check and the rank live in
  the project layer of this repository, and a test also scans the text that
  Go code writes)

## Decision

The owner decided on 2026-12-15 that the General core checks are rules of the
agent-team repository, not of the core library.

- The "General core" check of the design quality standard moves to
  `.agent-team/fragments/general-core-check.md`, and the rank of a
  project-specific statement moves from the review rubric to
  `.agent-team/fragments/general-core-rank.md`. The `developer` and both
  reviewers get the check. Both reviewers get the rank.
- The core fragments hold no text about generality. The core rule stays in
  [General core](../20-config-generator.md#78-general-core), and the test
  `TestCoreLibraryIsGeneral` stays a test of this repository.
- The rule also covers the text that agent-team writes for a member in Go
  code. `TestGeneratedTextIsGeneral` scans the prompt of each member and each
  send-message hook with the deny list of `TestCoreLibraryIsGeneral`.

The owner also decided on 2026-12-15 that a member replies to another member
by its session name, and that the hook says so.

- The section Hand-offs of each member with recipients says: "Reply to a
  member by its session name (the `from-name` of a message), never by the
  `uds:` address in `from`."
- The send-message hook denies each call whose `to` or `recipient` is a
  string that starts with `uds:`, after leading white space and in any case,
  also when the list of the hook holds that string. The reason is the
  sentence above, then `<session name> can send messages only to <session
  names>`. Each other refusal keeps the reason of
  [ADR 0014](0014-member-messages.md).

## Rejected alternatives

- **Keep the check and the rank in the core.** The first run of the General
  core change kept them shipped. Only agent-team changes the core library, so
  each other project reads a rule that it never uses (the owner reversed this
  on 2026-12-15).
- **Add a way for a project to patch a fragment.** The project layer already
  appends text to a persona, so no new feature is needed.
- **Allow a `uds:` address.** The address is a socket path. The hook cannot
  map it to a member, so it cannot tell a member of the team from another
  session of the user.
- **Only the sentence in the prompt.** A member that uses the address anyway
  sees a reason that does not say what is wrong.
- **Only the reason of the hook.** Each run then loses one refused call.

## Rationale

A rule that only one repository uses belongs in that repository, which is what
[General core](../20-config-generator.md#78-general-core) asks of each other
text of one project.

A received message has a `uds:` address in `from`, and the description of
`SendMessage` tells the model to reply to `from`. In the second dogfood run,
a member replied to that address, and the refusal did not say why
([facts](../35-member-messages.md#4-facts-from-claude-code)). The message
has the session name of its sender in `from-name`, and the member has its
session names in its section Hand-offs. So a sentence there and a clear
reason are enough.

## Related

- [Messages between members](../35-member-messages.md): sections 4, 7 and 8.
- [ADR 0014](0014-member-messages.md): the hook and its reason.
- [ADR 0019](0019-general-core.md): the core is general.
- [General core](../20-config-generator.md#78-general-core): the rule and its
  checks.
