# Plugin sources

This page records the third-party plugins that the core library embeds. Each
plugin is a copy of an upstream repository at a fixed commit. A test checks
that the file list of each plugin below is the list of its embedded files.

To update a plugin, copy the new version with the same changes, update its
entry, and release agent-team.

## plain-english

| Field | Value |
|---|---|
| Repository | `github.com/b1rdmania/claude-plain-english-skill` |
| Version | 0.6.1 (tag `v0.6.1`) |
| Commit | `1e1501e0e4da21d63b6611e2f258cf28c356a86c` |
| Licence | MIT, in `LICENSE`. `THIRD_PARTY_NOTICES.md` gives the MIT notice of `AminBlg/SimpleEnglish`, which the `simple-english` skill adapts. |
| Files | 29 |

Changes to upstream:

- The `.git/` and `.github/` folders are left out. `.github/` holds a CI
  workflow of the upstream repository.
- No other change. The plugin keeps its `output-styles/` folder, but
  agent-team sets no output style.

Files:

```text
.claude-plugin/marketplace.json
.claude-plugin/plugin.json
.codex-plugin/plugin.json
.gitignore
CHANGELOG.md
LICENSE
PRIVACY.md
README.md
REFERENCE.md
SKILL.md
TERMS.md
THIRD_PARTY_NOTICES.md
agents/openai.yaml
assets/plain-english-logo.png
output-styles/plain-english.md
scripts/build-plugin-archive.sh
scripts/check-output-style.sh
scripts/check-plugin-bundle.sh
scripts/output-style.digest
scripts/sync-plugin-skill.sh
skills/plain-english/REFERENCE.md
skills/plain-english/SKILL.md
skills/plain-english/agents/openai.yaml
skills/simple-english/SKILL.md
skills/simple-english/agents/openai.yaml
skills/simple-english/references/checklist.md
skills/simple-english/references/use-cases.md
submission/portal-copy.md
submission/test-cases.md
```

## tokeneconomizer

| Field | Value |
|---|---|
| Repository | `github.com/microsoft/TokenEconomizer` |
| Version | 0.1.0 |
| Commit | `747b8016538c13da7ba9d455b89e5e6595bf5294` |
| Licence | MIT, in `LICENSE` |
| Files | 101 |

Changes to upstream:

- The copy is the upstream `plugin/` folder, not the repository root.
- Symbolic links are followed (`cp -rL`). Upstream,
  `lib/tokeneconomizer` is a link to the repository's `tokeneconomizer/`
  package; here it is a copy of that package. `go:embed` skips a symbolic
  link, and without the package each hook does nothing.
- The `LICENSE` file of the repository root is added.
- The slash commands `slash-commands/toolprune.md` and
  `slash-commands/untool.md` are left out. They run `te toolprune apply`,
  which writes deny rules into the repository's `.claude/settings.local.json`
  whatever `TE_TOOLPRUNE` says.
- `lib/tokeneconomizer/plugin/cli.py` is patched: in `cmd_toolprune`,
  `te toolprune apply` and `te toolprune restore` print "not applied: tool
  pruning is off" (or "not restored: ...") and exit 1 when the effective
  `toolprune` setting is `off`. Upstream, these two commands write the
  repository's `.claude/settings.local.json` whatever `TE_TOOLPRUNE` says,
  and an agent can run `scripts/te` from Bash. The patch is four lines
  after the `_refuse_unwritable` check, marked with an `agent-team:`
  comment.
- The Windows launchers `scripts/te.cmd` and `scripts/te-hook.cmd` stay in
  the copy, but Windows is out of scope: they have no shebang, so the core
  cache does not make them executable. They have CRLF line ends, as the
  upstream `.gitattributes` checks them out, so their bytes differ from the
  upstream git objects. Each other file, except the patched `cli.py`, is
  byte for byte the upstream file.
- The `README.md` of the plugin has relative links to files of the
  upstream repository that are not in the copy.

Files:

```text
.antigravity-plugin/plugin.json
.claude-plugin/plugin.json
.codex-plugin/plugin.json
.cursor-plugin/plugin.json
.factory-plugin/plugin.json
.github/plugin/plugin.json
LICENSE
README.md
codex-skills/config/SKILL.md
codex-skills/microskills/SKILL.md
codex-skills/repos/SKILL.md
codex-skills/status/SKILL.md
codex-skills/toolprune/SKILL.md
hermes/__init__.py
hermes/plugin.yaml
hooks.json
hooks/codex-hooks.json
hooks/copilot-hooks.json
hooks/cursor-hooks.json
hooks/droid-hooks.json
hooks/hooks.json
lib/tokeneconomizer/__init__.py
lib/tokeneconomizer/config.py
lib/tokeneconomizer/domain.py
lib/tokeneconomizer/ledger.py
lib/tokeneconomizer/loopguard/README.md
lib/tokeneconomizer/loopguard/__init__.py
lib/tokeneconomizer/loopguard/envelope.py
lib/tokeneconomizer/loopguard/judge.py
lib/tokeneconomizer/loopguard/rules.py
lib/tokeneconomizer/loopguard/shell_edits.py
lib/tokeneconomizer/loopguard/state.py
lib/tokeneconomizer/loopguard/turn.py
lib/tokeneconomizer/microskills/README.md
lib/tokeneconomizer/microskills/__init__.py
lib/tokeneconomizer/microskills/distiller.py
lib/tokeneconomizer/microskills/envfacts.py
lib/tokeneconomizer/microskills/lifecycle.py
lib/tokeneconomizer/microskills/observe.py
lib/tokeneconomizer/microskills/stage.py
lib/tokeneconomizer/names.py
lib/tokeneconomizer/plugin/README.md
lib/tokeneconomizer/plugin/__init__.py
lib/tokeneconomizer/plugin/accounting.py
lib/tokeneconomizer/plugin/adapter.py
lib/tokeneconomizer/plugin/cli.py
lib/tokeneconomizer/plugin/config.py
lib/tokeneconomizer/plugin/context.py
lib/tokeneconomizer/plugin/controller.py
lib/tokeneconomizer/plugin/denylist.py
lib/tokeneconomizer/plugin/fold.py
lib/tokeneconomizer/plugin/history.py
lib/tokeneconomizer/plugin/hook.py
lib/tokeneconomizer/plugin/hookqueue.py
lib/tokeneconomizer/plugin/hosts.py
lib/tokeneconomizer/plugin/judge.py
lib/tokeneconomizer/plugin/paths.py
lib/tokeneconomizer/plugin/probe.py
lib/tokeneconomizer/plugin/repomap.py
lib/tokeneconomizer/plugin/repomap_gen.py
lib/tokeneconomizer/plugin/repos.py
lib/tokeneconomizer/plugin/sidecall.py
lib/tokeneconomizer/plugin/store.py
lib/tokeneconomizer/plugin/toolcheck.py
lib/tokeneconomizer/plugin/winspawn.py
lib/tokeneconomizer/pricing.py
lib/tokeneconomizer/stage.py
lib/tokeneconomizer/toolprune/README.md
lib/tokeneconomizer/toolprune/__init__.py
lib/tokeneconomizer/toolprune/codex.py
lib/tokeneconomizer/toolprune/stage.py
lib/tokeneconomizer/toolprune/tools.py
lib/tokeneconomizer/trace/README.md
lib/tokeneconomizer/trace/__init__.py
lib/tokeneconomizer/trace/antigravity.py
lib/tokeneconomizer/trace/calls.py
lib/tokeneconomizer/trace/catalog.py
lib/tokeneconomizer/trace/claude.py
lib/tokeneconomizer/trace/claude_tool_catalog.json
lib/tokeneconomizer/trace/codex.py
lib/tokeneconomizer/trace/copilot.py
lib/tokeneconomizer/trace/cursor.py
lib/tokeneconomizer/trace/droid.py
lib/tokeneconomizer/trace/grok.py
lib/tokeneconomizer/trace/hermes.py
lib/tokeneconomizer/trace/jsonl.py
lib/tokeneconomizer/trace/opencode.py
lib/tokeneconomizer/trace/pi.py
opencode/tokeneconomizer.ts
package.json
pi/tokeneconomizer.ts
scripts/te
scripts/te-hook
scripts/te-hook.cmd
scripts/te.cmd
scripts/te_bootstrap.py
slash-commands/config.md
slash-commands/facts.md
slash-commands/microskills.md
slash-commands/repos.md
slash-commands/status.md
```
