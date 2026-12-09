# Backlog

> **Status:** Maintained. Updated when an item is added, done or moved.

This page lists the outstanding work that is smaller than a slice, or that
waits for a slice. The slices and their order are in the
[roadmap](../95-roadmap.md). Each slice plan takes the items of its target
slice from this page.

## How to use this page

- Add an item when a review, a decision of the owner or a report defers work.
- Give each item one row: what the work is, why it waits, its source and its
  target.
- The source is a decision of the owner, a review finding, an ADR or a
  report. Write it so that a reader can find it, for example "S1 Task 3
  review" or "ADR 0001".
- When a slice takes an item, its plan names the item. When the item is done,
  remove its row in the same commit as the work.

## Open items

| Item | Why it waits | Source | Target |
|---|---|---|---|
| Move the tested note into one script with two commands: `record` for the pre-push hook and `check` for CI. One function builds the line `tested <tree> <Go version> <GOOS>/<GOARCH>`, and a test records a note in a temporary repository and checks it. Today the hook writes the line and `ci.yml` reads it, and no test covers the pair. A change to one side makes CI run `make test` on each push, with no failing check. | The hook and CI work. The risk is only lost CI time. | Known gap of the build setup, 2026-12-09 | Tooling (no slice) |
| Small gaps of `make mdlint`: with no Markdown file, GNU `xargs` still runs `markdownlint-cli2`, which fails with `EISDIR`. A failure of `git ls-files` shows only that error, because the pipe has no `pipefail`. Each run prints a `Finding:` line with all the file names. | Both cases fail, and do not pass by mistake, and the repository always has Markdown files. `xargs -r` does not work the same on macOS. | Known gap of the build setup, 2026-12-09 | Tooling (no slice) |
