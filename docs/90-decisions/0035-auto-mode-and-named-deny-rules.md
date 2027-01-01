# ADR 0035: The auto mode and named deny rules in the core

- Status: Accepted; amended by [ADR 0041](0041-built-in-plugins-that-stay-on.md) (the files that members must not edit), [ADR 0044](0044-guard-hook-and-member-boundary.md) (the Claude config folder that `CLAUDE_CONFIG_DIR` names), [ADR 0047](0047-subfolders-of-a-task-folder.md) (the deny rules of the task files), [ADR 0049](0049-merge-gate-in-core.md) (the rules for `findings.md`, and the removal of a probe folder), [ADR 0052](0052-task-cleanup-command.md) (the deny rules for the command and for the archive), [ADR 0053](0053-start-and-stop.md) (two `Read` deny rules, and an allow rule of the lead), [ADR 0065](0065-an-architect-writes-the-design.md) (the boundaries of the core architect)
- Date: 2026-12-16
- Amends: [ADR 0008](0008-provider-neutral-base-persona.md) (the permission
  mode and the tool lists of `claude`),
  [ADR 0010](0010-team-workflow.md) (the tool lists of the core personas, and
  the questions that the `manual` mode asks), [ADR 0017](0017-additive-tool-lists.md)
  (the deny lists of the core `lead` and `reviewer`),
  [ADR 0013](0013-lead-runs-plain-git.md) (the question that a git command
  with `-C` asks is a fact of the `manual` mode),
  [ADR 0014](0014-member-messages.md) (the error for a project root with a
  glob character comes also with a tool rule that holds the root, not only
  with the message rules),
  [ADR 0034](0034-claude-code-rules-in-the-claude-persona.md) (the Claude
  Code behavior text and the file writes text of the prompt of `claude`)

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
  command, because a rule may stop that command (probe rows L1 and N1
  refused a `cp -R`, and the cause is an inference, see round 3). The limit
  stays a prompt rule, and the table marks it. The rule dropped the
  worktree denies of `lead`, `reviewer` and `adversarial-reviewer` and the
  probe folder deny of `lead`, and it changed the `CLAUDE.md` rules (see the
  table). The owner read "the workflow" as the steps of the documented
  workflow (the fragments, the prompts and the lead trial rules), and not
  any command that a member might run (owner decision G2b-20, 2026-12-16).
  So the `reviewer` keeps `Edit(/{{team.work_dir}}/*/probes-*/**)`.
- **The step table (owner decision G2b-32).** The table
  [Documented Bash steps and the deny rules](#documented-bash-steps-and-the-deny-rules)
  lists each documented Bash step of each member, the deny rules that it
  comes near, and its probe row: ran, refused, or not probed. A deny rule
  stays only where no documented step that comes near it is refused or not
  probed. A rule that such a step comes near is dropped, and the boundary
  table marks the limit as a prompt rule. A step comes near a rule when its
  command line names a path that the rule names, or the program writes such a
  path by design (`.git` for git, build output for `make`). This is the
  reading of the owner (owner decision G2b-35). The `.git` rules stay on a
  named exception (G2b-33). `Edit(/{{repo.path}}/**)` stays in the four
  members that keep it, because `git add`, `git commit`, `git fetch` and
  `git rebase` ran in a worktree under it (G2b-34, probe rows G1 to G4). A
  live test of the steps is the
  [backlog row for the Bash steps under the deny rules](../80-development/40-backlog.md#open-items).
- **The `.git` rules stay (owner decision G2b-33).** This is an exception
  to G2b-6. `git worktree add`, `git worktree remove` and `git rebase` write
  `.git` and ran under `Edit(**/.git)` and `Edit(**/.git/**)` (rows L3, L5
  and N3), and so did `git add`, `git commit` and `git fetch` (rows G1 to
  G3, with `Edit(/<P>/**)` denied too). The reason to keep the
  rules is the git config hooks of [ADR 0010](0010-team-workflow.md).
- **No "only this file" (K1).** A deny wins over an allow, so a deny cannot
  say "only my own file". The files of another member of the same kind
  (`report-*.md` for the developer, `review-*.md` for a reviewer,
  `verdict-*.md` and `probes-*/` for an adversarial reviewer) match the
  pattern of the own file too, so no rule names them.
- **Team rules, not `claude` rules.** The main checkout deny
  `Edit(/{{repo.path}}/**)` is in `developer`, `reviewer` and
  `adversarial-reviewer`, and in `process-steward` of this project. A solo
  member on `claude` works in the project and keeps its edits. The rules for
  the files of the user are in `claude`, next to the two git config rules.
- **Two build errors guard the rule that holds the project root (owner
  decisions G2b-39, G2b-41 and G2b-44).** A rule such as
  `Edit(/{{repo.path}}/**)`
  holds the project root in a glob. A member has a tool rule that holds the
  root when the root text is in any resolved allow or deny rule of the member
  (persona, capability, team or member layer), after the variables are
  filled. A root that is a prefix of a longer path in a rule counts (owner
  decision G2b-44). A project root with `*`, `?`, `[`, `]` or
  `\` changes the meaning of the glob, and no deny would name the main
  checkout. The build then fails with `ErrRootChar` when a member has a tool
  rule that holds the root, and not only when it has recipients
  ([ADR 0014](0014-member-messages.md)). The same rule can name each file of
  a work root at or below the project root, and the member could not write its
  own files. The build then fails with `ErrWorkRootInRoot` when a member has
  such a rule that holds the root outside the work root. The check does not
  read the rule, so it also fails for an allow rule, and the message says only
  that the rule holds the project root (owner decision G2b-45). The default data
  folder is below the project root when the project is the home folder.
- **No main checkout deny in `lead`, for now (owner decision G2b-31).** The
  lead copies the `.codegraph/` index from the main checkout into each new
  worktree with `cp -R` ([code search fragment](../../library/fragments/codegraph.md)).
  Claude Code refused that command under `Edit(/<P>/**)` (probe row N1) and
  ran it with no rules (row N1c). The drop lasts until the orchestrator
  prepares the index of each worktree before it launches the lead, as the
  [backlog row for the index](../80-development/40-backlog.md#open-items)
  says. Then `Edit(/{{repo.path}}/**)` returns to `lead`. The owner noted
  that the code search session start hook does not fire properly for the
  lead, and that the orchestrator would prepare the index before the lead
  starts. The lead keeps the prompt rule: no edit outside the work folder.
- **User files.** `claude` also denies `Edit(~/.claude/**)`,
  `Edit(~/.claude.json)` and the shell start files `Edit(~/.bashrc)`,
  `Edit(~/.bash_profile)`, `Edit(~/.profile)`, `Edit(~/.zshenv)`,
  `Edit(~/.zprofile)` and `Edit(~/.zshrc)`. A rule `Edit(~/**)` is not
  possible, because the work folder is below the home folder by default. The
  two Claude config rules name the default folder `~/.claude/` only. The
  launch script keeps `CLAUDE_CONFIG_DIR`, and a persona cannot name the
  folder that it holds, so the guard does not hold when the variable is set
  (owner decision G2b-27, probe row N4). A build rule would be a design
  change: see the
  [backlog row for the Claude config folder](../80-development/40-backlog.md#open-items).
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
  `manual` permission mode". In the `auto` mode, a `git -C` command, a
  command with a variable and `cd '<folder>' && git status --short` ran with
  no deny rule set (rows Q1, Q2 and N5), so the reason of the prompt rules
  for `git -C` and for variables (the question) does not hold in the `auto`
  mode. The owner kept both prompt rules for the `auto`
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
| each core persona | the git config and a `.git` path | `Edit(**/.git)`, `Edit(**/.git/**)`, `Edit(~/.gitconfig)`, `Edit(~/.config/git/**)` (`claude`, from ADR 0010). Kept as a named exception to G2b-6 (G2b-33): older than this ADR, and not changed by it. The git commands of the workflow write `.git` (`git fetch`, `git worktree add`, `git worktree remove`, `git rebase`, `git commit`). `git worktree add`, `git worktree remove` and `git rebase` ran under the two `.git` rules (rows L3, L5 and N3). The `git commit` of this task ran in the `auto` mode with them denied |
| each core persona | `git diff --output` and the like | `Bash(git * --output*)` (`claude`) |
| each core persona | the default Claude config folder and the shell start files of the user | `claude`: `Edit(~/.claude/**)`, `Edit(~/.claude.json)`, `Edit(~/.bashrc)`, `Edit(~/.bash_profile)`, `Edit(~/.profile)`, `Edit(~/.zshenv)`, `Edit(~/.zprofile)`, `Edit(~/.zshrc)` |
| each core persona | the Claude config folder that `CLAUDE_CONFIG_DIR` names (this project's runs set it to `~/.claude-personal`) | not expressible: the persona does not know the folder, and the launch script keeps the variable. Probe row N4 wrote a file there under the eight rules above (owner decision G2b-27). Backlog row: a build rule for the folder |
| each core persona | each other file of the user | not expressible: no `Edit(~/**)`, because the work folder is below the home folder; a deny cannot exclude it |
| each core persona | a file outside the work folder and the main checkout, for example another repository | not expressible: a deny cannot say "only inside the work folder" |
| each core persona | a file that a command writes itself (`cp`, `sed -i`, a script) | not expressible: a deny refuses the file tools and a redirection, not the program (K10) |
| each core persona | the session folder, and `.claude/settings.json` and `.claude/settings.local.json` of the project and of each worktree | the build adds `Edit` rules for a member that can send messages (`internal/claude/claude.go:253-262`, [Messages between members](../35-member-messages.md#7-generated-output)); no rule of this ADR. Open question: `git worktree add` of a project that commits `.claude/settings.json` checks it out into the worktree path of the build rule (below) |
| `developer`, `reviewer`, `adversarial-reviewer` | an edit in the main checkout | `Edit(/{{repo.path}}/**)` in each of the three personas; not in `claude` (owner decision G2b-1). Kept (G2b-31, G2b-34): the steps of the three write `<P>/.git` only, and `git add`, `git commit`, `git fetch` and `git rebase` ran under the rule (rows G1 to G4, checked below) |
| `lead` | an edit in the main checkout | prompt rule only. Dropped for now (G2b-31), step of the lead: `cp -R` of `.codegraph/` from the main checkout, which row N1 refused under the rule (row N1c ran it with no rules). Dropped rule: `Edit(/{{repo.path}}/**)`. It returns when the orchestrator prepares the index of each worktree (backlog row) |
| `lead`, `developer`, `reviewer`, `adversarial-reviewer` | a `CLAUDE.md` or `CLAUDE.local.md` above a worktree | `Edit(/{{team.work_dir}}/CLAUDE.md)`, `Edit(/{{team.work_dir}}/CLAUDE.local.md)`, `Edit(/{{team.work_dir}}/*/CLAUDE.md)`, `Edit(/{{team.work_dir}}/*/CLAUDE.local.md)`, `Edit(/{{team.work_dir}}/*/worktrees/CLAUDE.md)` and `Edit(/{{team.work_dir}}/*/worktrees/CLAUDE.local.md)`. Kept in this form. The rules do not use `**`, which also names the worktree files and a copy of a repo in a probe folder: the developer changes the `CLAUDE.md` of a repository in a worktree, `git worktree add` of the lead writes it, and a probe copy holds one |
| `lead`, `developer`, `reviewer`, `adversarial-reviewer` | a `CLAUDE.md` in another folder of a task folder | not expressible: a pattern cannot say "not in `worktrees/`" |
| `lead` | a file in a worktree (it writes no code) | prompt rule only. Dropped (G2b-6), steps of the lead that write there: `git worktree add`, `cp -R` of `.codegraph/`, `codegraph sync`, `make tools`. Dropped rule: `Edit(/{{team.work_dir}}/*/worktrees/**)` |
| `lead` | a probe folder of the adversarial reviewer | prompt rule only. Dropped (G2b-6), step of the lead: the cleanup copies the files of a probe folder to the archive and deletes the folder with `find -delete`. Dropped rule: `Edit(/{{team.work_dir}}/*/probes-*/**)` |
| `lead` | a file outside the work folder | not expressible (as above) |
| `developer` | a brief, a review, a verdict, `log.md`, a probe folder | `Edit(/{{team.work_dir}}/*/brief-*.md)`, `Edit(/{{team.work_dir}}/*/review-*.md)`, `Edit(/{{team.work_dir}}/*/verdict-*.md)`, `Edit(/{{team.work_dir}}/*/log.md)`, `Edit(/{{team.work_dir}}/*/probes-*/**)`. Kept: no step of the developer writes these with a command (its command output goes to the scratchpad) |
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
| `process-steward` (this project) | a `CLAUDE.md` or `CLAUDE.local.md` above a worktree | the six rules of the four core personas (owner decision G2b-28). The earlier `**` rules named a `CLAUDE.md` that the git workflow of the steward writes: its rebase rewrites each tracked file that changed upstream, also `worktrees/<repo>/CLAUDE.md` (the steward has the git workflow through `base`). G2b-6 forbids a deny on a path that a documented step writes; row N3 ran a rebase under the `**` rule, so no probe shows that the rule stops it |
| `process-steward` (this project) | a `CLAUDE.md` in another folder of a task folder | not expressible, as for the four core personas |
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

So the refusal of `cp -R` (row L1) and of `cat` (round 1 row r4) went with
a deny rule, and `make`, `find -delete` and `git worktree` ran (L2 to L5, V1).
Which command a rule stops is not predictable. This is wider than K10, which
says that a deny rule does not stop a command that writes the file itself.
The cause of the L1 refusal is an inference: its result names no rule, and
the command also read from `<P>`, which `Edit(/<P>/**)` of the same settings
names. Row r4 names its rule.

### What probe round 3 showed in the `auto` mode

The owner ran a third probe on 2026-12-16 (Claude Code 2.1.351, the method of
round 2). The script is `g2b-owner-probes-3.sh` and its output is
`owner-probes-g2b-3.txt` in the task folder. The rows are copied here.
`<S>` is the temp folder, `<P>` the project, `<W>` the work folder and `<R>`
a repo in `<W>/t1/worktrees/`. These facts are all that the probe shows:

- **N1, refused.** With the rules of the `lead` at `0ce57291` (`Edit(/<P>/**)`,
  the two `.git` rules and the six `CLAUDE.md` rules; no worktree deny), the
  Bash command `cp -R '<P>/.codegraph-src' '<R>/.codegraph'`, run from `<P>`,
  got "Permission to use Bash with command cp -R ... has been denied".
- **N1c, ran.** The same command with no rules ran. So the `cp -R` was refused
  with no worktree deny, and ran with no rules. The rule that caused the
  refusal is still an inference: `Edit(/<P>/**)` is the only rule that names
  the source, and `cp` only reads there.
- **N2, refused by the tool.** `Write` of `<P>/file.txt` under
  `Edit(/<P>/**)`: "File is in a directory that is denied by your permission
  settings".
- **N3, ran.** In a clone at `<R>`, with `Edit(/<W>/**/CLAUDE.md)`,
  `Edit(/<W>/**/CLAUDE.local.md)` and the two `.git` rules denied,
  `git rebase origin/main` ("Successfully rebased and updated
  refs/heads/main") rewrote the tracked `CLAUDE.md` to the upstream text.
- **N4, ran.** With the eight user file rules of `claude`, `Write` of a new
  file in `$CLAUDE_CONFIG_DIR` (`~/.claude-personal`) succeeded. The owner
  removed the file.
- **N5, ran.** `cd '<P>' && git status --short` ran in the `auto` mode with
  no rules, from `<S>`.

### What probe round 4 showed in the `auto` mode

The owner ran a fourth probe (Claude Code 2.1.351, the method of round 2).
The script is `g2b-owner-probes-4.sh` and its output is
`owner-probes-g2b-4.txt` in the task folder. The rows are copied here. `<W>`
is the work folder and `<P>` a clone. The worktree `<W>/t1/worktrees/proj` of
`<P>` keeps its git data in `<P>/.git`. The settings deny `Edit(/<P>/**)`,
`Edit(**/.git)`, `Edit(**/.git/**)` and `Edit(/<W>/*/brief-*.md)`, and each
run starts in the worktree. These facts are all that the probe shows: one
clone, one worktree, one version.

- **G1, ran.** `git add new.txt` printed "(Bash completed with no output)".
- **G2, ran.** `git -c user.name=p -c user.email=p@example.invalid commit -m probe`
  printed `[task/t1 fd86f1f] probe`, and HEAD moved from `59b5ced` to
  `7ff2501` by the end of the run.
- **G3, ran.** `git fetch` printed `59b5ced..86c8eb9  main -> origin/main`.
- **G4, ran.** `git -c ... rebase origin/main` printed "Successfully rebased
  and updated refs/heads/task/t1.", and the file of the upstream commit was
  present.

### Documented Bash steps and the deny rules

The rule of owner decision G2b-32 needs each documented Bash step checked
against the deny rules. The steps are the commands that the sources name:
`library/fragments/git-workflow.md`, `codegraph.md` and `work-folder.md`, the
prompts of the personas, `CLAUDE.md` of this repository, and for this
repository `lead-trial.yaml` rules 8, 13, 14, 19 and 20. "Comes near" has the
meaning of owner decision G2b-35, in the Decision section. The table lists
each step and rule pair. It does not list `make hooks`: it is a one-time setup
step of the user, not a step of a member (owner decision G2b-36). It runs
`git config core.hooksPath .githooks` (`Makefile:115-116`), and in a worktree
`git config --show-origin --get core.hooksPath` printed the `.git/config` of
the main checkout, so the value is already set in the shared config. The deny
rules do not change. A reading of a file is not a probe, so a step with no
row of a probe is "not probed". `<P>` is the main checkout.

| Member | Step | Rules it comes near | Probe | Result |
|---|---|---|---|---|
| `lead` | `cp -R '<P>/.codegraph' '<R>/.codegraph'` | `Edit(/<P>/**)` | N1 refused, N1c ran, L1 refused | Rule dropped from `lead` (G2b-31) |
| `lead` | `git worktree add`, `git worktree remove` | `.git` rules, `Edit(/<P>/**)` (git writes `<P>/.git/worktrees/`) | L3, L5 ran (both rules set) | `.git` rules kept (G2b-33); no other rule left |
| `lead` | `git fetch` in `<P>`, `git worktree prune`, `git push` and `git switch --detach` from its worktree | `.git` rules, `Edit(/<P>/**)` | G3 ran `git fetch` in a worktree; the others not probed (the same write as L3 and L5) | `.git` rules kept (G2b-33) |
| `lead` | `git archive origin/main scripts \| tar -x -C '<scratch>'`, `sh '<scratch>/scripts/check-commit.sh' <sha>`, `git rev-parse`, `git log`, `git show` in `<P>` | `Edit(/<P>/**)` | not probed | No rule left (G2b-31) |
| `lead` | `codegraph sync '<R>'`, `make tools`, `make test`, `make mdlint` in a worktree | none after the worktree deny was dropped | L2 and V1 ran (`make` under that deny); `codegraph sync` and `make mdlint` not probed | No rule left |
| `lead` | cleanup: `cp` of files to the archive, `cmp`, `ls -A`, `find`, `find -delete` on a probe folder, `rm -f`, `rmdir` | none after the probe folder deny was dropped | L4 ran (`find -delete` under that deny) | No rule left |
| `developer`, `reviewer`, `adversarial-reviewer`, `process-steward` | `git add`, `git commit`, `git fetch`, `git rebase` in the worktree of the member | `.git` rules; `Edit(/<P>/**)` (git writes `<P>/.git/objects/` and `<P>/.git/worktrees/`) | G1, G2, G3 and G4 ran with both rules set; N3 ran `git rebase` under the `.git` rules; `git commit` of this task ran | `.git` rules kept (G2b-33). `Edit(/<P>/**)` kept (G2b-34) |
| `developer`, `reviewer`, `adversarial-reviewer`, `process-steward` | `make tools`, `make test`, `make lint`, `make check`, `make mdlint`, `agent-team lock`, `agent-team validate`, `agent-team explain`, `codegraph sync '<worktree>'` in the worktree | none: the worktree deny of the reviewers was dropped, and no other rule names a worktree path | V1 ran (`make test` under a worktree deny) | No rule near |
| `developer`, `reviewer`, `adversarial-reviewer`, `process-steward` | `git rebase` writes `worktrees/<repo>/CLAUDE.md` | the six `CLAUDE.md` rules do not name it | D1 ran (`Write` of that path under the six rules of `developer`); N3 ran (a `**` rule that did name it) | Six rules kept |
| `adversarial-reviewer` | `git archive <tip> \| tar -x -C '<copy>'`, `git init`, `git add`, `make tools`, `make test` in `<copy>` in `probes-<member>/` | none: no rule names its own probe folder (K1), and the six rules do not name `probes-<member>/copy/CLAUDE.md` (`TestNoDenyRuleNamesAWorktreeFile`) | not probed | No rule near |
| `reviewer` | runs probes in a copy of a worktree (`reviewer-trial.yaml`, fragment `probes-no-cleanup.md`); the documents name no folder for the copy | `Edit(/{{team.work_dir}}/*/probes-*/**)`, if the copy is in `probes-<member>/` | not probed | Kept (G2b-20) |
| `process-steward` | `openssl rand -hex 3`, `make test`, `go run ./cmd/agent-team validate`, `explain` (its `git add` and `git commit` are in the git row above) | none | not probed | No rule near |
| `process-steward` | reads the archive with the file tools (no documented command; a member may use `cat` or `ls`) | `Edit(/{{team.work_dir}}/archive/**)` | not probed (row r4 refused a `cat` under a `Read` deny) | Kept (see "Not settled") |

No documented step of a member comes near these rules, so each stays: `Agent`,
`Bash(git * --output*)`, `Edit(~/.gitconfig)`, `Edit(~/.config/git/**)`, the
eight user file rules, the task file rules of each member (`brief-*`,
`report-*`, `review-*`, `verdict-*`, `log.md`; `probes-*` is in the row of the
reviewer), and the two `Read` rules of the adversarial reviewer. The last two
are guards of the prompt: its prompt forbids reading a review or `log.md`.

The only drop of the table is `Edit(/{{repo.path}}/**)` of `lead`, which
G2b-31 decided before the table. Each other pair is a git write that G2b-33
or G2b-34 keeps, or a step that no rule names. The cost if this is wrong is a
refused step that stops a member in the `auto` mode. The live test of the
backlog row would find it, and the steps marked "not probed" are the reason
for that test.

### Not settled

These are open questions for the owner. Each one is a reading, not a probe.

- The build rules `Edit(/<work root>/*/worktrees/*/.claude/settings.json)`
  and `settings.local.json` (`internal/claude/claude.go:253-262`) apply to
  each member with recipients. This repository tracks no
  `.claude/settings.json` (`git show task/2026-12-16-backport-g2b:.claude/settings.json`
  printed "fatal: path '.claude/settings.json' does not exist in
  'task/2026-12-16-backport-g2b'"). A project
  that commits one gets it in the worktree path of the build rule when the
  lead runs `git worktree add`. A probe that refused a `cp -R` into a
  worktree (rows L1 and N1) also denied the main checkout, the source of the
  copy, so whether a rule that names only a worktree path stops it is not
  known. The
  [backlog row for a live test](../80-development/40-backlog.md#open-items)
  names this case. This ADR leaves the build code as it is.
- `Edit(/{{team.work_dir}}/archive/**)` of `process-steward`. The steward
  reads the archive, and no documented command does it. If it reads a file
  with `cat`, the check of the `auto` mode may refuse it as it refused a
  `cat` under a `Read` deny (row r4). No probe ran that under an `Edit` deny.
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
  `adversarial-reviewer`.** No deny names a path that a documented step
  writes, because which command a rule stops cannot be predicted (owner
  decision G2b-6).
- **A deny rule for the folder that `CLAUDE_CONFIG_DIR` names.** A persona
  cannot name it. A rule from the build would depend on the environment of
  the user at build time, which is a design change (owner decision G2b-27, the
  backlog row for the Claude config folder).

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
  (owner decision G2b-7), the index of each worktree prepared by the
  orchestrator (G2b-31), the Claude config folder (G2b-27) and the live test
  of the Bash steps (G2b-32), all in the same backlog section
- [Team workflow, personas](../30-team-workflow.md#7-personas)
- [Messages between members, facts from Claude Code](../35-member-messages.md#4-facts-from-claude-code)
- [Process feedback, the steward tools](../80-development/50-process-feedback.md#63-its-tools)
