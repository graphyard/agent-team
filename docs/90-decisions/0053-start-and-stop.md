# ADR 0053: Start and stop a team with agent-team

- Status: Accepted; amended by [ADR 0054](0054-help-and-first-steps.md) (the exit code of `stop` with no `/proc`),
  [ADR 0055](0055-own-places-and-shared-git-state.md) (the help of the commands that control the team),
  [ADR 0056](0056-ready-accepts-a-message.md) (the rule for "ready", and the settings of a member),
  [ADR 0057](0057-start-lists-the-sessions.md) (`start` with no session folder),
  [ADR 0060](0060-no-claude-in-a-member.md) (what `start` refuses in the Claude config of a session),
  [ADR 0062](0062-a-login-for-the-judge.md) (what the launch script starts, what `start` removes from the state folder,
  and which commands of `agent-team` the guard refuses)
- Date: 2026-12-24
- Amends: [ADR 0001](0001-claude-isolation-for-team-members.md) (the login, and a config folder of its own),
  [ADR 0044](0044-guard-hook-and-member-boundary.md) (the folder of the user's Claude config, the tools that the
  guard reads, three rules, and the key `guard.status`),
  [ADR 0035](0035-auto-mode-and-named-deny-rules.md) (two `Read` deny rules, and an allow rule of the lead)

## Decision

- **Four commands.** `agent-team start`, `stop`, `hc` and `status` take a session folder. The last three also run without one: they use the one
  team of the project that runs, and not the newest build, which can be another one. `start` needs the folder, because no core names it. They replace the shell
  functions that each user wrote.
- **A core for each build.** The core name is a prefix and the session ID. The commands know a core by the
  session folder in the environment of its process, not by its name alone, and never ask `hc`, which starts a
  stopped core.
- **The environment.** The members get only [listed variables](../20-config-generator.md#72-project-files): a member needs few, and a shell of a user has keys and
  sockets that each program of a member could use. More names come from `pass_env` in `project.yaml`, for all members: a person
  sees them in a review. It holds names and no values, because the file is in git. `start` prints the names that it passed, that are not set,
  and that members often need and did not get. It prints no value. There is no setting for the `PATH`: the one of the caller has the `bin/`
  folder of the environment already, and no rule of a single project goes into the command.
- **The launch script makes the environment of a member.** The terminal of a member had 34 variables of the service manager
  of the user, also `SSH_AUTH_SOCK`, which `start` did not pass
  ([LC5](../10-research/50-start-stop-probes.md#live-checks-of-start-and-stop)). agent-team does not control how herdr starts a
  core. So `start` hands the variables over in one variable, `AGENT_TEAM_MEMBER_ENV`, and the launch script starts Claude Code
  with these, with its own and with no others.
  - One variable, and not a file or the arguments: it has the token. A file would keep it, and each user of the machine can read arguments.
    The commands keep this variable from `hc` and from the shells of the app, as they do with the token itself.
  - A launch with no such variable fails. Else a member would get the variables that nobody chose, and nobody would see it.
    So a core that `hc` starts with no `agent-team start` runs no member.
  - The five variables that herdr sets for a terminal ([list](../20-config-generator.md#72-project-files)) stay. They describe the terminal
    of herdr, and the `TERM` of the caller describes another one. A name in `pass_env` has the value of the caller here too.
- **A private herdr name for each member.** Its launch sets `HC_SESSION` to its own name and removes the other variables of herdr.
  So `hc` in a script of a member reaches an empty core, and not the team and not the core of the user. `stop` ends such cores too.
- **Three rules of the guard**, for the direct calls of a member: it does not read the environment of a process or a login file, it does not
  write a git config or a hook, and it does not run herdr or control the team. The token of the members lives for one year, a git config can hold a command that
  runs as the user, and a member that types into another one speaks with the voice of the user.
  [The guard](../20-config-generator.md#the-guard-and-the-member-boundary) has the text of the rules.
  - The first two are general rules and no lists of forms (decision PD-4 of the owner, 2026-12-24). With lists, each review found new
    forms of the same kind: a wrapper, an option or a glob that no list had. So the guard refuses a program that it does not know, and counts a
    text that it cannot read as any text. The closed list of wrappers ([ADR 0044](0044-guard-hook-and-member-boundary.md)) stays for the other rules of the guard.
  - The tests make their forms from the rules, run each form in bash or git, and compare what it does with the decision of the guard.
    The docs name each kind that a rule does not cover, with a form that a test runs. A new form is a finding only when it breaks a written rule.
  - A rule that refuses normal work gets a narrower text, because the guard stops a mistake and is no boundary. On 29830 past Bash
    calls of this project, the general rules refuse no call that the lists passed.
- **`status` is for the user and the lead.** It shows each member and the screen of one that waits, and sends nothing. The lead could not see
  before why a member is silent. The persona key `guard.status` gives the permission. It is no part of the git class, which says where a member uses
  git. A blocked member gives the exit code 0: it is news, and with another code the lead would see a command that failed. `status` takes the
  live terminal with the name of the member, because the address in `run.json` is old after somebody started the member again.
- **The record.** `run.json` has the core name and the address of each member that started. The start time, the model and the effort of each member, which
  the design asked for, are not in it: `manifest.json` has the model and the effort, and no command reads the
  three. A field can come with the command that reads it.
- **A Claude config for each session**, in `.agent-team/state/<team>/claude/<session id>/`. It says that the
  onboarding is done, and it trusts the `trust_paths` of the build and nothing else. So no trust prompt comes
  for them, and `start` presses no key: the words of the prompt change between versions, herdr does not type a
  first task into it, and the answer would go into the config of the user.
- **The members log in with a token** of `claude setup-token`, in `CLAUDE_CODE_OAUTH_TOKEN`, because a new
  config has no login. agent-team writes it into no file and prints it nowhere: in each text from `hc`, from `claude` or from a
  screen, `<token>` stands in its place, and in the place of each text that starts as a token of Claude does, because the lead has no token to compare. `start` refuses when it is
  missing: the members would stop at a dialog. It asks `claude auth status` in each working folder, and refuses each
  login but the token, because the members would use another account. A list of names would miss the next login of Claude Code. Two names in the
  settings stay a check of `start`, because that command does not show them. It gives the same answer for a wrong token, so `start` says that the
  token was not checked: a wrong or expired one shows at the first turn.
- **ADR 0001 is amended.** It rejected a config folder of its own, because that drops the login and each team
  would need one. One token is the login of each team.
- **ADR 0044 is amended.** `CLAUDE_CONFIG_DIR` now names the config of the session, so the guard would lose a
  folder of the user such as `~/.claude-work`. `start` names it in `AGENT_TEAM_USER_CLAUDE_DIR`, and the guard
  protects both. `start` keeps a value that is there: in a shell of a core, `CLAUDE_CONFIG_DIR` names an old session.
  The guard also protects the configs of all sessions of the team, which hold their transcripts.
- **The first task.** It goes into the launch, because herdr can drop a message to an agent that starts. The
  output of `hc run` says if it went in. `start` never sends it again.
- **The hub gets the task**, because it hands out the work. The manifest names it. With no hub, only a team of
  one member takes a task. The hub starts last: with a task it works at once, and it hands work to members that
  must exist by then.
- **Ready.** `start` returns 0 only when each member is ready. In the mode `auto`, this needs the words of the footer,
  with a task too: the status does not show the mode. After a failure, the core stays, so a person can answer the dialog.
- **The end.** `stop` ends the core, confirms by its process that it is gone, and removes the session folder.
  Each build makes a new folder, and if the removal needed a flag, they would pile up. `--keep` is for looking
  at a session that failed. `stop` always ends the team. When the folder has an entry that neither the build nor
  the core wrote, it keeps the whole folder and names the entry, so no data is lost without the word of the
  user.
- **One window.** The herdr app opens only with `start --app`. One window shows each team that started so, in
  all projects, and each team keeps its own core. The window is open on a viewer core with its own folders and
  no agents. Each team is a machine of it, and the machine entries are only in its config. The viewer stays when
  the last team stops, because its window can be open and its shell can hold work of the user.
- **The link.** `stop` removes the team from the viewer before it ends the core, because the link starts a
  stopped core again. The link runs `agent-team link`, which refuses when the core is down. The machine name has
  the project folder, the team and a hash of the session path, so `stop` removes only its own link.
- **A space for each build.** `start --app` makes the team space again for each new build, because the app keeps
  a space by the machine and its core. Each member has a tab with its name, so a member that is blocked is one
  click away. The conversations do not come back: the hand-off carries the work.
- **The popup of the auto mode.** The settings of each member turn the skill `auto-mode-setup` off, so that its
  popup does not take the input of a member.

### Boundaries and rules

The table holds the deny rules that this record adds. They hold for the tools
`Read` and `Grep` also when a member runs with no guard, and for a file with
the name of the login file in any folder.

| Persona | Boundary | Rule |
|---|---|---|
| each core persona | reading the environment of a process, which can hold the token | `Read(//proc/**/environ)` (`claude`) |
| each core persona | reading a login file of Claude Code | `Read(//**/.credentials.json)` (`claude`) |

### Consequences

- A change of a persona reaches a member only with a new build and a new start.
- With no `/proc`, `stop` cannot confirm the end of the core, so it removes nothing.
- The three keys of the config are not in the docs of Claude Code. When they change, `start` fails with the screen.
- **What these rules do not stop.** They are no boundary. They stop the direct call of a member that makes a mistake or follows a bad
  text. A script, `make`, a test or an interpreter that a member runs can still read each file and each process of the user, write each git config, and call `hc`
  with the name of the team. The two lists "Not covered by" of [the guard](../20-config-generator.md#the-guard-and-the-member-boundary) name the kinds,
  also a copy of a whole folder and a path that a program builds. Only a sandbox of the operating system stops that, and it is open work.
- A project with a key in the shell of the user has to name it in `pass_env`, or a member does not have it.
- Each process of the same user can read the token from the environment of the core or of a member, as it can read
  the login file today. The token lives for one year. A Bash command of a member did not have it. A plain shell of the
  core has it (*inference*). It allows no Remote Control and no claude.ai connectors (the docs of Claude Code).
- `hc server restart` and `hc update` keep the environment of the core through a private handoff (the manual of `hc`), so a file can have the token.
- `start` works only for a subscription. An API key or a cloud provider is a later task. It does not see a login in
  settings that an administrator manages, or a sign-in to a gateway: the members then use that account.
- The transcripts of a session are in its config. `stop` keeps them, so the configs grow until a person removes them.
- Sessions outside the team have another config, so they do not find the members by name (*inference*).
- The viewer reaches every team. No member inherits its `HC_SESSION`. herdr has no access
  control, so a member that sets that name on purpose reaches every team.
- That the setting turns off the popup rests on the docs of Claude Code. A probe showed it
  only for the command.

## Rejected alternatives

- **`hc server status` as the check.** It starts the core that it looks for.
- **All variables of the caller but some.** The next key of a user is in no list. A shell of a user had 96 variables, and the members need 9 of them.
- **A list of the names that the launch script removes.** The service manager of another user has other names.
- **`env -i` with the variables as arguments.** Each user of the machine could read the token.
- **A pattern in `pass_env`, such as `AWS_*`.** Nobody sees which names it passes.
- **A refusal of each login in the environment of the caller.** The list keeps it away already.
- **A broker for `hc`.** herdr checks no client, so it adds a process and no limit.
- **The git class of the lead as the permission for `status`.** It would tie the permission to a rule of another purpose.
- **The core name as the only check.** `stop` could end the core of another folder.
- **End the core when a member is not ready.** The next start meets the dialog again.
- **Write the trust entries into the Claude config of the user.** It is the home of the user.
- **A copy of the login file.** *Inference:* its first refresh logs the other one out, because a refresh token works once (the docs).
- **A login of its own.** The user logs in by hand for each config, and it ends at a date that use does not extend.
- **One config for each team.** `start` and a member that runs could write `.claude.json` at the same time.
- **A config in the session folder.** The removal would delete the transcripts, which the improve step counts.
- **`CLAUDE_CODE_SUBPROCESS_ENV_SCRUB`, to hide the token.** The guard would lose `CLAUDE_CONFIG_DIR` too (the docs).
- **The first member gets the task.** It is only the first name of the alphabet: a silent choice gives the work to a wrong member.
- **`hc kill` for each member.** Each `hc` call can start a core again.
- **One window for each team core.** Each build then needs a new window.
- **One shared core with labels.** The orchestrators of the teams have no isolation.
- **`HC_SCOPE` as the boundary between teams.** It is none.
- **Take over the last core, to keep its space.** Its members and its config are old.
- **Remove each entry of the session folder.** Other programs can write there.
- **"Don't show again" in the popup.** Each session has a new config, so the popup would come again.

## Rationale

Each team was started by hand, with shell functions that each user wrote. A core of an older build stayed in use, each
member stopped at a trust prompt, and a member that waited on a dialog was found by a look at each pane. The facts about
herdr and Claude Code come from probes ([Probes for starting and stopping a team](../10-research/50-start-stop-probes.md)).
The owner decided the landings, the end of a team, the viewer, the Claude config, the listed variables, the private names, the rules
of the guard and `status` on 2026-12-23 and 2026-12-24 (SS-1 to SS-17 of the plan).

## Related

- [Orchestrator and team runs](../40-orchestrator.md): sections 5.2 and 5.10.
- [Generator design](../20-config-generator.md): sections 9 and 10.
- [Plan of this change](../80-development/plans/2026-12-23-start-stop-plan.md): each design choice with its reason.
