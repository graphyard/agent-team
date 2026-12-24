# Rendered Claude form of `leftovers-check` (PROPOSAL)

What `agent-team build` would write for the member `developer`, below
`.agent-team/sessions/<session-id>/machines/local/developer/claude/`:

| File | Content |
|---|---|
| `skills-plugin/.claude-plugin/plugin.json` | A plugin with the name `team`, one for each member. The skill is `team:leftovers-check`. |
| `skills-plugin/skills/leftovers-check/SKILL.md` | The body of the neutral `SKILL.md`, byte for byte. The front matter is written again: `name`, `description`, and the keys of the `providers.claude.frontmatter` overlay. `allowed-tools` is never written, because in Claude Code it grants permission. `license`, `compatibility` and `metadata` are left out: Claude Code does not act on them. |
| `skills-plugin/skills/leftovers-check/scripts/leftovers.sh` | A copy, mode kept. A link or a special file fails the build, as for a plugin folder today. |
| `settings.json` | The keys of `settings.diff.json` in this folder. |
| `launch` | One more flag: `--plugin-dir <S>/skills-plugin`. |
| `system-prompt.md` | No change by the skill itself. The persona text that names the skill is persona text. |

`manifest.json` gets, for the member:

```json
"skills": [
  {
    "name": "leftovers-check",
    "source": "core:skills/leftovers-check",
    "version": "0.1.0",
    "digest": "sha256:<tree digest of the neutral folder>",
    "mode": "native",
    "provider_id": "team:leftovers-check",
    "selected_by": ".agent-team/personas/developer.yaml",
    "feature": null,
    "checks": {"tools": "pass", "deny_rules": "pass", "guard": "pass (1 command)"}
  }
]
```

`skill.yaml` and `tests/` are not copied: the agent does not need them.
