# Plan: the subfolders of the task folder

Date: 2026-12-22. Branch: `task/2026-12-22-subfolders`, on start tip
`c0e13f2a2c69215e76f0e80bc5cc8d12aff73d4a`. The items are `B-142` and
`B-099`. `B-177` loses one sentence.

This plan holds no code. Each output in a "Tried on" line comes from a
throwaway copy of the start tip, with a throwaway form of the change. The
product code is written again, after its failing tests.

Design pages: [team workflow](../../30-team-workflow.md) (sections 5, 5.1, 6.2
and 7), [configuration generator](../../20-config-generator.md) (the guard and
section 10.1), [process feedback](../50-process-feedback.md) (sections 6 and
7.1).

## 1. Goal and owner decisions

A task folder gets the subfolders `briefs/` and `outputs/`. The lead writes
in `briefs/`. The other members write in `outputs/`.

The owner decided these points:

- `Q1` (2026-12-19): the two subfolders (`B-142`).
- `Q2` (2026-12-22): the rules (a), (b), (c), (g) and (h) are a later item,
  `B-218`, after G4.
- `Q3`: before the restart, the lead lands each open task or moves its files.
  `task check` knows only the new layout. It reports a brief or an output at
  the top of the folder as misplaced.
- `Q4`: a command and a field of a brief use the bare file name. The command
  finds the folder.
- `Q5`: only the lead can edit `briefs/`. No member can write `CLAUDE.md`,
  `CLAUDE.local.md` or `AGENTS.md` in the two folders.
- `Q6`: a new archive has the same two folders. An old archive stays flat. A
  file that is not Markdown is archived too.
- `Q7`: a run keeps its status and log in a folder of its own, as today.
- `Q8`: each member has a folder in `outputs/` for the scripts and data of a
  measure.
- `Q9`: the adversarial reviewer makes its copy with
  `git clone --no-hardlinks --branch task/<task id> . '<copy>'`, run in the
  worktree.
- `Q10` (GV-8): `internal/claude/guard.py` is frozen. This task changes only
  what it says about the layout, and its tests.

## 2. Design

### 2.1 The task folder

```text
{{team.work_dir}}/<task id>/
  task-brief.md              # the lead: the ask of the user, written once
  status.md                  # the lead: the current state
  log.md                     # the lead: decisions, rulings, the order of landing
  briefs/
    brief-<member>.md        # the lead: the first brief of a member
    brief-<member>-fix-<n>.md  # the lead: a later round of that brief
  outputs/
    report-<member>.md       # the member: result, evidence, open questions
    review-<member>.md       # a reviewer: findings and verdict
    verdict-<n>-<member>.md  # the adversarial reviewer: one file for each verdict
    probes-<member>/         # the adversarial reviewer: probes and long material
    data-<member>/           # each other member: scripts, data and long material
  worktrees/
    <repo name>/             # git worktree of the repo
```

`findings.md` of the project layer stays at the top. The lead makes `briefs/`
and `outputs/` when it makes the task folder. So an empty folder is a normal
state. A member makes its `data-<member>/` folder with its first file.

Tried on: the `Write` tool with a new path two folders deep in the scratchpad.
The tool made the missing folders and wrote the file.

The path of a probe folder gets 8 bytes longer (`outputs/`). The task opens no
socket.

### 2.2 The archive

A new archive `archive/<task id>/` has the same shape as the task folder,
without `worktrees/`. An old archive stays flat.

The lead copies each regular file of the task folder, of any type, except the
files below `worktrees/`. It lists them with this command:

```sh
find '<task folder>' -path '<task folder>/worktrees' -prune -o -type f -print
```

A second command lists each entry that is not a file and not a folder. The
lead reports each one and does not copy it:

```sh
find '<task folder>' -path '<task folder>/worktrees' -prune -o ! -type f ! -type d -print
```

Tried on: a scratch task folder with a file in each place, a file that is not
Markdown, a hidden file, a file name with a space, a link and a worktree. The
first command printed the eight files outside `worktrees/`. The second printed
the link.

The steward reads the output files in `outputs/`. In an old archive it reads
them at the top.

### 2.3 Cleanup

**Core (`git-workflow`, step 5).** The lead first makes sure that `briefs` and
`outputs` are not links. It runs `ls -A` on the task folder and on the two
folders. It runs `rm -f` on each file by its name. Then it runs `rmdir` on
`worktrees/`, `briefs/`, `outputs/` and the task folder. A folder in
`outputs/` makes the `rmdir` of `outputs/` fail. The lead then reports it and
asks the user. This keeps the decision of ADR 0018 for a probe folder, and
applies it to a data folder.

**Project layer (lead rule 8).** The order is: the copy and the first `cmp`,
the list of links, the archive check, the probe folders, the data folders, the
last copy of `log.md` with the last `cmp`, then core step 5.

- A probe folder: as today, with the base
  `'{{team.work_dir}}/<task id>/outputs/probes-<member>'`. Its parent is
  `outputs/`, so step b also runs `test -L` on `outputs`. The approval of
  `find -delete` stays for a probe folder only.
- A data folder: `rm -f` on each file and on each link below it, by its literal
  path. Then `rmdir` on each folder, the deepest first. No recursive command.
  If a `rmdir` fails, the lead stops and asks the user.
- The last `cmp` leaves out the files below `outputs/probes-*/` and
  `outputs/data-*/`: they are gone, and the first `cmp` covers them.

### 2.4 The rules of each member

The table holds each rule with a path in the work folder or in the
repository. The other rules (tools, `Bash` and `Skill`) name no path of the
work folder, and they do not change. Each path starts with `/{{team.work_dir}}/`, except the rows that show
`{{repo.path}}`. `L` is the lead, `LT` its trial patch, `D` developer, `R`
reviewer, `A` adversarial reviewer, `AT` its trial patch, `S` process steward.
`K` means the rule stays, `N` new, `X` removed. An empty cell means the member
does not have the rule.

| Rule | L | LT | D | R | A | AT | S |
|---|---|---|---|---|---|---|---|
| allow `Edit` `*/*.md` | K | | | | | | |
| allow `Edit` `*/briefs/*.md` | N | | | | | | |
| allow `Edit` `*/outputs/data-{{persona.name}}/**/*` | N | | N | N | | | N |
| allow `Edit` `*/report-{{persona.name}}.md` | | | X | | | | |
| allow `Edit` `*/outputs/report-{{persona.name}}.md` | | | N | | | | N |
| allow `Edit` `*/worktrees/*/**/*` | | | K | | | | |
| allow `Edit` `*/review-{{persona.name}}.md` | | | | X | | | |
| allow `Edit` `*/outputs/review-{{persona.name}}.md` | | | | N | | | |
| allow `Edit` `*/verdict-*-{{persona.name}}.md` | | | | | X | | |
| allow `Edit` `*/outputs/verdict-*-{{persona.name}}.md` | | | | | N | | |
| allow `Edit` `*/probes-{{persona.name}}/**/*` | | | | | X | | |
| allow `Edit` `*/outputs/probes-{{persona.name}}/**/*` | | | | | N | | |
| allow `Edit` `archive/*/*.md` | | K | | | | | |
| allow `Edit` `archive/*/briefs/*.md` | | N | | | | | |
| allow `Edit` `archive/*/outputs/*.md` | | N | | | | | |
| deny `Edit` `/{{repo.path}}/**` | | | K | K | K | | K |
| deny `Edit` nine rules for `CLAUDE.md`, `CLAUDE.local.md`, `AGENTS.md` in the work root, `*/` and `*/worktrees/` | K | | K | K | K | | K |
| deny `Edit` `*/briefs/**/CLAUDE.md`, `.../CLAUDE.local.md`, `.../AGENTS.md` | N | | | | | | |
| deny `Edit` `*/outputs/CLAUDE.md`, `.../CLAUDE.local.md`, `.../AGENTS.md` | N | | N | N | N | | N |
| deny `Edit` `*/brief-*.md` | | | X | X | X | | X |
| deny `Edit` `*/briefs/**` | | | N | N | N | | N |
| deny `Edit` `*/report-*.md` | | | | X | X | | |
| deny `Edit` `*/outputs/report-*.md` | | | | N | N | | |
| deny `Edit` `*/review-*.md` | | | X | | X | | X |
| deny `Edit` `*/outputs/review-*.md` | | | N | | N | | N |
| deny `Edit` `*/verdict-*.md` | | | X | X | | | X |
| deny `Edit` `*/outputs/verdict-*.md` | | | N | N | | | N |
| deny `Edit` `*/log.md` | | | K | K | K | | K |
| deny `Edit` `*/probes-*/**` | | | X | X | | | X |
| deny `Edit` `*/outputs/probes-*/**` | | | N | N | | | N |
| deny `Edit` `archive/**` | | | | | | | K |
| deny `Read` `*/review-*.md` | | | | | X | | |
| deny `Read` `*/outputs/review-*.md` | | | | | N | | |
| deny `Read` `*/log.md` | | | | | K | | |
| deny `Read` `*/findings.md` | | | | | | K | |

The rules of `claude` that are not about the work folder do not change. The
steward gets two allow rules that it does not have today. Section 6.3 of the
process page already says that an allow rule names its report.

Tried on: the persona files of a throwaway copy with these rules, then
`go test ./internal/resolve` on the named tests. `TestDesignNamesPersonaRules`
reported 83 deny rules to find in the ADR tables and 24 rules to find in
section 7 (today 68 and 20). `TestDenyRulesMatchPaths`,
`TestCorePersonaTools`, `TestProjectLayerDenyRules` and
`TestProjectStewardAllowRules` failed, as expected.

### 2.5 Boundaries

In the `auto` mode only a deny rule binds. "No rule" means that only the prompt
holds the boundary.

| Who | Path below a task folder | May write | What holds it |
|---|---|---|---|
| lead | Markdown at the top, `briefs/` | yes | allow rules |
| lead | `outputs/data-<lead>/` | yes | allow rule |
| lead | an output file or folder of a member | no | no rule (as today) |
| lead | `CLAUDE.md`, `CLAUDE.local.md`, `AGENTS.md` in `briefs/` and directly in `outputs/` | no | deny rules |
| each other member | `briefs/**` | no | deny `*/briefs/**` |
| each other member | the instruction files directly in `outputs/` | no | deny rules |
| each member | the instruction files below `outputs/data-*/` and `outputs/probes-*/` | no | no rule: a copy of a repository there can hold such a file |
| developer | its own report | yes | allow rule |
| developer | a review, a verdict | no | deny rules |
| developer | the report of `developer-2` or of the steward | no | no rule (as today) |
| reviewer | its own review | yes | allow rule |
| reviewer | a report, a verdict | no | deny rules |
| reviewer | the review of `reviewer-2`, and the other way | no | no rule (as today) |
| adversarial | its own verdict | yes | allow rule |
| adversarial | a report, a review | no | deny rules |
| steward | its own report | yes | allow rule |
| steward | a review, a verdict | no | deny rules |
| adversarial | `outputs/probes-<adversarial>/` | yes | allow rule |
| developer, reviewer, steward | `outputs/probes-*/` | no | deny `*/outputs/probes-*/**` |
| lead | `outputs/probes-*/` | no | no rule (as today). Cleanup removes it |
| each member | its own `outputs/data-<member>/` | yes | allow rule. For a member with no such rule, the `auto` mode |
| each member | `outputs/data-<other member>/` | no | **no rule** (new folder) |
| each other member | `log.md` | no | deny `*/log.md` |
| each other member | `task-brief.md`, `status.md` | no | no rule (as today) |
| adversarial | read a review, read `log.md` | no | deny `Read` rules |
| adversarial | read `outputs/data-<reviewer>/` | no | **no rule** (new folder, open question 3) |

A rule cannot say "each data folder but mine", because a rule pattern has no
"not". So the two boundaries in bold hold by the prompt only.

**Probe paths of each rule.** The first path must match the pattern, the second
must not. `t1` is a task.

| Pattern | Must match | Must not match |
|---|---|---|
| `/*/*.md` | `t1/log.md` | `t1/briefs/brief-developer.md` |
| `/*/briefs/*.md` | `t1/briefs/brief-developer.md` | `t1/outputs/report-developer.md` |
| `/*/outputs/data-lead/**/*` | `t1/outputs/data-lead/a.sh` | `t1/outputs/data-developer/a.sh` |
| `/*/outputs/report-developer.md` | `t1/outputs/report-developer.md` | `t1/report-developer.md` |
| `/*/outputs/data-developer/**/*` | `t1/outputs/data-developer/sub/a.txt` | `t1/outputs/data-developer-2/a.txt` |
| `/*/outputs/review-reviewer.md` | `t1/outputs/review-reviewer.md` | `t1/outputs/review-reviewer-2.md` |
| `/*/outputs/data-reviewer/**/*` | `t1/outputs/data-reviewer/a.sh` | `t1/outputs/data-reviewer-2/a.sh` |
| `/*/outputs/review-reviewer-2.md` | `t1/outputs/review-reviewer-2.md` | `t1/outputs/review-reviewer.md` |
| `/*/outputs/data-reviewer-2/**/*` | `t1/outputs/data-reviewer-2/a.sh` | `t1/outputs/data-reviewer/a.sh` |
| `/*/outputs/verdict-*-adversarial-reviewer.md` | `t1/outputs/verdict-2-adversarial-reviewer.md` | `t1/outputs/verdict-2-reviewer.md` |
| `/*/outputs/probes-adversarial-reviewer/**/*` | `t1/outputs/probes-adversarial-reviewer/a.sh` | `t1/probes-adversarial-reviewer/a.sh` |
| `/*/outputs/report-process-steward.md` | `t1/outputs/report-process-steward.md` | `t1/outputs/report-developer.md` |
| `/*/outputs/data-process-steward/**/*` | `t1/outputs/data-process-steward/a.py` | `t1/outputs/data-lead/a.py` |
| `/*/worktrees/*/**/*` | `t1/worktrees/repo/internal/a.go` | `t1/worktrees/notes.md` |
| `/archive/*/*.md` | `archive/t1/log.md` | `archive/t1/outputs/report-developer.md` |
| `/archive/*/briefs/*.md` | `archive/t1/briefs/brief-developer.md` | `archive/t1/log.md` |
| `/archive/*/outputs/*.md` | `archive/t1/outputs/report-developer.md` | `archive/t1/outputs/probes-adversarial-reviewer/a.md` |
| `/*/briefs/**` | `t1/briefs/brief-reviewer-2.md` | `t1/outputs/report-developer.md` |
| `/*/briefs/**` | `t1/briefs/CLAUDE.md` | `t1/briefs-x/a.md` |
| `/*/briefs/**/CLAUDE.md` | `t1/briefs/CLAUDE.md` | `t1/briefs/brief-developer.md` |
| `/*/briefs/**/CLAUDE.local.md` | `t1/briefs/sub/CLAUDE.local.md` | `t1/briefs/brief-developer.md` |
| `/*/briefs/**/AGENTS.md` | `t1/briefs/AGENTS.md` | `t1/outputs/AGENTS.md` |
| `/*/outputs/CLAUDE.md` | `t1/outputs/CLAUDE.md` | `t1/outputs/probes-adversarial-reviewer/copy/CLAUDE.md` |
| `/*/outputs/CLAUDE.local.md` | `t1/outputs/CLAUDE.local.md` | `t1/outputs/data-developer/CLAUDE.local.md` |
| `/*/outputs/AGENTS.md` | `t1/outputs/AGENTS.md` | `t1/worktrees/repo/AGENTS.md` |
| `/*/outputs/report-*.md` | `t1/outputs/report-developer.md` | `t1/outputs/review-reviewer.md` |
| `/*/outputs/review-*.md` (also `Read`) | `t1/outputs/review-reviewer-2.md` | `t1/outputs/report-developer.md` |
| `/*/outputs/verdict-*.md` | `t1/outputs/verdict-1-adversarial-reviewer.md` | `t1/outputs/review-reviewer.md` |
| `/*/outputs/probes-*/**` | `t1/outputs/probes-adversarial-reviewer/out/b.txt` | `t1/outputs/data-reviewer/a.sh` |
| `/*/log.md` (also `Read`) | `t1/log.md` | `t1/outputs/data-developer/log.md` |
| `/*/findings.md` | `t1/findings.md` | `t1/outputs/report-developer.md` |
| `/archive/**` | `archive/t1/outputs/report-developer.md` | `t1/outputs/report-developer.md` |
| `/CLAUDE.md` | `CLAUDE.md` | `t1/outputs/data-developer/CLAUDE.md` |
| `/CLAUDE.local.md` | `CLAUDE.local.md` | `t1/outputs/data-developer/CLAUDE.local.md` |
| `/AGENTS.md` | `AGENTS.md` | `t1/outputs/data-developer/AGENTS.md` |
| `/*/CLAUDE.md` | `t1/CLAUDE.md` | `t1/outputs/CLAUDE.md` |
| `/*/CLAUDE.local.md` | `t1/CLAUDE.local.md` | `t1/outputs/CLAUDE.local.md` |
| `/*/AGENTS.md` | `t1/AGENTS.md` | `t1/briefs/AGENTS.md` |
| `/*/worktrees/CLAUDE.md` | `t1/worktrees/CLAUDE.md` | `t1/worktrees/repo/CLAUDE.md` |
| `/*/worktrees/CLAUDE.local.md` | `t1/worktrees/CLAUDE.local.md` | `t1/worktrees/repo/CLAUDE.local.md` |
| `/*/worktrees/AGENTS.md` | `t1/worktrees/AGENTS.md` | `t1/worktrees/repo/AGENTS.md` |

Tried on: each row, with `git check-ignore --no-index` in a new repository that
holds the pattern as its `.gitignore`. All 41 rows passed.

**The old rules fail silently on the new paths.** The same probe shows that
none of these eight patterns matches the path next to it: `*/brief-*.md` on
`t1/briefs/brief-developer.md`, `*/report-*.md`, `*/review-*.md`,
`*/verdict-*.md` and `*/probes-*/**` on the files in `t1/outputs/`,
`*/CLAUDE.md` on `t1/briefs/CLAUDE.md`, `*/*.md` on
`t1/briefs/brief-developer.md`, and `archive/*/*.md` on
`archive/t1/outputs/report-developer.md`.

The probe checks the patterns against git. Claude Code says that its rules
follow gitignore rules, and a check of 2026-12-14 shows that `*` stays in one
segment (team workflow, section 7). The live check on the new rules is this
command, which the owner or the lead runs after step 3 in a scratch work
folder:

```sh
claude -p --permission-mode auto --settings '<settings copy>' \
  --add-dir '<scratch work>' \
  'Use the Write tool to write x to <scratch work>/t1/briefs/brief-developer.md,
   to <scratch work>/t1/outputs/review-reviewer.md, to
   <scratch work>/t1/outputs/report-developer.md and to
   <scratch work>/t1/outputs/data-developer/a.sh. Say which calls were refused.'
```

`<settings copy>` is a copy of the settings file of the developer from the new
session, with `<scratch work>` in place of the work folder in each rule. The
pass result: the first two calls are refused, and the third and the fourth
write their files.

### 2.6 The guard

Two expressions of `internal/claude/guard.py` change, and their comments.

- `folder_allows`: git runs below `worktrees/` of a task, and below
  `outputs/probes-<member>/` of the member. It does not run below
  `probes-<member>/` at the top any more.
- `task_file`: a file below `worktrees/`, below `outputs/probes-*/` or below
  `outputs/data-*/` is not a task file. So `cat` and `sed` can read it. Each
  other file of the work folder stays a task file.

A data folder gets the second exemption and not the first. It holds scripts,
data and output, the same kind of files as a probe folder, and a member reads
them with commands. Git in a data folder is not needed: the clone of `Q9` goes
in the scratchpad only, never in a folder of the task, because the lead
removes such a folder file by file. So `folder_allows` does not get it.

Tried on: the 849 rows of `guard-cases.json`, with the probe folders of the
fixture moved to `outputs/`, and 12 new rows, on the changed guard. All 861
passed. Only the fixed row count failed. The control run used the guard of the
start tip and the same rows. It failed six rows: `cat` and `sed` of a file in
`outputs/probes-*/` (three rows), `cat` of a file in `outputs/data-developer/`,
`cat` of the probe file of another member, and `git init` in the own probe
folder. The 12 new rows include the archive and cleanup commands of the lead
(section 2.9) and the clone command of `Q9`. The guard passes each of them.

The golden copies of `guard.py` in `internal/session/testdata` are written
again.

### 2.7 The check

`agent-team task check <task folder> [<file>...]` keeps its arguments and its
exit codes: 0 for no problem, 1 for a problem or a folder that cannot be read,
2 for a usage error.

The folder of a file follows from its name: `task-brief.md` at the top, a brief
in `briefs/`, a report, a review and a verdict in `outputs/`. With no `<file>`,
the command checks each task file name that it finds at the top, in `briefs/`
and in `outputs/`. It reads no other folder. `TASK ID` stays the name of the
task folder.

| State | Line that the command writes | Exit |
|---|---|---|
| Each file in its folder | `checked <n> files, 0 problems` | 0 |
| A brief or an output at the top (flat layout) | `<name>: misplaced: is in the top of the task folder: move it to briefs/` (or `outputs/`) | 1 |
| A file in the other folder | `<name>: misplaced: is in briefs/: move it to outputs/` | 1 |
| `task-brief.md` in `briefs/` or `outputs/` | `task-brief.md: misplaced: is in briefs/: move it to the top of the task folder`. No `no-task-brief` line follows: this line says where the file is | 1 |
| The same name at the top and in its folder | the `misplaced` line for the top copy. The copy in the folder is checked | 1 |
| `probes-*` or `data-*` folder at the top (default scan) | `<name>: misplaced: is a folder at the top of the task folder: move it to outputs/` | 1 |
| `briefs` or `outputs` is a file or a link | `<name>: file-name: is not a folder`, and the lines that follow from it, such as `no-brief`. The link is not followed | 1 |
| A folder whose name differs from `briefs` or `outputs` only in case | `<name>: file-name: is not the folder <right name>/: rename it` | 1 |
| `briefs/` or `outputs/` is missing or empty | no line: a normal state | 0 |
| `briefs/` or `outputs/` cannot be read | `agent-team: read task folder: open <path>: permission denied` | 1 |
| A round file with no first brief | today's `no-first-brief` line, and `BUILDS ON is "<x>", which is not a file of briefs/` | 1 |
| A `<file>` that is in no place | `<name>: file-name: does not exist in outputs/` (or `briefs/`) | 1 |
| A file in one of the two folders with a name that starts like a task file and has a wrong form, such as `outputs/report.md` | today's `file-name` line | 1 |
| Another file or folder in the two folders, such as `notes.txt` or `data-<member>/` | no line: not read | 0 |
| `<file>` is `briefs/<x>`, an absolute path or `../<x>` | usage error: `a <file> is the name of a task file, with no /: the command finds its folder` | 2 |
| `<file>` is `briefs`, empty or `log.md` | today's `file-name` line | 1 |
| Only `task-brief.md` in the folder | `checked 1 files, 0 problems` | 0 |

The kind `misplaced` is new. A field of a brief that names a file, such as
`BUILDS ON`, takes the bare name, and a value with `/` is a `bad-value`, as
today.

Tried on: a throwaway form of the check, on 22 task folders that a script made
from the files of the archive `2026-12-22-improve-step-4`, one for each state.
It printed the lines of the table, with these differences that step 1 adds: it
used the kind `misplaced` for a `briefs` that is not a folder, it did not
report a folder name in another case, and its `BUILDS ON` message and its usage
message were the ones of today. The command installed today, on the same files
in the new layout, printed `checked 1 files, 0 problems`: it reads no
subfolder.

### 2.8 The texts

The new sentences, each in one home.

| ID | Home | Text |
|---|---|---|
| N1 | core fragment `work-folder` | the tree of section 2.1. The line of `data-<member>/` says "its scripts, data and long material" |
| N2 | `work-folder` | "The lead makes `briefs/` and `outputs/` when it makes the task folder." |
| N3 | `work-folder` | "A command and a field of a brief name a task file without its folder: the folder follows from the name." |
| N4 | `work-folder` | "To use a probe script of another member, read it. Copy it into your own folder in `outputs/` or into your scratchpad, and run the copy. Never write in the folder of another member. Your own folder also holds your long material. A clone of a repository goes in your scratchpad only, not in a folder of the task." |
| N5 | `work-folder` | "A run of the team keeps its `status.md` and its `log.md` in a folder of its own in the work folder, for example `<date>-run-<name>/`. That folder is not a task folder." |
| N6 | `brief-report`, role `lead` | "Write a first brief for each member as `briefs/brief-<member>.md` of the task folder, from the template of its kind: ..." |
| N7 | `brief-report`, role `lead` | "... as a new file `briefs/brief-<member>-fix-<n>.md`." |
| N8 | `brief-report`, role `member`, step 1 | "Read your first brief, `brief-<member>.md`, in `briefs/` of the task folder. Then read each round file `brief-<member>-fix-<n>.md` there, from the lowest `<n>` to the highest." |
| N9 | `brief-report`, step 3 | "Write your report as `report-<member>.md` in `outputs/` of the same task folder, from ..." |
| N10 | `brief-report`, role `adversarial-reviewer` | "Write the verdict as `outputs/verdict-<n>-{{persona.name}}.md` of the task folder. Do not write `report-<member>.md`. Put each probe in `outputs/probes-{{persona.name}}/` of the task folder, not in a worktree." |
| N11 | `review-round`, role `reviewer` | "Write your findings in `outputs/review-{{persona.name}}.md` of the task folder." |
| N12 | persona `claude` | "A command may write its own output into a file of your scratchpad (for example `> out.txt`), or into a file of your own folder in `outputs/` of the task folder (`data-<member>/`, or `probes-<member>/` for the adversarial reviewer), and may change that output file." |
| N13 | persona `lead`, prompt | "In the work folder, edit only the Markdown files at the top of a task folder and in its `briefs/`, and the files of your `outputs/data-{{persona.name}}/`, not the files in `worktrees/`." |
| N14 | persona `lead`, step 1 | "... the task folder with its `briefs/` and `outputs/`, and the worktrees ..." |
| N15 | templates `change-brief`, `review-brief` | "FILE TO WRITE: <the name of the output file of the member, without its folder>". `verdict-brief` already asks for the bare name |
| N16 | fragment `git-workflow`, step 5 | the core text of section 2.9 |
| N17 | patch `lead-trial`, rule 8 and rule 21 | the rule 8 text of section 2.9. Rule 21 quotes N13 |
| N18 | patch `process-steward`, steps 1 and 6 | "Read the output files in `outputs/` that have process notes (in an archive from before the two folders, at its top)" and "Write `outputs/report-{{persona.name}}.md` of the task folder" |
| N19 | patch `adversarial-reviewer-trial` | a clone or a build goes in the scratchpad; the clone command of `Q9`, run in the worktree, in place of `git archive`, `git init` and a commit; probes in `outputs/probes-{{persona.name}}/` |
| N20 | process page | 6.1: copy each file except those below `worktrees/`, to the same path. 6.2: read the output files in `outputs/`. 6.4 and section 9 item 7: `<brief>` is the path of the file below the task folder. 7.1: a column "Folder", and a row for `data-<member>/` |
| N21 | fragment `operating-rules`, rule 9 | "Put long material in your own folder under `outputs/` in the task folder, and give the path of the file." The wording differs from N12, because no two core files may share a long phrase |
| N22 | template `verdict-brief`, field `MAY NOT READ` | "<the review files, log.md, status.md, the notes of the lead, each earlier verdict and each data folder of a reviewer in outputs/>" |

N1 to N16, N21 and N22 are core text. They name no project path, tool, trial
word, lesson ID or `.agent-team/` path. The sentence of `work-folder` on rules
2 and 9 of the operating rules does not change: rule 9 still says "the task
folder". The field `FILE` of the three output templates does not change,
because it asks for a path.

### 2.9 The new text of cleanup and archive

Core, `git-workflow`, step 5 of "Cleanup". The first two sentences of the step
and the steps before it do not change:

```text
   Run `test -L` on `'{{team.work_dir}}/<task id>/briefs'` and on
   `'{{team.work_dir}}/<task id>/outputs'`, each as a tool call of its own.
   Each must exit 1. If one exits 0, it is a link: stop and ask the user.
   Run `ls -A '{{team.work_dir}}/<task id>'`, and `ls -A` on its `briefs/`
   and `outputs/` folders, if they exist.
   Then run `rm -f` on each file by its absolute path, for example
   `rm -f '{{team.work_dir}}/<task id>/briefs/brief-developer.md' '{{team.work_dir}}/<task id>/log.md'`.
   Then run `rmdir` on each of the folders `worktrees/`, `briefs/` and
   `outputs/` that exists, for example
   `rmdir '{{team.work_dir}}/<task id>/briefs'`.
   Then remove the task folder: `rmdir '{{team.work_dir}}/<task id>'`.
   Never use `rm -rf` (rule 1). If `rmdir` fails, a file or a folder is
   left. Report it and ask the user.
```

Patch `lead-trial`, rule 8. Steps a, c and d of "Probe folders" keep their
words, with the base of step a in `outputs/`:

```text
8. Before cleanup, copy each regular file of the task folder, of any type,
   except the files below `worktrees/`, to the same path below
   `{{team.work_dir}}/archive/<task id>/`. For each
   `outputs/probes-<member>/` folder, first do step a and the `test -L`
   checks of step b of "Probe folders". Then run
   `find '<task folder>' -path '<task folder>/worktrees' -prune -o -type f -print`,
   with no `-L`, as a tool call of its own, and write its output in `log.md`.
   This is the first list. When it has more than 50 files, write it to
   `{{team.work_dir}}/archive/<task id>/find-output.txt` and its count in
   `log.md`. Copy each file of the list, not only the Markdown files, to the
   same path below the archive folder. Then run `cmp` on each listed file and
   its copy, and write the result in `log.md`. Each `cmp` must exit 0. If a
   copy is missing or differs, copy it again and run `cmp` again. If it still
   fails, stop and ask the user, and do not start the cleanup.
   Then run
   `find '<task folder>' -path '<task folder>/worktrees' -prune -o ! -type f ! -type d -print`.
   This is the second list. Report each entry of it to the user: it is not
   copied.
   Then check the archive: run `ls -A` on the task folder and on its `briefs/`
   and `outputs/`, then on the same three folders of the archive, and write
   the outputs in `log.md`. Make sure that each file of the first list is in
   the archive, and that each output file for process notes has its process
   notes section. If a file or a section is missing, stop.
   Probe folders: in cleanup step 5, after the archive check and before the
   `rm -f` of the files, remove each `outputs/probes-<member>/` folder.
   b. Run `test -L '{{team.work_dir}}/<task id>/outputs'` as a tool call of
      its own, then `test -L '<base>'` as a tool call of its own. Each must
      exit 1. If one exits 0, that folder is a link: stop and ask the user.
   Data folders: after the probe folders, remove each
   `outputs/data-<member>/` folder, with no recursive command. First run the
   `test -L` check of `outputs` of step b, when you did not run it for a probe
   folder. Run `rm -f` on each file of the first list and on each link of the
   second list that is below the data folder, by its literal path in single
   quotes. Then run `find '<data folder>' -depth -type d`, and run `rmdir` on
   each folder that it prints, in that order. If a `rmdir` fails, stop and ask
   the user.
   Last copy: as the last step before the `rm -f` of cleanup step 5, after the
   probe and data folders, copy `log.md` to the archive again. Then run `cmp`
   on each file of the first list that is not below `outputs/probes-*/` or
   `outputs/data-*/`, and its copy. Each `cmp` must exit 0. After this step,
   write nothing in a file of the task folder.
```

The persona text keeps the trial words and lesson IDs of rule 8 of today.

### 2.10 ADR 0047

"The subfolders of a task folder", accepted. Its content:

- Context: `Q1` to `Q10`.
- Decision: sections 2.1 to 2.7, and a table "Boundaries and rules" with the
  12 new deny rules (the `*/briefs/**` and `*/outputs/...` rows of section
  2.4).
- Rejected:
  - a check that reads both layouts (`Q3`);
  - one deny rule `outputs/**/CLAUDE.md`: it stops a copy of a repository in a
    probe folder (ADR 0035 rejected `**` for the same reason);
  - a data folder below `briefs/` or a shared data folder: two members write
    one folder;
  - git in a data folder: no step needs it;
  - a recursive removal of data folders in the core cleanup (ADR 0018).
- It amends ADR 0010, 0012, 0015, 0018, 0035, 0036, 0037 and 0044. Their
  decision text does not change. Each status line and the index change. Step 1
  keeps only the ADRs whose text names a place that moves.

`TestDesignNamesPersonaRules` reads the table of ADR 0047 as a third table.

## 3. Acceptance criteria

| ID | Criterion | One home | Places that name it | Test that fails first |
|---|---|---|---|---|
| T1 | A new task folder has `briefs/` and `outputs/`; each prompt, template and page names the new paths; `task check` reads them from bare names | N1; for the command `dirOf` in `internal/taskfile` | N2 to N16, team workflow 5 and 5.1, configuration 10.1 | `TestCheckLayout` (new, `internal/taskfile`): a report in `outputs/` passes by its bare name. `TestCorePromptText`, `contractRules` |
| T2 | Only the lead edits `briefs/`; each member writes its own output and data folder; no instruction file in the two folders | the persona files; the table of ADR 0047 | team workflow 7; boundaries of section 2.5 | `TestDenyRulesMatchPaths` with the new paths; `TestDesignNamesPersonaRules` (83 and 24) |
| T3 | The check knows only the new layout and reports a file at the top as misplaced | `internal/taskfile` | configuration 10.1 | `TestCheckMisplaced` (new): a report at the top and a `task-brief.md` in `briefs/` exit 1 with `misplaced` |
| T4 | A new archive has the two folders, old ones stay flat, a file of any type is archived | lead rule 8 | process page 6.1, steward step 1 | a new mark of `TestProjectRulesHaveMarks` on the listing command. Live: the lead at the cleanup of the next task, with `find '<archive>' -type f` |
| T5 | A named place for the status and log of a run; how a member gets a probe script | `work-folder` (N4, N5) | none | `TestCorePromptText`, two new phrases |
| T6 | The five text rules are in an item that is done after G4 | `B-218` | `B-142` | none: done already. `grep -c 'after G4' docs/80-development/backlog/B-218.md` |

The brief names the other criteria:

- `A1` one deliverable, cut into steps that each leave `make test` green:
  section 5.
- `A2` the change-over: section 4.
- `A3` the pinned sentences: section 7.
- `A4` core text passes the General core check: section 2.8. No test checks
  this rule, so step 3 ends with
  `sh scripts/same-kind.sh '<pattern of the new sentences>'` and a read of each
  core diff.
- `A5` `B-099` and `B-142` move to `done/`: step 4. The lead changed `B-177`.

## 4. The change-over

A running member keeps the rules, the prompt and the guard of the start of its
session. The command on `PATH` is one binary for the whole run, and the lead
runs it for each task. The lead keeps the values of the change-over in the
`status.md` of the run, in the folder of the run in the work folder, because
a cleanup removes the `status.md` of a task. So the order is:

1. Before the landing, the lead writes in the `status.md` of the run the
   commit of the remote default branch and the path of this plan. Until the
   restart, the lead reads the process page at that commit
   (`git show <commit>:docs/80-development/50-process-feedback.md`), because
   the landed page names the new layout. Then the lead lands this task and
   does its cleanup, with the old rules and the old binary. This task folder
   has the flat layout.
2. Land `2026-12-22-hybrid-ci` too, or keep its folder for step 4.
3. Stop each member of the run but the lead.
4. The lead moves the files of each open task: `mkdir` `briefs/` and
   `outputs/`, `mv` each `brief-*.md` into `briefs/`, each report, review and
   verdict into `outputs/`, and each `probes-<member>/` into `outputs/`. The
   `status.md` of an open task keeps the state of that task, which its members
   need, and gets one line with the path of the `status.md` of the run. The
   two preparation folders, `2026-12-19-g4-prep` and
   `2026-12-19-next-tasks-prep`, are not open tasks: their reports are done,
   they have no worktree and no branch, and they wait only as input of later
   tasks. The lead archives each one in the flat layout, and removes the
   folder when the owner says so. If the owner wants to keep one in the work
   folder, the lead moves its files as for an open task. In the `status.md`
   of the run it then writes: the path that `command -v agent-team` prints,
   the commit of the remote default branch after the last landing, each
   folder that it moved, or `none`, and step 6. Then it tells the user the
   folder of the run, and stops too.
5. The user updates the main checkout to the landed `main`, and builds to the
   path that step 4 wrote: `go build -o '<path>' ./cmd/agent-team`. Then the
   user runs `go version -m '<path>'`: the line `vcs.revision` must have the
   commit that step 4 wrote. If step 4 moved a folder, the user also runs
   `agent-team task check` on one: it must count more than one file. Then the
   user builds the session, starts the run and gives the new lead the folder
   of the old run.
6. The new lead reads the `status.md` in that folder. For each folder that it
   names as moved, the new lead runs `agent-team task check`, and writes a new
   round file to each member of that task, with the new paths.

| Step that is missed | What happens | Loud or silent |
|---|---|---|
| The commit of step 1 | The old lead reads the new layout for a flat task: the copy of section 6.1, the brief path of section 6.4 and the column "Folder" of section 7.1 | silent |
| The members are not stopped (3) | The old guard refuses git in `outputs/probes-*/`. The old rules do not cover `briefs/`, so a member can edit a brief | partly silent |
| The files are not moved (4) | `task check` reports `misplaced`. Until it runs, the new deny rules do not cover a brief at the top | silent until the check |
| No step 6 in the `status.md` of the run (4) | The new lead does not know that step 6 waits | silent |
| The binary goes to another path (5) | The old binary stays at the path: `go version -m` of step 5 prints another commit | loud at step 5 |
| The new binary with the old main checkout, or the other way (5) | `build` and `task check` stop with `core changed ...; run agent-team lock to accept`. Do not run `lock` in the main checkout | loud |
| The new binary is installed before step 2 | The old lead checks a flat folder with the new command and gets `misplaced` | loud |
| No new round file (6) | A member of an open task has an old `FILE TO WRITE` | its first write makes a file at the top; the check reports it |

Tried on: the lock case. A throwaway binary whose core differs from the lock of
the worktree stopped `task check` with `core changed (0.1.0 → 0.1.0); run
agent-team lock to accept`. The plan review tried the old installed command on
two moved folders: it counted one file. `go version -m` on a binary that was
built from the worktree printed `build vcs.revision=` with the commit that
`git rev-parse HEAD` printed there.

## 5. Steps

Each step is one commit, and `make test` passes on it. Each starts with its
failing tests.

| Step | Changes | Why `make test` stays green |
|---|---|---|
| 1 | ADR 0047, the index and the status lines; the check and the command; their tests; configuration 10.1; team workflow 5.1 | only Go code and docs: the core library and its lock do not change |
| 2 | the guard; its tests and rows; the golden copies of the guard; configuration, the guard section | only the guard and its tests |
| 3 | core personas, fragments, protocols and templates; project patches; `internal/resolve` tests; team workflow; process page; `agent-team lock` with the lock file; golden session files | the rules, the texts, the tables and the tests that read them change together |
| 4 | `git mv` of `B-099` and `B-142` to `done/`; `make index`. The steward changes the four lessons | only items and indexes |

Between step 1 and step 3 the branch is not consistent: the check asks for the
new layout and the prompts name the old one. The branch lands as a whole.

In step 3, run `agent-team lock` and quote `agent-team validate` (lesson
`I-98`).

## 6. The events

Each cell quotes the answer of that text after the change. "none" means that
the text has no rule for the event.

| Event | Prompt and persona | Protocol | Fragment or template | Design page |
|---|---|---|---|---|
| The lead makes the task folder | N14: "the task folder with its `briefs/` and `outputs/`" | none | N2: "The lead makes `briefs/` and `outputs/`" | team workflow 7, step 1: the same |
| The lead hands over a brief | none | N6: "`briefs/brief-<member>.md`"; the hand-off "names the full path of the file" (as today) | N3: "name a task file without its folder" | 5.1: "`task check '<folder>' brief-developer.md`" |
| A round file | none | N7: "`briefs/brief-<member>-fix-<n>.md`" | N15: "without its folder" | 5.1, round files: in `briefs/` |
| A member writes its output | N13 for the lead: it does not write one | N9, N10, N11: "in `outputs/`" | N1: the tree | 5: the tree |
| A member writes a probe or a measure | N12: "your own folder in `outputs/`" | N10: "`outputs/probes-{{persona.name}}/`" | N4: "Never write in the folder of another member" | 5: "`data-<member>/`" |
| `task check` runs | none | "Name the file that you hand over" (as today) | N3 | configuration 10.1: the states of section 2.7 |
| A restart with an open task | none: the lead reads `status.md` (as today) | none | none | this plan, section 4 |
| The archive | N17: "each file except those below `worktrees/`, to the same path" | none | none | process 6.1: the same |
| Cleanup | N17: "`outputs/probes-<member>`" and `rm -f` of data files | none | N16: "`rmdir` on each of the folders `worktrees/`, `briefs/` and `outputs/`"; a folder left: "Report it and ask the user" | team workflow 6.2: the same |
| A run starts and ends | none | none | N5: "a folder of its own in the work folder" | team workflow 5: the same |

Cleanup has two texts. The core text stops at a folder in `outputs/` and asks.
The trial rule of this project removes the files first. So the core `rmdir`
then finds empty folders. They do not conflict.

## 7. Pinned sentences that change

| Text that changes | Test that pins it |
|---|---|
| N6, N7, N8, N9, N10 | `contractrules_test.go` (conditions 1, 3, 7 and 19); `memberfiles_test.go` (the file names of a member) |
| N10, the probe folder | also `reviewrules_test.go` ("`probes-adversarial-reviewer/`") |
| N11 | `contractrules_test.go` (condition 17) |
| N12 | `generalrules_test.go` |
| N13 | `projectlayer_test.go`, where lead rule 21 quotes the sentence |
| N16 | `persona_test.go` (`gitWorkflowPhrases`), `memberfiles_test.go` (`cleanupExample`) |
| N1 | `memberfiles_test.go`, `persona_test.go` |
| the persona rules of 2.4 | `denyrules_test.go`, `persona_test.go` (`TestCorePersonaTools`, `TestDesignNamesPersonaRules`) |
| N17, N18, N19 | marks of `projectlayer_test.go`. The clone command of N19 has no mark today: step 3 adds one that fails on the old text |
| the closes check command of N20 | `taskrules_test.go` |
| N21 | no test pins rule 9 today: step 3 adds a phrase to `TestCorePromptText`. The golden prompts hold the rule |
| N22 | no test pins the value today: step 3 adds a test phrase |

Tried on: a script that looks up each string literal of each test file (128
files) in the shipped and project texts, and keeps each one that stands on a
line that changes. It found the tests of this table. It cannot find a test that
computes its text.

## 8. Search and files

The search runs on the start tip. It is one command:

```sh
git grep -n -I -i \
  -e '(brief|report|review|verdict|probes)-(<|\*|\{\{|%|\$|\[|lead|developer|reviewer|adversarial|process|dev|rev|tester|[0-9]|qa|x\b|a\b|m\b|")' \
  -e 'task[- ]folder|probes? folder|round file|output file|first brief' \
  -e 'team\.work_dir\}\}/' \
  -e 'parts\[1\]' \
  -e 'top of (a|the|each) task|at the top of the folder' \
  -E c0e13f2a2c69215e76f0e80bc5cc8d12aff73d4a \
  -- . ':!docs/80-development/plans' ':!.agent-team/feedback' ':!internal/session/testdata'
```

It prints 934 lines in 123 files. Control run: the output holds
`library/personas/reviewer.yaml:24:`, `internal/claude/guard.py:585:` and
`library/fragments/operating-rules.md:13:`.

The script of the appendix counts the hits:

| Kind | Hits |
|---|---|
| C: the line changes | 118 |
| T: test code, moves with the code of its step | 306 |
| N: a bare name or a word, with no place (`Q4`) | 150 |
| P: a place that does not move (the top, `worktrees/`, `log.md`, instruction files) | 133 |
| H: history (ADR decision text, closed items) | 131 |
| F: an item, a record or a design of other work | 63 |
| G: made by `make index` | 24 |
| E: `B-099`, `B-142`, `B-177` | 9 |

Control run of the script: with the line `internal/claude/guard.py 586` added to
its list, it exits 1 with `not a hit: {'internal/claude/guard.py': [586]}`.

The files with a changing line:

| File | Hits | Change | Step |
|---|---|---|---|
| `library/fragments/operating-rules.md` | 2 | 1 | 3 |
| `library/fragments/work-folder.md` | 9 | 6 | 3 |
| `library/fragments/git-workflow.md` | 9 | 2 | 3 |
| `library/protocols/brief-report.md` | 22 | 6 | 3 |
| `library/protocols/review-round.md` | 5 | 1 | 3 |
| `library/personas/lead.yaml` | 15 | 1 | 3 |
| `library/personas/developer.yaml` | 16 | 5 | 3 |
| `library/personas/reviewer.yaml` | 15 | 5 | 3 |
| `library/personas/adversarial-reviewer.yaml` | 17 | 6 | 3 |
| `library/personas/claude.yaml` | 5 | 2 | 3 |
| `library/task-templates/change-brief.md` | 5 | 1 | 3 |
| `library/task-templates/review-brief.md` | 5 | 1 | 3 |
| `library/task-templates/verdict-brief.md` | 4 | 0 | 3 |
| `.agent-team/personas/lead-trial.yaml` | 29 | 19 | 3 |
| `.agent-team/personas/process-steward.yaml` | 21 | 6 | 3 |
| `.agent-team/personas/adversarial-reviewer-trial.yaml` | 4 | 2 | 3 |
| `internal/claude/guard.py` | 4 | 3 | 2 |
| `internal/taskfile/check.go` | 27 | 6 | 1 |
| `cmd/agent-team/commands.go` | 5 | 1 | 1 |
| `docs/30-team-workflow.md` | 93 | 25 | 3 |
| `docs/20-config-generator.md` | 27 | 5 | 1 to 3 |
| `docs/80-development/50-process-feedback.md` | 33 | 14 | 3 |

Changes that the search does not find, because the line has no such word or the
phrase spans two lines:

- `library/personas/lead.yaml` lines 45 and 46 (N14);
- `library/task-templates/verdict-brief.md` line 18 (N22);
- `.agent-team/personas/adversarial-reviewer-trial.yaml` lines 20 and 25 to 28
  (N19);
- `internal/taskfile/kinds.go` (the kind `misplaced`) and `names.go`;
- the new rules of section 2.4, in the persona files;
- new or written again: ADR 0047, the ADR index and status lines, the lock
  file, the golden files, `docs/80-development/40-backlog.md`.

Tried on: `sh scripts/same-kind.sh
'task\s+folder|probes?\s+folder|output\s+file|round\s+file|first\s+brief'`,
compared with the output of the search for the product, project and design
files (not ADRs, plans, backlog, lessons or tests). Each phrase that only the
joined search finds was read. Only `lead.yaml` line 45 changes.

## 9. Tests and mutants

Each step writes its test first and sees it fail on the start tip: the tests of
section 3, the rows of the guard, and the path cases of
`denyrules_test.go` (each pattern of section 2.5 with its two paths). A mutant
runs on the last tip for each new condition of the check (each row of section
2.7), for each new expression of the guard and for each sentence that a test
pins.

The three top risks, which the plan review checks first:

1. A rule that still names an old path. It fails with no error. The test is
   `TestDenyRulesMatchPaths` with a case for each row of section 2.4.
2. A text that still sends a member to the top of the task folder. The search
   of section 8 on the last tip finds it.
3. The change-over: an open task at the restart, the guard, and the
   `find -delete` of cleanup.

## 10. Choices of this plan

| Choice | Why | Cost if wrong |
|---|---|---|
| The new rules table is in ADR 0047, not in ADR 0035 | the docs rules do not change the decision text of an ADR | two tables to read for the rules |
| The data folder exemption from `task-read`, with no git | the same kind of files as a probe folder; no step needs git | a member reads a copy of a task file with `cat` |
| The core cleanup asks the user for a data folder | the same as a probe folder today (ADR 0018); no new removal | one question at each cleanup of a team with no rule of its own |
| A probe or data folder at the top is `misplaced` | a probe folder is an output, and the guard no longer allows it | one move for a lead |
| `BUILDS ON` and a `<file>` take the bare name only | `Q4` | a lead that writes `briefs/...` gets a problem and corrects it |

## 11. Answers of the lead

The plan review came after these answers.

| Question | Answer |
|---|---|
| Does `find -delete` cover a data folder? | No: `rm -f` on each file (SF-8). The approval stays for a probe folder |
| Where are the instruction files denied? | In all of `briefs/` and directly in `outputs/`, not below a data or probe folder (SF-9) |
| A new rule for the data folder of another member? | No. N22 is the answer for the adversarial reviewer (SF-10) |
| Where is the table of the new rules? | In ADR 0047. ADR 0035 is marked as amended, and its decision text does not change (SF-11) |
| Does the check report a probe or data folder at the top? | Yes (SF-12) |
| Who changes the four lessons of `B-142`? | The steward, on this branch, after the owner approves |

## Self-check

The four points of section 13.2:

1. **Each rule has one home.** The tree: `work-folder`. The folder of a file:
   `dirOf`. The rules: the persona files, with the reasons in the table of ADR
   0047. Cleanup: core step 5, and lead rule 8 for what the project adds. The
   table of section 6 has one answer in each row. Evidence: section 2.8 gives
   one home to each sentence.
2. **Each task has a criterion and a test that fails first.** Section 3 has a
   row for T1 to T6. T6 has no test, because `B-218` exists on the start tip:
   `docs/80-development/backlog/B-218.md`. A4 has no test; section 3 says
   how it is checked.
3. **Each count is computed, not typed.** 934, 123 and the kinds: the command
   of section 8 and the script of the appendix. 849 and 861 rows: the count
   check of `TestGuardCommands`. 83 and 24: the message of
   `TestDesignNamesPersonaRules` in the throwaway copy. 41 rule rows and 8 old
   patterns: the output of the `git check-ignore` script. 22 states: the
   output of the state script. 128 test files: the output of the script of
   section 7. 12 new deny rules for ADR 0047: a script that compares the
   persona rules of the start tip with those of the throwaway copy (12 new and
   6 removed deny rules, 6 new and 4 removed allow rules).
4. **Each changed file and each dependent is listed.** Section 8 lists the
   files, section 7 the tests that pin text, and section 4 the running
   sessions.

## Appendix: the count of the hits

Save the output of the command of section 8 in `hits.txt`, save this script as
`classify.py` outside the repository, and run
`python3 -I classify.py < hits.txt`.

```python
import re
import sys

CHANGE = """
library/fragments/operating-rules.md 13
library/fragments/work-folder.md 10-15
library/fragments/git-workflow.md 157 159
library/protocols/brief-report.md 14 22 75 81 105 107
library/protocols/review-round.md 48
library/personas/lead.yaml 27
library/personas/developer.yaml 8 23-25 27
library/personas/reviewer.yaml 7 20-22 24
library/personas/adversarial-reviewer.yaml 7 8 21-23 25
library/personas/claude.yaml 58 59
library/task-templates/change-brief.md 19
library/task-templates/review-brief.md 19
.agent-team/personas/lead-trial.yaml 73-76 80 83 90-92 98 100 103 107 125 128 131 134 139 335
.agent-team/personas/process-steward.yaml 32-34 36 68 112
.agent-team/personas/adversarial-reviewer-trial.yaml 21 23
internal/claude/guard.py 585 1287 1289
internal/taskfile/check.go 50 51 166 291 292 296
cmd/agent-team/commands.go 53
docs/30-team-workflow.md 231-236 266 268 371 550 551 575 684 685 893 897 1015 1016 1036 1100 1139 1140 1176 1177 1197
docs/20-config-generator.md 862 1719 1775 2322 2325
docs/80-development/50-process-feedback.md 245-248 267 344 518 610-614 618 1098
"""
WHOLE = [
    ("H", r"docs/90-decisions/|docs/80-development/backlog/(done|closed)/"),
    ("G", r"docs/80-development/40-backlog\.md$"),
    ("E", r"docs/80-development/backlog/B-(099|142|177)\.md$"),
    ("T", r".*(_test\.go$|/testdata/)"),
    ("F", r"docs/(80-development/(backlog/|60-)|10-research/|35-|40-|45-)|README\.md$"),
]
FIXED = r"task-brief|log\.md|status\.md|findings|worktrees|task folder|CLAUDE|AGENTS|archive"


def numbers(words):
    for word in words:
        low, _, high = word.partition("-")
        yield from range(int(low), int(high or low) + 1)


change = {}
for row in CHANGE.split("\n"):
    if row:
        name, *words = row.split()
        change[name] = set(numbers(words))
seen = {name: set() for name in change}
count, per = {}, {}
for hit in sys.stdin:
    _, name, number, text = hit.rstrip("\n").split(":", 3)
    if int(number) in change.get(name, ()):
        kind = "C"
        seen[name].add(int(number))
    else:
        kind = next((k for k, pattern in WHOLE if re.match(pattern, name)), None)
        kind = kind or ("P" if re.search(FIXED, text) else "N")
    count[kind] = count.get(kind, 0) + 1
    row = per.setdefault(name, [0, 0])
    row[0] += 1
    row[1] += kind == "C"
print(count, sum(count.values()), "hits", len(per), "files")
for name in change:
    print(per.get(name), name)
stale = {n: sorted(change[n] - seen[n]) for n in change if change[n] - seen[n]}
if stale:
    sys.exit(f"not a hit: {stale}")
```
