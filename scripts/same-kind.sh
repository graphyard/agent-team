#!/bin/sh
# Search the tracked files of the git repository for a pattern, with the lines
# of each file joined:
#
#   sh scripts/same-kind.sh '<pattern>'
#
# For each hit it prints "<file>:<line>". It exits 0 after a search, with hits or
# with none, and 1 for a usage error, a pattern that Perl rejects or a failed
# search, also when git cannot list the files or it cannot open one of them. It
# needs Perl 5.22 or later.
# The rules of the search are in docs/80-development/10-static-analysis.md,
# section 14.
set -eu

fail() {
	echo "same-kind: $*" >&2
	exit 1
}

if [ "$#" -ne 1 ] || [ -z "$1" ]; then
	fail "usage: same-kind.sh '<pattern>'"
fi

command -v perl >/dev/null 2>&1 || fail "perl is not installed"
# A command substitution that is an argument, and the first command of a pipe,
# lose their exit status. So each git command first runs on its own, where a
# failure is seen. The list that the pipe reads comes from a second run.
top=$(git rev-parse --show-toplevel 2>/dev/null) || fail "not in the work tree of a git repository"
cd "$top"
git ls-files >/dev/null || fail "git cannot list the files"

P=$1 perl -e 'qr/$ENV{P}/i' 2>/dev/null || fail "perl rejects the pattern: $1"

# /dev/null stands before the listed names. It keeps perl from reading the
# standard input when git lists no file, or each file that it lists is deleted,
# and from reading a first name such as --version as one of its switches. It is
# empty, so the search skips it as a binary file.
# <<>> opens each file by its exact name, so that no name runs a command or
# opens another file. -n and <> do not: a name such as "x|" is a command there.
# Perl only warns when it cannot open a file, so that warning is made fatal. A
# file that is deleted in the working tree is taken out first: only a file
# that is not there, so that each other file reaches the open.
git ls-files -z | P=$1 xargs -0 perl -Mwarnings=FATAL,inplace -0777 -e '
	$r = qr/$ENV{P}/i;
	@ARGV = grep { lstat || !($!{ENOENT} || $!{ENOTDIR}) } @ARGV;
	while (<<>>) {
		next if -B $ARGV;
		while (/$r/g) {
			$l = 1 + (substr($_, 0, $-[0]) =~ tr/\n//);
			print "$ARGV:$l\n";
		}
	}' /dev/null || fail "the search failed"
