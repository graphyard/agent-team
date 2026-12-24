# Notes on the proposal

Files: `README-proposed.md`, `quickstart.md`, `help-texts.md`. Base: main
`4e78abfc` and the S2a1 plan in the task worktree, read on 2026-12-24.

## What was run, and what was not

- Run: a scratch binary (`/tmp/claude-1000/at-docs/agent-team`) in a
  throwaway repo. Commands: no argument, `--help`, `help`, `build --help`,
  `task`, `version x`, `validate --bogus`, `explain`, `validate` (no
  project, empty `project.yaml`, `{}` with no lock), `task check`.
- Not run: `lock`, `build`, `start`, `stop`, `hc`, `claude`. So the
  outputs of `lock` and `build` in the quick start are from the UX review
  and the code. The outputs of `start` and `stop` are drafts from the plan
  (sections 4.1, 4.2). Compare them with the real output before they ship.
- Line numbers of error sources were read from the code. Row 6 of the
  error table names the call site; the text comes from the schema check.
- `docs/20-config-generator.md` and `docs/30-team-workflow.md` were read
  in part (sections 7.2, 7.5, 10; section 1 and the headings).

## Assumptions

1. The docs describe landing A as the plan has it today. Each such step
   has the mark **[S2a1-A]**. Landings B and C have their own marks.
2. `quickstart.md` goes to `docs/quickstart.md`. The index number is for
   the lead to choose (for example `docs/07-quickstart.md`).
3. The README sections "Protocols" (own reviewer, own lead, limits) and
   the app steps (space, labels) move to docs pages. The proposed README
   only links to them. `docs/20-config-generator.md#79-protocols` must
   then hold the two persona examples, or a new page does.
4. The long paragraphs on the `manual` mode and its dialog options move
   to "The guard and the member boundary" in docs 20.
5. `jq` stays a prerequisite only for the codegraph index step.
6. `codegraph` on `PATH` stays a prerequisite, as in the current README.
   The quick start does not list it in "Before you start": add it there
   if a member fails without it. Not checked.
7. The quick start uses `agent-team build` with no `--team`. The default
   is `core:teams/default` (docs 20, section 10).
8. Word choices for user text: "built-in library" (not "core") for
   `core:`; "herdr core" only where `hc` is the subject; "lead" (not
   "hub"); "you" (not "owner"); "session folder" for the output of
   `build`. `--task` help says "the lead"; exact is "the hub
   (`messages.hub`)".
9. The version line `0.1.0` is `version.Version` today.

## What depends on S2a1

| Text | Needs | If the plan changes |
|---|---|---|
| Quick start steps 5 to 8; README "Start", "Work with the team", "Stop"; help of `start`, `hc`, `stop` | Landing A | Until then, the current README steps 3 to 6 (the `team()` function) stay |
| Token steps (`claude setup-token`, `read -rs`, `export`) | SS-12 as planned | The S2 design review proposes a token check and `--token-command`. Then step 5 and error rows 16 and 22 change. |
| "The members get the environment of the shell that runs `start`" (README, Safety) | Plan, section 2 | The security review proposes an allow-list of variables as a blocker for landing A. Then this bullet becomes "the members get only these variables: …". |
| `"$dir"` on each command | Plan, section 2 | If commands find the session themselves (UX review, bigger change 1), each example loses `"$dir"`, and step 3 loses the `dir=` note. |
| `stop --keep`, removal of the session folder | Landing B | |
| `start --app`; the short app section | Landing C | Until then, the `--print-env` subshell form (plan, 9.5) |
| The `ready` lines, the 120 seconds, the 28-character limit | Plan 3.2, 4.1, section 2 | |
| macOS row for `stop` | Plan, section 5 | Open question 3 |
| Error rows 15 to 22 | Plan texts | The code can differ |

Not built, and marked so: `help` (all help texts), `init`, `status`.
`status` is planned for S2b. `help` and `init` have no plan.

## Open questions

1. **Help: who takes it, and when?** Rules 1 to 5 of `help-texts.md` add
   a command (`help`) and change exit codes. That needs an ADR
   (`.claude/rules/workflow.md`). Best before landing A adds 3 commands.
2. **`init`: build it?** The quick start loses step 2 and two error rows.
   Without it, error rows 5 and 6 carry the first step.
3. **macOS `stop`: exit 1 or exit 0 with a note?** The plan chose exit 1.
   A Mac user then sees a failure at each stop.
4. **Where does the user keep the token?** The proposal says "a password
   manager". The security review found that each member can read the
   token from the process environment. Should the README say so in
   "Safety"? The proposal says only "not a security boundary".
5. **Accept a bare team name (`--team default`)?** Today it means
   `project:teams/default` and fails. Error row 9 is the smaller fix.
6. **Flags after arguments?** The plan keeps "flags first". Row 14 and
   the line "Put each flag before `<session>`" depend on the answer.
7. **Rename in user text: "core" to "built-in library"?** It changes
   error row 7 and the README. The reference prefix `core:` stays.
8. **Does `docs/05-overview.md` change too?** Its first sentence ("runs a
   team … under an orchestrator") and its status line ("S1, S3") use
   words that a new user does not know. Proposed status text: "Builds the
   configuration of a team, and starts and stops it. No orchestrator yet."
9. **The warning of `lock` (row 8):** reword it, or drop it for built-in
   sources?
10. **A worked example.** The UX review (A7) asks for one full task: the
    request, the questions of the lead, the landing. Quick start step 7
    has 3 sentences. A real transcript of a small task would be better.
    Who records one?

## Not in the proposal

- A change of code. Each help text and error text is a draft for a task.
- The docs lifecycle design and the glossary page (other reviews).
- A `doctor` command (`B-086`). The quick start lists version commands
  in "Before you start" in its place.
