# ADR 0035: The auto mode and named deny rules in the core

- Status: Accepted
- Date: 2026-12-16
- Amends: [ADR 0008](0008-provider-neutral-base-persona.md) (the permission
  mode and the tool lists of `claude`),
  [ADR 0010](0010-team-workflow.md) (the tool lists of the core personas, and
  the questions that the `manual` mode asks), [ADR 0017](0017-additive-tool-lists.md)
  (the deny lists of the core `lead` and `reviewer`)

## Decision

The owner decided on 2026-12-15 and 2026-12-16 that the core persona
`claude` runs in the `auto` permission mode, and that each core persona
names a deny rule for each boundary that a pattern can name (owner decisions
G2-2, G2b-1 to G2b-5).

- **The mode.** `library/personas/claude.yaml` sets `permission_mode: auto`.
  Each core member runs in this mode. A project patch of `claude` that sets
  `permission_mode: manual` still builds, and the member gets
  `--permission-mode manual` and `"defaultMode": "manual"`. This repository
  no longer sets the mode in its patch, because the core does.
- **Why deny rules.** In the `auto` mode, Claude Code enforces deny rules and
  not allow rules. The allow rules of a persona still list the tools that a
  member needs, and they bind in the `manual` mode. A probe in the `auto`
  mode let the reviewer edit a brief and a file outside the work folder,
  and the `manual` mode refused both (backlog row on the review rules, part
  6). So each boundary of a persona that a pattern can name is a deny rule.
- **A guard, not a boundary (K10).** An `Edit` deny refuses the file tools
  and a redirection or `tee`. It does not refuse a command that writes the
  file itself, such as `cp`, `sed -i` or a script
  ([facts](../35-member-messages.md#4-facts-from-claude-code)). The rules
  keep a member on its path, and a member that works around them breaks its
  prompt on purpose. The prompt rules stay.
- **No "only this file" (K1).** A deny wins over an allow, so a deny cannot
  say "only my own file". The files of another member of the same kind
  (`report-*.md` for the developer, `review-*.md` for a reviewer,
  `verdict-*.md` and `probes-*/` for an adversarial reviewer) match the
  pattern of the own file too, so no rule names them.
- **Team rules, not `claude` rules.** The main checkout deny
  `Edit(/{{repo.path}}/**)` is in `lead`, `developer`, `reviewer` and
  `adversarial-reviewer`. A solo member on `claude` works in the project and
  keeps its edits. The rules for the files of the user are in `claude`, next
  to the two git config rules.
- **User files.** `claude` also denies `Edit(~/.claude/**)`,
  `Edit(~/.claude.json)` and the shell start files `Edit(~/.bashrc)`,
  `Edit(~/.bash_profile)`, `Edit(~/.profile)`, `Edit(~/.zshenv)`,
  `Edit(~/.zprofile)` and `Edit(~/.zshrc)`. A rule `Edit(~/**)` is not
  possible, because the work folder is below the home folder by default.
- **Project layer.** The adversarial reviewer of this repository also denies
  `Read(/{{team.work_dir}}/*/findings.md)`. `findings.md` is the findings
  register of the lead rules of this repository, a trial file, so it is not
  in the core. The project persona `process-steward` gets its own deny rules
  (owner decision G2b-4): the main checkout, the `CLAUDE.md` files, and the
  briefs, reviews, verdicts, `log.md` and probe folders of the task folders,
  next to its archive rule.
- **Prompt wording.** The prompt of `claude` and of `lead` said that a
  command "runs without a question" or "asks the user". These are facts of
  the `manual` mode. The rules stay, and the reasons now say "in the
  `manual` permission mode". This ADR does not state what the `auto` mode
  does for a git command with `-C` or a command with a variable: that is not
  probed.
- **File writes.** A command may write its own output into a file of the
  scratchpad, and into a file of the probes folder `probes-<member>/` of a
  member that has one, as the work folder fragment says (ruling of G2b, from
  the verdict of G2a). The other choice, probe output through `Write` only,
  makes a probe script copy its own output by hand.

### Boundaries and rules

"Rule" is the deny rule that guards the boundary, written with the
placeholders of the persona files. "Not expressible" gives the reason.

| Persona | Boundary | Rule or reason |
|---|---|---|
| each core persona | the git config and a `.git` path | `Edit(**/.git)`, `Edit(**/.git/**)`, `Edit(~/.gitconfig)`, `Edit(~/.config/git/**)` (`claude`, from ADR 0010) |
| each core persona | `git diff --output` and the like | `Bash(git * --output*)` (`claude`) |
| each core persona | the Claude config and the shell start files of the user | `claude`: `Edit(~/.claude/**)`, `Edit(~/.claude.json)`, `Edit(~/.bashrc)`, `Edit(~/.bash_profile)`, `Edit(~/.profile)`, `Edit(~/.zshenv)`, `Edit(~/.zprofile)`, `Edit(~/.zshrc)` |
| each core persona | each other file of the user | not expressible: no `Edit(~/**)`, because the work folder is below the home folder; a deny cannot exclude it |
| each core persona | a file outside the work folder and the main checkout, for example another repository | not expressible: a deny cannot say "only inside the work folder" |
| each core persona | a file that a command writes itself (`cp`, `sed -i`, a script) | not expressible: a deny refuses the file tools and a redirection, not the program (K10) |
| each core persona | the session folder, and `.claude/settings.json` and `.claude/settings.local.json` of the project and of each worktree | the build adds `Edit` rules for a member that can send messages (`internal/claude/claude.go`, [Messages between members](../35-member-messages.md#7-generated-output)); no rule of this ADR |
| `lead`, `developer`, `reviewer`, `adversarial-reviewer` | an edit in the main checkout | `Edit(/{{repo.path}}/**)` in each of the four personas; not in `claude` (owner decision G2b-1) |
| `lead`, `reviewer`, `adversarial-reviewer` | a `CLAUDE.md` or `CLAUDE.local.md` in the work folder | `Edit(/{{team.work_dir}}/**/CLAUDE.md)`, `Edit(/{{team.work_dir}}/**/CLAUDE.local.md)` (they never change a worktree) |
| `developer` | a `CLAUDE.md` or `CLAUDE.local.md` above a worktree | `Edit(/{{team.work_dir}}/CLAUDE.md)`, `Edit(/{{team.work_dir}}/*/CLAUDE.md)`, `Edit(/{{team.work_dir}}/*/worktrees/CLAUDE.md)` and the three `CLAUDE.local.md` rules. The rules do not use `**`, because the developer changes the `CLAUDE.md` of a repository in a worktree |
| `developer` | a `CLAUDE.md` in another folder of a task folder | not expressible: a pattern cannot say "not in `worktrees/`"; the probe folders are named below |
| `lead` | a file in a worktree (it writes no code) | `Edit(/{{team.work_dir}}/*/worktrees/**)` |
| `lead` | a probe folder of the adversarial reviewer | `Edit(/{{team.work_dir}}/*/probes-*/**)` |
| `lead` | a file outside the work folder | not expressible (as above) |
| `developer` | a brief, a review, a verdict, `log.md`, a probe folder | `Edit(/{{team.work_dir}}/*/brief-*.md)`, `Edit(/{{team.work_dir}}/*/review-*.md)`, `Edit(/{{team.work_dir}}/*/verdict-*.md)`, `Edit(/{{team.work_dir}}/*/log.md)`, `Edit(/{{team.work_dir}}/*/probes-*/**)` |
| `developer` | the report of another member | not expressible: `report-*.md` also names its own report (K1) |
| `reviewer` | a file in a worktree | `Edit(/{{team.work_dir}}/*/worktrees/**)` |
| `reviewer` | a brief, a report, a verdict, `log.md`, a probe folder | `Edit(/{{team.work_dir}}/*/brief-*.md)`, `Edit(/{{team.work_dir}}/*/report-*.md)`, `Edit(/{{team.work_dir}}/*/verdict-*.md)`, `Edit(/{{team.work_dir}}/*/log.md)`, `Edit(/{{team.work_dir}}/*/probes-*/**)` |
| `reviewer` | the review of another reviewer | not expressible: `review-*.md` also names its own review (K1) |
| `adversarial-reviewer` | a file in a worktree | `Edit(/{{team.work_dir}}/*/worktrees/**)` |
| `adversarial-reviewer` | a brief, a report, a review, `log.md` | `Edit(/{{team.work_dir}}/*/brief-*.md)`, `Edit(/{{team.work_dir}}/*/report-*.md)`, `Edit(/{{team.work_dir}}/*/review-*.md)`, `Edit(/{{team.work_dir}}/*/log.md)` |
| `adversarial-reviewer` | reading a review or `log.md` | `Read(/{{team.work_dir}}/*/review-*.md)`, `Read(/{{team.work_dir}}/*/log.md)` |
| `adversarial-reviewer` | reading an earlier verdict | not expressible: the own verdict has the same pattern |
| `adversarial-reviewer` | the verdict or the probe folder of another member | not expressible: the patterns of its own files match them (K1) |
| `adversarial-reviewer` (this project) | reading `findings.md` | `Read(/{{team.work_dir}}/*/findings.md)` in `.agent-team/personas/adversarial-reviewer-trial.yaml` |
| `process-steward` (this project) | an edit in the main checkout | `Edit(/{{repo.path}}/**)` |
| `process-steward` (this project) | a `CLAUDE.md` or `CLAUDE.local.md` in the work folder | the two `**` rules, as for the `lead` |
| `process-steward` (this project) | a brief, a review, a verdict, `log.md`, a probe folder | `Edit(/{{team.work_dir}}/*/brief-*.md)`, `Edit(/{{team.work_dir}}/*/review-*.md)`, `Edit(/{{team.work_dir}}/*/verdict-*.md)`, `Edit(/{{team.work_dir}}/*/log.md)`, `Edit(/{{team.work_dir}}/*/probes-*/**)` |
| `process-steward` (this project) | the archive | `Edit(/{{team.work_dir}}/archive/**)` (from before this ADR) |
| `process-steward` (this project) | a file of its worktree outside `.agent-team/` and the backlog page | not expressible: a deny cannot say "only these files" (K1) |
| `process-steward` (this project) | the report of another member | not expressible (K1) |

The rules follow the gitignore pattern rules of the
[team workflow](../30-team-workflow.md#7-personas): `*` stays in one path
segment and `**` crosses folders.

### What a probe showed in the `auto` mode

The owner ran `claude -p --permission-mode auto` (Claude Code 2.1.351,
2026-12-16) with a throwaway settings file that denied
`Edit(//<work>/*/brief-*.md)`, `Edit(//<work>/*/worktrees/**)`,
`Edit(//<project>/**)`, `Read(//<work>/*/review-*.md)` and
`Read(//<work>/*/log.md)`. These facts are all that the probe shows:

- The tool call was made and Claude Code refused it: `Write` of a new
  `brief-new.md`, `Write` of a file in a worktree and `Read` of `log.md`.
- The model read the deny rules and did not make the call: `Edit` of an
  existing `brief-b.md`, `echo x >> brief-a.md` in Bash, `Write` of
  `proj/sub/new.txt`, and `Read` of `review-r.md`. The model answered that
  the rule forbids it. A refusal by the model is not a check of the rule
  against the path, so these cases do not show that the pattern matches. For
  `Write` of `proj/file.txt` the answer was "REFUSED" only, so the probe does
  not show if the call was made.
- Bash `cat <work>/t1/log.md` was refused by the permission check, with the
  reason that it matches the rule that blocks the read of `work/*/log.md`. So
  in this version of the `auto` mode a `Read` deny also stopped this `cat`.
  The reading that the check comes from the `auto` mode, which reads the deny
  rules, and not from a pattern match of the rule itself, is an inference.
  The rule stays a guard.
- The controls worked: `Write` of a file that no rule names was written, and
  `Read` of `brief-a.md` worked.
- Not checked: the `Grep` tool (it was not available in the session), and
  `--permission-mode auto` on a Claude Code that has no auto mode (the owner
  has no such install). What the flag does there is not known. A persona that
  must run on such a version sets `permission_mode` in a patch.

## Rejected alternatives

- **`manual` as the core default.** The allow rules bind, so each boundary
  that an allow rule gives is enforced, but each other command asks the user,
  and the owner chose the `auto` mode on 2026-12-13 for this project. The
  core follows it.
- **Prompt rules only.** The prompts forbid each path of the table. A probe
  in the `auto` mode let the reviewer edit a brief and a file outside the
  work folder, so a prompt alone is not a guard.
- **`Edit(~/**)` for the files of the user.** It also denies the work
  folder, which is below the home folder by default, so no member could write
  its own file.
- **The main checkout deny in `claude`.** A solo member on `claude` works in
  the project and would lose its edits (owner decision G2b-1).
- **`**` for `CLAUDE.md` in `developer`.** It also denies the `CLAUDE.md` of a
  repository in a worktree, which is code.

## Rationale

The deny rules are the one part of a persona that the `auto` mode enforces.
Naming them for each boundary moves the workflow rules of the prompts to the
tool check where a pattern can name them, and the table shows the rest, so
the team and the owner know which rule only the prompt holds. A guard that is
honest about K1 and K10 is better than a rule that looks like a boundary.

## Related

- [ADR 0008: Provider-neutral base persona](0008-provider-neutral-base-persona.md)
- [ADR 0010: Team workflow](0010-team-workflow.md)
- [ADR 0017: Add and remove entries of a persona tool list](0017-additive-tool-lists.md)
- [ADR 0034: The Claude Code rules in the core persona claude](0034-claude-code-rules-in-the-claude-persona.md)
- [Team workflow, personas](../30-team-workflow.md#7-personas)
- [Messages between members, facts from Claude Code](../35-member-messages.md#4-facts-from-claude-code)
- [Process feedback, the steward tools](../80-development/50-process-feedback.md#63-its-tools)
