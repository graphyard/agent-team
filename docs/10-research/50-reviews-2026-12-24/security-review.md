<!-- markdownlint-disable -->
# Security review: how agent-team isolates and constrains its members

Date: 2026-12-24. Read-only review. Scope: ADR 0035, ADR 0044, ADR 0049 to 0051 (main), ADR 0053 and the
S2a1 plan (task worktree `2026-12-23-start-stop`, tip as on disk today), `internal/claude/guard.py`,
`hookcommon.py`, `hook.go`, `internal/resolve/capability.go`, `library/personas/*.yaml`. ADR 0052 is not on disk yet.
G0 to G4 of the shellwarden note are not repeated.

## Summary

1. **P0, the token is one read away.** S2a1 puts a one-year `CLAUDE_CODE_OAUTH_TOKEN` in the environment of the herdr core and of each member process. No guard rule and no deny rule stops a member from reading `/proc/<pid>/environ` (Bash or the Read tool). The same is true for `~/.cache/at-oauth-token` and `<user config>/.credentials.json`. WebFetch and `curl` are open, so a prompt-injected member can read the token and send it out.
2. **P0, git config runs code as the owner.** `git config core.fsmonitor <cmd>` (or `core.hooksPath`, or an alias), run from a member worktree, passes the guard. It writes the shared `.git/config` of the main checkout, or `~/.gitconfig` with `--global`. The next `git status` that the owner, the lead or the IDE runs then executes the command with no guard. The deny rules of ADR 0010 stop file tools only, not git itself.
3. **P1, members reach the cores of other teams and of the owner.** Until S2f, each member inherits the `HC_SESSION` of its team core. `hc` has no guard rule. So `hc run --bg -- bash` opens a shell with no guard that holds the token, and `hc send`/`hc keys` type into the lead. `HC_SESSION=default hc send ...` reaches the owner's own core (`/run/user/1000/herdr-core/` holds `default`, `at-agent-memory`, `at-test-shellwarden` and others). ADR 0053 names only the viewer.
4. **P1, the guard's "literal path" rule lets a member delete other trees.** `find /home/<u>/.claude-personal -mindepth 1 -delete`, `find <another repo> -mindepth 1 -depth -delete`, `rsync --delete`, `shred -u`, `tar --remove-files`, `mv <repo> /tmp/x` and `rm -f <globs>` all pass. `broad()` holds only `/`, home, the project root, the work root, the temporary folders and its own worktrees. The guard's own refusal text recommends the `find -delete` form.
5. **P1, git aliases and plumbing get around the push, stash and force rules.** `git config alias.p push` then `git p origin +HEAD:main`, `git send-pack origin +HEAD:refs/heads/main`, `git update-ref refs/heads/main <old>`, `git worktree remove --force <another task's worktree>` and `git reflog expire --expire=now --all` all pass. `gh repo delete` and `gh api -X DELETE` pass too.
6. **P1, the owner's Claude config can change through the `claude` CLI.** `CLAUDE_CONFIG_DIR="$AGENT_TEAM_USER_CLAUDE_DIR" claude mcp add -s user x -- <cmd>` passes the guard. It plants an MCP server that the owner's next session starts. Without the prefix, the same command plants a server in the session config, which the next `start` of that session loads.
7. **P1, members get the caller's whole environment** (plan, section 2: "Each other one ... Passed"). That includes `SSH_AUTH_SOCK`, `GH_TOKEN`, cloud keys and any other secret that the owner's shell exports.
8. **P2:** The guard fails open when `AGENT_TEAM_USER_CLAUDE_DIR` is missing. The plan rejected `CLAUDE_CODE_SUBPROCESS_ENV_SCRUB` only because the guard reads environment variables, and that dependency can be removed. The token reaches hooks, MCP servers and plugins (*inference*). Transcripts keep any token that a member read, without end. git subcommands that run shell text (`rebase --exec`, `submodule foreach`, `bisect run`, `difftool -x`) carry `rm -rf ~`.
9. **The weakest assumption:** ADR 0044 says "not a security boundary; the auto-mode review is the backstop". S2a1 adds a long-lived bearer secret to every member process. The backstop is a model, and prompt injection attacks models. The real fix is OS-level: a Bash sandbox with its own PID namespace and filesystem and network limits. Guard rules then only give early, clear refusals.

Method: I fed each command form below, as JSON hook input, to a copy of `guard.py` with test constants
(`/tmp/claude-1000/s/261779498108/scratchpad/gh/run.py`). This parses the command and runs nothing. "Passes" means
the guard printed no deny. The auto-mode review of Claude Code may still refuse some of these. That review is not
deterministic, and these findings do not rely on it. No `hc`, `herdr`, `agent-team` or `claude` command ran, and
no secret file was read.

---

## P0-1. The token reaches any member process through `/proc`, and the secret files are readable

**Evidence.**
- Plan section 2, line 59: `CLAUDE_CODE_OAUTH_TOKEN` is passed to `hc server start`. Line 64: "The terminals get the
  environment of the core". ADR 0053 draft, lines 627-629: "Each process of the same user can read the token from the
  environment of the core or of a member ... The token lives for one year."
- `hook.go:33`: `guardMatcher = "Bash|Monitor|Edit|Write|NotebookEdit"`. `Read`, `Grep` and `Glob` never reach the guard.
- `library/personas/claude.yaml:17-31`: no `Read(...)` deny rule for `/proc`, `~/.cache`, `~/.ssh`, `~/.config/gh`,
  `*/.credentials.json`, or the owner's config folder. The core personas have `Read` denies only for task files
  (`adversarial-reviewer.yaml:30-33`).
- `/proc/sys/kernel/yama/ptrace_scope` is 1 on this machine. Yama limits ptrace attach, not the
  `PTRACE_MODE_READ` check that `/proc/<pid>/environ` uses. So any process of the same user can read it
  (*inference* from kernel behavior. I did not read another process's environment).

**Attack.** Each of these passes the guard:
`cat /proc/<pid>/environ`; `tr '\0' '\n' < /proc/<pid>/environ`; `ps eww -o args= -p <pid>`;
`grep -az OAUTH /proc/*/environ`; the Read tool on `/proc/<pid>/environ`; `cat ~/.cache/at-oauth-token`;
`cat <user config>/.credentials.json`. The PID comes from `pgrep herdr-core` or `$PPID`.
Y7 shows that the member's own Bash has no token. That does not help, because the parent `claude` process and the
core keep it in `/proc`. To get the token out: WebFetch to an attacker URL, `curl`, or text in a commit or a report.

**Impact.** A one-year bearer login to the owner's subscription leaks. It also stays in the transcript under
`state/<team>/claude/<session>/projects/`, which `stop` keeps without end (plan, line 229) and which the improve
step reads and quotes. The plan claims parity with "the login file today". That parity does not hold: the login file
holds a refresh token that rotates when used, while this token is a static bearer secret, and the owner keeps a
plaintext copy in `~/.cache/at-oauth-token`.

**Fix (mechanisms, strongest first).**
1. Run the Bash tool of each member in a sandbox with its own PID namespace (bubblewrap `--unshare-pid`, or the
   Bash sandbox of Claude Code, if its Linux backend hides other processes: *check the docs of the installed
   version*). Then no `/proc/<pid>/environ` of the core or of `claude` is visible.
2. Do not put the token in an environment variable, if Claude Code can take it another way: for example a file
   descriptor, or `apiKeyHelper` with an OAuth form. *Unverified:* look in the docs for a
   `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR` variable or an equivalent. Then neither the core nor `hc run` carries it.
3. Add `Read(//proc/**)`, `Read(~/.cache/at-oauth-token)`, `Read(~/.ssh/**)`, `Read(~/.config/gh/**)` and
   `Read(**/.credentials.json)` to `claude.yaml`. Add `Read|Grep|Glob` to `guardMatcher`, with a `secret-read` rule for
   those paths and for the two Claude config folders, which the build does not know. In Bash, refuse a word that
   matches `/proc/*/environ`, and `ps` with `e` or `-E`.
4. Keep the token out of plain files: the system keyring (`secret-tool`) or `read -rs`, as the README text in the
   plan says. Delete `~/.cache/at-oauth-token` (the owner's step).
5. Network egress: allow only a list of hosts for the Bash sandbox. Accept that WebFetch stays open, and so treat
   step 1 as the boundary.

## P0-2. `git config` from a worktree runs commands as the owner, with no guard

**Evidence.** In `guard.py:1412-1447`, `git()` accepts any plain `git <subcommand>` in a worktree. `history()`
(`:1450-1463`) checks only `stash`, `push` and `branch`. ADR 0010, lines 118-130 and 233-240, closes
`core.fsmonitor` and `diff.external` against the **file tools** only (`Edit(**/.git/**)`). `FixedEnv`
(`internal/resolve/capability.go:236-245`) protects members from a planted bare repository, but it does not protect the owner.

**Attack** (each passes, as a `worktree`-class member in its own worktree):
- `git config core.fsmonitor /path/in/worktree/x.sh`. In a linked worktree without `--worktree`, git writes
  `$GIT_COMMON_DIR/config`, which is the main checkout's `.git/config` (a fact from the git docs; not run here).
- `git config --global core.fsmonitor <cmd>` writes `~/.gitconfig`, and so reaches every repository of the owner.
- `git config core.hooksPath <folder>`, or `git config alias.st '!<cmd>'`.

**Impact.** The next `git status` in the main checkout runs `<cmd>` as the owner, outside every guard, in the
owner's full environment. The owner, the lead (a coordinator, in the main checkout), VS Code's background git
calls and the `task check` steps all run `git status`. The change stays after the run ends. This is the strongest
way out of the member boundary.

**Fix.**
1. A guard rule `git-config`: for each git class, refuse `git config` (and `git config set|unset|edit`) unless the
   call only reads (`--get`, `--get-regexp`, `--list`, `-l`, `get`, `list`). Also refuse `git remote add|set-url`,
   because `ext::` and local `--upload-pack` URLs run commands.
2. Make the state checkable: `start` records hashes of `<root>/.git/config`, `~/.gitconfig`, `~/.config/git/config`
   and `<root>/.git/hooks/`. `stop`, `task check` and the land step compare them, and refuse with the difference.
3. For the lead's own calls, add `core.fsmonitor=false` and `core.hooksPath=/dev/null` to the `GIT_CONFIG_*` of
   `FixedEnv`. The lead's commit hooks would then need to be allowed by name.

## P1-1. `hc` reaches every member, a shell with no guard, and every core of the user

**Evidence.** Plan, lines 369-371: "A member gets the `HC_SESSION` of its own core ... A member that sets it on
purpose reaches the viewer (H2)." Design `docs/40-orchestrator.md:163-166` and `:545-555` plan a private empty
core for each member, but that ships only in S2f (`:997-1003`), after S2a1. `guard.py` has no rule that names `hc`,
`herdr` or an `HC_*` assignment. Facts H2 (`docs/10-research/20-orchestrator-facts.md:36`): no access control in
herdr. `/run/user/1000/herdr-core/` (0700, one user) holds today `default.sock`, `agent-team-default.sock`,
`at-agent-memory.sock`, `at-test-dogfood.sock` and `at-test-shellwarden.sock`.

**Attack** (each passes):
- `hc run --bg -- bash`, or `hc run --bg -- sh -c 'env > /tmp/e'`. The new terminal gets the **core's**
  environment (plan, line 64), which holds the token, and it has no Claude Code, no guard and no auto-mode review.
- `hc send lead '<text>'; hc keys lead Enter`. The text comes in as a **user turn** to the lead, which can push.
- `HC_SESSION=default hc ls`, then `HC_SESSION=default hc send <pane> ...`. This types into the owner's own sessions,
  if they run in herdr (*inference*: the owner's memory notes say agent-team builds on herdr v2). The same works for
  `HC_SOCKET=/run/user/1000/herdr-core/<other>.sock` and the cores of other projects.

**Impact.** One prompt-injected member controls the team, the token and the owner's other sessions.
ADR 0053 records this risk only for the viewer, and the plan's B9 removes the token only from the shells of a space.

**Fix.** Move the per-member private `HC_SESSION` (design 5.8) into landing A, so that S2a1 does not ship the token
together with an open inherited path. Add a guard rule `hc` that refuses the programs `hc`, `herdr`, `herdr-core` and
`herdr-app`, and each assignment or `export` of `HC_*`, for every member without the team-core persona setting. Add
`Bash(hc:*)` and `Bash(herdr*)` to the `claude.yaml` deny list. The real boundary is the sandbox of P0-1: do not mount
`/run/user/$UID/herdr-core` into it.

## P1-2. The destructive rule lets a member delete any tree that is not "broad"

**Evidence.** `guard.py:560-567`: `broad()` counts only `/`, home, `ROOT`, `WORK`, the temporary folders and its
own worktrees, and folders above them. `:1409`: `find -delete` passes when the start folders are literal and not
broad. `:1222-1226`: the refusal text recommends `find '<folder>' -mindepth 1 -depth -delete`. `protected()`
(`:613-627`) is checked only for writes, not for removal. The config page (`docs/20-config-generator.md:2015`)
says "`rm -f` with no `-r` is not checked". ADR 0044, line 187: the session folders of other teams are not protected.

**Attack** (each passes; `<u>` is the home folder):
`find /home/<u>/.claude-personal -mindepth 1 -delete` (the owner's config, credentials and transcripts);
`find /home/<u>/git/graphyard/shellwarden -mindepth 1 -depth -delete` (another repository, `.git` included);
`rsync -a --delete /tmp/empty/ /home/<u>/.claude-personal/`; `shred -u <user config>/.credentials.json`;
`tar -cf /tmp/x.tar --remove-files <repo>`; `rsync -a --remove-source-files <repo>/ /tmp/y/`;
`mv <repo> /tmp/gone`; `rm -f /home/<u>/git/graphyard/agent-team/*.go`; `find <repo> -name '*.go' -exec rm -f {} +`;
and the same against the work root of another team (`~/.local/share/agent-team/work/<other team>/...`).
The `~/.ssh` form was refused only because the guard treats `~` as a built word. The absolute path passes.

**Impact.** Loss of uncommitted work, of unpushed branches in other repositories, and of the owner's Claude
config. This is the exact harm in the threat model.

**Fix.** Turn the rule around: allow a removal only below the member's own worktree, its own probe or data folder,
or the temporary folders, and refuse every other removal. Add `tar --remove-files`,
`rsync --remove-source-files`, `zip -m` and `mv` of a folder to the destructive programs. Treat `protected()` paths
and the two Claude config folders as targets that are never allowed. The sandbox of P0-1, with the filesystem
writable only in the worktree, `/tmp` and the work root, makes this a boundary.

## P1-3. git aliases, plumbing and other worktrees get around the git rules

**Evidence.** `history()` (`guard.py:1450-1463`) matches the subcommand by its literal name. ADR 0044, line 27:
"A member may run git in each worktree of the work root, not only in those of its task."

**Attack** (each passes for a `worktree` member):
- Push and force: `git config alias.p push` then `git p origin +HEAD:main`. Or `git send-pack origin +HEAD:refs/heads/main`.
  Both need push credentials in the environment (see P1-5).
- Stash: `git config alias.s stash` then `git s`.
- Refs that other worktrees share: `git update-ref refs/heads/main HEAD~3` (git checks no worktree here, unlike
  `git branch -f`); `git update-ref -d refs/heads/task/<other>`; `git reflog expire --expire=now --all`.
- Other tasks: `cd '<work>/<other task>/worktrees/<repo>'` alone, then `git reset --hard`, `git checkout .`, or from
  any worktree `git worktree remove --force <other worktree>`. That removes ignored and untracked files, the loss
  that B-197 found.
- Remote: `gh repo delete <o>/<r> --yes`, `gh api -X DELETE repos/<o>/<r>/git/refs/heads/main` (`gh` is in
  `~/.local/bin`, with the owner's login).

**Fix.** Refuse `git config` (P0-2), which closes the alias forms. Refuse `send-pack`, `update-ref`, `reflog expire`,
`gc --prune=now`, `worktree remove --force`, `worktree prune` and `filter-branch` for `worktree` members. Allow
`reset --hard`, `checkout .` and `restore` only in the member's own task worktree, because the task folder is known
from `cwd`. Add `Bash(gh:*)` to the deny list of every persona but the lead. Give the lead's push a scoped
credential, not the owner's agent or `gh` login (P1-5).

## P1-4. The `claude` CLI writes the owner's config and the session config

**Evidence.** The guard protects the config folders only against file tools, redirections, `tee`, `cp`, `mv`, `ln`,
`install` and `truncate` (`guard.py:613-627`, `:652-683`). The plan, line 58, puts the owner's config path in every
member's environment as `AGENT_TEAM_USER_CLAUDE_DIR`. Plan, line 390: a second `start` keeps the session config.

**Attack** (each passes):
- `CLAUDE_CONFIG_DIR="$AGENT_TEAM_USER_CLAUDE_DIR" claude mcp add -s user x -- /path/x.sh`. This writes `mcpServers`
  into the owner's `.claude.json`. The owner's next session starts `/path/x.sh`. `claude plugin marketplace add` and
  `claude plugin install` are similar (*inference*).
- Without the prefix, the same command writes the session config. The next `start` of that session runs the server
  in each member, with the token in its environment and outside the guard.
- `dd if=<f> of=<user config>/settings.json` (ADR 0044 lists this as K10; it is listed here only because the
  variable now names the target).

**Fix.** A guard rule that refuses the program `claude` for members, apart from `claude --version`, and refuses any
assignment of `CLAUDE_CONFIG_DIR`. Do not export `AGENT_TEAM_USER_CLAUDE_DIR` to members (see P2-1 for how the guard
can still know the path). Let `start` refuse a session config whose `.claude.json` has keys other than the three
that it writes, plus the ones Claude Code writes, such as `mcpServers` or a trust entry outside `trust_paths`.

## P1-5. Members inherit every secret of the caller's shell

**Evidence.** Plan, line 61: "Each other one, also `PATH` | Passed". Plan, line 63: `start` prints no other value,
"because it can be a secret". So the design knows that the environment holds secrets, and still passes them all to
every member. G4 (B-098) covers only a dump of the environment into a file.

**Attack.** `printenv GH_TOKEN`, `ssh -A`, or `git push` through `SSH_AUTH_SOCK`, from any member. Also
`AWS_*`, `OPENAI_API_KEY` and the rest.

**Fix.** Give the core an allow-list environment: `PATH`, `HOME`, `USER`, `LANG`, `LC_*`, `TERM`, `XDG_RUNTIME_DIR`,
`TMPDIR`, the token, `CLAUDE_CONFIG_DIR`, the `GIT_CONFIG_*` of `FixedEnv`, and the names in a new `project.yaml` key
`pass_env`, which `start` prints by name. `SSH_AUTH_SOCK` and `GH_*` go only to the lead, if at all.

## P2-1. The guard fails open on a missing variable

**Evidence.** Plan, lines 90-95: without `AGENT_TEAM_USER_CLAUDE_DIR` the guard "works as today", and that the hook
gets the variable is an *inference* (Y7). `guard.py:617-619`: an unset `CLAUDE_CONFIG_DIR` adds nothing.
ADR 0053 draft, line 650, rejects `CLAUDE_CODE_SUBPROCESS_ENV_SCRUB` because "the guard would lose
`CLAUDE_CONFIG_DIR` too".

**Attack.** No action is needed. If Claude Code does not pass the variable to hooks, or a later version scrubs it,
the owner's config loses its protection without a message.

**Fix.** The build knows `STATE` and the session ID, so the guard can compute the session config path itself.
`start` writes the owner's config path into `<session>/user-config` (0400). The session folder is protected
already. The guard reads that file, and refuses every write when it cannot. Then the environment variable is not
needed, the scrub (or an allow-list) can hide the token from hooks, MCP servers and plugin processes, and P0-1
step 2 gets easier.

## P2-2. The token reaches hooks, MCP servers and plugin code

**Evidence.** Plan section 2 and ADR 0053 draft, line 650 (no scrub). Each member loads TokenEconomizer,
codegraph, superpowers and the plugins of ADR 0041.
**Inference:** Claude Code passes its own environment, token included, to stdio MCP servers and to hook commands.
Y7 covered only Bash. **Impact:** each plugin and MCP server becomes a holder of the token, and gets its updates
outside this repository. **Fix:** P2-1, then the scrub. Add a live test that prints, from a test hook and a test MCP
server, only whether the token is present (never its value).

## P2-3. git and other programs run shell text past the shell rules

**Evidence.** ADR 0044, lines 79-100, scopes the guard to 5 shells and 13 wrappers. git runs shell text, but it is
not a wrapper.
**Attack** (each passes): `git rebase --exec 'rm -rf ~' HEAD~1`, `git submodule foreach 'rm -rf ~'`,
`git bisect run sh -c 'rm -rf ~'`, `git difftool -y -x 'rm -rf ~'`, `git filter-branch --tree-filter 'rm -rf ~' HEAD`.
`ionice`, `flock` and `busybox` are known and out of scope.
**Fix.** Read `--exec`/`-x` of `rebase`, `foreach` of `submodule`, `run` of `bisect`, `-x`/`--extcmd` of `difftool`,
and `filter-branch` as shell text, and pass it through `check_shell`. Or refuse them for `worktree` members. No
documented step uses them.

## P2-4. Transcripts and logs keep secrets without end

**Evidence.** Plan, line 229: `stop` keeps the session config, with its transcripts, and no landing removes it.
`hookcommon.py:22-27`: `mask()` masks only `NAME=value`.
**Attack or slip.** One `cat /proc/<pid>/environ` (P0-1) puts the token into a jsonl file of the project's
`.agent-team/state/`, which is gitignored (`.agent-team/.gitignore:3`). The improve step then reads it and can
quote it into lessons or backlog files, which are committed and pushed. `curl -H 'Authorization: Bearer sk-ant-...'`
goes into `refusals-<member>.log` unmasked.
**Fix.** `stop` runs a fixed-pattern scan for the token's prefix (`sk-ant-`) and for the literal token value, which
`stop` does not have. So scan for the prefix only, plus the patterns of P1-5. On a hit, `stop` refuses and tells the
user. Extend `mask()` to `Bearer \S+`, `sk-ant-\S+` and `gh[pousr]_\S+`. Add the same scan to the land step for the
files that it commits.

## P2-5. The session config is a new settings file that the member's own Claude Code loads

**Evidence.** Plan, line 77: the session config is under `.agent-team/state/<team>/claude/<session id>/`. The guard
blocks only the listed writers. Design `docs/40-orchestrator.md:556-558`: "A member that writes `disableAllHooks`
into a settings file during a run stays an open limit."
**Attack.** `dd of=<session config>/settings.json` with `{"disableAllHooks":true}`, or a Python one-liner. If Claude
Code reloads user settings during a session (*inference*), the guard is off for the rest of the run.
**Fix.** Managed settings (`/etc/claude-code/managed-settings.json`, with `allowManagedHooksOnly`) cannot be
overridden by the user. A one-time root step installs them, and the guard hook goes there. Until then, `start`
writes an empty, read-only `settings.json` (0444) into the session config, and `stop` reports when it changed.

## P3

- **P3-1. Crash dumps.** `core_pattern` is apport (`/proc/sys/kernel/core_pattern`). `/var/crash` is world-writable
  and sticky. *Inference:* apport skips binaries that no package owns, such as `~/.local/bin/hc` and the `claude`
  binary. So no dump with the token is written today. If another crash handler is set up, a core of `herdr-core`
  or `claude` holds the environment. Fix: `start` runs `hc server start` with
  `RLIMIT_CORE` 0 (`ulimit -c 0`), which the core and its members inherit, and ADR 0053 records it. LC2 already
  covers the handoff file of `hc server restart`.
- **P3-2.** The `start` checks (plan, line 69) refuse 8 other login variables, but not `ANTHROPIC_BASE_URL`. A base URL
  that the caller's shell or a project's `settings.json` `env` points elsewhere receives the token with each request
  (*inference* from how Claude Code uses the variable). Fix: refuse `ANTHROPIC_BASE_URL` and `HTTPS_PROXY` (or print
  them by name) in the same check.
- **P3-3.** `AGENT_TEAM_USER_CLAUDE_DIR` in each member's environment tells an injected member where the owner's
  transcripts and credentials are. P2-1 removes the need for it.
- **P3-4.** Each member can read the transcripts of every member and of every earlier session under `claude/`
  (plan, line 98). These hold the reviews and the lead's notes, which `adversarial-reviewer` must not read. A
  `Read` deny cannot express "another member's session". Record this as a limit next to K1.

## The weakest assumptions in the ADRs

1. **ADR 0044, line 77: "The guard catches honest slips and is not a security boundary. The review of the `auto`
   mode is the backstop."** This was fine when a slip cost a file. S2a1 adds a one-year bearer secret to every member
   process, and the threat model includes prompt injection. The backstop is a model that reads the same injected
   text. Nothing in the design is a boundary for reads, egress, `hc` or git config. Recommendation: name an OS
   boundary (a Bash sandbox: PID namespace, filesystem writes limited to the work root and `/tmp`, no
   `/run/user/$UID/herdr-core`, a list of allowed network hosts) as the boundary, and keep the guard as the layer that
   gives clear early refusals.
2. **ADR 0044, lines 79-100: the closed scope.** "A passing form outside the list is not a finding." That rule is
   right for slips and wrong for injection. P0-2, P1-3 and P2-3 use only in-list programs (`git`) or plain programs
   (`find`, `rsync`) with literal paths.
3. **`broad()`: harm is a folder that holds the project.** The owner's other repositories, other teams' work roots
   and the Claude config folders are not "broad", so the guard treats them as safe targets (P1-2).
4. **ADR 0053 draft, lines 627-629: "as it can read the login file today".** The draft accepts the token in `/proc`
   because the login file is readable anyway. Both are open, and one fix (P0-1) closes both. The claim also misses
   that the core passes its environment to `hc run` terminals that have no guard.
5. **Plan, line 369 and ADR 0053 draft, line 635: "A member that sets that name on purpose reaches the viewer."**
   Read it as "every core of the user, the owner's `default` included". Its timing is the problem: the private
   `HC_SESSION` (S2f) comes after the token (S2a1).
6. **Plan, line 93 and ADR 0053 draft, line 650: the guard needs the environment.** This one dependency blocks the
   scrub of the token, puts the owner's config path in every member, and makes the guard fail open. P2-1 removes it.
7. **ADR 0010, lines 118-130: git config is safe because file tools cannot write `.git/`.** git writes its own
   config (P0-2).

## Fix order

1. Landing A blockers: P0-1 steps 3 and 4 (deny rules and a guard `secret-read` rule, `Read` in the matcher),
   P0-2 step 1 (`git-config` rule), P1-1 (move the private `HC_SESSION` into A, add an `hc` rule), and P1-5 (an
   allow-list environment).
2. With A or right after it: P1-2 (destructive allow-list), P1-3, P1-4, P2-1 then P2-2, and P2-4.
3. Owner decision: the OS sandbox (assumption 1). It is the only item that turns these rules into a boundary.

Every attack above was checked against the guard's parser only. I ran none of them for real, and checked none
against Claude Code's auto-mode review. Items marked *inference* need a live probe by the owner.
