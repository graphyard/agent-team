# Quick start (proposal)

This page takes you from an empty project to a running team in 7 steps.
It is written for the state after landing A of S2a1.

Marks: **[S2a1-A]** = the step needs landing A of the start-stop task
(`start`, `stop`, `hc`). **[not built]** = no plan has this command yet.
Steps with no mark work today (main `4e78abfc`).

Outputs for marked steps show the planned form. The code can print other text.

## Before you start

You need Linux or macOS, bash, and these commands on your `PATH`:

```bash
go version       # 1.27 or later
git --version    # 2.38 or later
hc --version     # herdr v2
claude --version # Claude Code
python3 --version
jq --version
```

You also need a Claude subscription, and a git repository for the team to
work in. Use a project path that stays. Do not use a clone in `/tmp`.

## 1. Install agent-team

```bash
git clone https://github.com/graphyard/agent-team.git
cd agent-team && go install ./cmd/agent-team
agent-team version
```

You see: `0.1.0`.

If you see `command not found`: add `$(go env GOPATH)/bin` to your `PATH`.

## 2. Set up the project

Run these commands in the root of your project:

```bash
mkdir -p .agent-team
echo '{}' > .agent-team/project.yaml
agent-team lock
```

You see one line, and the command exits 0:

```text
warning: tokeneconomizer: track branch; agent-team update will move it
```

The line is not an error. The first `lock` downloads tools, so it needs
network access. It writes `.agent-team/agent-team.lock`. Commit both files.

| If you see | Do this |
|---|---|
| `no .agent-team/project.yaml found from <folder>` | Go to the project root. Make sure that the file exists. |
| `project.yaml: /: got null, want object` | The file is empty. Write `{}` in it. |

**[not built]** `agent-team init` would do this step in one command.

## 3. Build the team

```bash
dir=$(agent-team build)
echo "$dir"
```

You see the path of the new session folder:

```text
/home/you/proj/.agent-team/sessions/default-20261224-162323-a17c
```

The default team has four members: `lead`, `developer`, `reviewer` and
`adversarial-reviewer`. Each later step uses `$dir`. In a new shell, set
`dir` to this path again.

| If you see | Do this |
|---|---|
| `no agent-team.lock; run agent-team lock` | Do step 2. |
| `core changed (...); run agent-team lock to accept` | You upgraded agent-team. Run `agent-team lock`, then build again. |

## 4. Make the code index

The members search code with codegraph. If the project has no
`.codegraph/` folder, make the index now:

```bash
"$(jq -r '.mcpServers.codegraph.command' "$dir/machines/local/lead/claude/mcp.json")" init
echo '.codegraph/' >> .gitignore
```

You see the progress of codegraph, then a `.codegraph/` folder.

## 5. Make a token for the members **[S2a1-A]**

The team cannot share your Claude login. It needs a token of its own.
Make the token one time. It is valid for one year.

```bash
claude setup-token                 # prints the token one time
read -rs CLAUDE_CODE_OAUTH_TOKEN   # paste the token; it does not show
export CLAUDE_CODE_OAUTH_TOKEN
```

Keep the token in a password manager. Do not put it in a file of a
repository. Each new shell needs the `read` and `export` lines again.

## 6. Start the team **[S2a1-A]**

```bash
agent-team start "$dir"
```

The command returns when each member is ready (at most 120 seconds).
You see, in this form:

```text
core agent-team-default-20261224-162323-a17c (hc 0.1.23)
claude config /home/you/proj/.agent-team/state/default/claude/default-20261224-162323-a17c
ready lead
ready developer
ready reviewer
ready adversarial-reviewer
attach: agent-team hc '<session>' -- attach lead
stop:   agent-team stop '<session>'
```

`start` does not check the token. A wrong token shows in the first turn
of a member.

| If you see | Do this |
|---|---|
| `CLAUDE_CODE_OAUTH_TOKEN` and `claude setup-token` | Do step 5 in this shell. |
| A name such as `ANTHROPIC_API_KEY`, and `env -u <name> ...` | Your shell has another login. Run the `env -u` command that the message shows. |
| `the team runs already` | Go to step 7, or stop the team (step 8). |
| `<path> is not a session folder` | `$dir` is empty or wrong. Set it to the path of step 3. |
| `built by an older agent-team: build again` | Do step 3 again. |
| A member name and its screen | The member shows a dialog. The team still runs. Attach to the member (step 7) and answer, or stop the team. |
| `use a shorter --hc-prefix, or build with a shorter --id` | The team name is too long (more than 28 characters). Build with a shorter `--id`. |

## 7. Give the lead a task **[S2a1-A]**

You talk only to the lead. The lead gives work to the other members.

```bash
agent-team hc "$dir" -- send lead "Add a --version flag to the CLI."
agent-team hc "$dir" -- attach lead     # ctrl+\ detaches
```

You see the screen of the lead. The lead asks its open questions one
time, then works. Before it lands the change, it asks you again.

- To look and not attach: `agent-team hc "$dir" -- read lead`.
- To see each member: `agent-team hc "$dir" -- ls`.
- Do not press ctrl+c two times in a member. That ends the member.

**[not built in S2a1]** `agent-team status` (step S2b) will show each
member and what waits for you.

## 8. Stop the team **[S2a1-A]**

If a herdr app window of the team is open, close it first.

```bash
agent-team stop "$dir"
```

You see, in this form:

```text
stopped agent-team-default-20261224-162323-a17c
kept <session folder>
kept <claude config folder>
```

| If you see | Do this |
|---|---|
| `close the window first`, with a PID | Close the herdr app window. Run `stop` again. |
| `run stop from a terminal outside the team` | Open a terminal that is not a pane of the team. Run `stop` there. |
| On macOS: exit 1 and "cannot confirm the end of the core" | The stop command ran. macOS has no check for the end. No action is necessary. |

After landing B **[S2a1-B]**, `stop` also removes the session folder.
Use `--keep` to keep it.

## Next

- To change a persona or the team: [README, "Change the team"](README-proposed.md.txt#change-the-team).
- To learn how the team works on a task: `docs/30-team-workflow.md`.
- Before the team works on code that you cannot lose: [README, "Safety"](README-proposed.md.txt#safety).
