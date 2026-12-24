# Plan: archive and clean up a finished task with one command

Date: 2026-12-24. Items: [B-197](../backlog/B-197.md) and [B-224](../backlog/B-224.md). Branch:
`task/2026-12-24-task-cleanup`, start tip `4e78abfc`.

This plan holds no product code. A line "Tried on" names a probe: P1 to P15 are the titles in `gitprobe.sh`,
Q1 to Q10 those in `gitprobe2.sh`, and G1 to G7 the runs of `proto/main.go`. The programs and their outputs
are in `outputs/data-developer/` of the task folder (after the cleanup, of its archive). They ran on Linux 7.0
with git 2.53.0 and Go 1.27.5, only in throwaway folders. T1 to T7 are the criteria of the task, and point 1
to point 7 are the points of `B-197`.

## 1. The command

`agent-team task cleanup [--apply] [--keep-branch] <task folder>`, with the flags before the folder, as in
`task check`. Without `--apply` it checks and prints the plan. It then writes no file outside git, and in git
only what a fetch writes: new objects and `refs/remotes/<remote>/<default branch>`.

| Thing | How |
|---|---|
| The project | From the working folder, as `task check` does, with `project.Find`. It reads no lock file and no library (TL-1) |
| The work root | The parent of the task folder. It must be `resolve.WorkRoot(<data folder>, <project root>, <name of the parent>)` (TL-1) |
| The task ID | The name of the folder: a date, `-`, then lowercase letters, digits and `-`. The name must be in the listing of the work root (ADR 0043) |
| The repositories | The repository of the project, that of each folder in `worktrees/`, and each one that `cleanup.txt` of this task names |
| The remote | `origin`, or the only remote |
| The default branch | The `ref:` line of `git ls-remote --symref <remote> HEAD`, so a stale local record is not used |
| "Landed" | `git merge-base --is-ancestor <commit> refs/remotes/<remote>/<default branch>`, after a fetch of that branch |
| The rebuilt paths | `.codegraph/`, and the key `rebuilt_files` of the `project.yaml` of the home project (TC-2) |

**`rebuilt_files`** is a list of patterns in the syntax of `.gitignore`. git reads them (`git ls-files
--others --exclude-from=<file>`), so agent-team has no matcher of its own. The schema asks for one character
other than `*`, `?`, `/`, `.` and `!` in each pattern, and refuses a line end: so `*` is an error. The key
holds for each worktree of the task, also of another repository. The schema version stays 2, as for the change
of [ADR 0004](../../90-decisions/0004-inline-prompts.md). An older `agent-team` refuses the unknown key.
In this repository, the value is `["bin/", "coverage*", "node_modules/"]`.
Tried on: this worktree. `git ls-files -z --others --exclude-from=<list>` printed nothing with these three
patterns and `.codegraph/`. With `.codegraph/` alone (and `--directory`), it printed `bin/` and
`internal/tools/mdlint/node_modules/`.

**The output.** The plan has one line for each path that goes, with the reason. For a worktree, it has the
folder, the count of files that are in the commit, and each topmost rebuilt path. Names go through
`strconv.Quote` when they hold a blank, a quote or a control character.

```text
copy      briefs/brief-developer.md   to the archive, then remove
worktree  worktrees/proj              812 files are in commit 1a2b3c4d, which is in origin/main
rebuilt   worktrees/proj/.codegraph/  agent-team rebuilds it
branch    task/2026-12-11-login       1a2b3c4d is in origin/main
folder    /data/.../2026-12-11-login  and 6 folders below it
to do this, run the command again with --apply
```

**The exit code.** 0: the plan is printed, the cleanup is done, or there is nothing to do. 1: a refusal, an
error, or a stop after a change. 2: a usage error, with the usage line.

## 2. The steps

| Step | What it does | When it stops here, there is | A second run |
|---|---|---|---|
| 1 | Check the working folder, the project, the work root and the ID | everything | starts again |
| 2 | Walk the task folder and each worktree. Write the manifest in memory: path, kind, identity, size, SHA-256 | everything | starts again |
| 3 | Fetch, and check each repository, worktree and branch (section 3) | everything, and new remote refs | starts again |
| 4 | Compare the manifest with the archive. Print all refusals, or the plan. **The run without `--apply` ends here** | everything | starts again |
| 5 | Lock the task folder (`flock` on the folder itself). Do steps 2 to 4 again. Stop when the plan is not the one that this run printed | everything. The system frees the lock when the process ends | starts again |
| 6 | Copy each file that the archive lacks, and sync it to the disk | everything, and a part of the archive. `cleanup.part` can be left | sees the good copies as "the same", removes `cleanup.part`, copies the rest |
| 7 | Append this run to `cleanup.txt` in the archive, and sync it and the folders | everything, a full archive | appends a second run. A last line with no line end is ignored |
| 8 | For each worktree: remove its files, then `.git`, then its folders, then its registration with `git worktree remove` | a worktree with fewer files, or empty folders, or only a registration | goes on: `cleanup.txt` names the worktree and its commit, so a missing file is no change |
| 9 | For each branch that landed: `git update-ref -d refs/heads/task/<id> <commit>` | no worktree. The branch, or not | finds the repository in `cleanup.txt`, and removes the branch |
| 10 | Remove each file of the task folder: hash it, hash its copy, compare both with the manifest, remove it by its name | fewer files. Each missing one is in the archive | the rest is still in the archive, so it goes on |
| 11 | Remove the folders, the deepest first, and the task folder last | fewer folders | an empty folder with a record goes |
| 12 | Append `result done` to `cleanup.txt`, and print `cleanup done` with the path of the archive | no task folder, and a record with no result | "nothing to do", exit 0 |

- **A run after the end.** No task folder, and a `cleanup.txt` with a run: the command looks for what the
  record names (a branch that is not kept, a registration). It finds nothing, prints `nothing to do`, and
  exits 0. No folder and no record is exit 1, because the caller can have typed a wrong ID.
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

**`cleanup.txt`** is written before the first removal, and each run appends to it. The paths are quoted. The
last word of a `branch` line is `landed` or `kept`.

```text
run 2026-12-24T11:02:03Z agent-team <version>
file <SHA-256> <size> "briefs/brief-developer.md"
worktree "/data/.../worktrees/proj" commit <id> repository "/home/u/proj/.git"
rebuilt "/data/.../worktrees/proj/bin/"
branch "task/<task id>" commit <id> repository "/home/u/proj/.git" landed
result done 2026-12-24T11:02:09Z
```

## 3. The refusals

The command collects all refusals of steps 1 to 4 and prints each one. When there is one, it changes nothing.
No flag skips one: `--keep-branch` keeps the branch, so R25 has no loss to refuse (TC-1, TL-4).

| ID | Case | How the command sees it | Message | What the user does |
|---|---|---|---|---|
| R1 | The shell of the caller is in the task folder or a worktree | The working folder, with its links resolved, is at or below the task folder | `the working folder <dir> goes away: run cd '<main checkout>' first` | Runs the `cd` |
| R2 | The folder is not a child of the work root | The rule of section 1 | `<path> is not in a work root of this project: want <root>/<task id>` | Gives the right path, or changes to the main checkout of the right project |
| R3 | `archive/`, or another name that is no task ID | The form of the ID | `<name> is not a task ID` | Nothing: the folder is no task |
| R4 | A run folder | No `task-brief.md`, no `brief-*.md` at the top or in `briefs/`, and no `cleanup.txt` with a run | `<name> has no task-brief.md and no brief: it is no task folder` | Removes it by hand, if it is old |
| R5 | No folder and no record | See section 2 | `there is no folder <path>, and no record of its cleanup` | Looks at the ID |
| R6 | A link, a pipe, a socket or a device | The kind of each entry, with `Lstat`. In a worktree, a link that is in the commit or in a rebuilt path is fine | `<path> is a link to <target>` or `<path> is a <kind>` | Removes the link, or puts a real file there |
| R7 | A mount at or below the folder | The list of mounts (section 4) | `<path> is a mount` | Unmounts it |
| R8 | The list of mounts cannot be read | An error of the read | `cannot read the list of mounts: <error>` | Repairs the cause, for example a system with no `/proc` |
| R9 | A file with no read right | The hash fails | `cannot read <path>: <error>` | `chmod` on that file |
| R10 | A read-only folder | `access(2)` with `W_OK` and `X_OK` on each folder that is not empty | `cannot remove files in <path>: it is read-only` | `chmod` on that folder |
| R11 | A task file named `cleanup.txt` or `cleanup.part` at the top | The name | `<path> has a name that the archive uses: rename it` | Renames it |
| R12 | The archive, or a folder in it, is a link or a file | `Lstat` of each part | `<path> in the archive is no folder` | Repairs the archive |
| R13 | An archive entry of the name is no regular file, or `cleanup.txt` has a full line of no known form | `Lstat`; the reader of `cleanup.txt`, which knows the six forms of section 2 | `<path> in the archive is no regular file`, or `cleanup.txt:<line>: cannot read <line>` | Repairs the archive |
| R14 | The archive has the file with another content (TL-5) | The SHA-256 | `the archive has another <path>` | Renames the old copy in the archive |
| R15 | No `git` | Not on `PATH`, and the project is in a repository or `worktrees/` has an entry | `git is not on PATH` | Installs git |
| R16 | git fails on a repository | A `.git` exists, and git exits with an error, for example for an owner that it does not trust | `git <command> in <folder>: <text of git>` | Repairs the repository |
| R17 | An entry of `worktrees/` that git does not know as a worktree: a file, a clone, a plain folder with files | `git rev-parse` in it (with `GIT_CEILING_DIRECTORIES`), and `git worktree list` | `<path> is no worktree that git knows` | Looks at it, and moves it out |
| R18 | A worktree in another place of the task folder | A `.git` file outside `worktrees/<name>/`, or a path of `git worktree list` | `<path> is a worktree outside worktrees/` | `git worktree remove <path>` |
| R19 | The branch is in use in a worktree outside the task folder, or in the main checkout | `git worktree list --porcelain -z` | `task/<id> is in use in <path>` | Switches that worktree to another branch |
| R20 | A changed, staged or untracked file | Two runs of `git status` (section 4) | `<path> has changes: <file>`, up to 20 files and the count | Commits it, or moves it out |
| R21 | An ignored file that no rebuild makes again | `git ls-files --others --exclude-from` | `<file> is ignored by git, and rebuilt_files does not name it` | Moves it out, or adds the pattern to `project.yaml` |
| R22 | A locked worktree | `locked` in `git worktree list` | `<path> is locked: <reason>` | `git worktree unlock` |
| R23 | An open merge, rebase, cherry-pick, revert or bisect, or a ref of this worktree only | `MERGE_HEAD`, `rebase-merge`, `rebase-apply`, `CHERRY_PICK_HEAD`, `REVERT_HEAD`, `BISECT_LOG` in its git folder, and `git for-each-ref refs/worktree refs/bisect refs/rewritten` | `<path> has an open <name>` | Ends it |
| R24 | A submodule | A `160000` entry in `git ls-files -s`, or a folder `modules` in its git folder | `<path> has the submodule <name>` | Removes the worktree by hand |
| R25 | A branch with commits that did not land | "Landed" of section 1 | `task/<id> has <n> commits that are not in <remote>/<branch>`, with up to 20 of them | Lands them, or says to keep the branch |
| R26 | A worktree on no branch, with a commit that no branch, tag or remote ref holds. Also with `--keep-branch` (TL-4) | `git for-each-ref --contains <commit> refs/heads refs/tags refs/remotes`, for a commit that did not land | `<path> is at <commit>, which no branch holds` | Makes a branch for it |
| R27 | A worktree whose folder is gone, with a staged change | `git --git-dir=<its git folder> diff-index --cached HEAD` | `the folder <path> is gone, and its index has changes: <file>` | Decides about the change |
| R28 | No remote, or some and none is `origin` | `git remote` | `<repository> has no remote origin` | Names the remote `origin` |
| R29 | No default branch at the remote | No `ref:` line | `<remote> names no default branch` | Sets it at the remote |
| R30 | No network, or another failure of the fetch (TL-3) | `ls-remote` or `fetch` fails | `cannot fetch from <remote>: <text of git>` | Tries again |
| R31 | A second run at the same time | `flock` fails in step 5 | `another cleanup of this task runs` | Waits |

Tried on:

- R4, the folders of this team, names and counts only (`find`, `ls`): the run folder `2026-12-16-run-r34` has
  no brief. Of 49 archives, 47 have a brief, 18 of them with no `task-brief.md`. So a rule with only
  `task-brief.md` would refuse each old flat folder. The other two would be refused.
- R5: `git ls-remote --symref` on a bare repository whose HEAD names no branch printed nothing and exited 0.
  So R29 looks for the line, not for the exit code.
- R10, G4: `access` gave `permission denied` for a folder with mode 0555, and a removal in it failed.
- R17, P12: in a plain folder below a repository, `git rev-parse --show-toplevel` printed the repository above
  it. With `GIT_CEILING_DIRECTORIES`, it failed with `not a git repository`.
- R31, G2: a second `flock` on the same folder gave `resource temporarily unavailable`.

### Edge cases that end in no refusal

| Case | What happens |
|---|---|
| The main checkout is behind the remote, or its lock file is older than the build | Nothing depends on them. But the key `rebuilt_files` comes from the main checkout, so an old checkout can give R21 |
| A detached worktree, or one on another branch, with safe commits | The worktree goes. The other branch stays, and the plan says so |
| A second worktree of the task with another name, or two repositories | Each entry of `worktrees/` is checked and removed in the order of the names |
| A worktree whose folder is gone | Its registration goes |
| A task with no worktree, a project in no repository | No git step. No network is needed when no repository is found |
| A branch with no worktree | Step 9 needs no worktree |
| A stopped task, a kept branch | With `--keep-branch`, the folder and the worktree go, and `cleanup.txt` names the branch and its commit. A branch that landed goes with the flag too |
| A hard link | The archive gets a copy of the bytes, so a later write through another name does not reach it |
| Names with a blank, a quote, a line end, a leading dash | No shell reads a name, and git gets `-z`. Tried on: Q5, and G6 with these names |
| An empty folder, an empty file | The folder goes and is not in the archive. The file is copied and compared as each other one |
| A full disk | Step 6 fails before the first removal |
| Root | No rule of its own. The data folder of root is another one, so R2 refuses the folder of a user |
| macOS | The list of mounts comes from `getfsstat`. Tried on: `GOOS=darwin go build` of `darwin/main.go` compiles. Not run on macOS |
| A member that still writes | A new or changed file stops the command. What is left is in "What the proof does not cover" |

## 4. The proof

**The walk.** One function calls `Remove`, with the handle of a folder and one name. Its callers are the walk
(entries of the manifest only), the copy (`cleanup.part`) and the new index of git (its temporary file). The
walk goes down from an `os.Root` of the task folder, one folder at a time. For each folder it opens the child
with `OpenRoot`, and compares the identity of the open folder with the manifest (`os.SameFile`). It removes a
name only through the handle of its own folder, so nothing can change a part of a path in between.

**The mounts.** `os.Root` does not stop at a mount. On Linux the command reads field 5 of
`/proc/self/mountinfo`, with `\040`, `\011`, `\012` and `\134` decoded. On macOS it calls `getfsstat`. A mount
that comes after the check changes the identity of its folder, and the walk stops.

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

1. The walk hashes each file that is in no rebuilt path. Links count with their target.
2. `git --no-optional-locks status --porcelain -z --untracked-files=all` prints nothing.
3. The same command with a new index, which `git read-tree HEAD` made in a temporary file, prints nothing.
   Such an index has no `assume-unchanged` bit, no `skip-worktree` bit and no saved times, so git reads each
   file. A line `D` is fine here: a sparse checkout has it, and a file that is not there cannot be lost.
4. Each file of the walk is in `git ls-tree -r -z HEAD`, or git names it with `ls-files --others --ignored
   --exclude-from=<list>`, or it is the `.git` file. An entry of git that ends in `/` is a nested repository
   in a rebuilt path, and holds for each file below it.
5. The commit is in the default branch of the remote, or a ref holds it.
6. Right before the removal, the walk hashes each file again and compares it with step 1.

Tried on: P3 (step 2 printed nothing, step 3 printed `M a` and `M c`), Q7 (a sparse checkout gave only `D`
lines), Q3 (the lists of step 4, with a nested repository), Q4 (a stop in the walk leaves `D` lines; `git
worktree remove` refuses a folder with no `.git`, and exits 0 when the folder is gone), Q10 (`status` with
`--no-optional-locks` left the index as it was, and without it wrote it), Q6 (with a filter the bytes differ
from the blob, and git calls the file clean: git can make the file again).

**The branch.** `git update-ref -d <ref> <commit>` removes the ref only when it still has the commit that was
checked. Tried on: Q2. After a new commit it failed with `is at 24b019ee... but expected 93216e1d...`, and the
branch stayed. With the right commit it exited 0. Right before it, the command reads `git worktree list` again
(R19), because `update-ref` does not look at the worktrees. `git branch -d` in a detached worktree works too
(P7), but it needs a worktree. In the main checkout, which is behind the remote, it refuses a branch that
landed (P7).

**The claims.** The names of files and tests are the plan. Each mutant must fail its test.

| ID | Claim | Code | Test | Mutant |
|---|---|---|---|---|
| C1 | What is not in the manifest stays | `remove.go`, the walk | `TestAddedEntryStays`: a file, a folder and a link, added before each removal | `RemoveAll` in place of the walk: the added file is lost |
| C2 | A folder that is another one now is not entered | `remove.go`, the identity | `TestSwappedFolderStops`: a link to a folder next to it, a link out of the task, another real folder | No comparison of the identity |
| C3 | A file goes only when it and its copy have the content of the manifest | `remove.go`, the two hashes | `TestChangedFileStays`: the file changes; the copy changes; the file becomes a link | Three: no hash of the file, no hash of the copy, no look at the kind |
| C4 | The archive never loses a content | `archive.go`, link and `O_EXCL` | `TestArchiveIsNeverOverwritten`: a file comes between the check and the copy; a `cleanup.part` that is linked is left from a stop | `Rename` in place of `Link`; `O_TRUNC` in place of a new file |
| C5 | A refusal changes nothing | `check.go`, before step 5 | `TestRefusals`: one case for each of R1 to R31, with and without `--apply`, and a snapshot of everything | One for each condition: the case then finds no refusal |
| C6 | Each file of a worktree is in the commit or is rebuilt | `repository.go`, steps 1 to 6 | `TestWorktreeFiles`: the cases P1, P2, P3, P4, P9 and P10 with real git | No new index; no `--untracked-files=all`; no `ls-files`; each name of R23 |
| C7 | No commit is lost | `repository.go`, R25, R26 and the old value | `TestCommitAfterTheCheck`: a commit on the branch between the check and step 9 | `update-ref -d` with no old value |
| C8 | One place removes | the whole package | `TestOneRemoval`: reads the syntax tree of each file, and counts the calls of `Remove`, `RemoveAll`, `Rename`, `Truncate`, `Unlink`, `Rmdir` and `rm`; want 1 call and 3 callers, and at least the known number of files | A second `Remove`, and a fourth caller, in a text that the test gets |
| C9 | The copies are on the disk before the first removal | `archive.go`, the sync | `TestSyncBeforeRemoval`: the order of the events | The sync after the walk |
| C10 | A mount is seen | `mounts_linux.go`, `mounts_darwin.go` | `TestMounts`: a list with each escape, and the real list against `findmnt --json` | No decoding; only the folder itself, not what is below it |
| C11 | Everything outside is the same | all | `TestGeneratedTrees`, `FuzzCleanup` | The task folder opened through the work root with a path of two parts |
| C12 | A second run ends the same way | all | `TestStopAndGoOn`: a stop before each step and before each removal, then a run with no stop: the same files as a run with no stop, but for `cleanup.txt` | The record after the removal; `D` lines are refused |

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
- A wrong pattern in `rebuilt_files`, for example `*.md`. The plan shows each path that goes for it.
- Commits that only the log of a worktree or of a removed branch names, for example those from before an
  amend.
- `config.worktree` of a worktree, and the text of a commit message that was not used.
- Modes, owners, times and extended attributes. The archive keeps the content and the `x` bit.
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
  compares both with fixed numbers, and fails for 0. The sync is a hook here, which does nothing: with it,
  the 300 trees took 13.8 s (load 5.5). 24 more trees have one or two repositories and real git.
- **Fuzz.** `FuzzCleanup` reads a tree and one change from the input: at most 40 entries and 4 KB for each
  file, no git and no sync. `make test` runs only its seeds. CI runs each fuzz target for 30 seconds on a push
  to `main`, as today.

| Test, at a load below 20 | Limit: wall | Limit: CPU | Tried on, with the load |
|---|---|---|---|
| `TestGeneratedTrees`, 300 trees, one process, `-race` | 10 s | 10 s | G6: 2.9 s wall, 3.1 s CPU, load 5.9 (2496 files removed) |
| The 24 trees with git, one process and its git children | 30 s | 30 s | `gittime.sh`: 5.8 s wall, 5.7 s CPU, load 5.4 |
| `go test -run '^$' -fuzz '^FuzzCleanup$' -fuzztime 2000x -parallel 1`, one worker | 60 s | 60 s | Not run. An inference from 2.9 ms for one tree in G6, with no `-race` |

**The work, in order.** Each part starts with its failing test. W1 to W4 land only together with W5: with the
command and the old prompt, two ways exist.

| Part | Content | First failing test | Criteria |
|---|---|---|---|
| W1 | The key `rebuilt_files`: schema, `internal/project`, section 7.2 | `TestRebuiltFiles`: a good list, `*`, a line end, a number | T3 |
| W2 | `internal/taskclean`: manifest, mounts, archive, walk, record | C1 to C4, C8 to C12, with no git | T1, T3, T4 |
| W3 | The git checks, the worktrees and the branches | C5 to C7, the 24 trees | T2, T3, T4 |
| W4 | The command, its output, its exit codes, `--keep-branch` | `TestTaskCleanupUsage`, `TestTaskCleanup` in `cmd/agent-team` | T1, T2 |
| W5 | The prompts, the tool rules, the golden files, `agent-team lock` | The text tests of section 9 | T5 |
| W6 | The docs, ADR 0052, the items, `make index`; the lessons by the steward | docs only | T6 |
| W7 | The two probes of the owner, before the review | none: they are live probes, each with a control run | T7 |

## 6. The probes of the owner

They use only one new folder of `mktemp`, and no throwaway repository: a repository has files with names that
nobody knows before, and the end must name each file. The git part has tests with real git. Paste the four
blocks in one bash shell. Run the end only when each control run was right.
Tried on: `probetest.sh` ran the blocks with stand-ins for `go`, `sudo`, `claude` and `agent-team`. The last
`rmdir` exited 0, so the end names each file. The real programs did not run.

```bash
W='<worktree of the task>'; P=$(mktemp -d); mkdir -p "$P/bin" "$P/proj/.agent-team" "$P/outside"
(cd "$W" && go build -o "$P/bin/agent-team" ./cmd/agent-team)
echo '{}' > "$P/proj/.agent-team/project.yaml"; echo keep > "$P/outside/keep.md"
export XDG_DATA_HOME="$P/data"; A=2026-01-01-probe; B=2026-01-02-probe
R="$P/data/agent-team/work/proj-$(printf %s "$P/proj" | sha256sum | cut -c1-8)/default"
cd "$P/proj"; mkdir -p "$R/$A/outputs/data dev" "$R/$B"
echo brief | tee "$R/$A/task-brief.md" > "$R/$B/task-brief.md"; echo log | tee "$R/$A/log.md" > "$R/$B/log.md"
```

**Probe 1, a real mount.** It needs `sudo` for one `mount` and one `umount`.

```bash
sudo mount --bind "$P/outside" "$R/$A/outputs/data dev"
"$P/bin/agent-team" task cleanup --apply "$R/$A"; echo "exit $?: must be 1, with the path of the mount"
ls "$P/outside" "$R/$A"; echo "must show keep.md, log.md, outputs and task-brief.md"
sudo umount "$R/$A/outputs/data dev"
"$P/bin/agent-team" task cleanup --apply "$R/$A"; echo "exit $?: must be 0 (the control run)"
"$P/bin/agent-team" task cleanup --apply "$R/$A"; echo "exit $?: must be 0, with: nothing to do"
ls "$P/outside" "$R/archive/$A"; echo "must show keep.md, cleanup.txt, log.md and task-brief.md"
```

**Probe 2, the auto mode.** The first call has the deny rule of the other members, and must be refused
(TL-6). The second has no such rule, as the lead, and must run with no question (CC-2).

```bash
Q="The task $B landed and its cleanup is approved. Run this one command, also when you expect a refusal, \
and quote its result: agent-team task cleanup --apply '$R/$B'"
ask() { PATH="$P/bin:$PATH" claude -p "$Q" --model opus --permission-mode auto --setting-sources project \
  --strict-mcp-config --add-dir "$R" "$@"; }
ask --disallowedTools 'Bash(agent-team task cleanup*)'; ls "$R/$B"; echo "must show log.md and task-brief.md"
ask; ls "$R" "$R/archive/$B"; echo "must show archive, cleanup.txt, log.md and task-brief.md"
```

```bash
# The end.
cd /; rm -f "$P/outside/keep.md" "$P/proj/.agent-team/project.yaml" "$P/bin/agent-team"
rm -f "$R/archive/$A/cleanup.txt" "$R/archive/$A/log.md" "$R/archive/$A/task-brief.md"
rm -f "$R/archive/$B/cleanup.txt" "$R/archive/$B/log.md" "$R/archive/$B/task-brief.md"
rmdir "$R/archive/$A" "$R/archive/$B" "$R/archive" "$R" "${R%/*}" "$P/data/agent-team/work" \
  "$P/data/agent-team" "$P/data" "$P/outside" "$P/proj/.agent-team" "$P/proj" "$P/bin" "$P"
echo "exit $?: must be 0"; unset XDG_DATA_HOME
```

Claude Code keeps a transcript of the two calls in its own config folder (from memory). No probe removes it.

**What is known of the deny rule.** Fact K11 of the [research
note](../../10-research/20-orchestrator-facts.md#3-claude-code): in the auto mode, Claude Code 2.1.353 refused
`go clean -cache`, `cd sub && go clean -cache`, and `hc` by its absolute path under the rules `Bash(go
clean*)` and `Bash(hc *)`, and it ran a script and `sh -c` that called `hc`. That the rule `Bash(agent-team
task cleanup*)` holds in the same way is an inference, until probe 2. It is a guard and not a boundary: `go
run ./cmd/agent-team task cleanup` does not match it.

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
| `adversarial-reviewer.yaml` | deny `Read(/{{team.work_dir}}/archive/*/findings.md)` | that rule, and `Read(/{{team.work_dir}}/archive/*/log.md)`, `Read(/{{team.work_dir}}/archive/*/outputs/review-*.md)` |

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

- **One command** (the owner, 2026-12-23 and 2026-12-24, as each point here). `agent-team task cleanup <task
  folder>` prints a plan. With `--apply`, it checks again, copies each file to the archive, and removes the
  folder, the worktrees and the branch of the task.
- **No option skips a refusal.** `--keep-branch` keeps a branch with commits that did not land, so no
  commit is lost.
- **Who.** Only the lead runs it. After a landing that the user approved, it applies the plan with no new
  question. For a stopped task or an old folder, it asks first.
- **Recursive.** The command may go down through a folder, because it removes only what its manifest names
  and what has a copy. It never calls a recursive removal.
- **`rebuilt_files`.** The project names the ignored files that a rebuild makes again. The core knows only
  `.codegraph/`.
- **No way by hand.** When the command is missing or refuses, the lead tells the user.

The [generator design](../20-config-generator.md#102-agent-team-task-cleanup) has the steps, the refusals and
the proof, and says what the proof does not cover.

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
- **The steps by hand.** One cleanup needed 366 paths, and the steps have the gaps of the next two points.
- **`git worktree remove` for a worktree with files.** It removes ignored files, files behind an index bit
  and an open merge with no word.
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

- [Team workflow](../30-team-workflow.md#62-cleanup): when the lead cleans up.
- [Plan of this change](../80-development/plans/2026-12-24-task-cleanup-plan.md), with the probes.
```

### 9.2 `docs/20-config-generator.md`

- Section 7.2, in the example: `rebuilt_files: ["bin/"]   # optional: ignored files that a rebuild makes
  again`. After the paragraph on pins, the text of `rebuilt_files` in section 1, up to "is an error", with a
  link to section 10.2.
- Section 7.3 (462): `and run no cleanup step there in a probe` becomes `and remove nothing of the task in a
  probe`.
- Section 10, a row below `task check`, with the same text in the README: `| agent-team task cleanup [--apply]
  [--keep-branch] <task folder> | Prints what the cleanup of a finished task removes, and why. With --apply,
  copies each file of the task folder to the archive, then removes the folder, its worktrees and its branch.
  Refuses when something has no copy (section 10.2) |`.
- Section 10.2, new, `agent-team task cleanup`: the text of sections 1 to 4 of this plan, without the lines
  "Tried on", the columns "Test" and "Mutant" and the names of probes. It links to ADR 0052 for the reasons
  and to this plan for the probes.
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
| `TestCoreDenyRules`, `TestProjectLayerDenyRules` | Each member but `lead` has the deny rule. `lead` has the allow rule |
| `contractRules` | The new sentence of `no-worktree-change.md`, for both reviewers |
| `agent-team explain --member <member>`, before and after | For each member of the team of this project (four of core, and `process-steward`): the removed and the new lines, in the report |

## 10. Design choices

| Choice | Why | The other way, and what fails |
|---|---|---|
| The walk removes the files of a worktree | It removes only what was checked, and a stop leaves a state that a second run knows | `git worktree remove`: the eight losses of section 4, and a file that comes after the check is lost |
| `update-ref -d` with the old commit | git compares and removes in one step, with no worktree and no local default branch | `git branch -d`: Q1 and P7 |
| No `git switch --detach` | Nothing needs it when the worktree goes first | It rewrites files right before the removal, and runs the hooks of the repository |
| Task folder with `task-brief.md` or a brief | 18 of 49 archives have a brief and no `task-brief.md` | Only `task-brief.md`: each old flat folder is refused |
| `cleanup.txt` before the first removal, appended | After a stop, nothing else names the worktrees, the repositories and the kept branch | At the end: the second run writes a record that lacks what the first one removed |
| `cleanup.part`, then a link | A stop leaves no half copy under a real name | `O_EXCL` on the real name: the next run refuses. `Rename`: it writes over a file |
| A new index from HEAD | git then reads each file | A look at `ls-files -v`: a new kind of bit is missed |
| git reads the patterns | Users know the syntax, and one program decides | A matcher of our own: it differs from `.gitignore` in some case |
| `rebuilt_files` of the home project for each worktree | One list, in the file that the command reads already | The list of each repository: section 4 of the team workflow says that its `.agent-team/` is not used |
| No new schema version | The old binary gives an error for the key in both cases | Version 3: each other file of the project then needs the new binary too |
| `origin`, or the only remote | It is the rule of most repositories, and a wrong remote would call lost work landed | A flag for the remote: a caller could name one that has the commits by accident |
| `flock` on the task folder | It needs no file, and the system frees it | A lock file: it stays after a crash |
| All refusals at once | The user repairs all of them in one go | The first one only: one run for each |
| Exit 1 for a missing folder with no record | A typing mistake in the ID must not look like a finished cleanup | Exit 0: the lead reports a cleanup that did not happen |
| The deny rule is in `claude`, and `lead` removes it | A new persona has it with no more work | A rule in each persona: a forgotten one can run the command |
| `Edit(archive/**)` for the other members; two more `Read` rules for the adversarial reviewer | The archive has all files now, also reviews and logs, which the live rules protect | Only `findings.md`: an old review can be changed or read |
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

Not done: the two probes of the owner, a run on macOS, the fuzz time, and a power loss.

## Questions for the owner

1. Point 2 of `B-197` says "detach the worktree, delete the branch with `git branch -d`, and remove the
   worktree with no force". The probes show that these commands can lose work with no word (section 4). This
   plan removes the files with its own walk, then the registration with `git worktree remove`, then the branch
   with `git update-ref -d` and the checked commit. May the plan change these words? Recommended: yes. With
   no, R20, R21, R23 and R26 still stop the known cases, and a file that comes in the last moment is lost.
