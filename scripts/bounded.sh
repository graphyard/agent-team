#!/bin/sh
# Run a command with a limit on the memory, on the processes and on the time of
# the command and all its children together:
#
#   sh scripts/bounded.sh <memory> <processes> <seconds> <command> [argument...]
#
# For example: sh scripts/bounded.sh 4G 400 600 make test
#
# The command runs in a scope of systemd. At its end no process of the scope is
# left. The script exits with the code of the command, with 2 for wrong arguments,
# and with 1 when there is no scope: it never runs the command with no limit. The
# design is in docs/80-development/10-static-analysis.md, section 14.
set -u

# The part in the scope. It reads the numbers with the read of the shell, because
# a scope at its limit can start no process.
if [ "${1-}" = --in-the-scope ]; then
	report=$2 unit=$3
	shift 3
	group=
	while IFS=: read -r id _ path; do
		[ "$id" != 0 ] || group=/sys/fs/cgroup$path
	done </proc/self/cgroup
	# number <file>: the number in a file of the scope. number <file> <key>: the
	# number behind a key.
	number() {
		value=unknown
		[ -r "$group/$1" ] || return
		while read -r word rest; do
			if [ "$#" -eq 1 ]; then
				value=$word
			elif [ "$word" = "$2" ]; then
				value=$rest
			fi
		done <"$group/$1"
	}
	# systemd ignores a limit that the system cannot set. Then the report stays
	# empty, and the command does not run.
	case $group in *"/$unit") ;; *) exit 1 ;; esac
	for file in memory.max pids.max; do
		number "$file"
		case $value in unknown | max) exit 1 ;; esac
	done
	echo started >"$report"
	"$@"
	code=$?
	{
		number memory.peak
		echo "memory $value"
		number pids.peak
		echo "processes $value"
		number memory.events max
		echo "memory_hits $value"
		number pids.events max
		echo "process_hits $value"
		left=0
		while read -r pid; do
			[ "$pid" = $$ ] || left=$((left + 1))
		done <"$group/cgroup.procs"
		echo "left $left"
	} >>"$report"
	exit "$code"
fi

say() { echo "bounded: $*" >&2; }

usage() {
	echo "usage: bounded.sh <memory, for example 4G> <processes, 2 or more> <seconds> <command> [argument...]" >&2
	exit 2
}

[ "$#" -ge 4 ] || usage
memory=$1 processes=$2 seconds=$3
shift 3
case ${memory%[KMGT]} in '' | 0* | *[!0-9]*) usage ;; esac
case $processes in '' | 0* | 1 | *[!0-9]*) usage ;; esac
case $seconds in '' | 0* | *[!0-9]*) usage ;; esac

if ! command -v systemd-run >/dev/null; then
	say "there is no systemd-run, so there is no limit, and the command did not run"
	exit 1
fi

# systemd-run finds the manager of the user with this variable, which a clean
# environment does not have. The command does not get it then.
unset_dir=
if [ -z "${XDG_RUNTIME_DIR-}" ] && [ -d "/run/user/$(id -u)" ]; then
	XDG_RUNTIME_DIR=/run/user/$(id -u)
	export XDG_RUNTIME_DIR
	unset_dir="-u XDG_RUNTIME_DIR"
fi

unit=bounded-$$-$(date +%s).scope
report=$(mktemp) || exit 1
trap 'rm -f -- "$report"' EXIT

# property <name>: the property of the scope that systemd has.
property() { systemctl --user show -p "$1" --value "$unit" 2>/dev/null; }

# end_scope stops each process of the scope and waits until systemd has the
# result of the scope. It reads the result and makes systemd forget the scope.
end_scope() {
	systemctl --user kill --signal=KILL "$unit" 2>/dev/null
	while state=$(property ActiveState); do
		case $state in active | activating | deactivating) sleep 0.1 ;; *) break ;; esac
	done
	result=$(property Result)
	last_peak=$(property MemoryPeak)
	systemctl --user reset-failed "$unit" 2>/dev/null
}

# stopped <signal> <number>: end the run after a signal to the script.
stopped() {
	trap '' HUP INT TERM
	kill -s KILL "$child" 2>/dev/null
	wait "$child" 2>/dev/null
	end_scope
	say "stopped by $1, and no process is left"
	exit "$((128 + $2))"
}

# A shell runs a trap only after its foreground command ends, so the scope is in
# the background. A shell gives a background command no input and no Ctrl-C, so
# the two are set again here. There is no --collect: systemd then forgets the
# result of the scope. systemd-run changes a $ in the arguments of the command,
# but for --expand-environment=no.
exec 3<&0
# shellcheck disable=SC2086 # unset_dir is two words or none
systemd-run --user --scope --quiet --expand-environment=no --unit="$unit" -p MemoryMax="$memory" \
	-p MemorySwapMax=0 -p TasksMax="$processes" -p RuntimeMaxSec="$seconds" -p OOMPolicy=kill \
	env $unset_dir --default-signal=INT,QUIT sh "$0" --in-the-scope "$report" "$unit" "$@" <&3 3<&- &
child=$!
trap 'stopped HUP 1' HUP
trap 'stopped INT 2' INT
trap 'stopped TERM 15' TERM
wait "$child"
code=$?
trap '' HUP INT TERM
end_scope

if [ ! -s "$report" ]; then
	say "systemd made no scope with these limits, and the command did not run"
	exit 1
fi

peak=unknown tasks=unknown memory_hits=unknown process_hits=unknown left=unknown
while read -r key value; do
	case $key in
	memory) peak=$value ;;
	processes) tasks=$value ;;
	memory_hits) memory_hits=$value ;;
	process_hits) process_hits=$value ;;
	left) left=$value ;;
	esac
done <"$report"

# After a kill the files of the scope are gone, and only systemd has numbers.
[ "$peak" != unknown ] || peak=$last_peak

case $peak in
'' | *[!0-9]* | 18446744073709551615) peak=unknown ;;
*) peak="$((peak / 1048576)) MB" ;;
esac
say "exit $code, peak of the memory: $peak, peak of the processes: $tasks"
case $result in
oom-kill) say "the limit on the memory, $memory, was reached, and each process was killed" ;;
timeout) say "the limit on the time, $seconds seconds, was reached, and each process was killed" ;;
*)
	say "the limit on the memory was reached $memory_hits times, the limit on the processes $process_hits times"
	say "processes left behind and killed: $left"
	;;
esac
exit "$code"
