#!/bin/sh
# Run deadcode and fail when it reports an unreachable function:
#
#   sh scripts/deadcode-check.sh <deadcode> [flags] <package>...
#
# deadcode exits 0 when it finds dead code, so this script fails on its
# output. A deadcode that fails also fails the script (set -e). The design is in
# docs/80-development/10-static-analysis.md.
set -eu

if [ "$#" -lt 1 ]; then
	echo "deadcode-check: usage: deadcode-check.sh <deadcode> [flags] <package>..." >&2
	exit 1
fi

out=$("$@")
if [ -n "$out" ]; then
	printf '%s\n' "$out" >&2
	echo "deadcode-check: the functions above are unreachable; remove them, or call them from a test" >&2
	exit 1
fi
