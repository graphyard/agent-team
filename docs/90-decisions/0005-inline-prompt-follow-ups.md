# ADR 0005: Inline prompt follow-ups

- Status: Accepted; amended by [ADR 0039](0039-protocols-between-members.md) (one layer reaches each role section of a protocol file at most once)
- Date: 2026-12-10
- Amends: [ADR 0004](0004-inline-prompts.md) (the error for a list prompt,
  repeated includes)

## Decision

The owner decided the open questions of the inline prompts review on
2026-12-10.

- A list prompt in a file of an extension library gives a different error.
  The user who runs the build usually cannot edit that file, so the error
  tells them how to get a fixed file:

  ```text
  <file>: prompt is a list; library <name> uses the old list form. Run update to move it to a newer version, or ask its owner to convert it
  ```

  A list prompt in a file of the project, of the core library, or in the
  session file keeps the error of ADR 0004, with the example include.
- An unknown variable in an included fragment gives the error
  `member <name>: unknown variable {{x}}`. The error does not name the
  fragment. The variables are filled in once, on the merged text.
- `{{include "path"}}` expands only in `prompt`. In another field, the text
  stays as it is, with no error.
- A fragment that one prompt text already includes cannot be included
  again: not by the same text, not through other fragments, and not
  through a symbolic link to the same file. A second include is a build
  error:

  ```text
  <second>: repeated include of <fragment>; <first> includes it first
  ```

  `<first>` and `<second>` are the files that have the two includes. When
  the second include names the fragment by another path, for example a
  symbolic link, `(the same file as <path of the first include>)` follows
  `<fragment>`. The
  rule holds for the prompt text of one layer. Two layers, for example a
  persona and the persona it extends, can include the same fragment.
  Without this rule, a fragment that includes the next fragment twice, over
  many levels, doubles the text at each level, and the build runs out of
  memory.
- A prompt has no size limit. The rule above keeps the text of each layer
  no longer than its own text and the fragments that it includes together.
- The `prompt` of a persona in `manifest.json` is the full rendered text,
  without a trailing newline.

## Rejected alternatives

- Name the fragment of an unknown variable. A search of the fragments when
  the error occurs adds code for one error message. A fill-in of the
  variables in each fragment changes the order of the fill-in.
- Reject an include outside `prompt`, or expand includes in each field. The
  first adds a scan of each field. The second makes the feature larger than
  the design.
- A hard size limit, or a warning above a size, in place of the rule for
  repeated includes. A limit stops the growth only at its value, and needs a
  number to choose. A warning needs a channel that the generator does not
  have.
- A limit on the depth of nested includes. Text can still double at each
  level below the limit.
- One rule for all the layers of a persona. A persona and the persona it
  extends could not include the same fragment. The merged persona is shared
  by each persona that extends it, so the check would need state across
  that cache.
- A hash of the prompt in `manifest.json` in place of the text. The full
  text shows what each member is told, and a diff of two manifests shows
  how a prompt changed.

## Rationale

Each decision keeps the design of ADR 0004 small. The change to the list
error helps the one user who meets it most: a user of an extension library
that the author did not convert yet.

## Related

- [ADR 0004: Inline prompts](0004-inline-prompts.md)
- [Configuration generator: design](../20-config-generator.md), section 8
