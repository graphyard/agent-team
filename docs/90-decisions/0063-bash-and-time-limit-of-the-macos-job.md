# ADR 0063: The macOS job installs a newer bash and has 75 minutes

- Status: Accepted
- Date: 2027-01-01
- Amends: [ADR 0048](0048-macos-runs-only-by-hand.md) (the time limit of the
  job, and the bash that it installs)

## Decision

The owner decided on 2027-01-01 that the time limit of the job goes up from 20
minutes to at most 75. Within that limit:

- The job `macos` of `.github/workflows/platforms.yml` installs the bash of
  Homebrew, puts it first on the `PATH` for the later steps, and prints its
  version. The version is not pinned.
- Each test package of the job has a limit of 60 minutes, which `TEST_LIMIT`
  of the job sets. `make test` keeps 30.
- The time limit of the job is 75 minutes.

## Rejected alternatives

- Keep the bash 3.2 of macOS. Tests that compare the guard with bash need a
  newer one, and they fail with it. Then nobody checks the guard on macOS.
- Pin the version of bash. Only a person starts the job, so that person sees a
  new bash that breaks it. A pin also needs a change for each new version.
- Keep the limit of 10 minutes for a package. Two packages reached it in the
  macOS run of 2026-12-28, so many tests did not run to their end.
- Keep the limit of 30 minutes of `make test` for a package. The estimate for
  `internal/claude` with the race detector on macOS is 25 to 46 minutes.
- Run the job without the race detector. The estimate is then 17 to 34 minutes,
  which still does not fit in 30, and no run then looks for a data race in the
  code that only macOS runs.
- Run the packages one after the other, with `-p 1`. The job then takes the sum
  of the times of all packages, and no run measured that.
- A step of its own for `internal/claude`. It needs a second command and a list
  of the other packages.
- Keep the limit of 20 minutes for the job. It ends the job before a package
  reaches its limit, and then the log does not name the tests that still run.
- Install the GNU programs in the job, so that each form runs. A run with them
  checks no program that a user of macOS has.

## Rationale

The estimate comes from the macOS run of 2026-12-28. On Linux with 3
processors, the tests of that commit took 309 seconds, and those of
this change took 408, with `internal/claude` at 404. The packages and tests that
the macOS run finished took 1 to 17 times as long there as on Linux: about 4
times for the tests of `internal/claude`, and 7 for the slowest large package.
No run of the macOS job has shown the estimate yet.

`go test` runs the packages at the same time. A package that reaches its limit
leaves 15 minutes of the limit of the job for all other work of the job, before
and after the tests. A minute on macOS costs about ten times a minute on Linux
([ADR 0006](0006-tool-source-follow-ups.md)), so the job still has a limit,
which ends a run that hangs.

## Related

- [ADR 0048: macOS runs only when a person starts it](0048-macos-runs-only-by-hand.md)
- [Tests](../80-development/10-static-analysis.md#5-tests)
