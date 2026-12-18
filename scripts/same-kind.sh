#!/bin/sh
# Search the tracked files of the git repository for a pattern, with the lines
# of each file joined:
#
#   sh scripts/same-kind.sh '<pattern>'
#
# For each hit it prints "<file>:<line>", where <line> is the line of the first
# character of the hit. Put \s+ between the words of the pattern, so that a hit
# can span a line end. Perl reads the pattern and ignores letter case. The
# search covers each file that git lists, so the project layer and README.md are
# in it, and it skips a binary file. It exits 0 when there is no hit, and 1 for
# a usage error, a pattern that Perl rejects or a failed search. The rule that
# asks for it is check 6 of the definition of done of the developer, in
# docs/80-development/50-process-feedback.md, section 4.1.
set -eu

fail() {
	echo "same-kind: $*" >&2
	exit 1
}

if [ "$#" -ne 1 ] || [ -z "$1" ]; then
	fail "usage: same-kind.sh '<pattern>'"
fi

command -v perl >/dev/null 2>&1 || fail "perl is not installed"
git rev-parse --git-dir >/dev/null 2>&1 || fail "not a git repository"

cd "$(git rev-parse --show-toplevel)"

P=$1 perl -e 'qr/$ENV{P}/i' 2>/dev/null || fail "perl rejects the pattern: $1"

# The last argument, /dev/null, keeps perl from reading the standard input when
# git lists no file. It is empty, so the search skips it as a binary file.
git ls-files -z | P=$1 xargs -0 perl -0777 -ne '
	BEGIN { $r = qr/$ENV{P}/i }
	next if -B $ARGV;
	while (/$r/g) {
		$l = 1 + (substr($_, 0, $-[0]) =~ tr/\n//);
		print "$ARGV:$l\n";
	}' /dev/null || fail "the search failed"
