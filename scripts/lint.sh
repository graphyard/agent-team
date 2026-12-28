#!/bin/sh
# Run golangci-lint on the core module and on the tools module, with one limit on
# the time of both runs:
#
#   sh scripts/lint.sh <lint binary> <seconds>
#
# Run it at the root of the repository. The linter waits for a golangci-lint run
# of another project, and that wait has no limit of its own. At the limit the
# script exits 1. It exits 2 for wrong arguments, and else with the status of the
# linter. The design is in docs/80-development/10-static-analysis.md, section 3.
set -eu

case ${2-} in
'' | 0* | *[!0-9]*) set -- ;;
esac
if [ "$#" -ne 2 ]; then
	echo "usage: lint.sh <lint binary> <seconds>" >&2
	exit 2
fi
lint=$PWD/$1
limit=$2
end=$(($(date +%s) + limit))

limited=yes
if ! command -v timeout >/dev/null; then
	limited=no
	echo "lint: no timeout on the PATH: the linter runs with no limit on its time" >&2
fi

# run <argument>...: run the linter in the time that is left.
run() {
	if [ "$limited" = no ]; then
		"$lint" "$@"
		return
	fi
	# timeout reads 0 as no limit.
	left=$((end - $(date +%s)))
	[ "$left" -gt 0 ] || left=1
	# With --foreground, Ctrl-C reaches the linter.
	status=0
	timeout --foreground "$left" "$lint" "$@" || status=$?
	if [ "$status" -eq 124 ]; then
		echo "lint: the linter did not end in $limit seconds. Another golangci-lint run can hold the lock:" \
			"see section 3 of docs/80-development/10-static-analysis.md" >&2
		exit 1
	fi
	return "$status"
}

run run ./...
cd internal/tools
run run --config ../../.golangci.yml ./...
