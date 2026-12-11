## Code search

When the repository has a `.codegraph/` index, call `codegraph_explore`
before grep, find or a read of files. When it has none, do not use
codegraph, and do not run `codegraph init`.

In a worktree:

1. Call `codegraph_explore` with `projectPath` set to the worktree. Then the
   search sees the task branch, not the main checkout.
2. After you change files, run `codegraph sync <worktree>` before your next
   search.
3. If `codegraph sync` reports a lock, stop and report. Do not run `codegraph unlock`.
4. If the worktree has no `.codegraph/` index, use `Read` and `Grep` there.

The index ignores itself, so a new worktree has no index. When the lead
creates a worktree, the lead sets up its index:

1. If the main checkout has no `.codegraph/` index, skip steps 2 to 4.
   The worktree gets no index.
2. Make sure that no codegraph process writes the index of the main
   checkout: no `codegraph sync` that you started runs on it. If you do
   not know, ask the user. Do not stop a process that you did not start.
3. Run `cp -R <main checkout>/.codegraph <worktree>/.codegraph`.
4. Run `codegraph sync <worktree>`.
