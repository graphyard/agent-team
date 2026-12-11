# ADR 0005: Inline prompt follow-ups

- Status: Accepted
- Date: 2026-12-10
- Amends: [ADR 0004](0004-inline-prompts.md) (the error for a list prompt)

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
- A prompt has no size limit. Each fragment expands once in a build, so
  repeated nested includes do not make the text grow without end.
- The `prompt` of a persona in `manifest.json` is the full rendered text,
  without a trailing newline.

## Rejected alternatives

- Name the fragment of an unknown variable. A search of the fragments when
  the error occurs adds code for one error message. A fill-in of the
  variables in each fragment changes the order of the fill-in.
- Reject an include outside `prompt`, or expand includes in each field. The
  first adds a scan of each field. The second makes the feature larger than
  the design.
- A hard size limit, or a warning above a size. Real prompts are a few KiB,
  and the generator has no channel for warnings.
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
