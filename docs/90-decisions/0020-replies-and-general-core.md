# ADR 0020: Replies by session name, and the General core checks

- Status: Accepted
- Date: 2026-12-15
- Amends: [ADR 0014](0014-member-messages.md) (the reason of the hook for a
  `uds:` address, and the reply by session name)

## Decision

The owner decided on 2026-12-15 that a member replies to another member by
its session name, and that the hook says so.

- The section Hand-offs of each member with recipients says: "Reply to a
  member by its session name, never by the `uds:` address that a message
  shows."
- The send-message hook denies each call whose `to` or `recipient` is a
  string that starts with `uds:`, after leading white space and in any case,
  also when the list of the hook holds that string. The reason is the
  sentence above, then `<session name> can send messages only to <session
  names>`. Each other refusal keeps the reason of
  [ADR 0014](0014-member-messages.md).

## Rejected alternatives

- **Allow a `uds:` address.** The address is a socket path. The hook cannot
  map it to a member, so it cannot tell a member of the team from another
  session of the user.
- **Only the sentence in the prompt.** A member that uses the address anyway
  sees a reason that does not say what is wrong.
- **Only the reason of the hook.** Each run then loses one refused call.

## Rationale

A received message shows its sender as a `uds:` address, and a member that
copies it gets a refusal that does not say why
([facts](../35-member-messages.md#4-facts-from-claude-code)). The member has
its session names in its section Hand-offs, so a sentence there and a clear
reason are enough.

## Related

- [Messages between members](../35-member-messages.md): sections 4, 7 and 8.
- [ADR 0014](0014-member-messages.md): the hook and its reason.
