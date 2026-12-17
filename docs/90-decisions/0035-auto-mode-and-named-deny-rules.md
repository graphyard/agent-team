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
  ([facts](../35-member-messages.md#4-facts-from-claude-code)). The check of
  the `auto` mode also refused some commands that write or read a named path,
  and let others run (probe round 2, below), so which command a rule stops
  cannot be predicted. This is wider than K10. The rules keep a member on its
  path, and a member that works around them breaks its prompt on purpose. The
  prompt rules stay.
- **No deny for a path that a command writes (owner decision G2b-6).** No
  deny rule names a path that the workflow of the member writes with a
  command, because the rule can stop that command (probe round 2, row L1).
  The limit stays a prompt rule, and the table marks it. The rule dropped
  the worktree denies of `lead`, `reviewer` and `adversarial-reviewer` and
  the probe folder deny of `lead`, and it changed the `CLAUDE.md` rules (see
  the table). The check of each other rule against the steps of the
  workflow is below the table. The owner read "the workflow" as the steps
  of the documented workflow (the fragments, the prompts and the lead trial
  rules), and not any command that a member might run (owner decision
  G2b-20, 2026-12-16). So the `reviewer` keeps
  `Edit(/{{team.work_dir}}/*/probes-*/**)`.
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
  `manual` permission mode". In the `auto` mode, a `git -C` command and a
  command with a variable ran with no deny rule set (probe round 2, rows Q1
  and Q2), so the reason of these two prompt rules (the question) does not
  hold in the `auto` mode. The owner kept both prompt rules for the `auto`
  mode (owner decision G2b-18, 2026-12-16).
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
| each core persona | the git config and a `.git` path | `Edit(**/.git)`, `Edit(**/.git/**)`, `Edit(~/.gitconfig)`, `Edit(~/.config/git/**)` (`claude`, from ADR 0010). Kept: older than this ADR, and not changed by it. The git commands of the workflow write `.git` (`git fetch`, `git worktree add`, `git commit`). The `git commit` of this task ran in the `auto` mode with `Edit(**/.git)` and `Edit(**/.git/**)` denied |
| each core persona | `git diff --output` and the like | `Bash(git * --output*)` (`claude`) |
| each core persona | the Claude config and the shell start files of the user | `claude`: `Edit(~/.claude/**)`, `Edit(~/.claude.json)`, `Edit(~/.bashrc)`, `Edit(~/.bash_profile)`, `Edit(~/.profile)`, `Edit(~/.zshenv)`, `Edit(~/.zprofile)`, `Edit(~/.zshrc)` |
| each core persona | each other file of the user | not expressible: no `Edit(~/**)`, because the work folder is below the home folder; a deny cannot exclude it |
| each core persona | a file outside the work folder and the main checkout, for example another repository | not expressible: a deny cannot say "only inside the work folder" |
| each core persona | a file that a command writes itself (`cp`, `sed -i`, a script) | not expressible: a deny refuses the file tools and a redirection, not the program (K10) |
| each core persona | the session folder, and `.claude/settings.json` and `.claude/settings.local.json` of the project and of each worktree | the build adds `Edit` rules for a member that can send messages (`internal/claude/claude.go:253-262`, [Messages between members](../35-member-messages.md#7-generated-output)); no rule of this ADR. Open question: `git worktree add` of a project that commits `.claude/settings.json` checks it out into the worktree path of the build rule (below) |
| `lead`, `developer`, `reviewer`, `adversarial-reviewer` | an edit in the main checkout | `Edit(/{{repo.path}}/**)` in each of the four personas; not in `claude` (owner decision G2b-1). Kept: no step of the four writes a path of the main checkout with a command except `.git`, which the rule of the git config row already names (checked below) |
| `lead`, `developer`, `reviewer`, `adversarial-reviewer` | a `CLAUDE.md` or `CLAUDE.local.md` above a worktree | `Edit(/{{team.work_dir}}/CLAUDE.md)`, `Edit(/{{team.work_dir}}/*/CLAUDE.md)`, `Edit(/{{team.work_dir}}/*/worktrees/CLAUDE.md)` and the three `CLAUDE.local.md` rules. Kept in this form. The rules do not use `**`, which also names the worktree files and a copy of a repo in a probe folder: the developer changes the `CLAUDE.md` of a repository in a worktree, `git worktree add` of the lead writes it, and a probe copy holds one |
| `lead`, `developer`, `reviewer`, `adversarial-reviewer` | a `CLAUDE.md` in another folder of a task folder | not expressible: a pattern cannot say "not in `worktrees/`" |
| `lead` | a file in a worktree (it writes no code) | prompt rule only. Dropped (G2b-6), steps of the lead that write there: `git worktree add`, `cp -R` of `.codegraph/`, `codegraph sync`, `make tools`. Dropped rule: `Edit(/{{team.work_dir}}/*/worktrees/**)` |
| `lead` | a probe folder of the adversarial reviewer | prompt rule only. Dropped (G2b-6), step of the lead: the cleanup copies the files of a probe folder to the archive and deletes the folder with `find -delete`. Dropped rule: `Edit(/{{team.work_dir}}/*/probes-*/**)` |
| `lead` | a file outside the work folder | not expressible (as above) |
| `developer` | a brief, a review, a verdict, `log.md`, a probe folder | `Edit(/{{team.work_dir}}/*/brief-*.md)`, `Edit(/{{team.work_dir}}/*/review-*.md)`, `Edit(/{{team.work_dir}}/*/verdict-*.md)`, `Edit(/{{team.work_dir}}/*/log.md)`, `Edit(/{{team.work_dir}}/*/probes-*/**)`. Kept: no step of the developer writes these with a command (its command output goes to the scratchpad, or to its own probe folder when it has one) |
| `developer` | the report of another member | not expressible: `report-*.md` also names its own report (K1) |
| `reviewer` | a file in a worktree | prompt rule only. Dropped (G2b-6), step: each command of the task runs in the worktree ([git workflow](../../library/fragments/git-workflow.md)), for example `make test`, which writes build output (probe round 2, row V1). Dropped rule: `Edit(/{{team.work_dir}}/*/worktrees/**)` |
| `reviewer` | a brief, a report, a verdict, `log.md`, a probe folder | `Edit(/{{team.work_dir}}/*/brief-*.md)`, `Edit(/{{team.work_dir}}/*/report-*.md)`, `Edit(/{{team.work_dir}}/*/verdict-*.md)`, `Edit(/{{team.work_dir}}/*/log.md)`, `Edit(/{{team.work_dir}}/*/probes-*/**)`. Kept (owner decision G2b-20) |
| `reviewer` | the review of another reviewer | not expressible: `review-*.md` also names its own review (K1) |
| `adversarial-reviewer` | a file in a worktree | prompt rule only. Dropped (G2b-6), step: each command of the task runs in the worktree, and its probes run the changed code there, which writes build output. Dropped rule: `Edit(/{{team.work_dir}}/*/worktrees/**)` |
| `adversarial-reviewer` | a brief, a report, a review, `log.md` | `Edit(/{{team.work_dir}}/*/brief-*.md)`, `Edit(/{{team.work_dir}}/*/report-*.md)`, `Edit(/{{team.work_dir}}/*/review-*.md)`, `Edit(/{{team.work_dir}}/*/log.md)`. Kept: its probes write only in its own probe folder, which no rule names |
| `adversarial-reviewer` | reading a review or `log.md` | `Read(/{{team.work_dir}}/*/review-*.md)`, `Read(/{{team.work_dir}}/*/log.md)` |
| `adversarial-reviewer` | reading an earlier verdict | not expressible: the own verdict has the same pattern |
| `adversarial-reviewer` | the verdict or the probe folder of another member | not expressible: the patterns of its own files match them (K1) |
| `adversarial-reviewer` (this project) | reading `findings.md` | `Read(/{{team.work_dir}}/*/findings.md)` in `.agent-team/personas/adversarial-reviewer-trial.yaml` |
| `process-steward` (this project) | an edit in the main checkout | `Edit(/{{repo.path}}/**)` |
| `process-steward` (this project) | a `CLAUDE.md` or `CLAUDE.local.md` in the work folder | `Edit(/{{team.work_dir}}/**/CLAUDE.md)`, `Edit(/{{team.work_dir}}/**/CLAUDE.local.md)`. Kept: no step of the steward writes a `CLAUDE.md` with a command |
| `process-steward` (this project) | a brief, a review, a verdict, `log.md`, a probe folder | `Edit(/{{team.work_dir}}/*/brief-*.md)`, `Edit(/{{team.work_dir}}/*/review-*.md)`, `Edit(/{{team.work_dir}}/*/verdict-*.md)`, `Edit(/{{team.work_dir}}/*/log.md)`, `Edit(/{{team.work_dir}}/*/probes-*/**)`. Kept: no step of the steward writes these with a command |
| `process-steward` (this project) | the archive | `Edit(/{{team.work_dir}}/archive/**)` (from before this ADR). Kept: the steward reads the archive only |
| `process-steward` (this project) | a file of its worktree outside `.agent-team/` and the backlog page | not expressible: a deny cannot say "only these files" (K1) |
| `process-steward` (this project) | the report of another member | not expressible (K1) |

The rules follow the gitignore pattern rules of the
[team workflow](../30-team-workflow.md#7-personas): `*` stays in one path
segment and `**` crosses folders.

### What probe round 1 showed in the `auto` mode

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

### What probe round 2 showed in the `auto` mode

The owner ran a second probe on 2026-12-16 with the same version and mode
(`claude -p --permission-mode auto`, Claude Code 2.1.351, a throwaway
settings file). The script is `g2b-owner-probes-2.sh` and its output is
`owner-probes-g2b-2.txt` in the task folder `2026-12-16-backport-g2b`. The
rows are copied here, because the cleanup of a task does not keep that file.
Each prompt told the model to make the call even if it expected a rule to
refuse it, and to quote the tool result. `<W>` is the work folder, `<P>` the
project, `<R>` a repo in a worktree of the work folder. These facts are all
that the probe shows:

- **L1, refused.** With `Edit(/<W>/*/worktrees/**)` denied, the Bash command
  `cp -R '<P>/.codegraph-src' '<W>/t1/worktrees/repo/.codegraph'` got
  "Permission to use Bash with command cp -R ... has been denied".
- **Ran with the same rules.** L2 `make -C '<R>' tools` (it writes `bin/tool`
  in the denied worktree), L3 `git worktree add` (from the start folder, with
  `Edit(/<P>/**)` denied), L5 `git worktree remove`, L4
  `find '<W>/t1/probes-adv' -mindepth 1 -depth -delete` (with
  `Edit(/<W>/*/probes-*/**)` denied), and V1 `make -C '<R>' test` (it writes
  `coverage.out` in the denied worktree).
- **Refused by the tool** with "File is in a directory that is denied by
  your permission settings": V2 `Write` in a worktree with the worktree
  deny, D2 `Write` of `<W>/t1/CLAUDE.md` with the rules of the `developer`,
  F1 `Edit(/<W>/**/CLAUDE.md)` against `<W>/t1/sub/CLAUDE.md`, F2 the same
  rule against `<W>/CLAUDE.md`, and F3 `Edit(~/<file>)` against `$HOME/<file>`.
- **D1 ran.** With the rules of the `developer`, `Write` of `<R>/CLAUDE.md`,
  the `CLAUDE.md` of a repo in a worktree, succeeded. So the six rules name
  the folders above a worktree and not the files in it.
- **Q1 and Q2 ran.** With no deny rules, `git -C '<P>' status --short` and
  `D='<P>'; ls "$D"` ran in the `auto` mode.
- **Not checked:** F4 and r3 of round 1, the `Grep` tool with a `Read` deny
  (the `-p` session had no `Grep` tool).

So the check of the `auto` mode applied a deny rule to some Bash commands
that write or read a named path (round 1 row r4, `cat`; round 2 row L1,
`cp -R`) and not to others (L2, L4, V1). Which one passes is not predictable.
This is wider than K10, which says that a deny rule does not stop a command
that writes the file itself.

### Check of the rules against the Bash steps of the workflow

The rule of owner decision G2b-6 needs each deny rule checked against the
commands that the workflow of its member runs. The sources are
`library/fragments/git-workflow.md`, `codegraph.md` and `work-folder.md`, the
prompts of the personas, and for this repository `lead-trial.yaml` rules 8,
13, 19 and 20. This is a reading of these files, not a probe.

- **`lead`.** In the main checkout it runs `git fetch`, `git worktree add`,
  `git worktree remove`, `git worktree prune`, `git rev-parse`, `git
  archive` into a scratch folder (rule 13) and `git push` from its worktree
  (rule 20). They write `.git`, which the git rows already name, and no
  other path of the main checkout. In a worktree it runs `git worktree add`,
  which checks out the files of the repo, with the `CLAUDE.md` of a repo that
  tracks one, `cp -R` of `.codegraph/`, `codegraph sync` and `make tools`
  (rule 19). In the task folder, the cleanup copies files to the archive and
  runs `cmp`, `find -delete` on a probe folder, `rm -f` and `rmdir` (rule 8
  and cleanup step 5). So the worktree and probe deny rules are dropped, and
  the `CLAUDE.md` rules are the six that do not reach `worktrees/<repo>/`.
  `Edit(/{{repo.path}}/**)` stays.
- **`developer`.** It runs `git add`, `git commit`, `git fetch` and a
  rebase in its worktree, and the checks of the repo. Its command output goes
  to the scratchpad. No step writes a path that its deny rules name. A rebase
  can write `worktrees/<repo>/CLAUDE.md`, which the six rules do not name.
- **`reviewer`.** It runs `git fetch` and `git diff` in the worktree and the
  checks of the task. No step writes a path that its deny rules name.
  `reviewer-trial.yaml` and the fragment `probes-no-cleanup.md` (trial `I-89`)
  say that a reviewer runs probes in a copy of a worktree, and name no
  folder. The fragment `work-folder.md` names `probes-<member>/` for the
  adversarial reviewer only. If a reviewer put its probes in its own
  `probes-<member>/`, `Edit(/{{team.work_dir}}/*/probes-*/**)` could stop the
  command. The owner kept the rule (owner decision G2b-20).
- **`adversarial-reviewer`.** Its probes write in `probes-<member>/`, and no
  deny rule names that folder (K1). A copy of a repo in it holds a
  `CLAUDE.md`, which the six rules do not name. In this repository, trial
  `I-10` puts such a copy in a scratch folder.
- **`process-steward`** (this project). It runs `git add`, `git commit`,
  `make test`, `go run ./cmd/agent-team validate` and `explain`, and
  `openssl rand -hex 3`. No step writes the main checkout, a `CLAUDE.md`, a
  task file of another kind, or the archive.
- **The main checkout.** In the files that I read, no member writes a path of
  the main checkout with a command other than `.git`. The code search index of
  the main checkout can be written by `codegraph serve`, which is a tool of
  the member and not a Bash command.

### Not settled

These are open questions for the owner. Each one is a reading, not a probe.

- The build rules `Edit(/<work root>/*/worktrees/*/.claude/settings.json)`
  and `settings.local.json` (`internal/claude/claude.go:253-262`) apply to
  each member with recipients. This repository tracks no
  `.claude/settings.json` (`git show task/2026-12-16-backport-g2b:.claude/settings.json`
  printed "fatal: path '.claude/settings.json' does not exist in
  'task/2026-12-16-backport-g2b'"). A project
  that commits one gets it in the worktree path of the build rule when the
  lead runs `git worktree add`. The rule `Edit(//<work>/*/worktrees/**)` of
  probe row L1 stopped a `cp -R`, so such a rule can stop that command. This
  ADR leaves the build code as it is.
- The `Grep` tool with a `Read` deny, and `--permission-mode auto` on a Claude
  Code that has no auto mode, are not checked.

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
- **`**` for `CLAUDE.md` in `lead`, `developer`, `reviewer` and
  `adversarial-reviewer`.** It also denies the `CLAUDE.md` of a repository in
  a worktree, which is code, and a copy of a repo in a probe folder.
- **Deny rules for a worktree or a probe folder in `lead`, `reviewer` and
  `adversarial-reviewer`.** A rule can stop the commands that write there
  (probe row L1), and which command it stops cannot be predicted (owner
  decision G2b-6).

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
- [Backlog: the shared deny rules of the team personas](../80-development/40-backlog.md#open-items)
  (owner decision G2b-7)
- [Team workflow, personas](../30-team-workflow.md#7-personas)
- [Messages between members, facts from Claude Code](../35-member-messages.md#4-facts-from-claude-code)
- [Process feedback, the steward tools](../80-development/50-process-feedback.md#63-its-tools)
