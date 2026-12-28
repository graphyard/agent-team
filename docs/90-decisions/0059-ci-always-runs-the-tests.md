# ADR 0059: CI always runs the tests

- Status: Accepted
- Date: 2026-12-28
- Amends: [ADR 0048](0048-macos-runs-only-by-hand.md) (the skip by a tested note
  in `ci.yml`)

## Decision

The owner decided on 2026-12-28: "CI always runs the tests".

- `ci.yml` runs `make test` on each push and each pull request, with no condition.
  It does not read the notes in `refs/notes/tested`.
- A test of `internal/tools` refuses a condition on the step that runs the tests.
  It replaces the test that pinned the skip.
- The decision holds only for CI. The pre-push hook still writes the notes, and
  still skips its checks for a commit with a matching note.

## Rejected alternatives

- Keep the skip as it was. The note names the tree, the Go version and the
  platform. CI can have another version of git than the computer of the hook, and
  the skip does not see that.
- A note that also names the version of git. CI skips the tests only when both
  versions are the same. In the case below they were not, so CI would run the tests
  anyway, with more code for the comparison.

## Rationale

On 2026-12-26, run 52052849617 of `main` was green with `make test` skipped. A pull
request with the same code failed. CI had git 2.56.1, and the computer of the hook
had 2.53.0. So a green run of `main` did not show that the code passes in CI.

The cost is one run of the tests in CI for each push, also for a commit that the
hook tested.

## Related

- [Tested notes](../80-development/10-static-analysis.md#tested-notes)
- [Decided by the user](../80-development/10-static-analysis.md#decided-by-the-user)
- [ADR 0048: macOS runs only when a person starts it](0048-macos-runs-only-by-hand.md)
