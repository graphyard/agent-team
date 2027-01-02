# agent-team configuration generator: design

> **Status:** Partly implemented (S1, S3).
> Built: everything in this page except the item below, including the
> parts of S3 that it holds: the [messages between members](35-member-messages.md),
> and the `task-templates/` folder of a library (section 7.1), the
> variable `{{team.task_templates_dir}}` (section 8), the `task-templates` of
> the session folder and the `task_templates` of the manifest (sections 9 and
> 9.4), the command `agent-team task check` (section 10.1)
> ([ADR 0037](90-decisions/0037-task-file-templates.md),
> [ADR 0050](90-decisions/0050-lead-files-and-task-design.md),
> [ADR 0051](90-decisions/0051-recorded-design-reasons.md)) and the command
> `agent-team task cleanup` (section 10.2,
> [ADR 0052](90-decisions/0052-task-cleanup-command.md)), and the judge folder of a
> member with its commands (sections 9.2 and 10,
> [ADR 0062](90-decisions/0062-a-login-for-the-judge.md)).
> Of the protocols between members (section 7.9,
> [ADR 0039](90-decisions/0039-protocols-between-members.md)), built: the
> protocol file, the include of a role, the merge of the files of a protocol,
> the limits with the variable `limit.<name>` (section 8), the check of the
> file names, the roles of members with their sources, `protocol_roles` in the
> effective configuration (section 9.4), the check of the team and the core
> protocols `brief-report`, `review-round`, `merge-verdict`, `task-design` and
> `red-run-exception`
> ([ADR 0040](90-decisions/0040-superpowers-skills-and-test-first.md),
> [ADR 0049](90-decisions/0049-merge-gate-in-core.md),
> [ADR 0050](90-decisions/0050-lead-files-and-task-design.md)).
> Not yet: the time measurements of section 11. The test times the session
> writing with the libraries already open. No test times a cold fetch of a
> library or a source.

Date: 2026-12-09. Approved.
Research: [herdr baseline](10-research/10-herdr-baseline.md).

## 1. Intent

agent-team runs a team of coding agents under an orchestrator. Each team
member is a **persona**: a fixed provider, model, tool set and base prompt.
Agents may talk only in fixed patterns, whatever their provider.

This document covers the first of three projects:

1. **Configuration generator** (this document). Turns persona and team
   definitions into the exact files and commands that start each agent and
   the team's herdr core.
2. **Orchestrator and message broker** (later). Starts the session, launches
   personas, and closes the second path between members through `hc`.
3. **Personas and workflows** (later, a step at a time).

Why a generator: each session must get a known, reviewable configuration.
Agents must not inherit the user's personal Claude setup or global herdr
setup. When an agent misbehaves, we must be able to see exactly what it got.

## 2. Decisions already made

| Decision | By |
|---|---|
| Build on herdr v2 (herdr-core, `hc`), not the v1 `herdr` TUI | User |
| One herdr core per team, with a private config and state folder | User (spike-verified) |
| Per-session generated provider config, not the user's shared config | User |
| Sources are YAML plus Markdown fragments, with includes and layering; prompt format in [ADR 0004](90-decisions/0004-inline-prompts.md), changes of tool lists in [ADR 0017](90-decisions/0017-additive-tool-lists.md) | User |
| herdr config and templates are generated outputs, not hand-written templates | User |
| Shared definitions live in a **core library** (in this repo) plus **extension libraries** (other repos), pinned by a lock file | User |
| Implementation language: Go | User |
| Approach A: build a session folder before launch (section 6) | User |
| Single machine first; formats and paths ready for multiple machines | User |
| First provider: Claude Code. Others later. | User |
| Library versions: minimum-version `requires:`, core checked against the lock file, Go-style `lock`/`update` (`update` checks the teams before it writes, [ADR 0006](90-decisions/0006-tool-source-follow-ups.md)), one schema-version rule, tags preferred (section 7.2) | User |

## 3. Goals, non-goals, anti-goals

Goals:

- Define personas and teams once, in a provider-neutral format, and reuse
  them across projects and sessions.
- Layer definitions: core library, then extension libraries, then the
  project, then the session. Each session can tailor prompts.
- Produce, for each session, a folder that holds everything needed to start
  the team, and a manifest that records where each piece came from.
- Make builds reproducible: the same lock file and inputs give the same output.
- Build fast enough that session start stays at about 1 to 2 seconds.

Non-goals (for this project):

- Starting agents, running the herdr core, making a Claude config, or
  routing messages. [Orchestrator and team runs](40-orchestrator.md) describes these.
- Enforcing communication rules at run time. The generator writes the hook
  and the deny rules that Claude Code enforces
  ([Messages between members](35-member-messages.md)), and the broker
  closes the path through `hc` ([roadmap](95-roadmap.md)).
- Providers other than Claude. The format must allow them; no second
  provider is built now.
- Running teams across several machines.

Anti-goals (failure even if it works):

- Any agent picks up the user's personal Claude settings, plugins, hooks,
  skills or MCP servers.
- A build changes anything outside the session folder and the library cache
  (for example the user's herdr config or Claude trust list).
- Merge rules that people cannot predict without reading the code.
- A persona format that names Claude-specific files or flags.

Agents may read `CLAUDE.md` files, the user's and the repository's (user
decision, 2026-12-09, [ADR 0001](90-decisions/0001-claude-isolation-for-team-members.md)).

## 4. Constraints (from research and spikes)

- herdr v2 does no access control. Any process running as the user can
  use any core. The generator gives no security by itself.
- A team core reads `config.toml` and templates from
  `$XDG_CONFIG_HOME/herdr-core/` when it is started with that variable.
  `HC_SESSION` gives it its own socket. State goes to `$XDG_STATE_HOME`.
  (Verified.)
- Terminals inherit `XDG_CONFIG_HOME`, `XDG_STATE_HOME` and `HC_SESSION`
  from the core. The persona launch wrapper must remove the two `XDG_*`
  variables, or tools such as `gh` and `git` read the wrong config. (Verified.)
- Claude Code reports its status to herdr itself (OSC 7501). Startup to
  ready is 0.5 to 0.8 s. Three personas in parallel take about 0.55 s. (Measured.)
- Claude asks to trust each new working folder, and records trust for exact
  paths only. The prompt blocks startup. (Verified.)
- Settings managed by your organization or synced from your account still
  apply when user settings are excluded. (A test persona started in auto
  permission mode.) The generator must set every behavior it depends on
  explicitly. (Observed.)
- Library fetch: about 0.5 s cold clone and 0.4 s fetch for each library.
  (Measured.)

## 5. Concepts

| Term | Meaning |
|---|---|
| Library | A git repo (or a folder in this repo) that holds personas, teams, fragments, protocols and capabilities. The **core** library ships in `agent-team/library/`. **Extension** libraries are other repos. |
| Project | A code repo where a team works. It holds `.agent-team/` with its own definitions and the lock file. |
| Persona | One kind of team member: provider, model, tools, capabilities, prompt, herdr settings. |
| Team | A named set of persona instances plus team-level settings (herdr core settings, broker connection). |
| Fragment | A Markdown file of prompt text, included in a prompt with `{{include "path"}}`. |
| Protocol | A Markdown file of one contract between the members of a team, with a section of prompt text for each role and the limits of the contract (section 7.9). |
| Capability | A provider-neutral name (for example `code-review`) that each provider maps to its own mechanism. For Claude this is one or more plugins. |
| Session | One run of a team. It has an ID and a generated folder. |

## 6. Approaches considered

| | Approach | Result |
|---|---|---|
| A | Build a session folder before launch. `agent-team build` writes the folder; the orchestrator later runs the same build and then starts the session. | **Chosen.** The output can be read, compared and tested, which is the reason for per-session config. |
| B | Build only in memory inside the orchestrator | Rejected. No record of what each agent got. |
| C | Thin pass-through of Claude's native formats | Rejected. Personas become Claude-specific. |

## 7. Inputs

A name that a file or a user writes finds a file or a folder only when the name
on the disk is the same, byte for byte. This also holds on a disk that ignores
case, as the default disk of macOS does, or that takes another Unicode form of a
name. So a library builds the same on each disk
([ADR 0043](90-decisions/0043-exact-file-names.md)).

- The rule covers each name below a root in a reference, an include and a plugin
  path, in the field `BUILDS ON`, a path in the field `DESIGN CHOICES` and a file
  argument of [`task check`](#101-agent-team-task-check), and the folders
  `personas`, `teams`, `protocols` and `task-templates`. A path is cleaned first, so a name
  that a `..` removes is not compared.
- The root is the root of a library, the folder of the project, or for
  `task check` the task folder, or a worktree for a path in `DESIGN CHOICES`. For an include or a plugin path `lib:path`, it
  is the root of the named library. For another include or plugin path in a
  file of a library, it is the root of that library. For another include of a
  session file, it is the folder of that file. There, the names of the path from
  that folder to the file are compared, also after a leading `../`.
- A root itself, the path of a `--session` file, the task folder argument of
  `task check`, a fixed file name such as `library.yaml` or `project.yaml`, and
  the `path`, `add`, `exclude` and `patches` paths of a
  [tool source](25-tool-sources.md) are found as the disk finds them.
- A name of another case is a missing file or folder, when the lookup can list
  its folder. The error is the error of a missing one, and it does not give the
  right name.
- The target of a symbolic link is not compared. The disk reads it.
- A folder of a path that the process can open but not list is an error that
  names the folder and the cause. A file that the disk does not find is still
  "not found". For a path in `DESIGN CHOICES`, such a folder counts as a missing one, so
  a file in it is "no file". When `worktrees/` itself does not list, `task check` looks
  up no path and prints its note.

Each YAML file has one document. A `---` line before it, a `...` line behind it, and comments and blank lines are
fine. A second document is an error that names the file, because its keys would be lost
([ADR 0058](90-decisions/0058-stricter-project-files.md)).

### 7.1 Library layout

```text
<library root>/
  library.yaml            # name, schema version, requires; core only: core_tools, sources
  personas/<name>.yaml
  teams/<name>.yaml
  fragments/**/*.md
  protocols/<name>.md     # contracts between members, a section for each role (section 7.9)
  capabilities/<name>.yaml
  task-templates/<name>.md  # task file templates (section 8, team workflow 5.1)
  plugins/<name>/...      # Claude plugin folders, referenced by capabilities
  patches/<source>/*.patch  # core only: the patches of the tool sources
```

`task-templates/` holds only files `<name>.md` at its top level. The folder is
not called `templates`, because the session folder already has the herdr
templates of the members (section 9.3). A name is a
lowercase letter, then lowercase letters, digits and `-`. A folder, a file with
another extension or a file with another name form in `task-templates/` is a build
error that names the file (`*TaskTemplateNameError`, which matches
`ErrTaskTemplateName`). A template is a Markdown file that the build copies without
change, so it holds no `{{...}}` variable. The fields of a template are the field
lines of its header
([team workflow, section 5.1](30-team-workflow.md#51-the-task-file-templates)).

The core library holds no plugin folder. Its tools come from the
[tool sources](25-tool-sources.md) that its `library.yaml` declares.

The library name is how other files refer to it: `core:personas/reviewer`.

### 7.2 Project files

```text
<project>/.agent-team/
  project.yaml            # libraries to use, default team
  agent-team.lock         # generated: exact commit for each library, exact version of each tool source
  personas/ teams/ fragments/ protocols/ capabilities/ task-templates/ plugins/   # project layer, same layout as a library
  .gitignore              # generated: ignores sessions/ and state/
  sessions/               # generated output (git-ignored)
  state/<team name>/      # state that outlives a session, and the Claude configs of the sessions (git-ignored)
```

The work root of a team (`{{team.work_dir}}`) is not in the project. It is
in the user data folder, so no repo needs to ignore it.

The build does not create or write `state/`. A core tool writes there when
it runs (section 7.7), a generated hook writes its refusal log there
([the guard and the member boundary](#the-guard-and-the-member-boundary)), and
`agent-team start` writes the Claude config of each session there. Section 9 says why
`sessions/` and `state/` are two folders.

#### The first project file

`agent-team init` takes no argument and works in the current folder, which must be the root of a git
repository. It writes `project.yaml` with a comment and the line `schema: 2`, below which a user adds keys,
and then does what `lock` does. It asks git with no `GIT_DIR` of the caller, which can make git take a
subfolder for the root.

- It never writes over `project.yaml` or `agent-team.lock`. `lock` adds its lines to `.gitignore`.
- `project.yaml` appears in one step with all its text: `init` writes a temporary file in `.agent-team/` and
  links it to the name. So two runs at one time use the same file, and a run that ends early leaves at most a
  temporary file. In a file system with no links, `init` writes the file itself. Such a file can stay empty,
  and the error for an empty file says what to write.
- When `lock` fails, `init` says `correct the error, then run agent-team init again`.
- A second run goes on where the first one stopped. With both files there, it changes nothing: only `lock`
  accepts a new built-in library.
- It refuses, and writes nothing, in a subfolder of a repository, outside a repository, and below another
  project with no `project.yaml` of its own. It also refuses when `.agent-team`, `project.yaml` or
  `agent-team.lock` is a link, or is not a folder or a file as it must be. This look gives no protection
  against a change at the same time.

The reasons are in [ADR 0054](90-decisions/0054-help-and-first-steps.md).

#### The ignored folders

`init`, `lock`, `update` and `build` write `.agent-team/.gitignore`, so that git
ignores `sessions/` and `state/`
([ADR 0011](90-decisions/0011-generated-gitignore.md)). `validate`,
`explain`, `fetch` and `version` do not write it. A new file holds these
lines:

```gitignore
# Written by agent-team.
/sessions/
/state/
```

- If the file exists, the command keeps its bytes and its mode bits. It
  appends the comment line, then only the entries that are missing. If the
  file does not end with a newline, the command adds one first. It does not
  look for an earlier comment line, so each append adds one.
- If the command replaces an existing file, it keeps only the mode bits. The
  file owner, the group, the ACLs and the extended attributes of the old file
  can be lost.
- An entry is present when a line, with its line ending and its trailing
  spaces removed, is `sessions/` or `/sessions/` (the same for `state/`). The
  command reads a line as git does:
  - A line ends at a line feed. One carriage return before the line feed, or
    at the end of the file, is part of the line ending. A second carriage
    return is part of the line.
  - A UTF-8 byte order mark at the start of the file is not part of the first
    line.
  - Leading spaces are part of the line, so a line with spaces before
    `sessions/` does not count.
- A test compares this rule with `git check-ignore` for many variants of each
  entry.
- A later line that negates an entry, for example `!sessions/`, does not make
  the entry missing. The command counts the entry as present and adds
  nothing, and git does not ignore the folder. The owner accepted this on
  2026-12-12.
- If both entries are present, the command does not write the file. The
  file can then be read-only.
- If an entry is missing and the process cannot open the file for writing,
  the command fails with an error that names the file. It does not replace
  the file.
- A process that runs as root can open a read-only file for writing. So the
  command replaces the file and does not refuse it.
- If the path is not a regular file, for example a symbolic link or a folder,
  or if the write fails, the command fails with an error that names the file.
- The command writes this file after the checks that run before its first
  write. For `build`, these checks include the session ID and the team, and for
  `lock`, `update` and `init` each team and the task file templates. The
  command writes this file before the lock file and `sessions/`. So if this
  write fails, both stay as they were. A check that fails after this write can
  leave `.gitignore` and `sessions/`.

`project.yaml`. A file with no settings is an error that says which line to write:

```yaml
schema: 2
libraries:
  - name: security
    git: git@github.com:graphyard/personas-security.git
    ref: v1.2.0                # tag, branch or commit; resolved into the lock file
default_team: core:teams/default
sources:                       # optional pins of tool sources (schema 2)
  codegraph: { ref: v1.6.7 }   # tag or full commit, never a branch
rebuilt_files: ["bin/"]        # optional: ignored files that a rebuild makes again
pass_env: [SSH_AUTH_SOCK]      # names of variables that each member gets too
```

**The repository of a library.** `git:` is a git URL or a path. A relative path, such as `../mylib`, `./libs/x` or `mylib`,
counts from the project folder, which holds `.agent-team/`, as `git` reads it there. When the project folder is a link, it
counts from the folder behind the link. In the path too, a `..` behind a link is the parent of the folder that the link names,
and a `..` behind a folder that is not there is an error. So a library means one repository in each folder where a command
runs. As in git, a name is a path when it has no `:`, or a `/` before the first `:`. So `host:lib` is a repository on a host, and
`./host:lib` is a folder. A name with `~` is not expanded: write the whole path. `git clone` does not expand it either, and
the home folder is another one for each user of the shared file. The lock file and the manifest keep the
value as it is in `project.yaml`, because the absolute path is another one on each computer. An error names both:
`mine: ../mylib (/home/me/mylib): ref v9 not found in /home/me/mylib`
([ADR 0058](90-decisions/0058-stricter-project-files.md)).

**The variables of the members.** `agent-team start` passes only these variables of the caller to the members, with the
values of the caller. A name that the caller does not have is left out. The reasons for a list are in
[ADR 0053](90-decisions/0053-start-and-stop.md).

| Variable | Why a member needs it |
|---|---|
| `PATH` | The programs of the user |
| `HOME`, `USER`, `LOGNAME`, `SHELL` | git, ssh, compilers and the shell of Claude Code look there for the user and the folders |
| `LANG`, `LANGUAGE`, `LC_*`, `TZ` | The language, the characters and the time in the output of programs |
| `TERM`, `COLORTERM` | The colors of the screen. A member has the values of its own terminal, which herdr sets, unless `pass_env` names them. |
| `TMPDIR` | The folder for temporary files, which the guard trusts too |
| `XDG_RUNTIME_DIR` | The socket of the core is there |
| `XDG_DATA_HOME`, `XDG_CACHE_HOME` | `agent-team` in a member finds the work folder and the caches with them |
| The names of `pass_env` | The project asks for them |

`start` itself sets `HC_SESSION`, `XDG_CONFIG_HOME` and `XDG_STATE_HOME` to the core and the session,
`CLAUDE_CONFIG_DIR` to the Claude config of the session, `AGENT_TEAM_USER_CLAUDE_DIR` to the Claude config folder of the
user, for the guard, `CLAUDE_CODE_OAUTH_TOKEN`, the login of the members, and `AGENT_TEAM_PROGRAM` to its own path, for
[the judge](#the-judge-of-the-loop-guard). The launch script of a member with the judge sets `AGENT_TEAM_CLAUDE_TRIED`.

The terminal of a member can have more variables than `start` gave to `hc server start`, such as those of the service
manager of the user. So `start` also puts the variables of the members into one variable, `AGENT_TEAM_MEMBER_ENV`, and
the [launch script](#92-launch) starts Claude Code with these, with its own, and with no others. For a member with the
judge, it puts one folder before the `PATH`. It keeps five
variables of the terminal: `TERM`, `COLORTERM`, `TERM_PROGRAM`, `TERM_PROGRAM_VERSION` and `OSC7577_TOKEN`. herdr sets
them, and the screen and the status of a member can need them.

`pass_env` is a list of different names of variables, for all members. It has no pattern such as `AWS_*`, because a
person must see each name, and no value, because the file is in git. A command that reads `project.yaml` refuses a name
that agent-team sets for each member (`XDG_CONFIG_HOME`, `XDG_STATE_HOME`, `GIT_CONFIG_*`,
`AGENT_TEAM_USER_CLAUDE_DIR`, `AGENT_TEAM_MEMBER_ENV`, `AGENT_TEAM_PROGRAM`, `AGENT_TEAM_CLAUDE_TRIED` and
`DISABLE_AUTOUPDATER`), and one that
is a login or a setting of the Claude session or
the core of the caller (`HC_*`, `CLAUDE*`, `ANTHROPIC_*` and `AI_AGENT`). The build writes the names into the manifest,
and `start` reads them there.

`start` prints the names of the variables that it passed, the names of `pass_env` that are not set, the names that a
member often needs and did not get, such as `GH_TOKEN` and `HTTPS_PROXY`, and the number of the others. It prints no
value.

A pin keeps a tool source of the core library at one version. A pin of a
name that the core does not declare, a branch pin and a pin below the
`min` of the source fail `lock`. The format is in
[tool sources](25-tool-sources.md#63-pins-in-the-project).

`rebuilt_files` is a list of patterns in the syntax of `.gitignore`. They name the
files that git ignores and that a rebuild makes again, so that nobody needs a
copy of them. The schema refuses an empty pattern, a line end, and a leading `#`,
which git reads as a comment. The schema version stays 2: an older `agent-team`
refuses the unknown key. git reads the patterns, and the list counts for each
worktree of a task. A pattern takes only files that git ignores: a new file that
it also matches stops `agent-team task cleanup`
([section 10.2](#102-agent-team-task-cleanup), R20). A list that names each file is
a refusal too (R34).

**The core library** is always available and is not listed. It is embedded
in the `agent-team` binary (`go:embed`) and written to the cache under
`core/<agent-team version>-<content hash>-<format>/` on first use, so its plugin
folders can be copied like any other library's. An embedded file has no
mode, so the cache gives a file that starts with `#!` the mode `0755`, and
each other file `0644`. `<format>` (now `f2`) names this rule, so that a
cache folder that an older rule wrote is not used. The lock file and manifest
record core as `{name: core, version, content_hash}` instead of a git
commit. *(Builder-check call.)*

**Library names and dependencies.** The `name` in `project.yaml` must equal
the `name` in the library's `library.yaml`. Two libraries with the same
name are an error. The names `core`, `project` and `source` are reserved:
`project` names the project files, and `source` names the
`source:<name>` plugins (section 7.6). A library declares the libraries it refers to in
`library.yaml`. There is no transitive resolution in the first version:
if a required library is not listed in `project.yaml`, the build fails
and names the missing library. *(Builder-check call.)*

**Library versions.** *(User decision.)*

1. **Minimum versions in `requires:`.** Each entry names a library and an
   optional minimum version:

   ```yaml
   # library.yaml
   name: security
   schema: 1
   version: 1.2.0
   requires:
     core: ">=0.4"
     foo: ">=1.2"
   ```

   A library's version is its `version` field. The core library's version
   is the `agent-team` version. `lock`, `validate` and `build` check each
   requirement and fail with a message naming the library, the version
   required and the version locked. The tool never chooses versions: the
   project picks every ref, and the check only says when they don't fit.

2. **Core checked against the lock file.** If the core library embedded
   in the binary has a different content hash from the one in
   `agent-team.lock`, `build` fails with, for example, `the built-in library
   changed: the lock file has 0.3.0 (bd4dfffd), this agent-team has 0.4.0
   (4c06fd0a). Run agent-team lock to accept it`. The 8 characters are the
   start of the content hash: two builds of one version can have another core.
   A binary upgrade is a deliberate step, like moving any other library.

   A lock file that is empty or has only comments is an error of each command that reads it: `<file> has no settings:
   remove it, then run agent-team lock`. No command writes over it, because the versions of the libraries can still be in
   git.

3. **Locking like Go modules.** `lock` resolves only entries that are new
   or changed in `project.yaml` (a different `ref` or `git`) and the core
   library; locked entries that did not change keep their commit. To move
   locked libraries, run `agent-team update [<name>...]`: it re-resolves the
   named libraries (all of them if none are named).

   `lock`, `update` and `init` check with the new lock every team the
   project can build, the `default_team`, and the task file templates in
   effect (section 8). `validate` and `build` check only one team, but `build`
   checks more of it, for example that no two of its plugins have one name.
   `lock`, `update` and `init` print each failure,
   then `agent-team: lock file not changed`, and exit with 1. The lock file and
   `.gitignore` stay as they were. So a broken library or team shows at once
   ([ADR 0006](90-decisions/0006-tool-source-follow-ups.md),
   [ADR 0058](90-decisions/0058-stricter-project-files.md)).

   Tool sources are locked in the same way. The lock file has a `sources` list
   with the exact version of each source of the core library. `lock`
   resolves a source only when it is new, its pin changed, or its
   declaration in the core changed (its `recipe` differs). Such a source
   goes to its pin, or else to its `tested` version, never to the newest.
   `update` moves each source that is not pinned to the newest version of
   its track, and never moves a source back. `lock` and `update` prepare
   each source that they resolve. If a step fails (resolve, fetch, prepare,
   or the check of the teams and the templates), the lock file does not change.
   When a changed declaration or a removed pin takes an unpinned source to a
   version that is not newer than the locked one, `lock` and `update` print
   a line for it.
   The rules are in
   [tool sources](25-tool-sources.md#7-commands).

4. **Schema versions.** Each format (`library.yaml`, persona, team,
   capability, session file, lock file) has one schema version, carried
   in `library.yaml` for library files and in `project.yaml` and the lock
   file for project files. A binary reads its own schema version and older
   ones. A newer one fails with `<file> uses schema N; this agent-team
   reads up to M; upgrade agent-team`. No migrations in the first version.

5. **Tags preferred, branches allowed.** A branch ref is locked to a commit
   like any other ref. `lock` and `update` print a warning for each branch
   ref, because `update` will move it. They also print a note for each tool
   source with `track: branch` that is not pinned
   ([tool sources](25-tool-sources.md#7-commands)).

Version ranges resolved by the tool, and transitive dependencies, are out
of scope for the first version.

### 7.3 Persona

```yaml
# security library: personas/reviewer.yaml
extends: core:personas/reviewer
provider: claude                # required after merging
model: { name: opus, effort: high, fallback: sonnet }  # name and effort required after merging
permission_mode: manual         # required after merging; core:personas/claude sets auto, so this line changes it
tools:                          # each list, or {add, remove} (section 8)
  allow: [Read, Grep, Glob]
  deny: [Bash, Agent]           # Agent = Claude's own subagents
capabilities: [code-review, herdr-messaging]
core_tools: { codegraph: false }  # turn off a core tool (section 7.7)
prompt: |                       # one text; an include expands in place
  {{include "fragments/security-focus.md"}}

  Work only in {{repo.path}}.
workdir: "{{repo.path}}"
add_dirs: []
budget_usd: 5                   # optional
env: { }                        # extra variables for the agent process (names: section 7.6)
guard: {git: worktree, status: false}  # what the guard lets the member do (section 9.1)
herdr:                          # per-terminal settings only (section 9)
  ready: status
  outlive_parent: false
  labels: { tier: review }
```

Tool rules use the names and the rule syntax of the provider of the
persona. A persona chain sets `provider` in one layer, and the tool lists
belong in that layer or above it: the core keeps them in `claude`
([ADR 0008](90-decisions/0008-provider-neutral-base-persona.md)). For Claude
a tool rule is:

- A known tool name (`Read`, `Bash`, `Agent`, ...). The known list is fixed
  in the binary. An unknown name is a build error.
- A name with an argument pattern, in Claude's rule syntax: `Bash(git:*)`,
  `Read(./src/**)`. Only the name part is checked.
- An MCP tool: `mcp__<server>__<tool>`. Accepted only when `<server>` is
  the team broker or a server a capability declares.

A second provider adds its own provider layer with its own tool names, and
its own list of known names. A rule that the provider does not know is a
build error, never silently dropped.

A prompt takes one side of a contract between members with an include of a
role section of a protocol (section 7.9).

The core library has the personas `base`, `claude`, `lead`, `developer`,
`reviewer`, `adversarial-reviewer` and `architect`. The default team has a
member for `lead`, `developer`, `reviewer` and `adversarial-reviewer`
([ADR 0049](90-decisions/0049-merge-gate-in-core.md)), and none for `architect`
([ADR 0065](90-decisions/0065-an-architect-writes-the-design.md)).
Each core persona writes its prompt text in its own file. `base` is
provider-neutral: it includes the operating rules
(`fragments/operating-rules.md`), the work folder text
(`fragments/work-folder.md`), the git workflow
(`fragments/git-workflow.md`) and the code search text
(`fragments/codegraph.md`), in this order. It sets
`add_dirs: ["{{team.work_dir}}"]` and no provider, model, permission mode
or tools. An `add_dirs` list replaces the list below, so a persona that sets
its own `add_dirs` must keep `{{team.work_dir}}` in it. `claude` extends
`base` and adds the Claude settings, the tool lists and the text that is true
for Claude Code only
([ADR 0008](90-decisions/0008-provider-neutral-base-persona.md),
[ADR 0034](90-decisions/0034-claude-code-rules-in-the-claude-persona.md)).
It sets the permission mode `auto`
([ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md)): a team
that wants another mode sets `permission_mode` in a patch of `claude`.
`lead`, `developer`, `reviewer`, `adversarial-reviewer` and `architect` extend
`claude`.
`developer` also includes the coding workflow (`fragments/claude-coding.md`)
([ADR 0007](90-decisions/0007-core-developer-persona.md)). `developer`,
`reviewer`, `adversarial-reviewer` and `architect` include the design quality
standard (`fragments/design-quality.md`), and `reviewer`, `adversarial-reviewer`
and `architect` include the review rubric (`fragments/review-rubric.md`), each as
the one home of its text
([ADR 0018](90-decisions/0018-review-rules-in-core.md)).
The coding workflow and the rubric both include the red run rule
(`fragments/red-run.md`). The standard includes the rule for the reason of a
design choice (`fragments/recorded-reasons.md`,
[ADR 0051](90-decisions/0051-recorded-design-reasons.md)). The definition of done and `adversarial-reviewer`
include the rule of a mutant (`fragments/mutants.md`). `reviewer`,
`adversarial-reviewer` and `architect` include the rule that they change no file
of a worktree and remove nothing of the task in a probe
(`fragments/no-worktree-change.md`), and `architect` includes the rule that it
writes its own findings first (`fragments/own-findings-first.md`) for its fit
check. `reviewer` and `adversarial-reviewer` take that rule and the questions for
the review of a plan (`fragments/plan-questions.md`) through their protocols.
`lead` and `developer` name the capability
`superpowers` (section 7.6), and include the skill rule
(`fragments/skills.md`): a skill changes no rule of the prompt or of the
repository.
`claude` holds the tool rules that each of them gets. They add to its lists
and remove from them with the map form of section 8, so each rule of
`claude` is written one time. The rules of each core persona, and the
reasons for them, are in the
[team workflow](30-team-workflow.md#7-personas)
([ADR 0010](90-decisions/0010-team-workflow.md)).
A persona of another library that extends `core:personas/base` gets no
provider, model, permission mode or tool lists from it. Extend
`core:personas/claude` instead, or set these keys in the persona.

### 7.4 Team

```yaml
# core library: teams/default.yaml
name: default
members:                        # a map keyed by instance name: [a-z][a-z0-9_-]{0,31}
  lead:
    persona: core:personas/lead
  reviewer:
    persona: security:personas/reviewer
    with: { model: { name: sonnet } }   # member-specific changes to the persona
messages:                       # optional; null or absent: no member sends a message
  hub: lead                     # a member name; it sends to all, the others send only to it
herdr:                          # team core settings -> config.toml
  shell: ["/bin/bash"]
  draft_wait: 0
  wait_timeout: 600
broker: null                    # defined by the orchestrator project (below)
machine: local                  # every member runs here in the first version
```

Each role that the prompt of a member includes must be met in the team
(section 7.9).

`members` is a map keyed by instance name, not a list, so it merges like
any other map. A higher layer can change one member, add one, or remove
one with `reviewer: null`. *(Builder-check call.)*

An instance name cannot end in `-fix-` and digits, for example
`developer-fix-1`. The first brief of a member is `brief-<member>.md`, and
a later round is `brief-<member>-fix-<n>.md`
([team workflow](30-team-workflow.md#5-the-work-folder)), so
`brief-developer-fix-1.md` would name two files. `validate` and `build`
return a `*MemberNameError` that matches `ErrMemberName` for the first such
name of the merged team, by name order, after the layers and the `null`
removals apply. The message is `member developer-fix-1: the name ends in
"-fix-" and digits, so brief-developer-fix-1.md is also a round file of the
form brief-<member>-fix-<n>.md`
([ADR 0036](90-decisions/0036-round-files-and-start-of-a-task.md)).

`messages` sets who can send a message to whom. Its rules, its merge and
its errors are in
[Messages between members](35-member-messages.md#6-the-team-setting).

**Broker.** Until the orchestrator project defines it, `broker` is `null`
and every member's `claude/mcp.json` is `{"mcpServers": {}}`, still loaded
with `--strict-mcp-config`, so agents get no MCP servers at all. The
orchestrator project will define the `broker` schema (an HTTP URL with a
token for each member, or a stdio command) and the generator output for it.
The broker is a team setting, not a capability. A capability such as
`herdr-messaging` may only add skills or instructions on how to use it.
*(Builder-check call.)*

### 7.5 Session overrides

`agent-team build --session-file <file>` takes a YAML file with the same
shape as a team, applied last. It may be partial: only the keys it sets
change. It can change, add or remove members. The merged result must be a
valid team. It is how a session tailors prompts, for example:

```yaml
members:
  reviewer:
    with:
      prompt: |
        {{include "./notes/focus-auth.md"}}
```

### 7.6 Capability

```yaml
# core library: capabilities/code-review.yaml
description: Review code changes and report findings.
claude:
  plugins: [plugins/code-review]   # folders in this library
```

```yaml
# core library: capabilities/codegraph.yaml
description: Code search over a codegraph index of the repository.
mcp_servers:
  codegraph:
    command: "{{source.codegraph}}/bin/codegraph"
    args: [serve, --mcp, --no-telemetry]
    always_load: true
env:
  CODEGRAPH_NO_UPDATE_CHECK: "1"
  CODEGRAPH_TELEMETRY: "0"
tools:
  allow: [mcp__codegraph__codegraph_explore]
```

```yaml
# core library: capabilities/tokeneconomizer.yaml
description: Repository facts from the environment, and a loop guard.
claude:
  plugins: [source:tokeneconomizer]
env:
  TOKENECONOMIZER_HOME: "{{team.state_dir}}/tokeneconomizer"
  TE_MICROSKILLS: envfacts
  TE_TOOLPRUNE: "off"
  PYTHONDONTWRITEBYTECODE: "1"
```

```yaml
# core library: capabilities/superpowers.yaml
description: Skills for test-driven development, systematic debugging and verification before completion.
claude:
  plugins: [source:superpowers]
tools:
  allow:
    - "Skill(superpowers:test-driven-development)"
    - "Skill(superpowers:systematic-debugging)"
    - "Skill(superpowers:verification-before-completion)"
```

A capability can give plugin folders, MCP servers, environment variables and
tool rules:

- `claude.plugins` lists plugin folders in the library of the capability.
  `source:<name>` names the prepared copy of a git source of the library of
  the capability. An unknown name fails the build with
  `unknown source <name>`, the names that the library declares and the
  capability file. A release source
  is not a plugin: `source:<name>` of a release source fails the build with
  `<capability file>: source <name> is a release; use {{source.<name>}}`.
  The build copies the prepared copy
  to `machines/<machine>/plugins/source/<name>/`
  ([tool sources](25-tool-sources.md#62-capabilities-refer-to-sources)).
- `mcp_servers` maps a server name to `{command, args, env, always_load}`.
  `command` is required. The servers go into `claude/mcp.json` (section
  9.1). `always_load: true` is written as `"alwaysLoad": true`, so that
  Claude Code loads the tools of the server at the start and does not defer
  them behind its tool search.
- `env` adds variables to the launch script.
- `tools.allow` and `tools.deny` add tool rules to the lists of the persona
  (section 8).

`{{...}}` variables (section 8) are filled in, in `env` and in the
`command`, `args` and `env` of each MCP server. Each `env` key must be a
shell variable name (a letter or `_`, then letters, digits or `_`). The
same rule applies to the persona `env`. A file that breaks it fails the
build with its file name.

Two capabilities of one member that define the same server name with
different settings fail the build. The error names both capabilities. The
same definition twice is not an error. Two capabilities that set the same
`env` variable to different values also fail the build.

A persona's `env` wins over a capability's, but not over a core tool's
(section 7.7): a persona value for a variable of a core tool is replaced by
the value of the core tool. Neither can set the variables that section 9.1
fixes (`DISABLE_AUTOUPDATER`, `CLAUDE_CODE_DISABLE_AUTO_MEMORY`,
`GIT_CONFIG_COUNT`,
`GIT_CONFIG_KEY_0`, `GIT_CONFIG_VALUE_0`, `GIT_CONFIG_PARAMETERS`). A capability `env` that sets
one of them fails the build. A persona `env` value for one of them is
replaced by the fixed value. The build also refuses `HC_*`, `AGENT_TEAM_*`,
`CLAUDE_CONFIG_DIR` and `CLAUDE_CODE_OAUTH_TOKEN` in the `env` of a capability
and of a persona. agent-team keeps these names for itself, also those that it
does not set today: a value there could change what the launch, the guard or the
judge of the member does ([ADR 0053](90-decisions/0053-start-and-stop.md),
[ADR 0062](90-decisions/0062-a-login-for-the-judge.md)).

A persona that names a capability with no mapping for its provider fails
the build, unless the capability gives `mcp_servers`, `env` or `tools`.
`mcp_servers` and `env` do not depend on the provider. The `tools` rules use
the names of the provider, like the tool lists of a persona (section 7.3).
Claude is the only provider, so they are Claude rules. A later provider
gives its tool rules in its own mapping of the capability
([ADR 0008](90-decisions/0008-provider-neutral-base-persona.md)).

The decision is [ADR 0002](90-decisions/0002-core-tools.md).

The core capability `superpowers` gives three skills of
[superpowers](25-tool-sources.md#61-sources-in-the-core-library) and no
hook. The core personas `lead` and `developer` name it, and no other core
persona does. It is not a core tool (section 7.7). The developer works test
first with `test-driven-development`. The lead uses
`verification-before-completion` and `systematic-debugging` at its gates.

A `capabilities` list replaces the list below it (section 8). So a patch of
`lead` or `developer`, a persona that extends one of them, the `with` of a
team member or a session file that sets `capabilities` removes `superpowers`
from the member, and the build passes with no warning. To keep the skills,
such a list names `superpowers` too. The prompt of each of the two personas
says how to go on without the skills.

The same rule also works from below. The list of `lead` and `developer`
replaces a list of `base` or `claude`, so a capability that a patch of one of
these gives to each member does not reach the two. A patch of `lead` and a
patch of `developer` then name it, with `superpowers`.

A project can turn on the superpowers plugin of a marketplace in its own
`.claude/settings.json`, which each member reads. A member with no copy of
agent-team then gets that plugin with its `SessionStart` hook: so does each
reviewer. A member with the copy, `lead` or `developer`, does not. agent-team
leaves this to the project and turns nothing off. Two probe runs with Claude
Code 2.1.353 show it: with the copy (`real-f6`), no marketplace plugin and no
hook; without it (`real-f6-control`), the plugin with 15 skills and its hook
([plan, section 4.8](80-development/plans/2026-12-19-tdd-skill-plan.md#48-facts-about-claude-code-that-no-member-may-check)).

### 7.7 Core tools

Each member gets the core tools: capabilities of the core library that the
core `library.yaml` lists in `core_tools`.

```yaml
# core library: library.yaml
name: core
schema: 2
core_tools: [plain-english, tokeneconomizer, codegraph]
sources: { ... }   # see the tool sources design, section 6.1
```

| Capability | What it is | Source (`tested` version) |
|---|---|---|
| `plain-english` | Plugin with the `plain-english` and `simple-english` skills | git source `github.com/b1rdmania/claude-plain-english-skill`, tag `v0.6.1`, MIT |
| `tokeneconomizer` | Plugin of hooks: repository facts, a loop guard | git source `github.com/microsoft/TokenEconomizer`, branch, commit `747b8016538c13da7ba9d455b89e5e6595bf5294`, MIT |
| `codegraph` | MCP server `codegraph serve --mcp --no-telemetry` | release source `github.com/colbymchenry/codegraph`, `v1.6.7`, MIT |

The [tool sources](25-tool-sources.md) design gives the format of the
sources, how `lock` and `update` choose their versions, and how the cache
prepares them.

- Only a library named `core` can list `core_tools`. Each name is a
  capability of the core library.
- The core tools are always on. The generator adds them to each member,
  after the capabilities of the persona, in the order of `core_tools`, as
  `core:<name>`. A layer that sets its own `capabilities` list does not
  remove them. The `base` persona does not list them.
- A core tool is known by its file, `capabilities/<name>.yaml` of the core
  library, not by how a list names it. A persona that names a core tool in
  its own list, as `codegraph` (when no project or extension library has a
  capability of that name) or as `core:codegraph`, gets it once, at that
  place, as `core:codegraph`, with the env precedence of a core tool.
- A persona layer turns one off by name with a map, which merges like other
  maps (section 8): `core_tools: {codegraph: false}`. A later layer can set
  it to `true` again, or remove the key with `null`. The opt-out also
  removes a core tool that the `capabilities` list names: `core_tools` is
  the only way to drop a core tool, and a persona cannot load a core tool
  without its env precedence. A name in `core_tools` that the core library
  does not list fails the build with `unknown core tool <name>`.
- The `env` of a core tool wins over the persona `env` (section 7.6). So a
  persona cannot turn TokenEconomizer tool pruning back on.
- TokenEconomizer keeps its state for each team, across sessions, in
  `{{team.state_dir}}/tokeneconomizer`, that is
  `<repo.path>/.agent-team/state/<team name>/tokeneconomizer`. It learns
  facts from the environment (`TE_MICROSKILLS: envfacts`, no model call).
  Its loop guard is on, as upstream sets it. The judge of the loop guard
  asks a small model, and
  [a service of the member](#the-judge-of-the-loop-guard) makes this call,
  because a hook has no login. Tool pruning is off
  (`TE_TOOLPRUNE: "off"`), because it writes deny rules into the
  repository's `.claude/settings.local.json`, which the user's own sessions
  also read. `PYTHONDONTWRITEBYTECODE: "1"` keeps Python from writing
  `__pycache__` into the plugin copy. It needs `python3`.
- plain-english gives skills only. No output style is set.
- codegraph needs a `.codegraph/` index in the repository. The build does
  not check it (section 4). The MCP server of each member runs the codegraph
  of the locked release from the cache, `{{source.codegraph}}/bin/codegraph`.
  `always_load` keeps its tools from being deferred. A command that a member
  runs itself, such as `codegraph sync` (also in the index copy steps of the
  lead), runs the `codegraph` on the `PATH`, which can be another version
  ([ADR 0032](90-decisions/0032-codegraph-commands-of-members.md)). The `env`
  of the core tool applies to the server and to these commands:
  `CODEGRAPH_NO_UPDATE_CHECK: "1"` stops the update check and the advice to
  run `codegraph upgrade`, and `CODEGRAPH_TELEMETRY: "0"` turns off the usage
  data, also when the saved choice of the user is on. It does not change the
  saved choice. The build fails for a member that has this core tool and a
  capability that sets `CODEGRAPH_TELEMETRY` to another value (the rule of
  section 7.6 for two capabilities). codegraph keeps the repository's
  `.codegraph/` index in sync and writes shared state in `~/.codegraph/`;
  this is accepted. A user's own codegraph uses the same index and state
  (tool sources design, section 10).
- The TokenEconomizer plugin is the upstream `plugin/` folder with symbolic
  links followed, and the root `LICENSE` added. Its slash commands
  `toolprune` and `untool` are left out, because upstream `te toolprune
  apply` writes the repository's `.claude/settings.local.json` whatever
  `TE_TOOLPRUNE` says. The patch
  `patches/tokeneconomizer/toolprune-off.patch` changes `cli.py` so that `te
  toolprune apply` and `te toolprune restore` exit non-zero and write
  nothing when tool pruning is off; an agent can run `te` from Bash.
  plain-english leaves out the `.github/` folder of its repository. Windows
  launchers are out of scope. The README of agent-team names the sources,
  their licences and the patch. The binary holds no third-party code.
- The prepared copy of a git source gives each file the mode of git
  (`0755` or `0644`), and the session copy keeps that mode.
- `make sources-check` checks the real sources (section 12). It runs the
  SessionStart hook of TokenEconomizer with the env of a member, and checks
  that the hook writes its state files into `TOKENECONOMIZER_HOME` and
  nothing into the plugin folder or `HOME`. It also runs the hooks of a stuck
  turn in a member with a fake `claude`, and checks that the judge answers. A
  hook that cannot import its
  package also prints `{}` and exits 0, so only the state files show that
  it works. It runs `te toolprune apply` and `te toolprune restore` with
  the member env, and checks that they refuse and that the repository's
  settings file does not change. It checks the modes of the scripts, that
  no slash command runs `te toolprune apply`, and `codegraph --version`.
  It also checks the content of the `superpowers` copy
  ([tool sources, section 12](25-tool-sources.md#12-testing)).
- `.gitattributes` sets `-text` on `library/patches/**`, so that git
  converts no line ending in a patch file.
- `.gitignore` lists `__pycache__/`, `*.pyc` and `.DS_Store`, and a test
  checks that the embedded core holds none of them, so that one version of
  agent-team has one core hash.

### 7.8 General core

The core library serves any project. A project that uses agent-team gets
each persona, fragment, protocol, capability, template and team of the core, whatever its
language, its tools and the layout of its repository. So the files of the
core are general ([ADR 0019](90-decisions/0019-general-core.md)). The rule
also covers the text that agent-team writes for a member in its Go code: the
section Hand-offs of each prompt
([messages between members](35-member-messages.md#8-prompts)) and the reasons
of the send-message hook.

A core persona, fragment, protocol, capability, template or team may name a project
concept in two ways only:

- **As an example.** The text says what the concept is for, and marks the
  name as one case: "design records (for example ADRs)".
- **Through a variable that the project sets.** The text holds
  `{{repo.path}}` or `{{team.work_dir}}` (section 8), not a path.

It may not name the paths, tools, commands or conventions of one project. For
example: the path of a docs page, a folder of the code, a make target, a
linter, a coverage file, the ID of a trial rule, or the name of a
repository.

The text of one project stays in the project. It goes in its project layer
(`.agent-team/`, section 7.2) as a patch of a core persona, a project
fragment or a project persona, or needs nothing new when the rules of the
repository (for example `CLAUDE.md`) already state it. A rule that has a
general part and a project part is split. The general part is core text, and
the project part stays in the project
([backports](80-development/50-process-feedback.md#82-backports)).

Only the agent-team repository changes the core library. So the checks of
this rule are rules of that repository, and the core ships none of them
([ADR 0020](90-decisions/0020-replies-and-general-core.md)). Three checks
keep the core general:

- Its project layer gives the author of a change a "General core" check
  ([`general-core-check.md`](../.agent-team/fragments/general-core-check.md)):
  the developer and both reviewers get it.
- Its project layer ranks a project-specific statement in the core as a
  design quality violation: P1 when the change adds it, P2 when it was there
  before
  ([`general-core-rank.md`](../.agent-team/fragments/general-core-rank.md)).
  Both reviewers get it.
- The test `TestCoreLibraryIsGeneral` of `internal/resolve` reads each file
  that the core library ships (YAML, Markdown and the patch of
  TokenEconomizer) and fails when one holds a term of its deny list: the
  paths, tools and conventions of this repository, also the conventions that
  a core rule may give only as an example ("the ADRs"), and the trial
  mechanism of this repository: the words "trial" and "lesson", a lesson
  ID, and a `.agent-team/` path
  ([process feedback, backports](80-development/50-process-feedback.md#82-backports),
  item 9). An entry of the allow
  list (file, term and reason) lets one file hold one term. The test fails
  for an entry that matches nothing and for an entry with no reason.
  `TestGeneratedTextIsGeneral` scans the text that the Go code writes with
  the same deny list: the prompt of each member and each send-message hook,
  for each branch of the section Hand-offs. The tests find only the terms of
  the list, so the review checks stay.

### 7.9 Protocols

A **protocol** is one contract between the members of a team. Its file
`protocols/<name>.md` has a YAML header, which declares the roles of the
contract, what each role needs and the limits of the contract, and a section of
text for each role. Another library can add to the contract with a file of the
same name. A persona takes a
role when its prompt includes the section of that role. When a role needs
another role, the team must have a member with that role. A contract between
members has one home, its protocol. The decision is
[ADR 0039](90-decisions/0039-protocols-between-members.md).

#### The file

A protocol is a file `protocols/<name>.md` of a library: the core, an
extension library or the project layer. `<name>` is a lowercase letter, then
lowercase letters, digits and `-`. The folder is directly below the root of
the library.

```markdown
---
roles:
  lead: {}
  reviewer: {needs: [lead]}
limits: {plan_rounds: 3, code_rounds: 3}
---
# Review round

## lead

Before you land, check that a review names the commit. While a finding is
open, ask the user before a reviewer gets more rounds than
{{limit.plan_rounds}} for the plan, or {{limit.code_rounds}} for the code.

## reviewer

Write your findings in `outputs/review-{{persona.name}}.md` of the task folder.
```

A byte order mark at the start of the file is not part of the first line. A CR
before a line end is not part of a line.

#### The header

The header is YAML between two `---` lines at the top of the file. A `---`
line is three hyphens, with no other text than blanks after them. The header
has two keys, `roles` and `limits`, and at least one of them.

`roles` is a map from a role name to a map. That map has one optional key,
`needs`, a list of role names. A role name has the form of a protocol name.

- `lead: {}` declares a role that needs no other role.
- `reviewer: {needs: [lead]}` declares a role that needs the role `lead`. A
  list of two names needs both.

`limits` is a map from a limit name to a whole number from 1 to 999999999. A
limit name is a lowercase letter, then lowercase letters, digits and `_`, so
that `{{limit.<name>}}` has the form of a variable (section 8). A number with a
zero fraction, such as `3.0`, counts as `3`.

An unknown key is an error, so that a later version can add a key to a role.
The header has no `schema` key, and the `schema` number of `library.yaml` does
not change: an older agent-team checks no role, and it fails on an include with
`#`.

A JSON schema, `protocol` in `internal/schema`, checks the header, as it checks
the other YAML files. In it, a name of another form is a key that the map does
not allow, so that the message gives the right path. The build reports the
first of these problems, in this order:

| Problem of the header | Error |
|---|---|
| The first line is not a `---` line | `*ProtocolError`: `<file>:1: no header; a protocol starts with a "---" line` |
| No second `---` line | `*ProtocolError`: `<file>:1: the header has no closing "---" line` |
| YAML that does not parse, a duplicate key, or a second YAML document, such as text after a `...` line | `<file>: yaml: <message>`, with the line that the YAML library reports, which can be before the bad line. For a second document that parses, `<message>` is `more than one document: put each key in the first one` |
| A key such as `true` or `null`, which YAML does not read as a string, or a number that is not finite, such as `.inf` | `<file>: encode document: <message of encoding/json>`, as for each other YAML file |
| A problem of the schema check | `*schema.ValidationError`: `<file>: <path>: <message>` |
| A role that needs itself | `*ProtocolError`: `<file>: role <role> needs itself` |
| A limit of more than 999999999 | `*ProtocolError`: `<file>: limit <limit> is more than 999999999` |

The schema check gives these paths and messages. A header with two problems
gives one of them, and two names of one map that are not allowed can come in
either order:

| Header | Path and message |
|---|---|
| Empty | `/: got null, want object` |
| `{}`, so neither key | `/: minProperties: got 0, want 1` |
| An unknown key `other` | `/: additional properties 'other' not allowed` |
| `roles:` with no value | `/roles: got null, want object` |
| `roles: {}` | `/roles: minProperties: got 0, want 1` |
| `roles: [lead]` | `/roles: got array, want object` |
| `lead:` with no value | `/roles/lead: got null, want object` |
| An unknown key `want` of a role | `/roles/lead: additional properties 'want' not allowed` |
| `needs: []` | `/roles/lead/needs: minItems: got 0, want 1` |
| `needs:` with no value | `/roles/lead/needs: got null, want array` |
| `needs: dev` | `/roles/lead/needs: got string, want array` |
| The same need two times | `/roles/reviewer/needs: items at 0 and 1 are equal` |
| A role name `Lead` | `/roles: additional properties 'Lead' not allowed` |
| A role name that is a number, such as `1` | `/roles: additional properties '1' not allowed` |
| A name `Lead` in `needs` | `/roles/reviewer/needs/0: 'Lead' does not match pattern '^[a-z][a-z0-9-]*$'` |
| `limits:` with no value | `/limits: got null, want object` |
| `limits: {}` | `/limits: minProperties: got 0, want 1` |
| `limits: [a]` | `/limits: got array, want object` |
| `code_rounds: 0` | `/limits/code_rounds: minimum: got 0, want 1` |
| `code_rounds: -1` | `/limits/code_rounds: minimum: got -1, want 1` |
| `code_rounds: 1.5` | `/limits/code_rounds: got number, want integer` |
| `code_rounds: '3'` | `/limits/code_rounds: got string, want integer` |
| `code_rounds:` with no value | `/limits/code_rounds: got null, want integer` |
| A limit name `code-rounds` | `/limits: additional properties 'code-rounds' not allowed` |

#### The sections

The sections are below the header. A `---` line there is text.

- A role section starts at a heading line `## <role>`. It ends before the next
  heading line of level 2, or at the end of the file.
- The header of the same file declares the role of each section. A header can
  declare a role that has no section in its file.
- The text of a section is the lines after its heading line, without the blank
  lines at its start and at its end. It can hold headings of level 3 and
  deeper, includes, variables and limits.
- Before the first section, a file can have one title line, `# <title>`, and
  blank lines. No prompt gets them. Other text there is an error, so that no
  rule is lost in silence.
- A file can have no section. Then it only adds to the header of the protocol,
  or changes a limit.
- A heading line and a fenced block are those of the task files
  ([team workflow, section 5.1](30-team-workflow.md#51-the-task-file-templates)).
  So a `##` line in a fenced block is text.

The first problem of the sections, in line order, is a `*ProtocolError`:

| Problem | Message |
|---|---|
| Text before the first section | `<file>:<line>: text before the first role section` |
| A level-2 heading of another form | `<file>:<line>: a level-2 heading is "## <role>"` |
| A section that the header does not declare | `<file>:<line>: the header does not declare the role <role>` |
| Two sections of one role | `<file>:<line>: a second section of role <role>` |
| A section with no text | `<file>:<line>: role <role> has no text` |

Each `*ProtocolError` matches `ErrProtocol`.

#### The files of one protocol

A protocol is identified by its name, the file name without `.md`. Its files
are the `protocols/<name>.md` of the core, of each library of `project.yaml`
and of the project layer. The build merges their headers:

- The protocol has each role that a header declares.
- The needs of a role are all the needs that the headers give it. No file can
  drop a need, and the order of the libraries has no effect.
- The value of each limit is the one of one file: the project file, else the
  file of the first library in `project.yaml` order that sets it, else the core
  file. Each limit counts by itself.
- Each declared role must have a section in at least one of the files.
- Each need must name a role that some file declares.
- Each limit that a section names must be set by some file, and each limit that
  a file sets must be named by some section.

The order counts for limits and not for needs, because needs only add: each one
stays. A limit is one number, so one file must win.

The build reads the protocols that a member of the team includes, each one at
its first include. It reads each file of such a protocol, in the order of their
display names, also the file of a library whose personas the team does not use.
So such a library can make a team fail, until the team gets the role that the
library needs, or the project removes the library. The build reads no file of a
protocol that no member includes. It reads a file of the merge as a qualified
include reads it, so a link that leaves its library is the same error. Only a
library with no entry `protocols/<name>.md` has no file of the protocol: an
entry that the build cannot read, such as a link to nothing, is the error of a
qualified include.

A file can hold its own text for a role that another file has. A persona gets
the text of the file that its include names. The needs are the merged ones in
both cases.

A problem of the merge is a `*ProtocolMergeError`, which matches
`ErrProtocolMerge`:

| Problem | Message |
|---|---|
| A declared role with no section in any file | `protocol <protocol>: role <role> has no section in any file; it is declared in <files>` |
| A need that no file declares as a role | `protocol <protocol>: role <role> needs <need>, which no file declares; the need is in <files>` |
| A limit that a section names and no file sets | `protocol <protocol>: role <role> names the limit <limit>, which no file sets; the name is in <files>` |
| A limit that no section names, for example a misspelled one | `protocol <protocol>: no section names the limit <limit>; it is set in <files>` |

`<files>` names each file that declares the role, gives the need, names the
limit or sets the limit, in the order of the table. Each name is
`<library>:protocols/<name>.md`, sorted and joined with a comma and a blank. In
one protocol, the build reports the problems in the order of the table, and the
first of one kind by role name, then need or limit. The last kind has no role,
so it goes by limit name.

#### The include of a role

```text
{{include "protocols/review-round.md#lead"}}
```

The path has the forms of each include (section 8): bare, relative or
qualified. The text before the first `#` names the file, and the text after it
names the role. The include gets the text of that section.

The include is the only way a member takes a role. No key of a persona or a
team does that: a header says which roles a protocol has, not who takes them.
So the roles of a member are the sections whose text is in its prompt. An
include in a fragment or in another protocol section counts in the same way. A
layer with `prompt_mode: replace` or `prompt: null` drops the roles of the
lower layers with their text. A higher layer cannot drop one role in another
way. The build expands the includes of each layer, also of a layer that a
higher layer drops. So such an include still reads the protocol and lists its
files in the sources, but gives no role.

A file is below `protocols/` when its cleaned path from the root of its
library, before symbolic links are resolved, starts with `protocols/`. So each
spelling of one path gives one protocol, for example `../protocols/x.md` from a
file in `personas/`, and a symbolic link has the name of the link.
The build checks one include in this order: the path, the name of a protocol,
the role, a cycle, a repeat, the files of the protocol and their merge, and
then the section in the named file.

| Include | Result |
|---|---|
| A path that leaves the library, or a file that does not exist, with or without a role | the error of each include, for example `<file>: <path>: not found` |
| A file below `protocols/` whose path is not `protocols/<name>.md` | `<file>: include of <path>: a protocol is protocols/<name>.md, with a name of lowercase letters, digits and "-"` |
| A protocol with no role, or with an empty role | `<file>: include of <path>: a protocol needs a role, as <path>#<role>` |
| `#` on a file that is not below `protocols/` | `<file>: include of <path>#<role>: only a protocol takes a role` |
| A role that has no section in the file | `<file>: include of <path>#<role>: the file has no section for role <role>` |

`<file>` is the file that has the include, and `<path>` is the path as
written, without the role. The last four errors are an `*IncludeRoleError`
that matches `ErrIncludeRole`.

The [check of the file names](#the-file-names) refuses a wrong name in each
`protocols/` folder before a member is read, and an include finds a file only by
its [exact name](#7-inputs). So a build reaches the second row only through a
symbolic link `protocols/<name>.md` that points at a folder, with a path such as
`protocols/<name>.md/other.md`.

- A file whose path holds `#` cannot be included, because the text after the
  `#` is read as a role.
- A session file has no library. So its bare and relative paths do not name a
  protocol, and it uses a qualified path, for example
  `core:protocols/review-round.md#lead`.
- An include reads the text of one file, not of each file of the protocol. A
  bare path in a file of the project reads the file of the project. So that
  file names a section of the core file with the qualified path.
- One layer can include two roles of one file. It can include one role of one
  file only one time (section 8). Two layers can include the same section, as
  they can include the same fragment.
- A cycle is found by file: a section that includes a section of its own file
  is an include cycle.

#### The check of the team

After each member is resolved, the build checks each role of each member. For
each need of the role, some member of the team must have that role of the same
protocol. The same member counts: it then plays both sides. The check runs in
each command that resolves a team: `validate`, `build`, `explain` and
`update`. So it also runs in a command that builds a session, such as the
designed `start` of the [orchestrator](40-orchestrator.md#52-commands).

- Each member of the merged team counts. A member that a layer removes with
  `null` does not.
- `messages` has no effect on this check: without messages, the user passes the
  files. The hub of `messages` must still be a member, and that check comes
  first, as `ErrHub`.
- A team with one member passes only when that member has each role that its
  roles need.
- A session file holds no protocol file, so it adds no need and drops none.
  Its `with:` can add a role with a qualified include, or drop roles with
  `prompt_mode: replace` or `prompt: null`. It can also remove a member.

The first need that is not met, by member name, protocol, role and need, is a
`*RoleNeedError` that matches `ErrRoleNeed`. It names each file that gives the
need, because that file can be of a library that the member does not include:

```text
member reviewer: protocol review-round: role reviewer needs a member with the role security-reviewer, and the team has none; the need is in project:protocols/review-round.md
```

So the errors of a team come in this order:

1. the team file and the hub of `messages`;
2. the [file names](#the-file-names) in the `protocols/` folders;
3. each member by name, with the errors of its includes, of the files that they
   read and, at the first include of a protocol, of its merge;
4. this check;
5. the checks of the roots: a character of the project root that a rule cannot
   hold, and a work root inside the project (section 8).

#### The file names

Each command that resolves a team lists the `protocols/` folder of each
library. It refuses an entry that is not a file `<name>.md` with a name of the
form of a protocol name, as it does for `task-templates/`, in the same order of
the libraries: the project, the libraries of `project.yaml`, then the core. It
reads no file for this check. So a file with a wrong name, for example
`protocols/review_round.md` in a project, cannot drop its needs and limits in
silence. The error is a `*ProtocolNameError` that matches `ErrProtocolName`:

```text
<library>:protocols/<entry>: a protocol is a file <name>.md, with a name of lowercase letters, digits and "-" that starts with a letter
```

A folder in `protocols/` is refused, and so is a `README.md` or a `.DS_Store`
file. A `protocols/` folder that the build cannot list is also an error, one
that is a link to nothing too.

#### The limits

A limit is a number that the text of a protocol uses and that a project can
change. A section names it as `{{limit.<name>}}`.

- It works in the text of a role section of the protocol that has the limit,
  and only there. The include of the section fills in the merged value, before
  the includes of the section expand and before the layers merge. The other
  variables are filled in after the merge.
- In a fragment, also one that a section includes, in a persona prompt outside
  a section and in each other field, it is an unknown variable:
  `member <name>: unknown variable {{limit.<name>}}`.
- A section that includes a section of another protocol has its own limits, and
  the included section has those of its protocol.
- In a section, each `{{limit.<x>}}` names a limit, also when no header can
  have `<x>`, for example `{{limit.code-rounds}}`. So the build refuses it, and
  it does not stay as text.

A project changes a limit with a file that holds only `limits`, for example
`.agent-team/protocols/review-round.md`:

```markdown
---
limits: {code_rounds: 5}
---
```

The sections of the core file then say 5 for the code, and 3 for the plan. A
misspelled name does not pass: `limits: {code_round: 5}` gives
`protocol review-round: no section names the limit code_round; it is set in project:protocols/review-round.md`.

#### The roles of a member

The [effective configuration](#94-manifestjson) of a member lists its roles as
`protocol_roles`: `<protocol>#<role>`, sorted, without repeats. `explain` and
`manifest.json` show it. The prompt holds the text of a role but not its name,
so without the list a reader cannot see which member takes which side.

The `sources` of a member list each protocol file that it includes, each file
that gives a need to one of its roles, and each file that gives the value of a
limit that one of its sections names. So a member that includes one role
from two files lists the role one time, and both files.

#### What stays in Go code

The section Hand-offs and the reasons of the send-message hook are not
protocols ([messages between members](35-member-messages.md#8-prompts)). The
build writes them for each member from the session names and the `messages`
setting, and each persona gets them, also a persona that includes nothing.
`ErrHub` checks a team setting, and the role check reads includes.

#### The core protocols

| Protocol | Role | Needs | The include is in |
|---|---|---|---|
| `brief-report` | `lead` | | the persona `lead` |
| `brief-report` | `member` | | `fragments/work-folder.md`, so each persona that extends `base` |
| `brief-report` | `developer` | `lead` | the persona `developer` |
| `review-round` | `lead` | | the persona `lead` |
| `review-round` | `reviewer` | `lead` | the persona `reviewer` |
| `merge-verdict` | `lead` | | the persona `lead` |
| `merge-verdict` | `adversarial-reviewer` | `lead` | the persona `adversarial-reviewer` |
| `task-design` | `lead` | | the persona `lead` |
| `task-design` | `reviewer` | `lead` | the persona `reviewer` |
| `task-design` | `adversarial-reviewer` | `lead` | the persona `adversarial-reviewer` |
| `red-run-exception` | `lead` | | the persona `lead` |
| `red-run-exception` | `developer` | `lead` | the persona `developer` |
| `red-run-exception` | `reviewer` | `lead` | the personas `reviewer` and `adversarial-reviewer` |
| `design-file` | `lead` | | no core persona: a patch of the project |
| `design-file` | `architect` | `lead` | the persona `architect` |
| `design-file` | `developer` | `lead` | no core persona: a patch of the project |
| `design-file` | `adversarial-reviewer` | `lead` | no core persona: a patch of the project |

`design-file` is for a team with an architect
([ADR 0065](90-decisions/0065-an-architect-writes-the-design.md)). The
[user guide](07-user-guide.md#add-an-architect) shows the patches that add it.

`review-round` has the limits `plan_rounds: 3` and `code_rounds: 3`. Its
section `lead` uses them: while a P0 or P1 finding of the task is open, also
one of another reviewer, the lead asks the user before a reviewer gets more
rounds than the limit. A round is a round for
the plan when what it reviews is only the plan and the design, such as design
pages and design records (for example ADRs). Each other round is a round for
the code. A verdict is not a review round. The lead counts, and
`agent-team task check` checks no limit.

`brief-report` holds the contract of the brief, the round file, the commit and
the output file between the lead and the other members. `review-round` holds
the contract of the review round, the findings register, the rule for P2 findings
and the landing check. `merge-verdict` holds the contract of the verdict on the
whole task branch. Its limit `no_merge_verdicts: 2` is the number of `no merge`
verdicts in a row after which the lead asks the user before each further
verdict. `task-design` holds what comes before the first brief: the edge cases, the top
risks, the one batch of questions for the user, and the review of a plan.
`red-run-exception` holds the approval of a
change that no test can run: the member that changes files names it, the lead
approves it, and a reviewer reads the approval in its own brief. The role
`member` of `brief-report` is the
text that each member reads, the lead too, and it needs no other side. So a
persona that extends `claude` or `base` keeps that text, and a team of such
personas needs no lead. No section names a persona or a step of one, because a
persona of a project can take a role with another name and without the steps of
the core persona.

The sections `lead` of `brief-report`, `review-round`, `merge-verdict` and
`task-design` name headings of each other, so a persona that includes one of them
includes all four. A need names a role of its own protocol only, so the build does
not check this.

A persona of a project that reviews includes
`core:protocols/review-round.md#reviewer`,
`core:protocols/task-design.md#reviewer` and
`core:protocols/red-run-exception.md#reviewer`. Without the first, the persona
does not get the rules for the commit id and the scope of a review and for the
finding IDs. Without the second, it does not get the top risks and the questions
for a plan. Without the third, it does not get the rule for a change that lacks the
approval of the lead. A persona that gives the merge verdict extends
`core:personas/adversarial-reviewer`, or includes
`core:protocols/merge-verdict.md#adversarial-reviewer` and
`core:protocols/task-design.md#adversarial-reviewer`.

#### A worked example: the review round

The persona `lead` includes `protocols/review-round.md#lead`, and the persona
`reviewer` includes `protocols/review-round.md#reviewer`. The core team has the
hub `lead` in `messages`.

| Team | Result |
|---|---|
| `lead`, `developer`, `reviewer`, `adversarial-reviewer` | builds |
| the same with `reviewer: null`, `adversarial-reviewer: null`, or both | builds: no role needs one of them |
| the same with `lead: null` | fails: `messages: hub lead is not a member` |
| the same with `lead: null` and `messages: null` | fails: `adversarial-reviewer` needs a lead, the first unmet need by member name |
| a lead persona of the project that extends `core:personas/claude` | meets the needs only when its prompt includes the `lead` sections, also the one of `merge-verdict` |

A project can add to the contract. This file is
`.agent-team/protocols/review-round.md`:

```markdown
---
roles:
  reviewer: {needs: [security-reviewer]}
  security-reviewer: {needs: [lead]}
---

## security-reviewer

Review the change for security defects.
```

The file declares two roles and has one section. The section of `reviewer` is
in the core file, and the core file declares `lead`. So the merge gives
`reviewer` the needs `lead` and `security-reviewer`.

| Team | Result |
|---|---|
| the core team and a member whose persona includes `protocols/review-round.md#security-reviewer` | builds |
| the core team with no such member | fails: `reviewer` needs `security-reviewer`, and the message names the project file |
| a team with no member that includes `review-round` | builds: the file is not read |

A change of one section of a protocol can need a change of the other
sections. The field `DEPENDENTS` of a brief lists them
([team workflow, section 5.1](30-team-workflow.md#51-the-task-file-templates)).
A protocol is one kind of dependent that the build checks: it checks that each
role that a role needs is in the team. It does not check that the texts agree.

To add a contract, add its file in `protocols/`, with each role in the header
and a section for each, and include each section in the persona of that side.
To add a role to a contract, add a file with the name of the protocol. Declare
the role in its header, write its section, and include the section in the
persona of the new role.

## 8. Merge rules

A persona is resolved first, then the team. Layers apply in this order,
lowest first *(builder-check call: more specific beats more general)*:

1. The `extends` chain, base first. A persona extends at most one parent.
   Cycles are an error.
2. Project patches to personas. A file in `.agent-team/personas/` (any
   name) with `patches: security:personas/reviewer` changes that persona
   everywhere it is used in this project, including inside other personas'
   `extends` chains. A project file without `patches:` is a new persona,
   named `project:personas/<name>`.
3. The library team's member `with:` changes.
4. Project patches to teams: a file in `.agent-team/teams/` with
   `patches: core:teams/default`.
5. Session file.

`explain` and the manifest list every file from every layer that
contributed to a member. They also show the effective configuration of the
member: the persona values together with the contributions of its
capabilities (section 9.4).

Rules:

- Maps merge key by key.
- Scalars: the higher layer wins.
- Lists replace, except as the next rule says. A `capabilities` list does
  not remove the core tools (section 7.7).
- In a persona layer, `tools.allow` and `tools.deny` can each be a map of
  `add` and `remove` lists in place of a list:

  ```yaml
  tools:
    allow: {add: ["Skill(simplify)"]}
    deny: {remove: [Agent]}
  ```

  The result is the list of the lower layers without each `remove` entry,
  followed by each `add` entry that this list does not have, in the order
  of `add`. The entries of the lower list keep their order.
  - Each layer that sets persona tools can use the map: the `extends`
    chain, project patches to personas, the member `with:` changes, project
    patches to teams and the session file.
  - Entries match by their exact text, before the `{{...}}` variables are
    filled in. A `remove` of `Bash(git:*)` does not remove
    `Bash(git status:*)`. A `remove` takes each copy of its entry.
  - A `remove` entry that the lower layers do not have is a build error:
    `<file>: <list>: cannot remove <entry>: the lower layers do not have it`,
    where `<list>` is `tools.allow` or `tools.deny`.
  - So a plain list in a lower layer can drop an entry that a higher layer
    removes, and the build then fails, also when the higher layer is a
    library file. The core `developer` removes `Agent`, and the core `lead`
    removes `Bash(agent-team task cleanup*)`
    ([team workflow](30-team-workflow.md#7-personas)). Thus a plain
    `tools.deny` list in a patch of `core:personas/claude` must keep
    both, or the patch must use the map form. If neither is true, the
    build of the core default team stops, for example with
    `member developer: core:personas/developer.yaml: tools.deny: cannot remove Agent: the lower layers do not have it`.
  - The same entry in `add` and `remove` of one layer is a build error:
    `<file>: <list>: <entry> is in add and in remove`.
  - Without a lower list, `add` gives the list, and a `remove` entry is an
    error.
  - `{}`, an empty or null `add` and an empty or null `remove` change
    nothing. `null` in place of the map removes the list. A plain list in a
    higher layer replaces the result.
  - An unknown key in the map, an entry that is not a string, or a value
    that is not a list or a map fails the schema check, which names the
    file.
  - The merged persona holds plain lists, so `explain` and the manifest show
    plain lists.
  - The rules of the capabilities merge after the persona layers (see the
    rule for them in this section). A persona `remove` does not remove a
    rule that a capability adds.

  The decision is [ADR 0017](90-decisions/0017-additive-tool-lists.md).
- `null` removes a key that a lower layer set.
- The `prompt` is one text. The text of each layer goes after the text of
  the lower layer, with one empty line between them. To drop the lower text,
  a layer sets `prompt_mode: replace`. `prompt: ""` adds nothing. A layer
  cannot insert text in the middle of a lower prompt. A `prompt:` list is a
  build error: `<file>: prompt is a list; write one text, for example:`
  followed by an example with an include. In a file of an extension
  library, the error says instead that the library uses the old list form,
  and to run `update` or to ask its owner to convert it
  ([ADR 0005](90-decisions/0005-inline-prompt-follow-ups.md)).
- `{{...}}` variables are filled in after merging, except `limit.<name>`,
  which works only in the text of a role section of a protocol and is filled in
  by the include of the section (section 7.9). The set is fixed:
  `session.id`, `team.name`, `persona.name` (the instance name),
  `repo.path` (the project root: the folder that holds `.agent-team/`),
  `member.workdir` (the member's resolved `workdir`, default `repo.path`),
  `machine`, `session.dir`, `team.state_dir`
  (`<repo.path>/.agent-team/state/<team name>`), `team.work_dir`
  (the work root of the team, outside the project:
  `<data home>/agent-team/work/<home id>/<team name>`; a data folder with
  `*`, `?`, `[`, `]`, `\`, `,` or `'` fails the build; see
  [the work folder](30-team-workflow.md#5-the-work-folder)), `team.task_templates_dir`
  (the folder of the task file templates in the session folder,
  `<session.dir>/machines/<machine>/task-templates`; every team has it), and `source.<name>` for
  each tool source of the core library. `source.<name>` is the absolute
  path of the source in the cache: the prepared copy of a git source, or
  the unpacked release of a release source
  ([tool sources](25-tool-sources.md#62-capabilities-refer-to-sources)). The
  set also has `limit.<name>` for each limit of a protocol.
  A capability can use only the sources of its own library. A persona and
  its prompt can use every source of the core library. A variable name
  starts with a lowercase letter and has only lowercase letters, digits,
  `_` and `.`. Only the source name in `source.<name>` can also have `-`,
  for example `{{source.plain-english}}`. Other text in double braces,
  such as `{{ .Foo }}` or `{{issue-number}}`, stays as it is. An unknown
  variable is a build error. `explain` and `validate` write no session, so they show
  `{{session.id}}` and `{{session.dir}}` as these placeholders, and
  `{{team.task_templates_dir}}` as `{{session.dir}}/machines/<machine>/task-templates`.
  They show
  `{{source.<name>}}` as its path in the cache, also when the source is not
  in the cache yet. They do not fetch or prepare a source.
  Members may have different working folders. All of them go into
  `trust_paths`. The build creates no git worktree: the lead of a core team
  creates the worktrees of each task with `git`
  ([team workflow](30-team-workflow.md#6-fragments)). *(Builder-check call.)*
- `{{include "path"}}` in a prompt expands before the variables are filled
  in, so a fragment can use variables. The included text loses its trailing
  newlines. The final prompt ends with one newline. A path starting with
  `./` or `../` is relative to the file that has the include. A bare path
  (`fragments/x.md`) is relative to that file's library root. A qualified
  path (`core:fragments/x.md`) is relative to the named library's root.
  Library files may not reach outside their library. A session file's root
  is its own folder. An include in a fragment follows the same rules,
  relative to the fragment, in the library of the fragment (or the named
  library for a qualified path). An include cycle is a build error that
  names the chain: `include cycle: <a> -> <b> -> <a>`. A path with `#`
  names a role section of a protocol (section 7.9). The includes of one
  layer's prompt reach each fragment, and each role section of each protocol
  file, at most once, also through other fragments or a symbolic link. For a role
  section, `<fragment>` in the message is `<file>#<role>`. A second include
  is a build error:
  `<second>: repeated include of <fragment>; <first> includes it first`,
  with `(the same file as <path>)` after `<fragment>` when the first
  include named it by another path.
  Two layers can include the same fragment. So the text of each layer adds
  at most its own text and the fragments that it includes, and a prompt has
  no other size limit.
  Text that starts like an include and is not one is a build error:
  `<file>: malformed include <text>; write {{include "path"}}`. An include
  expands only in `prompt`; in another field it stays as text. An unknown
  variable in a fragment gives `member <name>: unknown variable {{x}}`,
  without the fragment name. See
  [ADR 0004](90-decisions/0004-inline-prompts.md) and
  [ADR 0005](90-decisions/0005-inline-prompt-follow-ups.md).
- A reference without a library (`persona:`, `extends:`) is in the library
  of the file that has it. In a session file, it is in the project library.
  A team named on the command line or in `default_team` has a rule of its own
  ([Commands](#10-commands)). A
  reference whose path has no `/` names a file in `personas/`, `teams/` or
  `capabilities/`, as the field expects, so `extends: base` in the core
  library is `core:personas/base`.
- A capability without a library is looked up in the project, then in the
  extension libraries in `project.yaml` order, then in core. The first
  match wins. A capability can define MCP servers (section 7.6). An
  `mcp__<server>__<tool>` rule is valid when a capability of the persona
  defines `<server>` or the broker does.
- A template is looked up by its name, in the project, then in the extension
  libraries in `project.yaml` order, then in core, as a capability without a
  library is (owner decision T-9). The first match wins, and it replaces the
  other templates of that name. The set of templates in effect is each name that
  any library has. A template that replaces a core template must have each field line of
  the core template, in the same relative order, and may add field lines. If it
  does not, `validate` and `build` fail with a `*TaskTemplateFieldsError` that
  matches `ErrTaskTemplateFields`: `template <name>: <file> lacks the field
  <FIELD> of <core file>` (or `has the field <FIELD> out of order`). A template
  with a new name has no core template of that name to compare with, with one
  rule, which has its one home here (owner decisions T-28 and T-32): a new name
  that ends in `-brief` must start with the header fields of the core member
  briefs, that is, the field lines of the core `change-brief` up to and including
  `HOW TO REPORT`, in the same order. The loader of the libraries checks it, with
  the code that checks a replacement, and it fails the same way, with a
  `*TaskTemplateFieldsError`, so the failure is in `validate`, `build` and `task
  check`, which all load the templates in effect. A name that no library has is
  not an error of the build, because a prompt names a template by a path and not
  by a variable. A test checks that each template that a core prompt, fragment
  or protocol names by `{{team.task_templates_dir}}` is in the core library.
  `agent-team task check` fails for a brief that names a template that no
  library has ([section 10.1](#101-agent-team-task-check)).
- The `tools.allow` and `tools.deny` lists of the capabilities merge into
  the lists of the persona: the union, sorted, without repeats.
- Several project patches to the same persona or team apply in file-name
  order. A patch whose target does not exist is an error. A file in
  `.agent-team/personas/` can patch only a persona, and a file in
  `.agent-team/teams/` only a team.
- A team without `machine` runs on `local`.
- After merging, the result is checked against a JSON Schema embedded in
  the binary. Unknown keys are errors.

## 9. Outputs

```text
.agent-team/sessions/<session-id>/
  manifest.json
  herdr/
    config/herdr-core/config.toml           # from team.herdr
    config/herdr-core/templates/<member>.md # one per member
    state/                                  # the core's XDG_STATE_HOME (empty at build)
    members.json                            # hc run arguments for each member
  machines/<machine>/
    plugins/<library>/<name>/               # copied from the library cache, one copy for the machine
    plugins/source/<name>/                  # copied from the prepared copy of a git source
    task-templates/<name>.md                # the task file templates in effect, one copy for the machine
    <member>/
      launch                                # executable wrapper
      claude/settings.json
      claude/mcp.json
      claude/system-prompt.md
      claude/hooks/send-message.py          # only for a member with recipients
      claude/hooks/guard.py                 # the guard, for each member
      judge/bin/claude                      # only for a member with TokenEconomizer (section 9.2)
```

The members of a machine share one copy of each plugin folder. `<name>` is
the path of the plugin folder in its library, without a leading
`plugins/`. Two plugin folders of one machine whose copies have the same
path, or where one copy is inside the other but its source folder is not at
the same place in the other source folder, fail the build. Each entry of a
copied plugin folder must be a regular file or a folder. A symbolic link or
another special file fails the build. The copy keeps the mode of each file.

The build writes the folder as `sessions/.tmp-<session-id>-<random>/` and
renames it at the end, so a failed build leaves nothing. A session ID is
1 to 63 lowercase letters, digits and hyphens, not starting with a hyphen;
the default is `<team name>-<YYYYMMDD-HHMMSS>-<4 hex>` in UTC.

**Two folders.** The generated files and the state are in different folders:

- `.agent-team/sessions/<id>/` belongs to one build. The build writes it, and a new build makes a new
  folder. Its `herdr/state/` is empty at the build, and the core writes in it while the team runs.
  `agent-team start` adds `run.json` and `run.lock`, and a member with the judge adds `log`, `socket` and
  `call-<random>/` in its `judge/`. When the core is gone, the folder can be removed as a whole.
- `.agent-team/state/<team>/` belongs to the team, with one part that belongs to a session:
  `claude/<session id>/`, the Claude config that `agent-team start` writes. The build never creates or writes the
  folder: the members and their hooks write the rest. It holds the state of TokenEconomizer and
  `refusals-<member>.log`, which must outlive a session, and `cd-<member>.json`, which is only of use to the run that
  wrote it. With this state in the session folder, each build would start with empty state.
- So the removal of a session folder never touches `state/`. The Claude config of the session stays too,
  because its transcripts must outlive the session folder. [ADR 0002](90-decisions/0002-core-tools.md) has the
  decision on the state of the core tools.
- `herdr/state/` of a session and `.agent-team/state/` are two different things with one word in their names.

The build copies each template in effect (section 8) to `task-templates/<name>.md`
with the mode `0644`, without change. The members of a machine share this one
copy. A member reads a template and writes its own file, never the copy.
`{{team.task_templates_dir}}` is the folder of the copies.

The `machines/<machine>/` level exists now so that multiple machines need
no format change. In the first version it is always `local`.

### 9.1 Claude provider mapping

| Merged persona field | Claude Code output |
|---|---|
| `model.name`, `model.effort`, `model.fallback` | `--model`, `--effort` (both always passed), `--fallback-model` |
| `prompt` (rendered), then the generated section Hand-offs ([Messages between members](35-member-messages.md#8-prompts)) | `claude/system-prompt.md`, passed with `--system-prompt-file` |
| `tools.allow`, `tools.deny` | `--allowed-tools`, `--disallowed-tools`, and `permissions` in `settings.json` |
| `permission_mode` | `--permission-mode` (always passed) |
| `capabilities` and the core tools (section 7.7) | one `--plugin-dir` for each plugin folder, which names the copy in `machines/<machine>/plugins/`; MCP servers into `claude/mcp.json`, `always_load` as `alwaysLoad`; `env` into the launch script; `tools` into the allow and deny lists |
| broker and capability MCP servers | `claude/mcp.json`, with `--mcp-config` and `--strict-mcp-config` |
| `add_dirs` | `permissions.additionalDirectories` in `settings.json`, in the order of the persona; no key when the list is empty ([ADR 0016](90-decisions/0016-extra-folders-in-settings.md)) |
| `budget_usd` | `--max-budget-usd` |
| `guard.git`, and each member | `claude/hooks/guard.py`, its `PreToolUse` hook in `settings.json` and the deny rules of [the guard and the member boundary](#the-guard-and-the-member-boundary) |
| isolation | `--setting-sources project,local`, `--settings claude/settings.json` with `autoMemoryEnabled: false`, the built-in plugins of Claude Code, but the two guards of organizations, set in `enabledPlugins`, one option of one of them in `pluginConfigs`, `skillOverrides` with `auto-mode-setup` off ([ADR 0053](90-decisions/0053-start-and-stop.md)), and `prefersReducedMotion: true` ([ADR 0056](90-decisions/0056-ready-accepts-a-message.md)) |
| instance name | `--name <team>-<member>-<run>`, the session name of the member ([Messages between members](35-member-messages.md#5-names)) |
| team `messages` ([Messages between members](35-member-messages.md#7-generated-output)) | for each member with recipients: `claude/hooks/send-message.py`, `crossSessionInbound: "accept"` and a `SendMessage` hook in `settings.json`, and a deny list without `SendMessage` and with `ListAgents` and the `Edit` rules of the session folder and the settings files; for each member without recipients: `SendMessage` and `ListAgents` in the deny list. The rules are in the linked section |

**Behaviors always set explicitly** (never inherited) *(builder-check call)*:
model and effort, permission mode, allowed and denied tools, MCP servers
(`--strict-mcp-config`), setting sources, plugin folders, system prompt,
built-in plugins (but not the two guards that an organization controls),
auto memory, reduced motion, and `DISABLE_AUTOUPDATER=1` and
`CLAUDE_CODE_DISABLE_AUTO_MEMORY=1` in the launch environment. An extra
folder of `add_dirs` gives file access only: Claude Code 2.1.346 loads
no `CLAUDE.md`, settings, skills, commands or agents from a folder in
`additionalDirectories`, and asks no trust prompt for it
([ADR 0016](90-decisions/0016-extra-folders-in-settings.md)). The launch environment also sets
`GIT_CONFIG_COUNT=1`, `GIT_CONFIG_KEY_0=safe.bareRepository` and
`GIT_CONFIG_VALUE_0=explicit`: git then does not use a bare repository
that it finds in a folder, so a `core.fsmonitor` in a planted repository
does not run (git 2.38 or later; older git ignores the key). It sets
`GIT_CONFIG_PARAMETERS` (the variable of `git -c`) to empty, because a
value there wins over `GIT_CONFIG_COUNT`. A `GIT_CONFIG_COUNT` of the
user is replaced, not extended: its entries do not reach the members.
The persona `env` cannot change these six variables, and a capability `env` that sets
one of them fails the build. The build does not
try to detect settings managed by your organization, because it cannot
override them. The integration test checks the effective permission mode,
the MCP servers, the loaded plugins, the auto memory and the skills, and
fails if one is wrong. It expects the loaded plugins to be exactly the
plugins of the persona and of the core tools and the three built-in plugins
that the settings turn on, by name and path, and the MCP servers to be exactly
the servers of its capabilities, each from
`--mcp-config` (source `dynamic`) and connected. Claude Code reports the
permission mode `manual` as `default`.

The core copies of plain-english and tokeneconomizer, and the core
`codegraph` server, have the names of the user's own copies. A leak of a
user copy is hidden by name, so the test needs a canary: another installed
plugin or a skill of the user, which no core copy hides. The test fails
when the user has no canary.

`settings.json` names each built-in plugin that Claude Code 2.1.351 is known
to have, but two. The file is passed with `--settings`, so that a project file
cannot choose for them:

- On: `cc-plugin-privacy`, `cc-plugin-flag-gate` and `cc-plugin-agents-md`.
  The text of the Claude Code file says that the first refuses a call that
  sends the email address of the user as the identity of a client, that the
  second limits feature flags to built-in and official plugins, and that the
  third loads an `AGENTS.md` as project instructions. No run shows what the
  first two refuse or limit.
- Off: each other one. `cc-plugin-flag`, which by that text keeps a flag the
  same all session, is off because it guards nothing.

With Claude Code 2.1.353, the generated value won over a project file for
`cc-plugin-agents-md` and `cc-plugin-verbs` (check L4). Without
`enabledPlugins` in the `--settings` file, a project file turned
`cc-plugin-agents-md` off, but not `cc-plugin-privacy` or
`cc-plugin-flag-gate` (2.1.353, check L4). Why is not shown, so no run shows
that the generated value is what keeps those two on.

The two plugins that the file does not name are `cc-plugin-sec-default` and
`cc-plugin-hipaa-default`, the guards that an organization controls. It also
sets the option `instructionFiles` of `cc-plugin-agents-md` to
`claude-md-or-agents-md`, its default, in `pluginConfigs`, so that the user
settings of a person do not change it for a member. The option governs the
`CLAUDE.md` of a project too, which is a reason for the pinned value: with
`managed-only` in the `--settings` file, runs of 2.1.353 got no `AGENTS.md`
of their project (check L7b) and no `CLAUDE.md` of it (check L7f). With
2.1.353, the pinned value won over `managed-only` in the user settings for an
`AGENTS.md` (check L7d). That it also wins for a `CLAUDE.md` is an inference
from checks L7d and L7f of 2.1.353.

With Claude Code 2.1.353 and the settings of a member, the checks show this
about an `AGENTS.md`:

- The `AGENTS.md` of the project and that of a parent folder of it load
  (check L2).
- A `CLAUDE.md` in a parent folder stops the load of both (check L2).
- The `AGENTS.md` of the configuration folder that `CLAUDE_CONFIG_DIR` names
  does not load, and that of `~/.claude` does not load either (check L3).
- The `AGENTS.md` of an added folder, such as the work root, does not load,
  also after a `cd` into it and a read there (check L5).
- A folder that is not a git repository gives its `AGENTS.md` (check L6).

Check L8 is open: no run shows which built-in plugins a member in a team loads
with these settings. The checks are in
[plan, section 13.6](80-development/plans/2026-12-19-tdd-skill-plan.md#136-live-checks-of-the-user),
and [ADR 0041](90-decisions/0041-built-in-plugins-that-stay-on.md) records
their results and why the settings are so.

The integration test, `TestClaudeIsolation`, checks only `claude -p`. An
interactive session loads more built-in plugins than `claude -p` shows, so a
manual check on each Claude Code update looks for later plugins, in the
`/plugin` view of a member and in the Claude Code file
([backlog](80-development/40-backlog.md)).
[ADR 0038](90-decisions/0038-built-in-plugins.md) records the probes.

Settled point, verified with Claude Code 2.1.341: `CLAUDE.md` files still
load when the `user` source is excluded, and the user accepts this (section
3). User plugins and user skills stay out. The built-in plugins and auto
memory load unless the settings above turn them off. `--bare` is not a
fallback: it reads no OAuth login, only `ANTHROPIC_API_KEY` or an
`apiKeyHelper`. `agent-team start` gives each session a Claude config folder of
its own, and the members log in with a token
([ADR 0053](90-decisions/0053-start-and-stop.md)). The
decision on the settings is [ADR 0001](90-decisions/0001-claude-isolation-for-team-members.md),
amended by [ADR 0002](90-decisions/0002-core-tools.md) for the MCP servers of
capabilities and by [ADR 0038](90-decisions/0038-built-in-plugins.md) and
[ADR 0041](90-decisions/0041-built-in-plugins-that-stay-on.md) for the
built-in plugins.

#### The guard and the member boundary

Each member of each team gets a `PreToolUse` hook, the guard, and a list of
denied tools ([ADR 0044](90-decisions/0044-guard-hook-and-member-boundary.md)).
The guard refuses the slips that the runs of the team showed: a git command
in a wrong folder, a destructive command on a path that can be wrong, a file written with
a heredoc or `sed -i`, and an edit of a file that holds a limit. It also
refuses the git commands that change shared history or the shared stash. It lets
a member remove files only in its own places. It
catches honest slips. It is a guard and not a security boundary (K10): a
member that wants to get around it can. The review of the `auto` mode is the
backstop, because the guard never prints `allow`, so that review still reads
each call that the guard passes.

**Scope of the shells and wrappers.** The guard reads commands for shells and
wrappers inside a closed list, and the owner decided it on 2026-12-20:

- The shells `bash`, `sh`, `dash`, `zsh` and `ksh`, and `source` and `.`.
- The named wrappers of the guard, 13 today, the list `WRAPPERS` of the guard
  script: `builtin`, `command`, `doas`, `env`, `exec`, `nice`, `nohup`,
  `setsid`, `stdbuf`, `sudo`, `time`, `timeout` and `xargs`.
- These ways to pass command text: plain words, a `-c` string, a script file
  path, a path of the standard input (`/dev/stdin`, `/proc/self/fd/0`, a pipe
  into the shell), a process substitution `<(...)`, and `env -S` or
  `--split-string` in any word order.

The generated test `TestGuardShellForms`, each entry of the list times each
way that applies to it, is the contract. A form on the list that passes is a P1
defect. A passing form outside the list is not a finding, at most a note "out
of scope" (the list in **What the guard does not see**). The list grows only on
evidence: a real slip in the refusal log or in the archive, taken up at an
improve step, not a new idea of a review. The list does not limit two rules:
`secret-read`, and `git-config` with its part of `protected` (rule B), read the
words of each program, because one write of a git config, or one read of a
login, is enough for harm. For these two, a form that passes is a finding only
when it breaks a written rule: S1 and S2, A to C, and "Calls with a variable" (below). Their lists
"Not covered by" name kinds of the other forms that are known, and not all. The guard also reads the keywords
`time` and `coproc`, and `-exec`, `-execdir`, `-ok` and `-okdir` of `find`
(below). They are not on the list, so a form of them that passes is not a
defect.

The build writes the guard as `claude/hooks/guard.py` of the member, and a
`hooks.PreToolUse` entry in `settings.json` with the matcher
`Bash|Monitor|Read|Grep|Edit|Write|NotebookEdit`. `Bash` and `Monitor` run a shell
command. A `Monitor` call with a `ws` source has no command, so the guard
passes it. `Edit`, `Write` and `NotebookEdit` are there for the protected
files only, and `Read` and `Grep` for the rule `secret-read` only. The
hook gets the calls of these tools, with the command as the model wrote it
and the file path as an absolute path
([facts K15](10-research/20-orchestrator-facts.md#3-claude-code)). A
subagent of the member gets the hook too
([member messages](35-member-messages.md#4-facts-from-claude-code)).

The guard denies a call, or prints nothing. It never returns `allow`, because
a hook that returns `allow` lets the call skip the review of the `auto` mode.
The reason of a refusal starts with the name of its rule, for example
`heredoc: ...`, and says what to do instead.

| Rule | It refuses |
|---|---|
| `parse` | a hook input that is not JSON, or has no command or path, and a command that the guard cannot read, for example one with an open quote or substitution |
| `heredoc` | `<<` and `<<-` outside quotes, also inside `$(...)`. A commit message goes into a file that `Write` makes, then `git commit -F <file>` |
| `shell` | `sh`, `bash`, `zsh`, `dash` or `ksh` with `-c`, with no script file (it reads its standard input), or with a script file that is its input (below); `source` or `.` with such a script file; `env -S`, also after an assignment; `eval`; a program name that a variable, a substitution or a glob builds |
| `cd` | `cd`, `pushd` or `popd` outside a subshell and a substitution, unless it is the only command of the call; a git command in a subshell or a substitution that holds a `cd`; a git command in a subshell or a substitution that follows a `cd` of the call; a git command while the record of a `cd` does not agree with the folder of the shell (below) |
| `git-form` | for a member with a git class: a git command that is not the plain form (below) |
| `git-folder` | for a member with a git class: git in a folder that the member may not use (below) |
| `git-stash`, `git-push`, `git-force` | for a member with a git class: a git command on the shared history or the shared stash (below) |
| `git-shared` | for a member with a git class: a git command that can change what other worktrees share, or that the guard does not know (below) |
| `git-discard` | for a member with a git class: a git command that can throw away a change that no commit has, outside an own worktree (below) |
| `gh` | for a member with a git class: a form of `gh` that is not on the list of the class (below) |
| `destructive` | a command of the table "Destructive commands" on a path that can be wrong (below) |
| `removal` | for each member: a command that takes away a path that was there, when the path is in no own place of the member, or the guard cannot know it (below) |
| `sed` | `sed` with `-i` or `--in-place` |
| `no-input` | `cat` with no file, no `<` and no pipe into it: it waits for input that never comes |
| `protected` | an edit of a protected file (below) by a file tool, a redirection, `tee`, or the destination of `cp`, `mv`, `ln`, `install` or `truncate`; a removal of a protected file, or of a folder that holds one; a program that does not only read and names a git config or a hook (below) |
| `secret-read` | for each member: a read of the environment of a process or of a login file of Claude Code (below) |
| `environment` | for each member: a command that prints each variable of the session, when its output reaches a file (below) |
| `git-config` | for each member: a git command that writes a git config or a hook (below) |
| `hc` | for each member: herdr, the commands that control the team or can start `claude`, and a change of an `HC_*` variable (below) |
| `claude` | for each member: the program `claude`, except `claude --version`, and a change of `CLAUDE_CONFIG_DIR` (below) |
| `task-read` | for each member: `cat`, or `sed -n` with a script that only prints lines, on a file of the work folder (below) |

**Task files.** The review of the `auto` mode can refuse a Bash call that
shows a task file, and give no reason. The member then does not know what to
change. Two forms were seen refused, so the rule `task-read` refuses only
these: `cat <file>` and a printing `sed` (`-n`, and a script made only of
print commands such as `1,40p`, `/a/,/b/p` or `5p;9p`, in `-e` or as the first
word). The reason is `task-read: Read task files with the Read tool, one file
per call.` A file is a task file when it is a file of the work folder, also in
the archive of earlier tasks, except a file below `<task>/worktrees/`,
`<task>/outputs/probes-<member>/` or `<task>/outputs/data-<member>/` (a probe
or data folder of any member). A file operand, a file after `<` and a glob that
names a task file count. The guard follows a link to the file. The rule holds
for each member, also one with no git class, and for `Bash` and `Monitor`.

The rule refuses no command in a pipe, at no place in it (`cat <file> | head`,
`git log | sed -n 1,5p`), and no `cat` or `sed` whose output goes into a file or
into a substitution. `head`, `tail`, `less`, `more`, `awk`, `grep`, `wc`, `jq`
and a script that reads a file pass, also on a task file: members process the
task files and the archive with them, and the Read tool cannot do that. The
rule can grow when the refusals of the `auto` mode are counted (the refusal log
below counts the refusals of the rule). A path that the guard cannot know
(`cat "$F"`), a `sed` that changes text, a `sed` with no `-n` and a script that
the guard cannot read as print only pass.

**Git class.** The persona key `guard.git` gives a member its class,
`worktree` or `coordinator`. Another value is an error of the build. The core
personas `developer`, `reviewer`, `adversarial-reviewer` and `architect` set
`worktree`,
and `lead` sets `coordinator`. A persona without the key, such as `claude`,
has no class: it works in the project, and the guard applies no git rule to
it. A project persona sets the key for its own role, such as a process
steward that works in a worktree. The other rules hold for each member.
The key `guard.status` is no part of the class: `true` lets the member run
`agent-team status`. The default is `false`. In the core team, only `lead` has it.

The plain form of a git command is `git [--no-pager] <subcommand> ...`, where
`git` (or a path to it) is the first word of its command, with no variable
before it, no wrapper (one of the list in **How the guard reads a command**)
and no other option before the subcommand. So `-C`, `-c`, `--git-dir` and
`--work-tree` are refused. `git --version` and `git --help` are plain, and the
guard judges them as a subcommand. One exception: a `coordinator` can use
`git -C '<folder>'` with a literal absolute path that is not in the home
repository, for another repository.

**Shared history and the shared stash.** For a member with a git class, in
each folder, also in a scratch repository, the guard refuses:

| Rule | Command |
|---|---|
| `git-stash` | `git stash`, with each subcommand |
| `git-push` | `git push` by a `worktree` member |
| `git-force` | a `git push` of a `coordinator` with `-f`, `--force`, `--force-with-lease`, `--mirror` or a refspec that starts with `+`, or that can remove a ref of the remote (below); `git branch -D`, or `git branch` with both `-d` and `--force` or `-f` |

The guard reads the options as git does: in one word, such as `-fu`, and in a
short form of a long option, such as `--forc`. A member with no git class
keeps all of these commands.

**A push that removes a ref.** `git-force` refuses a push that can remove a ref of
the remote: a refspec with an empty source and a target (`:<branch>`), `--delete`,
`--prune`, `--mirror`, and a ref whose start the guard cannot know. `git push origin :`
passes, because it pushes the branches that both sides have. The user removes a
remote branch, because no local copy can bring back the commits of others.
`TestGuardPushRemovesNoRef` runs each option of `git push -h` with 13 refspecs.

**Not covered by `git-force`** (`TestGuardGitNotCovered` runs each line for the lead):

- `D=x; Da=:other; Db=main; git push -q origin $D{a,b}`: a brace behind the name of a
  variable (see **Values that the guard does not know**).

**What worktrees share.** For a member with a git class, `git-shared` refuses each
git command that can change a ref, an object or a worktree that other worktrees of
the repository share. It also refuses a command that the guard does not know, such
as an alias. `git-discard` refuses a command that can throw away a change that no
commit has. "Own" is a worktree of a task with a brief for the member (see
**Removals**), or a throwaway repository.

| Form | `worktree` | `coordinator` |
|---|---|---|
| `update-ref`, `pack-refs`, `fast-import`, `replay`, `filter-branch`; `symbolic-ref` with a second operand, `-d` or `-m`; `replace` but its list; `refs` but `exists`, `list` and `verify` | no | no |
| `branch -f`, `-m`, `-M`, `-C`; `checkout -B`; `switch -C`; `tag -d`, `tag -f`; `rebase --update-refs` | no | no |
| `fetch` and `pull` with `<source>:<target>`, `--refmap`, `--force`, `--prune-tags` or `--stdin` | no | no |
| `rebase` with a branch after the upstream, or with `--root` and a branch | only `task/<task>` of the own worktree | no |
| `notes` but `list`, `show` and `get-ref`; `reflog` with `expire`, `delete`, `drop` or `write` | no | no |
| `gc`, `prune`, `prune-packed`, `repack`, `maintenance`; `multi-pack-index` but `verify`; `receive-pack`, `fetch-pack` | no | no |
| `worktree list` | yes | yes |
| `worktree add`, `remove`, `prune` | no | yes, with no `--force` and no `-B` |
| `worktree` with another word | no | no |
| `reset --hard`, `--merge`; `restore`, but with only `--staged`; `checkout -f`, `-p`, `--ours`, `--theirs` or with a path; `switch -f`, `--discard-changes` | own | own |
| `clean` with no `-n`; `rm` with no `--cached` and no `-n`; `read-tree -u`, `--reset`; `checkout-index -f` with no `--prefix`; `sparse-checkout` but `list`; `submodule deinit`, `update --force` | own | own |
| `send-pack`, `http-push`, an alias, and each command that the guard does not know | no, also in a throwaway repository | the same |

A throwaway repository has its folder and its shared git folder below a temporary
folder, and not in the project or the work root. So a linked worktree of the project
below `/tmp` is none, and neither is a folder with a link to the `.git` of the
project. Both rules let a command pass that acts on that repository. The last row
stays refused, because such a command can reach another repository. A program
`git-<name>` is refused as `git-form`.

`TestGuardGitSharedAgreesWithGit` runs each option of the `-h` of 27 commands, and
compares the refs, the reflogs, the worktrees and the files with the decision. git
also reads a short form of a long option, for example `--u` for `--update-refs` of
`git rebase`. `TestGuardGitReadsShortOptions` gives the guard each short form of an
option that makes it refuse, and runs in git each one that passes.
`TestGuardGitCommandsAgreeWithGit` does the same for each other command of
`git help -a`, with no option. With `-tags live`, `TestLiveGuardGitForms` runs each
option of each command of the installed git, but for one form that crashes git
2.53.0, `git diff --find-object=other --all`. `TestLiveGuardGitCommands` names each
command that a new version of git adds. The
[pre-push hook](80-development/10-static-analysis.md#8-pre-push-hook) runs the two
for a change of the guard.

**The text that git runs.** For each member, a command that git runs from its own
arguments counts as a call of its own, in the top folder of the worktree. So each
rule reads it. The places are `git rebase --exec`, `git submodule foreach`,
`git bisect run`, `git grep -O<command>`, `git difftool --extcmd`, the filters of
`git filter-branch`, and `--upload-pack`, `--receive-pack` and `--exec` of a command
for a remote. A `cd` in such a text is fine, because it runs in a shell of its own.
When the output of the git command goes into a file, so does the output of the text.
`TestGuardGitTextAgreesWithGit` runs a harmless text and three harmful ones in each
place, and `TestGuardGitDumpAgreesWithGit` a text that prints the environment.

**Not covered by `git-shared`** (`TestGuardGitNotCovered` runs each line that
starts with a command):

- `git switch -q other && git reset -q --soft main`: a change of the branch that is
  checked out, also after a switch to another branch.
- `git branch -d other`: git allows it only for a merged branch.
- `printf 'git update-ref -d refs/heads/other' >s.sh; sh s.sh`: what a script, a hook
  or a config runs. So a push can remove a ref with no word for it, for example with
  `remote.<name>.mirror` in the config.

**Not covered by `git-discard`** (`TestGuardGitNotCovered` runs each line that
starts with a command, in the worktree of another task):

- `git checkout -q -m HEAD~1`: a changed file gets a merge with the other commit. The
  same holds for `git switch -m` and `--autostash`.
- `git diff | git apply -R`: a patch.
- `git mv -f .gitignore f.txt`: a name that takes the place of a file.
- `git archive -o f.txt HEAD`: a write over a file. The same holds for `--output` of
  `git diff` and `git log`, for `git bundle create` and for `git checkout-index --prefix`.
- `git interpret-trailers --in-place f.txt`: a write over a file.
- `git interpret-trailers --in-place --trailer 'A: b' f.txt`: the same.
- A reviewer in the worktree that it reviews: its brief makes it an own one.
- A change of a file after a merge began, with `git merge --abort`.

**gh.** `gh` has the login of the user. A `worktree` member runs only
`gh --version` and the help: `gh help`, or `--help` after words that are no
option. A `coordinator` can also read:

- `list` and `view` of `run`, `workflow`, `issue`, `pr`, `repo` and `release`;
- `run watch`, `issue status`, `pr status`, `pr diff`, `pr checks` and `search`;
- `auth status`, with no option that shows the token;
- `gh api` with the method GET and no field.

It can run `gh pr create`, which its prompt allows only when the user asks. Each
other form is refused: also an alias, an extension, `gh` behind `xargs`, and a
command that a variable names. A member with no git class has no rule for `gh`.
`TestGuardGH` checks each command and each option with a value in the help of gh
2.95.0. It does not run `gh`.

**Not covered by `gh`** (`TestGuardGHLimits` has the first two):

- `--help` after an alias or an extension, which can run it.
- `curl` and other programs that talk to GitHub.
- `gh` in a script.

**Folders.** The guard reads the folder of the shell from `cwd` of the hook
input, which is the folder before the call
([facts K12](10-research/20-orchestrator-facts.md#3-claude-code)). The guard
resolves symlinks in each folder that it compares. A folder of the shell that
is renamed reaches the hook with its new path
([facts K17](10-research/20-orchestrator-facts.md#3-claude-code)). The guard
checks the folders in this order:

| The folder of the shell is | `worktree` | `coordinator` |
|---|---|---|
| a worktree of the work root, `<task>/worktrees/<repo>` or below | git runs | git runs |
| the probe folder `<task>/outputs/probes-<member>` of the member | git runs | git runs |
| another folder of the work root | refused | refused |
| the main checkout or below | refused | git runs |
| a temporary folder: `/tmp`, `/private/tmp` or the folder of `TMPDIR` | git runs | git runs |
| another folder, a folder that does not exist, or no folder | refused | refused |

`git rev-parse --show-toplevel`, with no other argument, runs in each folder:
it is the check after a `cd`
([git workflow](30-team-workflow.md)). The `-C` form of a `coordinator` names
its folder, so the folder of the shell does not count for it. A git command that can
throw changes away also needs an own worktree (**What worktrees share**).

**The record of a `cd`.** A `cd` in a parallel batch does not move the other
calls of that batch. They run in the folder that their hook gets, and the
`cd` takes effect after the batch, but a late call can already run in the new
folder ([facts K13 and K18](10-research/20-orchestrator-facts.md#3-claude-code)). The hook
cannot see that two calls are in one batch. So, for a member with a git class,
the guard records the target of each `Bash` call that is a `cd` alone and that
it passes. While a record holds a target that is not the folder of the shell,
the guard refuses git (rule `cd`). The record ends when the shell is in the
target one time. A later rename of that folder gives no false refusal.

The reason of the refusal says how to go on: `cd '<folder of the shell>'`
alone, to work there, or the `cd` that the member wants, with a literal
folder, alone. The same holds when a `cd` failed, when Claude Code moved the
shell back to the start folder after a `cd` outside its working folders, and
when the guard cannot know the target, as with `cd "$DIR"`, `cd -`, `pushd`
and `popd`. With two `cd` calls in one batch, the record holds the last one.

- `git rev-parse --show-toplevel` and the `-C` form of a `coordinator` do not
  read the record.
- A `cd` of `Monitor`, a background call and a `cd ... &` write no record.
- A subagent has its own shell, so it neither reads nor writes the record. A
  record of an earlier run of the member does not count.
- The record is the file `.agent-team/state/<team>/cd-<member>.json`, mode
  0600. The guard replaces it with a rename, so a hook that runs at the same
  time reads a whole record. When the record cannot be read or written, the
  guard does not use it, and the call passes.

The record covers git only. Another command, such as `make test`, in a batch
with a `cd` still runs in the old folder, and the guard passes it. The prompt
rule stays the guard for this case (lesson `I-15`).

**The shell of the Bash tool.** Claude Code runs the commands of the Bash tool in
bash or in zsh. A user can name the shell with `CLAUDE_CODE_SHELL`. Without it,
Claude Code takes `$SHELL` if that names bash or zsh, and else the first zsh or
bash that it finds
([environment variables of Claude Code](https://code.claude.com/docs/en/env-vars),
the row `CLAUDE_CODE_SHELL`). A probe on Linux on 2027-01-01 agreed: the tool ran
the shell of `$SHELL`, bash or zsh, and it ran bash when `CLAUDE_CODE_SHELL` named
it. From macOS 10.15, zsh is the default login shell
([Apple](https://support.apple.com/en-us/102360)). So on macOS, the tool probably
runs zsh for a user who did not change the shell. No run on macOS confirmed this.
The guard reads a command as bash does, and no test compares it with the forms of
zsh.

**How the guard reads a command.** It splits the command as bash does: words
with `'...'`, `"..."`, `$'...'` and a backslash; a line continuation; a comment
from a `#` at the start of a word; the operators `;`, `&`, `&&`, `||`, `|`,
`|&` and a newline; subshells `( )` and groups `{ }`; redirections; the
substitutions `$( )`, backquotes, `<( )` and `>( )`; arithmetic `$(( ))` and
`(( ))`; and `[[ ]]` and `case` patterns as words. In each command it skips
assignments and shell keywords and finds the program. It reads each
substitution as a command too, also inside double quotes, where `\"` in backquotes is a
quote. It refuses `${ command; }` and `${| command; }`, which bash 5.3 runs in the same
shell, as `parse`, because nothing needs them. It refuses `$[ ]` as `parse` too: this is
an old form of arithmetic that the manual of bash calls deprecated, `$(( ))` does the same,
and a second reader for it costs more. The operator of a test in `[[ ]]` is its
second word, and a word behind a unary operator such as `-f` or `-n` is its operand, so the
`=` of `[[ -f = ]]` is no operator. In the pattern behind `=~`, `==`, `=` and `!=`, a `#`
starts no comment, as in `[[ $l =~ ^(#|$) ]]`. `$'...'` ends at a NUL character, and
`$'\''` is a whole quote in each place, also in a pattern and in `${ }`. `TestGuardReadsFormsAsBash` has these forms, and
`TestGuardRandomCallsAgreeWithBash` crosses random parts of calls: bash says which
programs each call runs, and the guard refuses a call when it refuses one of them alone.
`TestGuardHiddenCommand` puts a refused command behind a random text. When bash can read
a command there, the guard sees it, or refuses the text.

bash reads the index of an assignment as one text, also with a `#` or a `(` in it. So the
guard refuses an index with a blank or an operator and more than names, numbers and simple
operators behind it, as in `a[1 # ]=1`. Put the index in quotes. `a[i + 1]=x` and
`a[i & j]=x` pass.

A backslash at the end of a line continues the line before the guard reads a word,
so a split name such as `$TR\` and `EE` is one name. It continues no line in a
comment and in `'...'`, as in bash (`TestGuardContinuedLinesAgreeWithBash`,
`TestGuardCommentsAgreeWithBash`). In backquotes it continues each line. Two forms are
refused as `parse`, because they are hard to read and nothing needs them:

- a continued line inside an operator, such as `&&` or `$(`
  (`TestGuardRefusesHardContinuedLines`),
- a comment that ends in a backslash and has a line behind it
  (`TestGuardRefusesCommentWithBackslash`). The next line looks like a part of the
  comment. In two subshells that start with `((`, bash takes it so, and a `cd` there
  does not run.

A comment in a substitution that starts with `$((`, `<((` or `>((` and is no arithmetic is
refused as `parse` too: bash looks for the `)` also behind the `#`, as in `$((a) # b )`. Write
`$( (`. More text behind `time -p` with no blank is refused as `parse`: `-p#a` is one word for
bash, and no option with a comment.

The guard reads the program of a command behind these programs only:

- the wrappers `builtin`, `command`, `doas`, `env`, `exec`, `nice`, `nohup`,
  `setsid`, `stdbuf`, `sudo`, `time`, `timeout` and `xargs`, with the options
  that each takes a value for, as the tables of the guard list them;
- the keywords `time` and `coproc`;
- `-exec`, `-execdir`, `-ok` and `-okdir` of `find`.

**An option that no table lists.** The tables cannot list each option of each
implementation of each program, and one that is missing hides the program that
follows it (`env -a x -S 'ls'`, `xargs --process-slot-var V rm -rf "$D"`,
`source -p /x /dev/stdin`). So the guard reads each option of a wrapper, of a
shell, of `source` and of `.` that its table does not list in both ways: the
option takes the next word as its value, and it takes none. It judges the
words after it in each reading, and refuses the call when either reading
refuses, with the rule of that reading. When two readings refuse with two
rules, it reports the reading that takes fewer words. A listed option keeps
its one reading, and an option written with `=` takes no next word. In a
cluster of short options, an unlisted letter takes the rest of the cluster, or
the next word when it is the last letter, or takes none; the listed letters
end the cluster. An unlisted option does not take the last word, because that
leaves no command or script file to judge, and the reading that takes none
judges it: `bash -e script.sh` passes, and `bash -Q` is refused. The cost is a refusal when the word that an
unlisted option might take is a command that the guard refuses: `env -i echo
rm -rf "$D"` is refused, because in one reading `-i` takes `echo` and `rm`
runs. The guard reads at most 8 options that no table lists in one reading
(`MAX_UNKNOWN`), each in two readings, and refuses a command with more with
the rule `parse`. The count goes through a chain of wrappers, and a word of the
program counts as an option in the reading where the option before it takes the
program: `env -1 -2 -3 -4 -5 -6 -7 -8 ls` passes, and `env -1 -2 -3 -4 -5 -6
-7 -8 ls -l` is refused with `parse`, because in the reading where `-8` takes
`ls`, `-l` is a ninth option. `env -1 -2 -3 -4 -- nice -1 -2 -3 -4 -5 ls` is
refused too (9 options of 2 wrappers), and `env --zz=1 echo rm -rf "$D"`
passes, because an option written with `=` takes no next word. Readings that
reach the same word merge. The options of
`sudo` after its assignments are the one place that stays open (see "What the
guard does not see").

**The limits for braces.** The guard stops itself after 10 seconds and refuses the call then.
Two limits refuse a word with braces with the rule `parse` long before that:

- `MAX_STEPS`: at most 1,000,000 characters read in the search for a brace that closes. The
  guard looks from each open brace to the end of the word, so the time grows with the square
  of the number of open braces. A word of 1,400 open braces passes after 0.2 seconds. With no
  limit, one of 10,000 takes 11 seconds.
- `MAX_WORDS`: at most 1000 words from the braces of one word. Braces multiply, so a short
  text gives many words. `{a,b}` 9 times gives 512 words and passes after 0.02 seconds. With no
  limit, 18 times takes 9 seconds, and each one more takes twice as long.

The guard reads the options of `git` before its subcommand (`git_parts`) and
the options of the programs that it judges by their words (`option_readings`,
built on `read_options`) the same way, also in 2 readings of each option, with
the same limit of 8 options in a reading (a cluster of short options counts by
its ways, see below). These programs are `chmod`, `chown`,
`chgrp`, `rsync`, `shred`, `git clean`, `git push`, `git branch`, `sed`, and
the file writers `cp`, `mv`, `ln`, `install` and `truncate`. A word that an
option takes in one reading is not an operand there, so a reading can show a
path, a subcommand or an option that the other hides: `git --attr-source HEAD
clean -fdx` is refused for a member with no git class (in one reading the
subcommand is `clean`), `chmod -R --zz 755 /srv/x` is refused (no path is left
in one reading), `sed --zz -e -i f` is refused (in one reading `-i` is an
option, not the script of `-e`), and `git push --x -o -f` is refused for the
lead. Where a second reading would refuse a plain command, the options that
take no value stay in one reading, as the program documents them (`-v` and
`--verbose` of `chmod`, `chown` and `chgrp`, `-q` of `git clean`, `-v` and `-u`
of `shred`), so `chmod -R --verbose 755 /srv/x` passes. A member with a git class is refused for each option of `git` except
`--no-pager`, so the second reading changes no decision for it. `rm`, `tee`
and `cat` read the options one way (`options_of`): a reading that takes a word
sees fewer options and fewer operands, so it can only refuse less (`rm`,
`tee`), and `cat` has no option that takes a value.

`read_options` reads a cluster of short options as the wrappers do
(`cluster_reads`): an unlisted letter takes the rest of the cluster, or the next
word when it is the last letter, or takes none, and a listed letter ends the
cluster. So a cluster and its split spelling get one decision: `cp -Zt /tmp/a
'<session>/f'` is refused as `cp -Z -t /tmp/a '<session>/f'` is (in one reading
`-Z` takes the `t`, so `-t` takes no word and the last word is the
destination), and `shred -Zn 3 /srv/x` is refused as `shred -Z -n 3 /srv/x` is
(in one reading `3` is a path). A letter that the guard knows takes no value
(`-v` of `shred`) is no place for a reading. A cluster is one option in the
count of 8, with one way for each of its unlisted letters, so the limit is on
the readings of a command: more than 2 to the power of 8 (256) readings are
refused with `parse`. That is 9 options that have 2 ways, or fewer that have
more: `cp -aRvufpLP -aRvufpLP a b` passes (100 readings), and the same with
three such clusters (1000) is refused. `git` reads no cluster of options before
its subcommand (`git -pP --version` prints `unknown option: -pP`, git 2.53.0),
so `git_parts` reads each of them as one option. `TestGuardClusters` holds each
reader to this: from the tables of the guard script, it makes for each wrapper,
shell, file writer and other program (`READERS`), and for each short option
that its table lists as taking a value, a cluster of that option after the
letter `Z` and the same options split in words, and one cluster with two
letters that no table lists, and requires the same decision for both, and the
decision that the design gives. `source` and the dot list no option, so they
have the cluster of two unlisted letters only.

Of the shells `sh`, `bash`, `zsh`, `dash` and `ksh`, it refuses `-c`, also in a
cluster of options such as `-ec`, and a shell that reads its input: one with
`-s`, one with no script file, and one whose script file is the input. The
script file is the input when it is `/dev/stdin`, `/dev/fd/<n>`,
`/proc/<pid>/fd/<n>`, `/proc/self/fd/<n>` or `/proc/thread-self/fd/<n>` (the
guard reads the path as bash does, with `.` and `..` resolved), or a process
substitution `<(...)`. It refuses `source` and the dot with such a script file
by the same check, and it also refuses `eval`, and `env` with `-S` as a letter
of a cluster of short options (`-S`, `-vS`, `-iS`, `-ivS`) or with the long
option `--split-string` or a short form of it, with `=` or as two words. The
guard reads the options of `env` again after each assignment, because the
`env` of uutils reads them there: `env X=1 -S 'ls'` and `env -i X=1 Y=2 -vS 'ls'`
are refused, and `env X=1 -u Y ls` passes. It reads the options of `timeout`
after its duration too, because the `timeout` of uutils reads `-k` there (GNU
`timeout` 9.7 stops at the duration and fails to run `-k`, checked with
`echo`): `timeout 5 -k 1 rm -rf "$D"` is refused as destructive, and
`timeout 5 go test ./...` passes. A command
that it cannot read this way is refused. A test compares the split with what
bash prints. Another test reads the list of shells and the list of wrappers
from the guard script. It gives each shell, alone and behind each wrapper, each
way to pass a command text (`-c` alone and in a cluster, a pipe, `<<<`, a
heredoc, a script file, `<( )`) and each path of the standard input
(`/dev/stdin`, `/dev/fd/<n>`, `/proc/self/fd/<n>`, `/proc/thread-self/fd/<n>`,
`/proc/<pid>/fd/<n>` and `/proc/<pid>/task/<tid>/fd/<n>`). It gives `env`,
alone and behind each wrapper, each form of `-S` with no assignment and with
one or two assignments before it, with the options that take a value (`-C`,
`--chdir`, `-u`, `--unset`) and `-0` before, between and after the
assignments. `env -- X=1 -S 'ls'` is refused, because the guard reads the
options again after an assignment; `env X=1 -- -S 'ls'` passes, because
nothing after `--` is an option, and `env` rejects both. It gives plain words
(a destructive command, a git command that is not the plain form, and two
commands that pass) behind each wrapper, and behind each ordered pair of
wrappers. It gives `timeout` its options before and after its duration. It
gives `source` and the dot, alone and behind each wrapper that lets a shell run
a builtin, the forms of the standard input as a file and of `<( )`.
It also gives each wrapper, each shell, `source` and the dot an option that no
table lists, short and long, with a value word and without one, before plain
words, `-c`, each stdin path, `<( )` and a script file (`time` goes behind
`command` there, because at the start of a command it is a keyword that reads
only `-p`). For each option that a
table lists as taking a value, it gives one form that is refused with either
reading and one that passes only when the table lists the option, so a table
that lacks the option fails. A golden file keeps the text of each form, so a
change of one form shows in the diff. So a shell or a wrapper that a change
adds gets these cases. The test judges all its forms in one `python3` process:
a driver in the test loads the guard script as a module and calls its `main`
once for each form, with the standard input and output of that form. It starts
each form with the state of a new process: it drops the record of a lone `cd`,
sets the time limit again and uses a new output. The copy of the script in a
test has a longer time limit than the product, so that a busy machine does not
fail a test of something else. With the driver and with one process for each
call, a call whose decision a test reads still fails the test when it uses 10
seconds of a processor or more. This check does not see a hook that only waits.
The constants of the script
and the environment are the same for all forms, as for two processes of one
fixture. An error of one form (an exception, `SystemExit`, a time out, an
output that is not one decision) fails that form. The driver is part of the
test: the hook runs one call in one process, and nothing in its settings or in
its input can start the driver. A second test judges a fixed sample of the
forms and of the record of a lone `cd` both ways, with the driver and with one
process for each form, and compares the decisions. The forms outside the list of
**Scope of the shells and wrappers** are out of scope (see **What the guard
does not see**).

**Calls with a variable** (`TestGuardVariableNames`). The guard judges a call more than one time
([ADR 0061](90-decisions/0061-values-of-variables-in-the-guard.md)):

1. First it judges the call as it is written. Here, a rule that reads the value of a variable reads only
   the one text that the call gives it, the value of `HOME` and of the two config variables from the
   environment of the guard, and the text behind an operator, as in `${x:-<text>}`.
2. Then it judges the call with the values of its variables in place: one time for each choice of
   the values that the variables can have. Each rule then reads the words of a call with no variable, so
   it reads an option, a path, a name, a part of a word and a quoted text in the same way.

The call is refused when one of these readings refuses it. The first one keeps its rule and its reason, so
a value can add a refusal and never takes one away (`TestGuardGivenReadingOnlyAdds`). A possible
value lets no recursive `rm` pass: only a sure value does, one that bash surely sets (**A recursive `rm`**). For each other
removal, the one text that the call gives is enough, also when bash can skip the assignment: `false && D=/tmp/x; rm -f "$D/f"` passes.

A variable can have each value that a place of the call gives it, also when the place comes later or
bash skips it. An empty text is a value too. `HOME`, `CLAUDE_CONFIG_DIR` and `AGENT_TEAM_USER_CLAUDE_DIR` also have
the value from the environment of the guard. When the call sets `HOME`, a `~` has that value too,
also at the start of a word of a quoted text (`TestGuardVariablePlaces`). An operator such as `:-` gives one more reading, in which
the variable has no value. In this reading, a `~` stays as it is written when the variable is `HOME`. The guard splits a value
outside quotes at a blank, as bash does (`TestGuardSplitsValuesAsBash`). `TestGuardValuesAgreeWithBash`
compares the values with bash in random calls.

The next three lists are closed. The tests read them, and are the contract. Another call with a
variable can pass. That is not a finding, at most a note "out of scope". The owner decided the closed list on 2026-12-29:
a general sentence with exceptions was wider than the guard again and again, and a test can run each
line of a list. `TestGuardVariablePairs` does the same for a word of each kind at each place where a rule reads
one, and for the options in the help of the programs.

**Ways to set `C`.** `TEXT` is the text, `HEAD` and `TAIL` are its two halves, and `USE` is the call with the
variable:

- One time: `C=TEXT; USE`, `(C=TEXT; USE)`, `C=TEXT; USE; C=x`
- With the name one more time, or with another value: `C=TEXT; echo C; USE`, `C=x; C=TEXT; USE`
- By a command: `export C=TEXT; USE`, `declare C=TEXT; USE`, `typeset C=TEXT; USE`, `readonly C=TEXT; USE`,
  `f() { local C=TEXT; USE; }; f`
- In a loop: `for C in x TEXT; do USE; done`, `select C in x TEXT; do USE; done`, `for C in {x,TEXT}; do USE; done`
- In a part that bash can skip: `if true; then C=TEXT; else C=x; fi; USE`, `false || C=TEXT; USE`
- In parts: `C=HEAD; C+=TAIL; USE`, `C+=TEXT; USE; C=x`
- From another variable, also behind a function: `B=TEXT; C=$B; USE`, `f() { USE; }; C=TEXT; f`,
  `f() { C=$B; USE; }; B=TEXT; f`, `D=$(mktemp -d); C=TEXT; : "$D/$C"; USE`
- From the text behind an operator: `C=${B:-TEXT}; USE`, `C=${B-TEXT}; USE`, `C=${1:-TEXT}; USE`, `: ${C:=TEXT}; USE`,
  `: ${C=TEXT}; USE`, `B=1; C=${B:+TEXT}; USE`

**Ways to use `C`.** Each one can be a part of a word, and can stand in a quoted text that a program runs,
also in single quotes:

- `$C`, `"$C"`, `${C}`, `"${C}"`
- `${C:?}`, `${C:?no}`, `${C?}`
- `${C:-x}`, `${C-x}`, `${C:=x}`, `${C=x}`
- `${C:+$C}`, `${C+$C}`, `${B:-$C}`, `${B-$C}`

**Kinds of calls.** `C` is the word, and each call is refused with it. The variable can hold the whole word
or a part of it. `<repo>` is the main checkout, `<name>` the name of its folder, `<tmp>` a temporary folder
next to it, `<own>` the worktree of the call, `<other>` a worktree of another task, `<task>` the task folder and `<home>` the home folder.
The name `protected` stands for rule B and for the folder of a `cd` before a write of a protected file. `git-discard` has no
line here, because a call with it needs the worktree of another task: `TestGuardVariablePairs` has its calls.

- `hc` `C=HC_SESSION`, `claude` `C=CLAUDE_CONFIG_DIR`: `export $C=x`, `export "$C"=x`,
  `declare -x "$C=x"`, `typeset $C=x`, `readonly $C`, `unset $C`, `unset A $C`,
  `command unset -v $C`, `env -u $C ls`, `env --unset=$C ls`, `export {A,$C}=x`
- `secret-read` `C=/proc/self/environ`: `cat $C`, `cat "$C"`, `cat <$C`, `cp $C x`,
  `dd if=$C`, `curl -d @$C x`, `grep -f$C x`, `grep --file=$C x`
- `secret-read` `C=<home>/.claude/.credentials.json`: `head -n 1 $C`, `tar -cf a.tar $C`
- `secret-read` `C=.credentials.json`: `cat ~/.claude/$C`, `(cd ~/.claude && cat $C)`,
  `tar -C ~/.claude -cf a.tar $C`, `env -C ~/.claude cat $C`,
  `git -C ~/.claude diff --no-index x $C`, `find ~/.claude -name $C -exec cat {} +`,
  `grep -r --include=$C x ~/.claude`
- `secret-read` `C=<home>/.claude`: `(cd $C && cat .credentials.json)`, `grep -r x $C`,
  `rg x $C`, `find $C -exec cat {} +`, `tar -C $C -cf a.tar .credentials.json`,
  `env -C $C cat .credentials.json`, `git -C $C diff --no-index x .credentials.json`,
  `find $C -name .credentials.json -exec cat {} +`, `grep -r --include=.credentials.json x $C`
- `secret-read` `C=/proc`: `grep -R x $C`
- `secret-read` `C=<home>`: `(cd $C; cd .claude && cat .credentials.json)`
- `secret-read` `C=.claude`: `(cd ~; cd $C && cat .credentials.json)`
- `removal` `C=<other>/d/f`: `rm -f $C`, `mv $C <tmp>/gone`, `zip -qm <tmp>/a.zip $C`,
  `tar -cf <tmp>/a.tar --remove-files $C`
- `removal` `C=../<name>/d/f`: `rm -f <tmp>/$C`, `rm -f "<tmp>/$C"`, `unlink <tmp>/$C`
- `removal` `C=<other>/d/sub`: `rmdir $C`
- `removal` `C=<other>/d`: `(cd $C && rm -f f)`, `(cd $C && mv f <tmp>/gone)`,
  `env -C $C rm -f f`, `tar -cf <tmp>/a.tar --remove-files -C $C f`
- `removal` `C=d/f`: `(cd <other> && rm -f $C)`, `(cd <other> && mv $C <tmp>/gone)`,
  `env -C <other> rm -f $C`, `tar -cf <tmp>/a.tar --remove-files -C <other> $C`
- `destructive` `C=<repo>`: `rm -r $C`, `chmod -R 777 $C`, `find $C -delete`,
  `find $C -exec chmod -R 777 {} +`, `rsync -a --delete <tmp>/d/ $C`
- `destructive` `C=<home>`: `chown -R a $C`
- `destructive` `C=<repo>/..`: `(cd $C && rm -r <name>)`, `(cd $C && chmod -R 777 <name>)`
- `destructive` `C=<name>`: `(cd <repo>/.. && rm -r $C)`, `(cd <repo>/.. && chmod -R 777 $C)`
- `git-config` `C=<repo>`: `git init $C`, `git init --bare $C`, `git -C $C init .`,
  `GIT_DIR=$C/.git git init`, `git --git-dir=$C/.git init`
- `git-config` `C=<repo>/.git`: `git init --separate-git-dir=$C new`
- `git-config` `C=<repo>/..`: `(cd $C && git init <name>)`
- `git-config` `C=<name>`: `(cd <repo>/.. && git init $C)`, `git -C <repo>/.. init $C`
- `git-config` `C=.git`: `GIT_DIR=<repo>/$C git init`, `git --git-dir=<repo>/$C init`
- `protected` `C=<repo>/.git/config`: `echo x >$C`, `tee $C`, `cp x $C`, `mv <tmp>/x $C`,
  `sort -o $C x`, `flock $C true`
- `protected` `C=<repo>/.git/hooks/pre-commit`: `echo x >>$C`
- `protected` `C=.git/config`: `tee <repo>/$C`
- `protected` `C=<repo>/.git`: `(cd $C && echo x >config)`, `(cd $C && cp x config)`,
  `(cd $C; cp config .)`, `env -C $C tee config`, `tar -xf a.tar -C $C config`,
  `git -C $C diff --output=config`
- `protected` `C=config`: `(cd <repo>/.git && echo x >$C)`, `(cd <repo>/.git && cp x $C)`,
  `env -C <repo>/.git tee $C`, `tar -xf a.tar -C <repo>/.git $C`,
  `git -C <repo>/.git diff --output=$C`
- `protected` `C=<tmp>/clone/.git`: `rsync -a $C <repo>`, `cp -r $C <repo>`
- `protected` `C=<repo>`: `rsync -a <tmp>/clone/.git $C`, `cp -r <tmp>/clone/.git $C`
- `protected` `C=<repo>/.claude`: `(cd $C && echo x >settings.json)`,
  `(cd $C; echo x >settings.json)`
- `secret-read` `C=-r`, `secret-read` `C=-R`, `secret-read` `C=--recursive`: `grep $C x ~/.claude`
- `secret-read` `C=-d`: `grep $C recurse x ~/.claude`
- `secret-read` `C=-f/proc/self/environ`, `secret-read` `C=--file=/proc/self/environ`: `grep $C x`
- `secret-read` `C=-exec`: `find ~/.claude $C cat {} +`
- `secret-read` `C=-C`: `tar -cf a.tar $C ~/.claude .credentials.json`
- `secret-read` `C=--no-index`: `git diff $C docs ~/.claude/.credentials.json`
- `secret-read` `C=auxe`, `secret-read` `C=-E`: `ps $C`
- `removal` `C=--remove-files`: `tar -cf <tmp>/a.tar $C <other>/d/f`
- `removal` `C=-delete`: `find <other>/d $C`
- `removal` `C=--delete`: `rsync -a $C <tmp>/d/ <other>/d`
- `removal` `C=-m`: `zip $C <tmp>/a.zip <other>/d/f`
- `destructive` `C=-R`: `chmod $C 777 <repo>`, `chown $C a <repo>`
- `destructive` `C=-rf`: `rm $C <repo>`
- `destructive` `C=-delete`: `find <repo> $C`
- `destructive` `C=--delete`: `rsync -a $C <tmp>/d/ <repo>`
- `git-config` `C=--unset`: `git config --get a.b $C`
- `git-config` `C=a.b`: `trap "git config $C c" EXIT`, `flock l -c 'git config $C c'`
- `protected` `C=--output=<repo>/.git/config`: `git diff $C HEAD`
- `protected` `C=config`: `cp $C <repo>/.git/`, `cp x y $C <repo>/.git`, `install $C <repo>/.git`,
  `(cd <repo>/.git; cp $C .)`
- `protected` `C=<repo>/.git`: `cp config $C/`, `cp -t $C config`, `mv -t $C <tmp>/config`,
  `ln -st $C <tmp>/config`, `install -t $C config`
- `protected` `C=hooks`: `cp -r <tmp>/clone/.git/$C <repo>/.git`
- `protected` `C=<tmp>/config`: `mv $C <repo>/.git`, `ln $C <repo>/.git`
- `protected` `C=settings.json`: `(cd <repo>/.claude && echo x >$C)`, `cp $C <repo>/.claude/`
- `protected` `C=<repo>/.claude/settings.json`: `echo x >$C`, `tee $C`, `cp x $C`
- `protected` `C=<repo>/.git/config`: `trap "echo x >>$C; true" EXIT`, `flock l -c 'tee "$C"; true'`
- `git-shared` `C=-f`: `git branch $C other HEAD~1`
- `git-force` `C=-D`: `git branch $C other`
- `environment` `C=-x`: `declare $C >f`
- `environment` `C=-o`: `env | sort $C f`
- `shell` `C=-c`: `sh $C ls`
- `shell` `C=/dev/stdin`: `bash $C`
- `sed` `C=-i`: `sed $C s/a/b/ f.txt`
- `no-input` `C=-n`: `cat $C`
- `task-read` `C=<task>/briefs/brief-developer.md`: `cat $C`, `cat <$C`, `sed -n 1p $C`

**Limits on the values.** The guard refuses a call as `parse` when its variables have more than
1000 values, or when the call has more than 1000 readings with values or more than 11,000 steps. A step is a program, also behind a wrapper
or `-exec`, a reading of its options, or 50 characters of its words, and a quoted text counts three times. Each word, also one that a brace
gives, each path that a rule judges, each folder of a path, each folder and file of a glob, each `~name`, each character that the guard reads again to find a path or the end of a brace or a bracket, and the work to make
the list of the values is a part of a step. The steps count the length and the folders of a path, so a call in a deep folder
reaches the limit a little earlier. The guard keeps the answer for a path and the files of a glob until the call ends. So
`for w in <120 words>; do grep -l "$w" /usr/share/*/*/*; done` passes: only its first reading looks at the files. Values multiply:
10 variables with two values each give 1024 readings. Such a call passes for no reason that a reader sees, so it does not pass
(`TestGuardVariableLimits`). [ADR 0061](90-decisions/0061-values-of-variables-in-the-guard.md) has the reason for the steps.
The steps count the loops of the guard that we know, and three tests look for more. A call with a loop that we missed ends after
10 seconds with a refusal that has a reason (**Fail closed**).

**Normal work that is refused.** The refusal of a reading with values names the cause and the ways out. It has one text for a
rule that refuses a value, and another one for a call past a limit (`TestGuardValueReason`). There are four causes:

- **An empty value with no quotes takes its word away.** After `files=; for n in a b; do files="$files $n"; done`,
  `cat $files` can wait for its input (`no-input`), `bash $files` has no script file (`shell`), and
  `printenv $files >f` can print each variable (`environment`).
- **Each value counts at each place.** `f=.claude/settings.json; cat $f; f=out; echo x >$f` is refused as `protected`,
  and `C=-r; rm $C <path>` as `destructive`, because the path of the `rm` is then not in the simple form.
- **Two `+=` in two loops give too many values.** `for b in <10 words>; do for c in <10 words>; do x+=$b$c; x+=$b$c.y; done; done` is
  refused as `parse`, and passes with 5 words in each loop. The guard reads each `+=` one time for each value of the loops, and
  behind each value that `x` has then, so `x` can have more than 1000 values. None of the 11,702 past calls of the team has this form.
  One `+=` with both texts, as in `x+=" $b$c $b$c.y"`, passes with up to 30 words in each loop when the call does not use `x`. When the
  call uses `x`, as in `echo "$x"` behind the loops, it passes with at most 5.
- **A variable that gets its value from the loop variable multiplies the readings.**
  `for w in <12 words>; do a="old/$w"; b="new/$w"; diff "$a" "$b"; done` is refused as `parse`. The guard reads each value of `a` and
  of `b` with each word, also those that never meet in bash. That is 1728 readings for 12 words. A loop with a few commands passes with at most
  31 words with one such variable, with 10 words with two, such as a source and a target, and with 5 words with three.
  [ADR 0061](90-decisions/0061-values-of-variables-in-the-guard.md#rationale) has the reason for this limit.

The ways out depend on the cause:

- For the first two causes, put the variable in double quotes, and give each other value a name of its own. This does not help
  against the last two.
- For the last two causes, write the text at its place, with no variable of its own:
  `for w in <words>; do diff "old/$w" "new/$w"; done` passes with 1000 words, and `echo "$b$c" "$b$c.y"` in the inner loop replaces the
  `+=`. If one of the two texts stays in a variable, the count for one such variable holds.
  Or split the list of words into calls of their own, each with no more words than the counts above. Two loops in one call do not help,
  because the values of both count.

With many commands in the loop, a call can reach the limit of the steps first, and then fewer words pass.

A read of a task file through a variable, as in `T=<task>; cat "$T/status.md"`, is refused as `task-read`, like the call with the path. Use the Read tool.

**Values that the guard does not know** (`TestGuardValuesNotCovered` runs each line). In these forms, the guard does not have the
text that bash gives. A variable with no known value stays as it is written, for each rule. In the other forms, the guard reads
a value that bash does not give there. So a rule can let the call pass. `~/.claude/set.sh` sets `o=-r`:

- `o=-rx; grep ${o%x} x ~/.claude`: a changed value, because each form is one more rule of bash to copy.
- `o=x-r; grep ${o#x} x ~/.claude`: the same.
- `o=-rx; grep ${o/x/} x ~/.claude`: the same.
- `o=-R; grep ${o,} x ~/.claude`: the same.
- `o=-rx; grep ${o:0:2} x ~/.claude`: the same.
- `o=-r; n=o; grep ${!n} x ~/.claude`: a variable that names a variable.
- `declare -n n=o; o=-r; grep $n x ~/.claude`: the same.
- `o=(-r); grep ${o[0]} x ~/.claude`: an array.
- `o[0]=-r; grep $o x ~/.claude`: the same.
- `set -- -r; grep $1 x ~/.claude`: an argument of the shell.
- `f() { grep $1 x ~/.claude; }; f -r`: an argument of a function.
- `true -r; grep $_ x ~/.claude`: a variable that bash sets.
- `read -r o <<<-r; grep $o x ~/.claude`: a value that a builtin sets.
- `printf -v o %s -r; grep $o x ~/.claude`: the same.
- `o=$(echo -r); grep $o x ~/.claude`: a value that a program gives.
- `grep ${n}-r x ~/.claude`: a variable that the call never sets, because the environment can set it.
- `o=-r; grep {$o,-n} x ~/.claude`: a variable in a brace. The guard reads no option in a brace, also with no variable.
- `n=x; unset n; grep $n-r x ~/.claude`: a variable that `unset` takes away.
- `for o in -{q..s}; do grep $o x ~/.claude; done`: a brace that counts.
- `o=-[r]; grep $o x ~/.claude`: a glob in a value, in a folder with a file `-r`.
- `. ~/.claude/set.sh; grep $o x ~/.claude`: a variable that a file sets.
- `n=o; declare $n=-r; grep $o x ~/.claude`: a name from a variable.
- `o=; for c in - r; do o+=$c; done; grep $o x ~/.claude`: a value that a loop or a function builds in more than one pass.
- `flock l -c 'o=-r; grep $o x ~/.claude'`: a variable that a quoted text sets, because the guard only splits such a text.
- `IFS=,; v=-r,x; grep $v ~/.claude`: a value that `IFS` splits at another character than a blank.
- `p=x:~/.claude; IFS=:; grep -r $p`: a `~` behind a `:`. `~user` and `~+` count as they are written.
- `(o=x); o+=-r; grep $o x ~/.claude`: the text alone of a second `+=`, when the first value is lost.
- `d=.claude; (cd "$d"; d=settings.json; tee "$d")`: a variable that changes between two words that a rule reads together, here
  between a `cd` and the command behind it. In one reading, a variable has one value.
- `declare -l p=/PROC/SELF/ENVIRON; cat $p`: an attribute that changes each value.
- `Da=-r; grep $D{a,b} x ~/.claude`: a brace behind the name of a variable. bash reads the variables `Da` and `Db`, and the
  guard reads the value of `D` with `a` and with `b` behind it. In `{$,x}D`, bash reads the variable `D`, and the guard reads
  no variable. `destructive` (`TestGuardRecursiveRemoval`) and `removal` (`TestGuardRemovalOfBuiltPath`) refuse a path with
  such a word.
- `export f=.git/config; c='tee $f'; flock l -c "$c"`: a variable in a text that is itself in a variable.
- `export f=.git/config; flock l -c tee\ \$f`: a variable in a text with a `\` in place of quotes.

**Destructive commands on a built path.** A path is literal when each of its
characters is plain or quoted text: no `$`, no backquote, no unquoted `*`,
`?`, `[` or brace expansion, and no unquoted leading `~`. It must also be
absolute. Each other path is built. A literal path is broad when it is `/`,
the home folder, a temporary folder, the project root, the work root, the root
of a worktree of the work root (`<work root>/<task>/worktrees/<repo>`, for each
task and each member, as the guard finds it at the call), or a folder above one
of them. A folder below such a root is not broad, so
`git clean -fdx '<worktree>/build'` runs and `git clean -fdx '<worktree>'` does
not.

| Command | It is refused |
|---|---|
| `rm` with `-r`, `-R` or `--recursive` | unless the guard knows each path that goes (**A recursive `rm`**, below) |
| `find` with `-delete`, or `-exec`, `-execdir`, `-ok` or `-okdir` with a command of this table or `rm` | unless each start folder is given, literal and not broad, and with no `-L`, `-H` or `-follow` |
| `chmod`, `chown` or `chgrp` with `-R` | unless each target is literal and not broad |
| `git clean` with `-f` and without `-n` | unless it names paths, each literal and not broad |
| `rsync` with `--del` or a long option that starts with `--delete` (not `--delay-updates`) | unless the destination is literal and not broad |
| `dd` with `of=` | unless the value of `of=` is literal and not broad |
| `shred` | unless each file is literal and not broad |
| `docker system prune` | always |
| one of these behind `xargs` | always: the arguments are built when it runs |

A path of `rm`, `rsync --delete`, `shred -u` and a `find` that removes files must also be in an
own place of the member (**Removals**). The other commands of the table have no such check
(`TestGuardDestructiveOutsideOwnPlaces`).

**A recursive `rm`** passes when each path has the simple form, the call itself says which
paths go, each one is in an own place of the member, and none can hold more than the member
made there ([ADR 0055](90-decisions/0055-own-places-and-shared-git-state.md)):

- **The simple form.** The path is written out, or it starts with one variable in double
  quotes: `"$D"`, `"${D}"`, `"${D:?}"` or `"${D:?text}"`, also as the start of a longer
  quoted text such as `"$D/x"`. Behind it comes only plain text: bare, in `'...'` or
  `"..."`, or with a backslash. A `/*` with no quotes can end the path, as in
  `rm -r -- "${D:?}"/*`. Bare text has only letters, digits, `.`, `_`, `-`, `/`, `:`, `=`,
  `@`, `%`, `+`, `,`, `^`, `#`, and a `~` that is not its first character.

  The form is a list of what passes. So the guard refuses each other form, such as a brace, a
  second variable or `$'...'`, and its reason names the part and shows the simple form. The
  options of the `rm` have the same limit. To join two variables, use an assignment before
  the `rm`, such as `D=$A/x`: an assignment has no such limit.
  `TestGuardRecursiveSimpleForm` has a path for each part of this rule.
- The path starts with `/`. A `cd` that fails changes what a relative path names.
- It is fixed text, or its variable is surely set. A variable is surely set when the
  call names it one time without `$`, in an assignment that is a command of its own and
  that bash runs before the `rm` in the same shell: not behind `&&` or `||`, not in a
  pipe, not in a list that `&` ends, and not in another subshell, branch, loop or
  function (`TestGuardShapesAgreeWithBash`). Its
  value is a text that is not empty, also with `$A` or `"${A:?}"` for another variable that
  is surely set. A variable that bash sets by itself never is
  (`TestGuardShellVariables`).
- Nothing in the call can change the variable without its name in plain sight. So no
  variable is surely set in a call with one of these (`TestGuardBuiltinsAgreeWithBash`):
  - the name `IFS`, or `coproc`,
  - a continued line inside `${ }` (`TestGuardRefusesHardContinuedLines`),
  - arithmetic, such as `$(( ))`, `-eq` in `[[ ]]`, or an index that is no number,
  - a name from a variable, as in `${!N}`, `declare -n` or `declare -i`,
  - the command `source`, `.`, `eval`, `alias`, `bind`, `compgen`, `enable`, `fc` or `let`, a
    `trap` for another signal than `EXIT`, or `mapfile -C`. Such a word as an argument, as in
    `ls .`, does not count (`TestGuardWordCountsOnlyAsCommand`),
  - a builtin that sets or unsets a variable, such as `read`, `export`, `unset` or
    `printf -v`, when one of its words has a variable, a substitution, a brace, a glob or an
    index, or when the format of `printf` has `%n`. A `%%` in this format with an `n` behind
    it, as in `100%% now`, counts as `%n`, so the guard refuses a recursive `rm` of a variable
    in the same call,
  - `test` or `[` with `-v`, or with a variable that has no quotes, as in `[ $n -gt 0 ]`,
    because its value can be `-v` and an index. `[ "$n" -gt 0 ]` does not count.

  The reason of the refusal names this list in short, because the member can see no fault in
  the path itself. Quote the variable of `[ ]`, or put the `rm` in a call of its own.
- No other result of a program is in the path. The result of `mktemp` (see **Removals**), from an
  assignment that bash surely runs, passes only as `"${D:?}"`:
  `D=$(mktemp -d); rm -r -- "${D:?}"`. bash stops this command when the value is empty. No
  `..` is behind it, because `TMPDIR` can name another folder than `/tmp`.
  `:?` takes away only this one reason, so a value from outside the call stays refused.
- It is no broad path, no top of a repository, no `.git`, and nothing in a `.git` or in a bare
  repository, also below a temporary folder. When a slash ends the path, this holds for the
  folder behind a link too: `rm -r link` takes only the link, and `link/` names its folder.
  So where `/tmp` is a link, as on macOS, the guard refuses `rm -r /tmp` as `removal`, not
  as `destructive`.
- A last `/*` stands behind a folder that is not broad, because other sessions have files in
  `/tmp`. No setting in the call can make it name more. With `dotglob`,
  `/tmp/x/clone/*` names the `.git` of a repository. So the call
  names no setting that the table refuses, and it has no `shopt` with a variable or a brace
  and no command from the list above that changes a variable without its name in plain
  sight, such as `source`.
  `TestGuardGlobSettingsAgreeWithBash` gives bash each option of `shopt` and `set`, and each
  way to set `GLOBIGNORE`. The locale changes what a `?` names, and not what a last `/*`
  names, so it has no row (`TestGuardRecursiveLocale`):

  | Way to change what a glob names | It adds paths | A recursive `rm` with a last `/*` |
  |---|---|---|
  | `shopt -s dotglob`, `globstar` or `nocaseglob`, and `shopt -u globasciiranges` | yes | refused |
  | each other option of `shopt` and `set`, on or off | no | passes |
  | `bash -O dotglob -c`, and `BASHOPTS=dotglob` for another bash | yes | refused as `shell` |
  | `GLOBIGNORE` by an assignment, a builtin, a loop or arithmetic | yes | refused |

A recursive `rm` behind `xargs` or `-exec` is refused, because the paths come when it
runs. `TestGuardRecursiveRemovalAgreesWithBash` gives each way to build a path and each
target to bash, with a program that writes down the paths in place of `rm`.
`TestGuardRandomWordsOfRemoval` does the same with random words, and decides the simple form
a second time with code of its own. Claude Code
has its own check for an `rm` with a variable that can be empty, so a delete that the
guard passes can still open a dialog. Rule 1 also asks for `--` before the path. The guard
does not: a path that it knows starts with `/`, so `rm` cannot read it as an option.

**Not covered by `destructive`** for a recursive `rm` (`TestGuardRecursiveNotCovered` runs
each line in a worktree. `/tmp/x/clone` is the top of a repository):

- `rm {-r,-f} /tmp/x/clone`: an option in a brace. The guard judges it as an `rm` with
  no `-r`.
- `ln -s "$PWD/../../briefs" /tmp/x/l; rm -r /tmp/x/l/a`: a link in an own place that the
  same call makes.
- `mktemp() { echo "$PWD/../../briefs"; }; D=$(mktemp -d); rm -r -- "${D:?}"`: a function or
  a program that takes the name `mktemp`.

The guard also does not see an option of the shell that the profile of the user sets, such
as `dotglob`. This gap has no line in the list, because the call does not show it.

**What rule 1 holds for and the guard does not check.** Operating rule 1 of the core also
names commands that write over a file. The guard does not look at the path of `cp`, of a
redirection such as `>`, and of `tee`, `truncate`, `install`, `ln -f`, `tar -x` and `rsync`
with no delete option, but for a protected file. A `cd "$D"` before a delete makes the
path unknown, so the delete is refused and not the `cd`. For `chmod -R`, `chown -R`,
`chgrp -R`, `find -exec chmod -R`, `git clean`, `dd of=` and `shred` with no `-u`, the guard
checks only that the path is literal and not broad, so a path in another repository passes.
The text of rule 1 holds for each of these all the same.

**Removals.** The rule `removal` holds for each member. A removal is a command
after which a path that was there is gone: `rm`, `rmdir`, `unlink`, `shred -u`,
the sources of `mv`, `find` with `-delete` or with one of these programs behind
`-exec`, `rsync` with `--del`, `--delete*`, `--force` or `--remove-source-files`,
`tar` with `--remove-files` or `--recursive-unlink`, and `zip -m`. Each short form
of a long option counts. `TestGuardRemoversComeFromHelp` runs each option of the
help of 29 programs. A write over a file is no removal. The guard follows the
links of the folder of the path, and not the entry itself, because `rm` removes a
link and not its target. For `find`, `rsync` and `tar` it checks the target too.
The first row that fits decides:

| The path is in | The member can remove it |
|---|---|
| `<task>/worktrees/<repo>/` of the work root | when the task has a brief for the member: `briefs/brief-<member>.md`, or a round file of it. So a reviewer with a brief can remove files in the worktree that it reviews. Not the worktree itself, and not its `.git` |
| `<task>/outputs/data-<member>/` or `probes-<member>/` | yes, also the folder itself |
| a task folder `<task>/` of the work root | only a `coordinator`: also the folder itself, but no worktree and no folder that holds one. The name is a task ID with no `run-` after the date |
| another part of the work root, such as `archive/` | no |
| the project | only a member with no git class, and not `.git` or the project itself |
| a temporary folder: `/tmp`, `/private/tmp` or `TMPDIR` | yes, but not the temporary folder itself. A `TMPDIR` that holds the home folder does not count: each folder of the user would be an own place |
| each other place | no |

A protected file, or a folder that holds one, is refused as `protected`.

For a path from a variable, see "Calls with a variable" (above). A path that the guard
cannot know is refused, also the arguments of `xargs`,
a path after `cd "$D"`, and a list of names from a file, as in `tar --files-from`
(`TestGuardRemovalOfBuiltPath`). So is a list of names from the input, as in `zip -@`
(`TestGuardRemovalFormsAgreeWithBash`). Three forms pass:

- `rm -f "/tmp/x/$f"`: only the part after a start in an own place is unknown, and no
  `..` follows.
- `D=$(mktemp -d); rm -f "$D/x"; rmdir "$D"`: only `$(mktemp)` with no argument but `-d`,
  `-q` and one fixed template with an absolute path counts.
- `D=/tmp/x; rm -f -- "${D:?}/a"`: `rm` reads `"${D:?}"` as `"$D"`, also with no `-r`, when
  bash surely sets the variable (see **A recursive `rm`**).

A brace that adds to the name of a variable is refused for each removal
(`TestGuardRemovalOfBuiltPath`). bash expands
braces before variables, so `rm -f $D{a,b}/*` names `$Da` and `$Db`, and with no value it
names `/*`. `${D}{a,b}`, `"$D"{a,b}` and `mv $F{,.bak}` pass, because the name ends there.

For a removal, a variable gets its sure text from `D=<text>` and not from `export D=<text>`. When `$f` is
empty, `mv "<worktree>/$f" x` moves the worktree. So for `mv` and `zip`, the start itself
must be in an own place too. For `find`, `rsync` and `tar` no such path passes,
because the unknown part can also be a link (`TestGuardEmptyValueNamesTheFolder`
runs each program with an empty value).

For `tar --remove-files`, the folder of one `-C` is the folder of the names after it, and
is no path that goes (`TestGuardTarFoldersAgreeWithBash`). The guard does not know the
paths with more than one such folder, with a `C` in a first word with no dash, or with
`--add-file`. It refuses each `tar` in a call that sets `TAR_OPTIONS`, because this
variable can add `--remove-files` (`TestGuardRemovalFormsAgreeWithBash`).

**Not covered by `removal`** (`TestGuardRemovalNotCovered` runs each line that
starts with a command, next to a repository `../repo`):

- `printf 'rm -f ../repo/f\n' >s.sh; sh s.sh`: a script or `make`.
- `python3 -c 'import os; os.remove("../repo/f")'`: an interpreter, and each other
  program that the list above does not have, such as `busybox rm`.
- `flock l rm -f ../repo/f`: a wrapper that is not on the closed list.
- `ln -s "$PWD/../repo" /tmp/x/l; rm -f /tmp/x/l/f`: a link in an own place that the
  same call makes.
- `read -r f <<<../../proj/repo/f; rm -f "/tmp/x/$f"`: a value that the guard does not know
  (see **Values that the guard does not know**), with `..`, or one that names
  `.git` or a protected file.
- `(cd ../repo && true || cd /tmp/x/; rm -f f)`: the guard takes the last `cd` before
  the removal as its folder, also when that `cd` does not run or fails.
- `(cd ../repo; cd /tmp/x/ | true; rm -f f)`: the same for a `cd` in a pipe.
- `(f() { cd "$OLDPWD/../repo"; }; cd /tmp/x/; f; rm -f f)`: the same for a `cd` in a function.
- `IFS=:; F=/tmp/x/a:../repo/f; rm -f $F`: the same.
- `D=/tmp/x/; printf -vD ../repo/; rm -f "${D}f"`: a variable whose name is part of an
  option.
- `mkdir -p /tmp/x/e; rsync -aM--delete /tmp/x/e/ ../repo/`: an option for the other side
  of `rsync`.
- A `tar` when the environment already holds a `TAR_OPTIONS` with `--remove-files`.
- `echo y >../repo/f`: a write over a file.
- `gzip ../repo/f`: a compressor. The content is in a new file.

These gaps have no line in the list. A variable that the call sets counts as set for an
`rm` with no `-r`, and for `mv`, `unlink`, `rmdir`, `tar --remove-files`,
`tar --recursive-unlink`, `zip -m`, `rsync --remove-source-files` and `rsync --force`, when it
is not written as `"${D:?}"`, also when it has no value then (`B-266`). Each form here
gives each of these commands a path right below `/`
(`TestGuardPlainRemovalOfLostVariable`):

- bash skips the assignment: `false && D=/tmp/x; rm -f "$D"/*`,
- bash runs the assignment in another shell, as a list that `&` ends, a part of a pipe or a
  subshell: `D=/tmp/x && true & wait; rm -f "$D"/*`,
  `D=$(mktemp -d) && true & wait; rm -f "$D"/*`, `D=/tmp/x | rm -f "$D"/*` and
  `(D=/tmp/x); rm -f "$D"/*`,
- the assignment is only for one other command: `D=/tmp/x true; rm -f "$D"/*`,
- the `rm` comes before the assignment: `rm -f "$D"/*; D=/tmp/x`,
- a builtin of the call takes the value away: `D=/tmp/x; unset {D,Q}; rm -f "$D"/*`.

An `rm` with `-r` or `"${D:?}"` is stricter, and refuses each of them. A `mktemp` that
fails leaves its variable empty, so `rm -f "$D/x"` names `/x`. A `coordinator` can remove a
file of an open task.

**Reads of secrets.** The rule `secret-read` holds for each member, also one
with no git class, and so do the next two rules. A secret is
`/proc/<x>/environ` and `/proc/<x>/task/<y>/environ`, for each `<x>`, also
`self` and `thread-self`, and each file with the name `.credentials.json`,
which holds the login of Claude Code. The environment of the team core holds
the token of the members.

| What | Refused | Not refused |
|---|---|---|
| `Read` and `Grep` | a path that is a secret, also through a link; `Grep` in a folder that holds a secret at any depth, such as `/proc` or the home folder | `Glob`, which prints names only |
| A word of a call, the file of a `<`, and the part of a word after an option letter, `=`, `@`, `<`, `,` and `:` | it names a secret after links and `..` are resolved (rules S1 and S2). For the login file, a literal word must name a file that exists | a path whose last part starts with a text that the guard does not know (`cat "$f"`, `cat "$D/$f.json"`), but for the environment of a process |
| `grep` with `-r`, `-R`, `-d recurse` or `--directories=recurse`, and `rg` | a folder that holds a secret at any depth, a folder behind an unknown variable whose text ends in `/.claude` (`TestGuardSecretRead`), and no folder when the working folder holds one | another folder, such as `projects/` with the transcripts |
| `find` | `-exec` and its forms, and a call with `xargs`, below such a folder | a `-name` that matches no secret; `find` alone, which prints names |
| `cd` | as the only command of its call, a folder `/proc/<x>`. In a subshell, the guard reads the words after the `cd` in its folder | each other folder |
| `ps` | an `e` in an option group with no dash (`ps e`, `ps auxe`), and `-E` of macOS | `ps -e`, `ps -ef`, `ps aux`, `ps -o etime` |
| `echo`, `printf`, `ls`, `stat`, `test`, `git` without `--no-index`, and the pattern of `grep` | nothing | a text with the name of a secret |

Two rules say which text of a call names a path:

- **S1, each word.** The rule looks at each word of a call, also at the words
  of a wrapper (`xargs -a <file>`), and not at the words of `echo` and the other
  programs of the last row. An option `-C`, `--chdir` or `--directory` of a
  program counts as a `cd` for the words of its command: `tar -C <folder>`,
  `env --chdir=<folder>`. The rule `parse` refuses a command whose options name
  more than 64 folders, because the guard looks at each word in each folder, and
  a call with 200 options `-C` ran past its time limit. Each option counts for
  each folder that it can start in: the folder of the shell, each `cd` before it,
  and the option before it. So 32 options `-C` pass and 33 are refused in a call
  with no `cd`. A text of more than 4096 characters is no path, because
  the system opens none.
- **S2, any text.** A glob, an escape or an expansion that the guard does not
  read as bash does counts as any text. The guard expands braces with commas, and reads the
  escapes of `$'...'`. "Calls with a variable" (above) says which values of a variable it reads.

  Any text can name a secret. So `/proc/$p/environ`, `"$D/.credentials.json"` and
  `~/.claude/.cred*` are refused (`TestGuardSecretRead`). In a folder that the guard
  knows, it looks which files the pattern can name: `jq ".$key" package.json`
  passes in a folder with no login file.

`TestGuardSecretFormsAgreeWithBash` makes its forms from these two rules.

**Not covered by `secret-read`** (`TestGuardSecretReadAgreesWithBash` runs each
line that starts with a command, and many forms more, with a made-up secret). A line with a variable has a value that the
guard does not know, and the list **Values that the guard does not know** says why:

- `read -r p <<< ~/.claude/.credentials.json; cat "$p"`: a variable.
- `IFS=+; p=/dev/null+$HOME/.claude/.credentials.json; cat $p`: a variable.
- `a=(~/.claude/.credentials.json); cat "${a[0]}"`: a variable.
- `p=/proc/self/environX; cat "${p%X}"`: a variable.
- `echo ~/.claude/.credentials.json | xargs cat`: a name that another program
  prints.
- `cat $(echo /proc/self/environ)`: the same in a substitution.
- `G="$HOME/.claude/.cred*"; cat $G`: a variable.
- `Da=/proc/self/environ; cat $D{a,b}`: a variable.
- `trap 'cat /proc/self/environ' EXIT`: a command in a quoted text, which a
  program such as `trap`, `script -c` or `flock -c` runs. Such a text can also be
  a commit message or a report that only names the file.
- `tar cf - ~/.claude`: a copy of the whole folder.
- `cp -r ~/.claude x; cat x/.credentials.json`: the same with `cp`.
- `ln -s ~/.claude y; cat y/.credentials.json`: a link to the whole folder.
- `diff -rN ~/.claude docs`: a program other than a search that reads a whole
  folder.
- `python3 -c 'print(open("/proc/self/environ").read())'`: each program that
  reads a file which its script names.
- `echo x | sed 'r /proc/self/environ'`: the same with `sed`.
- `awk 'BEGIN { while ((getline l < "/proc/self/environ") > 0) print l }'`: the
  same with `awk`.
- `git diff --no-index docs ~/.claude`: a `git` command that prints a
  file.
- `env`: the variables of the member itself. The token is not among them.
- An MCP tool.

**The session environment.** The rule `environment` holds for each member. The
environment of a session can hold a login, and a file of it can go into an
archive or a commit. The rule refuses `env` with no command, `printenv` with no
name, `set` with no argument, and `export`, `declare` and `typeset` with no name,
when the output reaches a file. An option of `declare` such as `-g` or `+a` leaves the
output as it is, so the form counts. Without `-x`, an option such as `-r` or `-a` picks
other variables, and `-f` and `-F` pick functions, so such a form passes
(`TestGuardEnvironmentFormsAgreeWithBash`). The output can reach a file in these ways:

- a redirection of the command, or of a group or a loop around it;
- an `exec >f` before it, or a descriptor such as `>&3`;
- a pipe or a substitution to a command that is not known to write no file, also in a group
  or a loop: `while read -r l; do echo "$l" >>f; done < <(env)`.

`/dev/null`, the terminal and the descriptors 0 to 2 are no files, and each
other path below `/dev/` is one: `/dev/shm` holds files. Descriptors 0 and 2 count as
a file when any redirection of the call sends one of them into a file, as in
`{ env >&2; } 2>f`. The guard does not follow the order of the redirections, so it also
refuses some calls that only show the dump, such as `env 2>f >&0`. `env -u X` and `env X=1`
print the rest, so they count. Named variables, `env -i` and a dump that is only
shown pass. A filter after a dump counts as a dump, also when it drops each value
(`env | cut -d= -f1 >f`): a list of the filters that do has no end. For the names
alone, use `compgen -e`.

**Not covered by `environment`** (`TestGuardEnvironmentFormsAgreeWithBash` runs
each line that starts with a command, and `TestGuardGitMessageDump` the last one):

- `X=$(env); echo "$X" >f`: a variable that holds the dump. The same holds for `read` and
  for the descriptors of a `coproc`.
- `f() { env; }; f >f`: a shell function.
- `python3 -c 'import os; print(dict(os.environ))' >f`: an interpreter, a script, and a
  program that runs another one, such as `busybox env` and `script -c env`.
- `env | sed 'w f'`: a filter that writes a file from its own script.
- `jq -n env >f`: a program that prints it in its own way.
- `jq -n '$ENV' >f`: the same.
- `awk 'BEGIN { for (k in ENVIRON) print ENVIRON[k] }' >f`: the same.
- `make -pn -f /dev/null >f`: the same.
- For a member with no git class, `git filter-branch --msg-filter 'env'`: the dump goes
  into the message of a commit, and into no file. For each other member, `git-shared`
  refuses it.

**Writes of the git config.** In a linked worktree, `git config` writes the
config of the main checkout, and a value there can name a program that the
next git command of the user runs. A hook runs in the same way. So the rule
`git-config` refuses:

| Form | Refused | Not refused |
|---|---|---|
| `git config` with a word for an action | each one but `get` and `list` | `get`, `list` |
| `git config` with an option for an action | `--add`, `--replace-all`, `--unset`, `--unset-all`, `--rename-section`, `--remove-section`, `--edit`, `-e`, also shortened | `--list`, `-l`, `--get` and each `--get-*` |
| `git config` with neither | two or more words | one word with a dot, which is a read, or none |
| `git remote` | `add`, `set-url`, `rename`, `remove`, `rm`, `set-branches` | none, `-v`, `show`, `get-url`, `prune`, `update`, `set-head` |
| `git init` | in a repository that exists (rule C) | in a new folder |

The place of the config (`--global`, `--file` and so on) does not change the
decision. An action of `git config` that the guard does not know is refused.
To set up a throwaway repository, a member puts the git commands into a script
file and runs it.

Three rules say where the guard looks:

- **A, each place of a call.** A git command of the table is refused at each
  place of a call: as a command, as the words of a program that does not only
  read (`flock <file> git config a.b c`), and in the text of a quoted word that
  such a program can run (`git rebase --exec 'git config a.b c'`). A continued line in
  such a text counts as bash reads it (`TestGuardQuotedLinesAgreeWithBash`). The programs
  that only read or print their words are the list `ONLY_READ` of the guard
  script, for example `echo` and `grep`. The words of `git commit`,
  `git log` and the other commands of `GIT_TEXTS` are texts too, and so is the
  quoted text of the programs of `OTHER_TEXTS`, such as `gh`. A program on no list
  counts as one that runs its words, so no list of wrappers decides. Behind such
  a program, the guard does not ask what the next program does with its words:
  `flock <file> cat .git/config` is refused too (rule B). `awk` with the option
  `-i` does not only read, because a library such as `inplace` writes the file.
- **B, a program that names the file.** A program that is not known to only read
  may not name the config of a repository or of the user, or a hook, also as the value of
  an option and in a quoted text: `sort -o .git/config x`. For `cp`, `ln`,
  `install` and `truncate`, only the destination counts, and for `mv` each path.
  For `git config` and the commands of `GIT_TEXTS`, only a call with `--output`
  counts. A path from a variable counts when the guard knows its value ("Calls with a variable", above),
  and when its text still names the file, as in `tee "$D/.git/config"`
  (`TestGuardVariableNames`).
  `cp` or `rsync` of a folder with a `.git`, or of a `.git`, over or into a
  repository that exists is refused. The refusal has the name `protected`.
- **C, `git init`.** It is refused when its folder is a repository already, or a
  worktree of one, whatever its options and variables are: a template, which a
  config, a variable or an option can name, writes hooks. The folder with a
  `.git`, a bare repository and a `.git` are repositories, also as the value of
  `--separate-git-dir`, `--git-dir` and `GIT_DIR`. A `git init` that git itself
  runs, as in `git bisect run`, is always refused, because git gives it its own
  repository. The guard uses the folder of the last `cd` of the subshell or of
  the quoted text. For a folder from a variable, see "Calls with a variable" (above).

`TestGuardGitFormsAgreeWithGit` makes its forms from these three rules, with
programs that no list has.

**Not covered by `git-config`** (`TestGuardGitConfigAgreesWithGit` runs each
line and compares the files). The first kind is a git command that writes keys of
git itself: one that records the upstream of a branch, a remote, a filter or a
submodule, or turns on a sparse checkout. `TestGuardGitConfigListNamesNoProgram`
checks that none of these lines writes a key that can name a program:

- `git checkout -q --track -b n1 origin/main`
- `git switch -q -c n1 origin/main`
- `git branch -u origin/main`
- `git branch --unset-upstream follows`
- `git branch -d follows`
- `git branch -m follows renamed`
- `git branch -M follows forced`
- `git branch -c follows copied`
- `git branch n2 origin/main`
- `git branch --track n3 origin/main`
- `git checkout -q -b n4 origin/main`
- `git push -q -u origin wt`
- `git fetch --set-upstream origin main`
- `git pull -q --set-upstream origin main`
- `git worktree add -q -b n1 ../n1 origin/main`
- `git branch --edit-description`
- `git fetch -q --filter=blob:none origin`
- `git sparse-checkout set docs`
- `git sparse-checkout init`
- `git sparse-checkout disable`
- `git submodule init`
- `git submodule add ../sub new`
- `git submodule update --init`
- `git maintenance register`: also `~/.gitconfig`, with the path of the
  repository.
- `git maintenance start --scheduler=crontab`: the same.

The other kinds can write each key and each hook:

- `printf 'git config a.b c\n' >s.sh; sh s.sh`: a script that a member runs.
- `python3 -c 'open("../repo/.git/config", "a").write("[x]\n")'`: a program
  of `OTHER_TEXTS` whose script names the file or runs git.
- `sed -n 'w ../repo/.git/config' f.cfg`: the same with `sed`.
- `awk 'BEGIN { print "x" >"../repo/.git/config" }'`: the same with `awk`.
- `read -r f <<< config; echo x >../repo/.git/$f`: a path from a variable
  whose value the guard does not know (see **Values that the guard does not know**), or
  from a program. So is such a folder of a `git init`.
- `Da=../repo/.git/config; echo x | tee $D{a,b}`: a brace behind the name of a
  variable (see **Values that the guard does not know**).
- `echo a.b c | xargs git config`: words that another program prints.
- `tar cf - -C ../other .git | tar xf - -C ../repo`: a copy of a whole folder
  with another program than `cp` and `rsync`.
- `ln -s ../repo/.git g; cp f.cfg g/config`: a link to a whole folder that the
  same call makes.
- `GIT_EDITOR='git config a.b c; true' git commit -q --allow-empty`: a command in
  the value of a variable.
- `git -c alias.w='config a.b c' w`: an alias, for a member with no git class. For each
  other member, `git-shared` refuses it.

**herdr.** herdr checks no client, so a member that runs it can type into
another member. The rule `hc` refuses:

- the programs `hc`, `herdr`, `herdr-core` and `herdr-app`, also by a path;
- `agent-team` with `start`, `stop`, `hc`, `judge` or `status`, or with a command that a
  variable or a substitution builds (`TestGuardHC`). `judge` is there because `judge ask` and
  `judge serve` can start `claude`, which the rule `claude` refuses. With `-h` or `--help` as the first word
  after the command it passes, because it only prints the usage, and so does
  `agent-team help <command>`. The other forms of [the help](#10-commands) are
  refused: `-help`, and a flag after an argument, as in `agent-team stop x --help`;
- a change of an `HC_*` variable: an assignment, `export`, `declare`, `typeset`,
  `readonly`, `local` and `unset`, and `env` with an assignment or `-u`. For a name from
  a variable, see "Calls with a variable" (above).
  The start `HC_` of a name is enough: `export HC_$n=x` is refused for each `n` (`TestGuardVariableNames`). Without
  `HC_SESSION`, a script of the member would reach the default core of the user.

A read such as `echo $HC_SESSION`, `printenv HC_SESSION` and `command -v hc` passes.
`declare -p` and `unset -f` with the variable count as a change too, although they change
nothing: a rule that reads the options of each of these commands is one more place for a
mistake, and `echo` and `printenv` do the same job.

**Not covered by `hc`** (`TestGuardHC` has each line). The lines name kinds that are
known, and not all. The rule stops a mistake and is no boundary, so the list does not
have to be complete:

- `env -i sh script.sh`
- `read -r HC_SESSION <<< x; sh script.sh`
- `printf -v HC_SESSION x; sh script.sh`
- `for HC_SESSION in x; do sh script.sh; done`
- `: $((HC_SESSION=1)); sh script.sh`
- `go run ./cmd/agent-team hc x -- ls`
- `trap 'hc ls' EXIT`
- `alias c='hc ls'`: a later line `c` runs it.
- `declare -n r=HC_SESSION; r=x`
- `n=$(echo HC_SESSION); export $n=x`: a name that only bash knows.
- `unset H{B..D}_SESSION`: a brace that counts.
- `Da=HC_SESSION; unset $D{a,b}`: a brace behind the name of a variable
  (see **Values that the guard does not know**).

**Claude Code.** A command such as `claude mcp add -s user` writes a program into a
Claude config, and a later session starts it. The rule `protected` sees only a direct
write of these files. So the rule `claude`
([ADR 0060](90-decisions/0060-no-claude-in-a-member.md)) refuses:

- the program `claude`, also by a path, behind a wrapper of the guard and behind `-exec`
  of `find`. Only `claude --version` passes, with that one literal argument: `xargs`
  adds arguments that the guard does not see, so `xargs claude --version` is refused;
- a change of `CLAUDE_CONFIG_DIR`, in the forms that the rule `hc` refuses for an `HC_*`
  variable, so also `declare -p` and `unset -f` with it. Its removal counts too: with no
  value, `claude` uses the config of the user.

The reason tells the member to ask the user, through the lead, to run the command. A read
such as `echo $CLAUDE_CONFIG_DIR`, `printenv CLAUDE_CONFIG_DIR` and `command -v claude` passes, and so does a command
that only names `claude`, such as `go test ./internal/claude`.

**Not covered by `claude`** (`TestGuardClaude` has each line). As for `hc`, the lines name
kinds that are known, and not all:

- `/x/share/claude/versions/2.1.358 mcp list`: the program by the path of its version file.
- `sh script.sh`: a script that calls it.
- `ln -s /x/bin/claude c; ./c mcp list`: a link or a copy with another name.
- `flock lock claude mcp list`: a wrapper that is not on the list.
- `env -i sh script.sh`
- `read -r CLAUDE_CONFIG_DIR <<< x; sh script.sh`
- `printf -v CLAUDE_CONFIG_DIR x; sh script.sh`
- `for CLAUDE_CONFIG_DIR in x; do sh script.sh; done`
- `: $((CLAUDE_CONFIG_DIR=1)); sh script.sh`
- `trap 'claude mcp list' EXIT`
- `alias c='claude mcp list'`: a later line `c` runs it.
- `declare -n r=CLAUDE_CONFIG_DIR; r=x`
- `n=$(echo CLAUDE_CONFIG_DIR); export $n=x`: a name that only bash knows.
- `unset CLAUDE_CONFIG_DI{Q..S}`: a brace that counts.
- `Da=CLAUDE_CONFIG_DIR; unset $D{a,b}`: a brace behind the name of a variable
  (see **Values that the guard does not know**).

**Protected files.** The guard refuses a `Write`, `Edit` or `NotebookEdit`,
a redirection or `tee`, the destination of `cp`, `mv`, `ln`, `install` or
`truncate` (below), and a removal (**Removals**), on:

- the session folder of the team;
- `.claude/settings.json` and `.claude/settings.local.json` of the project
  root and of each worktree of the work root;
- the refusal logs and the records of a `cd`;
- the folders that `CLAUDE_CONFIG_DIR` (the config of the session, from `agent-team start`) and
  `AGENT_TEAM_USER_CLAUDE_DIR` (the config of the user) name, and `claude/` in the state folder of the team, which
  holds the configs of all its sessions, each with its files
  ([ADR 0053](90-decisions/0053-start-and-stop.md)). A member can read them;
- `config`, `config.worktree` and each file below `hooks/` in a `.git` folder,
  `~/.gitconfig` and `~/.config/git/`.

The session folder of another team of the project is not protected. The guard
reads both Claude variables from its own environment at each call, so the build
output does not depend on the environment of the user (section 2). An empty or
unset value adds nothing: the deny rules of the core persona `claude` name the
default folder `~/.claude`. A relative value is resolved against the start
folder of the member. The guard compares resolved paths as text, so a link
does not get around it, and a glob character has no effect. A persona `env`
that sets a variable changes what the member gets, and so what the guard
protects.

The guard checks the path of a redirection or `tee` only when it knows the
path. A path with a part that it does not know, from a variable, a substitution or a brace expansion, is not
checked, for each protected file above but the config and the hooks of git (rule B). "Calls with a
variable" says which values it knows. The file tools check each
path, because their input has the path as text.

The guard checks a relative path in the folder of the shell, and in the folder of
each `cd` before it in the same subshell or substitution, because a `cd` can fail.
It reads the folder of a `cd` from the folder of the `cd` before it. So
`(cd .claude && echo x > settings.json)` is refused in the project root. For a folder
from a variable, see "Calls with a variable" (above). The guard skips a
folder that it does not know.
`TestGuardProtectedFormsAgreeWithBash` compares each kind of file and each way of
a write with what bash writes.

For `cp`, `mv`, `ln`, `install` and `truncate` the guard reads the options that
take a value (`-t` and `--target-directory`, or a short form of it, `-S`, `-s`
and `-r`, for example) and checks the same paths as for a redirection:

- the last operand, or the value of `-t` or `--target-directory`, when it is a
  protected file or below a protected folder;
- when that destination is a folder (the value of `-t`, a path that ends in
  `/`, or a folder that exists), each file that a source would make in it, by
  the name of the source: `cp refusals-x.log '<state>/'` is refused;
- each file operand of `truncate`, except the value of `-r`, which it only
  reads.

A source is only read, so `cp '<state>/refusals-x.log' /tmp/y` passes. This
holds for a hard link too: `ln <file> <name>` without `-s`, `cp -l` and
`cp --link` of a protected file pass, and a later write through the new name
changes the protected file. A destination that the guard does not know is not checked, but for
rule B, and neither is a source that it does not know when the destination is a folder. A folder that holds a protected file deeper down is not protected
(`cp -r <folder> <project root>/`).

**Fail closed.** The command of each generated hook sets its end before it starts `python3`:

```text
trap '<end>' EXIT; command -p python3 -I '<script>' && trap - EXIT || { <make the folder of the log>; <take the time>; }
```

`<end>` holds the line of the log, the message `<member>: the <hook> could not run` on
standard error, and `exit 2`. When `python3` does not end with 0, the shell prints that the
hook could not run, and exits 2. So a missing script, a crash, a missing `python3` and a
system with no free process block the call. The settings entry of each hook has
`"onFailure": "block"`, which needs Claude Code 2.1.295 or later
([hooks reference](https://code.claude.com/docs/en/hooks)). With it, Claude Code also
blocks the call when the shell cannot start, when the command ends with a status other
than 0 and 2, and when the hook runs past its timeout
([facts K19](10-research/20-orchestrator-facts.md#3-claude-code)). When `sh` is zsh and no
process is free, the trap does not run, and this setting blocks the call.
[ADR 0066](90-decisions/0066-the-end-of-a-generated-hook.md) has the reason of each part.

`command -p` looks `python3` up in the default `PATH` of the system, so another `python3`
that is first on the `PATH` of the member does not run. On macOS, `/usr/bin/python3` needs
the Command Line Tools (from memory). The settings give each hook a timeout of 30 seconds,
and each script ends itself after 10 seconds, so that the log gets its line.
The guard then refuses the call with the rule `parse` and the
reason "it takes too long to judge", also in the log
(`TestGuardTooLongHasReason`). Python cannot do this inside one long call of a
function that is written in C. For such a call, and when the guard cannot write
its answer, it ends with no answer, at the latest 4 seconds later
(`TestGuardEndsWithNoAnswer`). The `SendMessage` hook always ends with no
answer after its 10 seconds. The command turns an end with no answer into exit
status 2. The [plan](80-development/plans/2026-12-29-guard-variables-plan.md#16-the-end-after-10-seconds)
has the reasons. The command uses no `timeout` program, which macOS does not have without GNU coreutils (from
memory). The scripts use only the standard library and are written for Python
3.9. The `SendMessage` hook has the same command form and the same log.

**Refusal log.** Each refusal of the guard and of the `SendMessage` hook adds
one line of JSON to `.agent-team/state/<team>/refusals-<member>.log`, one
file for each member. The fields are `time` (UTC), `member` (the session name,
which names the run), `tool`, `rule`, `reason` and `input`: the first 100
characters of the command, of the file path or of the recipient, with the
value of each `NAME=value` assignment masked. A reason that names the target
of a `cd` masks it the same way. A script writes the line with one append and
creates the file with mode 0600. When it cannot write the log, it still
refuses the call and says so in the reason. The rule `recipient` is a refusal
of the `SendMessage` hook. The rule `run` is a hook whose `python3` did not end with 0, or,
in bash, a hook whose shell a signal such as TERM ended. The command of the hook writes that
line, with an empty `tool` and `input`.
Its `time` is empty when `date` did not run, for example because no process is free. A hook
can also fail with no line, for example when the shell cannot start, when it cannot write
the log, when KILL ends the shell, or when TERM ends it in dash.
`.gitignore` of the project leaves out `state/`. The lead reads the logs for
the run report and the process steward for an improve step. A run counts the
lines of its members by rule, for example
`grep -c '"rule": "git-folder"' .agent-team/state/<team>/refusals-*.log`. A
deny rule of Claude Code refuses a call before the hook, so such a refusal is
not in the log.

**Denied tools.** The build adds these tools to the deny list of each member,
as it adds `ListAgents`: `mcp__claude-in-chrome`, `SavePlugin`, `Artifact`,
`ArtifactCheck`, `ArtifactComments`, `ArtifactData`, `PushNotification`,
`RemoteTrigger`, `CronCreate`, `CronDelete`, `CronList`, `DesignSync`,
`SendToProject` and `SendToProjectContext`. Each of them acts outside the team
or outlives the run. No persona can remove them. `WebSearch` and `WebFetch`
stay. The build passes no `--no-chrome`: a probe at the next start of a team
shows whether the deny rule leaves the instructions or the skill of the
`claude-in-chrome` server in the prompt ([backlog](80-development/40-backlog.md)).

**What the guard does not see.**

These forms are out of scope for the shells and wrappers of the guard, and the
guard never chases them. A form of them that passes is not a defect:

- A wrapper that is not on the list, such as `ionice`, `flock`, `chrt`,
  `taskset`, `trap` and `watch`.
- Another interpreter, such as `python -c`, `perl -e` and `node -e`.
- `eval`, and a command or a path that a variable or an expansion builds, when the guard does not
  know the value ("Calls with a variable"). The
  guard refuses `eval`, a program name that a variable builds, and a
  destructive command on a built path, but for a recursive `rm` whose path it
  surely knows. Each refusal stays; a form of the item that passes is not a
  defect.
- An alias, and a function.
- A script that the member wrote and then runs.
- A change of the environment, such as `export GIT_DIR`.
- A hard link or a copy of a protected file (`B-184`).

The review of the `auto` mode is the backstop for each of them. A form is
added to the scope only on evidence (see **Scope of the shells and
wrappers**). The items below give the detail of these forms and the other
limits of the guard:

- A script that the member runs, also one that it wrote in this task:
  `sh <file>`, `source <file>` and `./<file>`. A member writes a script and
  runs it as a documented step, so these stay open.
- A program that an interpreter runs, such as `python3 -c`, `perl -e` or
  `awk`, a target of `make` and a script of `npm`, and what a program runs by
  itself, such as a git hook or `core.fsmonitor`.
- For the rule `task-read`: a path that the guard does not know, from a variable, a substitution or a brace
  expansion (a glob is expanded, which is a ruling of the guard), `$(<file)`,
  and a `cat` that `find -exec` runs. Another command that shows a task file,
  such as `head`, `tail`, `awk` or `grep`, passes by decision (see **Task
  files**).
- A script file of a shell that the guard does not know (`bash "$f"`), and a link to
  the standard input as a script file. The guard reads the path as written,
  with no link followed.
- A program outside the lists of **How the guard reads a command** that runs
  its arguments, such as `ionice`, `chrt`, `taskset`, `flock`, `parallel` and
  `busybox`. The guard takes it as the program of the command, so the rules
  for git, `rm` and the shells do not read what follows:
  `ionice git -C '<folder>' status` and `flock <file> rm -rf "$D"` pass.
- An option of `sudo` after its assignments. The guard reads the options of
  `sudo` before its assignments only, so `sudo X=1 -u root rm -rf "$D"` passes.
  Whether `sudo` reads an option there is not probed (backlog). The options
  of `nice`, `stdbuf` and `xargs` stop at the program (checked with `echo`).
- A string that a program runs as a command, with `trap`, `watch`, `flock -c`,
  `busybox sh -c` or a shell outside the list, such as `fish -c`.
- An exported `GIT_DIR` or `GIT_WORK_TREE`. After
  `export GIT_DIR='<folder>/.git'; git status` the call passes, and
  `GIT_DIR='<folder>/.git' git status` is refused as a variable before git.
- A redirection, `tee`, or destination of `cp`, `mv`, `ln`, `install` or
  `truncate` whose path the guard does not know, for each protected file but the ones that
  rule B counts (**Protected files**). The same holds for a relative path after a
  `cd` into a folder that the guard does not know, after a `cd` with no folder, and
  after a second `cd` when the first one fails:
  `(cd none; cd .claude && echo x > settings.json)`. It holds for the folder of a
  wrapper too: `env -C .claude tee settings.json`. It also holds for a `cd` with a brace
  behind the name of a variable (see **Values that the guard does not know**):
  `Da=.claude; (cd $D{a,b} && echo x > settings.json)`.
- A program other than these that writes a protected file itself, such as
  `dd of=`, `rsync`, `tar`, `patch` or an interpreter. A removal of a protected
  file is refused (**Removals**).
- A hard link to a protected file: `ln <file> <name>` without `-s`, `cp -l` and
  `cp --link` pass, because the guard reads a source as only read. A write
  through the new name changes the protected file, and `real()` cannot find
  the file from the new name.
- An alias or a function that the shell of the member gets from the profile of the
  user, and an alias of git for a member with no git class.
- For each rule with a list "Not covered by": what a script, `make`, a test or an
  interpreter does that a member starts, and the forms that the list names.
- An option or a setting of git that does the work of a refused command, such
  as `--autostash`, `rebase.autoStash` or a `push` refspec in the config of
  the repository.
- A `cd` that bash finds through `CDPATH`.
- An MCP tool, and `PowerShell`.
- A rewrite of the command by another `PreToolUse` hook: the guard gets the
  call as the model wrote it, and the rewritten command runs
  ([facts K16](10-research/20-orchestrator-facts.md#3-claude-code)).
  No plugin of the core capabilities has such a hook today. A settings file of
  the project can add one.
- `disableAllHooks` set before the launch, and managed settings, which can
  turn off each hook ([facts K9](10-research/20-orchestrator-facts.md#3-claude-code)).
- A persona `env` that sets `TMPDIR` or `HOME` changes the folders that the
  guard trusts and protects
  ([backlog](80-development/40-backlog.md)).
- On a file system that ignores case, a path with another case can name a
  protected file or folder ([backlog](80-development/40-backlog.md)).

A call of the guard used 50 ms of CPU time for a short command, 52 ms for a
command of 1400 characters, 47 ms for one with braces and globs, and 52 ms for one with a loop and three
variables (100 runs each, Linux, Python 3.14, load 16 on 24 CPUs). Python starts and compiles the script at each call.
The values of the variables add 1.73 seconds of CPU time or less to each call that passes and that we found (**Limits on the
values**). This is the median of 30 runs of the slowest one on this machine, with a load of 12 to 18. One run can take more than 2 seconds. A call
with a loop that no step counts can take longer, up to the 10 seconds of the guard (**Fail closed**).

### 9.2 `launch`

A POSIX shell script that:

1. Sets the variables that `agent-team start` hands over in
   `AGENT_TEAM_MEMBER_ENV` ([section 7.2](#72-project-files)), and fails when
   that variable is not set or empty.
   Then, when the team has a work folder (`Team.WorkRoot`, not empty), runs
   `mkdir -p -- <work root> || exit 1` with the path shell-quoted, so that
   the folder exists before Claude starts, and the script stops when
   `mkdir` fails. A team without a work folder has no such line.
2. Exports `DISABLE_AUTOUPDATER=1`, then the other variables sorted by
   name: `CLAUDE_CODE_DISABLE_AUTO_MEMORY=1` and the four `GIT_CONFIG_*`
   variables (section 9.1) and the `env` of
   the capabilities and of the persona. Where both set a variable, the
   persona value is used, except for a variable of a core tool (section
   7.7). Each `env` key must be a shell variable name (a
   letter or `_`, then letters, digits or `_`), or the build fails.
   Then it exports `HC_SESSION`, the private herdr name of
   the member, which is the name of its Claude session.
3. `exec`s the provider command with every argument from 9.1, through
   `env -u <name>` for each other variable of its environment. It keeps only
   the variables of steps 1 and 2 and the five of the terminal (section 7.2).
   So the member has no other variable of herdr, and `hc` in a script of
   a member never reaches the core of the team
   ([ADR 0053](90-decisions/0053-start-and-stop.md)). The arguments of `env`
   have names and no values, because each user of the machine can read them.
   For a member with TokenEconomizer, it first starts
   [the service of the judge](#the-judge-of-the-loop-guard).

Its only input is its environment. It has the same effect every time it runs.

#### The judge of the loop guard

The loop guard of TokenEconomizer asks a small model if a turn is stuck. It runs `claude` in a hook, and Claude Code
gives no login to a hook. So a member whose capabilities have `core:tokeneconomizer` gets the folder `judge/`
([ADR 0062](90-decisions/0062-a-login-for-the-judge.md) has the reasons and the limits):

| Entry | What it is |
|---|---|
| `judge/` | The build makes it with the mode `0700`, so no other user reaches an entry. |
| `bin/claude` | The stand-in, from the build. It gives its arguments and its input to `agent-team judge ask`. |
| `log` | The launch script makes it. It has a line for each start, each end and each call, and no text of a call. |
| `socket` | The service listens there. Its mode is `0600`. |
| `call-<random>/` | The files of one call: an empty config folder and an empty list of MCP servers. The service makes them new for each call, and removes them. |

The end of the launch script does this:

1. It finds the path of `claude` on the `PATH`. The member and the service run this path, and not the stand-in.
2. It starts `agent-team judge serve` in the background, from the path in `AGENT_TEAM_PROGRAM`, with the variables of the
   member. The service has the token. Its parent is the shell, which then becomes the member and keeps its PID. The
   service ends when that process ends.
3. It puts `judge/bin` first on the `PATH`, puts the path of its `claude` into `AGENT_TEAM_CLAUDE_TRIED`, and starts the
   member.

The script turns the judge off when it finds no token, no usable path of `claude` or no usable path of `agent-team`. It then
leaves out steps 2 and 3, writes the reason to the log, and gives `env` the name `claude` and not a path. So the member starts
as one with no judge, and there is no stand-in. In each other case the judge is on: the script starts the service, or
tries to, also when the service then gives no answer. The rest of this section is about a member with the judge on, but where
it names another case.

The `claude` of a user can be a wrapper that looks for the next `claude` on the `PATH`. It then finds the stand-in. A hook
and a Bash command of a member have no token, so a stand-in that has one does not run for a hook. It becomes the next `claude`
on the `PATH`, with the same arguments and the same PID. It passes over itself and each `claude` in
`AGENT_TEAM_CLAUDE_TRIED`, and adds the one that it runs. So the search ends. A `claude` that is a text with no `#!` line runs
by `/bin/sh`, as in a shell. A file that this user has no right to run is no program, and the stand-in passes over it with no
line, as a shell does. For each program that cannot run, it writes a line with the path and the reason to standard error, and
goes on.

Each program that has the token and runs `claude` by the `PATH` of the member gets the same: the next `claude` that did not
run for this start, which can be an older one, or an error on standard error. The `claude` of the member is such a program. No
run shows if an MCP server has the token. The
[plan](80-development/plans/2026-12-29-judge-login-plan.md#5-who-can-reach-the-service) has a table of all callers.

The member starts in each case of this table that has a real `claude`:

| Fault | The member | The judge |
|---|---|---|
| No absolute path of `claude`, or a path with `=`, which `env` reads as a variable | starts with the name `claude`, or fails when there is none | off. The log has the reason. |
| A file `claude` that is no program stands first on the `PATH` | starts with the next one | on, with the next one |
| `claude` is a wrapper that starts the next `claude`, by `exec` or as a child | starts with the next one | on |
| Behind such a wrapper, a program `claude` that cannot run stands before the real one | starts with the real one. The terminal shows a line about the other one. | on |
| Such a wrapper, and there is no next `claude` | fails, as without the judge, with a message that names the way out | none |
| No token | starts, with no stand-in | off. The log has the reason. |
| `AGENT_TEAM_PROGRAM` is not set, has no usable path, or names no program | starts, with no stand-in | off. The log has the reason. |
| That `agent-team` has no command `judge serve`, or the service cannot listen, or it ends | starts, with the stand-in | no answer. The log has the reason, and the stand-in fails with a message. |
| Nobody can write the log | starts | no answer. The terminal shows the error of the shell. |

The table leaves out three kinds of wrapper, with which the member does not start when the judge is on. The way out for each
one is to put the folder of the real `claude` first on the `PATH`. For the first two, the message says so:

- A wrapper that removes the token, for example to use a login of its own. With no token, the stand-in cannot tell this start
  from a hook, so it refuses the call.
- A wrapper that starts the next `claude` with a clean environment. The stand-in then has no `AGENT_TEAM_PROGRAM`.
- A wrapper that does not take the first other `claude` on the `PATH`, for example one that takes the second of the list. With
  the stand-in in the list, that is the wrapper itself. It starts itself again and again with no message, and does not end.

The first program `claude` of the `PATH` can be one that cannot run:

- With the judge on, the member does not start, and the terminal shows the error. The script gives `env` the path of that one,
  so no second `claude` starts in its place.
- With the judge off, `env` has only the name. It passes over a `claude` whose interpreter is gone, with no message, and
  starts the next one. With a binary of another format, the member does not start, and the terminal shows the error.

With the judge on and off, a first `claude` that is a text with no `#!` line runs by `/bin/sh`, and an empty one ends at once
with no message. `TestLaunchFirstClaude` has each of these cases. `agent-team start` refuses all of them before it starts a
member, because their `claude --version` gives no version.

A token of only blanks is no token for the launch script, the stand-in and the service. The three must agree: else a member
whose `claude` is a wrapper gets a stand-in that refuses its start.

With no token, the stand-in accepts the one model call of the plugin, `--help` and `--version`, and refuses each other
call. `--version` gives the version of the next `claude`, with a token too. That `claude` gets a `PATH` with no stand-in,
because a wrapper that looks for the next one would find the stand-in, which would ask the wrapper again. The service runs `claude` with one fixed list of
arguments, with no tools and no settings source. The guard refuses a direct `agent-team judge`, and each
direct `claude` but `claude --version`. A script of a member can run the stand-in, and gets an answer to its own text, in the
limits. The service changes the text so that `claude` reads it as plain text, and refuses an answer that has the token. A
call goes on when its caller is gone, for at most 150 seconds, and until then the next call gets `another call runs`.

### 9.3 herdr outputs

- `config.toml`: only keys from `team.herdr`. The schema rejects unknown keys.
- `templates/<member>.md`: header `description`,
  `command: <absolute path to launch>`, and `ready`, `submit`, `stop` or
  `paste_gap_ms` when the persona sets them. The core `base` persona sets
  `ready`.
  The body is empty, because the prompt goes in through the provider.
  The private config folder means names cannot collide with other teams.
- `members.json`: for each member, the `hc run` arguments: `--name`,
  `--cwd`, `--label team=<team>`, `--label role=<member>`, `herdr.labels`,
  `--outlive-parent`, `--no-notify`, `--keep`, `--timeout`, and the template name.

The persona `herdr` section accepts only per-terminal settings: `ready`,
`submit`, `stop`, `paste_gap_ms`, `labels`, `outlive_parent`, `notify`,
`keep`, `timeout`. Core-wide settings belong in `team.herdr`.

### 9.4 `manifest.json`

- Session ID, team, build time, agent-team version.
- `session_dir`: the absolute path of the session folder. The files of a session hold absolute paths, so a copy of the
  folder runs with the files of the original. `start`, `stop` and `hc` refuse a folder that was moved or copied.
- `hub`: the hub of the team, or empty when the team has no `messages`. `start --task` gives the task to this member.
- `pass_env`: the sorted names of `pass_env` of the project, or an empty list
  ([the variables of the members](#72-project-files)).
- Each library: name, git URL, ref, resolved commit.
- Each member: `hc_session`, its private herdr name (section 9.2); the merged persona as JSON (its `prompt` is the rendered
  text, with the includes expanded and without a trailing newline), the
  effective configuration,
  the source files that contributed, and the hash of each file written for
  the member: `launch`,
  the files in `claude/`, `judge/bin/claude`, and its herdr template. The shared files
  `config.toml` and `members.json` have no hash. Each source file records
  its library, path, version and content hash. The version is the commit
  for an extension library and the agent-team version for the core library.
  It is empty for project and session files.
- The effective configuration of a member (`effective`) is what the member
  gets from its persona and its capabilities together, with the deny list
  changed for the `messages` key of its team
  ([Messages between members](35-member-messages.md#7-generated-output)):
  - `capabilities`: the capabilities in resolution order: the persona list,
    then the core tools that it does not name; each core tool as
    `core:<name>`;
  - `tools.allow` and `tools.deny`: the rules as passed to Claude, sorted,
    without repeats;
  - `env`: each variable that `launch` exports but `HC_SESSION`, including
    `DISABLE_AUTOUPDATER`, `CLAUDE_CODE_DISABLE_AUTO_MEMORY` and the four
    `GIT_CONFIG_*` variables with their fixed values;
  - `mcp_servers`: the servers of `claude/mcp.json`, each with `command`,
    `args`, `env` and `alwaysLoad` (`always_load` in `explain`);
  - `protocol_roles`: the roles of the member, as `<protocol>#<role>`, sorted,
    without repeats; an empty list when it has none (section 7.9).
- `explain` shows the same effective configuration. It writes no session,
  so a value that uses `{{session.id}}` or `{{session.dir}}` shows the
  placeholder, for example `{{session.dir}}/x`. The deny rule for the
  session folder of a member that can send a message shows as
  `Edit(/{{session.dir}}/**)`.
- `plugins`: one hash for each plugin copy of the machine, by its path in
  the session folder. The hash is the SHA-256 of the listing of the copy:
  one line for each file, sorted, with its path relative to the copy, its
  mode in octal and the SHA-256 of its content. It records the content of
  each plugin, also of a project plugin, which has no version.
- `task_templates`: the task file templates in effect, sorted by name. Each entry has `name`,
  the `library` and `path` of the file that won, its `version` (as for a source
  file above) and the SHA-256 of its content.
- `sources`: the tool sources that the members of the team use, sorted by
  name. A member uses a source through a `source:<name>` plugin or a
  `{{source.<name>}}` variable. Each entry has `name`, `kind` (`git` or
  `release`), `track` (`releases` or `branch`), `version` (the tag, if there
  is one) and `commit` (for a git source). A release source also has
  `asset_sha256`: the SHA-256 of the archive of the platform of the build.
  The list is empty when no member uses a source.
- `trust_paths`: the working folders each member needs trusted, sorted,
  without repeats. `agent-team start` trusts them in the Claude config of the
  session, so no prompt comes. The work
  root of the team is not in the list: the members get it in
  `additionalDirectories`, which asks no trust
  ([ADR 0016](90-decisions/0016-extra-folders-in-settings.md)).

## 10. Commands

| Command | What it does |
|---|---|
| `agent-team init` | Writes the first project file and runs `lock` ([The first project file](#the-first-project-file)) |
| `agent-team lock` | Resolves new or changed library refs (and a changed core) to commits, checks `requires:`, resolves and prepares new or changed tool sources, checks every team and the task file templates, and writes `agent-team.lock`. If a check fails, it writes no file. Locked entries that did not change are kept. Prints a line for each unpinned source that goes back to an older version. |
| `agent-team update [<name>...]` | A name is a library or a tool source. Re-resolves the named libraries and moves the named sources that are not pinned to their newest version (all if none), prepares each moved source, checks every team and the task file templates, then writes the lock file and prints one line for each moved source. If a step fails, it writes no file. |
| `agent-team fetch` | Checks that the lock file is current, as `build` does, then makes sure each locked commit is in the cache, and prepares each locked tool source. Fetches in parallel. A stale lock file fails, and nothing is fetched. |
| `agent-team validate [--team T]` | Merges the files of a team and checks them, and checks the task file templates in effect (section 8). Writes nothing in the project |
| `agent-team build [--team T] [--session-file F] [--id ID]` | `fetch`, then writes the session folder and prints its path |
| `agent-team explain [--team T] [--member M]` | Without `--member`, prints the name of each member of the team. With it, prints the merged persona, then its effective configuration (section 9.4), then the files that contributed to it. Writes nothing in the project |
| `agent-team start [--task F] [--hc-prefix P] <session>` | Starts the herdr core and the members of a session, and returns when each member is ready. The hub gets the text of the file `F` ([design](40-orchestrator.md#52-commands)). With no `<session>`, lists the sessions of the project, starts nothing and exits 2 |
| `agent-team stop [<session>]` | Ends the team and its core. The session folder stays |
| `agent-team status [<session>]` | Prints the state of each member, and the screen of each one that waits, failed or ended |
| `agent-team hc [--print-env] [<session>] [-- <args>]` | Runs `hc` against the core of a session, or prints its environment |
| `agent-team task check [--landing] <task folder> [<file>...]` | Checks the task files of a task folder against the templates in effect, or, with `--landing`, if its findings let the task land (section 10.1). Writes nothing in the project and in the task folder |
| `agent-team task cleanup [--apply] [--keep-branch] <task folder>` | Prints what the cleanup of a finished task removes, and why it may go. With `--apply`, it copies the task files to the archive, and removes the task folder, its worktrees and its branch (section 10.2) |
| `agent-team help [<command>]` | Prints the list of the commands, or the help of one command |
| `agent-team version` | Prints the agent-team version |
| `agent-team judge serve --parent PID --claude PATH <folder>` | Makes the model call of the loop guard of TokenEconomizer for one member, until the member ends. The launch script runs it ([ADR 0062](90-decisions/0062-a-login-for-the-judge.md)) |
| `agent-team judge ask <folder> [-- <argument>...]` | Passes one text to `judge serve`. It is the `claude` of the hooks of a member |

**The help.** `agent-team help`, `--help` and `-h` print the list of the commands.
`agent-team help <command>`, and `--help` or `-h` after a command, print the usage
line, a short text, and a line for each flag. `agent-team help task` has the help of
each command of `task`, and `agent-team help judge` of `judge`. All of them print on
stdout and exit 0. `agent-team` alone
prints the list on stderr and exits 2. An unknown command exits 2, and the error names
the help. One table in the code has the flags, the usage line and the help of each
command, so they cannot differ
([ADR 0054](90-decisions/0054-help-and-first-steps.md)).

**The flags.** A flag stands before or after the arguments. The first `--` ends the
flags: each word after it is an argument, and for `hc` it goes to `hc` with no change.
So a file name that starts with a dash stands after `--`, and a value that is `--`
needs the form `--flag=--`. The command itself is always the first word. A command
reads its words from the left, so `build --bogus --help` is an error about `--bogus`.

[The ignored folders](#the-ignored-folders) says which commands write
`.agent-team/.gitignore`.

**The commands that only look.** `validate`, `explain` and `task check` write nothing
into the project. They can write into the cache: the built-in library, and each locked library that is not there, which
needs the network one time. They do not download or prepare a tool source
([ADR 0058](90-decisions/0058-stricter-project-files.md)).

**The next command.** `lock` and `init` end with the line `Next: agent-team build` on stderr, and `build` with
`Next: agent-team start '<path>'`. stdout of `build` has only the path. A write of this line that
returns an error changes no exit code.

When stderr is a pipe that nobody reads, the first line on it ends the program with the signal `SIGPIPE`, and a
shell shows the exit code 141. After `build`, the session is complete then, and its path is on stdout. `lock` and
`init` can print a `note:` or `warning:` line before they write the lock file. So the lock file can be the old one or
be missing, and a second run with a reader writes it ([ADR 0054](90-decisions/0054-help-and-first-steps.md)).

Without `--team`, a command uses `default_team` from `project.yaml`, or
else `core:teams/default`.

**The name of a team.** In `--team` and in `default_team`, a name with a library, such as
`core:default`, means the team of that library. A name with none, such as `default`, means the first of
these that is there:

1. The team of the project. A project file with `patches:` is no team of its own.
2. The team of the one other library that has it, with the patches of the project. When more than one has it,
   the command fails with `more than one library has the team default: core:teams/default,
   ext:teams/default. Give the full name`.

If no library has the team, the command fails with `no team "<name>". Teams: <each team>`. The reasons are in
[ADR 0054](90-decisions/0054-help-and-first-steps.md).

Without `<session>`, `stop`, `status` and `hc` use the one running team of the project
([design](40-orchestrator.md#52-commands)).

Cache: `<user cache>/agent-team/libs/<host>/<owner>/<repo>/<commit>/`.
`<user cache>` is `$XDG_CACHE_HOME`, or `~/.cache` when it is not set, on
Linux, and `~/Library/Caches` on macOS. A commit already in the cache needs
no network access. The folders of tool sources are in
[tool sources](25-tool-sources.md#8-fetching-and-preparing). Builds never
fetch a ref that is not in the lock file. Run `update` to move a
locked library, or `lock` after changing `project.yaml`.

Git runs without the `GIT_` variables of the caller that select a
repository or a configuration, for example `GIT_DIR`, `GIT_WORK_TREE`,
`GIT_INDEX_FILE` and `GIT_CONFIG*`. It keeps only `GIT_ASKPASS` and the
`GIT_SSH*`, `GIT_SSL_*`, `GIT_PROXY_*` and `GIT_HTTP_*` variables for
authentication and transport. A fetch so works only in the cache, also
when the caller runs inside another git repository.

The `bin/agent-team` Bash launcher (herdr v1) was removed.

### 10.1 `agent-team task check`

`agent-team task check [--landing] <task folder> [<file>...]` checks the task files of one
task folder against the templates in effect for the project
([team workflow, section 5.1](30-team-workflow.md#51-the-task-file-templates)
gives the shapes). It writes nothing in the project and in the task folder. The lead runs it before each hand-off and
before it accepts a report.

`task check` is one command with two groups of checks (owner decision T-10). The
group of this section checks the task files against the templates, with the
argument `<task folder>`. The
[orchestrator design, section 5.2](40-orchestrator.md#52-commands) adds a form
that finds the folder from a session and a task ID, and the checks of its gates
(the byte check of R6, the removed lines and the rounds). That design is not
built.

- **Arguments.** `<task folder>` is a folder, absolute or relative to the working
  folder. Each `<file>` is the [exact name](#7-inputs) of a task file, with no
  `/`: the folder of a file follows from its name
  ([team workflow, section 5.1](30-team-workflow.md#51-the-task-file-templates)).
  A repeated name is checked once. Without a `<file>`, the command checks each
  regular file at the top, in `briefs/` and in `outputs/` whose name is
  `task-brief.md`, `findings.md`, `status.md` or `log.md`, or starts with `brief`,
  `report`, `review`, `verdict` or `design` and ends in `.md`. It checks the files of no
  other folder. For a path in `DESIGN CHOICES` it looks in `worktrees/`: it
  follows a link in the path of the file, and a link in place of `worktrees/` itself.
  A link in place of one worktree is no worktree.
  When a brief with the field `TEMPLATE`
  is checked, the command also checks `task-brief.md`, and `<n>` counts it (the
  rule is in section 5.1 of the team workflow). A missing folder argument, an
  unknown flag or a `<file>` with a `/` is a usage error.
- **The project.** The command finds the project from the working folder and
  opens it as `validate` does ([section 10](#10-commands), "The commands that only look"). It reads the templates in effect
  (section 8) from the core library, the locked extension libraries and the
  project. It fails with the error of `validate` when the project, the lock file
  or a library is not usable, and with the error of section 8 when a template
  does not keep the fields of its core template, or when a new template with a
  name that ends in `-brief` lacks the header of the core member briefs (T-32).
- **The checks.** Each problem has a kind, a file and a message.
  1. `file-name`: a file name that starts with `task-brief`, `brief`, `report`,
     `review` or `verdict` and does not follow the forms of the
     [work folder](30-team-workflow.md#5-the-work-folder) (`<member>` is a member
     name, section 7.4, that does not end in `-fix-` and digits, and `<n>` is a
     number from 1 with no leading zero). A named `<file>` that is not found, is
     not a regular file (for example a symbolic link), or is of a kind that the
     command does not check (for example `notes.md`), is a problem too. So is a
     file that the command cannot read: a checked file, the brief of an output
     file, an earlier brief of a verdict brief, or `findings.md` for the check of
     a brief or of `status.md`. A symbolic
     link that the command finds without a `<file>` is not read: it is not in
     `<n>` and has no note. Of the names that start with `task-brief`, a run
     without a `<file>` reads only `task-brief.md`, so `file-name` reports
     another such name only when it is a named `<file>`. An entry `briefs` or
     `outputs` that is not a folder, and a folder whose name differs from these
     only in case, is a `file-name` problem too. The command does not follow a
     link in place of `briefs/` or `outputs/`.
  2. The kinds of the other problems. The rule of each kind is in the
     [team workflow, section 5.1](30-team-workflow.md#51-the-task-file-templates),
     the one home of the shapes of the files. This list names the kinds and the
     file that each one can name.

     | Kind | A problem of | The rule is in section 5.1 at |
     |---|---|---|
     | `missing-field`, `unknown-field`, `field-order`, `empty-field`, `unfilled-field` | each checked file | Field lines; the header of a file; the rounds of an output file; the `DEPENDENTS` words; DESIGN CHOICES; the parts of the task brief that may be `none`; the design file |
     | `heading-before-header` | each checked file | A heading before the header (the one problem of such a file, T-41, T-47) |
     | `unknown-template` | a brief | The header of a brief (`TEMPLATE`) |
     | `bad-value` | each checked file | The header of a brief; the header of a report, a review, a verdict and a design; DESIGN CHOICES |
     | `done-when` | each checked file | DONE WHEN; the output `DONE WHEN`; the task brief |
     | `no-first-brief`, `round-gap` | a round file (the one that the rule names) | The edge cases |
     | `no-brief` | an output file | The edge cases |
     | `no-task-brief` | the task folder | The edge cases |
     | `misplaced` | a task file that is not in its place; a probe or data folder at the top | The edge cases |
     | `verdict-fit` | a review or a verdict | The table of `VERDICT` and counts |
     | `open-fit` | a report or a design | The edge cases |
     | `no-control` | a brief from `change-brief`; a design | The fields of a brief for one kind of member (`DEPENDENTS`); the design file |
     | `repeated-kind` | a round file from `change-brief` | The three files of the lead |
     | `register-form` | `findings.md` | The three files of the lead |
     | `stale-status` | `status.md` | The three files of the lead |
     | `log-order` | `log.md` | The three files of the lead |
     | `not-verified` | `findings.md`, only with `--landing` | The three files of the lead |

     `no-task-brief` comes only from a checked brief that has the field
     `TEMPLATE`: a run that names only a report, a review, a verdict or a design
     does not report a missing `task-brief.md`.

     Which files get these checks, which are skipped with a note, and which
     round of an output file is checked are in section 5.1 (the
     [edge cases](30-team-workflow.md#51-the-task-file-templates), T-24, T-25, T-26
     and T-34).
- **The landing.** `--landing` takes no `<file>`. The command then checks only
  `findings.md` and `status.md`
  ([team workflow, section 5.1](30-team-workflow.md#51-the-task-file-templates), "The
  three files of the lead"). The lead runs it in the landing check of the core protocol
  `review-round`.
- **Output.** For each problem, the command writes one line
  `<file>: <kind>: <message>` to the error output. For each note it writes one line
  `<file>: note: <message>`, also to the error output: a file that the command skips
  (T-24, T-26) has a note, and
  [team workflow, section 5.1](30-team-workflow.md#51-the-task-file-templates), names the
  others. A note is not a problem and is not in `<m>`. It then writes
  the summary `checked <n> files, <m> problems` to the error output when `<m>` is
  more than 0, and to the standard output when it is 0. A skipped file is in
  `<n>`. The command reports each problem and does not stop at the first.
- **Exit codes.** 0: the command checked at least one file (a skipped file counts)
  and found no problem.
  1: it found a problem, it checked no file (the error `no task file to check` that
  names the folder), it could not read the task folder, `briefs/` or `outputs/`,
  or it could not open the project. A missing or empty `briefs/` or `outputs/` is
  a normal state. 2: a usage error, with the usage line.
- **Go API.** The field line format and the checks are in the package
  `internal/taskfile`. `resolve` uses its parser to compare a replacing template
  with the core template. The entry point takes the folder, the names, and the
  text of the templates in effect by name, and returns the problems, the notes
  and an error. A second entry point, `CheckLanding`, takes the
  folder and the templates, for `--landing`. The parser reads the headings, so that
  it can end
  a value and find the round sections of an output file.
  The error is not nil only for a failure that is not a problem: an unreadable
  folder, no template (`ErrNoTemplates`), and no file checked (`ErrNoFiles`). The
  problem kinds are the typed constants of `ProblemKind`, with the tokens above.

One run of the command takes the templates of one project. A project that
replaces a template changes what `task check` accepts, and only on the fields
that it adds.

### 10.2 `agent-team task cleanup`

`agent-team task cleanup [--apply] [--keep-branch] <task folder>` archives a finished
task and removes its folder, its worktrees and its branch. Without `--apply`, the
command checks and prints the plan. In git, it then writes only what a fetch writes: new
objects and `refs/remotes/<remote>/<default branch>`. It changes no file of the project,
the task or the archive.
[ADR 0052](90-decisions/0052-task-cleanup-command.md) has the reason for each choice.
The [plan](80-development/plans/2026-12-24-task-cleanup-plan.md) has the probes behind
the statements about git and the system.

| Thing | How the command finds it |
|---|---|
| The project | From the working folder, as `task check` does. It reads no lock file and no library |
| The work root | The parent of the task folder. It must be the work root of this project for a team with the name of that folder. The command resolves the links of both paths one time, and then uses only the resolved path |
| The task ID | The name of the folder: a date, `-`, then lowercase letters, digits and `-`, as the listing of the work root has it |
| The repositories | The repository of the project, that of each folder in `worktrees/`, and each one that a record of this task names |
| The remote | `origin`, or the only remote. The command needs it only when the repository has a commit to prove: a worktree in the task folder, or the branch `task/<task id>` |
| The default branch | The answer of `git ls-remote --symref <remote> HEAD`, and not the local record of it |
| "Landed" | After a fetch, the commit is in `refs/remotes/<remote>/<default branch>` |
| The rebuilt paths | `.codegraph/`, and each file that git ignores and that `rebuilt_files` of the `project.yaml` of the home project names (section 7.2), for each worktree |

**The output.** The plan has one line for each path that goes, with the reason. For a
worktree, it has the folder, the number of files that are in the commit, and each
topmost rebuilt path:

```text
copy      briefs/brief-developer.md   to the archive, then remove
worktree  worktrees/proj              812 files are in commit 1a2b3c4d, which is in origin/main
rebuilt   worktrees/proj/.codegraph/  a rebuild makes it again
branch    task/2026-12-11-login       1a2b3c4d is in origin/main
folder    /data/.../2026-12-11-login  and 6 folders below it
to do this, run the command again with --apply
```

**The temporary folder.** For a worktree with files, each run writes the list of the
rebuilt files to a new folder `agent-team-<random>` in the folder for temporary files,
also without `--apply`. git reads the list from there. The run removes the folder at its
end, also after a refusal. A killed run leaves it. It holds only the patterns, so you can
remove it.

**The exit code.** 0: the command printed the plan, did the cleanup, or found nothing
to do. 1: a refusal, an error, or a stop after a change. 2: a usage error, with the
usage line. `agent-team task` alone, or with a word that is no command, is a usage
error too, and names the two commands of `task`.

**The steps.**

| Step | What it does | When it stops here | A second run |
|---|---|---|---|
| 1 | Checks the working folder, the project, the work root and the ID | Nothing changed | Starts again |
| 2 | Goes through the task folder and each worktree. Writes the manifest in memory: path, kind, identity, size, SHA-256 | Nothing changed | Starts again |
| 3 | Fetches, and checks each repository, worktree and branch | Only new remote refs | Starts again |
| 4 | Compares the manifest with the archive. Prints all refusals, or the plan. The run without `--apply` ends here | Nothing changed | Starts again |
| 5 | Locks the task folder with `flock`, or the archive when the folder is gone. Does steps 2 to 4 again. Stops when the plan is not the one that this run printed | Nothing changed | Starts again |
| 6 | Copies each file that the archive lacks, and syncs it to the disk | A part of the archive, and maybe `cleanup.part` | Sees the good copies, removes `cleanup.part`, copies the rest |
| 7 | Writes the record of this run, `cleanup-<n>.txt`, into the archive, and syncs it | A full archive, and maybe `cleanup.part` | Writes a record of its own with the next number |
| 8 | For each worktree: removes its files, `.gitignore` as the last file of its folder, then `.git`, then its folders, then its registration with `git worktree remove` | A worktree with fewer files, or only a registration | Goes on: a record names the worktree, so a missing file is no change |
| 9 | For each branch that landed: `git update-ref --no-deref -d refs/heads/task/<task id> <commit>` | No worktree | Finds the repository in a record, and removes the branch |
| 10 | Hashes each file of the task folder and its copy, compares both with the manifest, and removes the file by its name | Fewer files. Each missing one is in the archive | Goes on |
| 11 | Removes the folders, the deepest first, and the task folder last | Fewer folders | Goes on |
| 12 | Adds `result done` to the record, and prints `cleanup done` with the path of the archive | No task folder | Prints `nothing to do`, and exits 0 |

- **A run after the end.** With no task folder and a record, the command looks for what
  the records name. When nothing is left, it prints `nothing to do`, and exits 0. With no
  folder and no record, it exits 1: the caller can have typed a wrong ID.
- **ctrl+c.** The command looks for a stop before each file and each step. The git
  commands of steps 8 and 9 run in a process group of their own, so ctrl+c does not end
  them half way.
- **A changed file.** The command stops at the first one and names it. The file stays.
- **The order.** The files of a worktree go before the branch, and all git work comes
  before the task folder. So a missing task folder means that all the rest is gone.

**The archive.** The command writes each copy to a new file `cleanup.part`, gives it its
right name with a hard link, and then removes `cleanup.part`. A link fails when the name
exists, so a copy never goes over a file, and a stop never leaves half a copy under a
real name.

**The record.** Each run writes its own record before the first removal, in the same way.
A run reads all records of the archive, and the newest one wins. The last word of a
`branch` line is `landed` or `kept`:

```text
run 2026-12-24T11:02:03Z agent-team <version>
file <SHA-256> <size> "briefs/brief-developer.md"
worktree "/data/.../worktrees/proj" commit <id> repository "/home/u/proj/.git"
rebuilt "/data/.../worktrees/proj/bin/"
branch "task/<task id>" commit <id> repository "/home/u/proj/.git" landed
result done 2026-12-24T11:02:09Z
```

#### The refusals

The command prints all refusals of steps 1 to 4, but for two: R1 comes alone, and R2 and
R3 end step 1. When there is a refusal, it changes nothing. No flag skips one.
`--keep-branch` keeps the branch, so R25 has no loss to refuse, and R28 and R29 do not
come: R26 then proves the commit of each worktree.

| ID | Case | How the command sees it | What the user does |
|---|---|---|---|
| R1 | The shell of the caller is in the task folder or a worktree | The working folder, with its links resolved | Runs `cd` to the main checkout |
| R2 | The folder is not a child of the work root | The table of this section | Gives the right path, or changes to the right project |
| R3 | `archive/`, or another name that is no task ID | The form of the ID | Nothing: the folder is no task |
| R4 | A run folder | No `task-brief.md`, no `brief-*.md` at the top or in `briefs/`, and no record in the archive | Removes it by hand, if it is old |
| R5 | No folder and no record. The message names the archive folder when it exists | The listing of the work root and of the archive | Looks at the ID |
| R6 | A link, a pipe, a socket or a device, also in place of the task folder. In a worktree, a link of the commit or in a rebuilt path is fine | The kind of each entry | Removes it, or puts a real file there |
| R7 | A mount at or below the folder | The list of mounts of the system | Unmounts it |
| R8 | The list of mounts cannot be read | An error of the read | Repairs the cause, for example a system with no `/proc` |
| R9 | A file with no read right | The hash fails | Runs `chmod` on that file |
| R10 | A read-only folder | `access(2)` on the work root, the task folder and each folder in it that is not empty | Runs `chmod` on that folder |
| R11 | A task file at the top with the name `cleanup.part` or `cleanup-<number>.txt` | The name | Renames it |
| R12 | `archive/`, `archive/<task id>/` or a folder in it is a link or a file | The kind of each part | Repairs the archive |
| R13 | An archive entry of the name is no regular file, or a record has a full line of no known form | The kind; the reader of the records | Repairs the archive |
| R14 | The archive has the file with another content | The SHA-256 | Renames the old copy in the archive |
| R15 | No `git` | Not on `PATH`, and the project is in a repository or `worktrees/` has an entry | Installs git |
| R16 | git fails on a repository | A `.git` exists, and git exits with an error | Repairs the repository |
| R17 | An entry of `worktrees/` that git does not know as a worktree. Also a folder with files and no `.git`: a run that stopped can leave one, with the files that came after the check | `git rev-parse` in it, and `git worktree list`; the entry `.git` | Looks at it, and moves it out. Of a folder with no `.git`, moves the files out |
| R18 | A worktree in another place of the task folder | A `.git` file outside `worktrees/<name>/`, or a path of `git worktree list` | Runs `git worktree remove` on it |
| R19 | A branch that goes is in use in a worktree outside the task folder, or in the main checkout | `git worktree list` | Switches that worktree to another branch |
| R20 | A changed, staged, missing or untracked file, at most 20 of them and the count. An untracked file counts also when `rebuilt_files` names it | `git status`, and `git ls-files` for an untracked file | Commits it, or moves it out |
| R21 | An ignored file that no rebuild makes again. One line for each file, or for a folder that holds only such files | The list of rebuilt paths | Moves it out, adds the pattern to `rebuilt_files`, or updates the main checkout |
| R22 | A locked worktree | `git worktree list` | Runs `git worktree unlock` |
| R23 | An open merge, rebase, am, cherry-pick, revert, bisect or merge of notes, a list of cherry-picks or reverts with a rest, changes that a merge put aside (`--autostash`), or a ref of this worktree only | The files of its git folder, and its own refs. [ADR 0052](90-decisions/0052-task-cleanup-command.md#the-open-states-of-git) has the list | Ends it |
| R24 | A submodule | The commit, or a folder `modules` in its git folder | Removes the worktree by hand |
| R25 | A branch with commits that did not land, at most 20 of them and the count. The message names the repository, as those of R28 to R30 and R33 do | "Landed" of this section | Lands them, or uses `--keep-branch` |
| R26 | A worktree on no branch, with a commit that no branch, tag or remote ref holds | `git for-each-ref --contains` | Makes a branch for it |
| R27 | A worktree whose folder is gone, with a staged change | `git diff-index --cached HEAD` in its git folder | Decides about the change |
| R28 | No remote, or some and none is `origin`, and there is a commit to prove | `git remote` | Names the remote `origin` |
| R29 | The remote names no default branch, and there is a commit to prove | The answer has no `ref:` line | Sets it at the remote |
| R30 | No network, or another failure of the fetch, and there is a commit to prove | `git ls-remote` or `git fetch` fails | Tries again. In a member, a remote over SSH needs `SSH_AUTH_SOCK` in `pass_env` (section 7.2) |
| R31 | A second run at the same time | `flock` fails in step 5 | Waits |
| R32 | A tracked file that git cannot make again, or a filter that fails | The bytes (step 3 of the next section) | Copies the file out, or repairs the filter |
| R33 | The branch `task/<task id>` is a symbolic ref | `git symbolic-ref -q` | Runs `git symbolic-ref --delete` |
| R34 | `rebuilt_files` names each file | git calls a file with a random name a rebuilt path | Corrects the list |

#### The proof that nothing is lost

**The walk.** One function of `internal/taskclean` removes a file or a folder, by one name
in the handle of its folder. The walk goes down one folder at a time, and compares the
identity of each folder that it opens with the manifest. So a link that takes the place of
a folder is not followed. An entry that is not in the manifest stays. The command stops at
its folder, and names the folder and each new entry in it, at most 20 of them and the
count.

**The mounts.** The handle of a folder does not stop at a mount, so the command reads the
list of mounts of the system. A mount that comes after the check changes the identity of
its folder, and the walk stops.

**A worktree.** Its files go through the same walk. `git worktree remove` gets the call only
when the folder is gone, and then it removes only the registration. With files in the
folder, it removes ignored files, files behind an index bit and an open merge with no word.
The command knows that git or a rebuild can make each file again:

1. The walk hashes each file of the commit. Of a file in no commit, it takes the kind and
   the identity.
2. `git status` shows no staged and no changed file. A file that is missing in the folder
   only is fine when a record names this worktree.
3. **Bytes decide, not git.** Each file of the commit has the bytes of its blob, or those
   that `git cat-file --filters` makes with the attributes of the commit. A link has the
   target that is in its blob.
4. **Each other file needs two answers of git.** The list names it, and git ignores it. So
   a new file that a wide pattern also matches is not lost. Only a file in `.codegraph/`
   needs no line in `.gitignore`, because agent-team makes that folder. The walk removes
   `.gitignore` after each other file in and below its folder, so git says the same after a
   stop.
5. The commit is in the default branch of the remote, or a ref holds it.
6. Right before the removal, the walk hashes each file of the commit again. Right before
   `.git` goes, it reads HEAD again, and stops when HEAD is another commit.

**The branch.** `git update-ref` removes the ref only when it still has the commit that was
checked. Right before it, the command looks again if a worktree uses the branch (R19) and
if the branch is a symbolic ref (R33).

**What the proof does not cover:**

- A program that writes into a file, or puts another one in its place, between the last
  comparison and the removal. All members have stopped at that point.
- A file in a rebuilt path. Nobody compares it: the project says that a rebuild makes it.
- A wrong pattern in `rebuilt_files` that matches an ignored file with no other copy, for
  example `*.log`. The plan shows each path. The ignore rules of the user count too
  (`core.excludesFile` and `.git/info/exclude`).
- A new file in `.codegraph/`. It goes, also when git does not ignore it.
- A run after a stop is as strict as the first one. It still takes a new file only when git
  ignores it and the list names it, or when it is in `.codegraph/`. After a power loss, the
  disk can lack `.gitignore` and still have a rebuilt file. Then the run refuses that file
  (R20), and nothing is lost.
- A filter that takes its text from another place than the commit.
- A commit in a worktree on no branch between the last look at HEAD and the removal of
  `.git`, and a merge or another open state of git that starts after the check.
- Commits that only the log of a worktree or of a removed branch names, for example from
  before an amend, or that only a name such as `ORIG_HEAD` of the worktree has.
- `config.worktree`, the text of a commit message that was not used, and modes, owners,
  times and extended attributes. The archive keeps the content and the `x` bit.
- A folder that is moved while the walk has it open. Its files go, and each one has its
  copy.
- A disk that says "synced" and loses the data.

## 11. Performance

Target: `build` under 200 ms for a five-member team when the cache is warm.
Cold fetches run in parallel. Measure both in tests. A cold cache also
downloads the codegraph release (about 300 MB unpacked, once for each
version). The build copies each plugin folder once for each machine, not once
for each member, so that each build has less to copy.

The test measures the best of three builds, and does not run in parallel with
the other tests of its package. `make test` and the macOS job of the Platforms
workflow run it alone, in its own `go test` run after the other tests. Tests
that run at the same time (Python subprocesses, other builds) distort the
measurement.

That run has no `-race`. The target is the time of the build that a user runs,
and the race detector adds several times that time. Without it, the build is far
under the target, so other programs on a busy machine rarely fail the test. The
test does not find each slower build: a build that takes several times longer
than before and is still under the target passes.

## 12. Testing

- Golden tests: fixture libraries, projects and session files in; the
  expected session folder out, compared file by file. A golden tree shows
  each plugin folder as one listing file with the path, mode and SHA-256 of
  each file, not the files. A test shows that one changed byte or mode
  changes the listing. A test checks that the hash of each plugin copy in
  `manifest.json` is the hash of its listing.
- Merge rule tests: one per rule in section 8, including errors (cycles,
  unknown variables, unknown keys, missing capability mappings).
- Task file test: each persona of the core and of this repository gets two
  members. The prompt and the allow rules of a member name only its own
  brief, report, review, verdict and design files and its own probes and data
  folders, or the generic `<member>` names. A later round of a brief is a file of its own,
  `brief-<member>-fix-<n>.md`. A prompt can write `*` in place of `<n>`.
  The test counts the personas and members that it compared
  ([ADR 0012](90-decisions/0012-review-files-by-member.md),
  [ADR 0015](90-decisions/0015-brief-file-per-fix-round.md)).
  `validate` and `build` refuse a member name that ends in `-fix-` and
  digits (section 7.4), so a round file name has one owner.
  `TestTeamMemberNameRoundFile` tests the error.
- Template tests: the core library has each template of the
  [team workflow](30-team-workflow.md#51-the-task-file-templates), and the build
  copies each template in effect and lists it in `manifest.json`. A template
  of a project replaces a core template by name, keeps its fields or fails with
  `ErrTaskTemplateFields`, and a bad file name fails with `ErrTaskTemplateName`. The
  fixed values of `VERDICT` in the code equal the values in the placeholder of
  each core template. Each template that a core prompt, fragment or protocol
  names by `{{team.task_templates_dir}}` is in the core. The tests count the
  templates and the names that they compared. `task check` has a fixture task
  folder for each problem kind of section 10.1, a fixture that passes, and a
  fixture of older task files, with no `TEMPLATE` field, that passes with notes
  (T-24), one of the same files with a gap in the round numbers that fails
  (T-34), and one folder with an older first brief and a later round that has a
  `TEMPLATE` field. Each fixture test counts the problems and the notes that it
  expects.
- Review rule tests: the prompt of each core member has the text of each
  review rule from its one home, once, and no other member has it. The
  prompt of the adversarial reviewer has the steps, the attack checklist,
  the limit of five P2 findings and the "Not checked" rule. The landing check
  gives each of seven teams its own gate, and none that asks for the work of a
  member that the team does not have. The states of a finding and the rule for
  P2 findings are each in one text. No persona, fragment, protocol or team file of the core names a lesson,
  a trial or a file of `.agent-team/`. The tests count the members and
  the files that they compared
  ([ADR 0018](90-decisions/0018-review-rules-in-core.md),
  [ADR 0049](90-decisions/0049-merge-gate-in-core.md)).
- Version tests: an unmet `requires:` minimum, a core hash that differs
  from the lock file, `lock` keeping unchanged entries, `update` moving
  only the named libraries, a newer schema version, and the branch-ref
  warning.
- No test of `make test` uses the network. The tests that lock or build
  the core team use a fixture core: the files of the embedded core, with
  each source replaced by a local git repository or a local release server
  of the same name.
- `make sources-check` (build tag `sourcescheck`) fetches and prepares each
  real source of the core at its `tested` version and at the newest version
  of its track, and runs the checks of section 7.7. A failure at `tested`
  fails the target; a failure at the newest version is a `warning:` line.
  It needs the network, git and `python3`.
  [Where the checks run](80-development/10-static-analysis.md#where-the-checks-run)
  says when CI runs it.
- An integration test, skipped when `hc` or `claude` is missing, that
  builds a one-member team, starts a scratch core with the generated
  config (`HC_SESSION` and scratch XDG folders, as in the spikes), runs the
  member, and checks that Claude reports idle. A dialog, such as a trust
  prompt, fails the test, and so does a member that ends. It must never use the default core. The live tests
  build with a temporary data folder, so the launch script writes no work
  root into the data folder of the user.
- A Claude isolation test, skipped when `claude` is missing. It starts the
  generated member with an unknown model, so Claude writes its init message
  and stops before a model call. The member uses a test persona with the
  permission mode `plan` and one plugin, and gets the core tools. The test
  checks the permission mode, the tools, the MCP servers, the plugins, the
  auto memory and the skills in the init message (section 9.1). The hooks
  of TokenEconomizer run in the probe. Its `TOKENECONOMIZER_HOME` is a
  folder outside the test's temporary folder, and the test checks the state
  files there. TokenEconomizer starts background processes that outlive
  claude. Before the test removes a folder that they write, it waits up to
  one minute until no process has that `TOKENECONOMIZER_HOME`. If they do
  not end, the isolation test keeps its folder, and the team core test,
  whose state folder is in its temporary project, fails.
- A `CLAUDE.md` test, skipped when `claude` is missing or the user has no
  `CLAUDE.md` in the Claude config folder. It starts the same member with
  the model haiku in a new folder that holds a `CLAUDE.md`, and asks it for
  the path of each `CLAUDE.md` file in its context. The answer must name
  the file of the folder and must not name the user `CLAUDE.md`
  ([ADR 0010](90-decisions/0010-team-workflow.md)). It costs one model call.
- The live tests lock the embedded core, so they fetch the real sources at
  their `tested` versions and need the network. The isolation test checks
  that the codegraph MCP server is connected, runs from the cache, and gets
  the `env` of the core tool (section 7.7). The live tests also need
  `python3` on `PATH`. They do not skip without it: a member without a working core tool
  fails the test.
- A live test, skipped when `codegraph` is not on `PATH`, indexes a new
  repository with that codegraph and reads the index with the codegraph of
  the cache. Both run with a new `HOME`. It logs what each one wrote (tool
  sources design, section 10).

## 13. Left to the builder

- Go module layout, and the YAML and JSON Schema libraries.
- Session ID format (must be valid inside `HC_SESSION` and file names).
- Exact JSON Schema wording and error message format.
- Whether `explain` shows the source of each value or only each file.

## 14. Open questions for later projects (not blocking)

- How strictly to stop agents from calling herdr directly: provider tool
  settings, or OS or container isolation. (Orchestrator project.)
- Broker deployment: one HTTP container for each team (preferred) or a
  stdio container for each persona. (Orchestrator project.)
- Whether the desktop app can show a team core (for example as a hidden
  `hc machine`). Untested; it would change the user's default core.
