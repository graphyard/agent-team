# ADR 0063: The macOS job installs a newer bash and has 75 minutes

- Status: Accepted
- Date: 2027-01-01
- Amends: [ADR 0048](0048-macos-runs-only-by-hand.md) (the time limit of the
  job, and the bash that it installs)

## Decision

The owner decided on 2027-01-01 that the time limit of the job goes up from 20
minutes to at most 75.

- The job `macos` of `.github/workflows/platforms.yml` installs the bash of
  Homebrew, puts it first on the `PATH` for the later steps, and prints its
  version. The version is not pinned.
- Each test package of the job has the limit of 30 minutes that `TEST_LIMIT`
  of the `Makefile` sets.
- The time limit of the job is 75 minutes.

## Rejected alternatives

- Keep the bash 3.2 of macOS. Tests that compare the guard with bash need a
  newer one, and they fail with it. Then nobody checks the guard on macOS.
- Pin the version of bash. Only a person starts the job, so that person sees a
  new bash that breaks it. A pin also needs a change for each new version.
- Keep the limit of 10 minutes for a package. Two packages reached it in the
  macOS run of 2026-12-28, so many tests did not run to their end.
- Keep the limit of 20 minutes for the job. It ends the job before a package
  reaches its limit, and then the log does not name the tests that still run.

## Rationale

`go test` can run two packages at the same time or one after the other. The
limit of the job leaves room for the slower case: two packages that each take
30 minutes in sequence, and 15 minutes for the other steps. A minute on macOS
costs about ten times a minute on Linux
([ADR 0006](0006-tool-source-follow-ups.md)), so the job still has a limit,
which ends a run that hangs.

## Related

- [ADR 0048: macOS runs only when a person starts it](0048-macos-runs-only-by-hand.md)
- [Tests](../80-development/10-static-analysis.md#5-tests)
