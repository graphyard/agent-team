#!/bin/sh
# leftovers.sh <worktree> [<baseline file>]
# Reports what a test run left behind. It reads only, and changes nothing.
# Exit 0: clean. Exit 1: leftovers found (listed on stdout). Exit 2: usage.
set -eu

[ $# -ge 1 ] || { echo "usage: leftovers.sh <worktree> [<baseline file>]" >&2; exit 2; }
wt=$1
baseline=${2:-}
[ -d "$wt" ] || { echo "leftovers.sh: $wt is not a folder" >&2; exit 2; }

found=0

# 1. Files that git does not track and does not ignore.
untracked=$(git -C "$wt" status --porcelain --untracked-files=all | grep '^??' || true)
if [ -n "$untracked" ]; then
	echo "untracked files in the worktree:"
	echo "$untracked"
	found=1
fi

# 2. Temporary folders of the test run that are still there.
tmp=${TMPDIR:-/tmp}
stale=$(find "$tmp" -maxdepth 1 -user "$(id -u)" -newer "$wt/.git" \
	\( -name 'go-build*' -o -name 'Test*' -o -name 'agent-team-test-*' \) 2>/dev/null || true)
if [ -n "$stale" ]; then
	echo "temporary folders newer than the worktree:"
	echo "$stale"
	found=1
fi

# 3. Processes that started below the worktree and still run.
procs=$(pgrep -u "$(id -u)" -f -a "$wt" | grep -v 'leftovers.sh' || true)
if [ -n "$baseline" ] && [ -f "$baseline" ]; then
	procs=$(echo "$procs" | grep -v -F -f "$baseline" || true)
fi
if [ -n "$procs" ]; then
	echo "processes that still name the worktree:"
	echo "$procs"
	found=1
fi

[ "$found" -eq 0 ] && echo "no leftovers"
exit "$found"
