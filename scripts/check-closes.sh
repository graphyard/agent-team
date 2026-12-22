#!/bin/sh
# Check the items that a branch closes against the Closes line of a file:
#
#   sh scripts/check-closes.sh <base> <file>
#
# The file has exactly one line that starts with "Closes:". The words after it
# are item IDs, or the one word "none". The script compares these IDs with the
# item files in backlog/done/ and backlog/closed/ at HEAD that are not there at
# <base>. It prints each ID of the difference with its side and exits 1 when the
# two sets differ. It also exits 1 for a file with no such line or with more than
# one, for a line with no word, for a word that is no item ID, for a base that is
# not a commit and for a file that is not there. It gives the same result in each
# folder of the repository. An item file that moves out of done/ or closed/ is a
# reopen: it is in no set. The design is in
# docs/80-development/60-backlog-and-indexes.md.
set -eu

fail() {
	echo "check-closes: $*" >&2
	exit 1
}

if [ "$#" -ne 2 ] || [ -z "$1" ] || [ -z "$2" ]; then
	fail "usage: check-closes.sh <base> <file>"
fi

git rev-parse --git-dir >/dev/null 2>&1 || fail "not a git repository"

# For a negated name, for example ^HEAD, git prints "^<id>" and exits 0.
base=$(git rev-parse --verify --quiet "$1^{commit}") || base=
case $base in
'' | *[!0-9a-f]*) fail "$1 is not a commit" ;;
esac

[ -f "$2" ] || fail "$2 is not a file"

lines=$(grep '^Closes:' "$2") || lines=
if [ -z "$lines" ]; then
	fail "$2 has no line that starts with Closes:"
fi
if [ "$(printf '%s\n' "$lines" | wc -l)" -ne 1 ]; then
	fail "$2 has more than one line that starts with Closes:"
fi

set -f # A word on the Closes line is never a pattern for file names.
id_re='B-(00[1-9]|0[1-9][0-9]|[1-9][0-9]{2,})'
words=$(printf '%s\n' "$lines" | tr -d '\r' | sed 's/^Closes://' | tr ',' ' ')
ids=
none=0
for word in $words; do
	if [ "$word" = none ]; then
		none=1
	elif printf '%s\n' "$word" | grep -q -E -x "$id_re"; then
		ids="$ids$word
"
	else
		fail "$word is not an item ID"
	fi
done
if [ "$none" -eq 0 ] && [ -z "$ids" ]; then
	fail "the Closes line of $2 names no item: write none for no item"
fi
if [ "$none" -eq 1 ] && [ -n "$ids" ]; then
	fail "the word none has other words on the Closes line"
fi

folders="docs/80-development/backlog/done docs/80-development/backlog/closed"

# ids_at <rev>: print the IDs of the item files in the folders at the revision.
ids_at() {
	# shellcheck disable=SC2086 # The folders are two words.
	files=$(git ls-tree -r --name-only --full-tree "$1" -- $folders) || fail "cannot list the item files at $1"
	printf '%s\n' "$files" | sed -n 's|^.*/\([^/]*\)\.md$|\1|p' | grep -E -x "$id_re" | sort -u || true
}

at_base=$(ids_at "$base")
at_tip=$(ids_at HEAD)
named=$(printf '%s' "$ids" | sort -u)

# in_list <id> <list>: succeed when the id is a line of the list.
in_list() {
	case "
$2
" in
	*"
$1
"*) return 0 ;;
	esac
	return 1
}

problems=0
count=0
moved=
for id in $at_tip; do
	if ! in_list "$id" "$at_base"; then
		moved="$moved$id
"
		count=$((count + 1))
		if ! in_list "$id" "$named"; then
			echo "$id: moved to done/ or closed/, not named on the Closes line"
			problems=$((problems + 1))
		fi
	fi
done
for id in $named; do
	if ! in_list "$id" "$moved"; then
		echo "$id: named on the Closes line, not moved to done/ or closed/"
		problems=$((problems + 1))
	fi
done

if [ "$problems" -ne 0 ]; then
	fail "$problems differences between the Closes line and the item files"
fi

echo "check-closes: $count closed items"
