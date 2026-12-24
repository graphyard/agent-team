# ADR 0010: Team workflow

- Status: Accepted; amended by [ADR 0012](0012-review-files-by-member.md) (the review file, the `Edit` rule of the core `reviewer`, and the landing check), [ADR 0013](0013-lead-runs-plain-git.md) (the git form of the lead), [ADR 0014](0014-member-messages.md) (the deny of `SendMessage` and `ListAgents`, the relay by the user, and the git `--output` deny), [ADR 0016](0016-extra-folders-in-settings.md) (the `--add-dir` of the work root, `CLAUDE_CODE_ADDITIONAL_DIRECTORIES_CLAUDE_MD` and the work root in `trust_paths`), [ADR 0017](0017-additive-tool-lists.md) (the deny lists of the core `lead` and `reviewer`), [ADR 0018](0018-review-rules-in-core.md) (the gate of an open P0 or P1 finding, the proposed follow-up tasks and the owner questions before a landing, the model of the core `reviewer`, and the verdict and probes files in the task folder), [ADR 0033](0033-operating-and-git-rules-in-core.md) (the `cd` rules, the commit message and the checks before a commit), [ADR 0034](0034-claude-code-rules-in-the-claude-persona.md) (the git rules are in `git-workflow.md` only), [ADR 0035](0035-auto-mode-and-named-deny-rules.md) (the deny lists of the core personas, and the `auto` mode as the core default), [ADR 0037](0037-task-file-templates.md) (the task file templates, `task-brief.md` and `status.md` in the work folder, the steps of the lead that use them, and the command `agent-team task check`), [ADR 0039](0039-protocols-between-members.md) (the git rules are no longer in `git-workflow.md` only), [ADR 0040](0040-superpowers-skills-and-test-first.md) (the gates of the core lead, and the approval of the exception "no test can run"), [ADR 0047](0047-subfolders-of-a-task-folder.md) (the allow rule of a report, and the files of a task folder), [ADR 0052](0052-task-cleanup-command.md) (the cleanup of the lead)
- Date: 2026-12-11
- Amends: [ADR 0001](0001-claude-isolation-for-team-members.md) (the
  launch environment: the `CLAUDE.md` files of added folders, the user
  `CLAUDE.md`),
  [ADR 0002](0002-core-tools.md) (the reserved env variables),
  [ADR 0007](0007-core-developer-persona.md) (the git step of the coding
  workflow, the tool lists of the core personas),
  [ADR 0008](0008-provider-neutral-base-persona.md) (the content of
  `base`, the tool lists of the core personas)

## Decision

The owner decided on 2026-12-11 how the members of a core team work
together on a task. The design is in the
[team workflow](../30-team-workflow.md).

- The lead delegates and does not write code. Its prompt gives the
  workflow: create the task folder and the worktrees and write the briefs,
  give each brief to `developer` or `reviewer`, check each report against
  its brief until `review.md` has no open defect, report to the user and
  land the work only when the user asks, and clean up the task.
- The lead keeps `Bash`, which asks the user, so that it can run the tests
  and `git`. It denies `Agent`. It allows `Read`, `Grep`, `Glob`,
  `Skill(plain-english:simple-english)` and one rule,
  `Edit(/{{team.work_dir}}/*/*.md)`. It denies neither a
  bare `Write` nor a bare `Edit`, so each other edit asks the user. It
  denies `Edit(/{{team.work_dir}}/**/CLAUDE.md)` and
  `Edit(/{{team.work_dir}}/**/CLAUDE.local.md)`, because these files in
  the work root load into each member. The prompt forbids these files
  only outside `worktrees/`: a `CLAUDE.md` of a repository in a worktree
  is part of the code, and `developer` can change it.
- `reviewer` allows the tools of `claude` and one rule,
  `Edit(/{{team.work_dir}}/*/review.md)`, so that it writes `review.md`
  and each other edit asks (owner decision of 2026-12-12). It reads the
  diff of the developer, so it must not change a brief, a report or
  `log.md` without a question. It needs no `CLAUDE.md` deny rule. Neither
  persona lists a bare `Write` or `Edit`.
  `developer` replaces its bare `Edit` and `Write` allow rules with two
  rules, `Edit(/{{team.work_dir}}/*/report-{{persona.name}}.md)` and
  `Edit(/{{team.work_dir}}/*/worktrees/*/**/*)`: its report and each file
  in a worktree, also the `CLAUDE.md` of the repo, which is part of the
  code (owner decisions of 2026-12-12). Each other edit asks the user,
  also a `CLAUDE.md`, `CLAUDE.local.md` or `.claude/` file in the work
  folder outside a worktree, which would load into the members. So
  `developer` needs no deny rule for these files. Its git, message, skill
  and `.git` rules change as below.
- A team has one work root outside each repository:
  `<data home>/agent-team/work/<home id>/<team name>/`. The home id is the
  name of the project folder, with each character outside `[A-Za-z0-9._-]`
  replaced by `_`, then `-` and 8 hex digits of the SHA-256 of the project
  path. The replacement keeps glob characters such as `[`, `*` and `?` out
  of the `Edit` rule. A data folder with `*`, `?`, `[`, `]`, `\`, `,` or
  `'` fails the build, because these characters change the glob, split
  `--allowed-tools` or break the quoted paths of the cleanup commands. The
  new persona variable `{{team.work_dir}}` is its absolute path. Each task
  has a folder in the work root with its briefs, reports, review, log and
  `worktrees/<repo name>/`. One run of a team can work on several
  repositories: each repository of a task gets a worktree on the branch
  `task/<task id>`.
- The lead creates the worktrees with `git`. agent-team has no command for
  this.
- Each team has a work folder. The launch script creates it and the
  manifest trusts it, also when no member uses `{{team.work_dir}}`.
- The lead lands a task only with a push, and only when the user asks: it
  runs `git fetch`, then `git push <remote> task/<task id>:<default branch>`.
  The remote accepts only a fast-forward. If the push is refused, the lead
  asks the user and never forces it. The lead never switches branches,
  merges or fast-forwards in the main checkout. So cleanup checks the
  commits against `<remote>/<default branch>`. Then it detaches the
  worktree at `<remote>/<default branch>` and runs `git branch -d` there,
  so that `-d` checks the merge against the remote branch and not against
  the local default branch. If `-d` refuses, the lead asks the user and
  never uses `-D`.
- Before it lands a task, the lead checks that
  `git rev-parse task/<task id>` prints the last commit that `review.md`
  names as reviewed. If not, it gives `reviewer` a new brief first. The
  reviewer writes the full commit id of the tip that it reviewed.
- Iron git rules hold whatever the rules of a repository say: a member
  other than the lead never pushes, nobody force-pushes, and nobody runs
  `git stash`. The lead pushes only to land a task, and only when the user
  asks. A brief from the lead that tells a member to commit on
  `task/<task id>` is the request of the user to commit there, not a
  request to push. The worktrees of a task are in
  `<task folder>/worktrees/<repo name>/`, also when a rule of the
  repository puts worktrees in another place. The rules of a repository
  win over the rest of the git workflow; for example, the lead opens a
  pull request only when the user asks. In a worktree of another
  repository, a member follows the rules of that repository too, and
  where they conflict with the rules of the home project, the rules of
  the repository that it changes win.
- `base` sets `add_dirs: ["{{team.work_dir}}"]`, and it includes two new
  fragments after the operating rules and before the code search text:
  `fragments/work-folder.md` and `fragments/git-workflow.md`. The git rules
  of the team (worktrees, stash, commits, history, push, review and
  cleanup) are in `git-workflow.md` only. Step 6 of
  `fragments/claude-coding.md` (commits, pushes and linear history) moves
  there.
- Each core member (`claude`, `lead`, `developer`, `reviewer`) denies
  `SendMessage` and `ListAgents` until the broker sends the messages, so
  a member cannot send a message to another Claude session. Each core
  member allows the read-only git commands `Bash(git status:*)`,
  `Bash(git log:*)`, `Bash(git diff:*)`, `Bash(git show:*)`,
  `Bash(git rev-parse:*)` and `Bash(git worktree list:*)`. Each other
  `Bash` command asks the user in the `manual` mode. `git fetch` is not
  allowed, because `--upload-pack=<command>` runs a command (owner
  decision of 2026-12-12). A member other than the lead runs `cd '<worktree>'`
  as a command of its own and then git without `-C`, the form that these
  rules match. The lead does not `cd` into a worktree and uses
  `git -C '<folder>'` in each git command, which asks the user. The lead
  writes literal paths in commands, not shell variables.
- No core member allows a bare `Skill`. `claude`, `lead` and `reviewer`
  allow `Skill(plain-english:simple-english)`; `developer` allows it and
  `Skill(simplify)`. These are the skills that the prompts name. This is a
  decision of the owner, made on 2026-12-11.
- `claude` and `developer` deny `Edit(**/.git)` and `Edit(**/.git/**)`
  (owner decision of 2026-12-12). With `Edit` and `Write`, `developer`
  could write the git config, for example `core.fsmonitor` or
  `diff.external`, and the allowed `git status` or `git diff` would then
  run that command with no question. The rules cover the `.git` folder of
  the main checkout (`config`, `hooks/`,
  `worktrees/<name>/config.worktree`), which is outside the work root, a
  `.git` folder anywhere, and the `.git` file of a worktree. They also
  deny `Edit(~/.gitconfig)` and `Edit(~/.config/git/**)`, the user git
  config files. Before the work folder rule, the bare `Edit` allow of
  `developer` reached these files with no question; the deny rules stay,
  so that a later wider allow rule cannot reach them. `lead` and
  `reviewer` do not get them: their one `Edit` rule cannot reach a `.git`
  path.
- A brief does not set commit trailers or attribution lines; each member
  follows the rules of the repository for them. A member commits only
  after the checks of the repository pass, and quotes their output in its
  report.
- Members do not load the user `CLAUDE.md`. ADR 0001 says that they do,
  but Claude Code 2.1.345 with `--setting-sources project,local` does not
  load it. The owner accepted this on 2026-12-11: a rule that the team
  must follow goes in the `CLAUDE.md` of the project. A live test checks
  which `CLAUDE.md` files a member loads.
- `fragments/codegraph.md` gets the rules for worktrees: `projectPath` is
  the worktree, the lead copies `.codegraph/` of the main checkout into a
  new worktree and runs `codegraph sync <worktree>`, and a member runs
  `codegraph sync <worktree>` after it changes files.

These are the changes of the generated output:

- The launch script runs `mkdir -p -- <work root> || exit 1` before it
  starts the agent.
- The fixed launch environment exports
  `CLAUDE_CODE_ADDITIONAL_DIRECTORIES_CLAUDE_MD=1`, so that Claude Code
  loads the `CLAUDE.md` files of the `--add-dir` folders. A capability
  `env` that sets this variable fails the build, as for
  `DISABLE_AUTOUPDATER` and `CLAUDE_CODE_DISABLE_AUTO_MEMORY`.
- `trust_paths` in `manifest.json` holds the work root.
- Each core member gets `--add-dir <work root>`, the new prompt text, the
  read-only git rules in `--allowed-tools` and in `settings.json`,
  and the `SendMessage` and `ListAgents` deny rules. `claude` and
  `developer` also get the `Edit(**/.git)`, `Edit(**/.git/**)`,
  `Edit(~/.gitconfig)` and `Edit(~/.config/git/**)` deny rules. `lead`
  also gets the `Edit(//<work root>/*/*.md)` rule, and the
  `Edit(//<work root>/**/CLAUDE.md)` and
  `Edit(//<work root>/**/CLAUDE.local.md)` deny rules. `reviewer` gets
  `Edit(//<work root>/*/review.md)`.
- The fixed launch environment also exports `GIT_CONFIG_COUNT=1`,
  `GIT_CONFIG_KEY_0=safe.bareRepository` and
  `GIT_CONFIG_VALUE_0=explicit`, and an empty `GIT_CONFIG_PARAMETERS`,
  because a value there (the variable of `git -c`) wins over them
  (decision of 2026-12-12). Git then does not use a bare repository that
  it finds in a folder. A capability `env` that sets one of the four
  fails the build, and a persona `env` value is replaced.
  Members need git 2.38 or later; older git ignores the key. `developer` gets
  `Edit(//<work root>/*/report-<member>.md)` and
  `Edit(//<work root>/*/worktrees/*/**/*)` in place of `Edit` and
  `Write`.

## Rejected alternatives

- The lead denies `Edit`, `Write` and `NotebookEdit`, and writes its briefs
  some other way. A deny rule wins over each allow rule, so the lead
  cannot write a brief. With a brief in a message, there is no message
  before S2. With a brief written by `Bash`, the user approves each brief.
- The lead also denies `Bash`. Then it cannot run the tests or `git` to
  check the work.
- A prompt only, with no tool limit for the lead.
- The same team in several projects at the same time. This is a matter of
  `agent-team start` (S2).
- A command of agent-team that creates the tasks and the worktrees. It is
  new CLI work that belongs with S2.
- A work folder in the repository. Each repository then has to ignore it,
  and a task across repositories has no one place.
- Members keep `SendMessage` with a prompt rule that limits the messages
  to the team. A prompt rule has no limit outside the prompt, and the
  target can be any Claude session on the machine.
- Restore the user `CLAUDE.md`, for example with
  `--setting-sources user,project,local`. That loads the user settings,
  plugins and skills too, which ADR 0001 excludes.

## Rationale

The checks of Claude Code on 2026-12-11 (Claude Code 2.1.345 and its
[permissions](https://code.claude.com/docs/en/permissions) and
[memory](https://code.claude.com/docs/en/memory) docs) gave these facts:

- Claude Code asks to trust a folder of `--add-dir` that the workspace
  trust does not cover (2.1.326 or later). The work root is outside each
  repository, so it goes into `trust_paths`, and the launch script creates
  it first. The live run of 2026-12-11 showed that the answer holds for
  the session only: Claude Code saves the answer for the project folder,
  but each member asks again about the work root at each launch. So the
  prompt cannot be accepted ahead of time; it is answered at each launch.
- An `Edit(//<work root>/*/*.md)` allow rule lets `Write` create a brief in
  an `--add-dir` folder without a question, in the `default` and the
  `manual` mode, also with a space in the path, and it does not cover a
  file in `worktrees/` (`-p` check).
- Without a deny, a member has `SendMessage` and `ListAgents`, and in the
  live run the reviewer sent its findings to the lead by message. The
  deny removes the tools.
- With `--setting-sources project,local`, a member does not load the user
  `CLAUDE.md`; without the flag it does.
- A `Bash(git status:*)` rule matches `git status` in the current folder,
  also after a separate `cd` into an added folder. It does not match
  `git -C '<folder>' status`, and Claude Code asks for
  `cd '<folder>' && git status`. `Bash(git -C * status:*)` is rejected, because `*` also
  matches `git -C x push origin status`.
- `git fetch --upload-pack=<command>`, and the abbreviation `--upl=`, run
  the command for a local remote (git 2.53, 2026-12-12). No option of
  `git status`, `git log`, `git diff`, `git show`, `git rev-parse` or
  `git worktree list` runs a command by itself: `--ext-diff` and
  `--textconv` run only a command that the git config or the environment
  sets, and the prefix rules do not match a command that sets either
  (`git -c ...`, `GIT_EXTERNAL_DIFF=... git diff`). The git config also
  runs commands by itself: `core.fsmonitor` for `git status` and
  `diff.external` for `git diff` (git 2.53). No allowed command sets
  config, but the bare `Edit` and `Write` allow rules of `developer` could
  write the config file. The `.git` deny rules close the `.git` paths. They
  do not close all of it: git also uses a folder with `HEAD`, `config`,
  `objects/` and `refs/` as a repository, with `core.worktree` and
  `core.fsmonitor` in its `config`, and these names match the worktree
  rule of `developer`. A check with git 2.53 ran the `core.fsmonitor` of
  such a folder on `git status` and `git diff` from inside it. Two guards
  close this now. `safe.bareRepository=explicit` in the launch
  environment makes git refuse such a folder ("cannot use bare
  repository"), and no command runs; `git status`, `git diff` and
  `git commit` in the worktree still work. Claude Code 2.1.345 also asks
  before it writes a file named `HEAD` that can make git treat its folder
  as a repository (built-in check, seen in the final review; not checked
  for `head` on a case-insensitive file system). `--output=<file>` of
  `git diff`, `git log` and `git show` writes a file; a backlog row
  covers it.
- `Edit(**/.git)` and `Edit(**/.git/**)` refuse each `Edit` and `Write`
  of the main checkout's `.git/config`, `.git/hooks/pre-commit` and
  `.git/worktrees/<name>/config.worktree`, of the `.git` file of a
  worktree and of `.git/config` of another repo under the work root. They
  do this from a shell in the main checkout and from one in the worktree,
  so a pattern without `/` matches outside the session folder. A file in
  the worktree is still written (Claude Code 2.1.345, `--settings` file in
  another folder, `manual` mode, 2026-12-12). Without the rules, Claude
  Code asks the user for these paths, because it treats them as
  sensitive; the rules change the question into a refusal. Each rule
  alone also covered both forms in a check, but the two rules state the
  intent and do not depend on that.
- With only `Edit` and `Write` allowed, an `Edit` and a `Write` of a git
  config file in a folder outside the session folder and each `--add-dir`
  folder ran with no question. `Edit(~/<file>)` and `Edit(~/<folder>/**)`
  deny rules refused both, checked on a test file under `~/.cache`, not on
  the real git config (2026-12-12).
- With `Edit(//<work root>/**)` in a `--settings` file in another folder
  and in `--allowed-tools`, and the session started in the main checkout
  (as `workdir: "{{repo.path}}"` does): an `Edit` and a `Write` of a file
  in a worktree ran with no question; an `Edit` and a `Write` of a file in
  the main checkout and of a stand-in for `~/.bashrc` asked; the `.git`
  paths under the work root and in the main checkout were refused. A rule
  with one `/`, `Edit(/<work root>/**)`, is relative to the settings file
  and did not match: a `Write` in the worktree asked. `/{{team.work_dir}}`
  gives the `//` form (2026-12-12).
- The rules of `developer` are `Edit(//<work root>/*/report-<member>.md)`
  and `Edit(//<work root>/*/worktrees/*/**/*)`. A check of 19 paths, with
  the session in the main checkout, gave the expected result for each
  (2026-12-12). With no question: an `Edit` of a source file and of the
  repo `CLAUDE.md` in the worktree, a `Write` of a new test file there,
  and a `Write` of `<task>/report-developer.md`. Asked, not written:
  `CLAUDE.md` at the top of the work root, of a task folder, of
  `<task>/worktrees/` and of `<task>/sub/`; `<work root>/.claude/settings.json`;
  `<task>/.claude/skills/x/SKILL.md`; `<task>/log.md`,
  `<task>/brief-developer.md` and `<task>/review.md`; a stand-in for
  `~/.bashrc`; a file in the main checkout. Refused: the main checkout's
  `.git/config`, `.git/hooks/pre-commit` and
  `.git/worktrees/<name>/config.worktree`, and the `.git` file of the
  worktree. The `simplify` skill applied its fix with `Edit` in the
  worktree with no question. The rule `Edit(//<work root>/*/worktrees/*/**)`
  is rejected: it also wrote `<task>/worktrees/CLAUDE.md`, a file directly
  in `worktrees/`. With the trailing `/*`, an `Edit` of that file and of
  `<task>/worktrees/notes.txt` asked, and a file two folders deep in the
  worktree was still written.
- With the session started in the worktree instead, and the main
  checkout not an `--add-dir` folder, an `Edit` of the main checkout's
  `.git/config` asked as a sensitive file instead of being refused. A
  member starts in the main checkout, so this case does not occur.
- A `Skill(<name>)` rule matches a call of that skill, with or without
  arguments, for the plugin skill `plain-english:simple-english` and the
  bundled skill `simplify` (checked with deny rules). Both skills also ran
  without an allow rule in the `manual` mode (`-p`), so an allow rule for
  them does not change what asks.
- A shell whose folder is removed fails the next command, so the lead
  does not `cd` into a worktree that it removes.
- Claude Code matches file writes against `Edit(...)` rules only. An
  `Edit` rule covers `Write` and `NotebookEdit`, and a `Write(path)` rule
  does not match. So one `Edit` rule is enough.
- An absolute path in a rule starts with `//`. `{{team.work_dir}}` starts
  with `/`, so the rule is written `Edit(/{{team.work_dir}}/*/*.md)`. `*`
  stays in one path segment, so the rule does not cover a file in
  `worktrees/`.
- `CLAUDE_CODE_ADDITIONAL_DIRECTORIES_CLAUDE_MD=1` loads the `CLAUDE.md`
  files of the added folders. The `.claude/rules/` files of a worktree do
  not load from an added folder, so the git workflow tells each member to
  read them.
- A copy of a codegraph index fits a worktree of the same repository,
  because the index stores no absolute path. `codegraph sync` then updates
  it (codegraph 1.6.7). `codegraph serve` has a file watcher, but its help
  does not say whether it covers a worktree that a call names with
  `projectPath`, so the sync step stays.

A lead that does not write code checks the work of others, and the user
sees each edit outside the work folder. One work folder outside the
repositories gives a task across repositories one place, and separate
worktrees keep two tasks out of one checkout. The git rules in one fragment
keep each member on the same workflow.

## Related

- [Team workflow](../30-team-workflow.md): the design.
- [ADR 0001](0001-claude-isolation-for-team-members.md): the isolation of
  each member and its launch environment.
- [ADR 0002](0002-core-tools.md): the env of capabilities.
- [ADR 0007](0007-core-developer-persona.md): the developer persona and the
  coding workflow.
- [ADR 0008](0008-provider-neutral-base-persona.md): the provider-neutral
  `base` and the tool lists of the core personas.
- [Configuration generator design](../20-config-generator.md), sections
  7.2, 7.3, 9.1, 9.2 and 9.4.
