---
paths:
  - "docs/**/*.md"
---

# Documentation rules

These rules apply when you write or change pages in `docs/`.

## Layout

- `docs/` has numbered sections, from `05-overview.md` to `95-roadmap.md`.
- Ordinals are spaced (sections by 5, pages by 10) so new docs fit between them.
- A large topic is a folder with a `README.md` index page.
- Page titles have no section numbers. File names carry the order.
- Each decision is an ADR file: `docs/90-decisions/NNNN-title.md`.
- Research notes are in `docs/10-research/`. A research note records what
  was found on its date. It is not changed as the code changes.
- Plans are in `docs/80-development/plans/`. Run reports are written next to
  their plan. Reports are git-ignored. Never commit a report. A task with a
  design file has no plan there (`workflow.md`).
- Outstanding work that is smaller than a slice, or that waits for a slice,
  is one file for each item, `docs/80-development/backlog/B-<number>.md`.
  `docs/80-development/40-backlog.md` is the index of them, and `make index`
  writes it, so do not edit it by hand. When a review, a decision or a
  report defers work, add an item file on the same task branch, before it
  lands, and run `make index`. In a team run the lead adds the item (lead
  trial rule 21) and a member reports it. An item that comes up after the
  `merge` verdict of the whole task branch goes where
  [section 13.3 of the process page](../../docs/80-development/50-process-feedback.md#133-p2-findings)
  says.

## Status line

Each docs page, except ADRs, research notes, plans, reports, the item files in
`docs/80-development/backlog/`, and `README.md` index pages, starts with a
status line below its title:

```markdown
> **Status:** Designed.
```

```markdown
> **Status:** Partly implemented (S1).
> Built: `agent-team build`, the lock file.
> Not yet: `agent-team update`, extension libraries.
```

```markdown
> **Status:** Implemented (S1).
```

The slice names come from the roadmap, `docs/95-roadmap.md`.

Slice names and progress appear only in the status line. The body of a page
describes the design and its behavior in the present tense, so that the page
stays correct as slices land. This rule does not apply to the roadmap, the
backlog (`docs/80-development/40-backlog.md` and the item files in
`docs/80-development/backlog/`), ADRs, research notes, plans or reports.

## ADRs

- Use this template: the title `# ADR NNNN: <title>`, then the list items
  `- Status: Accepted` and `- Date: YYYY-MM-DD`, then the sections
  `## Decision`, `## Rejected alternatives`, `## Rationale` and `## Related`.
  A `## Notes` section is optional and comes last.
- Use the next free number. The first ADR is 0001.
- The decision table of `docs/20-config-generator.md` records the decisions
  made before the first ADR. A change to one of them needs an ADR.
- Add a row to the index in `docs/90-decisions/README.md`.
- To change a decision, add a new ADR. Do not change the decision text of the
  old ADR.
- In the header of the new ADR, below the Date line, name each ADR that it
  changes, with links:
  - `- Supersedes: [ADR NNNN](...)` when it replaces the whole decision of
    that ADR;
  - `- Amends: [ADR NNNN](...) (<the part>)` when it changes a part of it.
- In the same commit, add a note to the status line of each old ADR:
  - If the new ADR replaces the whole decision, write
    `- Status: Superseded by [ADR NNNN](...)`.
  - If the new ADR changes a part, write
    `- Status: Accepted; amended by [ADR NNNN](...) (<the part>)`. Add each
    later ADR to the same note, in number order, separated by commas.
- In the same commit, update the status column of the index row of each old
  ADR in `docs/90-decisions/README.md`: `Superseded by ADR NNNN`, or
  `Accepted; amended by ADR NNNN`, with links.
- When you write or review an ADR, look for an earlier ADR whose rule the new
  ADR changes, also when the new ADR does not name it. Mark each one as above.
- Besides its status line, an accepted or superseded ADR may get dated notes.
  Never change its decision text.
  - When the target of a link is removed or moved, you may point the link at a
    new target, with a note.
  - When a later probe or record shows that a fact is wrong, you may add a
    correcting note, if the decision does not change.
  - Write each note as one line in the `## Notes` section:
    `- <date>: <what changed and why>, by <ADR NNNN or commit>.`
  - A change of the decision still needs a new ADR. Do not change an accepted
    ADR in any other way.

## Writing style

- Use the `plain-english:simple-english` skill in pragmatic mode for each page.
- Use relative links between docs pages. Make sure that each link resolves.
- Do not refer to other projects of the author.
