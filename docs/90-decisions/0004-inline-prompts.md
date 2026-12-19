# ADR 0004: Inline prompts

- Status: Accepted; amended by [ADR 0005](0005-inline-prompt-follow-ups.md) (the error for a list prompt, repeated includes), [ADR 0014](0014-member-messages.md) (the empty final prompt: each prompt ends with the generated section Hand-offs), [ADR 0039](0039-protocols-between-members.md) (an include path with `#` names a role section, and the include fills in the limits of the section before the layers merge)
- Date: 2026-12-10

## Decision

A persona `prompt:` is one text. The text can include Markdown fragments
inline with `{{include "path"}}`. The list form (`- include:` and `- text:`)
goes away. The owner approved this design on 2026-12-10.

- Include syntax: `{{include "path"}}`. Spaces are allowed after `{{`,
  between `include` and the quoted path, and before `}}`. The path is in
  double quotes and holds no `"` and no newline.
- Include paths keep the rules of [section 8 of the design](../20-config-generator.md#8-merge-rules).
  A path that starts with `./` or `../` is relative to the folder of the
  file that has the include. A bare path is relative to the root of the
  library of that file. A qualified path (`core:fragments/x.md`) is relative
  to the root of the named library. A library file cannot reach outside its
  library. The root of a session file is its own folder.
- Includes expand first. Then the variables are filled in, so a fragment can
  use `{{repo.path}}` and the other variables. A variable value that looks
  like an include stays as it is.
- Nested includes are allowed. A path in a fragment resolves relative to the
  fragment, by the same rules. The library of the fragment is the library of
  the file that included it, or the named library for a qualified path. A
  cycle is a build error that names the chain:
  `include cycle: <a> -> <b> -> <a>`.
- Layers: the text of each layer goes after the text of the lower layer,
  with one empty line between them. `prompt_mode: replace` drops the lower
  text. Session files work the same way. `prompt: ""` adds nothing, and
  `prompt: null` removes the prompt.
- An include becomes the content of the fragment with its trailing newlines
  removed. The final prompt has its trailing newlines removed, then one
  newline added. An empty final prompt is `""`, and no system prompt file
  content is written.
- A `prompt:` list in a persona layer, or in a team or session `with:`, is a
  build error:

  ```text
  <file>: prompt is a list; write one text, for example:
  prompt: |
    {{include "fragments/base.md"}}
  ```

- Text that starts with `{{`, optional spaces and `include`, and is not a
  valid include, is a build error:
  `<file>: malformed include <the matched text>; write {{include "path"}}`.
  `<file>` is the file that has the text. For a fragment it is the display
  name, as for a layer file.
- The format lands in schema 2. No schema version number changes. No release
  used the list form.
- Loss accepted by the owner: a layer cannot insert text in the middle of a
  lower prompt.
- The includes are expanded in the merged persona. So the `prompt` of a
  persona in `manifest.json` is the rendered text, not the list of include
  paths. Each fragment, nested ones too, is still in the sources of the
  member.

## Rejected alternatives

- A list with a YAML `!include` tag and plain strings. It keeps the include
  points in YAML. But it cannot put an include in the middle of a sentence,
  and it needs a custom YAML tag. The owner chose inline includes.

## Rationale

A prompt is prose. One text lets the author write the include where the
fragment belongs, also inside a sentence, and needs no tag that the YAML
tools do not know. Expanding the includes before the variables lets a
fragment use each variable, and keeps a variable value from acting as an
include.

## Related

- [Configuration generator: design](../20-config-generator.md), sections 7.3,
  7.5 and 8
