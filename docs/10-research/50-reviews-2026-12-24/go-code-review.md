<!-- markdownlint-disable -->
# agent-team Go CLI: whole-codebase review (main 4e78abfc, 2026-12-24)

## Summary

- Scope: `cmd/agent-team` and all of `internal/` (about 16k lines of non-test Go), plus the generated
  Python hooks (`internal/claude/*.py`). `.worktrees/` was skipped. Read-only. `go vet ./...` and
  `go test ./... -count=1 -short` both pass (exit 0). A scratch binary was built in /tmp to try the CLI help paths.
- No P0 or P1 found. The risky areas are well defended: archives unpack through `os.Root`, source
  copies follow links only inside the checkout, git runs with a cleaned `GIT_*` environment, files are
  written to a temp file and renamed, session folders are built in a temp folder and renamed, shell
  quoting is tested with spaces and quotes, and the guard fails closed.
- 6 P2 findings. Correctness: a relative library `git:` path is resolved against the working folder,
  not the project. The launch script passes on the caller's `CLAUDE_CONFIG_DIR` (touches S2a1). The hc
  template front matter is written without escaping, which is unsafe for a project root that has `'`
  (inference). Usability: no `--help`/`help`, `-h` prints "flag: help requested", the "core changed (0.1.0 → 0.1.0)"
  message, and no next step when there is no project.
- 9 P3 findings: duplicated fetch-and-load logic, three copies of the YAML type helpers, two identical
  `ValueError` types, exported functions that only tests call, `build` resolves the team twice, and
  `update` skips the task template check that `validate` does.
- Docs (`docs/20-config-generator.md`) mostly match the code. They differ in 3 places: "task check
  writes nothing" (it can write the cache and clone), the hc template `command:` (it is
  shell-quoted), and the `validate` usage line.
- The usability findings are in their own ranked section (U1 to U8), as the owner asked.

Tags: **[S2a1]** = the finding touches `agent-team start/stop`, the per-session Claude config or
`guard.py`. **[B-197]** = it touches `task cleanup`. "Inference" = not proven by a test or a run.

---

## Correctness, structure and tests

### P2-1. Relative library `git:` path resolves against the working folder, not the project

- `internal/gitcache/gitcache.go:283-298` (`Key` → `localKey` → `filepath.Abs`), `:393`
  (`clone` with `dir == ""`), `:204` (`ls-remote` with `dir == ""`).
- Scenario: `project.yaml` has `libraries: [{name: mine, git: ../mylib, ref: v1}]`. `project.Find` walks
  up from any subfolder. So `cd repo/sub && agent-team lock` runs `git ls-remote -- ../mylib` and
  `git clone -- ../mylib` against `repo/mylib`, not `../mylib` next to the repo. It resolves a different
  repository or fails. The cache key is also the SHA-256 of the cwd-based absolute path. So the same lock gives
  different cache folders from different folders, `build` misses the cache and clones again (or fails).
- The schema (`project.json`: `git` is any non-empty string) and `Key` accept a local path, so this is a
  supported input. No test covers a relative path (the tests use `/tmp/a` and `file:///tmp/a`).
- Fix: in `project.parse`, make a `git:` value absolute against `p.Root` when it is not a URL, not scp
  form and not absolute. Then add a test that runs `lock` from a subfolder. Or reject relative paths
  in the schema with a message that asks for an absolute path or `file://`.

### P2-2. The launch script inherits `CLAUDE_CONFIG_DIR` (and other Claude variables) from whoever starts herdr [S2a1]

- `internal/session/launch.go:526` unsets only `XDG_CONFIG_HOME` and `XDG_STATE_HOME`.
- Scenario: the owner runs the herdr core from a shell where `CLAUDE_CONFIG_DIR=/x/alt`. Every member
  then reads `/x/alt` (login, plugins, `CLAUDE.md`). The same session folder gives a different setup
  in a shell without the variable. The guard protects `$CLAUDE_CONFIG_DIR` from its own environment
  (`guard.py:613-620`), so the guard and the member agree. But the build output no longer fixes the
  config, while section 9.1 says these behaviors are "always set explicitly".
- The same holds for other inherited Claude variables (for example `ANTHROPIC_BASE_URL` and
  `CLAUDE_CODE_USE_BEDROCK`). Inference: not tried.
- Fix (for S2a1, which adds a per-session config): the launch script should `export
  CLAUDE_CONFIG_DIR=<session config>`. S2a1 should choose the source config to seed from, and record
  that choice: `$CLAUDE_CONFIG_DIR` of the `start` caller when it is set, else `~/.claude`. This is
  the owner's open question. Then add the variable to `FixedEnv`-style protection, so that a persona
  `env` cannot change it by accident.

### P2-3. hc template front matter is written without escaping (inference)

- `internal/herdr/herdr.go:242-247`. `description`, `ready`, `submit` and `stop` are written raw.
  `command:` is written as `ShellQuote(launchPath)`.
- Scenario A: the project root is `/home/u/it's` (allowed: `RootCharError` says a `'` is fine). The
  front matter then holds `command: '/home/u/it'\''s/.agent-team/sessions/…/launch'`. If hc reads
  the front matter as YAML, this is a broken single-quoted scalar. If hc reads it as a shell word,
  it is right. `TestPathWithSpacesAndQuotes` runs `launch` and the hook command, but not hc's parse
  of the template.
- Scenario B: a persona sets `ready: "# "` or `ready: "> "`. YAML reads `#` as a comment, and a
  value with a trailing space loses the space.
- Fix: check how hc parses the template (one probe). Then emit each value in the form that parser
  needs, for example as a JSON or YAML double-quoted string. Add a golden case with a `'` in the root
  and a `ready` that holds `#`. Fix the doc line in 9.3 as well (see D2).

### P2-4. `OpenNoFetch` still fetches libraries over the network

- `internal/resolve/env.go:164` (`openLibs` calls `gitcache.Fetch`). Callers: `validate`, `explain`,
  `task check` (`cmd/agent-team/commands.go:283, 322, 394`). `library.CoreFrom` also writes the core cache.
- Scenario: a fresh machine, or a cleared cache. `agent-team task check <folder>` clones each
  extension library, so it needs the network and credentials. Docs 10 and 10.1 say "Writes
  nothing". The name `OpenNoFetch` says the opposite.
- Fix: rename it (for example `OpenNoPrepare`), or make it fail with "run agent-team fetch" when the
  cache lacks a commit. Then fix the doc sentence (D1).

### P2-5. `update` checks the teams but not the task templates, while `validate` checks both

- `cmd/agent-team/commands.go:249-266` against `:291`.
- Scenario: `agent-team update mylib` moves to a commit whose `task-templates/` are broken
  (`resolve.TaskTemplates` fails). `update` writes the lock anyway. Then `validate`, `build` and
  `task check` all fail. Doc 10 says update "validates every team" and "writes no lock file" when a
  step fails.
- Fix: in `cmdUpdate`, call `resolve.TaskTemplates(env)` once after the team loop, and count its
  failure as `failed`. Add a test with a broken template in an extension library.

### P2-6. The guard's refusal log hides `NAME=value` values but no other secret forms [S2a1]

- `internal/claude/hookcommon.py:23-28` (`mask`) and `:37`.
- Scenario: a refused `curl -H 'Authorization: Bearer sk-…' …`, or `gh auth login --with-token abc`.
  The first 100 characters go to `.agent-team/state/<team>/refusals-<m>.log` without the token
  hidden. The log is 0600, but the lead and the process steward read it, and quote lines in reports.
- Fix: also hide the word after `Bearer `, the value of `--token`, `--password` and `-p` and the like,
  and a URL `user:pass@`. Or log only the program name and the rule. Add cases to
  `guard_record_test.go`.

### P3-1. Fetch-and-load of locked libraries is written twice

- `internal/locking/locking.go:202-231` (`fetchAll`) and `internal/resolve/env.go:155-175` with
  `loadLocked` (`:198-213`). Both build `gitcache.Item`s, fetch, `library.Load`, check the name
  (`NameMismatchError`) and set `Commit/Git/RefName`. `locking.Fetch` (`sources.go:346-353`) is a third,
  smaller copy.
- Risk: a change to one (for example a new check) misses the other.
- Fix: export one `locking.LoadLocked(ctx, cacheDir, []LockedLib)`, and call it from both.

### P3-2. Three copies of the "any → string list / int / map" helpers, and two identical `ValueError` types

- `internal/herdr/herdr.go:57-69,115-131,208-224` (`asInt`, `stringList`, `stringMap`),
  `internal/claude/claude.go:498-573` (`reader.list/number/str/obj`), and `internal/resolve`
  (`stringList`, `asMap`).
- `herdr.ValueError` (`herdr.go:30-46`) and `claude.ValueError` (`claude/errors.go:153-165`) have the
  same fields and the same message format, but different sentinels. A caller must check both.
- Fix: move the helpers to one internal package (`internal/persona` or `resolve`), and keep one
  `ValueError`.

### P3-3. `herdr.ShellQuote` is the shell quoting of the whole build

- `internal/herdr/herdr.go:326`, used by `session/launch.go` and `claude/hook.go`. The claude package
  then depends on herdr only for quoting.
- Fix: move it to a small `internal/shell` package. No change in behavior.

### P3-4. Exported functions that only tests call

- `library.CoreHash` (`internal/library/core.go:65`), and `resolve.Render`
  (`internal/resolve/vars.go:93`). `gitcache.Command` (`gitcache.go:118`) only wraps the private
  `gitCommand`. `readLock` (`cmd/agent-team/commands.go:160-166`) only passes through `project.ReadLock`.
- Fix: make the first two unexported, or move them to `export_test.go`. Keep one of
  `Command`/`gitCommand`. Inline `readLock`.

### P3-5. `session.Build` resolves the team twice when there is no `--id`

- `internal/session/session.go:141` → `sessionID` → `e.Team(..., resolve.Vars{})` at `:189`, then again
  at `:147`.
- Cost: a full merge, include expansion and file hashing run twice. The first pass also runs with
  empty vars. A persona value that a check reads with `{{session.dir}}` is then checked against "". Inference:
  it did not fail in the tests.
- Fix: get the team name from a light read of the team ref, or build the ID after one resolve with
  placeholder vars, and then render.

### P3-6. `lock` writes a lock without checking any team

- `cmd/agent-team/commands.go:219-233`. `update` checks every team before it writes (`:249-266`), but
  `lock` does not.
- Scenario: you change `project.yaml` to a library ref whose personas are broken. `lock` succeeds, and
  the next `build` fails.
- Fix: share the team check (and the template check, P2-5) between `lock` and `update`.

### P3-7. The lock and `.gitignore` writes do not fsync before the rename

- `internal/project/lock.go:232-253` (`writeFile`).
- Scenario: a power loss just after `lock` can leave an empty `agent-team.lock` on some filesystems
  (inference).
- Fix: call `tmp.Sync()` before `Close`. It costs very little.

### P3-8. `IsAncestor` clones the full history again for each call

- `internal/gitcache/gitcache.go:494-511`. Each `update` of a branch-tracked source makes a new
  `--bare --filter=blob:none` clone in `$TMPDIR`.
- Fix: run `git fetch` into the cached bare clone when one exists. This is low priority.

### P3-9. Test gaps for behavior that a user depends on

- The CLI help paths (`--help`, `help`, `<cmd> -h`, `task` alone) have no test (see U1 and U2).
- A relative library path run from a subfolder (P2-1).
- How hc parses a template with a `'` in the root, or a `ready` with `#` (P2-3).
- `update` with a broken task template in a library (P2-5).
- A secret form in the refusal log other than `NAME=value` (P2-6).

---

## Usability and user experience (ranked)

### U1 (P2). No help command: `--help` and `help` are "unknown command"

- `cmd/agent-team/main.go:65-82`. I tried this with a scratch binary: `agent-team --help` and
  `agent-team help` both print `agent-team: unknown command "--help"` and the usage, with exit 2.
- Fix: treat `help`, `-h` and `--help` as a request for the usage text: print it to stdout and exit 0.
  `help <cmd>` prints that command's synopsis.

### U2 (P2). `<cmd> -h` prints "flag: help requested" as an error

- `cmd/agent-team/commands.go:127-130`. I tried `agent-team build -h`. It prints
  `agent-team build: flag: help requested`, the usage line, and exits 2.
- Fix: check `errors.Is(err, flag.ErrHelp)`. For a help request, print the synopsis and one line for
  each flag, then exit 0. The flag set has no usage strings (`""`), so add them.

### U3 (P2). "core changed (0.1.0 → 0.1.0)" shows two equal versions

- `internal/project/lock.go:53-58`, `:284-285`. The check compares the content hash, but the message
  shows `version.Version`, which is fixed at `0.1.0` (`internal/version/version.go:9`). After any change to the
  core library, the user reads "core changed (0.1.0 → 0.1.0); run agent-team lock to accept".
- Fix: when the versions are the same, show the short hashes:
  `core library changed (sha256:ab12… → cd34…, same version 0.1.0); run agent-team lock to accept`.

### U4 (P2). No next step when there is no project

- `internal/project/project.go:158`. The message is `agent-team: no .agent-team/project.yaml found from /tmp/x`
  (tried).
- Fix: add the next step: `…; run agent-team in a project, or create .agent-team/project.yaml (see
  docs/20-config-generator.md section 7.2)`. There is no `init` command. Say so, or add one later.

### U5 (P3). `agent-team task` says "unknown command"

- `cmd/agent-team/main.go:68-71`. `agent-team task` (tried) and `agent-team task foo` both print
  `unknown command "task"` (or "task foo") and the full usage.
- Fix: `task` with no subcommand, or an unknown one, should say `agent-team task: missing or unknown
  subcommand; use: task check`. Keep this in mind for B-197, which adds `task cleanup` **[B-197]**: the
  two-word dispatch at `main.go:68` must also learn `cleanup`, and the message should list both.

### U6 (P3). Flag errors show the flag with one dash

- `agent-team build --bogus` (tried) gives `flag provided but not defined: -bogus`. The usage text
  uses `--`.
- Fix: rewrite the Go flag message, or print `unknown flag --bogus`.

### U7 (P3). Errors that name a problem but not a fix

- `session.InvalidIDError` (`session.go:63`): "invalid session id X". Add the rule: "1 to 63 lowercase
  letters, digits and hyphens, not starting with a hyphen".
- `session.ExistsError` (`session.go:78`): add the path and "use another --id".
- `explain` with an unknown member (`commands.go:430`): list the member names of the team.
- `WorkRootCharError` (`resolve/workroot.go:82-84`): say that the data folder comes from
  `XDG_DATA_HOME` (or `~/.local/share`), and which characters to avoid.
- `RootCharError` (`workroot.go:201-206`): suggest moving or renaming the project folder.

### U8 (P3). The usage text does not match what some commands do

- `validate` says "merge and check the schema", but it also checks the task file templates
  (`commands.go:291`).
- `explain` says "print the merged persona and the files that contributed". It also prints the
  effective configuration (doc 10 says so).
- `task check` uses the project of the working folder, not the project of the `<task folder>`
  (`commands.go:322`). If you check a folder of another project, its templates are not used, and
  nothing tells you. Say this in the usage, or find the project from the task folder.

---

## Doc drift (`docs/20-config-generator.md`)

- D1 (P3): Section 10 (line 2301) and 10.1 (line 2332) say `task check` "Writes nothing". It can
  clone libraries into the cache and write the core cache (P2-4).
- D2 (P3): Section 9.3 (line 2221) says `command: <absolute path to launch>`. The code writes the path
  shell-quoted (`herdr.go:243`). Say "shell-quoted". This depends on P2-3.
- D3 (P3): The `validate` row in section 10 and the usage line do not mention the template check (U8).
- Checked and matching: section 9 layout and permissions; 9.1 flags, built-in plugins, `FixedEnv`, the
  guard's protected files, `CLAUDE_CONFIG_DIR` handling, the fail-closed hook command, the refusal
  log format, the list of denied tools; 9.2 launch steps; 9.4 manifest fields; section 10 git
  environment and `.gitignore` writers.

---

## Areas reviewed with no finding

- `sources/release.go`: tar unpack through `os.Root`, rejects `..` and absolute paths, checks links
  after the unpack, size limits, checks the hash before the rename. One small point: a dangling link
  inside the folder is reported as "points outside the folder".
- `sources/prepare.go`: the copier follows links only inside the checkout (`os.Root`), finds cycles, and
  `git apply` runs with a ceiling and without global config.
- `session`: build in a temp folder and rename, `ExistsError` on a race (ENOTEMPTY maps to `ErrExist`),
  validated IDs, file modes set exactly.
- `project`: `.gitignore` merge as git reads it, rename-based writes, a symlink is refused.
- `claude.Map` and the hook command: values are JSON-encoded into Python constants, and every shell word is
  quoted.
- `guard.py` (skimmed: path functions, `protected`, `check_call`, `main`): it resolves real paths, and an
  unknown exception fails closed by exit status. **[S2a1]**: S2a1 changes the guard, so this was not a full review.
