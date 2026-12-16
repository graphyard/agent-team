## Code search

When the repository has a `.codegraph/` index, call `codegraph_explore`
before grep, find or a read of files. When it has none, do not use
codegraph, and do not run `codegraph init`.

In a worktree:

1. Call `codegraph_explore` with `projectPath` set to the worktree. Then the
   search sees the task branch, not the main checkout.
2. After you change files, run `codegraph sync '<worktree>'` before your next
   search.
3. If `codegraph sync` reports a lock, stop and report. Do not run `codegraph unlock`.
4. If the worktree has no `.codegraph/` index, use `Read` and `Grep` there.

Git does not track the index, so a new worktree has no index. The
`.gitignore` in `.codegraph/` ignores each file there but itself. So
unless the repository also ignores `.codegraph/`, git shows that file as
untracked, and a worktree with an index is not clean. When the lead
creates a worktree, the lead sets up its index:

1. If the main checkout has no `.codegraph/` index, skip steps 2 to 4.
   The worktree gets no index.
2. Do not copy while a `codegraph sync` or `codegraph index` that you
   started runs on the main checkout. A running `codegraph serve` (the MCP
   server) can write the index, because it may watch the main checkout. Copy
   only when the last change to the main checkout is synced. If you are not
   sure, ask the user. Never stop a process that you did not start.
3. Run `cp -R '<main checkout>/.codegraph' '<worktree>/.codegraph'`.
4. Run `codegraph sync '<worktree>'`.
