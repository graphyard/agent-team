// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// The words with a variable that more than one table has.
const (
	quotedD = `"$D"`
	quotedB = `"$B"`
)

// simplePaths are paths of a recursive rm in the simple form. {t} is a folder in an own
// place, and D holds {t}/x.
func simplePaths() []string {
	return []string{
		// One variable at the start, in double quotes.
		quotedD, `"${D}"`, `"${D:?}"`, `"${D:?no folder}"`, `"$D/a"`, `"${D:?}/a b"`, `"${D:?}"/a`, `"$D"/a\ b`,
		`"$D"'/a {b}'`, `"$D"/"*"`, `"$D"\/a`,
		// Plain text: bare, quoted, or with a backslash.
		`{t}/x/a`, `'{t}/x/{a,b}'`, `"{t}/x/a?"`, `{t}/x/\*`, `{t}/x/\{a,b`, `{t}/x/a~`,
		`{t}/x/\$D`, `"{t}/x/\$D"`, `{t}/x/a:b=c@d%e+f,g^h#i-j_k`, `{t}/x/é`, "{t}/x/a" + continued + "b",
		// A last /* with no quotes.
		`{t}/x/*`, `"$D"/*`, `"${D:?}"/*`, `"{t}/x/a"/*`,
	}
}

// otherPaths are paths that are not in the simple form, although most of them name
// something in {t}/x.
func otherPaths() []string {
	return []string{
		// A variable with no quotes, behind text, or next to another one.
		`$D`, `${D}`, `${D:?}`, `$D/a`, `"$D$D"`, `"$D"/"$D"`, `"$D"$D`, `{t}/x/"$D"`, `"{t}/x/$D"`, `''"$D"`, `""$D`,
		// Another expansion than $D, ${D}, ${D:?} and ${D:?text}.
		`"${D%x}"`, `"${D:-{t}/x}"`, `"${D:+$D}"`, `"${D?}"`, `"${#D}"`, `"${D:?$D}"`, `"${D[0]}"`, `"$1"`, `"$@"`,
		`"$(echo {t}/x)"`, "\"`echo {t}/x`\"", "`echo {t}/x`", `{t}/x/$(echo a)`, `"$D$(echo a)"`, `{t}/x/$((1))`,
		`<(echo a)`,
		// A brace, and a glob that is no last /*.
		`{t}/x/{a,b}`, `{t}/x/{a}`, `{t}/x/a}`, `{{t}/x/a,{t}/x/b}`, `"$D"{/a,/b}`, `{t}/x/a?`, `{t}/x/[ab]`,
		`{t}/x/a]`, `{t}/x/a*`, `{t}/x/*a`, `{t}/x/*/a`, `{t}/x/*/*`, `{t}/x/**`, `{t}/x/*"a"`, `"$D/"*`, `{t}/x\/*`,
		// Text that bash changes, and other characters.
		`{t}/x/$'a'`, `{t}/x/$"a"`, `$'{t}/x'`, `$"{t}/x"`, `{t}/x/a$`, `"{t}/x/a$"`, `~/x`, `{t}/x/!a`,
		// An option that bash builds.
		`-{f,v} {t}/x`, `-"$D" {t}/x`, `-$D {t}/x`, `-* {t}/x`,
	}
}

// startVariable is a variable at the start of a text in double quotes: $NAME, ${NAME},
// ${NAME:?} or ${NAME:?text}.
var startVariable = regexp.MustCompile("^\\$([A-Za-z_][A-Za-z0-9_]*|" +
	"\\{[A-Za-z_][A-Za-z0-9_]*(:\\?[^\"'$`\\\\{}]*)?\\})")

// quotedEnd returns the place of the double quote that ends text, or -1 when an expansion
// or no end is in it.
func quotedEnd(text string) int {
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '"':
			return i
		case '$', '`':
			return -1
		case '\\':
			i++
		default:
		}
	}
	return -1
}

// simpleWords reports whether each word of text, the words behind an rm, is in the simple
// form of the docs. It reads one word after the other and shares no code with the guard.
func simpleWords(text string) bool {
	first, slash := true, false
	for i := 0; i < len(text); i++ {
		starts, afterSlash, length := first, slash, 0
		first, slash = text[i] == ' ', text[i] == '/'
		switch text[i] {
		case '\\':
			length = 1
		case '\'':
			length = strings.Index(text[i+1:], "'") + 1
		case '"':
			variable := ""
			if starts {
				variable = startVariable.FindString(text[i+1:])
			}
			end := quotedEnd(text[i+1+len(variable):])
			if end < 0 {
				return false
			}
			length = len(variable) + end + 1
		case '*':
			if !afterSlash || !strings.HasPrefix(text[i+1:]+" ", " ") {
				return false
			}
		default:
			if text[i] == '~' && starts || strings.IndexByte("{}[]?$`!()<>|&;\t\n", text[i]) >= 0 {
				return false
			}
		}
		i += length
	}
	return true
}

// TestGuardRecursiveSimpleForm gives a recursive rm each of simplePaths and of otherPaths.
// The guard refuses each other path, with a reason that shows the simple form, and
// simpleWords decides the same.
func TestGuardRecursiveSimpleForm(t *testing.T) {
	t.Parallel()
	top := makeSharedLayout(t)
	mkdirs(t, top+"/tmp/s/x/a")
	cwd := filepath.Join(top, "work", treeOwn)
	paths := slices.Concat(simplePaths(), otherPaths())
	inputs := make([]string, len(paths))
	for i, path := range paths {
		paths[i] = strings.ReplaceAll(path, "{t}", top+"/tmp/s")
		inputs[i] = hookInput(t, guardBash, cwd, commandInput("D="+top+"/tmp/s/x; rm -r "+paths[i]))
	}
	compared := testutil.CountCases(t, 26+55)
	for i, result := range runBatch(t, layoutGuard(t, top, memberDev).script, inputs, "HOME="+top+"/home") {
		compared()
		got, err := result.decision()
		if err != nil {
			t.Fatal(err)
		}
		want := pass
		if i >= len(simplePaths()) {
			want = ruleDestructive
		}
		if got != want || want != pass && !strings.Contains(result.Stdout, "simple form") {
			t.Errorf("rm -r %s: decision %q, want %q: %s", paths[i], got, want, result.Stdout)
		}
		if simpleWords(paths[i]) != (want == pass) {
			t.Errorf("simpleWords(%q) = %t", paths[i], want != pass)
		}
	}
}

// TestGuardRecursiveLocale gives a recursive rm a folder with the top of a repository, whose
// name is one character of two bytes. The locale changes what ?? names, and not what a last
// /* names. So the guard needs no rule for the locale.
func TestGuardRecursiveLocale(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	top := makeSharedLayout(t)
	mkdirs(t, top+"/tmp/r/é/.git", top+"/tmp/r/ab", top+"/tmp/s/out/é", top+"/tmp/s/out/ab")
	cwd := filepath.Join(top, "work", treeOwn)
	repository, out := top+"/tmp/r/é", []string{"-rf", top + "/tmp/s/out/ab", top + "/tmp/s/out/é"}
	calls := []string{
		"LC_ALL=C; rm -rf " + top + "/tmp/r/??",
		"rm -rf " + top + "/tmp/s/out/*",
		"LC_ALL=C; rm -rf " + top + "/tmp/s/out/*",
		"LC_ALL=C sort a > b; rm -rf " + top + "/tmp/s/out/*",
		"LANG=C; LC_CTYPE=C; rm -rf " + top + "/tmp/s/out/*",
	}
	decisions := splitDecisions(t, layoutGuard(t, top, memberDev), cwd, calls)
	compared := testutil.CountCases(t, 5)
	for i, args := range removalArguments(t, calls, cwd, top+"/home") {
		compared()
		slices.Sort(args)
		if i == 0 {
			if !slices.Contains(args, repository) || decisions[i] != ruleDestructive {
				t.Errorf("%s: bash gives %q, decision %q", calls[i], args, decisions[i])
			}
			continue
		}
		if !slices.Equal(args, out) || decisions[i] != pass {
			t.Errorf("%s: bash gives %q, want %q, decision %q", calls[i], args, out, decisions[i])
		}
	}
}
