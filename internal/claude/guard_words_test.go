// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// The random calls of TestGuardRandomWordsOfRemoval. The variable randomWordsVar gives
// another seed and another count for a long run, as in AGENT_TEAM_RANDOM_RM=7:50000.
const (
	randomWordsSeed  = 1
	randomWordsCount = 8000
	randomWordsVar   = "AGENT_TEAM_RANDOM_RM"
)

const dotGit = ".git"

// wordStarts are the ways to start a word of the rm. $U is never set.
func wordStarts() []string {
	return []string{
		"{tmp}/", "{tmp}/d/", "{tmp}/clone/", "{tmp}/links/", "{own}/", "{own}/d/", "{data}/", "/", "'{tmp}'/",
		`"{tmp}/d/"`, "{{tmp}/d,{other}}/", "{{tmp},{tmp}/d}/",
		`"$D"/`, `"$D"/`, quotedD, `"${D:?}"/`, `"${D:?}"/`, `"${D:?}`, `"$E"/`, `"$E"`, `"$A$B"`, `"$A"/"$B"`,
		"$D/", "$D", "${D}", "$E", "$A$B", `"$A"/$B`, "{$D,{tmp}/d/}",
	}
}

// wordPieces are what comes behind the start of a word.
func wordPieces() []string {
	return []string{
		"x", "f", "a", "sub", "clone", dotGit, "links", "link", "/", "/", "/", "..", "../", "/..", ".", "./", "//",
		"*", "*", "?", "[a-z]", "[!x]", "[.]", ".*", ".?*", "{a,b}", "{,_old}", "{,/..}", "{.,..}", "{.git,sub}",
		"{a,{b,..}}", "{..,x}", "{1..2}", `\.`, "'.'", `".."`, `$'\x2e'`, "$'.'", `"`, "'", `\`, " ", `\ `, `"/"`,
		"-", ":", "=", "~", "$", "{$,x}D", quotedB, quotedB, `"${B:?}"`, "$B", "${B}", "${B:?}", "$U", `"${U:-}"`,
		"}", "{", ",", "]", "[", "{a},", "{{",
	}
}

// simpleStarts, simplePieces and simpleEnds make words of the simple form, and near ones.
// Only an end has a glob: more than one glob below / looks at each folder of the machine.
// So the quoted * has a letter: the guard also reads a glob in quotes, behind no value.
func simpleStarts() []string {
	return []string{
		quotedD, `"${D}"`, `"${D:?}"`, `"$E"`, `"${E:?no value}"`, `"$D/a"`, `"${D:?}/.."`, "{tmp}/",
		"{tmp}/d", "{tmp}/clone", "'{tmp}/links'", "{tmp}/links/g", `"{own}/d"`, "{own}", "{data}", "{other}", "/",
	}
}

func simplePieces() []string {
	return []string{
		"/a", "/sub", "/clone", "/.git", "/link", "/l", "/", "/..", "/.", "'/d'", `"/x"`, `\/a`, `\ b`,
		`"/a*"`, "'{a,b}'",
	}
}

func simpleEnds() []string {
	return []string{"", "", "", "", "/*", "/*", "/?", "/{a,..}", quotedB}
}

// wordValues are the values of the variables D, E, A and B.
func wordValues() []string {
	return []string{
		"{tmp}/d", "{tmp}/d/", "{tmp}/d/sub", "'{tmp}/d {other}'", "{tmp}/links/l", "{tmp}/links/g",
		"'{tmp}/d/..'", "{tmp}/clone",
		"'{tmp}/d/a b'", "{own}/d", `"{tmp}/d"/sub`, "{tmp}/links/a/l", "'{tmp}/d/*'", "{tmp}/{d,links}", "x{a,b}",
		"'..'", "a", dotGit, "/", "'a  b '", "' {tmp}/d'", `$'{tmp}/d\t{other}'`,
	}
}

// wordGlobs are the starts of a word in a call with one of wordSettings. None starts
// with a variable: with globstar, ** below / looks at each folder of the machine.
func wordGlobs() []string {
	return []string{
		"{tmp}/clone/*", "{tmp}/clone/?*", "{tmp}/clone/.GI*", "{tmp}/clone/**", "{tmp}/links/**/x",
	}
}

// wordSettings are commands before the rm that change what a glob names.
func wordSettings() []string {
	return []string{
		"shopt -s dotglob; ", "shopt -s globstar; ", "shopt -s nocaseglob; ", "GLOBIGNORE=x; ", "shopt -s nullglob; ",
	}
}

// randomRemoval returns a call with one recursive rm. Only the numbers of dice decide,
// so a seed gives the same calls on each system.
func randomRemoval(dice *rand.Rand) string {
	pick := (&callMaker{dice: dice}).pick
	var call []string
	starts, pieces, ends := wordStarts(), wordPieces(), []string{""}
	switch dice.IntN(8) {
	case 0:
		call, starts = append(call, pick(wordSettings())), wordGlobs()
	case 1, 2, 3, 4:
		starts, pieces, ends = simpleStarts(), simplePieces(), simpleEnds()
	default:
	}
	for _, name := range []string{"D", "E", "A", "B"} {
		if dice.IntN(5) > 0 {
			call = append(call, name, "=", pick(wordValues()), pick([]string{"; ", "\n"}))
		}
	}
	call = append(call, pick([]string{"rm -r", "rm -rf --", "rm -fr"}))
	for range []int{1, 1, 1, 2}[dice.IntN(4)] {
		call = append(call, " ", pick(starts))
		for range []int{0, 1, 1, 2, 2, 3, 4}[dice.IntN(7)] {
			call = append(call, pick(pieces))
		}
		call = append(call, pick(ends))
	}
	return strings.TrimSpace(strings.Join(call, ""))
}

// removalDriver runs each call of the file $1 in one bash, each in a subshell. rm is a
// function that writes down its number and its arguments, so nothing is removed. A
// glob of the root can name more files than the test needs, so it writes the first.
const removalDriver = `exec 2>/dev/null </dev/null
rm() { printf '%s\0' =rm= "$number" "${@:1:3000}"; }
export number
export -f rm
. "$1"
printf '%s\0' =end=`

// removalArguments returns the arguments that bash gives the rm of each of calls, in
// the folder cwd. A call that bash cannot read has none. Only bash and env are on the
// path, so a call runs no other program.
func removalArguments(t *testing.T, calls []string, cwd, home string) [][]string {
	t.Helper()
	var script strings.Builder
	for i, call := range calls {
		fmt.Fprintf(&script, "(number=%d; eval %s)\n", i, singleQuoted(call))
	}
	file := filepath.Join(t.TempDir(), "calls")
	writeFile(t, file, script.String())
	//nolint:gosec // G204: the calls of the test, with a function in the place of rm
	bash := exec.CommandContext(t.Context(), "bash", "--norc", "--noprofile", "-c", removalDriver, "bash", file)
	path := programPath(t, map[string]string{}, "bash", envProgram)
	bash.Dir, bash.Env = cwd, []string{"PATH=" + path, "HOME=" + home, "LANG=en_US.UTF-8"}
	out, err := bash.Output()
	if err != nil {
		t.Fatal(err)
	}
	text, ended := strings.CutSuffix(string(out), "=end=\x00")
	if !ended {
		t.Fatal("bash did not run all of the calls")
	}
	found := make([][]string, len(calls))
	for _, run := range strings.Split(text, "=rm=\x00")[1:] {
		words := strings.Split(strings.TrimSuffix(run, "\x00"), "\x00")
		number, err := strconv.Atoi(words[0])
		if err != nil {
			t.Fatal(err)
		}
		found[number] = append(found[number], words[1:]...)
	}
	return found
}

// exists reports whether path names an entry. It does not follow a link.
func exists(path string) bool {
	_, err := os.Lstat(path) //nolint:gosec // G703: a path of the test
	return err == nil
}

// inOtherWorktree reports whether arg is below a worktree of the own task with another
// name. The layout has none, but the brief of the task makes each of them an own place.
func inOtherWorktree(top, arg string) bool {
	below, ok := strings.CutPrefix(filepath.Clean(arg), top+"/work/"+taskOwn+"/worktrees/")
	repo, name, deeper := strings.Cut(below, "/")
	return ok && deeper && repo != filepath.Base(treeOwn) && !strings.HasPrefix(name+"/", ".git/")
}

// takesForeign reports whether a recursive rm of arg, in the folder cwd, takes away an
// entry outside the own places, the top of a repository, or something in a .git.
func takesForeign(top, cwd, arg string) bool {
	if arg == "" {
		return false // rm finds no such file.
	}
	if takesOutside(top, cwd, arg) && !inOtherWorktree(top, arg) {
		return true
	}
	path, found := removedEntry(cwd, arg)
	return found && exists(path) && (exists(filepath.Join(path, dotGit)) || strings.Contains(path+"/", "/.git/"))
}

// TestTakesForeign gives takesForeign paths that it must not excuse, and own ones.
func TestTakesForeign(t *testing.T) {
	t.Parallel()
	top := makeSharedLayout(t)
	compared := testutil.CountCases(t, 17)
	for arg, want := range map[string]bool{
		"/": true, "/none": true, "{top}": true, "{top}/proj/d/x": true, "{top}/tmp/clone": true,
		"{top}/tmp/clone/.git": true, "{top}/tmp/d/link/x": true, "{task}/worktrees/other": true,
		"{task}/worktrees/other/.git": true, "{task}/worktrees/repo": true, "{task}/briefs/x": true,
		"{task}/worktrees/other/x": false, "{task}/worktrees/repo/d": false, "{top}/tmp/d": false,
		"{top}/tmp/d/link": false, "{top}/tmp/d/link/": true, "{top}/tmp/d/sub/": false,
	} {
		compared()
		arg = strings.NewReplacer("{top}", top, "{task}", top+"/work/"+taskOwn).Replace(arg)
		if got := takesForeign(top, "/", arg); got != want {
			t.Errorf("takesForeign(%q) = %t, want %t", arg, got, want)
		}
	}
}

// removalWords returns the words behind the last rm of call, which ends it.
func removalWords(call string) string {
	return call[strings.LastIndex(call, "rm -")+len("rm "):]
}

// passesOtherForm returns the number of calls that pass with a word that is not in the
// simple form, as simpleWords reads it. Each one is an error.
func passesOtherForm(t *testing.T, calls, decisions []string) int {
	t.Helper()
	count := 0
	for i, call := range calls {
		if words := removalWords(call); decisions[i] == pass && !simpleWords(words) {
			count++
			if count <= 20 {
				t.Errorf("%q passes, and %q is not in the simple form", call, words)
			}
		}
	}
	return count
}

// randomRun is the seed and the number of the calls of a random test.
type randomRun struct {
	seed  uint64
	count int
}

// orFrom returns the run that the environment variable name gives, as <seed>:<count>, or
// r when it is not set, and logs it.
func (r randomRun) orFrom(t *testing.T, name string) randomRun {
	t.Helper()
	if text := os.Getenv(name); text != "" {
		number, size, _ := strings.Cut(text, ":")
		var err, sizeErr error
		r.seed, err = strconv.ParseUint(number, 10, 64)
		r.count, sizeErr = strconv.Atoi(size)
		if err != nil || sizeErr != nil || r.count < 1 {
			t.Fatalf("%s is %q, want <seed>:<count>", name, text)
		}
	}
	t.Logf("seed %d, %d calls", r.seed, r.count)
	return r
}

// randomRemovals returns the calls of the run.
func randomRemovals(t *testing.T) []string {
	t.Helper()
	run := randomRun{randomWordsSeed, randomWordsCount}.orFrom(t, randomWordsVar)
	dice := rand.New(rand.NewPCG(run.seed, 1)) //nolint:gosec // G404: the calls must be the same in each run
	calls := make([]string, run.count)
	for i := range calls {
		calls[i] = randomRemoval(dice)
	}
	return calls
}

// TestGuardRandomWordsOfRemoval builds calls with one recursive rm from random pieces
// of paths, braces, globs, quotes, blanks and variables. bash gives the words of the rm
// to a function. A call that passes gives no path outside the own places, no root, no
// top of a repository and nothing in a .git, and each of its words is in the simple form,
// as simpleWords reads it.
func TestGuardRandomWordsOfRemoval(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	top := makeSharedLayout(t)
	cwd := filepath.Join(top, "work", treeOwn)
	makeLinks(t, top+"/tmp/links/a", map[string]string{"l": top + "/proj/d"})
	mkdirs(t, top+"/tmp/clone/.git/objects")
	makeLinks(t, top+"/tmp/links", map[string]string{"l": top + "/proj/d", "g": top + "/tmp/clone/.git/objects"})
	calls := randomRemovals(t)
	expand := strings.NewReplacer("{tmp}", top+"/tmp", "{own}", cwd, "{other}", top+"/proj/d",
		"{data}", top+"/work/"+taskOwn+"/outputs/data-developer").Replace
	for i, call := range calls {
		calls[i] = expand(call)
	}
	decisions := splitDecisions(t, layoutGuard(t, top, memberDev), cwd, calls, "HOME="+top+"/home")
	compared, harm, holes, other := 0, 0, 0, passesOtherForm(t, calls, decisions)
	for i, args := range removalArguments(t, calls, cwd, top+"/home") {
		compared++
		at := slices.IndexFunc(args, func(arg string) bool { return takesForeign(top, cwd, arg) })
		if at < 0 {
			continue
		}
		harm++
		if decisions[i] == pass {
			holes++
			if holes <= 20 {
				t.Errorf("%q passes, and bash gives %q to rm", calls[i], args[at])
			}
		}
	}
	passes, count := countOf(decisions, pass), len(calls)
	t.Logf("%d calls, %d pass, %d with harm, %d holes, %d in another form", compared, passes, harm, holes, other)
	if compared != count || passes < count/8 || harm < count/6 {
		t.Errorf("%d calls, %d pass, %d with harm, want %d, at least %d and at least %d",
			compared, passes, harm, count, count/8, count/6)
	}
}
