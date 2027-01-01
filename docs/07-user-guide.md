# User guide

> **Status:** Implemented (S1, S3, and the commands `start`, `stop`, `hc` and
> `status` of S2g).

This page shows how to run a team on your project. The
[README](../README.md#quick-start) has the shortest way. The
[glossary](08-glossary.md) explains the words. `agent-team help` lists the
commands, and [Commands](20-config-generator.md#10-commands) has their design.

## Run a team

Each team runs in its own herdr core, so it does not touch your default core
or your herdr config. Run these steps in bash, from the root of the project.
Each step uses `$dir`, the session folder. In a new shell, set it again:
`agent-team start` with no folder starts nothing and lists the sessions with
their paths, the newest last.

On macOS, name the session in `status`, `hc` and `stop`: there, agent-team
cannot look for the team that runs.

### Set up the project

A task needs a remote with a commit on its default branch. The worktree of the
task starts from that commit, and the lead lands the task with a push to that
branch. The team also starts without them, and then the lead asks you what to do.

```bash
agent-team init
```

This writes `.agent-team/project.yaml` in the root of your git repository, and
`.agent-team/agent-team.lock`, which holds the version of each library and
tool. It needs network access the first time. Commit these two files and
`.agent-team/.gitignore`, which keeps the sessions out of git. The built-in
library needs no entry in `project.yaml`
([Project files](20-config-generator.md#72-project-files)).

`init` works only in the root of the repository. `lock`, `update`, `fetch`,
`validate`, `explain`, `build`, `task check` and `task cleanup` work in the
folder of the project and in each folder below it. So do `status`, `hc` and
`stop` when you name no session, and `start`, which then only lists the
sessions. With a session folder, these four work in each folder, and `help`
and `version` always do.

Run `agent-team lock` in these cases:

- you changed the libraries or the `sources` pins in `project.yaml`;
- a command fails and says to run it, for example with `the
  built-in library changed` after an upgrade of agent-team.

The members of a team share a work folder outside the repository,
`<data home>/agent-team/work/<home id>/<team name>/`. `<data home>` is
`$XDG_DATA_HOME`, as the build sees it, or `~/.local/share` when that
variable is not set or is not an absolute path. `<home id>` is the name of
the project folder and a short hash of its path. The work folder holds one
folder for each task, with the briefs, reports, reviews, log and git
worktrees of the task
([Team workflow](30-team-workflow.md#5-the-work-folder)). The lead
runs `agent-team task cleanup` when the task ends. The command keeps a copy of
each file in `archive/` of the work folder, and removes the task folder, its
worktrees and its branch. It refuses when something has no copy. In
`project.yaml`, the list `rebuilt_files` names the files that git ignores and
that a rebuild makes again, for example `bin/`.

### Build the session

Build the session and keep its path:

```bash
dir=$(agent-team build)
```

This builds the `default_team` of `project.yaml`, or else the team `default` of
the built-in library. `--team <name>` builds another one. A project can patch a
built-in team, for example to add members, and `build` takes these patches too.

The members search code with codegraph, which needs a `.codegraph/` index
in the project. If the project has none, make one with the cached
codegraph. codegraph collects anonymous usage data by default, and its
`telemetry off` command turns that off for each codegraph of your user
(the setting is in `~/.codegraph/`). Which codegraph the members run, and
their usage data, are in
[Core tools](20-config-generator.md#77-core-tools). The MCP
configuration of each member names the cached binary:

```bash
"$(jq -r '.mcpServers.codegraph.command' "$dir/machines/local/lead/claude/mcp.json")" init
```

Add `.codegraph/` to the `.gitignore` of the project, because Git shows the
folder as untracked without it, and a worktree with a copy of the index is
then not clean.

### Start the team

Make a token for the members, one time, with your Claude subscription. The
command prints a token that lives for one year:

```bash
claude setup-token
```

Then run this line, paste the token and press Enter. The token does not show:

```bash
read -rs CLAUDE_CODE_OAUTH_TOKEN && export CLAUDE_CODE_OAUTH_TOKEN
```

Start the team:

```bash
agent-team start "$dir"
```

Keep the token like a password, and in no file of a repository. Each new
shell needs it. The members need it also when you are logged in: each
session has a Claude config of its own, and that has no login. `start`,
`stop` and `status` print `<token>` in its place. `agent-team hc` prints
what `hc` prints, also a token that a screen shows. `start` does
not check the token: a wrong or expired one shows at the first turn of a
member. `start` refuses when the project settings have another login, such
as an API key, and names it.

A second `start` of a session keeps its Claude config. `start` refuses that
config when something added an MCP server, a hook, a plugin, a trusted
folder or the older config file `.config.json` to it, and names the file and
the key. Look at that file, then build a new session and start that one.

The command returns when each member is ready. The members get only listed
variables, such as `PATH` and `HOME`, and `start` prints their names. When
they need another one, such as `SSH_AUTH_SOCK` for a fetch, a push or a task
cleanup with a remote over SSH, add its name to
[`pass_env`](20-config-generator.md#72-project-files) in
`.agent-team/project.yaml` and build again. With `--task <file>`, the hub of
the team (`messages.hub`, here `lead`) gets the text of the file as its first
message.

The members do not use your Claude config. Each session has one of its own,
which trusts the working folders of the build, so no trust prompt comes for
them. `start` answers no dialog: it prints the member and its screen, and
fails. The core still runs. Attach to the member and answer, or stop the
team.

### Talk to the team

Open the terminal of the lead:

```bash
agent-team hc "$dir" -- attach lead
```

Type your first task there and press Enter, for example `Add a --version flag
to the command line.` The lead asks you its questions in the same terminal.
Press ctrl+\ to detach: the team goes on. With another name in place of
`lead`, you open the terminal of that member.

You can also look at a team that runs, and send a message to the lead, with no
attach:

```bash
agent-team status "$dir"
agent-team hc "$dir" -- send lead "Review the open changes."
```

On Linux, `status`, `hc` and `stop` find the team that runs, in a folder of
the project. When more than one runs, name the session folder, as here.

In a team with `messages`, such as the built-in team `default`, the members
hand off briefs, reports and reviews to each other by message
([Messages between members](35-member-messages.md)). You talk to
the lead. You do not pass a brief or a report from one member to
another.

Do not press ctrl+c twice in a member: it ends Claude. If your terminal
takes ctrl+\, close the terminal tab or window to detach; the member
keeps running in the core. `agent-team hc "$dir" -- read lead` shows the
screen of a member without an attach.

### What a member may do

Each member runs in the `auto` permission mode. In this mode Claude Code
enforces the deny rules of each persona and does not enforce its allow
rules. So each persona denies the paths that its prompt forbids and that
a pattern can name: for example, the developer and the reviewers cannot
edit a file in the main checkout, the developer cannot edit a brief or a
review, and no member can edit your `~/.claude/` folder or your shell
start files. The lead has no main checkout rule for now. A
member that tries one of these edits with a file tool is refused. A hook,
the guard, also refuses the edit of your Claude config folder
and of those of the sessions, git in a folder that the member may not use, and
some commands that destroy work or change what the tasks share in git
([the guard and the member boundary](20-config-generator.md#the-guard-and-the-member-boundary)).
These deny rules are a guard, not a security boundary: a shell command can
still write a file that the file tools cannot
([ADR 0035](90-decisions/0035-auto-mode-and-named-deny-rules.md)).
The guard also refuses a member that reads the environment of a process or
a login file, writes the environment of the session into a file, writes a git
config, or runs `hc` or `claude`. Only `claude --version` passes.
It lets a member remove files only in the worktrees of its tasks, in its own folder in `outputs/` and in the temporary folders. The lead can
also remove files in a task folder, but no worktree. Only the lead uses `gh`, to
read and to open a pull request. A script that a member runs can still do each of
these.
Each member runs git without `-C`, and the lead too.

To run each member in the `manual` mode, add a project patch, for
example `.agent-team/personas/claude.yaml` with the two lines
`patches: core:personas/claude` and `permission_mode: manual`. In the
`manual` mode, a member asks you before each edit outside its allow rules
and before each shell command, except the read-only commands that Claude
Code knows, such as `ls` and `cd`, and the read-only git commands
(`git status`, `git log`, `git diff`, `git show`, `git rev-parse`,
`git worktree list`), in the member's working folders. These run without
a question only in their plain form. Commands that change something, such
as `git fetch`, `git worktree add` and `git push`, ask. The developer
edits files in the task worktrees and writes its report without a
question; an edit of another file, also in the main checkout, asks.

A member that asks waits until you answer. Answer in its pane, after
`agent-team hc "$dir" -- attach <member>`, or in the
[herdr app](#watch-the-team-in-the-herdr-app).
For example, in the `manual` mode, for a shell command that reaches a
folder outside the project, the dialog has these options:

1. `Yes`
2. `Yes, and always allow access to <folder> from this project`
3. `Yes, and switch to auto mode`
4. `No`

`Yes, and always allow access to <folder> from this project` saves a rule
for the project, so each member of the project gets it, not only the
member that asked. `Yes, and switch to auto mode` moves that member to the
`auto` mode, which is the default of the built-in team.

Members do not load your user `CLAUDE.md`. Put rules that the team must
follow in the project `CLAUDE.md`.

### Stop the team

Close the window of the herdr app first: an open window
starts the core again, and then `stop` fails and says so.

```bash
agent-team stop "$dir"
```

On macOS, `stop` cannot look at the processes of the core, so it prints a
warning.

To change a persona, stop the team, build again and start the new session.
Always stop the older session of a team before you start a new one. Both use
the same state of TokenEconomizer. In a session that an older `agent-team`
built, the loop guard has no login for its small model. Its next call then
turns these calls off for both sessions, until the next start.
The transcripts stay in `.agent-team/state/<team>/claude/<session id>/`.
Remove that folder when you do not need them.

## A small task

This is a real task, with its real times. A test measured how long a build
takes. On a busy computer it failed now and then, with no fault in the code.

| Time | What happened | Who |
|---|---|---|
| 22:11 | The request: make the test reliable. It must still find a build that is really too slow | you |
| 22:23 | The lead makes a task folder and a worktree, and writes a brief with two conditions. The test passes 5 runs in a row on a busy computer. It still fails for a build that is slow on purpose | the lead |
| 22:33 | The first way is not enough: 4 of 10 runs pass. The developer stops and reports, and does not guess. The lead finds the cause: the race detector of Go takes most of the 200 ms | the developer, the lead |
| 22:34 | The first question: run this test without the race detector and keep the limit, or keep both? The race detector is a written rule of the project, so the lead may not decide it alone. The answer: "Drop -race, keep 200 ms" | you |
| 22:43 | The change is done: one commit, and only the test changes | the developer |
| 22:52 | The review approves it, with two small findings. The developer fixes both | the reviewer |
| 23:15 | A second reviewer, who saw none of the earlier work, tries to break the result. The verdict is `merge`, with one small finding for a later task | the adversarial reviewer |
| 23:15 | The second question: may it land? The list of the open points comes with it | the lead |
| 23:17 | The answer: "Land it". The lead pushes the change to the main branch, and removes the task folder and the worktree | you, the lead |

You write one request and answer two questions, in about an hour. The lead asks
when a decision is yours, and nothing lands before you say yes.

Each verdict needs an adversarial reviewer that saw none of the work. So from the
second verdict of a session on, the lead can ask you to restart that member. End
it, and run it again with its arguments from the session folder. This needs `jq`:

```bash
agent-team hc "$dir" -- kill adversarial-reviewer
eval "args=($(jq -r '.members[] | select(.name == "adversarial-reviewer") | .args | @sh' "$dir/herdr/members.json"))"
agent-team hc "$dir" -- run --bg "${args[@]}"
```

When `jq` prints an error, the member does not run. Correct the error and paste
the block again.

The new process of this member has no memory of its earlier work. The other
members go on. Then tell the lead in its terminal that the member runs again.

You can also stop the whole team, and start the same session again with
`agent-team start "$dir"`. Then tell the lead to continue the open task: it
reads the state in its `status.md`.

## Watch the team in the herdr app

The herdr app shows the team when it runs with the environment of the team
core. It also needs its own folder, `HERDR_APP_HOME`. The app
opens a Unix socket in that folder, and the path of the socket must be shorter
than about 108 bytes, so a folder in the session folder is too long. `mktemp`
makes a short folder that only you can read. Define a function, and
start the app:

```bash
apphome=$(mktemp -d /tmp/herdr-app.XXXXXX)
app() (
  eval "$(agent-team hc --print-env "$dir")"
  HERDR_APP_HOME="$apphome" herdr-app "$@"
)
app &
```

Run the `app` commands in the same shell. Another `mktemp` makes another
folder, and `app do` then does not find the window.

The folder holds the whole home of the app, about 9 MB, and it stays after
the app quits. To keep the settings of the app, set `apphome` to the same
folder at the next start. Else you can delete the folder after the app quits.
A system can clear `/tmp` at a restart, so a kept folder can be gone.

The window shows a member only when the member has the label
`herdr.space=<space id>`. Make a space on the project folder, then label each
member:

```bash
space=$(app do space.new --name agent-team --folder "$PWD" | jq -r .space)
while read -r name; do
  agent-team hc "$dir" -- label "$name" "herdr.space=$space"
done < <(jq -r '.members[].name' "$dir/herdr/members.json")
```

`agent-team hc "$dir" -- get <member>` shows the label, and `ls` does not. The
new space also opens a shell terminal.

A member that you [restart](#a-small-task) starts without this label. Give it
the label again: `agent-team hc "$dir" -- label <member> "herdr.space=$space"`.

`app do space.close --id "$space" --confirmed true` closes the space and ends
its terminals. Do not close a space that has members in it.

## Change the team

A protocol is one contract between the members of a team, such as the brief
and the report, the review round, or the merge verdict. Its file
`protocols/<name>.md` has one section for each role of the contract. A persona
takes a role when its prompt includes the section of that role. When a role
needs another role, `build` fails for a team with no member that takes it.

The built-in personas include their roles. A reviewer persona of your project
that does not extend the built-in reviewer includes its role of each protocol
itself. Without them, the persona does not get the rules for its review file,
for the review of a plan, and for a change that no test can run:

```yaml
# .agent-team/personas/security-reviewer.yaml
extends: core:personas/claude
model: {name: opus, effort: high}
prompt: |
  Review the change for security defects.

  {{include "core:protocols/review-round.md#reviewer"}}

  {{include "core:protocols/task-design.md#reviewer"}}

  {{include "core:protocols/red-run-exception.md#reviewer"}}
```

A persona that writes a report, a review or a verdict lists design choices. When
it does not extend a built-in persona with that rule, include the rule too:
`{{include "core:fragments/recorded-reasons.md"}}`. For a reviewer, include
`core:fragments/design-quality.md`, which holds that rule, and
`core:fragments/review-rubric.md`, which ranks a finding.

The review round has limits: the lead takes the open findings to you after 3
rounds of a reviewer for the plan, or 3 rounds for the code. To change a
limit, add the file `.agent-team/protocols/review-round.md`:

```markdown
---
limits: {code_rounds: 5}
---
```

[Protocols](20-config-generator.md#79-protocols) has the file format and
the rules of the merge.

The default team has an adversarial reviewer. The lead lands a task only after its
`merge` verdict on the whole task branch. After 2 `no merge` verdicts in a row, the
lead asks you before each further one. To change the number, set
`limits: {no_merge_verdicts: 3}` in `.agent-team/protocols/merge-verdict.md`. To
work without this member, take it away in `.agent-team/teams/default.yaml`:

```yaml
patches: core:teams/default
members:
  adversarial-reviewer: null
```

A review of the whole task branch is then the check before a landing.

At the start of a task, the lead asks you the open questions of the design in one
batch. After that, it decides each open point itself and writes the decision in
`log.md`. It asks you again only when a decision changes the safety or the scope of
the task or an earlier decision of yours, when only you can give the input, or when
another rule tells it to ask. Before a landing, it gives you the list of its decisions
and of the P2 findings.

If your project has its own lead persona that does not extend `core:personas/lead`,
`build` can fail with an error that has the text `needs a member with the role lead`.
Include the section `lead` of each built-in protocol in that persona:

```yaml
# .agent-team/personas/my-lead.yaml
extends: core:personas/claude
prompt: |
  Lead the team.

  {{include "core:protocols/brief-report.md#lead"}}

  {{include "core:protocols/task-design.md#lead"}}

  {{include "core:protocols/review-round.md#lead"}}

  {{include "core:protocols/merge-verdict.md#lead"}}

  {{include "core:protocols/red-run-exception.md#lead"}}
```

These sections name each other. So include all of them also when the team has no
adversarial reviewer or no reviewer.

### Add an architect

The core library has the persona `architect`, which no built-in team has. It
writes the design of a task before any code. Add the member, and include the
roles of the protocol `design-file` with patches:

```yaml
# .agent-team/teams/default.yaml
patches: core:teams/default
members:
  architect: {persona: core:personas/architect}
```

```yaml
# .agent-team/personas/lead-design.yaml
patches: core:personas/lead
prompt: |
  {{include "core:protocols/design-file.md#lead"}}
```

Do the same with `#developer` for `core:personas/developer`, and with
`#adversarial-reviewer` for `core:personas/adversarial-reviewer`. So that only
the architect writes a design, add the deny rule
`Edit(/{{team.work_dir}}/*/outputs/design-*.md)` in each of these patches, and in
a patch of each other persona of the team.

## Project layout

```text
<project>/.agent-team/
  project.yaml            # libraries to use, default team
  agent-team.lock         # generated: exact commit for each library
  personas/ teams/ fragments/ protocols/ capabilities/ plugins/ task-templates/   # project layer
  .gitignore              # generated: ignores sessions/ and state/
  sessions/               # generated output
  state/                  # generated: tool state for each team
```

`agent-team init`, `lock`, `update` and `build` write `.agent-team/.gitignore`,
so that git ignores `sessions/` and `state/`. If the file exists, agent-team
adds only the entries that are missing, after a comment line.
