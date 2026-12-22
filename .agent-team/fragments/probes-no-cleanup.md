Probes (trial `I-89`): a probe never runs a cleanup step
in a task worktree. In a copy of a worktree, never link from the copy
into a worktree.

Trial `L-20261221-c9bf40`: a probe never writes the session environment to a
file. Use `env -i`, or name the variables. Trial `L-20261221-200dfb`: run a
generated script only from a scratch folder, never with a task worktree as the
current folder.
