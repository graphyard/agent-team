# Glossary

> **Status:** Implemented (S1, S3, and the commands `start`, `stop`, `hc` and
> `status` of S2g).

These words have one meaning in the texts for a user. Some of them have another
meaning in herdr or in Claude Code, and the table says so.

| Word | Meaning |
|---|---|
| built-in library | The personas, teams and rules inside the program `agent-team`. A reference to it starts with `core:`, and the design pages call it the core library |
| herdr core | The server process of herdr in which the members of one team run. It is not the built-in library |
| hub | The member that gets your messages and hands out the work. In the default team this is `lead`. The key is `messages.hub` |
| landing | The push of a finished task to the default branch. The verdict before it is `merge` or `no merge` |
| lock | `agent-team lock` pins each library and tool to one version, in the file `agent-team.lock`. `run.lock` in a session folder is another thing: it keeps two commands from working on one session |
| project | A folder with `.agent-team/project.yaml`, most often the root of a git repository |
| session | The folder that one `agent-team build` writes, with the configuration of each member. `HC_SESSION` is the name of a herdr core, and a conversation of Claude Code is a session of its own |
| session file | A YAML file with changes for one build (`--session-file`). It is not the session folder |
| state | `.agent-team/state/`: what the tools and the members keep between two sessions, such as transcripts |
| work folder | The folder outside the repository with one task folder for each task: briefs, reports and worktrees |

The [user guide](07-user-guide.md) shows the words in use.
