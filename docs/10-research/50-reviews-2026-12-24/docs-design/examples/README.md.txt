# Examples

All files were written by hand from the rules of design.md; no tool exists
yet. Page titles and status lines are those of agent-team at commit
`4e78abfc` (2026-12-24).

| File | Shows |
|---|---|
| `check-output.txt` | What `agent-team docs check` would print for agent-team **today**, with the first overlay and no other change: 16 errors |
| `agent-team-docs-README.md` | The start page `docs/README.md` **after the conversion step and the two new areas**. The text above the marker is a proposed hand-written introduction; the block is generated |
| `agent-team-docs-AGENTS.md` | `docs/AGENTS.md` in the same state. The whole file is generated from the layout and the template `templates/AGENTS.md` |
| `agent-team-30-design-README.md` | The index of the new folder `docs/30-design/` after the 6 design pages moved into it |
| `agent-team-80-development-README.md` | The index of `docs/80-development/`. The two lines above the marker are the present text; the block replaces the two hand-kept lists (5 pages, 19 plans) |

What the examples show:

- The index examples show the state after the commit that moves the pages and
  before the commits that add front matter. So the tool reads the
  `> **Status:**` line (design.md, section 7.4): `State` is `active`, `Built`
  comes from the first words of the line, and `Owner` and `Summary` are `—`.
  The front matter commits fill them.
- The backlog index has the status `Maintained`, which is no value of `impl`,
  so its `Built` cell is `—`. A plan has no state before its conversion.
- The start page lists areas, not pages: each numbered entry at the top level
  is a folder, and each page is in the index of its folder.
- In the read-first table a cell names only the areas that exist. The
  security reviewer has 55 and not 60 or 65.
- The 6 plan reports and the folder `2026-12-12-dogfood-files` in `plans/` are
  not listed: the overlay of agent-team ignores them (git-ignored run output).
- No date of generation, and the order is the order of the file names, so two
  runs write the same bytes.
- In `check-output.txt`, the 15 pages of F0 are the 13 pages with a status
  line and the two `README.md` pages. ADRs, plans and research notes have
  `header: legacy` in the first overlay until they are converted, and the
  item files have `header: legacy` there too, until the conversion step.
