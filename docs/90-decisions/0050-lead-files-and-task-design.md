# ADR 0050: The files of the lead and the design of a task

- Status: Accepted
- Date: 2026-12-23
- Amends: [ADR 0037](0037-task-file-templates.md) (`ROUND` of a verdict brief, the
  text of `DEPENDENTS`, a template for `findings.md`, and `task check` reads the
  three files of the lead), [ADR 0049](0049-merge-gate-in-core.md) (the columns of
  the findings register, and what confirms a claimed fix)

## Decision

The command `agent-team task check` checks more of the rules that a member can
forget. The [team workflow, section 5.1](../30-team-workflow.md#51-the-task-file-templates)
is the one home of the rules of the checks.

- **The register.** The core has the template `findings` for `findings.md`, with the
  columns ID, Rank, Kind, Finding, State and Evidence.
- **The files of the lead.** `task check` reads `findings.md`, `status.md` and
  `log.md`. It has six new kinds of problem: `register-form`, `repeated-kind`,
  `stale-status`, `log-order`, `no-control` and `not-verified`.
- **A kind that comes back.** When a kind of finding has 2 or more rows from earlier
  rounds, the fix round names a generated test for it.
- **The landing.** `agent-team task check --landing` refuses a finding that is `open`
  or `fix claimed`, and a `verified` one whose evidence names no review and no
  verdict. The lead runs it before each landing.
- **The confirmation of a fix.** A review names the ID of the finding. A verdict gets no
  finding IDs, so its `met` for the item of `DONE WHEN` of that fix confirms it.
- **`ROUND` of a verdict brief** has the `VERDICT NUMBER`, not the number of the file.
- **The searches of `DEPENDENTS`.** Each one names a place that it must find.

### The choices

| Choice | Why this one | The other way, and what fails with it |
|---|---|---|
| A template `findings` with six columns | The form was only a sentence, so a command could not read it. A table is one line for each finding | The eight columns of the older registers: Source repeats the ID, and three columns say what Finding and Evidence can say. A file for each finding: only the lead writes them, so there is no conflict to avoid |
| The column Kind, in free words | A count of a mistake is only possible when the row names it. In one task a kind had 4 rows in 3 rounds, and two written rules did not stop it | A fixed list of kinds: the core cannot know the mistakes of a project |
| The limit of 2 earlier rows, from one or more other rounds | Two earlier rows show that the mistake was in two places, and the new one shows that the fixes did not find each place. It does not matter if one round or two rounds found the first two | 1 row: the first time that a mistake comes back would already ask for a generated test. Rounds in place of rows: two finds in the first review and one in the second would pass. Rows of the same round too: the first review alone could ask for it |
| All `N<n>` rows are one round | The ID names no round. Three rows of one report are one look at the work | Each `N` row is a round: the check refuses a good brief after one report. A column for the round: the lead fills it for each row, only for this case |
| All states and ranks count | A deferred row or a P2 row is the same mistake | Only open P0 and P1 rows: a kind with deferred rows would start at 0 |
| The line `Generated test for <ID>:` in `OPEN FINDINGS` | The field is there, and it names the findings already | A new field: each older brief and each project template would lack it |
| The flag `--landing` | `fix claimed` is right in the middle of a task and wrong at its end. Only the caller knows which it is | A stage in `status.md`: the lead can forget to change it, and the check then passes. A refusal in each run: it stops good files. A new command: it reads the same files |
| `verified` needs the name of a review or verdict file that is there | One task landed with three fixes that were only claimed. A command can check a name | The finding ID in the verdict: the brief of a verdict gives no ID, so that an earlier review does not lead the member |
| `--landing` fails when there is nothing to check | A run over no file is no check | Exit 0: a wrong path of the folder would look like a pass |
| A run without `--landing` reads the three files too | They are task files, and a run with no name checks each task file. The lead can also name one of them after a change | Only with `--landing`: the lead has no way to see a wrong row before the end |
| The smallest checks for `status.md` and `log.md` | Each one finds a real mistake: a status that was not updated, and an entry that is not at the end | A check of each template field: all status files of this repository have the fields, so it would find nothing |
| `stale-status` lets a value name its open findings after `none` | 12 of 24 archived status files write it so, for example `none of rank P0 or P1`. A named finding is not lost | Only the exact word `none` counts: a real stale status has more text, and would pass. Each value that starts with `none` counts: it refuses good files |
| Messages with lines, IDs and states only | The adversarial reviewer can run the command, and it may not read the findings | The text of the finding in a message: the command goes around a deny rule |
| A note for a register with no column Kind | An open task still lands with its older register | A refusal: it stops each open task at the upgrade |
| `ROUND` of a verdict follows `VERDICT NUMBER` | One brief showed two numbers, and a reader had to find out which one was right. That is so in 19 archived briefs | The number of the file for both: a plan review, and a file that failed the form check, make the two numbers differ |
| `Search:` and `must find:` as fixed words | A search with a wrong pattern finds nothing and looks like "no dependents". A known place shows that it works | A guess from free text: a first draft refused good briefs. No check: the rule is a sentence that nobody tests |
| `DEPENDENTS` asks for "change" or "keep" for each hit, and `LIMITS` for the files that may still change | A bare list of hits does not say what the developer does with them. A folder that is out of bounds can hold a dependent | The old text: each hit is a question, and a limit can forbid a change that the task needs |
| No new permission or deny rule | The lead may run `agent-team task check` with any argument already, and no file gets another place | A rule for `--landing` alone: it repeats a rule that is there |

### What the checks miss

- `register-form`: a wrong rank, a wrong kind, and a finding with no row.
- `repeated-kind`: a kind with other words. A finding that `OPEN FINDINGS` does not name
  by its whole ID, for example in the range `R1-1 to R1-4`, or without the member name
  that the register has. A named test that does not exist. A register with no column
  Kind. The `N<n>` rows of two reports count as one round. A row with IDs from two
  rounds counts for the round of the first ID only.
- `no-control`: a search with another command that is not in an item `Search:`. A place
  that the search does not find. One search for two lists. A hit with no "change" and no
  "keep". The check can also refuse an item that is no search, when a dependent itself
  calls such a command. The lead then names the place and leaves out the command.
- `stale-status`: a value that does not start with `none` and lacks an open finding, a
  wrong rank or owner of a named finding, and the other fields. It refuses a value that
  starts with `none` and names a finding in a range or without its member name.
- `log-order`: an entry with a wrong time, and an entry that was changed later.
- `not-verified`: a named file that does not confirm the fix, a state word of an older
  register that is not one of the five, and a row that is missing. A P0 or P1 finding
  that is `deferred` or `waived` passes: the command does not read if the user decided
  that. It also does not read the commit, the scope or the `VERDICT` of a verdict. The
  lead does that in the landing check.

### Upgrade of a project

- A register without the column Kind gets a note. `--landing` still refuses its `open`
  and `fix claimed` rows.
- A brief from before this change can fail `no-control`, or `bad-value` for its `ROUND`,
  when the lead checks the whole folder. The lead names the file that it hands over, so
  a new brief passes alone.

## Rejected alternatives

The third column of "The choices" has each one, with what fails.

## Rationale

The rules for the register, for a repeated kind and for a claimed fix were sentences in
a prompt, and each one was broken in a real task. A check of the form costs one command
and does not depend on the memory of the lead. The checks read only forms: a member still
judges the content.

## Related

- [Team workflow](../30-team-workflow.md): section 5.1.
- [Generator design](../20-config-generator.md): section 10.1.
- [Plan of this change](../80-development/plans/2026-12-23-backport-g4b-plan.md).
