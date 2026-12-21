// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"encoding/json"
	"maps"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	ruleShell   = "shell"
	ruleHeredoc = "heredoc"
	envProgram  = "env"
)

// guardLists is what the test reads from the guard script itself: its shells,
// and its wrappers with the number of words that each takes before its command.
type guardLists struct {
	Shells   []string       `json:"shells"`
	Wrappers map[string]int `json:"wrappers"`
}

// listProgram prints the lists of a guard script as JSON. The script gives the
// path of the guard as its first argument.
const listProgram = `import importlib.util, json, sys
spec = importlib.util.spec_from_file_location("guard", sys.argv[1])
guard = importlib.util.module_from_spec(spec)
spec.loader.exec_module(guard)
print(json.dumps({"shells": guard.SHELLS, "wrappers": {n: w[2] for n, w in guard.WRAPPERS.items()}}))
`

func readGuardLists(t *testing.T, g guardHook) guardLists {
	t.Helper()
	//nolint:gosec // G204: python3 on the test hook
	cmd := exec.CommandContext(t.Context(), python(t), "-I", "-c", listProgram, g.script)
	cmd.Env = env()
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("read the lists of the guard: %v", err)
	}
	var lists guardLists
	err = json.Unmarshal(out, &lists)
	if err != nil {
		t.Fatalf("lists %q: %v", out, err)
	}
	return lists
}

// prefixes returns "" and, for each wrapper, the words that start a command
// that it runs: the wrapper, and a value for each word that it takes first.
func (l guardLists) prefixes() []string {
	prefixes := make([]string, 1, len(l.Wrappers)+1)
	for _, name := range slices.Sorted(maps.Keys(l.Wrappers)) {
		prefixes = append(prefixes, name+strings.Repeat(" 5", l.Wrappers[name]))
	}
	return prefixes
}

// formCase is a command form and its decision.
type formCase struct{ form, want string }

// shellForms returns the ways to give a shell a command text, and the ways to
// give it a script file. {sh} is the shell, with the wrapper before it.
func shellForms() []formCase {
	return []formCase{
		{"{sh} -c 'ls'", ruleShell},
		{"{sh} -ec 'ls'", ruleShell},
		{"{sh} -xc 'ls'", ruleShell},
		{"{sh} -ce 'ls'", ruleShell},
		{"{sh} -o pipefail -c 'ls'", ruleShell},
		{"echo ls | {sh}", ruleShell},
		{"{sh} <<< 'ls'", ruleShell},
		{"{sh} < x.sh", ruleShell},
		{"{sh} -s", ruleShell},
		{"{sh}", ruleShell},
		{"echo ls | {sh} /dev/stdin", ruleShell},
		{"{sh} /dev/fd/0", ruleShell},
		{"echo ls | {sh} /proc/self/fd/0", ruleShell},
		{"{sh} <(echo ls)", ruleShell},
		{"{sh} <<'EOF'\nls\nEOF", ruleHeredoc},
		{"{sh} script.sh", pass},
		{"{sh} ./x.sh", pass},
		{"{sh} -e script.sh", pass},
		{"{sh} \"$f\"", pass},
		{"{sh} --version", pass},
	}
}

// envForms returns the ways to give env a command text, and ways that look like
// them and do not. {env} is env, with the wrapper before it.
func envForms() []formCase {
	return []formCase{
		{"{env} -S 'ls'", ruleShell},
		{"{env} -vS 'ls'", ruleShell},
		{"{env} -iS 'ls'", ruleShell},
		{"{env} -ivS 'ls'", ruleShell},
		{"{env} -iSls", ruleShell},
		{"{env} -i -S 'ls'", ruleShell},
		{"{env} --split-string='ls'", ruleShell},
		{"{env} --split-string 'ls'", ruleShell},
		{"{env} --split-s='ls'", ruleShell},
		{"{env} -u S ls", pass},
		{"{env} -uS ls", pass},
		{"{env} -C . ls", pass},
		{"{env} -i ls", pass},
		// env reads its options again after an assignment.
		{"{env} X=1 -S 'ls'", ruleShell},
		{"{env} X=1 -vS 'ls'", ruleShell},
		{"{env} X=1 --split-string='ls'", ruleShell},
		{"{env} X=1 --split-string 'ls'", ruleShell},
		{"{env} X=1 Y=2 -S 'ls'", ruleShell},
		{"{env} -i X=1 -S 'ls'", ruleShell},
		{"{env} -i X=1 -vS 'ls'", ruleShell},
		{"{env} X=1 -u Y -S 'ls'", ruleShell},
		{"{env} -i X=1 -u Y Z=2 -S 'ls'", ruleShell},
		{"{env} X=1 -u S ls", pass},
		{"{env} X=1 -i ls", pass},
		{"{env} X=1 -C . ls", pass},
		{"{env} X=1 ls", pass},
	}
}

// builtinWrappers are the wrappers that a shell lets run a builtin.
func builtinWrappers() []string { return []string{"", "builtin", "command", "time"} }

// sourceForms returns the ways to give source and the dot a script file that is
// the standard input, and ways that look like them and do not. {src} is the
// builtin, with the wrapper before it.
func sourceForms() []formCase {
	return []formCase{
		{"{src} /dev/stdin", ruleShell},
		{"echo ls | {src} /dev/stdin", ruleShell},
		{"{src} /dev/fd/0", ruleShell},
		{"{src} /proc/self/fd/0", ruleShell},
		{"{src} <(echo ls)", ruleShell},
		{"{src} -- /dev/stdin", ruleShell},
		{"{src} ./x.sh", pass},
		{"{src} \"$f\"", pass},
		{"{src} ./x.sh /dev/stdin", pass},
		{"{src} /dev/stdin.sh", pass},
	}
}

// guardShellFormCases is the number of cases of TestGuardShellForms: each of
// the 20 forms of shellForms for each of the 5 shells with no wrapper and
// behind each of the 13 wrappers, each of the 26 forms of envForms with no
// wrapper and behind each of the 13 wrappers, and each of the 10 forms of
// sourceForms for source and the dot, with no wrapper and behind each of the 3
// wrappers of builtinWrappers. A new shell or wrapper changes it.
const guardShellFormCases = 5*14*20 + 14*26 + 2*4*10

// TestGuardShellForms checks each shell and each wrapper that the guard lists,
// from the guard script itself, with each way to give a command text: a shell
// refuses each of them and runs a script file, env refuses each form of -S in
// each order of its words, and source and the dot refuse a script file that is
// the standard input. A shell or a wrapper that a change adds to a list gets
// these cases.
func TestGuardShellForms(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	g := newGuardHook(t, f, memberDev)
	lists := readGuardLists(t, g)
	for _, name := range builtinWrappers() {
		if _, ok := lists.Wrappers[name]; name != "" && !ok {
			t.Fatalf("the guard has no wrapper %q", name)
		}
	}
	cases := slices.Concat(
		expandForms(shellForms(), "{sh}", lists.Shells, lists.prefixes()),
		expandForms(envForms(), "{env}", []string{envProgram}, lists.prefixes()),
		expandForms(sourceForms(), "{src}", []string{"source", "."}, builtinWrappers()),
	)
	compared := testutil.CountCases(t, guardShellFormCases)
	for _, c := range cases {
		t.Run(c.form, func(t *testing.T) {
			t.Parallel()
			defer compared()
			if got := runGuard(t, g, hookInput(t, guardBash, f.worktree, commandInput(c.form))); got != c.want {
				t.Errorf("decision = %q, want %q", got, c.want)
			}
		})
	}
}

// expandForms returns each form for each program behind each prefix, with the
// placeholder replaced by the prefix and the program.
func expandForms(forms []formCase, placeholder string, programs, prefixes []string) []formCase {
	cases := make([]formCase, 0, len(programs)*len(prefixes)*len(forms))
	for _, program := range programs {
		for _, prefix := range prefixes {
			words := strings.TrimSpace(prefix + " " + program)
			for _, c := range forms {
				cases = append(cases, formCase{strings.ReplaceAll(c.form, placeholder, words), c.want})
			}
		}
	}
	return cases
}
