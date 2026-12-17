# Team workflow

> **Status:** Implemented (S3).

This page describes how the members of a core team work together on a task:
the lead delegates, the members share a work folder, and each task has its
own git worktrees, also across repos. One run of a team can handle several
tasks, one after another or in turns.

## 1. Intent

The lead runs the work and does not write code. The other members need one
place to hand briefs, reports, reviews and verdicts to each other. A team can
work on more than one repo in one task, and more than one task can run at a
time, without two tasks sharing a checkout.

## 2. Goals, non-goals and anti-goals

Goals:

- The lead splits a task into briefs, gives them to the members, checks the
  results and reports to the user. It does not change code.
- Each task has one folder that holds its briefs, reports, reviews, verdicts, log
  and worktrees.
- One task can change several repos. Each repo of the task has its own
  worktree in the task folder.
- The git rules of the team are written once, in a shared fragment.

Non-goals:

- The rules for messages between members. They are on
  [Messages between members](35-member-messages.md). The files in the work
  folder do not depend on how a brief arrives.
- A command that creates tasks or worktrees. The lead does this with `git`.
- Two runs of the same team at the same time, in one project or in two.
  The name of the herdr core (`HC_SESSION`) and the separation of the work
  root are a matter of `agent-team start`.

Anti-goals:

- The lead changes code without the approval of the user.
- Two tasks write in the same checkout.
- A member deletes a worktree or a task folder that has work in it.

## 3. Approaches that were considered

How the lead is kept from writing code:

1. Prompt and a deny of `Edit`, `Write` and `NotebookEdit`, with `Bash` that
   asks the user (in the `manual` mode). Chosen in principle.
2. Also deny `Bash`. Rejected: the lead cannot run the tests or `git` to
   check the work.
3. Prompt only. Rejected: no limit outside the prompt.

A deny rule of Claude Code wins over each allow rule (the order is deny,
ask, allow, and the first match decides;
[permissions](https://code.claude.com/docs/en/permissions)), so the lead
could not write its briefs with option 1 as is. Of the three ways out,
the owner chose A:

- A. The lead allows one `Edit` rule for the work folder, and denies
  neither `Write` nor `Edit`. In the `manual` mode, each other edit asks
  the user. Chosen. The allow covers only the Markdown files at the top of
  a task folder, not the worktrees in it (section 7). One rule is enough
  because Claude Code matches file writes against `Edit` rules only, and an
  `Edit` rule covers `Write`
  ([permissions](https://code.claude.com/docs/en/permissions#read-and-edit)).
  The core default mode is `auto` ([ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md)).
  That mode enforces deny rules and not allow rules, so each member also has
  deny rules for the paths that its prompt forbids (section 7).
- B. Keep the deny; the lead puts each brief in a message. Rejected: a
  hand-off that only a message carries is an anti-goal of
  [Messages between members](35-member-messages.md#2-goals-non-goals-and-anti-goals).
  A message carries the path of the brief file.
- C. Keep the deny; the lead writes files with `Bash`. Rejected: the user
  approves each brief.

Work on more than one project:

- Reading 1, the same team in several projects at once: out of scope (see
  section 2).
- Reading 2, one run of a team works on several repos together. Chosen.

Who creates the worktrees: the lead, when it writes the briefs. A command
of agent-team is rejected, because it is new CLI work that belongs with
`agent-team start`.

The owner decided these questions on 2026-12-11:

- **Landing is a push only.** When the user asks the lead to land a task,
  the lead runs `git fetch`, then
  `git push <remote> task/<task id>:<default branch>`. The remote accepts
  only a fast-forward. If the push is refused, the lead asks the user, and
  never forces it. The lead never switches branches, merges or
  fast-forwards in the main checkout, so the local default branch can stay
  behind its remote (section 6).
- **Iron git rules.** Whatever the rules of a repo say: a member other than
  the lead never pushes, nobody force-pushes, and nobody runs `git stash`.
  The lead pushes only to land a task, and only when the user asks. The
  rules of a repo win over the rest of the git workflow. For example, in a
  repo that lands work through pull requests, the lead opens a pull request
  only when the user asks.
- **Each team has a work folder.** The launch wrapper creates the work root
  and the manifest trusts it for each team, also when no member uses
  `{{team.work_dir}}` (section 5). [ADR 0016](90-decisions/0016-extra-folders-in-settings.md)
  later took the work root out of `trust_paths`: it needs no trust.
- **A project reached through a symlink** gets a different work root from
  the same project at its real path. This stays a backlog row.

The owner decided these questions later on 2026-12-11:

- **A brief requests commits.** A brief from the lead that tells a member
  to commit on `task/<task id>` is the request of the user to commit
  there. It meets a repo rule such as "commit only when the user asks".
  It is not a request to push. This is an iron git rule.
- **The worktree location wins.** The worktrees of a task are in
  `<task folder>/worktrees/<repo name>/`, also when a rule of the repo puts
  worktrees in another place. This is an iron git rule.
- **Cleanup deletes the branch without `-D`.** Before the lead removes a
  worktree, it detaches the worktree at `<remote>/<default branch>` and
  runs `git branch -d` there, so `-d` checks the merge against the remote
  branch and not against the local default branch (section 6.2).
- **Land only the reviewed commit.** Before it lands a task, the lead
  checks that a review names the commit of
  `git rev-parse task/<task id>` as reviewed. If not, it gives a reviewer a
  new brief first. The reviewer writes the full commit id of the tip that
  it reviewed.

[ADR 0010](90-decisions/0010-team-workflow.md) records these decisions.

The owner decided on 2026-12-12 which review counts for the landing check
([ADR 0012](90-decisions/0012-review-files-by-member.md)). A review whose
scope is the whole task branch must name the tip of the branch as reviewed,
and no review may have an open defect. The owner decided on 2026-12-15 that
the gate is an open P0 or P1 finding, and that a defect that a review gives
no rank counts as P1, so a team without the rubric blocks on each defect
([ADR 0018](90-decisions/0018-review-rules-in-core.md)). A review of a
slice, or another partial review, does not count for the tip. So that the
lead can apply the rule, each review round states its scope next to the
commit id: the whole task branch, or which commits or finding IDs.

The owner decided on 2026-12-15 that the review rules of the first dogfood
runs move into the core library
([ADR 0018](90-decisions/0018-review-rules-in-core.md)):

- The core library has the `adversarial-reviewer` persona (section 7). The
  default team has no member on it, and the core lead has no verdict gate:
  the review is the only gate of the default team. A team that wants a merge
  verdict adds a member on the persona and gives its lead the rules for the
  verdict. This project does so in `.agent-team/`. The owner decided this on
  2026-12-15 (ADR 0018, which reverses the first decision of the day to put
  the member in the default team).
- The core `reviewer` runs on opus with high effort, like the lead.
- Both reviewers rank their findings with one rubric (P0 to P3), and the
  `developer`, the `reviewer` and the adversarial reviewer share one design
  quality standard (section 7).

## 4. The home project

A team run has one home project: the project where the team is built and
started. Its `.agent-team/` gives the libraries, the lock file and the
patches, as before. `repo.path` is the root of the home project.

Other repos enter a run only through a task. The lead creates a worktree of
each repo of the task in the task folder. A repo can be any local git
repository. Its own `.agent-team/` folder, if it has one, is not used.

## 5. The work folder

The work root of a team is:

```text
<data home>/agent-team/work/<home id>/<team name>/
```

- `<data home>` is `$XDG_DATA_HOME`, as the build sees it, or
  `~/.local/share` when that variable is empty or is not an absolute path.
- `<home id>` is the name of the home project folder, then `-`, then the
  first 8 hex digits of the SHA-256 of the absolute path of the home
  project. Two home projects with a team of the same name get different
  work roots. *(Builder call.)* In the name, each character outside
  `[A-Za-z0-9._-]` becomes `_`, so that the id is safe in a path and in
  the glob of the `Edit` rule (section 7). For example, the folder
  `proj[1]` gives `proj_1_-<hash>`. The hash keeps the ids of two such
  names apart.
- The data folder (`<data home>/agent-team`) must not have the characters
  `*`, `?`, `[`, `]`, `\`, `,` or `'`. The first four and `\` change the
  glob of the `Edit` rule. A comma inside `Edit(...)` stays one rule in
  `settings.json` and in `--disallowed-tools`, but `--allowed-tools`,
  which gets the work root, was not checked
  ([live check](35-member-messages.md#4-facts-from-claude-code),
  [backlog](80-development/40-backlog.md)), so `,` stays banned. `'`
  breaks the quoted paths of the cleanup commands (section 6.2). The
  build fails with an error that names the data folder and the character,
  for example `data folder /x/a*b/agent-team has the character "*", which
  a tool rule cannot hold`.
- A new variable `{{team.work_dir}}` is the absolute path of the work root.
  It can be used in prompts, in tool rules and in `add_dirs`.
- The work root is outside each repo, so no repo must ignore it, and a task
  across repos has one place. The build checks this when a member has a tool
  rule that holds the project root, for example the main checkout deny
  `Edit(/{{repo.path}}/**)` of `developer`: such a rule can name the files of
  a work root below the project root, and the member could not write its own
  files. The build does not read the rule, so it also fails for an allow rule
  that holds the project root (owner decision G2b-45). The error names the
  work root, the project root, the member and the rule, for example `work root
  /p/data/work/p-1a2b3c4d/t is inside project root /p, and rule
  Edit(//p/**) of member developer holds the project root`. The default data folder
  `~/.local/share/agent-team` is below the project root when the project is
  the home folder.
- The build does not create the work root. The launch wrapper of each
  member creates it (`mkdir -p`) before it starts the agent, and stops
  when `mkdir` fails, because
  a folder in `additionalDirectories` should exist (the Claude Code docs do
  not say what happens when it does not).

Each task has a folder in the work root:

```text
<work root>/<task id>/
  brief-<member>.md     # the lead: goal, acceptance criteria, limits, worktrees
  report-<member>.md    # the member: result, evidence, open questions
  review-<member>.md    # a reviewer: findings, verdict, the commits reviewed
  verdict-<n>-<member>.md  # the adversarial reviewer: one file for each merge verdict
  probes-<member>/      # the adversarial reviewer: its probe scripts and their output
  log.md                # the lead: decisions, status, the order of landing
  worktrees/
    <repo name>/        # git worktree of the repo, on the branch task/<task id>
```

- The lead chooses the task ID: lowercase letters, digits and `-`, starting
  with the date, for example `2026-12-11-login-timeout`. The ID is also part
  of a branch name, so it must be a valid git ref part.
- `<repo name>` is the name of the folder of the repo. Two repos with the
  same folder name get a suffix `-2`, `-3` in the order the lead adds them.
- Each member works only in the task folder and in the worktrees that its
  brief names.
- A file that one member writes has its member name, so that two members on
  one persona do not share a file
  ([ADR 0012](90-decisions/0012-review-files-by-member.md)). The
  adversarial reviewer writes its probes in `probes-<member>/` of the task
  folder, never in a worktree. Cleanup (section 6.2) removes only files and
  empty folders, so a `probes-<member>/` folder stops its `rmdir`. The lead
  then reports it and asks the user, as step 5 says for any file that is
  left ([ADR 0018](90-decisions/0018-review-rules-in-core.md)).

## 6. Fragments

`base` includes two new fragments, after the operating rules. Both are
provider-neutral.

`fragments/work-folder.md` tells each member:

- where the work root is (`{{team.work_dir}}`) and the layout of a task
  folder;
- where the main checkout of the home project is (`{{repo.path}}`);
- to read its brief, and to write its report as `report-<member>.md` in the
  same folder (a reviewer writes `review-<member>.md` instead, and the
  adversarial reviewer `verdict-<n>-<member>.md`);
- that rules 2 and 9 of the operating rules mean this task folder when they
  say "the task folder";
- that no member writes a `CLAUDE.md` or `CLAUDE.local.md` in the work
  folder outside `worktrees/` (section 7). A `CLAUDE.md` of a repo in a
  worktree is part of the code, and `developer` can change it.

`fragments/git-workflow.md` gives the git rules of the team:

- **Worktrees.** The lead creates one worktree for each repo of a task,
  from the default branch after a fetch, on the branch `task/<task id>`,
  and names each worktree in the brief. A task across repos uses the same
  branch name in each repo. Members do not create or remove worktrees. A
  member works only in the worktrees of its brief, never in the main
  checkout of a repo. One member at a time writes in a worktree. A member
  other than the lead runs each command of the task in its worktree: it
  runs `cd '<worktree>'` as a command of its own, then git without `-C`.
  Tests, `/simplify` and `git commit` act on the current folder, each
  member starts in its `workdir`, and the allow rules of the read-only git
  commands match only this form (section 7). Each member sends a `cd` as a
  tool call of its own, not in a batch with other calls, and checks the
  folder before it continues, because calls of one batch can run before the
  `cd`. No member sends a plain `cd` inside a compound command, which would
  reset the shell to the start folder or move it for each later command; a
  command in another folder that is not git runs in a subshell, takes an
  absolute path, or takes the folder option of its tool
  ([ADR 0033](90-decisions/0033-operating-and-git-rules-in-core.md)). The
  lead runs git the same way: it starts in the main checkout of the home repo and runs the git
  commands of the main checkout there. The worktrees of a repo share its
  branches, so `git rev-parse task/<task id>` and `git log` of a task
  branch work in the main checkout. The lead runs `cd '<worktree>'` only
  for a command that must run in the worktree, such as `git status`, and
  runs `cd '<main checkout>'` again before it removes the worktree. After
  each `cd '<worktree>'`, it checks with `git rev-parse --show-toplevel`
  that the shell is in the worktree, and else stops and asks the user,
  because a failed `cd` leaves the shell in the main checkout. In another
  repo the lead does not `cd`: it runs `git -C '<folder>'`, and in the
  `manual` mode each such command asks the user. The main checkout of that repo is outside the
  folders of the lead, and a `cd` that the shell does not keep would run
  git in the home repo without an error
  ([ADR 0013](90-decisions/0013-lead-runs-plain-git.md)). Each path in a command is
  in single quotes, because the work root can have spaces.
- **Repo context.** The rules of the home project load for each member.
  The user `CLAUDE.md` does not load (Claude Code 2.1.345 with
  `--setting-sources project,local`,
  [ADR 0010](90-decisions/0010-team-workflow.md)), so a rule that the team
  must follow goes in the `CLAUDE.md` of the project.
  Before it works in a worktree, a member reads the `CLAUDE.md` and the
  `.claude/rules/` of that worktree, because they do not load by
  themselves. In a worktree of another repo, it follows the rules of that
  repo too. Where the two conflict, the rules of the repo that it changes
  win, except for the iron git rules.
- **Code search in a worktree.** See section 6.1.
- **Stash.** All worktrees of a repo share one stash. Do not use
  `git stash`. Make a WIP commit to put work aside.
- **Commits.** One logical change in each commit, in plain English with no
  process words. Check
  the staged diff for secrets (rule 2). Do not use `--no-verify`. Do not
  amend or rebase a commit that is pushed. Commit only after the checks of
  the repo pass, and quote their output in the report. A brief does not set
  commit trailers or attribution lines; each member follows the rules of
  the repo for them.
- **History.** Rebase onto `<remote>/<default branch>`. Do not make merge
  commits. Resolve a rebase conflict only inside the scope of the brief;
  else stop and report.
- **Push and merge.** A member commits when its brief says so. A member
  other than the lead never pushes. The lead lands a task only when the
  user asks: in each repo, it checks that a review of the whole task
  branch names the commit of `git rev-parse task/<task id>` in the main
  checkout as reviewed and that no review has an open P0 or P1 finding (else
  a new review brief first, section 3), then runs `git fetch`, then
  `git push <remote> task/<task id>:<default branch>`, a
  fast-forward only. If the push is refused, the lead asks the user and
  never forces it. The lead never switches branches, merges or
  fast-forwards in the main checkout. For a task across repos, the lead
  lands the repos in the order of their dependencies and writes the order
  in `log.md`. Nobody force-pushes.
- **Review.** In each worktree, the reviewer runs `git fetch` and reviews
  `git diff <remote>/<default branch>...task/<task id>`. It does not use the
  local default branch as the base, because that branch can be behind its
  remote and then the diff shows commits of other work. It writes the
  commits it reviewed in `review-<member>.md`, with the full commit id of
  the tip that it reviewed (`git rev-parse task/<task id>`) and, next to
  it, the scope of the round: the whole task branch, or which commits or
  finding IDs. It does not commit.
- **Cleanup.** Cleanup is a step of each task, not a later job. See
  section 6.2.
- **Repo rules first.** The rules of a repo win over this fragment, for
  example a repo that uses pull requests or merge commits, with these
  exceptions, the iron git rules (section 3): a member other than the lead
  never pushes, nobody force-pushes, nobody runs `git stash`, the lead
  pushes only to land a task, when the user asks, a brief that tells a
  member to commit is the request of the user to commit, and the
  worktrees of a task are in the task folder. In a repo that uses pull
  requests, the lead opens one only when the user asks.

Step 6 of `fragments/claude-coding.md` (commits, pushes and linear history)
moves into this fragment, so that the rule is in one place.

### 6.1 Code search in a worktree

A codegraph index is the folder `.codegraph/` at the root of a repo. Git
does not track it, so a new worktree has no index. The folder holds a
`.gitignore` that ignores each file in it but itself. So a repo also
ignores `.codegraph/` (for example in its root `.gitignore`); else Git shows
`.codegraph/.gitignore` as untracked, and a worktree with a copy of the index
is not clean. The index stores file paths relative to the root, a content
hash of each file, and the commit it was made at; it stores no absolute path
*(read from an index of codegraph 1.6.7)*. So a copy of the index of the
main checkout fits a worktree of the same repo, and `codegraph sync`
updates it to the files of the worktree.

- When the lead creates a worktree, and the main checkout of the repo has a
  complete index, the lead copies `.codegraph/` into the worktree and runs
  `codegraph sync <worktree>`. A repo without an index gets none: nobody
  runs `codegraph init` (the code search fragment).
- A member calls `codegraph_explore` with `projectPath` set to its
  worktree, so that the search sees the task branch, not the main
  checkout.
- After a member changes files, it runs `codegraph sync <worktree>` before
  its next search. `codegraph serve --help` lists a file watcher that
  syncs the index by itself, and `--no-watch` turns it off. The help does
  not say whether the watcher covers a worktree that a call names with
  `projectPath`.
  So the step stays; it costs little (checked with codegraph 1.6.7).
- The copy is made while no codegraph process writes the index of the main
  checkout. If `sync` reports a lock, the member stops and reports; it does
  not run `codegraph unlock`.
- When the main checkout has no index, code search shows nothing for the
  worktree: use `Read` and `Grep` there.

The code search fragment (`fragments/codegraph.md`) gets these rules for
worktrees.

### 6.2 Cleanup

Cleanup is a step of the workflow of the lead (section 7). It runs when a
task ends: after the work is landed, or when the user stops the task.

A shell whose folder is removed fails the next command (checked with git
on 2026-12-11), so the lead runs `cd '<main checkout>'` before it removes
a worktree (section 6).

1. In each repo of the task, the lead checks the worktree: after
   `cd '<worktree>'`, `git rev-parse --show-toplevel` prints the path of
   the worktree, `git status --porcelain` prints nothing, and after
   `git fetch`,
   `git log --oneline <remote>/<default branch>..task/<task id>`
   prints nothing. If it prints commits, the lead stops and asks the user,
   unless the user said to drop them.
2. It deletes the branch from inside the worktree:
   `git switch --detach <remote>/<default branch>`, then
   `git branch -d task/<task id>`. The branch has no
   upstream (`--no-track`), so `-d` checks the merge against `HEAD`, which
   is now `<remote>/<default branch>`. The local default branch, which the
   lead does not update when it lands, does not matter. `-d` refuses a
   branch that is not merged; then the lead stops and asks the user. If the
   user said to drop the commits, the lead asks the user to delete the
   branch. It never uses `-D`.
3. It runs `cd '<main checkout>'`, then removes the worktree with
   `git worktree remove '<worktree>'`. The
   index in `.codegraph/` does not stop the removal when the repo ignores
   `.codegraph/` (section 6.1). The lead does not stop a process that it
   did not start (the code search fragment). If the removal fails, the lead asks the user.
4. It runs `git worktree prune`.
5. It lists the task folder with `ls -A`, so that it also sees files whose
   names start with `.`, removes each file by its name with
   `rm -f` (operating rule 1 allows `rm -f` on literal file names, not a
   glob), then the empty folders with `rmdir`: `worktrees/` if it exists,
   then the task folder. Each path is absolute and starts with
   `{{team.work_dir}}/<task id>`, because the folder where the lead
   starts can have files with the same names. Each path is in
   single quotes, because the work root can have spaces. Never
   `rm -rf` (rule 1). If `rmdir` fails, a file is left: the lead reports
   it and asks the user.

At the start of each new task, the lead lists the task folders in the work
root and the `task/*` worktrees of each repo it uses
(`git worktree list` in the main checkout of each repo).
It reports each one that has no open task, and cleans it up only when the
user says so.

## 7. Personas

- `base` sets `add_dirs: ["{{team.work_dir}}"]`, so each member can reach
  every task folder and worktree. The build gives the folder in
  `permissions.additionalDirectories` of the member's `settings.json`, which
  asks no trust prompt ([ADR 0016](90-decisions/0016-extra-folders-in-settings.md)).
  An `add_dirs` list replaces the list below, so a persona that sets its
  own `add_dirs` must keep this entry.
- `claude` sets `permission_mode: auto`, so each core member runs in the
  `auto` mode unless a patch sets another mode ([ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md)).
  In that mode Claude Code enforces deny rules and not allow rules, so each
  persona names a deny rule for each path that its prompt forbids and that a
  pattern can name. The allow rules below name the tools that a member
  needs, and they bind in the `manual` mode. The deny rules are a guard, not
  a security boundary: an `Edit` deny refuses the file tools and a
  redirection or `tee`, not a command that writes the file itself, such as
  `cp`, `sed -i` or a script
  ([facts](35-member-messages.md#4-facts-from-claude-code)). The check of
  the `auto` mode also stopped some commands that write or read a named
  path and let others run, and which ones it stops cannot be predicted. So
  no deny rule names a path that the workflow of a member writes with a
  command ([ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md),
  owner decision G2b-6). A deny rule
  also cannot say "only this file", so a member can still write the
  `report-*.md` of another developer, the `review-*.md` of another reviewer
  and the files of another adversarial reviewer. The ADR has the table of
  each boundary of each core persona, with the rule or the reason that no
  rule can name it.
- The prompt of `claude` names the `plain-english:simple-english` skill,
  states the behavior of Claude Code that the git workflow relies on (what a
  plain `cd` does to the shell, and which git forms have an allow rule),
  and states the file writes rule: a member writes a file with `Write` or
  `Edit`, not with a heredoc or `sed -i`. These texts are true for Claude
  Code only, so the provider-neutral `base` does not hold them
  ([ADR 0034](90-decisions/0034-claude-code-rules-in-the-claude-persona.md)).
- Each core member allows the read-only git commands
  `Bash(git status:*)`, `Bash(git log:*)`, `Bash(git diff:*)`,
  `Bash(git show:*)`, `Bash(git rev-parse:*)` and
  `Bash(git worktree list:*)`, and denies `Bash(git * --output*)`. No
  persona names `SendMessage` or `ListAgents`: the build sets the rules for
  these tools, and a generated hook limits the recipients of each member
  that can send a message
  ([Messages between members](35-member-messages.md#7-generated-output)).
  `git fetch` is not allowed, because `--upload-pack=<command>` makes git
  run a command; in the `manual` mode it asks the user. The audit of the options of the
  allowed commands is in [ADR 0010](90-decisions/0010-team-workflow.md).
  `--output=<file>` of `git diff`, `git log` and `git show` writes a file
  with no question, also the hook of a member, so the deny rule
  `Bash(git * --output*)` refuses each git command with the `--output`
  option. The plain commands still run with no question
  ([live check](35-member-messages.md#4-facts-from-claude-code), which also
  names commands that the rule refuses by mistake).
  `claude` lists these git rules, the allow rules `Read`, `Grep` and
  `Glob`, and the deny rules `Agent`, `Edit(**/.git)`,
  `Edit(**/.git/**)`, `Edit(~/.gitconfig)`, `Edit(~/.config/git/**)`, and
  for the files of the user `Edit(~/.claude/**)`, `Edit(~/.claude.json)`,
  `Edit(~/.bashrc)`, `Edit(~/.bash_profile)`, `Edit(~/.profile)`,
  `Edit(~/.zshenv)`, `Edit(~/.zprofile)` and `Edit(~/.zshrc)`.
  `lead`, `developer`, `reviewer` and `adversarial-reviewer` add to these
  lists and remove from them
  ([generator design, section 8](20-config-generator.md#8-merge-rules)),
  so each rule of `claude` is written one time. In the `manual` mode, each
  other `Bash` command asks the user. A prefix rule does not match
  `git -C '<folder>' status` or `cd '<folder>' && git status`, so in the
  `manual` mode these forms ask too; a `git status` after a separate `cd`
  into an added folder does not (Claude Code 2.1.345, checked on
  2026-12-11). In the `auto` mode, `git -C '<folder>' status --short` and
  `cd '<folder>' && git status --short` ran with no rules set (rows Q1 and N5
  of [ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md)). The
  owner kept the prompt rules for both forms (owner decision G2b-18). So no
  member, also not the lead, runs git with `-C`. A rule such as
  `Bash(git -C * status:*)` is not used, because `*` also matches
  `git -C x push origin status`.
- The deny rules `Edit(**/.git)` and `Edit(**/.git/**)` of `claude` mean
  that no core member can write the git config, a hook or the `.git` file of
  a worktree with `Edit` or `Write`. Without these rules, `developer` could
  set `core.fsmonitor` or `diff.external`, and the allowed `git status` or
  `git diff` would run that command with no question. The rules have no `/`
  at the start, so they match a `.git` path anywhere, also the main checkout
  outside the work root. A deny wins over an allow rule, also in a worktree.
  A persona or patch on top of `claude` keeps these rules, unless it removes
  them or sets a plain `deny` list.
  The deny rules `Edit(~/.gitconfig)` and `Edit(~/.config/git/**)` name the
  user git config files, so that a later wider allow rule cannot reach them.
  The eight rules for the Claude config and the shell start files of the
  user do the same for the files that change what each later session of the
  user runs. No rule `Edit(~/**)` is possible, because the work folder is
  below the home folder by default. The two Claude config rules name the
  default folder `~/.claude/` and the file `~/.claude.json`. A session that
  sets `CLAUDE_CONFIG_DIR` keeps its config in another folder, and no rule
  names it: the launch script keeps the variable, and a probe wrote a file in
  such a folder under the eight rules (row N4 of
  [ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md), owner
  decision G2b-27). A backlog row tracks a build rule for it.
  The `.git` rules do not close the whole git config path. Git also uses a
  folder with `HEAD`, `config`, `objects/` and `refs/` as a repository, and
  these names match the worktree rule of `developer`. Two guards close this.
  The launch script sets `safe.bareRepository=explicit` (section 9.2 of the
  [generator design](20-config-generator.md)), so git does not use such a
  folder that it finds, and its `core.fsmonitor` does not run (git 2.38 or
  later). Claude Code 2.1.345 also asks before it writes a file named `HEAD`
  that can make git treat its folder as a repository.
- No core member allows a bare `Skill`. Each allows the skill that its
  prompt names, `Skill(plain-english:simple-english)`, and `developer`
  also allows `Skill(simplify)`. The checks of these rules are in
  [ADR 0010](90-decisions/0010-team-workflow.md): both skills also run
  without an allow rule, so no question goes away or comes back.
- `lead` adds to the lists of `claude` one allow rule,
  `Edit(/{{team.work_dir}}/*/*.md)`, for the Markdown files at the top of
  each task folder, and six deny rules. They keep it from
  writing a `CLAUDE.md` or `CLAUDE.local.md` in the folders above a
  worktree: `Edit(/{{team.work_dir}}/CLAUDE.md)`,
  `Edit(/{{team.work_dir}}/CLAUDE.local.md)`,
  `Edit(/{{team.work_dir}}/*/CLAUDE.md)`,
  `Edit(/{{team.work_dir}}/*/CLAUDE.local.md)`,
  `Edit(/{{team.work_dir}}/*/worktrees/CLAUDE.md)` and
  `Edit(/{{team.work_dir}}/*/worktrees/CLAUDE.local.md)`. The build adds the
  rules for `SendMessage` and `ListAgents`, as above.
  `lead` has no `Edit(/{{repo.path}}/**)` for now (owner decision G2b-31):
  it copies the `.codegraph/` index from the main checkout with `cp -R`, and
  Claude Code refused that command under the rule (row N1 of
  [ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md)). The rule
  returns when the orchestrator prepares the index of each worktree before it
  launches the lead (backlog row). The prompt rule, no edit outside the work
  folder, stays.
  The lead writes no code, but its workflow writes files in a worktree and
  in a probe folder with commands: `git worktree add` checks out the files
  of the repo, `cp -R` copies the `.codegraph/` index there, `make tools`
  builds there, and the cleanup deletes a probe folder with `find`. No deny
  rule names these paths (owner decision G2b-6, in the first bullet of this
  list), so that the lead changes no file in a worktree or a probe folder is
  a prompt rule. In the `manual` mode, an edit of a file in
  `worktrees/` asks the user, because the allow rule does not cover it. In
  the `manual` mode, each other edit and each `Bash` command other than the
  read-only git commands asks the user. Its prompt gives the
  delegation workflow:
  1. Create the task folder and the worktrees, and write a brief for each
     member: the goal, the acceptance criteria, the limits and the
     worktrees.
  2. Give each brief to its member, for example `developer` or `reviewer`,
     as the generated section Hand-offs of the prompt says
     ([Messages between members](35-member-messages.md#8-prompts)).
  3. Check each report against its brief. Give a new brief until
     no review has an open P0 or P1 finding. A defect that a review gives
     no rank counts as P1.
  4. Report to the user, and land the work only when the user asks. First
     check that a review of the whole task branch names the commit of
     `git rev-parse task/<task id>` in the main checkout as reviewed, and
     that no review has an open P0 or P1 finding; if not, send a new review
     brief. Before the landing, give the user each open P2 finding as a
     proposed follow-up task, and each owner question of a review, and land
     only after the user answers each owner question (owner decision of
     2026-12-15, [ADR 0018](90-decisions/0018-review-rules-in-core.md)). Then push
     `task/<task id>` to `<default branch>` of the remote (section 6). Do not
     merge or fast-forward in the main checkout.
  5. Clean up the task (section 6.2).

  The prompt also says: do not write code, do not accept an edit
  outside the work root, and write literal paths in commands, not shell
  variables, because Claude Code cannot match a command with a variable
  against a rule, and in the `manual` mode it asks the user. This rule is about the `Edit` and `Write` tools
  and changes to code; the git and code search steps of the workflow
  (`git worktree add`, the copy of `.codegraph/`, `codegraph sync`) are
  allowed.
- `reviewer` adds one `Edit` rule,
  `Edit(/{{team.work_dir}}/*/review-{{persona.name}}.md)`, so that in the
  `manual` mode it can write its own review and nothing else without a
  question (owner decisions of 2026-12-12). It reads the diff of the developer,
  which can hold injected text, so it must not change a brief, a report
  or `log.md` without a question. Its other rules are those of `claude`.
  It also denies each path that its prompt forbids and that a pattern can
  name: `Edit(/{{repo.path}}/**)` (the main checkout, where it changes no
  file), the six `CLAUDE.md` rules of the `lead`, and the other kinds of
  task file: `Edit(/{{team.work_dir}}/*/brief-*.md)`,
  `Edit(/{{team.work_dir}}/*/report-*.md)`,
  `Edit(/{{team.work_dir}}/*/verdict-*.md)`,
  `Edit(/{{team.work_dir}}/*/log.md)` and
  `Edit(/{{team.work_dir}}/*/probes-*/**)`. The review of another reviewer
  is not named: a deny cannot exclude its own file. No rule names a
  worktree: the reviewer runs the checks of the repo there, which write
  build output, so that it changes no file in a worktree is a prompt rule.
  Neither `lead` nor `reviewer` lists a bare `Write`, because it has no
  path limit. It runs on opus with high effort (owner decision of
  2026-12-15). The tip and the scope of a review are the rule of the Review
  section of `fragments/git-workflow.md`. The core prompt has no round
  protocol (`## Round <n>`, the IDs `R<round>-<number>`, the check of each
  fix in round 2 and later): the protocol needs lead rules that the core does
  not have, so it is trial text of the project layer
  (`.agent-team/personas/reviewer-trial.yaml`, lesson `I-2`) until the
  lead rules of `I-3` are backported ([ADR 0018](90-decisions/0018-review-rules-in-core.md)).
- `adversarial-reviewer` gives the merge verdict of a task. The persona is in
  the core library, but the default team has no member on it, and the core
  lead has no rule for it (section 3). A team that uses it adds the member
  and gives its lead the rules for the verdict: when to ask for one, the
  rule for what the lead may land, and what to do after `no merge`. The lead
  gives the persona a brief that names the worktree, the commits, the design
  pages, the plan, the design records (for example ADRs), the decisions of
  the owner and the verdict number `<n>`, and no review, `log.md` or
  conclusion of the lead. For an item that the brief does not give, the
  verdict says "not given" under "Not checked". The persona runs on opus
  with high effort. It adds two `Edit` rules,
  `Edit(/{{team.work_dir}}/*/verdict-*-{{persona.name}}.md)` for its
  verdicts and `Edit(/{{team.work_dir}}/*/probes-{{persona.name}}/**/*)` for
  its probes, and no more. Its other rules are those of `claude`. Its deny
  rules are those of `reviewer`, except that it denies
  `Edit(/{{team.work_dir}}/*/review-*.md)` and not `verdict-*.md` and
  `probes-*`: those patterns also match its own files, so no rule names the
  verdicts and probes of other members. It also denies two reads,
  `Read(/{{team.work_dir}}/*/review-*.md)` and
  `Read(/{{team.work_dir}}/*/log.md)`, because its prompt forbids it to read
  a review or `log.md`. An earlier verdict has the pattern of its own
  verdict, so no rule names it. The ADR gives the probe of these rules in
  the `auto` mode. It judges
  each verdict from the files alone: it does not read a review, `log.md`,
  other notes of the lead or an earlier verdict, and it does not use an
  earlier verdict that it holds in its own context. A new process for each
  verdict is not part of the persona. This project asks for it in a trial
  rule of the lead (lesson `I-92`). Its prompt gives this method:
  1. List the requirements from the design, the plan, the design records
     and the owner decisions (`Q1`, `Q2`, ...), each with its source.
  2. Find the facts from the code, by reading, running and probing, without
     the requirements list (`F1`, `F2`, ...), each with its evidence.
  3. Compare: each requirement that no fact meets, and each fact that no
     requirement explains.
  4. Judge, write the findings, and write the verdict `merge` or
     `no merge`.

  Step 2 has an attack checklist for each kind of work: code, tests,
  designs and docs. The prompt limits the verdict to five P2 findings, and
  groups the P2 findings of one cause. It confirms or refutes each
  suspicion with a probe, a test or a read of the source, and lists what it
  could not check under "Not checked", with the probe that would settle it.
  It does not write `merge` after a read alone: at least one probe or test
  that it ran against the changed behavior, with its output, must stand
  behind a `merge`. If it ran none, it writes `no merge` and names the probe
  that it needs under "Not checked". The verdict file `verdict-<n>-<member>.md` has the
  sections Requirements, Facts, Comparison, Findings, Owner questions,
  Checked, Not checked and Verdict, and names the full commit id and the
  scope. It writes no `report-<member>.md`, puts its probes in
  `probes-<member>/` of the task folder and not in a worktree, changes no
  file in a worktree, and does not commit.
- The rubric that `reviewer` and `adversarial-reviewer` share is the
  fragment `fragments/review-rubric.md`. It ranks a finding by its result:
  P0 blocker, P1 must fix, P2 follow-up (with a proposed task), P3
  nit (not reported). Only P0 and P1 stop the merge. A gap in test code is
  P2 when the probes show that the product code is correct, and P1 only
  when a probe shows a product defect that the gap lets through. A finding
  needs a requirement or fact, evidence and a fix. It also ranks the
  violations of the design quality standard, so the ranking has one home.
- The design quality standard is the fragment `fragments/design-quality.md`.
  `developer`, `reviewer` and `adversarial-reviewer` include it. It asks for
  one home for each rule, no conflicts, cohesive and not disjoint code, only
  the complexity that the requirements need, aligned and cohesive docs, no
  orphans and no filler.
- `developer` removes `Agent` from the deny list of `claude`, adds
  `Skill(simplify)`, and adds two `Edit` rules:
  `Edit(/{{team.work_dir}}/*/report-{{persona.name}}.md)` for its report
  (`persona.name` is the member name), and
  `Edit(/{{team.work_dir}}/*/worktrees/*/**/*)` for each file in a
  worktree, also the `CLAUDE.md` of the repo, which is part of the code.
  The last `/*` makes the rule skip a file directly in `worktrees/`, which
  `*/worktrees/*/**` matched in a check. In the `manual` mode, each other
  edit asks the user:
  a file in the work folder outside a worktree (a brief, `log.md`,
  a review, a `CLAUDE.md` or a `.claude/` file that would load into the
  members), a file in the main checkout and a file of the user, for
  example a shell start file. It does not allow a bare `Edit` or `Write`,
  because these reach each file of the user with no question (owner
  decisions of 2026-12-12). An `Edit` rule also covers `Write`. It gets the git,
  message and skill rules above. Its prompt includes the coding workflow and
  the design quality standard.

  In the `auto` mode, only deny rules bind, so `developer` also denies each
  path that its prompt forbids and that a pattern can name:
  `Edit(/{{repo.path}}/**)` (the main checkout),
  `Edit(/{{team.work_dir}}/*/brief-*.md)`,
  `Edit(/{{team.work_dir}}/*/review-*.md)`,
  `Edit(/{{team.work_dir}}/*/verdict-*.md)`,
  `Edit(/{{team.work_dir}}/*/log.md)` and
  `Edit(/{{team.work_dir}}/*/probes-*/**)`. It has the same six `CLAUDE.md`
  rules as the `lead`. The report of another member is not named: a deny
  cannot exclude its own file.
- The six `CLAUDE.md` deny rules of `lead`, `developer`, `reviewer` and
  `adversarial-reviewer` keep a member from writing these files in the work
  folder: the allow rule `*/*.md` of the lead matches `<task>/CLAUDE.md`,
  and in the `auto` mode no allow rule binds. Claude Code loads no
  `CLAUDE.md` from a folder in `additionalDirectories` (below), and the
  rules keep that path closed if this changes. A deny wins over an allow.
  The rules name the folders above a worktree and not `**`, because the
  prompt rule of the work folder (section 6) lets a `CLAUDE.md` of a repo in
  a worktree change: the `developer` edits it, `git worktree add` of the
  `lead` writes it, and a copy of a worktree or repo in a probe folder holds
  one. A `CLAUDE.md` in another folder of a task folder is named by none of
  the six rules. The project persona `process-steward` of this repository
  has the same six rules (owner decision G2b-28): it has the git workflow
  through `base`, and its rebase rewrites a tracked `CLAUDE.md` of a repo in
  a worktree.

The work root is in `permissions.additionalDirectories` of each member's
`settings.json`, not in `--add-dir`
([ADR 0016](90-decisions/0016-extra-folders-in-settings.md)). With Claude
Code 2.1.346, such a folder asks no trust prompt, is not written to the
trust list, and gives file access only: Claude Code loads no `CLAUDE.md`,
settings, skills, commands or agents from it
([permissions](https://code.claude.com/docs/en/permissions#additional-directories-grant-file-access-not-configuration)).
In a probe, a `CLAUDE.md` in a subfolder of such a folder did not load
either, also after a `Read` of a file next to it. A member can `cd` into
the folder in Bash. So the work root is not in `trust_paths`. The fragment
rule to read the rules of the repo stays, because the `CLAUDE.md` and
`.claude/rules/` of a worktree do not load from the work root.

An absolute path in an `Edit` rule starts with `//`, for example
`Edit(//tmp/scratch.txt)`; a single `/` anchors at the settings source.
`{{team.work_dir}}` is an absolute path that starts with `/`, so the rule is
written `Edit(/{{team.work_dir}}/*/*.md)` and fills to `Edit(//home/...)`.
Claude Code matches file writes against `Edit(...)` rules only, and an
`Edit` rule covers `Write` and `NotebookEdit`; a `Write(path)` rule does not
match ([permissions](https://code.claude.com/docs/en/permissions#read-and-edit)).
The rules use gitignore patterns: `*` stays inside one path segment and
`**` crosses directories, so the allow rule does not cover a file in a
worktree.
The docs say that an `Edit(*)` allow rule pre-approves the tool only in the
working folders; they do not say the same for a rule with a longer path. The
work root is an additional folder of the member in any case. A check with
Claude Code 2.1.345 (`-p`, in the `default` and the `manual` mode,
2026-12-11) shows that the rule lets `Write` create a Markdown file at the
top of a task folder in an `--add-dir` folder without a question, also with
a space or `)` in the path, and that it does not cover a file in
`worktrees/`. A check with Claude Code 2.1.346 (`-p`, `default` mode,
2026-12-14) shows that, for a folder in `additionalDirectories`, the rule
`Edit(//<folder>/*/*.md)` lets `Write` create `<folder>/task1/a.md` and
refuses `<folder>/task1/sub/b.md`. The build fills variables
in the whole persona, tool rules and `add_dirs` included, and
checks only the name part of a tool rule. Only the variable
`team.work_dir` is new; a test proves it in a tool rule and in `add_dirs`.

## 8. Left to the builder

- The text of the two fragments and of the lead prompt, within section 6
  and section 7.
- The tests: the variable, the work root path, the tool rules with a path,
  `add_dirs`, the launch wrapper, and the golden sessions.
- A check, before the fragments are final, that a copied index plus
  `codegraph sync` gives the same search results in a worktree as a new
  index, and whether the codegraph server syncs a worktree by itself.
- The ADR that records these decisions, and the changes to the
  [configuration generator](20-config-generator.md) design (sections 7.2,
  7.3, 7.5 and 9).
