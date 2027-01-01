// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// printedWords are commands that print their words with printf, and run
// nothing else than printf, true, false, cat, wait and built-in tests. Left
// out: each form that bash expands (variables, globs, braces, a tilde and a
// substitution with output), |& (macOS has bash 3.2), a heredoc and a process
// substitution.
func printedWords() []string {
	return []string{
		`printf '[%s]' a b  c`,
		`printf '[%s]' 'a b' "c d" e\ f`,
		`printf '[%s]' 'a"b' "a'b" "a\"b\\c" "a\qb" "\$x \` + "`" + `"`,
		`printf '[%s]' $'a\tb' $'c\nd' $'e\\f' $'g\'h' $'\x41\101' $"i j"`,
		`printf '[%s]' a'b'"c"$'d'\e`,
		`printf '[%s]' '' "" x''y`,
		"printf '[%s]' a \\\n b c\\\nd \"e\\\nf\"",
		"printf '[%s]' a # b c\nprintf '[%s]' d#e '#f' \\#g",
		`printf '[%s]' a; printf '[%s]' b && printf '[%s]' c`,
		"printf '[%s]' a\nprintf '[%s]' b\n\nprintf '[%s]' c;",
		`false || printf '[%s]' a`,
		`(printf '[%s]' a; printf '[%s]' b) && { printf '[%s]' c; }`,
		`printf '[%s]' a 2>&1 </dev/null; printf '[%s]' b 2>/dev/null`,
		`printf '[%s]' a | cat`,
		`if true; then printf '[%s]' a; fi`,
		`for i in 1; do printf '[%s]' a; done`,
		`case x in (y|x) printf '[%s]' a ;; esac`,
		`[[ a < b ]] && printf '[%s]' a`,
		`(( 1 + 1 )) && printf '[%s]' a`,
		`x=1 y+=2 printf '[%s]' a x=3`,
		`! false && printf '[%s]' '<<' '$(x)' '&&' '|' ';' '>' '('`,
		`printf '[%s]' a & wait`,
		`time printf '[%s]' a`,
		`printf '[%s]' a$ "b$" {} { } if then fi`,
		"printf '[%s]' é 'ü ö'",
	}
}

// wordsScript prints the words of each command that the guard reads from its
// argument.
const wordsScript = `import json, runpy, sys
parse = runpy.run_path(sys.argv[1], run_name="guard")["parse"]
print(json.dumps([[w.value for w in c.words] for c in parse(sys.argv[2])]))
`

// TestGuardSplitsAsBash compares the words that the guard reads from a command
// with the words that bash gives printf.
func TestGuardSplitsAsBash(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	f := newGuardFixture(t)
	g := newGuardHook(t, f, memberDev)
	compared := testutil.CountCases(t, 25)
	for _, command := range printedWords() {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			defer compared()
			want := bashPrints(t, command)
			//nolint:gosec // G204: python3 on the test hook
			cmd := exec.CommandContext(t.Context(), python(t), "-I", "-c", wordsScript, g.script, command)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("guard: %v\n%s", err, out)
			}
			if got := printed(t, out); got != want {
				t.Errorf("the guard reads %q, bash prints %q", got, want)
			}
		})
	}
}

// bashPrints returns what command prints in bash, with the PATH of the system.
func bashPrints(t *testing.T, command string) string {
	t.Helper()
	//nolint:gosec // G204: rows of the test
	bash := exec.CommandContext(t.Context(), "bash", "--norc", "--noprofile", "-c", command)
	bash.Env = []string{"PATH=" + systemPath, "LANG=C.UTF-8"}
	out, err := startedOutput(t, bash)
	if err != nil {
		t.Fatalf("bash: %v", err)
	}
	return string(out)
}

// printed returns what the printf commands of the words out print.
func printed(t *testing.T, out []byte) string {
	t.Helper()
	var commands [][]string
	err := json.Unmarshal(out, &commands)
	if err != nil {
		t.Fatalf("words %q: %v", out, err)
	}
	var printed []string
	for _, words := range commands {
		if len(words) == 0 || words[0] != "printf" {
			continue
		}
		for _, w := range words[2:] {
			printed = append(printed, "["+w+"]")
		}
	}
	return strings.Join(printed, "")
}
