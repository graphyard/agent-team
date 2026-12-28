#!/bin/sh
# Check the commit messages of a branch:
#
#   sh scripts/check-messages.sh <base>
#
# It checks each commit in <base>..HEAD of the git repository in the current
# folder, and exits 1 for a message that it refuses, for a merge commit, for a
# base that is not a commit, when there is no commit to check and when it cannot
# read or search a message. The refusals are in
# docs/80-development/10-static-analysis.md, section 14.
set -eu

fail() {
	echo "check-messages: $*" >&2
	exit 1
}

if [ "$#" -ne 1 ] || [ -z "$1" ]; then
	fail "usage: check-messages.sh <base>"
fi

git rev-parse --git-dir >/dev/null 2>&1 || fail "not a git repository"

# For a negated name, for example ^HEAD, git prints "^<id>" and exits 0.
base=$(git rev-parse --verify --quiet "$1^{commit}") || base=
case $base in
'' | *[!0-9a-f]*) fail "$1 is not a commit" ;;
esac

merges=$(git rev-list --merges "$base..HEAD")
if [ -n "$merges" ]; then
	fail "merge commit $(git rev-parse --short "$(echo "$merges" | head -n 1)"): keep the history linear"
fi

commits=$(git rev-list "$base..HEAD")
if [ -z "$commits" ]; then
	fail "no commit to check in $1..HEAD"
fi

problems=0
checked=0

# flag <reason> <grep option>...: print the first line of the message that
# grep finds, and count a problem.
flag() {
	reason=$1
	shift
	status=0
	hits=$(printf '%s\n' "$message" | grep "$@") || status=$?
	case $status in
	0)
		problems=$((problems + 1))
		printf 'check-messages: %s: %s: %s\n' "$short" "$reason" \
			"$(printf '%s\n' "$hits" | head -n 1 | cut -c1-120)" >&2
		;;
	1) ;;
	*) fail "grep failed on the message of $short" ;;
	esac
}

for commit in $commits; do
	checked=$((checked + 1))
	short=$(git rev-parse --short "$commit")
	message=$(git log -1 --format=%B "$commit") || fail "cannot read the message of $short"
	message=$(printf '%s\n' "$message" | tr '\r' '\n')
	flag "an attribution line" -i -E -e '^[[:space:]]*co-authored-by:'
	flag 'a "Generated with" line' -i -e 'generated with'
	flag "a process word" -i -E -e '(^|[^[:alnum:]])(wave|round|slice|phase|batch|stage)[ -]?[0-9]+([^[:alnum:]]|$)'
	flag "a process word" -E -e '(^|[^[:alnum:]])T-[0-9]+([^[:alnum:]]|$)'
	flag "a line of a conflict, which git commit --no-edit --cleanup=strip removes" -e '^# Conflicts:$'
done

if [ "$problems" -ne 0 ]; then
	fail "$problems problems in $checked commits"
fi

echo "check-messages: checked $checked commits"
