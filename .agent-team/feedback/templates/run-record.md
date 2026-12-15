# Run record: <task id>

- Date: <date the task landed or stopped>
- Steward task: none (R34 improve step)
- Archive: {{team.work_dir}}/archive/<task id>/

## 1. Task

- Goal: <one sentence, from the first developer brief>
- Outcome: <landed | stopped by the user>
- Commits: <first commit>..<last commit> (<count>), landed as <commit on
  the default branch>
- Members: <each member, with its model>
- First brief: <date and time, from log.md>
- Landing: <date and time, from log.md>

## 2. Measures

| Measure | Value | Source |
|---|---|---|
| Fix briefs | <member: n, for each member that got one> | the files and sections of a fix round (design section 7.1, the table of task files) |
| Review rounds | <member: n, for each reviewer> | review-<member>.md |
| Verdicts | <member: n (merge or no merge for each), for each adversarial reviewer> | verdict-<n>-<member>.md |
| P0 findings | <n> (review <n>, verdict <n>) | findings.md |
| P1 findings | <n> (review <n>, verdict <n>) | findings.md |
| Findings that a developer check should have found | <n>: <IDs, each with its check> | verdicts, reviews |
| Owner questions before the first brief | <n> | log.md |
| Owner questions after the first brief | <n>: <the subjects> | log.md |
| Exceptions to the limits that the user allowed | <n>: <which> | log.md |
| Time from the first brief to the landing | <hours and minutes> | log.md |

### Tokens

The token measure of each member (P17 of
`docs/10-research/20-orchestrator-facts.md`). herdr gives no count for each
member. The planned method, not verified until probe P17 runs: read the
transcript files of the session of each member, and sum the usage fields
of each turn. Until P17 runs, write "not measured: P17 open". Until the improve phase runs, the outside
session fills this section.

| Member | Model and effort | Input | Output | Cache read | Cache write | Source |
|---|---|---|---|---|---|---|
| <member> | <model, effort> | <n> | <n> | <n> | <n> | <the transcript files> or "not measured: <reason>" |

## 3. Process notes

Each note as its member wrote it, with no change. Write one heading for
each member of the task, with its member name, also when two members share
a persona. The process steward is the last one.

### <member>

> <note, quoted, with its observation, evidence, suggested change and
> destination>

## 4. Analysis

<The causes that the steward finds across the notes and the measures.
For each cause: what happened, the evidence (note, measure or file and
line), and the step of the workflow where it started.>

## 5. Proposals

| Register ID | Change | Destination | From note | Recommendation |
|---|---|---|---|---|
| I-<n> | <one sentence> | <project, core or unsure> | <member, note> | <why, with the measures> |

## 6. Trial evidence

| Register ID | Rules or files | Used in this task | Evidence: a quote, or why not used | Backlog row and part | Runs that count |
|---|---|---|---|---|---|
| I-<n> | <the rule numbers or files of the row> | <yes or "not used"> | <a quote from the archive, or the reason> | <the backlog row and its part, or "none"> | <n> |

For each row with at least two runs that count:

- I-<n>: <backport | adopt | continue the trial | retire>, because
  <measures and evidence>.

## 7. Decisions

Added after the decisions of the user.

| Item | Decision | Date | Action |
|---|---|---|---|
| I-<n> | <approved, declined, backport, adopt, continue, retire> | <date> | <files changed, or backlog row added> |
