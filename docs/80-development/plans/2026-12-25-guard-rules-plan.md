# Plan: three small rules of the guard

Date: 2026-12-25. Items: `B-098`, `B-240`,
`B-241`, and points 5 and 6 of `B-254`.
Branch: `task/2026-12-24-guard-rules`, start tip `f9843a96`.

This plan holds no product code. T1 to T9 are the criteria of the task, L1 to L51 the rulings of the lead, and OD-1, OD-2 and OD-4 the decisions of the owner of 2026-12-25. Later rulings and decisions have their date in section 9 or in ADR 0055.
The trial is a copy of the guard with a first form of the rules. Its scripts and outputs are in
`outputs/data-developer-2/` of the task folder, later in its archive. They ran on Linux 7.0 with git 2.53.0,
bash and Python 3.14.4. The folder `review/` there has copies of the probes of the plan review, which ran on the trial too. The trial code is no draft of the change: the change starts with its failing tests.

## 1. The rules

Each rule says what a command does. The tables name the programs and options that do it today, and a test makes
them again from the help of the programs (section 3).

| Name | It refuses | For | Task |
|---|---|---|---|
| `environment` | A command that prints each variable of the session, when its output reaches a file | each member | T1 |
| `removal` | A command that takes away a path that was there, when the path is not in an own place of the member (1.1), or the guard cannot know it (1.2) | each member | T2 |
| `protected` (wider) | A command of `removal` whose target is a protected file, or a folder that holds one | each member | T2 |
| `git-shared` | A git command that can change a ref, an object or a worktree that other worktrees of the repository share, and each git command that the guard does not know | a git class | T3, part 1 |
| `git-discard` | A git command that can throw away a change that no commit has, in a worktree that is not an own one | a git class | T3, part 2 |
| the text that git runs | A command that git runs from its own arguments counts as a call of its own, so each rule of the guard reads it | each member | T3, part 3 |
| `git-force` (wider) | A push that can remove a ref of the remote (1.6) | the `coordinator` | OD-2 |
| `gh` | For the `coordinator`, each form that is not on the list of 1.5. For a `worktree` member, each form but the version and the help | a git class | T4 |
| `secret-read` (wider) | A program that reads a secret whose path is one part of a variable with a blank and no quotes (1.2) | each member | L32 |
| `hc` (narrower) | No longer `agent-team <command>` with `-h` or `--help` as the first word after the command | each member | T5 |

A new rule judges a program after the rules of today. So each refusal of today keeps its name (A4). The new
git rules and `gh` do not hold for a member with no git class, as the git rules of today (L3).

### 1.1 The own places

The guard compares the place of the entry that goes. It follows the links of the folder, and not the entry
itself, because `rm` removes a link and not its target. For a program that goes into a folder (`find`, `rsync`,
`tar`), it also checks the target of the link. The first row that fits decides:

| The path is in | Own place |
|---|---|
| the work folder of the team, `<task>/worktrees/<repo>/` | yes, when the task has a brief for this member (`briefs/brief-<member>.md` or a round file of it). Never the folder `<repo>` itself or its `.git` |
| the work folder, `<task>/outputs/data-<member>/` or `probes-<member>/` | yes, and the folder itself too |
| the work folder, a task folder `<task>/` and what is in it | only for the `coordinator` (OD-1), with the limits below |
| another part of the work folder | no |
| the project | only for a member with no git class, and never `.git` or the project folder itself |
| a temporary folder: `/tmp`, `/private/tmp`, `TMPDIR` | yes, and never the temporary folder itself |
| each other place | no |

- The work folder and the project come first, because a test or a probe can put them below `/tmp`.
- A `TMPDIR` that holds the home folder is no temporary folder for this rule (section 9).
- The brief is the sign for the worktree (L1), read at each call. I found no better one. The folder of the shell
  is the slip that the rule must stop. The record of the start names no task.
- The lead has no brief, so it has no own worktree. The one past call that this refuses is `git restore` in the worktree
  of a developer (section 4).

**The task folders of the lead** (OD-1, L12). The lead can remove files, empty folders and the task folder itself. The limits:

- Never a path in `worktrees/<repo>/`, and never a folder that holds a worktree. So `mv <task> /tmp/x` is refused while
  `worktrees/` has an entry. L12 does not name this case: the move takes the work of a developer with it.
- A task folder has a task ID as its name, in the form that `agent-team task cleanup` reads (`internal/taskclean/check.go:26`), with no `run-`
  after the date. So `archive/`, the folder of a run of the team, and a file next to the task folders are not in it.
- A protected file stays `protected`. A recursive `rm` has the limits of 1.7 too. `find <task> -delete` is `destructive` today while
  the folder holds a worktree. The new limit uses the same function, `worktree_roots`.

### 1.2 A path that a variable builds

The guard knows the value of a variable by rule S2 of `secret-read`. A path that it does not know is refused.
The arguments of `xargs`, the folder after `cd "$D"`, and a list of names that a program reads from a file or from its
input (`tar -T`, `zip -@`) are such paths. A recursive removal takes a variable only when it is surely set (1.7).

**A value with a blank.** bash splits the value of a variable outside quotes. So the guard makes the same words before any
rule reads the command (V1-2, L38): `F="/tmp/x/a <repo>/a.txt"; rm -f $F` is refused. In quotes, the value is one path. The rule `secret-read` had the
same gap: `F="a.txt .credentials.json"; cat $F` prints a login file and passes the guard of today. The split closes it
(L32, L33), and `cat "$F"` still passes. `blank-value.out` has the runs. The rule `protected` checks no destination that a variable
builds. This limit is in the design page, and it stays (L33).

Two forms pass (L16), with the count of harmless past calls:

| Easing | Refused without it | Refused with it | What can go wrong |
|---|---|---|---|
| E1. A path passes when its fixed start is in an own place, only the rest is unknown, and the text after the start has no `..` | 7 | 0 | The value holds `../..`, and the path leaves the folder. Or it names `.git` or a protected file below the start. With an empty value the path is the start itself, so the start must be in an own place too, but for `rm`, `unlink`, `shred` and `rmdir` (below). For the lead, `<task>/$f` is refused, because `$f` can name a worktree |
| E2. A variable that the call sets one time to `$(mktemp)`, with `-d`, `-q` and at most one fixed template, counts as a new path in the folder where `mktemp` makes it | 6 | 1 | `mktemp` fails and the value is empty: `rm -f "$D/x"` then names `/x` |

**An empty value** (V1-3, L24). `mv "<worktree>/$f" <target>` moved the whole worktree when `$f` was empty (`second-trial.out` of the review). `find`,
`rsync`, `tar` and `zip` emptied or removed the folder in the same way (`empty-value.out`). For these, the start of the path must be in an own place without
the unknown part. In the same run, `rm -f`, `unlink`, `shred -u` and `rmdir` removed nothing. C5 has each of the ten forms.

Two of the three calls of the group `name` use `C=<folder>` and `go -C $C`: S2 counts the `C` of `-C` as a second
use of the name. This plan does not change how S2 counts.

### 1.3 What takes a path away

`removers.py` ran 29 programs in throwaway folders, one time with no option and one time with each option of
their help: 1231 runs. These took a name away that was there. The rule is the effect, and the options are its forms of today. Each
short form of a long option counts, as `--rem` for `--remove-files` (V1-4):

| Program | When | Which paths |
|---|---|---|
| `rm`, `unlink`, `rmdir` | always | the operands. For `rmdir -p`, the first folder of the operand |
| `shred` | `-u`, `--remove` | the operands |
| `mv` | always | the sources (L10) |
| `find` | `-delete`; `-exec` and its forms with a program of this table | the start folders |
| `rsync` | `--del`, `--delete*`, `--force`; `--remove-source-files` | the destination; the sources |
| `tar` | `--remove-files`, `--recursive-unlink` | each word with no dash, in the folder of `-C`. With `-T`, `--add-file`, more than one `-C` or `TAR_OPTIONS` in the call, a path that the guard cannot know |
| `zip` | `-m`, `--move` | the operands. With `-@`, a path that the guard cannot know |
| `gzip`, `bzip2`, `xz`, `zstd --rm` | with no `-k`, `-c`, `-t`, `-l` | not in the rule: the content is in a new file next to the old name |

`--recursive-unlink` comes from the help of `tar`: no run showed it, because it needs an archive that is
unpacked. The test has such an archive. A write over a file that exists is no removal (L10).

`removal_probe.py` compared 57 forms in 10 places with what bash removed: 570 runs. In 215 runs something
outside the own places went, and the rule refused it. In 5 runs it went and the rule passed: a link that the
same call makes (`ln -s <folder> l; rm -f l/f` in an own place, section 5). In 30 runs the rule refused and nothing went:
10 with `xargs`, 15 with a folder that was not empty, and 5 with a `git bisect` that ended before its command.

### 1.4 git

The table of the forms is in section 6. The rule has two lists, and a command on neither list is refused:

- **Free:** the commands that change nothing shared and throw nothing away. `git help -a` has 151 commands.
- **By form:** `branch`, `checkout`, `checkout-index`, `clean`, `fetch`, `multi-pack-index`, `notes`, `pull`,
  `read-tree`, `rebase`, `reflog`, `refs`, `replace`, `reset`, `restore`, `rm`, `sparse-checkout`, `submodule`,
  `switch`, `symbolic-ref`, `tag`, `worktree`.

So an alias of a config, a program `git-<name>` of the user and a command of a later git are refused, with no list
of bad names. `git-<name>` as a program is refused as `git-form`.

**A throwaway repository** (L5) is one whose folder and shared git folder are both below a temporary folder, and not in the
project or the work folder. A linked worktree of the project below `/tmp` shares its refs with the project, so the rules hold
there. So they do in a folder whose `.git` is a link to the one of the project: the guard follows the link.

The exemption covers a command that acts on that repository itself (V1-1, L22): `update-ref`, `gc`, `reset --hard`, `branch -f`. A command that can
reach another repository stays refused there: `send-pack`, `http-push`, and each command that the guard does not know, such as an alias. In a scratch clone,
`git send-pack <remote> +HEAD:refs/heads/main` moved the branch of the remote, and so did an alias for `push` (`second-trial.out` of the review).

**A fetch** (V1-4, L25). A `fetch` or `pull` that can move or remove a local tag or branch is `git-shared`: with a colon, `--refmap`, `--force`, `--prune-tags` or
`--stdin`. `--force` counts with no look at the tags, because a config can add them. `--prune`, `--tags` and `remote update` alone pass. A `rebase` that names a
branch writes that branch, so it passes only for the branch of the task of the worktree. Four past calls did that with a detached `HEAD`.

**The text that git runs.** `rebase --exec`, `submodule foreach`, `bisect run`, `difftool --extcmd`,
the filters of `filter-branch`, `grep -O`, and `--upload-pack`, `--receive-pack` and `--exec` of the commands
for remotes. The guard reads the text as a call in the top folder of the worktree, in a shell of its own. So
a `cd` in it is fine. The closed list of shells and wrappers does not change.

### 1.5 gh

The source is the output of `gh help reference` of gh 2.95.0, which the lead ran. It has 230 commands with 1123 options that take a value.
`gh_forms.py` judged each of them. The text changed three things that my memory had wrong:

- **`--help` can be a value.** `gh pr merge --body --help` merges. The first form of the rule passed 715 such forms for the lead. Now only words that
  are no option can come before `--help`, and none of the 1123 passes on a command that is not on the list.
- **`-h` is no help everywhere.** In `auth` and `config` it names a host, so the rule takes only `--help`.
- **`pr create` can push** also with `--dry-run` ("May still push git changes").

The text shows `-R` before the subcommand only for `gh pr`. For `run`, `issue` and the others it is from memory.

| Form of the `coordinator` | Writes a file? | Changes the repository? |
|---|---|---|
| `run`, `workflow`, `issue`, `pr`, `repo`, `release` with `list` or `view` | no | no |
| `issue status`, `pr status`, `pr diff`, `pr checks`, `run watch`, `search ...` | no | no |
| `auth status`, with no `-t` and no `--show-token` | no | no |
| `--version`, `help`, and `--help` as the last word, after words that are no option | no | no |
| `pr create` | no | yes: it opens a pull request and can push the branch. The owner allows it on request |
| `api` with GET: no `-X` other than GET, no field, no `--input`, no `graphql`, no header `X-HTTP-Method-Override` | `--cache` writes the cache of `gh` | no |

An option before the group, a word that a variable builds and `gh` behind `xargs` are refused, because the
guard cannot say which form runs. An alias or an extension is on no list, so it is refused.

### 1.6 A push that removes a ref of the remote

The owner put this rule into the task (OD-2). It concerns only the lead, because the guard refuses each push of a
`worktree` member. When a remote branch must go, the user removes it. The reason is one of the lead, not of the owner (L29): no local copy
can bring back the commits of others.

**Rule.** `git-force` also refuses a push that can remove a ref of the remote. A push removes a ref in two ways:

- It sends nothing to a named ref. That is a refspec with an empty source and a target, or each name after `--delete`.
- It makes the remote like the local side, so a ref that is only on the remote goes: `--prune` and `--mirror`.

A word that starts with a part that the guard cannot know can have an empty source, so it is refused too. `"task/$b:main"`
has a fixed start, so it passes. `:` alone has no target: git pushes the branches that both sides have.

`push_delete.py` ran 18 forms against a throwaway bare remote. The remote had the branches `main`, `other` and `gone`, and the
local side had no `gone`:

| Form | Removed on the remote | Guard of today | The rule |
|---|---|---|---|
| `git push origin other`, `git push origin main:other` | nothing | passes | passes |
| `git push origin :` | nothing; `main` moved forward | passes | passes |
| `:other`, `:refs/heads/other`, `main :other` | `other` | passes | refused |
| `+:other` | `other` | `git-force` | the same |
| `--delete`, `--del`, `-d`, `-qd` with `other` | `other` | passes | refused |
| `--prune origin :`, `--prune --all origin` | `gone` | passes | refused |
| `--mirror origin` | `gone` | `git-force` | the same |
| `r=:other; git push origin $r` | `other` | passes | refused |
| `git push origin` with `remote.origin.push` = `:other` in the config | `other` | passes | passes, uncovered |
| `git push origin` with `remote.origin.mirror` = `true` in the config | `gone` | passes | passes, uncovered |

**Cost.** The trial judged 47 past calls with a push. It refuses none, and none has a ref that the guard cannot know.

### 1.7 A recursive delete of a known path

The owner decided OD-4 on 2026-12-25: a recursive delete in a known path is fine, and an empty variable or a malformed path must not
delete something else. Before, the rule `destructive` refused each `rm` with a recursive option.

**Rule.** A recursive `rm` passes when the call itself says which paths go, each one is in an own place of the member (1.1), and
none of them holds more than the work that the member made there. Each limit follows from one of these three parts:

| Limit | What fails without it |
|---|---|
| The variable at the start is surely set (below) | With an empty value, `rm -r "$D"/*` takes `/*` |
| Each path has the simple form (OD-13): written out, or one variable in double quotes at the start, then plain text, then at most one bare `/*` as the last two characters | bash splits a value, joins names, and expands braces and globs: `rm -rf $D{a,b}/*` takes `/*`, `rm -rf /tmp/{x},../proj}` leaves `/tmp`, and `LC_ALL=C; rm -rf /tmp/r/??` takes a repository `é` |
| No result of a program in any place of the path. Only the result of `mktemp` passes, as `"${D:?}"` in quotes (L59) | The program can fail, and its result is empty then. `:?` stops the command for an empty value. It accepts `/` or a value from outside, so each other limit holds |
| The path starts with `/` | A `cd` that fails changes what a relative path names. An unquoted `~` is refused too: with an empty `HOME` it is `/` |
| Each path is in an own place, after links and `..` are resolved | The path names the work of another person |
| It is not `/`, the home, a temporary folder, the project, the work root or a worktree, and no folder above one of them | One call takes the work of many tasks |
| It is not the top of a repository, its `.git`, or something in a `.git` or a bare repository, also not below a temporary folder | It can hold commits that no other place has: `/tmp/x/clone/.git/*` takes them all |
| The folder of a last `/*` is not such a broad folder | Other sessions have files next to those of the member: `/tmp/*` |
| With a glob, nothing in the call can change what a glob names: no `dotglob`, `globstar`, `nocaseglob`, `globasciiranges` or `GLOBIGNORE` in its text, and nothing that can change a variable out of plain sight | `shopt -s dotglob; rm -r /tmp/x/clone/*` takes the `.git` of a repository |

**A variable that is surely set.** bash must run the assignment before the delete, in the same shell. So the assignment is:

- the only one of this name, and the only place that names the variable without `$`;
- a command of its own, so not `D=/tmp/x rm -r "$D"`, where bash expands `$D` before it sets it;
- before the delete, in the list of commands that holds the delete or in one around it, so not in another subshell, branch, loop or function;
- not behind `&&` or `||`, not in a pipe and not in a list that `&` ends, because then bash can skip it or lose it (L76);
- of a value that is not empty and is fixed text itself, or has only variables that are surely set.

A name that bash sets by itself, such as `PWD` or `REPLY`, is never surely set. When the call names `IFS`, no variable is, because `IFS`
changes how a value is split. The same holds when something in the call can change a variable that the text does not name in plain
sight (L77): a script (`source`), a text that a builtin runs (`eval`, `trap`), arithmetic, a reference (`declare -n`, `${!N}`), or a builtin such as
`unset` or `read` with a word that the guard cannot read as plain text. The design page has the list. bash gives the builtins and
judges each form.

Rule S2 of `secret-read` stays as it is. It asks if a value can name a secret, so there a value that is only possible must count. Here, a value that is only possible must not.

**What stays refused** (L46, L50): a recursive `rm` behind `xargs` or `find -exec`, because the paths come when it runs. `find -delete`, `chmod -R` and
the other rows of the table do not change: they take only literal absolute paths that are not broad, so no variable and no glob gets through.

**The dialog of Claude Code.** Claude Code has its own check for an `rm` with a variable that can be empty. It is not a part of the guard, so a
recursive delete that the guard passes can still open a dialog.

## 2. The reasons that a member reads

Each text says what to do instead, and none names a command that operating rule 1 forbids (A3).

| Rule | Text |
|---|---|
| `environment` | do not write the whole environment of the session into a file: it can hold a secret. Name the variables, as in `` `printenv HOME PATH > <file>` ``. For the names alone, use `` `compgen -e > <file>` `` |
| `removal` | `'<path>'` is not a place where this member removes files (or: the guard cannot know the path `'<word>'`). A member removes files only in its own worktree, in its own data or probe folder in outputs/, and below a temporary folder. Give the path as text, or set its variable one time with `` `NAME=<text>` `` in the same call. For another place, ask the lead |
| `removal`, the `coordinator` | `'<path>'` is not a place where the lead removes files (or: the guard cannot know the path). The lead removes files in its data folder, in a task folder outside `worktrees/`, and below a temporary folder. Remove a worktree with `` `git worktree remove` `` first. For another place, ask the user |
| `git-force`, a push that removes a ref | this push can remove a branch or a tag of the remote. Name the branch to push, as in `` `git push origin <branch>` ``. Ask the user to remove a remote branch |
| `git-shared` | this form of `` `git <name>` `` can change refs or files that all worktrees of the repository share. Work on the branch of your task, and ask the lead for a change of another ref or worktree |
| `git-shared`, a command that it does not know | the guard does not know `` `git <name>` ``, so it can change what all worktrees share. Write an alias out in full, and ask the lead for another command |
| `git-discard` | this form of `` `git <name>` `` can throw away changes that no commit has, and `'<folder>'` is not a worktree of a task with a brief for you. Ask the lead |
| `gh`, a `worktree` member | only the lead uses gh, because it has the login of the user. Ask the lead for what you need from GitHub |
| `gh`, the `coordinator` | the lead uses gh only to read runs, workflows, issues, pull requests, releases and repositories, and for `` `gh pr create` `` when the user asks. Ask the user to run another command |
| `destructive`, a recursive `rm` | One text for each limit of 1.7: the path is not in the simple form, unknown, not absolute, in a broad glob, broad, or a repository. Each one says to write the path or the names out. The first one says which part is not simple, and shows `` `rm -r -- /tmp/x/a` `` and `` `rm -r -- "${D:?}"/*` ``. The second one names `` `"${D:?}"` `` for a folder of `` `mktemp -d` `` |

For a member with no git class, the text of `removal` says "in the project" in place of the worktree.
The lead is a `coordinator` too: its texts of `git-shared` and `git-discard` end with "Ask the user".

## 3. The criteria and the tests

Each test gets its forms from the rule and from a source other than the guard (A1). Each one counts its cases
against a fixed number. "Red" is the run that must fail before the code. Each red run is on the guard of today.

| ID | Serves | Criterion | Test | Red, on the guard of today |
|---|---|---|---|---|
| C1 | T1 | A dump that reaches a file is refused: a redirection of its own or of a group, a pipe, `tee`, `sort -o`, a substitution, `exec > f` before it, a second descriptor (`env 3> f >&3`), a file below `/dev/shm`. A dump that is only shown passes, and so do named variables and `env -i` | `TestGuardEnvironmentFormsAgreeWithBash`. Programs: each builtin of `compgen -b` and `env`, `printenv`, with each option of their help. bash runs each one with two made-up variables, and a file with both is a dump. It takes each such program through each way into a file | `env > f` passes |
| C2 | T2 | The decision is refusal when an entry outside the own places goes | `TestGuardRemovalFormsAgreeWithBash`: the forms and places of `removal_probe.py`, each form of P1-2 of the security review, and a value with two paths and no quotes in each order (V1-2) | `rm -f <other task>/f` passes |
| C3 | T2, A1 | Each option that takes a path away is in the table | `TestGuardRemoversComeFromHelp`: each option of the recorded help, each short form that the program takes, and a list of names from a file and from the input, run in a throwaway folder. A program that the system lacks is skipped, and the test names it. At most 5 can be skipped | `zip -m`, `tar --remove-files` |
| C4 | T2 | The own places of 1.1: a brief, only a round file, no brief, the brief of `developer-2` for `developer`, briefs in two tasks, a link out of an own place, `TMPDIR` that holds the home folder, no work folder, a member with no class. For the lead: a file, an empty folder and the task folder itself pass. Each limit has a near form that is refused: `worktrees/<repo>`, the task folder with a worktree in it, `<task>/$f`, `archive/`, the folder of a run, a file next to the task folders, a protected file, `rm -r`, and the same path for a developer | `TestGuardOwnPlaces` | the worktree of a task with no brief; `mv <task> /tmp/x` of the lead passes |
| C5 | T2 | The unknown paths of 1.2, and E1 and E2, each with a near form that is refused. `mv`, `find`, `rsync`, `tar` and `zip` with an empty value, for a developer, the lead and a member with no class (V1-3) | `TestGuardRemovalOfBuiltPath` | `rm -f "$D/x"` passes |
| C6 | T2 | A protected file as the target, and a folder that holds one, is refused as `protected` | rows of `guard-cases.json` | `rm -f <refusal log>` passes |
| C7 | T3 | A git form that changes something shared is refused | `TestGuardGitSharedAgreesWithGit`, below, and `TestGuardGitReadsShortOptions` for the short forms of an option | `git update-ref` passes |
| C8 | T3 | A git form that throws a change away is refused in a worktree of another task, and passes in an own one | `TestGuardGitSharedAgreesWithGit`, below, which checks both rules | `git reset --hard` passes there |
| C9 | T3 | The rules look at the repository: a throwaway repository, a linked worktree of the project below `/tmp`, a link to its `.git`, `-C` of a `coordinator`. The four forms of V1-1 in a scratch clone are refused, and `update-ref`, `gc`, `reset --hard` and `branch -f` pass | `TestGuardThrowawayRepository` | `git branch -f` passes in the linked worktree |
| C10 | T3 | The text that git runs is a call of its own | `TestGuardGitTextAgreesWithGit`: each place of section 6 in each spelling (`-u`, `-yx`, a short form of a long option), with a removal, `rm -rf`, a shell with `-c` and a harmless command. git runs each one in a throwaway repository | `git rebase --exec 'rm -rf <folder>'` passes |
| C11 | T3 | `git worktree`: `add`, `remove` and `prune` for the `coordinator`, `--force` in each short form for nobody, `list` for each | rows of `guard-cases.json` | `git worktree remove --forc` passes |
| C19 | T3, OD-2 | A push that removes a ref of the remote is refused, and each other push of the table of 1.6 passes | `TestGuardPushRemovesNoRef`: each option of `git push -h`, with each refspec of the table and one that the guard cannot know. git runs each one against a throwaway remote, and the test compares its refs. The test itself runs `git push -h`: the guard refuses this call of a member | `git push origin :other` passes |
| C12 | T4 | Only the list of 1.5 passes | `TestGuardGH`: each command and subcommand of the recorded help of `gh`, with no word, with an operand, with `--help`, and with `--help` as the value of each option, for three classes. The list of the reads is in the test, too. It does not run `gh` | `gh repo delete` passes |
| C13 | T5 | `-h` and `--help` pass as the first word after `start`, `stop`, `hc` and `status`, and in no other place. `agent-team help start` and `help stop` pass | `TestGuardHC`. The task `B-246` has the test of the help itself (L13) | `agent-team start --help` is refused |
| C14 | T6 | 32 options `-C` pass and 33 are refused | `TestGuardOptionFolders`. Tests only: the text was wrong and not the code. Mutants: `MAX_FOLDERS` 62, 63 and 65. 32 options give 63 folders and 33 give 65. Three `cd` and 13 options give 64, which only the limit 63 refuses | control run of the mutants |
| C15 | T6 | `cat "$f"` passes in a folder with a visible link to the login file | a call of `TestGuardSecretRead`. Tests only. Mutant: no `not ANY_NAME.search(name)` | control run of the mutant |
| C20 | L32 | A secret as one part of a value with a blank and no quotes is refused, in each order and after an option. With quotes it passes. Each rule sees the words that bash makes of a value (L38) | a call of `TestGuardSecretReadAgreesWithBash`, and `TestGuardSplitsValuesAsBash` | `F="a.txt <login file>"; cat $F` passes |
| C16 | A3 | Each text of section 2 names its way out, and none has `-delete`, `rm -rf` or `git clean` | `TestGuardReasons` | the text of `rm` names `find ... -delete` |
| C21 | T9 | A recursive `rm` passes only when what it takes is in an own place, and each form of 1.7 is refused also when nothing is lost | `TestGuardRecursiveRemovalAgreesWithBash`: each target with each way to build the path and each way to write `rm -r`. bash runs each form with a program `rm` of the test, which sends each path outside the throwaway folder to a made-up root | `rm -r <own place>` is refused |
| C22 | T9 | Each form that OD-4 names is refused with a reason that says what to do. The same form with a variable that is surely set passes | `TestGuardRecursiveRemoval` | the control is refused |
| C23 | T9 | No name that bash sets by itself is surely set | `TestGuardShellVariables`: bash prints its variables, and the test looks which ones keep a value | the names do not exist |
| C24 | R2-1, R2-6 | A variable is surely set only when bash gives it its value in each order of commands, also with `:?` in a value | `TestGuardShapesAgreeWithBash`: each shape of 2 to 4 commands with 6 operators and one group, judged by bash | 1,786 shapes where bash runs `rm` with no value pass |
| C25 | R2-2 | A call where something can change the variable is refused | `TestGuardBuiltinsAgreeWithBash`: each builtin of `compgen -b` with each option letter, then each way that changes the variable with each spelling of the name | `unset "${N#a}"` and `exec {D}>f` pass |
| C26 | R2-3 | A word that makes the guard refuse a call counts only as a command | `TestGuardWordCountsOnlyAsCommand`: the words of `compgen -bk` and each text in the code of the guard | `ls .` before the `rm` is refused |
| C27 | R2-5 | No `..` passes behind a folder of `mktemp`. Each line of the list "Not covered by `destructive`" passes and does what it says | `TestGuardRecursiveRemovalAgreesWithBash`, `TestGuardRecursiveNotCovered` | `rm -r -- "${D:?}/../b"` passes. The list does not exist |
| C28 | T9, OD-13 | No recursive `rm` that passes takes a path outside the own places, a root, the top of a repository or a `.git` | `TestGuardRandomWordsOfRemoval`: 8,000 random calls from a fixed seed, and bash gives the words of each `rm`. `AGENT_TEAM_RANDOM_RM=<seed>:<count>` makes a longer run | the guard without this rule passes 94 calls that take such a path |
| C29 | T9 | Each way to change what a glob names, that makes it name more, is refused with a glob | `TestGuardGlobSettingsAgreeWithBash`: each option that `shopt` and `set` list, and each way to set `GLOBIGNORE`, judged by bash | `shopt -u globasciiranges` and `[ -v x[GLOBIGNORE=0] ]` pass |
| C30 | T8 | The page says which commands of the table "Destructive commands" need an own place | `TestGuardDestructiveOutsideOwnPlaces`: each row with a path in another repository | the page promises the check for `chmod -R` |
| C31 | T9, OD-13 | A recursive `rm` passes only with words in the simple form, and the reason shows it | `TestGuardRecursiveSimpleForm`: a table with a passing and a refused path for each part of the form. `TestGuardRandomWordsOfRemoval` decides the form a second time with code of its own | `rm -r "$D"/{a,b}` passes |
| C32 | T2, T9 | The guard and bash make the same words of a brace, for each rule | `TestGuardBracesAgreeWithBash`: each word of up to 6 characters, and with quoted ones up to 4 pieces | 359 of 17,196 words differ |
| C33 | T9 | The locale does not change what a last `/*` names | `TestGuardRecursiveLocale` | `LC_ALL=C; rm -rf /tmp/r/??` passes |
| C34 | T1 | Each option of `declare` and `typeset`, alone and in pairs, counts as a dump when bash prints the environment | `TestGuardEnvironmentFormsAgreeWithBash`, the set `attributes` | 2,412 of 3,056 forms that print it pass |
| C35 | OD-14 | No text in front of a command hides it from the guard | `TestGuardHiddenCommand`: 40,000 random texts from a fixed seed, each with a forbidden command behind it. `bash -n` says where bash can read a command | `[[ = ]]; rm -f /usr/x/a; echo ]]` and `: $[ a # ]` with a command on the next line pass |
| C36 | T9 | A slash at the end of a link names its folder | `TestGuardRandomWordsOfRemoval` with links, and rows of `TestGuardRecursiveRemoval` | `rm -rf <link to .git/objects>/` passes |
| C37 | T1 | A dump that a compound command reads and writes into a file is refused, in each way to give it input | `TestGuardEnvironmentFormsAgreeWithBash`, the set `inputs`, and `TestGuardCompoundHeredoc` | `{ cat >>f; } < <(env)` passes |
| C17 | T8 | Each line of the two new lists "Not covered by" passes and does what it says | the helper `notCovered`, used by C1, C2, C7 and C8 | the lists do not exist |
| C18 | T7 | No past call is refused but those that the owner accepts | the trial of section 4, again on the last tip, with the guard of the branch | not a test of the suite: the calls hold data of the user |

**C7 and C8.** The commands come from a recorded `git help -a`, and the options from a recorded
`git <command> -h`, both of git 2.53.0, so the counts are fixed. Each form runs in a repository with a linked
worktree, a second worktree, a branch and a tag that nothing has checked out, notes, and a commit that no ref names.

- In `make test`: each command with no option and each list of operands, and each option of the commands
  "by form" with the lists that showed an effect in the probe (`TestGuardGitCommandsAgreeWithGit` and `TestGuardGitSharedAgreesWithGit`).
  Each option of `fetch` also runs with `--tags` and with `-f`. The own worktree is clean for `rebase`.
- The full set runs with `-tags live` (`TestLiveGuardGitForms`): each option of each command of the installed git with 16 lists of operands.
  git runs the forms that the guard passes, 66,589 with git 2.53.0. This took 6 minutes at a load of 40.
- A form that the installed git does not know changes nothing, so it does not fail. A second test compares
  the recorded list with the installed `git help -a` with `-tags live` (`TestLiveGuardGitCommands`), and names each new command.

**The time** (V1-8, L28). Each test that runs programs takes at most 30 seconds with `-race`, or it is split into parallel subtests, or its long part has
`-tags live`. Its step measures the wall time, the CPU time and the load. The probe of C2 took 40.1 seconds alone, so C2 makes one layout for each
place and copies it, and each place is a parallel subtest. C1, C3, C5, C7, C10 and C19 are parallel subtests too, one for each program or command.

**Order of the work.** W1: C13 to C15. W2: C1. W3: C4, C6, C2, C3, C5, and the text of L8. C20 goes with C2, which has its function. W4: C9, C7, C8, C11, C19.
W5: C10. W6: C12. W7: C16, C17, C18 and the mutants. Each step has its docs in its commit.

## 4. The trial on the past calls

`trial.py` judged each past `Bash` and `Monitor` call with the guard of today and with the trial, for the member
that made it, and with the real folders. The table is with E1 and E2.

| Count | Calls |
|---|---|
| Past calls | 31,202 |
| Not readable by today's parser (`parse`) | 3 |
| Refused by today's guard, `parse` included | 3,566 |
| Passed today, refused by a new rule | 22 (34 without E1 and E2) |
| `environment` / `git-shared` / `gh` / `git-discard` / `removal` | 0 / 0 / 11 / 1 / 10 |
| `secret-read`, for the part of L32 | 0 |
| Calls with a push that the rule of 1.6 judged / refused | 47 / 0 |
| Refused today, passed by the trial | 1 (`agent-team start --help`) |

- The 144 calls with which the lead cleaned task folders by hand all pass, and none needs more than L12 gives.
- The list for the owner is `refused.md`. Each of the 22 calls was in the list of the first round, and the owner asked for no change of their groups.
  The control file has 198 calls, and each one gets the decision that it names.
- The slowest call took 0.102 CPU seconds, and 0.102 with the guard of today, at a load of 9 to 10. The limit is 10 seconds. A made-up call with
  2000 subshells took 4.73 seconds, at a load of 8.
- **What the trial misses.** A call that today's guard refuses says nothing about its new form. A script file is one call
  to the guard. 630 judgments were in a scratch folder that is gone: the trial took it as a throwaway
  repository. A glob in a folder that is gone names no file. A task folder that is gone holds no
  worktree, so the trial does not show if a past call named a folder that held one then.

## 5. What stays uncovered

`uncovered.py` judged 27 of these forms with the trial. Each one passes, and a near form of each is refused.

| Rule | It does not cover |
|---|---|
| `environment` | a script or an interpreter; a variable that holds the dump (`X=$(env); echo "$X" > f`); a shell function; `jq` with `env` or `$ENV`, `awk` with `ENVIRON`, `make -p`: a rule for each program that can print it has no end. A filter after a dump is refused although it can be harmless (`env \| cut -d= -f1 > f`): no past call did it, and a rule for each filter is a longer list (L26) |
| `removal` | a script, `make`, `go clean`, an interpreter; a program that the table does not have, such as `busybox rm` or `trash`; a compressor; a write over a file, also by `git archive -o` and `git interpret-trailers --in-place`; a link to a folder that the same call makes; a `cd` that fails or goes through `CDPATH`; a `cd` in a pipe, after `\|\|` or in a function, where the guard takes the last folder; a value that `IFS` splits at another character than a blank; with E1, a value that holds `..`, or names `.git` or a protected file; with E2, a `mktemp` that fails, so `rm -f "$D/x"` names `/x`; a slip of the lead in the folder of an open task (OD-1); a reviewer in the worktree of a developer, because the task has a brief for both (L1); a program behind a wrapper that is not on the closed list (ADR 0044) |
| `destructive` for a recursive `rm` | an option in a variable or in a brace; a link in an own place that the same call makes; a function or a program with the name `mktemp` (L78); a program behind a wrapper that is not on the closed list (ADR 0044) |
| `git-shared` | a change of the branch that is checked out, also after a `switch` to another one; `git branch -d`, which git allows only for a merged branch (as today); a new branch or tag; a push that removes a ref because of the config (`remote.<name>.push`, `remote.<name>.mirror`), or in a script; what a hook, a config of the repository or a script does; an exported `GIT_DIR` |
| `git-discard` | a reviewer in the worktree of a developer (L1); `git diff \| git apply -R` and `git mv -f`, which are normal edits of a file; `git merge --abort` and the like, which drop the work on a conflict; `git checkout -m` and `git switch -m`, which can leave conflict marks; `--autostash`; a program other than git that writes over the file |
| `secret-read` | a value that `IFS` splits at another character than a blank |
| the text that git runs | an alias or a tool of a config; `GIT_EDITOR` and other variables; for a member with no git class, an alias on the command line |
| `gh` | `--help` after an alias or an extension, which can run it; `curl` and other programs that talk to GitHub; a script; a member with no git class (L3) |

`B-241` part 4 has no comparison with git, because `gh` acts on GitHub. C12 checks it against the help of `gh`.

**macOS** (A6). No run was possible. From the code: `/private/tmp` counts, and the guard resolves `/tmp` and
`TMPDIR` to their real paths. From memory: `mv` and `rmdir` of BSD know no `-t` and no long options, `tar` there has
no `--remove-files`, `rm` has `-P`, `-W` and `-x`, and `find` takes `-E`, `-X`, `-s`, `-d` and `-f` before the
start folder. The guard reads an option of `rm` that it does not know as one with no value. It finds no start
folder after `find -E`, so it refuses the call. `shred` is not there. C2 and C3 run in `platforms.yml`, which only the owner starts.

## 6. The forms of git

Source: `git help -a`, `git <command> -h` and the manual pages of git 2.53.0, and `git_probe.py`. The probe ran
38,892 forms of 104 commands. A second run, with a branch on an older commit and a look at the reflogs, had 10,800 forms of
13 commands. It found one hole in the first table of the trial: `git fetch --recurse-submodules . HEAD:refs/heads/other`
passed, because the option is the start of a listed one that takes a value. After the fix, 1808 forms of `fetch` and `pull`
ran, 156 changed something shared, and none of them passes.

"Own" is an own worktree or a throwaway repository. "No" is refused, and passes in a throwaway repository when the command acts on that
repository itself. `send-pack`, `http-push`, a command that the guard does not know, and an alias stay refused there (1.4).

| Form | Effect | `worktree` | `coordinator` |
|---|---|---|---|
| **Shared refs, objects and worktrees** | | | |
| `update-ref`, `symbolic-ref` with a second operand, `-d` or `-m`, `replace` but its list, `refs migrate` and `optimize`, `pack-refs`, `fast-import`, `replay` | writes refs | no | no |
| `filter-branch`, `filter-repo` | writes each branch again | no | no |
| `branch -f`, `-m`, `-M`, `-C`; `checkout -B`; `switch -C`; `tag -d`, `tag -f`; `rebase --update-refs` | moves or removes a ref that exists | no | no |
| `branch -d` | removes a merged branch | yes, as today | yes, as today |
| `branch -D`, `branch -d -f` | removes a branch | no, as today | no, as today |
| `fetch` and `pull` with `<source>:<target>`, `--refmap`, `--force`, `--prune-tags` or `--stdin` | can move or remove a local branch or tag | no | no |
| `fetch` and `pull` in another form, `remote update` | writes `refs/remotes/`, and adds new tags | yes | yes |
| `rebase` with a branch as its second operand, or with `--root` and a branch | writes that branch | only the branch `task/<task>` of the own worktree | no |
| `notes` but `list`, `show`, `get-ref` | writes `refs/notes/` | no | no |
| `reflog expire`, `delete`, `drop`, `write` | loses the way back to old commits | no | no |
| `gc`, `prune`, `prune-packed`, `repack`, `maintenance`, `multi-pack-index` but `verify` | can remove objects | no | no |
| `send-pack`, `http-push`, `http-backend`, `daemon` | pushes or serves with no `push` | no, everywhere | no, everywhere |
| `receive-pack`, `fetch-pack` | writes the refs or the objects of the repository | no | no |
| `push` with a ref to send | writes the remote | no, as today | yes, with no force, as today |
| `push` with an empty source, `--delete`, `--prune` or `--mirror` | removes a ref of the remote | no, as today | no |
| `stash` | the shared stash | no, as today | no, as today |
| `worktree list` | reads | yes | yes |
| `worktree add`, `remove`, `prune` | the list of worktrees | no | yes, with no `--force` and no `-B` |
| `worktree move`, `lock`, `unlock`, `repair` | the same | no | no |
| **Files of the worktree** | | | |
| `reset --hard`, `--merge`; `restore`, but with only `--staged`; `checkout -f`, `-p`, `--ours`, `--theirs` or with a path; `switch -f`, `--discard-changes` | loses changes that no commit has | own | own |
| `clean` with no `-n`; `rm` with no `--cached` and no `-n`; `read-tree -u`, `--reset`; `checkout-index -f` with no `--prefix`; `sparse-checkout` but `list`; `submodule deinit`, `update --force` | removes or replaces files | own | own |
| **Text that git runs** | | | |
| `rebase -x`, `--exec`; `submodule foreach`; `bisect run`; `grep -O`; `clone -u`; `--upload-pack`, `--receive-pack`, `--exec` of `fetch`, `pull`, `clone`, `ls-remote`, `push`, `archive` | a shell or a program runs | as a call of its own | as a call of its own |
| `difftool -x`, also in a cluster (`-yx`); `filter-branch` with a filter, `fetch-pack`, `send-pack` | the same | no | no |
| `merge-index`, `mergetool`, `for-each-repo`, `hook run`, `instaweb`, `send-email`, `credential` and its helpers | a program of a config runs, or a login is printed | no | no |
| An alias, a program `git-<name>` | unknown | no | no |

For a member with no git class, only the rows of the text hold, also those of `difftool` and `filter-branch`.
Not in this git: `filter-repo` is a program of its own (`/usr/bin/git-filter-repo`), and no `git lfs` is installed.

## 7. Changed files and their dependents

| File | Change | W |
|---|---|---|
| `internal/claude/guard.py` | The parser notes where the output of a command goes. The rules of section 1, next to "Folders", "The rules for one program" and `history`. `destructive_refusal` gets the text of L8. `check_hc` gets `--help` | W1 to W6 |
| `internal/claude/testdata/guard-cases.json`, `guard_test.go` | The 8 rows below, new rows, and the name of the task in the fixture | W3, W4 |
| `internal/claude/guard_removal_test.go`, `guard_environment_test.go`, `guard_gitshared_test.go`, `guard_gh_test.go` (new) | C1 to C5, C7 to C10, C12, C19 | W2 to W6 |
| `internal/claude/testdata/help/` (new) | The recorded help of git, of the programs of 1.3 and of `gh` | W3, W4, W6 |
| `internal/claude/guard_secrets_test.go`, `guard_herdr_test.go`, `guard_record_test.go` | C13 to C16 | W1, W7 |
| `internal/session/testdata/golden/` | 9 copies of `guard.py`, which the tests write again | each |
| `docs/20-config-generator.md`, `docs/07-user-guide.md` or `README.md` (8.3), `docs/40-orchestrator.md` | Section 8 | each |
| `docs/90-decisions/0055-*.md`, its index, the status lines of ADR 0044 and ADR 0053 | Section 8 | W2, then each |
| `B-098`, `B-240`, `B-241`, `B-254` and the index of the backlog | The three items close with the landing. `B-254` loses points 5 and 6, and the point on `MAX_WORDS` | W7 |

**The tests of today that change.** The tests of `internal/claude` ran on the trial in a scratch copy. The fixture calls its task `t1`, which is no
task ID, so it gets the name `2026-12-01-t1`. With it, the guard of today passes. On the trial, 16 cases failed, each one a
pass that a new rule refuses. No refusal of today changed.

- 8 rows of `guard-cases.json`: `rmdir` of the lead on the task folder and on `worktrees/`, which hold a worktree there (2), `find` of a
  developer in the probe folder of another member, `rm -f '{task}/1p'`, `ls | xargs rm -f`, the log as the target of `rm`
  and `mv` (2), `git branch -f feature origin/main`. Each gets its new rule as the wanted decision.
- `TestGuardWorkRoot`, the case "no work root": such a member has no own worktree.
- `TestGuardGitConfig`: `git worktree add`, `git submodule deinit -f` and `git notes add` (2) for a member with a class.
- `TestGuardReadsLongText`: 3 cases use `gh pr create` as a developer. They move to the lead.

**The searches of the brief.**

| Search | Hits | Decision |
|---|---|---|
| The functions of the guard | 22 | `destructive_refusal`, `history` and `check_hc` change. `broad`, `destructive_paths` and `option_folders` stay, because the refusals of today stay. `temporary_folders` and `worktree_roots` stay, each with a new caller |
| `rm -f`, `-delete`, `-depth` | 60 | `docs/20-config-generator.md:2100`, `:2101` and `:2460`, `guard.py:1800`, `guard_record_test.go:352` and the rows above change. `operating-rules.md:5` stays: it says more than the guard can see. The rest stays: other rows with the same decision, and forms of other rules |
| `git worktree remove` and `prune` | 6 | All stay. None has `--force`, and the cleanup command runs git itself |
| `gh` | 6 | `CLAUDE.md:106` and `:112` stay: a person runs them. `guard_gitforms_test.go:93` and `:234` stay: their member has no class. `guard_secretforms_test.go:246` changes. `B-241.md:19` closes |
| `0044` in `docs/` | 19 | Its status line, its index row and the status of ADR 0053 change. The other hits are links, or rows of steps that are done |
| `B-098`, `B-240`, `B-241` | 13 | The items close. The two hits in the lesson `L-20261221-c9bf40` stay for the process steward. `B-242`, `B-251`, `B-254`, `B-258` and `done/B-169` name them and stay |
| `env -i` and the like | 7 | All stay. The fragment covers a script, which the guard cannot see |

## 8. The new texts

### 8.1 ADR 0055

File: `docs/90-decisions/0055-own-places-and-shared-git-state.md`. Index row:
`| 0055 | A member removes files only in its own places | [ADR 0055](0055-own-places-and-shared-git-state.md) | Accepted |`.
The status lines of ADR 0044 and ADR 0053 get
`amended by [ADR 0055](0055-own-places-and-shared-git-state.md)` with the part that "Amends" names.

```markdown
# ADR 0055: A member removes files only in its own places

- Status: Accepted
- Date: 2026-12-25
- Amends: [ADR 0044](0044-guard-hook-and-member-boundary.md) (removals, git in
  the worktree of another task, git commands on shared refs, a push that removes
  a ref, and the text that git runs), [ADR 0053](0053-start-and-stop.md) (the help of the commands that
  control the team)

## Decision

The guard gets new rules for these cases. The
[generator design](../20-config-generator.md#the-guard-and-the-member-boundary)
is the one home of their behavior and limits.

- **Removals.** A member removes files only in its own worktree, in its own data
  or probe folder in `outputs/`, and below a temporary folder. Each other
  removal is refused. The rule of ADR 0044 named the folders that no member can
  remove, so each other folder of the user passed.
- **The own worktree** is a worktree of a task that has a brief for the member.
  The guard looks at each call. The folder of the shell does not decide, because a
  `cd` into the worktree of another task is the slip that the rule stops.
- **The lead** also removes files in a task folder, and the folder itself, to clean
  up by hand. It removes no worktree, no folder that holds one, and nothing in
  `archive/`: the first is the work of a developer, the second the only copy.
- **A path that the guard cannot know** is refused. Two forms pass: an unknown
  part below a fixed start in an own place, and a variable that holds the result of
  `mktemp`. For a program that can take a folder, such as `mv`, the start itself
  must be in an own place too, because the unknown part can be empty.
- **A variable with a blank and no quotes** gives more than one word, as in bash.
  The guard splits it one time, before the rules. When each rule split it on its
  own, 19 of 29 forms passed that the rules refuse when they are written out.
- **The session environment.** A command that prints each variable of the session
  into a file is refused. A dump that is only shown passes.
- **git.** For a member with a git class, a command that can change what other
  worktrees share is refused, and so is a git command that the guard does not
  know. A command that can throw away a change with no commit runs only in an own
  worktree. A throwaway repository below a temporary folder is free of both, for a
  command that acts on that repository. A command that can push under another
  name, such as `git send-pack` or an alias, stays refused there.
- **A push that can remove a ref of the remote** is refused. The user removes a
  remote branch, because no local copy can bring back the commits of others.
- **The text that git runs** from its arguments counts as a call of its own, for
  each member.
- **gh.** Only a `coordinator` uses it, with a list of forms that read, and
  `gh pr create`.
- `agent-team start --help` passes, and so does the help of `stop`, `hc` and
  `status`.

## Rejected alternatives

- **A longer list of folders that no member can remove.** Each new repository or
  config of the user is missing in it.
- **The folder of the shell as the own worktree.** A `cd` is enough to make each
  worktree an own one.
- **A field in the manifest or in the constants of the guard for the task.** A
  session works on many tasks, and the build does not know them.
- **A list of bad git commands.** An alias, a program `git-<name>` and a new
  command of git get around it.
- **Refuse each text that git runs.** `git rebase --exec 'make test'` is normal
  work.
- **No git rule in a throwaway repository is needed, so no look at it.** A linked
  worktree of the project can be below `/tmp`, and it shares its refs.
- **A throwaway repository free of each git rule.** Its remote is a real one. An
  alias and `git send-pack` pushed from there.
- **Refuse each unknown path.** On the past calls it stops 12 more harmless
  removals, each one in a folder of the member.
- **`gh` for each member, with the reads only.** The login of the user can do each
  write, and one form that the list misses is enough. The lead can ask for the
  others.
- **The lead only in its data folder.** 144 past calls cleaned a task folder by
  hand. The owner accepts a slip in the folder of an open task for them.
- **A rule for writes over a file.** It needs the own places for each program that
  writes. This is a task of its own.

## Rationale

A security review showed that `find <repository> -delete` and `mv <repository>
/tmp/gone` pass ([P1-2](../10-research/50-reviews-2026-12-24/security-review.md)).
The harm is uncommitted work of the user in another repository. A member needs to
remove files in three places only. Of 31,202 past calls, the rules refuse 22 that
passed.

A session environment went into a probe file on 2026-12-20, and the user had to
replace the secrets in it.

The tests make their forms from the help of the programs, run them in throwaway
folders, and compare what they did with the decision. A probe of this kind found a
hole that the table by hand had (`git fetch --recurse-submodules`).

The guard still catches slips and is no security boundary. A reviewer has a brief in
the task of a developer, so it can remove files in the worktree of that developer.
The guard also does not see `git diff | git apply -R`, `git mv -f`, and a `cd` in a
pipe or after `||`. The design page has the full lists.

## Related

- [Generator design](../20-config-generator.md#the-guard-and-the-member-boundary)
- [Plan of this change](../80-development/plans/2026-12-25-guard-rules-plan.md):
  each design choice with its reason
```

### 8.2 `docs/20-config-generator.md`

In the first paragraph of the guard section, after "the shared stash": "It lets a member remove files only in its
own places." The table of the rules gets the rows of section 1 of this plan. The paragraph below the table "Destructive
commands" (`:2100` and `:2101`) becomes:

```markdown
A path of `rm`, `rsync --delete`, `shred -u` and a `find` that removes files must also be in an
own place of the member (next). The other commands of the table have no such check.

**Removals.** The rule `removal` holds for each member. A removal is a command
after which a path that was there is gone: `rm`, `rmdir`, `unlink`, `shred -u`,
the sources of `mv`, `find` with `-delete` or with one of these programs behind
`-exec`, `rsync` with `--del`, `--delete*`, `--force` or `--remove-source-files`, `tar` with
`--remove-files` or `--recursive-unlink`, and `zip -m`. A short form of a long option counts. A write over a file is no
removal. The guard follows the links of the folder of the path, and not the entry
itself. The first row that fits decides:

| The path is in | The member can remove it |
|---|---|
| `<task>/worktrees/<repo>/` of the work root | when the task has a brief for the member: `briefs/brief-<member>.md`, or a round file of it. So a reviewer can remove files in the worktree that it reviews. Not the worktree itself, and not its `.git` |
| `<task>/outputs/data-<member>/` or `probes-<member>/` | yes, also the folder itself |
| a task folder `<task>/` of the work root | only a `coordinator`: also the folder itself, but no worktree and no folder that holds one. The name is a task ID with no `run-` after the date |
| another part of the work root, such as `archive/` | no |
| the project | only a member with no git class, and not `.git` |
| a temporary folder | yes, but not the temporary folder itself. A `TMPDIR` that holds the home folder does not count |
| each other place | no |

A protected file, or a folder that holds one, is refused as `protected`.

The guard knows the value of a variable by rule S2 (below). A path that it cannot
know is refused, also the arguments of `xargs`, a path after `cd "$D"`, and a list
of names from a file or the input (`tar -T`, `zip -@`). Two forms pass:
`rm -f "/tmp/x/$f"`, where only the part after a start in an own place is unknown
and no `..` follows, and `D=$(mktemp -d); rmdir "$D"`. When `$f` is empty,
`mv "<worktree>/$f" x` moves the worktree. So for `mv`, `find`, `rsync`, `tar` and
`zip`, the start itself must be in an own place too.

**Not covered by `removal`** (`TestGuardRemovalFormsAgreeWithBash` runs each line):

- `printf 'rm -f ../repo/a.txt\n' >s.sh; sh s.sh`: a script, `make`, or an
  interpreter.
- `busybox rm -f ../repo/a.txt`: a program that the table does not have.
- `flock l rm -f ../repo/a.txt`: a wrapper that is not on the closed list.
- `ln -s <repo> /tmp/x/l; rm -f /tmp/x/l/a.txt`: a link in an own place that the
  same call makes.
- `f=../../repo/a.txt; read -r f <<< "$f"; rm -f "/tmp/x/$f"`: a value with `..`, or
  one that names `.git` or a protected file.
- `D=$(mktemp -d /none/XX); rm -f "$D/x"`: a `mktemp` that fails leaves `/x`.
- `rm -f <task>/status.md` of a `coordinator`: a slip in the folder of an open task.
- `(cd ../repo && true || cd /tmp/x; rm -f a.txt)`, `(cd ../repo; cd /tmp/x | true; rm -f a.txt)`
  and a `cd` in a function: the guard takes the last folder.
- `IFS=:; F="/tmp/x/a:<repo>/a.txt"; rm -f $F`: a value that is split at another
  character than a blank.
- `cp f.cfg ../repo/a.txt`: a write over a file.
- `gzip ../repo/a.txt`: the content is in a new file.

**The session environment.** The rule `environment` holds for each member. It
refuses `env` with no command, `printenv` with no name, `set` with no argument,
and `export`, `declare` and `typeset` with no name, when the output reaches a
file: with a redirection of the command or of a group around it, with `exec >f`
before it, through a descriptor such as `>&3`, or through a pipe or a substitution
to a command that writes a file. `/dev/shm` holds files. A filter after a dump
(`env | cut -d= -f1 >f`) is refused too: the guard has no list of the filters that
drop each value. `env -u X` and `env X=1` print
the rest, so they count. `env -i`, named variables and a dump that is only shown
pass. For the names alone, use `compgen -e`.

**Not covered by `environment`** (`TestGuardEnvironmentFormsAgreeWithBash` runs
each line):

- `X=$(env); echo "$X" >f`: a variable that holds the dump.
- `f() { env; }; f >f.txt`: a shell function.
- `jq -n env >f`, `jq -n '$ENV' >f`, `awk 'BEGIN { for (k in ENVIRON) print ENVIRON[k] }' >f`
  and `make -pn -f /dev/null >f`: a program that prints it in its own way.
- `python3 -c 'import os; print(dict(os.environ))' >f`: an interpreter or a script.
```

The table "Shared history and the shared stash" gets the next text below it, with the table of section 6 of this plan
without its rows "as today":

```markdown
**What worktrees share.** For a member with a git class, `git-shared` refuses each
git command that can change a ref, an object or a worktree that other worktrees of
the repository share, and each command that the guard does not know, such as an
alias. `git-discard` refuses a command that can throw away a change that no commit
has, but in an own worktree. In a throwaway repository, both rules let a command
pass that acts on that repository. `git send-pack`, `git http-push`, an alias and
each command that the guard does not know stay refused there, because they can reach
another repository. A throwaway repository has its folder and its shared git folder
below a temporary folder, and not in the project or the work root. So a linked
worktree of the project below `/tmp` is none, and neither is a folder with a link to
the `.git` of the project.

**The text that git runs.** A command in `git rebase --exec`, `git submodule
foreach`, `git bisect run`, `git difftool --extcmd`, a filter of
`git filter-branch`, `git grep -O`, and `--upload-pack`, `--receive-pack` or
`--exec` of a command for a remote counts as a call of its own, in the top folder
of the worktree. Each rule reads it, for each member.

**A push that removes a ref.** `git-force` refuses a push that can remove a ref of
the remote: a refspec with an empty source and a target, `--delete`, `--prune`,
`--mirror`, and a ref whose start the guard cannot know. `git push origin :` passes:
it removes nothing. The user removes a remote branch.

**gh.** `gh` has the login of the user. A `worktree` member runs only
`gh --version` and the help: `gh help`, or `--help` after words that are no
option. A `coordinator` can read: `list` and `view` of `run`,
`workflow`, `issue`, `pr`, `repo` and `release`, `run watch`, `issue status`,
`pr status`, `pr diff`, `pr checks`, `search`, `auth status` with no token, and
`gh api` with the method GET and no field. It can run `gh pr create` when the user
asks. Each other form is refused, also an alias and an extension. A member with no
git class has no rule for `gh`.

**Not covered by the rules for git and gh:** a change of the branch that is checked out, also after a
`git switch` to another one; `git diff | git apply -R` and `git mv -f`; a reviewer in the worktree that it reviews; a push that removes a ref because of the
config, such as `remote.<name>.mirror`; `--help` after an alias of `gh`;
`git branch -d`, which git allows for a merged branch; `git merge --abort` and the like; `git checkout -m` and
`git switch -m`; `--autostash`; what a hook, a config, an editor or a script runs;
`git archive -o` and `git interpret-trailers --in-place`, which write over a file;
and `curl` and other programs that talk to GitHub.
```

Rule S2 gets, after "a fixed text": "When the value has a blank and the variable is outside quotes, bash makes more than one word of
it. The guard does the same before any rule reads the command." The lines on a destination that a variable builds (`:2320`, `:2350`, `:2451`) stay (L33).

Rule S1 (T6) becomes: "The rule `parse` refuses a command whose options name more than 64 folders. Each option counts for
each folder that it can start in: the folder of the shell, each `cd` before it, and the option before it. So 32 options
`-C` pass and 33 are refused in a call with no `cd`."

Other places of the page: the row `hc` and the text "herdr" get "but with `-h` or `--help` as the first word after the
command, which only prints the usage". "Folders" gets "a git command that throws changes away also needs an own
worktree". The items of "What the guard does not see" on `mv` and `rm -f` of a protected file go. In "Writes of the git
config", the line on an alias says that it holds for a member with no git class.

### 8.3 The other pages

- The page that has the text of `README.md:207` to `:214` when W7 runs. The task `B-246` moves it to `docs/07-user-guide.md` (L14).
  The sentence: "It lets a member remove files only in its own worktree, its own data folder and the
  temporary folders, and only the lead uses `gh`."
- `docs/40-orchestrator.md`, section 8: a row for ADR 0055, "amends ADR 0044 and ADR 0053".
- The prompts of the core do not change.

## 9. Design choices

| Choice | Why | The other way, and what fails |
|---|---|---|
| A rule for the own places | A member needs three places. The folders of the user have no end | A list of protected folders: the next repository is missing |
| The brief as the sign of an own worktree (L1) | The lead writes it before the work, and it names the member | The folder of the shell: one `cd` changes it. A constant of the build: a session has many tasks |
| Never the worktree itself, nor its `.git` | Without them, git loses the worktree | Allow it: `mv <worktree> /tmp/x` hides the work of the task |
| The lead cleans a task folder by hand (OD-1) | 144 past calls did it, and the owner accepts a slip in an open task for them | Only the data folder: each of these calls goes to the user |
| No folder that holds a worktree | `mv` and `tar --remove-files` of the task folder take the work of a developer | Only the path of the worktree: the folder above it is a way around |
| The folder of a run is no task folder | The team prompt says so (`library/fragments/work-folder.md:34`), and no past call needs it | Each folder with a date: it has the only log of a run |
| A push that removes a ref is `git-force` (OD-2) | A reason of the lead: its commits can be gone for all, as with a forced push | A list of forms: `--del` and `-qd` show how a list misses one |
| A value with a blank is split one time, before the rules (L23, L32, L38) | bash splits it before the program starts, so each rule must see the same words | Each rule reads the whole value and each part of it: 19 of 29 forms passed, because a rule for an option or a folder reads the next word. Only the whole: the second path passes |
| The start itself for `mv` and the like (L24) | The value can be empty | The same for `rm -f`: it takes no folder, so the check refuses for no gain |
| `--force` and `--stdin` of `fetch` are `git-shared` (L25) | They can move a tag of each worktree, and no past call needs them | A look at the tags in the command: a config can add them |
| Two easings, E1 and E2 | 12 harmless calls, and an own folder in each of them | None: a member finds another way around the guard. All unknown paths: `rm -f "$D/x"` with a wrong `$D` is the slip |
| The program table comes from runs of each option | The help and the effect decide, not a memory | A list from the review: it has no `shred --remove` and no `unlink` |
| The compressors are left out | The content stays next to the old name | A row with four options that turn it off, for a loss that does not happen |
| The names `removal` and `environment` | The refusal log counts by name, so the new rules are measured alone | `destructive`: its count of today changes its meaning |
| A list of the git commands that pass | An alias or a new command is refused until a person looks | A list of bad commands: P1-3 shows five ways around it |
| The new git rules look at the repository (L5) | Probes need `update-ref` and `reset --hard` in a scratch clone. Only a command that acts on the clone is free (L22) | One rule for each folder: it refuses a probe that shares nothing. All commands free: `send-pack` and an alias push from the clone to the real remote |
| `git worktree add`, `remove` and `prune` only for the `coordinator` | The lead makes and removes worktrees (team workflow). No past call of another member is refused by it | Each member: `prune` removes the registration of a worktree of another task |
| The text that git runs is a call | `git rebase --exec 'make test'` stays, and `'rm -rf ~'` is refused with the reason that fits | Refuse all: a test run for each commit of a rebase is normal work |
| `gh` as a list of forms (L4) | The owner decided it. An extension or a new command is refused | A list of writes: the next version of `gh` adds one |
| No rule for `gh` for a member with no class (L3) | It works in the project with the user, as with git | A rule for each member: another project loses `gh` for its one member |
| A recursive `rm` of a known path passes (OD-4) | A member and the lead clean up their own folders. `find <folder> -delete` passed already and takes as much | Refuse all: the member finds another way. Pass each own place, also with an unknown part as in E1: with an empty value, all of the start goes |
| Only simple forms of a recursive `rm` (OD-13, 2026-12-27, in place of the quotes of OD-11) | More than one review found forms with one cause: bash splits, joins and expands a word, and the guard did not do the same. In the simple form, a word is one path. The list of what passes also refuses a form that nobody thought of | Only the tested fixes: a second model of bash, and the next review finds the next form. No recursive `rm` at all, as before: the reason of the row above |
| One variable, and only at the start (L125) | It is what OD-13 says. A reader sees where the path starts | `"$A/$B"` and `/tmp/x/"$D"` pass too: more forms, for one assignment that a member saves |
| `$'...'` and `$"..."` are not written out (L126) | bash changes their text | Read them as text: a second reader of the escapes for a form that nobody needs |
| The locale has no rule (L127) | It cannot change what a last `/*` names | `LC_ALL`, `LC_CTYPE` and `LANG` as settings of globs: `LC_ALL=C sort a > b; rm -rf /tmp/x/out/*` is refused, and it is normal work |
| The settings of globs stay as they are, also those that cannot change a last `/*` (L128) | This change makes nothing pass that was refused | Take `globstar`, `nocaseglob` and `globasciiranges` out: a call that was refused passes, for a rare gain |
| `declare` and `typeset` are read by what an option picks, and not by a list of whole words (L129) | `declare -g +a >f` and `declare -cx >f` print the environment, and the list did not have them | More words in the list: the pairs of options have no end. The rule also refuses 64 harmless forms such as `declare -ax >f`, and no past call has one |
| Something in a `.git` or in a bare repository counts as the repository | `rm -rf /tmp/x/clone/.git/*` takes each commit, as `rm -rf /tmp/x/clone/.git` does | Only the `.git` itself: the random test found this call |
| A name of a glob setting anywhere in the text of the call refuses a recursive `rm` with a glob | Arithmetic, an index and an option of a builtin can set `GLOBIGNORE` as an assignment does. No past call is refused for it | Read only the words of `shopt` and the assignments: `[ -v x[GLOBIGNORE=0] ]` passes. A list of the ways: the next version of bash adds one |
| A brace that adds to the name of a variable is refused for each removal (L110) | `$D{a,b}` is `$Da` and `$Db`, so it means something else than it shows, also for `rm -f` and `mv` | Pass it as `origin/main` does: `rm -f $D{a,b}/*` takes the files of `/` |
| `"${D:?}"` for each `rm`, also with no `-r` (L66) | Rule 1 asks for this form. `rm -f "$D/x"` passes, so the safer form must pass too. The other limits of `removal` hold | Only for a recursive `rm`: a member learns to leave `:?` out. In each rule: a call passes that another rule refuses today |
| A `TMPDIR` that holds the home folder is no temporary folder | Each folder of the user would be an own place, and `removal` would stop nothing there | Trust it as it is: one setting turns the rule off |
| Descriptors 0 and 2 count as a file when a redirection of the call sends one there, in any order (L53) | A dump that joins two redirections went into a file. No past call sends a dump to them | Follow the order: the pipes, groups and `exec` before the dump are a second model of bash |
| `tar --remove-files` with at most one folder option, and no `tar` with `TAR_OPTIONS` in the call (L52) | The names before and after a second folder belong to different folders, and the variable can add the option | Read each name with its folder: more code for a form that no past call uses |
| Only `$(mktemp)` with `-d`, `-q` and one fixed template counts (L54) | The guard must know the folder of the new path | More options: `-p`, `--tmpdir` and `--suffix` each change the place or the name. Each one has an easy other way |
| The output of a text that git runs is the output of the git command | `git rebase -x env >f` writes the dump | Judge the text alone: it only shows its output there |
| The letter of an option is no use of a variable (L65) | `stat -c` made the variable `c` an unknown path | Read each command to find its names: a second parser for `read`, `printf -v` and more |
| Its own look at a variable, next to S2 | S2 must see each possible value, and this rule only a sure one | One look for both: `false && D=/tmp/x; rm -r "$D"/*` takes `/*`, or a secret behind a variable is missed |
| No variable is surely set when a builtin that can change one has a word with an expansion (L77) | The guard cannot know which name the word gives. No past call is refused for it. With a recursive `rm` added to each of 25,415 past calls that pass, 39 are refused for such a word, 35 of them for `[ $n = 0 ]` and the like, and 126 for arithmetic | Read the name out of each word: a second model of the expansions of bash, and each form that it misses passes |
| The parser marks arithmetic, and no search in the text does | A search refused 159 of these calls, for example for `((` in the pattern of a `grep` | A search: a harmless word as an argument refuses the call, as with `ls .` |
| No `..` behind a folder of `mktemp` (L78) | `TMPDIR` can name a folder outside `/tmp`, and `..` leaves it. No past call uses it | Take `/tmp` as the folder above: the path that goes is another one |
| Point 5 of `B-254` changes the text | The count keeps the number of looks low, and no past call met the limit | The count: the limit of the folders to look at doubles for no need |
| Three changes stay although their code came before their test (OD-9, 2026-12-26): the changes of one round for a recursive `rm` (a word such as `.` counts only as a command, no `..` behind the result of `mktemp`, and `:?` in a value), the literal `$` in a word of a builtin, and the three stricter rules for continued lines | Each one has a test now that fails without it | Remove the code and write it again: the same code, with the same tests |
| The stop rule for new gaps (OD-15, 2026-12-28, in place of OD-10): a gap blocks when someone could write its form in normal work or by a plausible slip. A form that nobody would write goes to the backlog, also when `origin/main` refuses it. The owner sees each such gap before the landing | Normal work does not meet such a form, and the owner can still say no | Fix each form before the landing: each review of this task found another one, and the rules wait for it. Block each gap that `origin/main` does not have (OD-10): the same, for the forms that only the new parser reads |
| A permanent random test for texts that hide a command (OD-14, 2026-12-28) | Reviews found such texts one by one. The test found two more kinds: an index with a blank, and a comment behind `$((` | Only rows for the forms of the reviews: the next form waits for the next review |
| `$[ ]` is refused as `parse` (L140) | It is an old form of arithmetic that the manual of bash calls deprecated, and `$(( ))` does the same | A second reader for arithmetic: more code for a form that nobody needs |
| An index with a blank or an operator passes only with names, numbers and simple operators behind it | bash reads the index as one text, also with a `#` or a `(`. The guard refused `a[$i + 1]=x` before, and this change makes nothing pass that was refused | Read each index as bash does: `a[$i + 1]=x` passes then, which needs a decision of its own |
| A comment in a substitution that starts with `$((` and is no arithmetic is refused | bash looks for the `)` behind the `#` too | Read a `#` as text there: bash runs the text again with the comment in it, so the guard needs two readings |
| The limits for braces, `MAX_STEPS` and `MAX_WORDS` | "The limits for braces" in `docs/20-config-generator.md` | No limit: the guard stops itself after 10 seconds, and each such call waits for that |
| Recorded help in `testdata/help/` | The counts are fixed, and a machine with another git gives the same forms | The help of the machine: the count changes with each version |
| One script `guard.py` | The build embeds one text, and the rules share the parser | A second file: a second place to look, with the same helpers |

## Self-check

| Item (section 13.2) | Result |
|---|---|
| Each rule has one home | The behavior and the limits: the guard section of `docs/20-config-generator.md`. The reasons: ADR 0055 and section 9. The texts: the guard. The README links to the page |
| Each task has a criterion and a test that fails first | Section 3: C1 to C23 cover T1 to T9 and L32. C14 and C15 are tests only, with mutants. C18 is a run |
| Each count is computed, not typed | Section 4: `trial-proposed.out`, `trial-strict.out` and `refused.md`. Section 1.3: `removers.out` and `removal-probe.out`. Section 6: `git-probe-1.out` to `git-probe-3.out`. Section 5: `uncovered.out`. Section 1.5: `gh-forms.out`. Section 1.6: `push-delete.out`. Section 7: `existing-tests.out`, and the seven searches ran on `99025690`: the one for the three items has 2 hits more than in the brief. The 2000 to 3000 forms of C7 are an estimate |
| Each changed file and its dependents are listed | Section 7. The 16 cases come from a run and not from a search |
| Each sentence that calls a form safe names its run | An empty value and a value with a blank: `second.out`, `removals.out` and `blank-value.out` of `outputs/data-developer-2/`. The forms that pass in a throwaway repository: `second.out`. `git push origin :`: `push-delete.out`. The forms that `gh` lets through: `gh-forms.out`, from its help and not from a run |

Not done: nothing ran on macOS, and `gh` did not run. The probe of git did not run 47 commands: the rule refuses
them in each form, or they open a window, wait for a client or send mail. Its worktree always had changes, so a `merge` or `rebase` that needs a clean one
stopped early. The full set of C7 has a second repository with a clean worktree for them.

## Questions

None. The owner decided OD-1 and OD-2 on 2026-12-25, and the lead decided E1 and E2 (L16).
