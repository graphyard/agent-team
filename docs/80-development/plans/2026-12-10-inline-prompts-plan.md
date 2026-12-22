# Inline prompts implementation plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A persona `prompt:` is one text. It can include Markdown
fragments inline with `{{include "path"}}`. The list form
(`- include:` / `- text:`) goes away.

**Architecture:** `resolver.apply` expands the includes of each layer's
prompt text when it reads the layer, because only then is the file of the
layer known. Nested includes resolve relative to the fragment. Then `apply`
appends the expanded text to the text of the lower layer. `member` fills in
the variables of the whole persona once, as it does today, so the variables
in fragments are filled in after the includes expand. `prompt()` only
normalizes the final text.

**Tech Stack:** Go 1.27, the standard library only (`regexp`).

**Spec:** the owner approved the short design on 2026-12-10. It is in
`.superpowers/inline-prompts-design-approved.md` in the main checkout
(git-ignored), and Task 2 copies it into ADR 0004. The existing rules
are in `docs/20-config-generator.md` §7.3, §7.5 and §8.

## Global Constraints

- Include syntax: `{{include "path"}}`. Spaces are allowed after `{{`,
  between `include` and the quoted path, and before `}}`. The path is in
  double quotes and holds no `"` and no newline.
- Include paths keep today's rules (doc 20 §8, `library.IncludePath`):
  `./` and `../` are relative to the folder of the file that has the
  include. A bare path is relative to the root of that file's library. A
  qualified path (`core:fragments/x.md`) is relative to the root of the named
  library. Library files may not reach outside their library. A session
  file's root is its own folder.
- Includes expand first. Then the variables are filled in, so a fragment can
  use `{{repo.path}}` and the other variables.
- Nested includes are allowed. A path in a fragment resolves relative to the
  fragment, by the same rules. The library of the fragment is the library of
  the file that included it, or the named library for a qualified path. A
  cycle is a build error that names the chain:
  `include cycle: <a> -> <b> -> <a>`.
- Layers: the text of each layer is appended after the text of the lower
  layer, with one blank line between them. `prompt_mode: replace` drops the
  lower text. Session files work the same way.
- An include becomes the content of the fragment with its trailing newlines
  removed. The final prompt has its trailing newlines removed, then one `\n`
  added. An empty final prompt is `""`, and no system prompt file content is
  written, as today.
- A `prompt:` list in a persona layer, or in a team or session `with:`, is a
  build error with this exact message (`<file>` is the display name of the
  file):

  ```text
  <file>: prompt is a list; write one text, for example:
  prompt: |
    {{include "fragments/base.md"}}
  ```

- A `{{` followed by optional spaces and `include` that is not a valid
  include is a build error:
  `<file>: malformed include <the matched text>; write {{include "path"}}`.
  `<file>` is the file that has the text. For a fragment, use its display
  name, as for a layer file (`lib:path`, or the absolute path outside a
  library).
- The format lands in schema 2. No schema version number changes. No
  release has used the list form.
- Loss accepted by the owner: a layer cannot insert text in the middle of a
  lower prompt.
- Known failure that comes before this branch: `make vuln` fails on
  GO-2026-7038, -7049, -7051 and -7052 in the Go 1.27.4 standard library,
  which go1.27.5 fixes. A task is done when every other target of
  `make check` passes. Do not change `go.mod` in this plan.

## Acceptance criteria

| ID | Criterion | Test |
|---|---|---|
| AC1 | An inline include expands to the fragment's content, in place in the text | `TestExpandIncludes/inline` |
| AC2 | Path rules: `./`, `../`, bare, qualified, outside the library | `TestExpandIncludes/paths` |
| AC3 | Nested includes resolve relative to the fragment | `TestExpandIncludes/nested` |
| AC4 | A cycle is an `*IncludeCycleError` that names the chain | `TestExpandIncludes/cycle` |
| AC5 | A malformed include is an `*IncludeSyntaxError` | `TestExpandIncludes/malformed` |
| AC6 | Variables in fragments are filled in after the expansion | `TestPromptVariablesInFragment` |
| AC7 | Layers append with a blank line; `prompt_mode: replace` drops the lower text | `TestPromptLayers` (changed) |
| AC8 | A list prompt is a `*PromptListError` with the exact message | `TestPromptListRejected` |
| AC9 | The core personas use the new form, and the generated `system-prompt.md` files of the goldens do not change | the session golden tests |
| AC10 | Each fragment, nested ones too, is in the member's sources (manifest, `explain`) | `TestPromptSources` |
| AC11 | ADR 0004, doc 20 and the ADR index record the format | review |

## Review Focus

1. A fragment that ends without a newline, or with several: it must join
   with exactly one blank line to the text after it. Pinned in
   `TestExpandIncludes/newlines`.
2. The same fragment included twice in one prompt, which is not a cycle: it
   must expand twice and appear once in the sources. Pinned in
   `TestExpandIncludes/repeat` and `TestPromptSources`.
3. A variable whose value looks like an include (for example a `repo.path`
   folder with `{{include "x"}}` in its name): it must not expand, because
   the includes expand before the variables are filled in. Pinned in
   `TestPromptVariablesInFragment`.
4. A session file that includes `./notes/x.md`, which in turn has a bare
   include: the bare path resolves relative to the fragment's folder,
   because a session file has no library (`IncludePath` with a nil library).
   Pinned in `TestExpandIncludes/session`.
5. `prompt: ""` and `prompt: null` in a higher layer: `""` adds nothing and
   does not add a blank line, and `null` removes the prompt, as for any key.
   Pinned in `TestPromptLayers`.

---

### Task 1: The include expander

**Files:**

- Modify: `internal/library/library.go` (near `IncludePath`, line 317)
- Create: `internal/resolve/include.go`
- Test: `internal/resolve/include_test.go`, `internal/library/library_test.go`

**Interfaces:**

- Produces:
  - `library.IncludeFile(spec, fileDir string, lib *Library, s *Set) (string, *Library, error)`.
    It returns the same path as `IncludePath`, plus the library that bounds
    the path: the named library for a qualified spec, otherwise `lib`, which
    can be nil. `IncludePath` becomes a wrapper around it that keeps its
    signature.
  - `resolve.ErrIncludeCycle`, and `resolve.IncludeCycleError{Chain []string}`
    with `Error() == "include cycle: " + strings.Join(Chain, " -> ")`.
    `Chain` holds the display names, from the first file of the cycle back to
    it.
  - `resolve.ErrIncludeSyntax`, and `resolve.IncludeSyntaxError{File, Text string}`
    with
    `Error() == File + ": malformed include " + Text + "; write {{include \"path\"}}"`.
  - `func (r *resolver) expand(text, dir string, lib *library.Library, chain []string) (string, []Source, error)`.
    It replaces each include in `text` with the expanded content of the
    fragment. `dir` is the folder of the file that holds `text`, and `chain`
    holds the absolute paths of the files that are being expanded. It returns
    each fragment it read, in reading order, with repeats removed. Read each
    fragment with `r.readSource`.

- [ ] **Step 1: Write the failing tests.** Write `TestIncludeFile` in
  `internal/library/library_test.go`. It asserts the returned library for a
  bare spec (the given lib), a qualified spec (`core:...` gives the core
  library) and `./` with a nil lib (nil). Write `TestExpandIncludes` as
  parallel subtests over a temp library made with the helpers of
  `helpers_test.go`:
  - `inline`: `"A\n{{include \"fragments/x.md\"}}\nB"`, with `x.md` =
    `"X\n"`, gives `"A\nX\nB"`.
  - `paths`: `./`, `../` (inside the library), bare, `core:` qualified, and
    `../../outside.md` gives a `*library.OutsideError`.
  - `nested`: `a.md` has `{{include "./sub/b.md"}}`, and `sub/b.md` has
    `{{include "./c.md"}}`, which resolves to `sub/c.md`.
  - `cycle`: `a.md` includes `b.md`, and `b.md` includes `a.md`.
    `errors.Is(err, ErrIncludeCycle)`, and `Chain` equals the display names
    `[lib:fragments/a.md lib:fragments/b.md lib:fragments/a.md]`.
  - `malformed`: `{{include x}}`, `{{include "a.md"`, `{{ include 'a.md' }}`
    each give an `*IncludeSyntaxError` whose `Text` is the matched text.
    `{{includes}}` and `{{ .Include }}` are not includes and stay as they are.
  - `newlines`: fragments that end with `""`, `"\n"` and `"\n\n\n"` all give
    the same expanded text.
  - `repeat`: the same fragment twice expands twice, and the returned
    sources hold it once.
  - `session`: with a nil lib, `./notes/x.md`, where `x.md` includes
    `y.md`, resolves `y.md` in `notes/`.

- [ ] **Step 2: Run the tests to make sure they fail.**
  Run: `go test ./internal/library ./internal/resolve -run 'TestIncludeFile|TestExpandIncludes'`
  Expected: build failure, because `IncludeFile` and `expand` are undefined.

- [ ] **Step 3: Implement `IncludeFile`, the two error types and `expand`.**
  Use one regexp to find candidates, `\{\{\s*include\b[^}]*\}?\}?`, and a
  strict one for the valid form, `^\{\{\s*include\s+"([^"\n]+)"\s*\}\}$`.
  A candidate that fails the strict match is an `*IncludeSyntaxError`. For
  each valid include, resolve the path with `library.IncludeFile(spec, dir, lib, r.env.Libs)`.
  An absolute path already in `chain` is an `*IncludeCycleError`. Otherwise
  read the fragment, expand it recursively with the fragment's folder, the
  returned library and the longer chain, then remove the trailing newlines.
  Follow `.claude/rules/api-consistency.md` for the doc comments, nil
  behavior and `Unwrap`.

- [ ] **Step 4: Run the tests to make sure they pass.**
  Run: `go test -race ./internal/library ./internal/resolve`
  Expected: PASS.

- [ ] **Step 5: Run `/simplify`, then `make check` (vuln excepted, see
  Global Constraints), then commit.**

  ```bash
  git add internal/library internal/resolve
  git commit -m "Expand inline includes in prompt text"
  ```

### Task 2: The prompt is one text

**Files:**

- Modify: `internal/resolve/persona.go` (`apply`, `keyPrompt` comment),
  `internal/resolve/team.go` (`prompt`, `member`),
  `internal/resolve/env.go` (`read`)
- Modify: `internal/schema/schemas/persona-layer.json`,
  `internal/schema/schemas/persona.json`
- Modify: `library/personas/base.yaml`, `lead.yaml`, `reviewer.yaml`
- Modify: the test fixtures and tests that use the list form:
  `internal/resolve/*_test.go`, `internal/resolve/testdata/ext/personas/tester.yaml`,
  `internal/session/session_test.go`, `internal/session/testdata/ext/personas/tester.yaml`,
  `internal/schema/schema_test.go`, the golden `manifest.json` files
- Create: `docs/90-decisions/0004-inline-prompts.md`
- Modify: `docs/20-config-generator.md`, `docs/90-decisions/README.md`

**Interfaces:**

- Consumes: `expand`, `IncludeCycleError`, `IncludeSyntaxError` (Task 1).
- Produces: `resolve.ErrPromptList`, and `resolve.PromptListError{File string}`
  whose `Error()` is the exact message in Global Constraints. The merged
  persona's `prompt` is a string: the expanded text of all layers, with the
  variables filled in. `Member.Prompt` keeps its meaning.

- [ ] **Step 1: Write the failing tests.**
  - `TestPromptListRejected`: a project persona patch with
    `prompt: [{text: X}]`, and a session `with: {prompt: [{text: X}]}`.
    `errors.Is(err, ErrPromptList)`, and `err.Error()` equals the exact
    message for each file.
  - `TestPromptLayers` (rewrite the existing table in
    `internal/resolve/persona_test.go:125-150` to text): patch `PATCH`, with
    `WITH`, session `SESSION` give `"<base>\n\nPATCH\n\nWITH\n\nSESSION\n"`
    in that order. `prompt_mode: replace` with `ONLY` gives `"ONLY\n"`.
    `prompt_mode: replace` with `prompt: ""` gives `""`. A higher
    `prompt: ""` without replace leaves the lower text unchanged.
    `prompt: null` removes the prompt.
  - `TestPromptVariablesInFragment`: a fragment with `{{repo.path}}` is
    filled in. A project root folder whose name holds `{{include "x.md"}}`
    stays literal in the prompt.
  - `TestPromptSources`: a persona whose prompt includes `a.md`, which
    includes `b.md`, has both in `Member.Sources`, each once, also when
    `a.md` is included twice.
  - Change the other tests and fixtures that use the list form to the text
    form, with the same expected prompts.

- [ ] **Step 2: Run the tests to make sure they fail.**
  Run: `go test ./internal/resolve ./internal/session ./internal/schema`
  Expected: FAIL. The schema rejects string prompts, and no
  `ErrPromptList` exists.

- [ ] **Step 3: Implement.**
  - Schema: in `persona-layer.json`, `prompt` is `{"type": ["string", "null"]}`.
    In `persona.json`, it is `{"type": "string"}`. Remove `$defs.promptItem`.
  - `read`: before `schema.Validate`, return a `*PromptListError` when the
    `prompt` of a persona layer is a list, or when the
    `members.<name>.with.prompt` of a team layer or session file is a list.
  - `apply`: when the layer has a string `prompt`, expand it with
    `r.expand(text, filepath.Dir(f.abs), f.lib, []string{f.abs})`, and
    wrap each error with the display name of `f`. Then join it to the lower
    text, unless `prompt_mode: replace` applies: trim the trailing newlines
    of both texts, and put `"\n\n"` between them if both are non-empty.
    `apply` also returns the fragment sources. `persona` appends them to
    `p.sources`, and `member` appends them to `m.Sources`. Stop passing
    `keyPrompt` as an append key to `merge.Merge`. Keep `merge.Merge` as it
    is.
  - `prompt()`: take the string from `m.Persona[keyPrompt]`, trim the
    trailing newlines, and add `"\n"` when it is not empty. It reads no
    files.
  - Core personas: `base.yaml` gets
    `prompt: |\n  {{include "fragments/base.md"}}`, and `lead.yaml` and
    `reviewer.yaml` get theirs. The output stays the same: the golden
    `system-prompt.md` files must not change. The golden `manifest.json`
    files change, because the persona's `prompt` is now the rendered text.
    Regenerate them with the update flag of the session golden test, and
    check that the diff changes only the `prompt` values.
- [ ] **Step 4: Write the records in the same commit.**
  - `docs/90-decisions/0004-inline-prompts.md` follows the ADR template of
    `.claude/rules/docs.md`, without an `Amends:` line. No earlier ADR
    covers prompts. The decision is the Global Constraints above, from
    "Include syntax" to "Loss accepted". It also says that the manifest
    shows the persona's `prompt` as the rendered text, because the includes
    are expanded in the merged persona. Rejected alternative: a list with a
    YAML `!include` tag and plain strings (option 1). It keeps the include
    points in YAML, but it cannot put an include in the middle of a
    sentence, and it needs a custom YAML tag. The owner picked option 2.
    Related: doc 20 §7.3, §7.5 and §8.
  - `docs/90-decisions/README.md`: add the row for 0004.
  - `docs/20-config-generator.md`:
    - §2: the row "Sources are YAML plus Markdown fragments, with includes
      and layering" gets "; prompt format in [ADR 0004](../../90-decisions/0004-inline-prompts.md)"
      in its text.
    - §5 Fragment: "included by path" becomes "included in a prompt with
      `{{include "path"}}`".
    - §7.3 and §7.5: change the examples to the text form.
    - §8: replace the `prompt` exception in "Lists replace" with the layer
      rule. Change the `include:` path rule to the `{{include "path"}}` form,
      and add the rules for nested includes, cycles and the list error.
    - §9.4: the persona's `prompt` in the manifest is the rendered text.
    - Status line: keep "Partly implemented (S1)". The new format is built.

- [ ] **Step 5: Run the tests to make sure they pass.**
  Run: `go test -race ./...`
  Expected: PASS, and `git diff --stat -- '*system-prompt.md'` is empty.

- [ ] **Step 6: Run `/simplify`, then `make check` (vuln excepted), then
  commit.**

  ```bash
  git add -A internal library docs
  git commit -m "Write persona prompts as one text with inline includes"
  ```
