# ADR 0055: A member removes files only in its own places

- Status: Accepted
- Date: 2026-12-25
- Amends: [ADR 0044](0044-guard-hook-and-member-boundary.md) (removals, the
  session environment, git in the worktree of another task, git commands on shared
  refs, a push that removes a ref, the text that git runs, and
  `gh`), [ADR 0053](0053-start-and-stop.md) (the help of the commands that
  control the team)

## Decision

The guard gets new rules for these cases. The
[generator design](../20-config-generator.md#the-guard-and-the-member-boundary)
is the one home of their behavior and limits.

- **Removals.** A member removes files only in its own worktree, in its own data
  or probe folder in `outputs/`, and below a temporary folder. Each other
  removal is refused. The rule of ADR 0044 named the folders that no member can
  remove, so each other folder of the user passed.
- **The own worktree** is a worktree of a task that has a brief for the member.
  The guard looks at each call. The folder of the shell does not decide, because a
  `cd` into the worktree of another task is the slip that the rule stops.
- **The lead** also removes files in a task folder, and the folder itself, to clean
  up by hand. It removes no worktree, no folder that holds one, and nothing in
  `archive/`: the first is the work of a developer, the second the only copy.
- **A path that the guard cannot know** is refused. Two forms pass: an unknown
  part below a fixed start in an own place, and a variable that holds the result of
  `mktemp`, in a form where the guard knows the folder of the new path: `$(mktemp)` with
  only `-d`, `-q` and one fixed template.
  For `mv` and `zip`, which can take a folder, the start itself must be in
  an own place too, because the unknown part can be empty. For `find`, `rsync` and
  `tar` no unknown part passes, because it can also be a link.
- **A variable with a blank and no quotes** gives more than one word, as in bash.
  The guard splits it one time, before the rules. When each rule split it on its
  own, 19 of 29 forms passed that the rules refuse when they are written out.
- **A recursive `rm`** passes when the call itself says which paths go, and each one is in
  an own place and is not broad. ADR 0044 refused each one. A path from a variable passes
  only when bash surely sets the variable before, to a fixed text, and nothing in the call
  can change it out of sight of the guard. When the guard cannot tell, it refuses. The
  result of `mktemp`
  passes only as `"${D:?}"`, because `:?` stops the command when the value is empty.
  `:?` counts for each `rm`, also with no `-r`: rule 1 asks members to write it, so a safer
  form must not be refused where the plain one passes. Each other result of a program, a
  relative path, the top of a repository, a path in a `.git`, and a glob in a broad folder stay
  refused.
- **Only simple forms of a recursive `rm`** pass (OD-13, 2026-12-27). Each path is written
  out, or starts with one variable in double quotes that the same call sets. It has no brace,
  and no wildcard but a last `/*`. Each other form is refused, with a reason that shows the
  simple one. More than one review found calls with one cause: bash splits, joins and expands a word
  outside quotes, and the guard did not do the same. `$D{a,b}` gave `/*` to `rm`, a value with
  a blank gave a second path, `/tmp/{x},../proj}` left `/tmp`, and the locale changed what `??`
  names. In the simple form, a word is one path that a reader sees too, so the guard needs no
  model of these rules of bash. The form is a list of what passes, so a form that nobody
  thought of is refused. A last `/*` stays, because rule 1 shows it, and settings such as
  `dotglob` can change what it names. So they have a rule of their own.
- **A `TMPDIR` that holds the home folder** is no temporary folder. With `TMPDIR=$HOME` or a
  folder above it, each folder of the user would be an own place, and the rule would stop
  nothing there.
- **`tar --remove-files`** passes with at most one folder option, because the names before
  and after a second one belong to different folders. A call that sets `TAR_OPTIONS` runs no
  `tar`: the variable can add the option.
- **The session environment.** A command that prints each variable of the session
  into a file is refused. A dump that is only shown passes. A filter after a dump
  counts as a dump.
- **git.** For a member with a git class, a command that can change what other
  worktrees share is refused, and so is a git command that the guard does not
  know. A command that can throw away a change with no commit runs only in an own
  worktree. A throwaway repository below a temporary folder is free of both, for a
  command that acts on that repository. A command that can push under another
  name, such as `git send-pack` or an alias, stays refused there.
- **A push that can remove a ref of the remote** is refused. The user removes a
  remote branch, because no local copy can bring back the commits of others.
- **The text that git runs** from its arguments counts as a call of its own, for
  each member.
- **gh.** Only a `coordinator` uses it, with a list of forms that read, and
  `gh pr create`.
- `agent-team start --help` passes, and so does the help of `stop`, `hc` and
  `status`. Only the first word after the command counts, because in
  `agent-team hc -- --help` the later word goes to `hc`. So the guard refuses some
  forms of the help that [ADR 0054](0054-help-and-first-steps.md) allows.

## Rejected alternatives

- **A longer list of folders that no member can remove.** Each new repository or
  config of the user is missing in it.
- **The folder of the shell as the own worktree.** A `cd` is enough to make each
  worktree an own one.
- **A field in the manifest or in the constants of the guard for the task.** A
  session works on many tasks, and the build does not know them.
- **A list of bad git commands.** An alias, a program `git-<name>` and a new
  command of git get around it.
- **No look at the shared git folder of a repository below `/tmp`.** It can be a
  linked worktree of the project, which shares its refs.
- **A throwaway repository free of each git rule.** Its remote is a real one. An
  alias and `git send-pack` pushed from there.
- **Refuse each text that git runs.** `git rebase --exec 'make test'` is normal
  work.
- **`gh` for each member, with the reads only.** The login of the user can do each
  write, and one form that the list misses is enough. The lead can ask for the
  others.
- **A list of the writes of `gh`.** The next version of `gh` can add one, and an
  alias or an extension has any name.
- **Refuse each unknown path.** On the past calls it stops 12 more harmless
  removals, each one in a folder of the member.
- **The lead only in its data folder.** 144 past calls cleaned a task folder by
  hand. The owner accepts a slip in the folder of an open task for them.
- **A recursive `rm` with an unknown part below a fixed start**, as for `rm -f`. When the
  value is empty, the whole start goes.
- **Only a tested fix for each form of a recursive `rm` that a review found.** Each form needs
  one more part of a second model of bash, and the next review finds the next form: quotes
  around the variable ended two of them, and the next review found the braces and the locale.
  The fix for the braces is in too, because the same mistake let a plain `rm` and `mv` pass.
- **No recursive `rm` at all, as before.** A member and the lead clean up their own folders
  with it, and `find <folder> -delete` passes and takes as much (OD-4).
- **One look at a variable for each rule.** The rule for secrets must count each value
  that is possible. The rule for a recursive `rm` must count only one that is sure.
- **A rule for writes over a file.** It needs the own places for each program that
  writes. This is a task of its own.
- **Follow the order of the redirections for descriptors 0 and 2.** `env 2>f >&2` writes a
  file and `env >&2 2>f` does not. Two programs of a pipe and an `exec` before the dump add
  more orders. A refusal of both costs little: no past call sent a dump to one of them.
- **A list of the filters that make a dump harmless.** The list has no end, and no
  past call used such a filter.

## Rationale

A security review showed that `find <repository> -delete` and `mv <repository>
/tmp/gone` pass ([P1-2](../10-research/50-reviews-2026-12-24/security-review.md)).
The harm is uncommitted work of the user in another repository. A member needs to
remove files in three places only.

The owner decided the rule for a recursive `rm` on 2026-12-25: "Our concern with
recursive deletes is a malformed path wrecking the filesystem or deleting something
unintended. Measured recursive deletes in a known path are fine." The ban did not stop
`find <folder> -delete`, which takes as much. The harm comes from a path that the writer
did not see: a variable that is empty, or a `cd` that failed. Rule 1 of the core library
says so for each team, also for the commands that the guard does not check. The guard reads the command
before bash expands it, so it can see each of these.

A session environment went into a probe file on 2026-12-20, and the user had to
replace the secrets in it.

The tests make their forms from the help of the programs, run them in throwaway
folders, and compare what they did with the decision. A probe of this kind found a
hole that the table by hand had (`git fetch --recurse-submodules`).

The guard still catches slips and is no security boundary. A reviewer has a brief in
the task of a developer, so it can remove files in the worktree of that developer.
The design page has the full lists of what the guard does not see.

## Related

- [Generator design](../20-config-generator.md#the-guard-and-the-member-boundary)
- [Plan of this change](../80-development/plans/2026-12-25-guard-rules-plan.md):
  each design choice with its reason
