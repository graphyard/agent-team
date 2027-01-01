# ADR 0048: macOS runs only when a person starts it

- Status: Accepted; amended by [ADR 0059](0059-ci-always-runs-the-tests.md) (the
  skip by a tested note in `ci.yml`), [ADR 0063](0063-bash-and-time-limit-of-the-macos-job.md)
  (the time limit of the macOS job, and the bash that it installs)
- Date: 2026-12-22
- Amends: [ADR 0006](0006-tool-source-follow-ups.md) (when the scheduled CI
  runs, and on which systems)

## Decision

The owner decided on 2026-12-22.

- The checks of macOS are in `.github/workflows/platforms.yml`. Its only event
  is `workflow_dispatch`, a start by hand. It runs what the job `macos` of
  `scheduled.yml` ran: the tests of the root module without the coverage
  ratchet, the timing test alone, and `make sources-check`. It does not read
  the tested notes. Its time limit is 20 minutes.
- A person starts it before a release, and for a change that macOS runs
  differently than Linux. Each start needs the approval of the owner, because
  of cost.
- The scheduled checks run each Monday, on Linux only: `make sources-check`,
  `govulncheck` and the link check. A person can also start them.
- `ci.yml` keeps Linux on each push and pull request, with the skip by a tested
  note.
- Tests of `internal/tools` pin the events, the permissions, the jobs and the
  skip. They refuse a job off Linux in a workflow that any other event can
  start, a workflow that reads a secret, a second step of `ci.yml` that runs
  the tests, and a second YAML document. They read the workflows with
  `go.yaml.in/yaml/v3`, which becomes a direct dependency of the tools module.
  The root module does not change.

## Rejected alternatives

- Keep the run of each day on both systems. It costs macOS minutes each day with
  no person.
- Run macOS each week on a schedule. It still costs money with no person.
- Keep the run of `make sources-check` each day on Linux. The owner chose one
  weekly run.
- Read the tested notes in `platforms.yml`. A person who starts it wants the
  checks to run.
- An input of `platforms.yml` that chooses a system. There is one other system.
- A test that works out the labels of a matrix or of an expression. The test
  refuses each runner that is not one text that starts with `ubuntu-`, so it
  has nothing to work out.

## Rationale

A minute on macOS costs about ten times a minute on Linux
([ADR 0006](0006-tool-source-follow-ups.md)). A release, and a change that
macOS runs differently, are the points where a break of macOS matters, so a
person starts the checks there. A break of macOS can stay unseen until the next
start. The owner accepted the cost of the weekly run of the sources: "accepting
that a broken upstream release can go unseen for up to a week".

## Related

- [ADR 0006: Tool source follow-ups](0006-tool-source-follow-ups.md)
- [Where the checks run](../80-development/10-static-analysis.md#where-the-checks-run)
- [Tool sources](../25-tool-sources.md), section 12
- [CI section of CLAUDE.md](../../CLAUDE.md#ci)
