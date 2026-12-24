# ADR 0052: One command archives and removes a finished task

- Status: Accepted
- Date: 2026-12-24
- Amends: [ADR 0010](0010-team-workflow.md) (the cleanup of the lead),
  [ADR 0013](0013-lead-runs-plain-git.md) (the git commands of the lead at the
  cleanup), [ADR 0018](0018-review-rules-in-core.md) (what the cleanup does with a
  probe folder), [ADR 0035](0035-auto-mode-and-named-deny-rules.md) (the deny rules
  for the command and for the archive),
  [ADR 0047](0047-subfolders-of-a-task-folder.md) (the archive and the cleanup of the
  two folders), [ADR 0049](0049-merge-gate-in-core.md) (the cleanup, and the rules for
  the archive)

## Decision

The owner decided these points on 2026-12-23 and 2026-12-24, but for "Bytes decide",
which follows from them:

- **One command.** `agent-team task cleanup <task folder>` prints a plan. With
  `--apply`, it checks again, copies each file to the archive, and removes the folder,
  the worktrees and the branch of the task.
- **No option skips a refusal.** `--keep-branch` keeps a branch with commits that did
  not land, so no commit is lost.
- **Who.** Only the lead runs it. After a landing that the user approved, it applies
  the plan with no new question. For a stopped task or an old folder, it asks first.
  The reason of the owner: after a landing the work is in the remote, and a stopped
  task can hold work that the user still wants.
- **Recursive.** The command may go down through a folder, because it removes only what
  its manifest names and what has a copy. It never calls a recursive removal.
- **Its own removal.** The command removes the files of a worktree with its own walk.
  git removes only the registration, and `git update-ref --no-deref -d` with the
  checked commit removes the branch.
- **Bytes decide.** A file of a worktree goes only when git makes the same bytes again
  from the commit. `git status` calls a file clean when its filter drops a line of it.
- **`rebuilt_files`.** The project names the ignored files that a rebuild makes again.
  The core knows only `.codegraph/`. The reason of the owner: a folder such as `bin/`
  holds real scripts in many projects. A file goes only when git ignores it too.
- **No way by hand.** When the command is missing or refuses, the lead tells the user.

The [generator design](../20-config-generator.md#102-agent-team-task-cleanup) has the
behavior of the command.

### Boundaries and rules

The table holds the deny rules that this record adds. Each other member gets the first
rule from `claude`, and `lead` removes it. The archive holds each file of a task now. So
`developer`, `reviewer` and `adversarial-reviewer` have the `Edit` rule for the whole
archive that ADR 0035 names for the process steward, in place of the rule of ADR 0049
for the copy of `findings.md`.

| Persona | Boundary | Rule |
|---|---|---|
| `claude`, and so each member but `lead` | the cleanup of a task | `Bash(agent-team task cleanup*)` |
| `adversarial-reviewer` | reading an old review or an old `log.md` in the archive | `Read(/{{team.work_dir}}/archive/*/log.md)`, `Read(/{{team.work_dir}}/archive/*/outputs/review-*.md)`, `Read(/{{team.work_dir}}/archive/*/review-*.md)` |

The first rule is a guard and not a boundary: a member that runs the command in another
form, for example with `go run`, does not match it.

### The choices

| Choice | Why this one | The other way, and what fails with it |
|---|---|---|
| The walk of the command removes the files of a worktree | It removes only what was checked, and a stop leaves a state that a second run knows | `git worktree remove`: it removes ignored files and an open merge with no word, and a file that comes after the check |
| `update-ref --no-deref -d` with the checked commit | git compares and removes in one step, with no worktree and no local default branch | `git branch -d`: it takes a branch that has an upstream of its own and did not land. With no `--no-deref`, a symbolic ref takes another branch with it |
| No `git switch --detach` | Nothing needs it when the worktree goes first | It rewrites files right before the removal, and runs the hooks of the repository |
| A task folder has `task-brief.md` or a brief | 18 of 49 archives of this project have a brief and no `task-brief.md` | Only `task-brief.md`: each old flat folder is refused |
| A record for each run, before the first removal | After a stop, nothing else names the worktrees, the repositories and the kept branch. A whole file that comes through a link cannot be cut | At the end: the second run writes a record that lacks what the first one removed. One file that each run appends to: a stop in the write makes each later run refuse |
| `cleanup.part`, then a hard link to the real name | A stop leaves no half copy under a real name | A new file under the real name: the next run refuses. A rename: it writes over a file |
| The bytes of each file, compared with the blob or with `git cat-file --filters` | It proves that git makes the file again, with no bit, time or filter in between | `git status`, also with a new index: it calls a file clean whose filter drops a line |
| The attributes of the commit (`--attr-source=HEAD`) | They are there after a stop, too | Those of the folder: a second run refuses good files. An order in which `.gitattributes` goes last: one more rule for the walk |
| A file that is not in the commit goes when the list `rebuilt_files` names it and git ignores it | A person wrote a pattern for the files that exist then. A new file that matches it later has no copy | The list alone: `coverage*` also takes the new file `internal/coverage_extra.go`. `.gitignore` alone: it also names settings and notes that nothing makes again |
| `.gitignore` goes after each other file in and below its folder | git says the same about each file that is left after a stop, with one small rule for the walk | The alphabet: a second run refuses `bin/`. The word of a record: it names folders, so a new file in them is lost |
| `.codegraph/` needs no line in `.gitignore` | agent-team makes this folder in each worktree | A refusal: a repository that does not ignore `.codegraph/` has no cleanup |
| The work root with its links resolved | The system and git name real paths | The path as typed: a mount is missed, and a worktree of the task looks like a foreign one |
| A made-up file name tests `rebuilt_files` | git says what a pattern means | A rule for the characters of a pattern: `[a-z]*` passes it |
| git reads the patterns | Users know the syntax, and one program decides | A matcher of our own: it differs from `.gitignore` in some case |
| `rebuilt_files` of the home project counts for each worktree | One list, in the file that the command reads already | The list of each repository: the team does not use the `.agent-team/` of another repository |
| No new schema version for the key | The old binary gives an error for the key in both cases | Version 3: each other file of the project then needs the new binary too |
| The remote is `origin`, or the only remote | It is the rule of most repositories, and a wrong remote would call lost work landed | A flag for the remote: a caller could name one that has the commits by accident |
| `flock` on the task folder keeps a second run out | It needs no file, and the system frees it | A lock file: it stays after a crash |
| All refusals at once | The user repairs all of them in one go | The first one only: one run for each |
| Exit 1 for a missing folder with no record | A typing mistake in the ID must not look like a finished cleanup | Exit 0: the lead reports a cleanup that did not happen |
| The deny rule is in `claude`, and `lead` removes it | A new persona has it with no more work | A rule in each persona: a forgotten one can run the command |
| Three more `Read` rules for the adversarial reviewer | The archive has all files now, also reviews and logs, which the live rules protect. A task from before the folder `outputs/` has its reviews at the top | Only `findings.md`: an old review can be read before the own findings. Only `outputs/`: 26 of the 30 old reviews of this project are at the top |
| The steps are a fragment, and not text in `lead.yaml` | A project with its own lead persona can include it | Text in `lead.yaml`: such a project copies it |
| A package of its own, `internal/taskclean` | `internal/taskfile` only reads. "One place removes" is a test over one package | In `taskfile`: the package that checks files can remove them |
| At most 20 lines for commits and for files in one refusal | The message stays readable for a branch with much work | All of them: a plan of hundreds of lines |

### The open states of git

git ends each of these states with a command of the user, and `git status --porcelain`
can be empty in each one. The cleanup refuses a worktree that has one (R23). The names come
from the manual pages of git 2.53.0: gitrevisions(7) lists the names that end in `_HEAD`,
and gitglossary(7), "ref", has the full list of the others. The tests let git make each
state, with the ref formats `files` and `reftable`.

| State | What shows it | Manual page |
|---|---|---|
| Merge | `MERGE_HEAD` | gitrevisions(7) |
| Changes that a merge put aside | `MERGE_AUTOSTASH` | git-merge(1), `--autostash` |
| Rebase, and am | `rebase-merge/`, `rebase-apply/` | None: a probe shows them |
| Cherry-pick, revert | `CHERRY_PICK_HEAD`, `REVERT_HEAD` | gitrevisions(7) |
| The rest of a list of cherry-picks or reverts | `sequencer/` | git-cherry-pick(1) and git-revert(1), "Sequencer subcommands" |
| Bisect | `BISECT_LOG` | None: a probe shows it |
| Merge of notes | `NOTES_MERGE_PARTIAL` | git-notes(1), "Notes merge strategies" |
| A ref of this worktree only | `refs/bisect/`, `refs/worktree/`, `refs/rewritten/` | git-worktree(1), "Refs" |

- `CHERRY_PICK_HEAD`, `REVERT_HEAD`, `MERGE_AUTOSTASH` and `NOTES_MERGE_PARTIAL` are refs.
  With the ref format `reftable` they are no files, so the command asks `git rev-parse` for
  them. A look for the files finds none, and the work is lost with no word.
- `git for-each-ref --include-root-refs` would name all of them in one call. A git before
  2.45 fails on this option, and then no worktree could be cleaned up.

These other names in the git folder of a worktree are no refusal:

| Name | Why its loss is allowed |
|---|---|
| `FETCH_HEAD` | The next fetch writes it again |
| `ORIG_HEAD` | It is a place in the past of HEAD, like an entry of the log. An open state that needs it has a row in the first table |
| `REBASE_HEAD`, `AUTO_MERGE`, `BISECT_HEAD`, `BISECT_EXPECTED_REV`, `NOTES_MERGE_REF` | git writes them as a part of a state of the first table, which is a refusal |
| `MERGE_MSG`, `SQUASH_MSG`, `COMMIT_EDITMSG` | The text of a message that no commit has. The changes themselves are in the index, which R20 checks |
| `config.worktree`, `info/sparse-checkout` | Settings of a worktree that goes |
| `logs/` | Old places of HEAD |

### Upgrade of a project

1. Install the new `agent-team` on each machine first. An older one refuses each command
   in a project whose `project.yaml` has the new key. Then run `agent-team lock`, and
   restart the team.
2. Add `rebuilt_files` to `project.yaml`. Without it, each ignored file outside
   `.codegraph/` is a refusal.
3. A project with its own lead persona on `core:personas/claude` includes
   `core:fragments/task-cleanup.md` in it, and removes the deny rule
   `Bash(agent-team task cleanup*)`. Without this, its lead has no cleanup step and
   cannot run the command.
4. A patch of `core:personas/claude` with a plain `tools.deny` list gets a build error,
   because the core `lead` removes a rule that the list does not have. The patch adds
   `Bash(agent-team task cleanup*)` to its list, or uses the map form.

## Rejected alternatives

- **Two commands, one to archive and one to remove.** A file can change between them.
- **The steps by hand.** One cleanup needed 366 paths, and the steps have the gaps of
  the next three.
- **`git worktree remove` for a worktree with files.** It removes ignored files, files
  behind an index bit and an open merge with no word.
- **`git status` as the proof that a file has a copy.** It runs the clean filter, which
  can drop a line.
- **`git branch -d`.** It takes a branch that has an upstream of its own and did not
  land, and it refuses a landed one in a main checkout that is behind.
- **`git worktree prune`.** It removes registrations of other tasks.
- **`os.RemoveAll`, or a removal by the shell.** Both also remove what came after the
  check.
- **A flag `--force`.** It would be the usual answer to a refusal.
- **The list of rebuilt files in the core.** `bin/` holds scripts in many projects.

## Rationale

The archives of this project grew from 55 to 367 files in three tasks, so nobody reads
the paths that go. A command can compare each byte and can say no. The probes of git
2.53.0 showed eight ways to lose work with no word.

## Related

- [Generator design](../20-config-generator.md#102-agent-team-task-cleanup): the steps,
  the refusals, the proof and what it does not cover.
- [Team workflow](../30-team-workflow.md#62-cleanup): when the lead cleans up.
- [Plan of this change](../80-development/plans/2026-12-24-task-cleanup-plan.md), with
  the probes.
