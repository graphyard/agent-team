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
- Keep the limit of 30 minutes of `make test` for a package. In the first macOS
  run of 2027-01-01, `internal/claude` took 1798 seconds with the race detector,
  2 seconds less than that limit.
- Run the job without the race detector. The estimate for `internal/claude`
  without it was 17 to 34 minutes, which does not surely fit in 30, and no run
  measured it. Also, no run then looks for a data race in the code that only macOS
  runs.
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
The estimate for `internal/claude` with the race detector was 25 to 46 minutes.

The run 53186069002 of 2027-01-01 passed on `5f00e503` with these limits. It had
3 processors and a limit of 1333 processes. `internal/claude` took 1716 seconds
and `cmd/agent-team` 431 seconds, in one run of all packages with the race
detector. The test step ran from 19:13 to 19:42 UTC, and the whole job from
19:13 to 19:43 UTC. The first run of that day, 53166230925, failed, and
`internal/claude` took 1798 seconds there.

`go test` runs the packages at the same time. A package that reaches its limit
leaves 15 minutes of the limit of the job for all other work of the job, before
and after the tests. A minute on macOS costs about ten times a minute on Linux
([ADR 0006](0006-tool-source-follow-ups.md)), so the job still has a limit,
which ends a run that hangs.

## Related

- [ADR 0048: macOS runs only when a person starts it](0048-macos-runs-only-by-hand.md)
- [Tests](../80-development/10-static-analysis.md#5-tests)
