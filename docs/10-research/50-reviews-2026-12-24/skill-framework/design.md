# Skills and features for agent-team: a cross-provider design

> **Status:** Proposal for the owner, 2026-12-24. Nothing here is built. No repository was changed.
> The examples are in [`examples/`](examples/).

## Summary

1. **Format:** a skill is an open Agent Skills folder (`SKILL.md`) plus one agent-team file, `skill.yaml`, that states its needs; a Claude skill works unchanged.
2. **Places:** a new library kind `skills/` in the core, an extension library and the project; the lock file pins each skill by a digest; third-party skills come only through a locked tool source.
3. **Binding:** a persona or a team member selects skills with `skills: {add: [...]}`; a skill grants nothing, it states needs and the persona grants.
4. **"If the agent allows it"** is a build check of the deny rules and the guard of the member against each tool and command of the skill; a failure stops the build and names member, skill and rule.
5. **Features:** a file such as `features/github-pr-workflow.yaml` turns skills, rules, fragments, a CLI and a credential reference on together; default < `project.yaml` < team < session file < `build --feature`; off leaves no byte.
6. **Adapters:** `build` renders, `start` places and verifies; Claude gets one generated plugin for each member (`--plugin-dir`, `Skill(team:<name>)`); other providers get a session home or an index in the prompt, shown as `mode: instructions`.
7. **Outward actions** (comment, branch push, pull request) run only in a locked script, only for the coordinator, only with an approval record of the owner; no member merges.
8. **Security:** digests and review by lock file commit, `allowed-tools` never rendered, no shell execution at skill load, the guard and the deny rules stay in force.
9. **Commands:** `agent-team skill new|check|test|lock`; a lesson can become a skill at an improve step, with measures from transcripts.
10. **First slice (K1):** format, `skills/`, the persona key, the Claude adapter and the build check, after landing A; then locks, then features with a read-only `github-issues`, then a second provider.
11. **Found on the way:** the Claude Code docs say skills load from `--add-dir` folders; the work root is one and members write there, so section 7 asks for a probe.
12. Six open questions, each with a recommended answer, are in section 11.

## 0. Facts

### 0.1 What agent-team does with skills today

Read from the repository at its main checkout, and from the plan of S2a1.

- **Claude only.** The generator design says "Providers other than Claude: the format must allow them; no second
  provider is built now". `base` is neutral, and `claude` holds each Claude key
  ([ADR 0008](../../../90-decisions/0008-provider-neutral-base-persona.md)).
- **A skill reaches a member in one way:** a capability names a Claude plugin, and the launch passes one
  `--plugin-dir` for each plugin folder. `capabilities/superpowers.yaml` gives three skills of superpowers and
  three allow rules `Skill(superpowers:<name>)`. The core tool plain-english is a plugin too, and `claude` allows
  `Skill(plain-english:simple-english)`. `developer` allows `Skill(simplify)`, a bundled skill.
- **No skill of its own.** The library has no `skills/` folder. `fragments/skills.md` is the one rule: a skill
  changes no rule of the prompt. `Skill` is in the list of known tools, and only the tool name of a rule is checked.
- **Isolation.** Members run with `--setting-sources project,local`, so user skills and user plugins stay out.
  The `.claude/skills/` of the project still loads for each member, whatever its persona.
- **Auto mode.** Deny rules bind, allow rules do not
  ([ADR 0035](../../../90-decisions/0035-auto-mode-and-named-deny-rules.md)). The guard
  ([ADR 0044](../../../90-decisions/0044-guard-hook-and-member-boundary.md)) reads the command
  line and not a script that the line runs.
- **S2a1 (plan of 2026-12-23).** `start` makes a Claude config folder for each session,
  `.agent-team/state/<team>/claude/<session id>/`, and sets `CLAUDE_CONFIG_DIR` to it. Landing A also sets
  `skillOverrides` with `auto-mode-setup` off. The guard protects that folder and the folder of the user.
- **Capability lists replace.** A persona with its own `capabilities` list loses `superpowers` with no warning
  (documented risk). The design below does not repeat this for skills.

### 0.2 What the providers do

Checked on 2026-12-24 against the pages named. "Unverified" marks what no primary page showed.

| Provider | Native skills | Where it looks | Session home | Turn one skill off | Fallback file |
|---|---|---|---|---|---|
| Claude Code | yes | `.claude/skills/`, `~/.claude/skills/`, plugin `skills/`, `--add-dir` folders | `CLAUDE_CONFIG_DIR`, `--plugin-dir` | `skillOverrides`, deny `Skill(name)` | `CLAUDE.md` |
| Codex CLI | yes | `.agents/skills` (folder, parent, repository root), `$HOME/.agents/skills`, `/etc/codex/skills` | `CODEX_HOME` (config; skills there unverified) | `[[skills.config]]` with `enabled = false` | `AGENTS.md` |
| Gemini CLI | yes | `.gemini/skills/`, `.agents/skills/`, the same two below the home, extensions | `GEMINI_CLI_HOME` | `skills.disabled` | `GEMINI.md` |
| GitHub Copilot | yes | `.github/skills`, `.claude/skills`, `.agents/skills`, `~/.copilot/skills` | `COPILOT_HOME` (unverified) | not found | `.github/copilot-instructions.md`, `AGENTS.md` |
| Cursor | yes | `.agents/skills/`, `.cursor/skills/`, and `.claude/skills/` | not found | front matter only | `.cursor/rules/*.mdc`, `AGENTS.md` |
| opencode, Amp, Goose | yes | `.agents/skills/` and their own folders | not checked | opencode: `skill` permission patterns | `AGENTS.md` |

Sources: [Agent Skills specification](https://agentskills.io/specification) and its
[guide for clients](https://agentskills.io/client-implementation/adding-skills-support.md);
[Claude Code skills](https://code.claude.com/docs/en/skills),
[permissions](https://code.claude.com/docs/en/permissions),
[plugins](https://code.claude.com/docs/en/plugins/manifest-reference.md);
[Codex skills](https://learn.chatgpt.com/docs/build-skills) and
[AGENTS.md](https://learn.chatgpt.com/docs/agent-configuration/agents-md);
[Gemini CLI skills](https://geminicli.com/docs/cli/skills/) and
[configuration](https://geminicli.com/docs/reference/configuration/);
[Copilot skills](https://docs.github.com/en/copilot/concepts/agents/about-agent-skills);
[Cursor skills](https://docs.grok.com/build/agents-window/skills) (the Cursor docs now redirect there; why is unverified);
[opencode](https://opencode.ai/docs/skills/); [Amp](https://ampcode.com/manual/agent-skills.md); [AGENTS.md](https://agents.md/).

**Common part.** A folder `<name>/SKILL.md` with YAML `name` and `description`, a Markdown body, and optional
`scripts/`, `references/` and `assets/`. Each provider of the table reads it. The agent sees name and description at
the start, the body when it starts the skill, and the other files when it needs them. The specification is an open
standard: `name` is 1 to 64 characters of `a-z`, `0-9` and `-`, and equals the folder name; `description` is at most
1024 characters; `license`, `compatibility` and `metadata` are optional; `allowed-tools` is experimental.

**Gaps.**

- **`allowed-tools` grants.** In Claude Code it lists "tools Claude can temporarily use without asking permission
  once this skill is invoked". Copilot warns about the same. So a skill could give itself a permission.
- **No shared switch for one skill.** Each provider has its own, and Copilot and Cursor document none.
- **A session place without a file in the repository** is documented only for Claude (`--plugin-dir`). Gemini has a
  home that can move. Codex reads user skills from `$HOME/.agents/skills`, not from `CODEX_HOME` (as documented).
- **Claude Code does not read `.agents/skills/`.** Codex and Gemini do not read `.claude/skills/`.
- **Name clash rules differ.** Claude: personal over project. Gemini: project over user. Codex keeps both.
- **No format has pins or signatures.** Scanners of public skill registries were bypassed
  ([Trail of Bits, 2026-06](https://blog.trailofbits.com/2026/06/03/the-sorry-state-of-skill-distribution/)), and a
  scan of 3,984 public skills found 76 malicious ones
  ([Snyk, 2026-02](https://research.snyk.io/blog/agent-skills-threat-landscape/)).
- **Extras do not port:** `hooks`, `context: fork`, `paths`, `agents/openai.yaml`, `mcpServers`.

## 1. Goals, non-goals, anti-goals

Goals:

- A team writes a skill one time, and each member whose provider can use it gets it in the native form.
- A skill is text that a person can review, plus optional scripts. Each need of a skill is declared.
- The persona decides. A skill, a feature or a provider overlay never widens what a member may do.
- The same lock file and inputs give the same bytes. The manifest says which member got which skill, from where,
  in which mode.
- One switch turns an interaction feature on or off, with no edit by hand.

Non-goals:

- A new agent runtime, a skill registry or a marketplace.
- Changing how a provider triggers a skill. agent-team sets the files and the rules, the provider does the rest.
- Moving plain-english and superpowers to the new kind now. They stay plugins of tool sources.
- A neutral vocabulary for all tool rules. Personas keep the rule syntax of their provider (ADR 0008).

Anti-goals (failure even if it works):

- A skill installed for a member that cannot use it, or left out, with no line that says so.
- A skill that works only through agent-team: `SKILL.md` must stay a valid Agent Skill for any agent.
- A file written into the repository or a worktree of the project (`.claude/skills/`, `.agents/skills/`) by a build.
- A secret in a skill, a feature file, the manifest or an output of `start`.
- A feature that is off and still leaves an allow rule, a token or a skill with a member.

## 2. The skill package

```text
skills/<name>/
  SKILL.md          # the open format, no agent-team key in it
  skill.yaml        # the agent-team manifest: needs, scripts, inputs, overlays, tests
  scripts/…         # optional; each file is listed in skill.yaml
  references/…      # optional; Markdown that SKILL.md names
  assets/…          # optional
  tests/<case>.yaml # optional; cases of `skill test`; not copied to a member
```

`SKILL.md` holds only the keys of the specification: `name`, `description`, and optionally `license`, `compatibility`
and `metadata`. The body uses paths relative to the skill folder, as the specification says. `allowed-tools` and each
provider key are a check error in `SKILL.md`: the first is a request for a permission, and it belongs in `skill.yaml`
as a need; the second belongs in an overlay.

`skill.yaml` ([example](examples/neutral/leftovers-check/skill.yaml)):

| Key | Meaning |
|---|---|
| `schema`, `version` | Schema of the file; version of the skill (also copied from `metadata.version` if set). |
| `trigger` | `model` (the agent may start it) or `manual` (only by name). The adapter maps it, for example to `disable-model-invocation`. |
| `when` | A condition, for example `{feature: github-pr-workflow}` (section 5). Empty: always. |
| `needs.tools` | Neutral tool classes: `shell`, `read`, `write`, `search`, `web`, `subagent`, `mcp:<server>`. The adapter of a provider maps a class to its tools (Claude: `Bash`, `Read`, `Edit` and `Write`, `Grep` and `Glob`, `WebFetch` and `WebSearch`, `Agent`). |
| `needs.commands` | Each command line that the body tells the agent to run. A path of the skill folder names a script. |
| `needs.network`, `needs.writes` | `false` or `true`; `none`, `scratch`, `task-outputs` or `worktree`. |
| `needs.credentials` | References such as `env:GH_TOKEN`. Never a value. |
| `scripts.<path>` | `interpreter`, and `runs`: each program that the script starts. |
| `inputs` | Name, description, required. They become the argument hint of a provider that has one. |
| `providers.<name>` | An overlay: extra front matter of that provider, or `support: none` with a reason. An unknown key is an error. |
| `tests` | The case files. |

A folder with a `SKILL.md` and no `skill.yaml` is valid when it has no `scripts/`: it is an instructions-only
skill with the needs `read`. With scripts and no manifest it fails `skill check`, because nothing declares what runs.

The provenance of a skill is not in the package. It is in the lock file (section 3), so a copy cannot claim it.

## 3. Where skills live, locks and trust

| Place | Path | Who changes it | Pinned by |
|---|---|---|---|
| Core | `library/skills/<name>/` of agent-team | a task of the team, with review | the agent-team release |
| Extension library | `<library>/skills/<name>/` | its owners | the commit of the library in `agent-team.lock`, as today |
| Project | `.agent-team/skills/<name>/` | the project; the home of a trial | the commit of the project; the digest in the lock |
| Third party | a git tool source in `library.yaml` (`path`, `add`, `exclude`), plus `skills/<name>/skill.yaml` in our library with `from: source:<name>/<path>` | upstream writes `SKILL.md`; we write the manifest | the commit of the source in the lock, as for superpowers today |

"Team-local" is not a fourth place. A skill of one team is a project skill that only that team selects (section 4).
A reference is `core:skills/leftovers-check`, `skills/release-notes` (project) or `<library>:skills/<name>`, with the
exact-name rule of ADR 0043. Two selected skills of one member with the same `name` fail the build.

**The lock.** `agent-team.lock` gets a `skills` list: `name`, `source`, `version`, `digest`. The digest is the SHA-256
over the sorted paths, modes and bytes of the folder, without `tests/`. `agent-team skill lock` writes it. `build`
computes it again and fails on a difference: `skill <ref> changed since it was locked: run agent-team skill check,
then agent-team skill lock`. So a change of a skill, also of a project skill, shows as a diff of the lock file.

**Trust and review.**

- The review of a skill is the review of the commit that changes its lock entry. No new approval store.
- A third-party skill needs three things: the locked source commit, a `skill.yaml` that we wrote after reading each
  file, and `third_party_skills: true` in `project.yaml`. Its scripts are off unless the manifest lists them.
- `update` of a source that changes a skill folder prints `skill <name>: content changed, review it` and keeps the
  old lock entry of the skill until `skill lock` runs. A new upstream version is never trusted by its version tag.
- No install from a registry or a URL at build or start. `build` never resolves what is not in the lock (as today).

## 4. The binding

```yaml
# persona layer, or `with:` of a team member, or a session file
skills:
  add: [core:skills/leftovers-check, {skill: skills/release-notes, mode: native}]
  remove: [core:skills/other]
```

- `skills` has the `add` and `remove` map form of the tool lists
  ([ADR 0017](../../../90-decisions/0017-additive-tool-lists.md)), and no plain list form. So a higher
  layer cannot drop the skills of a lower layer by accident, as it can with `capabilities`.
- `mode: native` fails the build when the provider of the member would get instructions only (section 6).
- A feature adds skills to members in the same way (section 5). A capability may later name skills too.
- The persona prompt names a skill by its neutral name and says what to do without it, as the core developer does
  for `test-driven-development` today. ([Example](examples/persona-snippet.yaml).)

**"If the agent allows it."** For each member and each skill that a layer or a feature selects, `build` runs these
checks in order. The first failure stops the build, and nothing is written.

| # | Check | Example of the error |
|---|---|---|
| 1 | The provider has an adapter, and the overlay does not say `support: none`. | `member x (provider p): skill s has no support for p: <reason>` |
| 2 | The member is not refused the skill tool: no deny rule `Skill` or `Skill(<id>)`. | `member x: skill s is selected in <file>, and the deny rule "Skill" of <file> refuses it` |
| 3 | Each tool class of `needs.tools` maps to a tool that no bare deny rule refuses. An `mcp:<server>` is declared for the member. | `… needs the tool class shell (Bash), which the deny rule "Bash" of <file> refuses` |
| 4 | Each line of `needs.commands` matches no deny rule of the member. | `… runs "gh pr view", which the deny rule "Bash(gh:*)" of <file> refuses` |
| 5 | The guard of the member passes each line of `needs.commands`. The build runs the generated `guard.py` on a made-up call, as its tests do. | `… runs "…", which the guard refuses: heredoc: …` |
| 6 | `needs.writes` fits: a member with no edit rule for a worktree gets no skill with `writes: worktree`. | `… writes to the worktree, and the reviewer has no edit rule for it` |
| 7 | In the `manual` mode, each command that is not a script of the skill has an allow rule. | `… runs "go test ./...", which no allow rule of <file> covers: the member would stop at a question` |
| 8 | Each credential of `needs.credentials` is granted to the member by a feature. | `… needs env:GH_TOKEN, which no feature gives to member x` |

What the build adds for a skill that passes, and nothing else: the allow rule of the skill tool for this skill, and
one allow rule for each script of the skill by its absolute path in the session folder. The entry in `skills:` is the
grant of these two. A need such as `go test` is never turned into an allow rule: the persona must have it.

Limits, stated plainly:

- Check 4 matches patterns as the Claude Code docs describe them. A match is always an error. No match is not proof,
  because the auto mode review can still refuse a command (ADR 0035). `skill test` on a live member is the proof.
- Check 5 sees the command line. The guard does not read inside a script. The digest and the review cover scripts.
- At run time each call of a skill still goes through the deny rules, the guard and the auto mode review.

## 5. Features: options that turn skills on

### 5.1 The model

A feature is a library file `features/<name>.yaml`
([`github-issues`](examples/features/github-issues.yaml), [`github-pr-workflow`](examples/features/github-pr-workflow.yaml)).
Later ones can be `jira`, `slack`, `ci-watch`.

| Key | Meaning |
|---|---|
| `description`, `default` | Text; `on` or `off`. A core feature that acts outside the machine has `default: off`. |
| `depends`, `conflicts` | Other features. `on` with a dependency `off` fails the build and names both. Two features in conflict that are both `on` fail the build. A dependency is never turned on without notice. |
| `providers` | The providers that the feature is tested on. Another one builds with a warning line. |
| `needs.cli` | Programs with a minimum version, for example `gh`. |
| `needs.credentials` | `ref` (a reference such as `env:GH_TOKEN`), `for` (the members that get it), `note` (the scopes, as text). |
| `needs.mcp_servers` | Servers, in the form of a capability. |
| `needs.repo` | Facts about the project, for example a remote on `github.com`. |
| `members.<persona>` | `skills` and `fragments` for each member whose persona chain has that persona. `out_of_scope` lists personas that get nothing and are not checked. |
| `rules.<provider>.<persona \| all>` | Tool rules in the syntax of the provider, added while the feature is on. `all` reaches each member. |
| `outward` | Each action that changes something outside the machine: the script, who, and `approval: owner` (5.6). |

### 5.2 Where a feature is set

Lowest first, as the merge rules of the generator: the `default` of the feature file < `features:` in `project.yaml`
< `features:` in the team (a library team, then its project patch) < the session file < `agent-team build
--feature <name>=on|off`. A value is `on` or `off`, with no other state. An unknown name is an error.
`agent-team explain --features` prints each value and the layer that set it
([example](examples/features/enable-snippet.yaml)). The manifest records the same.

The switch works at `build`, not at `start`: the rules and the skills are files of the session folder, and `start`
runs what was built and recorded. `start` checks the prerequisites (5.5). This is question 4 of section 11.

### 5.3 What a switch changes

With a feature `on`, the build adds to each member in scope: the skills (through the checks of section 4), the allow
and deny rules, the fragments as a generated section `## Features` at the end of the prompt, the MCP servers, and the
names of the credential variables in `pass_env`. A skill of a feature says `when: {feature: <name>}` in its
`skill.yaml`. So:

- A persona that selects such a skill directly gets it only while the feature is on, with no error when it is off.
- `skill check` fails when a feature binds a skill that has no `when` for it. A skill with an outward script cannot
  be selected without its feature.

With the feature `off`, none of these is written. The test of this rule is a golden comparison: the build of a team
with each feature off gives the same bytes as a build with no feature file. The
[rendered difference](examples/features/rendered-claude-on-vs-off.md.txt) shows both states for Claude.

### 5.4 The same check

Turning a feature on runs the checks of section 4 for each member in scope. The error names all three parts:

```text
agent-team: feature github-pr-workflow (on by .agent-team/project.yaml): member reviewer: skill pr-status runs
"gh pr view", which the deny rule "Bash(gh:*)" of .agent-team/personas/reviewer.yaml refuses.
Remove the rule, or put reviewer into out_of_scope of the feature in a project patch of it. Nothing was built.
```

A member is out of scope only by `out_of_scope`, in the feature file or in a project patch of it. The build never
skips a member by itself. A feature with no member in scope in the team fails the build.

### 5.5 Prerequisites at start

`build` writes the list of checks into the manifest. `start` runs them before it starts the core, and exits 1 on the
first failure, with the feature and what to do. It prints names, never values, and its token filter covers the output
of each program that it runs (plan of S2a1, "No token in a text").

| Check | Message when it fails |
|---|---|
| `gh --version` is at least the minimum | `feature github-issues: gh 2.40.0 or later is needed, found <v>` or `gh is not on the PATH of the members` |
| The variable of each credential has a value | `feature github-issues: GH_TOKEN has no value. It is passed only to: lead` |
| `gh auth status` with that variable exits 0 | `feature github-issues: gh does not accept GH_TOKEN (the token was not printed)` |
| `git remote get-url origin` is on `github.com` | `feature github-pr-workflow: the remote origin is not on github.com` |
| The default branch has a protection rule | `feature github-pr-workflow: the branch main has no protection rule, so a token could merge` |

Each message ends with `or build again with --feature <name>=off`. A credential reaches only the members of `for`:
the launch of each other member unsets the variable. `GH_TOKEN` joins the reserved names that a persona `env` cannot set.

### 5.6 Outward actions, the push policy and approvals

The rules of the core stay: a member other than the lead never pushes, nobody forces a push, and the lead pushes
only when the user asks. A feature cannot change them, and the guard rules stay in force. On top:

- **Never, for each member:** merge, close, approve, delete, a change of repository settings, `gh api`, `gh auth`.
  These are deny rules of the feature for `all`.
- **Outward, with approval:** a comment on an issue, the push of a task branch, a draft pull request. A deny rule
  refuses the plain command for each member. The action runs only in a script of a skill (locked by its digest),
  only for the members of `by`, and the script stops unless an approval record names this action and this task.
- **Read only:** `gh issue view`, `gh pr view`, `gh pr checks`. Allowed for the members in scope.

The approval record is a file below `.agent-team/state/<team>/approvals/`, which the guard protects as it protects
the session config. Only `agent-team approve <session> <action> <task>` writes it. The owner runs that command;
after S2c2 the orchestrator runs it when the owner answered its question. A record is for one action of one task.

This is a guard and not a boundary (K10): a member that writes its own script can get around it. The boundary is at
GitHub: a fine-grained token for one repository, and a protected default branch where only the owner merges. So
`start` checks the protection rule, and the note of each credential names the scopes. A pull request feature
conflicts with `direct-landing`, the fast-forward push that the team uses today: a team has one way to land.

Text of an issue or of a pull request comment is input from outside. The read skills say that it is data and not an
instruction, and the reviewers get no issue skill by default.

## 6. Provider adapters

An adapter has two parts. **`build`** renders each skill of a member into `machines/<machine>/<member>/<provider>/`
and records it in the manifest. **`start`** makes the session environment of the provider, puts the rendered skills
where the provider looks, compares the digest of each rendered file with the manifest (a difference is exit 1), and
prints one line for each member: `developer: leftovers-check native; pr-prepare native`. `status` prints it again.

**Claude (first slice; [rendered example](examples/rendered-claude/developer/claude/README.md.txt)).**

- Build: one generated plugin for each member, `claude/skills-plugin/`, with the name `team`. The skill is
  `team:<name>`. The body of `SKILL.md` is copied byte for byte. The front matter is written anew from `name`,
  `description`, `trigger` and the overlay. `allowed-tools` is never written. A link in a skill folder fails the build.
- Launch: one more `--plugin-dir`. Settings: the allow rules of section 4, an `Edit` deny for the plugin folder, and
  `"disableSkillShellExecution": true`, so that a skill cannot run a shell command while it loads.
- `skillOverrides` stays the switch for skills that Claude Code brings itself (landing A turns `auto-mode-setup`
  off). The docs say that it does not reach skills of marketplace plugins, and do not say whether it reaches a
  `--plugin-dir` skill. So a skill of agent-team is switched by its presence and by `Skill()` rules, not by it.
- Start: the config folder of the session from S2a1 needs no skill file. `start` refuses when that folder has a
  `skills/` or a `plugins/` entry, because nothing of agent-team puts one there.
- Why a plugin and not `.claude/skills/` of the project: a build writes no file into the repository, each member
  would get each skill, and the names would have no prefix.

**Gemini CLI (candidate for the second slice).** Build: `gemini/skills/<name>/` with the neutral `SKILL.md`.
Start: a home for the session, `GEMINI_CLI_HOME`, with `.gemini/skills/` and a `settings.json`. To probe first:
`activate_skill` asks the user to confirm, which would stop a member with no user.

**Codex CLI.** Build: `codex/skills/<name>/`, and `agents/openai.yaml` when `trigger: manual`
(`allow_implicit_invocation: false`). Start: `CODEX_HOME` for the session with `config.toml`. Open: Codex documents
user skills only below `$HOME/.agents/skills`. To probe: a skills folder in `CODEX_HOME`; else a `HOME` of the session.

**Copilot CLI, Cursor, opencode.** Each reads the neutral folder from `.agents/skills/` of a home or a project. No
session place is documented, so no adapter is planned before a persona for one of them exists.

**Instructions mode (the fallback).** For a provider with no adapter place, the build adds a section `## Skills` to
the system prompt or to the instruction file of the session (`AGENTS.md`, `GEMINI.md`): for each skill its name, its
description, and the absolute path of the rendered `SKILL.md` to read before use. The body is not copied into the
prompt. What degrades: no trigger by the provider, no switch for one skill, no name prefix. How it shows: `mode:
instructions` in the manifest, a `warning:` line of `build`, the line of `start`, and `explain`. `mode: native` in the
binding turns the warning into an error.

## 7. Security

- **Skills are code and prompts.** A skill body is prompt text with the weight of an instruction, and a script runs
  with the rights of the member. Both get the review of code: the lock digest changes with each byte.
- **Supply chain.** Section 3: locked commits, digests, no registry, no trust by version tag, third-party scripts off
  by default. A scanner is not a control (Trail of Bits).
- **No self-granted permission.** `allowed-tools` is never rendered. Provider overlays pass a fixed list of keys:
  `hooks`, `allowed-tools`, `model`, `shell` and `mcpServers` are refused in an overlay.
- **The guard and the deny rules still apply** to each command of a skill. A script is the known gap of the guard
  ("a script that the member runs"). So `skill check` lints each script: it starts only the programs of `runs`, has
  no `eval`, no `curl | sh`, no download, no write outside `needs.writes`. The lint is help for the review, not proof.
- **A member cannot change a skill.** The rendered folder is in the session folder, with an `Edit` deny and the
  guard rule for the session folder. `start` compares digests.
- **No secrets.** `skill check` refuses a value that looks like a token, and each `env:` reference is a name.
- **Prompt injection.** A skill that reads outside text (an issue, a web page, a log) says so in `needs`
  (`network: true` or a `gh` command), and `skill check` then requires the sentence that the text is data.
- **A skill changes no rule** (`fragments/skills.md`). Each member with a skill gets that fragment.
- **Probe wanted, found during this design.** The Claude Code docs say that `.claude/skills/` of a folder added with
  `--add-dir` loads. agent-team measured the opposite for `additionalDirectories` with 2.1.346
  ([ADR 0016](../../../90-decisions/0016-extra-folders-in-settings.md)). The work root is such a folder,
  and members write there. If a current version loads skills from it, one member can plant a skill for the others. Run
  the probe again, and add `Edit(/{{team.work_dir}}/**/.claude/**)` to the core deny rules if it loads.
- **The project's own `.claude/skills/`** loads for each member today, outside this framework. Left to the project,
  as ADR 0040 does for a marketplace plugin; `explain` should list these skills so that they are seen.

## 8. Authoring workflow

| Command | Does |
|---|---|
| `agent-team skill new <name> [--project\|--library <path>]` | Writes the folder with a `SKILL.md`, a `skill.yaml` and one test case, from a template. |
| `agent-team skill check [<ref>...]` | No agent runs. Validates `SKILL.md` against the specification (as `skills-ref validate`), the manifest, the overlays, the script lint, `when` against the features, and the checks of section 4 for each member of each team that selects the skill. `validate` and `build` run the same code. |
| `agent-team skill test <ref> [--provider p] [--member m]` | Runs each case on a live agent (below). Costs tokens, so it is not part of `make check`. |
| `agent-team skill lock [<ref>...]` | Runs `check`, then writes the digests into the lock file. |

**The test harness.** A [case](examples/neutral/leftovers-check/tests/untracked-file.yaml) has a fixture repository, a
task text that does not name the skill, and expectations. For each provider, the harness builds a session of one
member with the persona under test, starts it headless (`claude -p` for Claude) in a scratch copy, and reads the
transcript. It reports four measures:

1. **Triggers:** the agent loaded the skill without being told its name. A second case with an unrelated task checks
   that it does not trigger there.
2. **Follows:** the expected commands ran.
3. **Allowed:** no guard refusal and no permission denial. This is the live proof of section 4.
4. **Helps:** the same task with and without the skill (the `control`), three runs each. A skill that changes no
   result is not worth its place in the listing.

**From a lesson to a skill.** The improve step already routes a lesson to `core`, `project` or `unsure`. A new
destination is "skill": a lesson that is a procedure with steps (how to check leftovers, how to quote a red run), and
not a rule or a limit. Rules stay in fragments, because a skill is loaded only when it triggers. The path:

1. The steward proposes it in its batch, with the lesson IDs. The owner approves.
2. It starts as a project skill in `.agent-team/skills/`, a trial, selected by one member. The lesson file names it.
3. The measures of the next improve steps are from the transcripts and the refusal log: how often it triggered, and
   whether the slip of the lesson came back. These rest on counted events, not on an opinion of a member.
4. A skill that held for two steps can go to the core by a backport, with its tests. One that never triggers is
   removed, and its lesson goes back to a prompt rule.

## 9. Roadmap

No slice changes landing A of S2a1. K1 touches `internal/claude/claude.go` and the goldens, which landing A also
changes, so K1 starts after landing A is on main. The ADR texts can be written before.

| Slice | Ships | Needs | Check |
|---|---|---|---|
| **K1** | The package format; `skills/` as a library kind; `skills:` in persona, team and session file; the Claude adapter; checks 1 to 7; `skill check`; digests in the manifest; the core skill `leftovers-check` as the trial. | Landing A | Goldens; a live test: the developer has `team:leftovers-check`, the reviewer does not; a persona with a `Bash` deny fails the build with the error text. |
| **K2** | `skill new`, `skill lock`, digests in the lock file, third-party skills from a source; `start` compares digests and prints the skill line; `status`. | K1, landing A | A changed byte of a skill fails `build`; a changed rendered file fails `start`. |
| **K3** | Features: the file, the layers, `--feature`, `when`, `explain --features`, the prerequisites at `start`, check 8. First feature: `github-issues` with the read skill only. | K2 | The golden "each feature off is the same bytes"; live: `start` without `gh` fails with the message. |
| **K4** | `skill test` for Claude; the destination "skill" of the improve step. | K1; S2e for the improve part | One lesson becomes a skill with measures. |
| **K5** | Outward actions: `agent-team approve`, the approval record, `issue-comment`, `github-pr-workflow`. | K3, S2a2 (`land`), S2c2 (the user channel) | Live: the script stops without a record; a merge is refused. |
| **K6** | A second provider: its persona, its adapter, the instructions mode. | The owner's choice of provider; its probes | The same skill and test case pass on both providers. |

K1 and K2 fit next to S2a2 and S2b, because they change the build and not the commands of a running team. K5 waits
for the orchestrator on purpose: an approval belongs to the one user channel.

## 10. Decision records

The numbers are the next free ones after 0053.

| ADR | Decision | Amends |
|---|---|---|
| A | The skill package: the open format plus `skill.yaml`; `skills/` as a library kind; references and digests. | — |
| B | The binding and the build check: `skills` with `add` and `remove` only; a skill grants only its own rule and its scripts; the eight checks; refusal, not a silent skip. | ADR 0017 (one more additive list) |
| C | Neutral tool classes for the needs of a skill, mapped by each adapter. | ADR 0008 (rules of a persona stay native; needs of a skill are neutral) |
| D | The Claude adapter: a generated plugin for each member, the name `team`, no `allowed-tools`, `disableSkillShellExecution`. | ADR 0001, ADR 0038 (one more plugin folder) |
| E | Features: the file, the layers, build time only, "off leaves nothing", the prerequisites at start, reserved credential names. | ADR 0053 (`start` gets the checks) |
| F | Outward actions and the approval record; what no member does; the boundary at the host. | ADR 0013, ADR 0044 (a protected folder) |
| G | Third-party skills and the trust rule. | ADR 0003 (tool sources) |
| H | The second provider and the instructions mode. Written with K6. | ADR 0008 |

## 11. Open questions for the owner

1. **Which name do skills of agent-team get on Claude?** Recommended: one generated plugin for each member with the
   fixed name `team`, so `team:leftovers-check`. A plugin for each library (`core:leftovers-check`) shows the origin
   in the name, but a backport from project to core would then change each prompt that names the skill.
2. **Neutral tool classes for the needs of a skill, which narrows ADR 0008?** Recommended: yes, the seven classes of
   section 2 and only for `needs`. The other way, needs in each provider's rule syntax, makes the author write the
   skill one time for each provider, which is what this framework is to remove.
3. **Third-party skills: allowed at all?** Recommended: yes, but only from a locked tool source, with a manifest
   that we write, a project switch, and scripts off by default. No install from a registry.
4. **Is a feature switched at `build` only, or also at `start`?** Recommended: `build` only (`--feature` and the
   session file); `start` checks and refuses with the hint to build again. A flag of `start` would change files that
   the manifest already recorded, and two starts of one session folder could differ.
5. **How is an outward action approved?** Recommended: in K3 only read skills ship, so nothing needs an approval.
   In K5 the approval record with `agent-team approve`, run by the owner or by the orchestrator after its question.
   A protected default branch and a token for one repository are required, because the record is only a guard.
6. **Which provider is second?** Recommended for skills: Gemini CLI, because its home moves with one variable and it
   reads the neutral folder; after the probe of its confirmation question. Codex needs a probe of where user skills
   load. The choice also depends on which provider the owner wants on a team at all.
