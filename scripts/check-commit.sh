#!/bin/sh
# Run the checks of a commit in a new checkout, and then remove the checkout:
#
#   sh scripts/check-commit.sh <commit>
#
# The checkout is new and in a temporary folder of this run. The checks get a
# home folder, a temporary folder and caches of their own, not those of the
# user. The design is in docs/80-development/10-static-analysis.md.
set -eu

fail() {
	echo "check-commit: $*" >&2
	exit 1
}

if [ "$#" -ne 1 ] || [ -z "$1" ]; then
	fail "usage: check-commit.sh <commit>"
fi

# shellcheck source=scripts/clean-env.sh
. "$(dirname -- "$0")/clean-env.sh"

# git with the hooks off, so that the checked commit does not run a hook. The
# clean environment also keeps GIT_DIR and the like away from the checkout.
g() {
	clean git -c core.hooksPath=/dev/null "$@"
}

top=$(g rev-parse --show-toplevel) || fail "not in a git checkout"
cd "$top"
# For a negated name, for example ^HEAD, git prints "^<id>" and exits 0.
commit=$(g rev-parse --verify --quiet "$1^{commit}") || commit=
case $commit in
'' | *[!0-9a-f]*) fail "$1 is not a commit" ;;
esac

# The full path without links, as git worktree list prints it.
scratch=$(mktemp -d "${TMPDIR:-/tmp}/check-commit.XXXXXX")
scratch=$(cd "$scratch" && pwd -P)
checkout=$scratch/checkout

# The caches start empty, in the scratch folder. At the end, go clean removes
# the Go caches, which are large. The rest of the folder stays for the operating
# system to remove.
HOME=$scratch/home
XDG_CACHE_HOME=$scratch/cache
TMPDIR=$scratch/tmp
unset GOPATH GOCACHE GOMODCACHE
mkdir "$HOME" "$XDG_CACHE_HOME" "$TMPDIR"
echo "check-commit: commit $commit, scratch folder $scratch"

warn() {
	echo "check-commit: warning: $*" >&2
}

# Remove the Go caches of this run. go clean removes the folders that go env
# names, so run it only when both are in the scratch folder. In /, with
# GOTOOLCHAIN=local, the go on PATH runs itself, and not a toolchain in the
# module cache that it removes.
remove_caches() (
	cd /
	GOTOOLCHAIN=local
	caches=$(clean go env GOCACHE GOMODCACHE) || {
		warn "go env failed, so the Go caches stay in $scratch"
		exit 0
	}
	count=0
	while IFS= read -r dir; do
		case $dir in
		*/../* | */..) ;;
		"$scratch"/*) count=$((count + 1)) ;;
		esac
	done <<EOF
$caches
EOF
	if [ "$count" -ne 2 ]; then
		warn "the Go caches stay, because go env does not name two folders in $scratch: $caches"
		exit 0
	fi
	clean go clean -cache -modcache ||
		warn "go clean failed, so the Go caches stay in $scratch"
)

# Remove the checkout of this run and its Go caches, after success, a failure or
# a signal. A cache that stays does not change the exit status.
finish() {
	status=$?
	trap - EXIT
	trap '' HUP INT TERM
	cd "$top"
	if ! list=$(g worktree list --porcelain); then
		echo "check-commit: could not remove the checkout $checkout: git worktree list failed" >&2
		status=1
	elif printf '%s\n' "$list" | grep -qxF "worktree $checkout"; then
		# git refuses to remove a checkout that the checks changed. Force it
		# only for the path that this run made.
		if ! g worktree remove "$checkout" && ! g worktree remove --force "$checkout"; then
			echo "check-commit: could not remove the checkout $checkout" >&2
			status=1
		fi
	fi
	remove_caches
	if [ "$status" -eq 0 ]; then
		echo "check-commit: passed $commit"
	fi
	exit "$status"
}
trap finish EXIT
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM

g worktree add --quiet --detach "$checkout" "$commit" || fail "git worktree add failed"
cd "$checkout"

# Fail with the message $1 when git status prints a line. The other arguments
# go to git status.
require_clean() {
	message=$1
	shift
	lines=$(g status --porcelain --untracked-files=all "$@") || fail "git status failed"
	if [ -n "$lines" ]; then
		echo "$lines" >&2
		fail "$message"
	fi
}

require_clean "the new checkout is not clean" --ignored
head=$(g rev-parse HEAD) || fail "git rev-parse HEAD failed"
[ "$head" = "$commit" ] || fail "the new checkout is not at the commit: HEAD is $head"

step() {
	name=$1
	shift
	echo "check-commit: $name"
	"$@" || fail "$name failed"
}

# markdownlint-cli2 exits 0 when it finds no file, so read the count.
mdlint() {
	log=$scratch/mdlint.log
	rc=0
	clean make --no-print-directory mdlint >"$log" 2>&1 || rc=$?
	cat "$log"
	[ "$rc" -eq 0 ] || return "$rc"
	grep -qE '^Linting: [1-9][0-9]* files?$' "$log" || fail "make mdlint linted no file"
}

step "make tools" clean make --no-print-directory tools
step "make test" clean CI=1 make --no-print-directory test
step "make mdlint" mdlint
step "agent-team validate" clean go run ./cmd/agent-team validate

require_clean "the checks changed the checkout"
