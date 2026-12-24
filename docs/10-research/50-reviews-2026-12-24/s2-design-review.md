# S2 design review: the orchestrator after start and stop

Date: 2026-12-24. Read-only review. No repo file was changed, and no `hc`, `claude` or `agent-team start/stop` ran.

## Summary

1. **P0, usability:** after S2a1 the owner still relays everything by hand until S2c2, five steps later. The
   blocked-member view and the user channel are the value of S2. Reorder to reach them sooner (finding O1).
2. **P1:** the design page still describes the old split of the coordinators. The decision of 2026-12-20 moved
   gates, `status.md`, the hand-off and the improve step to the lead, but sections 5.1 to 5.7 and 7.6 to 7.9 were
   not rewritten (`B-167`). S2c2 cannot be planned from this page, and its `Edit` deny rules would lock out the
   lead (D1).
3. **P1:** the token login breaks three later steps. A member has no token in its Bash shell, so the orchestrator
   cannot run `start --check` or restart the team, and `stop` refuses from a terminal of the core (D2, D3).
4. **P1:** the orchestrator that remains after 2026-12-20 does only mechanical work: relay, restart, watch, push.
   A question queue in code (`agent-team ask` / `inbox`) removes the two LLM relays for each owner question (G1).
5. **P1:** `watch` rests on herdr status, which shows nothing for some dialogs. Claude Code hooks (`Stop`,
   `Notification`) written by the build are a stronger source, and a `Stop` hook can refuse a silent turn end (G2).
6. **P1, usability:** the token setup is "paste it in each new shell", with no check of validity or account. A
   wrong or expired token makes `start` report success (U1, U2).
7. **Cuts:** the rename S2c1, `start --check`, the private empty cores of S2f, most of `task check` in S2c2, and
   the viewer (landing C) before the orchestrator (section 5).
8. `land` has no backlog item of its own and no slice any more (D5).

Abbreviations: **DES** = `agent-team/docs/40-orchestrator.md`; **PLAN** = the S2a1 plan
`…/2026-12-23-start-stop/worktrees/agent-team-dogfood/docs/80-development/plans/2026-12-23-start-stop-plan.md`;
**ADR53** = `docs/90-decisions/0053-start-and-stop.md` in the same worktree; **FACTS** =
`docs/10-research/20-orchestrator-facts.md`; **PROBES50** = `docs/10-research/50-start-stop-probes.md` in the worktree.

Not read in full: PLAN sections 7 and 8 (tests, changed files), ADRs other than 0001, 0035, 0042, 0044 and 0053
(decision sections only), `docs/30-team-workflow.md`, `docs/35-member-messages.md`. ADR 0052 is not on main; I did
not read its draft.

---

## 1. Usability (ranked with the rest)

### U1 (P1) The token setup is manual in each shell, and nothing checks it

- The README text tells the user to run `claude setup-token`, paste with `read -rs`, and export. "Each new shell
  needs it" (PLAN:805-814). agent-team "writes it into no file" (ADR53:25-26).
- Result: the owner pastes a one-year secret at each new terminal, or puts it in a shell profile in plain text. The
  plan gives no recommended place to keep it.
- `start` does not check the token: "a wrong or expired one shows at the first turn" (ADR53:29, PLAN:174-176).
  Without a task, `start` exits 0 with a dead team (PLAN:174-175, marked as inference there; LC1 will settle it).
- Nothing shows **which account** the token belongs to. This owner has more than one Claude config folder. The
  token comes from whichever login `claude setup-token` ran under; `AGENT_TEAM_USER_CLAUDE_DIR` records the
  caller's config folder (PLAN:58) but it has no tie to the token. *Inference:* a token of the wrong account
  starts with no warning and spends the wrong quota.
- *Inference:* an exported `CLAUDE_CODE_OAUTH_TOKEN` also changes the login of the owner's own `claude` in that
  shell, with the limits of ADR53:68 (no Remote Control, no claude.ai connectors).

Mechanism, not text:

1. `--token-command <cmd>` or a key in a user-level file outside each repo (for example
   `~/.config/agent-team/token-command`), in the style of `apiKeyHelper`. `start` runs it and passes the value only
   to `hc server start`. The secret store stays the user's choice (`pass`, `secret-tool`, a 0600 file). The
   environment variable stays as the fallback. This also removes the token from the owner's interactive shell.
2. One cheap check before the core starts. If LC1 shows that a bad token gives no early signal, `start` should run
   one probe that fails fast (*not verified:* whether `claude auth status` or a similar command reads the token
   without a turn). Print the account or organisation when the check can read it.
3. Record the token's creation date at first use (not the token), and warn 30 days before one year.

### U2 (P1) A blocked member at start: the user gets a screen dump and no way to confirm the fix

- On failure, `start` prints name, status and screen of each member, keeps the core, and offers two ways: attach
  and answer, or stop (PLAN:190, 195, 822).
- After the owner answers the dialog, a second `start` refuses: "the team runs already" (PLAN:137). Nothing
  re-checks that every member is now ready, and with `--task` the task state of the hub is unknown to the user.
- The screen goes to stderr as raw terminal text. With five members that fail for one cause (for example a changed
  onboarding key, ADR53:65), the user reads five screens.

Mechanism: `agent-team status <session>` should ship with S2a1 landing A, not S2b. It is the same loop as step 6
of `start` (PLAN:150-163) with no start. Then the failure text can say "answer it, then run `agent-team status`".
Group equal screens: "5 members show the same screen", then print it once.

### U3 (P1) The readiness check waits 120 seconds on a wording change

- "Ready" needs the words `auto mode on` on the screen (PLAN:156, ADR53:41-42). When Claude Code changes the
  footer, each `start` waits the full limit and fails (PLAN:156, L1 at PLAN:886). No flag changes the limit.
- The three config keys are also undocumented (ADR53:65).
- This is the most likely "it broke overnight" event for a user, because the team checks for the newest Claude
  version at each restart (owner practice; *inference* from the session notes, not from the docs).

Mechanism: let the build write a `SessionStart` hook that drops a ready file with the permission mode into the
session state. *Not verified:* that the hook input carries the mode at session start; a `PreToolUse` input does
carry more context (FACTS K12, K15). If the hook cannot give the mode, keep the screen check but fail fast: when
the status is `idle` and the screen is stable for N seconds without the words, fail at once with "the footer did
not show `auto mode on`; this Claude Code version may have changed it".

### U4 (P1) The owner must type a long session path for each command, and so must each agent

- Every command takes `<session>`, "the folder that `build` printed" (PLAN:38-39). "The newest" is rejected for a
  good reason (PLAN:866).
- But a third way exists: the **running** session. `run.json` plus the process check of PLAN:127-146 finds the
  core of a team in this project. `agent-team stop`, `hc`, `status`, `watch` and `restart` with no session
  argument can mean "the one running team of this project", and fail when there are zero or two.
- For members this is a mistake class, not a comfort: DES:1422-1424 leaves open "how a command that a member runs
  finds its session folder". A path that an agent must copy is a path that an agent gets wrong. `start` should set
  `AGENT_TEAM_SESSION` in the environment of the core, so each member command needs no path. Decide this in S2a1,
  because S2b builds on it.
- A combined `agent-team start --build` (build, then start the new session) would remove the copy step for the
  owner. Lower priority.

### U5 (P2) `stop` has three refusals that send the user to do something by hand

- It refuses while an app window is open (PLAN:216), from a terminal of the core (PLAN:215), and on macOS it always
  exits 1 and keeps the folder (PLAN:401).
- A link made by hand gives a 5-line recovery text with a raw `hc server stop` (PLAN:237-242), and `stop` "reports
  success by mistake" if the link is slow (PLAN:245).
- The viewer has no stop command at all: the README gives a one-line shell incantation (PLAN:848).

Suggestions: `stop --viewer` in landing C instead of the incantation. On macOS, exit 0 with a warning when
`hc server stop` succeeded: an exit 1 on every stop teaches users to ignore the code.

### U6 (P2) Transcripts and session configs grow with no command to remove them

`stop` keeps the Claude config of each session; "the configs grow until a person removes them" (ADR53:72,
PLAN:838). Each build is a new session, so each restart adds a folder. `agent-team prune` "stays a proposal"
(PLAN:751). Give `B-119` one rule now: keep the configs of the last N sessions, or those newer than the
last improve step, which is the only reader (ADR53:88).

### U7 (P2) The team-name limit shows at `start`, not at `build`

A team name over 28 characters fails at step 4 of `start` (PLAN:102-111). The plan says `build` cannot know the
prefix. It can still warn at 29 to 32 with the default prefix. A failure two commands late is a usability defect.

### U8 (P3) Small items

- `start` refuses a foreign login by name and prints `env -u <name> agent-team start ...` (PLAN:69). Good. Add the
  same form for the settings-file case (PLAN:70), which today only names the file.
- Usage limits are partly hidden with a token login (PROBES50:169, Y9). Say so in the README.
- A persona `env` that sets `CLAUDE_CONFIG_DIR` is accepted and fails later with a screen (PLAN:394). Refuse it at
  build now (`B-007`): it is one line, and the failure is otherwise obscure.

---

## 2. Highest-risk gaps after S2a1 (question 1)

### G1 (P1) The user channel is two LLM relays; a queue in code removes them

- Route today in the design: member → development lead → orchestrator → user, and back (DES:410-411,
  DES:1355).
- After the decision of 2026-12-20 the orchestrator owns only the user channel, member lifecycle, the watch and
  the GitHub push (DES:1337-1344). Each of these is mechanical.
- Risk: each relay is a paraphrase. The run records already show a stray text that became an answer (DES:123) and
  questions that waited unseen (DES:121). An opus member (DES:224) spends tokens to copy text.
- The anti-goal bans a broker "that looks like a boundary" (DES:110-111). A question queue is not a boundary and
  claims none.

Mechanism (recommended for the owner to decide, because it touches C4 and D23, DES:82, 224):

- `agent-team ask --file <question.json>`: a member writes a question with options into the session state and
  ends its turn. `agent-team inbox` (run by the owner, or by a thin orchestrator) shows open questions verbatim,
  with the member, the task and the file. The answer is written to a file and sent to the asking member.
- With this, the orchestrator persona presents questions byte for byte with `AskUserQuestion`, or is not needed
  for the channel at all. Either way no member retypes a question.
- `AskUserQuestion` stays denied for members (DES:481-483). The deny rule then has a working replacement instead
  of a prompt rule "send questions to your hub".

### G2 (P1) `watch` built on herdr status will miss dialogs; use Claude Code hooks as the event source

- `watch` reads `hc events` (DES:320). P2, the probe of its fields, has not run (FACTS:213; `B-149` is open).
- Known hole: a dialog can leave the status `null` (PLAN:160), and a popup can leave it `idle` with a normal
  footer (PLAN:172-173). `B-040` adds a screen check before each send. That is screen scraping per Claude version.
- The second half of M9, "a member that stops with no message" (DES:603), is inferred from "ended a turn after
  work". It cannot tell a finished hand-off from a forgotten one.

Mechanism: the build already writes hooks (send-message hook, guard). Add two:

- A `Stop` hook that appends `{member, time, sent_message_this_turn}` to an event file in the session state.
  It can also **refuse** the stop once, with "you ended your turn without a message to your hub", which turns M9
  from detection into prevention. *Not verified:* the fields of the `Stop` hook input; needs a probe like PB1-PB8.
- A `Notification` hook for permission and question prompts. *Not verified:* which dialogs fire it; the trust
  prompt and first-run screens come before a session and will not.
- `watch` then waits on the event file and `hc events` together. herdr stays the source for exit and error.

Run P2 and this hook probe before S2b is planned. They decide the whole shape of `watch`.

### G3 (P1) Fresh context by `restart` has open rules that agents will get wrong

- `restart` gives a fresh verdict its fresh context (DES:323-328). The lead must ask the orchestrator for it
  (DES:395-398). That is a prompt rule with a known failure: `/clear` and owner stops (DES:122).
- Mechanism: make the protocol enforce it. `task check` (or the `Stop` hook of G2) can compare the process start
  time or the transcript ID of the verdict member with the time of the verdict brief, and fail the gate when the
  verdict came from a process that saw earlier rounds. That is checkable in code; "start a fresh member" is not.
- The R23 limit "refuses a fourth member" (DES:335-340) no longer fits: the plan introduces two lanes
  (PLAN:787-797), and the live team already has a second developer. Count per lane, or drop the count (see C6).

### G4 (P2) Members start in the main checkout, so the `cd` class stays until `restart --cwd`

M1 is the most repeated mistake (DES:594). Its mechanism waits for P8 (FACTS:220), which has not run. With the
per-session Claude config, the trust question changes: `start` writes trust for `trust_paths` only (ADR53:21-22).
A task worktree path is not in it, so a member started there gets the trust prompt — unless `restart --cwd` adds
the worktree to the session config, which is no longer "the trust list of the user" (the reason for the refusal at
DES:1305-1308). The owner's objection may not apply any more. Ask again, and run P8 against a session config.

### G5 (P2) S2f: a private `HC_SESSION` makes stray cores

`hc` starts a stopped core on most calls (PLAN:127-129). A member with a private `HC_SESSION` that runs `hc ls`
therefore creates a core, which `stop` must find and end (DES:301-302, 545-549). Simpler and teachable: the build
puts a stub `hc` first on the `PATH` of each member except the orchestrator. It prints "members do not run hc;
send a message to your hub" and exits non-zero. Keep the removal of the inherited `HC_*` variables. No private
core, no extra stop logic. The deliberate path stays open either way (DES:553-555). I found no `hc` rule in the
guard text of `docs/20-config-generator.md` (one grep; not a full read).

### G6 (P2) Other process mistakes that still rest on prompts

| Mistake | Today | Mechanism |
|---|---|---|
| Landing the wrong tip, `cd` for the push (DES:206-208) | Lead rule 20 | `land`. It has no item (D5). Small, no probes (DES:857). Do it next. |
| Check output ignored (M3, DES:597) | Scripts exit non-zero | Also make `land` refuse without a tested note for the tree, so "ran the check" is a fact, not a report. |
| `status.md` written by the wrong member (DES:505-513) | `Edit` deny, plain form only | After D1 the writer is the lead. The guard hook (ADR 0044) can refuse by path for `Bash` too; a second deny list is not needed. |
| Improve worktree removed with `git worktree remove` (DES:441-448) | Typed git | The B-197 tests found 8 silent losses with this command. Route it through `task cleanup`. |
| Questions to the owner as free text | Prompt rule R24 (DES:487-489) | The question file of G1, with a template that `task check` validates. |

---

## 3. Slice order (question 2)

### O1 (P0 for value) Reach "the owner talks to one pane and sees each blocked member" in three steps, not eight

Current order: S2a1 (A, B, C) → S2a2 → S2b → S2c1 → S2c2 → S2c3 → S2d → S2e → S2f (DES:748, 785-1013). The owner's
relay work ends only at S2c2 (DES:922-923). Proposed order:

| Step | Content | Why here |
|---|---|---|
| 1 | S2a1 landing A, plus `status`, plus `AGENT_TEAM_SESSION` (U2, U4) | In flight. The two additions are small and S2b needs them. |
| 2 | `land` | No probes, no `hc`, removes a repeated mistake at once. |
| 3 | Probes P2, P3, P6, P8, P16 and the hook probe of G2, in one owner session | They gate steps 4 and 5. Today they are spread over S2b and S2c2 (DES:1054-1067). Batch them now. |
| 4 | S2b-min: `restart`, `watch`, `read`, `stop <member>` | Useful to the outside session at once; needed by any orchestrator. |
| 5 | S2c-min: the orchestrator with the channel of G1, `AskUserQuestion` known and denied, `start` starts only the orchestrator | The owner's relay work ends here. |
| 6 | Landing B (removal) and prune | Needs real use of the process check (PLAN:32-33), which steps 4 and 5 give. |
| 7 | S2d hand-off, S2e improve phase | Lead work after 2026-12-20; mostly prompt text. |
| 8 | Landing C (viewer, spaces), S2h, S2f | Comfort and hardening. See C5. |

Reasons:

- Landing C needs five owner probes and has open failure modes (PLAN:415-428, 245). It does not block a team with
  no window (PLAN:34). Putting it before S2b delays the orchestrator by one full task cycle.
- S2c2 as written bundles gates, `task check`, deny rules and the model table (DES:911-918). After 2026-12-20 most
  of that belongs to the lead, which already exists. Split it: the orchestrator part is small.
- The hold (`B-144`) is bundled into landing C (PLAN:27). It has nothing to do with the app. Move it to landing A
  or B; a sleeping machine stops a team with or without a window.

### O2 (P2) Merge candidates

- S2c1 into S2c-min, reduced to "`AskUserQuestion` is a known tool" (see C1).
- S2d and S2e: both are now prompt and template changes of the lead. One task.

---

## 4. Design defects and contradictions (question 3)

### D1 (P1) The page describes two splits of the coordinators at once

- DES:214-216 and DES:1365-1366 say the sections "still show the split of 2026-12-13".
- Old text that now contradicts DES:1346-1353: only the orchestrator writes `status.md` and `log.md` (DES:498,
  503); each member except the orchestrator gets `Edit` deny rules for them (DES:505-507, 914-915, 924-926), which
  would lock out the lead, the new owner; the orchestrator runs `task archive`, `task clean`, the hand-off and the
  improve phase (DES:438-477); the orchestrator passes the gates (DES:405-409, 414); "the orchestrator lands the
  hand-off and the improve commit" (DES:362-363).
- `B-167` holds the rewrite and targets S2c2. It is a prerequisite of S2b too: who calls `restart` and `watch`
  depends on it. Do `B-167` as a docs task now.

### D2 (P1) The token design breaks `start --check` and the team restart by the orchestrator

- A Bash command of a member has no `CLAUDE_CODE_OAUTH_TOKEN` (PROBES50:167, Y7). "`start` from a member of a
  team: its shell has no token, so `start` refuses" (PLAN:396).
- But the orchestrator must run `agent-team start --check` after an improve commit (DES:468-471), and owns "a
  restart of the team" (DES:1341-1342). `--check` starts "a core of its own" (DES:288), which needs the token.
- `restart` of one member inside the running core works, because the core has the token (PROBES50:168, Y8).
- Fix options: the token command of U1 (a member-run `start` fetches the token itself — but then each member can
  too, which widens ADR53:66-68); or `--check` and the team restart stay with the owner; or cut `--check` (C2).
  Decide before S2b is planned.

### D3 (P1) `stop` refuses from a terminal of the core; the design ends each run with it

PLAN:215 and PLAN:902 (R6) refuse. DES:477 has the orchestrator run `agent-team stop` "as its last call (P14)".
The plan notes "step S2c decides" (PLAN:387). Landing B makes this worse: `stop` then also removes the session
folder under the caller. A detached helper (`stop --detach`, which re-executes outside the core's process group)
is the usual answer. P14 (FACTS:226) should run with it.

### D4 (P2) ADR 0053 fixes "the hub gets the task" while the design gives it to the orchestrator

ADR53:38-40 and PLAN:192-194, 873. DES:269-271 and the plan's own new text (PLAN:722-726) start only the
orchestrator and give it the task. The hub stays `development-lead` (DES:191-195). So S2c2 must amend an ADR that
is one week old. Cheap fix now: name the manifest field for what it is, the member that `start` starts with the
task (`entry`), and let the build set it to the hub today. `hub` in the manifest (PLAN:878, D4) then keeps its one
meaning.

### D5 (P2) `land` has lost its home

DES:836-858 puts `land` in S2a2 with `B-197`. `B-197` now says "Not in this item: `land` of step S2a2". A grep of
the backlog finds `land` only in `B-197`. No item, no ADR number (DES:1076 gives 0022, stale). Add an item.

### D6 (P2) "Two teams" is refused in the design and allowed in the plan

DES:90 (non-goal) and DES:262-263 refuse a second running team of the same project. PLAN:860 (F1): "Two teams can
start at the same time: a lock for the project would stop the second one." The plan also adds two lanes in one run
(PLAN:787-797) while DES:88-89 says "one task runs at a time". The plan edits DES:88 but not DES:90 or DES:262.
State the rule once: which of {two sessions of one team, two teams of one project, two lanes of one team} is
allowed.

### D7 (P2) C1 no longer holds as written

"The session folder stays the whole contract (C1)" (DES:58-59); "the commands read only the session folder"
(DES:75-76). `start` now reads `.claude/settings*.json` of each working folder (PLAN:70) and writes
`.agent-team/state/<team>/claude/<session id>/` (PLAN:77-78). Both are reasonable. The plan's edit list for the
design (PLAN:695-797) does not touch DES:58 or DES:75. Reword C1: "nothing in the user's Claude home".

### D8 (P2) `task clean` in the design keeps the unsafe git form

DES:347-354 and DES:448 use `git worktree remove`. The B-197 work replaced that after it found silent losses
(owner decision recorded in the session; `B-197` text). The design page is updated by that task for 5.2, but
DES:441-448 (the improve worktree) is a second use that the item does not name.

### D9 (P3) Stale text that the plan does not list

- DES:1069-1083: ADR numbers 0021 to 0030. The plan fixes this (PLAN:831-833). Fine.
- `docs/95-roadmap.md:21` and `docs/05-overview.md:30, 52-56` still say "message broker"; DES:1126-1129 planned
  the change "when the owner accepts the plan". It is not in the plan's file list that I read (*inference:* I did
  not read PLAN section 8).
- DES:278-283 (accept the trust prompt with keys) is replaced by the plan (PLAN:715-733). DES:1233, 1238-1241 and
  1305-1308 still argue from "the trust list of the user" (see G4).
- FACTS:216 lists P4b as S2b; DES:1050-1052 already notes it. Fine.

### D10 (P3) An already-noted risk worth a test

A session that starts again after `stop` can fail with `build again` because the app sets `keep` on terminals
(PLAN:390). With landing B the folder is gone anyway. In landing A this is a confusing error for a user who only
stopped and started. Make the message say why.

---

## 5. What to cut (question 4)

| ID | Cut | Evidence | Safety effect |
|---|---|---|---|
| C1 (P1) | **The rename `lead` → `development-lead` (S2c1).** Keep only "`AskUserQuestion` is a known tool". | The reason was that the orchestrator steps rewrite the lead's persona (DES:895-898). After DES:1334-1353 the lead keeps its job. The rename touches persona, patches, team files, prompts, docs, goldens, live tests (DES:889-894) and collides with every running lane. | None. The docs can say "the lead" as the README text of the plan already does (PLAN:818). |
| C2 (P2) | **`start --check`.** | It equals `build`, `start --hc-prefix <other>` with no task, `stop` (DES:288-293). It runs no turn (DES:291). D2 shows it cannot run from a member. After an improve step the team restarts anyway (DES:434-436), and a real `start` fails with name and screen. | None, if the improve step ends with a real restart. |
| C3 (P2) | **The private empty cores of S2f.** | G5. | None; a stub `hc` is stricter. |
| C4 (P2) | **Most of `task check` in S2c2:** the removed-lines check and the round counts (DES:365-384). | Round limits already live in the protocols (DES:414-418); the removed-line check found one defect class in one run (DES:379-380). Build them when a second run shows the need. Keep the R6 byte check, which is cheap. | Low. The merge gate (ADR 0049) stays. |
| C5 (P2) | **Landing C before the orchestrator** (defer, not delete): viewer core, links, `agent-team link`, `viewer.lock`, machine names. | PLAN:307-330, 415-428; about a third of ADR 0053 (ADR53:48-57, 74-77, 92-97). A link can restart a stopped core (PLAN:232-246). | Positive: fewer ways for a core to come back. The `--print-env` form covers the app meanwhile (PLAN:844). |
| C6 (P3) | The R23 member count in `restart` (`--max`, DES:335-340). | Two lanes change the number; the heavy-check lock (DES:561-568) is the real protection. | None. |
| C7 (P3) | `improve/<date>/status.md` resume state for the orchestrator (DES:449-452) and the result line as its own commit (DES:472-476). | The improve step is now short and frequent (ADR 0042) and owned by the lead. | None. |
| C8 (P3) | `run.json` start time, model, effort. | Already cut by the plan (PLAN:875). Agree. | — |

Do **not** cut: the process check instead of `hc server status` (PLAN:127-146); the refusal of foreign logins
(PLAN:69-70); "never answer a dialog" (DES:283); the known-entries check before removal (PLAN:274-286); the lock.

---

## 6. Claims I did not verify

- Every statement about Claude Code hook inputs (`Stop`, `Notification`, `SessionStart`) is from memory, not
  from a probe or the docs. Treat G2 and U3 as proposals that need a probe.
- That an exported `CLAUDE_CODE_OAUTH_TOKEN` overrides the stored login of the user's own `claude` (U1).
- That a cheap token check exists (U1).
- I did not read the code. "`AskUserQuestion` is not yet a known tool" rests on one grep of `internal/` and
  `library/` with no hit. "`land` has no item" rests on one grep of the backlog folder.
- Plan line numbers for sections 5, 9 and 10 were computed from partial reads; they can be off by a line or two.
