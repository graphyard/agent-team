<!-- markdownlint-disable -->
# S2a1 early code review (start / stop / hc, landing A)

Date: 2026-12-24. Branch `task/2026-12-23-start-stop`, worktree under
`~/.local/share/agent-team/work/agent-team-dogfood-ae45a8b5/default/2026-12-23-start-stop/worktrees/agent-team-dogfood`.
Read-only review of 17 commits on main plus the uncommitted work in progress (most of the product code:
`internal/teamcore/`, `internal/session/open.go`, `cmd/agent-team/*`). The developer was still editing:
the plan file changed while I read it (section 2 lock text, section 7 fake text).

## Summary

- **No P0 or P1.** `go vet ./...` is clean, and `go test ./... -short -count=1` passes in all 16 packages
  (teamcore 12.8 s). I did not run the live tests.
- **Secret handling is sound in `start`.** The token goes only into the environment of `hc server start`. It is
  never in argv, `run.json`, `.claude.json` or `claude --version`. Stdout, stderr and the returned error mask it,
  also when a screen wraps it. Tests check each call's environment (start_internal_test.go:253, :456).
- **Landing A code looks complete against the plan.** Every T1–T5 test in section 7 exists. The open items are
  LC1/LC2 (the owner's live checks), the `.coverage-baseline.json` entry for `teamcore`, and the docs I did not
  check word for word. Landings B and C have not started, as planned.
- **P2 (4):** (1) `hc get` exit 3 is read as "the core ended", and the report then also says "the core runs".
  (2) `stop` finds its own terminal only by `HC_SESSION`, so a private per-member `HC_SESSION` (a blocker) breaks
  that check. (3) The environment is built by removing names from the caller's, and one slice serves the core, the
  `hc` CLI and `claude`, so the env allow-list (a blocker) needs a split first. (4) The user's Claude folder is
  only known at `start`, so build-time Read deny rules cannot name it (a blocker).
- **P3 (11):** error texts with no next step or the wrong variable, a symlinked `run.lock`/`.claude.json`, an
  existing config that is reused unchecked, attach by name, and some small items.

## Findings

### P2-1 Exit 3 of `hc get` treated as "core ended"; contradictory report

`internal/teamcore/member.go:409-410`, `:377-382`; `internal/teamcore/start.go:539`.

- `look` returns false on exit code 3 ("terminal not found"). `wait` then marks **every** member
  `"the core ended during the start"` and clears its address. Exit 3 can also mean the core runs and only this
  terminal is gone. `TestStartCoreEnds` (start_internal_test.go:1161) shows exactly that case: the fake core
  is alive and only `t2` is not found.
- `report` then prints `the core <name> runs. Look at the member and answer it, or stop the team`. This
  contradicts the reason two lines above it.
- *Inference from U2:* if the core really died, the `hc get` that returned 3 has already started a new, empty
  core with the session's folders. `stop` will find it and end it, so the next steps still work, but the text
  should tell the user.
- **Fix:** after an exit 3, call `findCore`. If the core is down, report "the core ended during the start; an
  hc call may have started an empty one: run agent-team stop <dir>". If it runs, mark only that member
  ("its terminal is gone") and keep polling the others. Make `report` choose its last line from that state.
  In `TestStartCoreEnds`, assert the text and add a case where the core is really down.

### P2-2 Own-terminal detection depends on `HC_SESSION` (blocks the "private HC_SESSION" blocker)

`internal/teamcore/stop.go:424`, `:506`.

- `stop` refuses when `HC_SESSION` of the caller equals the core name. Once each member gets a private
  `HC_SESSION`, as the security blocker plans, this check no longer matches inside the team. A member could then
  run `agent-team stop` and end its own core in the middle of step 6. Even today, `env -u HC_SESSION` gets past
  it. That is acceptable as a usability check, but not as a boundary.
- **Fix:** on Linux, walk the parent chain from `os.Getppid()` through `/proc/<pid>/stat` and refuse when an
  ancestor is the `hold` or `serve` PID of the core that `findCore` returned. Keep the `HC_SESSION` check for
  macOS (`stopBlind`). This also covers the orchestrator question (P14) without relying on the environment.

### P2-3 Environment built by subtraction, one slice for three uses (blocks the env allow-list blocker)

`internal/teamcore/config.go:190-203` (`membersEnv`), `host.go:200-204` (`coreEnv`), `start.go:390`, `:481`;
`member.go:340`, `:408`, `:445`.

- `r.env` is the caller's environment minus `HC_*`, XDG, the token and (in a Claude caller) `CLAUDE*`/`AI_AGENT`.
  The same slice goes to `hc server start` (plus the token), to every `hc run`/`get`/`read`, and to
  `claude --version`. The allow-list for members must apply only where it reaches the members. The `hc` CLI calls
  need the caller's `PATH`, `HOME` and so on.
- *Inference:* the plan says the terminals get the core's environment. If `hc run` instead forwards the client's
  environment to the new terminal, the allow-list must also apply to `r.env`. The contract test should pin which
  of the two is true.
- **Fix (small, now):** split this into `cliEnv` (for `hc` and `claude` calls) and `serverEnv` (for
  `hc server start`: the allow-list plus the token plus the four set variables). Then the blocker becomes one
  function. Add a contract fact: a variable that is set only on the `hc run` client does or does not reach the
  terminal.

### P2-4 The user's Claude folder is decided at `start`, but deny rules are written at `build`

`internal/teamcore/config.go:96-108`; `internal/claude/guard.py:618-621`.

- The Read-deny blocker for secret paths (for example `<user config>/.credentials.json`) can be enforced in two
  places. The guard reads `AGENT_TEAM_USER_CLAUDE_DIR` at run time, so that works. Static
  `permissions.deny` `Read(...)` rules are written by `build` into `settings.json`, before `start` knows the
  folder. A user with a non-default `CLAUDE_CONFIG_DIR` would then get deny rules for `~/.claude` only.
- **Fix:** do one of these. (a) Compute the user folder at build time with the same function, and have `start`
  refuse when its answer differs from the one in the manifest. (b) Put the secret-path Read check only in the
  guard and its Read matcher, and document that. In both cases, leave the session configs under
  `state/<team>/claude/` readable (the improve step reads the transcripts). The current code leaves them
  readable.

### P3

| # | Where | Problem | Suggested fix |
|---|---|---|---|
| 1 | config.go:96-107 | `userConfig` always names `AGENT_TEAM_USER_CLAUDE_DIR` in the "relative" error, also when the relative value came from `CLAUDE_CONFIG_DIR` or from an empty `HOME` (giving `.claude`). The user is told to fix a variable they never set. The test (`TestStartNamesUserConfig` "relative") pins the wrong name. | Name the variable that gave the value. For an empty `HOME`, say that `HOME` is not set. |
| 2 | config.go:51 | `run env -u X agent-team start <session>` prints a literal `<session>`. | Use the session path, quoted with `herdr.ShellQuote`. |
| 3 | start.go:465 | `another agent-team command works on this session` gives no next step. A `start` holds the lock for up to 120 s, so a `stop` from a second shell fails here. | Add "wait for it to end, or press ctrl+c in it". |
| 4 | process.go:222 | `the team runs already: <name> (PID…)` gives no next step. | Add the attach and `agent-team stop <dir>` lines that `report` prints. |
| 5 | config.go:153-157 | When `.claude.json` is there, `writeConfig` returns at once. It does not check that the file is a regular file (a link passes, because `Lstat` only tests that it exists), and it does not enforce 0600/0700 on reuse. If an earlier run left a file without trust keys (for example a newer `claude --version` wrote one and the version check then failed), every later start fails at the trust dialog with no hint. | Refuse a link or a non-regular file. Fix or refuse wrong modes. If `projects` lacks a trust path, name the file in the error. Plan O6 ("leave it as it is") still holds for the content. |
| 6 | start.go:454 | `OpenFile(run.lock, O_CREATE)` follows a link named `run.lock`. | Add `syscall.O_NOFOLLOW`. |
| 7 | start.go:525-530 | The printed attach command uses the member **name**. The plan (4.1, N7) says a finished terminal of an earlier start can have the same name, which is why `start` keeps the address. *Inference:* after a second start of a session, `attach <name>` can open the old terminal. | Check in the contract test which terminal `hc attach <name>` picks. If it is ambiguous, print the address too. |
| 8 | start.go:468 | `lock` reads the session again (plan O1) but throws the result away and keeps the session read before the lock. This is harmless today. Landing B's removal should use the copy read after the lock. | Return the new `*Session` from `lock`. |
| 9 | stop.go:414 | `kept <claude config>` is printed even when that folder was never made (a session that never started). | Print it only if it exists. |
| 10 | hc.go:278, stop.go:513 | `agent-team hc` and `stop` do not mask anything. `agent-team hc <s> -- read <member>` prints a member's screen as it is, so a token that a member printed reaches the user's terminal (or a log). This is outside the plan's scope (B7 covers `start` only), but worth one line in ADR 0053. | Document it, or wrap stdout with `maskWriter` when the caller has the token and stdout is not a TTY. |
| 11 | .coverage-baseline.json | It has no `teamcore` entry. Plan section 8 lists it as a dependent of the new package. | Add the entry before the landing. |

Notes that are not defects:
- The token is in the environment of the core and of every member, as planned. The security review's P0 covers this
  (`/proc/<pid>/environ`). The code does not make the four planned blockers harder to add, apart from P2-2, P2-3
  and P2-4. Refusing `git config` writes only touches `guard.py`, which this branch changes in a small,
  self-contained way (guard.py:618-624).
- `settingsLogin` (config.go:86) also refuses `null` and non-string values in `env`. That errs on the safe side.

## Checks against the review brief

- **Correctness:** apart from P2-1, the state machine follows 3.1 and 3.2. `findCore` checks the states in a
  priority order, `sameFolder` uses `os.SameFile` and falls back to comparing text, the hub starts last and gets
  the task, and the auto-mode footer check uses `\b`. The core-state code that `start` and `stop` share is
  consistent: `stop` ends `coreOurs`, `coreOtherName` and `coreHolderOnly`, and refuses `coreNameTaken` and
  `coreUnreadable`.
- **Plan deviations:** none that matter. The one I found: the plan's lock text says each command "reads the
  manifest again", and the code only validates it (P3-8). The live edits to the plan file (the in-process fake,
  and `LOCK_UN`) match the code (start.go:448-475).
- **Secrets:** the token is in no argv, no file and no error text from `start`. `claude --version` and every
  `hc` call except `server start` run without it, and tests check this:
  `TestStartStartsEachMember`-style env checks at start_internal_test.go:253 and :456, and `TestTokenNowhere`
  (6 counted cases, 5-byte chunks, stdout/stderr/error/every file under the project, wrapped screen with `│`).
  Partial tokens on a screen are not masked, as the plan says. The live test logs only masked output
  (startstop_test.go:120, :129).
- **Session Claude config:** the folder and its `claude/` parent are refused when they are links. The folder is
  0700 (MkdirAll plus Chmod), and `.claude.json` is 0600, written through a temp file and a rename
  (`project.WriteFile`). Trust entries are only the `EvalSymlinks` targets of `trust_paths`, the version must
  match `^\d+\.\d+\.\d+$`, and `claude --version` runs with the session config and without the token. Gaps are
  in P3-5.
- **`stop` file removal:** landing A removes nothing (`stop` prints `kept`). The removal (4.4, landing B) has
  no code yet, so there is nothing to review. Its design, with `os.OpenRoot`, a rename to `.tmp-removed-`, a
  list of known entries and `RemoveAll` (which does not follow links), looks right.
- **Error messages:** most name a cause and a next step (`build again`, `claude setup-token`, `env -u`,
  `use a shorter --hc-prefix`, `close the window first`, the hand-written link recipe). The exceptions are P2-1
  and P3-1 to P3-4.
- **Test quality:** good. Cases are counted (`testutil.CountCases`), each table row has a mutant, time uses
  `testing/synctest`, the fake's answers are files in `testdata/hc/` copied from the probes, and a contract test
  runs on both the fake and real `hc` (`TestContract` and `TestLiveContract`). Weak spots: `TestStartCoreEnds`
  pins the conflation in P2-1 and asserts only the count. `TestStartNamesUserConfig` pins the wrong variable
  name (P3-1). No test covers a `.claude.json` that is a link, or one with wrong modes, that is already there.

## Plan tasks: done vs not started

| Item (plan sections 1, 7, 8) | State |
|---|---|
| `skillOverrides` auto-mode-setup off (B-148), goldens, `TestSettingsTurnOffAutoModeSetup` | Done (committed) |
| Manifest `session_dir` and `hub`, `TestManifestHub`, goldens | Done (committed) |
| Guard protects `AGENT_TEAM_USER_CLAUDE_DIR` and `STATE/claude`, with its 2 tests | Done (committed) |
| `session.Open` (the checks of section 2), `TestOpen` and `TestOpenRefuses` | Done (uncommitted) |
| `internal/teamcore`: process check, env, Claude config, start, stop, hc, print-env | Done (uncommitted) |
| `cmd/agent-team` start/stop/hc, usage, `TestCommandsInDocs` | Done (uncommitted) |
| All T1–T5 tests of the section 7 table, plus the extras listed in the plan | Present, passing (`-short`) |
| Contract test (fake + `-tags live`), `TestLiveStart`, `TestLiveStartTrustPrompt`, `TestLiveStop` | Written. The live runs are not done here. |
| `procsWithEnv` replaced in `checks_test.go` | Done (uncommitted, -59 lines) |
| ADR 0053, status lines of ADR 0001 and 0044, B-226/B-041/B-055/B-148 moved to done | Done |
| README, generator page, orchestrator page, process-feedback texts (9.2–9.5) | Edited (uncommitted). Not checked word for word against section 9. |
| `CLAUDE.md` package map | Done |
| `.coverage-baseline.json` entry for `teamcore` | **Not done** |
| LC1 (made-up token) and LC2 (restart, token in herdr files) | **Owner, not run** |
| Landing B (`--keep`, removal, `TestRemove*`) | Not started (by plan) |
| Landing C (viewer, `--app`, hold, `link`) | Not started (by plan) |
