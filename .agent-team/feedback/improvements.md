# Improvements register

The process changes of the team that develops agent-team, with the
evidence of each run. The rules are in
[section 8 of the process feedback design](../../docs/80-development/50-process-feedback.md#8-the-improvements-register).
The process steward keeps this file.

## Status values

| Status | Meaning |
|---|---|
| `proposed` | From a run record. Waits for the user. |
| `trial` | In `.agent-team/` and used in runs. |
| `adopted` | Kept for this project only. Never backported. |
| `core candidate` | The user approved a core change: a backport, a defect or a missing feature. A backlog row tracks it. |
| `backported` | In the core library. The project copy is removed. |
| `retired` | It did not help or was replaced. The project copy is removed. |

## Register

| ID | Change | Origin | Destination | Files | Status | Runs | Recommendation | Decided |
|---|---|---|---|---|---|---|---|---|
| I-1 | The `adversarial-reviewer` persona gives the merge verdict and confirms each suspicion | [2026-12-12](runs/2026-12-12-agent-team-gitignore.md), D11, D14 | project | `personas/adversarial-reviewer.yaml` | `trial` | [2026-12-12](runs/2026-12-12-agent-team-gitignore.md): used, 1 | Continue the trial. | 2026-12-12, trial (design section 10) |
| I-2 | A ranking rubric (P0 to P3) and review rounds for both reviewers | [2026-12-12](runs/2026-12-12-agent-team-gitignore.md), D20, D24 | project | `personas/reviewer-rubric.yaml`, `personas/adversarial-reviewer.yaml` | `trial` | [2026-12-12](runs/2026-12-12-agent-team-gitignore.md): used, 1 | Continue the trial. | 2026-12-12, trial (design section 10) |
| I-3 | Lead rules 1 to 7: findings register, limits on rounds and verdicts with a way for the user to allow more, stop on the same kind | [2026-12-12](runs/2026-12-12-agent-team-gitignore.md), D13, D20, D24 | project | `personas/lead-trial.yaml` rules 1 to 7 | `trial` | [2026-12-12](runs/2026-12-12-agent-team-gitignore.md): used, 1 | Continue the trial. | 2026-12-12, trial (design section 10) |
| I-4 | A definition of done for the developer, with evidence for each check | [2026-12-12](runs/2026-12-12-agent-team-gitignore.md), D24 | project | `personas/developer-done.yaml` | `trial` | [2026-12-12](runs/2026-12-12-agent-team-gitignore.md): not used | Continue the trial. | 2026-12-12, trial (design section 10) |
| I-5 | A fragment for commit messages with no attribution lines | [2026-12-12](runs/2026-12-12-agent-team-gitignore.md), D4 | project | `fragments/commit-messages.md`, `personas/claude-commits.yaml` | `trial` | [2026-12-12](runs/2026-12-12-agent-team-gitignore.md): not used | Continue the trial. | 2026-12-12, trial (design section 10) |
| I-6 | The lead runs `cd` to the team work folder before it removes a task folder | [2026-12-12](runs/2026-12-12-agent-team-gitignore.md), D26 | project | `personas/lead-trial.yaml` rule 13 (removed) | `retired` | [2026-12-12](runs/2026-12-12-agent-team-gitignore.md): not used | Replaced: the core cleanup runs `cd` to the main checkout before it removes a worktree ([ADR 0013](../../docs/90-decisions/0013-lead-runs-plain-git.md)). | 2026-12-13, retired |
| I-7 | A light check for a change of only docs or backlog rows, with "no known error lands" | [2026-12-12](runs/2026-12-12-agent-team-gitignore.md), D27, D28 | project | `personas/lead-trial.yaml` rule 13 | `trial` | [2026-12-12](runs/2026-12-12-agent-team-gitignore.md): not used | Continue the trial. | 2026-12-12, trial (design section 10) |
| I-8 | In a fix round, run `/simplify` on the diff of the fix only. It conflicts with the `/simplify` rule of `.claude/rules/workflow.md` | [2026-12-12](runs/2026-12-12-agent-team-gitignore.md), D19 | unsure | none yet | `proposed` | none | Try it in the next run with a fix round. | — |
| I-9 | Lead rules 9 to 12: edge cases up front, fixes of the whole kind, scoped verdicts, test and docs findings as P2 when the product code is unchanged | [2026-12-12](runs/2026-12-12-agent-team-gitignore.md), D20, D24 | project | `personas/lead-trial.yaml` rules 9 to 12 | `trial` | [2026-12-12](runs/2026-12-12-agent-team-gitignore.md): not used | Continue the trial. | 2026-12-12, trial (design section 10) |
| I-10 | Keep the probes of the adversarial reviewer out of the task folder, or add a cleanup step for `probes-*/` | [2026-12-12](runs/2026-12-12-agent-team-gitignore.md), D12 | project | none yet | `proposed` | none | Decide before the next run with a verdict. | — |
| I-11 | The test scaffolding rule: a gap in test code is P2 when the probes show that the product code is correct | [2026-12-12](runs/2026-12-12-agent-team-gitignore.md), D20, D25 | project | the "Test scaffolding" rule of `personas/reviewer-rubric.yaml` and `personas/adversarial-reviewer.yaml` | `trial` | [2026-12-12](runs/2026-12-12-agent-team-gitignore.md): not used | Continue the trial. | 2026-12-12, trial (design section 10) |
