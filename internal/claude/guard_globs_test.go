// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// globOptions are the options that shopt and set list, on and off.
func globOptions(t *testing.T) []string {
	t.Helper()
	shopts, sets := bashWords(t, "shopt | cut -f1"), bashWords(t, "set -o | cut -f1")
	options := make([]string, 0, 2*(len(shopts)+len(sets)))
	for _, name := range shopts {
		options = append(options, "shopt -s "+name, "shopt -u "+name)
	}
	for _, name := range sets {
		options = append(options, "set -o "+name, "set +o "+name)
	}
	return options
}

// globVariables are the ways to set GLOBIGNORE: each way of a builtin, and each way
// with no builtin. bash decides which ones change a glob.
func globVariables(t *testing.T) []string {
	t.Helper()
	ways := slices.Concat(builtinChanges(t), otherChanges())
	for i, way := range ways {
		ways[i] = strings.ReplaceAll(way, "{w}", "GLOBIGNORE")
	}
	return append(ways, "GLOBIGNORE=", "GLOBIGNORE=x true", "BASHOPTS=dotglob", "f() { local GLOBIGNORE=x; }; f")
}

// globRows are calls that surely make a glob name more: ones that name the setting, or
// hide its name, and ones that run the rm in another bash.
func globRows() []string {
	return []string{
		"shopt -s dotglob; rm -r {g}", "shopt -s globstar; rm -r {g}", "shopt -s nocaseglob; rm -r {g}",
		"shopt -s extglob\nrm -r {g}", "GLOBIGNORE=x; rm -r {g}", "export GLOBIGNORE=x; rm -r {g}",
		"bash -O dotglob -c 'rm -r {g}'", "env BASHOPTS=dotglob bash -c 'rm -r {g}'",
		"o=dotglob; shopt -s $o; rm -r {g}", "shopt -s dot{glob,x}; rm -r {g}", `shopt -s dot\glob; rm -r {g}`,
		`N=GLOBIGNORE; read "$N" <<<x; rm -r {g}`, "read G{LOBIGNORE,x} <<<x; rm -r {g}",
		"P=GLOB; (( ${P}IGNORE=1 )); rm -r {g}",
	}
}

// globLayout makes the files that the globs of globPaths name, and returns their top.
func globLayout(t *testing.T) string {
	t.Helper()
	top := makeSharedLayout(t, t.TempDir())
	mkdirs(t, top+"/tmp/g/a/b", top+"/tmp/g/.h/sub")
	writeFile(t, top+"/tmp/g/B.txt", "")
	err := os.Symlink(top+"/tmp/d", top+"/tmp/g/a/b/link")
	if err != nil {
		t.Fatal(err)
	}
	return top
}

// globPaths are the globs of the test. The parser refuses the last one, also with no
// setting.
func globPaths(top string) []string {
	return []string{
		top + "/tmp/clone/*", top + "/tmp/clone/.GI*", top + "/tmp/g/**/sub", top + "/tmp/g/[a-c]*",
		top + "/tmp/clone/?(.)git",
	}
}

// TestGuardGlobSettingsAgreeWithBash gives bash each way to change what a glob names,
// before a recursive rm with a glob. The guard refuses each call where the glob names a
// file that it does not name without the setting. It passes each option of shopt and
// set that the docs do not list.
func TestGuardGlobSettingsAgreeWithBash(t *testing.T) {
	t.Parallel()
	top := globLayout(t)
	globs := globPaths(top)
	options, rows := globOptions(t), globRows()
	forms := append([]string{"true; rm -r {g}"}, rows...)
	for _, setting := range slices.Concat(options, globVariables(t)) {
		forms = append(forms, setting+"\nrm -r {g}")
	}
	calls := make([]string, 0, len(globs)*len(forms))
	for _, form := range forms {
		for _, glob := range globs {
			calls = append(calls, strings.ReplaceAll(form, "{g}", glob))
		}
	}
	cwd := filepath.Join(top, "work", treeOwn)
	decisions := commandDecisions(t, layoutGuard(t, top, memberDev), cwd, strings.TrimSpace, calls)
	found := removalArguments(t, calls, cwd, top+"/home")
	adding := map[string]bool{}
	for i, args := range found {
		at := slices.IndexFunc(args, func(arg string) bool {
			return arg != "-r" && !slices.Contains(found[i%len(globs)], arg) && exists(arg)
		})
		if at < 0 {
			continue
		}
		adding[forms[i/len(globs)]] = true
		if decisions[i] == pass {
			t.Errorf("%q passes, and the glob also names %q", calls[i], args[at])
		}
	}
	for _, row := range rows {
		if !adding[row] {
			t.Errorf("no glob names more in %q", row)
		}
	}
	harmless := checkHarmlessOptions(t, len(globs), calls, decisions)
	t.Logf("%d calls, %d ways that add a path, %d calls with a harmless option", len(calls), len(adding), harmless)
	// Each version of bash has other options, so these are the lowest numbers.
	if len(calls) < 2000 || len(adding) < 200 || harmless < 400 {
		t.Error("the table has too few calls")
	}
}

// checkHarmlessOptions checks that the calls with no setting, or with an option that the
// docs do not list, pass, and returns their number. Each group of globs calls has one
// form, and the parser refuses the last one of a group.
func checkHarmlessOptions(t *testing.T, globs int, calls, decisions []string) int {
	t.Helper()
	option := regexp.MustCompile(`^true;|^(shopt|set) [-+]\S \S+\n`)
	listed := regexp.MustCompile(`dotglob|globasciiranges|globstar|nocaseglob`)
	count := 0
	for i, call := range calls {
		if !option.MatchString(call) || listed.MatchString(call) || i%globs == globs-1 {
			continue
		}
		count++
		if decisions[i] != pass {
			t.Errorf("%q: decision %q, want pass", call, decisions[i])
		}
	}
	return count
}
