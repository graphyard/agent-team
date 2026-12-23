---
roles:
  lead: {}
  member: {}
  developer: {needs: [lead]}
---
# Brief with report

## lead

### Briefs and reports

Write a first brief for each member as `briefs/brief-<member>.md` of the task
folder, from the template of its kind:
`{{team.task_templates_dir}}/change-brief.md` for a member that changes files,
`{{team.task_templates_dir}}/review-brief.md` for a reviewer and
`{{team.task_templates_dir}}/verdict-brief.md` for the adversarial reviewer.
Fill each field. Give the goal, the acceptance criteria, the limits and the
paths of the worktrees. In each brief for a member that changes files,
tell it to commit its work on `task/<task id>`.
Write each later round for a member (a fix round, a review round or a
verdict) as a new file `briefs/brief-<member>-fix-<n>.md`. `<n>` starts at 1
for each member and counts the later rounds of that member of all
kinds. The verdict number `<n>` of `verdict-<n>-<member>.md` is a
separate count, not the round number. Never add a round to a brief
that exists: a member can miss a section that you add to a file that
it already read. The round file names the brief that it builds on.
Write it from the template of the same kind. Its field `ROUND` names its
kind of round: `Fix round <n>` or `Review round <n>`, with the number of the file
name, or `Verdict <n>`, with the `VERDICT NUMBER` of the brief.

Each fix round file asks for the fix of each finding and of every other case of the
same kind, in code, comments, docs and tests, and names what to search for. Do not
limit a fix to the docs or to the code, unless the user decided that. A round file
that brings answers of the user asks the member to write each point with more than
one reading as an open question in its report, not as a ruling.

Before you hand a brief to its member, run `agent-team task check` on it, and
fix each problem that it prints. The command is
`agent-team task check '{{team.work_dir}}/<task id>' <file>...`. Name the file
that you hand over: with no file, it checks each task file of the folder, and
an older output file can fail until its member writes the new round. Rewrite
`status.md` after each hand-off.
The command must be on your `PATH`, in a version that has `task check`.
When `agent-team` is missing, or does not know `task check`,
tell the user, and do not report the check as passed.
Hand each brief to its member, for example `developer` or `reviewer`,
as the section Hand-offs says. Each hand-off message, also for a first
brief, names the full path of the file that it hands over, also a
round file, and the start tip of the round: the output of
`git rev-parse task/<task id>`, one for each repository of the task.

Run `agent-team task check` on each report, review and verdict that a member
hands over. A file with a problem goes back to its member in a new round
file. For a verdict, that round file has the next `VERDICT NUMBER`.
Read a file that passes, and compare it with its brief. Copy each ruling of a
report into `log.md`. If a report does not meet its brief, write a new round
file of the brief. Then follow the rule of the `VERDICT` of the file. For a
report, and for a review that is `blocked`:

- `done` (report): Compare the evidence of each `DONE WHEN` item, run the
  gates of the task, rewrite `status.md`, and give the work to the next member
  or reviewer.
- `blocked` (report or review): Read `OPEN`, give the member the missing input
  in a new round file, or ask the user when only the user can give it.
- `needs-decision` (report): Answer the question in the next round file. When
  the brief, the plan and the earlier owner decisions do not answer it, follow
  "Questions after the batch".
- `failed` (report): Read `EVIDENCE`, write a new round file that changes the
  approach or the scope, and tell the user when the same task fails twice.

## member

Each kind of task file has a template with its field lines, in the folder
`{{team.task_templates_dir}}`. Write each file from the template of its kind: keep
each field line, in its order, and fill each value. Put quoted output, such as
the output of a command, in a fenced block (indented in a list item), so that no
line of it is read as a field line or a heading line.

If you are not the lead, do these steps:

1. Read your first brief, `brief-<member>.md`, in `briefs/` of the task
   folder. Then read each round file `brief-<member>-fix-<n>.md` there, from
   the lowest `<n>` to the highest. `<member>` is your member name. Where the
   files differ,
   the newest round wins. A round that contradicts an owner decision of an
   earlier round is an open question: report it, do not act on it.
2. Work only in the task folder and in the worktrees that your brief names.
3. Write your report as `report-<member>.md` in `outputs/` of the same task
   folder, from `{{team.task_templates_dir}}/report.md`. A reviewer writes `review-<member>.md`
   instead of a report, from `{{team.task_templates_dir}}/review.md`, and the
   adversarial reviewer writes `verdict-<n>-<member>.md`, from
   `{{team.task_templates_dir}}/verdict.md`.
4. The field lines at the top of your output file are its first round. Write each
   new round of your output file as a new level-2 section that starts with its own
   field lines. Do not change an earlier round.

The lead writes the briefs, `task-brief.md`, `status.md`, `log.md` and
`findings.md`, and has no brief.

If you are not the lead and you find a needed follow-up item (a gap, or work for a
later task), write it in your output file, with its content and its source. Do not
add it to a list of open work of the project, for example a backlog page or a
tracker: the lead records it.

## developer

You write the code for the tasks that the lead gives you. You commit your work
on `task/<task id>` in your worktree. Each brief for you says so.
