# Decisions

This folder holds the architecture decision records (ADRs) for agent-team. An ADR records one design decision. Each ADR gives the decision, the rejected alternatives and the rationale. It also links to the documents that the decision affects.

The decision text of an accepted ADR does not change. To change a decision, add a new ADR that supersedes or amends the old one and names it. The old ADR changes only in its status line and by dated notes. The [documentation rules](../../.claude/rules/docs.md#adrs) say when.

The decisions made before the first ADR are in the decision table of the [configuration generator design](../20-config-generator.md#2-decisions-already-made). A change to one of them needs an ADR.

## Architecture decision records

| ADR | Title | Link | Status |
|---|---|---|---|
| 0001 | Claude isolation for team members | [ADR 0001](0001-claude-isolation-for-team-members.md) | Accepted; amended by [ADR 0002](0002-core-tools.md), [ADR 0010](0010-team-workflow.md), [ADR 0014](0014-member-messages.md), [ADR 0016](0016-extra-folders-in-settings.md), [ADR 0038](0038-built-in-plugins.md), [ADR 0041](0041-built-in-plugins-that-stay-on.md), [ADR 0053](0053-start-and-stop.md) |
| 0002 | Core tools | [ADR 0002](0002-core-tools.md) | Accepted; amended by [ADR 0003](0003-tool-sources.md), [ADR 0008](0008-provider-neutral-base-persona.md), [ADR 0010](0010-team-workflow.md), [ADR 0011](0011-generated-gitignore.md), [ADR 0014](0014-member-messages.md), [ADR 0016](0016-extra-folders-in-settings.md), [ADR 0041](0041-built-in-plugins-that-stay-on.md), [ADR 0062](0062-a-login-for-the-judge.md) |
| 0003 | Tool sources | [ADR 0003](0003-tool-sources.md) | Accepted; amended by [ADR 0006](0006-tool-source-follow-ups.md), [ADR 0032](0032-codegraph-commands-of-members.md) |
| 0004 | Inline prompts | [ADR 0004](0004-inline-prompts.md) | Accepted; amended by [ADR 0005](0005-inline-prompt-follow-ups.md), [ADR 0014](0014-member-messages.md), [ADR 0039](0039-protocols-between-members.md) |
| 0005 | Inline prompt follow-ups | [ADR 0005](0005-inline-prompt-follow-ups.md) | Accepted; amended by [ADR 0039](0039-protocols-between-members.md) |
| 0006 | Tool source follow-ups | [ADR 0006](0006-tool-source-follow-ups.md) | Accepted; amended by [ADR 0048](0048-macos-runs-only-by-hand.md), [ADR 0058](0058-stricter-project-files.md) |
| 0007 | Core developer persona and prompt fragments | [ADR 0007](0007-core-developer-persona.md) | Accepted; amended by [ADR 0008](0008-provider-neutral-base-persona.md), [ADR 0010](0010-team-workflow.md), [ADR 0018](0018-review-rules-in-core.md), [ADR 0037](0037-task-file-templates.md), [ADR 0039](0039-protocols-between-members.md), [ADR 0040](0040-superpowers-skills-and-test-first.md) |
| 0008 | Provider-neutral base persona | [ADR 0008](0008-provider-neutral-base-persona.md) | Accepted; amended by [ADR 0010](0010-team-workflow.md), [ADR 0017](0017-additive-tool-lists.md), [ADR 0034](0034-claude-code-rules-in-the-claude-persona.md), [ADR 0035](0035-auto-mode-and-named-deny-rules.md) |
| 0010 | Team workflow | [ADR 0010](0010-team-workflow.md) | Accepted; amended by [ADR 0012](0012-review-files-by-member.md), [ADR 0013](0013-lead-runs-plain-git.md), [ADR 0014](0014-member-messages.md), [ADR 0016](0016-extra-folders-in-settings.md), [ADR 0017](0017-additive-tool-lists.md), [ADR 0018](0018-review-rules-in-core.md), [ADR 0033](0033-operating-and-git-rules-in-core.md), [ADR 0034](0034-claude-code-rules-in-the-claude-persona.md), [ADR 0035](0035-auto-mode-and-named-deny-rules.md), [ADR 0037](0037-task-file-templates.md), [ADR 0039](0039-protocols-between-members.md), [ADR 0040](0040-superpowers-skills-and-test-first.md), [ADR 0047](0047-subfolders-of-a-task-folder.md), [ADR 0052](0052-task-cleanup-command.md) |
| 0011 | agent-team writes `.agent-team/.gitignore` | [ADR 0011](0011-generated-gitignore.md) | Accepted |
| 0012 | Review and verdict files by member | [ADR 0012](0012-review-files-by-member.md) | Accepted; amended by [ADR 0015](0015-brief-file-per-fix-round.md), [ADR 0018](0018-review-rules-in-core.md), [ADR 0047](0047-subfolders-of-a-task-folder.md), [ADR 0049](0049-merge-gate-in-core.md) |
| 0013 | The lead runs plain git | [ADR 0013](0013-lead-runs-plain-git.md) | Accepted; amended by [ADR 0035](0035-auto-mode-and-named-deny-rules.md), [ADR 0052](0052-task-cleanup-command.md) |
| 0014 | Messages between members | [ADR 0014](0014-member-messages.md) | Accepted; amended by [ADR 0018](0018-review-rules-in-core.md), [ADR 0020](0020-replies-and-general-core.md), [ADR 0035](0035-auto-mode-and-named-deny-rules.md), [ADR 0044](0044-guard-hook-and-member-boundary.md) |
| 0015 | A brief file for each fix round | [ADR 0015](0015-brief-file-per-fix-round.md) | Accepted; amended by [ADR 0031](0031-lesson-files-for-process-feedback.md), [ADR 0036](0036-round-files-and-start-of-a-task.md), [ADR 0047](0047-subfolders-of-a-task-folder.md) |
| 0016 | Extra folders in the settings of the member | [ADR 0016](0016-extra-folders-in-settings.md) | Accepted |
| 0017 | Add and remove entries of a persona tool list | [ADR 0017](0017-additive-tool-lists.md) | Accepted; amended by [ADR 0035](0035-auto-mode-and-named-deny-rules.md) |
| 0018 | Review rules and orphan checks in the core | [ADR 0018](0018-review-rules-in-core.md) | Accepted; amended by [ADR 0019](0019-general-core.md), [ADR 0031](0031-lesson-files-for-process-feedback.md), [ADR 0037](0037-task-file-templates.md), [ADR 0039](0039-protocols-between-members.md), [ADR 0040](0040-superpowers-skills-and-test-first.md), [ADR 0047](0047-subfolders-of-a-task-folder.md), [ADR 0049](0049-merge-gate-in-core.md), [ADR 0050](0050-lead-files-and-task-design.md), [ADR 0051](0051-recorded-design-reasons.md), [ADR 0052](0052-task-cleanup-command.md), [ADR 0064](0064-the-lead-runs-with-medium-effort.md) |
| 0019 | The core library is general | [ADR 0019](0019-general-core.md) | Accepted; amended by [ADR 0020](0020-replies-and-general-core.md), [ADR 0031](0031-lesson-files-for-process-feedback.md), [ADR 0037](0037-task-file-templates.md) |
| 0020 | Replies by session name, and the General core checks | [ADR 0020](0020-replies-and-general-core.md) | Accepted |
| 0031 | Lesson files for process feedback | [ADR 0031](0031-lesson-files-for-process-feedback.md) | Accepted; amended by [ADR 0042](0042-short-improve-steps.md), [ADR 0045](0045-governance-of-lessons-and-backlog.md) |
| 0032 | The codegraph of the commands of members | [ADR 0032](0032-codegraph-commands-of-members.md) | Accepted |
| 0033 | Operating and git rules in the core | [ADR 0033](0033-operating-and-git-rules-in-core.md) | Accepted |
| 0034 | The Claude Code rules in the core persona claude | [ADR 0034](0034-claude-code-rules-in-the-claude-persona.md) | Accepted; amended by [ADR 0035](0035-auto-mode-and-named-deny-rules.md) |
| 0035 | The auto mode and named deny rules in the core | [ADR 0035](0035-auto-mode-and-named-deny-rules.md) | Accepted; amended by [ADR 0041](0041-built-in-plugins-that-stay-on.md), [ADR 0044](0044-guard-hook-and-member-boundary.md), [ADR 0047](0047-subfolders-of-a-task-folder.md), [ADR 0049](0049-merge-gate-in-core.md), [ADR 0052](0052-task-cleanup-command.md), [ADR 0053](0053-start-and-stop.md), [ADR 0065](0065-an-architect-writes-the-design.md) |
| 0036 | Round files and the start of a task in the core | [ADR 0036](0036-round-files-and-start-of-a-task.md) | Accepted; amended by [ADR 0037](0037-task-file-templates.md), [ADR 0039](0039-protocols-between-members.md), [ADR 0047](0047-subfolders-of-a-task-folder.md) |
| 0037 | Task file templates and the task check command | [ADR 0037](0037-task-file-templates.md) | Accepted; amended by [ADR 0039](0039-protocols-between-members.md), [ADR 0040](0040-superpowers-skills-and-test-first.md), [ADR 0047](0047-subfolders-of-a-task-folder.md), [ADR 0049](0049-merge-gate-in-core.md), [ADR 0050](0050-lead-files-and-task-design.md), [ADR 0051](0051-recorded-design-reasons.md), [ADR 0054](0054-help-and-first-steps.md), [ADR 0065](0065-an-architect-writes-the-design.md) |
| 0038 | The built-in plugins that the settings turn off | [ADR 0038](0038-built-in-plugins.md) | Accepted; amended by [ADR 0041](0041-built-in-plugins-that-stay-on.md) |
| 0039 | Protocols between members | [ADR 0039](0039-protocols-between-members.md) | Accepted; amended by [ADR 0040](0040-superpowers-skills-and-test-first.md), [ADR 0049](0049-merge-gate-in-core.md), [ADR 0050](0050-lead-files-and-task-design.md), [ADR 0065](0065-an-architect-writes-the-design.md) |
| 0040 | Superpowers skills in the core, and the test comes first | [ADR 0040](0040-superpowers-skills-and-test-first.md) | Accepted |
| 0041 | Three built-in plugins are on for each member | [ADR 0041](0041-built-in-plugins-that-stay-on.md) | Accepted |
| 0042 | Short improve steps and planned lessons | [ADR 0042](0042-short-improve-steps.md) | Accepted; amended by [ADR 0045](0045-governance-of-lessons-and-backlog.md), [ADR 0046](0046-rules-of-a-task.md) |
| 0043 | A name finds a file only by its exact name | [ADR 0043](0043-exact-file-names.md) | Accepted; amended by [ADR 0051](0051-recorded-design-reasons.md) |
| 0044 | A guard hook and a member boundary | [ADR 0044](0044-guard-hook-and-member-boundary.md) | Accepted; amended by [ADR 0047](0047-subfolders-of-a-task-folder.md), [ADR 0053](0053-start-and-stop.md), [ADR 0055](0055-own-places-and-shared-git-state.md), [ADR 0060](0060-no-claude-in-a-member.md), [ADR 0061](0061-values-of-variables-in-the-guard.md), [ADR 0066](0066-the-end-of-a-generated-hook.md) |
| 0045 | Governance of lessons and backlog | [ADR 0045](0045-governance-of-lessons-and-backlog.md) | Accepted; amended by [ADR 0046](0046-rules-of-a-task.md) |
| 0046 | The rules of a task | [ADR 0046](0046-rules-of-a-task.md) | Accepted; amended by [ADR 0049](0049-merge-gate-in-core.md), [ADR 0050](0050-lead-files-and-task-design.md) |
| 0047 | The subfolders of a task folder | [ADR 0047](0047-subfolders-of-a-task-folder.md) | Accepted; amended by [ADR 0049](0049-merge-gate-in-core.md), [ADR 0051](0051-recorded-design-reasons.md), [ADR 0052](0052-task-cleanup-command.md) |
| 0048 | macOS runs only when a person starts it | [ADR 0048](0048-macos-runs-only-by-hand.md) | Accepted; amended by [ADR 0059](0059-ci-always-runs-the-tests.md), [ADR 0063](0063-bash-and-time-limit-of-the-macos-job.md) |
| 0049 | The merge gate in the core | [ADR 0049](0049-merge-gate-in-core.md) | Accepted; amended by [ADR 0050](0050-lead-files-and-task-design.md), [ADR 0052](0052-task-cleanup-command.md), [ADR 0054](0054-help-and-first-steps.md) |
| 0050 | The files of the lead and the design of a task | [ADR 0050](0050-lead-files-and-task-design.md) | Accepted; amended by [ADR 0065](0065-an-architect-writes-the-design.md) |
| 0051 | A recorded reason for each design choice | [ADR 0051](0051-recorded-design-reasons.md) | Accepted |
| 0052 | One command archives and removes a finished task | [ADR 0052](0052-task-cleanup-command.md) | Accepted |
| 0053 | Start and stop a team with agent-team | [ADR 0053](0053-start-and-stop.md) | Accepted; amended by [ADR 0054](0054-help-and-first-steps.md), [ADR 0055](0055-own-places-and-shared-git-state.md), [ADR 0056](0056-ready-accepts-a-message.md), [ADR 0057](0057-start-lists-the-sessions.md), [ADR 0060](0060-no-claude-in-a-member.md), [ADR 0062](0062-a-login-for-the-judge.md) |
| 0054 | Help, a first step and the next step on the command line | [ADR 0054](0054-help-and-first-steps.md) | Accepted |
| 0055 | A member removes files only in its own places | [ADR 0055](0055-own-places-and-shared-git-state.md) | Accepted |
| 0056 | A member is ready when it accepts a message | [ADR 0056](0056-ready-accepts-a-message.md) | Accepted |
| 0057 | `start` with no session folder lists the sessions | [ADR 0057](0057-start-lists-the-sessions.md) | Accepted |
| 0058 | Stricter project files | [ADR 0058](0058-stricter-project-files.md) | Accepted |
| 0059 | CI always runs the tests | [ADR 0059](0059-ci-always-runs-the-tests.md) | Accepted |
| 0060 | No member runs claude, and start checks the config of a session | [ADR 0060](0060-no-claude-in-a-member.md) | Accepted |
| 0061 | The guard also judges a call with the values of its variables | [ADR 0061](0061-values-of-variables-in-the-guard.md) | Accepted |
| 0062 | A service makes the model call of the loop guard | [ADR 0062](0062-a-login-for-the-judge.md) | Accepted |
| 0063 | The macOS job installs a newer bash and has 75 minutes | [ADR 0063](0063-bash-and-time-limit-of-the-macos-job.md) | Accepted |
| 0064 | The core lead runs with medium effort | [ADR 0064](0064-the-lead-runs-with-medium-effort.md) | Accepted |
| 0065 | An architect writes the design of a task | [ADR 0065](0065-an-architect-writes-the-design.md) | Accepted |
| 0066 | The end of a generated hook | [ADR 0066](0066-the-end-of-a-generated-hook.md) | Accepted |
