# ADR 0047: The subfolders of a task folder

- Status: Accepted; amended by [ADR 0049](0049-merge-gate-in-core.md) (step 5 of the cleanup), [ADR 0051](0051-recorded-design-reasons.md) (`task check` follows a link in the path of a place in `DESIGN CHOICES`), [ADR 0052](0052-task-cleanup-command.md) (the archive and the cleanup of the two folders)
- Date: 2026-12-22
- Amends: [ADR 0010](0010-team-workflow.md) (the allow rule of a report, and
  the files of a task folder), [ADR 0012](0012-review-files-by-member.md) (the
  place of the review and verdict files and their allow rules),
  [ADR 0015](0015-brief-file-per-fix-round.md) (the place of the brief files),
  [ADR 0018](0018-review-rules-in-core.md) (the place of the verdict and probe
  files, and what cleanup does with them),
  [ADR 0035](0035-auto-mode-and-named-deny-rules.md) (the deny rules of the task
  files), [ADR 0036](0036-round-files-and-start-of-a-task.md) (the place of the
  round files), [ADR 0037](0037-task-file-templates.md) (where `task check`
  looks, and its problem kinds), [ADR 0044](0044-guard-hook-and-member-boundary.md)
  (the folders where git runs, and the files that the `task-read` rule leaves
  out)

## Decision

A task folder had one level: the task brief, each brief, each output file and
the probe folders were side by side. The owner decided on 2026-12-19 and
2026-12-22 to split it, and to give each member a folder for the scripts and
data of a measure.

- **The layout.**

  ```text
  <task folder>/
    task-brief.md, status.md, log.md   the lead
    briefs/                            the lead: the first briefs and round files
    outputs/
      report-, review-, verdict- files   the member of each file
      probes-<member>/                   the adversarial reviewer
      data-<member>/                     each other member
    worktrees/
  ```

  A file name keeps its form. A command and a field of a brief use the bare
  name, and the folder follows from the name.
- **The check.** `agent-team task check` knows this layout only. It reports a
  brief or an output file that is in another of the three places, and a probe or
  data folder at the top, with the new problem kind `misplaced`. It follows no
  link. The rules are in
  [section 5.1 of the team workflow](../30-team-workflow.md#51-the-task-file-templates).
  Before a team starts with the new prompts, the lead moves the files of each
  open task, or lands the task.
- **The archive.** A new archive has the same two folders. Each regular file
  outside `worktrees/` is copied, of any type. A link is reported and not
  copied. An old archive stays flat.
- **Cleanup.** The lead makes sure that `briefs/` and `outputs/` are not links,
  removes each file by its name, and removes the folders with `rmdir`. A folder
  that is left in `outputs/` stops the `rmdir`, and the lead asks the user, as
  [ADR 0018](0018-review-rules-in-core.md) decided for a probe folder. A project
  can remove a data folder file by file, with no recursive command.
- **Who writes.** Only the lead edits `briefs/`. A member writes its own output
  file and its own folder in `outputs/`. No member writes `CLAUDE.md`,
  `CLAUDE.local.md` or `AGENTS.md` in `briefs/` or directly in `outputs/`.
- **The guard.** Git runs below `worktrees/` of a task and below the own
  `outputs/probes-<member>/`. The `task-read` rule leaves out the files below
  `worktrees/`, `outputs/probes-*/` and `outputs/data-*/`.

### Boundaries and rules

The table holds the deny rules that this record adds. The deny rules for the
old places go.

| Persona | Boundary | Rule |
|---|---|---|
| `lead` | an instruction file in `briefs/` | `Edit(/{{team.work_dir}}/*/briefs/**/CLAUDE.md)`, `Edit(/{{team.work_dir}}/*/briefs/**/CLAUDE.local.md)`, `Edit(/{{team.work_dir}}/*/briefs/**/AGENTS.md)` |
| `lead`, `developer`, `reviewer`, `adversarial-reviewer` | an instruction file directly in `outputs/` | `Edit(/{{team.work_dir}}/*/outputs/CLAUDE.md)`, `Edit(/{{team.work_dir}}/*/outputs/CLAUDE.local.md)`, `Edit(/{{team.work_dir}}/*/outputs/AGENTS.md)` |
| `developer`, `reviewer`, `adversarial-reviewer` | a brief | `Edit(/{{team.work_dir}}/*/briefs/**)` |
| `reviewer`, `adversarial-reviewer` | a report | `Edit(/{{team.work_dir}}/*/outputs/report-*.md)` |
| `developer`, `adversarial-reviewer` | a review | `Edit(/{{team.work_dir}}/*/outputs/review-*.md)` |
| `developer`, `reviewer` | a verdict | `Edit(/{{team.work_dir}}/*/outputs/verdict-*.md)` |
| `developer`, `reviewer` | a probe folder of the adversarial reviewer | `Edit(/{{team.work_dir}}/*/outputs/probes-*/**)` |
| `adversarial-reviewer` | reading a review | `Read(/{{team.work_dir}}/*/outputs/review-*.md)` |
| each member | the folder in `outputs/` of another member, other than the probe folder | not expressible: a pattern cannot say "each data folder but mine". The prompt holds the boundary |

## Rejected alternatives

- **A check that reads the old layout too.** Each new file then has two right
  places, and a member with an old prompt gets no error.
- **One deny rule `outputs/**/CLAUDE.md`.** It refuses a copy of a repository in
  a probe folder.
  [ADR 0035](0035-auto-mode-and-named-deny-rules.md) rejected `**` for the same
  reason.
- **A data folder below `briefs/`, or one shared data folder.** Two members
  write one folder.
- **Git in a data folder.** No step needs it.
- **A recursive removal of data folders in the core cleanup.** ADR 0018 rejected
  it for a probe folder.

## Rationale

The folder of a file follows from its kind, so no field and no command changes.
An allow rule or a deny rule can name a whole folder, so one rule covers all
briefs. An old rule matches no new path and gives no error: so each old rule
goes, and the tests check each new rule on a path.

## Related

- [Team workflow](../30-team-workflow.md): sections 5, 5.1, 6.2 and 7.
- [Plan of this change](../80-development/plans/2026-12-22-subfolders-plan.md).
