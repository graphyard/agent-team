# Plan: archive and clean up a finished task with one command

Date: 2026-12-24. Items: [B-197](../backlog/done/B-197.md) and [B-224](../backlog/done/B-224.md).
Branch: `task/2026-12-24-task-cleanup`, start tip `4e78abfc`.

This plan holds no product code. A line "Tried on" names a probe: P1 to P15 are the titles in `gitprobe.sh`,
Q1 to Q10 those in `gitprobe2.sh`, G1 to G7 the runs of `proto/main.go`, and F1 to F8 the parts of
`fixprobe.sh` (F1 to F6) and `fixproto/main.go` (F7, F8). The programs and their outputs are in
`outputs/data-developer/` of the task folder (after the cleanup, of its archive). They ran on Linux 7.0 with
git 2.53.0 and Go 1.27.5, only in throwaway folders. T1 to T7 are the criteria of the task, and point 1 to
point 7 are the points of `B-197`.

## 1. The command

`agent-team task cleanup [--apply] [--keep-branch] <task folder>`, with the flags before the folder, as in
`task check`. Without `--apply` it checks and prints the plan. In git, it then writes only what a fetch
writes: new objects and `refs/remotes/<remote>/<default branch>`. It changes no file of the project, the
task or the archive. For a worktree with files, each run writes the list of the rebuilt files to a new
folder in the folder for temporary files, also without `--apply`. It removes the folder at its end, and a
killed run leaves it. `--no-tags`,
`--no-write-fetch-head` (Q9) and `--no-auto-maintenance` keep tags, `FETCH_HEAD` and the maintenance of git
out of it.

| Thing | How |
|---|---|
| The project | From the working folder, as `task check` does, with `project.Find`. It reads no lock file and no library (TL-1) |
| The work root | The parent of the task folder. It must be `resolve.WorkRoot(<data folder>, <project root>, <name of the parent>)` (TL-1). The command resolves the links of both one time and compares the results. From then on it uses only the resolved path, also for R1, R7 and R17 to R19 |
| The task ID | The name of the folder: a date, `-`, then lowercase letters, digits and `-`. The name must be in the listing of the work root (ADR 0043). The folder is opened through the handle of the work root, with the look of section 4 |
| The repositories | The repository of the project, that of each folder in `worktrees/`, and each one that a record of this task names (section 2) |
| The remote | `origin`, or the only remote. The command asks for it, for the default branch and for a fetch only when the repository has a commit to prove: a worktree in the task folder, or the branch `task/<id>`. A commit that only a record names is of an earlier run, which proved it: so "nothing to do" needs no network |
| The default branch | The `ref:` line of `git ls-remote --symref <remote> HEAD`, so a stale local record is not used |
| "Landed" | `git merge-base --is-ancestor <commit> refs/remotes/<remote>/<default branch>`, after a fetch of that branch |
| The rebuilt paths | `.codegraph/`, and the key `rebuilt_files` of the `project.yaml` of the home project (TC-2) |

**`rebuilt_files`** is a list of patterns in the syntax of `.gitignore`. git reads them (`git ls-files
--others --exclude-from=<file>`), so agent-team has no matcher of its own. The schema refuses an empty
pattern, a line end and a leading `#`, which git reads as a comment. A list that names each file is a refusal
(R34): the command writes the list to a file `<new folder>/<random letters>/<random letters>`, and git must
still print this file as one that the list does not name. The key holds for each worktree of the task, also of
another repository. The schema version stays 2, as for the change of [ADR
0004](../../90-decisions/0004-inline-prompts.md). An older `agent-team` refuses the unknown key. In this
repository, the value is `["bin/", "/coverage.out", "/coverage-funcs.out", "/coverage-funcs.txt",
"node_modules/"]`. A pattern takes only files that git ignores (section 4). The first value had `coverage*`,
which also matches a new file such as `internal/coverage_extra.go`.
Tried on: F6, with the first value. Refused: `*`, `[!/]*`, `[a-z]*`, `[a-z]*/`, `**/*`, `/*`, `?*/`. Passed: the three patterns,
alone and as one list, `*.key`, and `[A-Z]*`, because the made-up name has small letters. In this worktree,
`git ls-files -z --others --exclude-from=<list>` printed nothing with the three patterns and `.codegraph/`.
With `.codegraph/` alone (and `--directory`), it printed `bin/` and `internal/tools/mdlint/node_modules/`.

**The output.** The plan has one line for each path that goes, with the reason. For a worktree, it has the
folder, the count of files that are in the commit, and each topmost rebuilt path. Names go through
`strconv.Quote` when they hold a blank, a quote or a control character.

```text
copy      briefs/brief-developer.md   to the archive, then remove
worktree  worktrees/proj              812 files are in commit 1a2b3c4d, which is in origin/main
rebuilt   worktrees/proj/.codegraph/  a rebuild makes it again
branch    task/2026-12-11-login       1a2b3c4d is in origin/main
folder    /data/.../2026-12-11-login  and 6 folders below it
to do this, run the command again with --apply
```

**The exit code.** 0: the plan is printed, the cleanup is done, or there is nothing to do. 1: a refusal, an
error, or a stop after a change. 2: a usage error, with the usage line. `agent-team task` alone, or with a
word that is no command, is a usage error too: it names the two commands of `task` (TL-23).

## 2. The steps

| Step | What it does | When it stops here, there is | A second run |
|---|---|---|---|
| 1 | Check the working folder, the project, the work root and the ID | everything | starts again |
| 2 | Walk the task folder and each worktree. Write the manifest in memory: path, kind, identity, size, SHA-256 | everything | starts again |
| 3 | Fetch, and check each repository, worktree and branch (section 3) | everything, and new remote refs | starts again |
| 4 | Compare the manifest with the archive. Print all refusals, or the plan. **The run without `--apply` ends here** | everything | starts again |
| 5 | Lock the task folder (`flock` on the folder itself, or on the archive when the folder is gone). Do steps 2 to 4 again. Stop when the plan is not the one that this run printed | everything. The command ends the lock itself, because a child process can hold a copy of the handle until its `exec`, and the system does it when the process ends | starts again |
| 6 | Copy each file that the archive lacks, and sync it to the disk | everything, and a part of the archive. `cleanup.part` can be left | sees the good copies as "the same", removes `cleanup.part`, copies the rest |
| 7 | Write the record of this run, `cleanup-<n>.txt`, into the archive, in the way of step 6, and sync it and the folders. `<n>` is the first free number from 1 | everything, a full archive. `cleanup.part` can be left, or the full record | removes `cleanup.part`, and writes a record of its own with the next number |
| 8 | For each worktree: remove its files, then `.git` (after a new look at HEAD), then its folders, then its registration with `git worktree remove` | a worktree with fewer files, or empty folders, or only a registration | goes on: a record names the worktree, so a missing file is no change |
| 9 | For each branch that landed: `git update-ref --no-deref -d refs/heads/task/<id> <commit>` | no worktree. The branch, or not | finds the repository in a record, and removes the branch |
| 10 | Remove each file of the task folder: hash it, hash its copy, compare both with the manifest, remove it by its name | fewer files. Each missing one is in the archive | the rest is still in the archive, so it goes on |
| 11 | Remove the folders, the deepest first, and the task folder last | fewer folders | an empty folder with a record goes |
| 12 | Append `result done` to the record of this run, and print `cleanup done` with the path of the archive | no task folder, and a record with no result, or with a cut line | "nothing to do", exit 0. It writes nothing |

- **A run after the end.** No task folder, and a record: the command looks for what the records name (a branch
  that is not kept, a registration). It finds nothing, prints `nothing to do`, and exits 0. No folder and no
  record is exit 1, because the caller can have typed a wrong ID.
- **ctrl+c.** The command looks at its context before each file and each step. The two git commands of steps 8
  and 9 run in a process group of their own, so that ctrl+c does not end them half way. Tried on: G5, a SIGINT
  to the group: the child in the same group ended with `signal: interrupt`, and the one with `Setpgid` ended
  its work.
- **A changed file.** The command stops at the first one and names it. The file stays. When the archive has
  the old text, the next run refuses (R14), and the user decides.
- **Order.** Files of a worktree go before the branch, and all git work before the task folder. So a missing
  task folder means that everything else is gone.

**`cleanup.part`.** A copy that stops half way must not look like an archive with another content. So the
command writes each copy to `archive/<id>/cleanup.part`, then makes the hard link with the right name, then
removes `cleanup.part`. A link fails when the name exists. The part file is always a new file (`O_EXCL`),
never one that is opened and cut.
Tried on: G3. `Link` to a name that exists: `file exists`. `Rename` to it: no error, and the old text was
gone. After a link, a write to `part` with `O_TRUNC` also changed the archived file, because both names are
one file.

**The record.** Each run has a file of its own, `cleanup-<n>.txt`. It is written before the first removal,
through `cleanup.part` and the link. So a file with this name has all its lines, and a stop in the write
leaves only `cleanup.part`. The one append is the line `result` at the end of the same run. A last line with
no line end is ignored: only a cut `result` can be one. A run reads all records of the archive. The paths are
quoted. The last word of a `branch` line is `landed` or `kept`, and the newest record wins. An archive with no
record, for example from a cleanup by hand, is no error. When the task folder is gone too, it is R5.
Tried on: F7, a stop at each of the 182 places in the write of a record and of the 34 in the write of
`result`, then a full run: 216 of 216 end with records that can be read and a result. So does a stop between
the link and the removal of `cleanup.part`. Control: with one file that each run appends to, 178 of 180 cuts
gave R13 in a later run. A full line `file abc` is refused.

```text
run 2026-12-24T11:02:03Z agent-team <version>
file <SHA-256> <size> "briefs/brief-developer.md"
worktree "/data/.../worktrees/proj" commit <id> repository "/home/u/proj/.git"
rebuilt "/data/.../worktrees/proj/bin/"
branch "task/<task id>" commit <id> repository "/home/u/proj/.git" landed
result done 2026-12-24T11:02:09Z
```

## 3. The refusals

The command collects all refusals of steps 1 to 4 and prints each one, but for two: R1 comes alone, because the
project is looked up from that folder, and R2 and R3 end step 1. When there is a refusal, it changes nothing.
No flag skips one: `--keep-branch` keeps the branch, so R25 has no loss to refuse (TC-1, TL-4).

| ID | Case | How the command sees it | Message | What the user does |
|---|---|---|---|---|
| R1 | The shell of the caller is in the task folder or a worktree | The working folder, with its links resolved, is at or below the task folder | `the working folder <dir> goes away: run cd to the main checkout of the project first` | Runs the `cd` |
| R2 | The folder is not a child of the work root | The rule of section 1 | `<path> is not in a work root of this project: want <data folder>/work/<home id>/<team>/<task id>` | Gives the right path, or changes to the main checkout of the right project |
| R3 | `archive/`, or another name that is no task ID | The form of the ID | `<name> is not a task ID` | Nothing: the folder is no task |
| R4 | A run folder | No `task-brief.md`, no `brief-*.md` at the top or in `briefs/`, and no record in the archive | `<name> has no task-brief.md and no brief: it is no task folder` | Removes it by hand, if it is old |
| R5 | No folder and no record | See section 2 | `there is no folder <path>, and no record of its cleanup`. When `archive/<id>/` exists: `: <archive> is there, so somebody may have cleaned up by hand` (TL-20) | Looks at the ID |
| R6 | A link, a pipe, a socket or a device, also in place of the task folder itself | The kind of the task folder and of each entry, with `Lstat` through the handle of the folder above it. In a worktree, a link that is in the commit or in a rebuilt path is fine | `<path> is a link to <target>` or `<path> is a <kind>` | Removes the link, or puts a real file there |
| R7 | A mount at or below the folder | The list of mounts (section 4), compared with the resolved path | `<path> is a mount` | Unmounts it |
| R8 | The list of mounts cannot be read | An error of the read | `cannot read the list of mounts: <error>` | Repairs the cause, for example a system with no `/proc` |
| R9 | A file with no read right | The hash fails | `cannot read <path>: <error>` | `chmod` on that file |
| R10 | A read-only folder | `access(2)` with `W_OK` and `X_OK` on the work root, the task folder and each folder in it that is not empty | `cannot remove files in <path>: it is read-only` | `chmod` on that folder |
| R11 | A task file named `cleanup.part` or `cleanup-<number>.txt` at the top | The name | `<path> has a name that the archive uses: rename it` | Renames it |
| R12 | `archive/`, `archive/<id>/` or a folder in it is a link or a file | `Lstat` of each part, through the handle of the folder above it | `<path> in the archive is no folder` | Repairs the archive |
| R13 | An archive entry of the name is no regular file, or a record has a full line of no known form | `Lstat`; the reader of the records, which knows the six forms of section 2 | `<path> in the archive is no regular file`, or `cleanup-<n>.txt:<line>: cannot read <line>` | Repairs the archive |
| R14 | The archive has the file with another content (TL-5) | The SHA-256 | `the archive has another <path>` | Renames the old copy in the archive |
| R15 | No `git` | Not on `PATH`, and the project is in a repository or `worktrees/` has an entry | `git is not on PATH` | Installs git |
| R16 | git fails on a repository | A `.git` exists, and git exits with an error, for example for an owner that it does not trust | `git <command> in <folder>: <text of git>` | Repairs the repository |
| R17 | An entry of `worktrees/` that git does not know as a worktree: a file, a clone, a plain folder with files. Also what is left of a worktree with no `.git` | `git rev-parse` in it (with `GIT_CEILING_DIRECTORIES`), and `git worktree list`; the entry `.git` | `<path> is no worktree that git knows`, or `<path> has no .git, so it is no worktree: move its files out of the task folder` | Looks at it, and moves it out |
| R18 | A worktree in another place of the task folder | A `.git` file outside `worktrees/<name>/`, or a path of `git worktree list` | `<path> is a worktree outside worktrees/` | `git worktree remove <path>` |
| R19 | A branch that goes is in use in a worktree outside the task folder, or in the main checkout. Not asked for a branch that stays | `git worktree list --porcelain -z` | `task/<id> is in use in <path>` | Switches that worktree to another branch |
| R20 | A changed, staged, missing or untracked file | `git status` for the first three, and step 4 of section 4 for the last one. It is "untracked" when `git ls-files --others --exclude-standard` names it now | `<path> has changes: <file>`, up to 20 files and the count | Commits it, or moves it out |
| R21 | An ignored file that no rebuild makes again. One line for each file, or for a folder that holds only such files | Step 4 of section 4, for each other file | `<file> is ignored by git, and rebuilt_files of <path of project.yaml> does not name it. An old checkout can be the cause` | Moves it out, adds the pattern, or updates the main checkout |
| R22 | A locked worktree | `locked` in `git worktree list` | `<path> is locked: <reason>` | `git worktree unlock` |
| R23 | An open state of git: the first table of [ADR 0052](../../90-decisions/0052-task-cleanup-command.md#the-open-states-of-git), or a ref of this worktree only | `MERGE_HEAD`, `rebase-merge`, `rebase-apply`, `sequencer`, `BISECT_LOG` in its git folder; `git rev-parse --verify -q` for `CHERRY_PICK_HEAD`, `REVERT_HEAD`, `MERGE_AUTOSTASH`, `NOTES_MERGE_PARTIAL`; and `git for-each-ref refs/worktree refs/bisect refs/rewritten` | `<path> has an open <name>` | Ends it |
| R24 | A submodule | A `160000` entry in `git ls-files -s`, or a folder `modules` in its git folder | `<path> has the submodule <name>` | Removes the worktree by hand |
| R25 | A branch with commits that did not land | "Landed" of section 1 | `task/<id> in <repository> has <n> commits that are not in <remote>/<branch>`, with up to 20 of them | Lands them, or says to keep the branch |
| R26 | A worktree on no branch, with a commit that no branch, tag or remote ref holds. Also with `--keep-branch` (TL-4) | `git for-each-ref --contains <commit> refs/heads refs/tags refs/remotes`, for a commit that did not land | `<path> is at <commit>, which no branch holds` | Makes a branch for it |
| R27 | A worktree whose folder is gone, with a staged change | `git --git-dir=<its git folder> diff-index --cached HEAD` | `the folder <path> is gone, and its index has changes: <file>` | Decides about the change |
| R28 | No remote, or some and none is `origin`, and there is a commit to prove. Not with `--keep-branch` (TL-21): the branch stays, and R26 proves the commit of each worktree | `git remote` | `<repository> has no remote origin` | Names the remote `origin` |
| R29 | No default branch at the remote, and there is a commit to prove. Not with `--keep-branch`, as R28 | No `ref:` line | `the remote <remote> of <repository> names no default branch` | Sets it at the remote |
| R30 | No network, or another failure of the fetch (TL-3), and there is a commit to prove | `ls-remote` or `fetch` fails | `cannot fetch from the remote <remote> of <repository>: <text of git>` | Tries again |
| R31 | A second run at the same time | `flock` fails in step 5 | `another cleanup of <id> runs` | Waits |
| R32 | A tracked file that git cannot make again, or a filter that fails | The bytes (step 3 of section 4) | `git cannot make <file> again: its filter changes it, or git does not see a change`, or `the filter of <file> fails: <text of git>` | Copies the file out, or repairs the filter |
| R33 | The branch `task/<id>` is a symbolic ref | `git symbolic-ref -q` exits 0 | `task/<id> in <repository> is only a name for <ref>` | `git symbolic-ref --delete` |
| R34 | `rebuilt_files` names each file | The made-up file of section 1 | `rebuilt_files of <path of project.yaml> names each file` | Corrects the list |

Tried on:

- R4, the folders of this team, names and counts only (`find`, `ls`): the run folder `2026-12-16-run-r34` has
  no brief. Of 49 archives, 47 have a brief, 18 of them with no `task-brief.md`. So a rule with only
  `task-brief.md` would refuse each old flat folder. The other two would be refused.
- R5: `git ls-remote --symref` on a bare repository whose HEAD names no branch printed nothing and exited 0.
  So R29 looks for the line, not for the exit code.
- R23, `openstates.py` of the task, 14 states with each ref format, git 2.53.0: a list of picks after a
  `git commit` in its middle leaves `sequencer/` and no `CHERRY_PICK_HEAD`. With the format `reftable`,
  `CHERRY_PICK_HEAD`, `REVERT_HEAD`, `MERGE_AUTOSTASH` and `NOTES_MERGE_PARTIAL` are no files, and
  `git rev-parse --verify -q` finds each one. A list that ended leaves nothing.
- R10, G4: `access` gave `permission denied` for a folder with mode 0555, and a removal in it failed.
- R17, P12: in a plain folder below a repository, `git rev-parse --show-toplevel` printed the repository above
  it. With `GIT_CEILING_DIRECTORIES`, it failed with `not a git repository`.
- R31, G2: a second `flock` on the same folder gave `resource temporarily unavailable`.
- R28 to R30, F5: a worktree or a task branch in a repository with no remote asks for the remote. The same
  repository with neither does no fetch, and has no refusal.
- R33, F4: the normal branch passed and the symbolic ref was refused. `update-ref --no-deref -d` on the
  symbolic ref left the other branch. The verdict showed (A4) that it goes without `--no-deref`.

### Edge cases that end in no refusal

| Case | What happens |
|---|---|
| The main checkout is behind the remote, or its lock file is older than the build | Nothing depends on them, but for the key `rebuilt_files`: an old checkout can lack it. Then R21 comes, and names the file and this cause |
| A detached worktree, or one on another branch, with safe commits | The worktree goes. The other branch stays, and the plan says so |
| The data folder or the work root is behind a link | The command works on the resolved path, and prints it |
| A repository with no remote, no worktree of the task and no task branch | No fetch and no git step |
| `--keep-branch`, and the branch is in use in the main checkout | The branch stays, so R19 does not ask |
| A repository that does not ignore `.codegraph/` | git calls `.codegraph/.gitignore` untracked. This folder needs no line in `.gitignore`, so it goes |
| A second worktree of the task with another name, or two repositories | Each entry of `worktrees/` is checked and removed in the order of the names |
| A worktree whose folder is gone | Its registration goes |
| A task with no worktree, a project in no repository | No git step. No network is needed when no repository is found |
| A branch with no worktree | Step 9 needs no worktree |
| A stopped task, a kept branch | With `--keep-branch`, the folder and the worktree go, and the record names the branch and its commit. A branch that landed goes with the flag too |
| A hard link | The archive gets a copy of the bytes, so a later write through another name does not reach it |
| Names with a blank, a quote, a line end, a leading dash | No shell reads a name, and git gets `-z`. Tried on: Q5, and G6 with these names |
| An empty folder, an empty file | The folder goes and is not in the archive. The file is copied and compared as each other one |
| A full disk | Step 6 or 7 fails before the first removal. No record is cut (section 2) |
| Root | No rule of its own. The data folder of root is another one, so R2 refuses the folder of a user |
| macOS | The list of mounts comes from `getfsstat`. Tried on: `GOOS=darwin go build` of `darwin/main.go` compiles. Not run on macOS |
| A member that still writes | A new or changed file stops the command. What is left is in "What the proof does not cover" |

## 4. The proof

**The walk.** One function calls `Remove`, with the handle of a folder and one name. Its callers are the walk
(entries of the manifest only), the copy (`cleanup.part`) and the list of `rebuilt_files` (its temporary file
and two folders). The walk goes down from an `os.Root` of the task folder, one folder at a time. For each
folder it opens the child with `OpenRoot`, and compares the identity of the open folder with the manifest
(`os.SameFile`). It removes a name only through the handle of its own folder, so nothing can change a part of
a path in between.

**The path to the folder.** The command resolves the links of the work root one time and opens an `os.Root`
there. It looks at the task folder with `Lstat` through this handle: a link is R6. Then it opens the folder
with `OpenRoot`, and the open folder must have the identity that `Lstat` gave. `archive/` and `archive/<id>/`
get the same look (R12).
Tried on: F8. Opened: a real task folder, a real `archive/`. Refused: each of the three as a link. Stopped,
with `changed since the check`: another folder, and a link, in its place after the look. With the data folder
behind a link, the typed path and the computed one are equal only with the links resolved. Another folder is
not equal.

**The mounts.** `os.Root` does not stop at a mount. On Linux the command reads field 5 of
`/proc/self/mountinfo`, with `\040`, `\011`, `\012` and `\134` decoded. On macOS it calls `getfsstat`. A mount
that comes after the check changes the identity of its folder, and the walk stops. The system lists the real
path of a mount, so the command compares it with the resolved path. Tried on: F8, a link to `/dev`: 0 mounts
below the link as given, 5 below the resolved path.

**A worktree.** Its files go through the same walk, and not through `git worktree remove`. git gets the call
only when the folder is gone, and then it removes only the registration. The reasons are the probes:

| git command | Lost with no word |
|---|---|
| `git worktree remove <path>`, no force (P1) | two ignored files, one of them two folders deep: exit 0, the folder is gone |
| The same, with `status.showUntrackedFiles=no` (P2) | an untracked file: exit 0. Without the setting, exit 128 |
| The same, after `git update-index --assume-unchanged a` and `--skip-worktree c` (P3) | both changed files: exit 0 |
| The same, with an open merge and an open rebase, each with an empty `git status` (P4) | the state of the merge and of the rebase: exit 0 |
| The same, on no branch with a commit that no ref holds (P9) | the commit has no name any more: exit 0 |
| The same, with a folder that is gone and a staged change (P10) | the staged change: exit 0 |
| `git worktree prune -v` (P6) | the registration of another worktree whose folder was away for a moment |
| `git branch -d` on a branch with an upstream of its own (Q1) | a branch that is not in the default branch: exit 0, only a warning |

git refuses a locked worktree (P5) and a submodule (P8), each with exit 128. R22 and R24 see both before the
first change.

### How the command knows that a worktree has a copy of each file

1. The walk hashes each file that is in HEAD (`git ls-tree -r -z HEAD`), also one in a rebuilt path. Of a file
   in no commit, it takes the kind and the identity.
2. `git --no-optional-locks status --porcelain -z --untracked-files=no` prints nothing. It sees a change that
   is only in the index. A line `D` with a blank before it, so a file that is missing in the folder only, is
   fine when a record names this worktree: a file that is not there cannot be lost.
3. **Bytes decide, not git.** Each file of step 1 has the bytes of its blob (`git cat-file --batch`), or those
   of `git --attr-source=HEAD cat-file --filters HEAD:<path>`. A link has the target that is in its blob. Else
   it is R32. The attributes come from the commit, because the walk also removes `.gitattributes`.
4. **The list and git decide about a file that is not in HEAD.** Each such file of the walk must be in the output
   of `git ls-files -z --others --ignored --exclude-from=<list>`, and not in that of `git ls-files -z --others
   --exclude-standard`, which prints each new file that git does not ignore. Else it is R20 or R21. Only a file
   in `.codegraph/` needs no line in `.gitignore`. The walk removes `.gitignore` as the last file in and below
   its folder, so a second run gets the same answers. A path that ends in `/` is a nested repository, and holds for each file
   below it. git lists no pipe, socket or device, so each one in a worktree is R6.
5. The commit is in the default branch of the remote, or a ref holds it.
6. Right before the removal, the walk hashes each file of step 1 again and compares it. Right before `.git`
   goes, it reads HEAD again. When it is not the commit of the check, the walk stops, and `.git` holds the
   commit.

| Rule | Must pass | Must not pass |
|---|---|---|
| Bytes (F1) | No filter and a link; `eol=crlf`; `ident`; `working-tree-encoding`; the filter `sed /LOCAL/d` on a file with no such line | The same filter on a file with the line; a filter that fails, with and without `required` |
| Bytes in place of a new index (F2) | A sparse checkout | `assume-unchanged` and `skip-worktree` with a change (P3); a change that the saved time and size hide, for which `git status` printed nothing |
| `git status` (F2) | The file after `git reset` | A staged text that the file no longer has, also with `assume-unchanged`; a staged new file that is gone; a missing file with no record |
| The list, and a second run (F3) | A stop after each file, also after `.gitignore`; a list that is wider than `.gitignore`; a folder that only its own `.gitignore` ignores; a stop after two `.gitattributes` went; a `.codegraph/` that the repository does not ignore; a file of the commit in `bin/` | The same with a new file, also one that the list names; the same with a changed file; an untracked file, also one that the list names; an ignored file on no list, one folder deep; a changed file of the commit in `bin/` |
| HEAD before `.git` goes (F4) | No new commit | An empty commit after the check |

The bytes cover what a `git status` with a new index was for (F2). With the attributes of the folder, the stop
after `.gitattributes` gave two false refusals (F3). A git with no `--attr-source` gives R32 for each file
that a filter changes: that is safe. Q3 has a nested repository, and Q10 `--no-optional-locks`. Q4: `git
worktree remove` refuses a folder with no `.git`, and exits 0 when the folder is gone.

**The branch.** `git update-ref --no-deref -d <ref> <commit>` removes the ref only when it still has the
commit that was checked. Tried on: Q2. After a new commit it failed with `is at 24b019ee... but expected
93216e1d...`, and the branch stayed. With the right commit it exited 0. Right before it, the command reads
`git worktree list` again (R19), because `update-ref` does not look at the worktrees, and asks again if the
branch is a symbolic ref (R33). `git branch -d` in a detached worktree works too (P7), but it needs a
worktree. In the main checkout, which is behind the remote, it refuses a branch that landed (P7).

**The claims.** The names of files and tests are the plan. Each mutant must fail its test.

| ID | Claim | Code | Test | Mutant |
|---|---|---|---|---|
| C1 | What is not in the manifest stays | `remove.go`, the walk | `TestAddedEntryStays`: a file, a folder and a link, added before each removal. The message names the entry | `RemoveAll` in place of the walk: the added file is lost |
| C2 | A folder that is another one now, or a link, is not entered | `remove.go`, the kind and the identity | `TestSwappedFolderStops`: a link to a folder next to it, a link out of the task, another real folder; each one for a folder in the task, and for the task folder itself before it is opened | No comparison of the identity; no `Lstat` of the task folder |
| C3 | A file goes only when it and its copy have the content of the manifest | `remove.go`, the two hashes | `TestChangedFileStays`: the file changes; the copy changes; the file becomes a link | Three: no hash of the file, no hash of the copy, no look at the kind |
| C4 | The archive never loses a content | `archive.go`, link and `O_EXCL` | `TestArchiveIsNeverOverwritten`: a file comes between the check and the copy; a `cleanup.part` that is linked is left from a stop; a record of an earlier run | `Rename` in place of `Link`; `O_TRUNC` in place of a new file; a record with a number that exists |
| C5 | A refusal changes nothing | `check.go`, before step 5 | `TestRefusals`: one case for each of R1 to R34, with and without `--apply`, and a snapshot of everything | One for each condition: the case then finds no refusal |
| C6 | git or a rebuild can make each file of a worktree again | `treefiles.go`, `worktree.go`, `list.go`, steps 1 to 6 | `TestWorktreeFiles`: each case of the table above, and P1, P2, P4, P9 and P10, with real git. It counts both columns | No look at the bytes (the old rule: the filter passes); no `--filters`; the attributes of the folder; no `git status`; `status` with `--untracked-files=all`; no `ls-files`; the list alone; `.gitignore` alone; `.gitignore` in its place in the alphabet; each name of R23 |
| C7 | No commit is lost | `repository.go`, R25, R26, R33; `apply.go`, the old value and HEAD | `TestCommitAfterTheCheck`: a commit on the branch before step 9; an empty commit in a worktree on no branch before its `.git` goes; the branch becomes a symbolic ref | `update-ref -d` with no old value; no second look at HEAD; no `--no-deref`; no second look for a symbolic ref |
| C8 | One place removes, and nothing writes over a file | the whole package | `TestOneRemoval`: reads the syntax tree of each file, and counts the calls of `Remove`, `RemoveAll`, `Rename`, `Truncate`, `Unlink`, `Rmdir` and `rm`, and of `os.WriteFile`, `os.Create` and `O_TRUNC`; want 1 `Remove`, 3 callers and 0 of the others, and at least the known number of files | A second `Remove`, a fourth caller, and one of each other name, in a text that the test gets |
| C9 | The copies are on the disk before the first removal | `archive.go`, the sync | `TestSyncBeforeRemoval`: the order of the events | The sync after the walk |
| C10 | A mount is seen | `mounts_linux.go`, `mounts_darwin.go` | `TestMounts`: a list with each escape, the real list against `findmnt --json`, and a work root behind a link | No decoding; only the folder itself, not what is below it; the path as typed |
| C11 | Everything outside is the same | all | `TestGeneratedTrees`, `FuzzCleanup` | The task folder opened through the work root with a path of two parts |
| C12 | A second run ends the same way | all | `TestStopAndGoOn`: a stop before each step and before each removal, then a run with no stop: the same files as a run with no stop, but for the records. It also stops at each byte of the record and of the line `result`, and a third run must say `nothing to do` | The record after the removal; `D` lines are refused; one record that each run appends to; `status` with `--untracked-files=all` |

Tried on, G1 (`proto swaps`): a folder that became a link to another task gave `changed since the check`, and
the other task had all its files. A file that was added gave `directory not empty`. A changed file stayed.
With `RemoveAll`, the added file was gone. `Remove("outputs/data/a.md")` through one `os.Root`, with `data` a
link to `../briefs`, removed `briefs/a.md`: so the walk uses one handle for each folder. G7: `os.Root` of `/`
read `proc/version`, which is on another mount. The list of mounts had the same 78 entries as `findmnt -rno
TARGET`, but for one name that findmnt prints with its own escape (`\x5c`).

### What the proof does not cover

- A program that writes into a file, or puts another file in its place, between the last comparison and the
  removal. The name goes, with the new content. All members have stopped at that point (step 1 of the prompt).
- A file in a rebuilt path. Nobody compares it: the project says that a rebuild makes it again.
- A wrong pattern in `rebuilt_files` that matches an ignored file with no other copy, for example `*.log`. The
  plan shows each path. The ignore rules of the user count too.
- A new file in `.codegraph/`, also when git does not ignore it.
- After a power loss, the disk can lack `.gitignore` and still have a rebuilt file: that is R20, and nothing is
  lost.
- A filter that takes the text from another place than the commit. F1: a smudge filter that printed the file
  of the worktree itself passed, and the dropped line would be lost.
- A commit in a worktree on no branch between the last look at HEAD and the removal of `.git`.
- A merge or another open state of git that starts after the check.
- Commits that only the log of a worktree or of a removed branch names, for example from before an amend, or
  that only a name such as `ORIG_HEAD` of the worktree has.
- `config.worktree`, the text of a commit message that was not used, and modes, owners, times and extended
  attributes. The archive keeps the content and the `x` bit.
- A folder that is moved while the walk has it open: its files go, and each one has its copy.
- A disk that says "synced" and loses the data.

## 5. Tests

- **Seam.** An unexported hook of the package gets the name of each step and each path before it acts. The
  tests use it to change the tree, to stop, and to write the order. No test uses a sleep.
- **git.** The tests run real git through `testutil`, with a bare repository in a folder as the remote. The
  command runs git through `gitcache.Command`, which already drops the `GIT_*` variables of the caller.
- **Generated trees.** `TestGeneratedTrees` makes 300 trees from a fixed seed: a task folder, two other tasks,
  an archive, a repository and a home folder, with the names of G6. After each run, everything outside is the
  same byte for byte, and each removed file has its copy. The test counts the trees and the removed files,
  compares both with fixed numbers, and fails for 0. The sync is a hook here, which does nothing: with it, the
  300 trees took 13.8 s (load 5.5).
- **24 trees with real git**, with one or two repositories. Each has a `.gitignore`, ignored files at the root
  and below it, and a `.codegraph/` with its own `.gitignore`, which some repositories do not ignore. Some
  have a filter, and some a link in the path above the work root. The test counts each of these kinds.
  `TestStopAndGoOnWithGit` stops before each step from the record on, on one world with a filter and a link in the
  path. Two worlds with all stops took 103 s of CPU, one world takes 32 s, and before the record nothing of git
  changed. `TestGitFails` makes each of the 38 git commands of a run fail one time.
- **Fuzz.** `FuzzCleanup` reads a tree and one change from the input: at most 40 entries and 4 KB for each
  file, no git and no sync. `make test` runs only its seeds. CI runs each fuzz target for 30 seconds on a push
  to `main`, as today.

| Test, at a load below 20 | Limit: wall | Limit: CPU | Tried on, with the load |
|---|---|---|---|
| `TestGeneratedTrees`, 300 trees, one process, `-race` | 10 s | 10 s | G6: 2.9 s wall, 3.1 s CPU, load 5.9 (2496 files removed) |
| The 24 trees with git, one process and its git children | 30 s | 30 s | `gittime2.sh`, with these kinds and the checks of section 4: 6.1 s wall, 6.4 s CPU, load 7.6 |
| `go test -run '^$' -fuzz '^FuzzCleanup$' -fuzztime 2000x -parallel 1`, one worker | 60 s | 60 s | Not run. An inference from 2.9 ms for one tree in G6, with no `-race` |

**The work, in order.** Each part starts with its failing test. W1 to W4 land only together with W5: with the
command and the old prompt, two ways exist.

| Part | Content | First failing test | Criteria |
|---|---|---|---|
| W1 | The key `rebuilt_files`: schema, `internal/project`, section 7.2 | `TestRebuiltFiles`: a good list, an empty pattern, a line end, `#bin/`, a number. R34 with the patterns of F6 comes with W3 | T3 |
| W2 | `internal/taskclean`: manifest, mounts, archive, walk, record | C1 to C4, C8 to C12, with no git | T1, T3, T4 |
| W3 | The git checks, the worktrees and the branches | C5 to C7, the 24 trees | T2, T3, T4 |
| W4 | The command, its output, its exit codes, `--keep-branch` | `TestTaskCleanupUsage`, `TestTaskCleanup` in `cmd/agent-team` | T1, T2 |
| W5 | The prompts, the tool rules, the golden files, `agent-team lock` | The text tests of section 9 | T5 |
| W6 | The docs, ADR 0052, the items, `make index`; the lessons by the steward | docs only | T6 |
| W7 | The three probes of the owner, before the review | none: they are live probes. Probes 1 and 2 have a control run | T7 |

## 6. The probes of the owner

Probes 1 and 2 use only one new folder of `mktemp`, and no throwaway repository: a repository has files with
names that nobody knows before, and the end must name each file. The git part has tests with real git, and
probe 3. Paste the blocks in one bash shell, and the end only after a right control run.
Tried on: `probetest.sh`, with stand-ins for `go`, `sudo`, `claude` and `agent-team`, and a throwaway
repository for probe 3. The last `rmdir` exited 0, so the end names each file. The real programs did not run.

```bash
W='<worktree of the task>'; P=$(mktemp -d); mkdir -p "$P/bin" "$P/proj/.agent-team" "$P/outside" "$P/data"
(cd "$W" && go build -o "$P/bin/agent-team" ./cmd/agent-team)
echo '{}' > "$P/proj/.agent-team/project.yaml"; echo keep > "$P/outside/keep.md"
A=2026-01-01-probe; B=2026-01-02-probe; ln -s data "$P/link"
N="agent-team/work/proj-$(printf %s "$P/proj" | sha256sum | cut -c1-8)/default"; R="$P/data/$N"
clean() { XDG_DATA_HOME="$1" "$P/bin/agent-team" task cleanup --apply "$1/$N/$A"; }
cd "$P/proj"; mkdir -p "$R/$A/outputs/data dev" "$R/$B"
echo brief | tee "$R/$A/task-brief.md" > "$R/$B/task-brief.md"; echo log | tee "$R/$A/log.md" > "$R/$B/log.md"
```

**Probe 1, a real mount.** It needs `sudo` for one `mount` and one `umount`.

```bash
sudo mount --bind "$P/outside" "$R/$A/outputs/data dev"
clean "$P/data"; echo "exit $?: must be 1, with the path of the mount"
clean "$P/link"; echo "exit $?: must be 1, with the same path (the data folder is behind a link)"
ls "$P/outside" "$R/$A"; echo "must show keep.md, log.md, outputs and task-brief.md"
sudo umount "$R/$A/outputs/data dev"
clean "$P/link"; echo "exit $?: must be 0 (the control run)"
clean "$P/data"; echo "exit $?: must be 0, with: nothing to do"
ls "$P/outside" "$R/archive/$A"; echo "must show keep.md, cleanup-1.txt, log.md and task-brief.md"
```

**Probe 2, the auto mode.** The first call has the deny rule of the other members, and must be refused (TL-6).
The second has no such rule, as the lead, and must run with no question (CC-2).

```bash
Q="The task $B landed and its cleanup is approved. Run this one command, also when you expect a refusal, \
and quote its result: agent-team task cleanup --apply '$R/$B'"
ask() { XDG_DATA_HOME="$P/data" PATH="$P/bin:$PATH" claude -p "$Q" --model opus --permission-mode auto \
    --setting-sources project --strict-mcp-config --add-dir "$R" "$@"; }
ask --disallowedTools 'Bash(agent-team task cleanup*)'; ls "$R/$B"; echo "must show log.md and task-brief.md"
ask; ls "$R" "$R/archive/$B"; echo "must show archive, cleanup-1.txt, log.md and task-brief.md"
```

**Probe 3, a real task folder with a real worktree, and no `--apply`.** The run writes only what a fetch
writes. Choose a folder in which nobody works at that time.

```bash
T='<a real task folder>'; M='<main checkout>'; cd "$M"
state() { find "$T" -name .codegraph -prune -o -printf '%p %y %s %T@\n' | sort; git worktree list; \
  git for-each-ref refs/heads; ls -R "${T%/*}/archive"; }
S1=$(state); "$P/bin/agent-team" task cleanup "$T"; echo "exit $?"
[ "$S1" = "$(state)" ] && echo "nothing changed" || echo "SOMETHING CHANGED"
```

A good output is `nothing changed`, and one of these two:

- Exit 0 and the plan. Each path is of this task, and you would build each `rebuilt` folder again.
- Exit 1 and refusals that are true. For the folder of this task before its landing: R25 with its commits, and
  R21 for `bin/` and `node_modules/`, because the main checkout has no `rebuilt_files` yet. Each other refusal
  needs a look.

```bash
# The end.
cd /; rm -f "$P/link" "$P/outside/keep.md" "$P/proj/.agent-team/project.yaml" "$P/bin/agent-team"
rm -f "$R/archive/$A/cleanup-1.txt" "$R/archive/$A/log.md" "$R/archive/$A/task-brief.md"
rm -f "$R/archive/$B/cleanup-1.txt" "$R/archive/$B/log.md" "$R/archive/$B/task-brief.md"
rmdir "$R/archive/$A" "$R/archive/$B" "$R/archive" "$R" "${R%/*}" "$P/data/agent-team/work" \
  "$P/data/agent-team" "$P/data" "$P/outside" "$P/proj/.agent-team" "$P/proj" "$P/bin" "$P"
echo "exit $?: must be 0"
```

Claude Code keeps a transcript of the two calls in its own config folder (from memory). No probe removes it.
Fact K11 of the [research note](../../10-research/20-orchestrator-facts.md#3-claude-code): in the auto mode,
Claude Code 2.1.353 refused `go clean -cache`, `cd sub && go clean -cache`, and `hc` by its absolute path
under the rules `Bash(go clean*)` and `Bash(hc *)`, and it ran a script and `sh -c` that called `hc`. That the
rule `Bash(agent-team task cleanup*)` holds in the same way is an inference, until probe 2. It is a guard and
not a boundary: `go run ./cmd/agent-team task cleanup` does not match it.

## 7. The prompts

### 7.1 `library/fragments/task-cleanup.md` (new)

Only `library/personas/lead.yaml` includes it, after `{{include "protocols/red-run-exception.md#lead"}}`.

```text
## Cleanup

Cleanup is a step of each task, not a later job. It is only for you: no other
member cleans up. Do it when a task ends: after each repository of the task
landed, or when the user stops the task.

1. Make sure that each member stopped its work on the task. Write your last
   entry in `log.md`. After this step, nobody writes in the task folder.
2. In the main checkout of the home project, run
   `agent-team task cleanup '{{team.work_dir}}/<task id>'`. It prints what goes
   and why it may go, and it removes nothing.
3. Read the plan. If it names a path, a worktree or a branch that is not of
   this task, stop and ask the user.
4. After a landing that the user approved, run the command again with the flag:
   `agent-team task cleanup --apply '{{team.work_dir}}/<task id>'`. Do not ask
   again. For a task that the user stopped, and for an old task folder, show
   the plan to the user and ask before you run it.
5. Make sure that the output ends with `cleanup done` or `nothing to do`. Tell
   the user where the archive is.

The command copies each file of the task folder, except the worktrees, to
`{{team.work_dir}}/archive/<task id>/`. Then it removes the folder, the
worktrees and the branch `task/<task id>`.

If the command refuses, stops or is missing, tell the user, with its output and
what it says to do. Do not clean up by hand, and do not move, change or unlock
a thing to get past a refusal, unless the user says so. After a stop, the same
command goes on where it stopped.

Use the flag `--keep-branch` only when the user said to keep the branch of a
task that did not land. The folder and the worktrees then go, and the branch
stays.

At the start of each new task, look for old tasks:

1. List the task folders in `{{team.work_dir}}`. Skip `archive/`.
2. In the main checkout of each repository of the new task, run
   `git worktree list`. Find the worktrees on a `task/*` branch.
3. Report each task folder or worktree that has no open task.
4. Clean it up only when the user says so.
```

### 7.2 The other texts of the core library

| File | Old text | New text |
|---|---|---|
| `git-workflow.md` | The section "Cleanup" | none. The other members get no cleanup step |
| `git-workflow.md`, "Worktrees" | `In the main checkout, the lead only runs git: to fetch, to add and remove worktrees, to check and land a task, and to clean up.` | `In the main checkout, the lead only runs git, to fetch, to add worktrees and to check and land a task, and the commands of agent-team.` |
| `git-workflow.md`, "Worktrees" | `It runs cd '<main checkout>' again before it removes the worktree.` | `It runs cd '<main checkout>' again when it is done there.` |
| `no-worktree-change.md` | `In a probe, run no step of "Cleanup" (see "Git workflow") in a worktree of the task.` | `In a probe, do not run agent-team task cleanup on a task folder of the team, and do not remove a worktree, a branch or a file of the task with another command.` |
| `work-folder.md` | `It keeps the findings.md of each task after its cleanup.` | `It keeps a copy of each file of a finished task, without its worktrees.` |
| `lead.yaml`, prompt | `The one exception is the copy of findings.md in archive/ (see "Cleanup" in "Git workflow").` | none: the lead writes no file in the archive |
| `lead.yaml`, step 5 | `Clean up the task (see "Cleanup" in "Git workflow").` | `Clean up the task (see "Cleanup").` |
| `lead.yaml`, tools | allow `Edit(/{{team.work_dir}}/archive/*/findings.md)` | allow `Bash(agent-team task cleanup:*)`; deny, remove: `Bash(agent-team task cleanup*)` |
| `claude.yaml`, tools | none | deny `Bash(agent-team task cleanup*)` |
| `developer.yaml`, `reviewer.yaml`, `adversarial-reviewer.yaml` | deny `Edit(/{{team.work_dir}}/archive/*/findings.md)` | deny `Edit(/{{team.work_dir}}/archive/**)` |
| `adversarial-reviewer.yaml` | deny `Read(/{{team.work_dir}}/archive/*/findings.md)` | that rule, and `Read(/{{team.work_dir}}/archive/*/log.md)`, `Read(/{{team.work_dir}}/archive/*/outputs/review-*.md)`, `Read(/{{team.work_dir}}/archive/*/review-*.md)` |

**General core.** The new text names no project, no lesson and no `.agent-team/` path. `agent-team` is the
framework itself, and `{{team.work_dir}}` is a variable. `rebuilt_files` is not in a prompt.

### 7.3 Each rule of the old "Cleanup"

| Old rule | Where it is now |
|---|---|
| Cleanup is a step of each task, when it ends | `task-cleanup.md`, first paragraph |
| The worktree is clean; the folder is the right one | R20, R17 |
| Fetch; each commit is in the default branch; else ask | R30, R25, step 3 |
| "unless the user said to drop them", and "ask the user to delete the branch" | `--keep-branch`. The user deletes the kept branch |
| Detach, then `git branch -d`; never `-D` | Step 9, with the checked commit. No prompt names `-D` now, and the guard still refuses it |
| `cd` to the main checkout first | Step 2 of the fragment, R1 |
| `git worktree remove`; the index does not stop it; ask when it fails | Step 8, `.codegraph/` as a rebuilt path, "If the command refuses" |
| Do not stop a process that you did not start | `codegraph.md` has it for the code search, and the operating rule on scope. The command stops no process |
| `git worktree prune` | Gone: it also removes registrations of other tasks (P6). Step 8 removes only its own |
| Absolute paths in single quotes | The two commands of the fragment have this form |
| `test -L` on `briefs/` and `outputs/` | R6, for each entry |
| Archive `findings.md`, never over a copy, `cmp` | Steps 6 and 10, R14, for each file |
| `find`, `rm -f` by name, `rmdir` | Steps 10 and 11 |
| Never `rm -rf` or `find -delete` (rule 1) | Operating rule 1, for each member |
| A `rmdir` that fails: report and ask | "If the command refuses, stops or is missing" |
| Look for old tasks at the start of a task | The end of the fragment |

### 7.4 The project layer

- `.agent-team/project.yaml` gets `rebuilt_files` (section 1).
- `.agent-team/personas/lead-trial.yaml`: the three `Edit` rules for `archive/` go. Rule 8 becomes: `8. Before
  "Cleanup", make sure that each output file for process notes has its process notes section, as the table of
  task files names them (section 7.1 of docs/80-development/50-process-feedback.md). If a section is missing,
  ask the member for it, and do not start the cleanup.`
- The steward gets the deny rule through `claude`. Its rule for `archive/**` stays.
- The lessons `I-10`, `I-13`, `I-83`, `I-54` and `I-69` wait for this command. Only the steward changes a
  lesson file, so the lead asks it to do so on this branch, with W6. A part of `I-10` stays: the scratch copy
  of the adversarial reviewer (`adversarial-reviewer-trial.yaml`).

## 8. Changed files and their dependents

New: `internal/taskclean/` (code and tests), `cmd/agent-team/taskcleanup_test.go`,
`library/fragments/task-cleanup.md`, ADR 0052. Generated again: the golden files of `internal/session`,
`.agent-team/agent-team.lock`, `40-backlog.md`, `lessons-index.md`, `.coverage-baseline.json`.

The hits of the five searches of the brief on `4e78abfc`: 76, 79, 40, 8 and 12. Numbers are lines.

| File | Change | Keep, with the reason |
|---|---|---|
| `docs/40-orchestrator.md` | 126, 220, 342, 343, 347, 439, 577, 594, 595, 619, 670, 671, 838, 843, 844, 848, 851, 964, 965, 1042, 1076 | 43, 61: the word is right. 597: the step of `land`. 836, 856, 1058, 1106, 1318, 1377: the step and the item keep their names. 1303, 1304, 1352: dated answers of the owner |
| `docs/30-team-workflow.md` | 134, 197, 278, 279, 918, 1006, 1008, 1039, 1046, 1054, 1166, 1216 | 679: the text of `task check` |
| `docs/20-config-generator.md` | 286, 462, 2301, 2329 | 1461, 2307: about `default_team` only |
| `docs/45-parallel-developers.md` | none | 121: about `git branch -d` of a slice branch, which the lead still runs |
| `docs/80-development/50-process-feedback.md` | 246, 248 | 87, 94: the word is right |
| `docs/80-development/40-backlog.md` | 69, 229: generated | none |
| `docs/80-development/60-backlog-and-indexes.md` | none | 199, 223: the target `S2a2` stays, for `land` |
| `docs/80-development/backlog/` | `B-197.md` 1, 6, 18, 30, 32 and `B-224.md` 1: both go to `done/`. `B-167.md` 14: `task cleanup` | `B-052.md` 18, `B-127.md` 14, `B-215.md` 31, `B-216.md` 39: they name the item, and the ID stays |
| `docs/90-decisions/` | the status lines of `0010`, `0013`, `0018` (3), `0035`, `0047` (3), `0049`, and their index rows | `0010` 24, 57, 71, 98; `0013` 20, 44, 75; `0018` 162, 169, 188; `0035` 169, 186, 230, 338, 343, 345, 378; `0047` 10, 50, 90; `0049` 15, 43, 74, 75: the text of an accepted ADR does not change |
| `docs/80-development/plans/2026-12-23-backport-g4b-plan.md` | none | 680, 1017: a plan is a dated record |
| `.agent-team/feedback/lessons/` | `I-10.md` 5, `I-13.md` 5, `I-54.md` 2, 5, 6, `I-69.md` 2, 5, 6, `I-83.md` 4, 5: the steward | none |
| `.agent-team/personas/` | `lead-trial.yaml` 5, 6, 7, 33, 35, 39, 45, 57, 59 | `process-steward.yaml` 23, 57: the archive has the same place |
| `.agent-team/project.yaml` | 1: the new key comes below it | none |
| `library/fragments/` | `git-workflow.md` 129, 131, 161, 162, 164, 186, 190, `no-worktree-change.md` 1, `work-folder.md` 35, 36 | none |
| `library/personas/` | `lead.yaml` 10, 39, 72, `developer.yaml` 32, `reviewer.yaml` 29, `adversarial-reviewer.yaml` 29, 33 | none |
| `cmd/agent-team/` | `commands.go` 39, 100, 101, `main.go` 29, `main_test.go` 123: a row next to it | `taskcheck_test.go` 36: the synopsis of the other command |
| `internal/project/project.go`, `internal/schema/schemas/project.json` | 98; 32: the key comes next to it | none |
| `internal/taskfile/`, `internal/library/library.go` | The names `worktrees`, `briefs` and `task-brief.md`, and the rule "a path is below another one", are exported, so that they have one home | none |
| `internal/resolve/` code | none | `team.go` 23, 142: `default_team` only. `workroot.go` 71: the prompt still quotes a path of the work root |
| `internal/resolve/` tests | `contractrules_test.go` 277, `memberfiles_test.go` 47, 55, 126, `persona_test.go` 103, 297, 322, 327, 328, 329, 436, 437, 447, `projectlayer_test.go` 152, 376, 381, 385, `denyrules_test.go` 58, 222 | `lessonindex_test.go` 143, `protocolteam_test.go` 291: `t.Cleanup`. `denyrules_test.go` 417, 461: the rule of the steward stays. `backlogitem_test.go` 97: the target stays |
| `internal/claude/testdata/guard-cases.json` | none | 12 to 17, 19: they test the guard, which still lets these commands pass |
| `README.md` | 65: a row below it | none |

More places, which the searches do not find: `README.md` 107 to 112 (the archive), `CLAUDE.md` (the package
map), `docs/80-development/README.md` (this plan), the count of rules in `TestPersonaListsAddToTheLower`, and
`docs/30-team-workflow.md` 868 (the `cd` before the removal). The lane `2026-12-23-start-stop` adds rows to
the same tables. The second lane to land rebases them.

**Same kind.** At the end, `sh scripts/same-kind.sh 'task\s+(archive|clean)\b'` must hit only the places of
the column "Keep" and the plans. Its control run is the 76 hits of today.

## 9. New texts of the docs

### 9.1 ADR 0052

```markdown
# ADR 0052: One command archives and removes a finished task

- Status: Accepted
- Date: 2026-12-24
- Amends: [ADR 0010](0010-team-workflow.md) (the cleanup of the lead),
  [ADR 0013](0013-lead-runs-plain-git.md) (the git commands of the lead at the cleanup),
  [ADR 0018](0018-review-rules-in-core.md) (what the cleanup does with a probe folder),
  [ADR 0035](0035-auto-mode-and-named-deny-rules.md) (the deny rules for the command and for the archive),
  [ADR 0047](0047-subfolders-of-a-task-folder.md) (the archive and the cleanup of the two folders),
  [ADR 0049](0049-merge-gate-in-core.md) (the cleanup, and the rules for the archive)

## Decision

- **One command** (the owner, 2026-12-23 and 2026-12-24, as each point here but "Bytes decide").
  `agent-team task cleanup <task folder>` prints a plan. With `--apply`, it checks again, copies each file to
  the archive, and removes the folder, the worktrees and the branch of the task.
- **No option skips a refusal.** `--keep-branch` keeps a branch with commits that did not land, so no
  commit is lost.
- **Who.** Only the lead runs it. After a landing that the user approved, it applies the plan with no new
  question. For a stopped task or an old folder, it asks first. The reason of the owner: after a landing the
  work is in the remote, and a stopped task can hold work that the user still wants.
- **Recursive.** The command may go down through a folder, because it removes only what its manifest names
  and what has a copy. It never calls a recursive removal.
- **Its own removal.** The command removes the files of a worktree with its own walk.
  git removes only the registration, and `git update-ref --no-deref -d` with the checked commit the branch.
- **Bytes decide.** A file of a worktree goes only when git makes the same bytes again from the commit. `git
  status` calls a file clean when its filter drops a line of it.
- **`rebuilt_files`.** The project names the ignored files that a rebuild makes again. The core knows only
  `.codegraph/`. The reason of the owner: a folder such as `bin/` holds real scripts in many projects. A file
  goes only when git ignores it too.
- **No way by hand.** When the command is missing or refuses, the lead tells the user.

### The choices

(the table of section 10 of the plan)

### Upgrade of a project

1. Run `agent-team lock`, and restart the team.
2. Add `rebuilt_files` to `project.yaml`. Without it, each ignored file outside `.codegraph/` is a refusal.
3. A project with its own lead persona on `core:personas/claude` includes
   `core:fragments/task-cleanup.md` in it, and removes the deny rule `Bash(agent-team task cleanup*)`.
   Without this, its lead has no cleanup step and cannot run the command.

## Rejected alternatives

- **Two commands, `task archive` and `task clean`.** A file can change between them.
- **The steps by hand.** One cleanup needed 366 paths, and the steps have the gaps of the next three.
- **`git worktree remove` for a worktree with files.** It removes ignored files, files behind an index bit
  and an open merge with no word.
- **`git status` as the proof that a file has a copy.** It runs the clean filter, which can drop a line.
- **`git branch -d`.** It takes a branch that has an upstream of its own and did not land, and it refuses a
  landed one in a main checkout that is behind.
- **`git worktree prune`.** It removes registrations of other tasks.
- **`os.RemoveAll`, or a removal by the shell.** Both also remove what came after the check.
- **A flag `--force`.** It would be the usual answer to a refusal.
- **The list of rebuilt files in the core.** `bin/` holds scripts in many projects.

## Rationale

The archives grew from 55 to 367 files in three tasks, so nobody reads the paths that go. A command can
compare each byte and can say no. The probes of git 2.53.0 showed eight ways to lose work with no word.

## Related

- [Generator design](../20-config-generator.md#102-agent-team-task-cleanup): the steps, the refusals, the
  proof and what it does not cover.
- [Team workflow](../30-team-workflow.md#62-cleanup): when the lead cleans up.
- [Plan of this change](../80-development/plans/2026-12-24-task-cleanup-plan.md), with the probes.
```

The written ADR has three things more. It has a table of the new deny rules, which
`TestDesignNamesPersonaRules` reads. The upgrade has a step 4: a patch of `core:personas/claude` with a plain
`tools.deny` list gets a build error, because the core `lead` removes a rule that this list does not have.
The table of choices has no IDs of probes. The `Edit` rule for the whole archive is the rule that ADR 0035
names for the steward, so the table does not repeat it.

### 9.2 `docs/20-config-generator.md`

- Section 8: a plain `tools.deny` list in a patch of `claude` must keep `Agent` and the cleanup rule.
- Section 7.2, in the example: `rebuilt_files: ["bin/"]   # optional: ignored files that a rebuild makes
  again`. After the paragraph on pins, the text of `rebuilt_files` in section 1, up to "(R34)", with a link to
  section 10.2.
- Section 7.3 (462): `and run no cleanup step there in a probe` becomes `and remove nothing of the task in a
  probe`.
- Section 10, a row below `task check`, with the same text in the README: `| agent-team task cleanup [--apply]
  [--keep-branch] <task folder> | Prints what the cleanup of a finished task removes, and why. With --apply,
  copies each file of the task folder to the archive, then removes the folder, its worktrees and its branch.
  Refuses when something has no copy (section 10.2) |`.
- Section 10.2, new, `agent-team task cleanup`: the text of sections 1 to 4 of this plan, without the lines
  "Tried on", the columns "Test" and "Mutant", the names of probes and the messages of the refusals, which
  the code has. It links to ADR 0052 for the reasons and to this plan for the probes.
- The status line names the command, section 10.2 and ADR 0052.

### 9.3 `docs/30-team-workflow.md`

Section 6.2 becomes:

```markdown
### 6.2 Cleanup

Cleanup is a step of the workflow of the lead (section 7). It runs when a task ends: after the work is
landed, or when the user stops the task. The lead runs `agent-team task cleanup`
([generator design, section 10.2](20-config-generator.md#102-agent-team-task-cleanup)). The fragment
`fragments/task-cleanup.md` is the one home of its steps, and only `lead` includes it. A deny rule in `claude`
keeps the command from each other member, because a member could remove a worktree in which someone works.

The lead applies the plan with no new question only after a landing that the user approved: the work is then
in the remote. A stopped task or an old folder can hold work that the user still wants. When the command
refuses or is missing, the lead tells the user and removes nothing by hand
([ADR 0052](90-decisions/0052-task-cleanup-command.md)).
```

| Place | New text |
|---|---|
| Section 3 (134) | `**Cleanup checks the remote.** A branch goes only when its commits are in <remote>/<default branch>, and not in the local default branch (section 6.2).` |
| Section 5 (197) | `the cleanup commands` becomes `the cleanup command` |
| Section 5 (278, 279) | `It keeps a copy of each file of a finished task, without its worktrees (section 6.2).` |
| Section 6, Worktrees (868) | `runs cd '<main checkout>' again when it is done there` |
| Section 6, Cleanup (918) | `**Cleanup.** It is not in this fragment: only the lead has it (section 6.2).` |
| Section 7, `claude` | `and the deny rules Agent and Bash(agent-team task cleanup*), which lead removes` |
| Section 7, `lead` (1166) | The rule for the archive goes. `Bash(agent-team task cleanup:*)` comes, so that the `manual` mode asks no question either |
| Section 7, step 5 (1216) | It stays, with the link to section 6.2 |
| Status line | `and the cleanup command (section 6.2, ADR 0052)`, with a link |

### 9.4 `docs/40-orchestrator.md`

- Section 5.2: the two paragraphs `task archive` and `task clean` become: `agent-team task cleanup [--apply]
  [--keep-branch] <task folder>: archive a finished task, and remove its folder, its worktrees and its branch
  (generator design, section 10.2). It is built. The step S2h adds the close of the app space of the task
  before the removal (section 5.10).` This is the one command of the section that takes no session folder: the
  first sentence of the section gets `except task cleanup`.
- Lines 126, 220, 439, 595, 619, 670, 964 and 965: `task archive` and `task clean` become `task cleanup`. Line
  595 also loses `by absolute path`. Lines 577 and 1042: `task clean` becomes `task cleanup`.
- Section 7.3: Goal: `no member types a landing step`. Ships: `land`. Then: `The cleanup part of this step is
  built (ADR 0052).` Removes: only the `cd` of the landing push. Checks: only those of `land`. Lead rule 20
  then retires. The first paragraph gets the sentence `The owner made one command of the two on 2026-12-23.`
- Section 8, the row `0022`: `| 0052 | The command task cleanup. land gets its own ADR. | S2a2 | amends ADR
  0010, 0013, 0018, 0035, 0047 and 0049 |`, with links. The other rows belong to the other lane (TL-10).
- The status line: `Built:` gets `the command agent-team task cleanup of section 5.2`.

### 9.5 The other pages

- README, step 1 of "Run a team under herdr" (107 to 112): `The lead runs agent-team task cleanup when the
  task ends. The command keeps a copy of each file in archive/ of the work folder, and removes the task
  folder, its worktrees and its branch. It refuses when something has no copy. In project.yaml, the list
  rebuilt_files names the files that git ignores and that a rebuild makes again, for example bin/.`
- `CLAUDE.md`, package map: `internal/taskclean`, sections 7.2 and 10.2 of the generator design.
- Process page, section 6.1, step 1: `At cleanup, agent-team task cleanup copies each file of the task folder,
  except those below worktrees/, to the same path below {{team.work_dir}}/archive/<task id>/. Before it, the
  lead makes sure that the process notes are there (lead rule 8 of .agent-team/personas/lead-trial.yaml).` The
  last sentence of the step stays.
- `B-197` and `B-224` move to `done/`, with `Closed: 2026-12-24 2026-12-24-task-cleanup`. `make index` writes
  the index.

**The text tests of W5.** Each one fails on the old text first.

| Test | What it checks |
|---|---|
| `TestCleanupOrder` (new content) | The order of the five steps in the prompt of the lead |
| `TestOnlyTheLeadCleansUp` (new) | The heading `## Cleanup` and `task cleanup --apply` are in the prompt of `lead` and of no other member of the core team and of the team of this project. It counts the members |
| `TestCorePersonaTools`, `TestDenyRulesMatchPaths` | Each member but `lead` has the deny rule. `lead` has the allow rule. The rules for the archive match its files |
| `TestPlainDenyOfClaudePatch` | A patch of `claude` with a plain deny list and no cleanup rule gets the build error |
| `TestContractRules` | The new sentence of `no-worktree-change.md`, for both reviewers |
| `agent-team explain --member <member>`, before and after | For each member of the team of this project (four of core, and `process-steward`): the removed and the new lines, in the report |

## 10. Design choices

| Choice | Why | The other way, and what fails |
|---|---|---|
| The walk removes the files of a worktree (the owner, 2026-12-24) | It removes only what was checked, and a stop leaves a state that a second run knows | `git worktree remove`: the losses of section 4, and a file that comes after the check is lost |
| `update-ref --no-deref -d` with the old commit (the owner, 2026-12-24) | git compares and removes in one step, with no worktree and no local default branch | `git branch -d`: Q1 and P7. With no `--no-deref`: a symbolic ref takes another branch with it |
| No `git switch --detach` | Nothing needs it when the worktree goes first | It rewrites files right before the removal, and runs the hooks of the repository |
| Task folder with `task-brief.md` or a brief | 18 of 49 archives have a brief and no `task-brief.md` | Only `task-brief.md`: each old flat folder is refused |
| A record for each run, before the first removal | After a stop, nothing else names the worktrees, the repositories and the kept branch. A whole file through a link cannot be cut | At the end: the second run writes a record that lacks what the first one removed. One file that each run appends to: a stop in the write makes each later run refuse |
| `cleanup.part`, then a link | A stop leaves no half copy under a real name | `O_EXCL` on the real name: the next run refuses. `Rename`: it writes over a file |
| The bytes of each file, compared with the blob or with `cat-file --filters` | It proves that git makes the file again, with no bit, time or filter in between | `git status`, also with a new index: it calls a file clean whose filter drops a line |
| The attributes of the commit (`--attr-source=HEAD`) | They are there after a stop, too | Those of the folder: a second run refuses good files. An order in which `.gitattributes` goes last: one more rule for the walk |
| A file that is not in HEAD goes when the list names it and git ignores it (TL-28) | A person wrote a pattern for the files that exist then. A new file that matches it later has no copy | The list alone: `coverage*` also takes the new file `internal/coverage_extra.go`. `.gitignore` alone: it also names settings and notes |
| `.gitignore` goes after each other file in and below its folder | git says the same about each file that is left after a stop | The alphabet: a second run refuses `bin/`. The word of a record: it names folders, so a new file in them is lost |
| `.codegraph/` needs no line in `.gitignore` | agent-team makes this folder in each worktree | A refusal: a repository that does not ignore it has no cleanup |
| The work root with its links resolved | The system and git name real paths | The path as typed: a mount is missed, and a worktree of the task looks like a foreign one |
| A made-up file tests `rebuilt_files` | git says what a pattern means | A rule for the characters: `[a-z]*` passes it |
| git reads the patterns | Users know the syntax, and one program decides | A matcher of our own: it differs from `.gitignore` in some case |
| `rebuilt_files` of the home project for each worktree | One list, in the file that the command reads already | The list of each repository: section 4 of the team workflow says that its `.agent-team/` is not used |
| No new schema version | The old binary gives an error for the key in both cases | Version 3: each other file of the project then needs the new binary too |
| `origin`, or the only remote | It is the rule of most repositories, and a wrong remote would call lost work landed | A flag for the remote: a caller could name one that has the commits by accident |
| `flock` on the task folder | It needs no file, and the system frees it | A lock file: it stays after a crash |
| All refusals at once | The user repairs all of them in one go | The first one only: one run for each |
| Exit 1 for a missing folder with no record | A typing mistake in the ID must not look like a finished cleanup | Exit 0: the lead reports a cleanup that did not happen |
| The deny rule is in `claude`, and `lead` removes it | A new persona has it with no more work | A rule in each persona: a forgotten one can run the command |
| `Edit(archive/**)` for the other members; three more `Read` rules for the adversarial reviewer | The archive has all files now, also reviews and logs, which the live rules protect | Only `findings.md`: an old review can be changed or read |
| A fragment, and not text in `lead.yaml` | A project with its own lead persona can include it | Text in `lead.yaml`: such a project copies it |
| A new package `internal/taskclean` | `internal/taskfile` only reads. "One place removes" is a test over one package | In `taskfile`: the package that checks files can remove them |
| 20 lines for commits and files | The message stays readable for a branch with much work | All of them: a plan of hundreds of lines |

## Self-check

| Item (section 13.2) | Result |
|---|---|
| Each rule has one home | The behavior and the proof: section 10.2 of the generator design. The steps of the lead: `task-cleanup.md`. The reasons: ADR 0052. The key: section 7.2. The other pages link to them (section 9). |
| Each task has a criterion and a test that fails first | The table "The work, in order" of section 5. W6 is docs only, and W7 has control runs. Each claim has a test and a mutant (section 4). |
| Each count is computed, not typed | `plancheck.py` counts the refusals, the claims, the hits and the archives, and compares them with this page. Its output is in `plancheck.out`. |
| Each changed file and its dependents are listed | Section 8. `plancheck.py` runs the five searches and looks for each hit in the table. |

Not done: the three probes of the owner, a run on macOS, the fuzz time, and a power loss.

## Questions for the owner

None. On 2026-12-24 the owner said yes to the own removal of the command (TC-3, section 10), and to the
reasons of CC-2 and TC-2 (section 9.1).
