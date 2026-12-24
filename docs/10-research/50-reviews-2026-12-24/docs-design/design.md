<!-- markdownlint-disable -->
# A portable, full-lifecycle layout for `docs/`: design

Date: 2026-12-24, second revision of the same day. Status: design, ready for
a team to plan from. Nothing is built and no repository was changed. It
replaces the proposal `../docs-lifecycle-design.md` and its tree. Section 18
records the owner's decisions and section 19 lists what changed.

Files of this design:

| File | Holds |
|---|---|
| `design.md` | this page |
| [layout.yaml](layout.yaml) | the layout as data: numbers, names, profiles, kinds, fields, check levels |
| [templates/](templates/README.md.txt) | one template for each kind of page, and the template of `docs/AGENTS.md` |
| [examples/](examples/README.md.txt) | for agent-team: the start page, `AGENTS.md`, two folder indexes, and the output of the check today |
| [questions.md](questions.md) | the owner's answers of the second round, and the 4 questions that are still open |

Facts about the three repositories were read on 2026-12-24: agent-team at
`4e78abfc`, shellwarden at `59248dd`, agent-memory at `77f2092`.

## 1. Intent

The owner's goal: "a full lifecycle design for the docs folder that is portable
across projects that include all aspects of the development lifcycle,
compliance-as-code, deployment, devops, etc. Maximize organization and grouping
with excellent use of the index number system."

Why it is needed:

- The three projects keep the same kinds of content at different places.
  agent-team has `90-decisions/` and numbered pages. shellwarden has `adr/`,
  `threat-model.md` and `spikes/`, with no numbers and no index. agent-memory
  has `superpowers/specs/` and `superpowers/plans/`. A person or an agent that
  knows one project must search in the next one.
- agent-team has no place for a threat model, a release procedure, a runbook
  or a control, no start page, and no file that tells an agent the rules of
  the folder. The security review of 2026-12-24 has no
  home in `docs/`.
- Lists are kept by hand and drift: the plan list in
  `docs/80-development/README.md` (19 entries) and the ADR table (40 rows with
  long "amended by" cells). The backlog index shows the cure: `make index`
  generates it and `make check` fails when it is stale.
- Agents read `docs/` at the start of each task. A fixed table of numbers and
  one generated index per folder let a persona say "read `docs/AGENTS.md`,
  then the start page, and follow your row", in each project.

The design is one table of numbers, one file of data that states it
([layout.yaml](layout.yaml)), one command that checks and maintains it
(`agent-team docs`), and library defaults so that each project of the owner
gets the same structure.

## 2. Goals, non-goals, anti-goals

Goals:

1. **Portable.** A number means the same area in each project. The threat
   model is at `55-security/` everywhere.
2. **Whole lifecycle.** Product, research, requirements, architecture, design,
   testing, security, compliance, privacy, delivery, operations, development
   process, user docs, decisions, roadmap, archive: each has one number.
3. **Scales down and up.** A tiny project has 4 files. A regulated service
   has all areas. A page keeps its path when the project grows: each area is
   a folder from the first day.
4. **Stable links.** A number is given once and never changes. A record has
   an ID and is linked by ID.
5. **Readable by agents and people.** One generated index per folder, fixed
   front matter, one read-first table by role, one generated `AGENTS.md` with
   the rules.
6. **Checked by a script.** Each rule of this page is a named check
   (section 13.3) or it is marked "not checked".
7. **One planned move, then none.** A project that has docs already moves
   them once, in one reviewed step with a tool. After that nothing moves.

Non-goals:

- Not a site generator and not a theme. The tree is plain Markdown that
  GitHub shows as it is.
- Not a home for the state of a team run. `.agent-team/` (lessons, task
  folders, sessions) stays as it is.
- No change to agent-team's item format, its ADR rules or its lesson files.
- Not a compliance program. Section 14 gives the options; it decides none.
- No conversion of existing pages before S2 is done (owner decisions 2 and
  6). The design says how the tool reads them until then, and what the
  conversion step does (section 11.4).

Anti-goals (things this design must not become):

- **No renumbering, ever, as routine work.** A layout that asks for moves when
  it grows costs more than it gives: the one adoption move of agent-team
  changes 619 references in 186 files (section 11.2). So each area is a folder
  from the start, and no rule of the layout makes a second move necessary.
- **No choice of form.** One way to place a thing. No "page or folder", no
  "flat or nested".
- **No second home for a fact.** The layout file holds the numbers. The index
  is generated. A framework's text stays in its catalog. A decision is in its
  ADR.
- **No mandatory empty folders.** A profile requires few areas. An area that
  a project does not need does not exist.
- **No date-dependent generated text.** An index that changes because a day
  passed fails CI with no change in the repository.
- **No copy of a standard.** arc42, Diátaxis, MADR and OSCAL are named where
  their parts go. They are not restated.

## 3. The number system

### 3.1 The area table

**Each numbered entry at the top level of `docs/` is a folder with a
`README.md`.** Only two files are at the top level: `README.md` (the start
page, number 00) and `AGENTS.md` (the rules for agents, section 10.1). So a
reader never has to ask "is it a page or a folder", an area can grow without a
move, and the start page lists areas only (owner decision 5).

The numbers are reserved by the layout. A project does not give them another
meaning. Profiles: **T** tiny, **S** standard, **R** regulated (section 3.5).
A letter means "required in this profile"; without it the area is optional.

| No. | Folder | Holds | Standard used | Required |
|---|---|---|---|---|
| 00 | `README.md` (a file) | Start page: the areas that exist, the profile, the read-first table | | T S R |
| 05 | `05-overview/` | Vision, scope, users, glossary | arc42 §1, §12 | T S R |
| 10 | `10-research/` | Dated notes, spikes, probes, prior art. A note records its day | | |
| 15 | `15-requirements/` | Requirements with IDs (`REQ-`), quality goals, constraints, use cases | ISO/IEC/IEEE 29148, EARS, arc42 §2, §10 | R |
| 20 | `20-architecture/` | The whole system: context, strategy, building blocks, runtime and deployment views, crosscutting concepts | arc42 §3–§8, C4 | S R: one folder of 20–49 |
| 30 | `30-design/` | One page for each component or topic, with `applies-to` and `impl` | | (same) |
| 40 | `40-interfaces/` | Commands, APIs, file formats and schemas that others rely on | | (same) |
| 50 | `50-testing/` | Test strategy, levels, quality gates, test data | | R |
| 55 | `55-security/` | Threat model, trust boundaries, secrets, supply chain, vulnerability handling, security reviews | STRIDE, SLSA, OpenSSF Scorecard | S R |
| 60 | `60-compliance/` | Scope, frameworks, controls (`CTL-`), mappings, evidence design, exceptions (`RISK-`), assessments | OSCAL, NIST SSDF | R |
| 65 | `65-data-privacy/` | Data inventory, classification, retention, privacy assessment | | when `personal-data: true` |
| 70 | `70-delivery/` | Build, CI, versions, release, environments, deployment, rollback | SemVer, Keep a Changelog, SLSA | S R |
| 75 | `75-operations/` | Runbooks, incident response, postmortems (`INC-`), observability, service levels, backup | SRE practice | when `hosted: true` |
| 80 | `80-development/` | How the team works: process, coding rules, tools, `specs/`, `plans/`, `backlog/` | | S R |
| 85 | `85-user-docs/` | Tutorials, how-to guides, reference, explanation | Diátaxis | |
| 90 | `90-decisions/` | ADRs, `NNNN-title.md` | MADR 4.0.0, or the project's template | T S R |
| 95 | `95-roadmap/` | Slices, milestones, order of work | | R |
| 99 | `99-archive/` | Retired pages, at their old relative path | | |

**The band 20–49** is architecture and design. Its default set is the three
folders above, and a project makes the ones it needs: `30-design/` alone is
enough for most. "One folder per component at the top level" was considered
and rejected as the default: the top level would differ in each project, and
the start page would grow with each component. A project with one very large
component may still add a folder for it at a free number of the band (25, 35,
45), as a project area in its overlay.

### 3.2 Grouping: what a first digit tells

The order is reading order, not strict time order.

| Numbers | Group | Question it answers |
|---|---|---|
| 00–19 | What and why | What is it, for whom, what was learned, what is required |
| 20–49 | How it is built | Architecture, component designs, interfaces |
| 50–69 | How it is assured | Testing, security, compliance, privacy |
| 70–79 | How it is shipped and run | Delivery, operations |
| 80–89 | How people work with it | Contributors (80), users (85) |
| 90–99 | The record | Decisions, roadmap, archive |

Free numbers for a project's own area are the ones that the table does not
use, inside the right group: 25, 35 or 45 for a build topic, 57 for an
assurance topic, 72 for a delivery topic, 87 for a people topic. A project
area is declared in the project's overlay of the layout file (section 13.2),
and the start page marks it "(project)".

### 3.3 Rules for numbers

1. **Top level: folders only.** A numbered entry at the top level is a folder
   with a `README.md`. A numbered page there is an error. Check N6.
2. **Reserved.** A top-level number of section 3.1 has its reserved name.
   Check N2.
3. **Nesting.** Inside a folder, pages step by 10 (`10-`, `20-`, …). Numbers
   are local to the folder: `55-security/10-…` and `70-delivery/10-…` are not
   related. A folder may hold numbered subfolders, one level deep
   (`75-operations/10-runbooks/`), plus one record folder below. Check N4.
4. **Gaps.** A new page between two pages takes the midpoint (15 between 10
   and 20, then 12 or 17). When no midpoint is left, the topic becomes a
   subfolder; nothing is renumbered. A removed page leaves a hole.
5. **A number is never reused and never changed.** Check N3 (twice in one
   folder), check N5 (reuse of a number that git history shows as removed),
   and `docs mv` refuses a move that changes the number of a page inside its
   folder. The one exception is the adoption of this layout by a project that
   has docs already (sections 11 and 12): those moves are made once, with
   `docs mv --adopt`.
6. **Record folders have no number** and hold only files named by ID or by
   date: `backlog/B-014.md`, `controls/CTL-012.md`,
   `plans/2026-12-21-governance-plan.md`, `reviews/2026-12-24-team-boundary.md`.
   ADRs keep `NNNN-title.md`, where the number is the ID. Check N4.
7. **No number in a title or in link text.** The file name carries the order.
   Text says "the threat model", not "55.10". Check F6 covers titles; link
   text is not checked.
8. **Support files** of a page (diagrams, example configs, spike code) go in
   a folder with the name of the page without `.md`, next to it:
   `10-windows-confinement.md` and `10-windows-confinement/`. The index does
   not list them.
9. **Data files** that a tool reads or writes (`frameworks.yaml`,
   `oscal/*.json`) are named in the layout for their area. Any other
   non-Markdown file outside a support folder fails N1.

### 3.4 File names

- Folder: `NN-kebab-case/` with a `README.md`. No other file is named
  `README.md`. `AGENTS.md` exists only at the root of `docs/`.
- Page: `NN-kebab-case.md`, inside a folder. ASCII lower case, digits and
  `-`. At most 50 characters. No date, no version, no status word.
- Dated file (plan, spec, review, assessment): `YYYY-MM-DD-slug.md`. A
  research note may be numbered (`10-herdr-baseline.md`, as agent-team does)
  or dated; one folder uses one form.
- Record: `<PREFIX>-<number>.md` (section 5).

### 3.5 Profiles

The profile is one line of the project's overlay. It decides which areas check
N7 requires. An area that is not required may exist. A profile can rise; that
adds folders and moves nothing.

| Profile | For | Required |
|---|---|---|
| `tiny` | a library, a small tool, a spike, a new project | `README.md`, `05-overview/`, `90-decisions/` |
| `standard` | a product with users and a team | tiny, plus one folder of 20–49, `55-security/`, `70-delivery/`, `80-development/` |
| `regulated` | a product under a framework, or a hosted service | standard, plus `15-requirements/`, `50-testing/`, `60-compliance/`, `95-roadmap/` |

Two switches add to any profile: `personal-data: true` requires 65, and
`hosted: true` requires 75.

A folder is valid with only its `README.md`. In a tiny project the overview
can be the hand-written part of `05-overview/README.md`, so the smallest
`docs/` has four files.

```text
tiny                       standard                    regulated
docs/                      docs/                       docs/
├── README.md              ├── README.md               all of standard, plus
├── AGENTS.md              ├── AGENTS.md               ├── 15-requirements/
├── 05-overview/           ├── 05-overview/            ├── 50-testing/
│   └── README.md          ├── 30-design/              ├── 60-compliance/
└── 90-decisions/          ├── 55-security/            └── 95-roadmap/
    └── README.md          ├── 70-delivery/
                           ├── 80-development/
                           └── 90-decisions/
```

### 3.6 Growth without moves

Each area is a folder from its first day, so no area ever changes its form. A
project grows by a new page at a new number, a new subfolder, or a new area.
The design has no page-to-folder move and no second form of the band.

## 4. The full tree

Profile regulated, hosted. `[gen]` is generated, `[rec]` is a record folder.

```text
docs/
├── README.md                                start page: areas, profile, read-first table
├── AGENTS.md                          [gen] the rules of this folder, for agents
├── 05-overview/
│   ├── 10-overview.md                       what it is, for whom, what it is not (arc42 §1)
│   ├── 20-users-and-stakeholders.md
│   └── 90-glossary.md                       one home for each term (arc42 §12)
├── 10-research/
│   ├── 10-<topic>.md   or   2026-12-15-<topic>.md
│   └── 10-<topic>/                          support files of the note
├── 15-requirements/
│   ├── 10-quality-goals.md                  measurable (arc42 §10)
│   ├── 20-constraints.md                    technical, legal, organizational (arc42 §2)
│   ├── 30-use-cases.md
│   ├── 40-requirements.md             [gen] index of the records
│   └── requirements/                  [rec] REQ-001.md …
├── 20-architecture/
│   ├── 10-context.md                        C4 level 1 (arc42 §3)
│   ├── 20-solution-strategy.md              arc42 §4
│   ├── 30-building-blocks.md                C4 levels 2 and 3 (arc42 §5)
│   ├── 40-runtime-views.md                  arc42 §6
│   ├── 50-deployment-view.md                arc42 §7
│   └── 60-crosscutting-concepts.md          arc42 §8
├── 30-design/                               one page per component, with applies-to
├── 40-interfaces/                           10-cli.md, 20-api.md, 30-file-formats.md
├── 50-testing/
│   ├── 10-strategy.md                       levels, and what each level proves
│   ├── 20-quality-gates.md                  lint, coverage, mutation targets, what CI refuses
│   └── 30-test-data-and-environments.md
├── 55-security/
│   ├── 10-threat-model.md                   assets, trust boundaries, threats, mitigations
│   ├── 20-secrets-and-tokens.md
│   ├── 30-supply-chain.md                   dependencies, pinning, SBOM, provenance
│   ├── 40-vulnerability-handling.md         report channel, triage, fix times, disclosure
│   ├── 60-risks.md                    [gen] index of risks/ (only with no area 60)
│   ├── reviews/                       [rec] 2026-12-24-team-boundary.md …
│   └── risks/                         [rec] RISK-001.md … (only with no area 60)
├── 60-compliance/
│   ├── 10-scope-and-frameworks.md           frameworks, versions, system boundary
│   ├── frameworks.yaml                      pinned catalogs and profiles: URL, version, hash
│   ├── 20-mappings/                   [gen] one matrix per framework
│   ├── 30-evidence.md                       kinds, storage, retention, how to verify
│   ├── 50-controls.md                 [gen] index of the controls
│   ├── 60-exceptions.md               [gen] index of the exceptions
│   ├── controls/                      [rec] CTL-001.md …
│   ├── exceptions/                    [rec] RISK-001.md … each with an expiry date
│   ├── assessments/                   [rec] 2027-03-01-<name>.md …
│   └── oscal/                         [gen] only if the owner chooses an OSCAL level (section 14)
├── 65-data-privacy/                         10-data-inventory.md, 20-classification-and-retention.md, 30-privacy-assessment.md
├── 70-delivery/
│   ├── 10-build.md                          toolchain, reproducible build, make targets
│   ├── 20-ci.md                             jobs, what each proves, where each runs
│   ├── 30-versioning-and-release.md         SemVer, changelog, release procedure, signing
│   ├── 40-environments.md
│   ├── 50-deployment.md
│   └── 60-rollback.md
├── 75-operations/
│   ├── 10-runbooks/                         10-<symptom-or-task>.md …
│   ├── 20-incidents/
│   │   ├── 10-response-procedure.md         severity levels, roles, communication
│   │   ├── 20-postmortems.md          [gen] index
│   │   └── postmortems/               [rec] INC-2027-01-14-1.md …
│   ├── 30-observability.md
│   ├── 40-service-levels.md                 SLIs, SLOs, error budget
│   └── 50-backup-and-recovery.md            RPO, RTO, restore test and its date
├── 80-development/
│   ├── 10-<process-or-tool>.md …
│   ├── 40-backlog.md                  [gen] index of the items
│   ├── backlog/                       [rec] B-001.md …, done/, closed/
│   ├── specs/                         [rec] 2026-12-23-<slug>-design.md
│   └── plans/                         [rec] 2026-12-21-<slug>-plan.md
├── 85-user-docs/                            10-tutorials/, 20-how-to/, 30-reference/, 40-explanation/ (Diátaxis)
├── 90-decisions/                            0001-<title>.md …; README.md holds the generated ADR table
├── 95-roadmap/                              10-roadmap.md
└── 99-archive/
```

Each folder also has its `README.md`; the tree leaves them out.

## 5. Records and IDs

A page has a path. A record has an ID. The two are never mixed: a record may
move between folders (a backlog item goes to `done/`), so it is named by ID.

| Prefix | Record | Folder | ID pattern | Linked by |
|---|---|---|---|---|
| ADR `NNNN` | decision | `90-decisions/` | 4 digits, next free number | relative link |
| `B-` | backlog item | `80-development/backlog/` (`done/`, `closed/`) | agent-team's pattern, 3 or more digits | ID in a code span |
| `REQ-` | requirement | `15-requirements/requirements/` | `REQ-001` … | ID in a code span |
| `CTL-` | control | `60-compliance/controls/` | `CTL-001` … | ID in a code span |
| `RISK-` | risk or accepted exception | `60-compliance/exceptions/`, or `55-security/risks/` when there is no area 60 | `RISK-001` … | ID in a code span |
| `INC-` | incident and its postmortem | `75-operations/20-incidents/postmortems/` | `INC-YYYY-MM-DD-n` | ID in a code span |

Rules:

- An ID is given once and never reused, also after the record is closed. A new
  ID is the next number above the highest that exists. agent-team's rule for
  `B-` (the highest on `origin/main` and on each `task/*` branch) stays with
  its command; `docs new` gives out the other prefixes from the working tree.
- A record folder has a generated index page in its parent, named in the
  layout (`40-backlog.md`, `50-controls.md`). A dated record folder with no
  index page (`plans/`, `specs/`, `reviews/`) is listed in the `README.md` of
  its parent.
- A backlog item has YAML front matter like each other record (owner
  decision 10, [template](templates/item.md.txt)): the eight field lines become
  the fields `kind`, `priority`, `status`, `target`, `recurring`, `source`,
  `seen` and `closed`, plus `id`. The title and the three sections stay. An
  item has no `summary` and no `owner`: its title is its summary. The values
  of `kind` and `target` are the project's and live in its overlay.
- The other rules of an item stay where they are (`60-backlog-and-indexes.md`,
  the tests in `internal/resolve`, `make index`): the folder that matches the
  status, merges, the form of `closed`, the ban on relative links, the
  waiting lessons, the index. The layout marks the kind `item` as `external`
  for these; F0 to F6 and T1 of the docs tool apply to it.

## 6. Index pages

### 6.1 Rules

- Each numbered folder has a `README.md`: a hand-written introduction (what
  the folder is for and what is not in it, at most 15 lines), then one
  generated block between two marker lines:

  ```text
  <!-- docs-index begin: generated by agent-team docs index, do not edit -->
  <!-- docs-index end -->
  ```

- `docs index` writes the block. `docs check` (I2) compares it with a new
  generation and names the command to run. A merge conflict in a block is
  solved by a new run, never by hand.
- The block has no time stamp, no count that changes with each record, and no
  text that depends on today's date. The order is the order of the file
  names. Two runs give the same bytes. A `|` in a title becomes `\|`. The
  block passes markdownlint with agent-team's configuration (MD013 and MD060
  off).
- A page is in exactly one index: the `README.md` of its folder. Each
  `README.md` is reached from the start page through the folder rows. So N1
  and I2 together mean "no orphan page"; there is no separate orphan check.

### 6.2 The format of a folder index

The block holds these sections, in this order. A section with no entry is
left out.

1. `## Pages`: one row for each page with a state other than `superseded` and
   `archived`. Columns: `Page` (the title, linked), `State`, `Built` (only in
   areas with `show-impl`: `impl` and the slices, for example
   `partial (S1, S3)`), `Owner`, `Summary`. A field that a page does not have
   shows `—`.
2. `## Folders`: one row for each numbered subfolder: its title (linked to its
   `README.md`), and the summary of that `README.md`.
3. `## Records`: one row for each record folder: the folder, the kind, and a
   link to its index page. For a dated record folder with no index page, a
   subsection `### <Folder name>` follows with one row for each file: date,
   title (linked), state.
4. `## Superseded and archived`: `Page`, `State`, `Replaced by` (linked).

Examples: the index of agent-team's
[30-design](examples/agent-team-30-design-README.md.txt) and
[80-development](examples/agent-team-80-development-README.md.txt).

### 6.3 The format of the start page

`docs/README.md` has the same two parts. Its block holds:

1. One line: the profile.
2. `## Areas`: one row for each area that exists: `No.`, `Area`, `Entry`
   (link to the folder's `README.md`), `Holds` (the text of the layout, or
   the summary of the folder's `README.md` when it has one). Project areas
   are marked "(project)". There is no list of pages: no page is at the top
   level.
3. `## Read first`: the role table of section 10.2, built from `roles` in the
   layout. An area that does not exist is left out of a cell; a role with no
   area left is left out.

The hand-written part links `AGENTS.md`. Example:
[agent-team's start page](examples/agent-team-docs-README.md.txt).

### 6.4 Generated index pages of records

| Page | From | Columns |
|---|---|---|
| `90-decisions/README.md` (block) | the ADR files | `ADR`, `Title`, `Link`, `Status` (the four columns of agent-team today). `Status` is the `status` of the ADR, followed by "superseded by" from `superseded-by`, and by "amended by ADR NNNN (part)" for each newer ADR whose `amends` names it. So no one edits an old row or an old ADR by hand |
| `15-requirements/40-requirements.md` | `REQ-` files | ID, title, type, priority, state, verification |
| `60-compliance/50-controls.md` | `CTL-` files | ID, title, state, owner, checks, frameworks |
| `60-compliance/60-exceptions.md`, `55-security/60-risks.md` | `RISK-` files | ID, title, state, treatment, expires |
| `75-operations/20-incidents/20-postmortems.md` | `INC-` files | ID, title, severity, state |
| `80-development/40-backlog.md` | item files | unchanged; `make index` writes it |

A generated index page is a whole file: a title, front matter written by the
tool, one line that names the command, then the tables.

## 7. Front matter

### 7.1 Form

YAML front matter is the first thing in the file, between two `---` lines.
The title is the first line below it, as one `# ` heading.

```markdown
---
summary: How a session starts each member and what each process may read.
status: active
owner: lead
applies-to: [internal/session, internal/claude, internal/herdr]
impl: partial
slices: [S1]
built: [agent-team build, the lock file]
not-yet: [agent-team update, extension libraries]
---
# Session start
```

There is **no `title` field**. The heading is the title. Reason: markdownlint
reads a `title:` key of the front matter as the first heading, so a page with
both fails its single-title rule (MD025). *From memory, not verified against
the markdownlint version of agent-team; slice D4 verifies it.* GitHub shows
front matter as a small table above the page (*from memory*).

### 7.2 Fields

The full list with types is in `fields` of [layout.yaml](layout.yaml). Which
fields a kind requires is in `kinds`.

| Field | Required for | Value |
|---|---|---|
| `summary` | all | one line, at most 120 characters. The index shows it |
| `status` | all | the state of the document. The values depend on the kind (section 8) |
| `owner` | all except ADR | a role of the `owners` list (`owner`, `lead`, `developer`, `reviewer`, `security`, `operations`, `steward`; a project may add). A role, not a person, so the value survives a change of people |
| `last-reviewed` | pages in 55, 60, 65, 75; runbooks; controls | `YYYY-MM-DD`. Check F3 warns after the interval of the area (180 days; runbooks 90). Not required elsewhere, where it would only make noise |
| `applies-to` | runbooks; optional elsewhere | list of paths or globs from the root of the repository. Check F4. Used by `docs check --stale` |
| `impl` | pages in `30-design/` | `designed`, `partial`, `implemented`, `n/a`: how much of the design is built |
| `slices`, `built`, `not-yet` | optional, with `impl` | lists of short texts. Together with `impl` they are agent-team's status line as data |
| `supersedes`, `superseded-by` | when used | list of paths from the root, or record IDs |
| `amends` | ADR, when used | list of `{adr: <file name>, part: <which part>}`, or file names |
| `id` | `CTL-`, `REQ-`, `RISK-`, `INC-` records | equals the file name without `.md` |
| `date` | ADR, research note, plan, spec, review | `YYYY-MM-DD`; equals the date of a dated file name |
| `decisions`, `items`, `requirements`, `risks`, `slice` | plans, specs, controls, optional | lists of IDs; a slice name of the roadmap |
| `type`, `priority`, `verification`, `source` | requirements | fixed sets, see the layout |
| `likelihood`, `impact`, `treatment`, `approved-by`, `expires` | risks | fixed sets; `approved-by` and `expires` are required when the status is `accepted` |
| `severity`, `started`, `resolved` | incidents | `sev1` to `sev4`; UTC date and time |
| `kind`, `priority`, `target`, `recurring`, `seen`, `closed` | backlog items | the values of agent-team's item design; `priority` is `P0` to `P3` for an item |
| `maps-to`, `checks`, `evidence` | controls | section 14 |

Two things were both called "status": the state of the document and how much
of the design is built. They are two fields, `status` and `impl`.

### 7.3 Validation

Check F1 refuses, with the path and the line:

- front matter that does not parse, or that is not a YAML mapping;
- a required field that is missing or empty;
- a key that is not in `fields` (a key that starts with `x-` is allowed, for a
  project's own data);
- a value that is not in its fixed set, a date that is not `YYYY-MM-DD`, a
  summary with more than 120 characters or with a line break;
- a value that still holds a template placeholder (`<` … `>`).

F5 refuses an `id` or `date` that differs from the file name, and an ID in two
files. F6 refuses a page whose first line below the front matter is not a
`# ` title, a second `# ` title, a title that starts with a number, and a
record title that does not start with `<ID>: `.

### 7.4 Pages with no front matter (unconverted pages)

Owner decision 2: the conversion of existing pages is a later step of its own.
Until then the layout of the project has `front-matter: optional`, and the
tool reads a page with no front matter by the `legacy` rules of the layout:

| What the tool finds | What it takes |
|---|---|
| `> **Status:** …` on line 3 (agent-team) | `status: active`. `impl` from the first words: `Designed` → `designed`, `Partly implemented` → `partial`, `Implemented` → `implemented`, `Draft` → `designed` and `status: draft`, any other text → `n/a`. `slices` from the names in parentheses |
| no status line (a `README.md`, a research note) | `status: active`, `impl` absent |
| an ADR with `- Status: X` or `Status: x.` and `- Date:` | the status word in lower case, the date; the full status text for the ADR table |
| `owner`, `summary`, each other field | absent. The index shows `—` |

Rules while `front-matter` is `optional`:

- F0 is one `info` line with the number of pages that have no front matter.
  It is not an error.
- A page **with** front matter is checked in full (F1 to F6). So each new page
  can use front matter from the day the tool reads it, and the number of F0
  only goes down.
- A page must not have both a front matter `status` and a status line: F1
  refuses it ("two homes of the status").
- A kind whose header is not converted yet has `header: legacy` in the
  overlay. F0 does not count it. agent-team sets this for ADRs, plans and
  research notes until its conversion step.
- The conversion step (section 11.4) gives front matter to each page and
  each record, removes the `header: legacy` lines and sets
  `front-matter: required`. From then on F0 is an error for each page. Owner
  decisions 7 and 10: nothing keeps a legacy header for good, also not the
  item files of the backlog.

## 8. Document states and superseding

States of a page (kinds `page`, `index`, `runbook`, `control`, `requirement`):

| State | Meaning | Rules |
|---|---|---|
| `draft` | Being written. Not a basis for work | May have open questions. The index shows the state |
| `active` | The present truth. Kept correct with the code | The state of an unconverted page |
| `superseded` | Replaced. Kept for history | Has `superseded-by`. The first line below the title is a banner that the writer adds: `> Superseded by [title](path).` Check F2 |
| `archived` | No longer true and not replaced | Stays in place, or moves to `99-archive/` |

States of records, each a fixed set in the layout:

| Kind | States |
|---|---|
| ADR | `proposed`, `accepted`, `rejected`, `deprecated`, `superseded` (MADR's set) |
| Plan | `draft`, `approved`, `in-work`, `done`, `dropped` |
| Spec | `draft`, `approved`, `superseded` |
| Risk | `open`, `mitigated`, `accepted`, `closed` |
| Incident | `open`, `resolved`, `reviewed` |
| Research note, review, assessment | `active`, `superseded` (a note records its day; a later note corrects it by a link in both directions) |
| Backlog item | agent-team's seven statuses, unchanged |

Superseding:

- **It never renumbers.** The new page takes a new number (a midpoint or the
  next step). The old page keeps its path, so each old link opens a page that
  says where to go.
- `superseded-by` of the old page and `supersedes` of the new page name each
  other. F2 refuses one without the other, a missing target and a cycle.
- L3 warns when an active page links a superseded or archived page and the
  line does not say "superseded", "history" or "archived".
- An accepted ADR does not change. A new ADR supersedes it (the old ADR gets
  `status: superseded` and `superseded-by`, nothing else) or amends it (the
  old ADR is not touched; the ADR table shows "amended by", section 6.4).
  Check L4.
- **Archive** is `docs mv <page> 99-archive/<old relative path>`. Use it for a
  whole retired area. A single superseded page is cheaper left in place.

## 9. Links

| From | To | Form | Check |
|---|---|---|---|
| Page | page | relative link | L1: the file and the anchor exist |
| Page | ADR | relative link to the ADR file | L1 |
| Page | record that can move (`B-`, `REQ-`, `CTL-`, `RISK-`, `INC-`) | the ID in a code span | L2: the ID names a file |
| Record that moves between folders | anything | an ID, or a path from the root, in a code span; no relative link (agent-team's rule for items) | L2. The checks of an item file stay with the item tests |
| ADR | older ADRs | `supersedes`, `amends` (before the conversion: the `- Supersedes:` and `- Amends:` lines) | L4 |
| Plan, spec | ADRs, items, requirements, slice | `decisions`, `items`, `requirements`, `slice` | L2; the slice is not checked |
| Control | requirements, risks, framework controls | `requirements`, `risks`, `maps-to` | L2; C1 |
| Risk, incident | items and controls | IDs in the text of `Treatment` and `Actions` | L2 |
| Commit or task | items | `Closes:` (existing `scripts/check-closes.sh`) | existing |

Rules:

1. The chain is: requirement or threat → decision → spec and plan → items and
   commits → control and test → evidence. Each step names the step before it
   by ID or link.
2. A decision is written in one place. A page states it in the present tense
   and links the ADR for the reasons.
3. Dated records (ADRs, plans, research notes, reviews) keep the words of
   their day. L2 does not read them for dangling IDs, as agent-team's check
   does not today. L1 does read them.
4. Back-links are not written by hand and are not generated in the first
   slices. A later slice may add a "Referenced by" column to the record
   indexes; it is not part of this design's slice plan.
5. Codes of owner decisions that have no ADR (GV-9, D23) are outside this
   design. Not checked.

## 10. How agents learn the layout

Two files at the root of `docs/` serve agents, and they do not repeat each
other:

| File | Holds | Written by |
|---|---|---|
| `docs/AGENTS.md` | The **rules**: where each kind of page goes, numbers and names, front matter, states and superseding, the commands to add, move and retire a page, what is generated and must not be edited, the checks to run before a commit | generated, whole file |
| `docs/README.md` | The **map**: the areas that exist, with links, and the read-first table by role | introduction by hand; the block generated |

`AGENTS.md` says "read `README.md` and follow the row of your role"; it does
not carry the role table. `README.md` links `AGENTS.md`; it does not carry the
rules.

### 10.1 `docs/AGENTS.md`

- **Where.** `docs/AGENTS.md`, next to the start page. It is short (the
  library default gives about 80 lines for agent-team), so an agent can read
  it at each session start.
- **Generated, so it cannot drift.** `agent-team docs index` writes the whole
  file from the library template [templates/AGENTS.md](templates/AGENTS.md.txt)
  and the layout in effect: the profile, the table of the areas that exist,
  the record kinds with their name patterns, the reserved areas that do not
  exist, the owners, the kinds of `docs new`. Check **A1** fails when the file
  is missing or differs from a new generation, and names the command. A
  project changes the text by its own template of the same name or by its
  overlay, never by an edit of the file. Example:
  [agent-team's file](examples/agent-team-docs-AGENTS.md.txt).
- **How an agent finds it.** Three pointers, each one line:
  1. The start page links it.
  2. The root instruction file of the repository names it, with one sentence
     and not with an `@` import (owner decision 11). agent-team,
     shellwarden and agent-memory have a root `CLAUDE.md` and no root
     `AGENTS.md` (checked 2026-12-24). The line there is: "Before you read or
     change `docs/`, read `docs/AGENTS.md` and follow it." A project that has
     a root `AGENTS.md` gets the same line there. A1 warns when neither root
     file names `docs/AGENTS.md`.
  3. The prompt fragment of the core library (section 13.2) says the same to
     each team member.
- **What is not verified.** `AGENTS.md` is a convention that several coding
  agents read, and the file nearest to the edited file applies (*from
  memory*). Claude Code reads `CLAUDE.md`; that it does not read `AGENTS.md`
  by itself, and that a line `@docs/AGENTS.md` in `CLAUDE.md` imports the
  file into each session, are *from memory and not verified against the
  Claude Code version in use*. So the design does not rely on any automatic
  pickup: the pointers above are plain sentences. The import line was
  considered and not chosen (owner decision 11): it would put about 80 lines
  in each prompt, and it rests on a feature that was not verified.
- **agent-team's own rules.** `.claude/rules/docs.md` (applied to
  `docs/**/*.md`) keeps the rules that are agent-team's own (writing style,
  no reference to other projects) and points to `docs/AGENTS.md` for the
  layout. Its sections on layout, status line and ADRs are removed in the
  conversion step, so each rule has one home.
- **A thing for the plan to check.** The personas of the core library deny
  `Edit` of `AGENTS.md` in the team's work folder (`library/personas/*.yaml`).
  The plan confirms that this does not match `docs/AGENTS.md` in a worktree,
  or that it is harmless there because the file is written by the command.

### 10.2 The read-first table

The start page carries this table (built from `roles` in the layout, with
links, and only the areas that exist).

| Role | Reads first | Then, for the task | Keeps up to date |
|---|---|---|---|
| Orchestrator | 05, 95, 80 | the plan of the task | roadmap, backlog index |
| Lead | 05, 95, 80, 90 | pages whose `applies-to` matches the task; the plan; 55 | plans, items, ADRs, `impl` of pages |
| Developer | 30, 40, 80, 50 | the plan; pages whose `applies-to` matches the change; the ADRs they link | the pages that the change makes stale, in the same branch |
| Reviewer | 80, 50, 30 | the plan; 55 and 60 when the diff touches a path that a control names | review files only |
| Security reviewer | 55, 60, 65 | the design pages of the boundary under attack | findings; proposes `RISK-` and `B-` |
| Process steward | 80, 90 | backlog, lessons | 80, backlog |
| Release and operations | 70, 75, 60 | 55 | runbooks, postmortems |
| New person | 05, 85, 20, 30 | | |

`docs check --stale <base>` is the second entry for an agent: for a diff it
prints each page whose `applies-to` matches a changed path and that the diff
did not touch. The lead puts the list in the brief. The reviewer checks that
each page was updated or was still correct.

## 11. How agent-team adopts it: 8 moves, in the conversion step

Owner decision 5 replaces decision 1: each numbered top-level entry is a
folder, so agent-team's eight top-level pages move. Owner decision 6: the tool
work starts after S2. So the moves happen after S2, in the conversion step
(slice D5), together with the conversion to front matter.

### 11.1 The moves

| No. | Old path | New path |
|---|---|---|
| 1 | `docs/05-overview.md` | `docs/05-overview/10-overview.md` |
| 2 | `docs/20-config-generator.md` | `docs/30-design/10-config-generator.md` |
| 3 | `docs/25-tool-sources.md` | `docs/30-design/20-tool-sources.md` |
| 4 | `docs/30-team-workflow.md` | `docs/30-design/30-team-workflow.md` |
| 5 | `docs/35-member-messages.md` | `docs/30-design/40-member-messages.md` |
| 6 | `docs/40-orchestrator.md` | `docs/30-design/50-orchestrator.md` |
| 7 | `docs/45-parallel-developers.md` | `docs/30-design/60-parallel-developers.md` |
| 8 | `docs/95-roadmap.md` | `docs/95-roadmap/10-roadmap.md` |

**8 moves.** All six design pages go to `30-design/`, in their present order,
at the step of 10. None is an architecture page of the whole system or a pure
interface page, so `20-architecture/` and `40-interfaces/` are not created
now. The file names keep their words, so a search for `config-generator.md`
still finds the page.

What is added (no move):

| Path | Content |
|---|---|
| `docs/README.md`, `docs/AGENTS.md` | the start page; the generated rules |
| `docs/05-overview/README.md`, `docs/30-design/README.md`, `docs/95-roadmap/README.md`, `docs/10-research/README.md` | folder indexes |
| `docs/55-security/` | `README.md`, `10-threat-model.md` (the team boundary; sources: ADR 0044 and the security review of 2026-12-24), `20-secrets-and-tokens.md` |
| `docs/70-delivery/` | `README.md`, `10-build-and-ci.md` (make targets, hybrid CI), `20-landing-and-release.md` (landing, push policy, versions) |

What stays: `docs/10-research/` (4 notes), `docs/80-development/` with its
pages, `backlog/` and `plans/`, and `docs/90-decisions/` (40 ADRs, 0001 to
0051). `80-development/README.md` and `90-decisions/README.md` get the
markers, and their hand-kept lists go. Areas 15, 20, 40, 50, 60, 65, 75, 85
and 99 are not created.

### 11.2 Every reference that must change

Found with `git grep` for the eight file names in the tracked files of
agent-team at `4e78abfc`: **619 references in 186 files**.

| Page | References |
|---|---|
| `05-overview.md` | 8 |
| `20-config-generator.md` | 220 |
| `25-tool-sources.md` | 37 |
| `30-team-workflow.md` | 148 |
| `35-member-messages.md` | 52 |
| `40-orchestrator.md` | 128 |
| `45-parallel-developers.md` | 11 |
| `95-roadmap.md` | 15 |

| Where | References | Files | Note |
|---|---|---|---|
| The eight pages themselves | 120 | 8 | links to each other. Also about 355 relative links **from** these pages to other files (`90-decisions/…`, `80-development/…`, `../README.md`) gain one `../`, because the pages go one level down |
| `docs/80-development/plans/` | 213 | 15 | dated records; see below |
| `docs/90-decisions/` | 91 | 39 | 38 ADRs and the index `README.md`; see below |
| `docs/80-development/backlog/` (item files) | 67 | 52 | paths from the root in code spans, as the item format requires |
| `.agent-team/feedback/` (lessons, hand-off) | 54 | 50 | |
| `docs/80-development/` pages | 20 | 4 | `10-static-analysis.md`, `50-process-feedback.md`, `60-backlog-and-indexes.md`, and the generated `40-backlog.md` (from the `Source` lines of items; `make index` writes it again) |
| `CLAUDE.md` | 18 | 1 | the package map and the text above it (15 name `docs/20-config-generator.md`) |
| Go test files | 14 | 10 | `cmd/agent-team/taskcheck_test.go` (2), `internal/claude/hook_test.go` (1), `internal/resolve/backlogrefs_test.go` (1), `denyrules_test.go` (2), `generalcore_test.go` (2), `generatedtext_test.go` (1), `ownpersonas_test.go` (1), `persona_test.go` (1), `internal/taskfile/pages_test.go` (2), `internal/tools/docsstatus_test.go` (1) |
| `README.md` of the repository | 10 | 1 | |
| `docs/10-research/` | 6 | 3 | dated records |
| `.claude/rules/` | 6 | 3 | `docs.md` (4), `quality.md` (1), `workflow.md` (1) |
| `library/`, `.agent-team/fragments/`, `.agent-team/personas/`, `Makefile`, `scripts/`, `.github/`, non-test Go code | 0 | 0 | no change. The persona fragments name no docs page |

Things a plan must know:

- **Tests that read page text.** `internal/taskfile/pages_test.go` and
  `cmd/agent-team/taskcheck_test.go` open `docs/30-team-workflow.md` and
  `docs/20-config-generator.md` by path and compare their text with the code.
  `backlogrefs_test.go` names `docs/40-orchestrator.md` as the page whose
  `I-12` is no lesson. `docsstatus_test.go` has the case
  `docs/20-config-generator.md`. All are plain path strings that `docs mv`
  rewrites; `make test` proves it.
- **Anchors do not change.** The headings of the pages stay, so
  `#64-the-backlog-in-the-work-of-the-team` and the like still resolve.
- **Dated records** (plans, ADRs, research notes: 310 references) keep the
  words of their day, and agent-team's ADR rule allows one change: "when the
  target of a link is moved, you may point the link at a new target, with a
  note". The move commit rewrites the links and adds one dated line to
  `## Notes` of each ADR that it touched. Plans and research notes get the
  links only.
- **Tests with fixed docs paths.** `internal/tools/docs_test.go` has the
  constants `decisionsDir`, `plansDir`, `backlogDir`, `researchDir`; none of
  these folders moves. `statusExempt` exempts by these prefixes and by
  `README.md`, so the moved pages still need their status line until the
  front matter commit, and they have it.
- **The package map of `CLAUDE.md`** is read by `checkPackageMap`, which
  checks package names, not page paths. The rewritten paths pass.
- **`lychee.toml`** excludes two paths under `internal/tools`; no change.
- **Not in the count:** files that git does not track (the 6 plan reports,
  session folders, worktrees of the live team). Open task branches hold their
  own copies of the old paths; see the timing below.

### 11.3 The overlay of agent-team

First overlay, from slice D1 until the conversion step:

```yaml
profile: standard
front-matter: optional
ignore:
  - docs/80-development/plans/*-report.md          # git-ignored run reports
  - docs/80-development/plans/*-dogfood-files/**   # git-ignored run output
kinds:
  adr: {header: legacy, sections: [Decision, Rejected alternatives, Rationale, Related]}
  plan: {header: legacy, sections: []}
  research: {header: legacy}
  item: {header: legacy}
checks: {N6: warning, N7: warning, A1: off}
```

With all checks at their default level it prints the 16 errors of
[examples/check-output.txt](examples/check-output.txt). After the conversion
step the overlay is:

```yaml
profile: standard
ignore:
  - docs/80-development/plans/*-report.md
  - docs/80-development/plans/*-dogfood-files/**
kinds:
  adr: {sections: [Decision, Rejected alternatives, Rationale, Related]}
  item:
    values:
      kind: [safety, bug, process, tooling, docs, decision, feature, refactor]
      target: [governance, process-changes, subfolders]   # and the rest of today's list
```

### 11.4 The conversion step: order, commits, timing

Owner decisions 2, 7 and 10: every page and every record of agent-team gets
YAML front matter: the 40 ADRs, the 19 plans, the 4 research notes and the
235 item files of the backlog (205 live, 21 done, 9 closed). The lesson files
in `.agent-team/feedback/` are not in `docs/` and are not part of this.

The step is one task with four commits that land together:

| Commit | Content | Size | Why its own commit |
|---|---|---|---|
| 1. Moves | The 8 moves with `docs mv --adopt`, the 4 new folder indexes, the rewritten references, the ADR notes, the indexes. **No other text changes** | 8 renames; 619 references in 186 files; about 355 links inside the moved pages | Git shows each file as a rename, and a reviewer can check the commit by running the same 8 commands again and comparing |
| 2. Pages to front matter | The 13 pages with a status line and the `README.md` pages: `impl`, `slices`, `built`, `not-yet` from the status line; `summary` and `owner` written; the status line removed. `checkStatusLines`, `statusExempt` and `TestStatusExempt` removed. The generator of `40-backlog.md` writes front matter in place of its status line. `.claude/rules/docs.md` rewritten | about 20 files and the tests | Needs judgement (summaries, owners), so it needs a real review |
| 3. Records to front matter | 40 ADRs, 19 plans, 4 research notes (rules below). `checkADRIndex` removed; the ADR table is generated | 63 files and the tests | Mechanical for the most part; a script does it and the reviewer checks the script and a sample |
| 4. Items to front matter | The 235 item files; the item parser and its tests; section 3 of `60-backlog-and-indexes.md`; the prompts that describe an item (section 11.5). Then `front-matter: required`, N6 and N7 at `error`, A1 on | 235 files, 4 test files, 1 design page | The parser and every file it reads must change together, or `make test` fails |

Should the moves and the front matter share one commit? **No.** A file that
is renamed and rewritten in one commit is no longer seen as a rename by git,
`git log --follow` and blame lose the history, and a reviewer cannot tell a
moved line from a changed line. The 8 moves **do** share one commit with each
other: each move rewrites links in the other seven pages, so eight commits
would touch the same files eight times.

All four commits land in **one landing**, at a moment when no task branch is
open: each open branch that touches `docs/`, a lesson or an item would
conflict with commit 1. After S2 and between two tasks is such a moment. The
live dogfood team must restart after it, because the paths in its briefs and
prompts are old.

**How a record is converted.**

| Record | Header today | Front matter |
|---|---|---|
| ADR | `- Status: Accepted`, or `Accepted; amended by [ADR …](…) (<part>), …`, or `Superseded by [ADR …](…)`; `- Date:`; `- Supersedes:`; `- Amends: [ADR …](…) (<part>)` | `status: accepted` or `superseded`; `date`; `summary` (one line, written at the conversion); `supersedes: [<file>]`; `superseded-by: [<file>]`; `amends:` a list of `{adr: <file>, part: <text>}`. **No "amended by" on the old ADR**: the ADR table derives it from the `amends` of the newer ADRs, with the part |
| Plan | `Date: … Branch: … The item is …` in a first paragraph; older plans differ | `date`, `status` (`done` for a plan whose task landed, else the true state; the task decides each of the 19 from the roadmap and the backlog), `owner: lead`, `summary`, `items` |
| Backlog item | the 8 lines `- Kind:` to `- Closed:` below the title | `id`, `kind`, `priority`, `status`, `target`, `recurring` (`yes`/`no` → `true`/`false`), `source`, `seen`, `closed`, with the same values. Title and sections unchanged. A script converts all 235; a test of the task compares each value before and after |
| Research note | `Research date: …` or `Probe date: …` in the first paragraph | `date`, `status: active`, `owner`, `summary`. The text of the note does not change |

This changes agent-team's ADR rules in one point, for the better: today a new
ADR that amends an old one must edit the status line of the old ADR and its
row in the index in the same commit. After the conversion the old ADR is not
touched by an amendment, and only a superseded ADR gets `status: superseded`
and `superseded-by`. The decision text of no ADR changes in the conversion.
This rule change needs an ADR of its own in agent-team; the task writes it.

### 11.5 What the tool touches in agent-team's own checks

| Existing thing | Fact | Consequence |
|---|---|---|
| `checkStatusLines` in `internal/tools/docs_test.go` | Requires `# title`, a blank line, then `> **Status:** ` on line 3 for each page of `docs/` that `statusExempt` does not exempt. `README.md` pages are exempt | A page that starts with `---` fails it. Slice D4 changes the test: a page with front matter that has `status` passes. Commit 2 of the conversion removes it |
| `TestStatusExempt` in `docsstatus_test.go` | 12 cases of `statusExempt` | Removed in commit 2 |
| `checkPagesLinked` (orphan pages) | Each page except a `README.md` needs a link from another file | The generated indexes link each page, so new and moved pages pass |
| `checkADRIndex` | Reads the rows of the ADR table | Passes while the table keeps its four columns; removed in commit 3, when I2 takes over |
| `checkPackageMap` | Reads the package table of `CLAUDE.md` | Unchanged. `applies-to` may replace the table later; not in this plan |
| `make index` and `TestMakeIndexTarget` | The target runs exactly two tests of `internal/resolve` with `AGENT_TEAM_UPDATE_GOLDEN=1`; the test fails when the command changes | The docs index gets its own target `make docs-index`, and `make check` gets `docs-check`. Joining them into `make index` needs a change of that test; the plan of D1 decides |
| `backlogindex_test.go` | The backlog index starts with a fixed status line, and its rows come from the item fields | Commit 2 changes the generated head to front matter. Commit 4: the rows do not change, because the values do not; an unchanged golden file proves it |
| `backlogitem_test.go` (the item parser: `parseItem`, `readItemField`, `itemFields`, `checkItemClosed`, `checkItemLinks`, `readBacklog`) | Reads the title, then the 8 field lines in order, then the 3 sections | Commit 4: `readItemField` and the field-order rule are replaced by a read of the front matter; the checks of values, folder, `closed`, sections, links and merges stay |
| `backlog_test.go` | The cases of the parser, as item texts | Commit 4: each case text is rewritten in the new form; the cases for a misordered or repeated field and for a space at an end change or go, because YAML has no field order and its own syntax errors |
| `backlogdesign_test.go` | Compares the tables of `60-backlog-and-indexes.md` (fields, values) with the constants of the parser | Commit 4: section 3 of that page is rewritten (layout, field table); the value tables stay. The values of `kind` and `target` get one home; the plan chooses the overlay or the constants, and the test compares the other with it |
| `lessonwaits_test.go`, `lessonindex_test.go` | Use the status and the merges of items (waiting lessons, merged `Home`, the `Waits on` column) | No change of their own expected; they follow the parser. The plan confirms it |
| `backlogrefs_test.go`, `idfolders_test.go` | Read IDs and folders, not fields | No change |
| `scripts/check-closes.sh`, `scripts_closes_test.go` | Compare the `Closes:` line with the file names in `done/` and `closed/`; the test writes items as `# item` | No change |
| Prompts that describe how to write an item: `.agent-team/personas/lead-trial.yaml`, `.agent-team/personas/process-steward.yaml`, `.agent-team/fragments/backlog-rows.md`, `.claude/rules/docs.md` | Name the item file and its rules | Commit 4 checks each for a mention of the field lines and corrects it. Golden prompt files change with them |
| Section 5 of `60-backlog-and-indexes.md` (the mapping to GitHub issues) | Maps each field to a label or a body line | Same mapping, field names in lower case |
| `.markdownlint-cli2.yaml` | All default rules on, except MD013 and MD060 | Generated blocks and `AGENTS.md` must pass it. `library/docs-layout/templates/**` joins the `ignores` list, as `library/task-templates/**` is there (the templates hold `<...>` placeholders) |
| `library/embed.go` | The `go:embed` line names each folder of the core library | `docs-layout` is added to it |
| `TestFragmentsAreIncluded` | Refuses a core fragment that no persona includes | The fragment of section 13.2 is included by a persona in the same commit that adds it |
| `.claude/rules/docs.md` | Describes the layout, the status line and the ADR rules | Points to `docs/AGENTS.md` from D4; rewritten in the conversion step (section 10.1) |

## 12. How shellwarden and agent-memory adopt it

Both are agent-team projects (`.agent-team/project.yaml`, default team
`core:teams/default`), so they get the layout, the templates and the command
through the core library with no file of their own. Each move below is one
`agent-team docs mv --adopt`, which also rewrites the references.

### 12.1 shellwarden: 5 moves, 7 new files

| Old path | New path | References outside `docs/` that `docs mv` rewrites |
|---|---|---|
| `docs/adr/` (0001, 0002, 0003, 0008) | `docs/90-decisions/` (file names unchanged; the hole 0004–0007 stays) | 8: `.golangci.yml` (2), `internal/policy/policy.go` (2), `policy_test.go`, `cmd/shellwarden/messages_test.go`, `process_test.go`, `README.md` |
| `docs/threat-model.md` | `docs/55-security/10-threat-model.md` | 2: `internal/textguard/textguard.go`, `README.md` |
| `docs/interface.md` | `docs/40-interfaces/10-interface.md` | 3: `internal/adapter/claude/claude.go`, `cmd/shellwarden/latency_test.go`, `README.md` |
| `docs/examples/` | `docs/40-interfaces/10-interface/` (support folder of the page) | 1: `cmd/shellwarden/hook_test.go` |
| `docs/spikes/windows-confinement.md` and its folder | `docs/10-research/10-windows-confinement.md` and `10-windows-confinement/` | 18 in `.github/workflows/spike-windows-confinement.yml` |

The count is 5, as before the folder rule; only the target of `interface.md`
and of `examples/` changed (a folder `40-interfaces/` in place of a top-level
page). 32 references outside `docs/` change.

New files: `docs/README.md`, `docs/AGENTS.md`, `docs/05-overview/README.md`
(the overview text, from the first part of the repository `README.md`), and a
`README.md` in `10-research/`, `40-interfaces/`, `55-security/` and
`90-decisions/`. Profile: `tiny` on the day of the move (it then passes N7),
and `standard` when `70-delivery/` and `80-development/` exist. The 4 ADRs
(header `Status: accepted.`) and the pages get front matter in the same task,
as a second commit, by the rules of section 11.4.

The moves touch Go files and a CI workflow, so they are a task of the
shellwarden team with its own review.

### 12.2 agent-memory: 3 moves, 6 new files

| Old path | New path |
|---|---|
| `docs/superpowers/specs/2026-12-23-agent-memory-design.md` | `docs/30-design/10-concept-design.md` (a living design page, state `draft`) |
| `docs/superpowers/specs/2026-12-23-first-slice-design.md` | `docs/80-development/specs/2026-12-23-first-slice-design.md` |
| `docs/superpowers/plans/2026-12-23-graph-and-scale-test.md` | `docs/80-development/plans/2026-12-23-graph-and-scale-test.md` |

The count is 3, as before; the concept design now goes into the folder
`30-design/`. New files: `docs/README.md`, `docs/AGENTS.md`, and a `README.md`
in `05-overview/` (short: what it is, for whom), `30-design/`,
`80-development/` and `90-decisions/`. Profile `tiny` now. It will need `hosted: true` and
`personal-data: true` when it becomes a service that stores people's
memories. `CLAUDE.md` names the three old paths under "Read these first";
`docs mv` rewrites them.

The concept design goes to `30-design/` and not to `05-overview/`, because it
is a design that will change with the code, and 05 stays a short overview.
The lead of that project may decide otherwise; the tool accepts both.

The superpowers skills write to `docs/superpowers/specs` and `…/plans` by
default. `docs/AGENTS.md` names the two paths of this layout, so a member
writes a spec or a plan there.

## 13. The tool: `agent-team docs`

### 13.1 Commands

All commands find the project as the other commands do, read the layout in
effect (core, then extension libraries, then the project overlay), and work on
the `root` of the layout (`docs`). Exit codes are those of agent-team: **0**
success, **1** a failure or a finding of level error, **2** a wrong command
line (the message, then the usage line). Findings go to stderr, one per line.
The summary goes to stdout when there is no error, else to stderr, as
`task check` does.

| Command | Does | Writes |
|---|---|---|
| `agent-team docs check [--strict] [--stale <base>] [--only <IDs>]` | Runs the checks of section 13.3 | nothing |
| `agent-team docs index` | Writes the generated block of each `README.md`, each generated index page and `docs/AGENTS.md`. Creates a missing `README.md` from the template `index.md`. Adds the markers at the end of a `README.md` that has none | the index files, `AGENTS.md` |
| `agent-team docs new <kind> <title> [--in <folder>] [--after <page>]` | Makes a page from the template of the kind, with the next free number or ID, then runs the index | one new file, the indexes |
| `agent-team docs mv [--dry-run] [--adopt] <old> <new>` | Moves a page or a folder and rewrites each reference in the repository, then runs the index | the moved files, the files with references, the indexes |

**`docs check`.**

- Input: the layout, each file below the root, and for L1 and L2 also the
  other Markdown files of the repository that link into the root (`README.md`,
  `CLAUDE.md`, `.claude/`, `.agent-team/` without the folders that a build
  writes). For N5 and `--stale` it runs read-only git commands; with no git
  repository it skips them and says so.
- A finding: `<path>[:<line>]: <ID> <level>: <text>`. Levels: `error`,
  `warning`, `info`. The order is by path, then line, then ID.
- Summary: `checked <n> files, <e> errors, <w> warnings`.
- Exit 0 with no error; warnings and info lines do not change it. `--strict`
  makes a warning count as an error. Exit 1 with one or more errors.
- `--only N1,I2` runs the named checks. An unknown ID is exit 2:
  `agent-team docs check: unknown check "X9"`.
- `--stale <base>` runs only S1. Exit 2 when `<base>` is no commit:
  `agent-team docs check: "<base>" is not a commit`.
- A layout that cannot be used (Y1) stops the run with exit 1 before any
  other check.

**`docs index`.**

- Output: one line `wrote <path>` on stdout for each file that changed, then
  `index: <n> files written, <m> current`. Exit 0.
- It never changes text outside the markers. A `README.md` that it creates
  has the placeholders of the template, so F1 fails until a person writes the
  introduction.
- Exit 1: `<path>: the index markers are out of order or repeated`, and each
  Y1 text. It does not run when N1 to N4 have an error in the folder
  concerned: `<path>: fix <ID> first`.

**`docs new`.**

- Kinds: `page`, `folder`, `adr`, `research`, `runbook`, `control`,
  `requirement`, `risk`, `incident`, `plan`, `spec`, `review`, `item`. An
  item needs `--id <ID>`: the giver of IDs gives it (agent-team's rule looks
  at all task branches), so the command does not choose it.
- The number of a page: with `--after <page>`, the midpoint between that page
  and the next; without it, the highest number of the folder plus 10.
  `docs new folder <area>` at the top level takes the reserved number and
  name of the area from the layout (`docs new folder security` makes
  `55-security/README.md`); a project area needs its number in the overlay
  first. Inside an area it makes a numbered subfolder. `--in` names the folder; the kinds
  with a fixed home do not need it. The file name is the title in kebab-case,
  cut to the limit.
- Output: the path of the new file on stdout. Exit 0.
- Exit 2: `unknown kind "<k>"; kinds: …`, a missing title, `--in` with a kind
  that has a fixed home.
- Exit 1: `<path> exists`; `no free number between <a> and <b> in <folder>;
  make a subfolder`; `the folder <folder> does not exist; make it with "docs
  new folder"`; `the number <NN> is reserved for "<name>"`.

**`docs mv`.**

- It renames with the file system and does not run git; the writer stages the
  result. It rewrites (a) each relative Markdown link to the old path, in each
  Markdown file of the repository, (b) each exact text of the old path from
  the root (`docs/adr/0003-policy-format.md`) in each text file that git
  tracks, and (c) for a folder, the same for each path below it.
- Output: `moved <old> -> <new>`, then `rewrote <n> references in <m> files`
  and one line per file. `--dry-run` prints the same lines with `would` and
  writes nothing. Exit 0.
- Exit 1: `<old> does not exist`; `<new> exists`; `<new>: <ID>: <text>` when
  the new place breaks N1 to N4 or N6; `the move changes the number <NN> to
  <MM>; a number does not change (--adopt allows it once, when a project
  takes up the layout)`; `<old> is an item file; it moves with its status`;
  `<old> is generated; it does not move`.
- `--adopt` is for the moves of sections 11 and 12 only: from a place that
  the layout does not allow (a numbered page at the top level, an unnumbered
  folder) to a place that it allows. It is refused for a page that is already
  at a valid place: `<old> is at a valid place; --adopt does not apply`.
- There is no move that turns a page into a folder: a page is always inside
  a folder, and a topic that outgrows its page gets a subfolder with new
  pages.
- A move of an active page to `99-archive/` is refused while an active page
  links it: `<n> active pages link <old>: <first three>`.

### 13.2 What ships as library defaults

| File in the core library | Purpose |
|---|---|
| `library/docs-layout/layout.yaml` | [layout.yaml](layout.yaml) of this design. The tool and its tests read it. A test makes sure that the tables of the design page (section 3.1 and the check table) name exactly its entries, as agent-team does for the item values today |
| `library/docs-layout/templates/*.md` | the ten page and record templates of [templates/](templates/README.md.txt) and `AGENTS.md`, without that folder's `README.md` |
| `library/fragments/docs-layout.md` | two lines of prompt text, below |

Layers, with the lookup order that task templates have today (the project,
the extension libraries in `project.yaml` order, then core):

- **Templates:** the first file of a name wins. A project replaces `adr.md`
  with its own.
- **Layout:** the project's `.agent-team/docs-layout/layout.yaml` is merged
  over the core file, key by key. It may set `root`, `profile`,
  `front-matter`, `personal-data`, `hosted`, `ignore`; add to `owners`,
  `roles` and `prefixes`; add project `areas` at free numbers; change
  `header`, `sections`, `name` and `states` of a kind; and set the level of a
  check. It may not change the number or the name of a reserved
  area, and it may not make a numbered top-level entry a file. Y1 refuses that.

The fragment (text to be tuned by the team that writes it). The rules are in
`docs/AGENTS.md`, so the fragment only points there:

```text
DOCS. If the repository has `docs/AGENTS.md`, read it before you read or
change a file in `docs/`, and follow it.
```

It starts with a condition, so it is safe in a project that has not taken up
the layout. Which persona includes it (base, or lead and developer) is for
the plan of slice D4; including it in the base persona changes the prompt of
each member of each project.

### 13.3 The checks

Each check has an ID, a default level (in `checks` of the layout) and fixed
texts. `<…>` are values. "Reads" is what the check needs beyond the layout.

| ID | Name | Reads | Refuses | Level | Text |
|---|---|---|---|---|---|
| Y1 | layout | the layout files | a file that does not parse; an unknown schema; an unknown key; an overlay that changes a reserved area; a project area at a reserved number | error, stops the run | `layout: <file>: <reason>` |
| N1 | entry name | each entry below the root | a name that is no page, folder, `README.md`, root `AGENTS.md`, record folder, support folder or data file of the layout; upper case; more than 50 characters | error | `the name is not NN-name.md, NN-name/, README.md, a record folder or a support folder of a page` · `the name has <n> characters; the limit is 50` |
| N2 | reserved number | top-level entries | a reserved number with another name; a number that the layout and the overlay do not know | error | `the number <NN> is reserved for "<name>"; found "<found>"` · `the number <NN> is not in the layout; add it to the overlay as a project area` |
| N3 | one number, one entry | each folder | a number used by two entries (a page and its support folder are one entry; `NN-x.md` beside `NN-x/README.md` is two) | error | `the number <NN> is used by <a> and <b>` |
| N4 | depth and record folders | each folder | a third numbered level; a file in a record folder that does not match its pattern; a numbered folder inside a record folder | error | `more than 2 numbered levels` · `<file> does not match the pattern of the record folder <folder>` |
| N5 | number reuse | `git log` of the folder | a number that an older, removed entry of the folder had | warning | `the number <NN> was used by <old name>, removed in <commit>; take a free number` |
| N6 | top level is folders | each numbered entry at the top level | a numbered page at the top level (only `README.md` and `AGENTS.md` are files there) | error | `a numbered entry at the top level is a folder; found the page <name>` |
| N7 | profile areas | top-level entries | a required area that is missing; no folder in 20 to 49 when the profile requires one | error | `the profile <p> requires the area <NN> (<name>); it is missing` · `the profile <p> requires a folder in 20 to 49 (architecture, design or interfaces); none exists` |
| I1 | folder index | each numbered folder and the root | no `README.md`; no markers; markers repeated or out of order | error | `the folder <folder> has no README.md; run "agent-team docs index" to create it` · `README.md has no index markers; run "agent-team docs index" to add them` · `the index markers are out of order or repeated` |
| I2 | index current | each generated block and page | a block or page that differs from a new generation | error | `the index is stale; run "agent-team docs index"` |
| A1 | rules for agents | `docs/AGENTS.md`, the template `AGENTS.md`, the root `CLAUDE.md` and `AGENTS.md` | a missing `docs/AGENTS.md`; one that differs from a new generation; (warning) no root instruction file that names it | error | `docs/AGENTS.md is missing; run "agent-team docs index"` · `docs/AGENTS.md is stale; run "agent-team docs index"` · `neither CLAUDE.md nor AGENTS.md at the root names docs/AGENTS.md` |
| F0 | front matter present | each page of a kind with `header: front-matter` | a page with no front matter | error; `info` when `front-matter: optional` | `no front matter` · (info, one line) `<n> pages have no front matter and are read by the legacy rules (front-matter: optional)` |
| F1 | front matter valid | the front matter | section 7.3; front matter and a status line together | error | `front matter: cannot parse: <reason>` · `the field "<f>" is missing` · `unknown field "<f>"` · `"<v>" is no value of <f>; use one of: <list>` · `summary has <n> characters; the limit is 120` · `<f> is not a date (yyyy-mm-dd)` · `"<f>" still holds a template placeholder` · `the page has front matter and a status line; remove the status line` |
| F2 | superseding | `status`, `supersedes`, `superseded-by` | `superseded` with no `superseded-by`; a target that does not exist; a target that does not name the page back; a cycle | error | `status is superseded and superseded-by is missing` · `superseded-by names <target>, which does not exist` · `<target> does not name this page in supersedes` · `superseded-by makes a cycle: <a> -> <b> -> <a>` |
| F3 | review due | `last-reviewed`, today's date | a date older than the interval of the area | warning | `last-reviewed is <date>, <n> days ago; the interval is <d> days` |
| F4 | applies-to | `applies-to`, the files of the repository | a path or glob that matches no file | error | `applies-to "<glob>" matches no file` |
| F5 | identity | `id`, `date`, the file names | an `id` or `date` that differs from the file name; one ID in two files | error | `id "<id>" is not the file name "<stem>"` · `date <d> is not the date of the file name` · `<id> is in two files: <a>, <b>` |
| F6 | title | the first lines of the body | no `# ` title first; two `# ` titles; a title that starts with a number; a record title without its ID | error | `the first line below the front matter is not a "# " title` · `the page has two "# " titles` · `the title starts with a number` · `the title of a record starts with "<ID>: "` |
| T1 | sections | the `## ` headings | a section that the kind requires and that is missing, out of order or empty | warning | `the section "## <name>" is missing (kind <kind>)` · `the section "## <name>" is out of order` · `the section "## <name>" is empty` |
| L1 | links resolve | each relative link in the root, and each link into the root from the other files | a target file or an anchor that does not exist | error | `the link target <target> does not exist` · `the anchor #<a> is not in <target>` |
| L2 | record IDs | each ID of a known prefix in a code span or in a field, outside dated records | an ID that names no file | error | `<ID> names no file` |
| L3 | link to a replaced page | links, states | a link from an active page to a superseded or archived page, with no such word on the line | warning | `link to <target>, which is <state>; link <successor>, or say so on the line` |
| L4 | decision chain | `supersedes`, `superseded-by`, `amends` of ADRs (before the conversion: the header lines) | a `supersedes` target that is not `superseded` or does not name the new ADR back; an `amends` target that is no ADR | error | `supersedes <ADR>, whose status is not superseded` · `<ADR> does not name this ADR in superseded-by` · `amends <target>, which is no ADR` |
| S1 | stale pages (`--stale`) | `git diff --name-only <base>...HEAD`, `applies-to` | nothing; it lists | warning | `applies-to matches <changed path>, and the page did not change since <base>` |
| C1 | framework IDs | `maps-to`, `frameworks.yaml`, the pinned catalogs | an ID that is not in the pinned catalog; a catalog whose hash differs | error | `<framework>: "<id>" is not in the pinned catalog` · `<framework>: the hash of the catalog differs from frameworks.yaml` |
| C2 | checks exist | `checks`, the CI workflow files, the Makefile | a CI job or make target that does not exist | error | `checks names the CI job "<job>", which is in no workflow` · `checks names the make target "<t>", which does not exist` |
| C3 | generated compliance files | the matrices, the OSCAL file if any | a file that differs from a new generation; an OSCAL file that fails its schema | error | `the file is stale; run "agent-team docs index"` · `<file> is not valid OSCAL: <reason>` |
| C4 | exception expiry | `expires` of each accepted `RISK-`, today's date | an accepted risk past its date | error | `the acceptance expired on <date>` |
| C5 | control has a check | `checks`, `last-reviewed` | an active control with no check; `manual` with a review older than the interval | error | `an active control has no check` · `the manual check was last reviewed on <date>` |

Notes:

- F3 and C4 depend on today's date. They are checks, never index text.
- C1 to C5 are specified so that the control format is complete. Their final
  form depends on the owner's choices in section 14, and no slice builds them
  until a project opens area 60.
- A new check starts as `warning` in a project for one improve cycle and then
  takes its default level, so a rule is never added and broken on the same day.
- In agent-team, L1 exists as `checkLinksResolve` (Go test) and lychee
  (offline in CI). The tool's L1 serves the projects that have neither. In
  agent-team it may stay `off` until the test is retired. L2 for `B-` stays
  with the item tests (kind `item` is `external` for it).
- Not checked by any check: link text with a number in it, the quality of a
  summary, whether `impl` is true, whether a slice name exists.

## 14. Compliance as code: the options

Owner decision 4: this design develops the options and decides none. Area 60
is required only in the profile `regulated`. No project of the owner has it
today, and agent-team does not get it now: its security content goes to
`55-security/`.

What is fixed in every option, because it follows from the rest of the design:

- The design of compliance lives in `docs/60-compliance/` (scope, frameworks,
  evidence design, exceptions, assessments).
- Framework text is referenced by ID and never copied.
- Policy code (OPA/Rego, linters, guard rules, CI workflows) lives with the
  code, not in `docs/`.
- An exception is a `RISK-` record with an owner, an approver and an expiry
  date (C4).

### 14.1 Where evidence lives

Evidence is the output of a check for one commit: a CI result, a test report,
an SBOM, a scan, a review verdict.

| Option | For | Against |
|---|---|---|
| **E1. In the repository**, for example `docs/60-compliance/evidence/` | One place; an auditor clones one thing; works offline; reviewable in a diff | CI must push commits to `main`, against a linear, signed history and the push policy. The evidence of commit X cannot be in commit X. Each run adds noise and size. Generated files in `docs/` break the rule "no generated evidence" |
| **E2. Release assets**: an evidence index (JSON: control, commit, run URL, artifact, SHA-256) and the artifacts, attached to the release | Tied to the version that users get; no commit churn; free on GitHub; a stable URL per release | Only for releases, not for each commit. A maintainer can replace an asset unless it is attested. Needs releases to exist (agent-team has no tag today) |
| **E3. Artifact store**: CI artifacts, an OCI registry, or an object store with a retention lock | Evidence for each run; retention and write-once rules are possible; scales | Infrastructure, credentials and cost. Plain CI artifacts expire (GitHub default 90 days, *from memory*). The place differs per project, so it is less portable |
| **E4. A separate evidence branch or repository** | Git history and signatures; evidence per commit; no churn on `main`; a separate repository can give auditors read access without the code | CI needs write access to it; it grows without limit; a second place to look; a branch in the same repository still shares its access rules |
| **E5. Signed attestations** (in-toto statements, SLSA provenance, Sigstore), stored with E2, E3 or E4 | Integrity that does not depend on who can write to the store; standard verifiers | A signing identity and its management. Not a store by itself |

**Recommendation:** E2 with E5 as the default. Commit only the design
(`30-evidence.md`) and the control files, from which the evidence manifest is
generated. On a release, CI attaches the evidence index and the artifacts,
with a provenance attestation and an SBOM. Between releases, CI artifacts
(E3 in its simplest form) hold the same index for each run. Move to E4 (a
separate repository) or E3 with a retention lock when a framework sets a
retention period or a write-once rule that a release page cannot meet. Do not
use E1.

### 14.2 How much OSCAL, and when

OSCAL facts: the latest release is v1.2.3 (2026-08-07). v1.2.0 (2025-12-12)
added the Control Mapping model. *Checked on 2026-12-24 against the release
list of `usnistgov/OSCAL`. The content of the models was not read again.*

| Option | What exists | For | Against |
|---|---|---|---|
| **O0. None** | Control files in Markdown, and generated matrices per framework | Least work; readable by anyone; enough for an internal claim | No machine-readable exchange; an assessor's tool cannot read it |
| **O1. A generated component definition** | O0, plus `60-compliance/oscal/component-definition.json`, generated from the control files, one `implemented-requirement` per mapped control ID | The right OSCAL model for a software product: a user of the product imports it into their own SSP. A pure generator; no hand-kept OSCAL | A generator and a schema check to keep. Stable UUIDs are needed (derive them, UUID version 5, from the project and the `CTL-` ID). Worth it only with a consumer |
| **O2. O1 plus resolved profiles** | The pinned catalogs and profiles are resolved, so the matrix shows parameters and control text by reference | Exact baselines (for example a tailored profile) | Needs a profile resolver (oscal-cli or trestle); more to pin |
| **O3. Full system documents** | SSP, assessment plan, assessment results, POA&M in `60-compliance/oscal/` | What an authorization process asks of a system | These describe a deployed system, not a library or a tool. Hand-kept or tool-kept documents of real size. Wrong for agent-team and shellwarden; possible for agent-memory as a hosted service |

**Recommendation:** start at O0, with the control file designed so that O1 is
a lossless generator (the fields of section 14.3). Go to O1 when the first
consumer asks for OSCAL. Use O3 only for a hosted system under an
authorization process, as its own project. The owner knows OSCAL better than
this page; the split "component definition for products, SSP for systems" is
the claim to confirm.

### 14.3 The format of a control

| Option | For | Against |
|---|---|---|
| **F-a. One Markdown file per control with YAML front matter** ([template](templates/control.md.txt)) | Same form, tool and review as every other page; one writer per file; prose for the statement; generators for the matrix and for OSCAL | A generator to own. The mapping to OSCAL fields is ours |
| **F-b. OSCAL as the source** (a hand-edited component definition) | No generator; the standard is the format | JSON or YAML of that size is hard to review and to merge; UUID handling by hand; the docs tool and index do not apply |
| **F-c. compliance-trestle's Markdown** (OSCAL authored as Markdown, round trip by the tool) | The generator exists (v5.2.2, 2026-12-08, *tag checked, features not*) | A Python tool in each project; its file layout, not this one; the format follows the tool |
| **F-d. One YAML file per control, no prose** | Easy to parse | The statement and the limits of a check need prose; reviewers read prose |

**Recommendation:** F-a. Its fields map to OSCAL one to one: `id` and the
title → the component's control implementation entry; `## Statement` →
`description`; `maps-to` → one `implemented-requirement` per `control-id`,
with the framework key as the `source`; `checks` and `evidence` → links and
props; `owner` → a responsible role.

```yaml
id: CTL-012
summary: Each change to main has a review verdict from a second member.
status: active
owner: lead
last-reviewed: 2026-12-24
applies-to: [internal/taskfile, .github/workflows/ci.yml]
maps-to:                       # illustrative IDs, not checked against the catalogs
  nist-ssdf: [PW.7.2]
  nist-800-53-r5: [CM-3, SA-11]
checks:
  - ci: merge-gate             # a job name in a CI workflow (C2)
  - make: check
evidence:
  - kind: ci-run               # the result of the job, with commit and run URL
  - kind: file
    path: .agent-team/sessions/*/reviews/*-verdict.md
```

### 14.4 Mapping to frameworks

| Option | For | Against |
|---|---|---|
| **M1. `maps-to` in each control file**, IDs only, checked against catalogs that `frameworks.yaml` pins by URL, version and hash (C1) | A control is written once and maps to many frameworks; a new framework is a new key and one generated matrix; a wrong or withdrawn ID fails | Each control file is touched when a framework is added |
| **M2. One mapping file per framework** (framework control → `CTL-` list) | A framework is added with no change to the controls | The mapping is far from the control; two files to keep in step |
| **M3. One pivot framework plus published crosswalks** (OSCAL Control Mapping model, in OSCAL since v1.2.0) | Map once to the pivot (for example SSDF or SP 800-53) and derive the others | Depends on published mapping content; *which mappings exist in that format was not checked*. A derived mapping is a claim that someone must review |

**Recommendation:** M1 now. Keep M3 as a later generator on top of M1: the
`maps-to` of the pivot framework plus a pinned mapping file gives the other
matrices, marked "derived".

### 14.5 Evidence from CI

| Option | What it adds | Cost |
|---|---|---|
| **G1. Manual** | `checks: [manual]` and `last-reviewed`; a person's review is the evidence (C5) | none |
| **G2. Named checks and an evidence index** | Each `checks` entry names a CI job or a make target; C2 fails when it does not exist, so a control cannot claim a check that does not run. A last CI job writes `evidence-index.json` from the generated manifest | one small CI job |
| **G3. Signed evidence** | Provenance attestation and SBOM (CycloneDX or SPDX) for each release | a signing identity |
| **G4. OSCAL assessment results** | CI writes an assessment-results file whose observations link the artifacts by hash | only with O3 |
| **G5. A policy engine** | conftest/OPA or Lula evaluates policies against the repository or a cluster | a second rule language; Lula's last release is v0.9.5 (2026-02-23, *activity since then not checked*) |

**Recommendation:** G1 and G2 with the first area 60. G3 at the first release
that a user depends on. G4 only with O3. G5 only when a control cannot be
proved by a test or a linter that exists.

### 14.6 What the owner decides, and when

| Decision | Options | When it is needed | Recommended |
|---|---|---|---|
| Which project opens area 60 first, and for which framework | none yet; shellwarden; agent-memory | before any compliance slice is planned (D9) | none now; see question 4 |
| Where evidence lives | E1 to E5 | before the first `30-evidence.md` is written | E2 with E5 |
| OSCAL level | O0 to O3 | with the first consumer of the data | O0, then O1 |
| Control format | F-a to F-d | before the first `CTL-` file | F-a |
| Mapping | M1 to M3 | before the first `CTL-` file | M1 |
| CI evidence | G1 to G5 | with the first area 60; G3 at the first release | G1 and G2 |

Until these are decided, the layout reserves 60 and its record prefixes, the
templates for a control and a risk exist, and C1 to C5 are specified and not
built. Nothing else in the slice plan waits for them.

## 15. Slice plan

Owner decision 6: the work starts **after S2 is done**. Small vertical slices
follow. Each lands on its own, through the dogfood team, with tests first.
Each row names what a user can do after it.

| Slice | Builds | Useful result | Depends on |
|---|---|---|---|
| **D1. Start page** | `library/docs-layout/layout.yaml` with the areas, the profiles and the roles; the layout reader with Y1; `agent-team docs index` for the root block only; `docs check` with Y1, N2, I1 and I2 for the root only. In agent-team: the first overlay, `docs/README.md`, `make docs-index`, `make docs-check` in `make check` | agent-team has a generated start page with the read-first table, and CI fails when it is stale. One command, one file | S2 done |
| **D2. Folder indexes** | The block for each folder (section 6.2); N1, N3, N4; N6 and N7 as warnings; the template `index.md`. In agent-team: `10-research/README.md`, the markers in `80-development/README.md` (the hand lists go) | Each folder has a generated index; the plan list is no longer kept by hand | D1 |
| **D3. Move** | `docs mv` with `--dry-run` and `--adopt`; L1 | A page or a folder can move with all its references | D2 |
| **D4. Front matter and the rules for agents** | The YAML reader; F0 to F6; the legacy rules; `front-matter: optional`; `checkStatusLines` accepts a page with front matter; the templates `page.md` and `AGENTS.md`; `docs new page` and `docs new folder`; `docs/AGENTS.md` generated, with A1; the prompt fragment and its persona; the pointer line in `CLAUDE.md` | A new page can carry `summary`, `owner`, `applies-to`; each agent is told the rules from one generated file | D2 |
| **D5. The conversion step of agent-team** | The ADR table generator and L4; the item parser reads front matter. The four commits of section 11.4: the 8 moves; the pages to front matter; the 63 records; the 235 backlog items. One landing, with no task branch open | agent-team has the final layout: folders only at the top level, one form of page facts for pages and all records, a generated ADR table | D3, D4; the owner's go for the moment |
| **D6. Security and delivery pages of agent-team** | Content only: `55-security/` (two pages) and `70-delivery/` (two pages), made with `docs new` | agent-team meets the profile `standard`; the security review has a home | D4. It can run in parallel with D5 if it touches no moved page |
| **D7. Records and stale pages** | L2 for the prefixes other than `B-`; L3; T1; N5; the templates `adr.md`, `plan.md`; `docs new adr`, `plan`, `spec`, `research`, `review`; `docs check --stale` | A new ADR has the next number and the right head; a brief can list the pages that a diff may make stale | D5 |
| **D8. shellwarden and agent-memory** | No tool work. Each project: its overlay, its moves with `docs mv --adopt`, its start page and `AGENTS.md`, its front matter | Three projects with one layout | D5 (so the tool is proven on agent-team first). One task in each project |
| **D9. Compliance** | The templates `control.md`, `requirement.md`, `risk.md`, `incident.md`, `runbook.md` with `docs new`; the record indexes; C1 to C5 and the generators that the owner chose | Area 60 for the first project that needs it | the decisions of section 14.6 |

D1 is the smallest useful slice: about one new package (a name such as
`internal/docslayout`), one command with two subcommands in
`cmd/agent-team/commands.go`, one embedded file, and one new page in
agent-team. It parses no front matter and moves nothing. Until D5, agent-team
still has its eight top-level pages; N6 is a warning in its overlay and the
start page links those pages as the entry of their area.

The tool is agent-team code, so by the owner's rule it goes through the
dogfood team.

## 16. Risks

| Risk | Effect | Answer |
|---|---|---|
| The 8 moves change 619 references in 186 files, and about 355 links inside the moved pages | A missed reference breaks a link, a test that opens a page by path, or a lesson | `docs mv` does all of it; L1, `make test` and lychee prove it; the commit holds no other change, so a reviewer can repeat it |
| Open branches at the time of the moves | Each one conflicts | One landing after S2, with no task branch open; the team restarts after it |
| Old paths in places that git does not track or that are outside the repository (session folders, the owner's notes, memory files, reviews, bookmarks, this design's own text) | Dead paths | Accepted. The start page and the folder indexes lead from the old name to the new place in one step, because the file names keep their words |
| The ADR conversion changes the ADR rules (no "amended by" edit of an old ADR) and rewrites 40 immutable files | A record that was fixed is edited | Only the header changes, by a script; the decision text is byte-identical, and a test of the task compares the bodies before and after. The rule change gets its own ADR |
| 235 item files are rewritten in one commit, and the parser with them | A wrong value in an item; a lost check | A script converts; a test compares each field value before and after; the golden backlog index must not change by one byte |
| A plan's state at conversion (19 plans) is a judgement | A wrong `status` | The task decides each from the roadmap and the backlog; the reviewer checks all 19 |
| Front matter and the status line live side by side from D4 to D5 | Two forms to read; a page could carry both | F1 refuses both on one page; F0 counts the rest; D5 ends it |
| `title:` and markdownlint, GitHub's display of front matter, how agents pick up `AGENTS.md` | Stated from memory | D4 starts with a test page through `make mdlint`. The design relies on no automatic pickup of `AGENTS.md` (section 10.1) |
| `docs/AGENTS.md` grows until agents skip it | The rules are not read | It is generated from one template; the template has a test that fails above 100 lines |
| The tool grows into a second docs test suite beside `internal/tools` | Two homes for link and status checks | L1 and the item checks stay where they are in agent-team (`off`, `external`); D5 removes the status and ADR index tests. A later item moves `checkLinksResolve` into the tool |
| `docs mv` rewrites paths in code and CI files (shellwarden: 32 references outside `docs/`) | A wrong rewrite breaks a test or a workflow | Exact full-path matches only; `--dry-run`; the move is a reviewed task in its project |
| The fragment in a base persona changes each member's prompt in each project | Golden files change; more tokens | The fragment is two lines and conditional; the plan of D4 chooses the persona |
| Generated indexes cause merge conflicts between parallel developers | Rework at each rebase | Same rule as `make index`: solve by a new run. No counts or dates in a block |
| Date-dependent checks (F3, C4) fail on a day with no change | A red CI run with nothing to revert | F3 is a warning. C4 is an error on purpose: an expired exception must stop the line |
| Profile `standard` asks shellwarden for folders it does not have | A failing check on the day of the move | It starts at `tiny` and rises |
| Compliance checks are specified before the owner's choices | C1 to C5 may change | They are marked as such and no slice builds them before D9 |
| The layout is tied to agent-team | A project without agent-team cannot use the tool | Accepted by owner decision 3. The layout file and the templates are plain files that another tool could read |
| The reference counts of this page go stale; S2 adds references before the moves | A plan rests on old numbers | They are dated (2026-12-24, commit `4e78abfc`); the plan of D5 counts again with `docs mv --dry-run` |

## 17. Standards used

| Standard | Used for | How sure |
|---|---|---|
| Johnny.Decimal | the idea of a fixed area table and "a number is never reused" | exists; adapted, not followed |
| arc42 (12 sections), C4 model | the pages of `05-overview/`, `15-requirements/`, `20-architecture/` | exist; section numbers from memory |
| MADR 4.0.0 | the default ADR template and its states | release 4.0.0 of 2024-09-17 checked on 2026-12-24; the template text from memory. Our default adds "Rejected alternatives" in place of MADR's "Considered Options" |
| Diátaxis | the four folders of `85-user-docs/` | exists |
| ISO/IEC/IEEE 29148, EARS | requirement fields and wording | exist; optional; not read again |
| OSCAL v1.2.3 | the options of section 14 | release list checked on 2026-12-24 (v1.2.0 added Control Mapping); model details from memory |
| NIST SSDF (SP 800-218), SP 800-53 rev. 5 | example frameworks | exist; the control IDs in the example are illustrative and not checked |
| SLSA, in-toto, Sigstore, CycloneDX, SPDX, OpenSSF Scorecard | supply chain evidence | exist; versions not checked |
| compliance-trestle v5.2.2, oscal-cli v3.2.0, Lula v0.9.5, conftest/OPA | optional tools | release tags checked on 2026-12-24; features and present state not checked |
| SemVer, Keep a Changelog | area 70 | exist |
| STRIDE | threat model method, optional | exists |
| Site reliability engineering practice (runbooks, blameless postmortems, SLOs) | area 75 templates | common practice; no one source followed |
| markdownlint (front matter title, MD025), GitHub's display of front matter, GitHub's 90-day default for CI artifacts | sections 7.1 and 14.1 | from memory; verify before relying on them |
| `AGENTS.md` convention; how Claude Code reads `CLAUDE.md`, imports with `@path`, and does or does not read `AGENTS.md` | section 10.1 | from memory; not verified. The design relies on none of it |

## 18. Owner decisions, 2026-12-24

| No. | Question | Decision | State |
|---|---|---|---|
| 1 | Do agent-team's flat design pages 20 to 45 move into folders? | First answer: no, keep them in place, decide after S2 | **Replaced by decision 5** |
| 2 | Page facts: YAML front matter, or keep the `> **Status:**` line? | YAML front matter in the design. The conversion of existing pages is a later step of its own; until then the tool reads the status line (section 7.4) | in force |
| 3 | Where does the docs tool live? | In agent-team, as `agent-team docs check`, `index`, `new`, `mv`, plus a library default `library/docs-layout/` (layout file, templates, prompt fragment) that shellwarden and agent-memory use through the library | in force |
| 4 | Compliance as code: where does evidence live, and how much OSCAL at the start? | Not decided now. The design develops the options (section 14) | in force |
| 5 | Is each top-level entry a folder? | **Yes. Each numbered top-level entry is a folder.** Only `docs/README.md` stays a file. agent-team moves `05-overview.md`, the six pages 20 to 45 and `95-roadmap.md` into folders (section 11) | in force |
| 6 | When does the docs tool work start? | **After S2 is done** | in force |
| 7 | Do agent-team's ADRs, plans and research notes get YAML front matter? | **Yes, convert all** (section 11.4). Decision 10 adds the item files | in force |
| 8 | Compliance choices (evidence place, OSCAL level, control format and mapping, first project for area 60) | **Decide later.** Questions 1 to 4 of [questions.md](questions.md) stay open; they block only slice D9 | open |
| 9 | Is there a file that tells agents how the layout works? | **Yes: an `AGENTS.md` is part of the design** (section 10.1) | in force |
| 10 | Do the backlog item files (`B-`) also get YAML front matter? | **Yes, convert them too**, in the conversion step (sections 5 and 11.4) | in force |
| 11 | How does the root `CLAUDE.md` point to `docs/AGENTS.md`? | **One pointer sentence**, not an `@` import (section 10.1) | in force |

## 19. What changed

### 19.1 Third revision, 2026-12-24 (owner decisions 10 and 11)

| Second revision | Now | Why |
|---|---|---|
| Backlog items kept their 8 field lines; the kind `item` was fully `external` | Items get front matter ([template](templates/item.md.txt)); F0 to F6 and T1 apply; the item parser and its tests change in a fourth commit of the conversion step (section 11.5) | Decision 10 |
| Three commits in the conversion step | Four: moves, pages, records (63 files), items (235 files) | Decision 10 |
| `docs new` did not make items | `docs new item --id <ID> <title>` | A template exists now |
| The pointer in `CLAUDE.md`: a sentence, with an `@` import as an open question | A sentence, decided | Decision 11 |

### 19.2 Second revision, 2026-12-24 (owner decisions 5 to 9)

| First version of this design | Now | Why |
|---|---|---|
| Areas 05, 50, 55, 65, 70, 95 could be one page or a folder | Each is a folder | Decision 5 |
| The band 20–49 had a flat form and a folder form (`band-form`, check N6 "one form") | Folders only: `20-architecture/`, `30-design/`, `40-interfaces/`; a project folder at 25, 35 or 45 is possible | Decision 5 |
| Check N6 "band form" | Check N6 "a numbered top-level entry is a folder"; I1 requires its `README.md`; N7 has a text for "no folder in 20 to 49" | Decision 5 |
| `docs mv` turned a page into a folder; `--renumber` for the change of band form | Both removed. `--adopt` allows the one-time moves of a project that takes up the layout | The flat form is gone |
| The start page listed top-level pages (`## Pages`) | It lists areas only | No page is at the top level |
| agent-team: 0 moves | 8 moves, 619 references in 186 files, in the conversion step after S2 (section 11) | Decisions 5 and 6 |
| shellwarden `interface.md` → `40-interface.md`; agent-memory concept design → `20-concept-design.md` | → `40-interfaces/10-interface.md`; → `30-design/10-concept-design.md`. Counts stay 5 and 3 | Decision 5 |
| ADRs, plans and research notes kept their header lines (`header: legacy` for good) | All converted to front matter; "amended by" is derived from `amends` | Decision 7 |
| Tool work could start after landing A of S2; 9 slices D1 to D9 | Starts after S2; the slices are reordered: move (D3) and front matter (D4) before one conversion step (D5) | Decision 6 |
| A prompt fragment of about 10 lines carried the rules | `docs/AGENTS.md`, generated, carries the rules; check A1; the fragment is two lines | Decision 9 |
| 28 checks | 29 checks (A1 added) | |
| Profile `tiny`: 3 entries | 4 files (`README.md`, `AGENTS.md`, two folder indexes) | Decisions 5 and 9 |

### 19.3 First version against the proposal

| Proposal | This design | Why |
|---|---|---|
| Profile `standard` required 10, 50, 95 | Optional in `standard` | agent-team has no testing area and must pass N7 with the decided additions |
| The profile in the front matter of the start page | In the layout overlay | One machine-readable home |
| A `title` field | None; the `# ` heading is the title | markdownlint MD025 |
| "Review due" list and record counts in the index | Removed; F3 reports reviews | An index must not change with the date or with each new record |
| `50-security-reviews/`, `40-assessments/` (numbered record folders) | `reviews/`, `assessments/` | Rule: a record folder has no number |
| Check I3 (orphans) | Dropped | N1 and I2 give the same; agent-team's own orphan test stays |
| Draft-age warning (30 days) | Dropped | It needs a creation date that no field holds |
| Generated "Referenced by" lists, owner-decision log | Out of the slice plan | Not needed for the goal; can be an item later |
| 20 checks | each check with texts and a level in the layout | The task asked for every check to be named |
| Compliance: one fixed design | Options E, O, F, M, G with recommendations | Owner decision 4 |
| shellwarden spike "names unchanged" | `10-windows-confinement.md` | A research note is numbered or dated (N1) |
| OSCAL "1.1.x", mapping model "in development" | v1.2.3; Control Mapping is released since v1.2.0 | Checked on 2026-12-24 |

