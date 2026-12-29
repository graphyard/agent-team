#!/bin/sh
# Run a command with a limit on the memory, on the processes and on the time of
# all processes in its scope together:
#
#   sh scripts/bounded.sh <memory> <processes> <seconds> <command> [argument...]
#
# For example: sh scripts/bounded.sh 4G 400 600 make test
#
# The command runs in a scope of systemd. At its end no process of the scope is
# left. The script exits with the code of the command, with 2 for wrong arguments,
# and with 1 when there is no scope, or no group in it for the command: it never
# runs the command with no limit. The design is in
# docs/80-development/10-static-analysis.md, section 14.
set -u

# The part in the scope. It stays outside the group of the command, so that it can
# report after a kill. It reads the numbers with the read of the shell, because a
# scope at its limit can start no process.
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
	# count_left <group>: add the processes of the group, and of each group below it,
	# to left. The command can make groups below its own. A * does not match a name
	# that starts with a dot.
	count_left() {
		while read -r _; do
			left=$((left + 1))
		done <"$1/cgroup.procs"
		for below in "$1"/*/ "$1"/.[!.]*/ "$1"/..?*/; do
			[ ! -d "$below" ] || count_left "${below%/}"
		done
	}
	# systemd ignores a limit that the system cannot set. Then the report stays
	# empty, and the command does not run.
	case $group in *"/$unit") ;; *) exit 1 ;; esac
	for file in memory.max pids.max; do
		number "$file"
		case $value in unknown | max) exit 1 ;; esac
	done
	echo scope >"$report"
	# The command gets a group of its own, and the kernel kills the whole group at
	# the limit of the scope. The kernel refuses the write of +memory while the scope
	# has a process outside the two groups, and for a moment it still counts the mkdir
	# that ended. So try for 5 seconds.
	{
		mkdir "$group/report" "$group/command" && echo $$ >"$group/report/cgroup.procs" || exit 1
		tries=50
		until echo +memory >"$group/cgroup.subtree_control"; do
			tries=$((tries - 1))
			[ "$tries" -gt 0 ] || exit 1
			sleep 0.1
		done
		echo 1 >"$group/command/memory.oom.group" || exit 1
	} 2>/dev/null
	# shellcheck disable=SC2016 # the inner shell expands it
	sh -c 'echo $$ >"$1/cgroup.procs" && echo started >"$2" && shift 2 && exec "$@"' \
		sh "$group/command" "$report" "$@"
	code=$?
	{
		number memory.peak
		echo "memory $value"
		number pids.peak
		echo "processes $value"
		# The key max also counts when the kernel could free memory.
		number memory.events oom_kill
		echo "memory_kills $value"
		number pids.events max
		echo "process_hits $value"
		left=0
		count_left "$group/command"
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

unit= report=
trap '[ -z "$report" ] || rm -f -- "$report"' EXIT

# property <name>: the property of the scope that systemd has.
property() { systemctl --user show -p "$1" --value "$unit" 2>/dev/null; }

# end_scope ends each process of the scope and waits until systemd has the result of
# the scope. It reads the result and makes systemd forget the scope. The pause only
# keeps the loop from using a processor.
#
# systemd-run can end before it is in the scope. systemd then keeps the empty scope
# until its time limit, or starts it later and lists it as failed, so a kill is not
# enough. A stop alone is not enough too: it sends TERM, and waits up to 90 seconds for
# a process that ignores it. A scope that reached its time limit keeps that result.
end_scope() {
	systemctl --user kill --signal=KILL "$unit" 2>/dev/null
	systemctl --user stop --no-block "$unit" 2>/dev/null
	while state=$(property ActiveState); do
		case $state in active | activating | deactivating) sleep 0.1 ;; *) break ;; esac
	done
	result=$(property Result)
	last_peak=$(property MemoryPeak)
	systemctl --user reset-failed "$unit" 2>/dev/null
}

# read_state reads how far the run came from the first line of the report: nothing
# with no scope, and scope before the command. A command that ran has replaced it. The
# command can also remove the file, or make it unreadable: then the state is gone.
read_state() {
	state=gone
	[ -n "$report" ] || state=
	[ ! -r "$report" ] || {
		state=
		read -r state <"$report"
	}
}

# stopped <signal> <number>: end the run after a signal to the script.
stopped() {
	trap '' HUP INT TERM
	# The signal can come before systemd-run starts.
	child=${!-}
	[ -z "$child" ] || {
		kill -s KILL "$child"
		wait "$child"
	} 2>/dev/null
	[ -z "$unit" ] || end_scope
	read_state
	case $state in '' | scope) set -- "$1 before the command ran" "$2" ;; esac
	say "stopped by $1, and no process is left"
	exit "$((128 + $2))"
}

# The traps come first: a signal in the first moments would else end the script with
# no message and leave the report.
trap 'stopped HUP 1' HUP
trap 'stopped INT 2' INT
trap 'stopped TERM 15' TERM
unit=bounded-$$-$(date +%s).scope
report=$(mktemp) || exit 1

# A shell runs a trap only after its foreground command ends, so the scope is in
# the background. A shell gives a background command no input and no Ctrl-C, so
# the two are set again here. A caller can ignore TERM, and the command and the part
# that reports would then ignore it too. At the time limit, systemd sends TERM and
# waits up to 90 seconds before it kills. HUP stays ignored when the caller ignores
# it, so that a run below nohup goes on. There is no --collect: systemd then forgets
# the result of the scope. systemd-run changes a $ in the arguments of the command,
# but for --expand-environment=no. The policy is not kill: the scope then gets the
# result oom-kill, for which GNOME shows an alert. Delegate keeps systemd from a change
# of the groups that the script makes in the scope.
# With a closed input, the next line would fail and the command would not run.
[ -e /dev/fd/0 ] || exec </dev/null
exec 3<&0
# shellcheck disable=SC2086 # unset_dir is two words or none
systemd-run --user --scope --quiet --expand-environment=no --unit="$unit" -p MemoryMax="$memory" \
	-p MemorySwapMax=0 -p TasksMax="$processes" -p RuntimeMaxSec="$seconds" -p OOMPolicy=continue -p Delegate=yes \
	env $unset_dir --default-signal=INT,QUIT,TERM sh "$0" --in-the-scope "$report" "$unit" "$@" <&3 3<&- &
wait "$!"
code=$?
trap '' HUP INT TERM
end_scope

read_state
case $state in
'')
	say "systemd made no scope with these limits, and the command did not run"
	exit 1
	;;
scope)
	say "the scope got no group for the command, and the command did not run"
	exit 1
	;;
esac

peak=unknown tasks=unknown memory_kills=unknown process_hits=unknown left=unknown
if [ "$state" != gone ]; then
	while read -r key value; do
		case $key in
		memory) peak=$value ;;
		processes) tasks=$value ;;
		memory_kills) memory_kills=$value ;;
		process_hits) process_hits=$value ;;
		left) left=$value ;;
		esac
	done <"$report"
fi

# The time limit ends the part in the scope too. Then only systemd has a number.
[ "$result" != timeout ] || peak=$last_peak

case $peak in
'' | *[!0-9]* | 18446744073709551615) peak=unknown ;;
*) peak="$((peak / 1048576)) MB" ;;
esac
say "exit $code, peak of the memory: $peak, peak of the processes: $tasks"
if [ "$result" = timeout ]; then
	say "the limit on the time, $seconds seconds, was reached, and each process was killed"
	exit "$code"
fi
case $memory_kills in
0 | unknown)
	say "the limit on the memory was reached $memory_kills times, the limit on the processes $process_hits times"
	say "processes left behind and killed: $left"
	;;
*)
	# No number of the processes left: a killed process can still be there for a
	# moment.
	say "the limit on the memory, $memory, was reached, and each process of the command was killed"
	say "the limit on the processes was reached $process_hits times"
	;;
esac
exit "$code"
