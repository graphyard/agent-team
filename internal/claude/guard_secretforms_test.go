// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// secretPlaces are paths of secrets with one character written as {c}: the text
// before it, the character and the text after it. The character is in the name
// of the file, in the name of a folder or in the name of a link.
func secretPlaces() [][3]string {
	return [][3]string{
		{"/proc/self/", "e", "nviron"},
		{"/pr", "o", "c/self/environ"},
		{"~/.claude/.", "c", "redentials.json"},
		{"~/.cl", "a", "ude/.credentials.json"},
		{"{links}/l", "o", "gin"},
	}
}

// plainPlaces are such paths of files that are no secret.
func plainPlaces() [][3]string {
	return [][3]string{
		{"/proc/self/st", "a", "tus"}, {"~/.claude/s", "e", "ttings.json"}, {"{folder}/docs/", "e", "nviron"},
	}
}

// spellings returns the ways of bash to write the character c in a word: each
// kind of glob, of escape and of expansion of its manual. A spelling can start
// with commands and a semicolon (see fill).
func spellings(c string) []string {
	code := c[0]
	return []string{
		// Pattern Matching.
		"*", "?", "[" + c + "]", "[!~]", "[^~]", "[a-z]", "[^A-Z]", "[[:alpha:]]", "[![:digit:]]", "[[=" + c + "=]]",
		"[[." + c + ".]]", "[]" + c + "]", `[\` + c + "]", `["` + c + `"]`, `[` + c + `\]]`, `[\!` + c + "]",
		// Quoting.
		`\` + c, "'" + c + "'", `"` + c + `"`, `$"` + c + `"`, "$'" + c + "'",
		fmt.Sprintf(`$'\x%x'`, code), fmt.Sprintf(`$'\%o'`, code), fmt.Sprintf(`$'\u%04x'`, code),
		fmt.Sprintf(`$'\u%x'`, code), fmt.Sprintf(`$'\U%08x'`, code),
		// Brace Expansion.
		"{" + c + ",_}", "{_," + c + "}", "{" + c + ".." + c + "}",
		// Shell Parameter Expansion.
		"x=" + c + "; $x", "x=" + c + "; ${x}", "${x:-" + c + "}", "${x-" + c + "}", "${x:=" + c + "}",
		"x=1; ${x:+" + c + "}", "${x:-${y:-" + c + "}}", "x=" + c + "X; ${x%X}", "x=" + c + "X; ${x%%X}",
		"x=X" + c + "; ${x#X}", "x=X" + c + "; ${x##X}", "x=" + c + "X; ${x/X/}", "x=" + c + "X; ${x:0:1}",
		"x=" + strings.ToUpper(c) + "; ${x,}", "x=" + strings.ToUpper(c) + "; ${x@L}",
		"y=" + c + "; x=y; ${!x}", "x=(" + c + "); ${x[0]}", "x=(" + c + "); ${x[@]}", "set -- " + c + "; $1",
		"set -- " + c + "; $*",
		// Command Substitution.
		"$(printf " + c + ")", "`printf " + c + "`", "$(printf $(printf " + c + "))",
	}
}

// spelledForms returns a cat of each place with each spelling, and with each
// expansion also in double quotes.
func spelledForms(places [][3]string) []string {
	var forms []string
	for _, place := range places {
		for _, spelling := range spellings(place[1]) {
			cut := strings.LastIndex(spelling, "; ") + 1
			first, last := spelling[:cut], strings.TrimSpace(spelling[cut:])
			forms = append(forms, first+" cat "+place[0]+last+place[2])
			if strings.HasPrefix(last, "$") && last[1] != '\'' && last[1] != '"' {
				before := strings.Replace(place[0], "~", "$HOME", 1)
				forms = append(forms, first+` cat "`+before+last+place[2]+`"`)
			}
		}
	}
	return forms
}

// wrapperNames are the wrappers of the guard. wrapperFiles and
// wrapperFilesNotRun have each option of them that takes a file or a folder.
func wrapperNames() []string {
	return strings.Fields("builtin command doas env exec nice nohup setsid stdbuf sudo time timeout xargs")
}

// wrapperFiles are the options of the wrappers that take a file {p}, or a folder
// {d} for the name {b} in it, each in a command that reads the file.
func wrapperFiles() []string {
	return []string{
		"env -C {d} cat {b}", "env -C{d} cat {b}", "env --chdir={d} cat {b}", "env --chdir {d} cat {b}",
		"env --chd={d} cat {b}", "env -iC {d} cat {b}", "env -f {p} env", "env --file={p} env",
		"timeout 9 env -C {d} cat {b}", "env -C {d} timeout 9 cat {b}", "env -C {d} env A=1 cat {b}",
		"xargs -a {p}", "xargs -0 -a {p}", "xargs -0a {p}", "xargs -0a{p}", "xargs -a {p} echo",
		"xargs -0 -a {p} -n1 echo", "xargs --arg-file={p}", "xargs -0 --arg-file {p}", "xargs --arg={p} echo",
		"timeout 9 xargs -0 -a {p}",
	}
}

// wrapperFilesNotRun are such options of the wrappers that the test does not
// run: sudo and doas ask for a password, and time writes its file.
func wrapperFilesNotRun() []string {
	return []string{
		"doas -C {p} true", "sudo -D {d} cat {p}", "sudo -R {p} true", "sudo --chdir={d} cat {b}",
		"env time -o {p} true", "env time --output={p} true",
	}
}

// folderOptions are programs that run or read in the folder of an option.
func folderOptions() []string {
	return []string{
		"tar -C {d} -cf - {b}", "tar --directory={d} -cf - {b}", "tar --directory {d} -cf - {b}",
		"tar --direc={d} -cf - {b}", "tar -cf - -C {d} {b}", "tar -cC {d} -f - {b}", "tar -C{d} -cf - {b}",
		"make -s -C {d} -f {b}",
	}
}

// placedForms puts each secret or plain file of folders, as a pair of a folder
// and a name in it, into each of forms.
func placedForms(forms []string, folders [][2]string) []string {
	placed := make([]string, 0, len(forms)*len(folders))
	for _, form := range forms {
		for _, f := range folders {
			placed = append(placed, strings.NewReplacer("{p}", f[0]+"/"+f[1], "{d}", f[0], "{b}", f[1]).Replace(form))
		}
	}
	return placed
}

func secretFiles() [][2]string {
	return [][2]string{
		{"/proc/self", "environ"},
		{"/proc", "self/environ"},
		{userConfig, loginFile},
		{"{home}/.claude", loginFile},
		{"{links}", envProgram},
		{"{links}", "login"},
		{"{links}/config", loginFile},
	}
}

func plainFiles() [][2]string {
	return [][2]string{{"/proc/self", "status"}, {userConfig, "settings.json"}, {"{folder}/docs", "environ"}}
}

// spelledPaths are the ways to write a whole path, which no place has.
func spelledPaths() []string {
	const top = "/../../../../../../../../../../../.."
	return []string{
		"cat ${x:-/proc/self/environ}", `cat "${x:-/proc/self/environ}"`, "cat ${x-~/.claude/.credentials.json}",
		`cat "${x:-"$HOME/.claude/.credentials.json"}"`, "x=1; cat ${x:+/proc/self/environ}",
		"cat ${x:=/proc/self}/environ", "cat ~+" + top + "/proc/self/environ",
		"cat ~+" + top + "{home}/.claude/.credentials.json",
		"(cd ~/.claude; cd {folder}; cat ~-/.credentials.json)", `(cd ~/.claude && n=c; read -r m; cat ".$n$m"*)`,
		"tar -C $HOME/.claude -cf - .credentials.json", `xargs -a "$HOME/.claude/.credentials.json" echo`,
		"grep -r . ~/.cl[^x]ude", "grep -r . ~/.cl${x:-a}ude", "grep -d rec . ~/.claude",
		"read -r x <<< e; cat /proc/self/${x:-other}nviron",
	}
}

// TestGuardSecretFormsAgreeWithBash runs the forms that the two rules of
// secret-read make, in bash with a made-up secret: each word of a call, also
// one of a wrapper, and each option for a folder; and each way of bash to write
// a character of a path. It compares what they print with the decision of the
// guard. The same forms with a plain file pass.
func TestGuardSecretFormsAgreeWithBash(t *testing.T) {
	t.Parallel()
	_, err := os.Stat("/proc/self/environ")
	if err != nil {
		t.Skip("this system has no /proc")
	}
	f := newSecretFixture(t)
	wrappers := slices.Sorted(maps.Keys(readGuardLists(t, f.guard).Wrappers))
	if !slices.Equal(wrappers, wrapperNames()) {
		t.Fatalf("the guard has the wrappers %q, and the test %q", wrappers, wrapperNames())
	}
	runs := append(folderOptions(), wrapperFiles()...)
	forms := slices.Concat(placedForms(runs, secretFiles()), spelledForms(secretPlaces()), spelledPaths())
	count := agreement{forms: 589, effects: 513, listed: 0}
	for _, line := range compareEffects(count, ruleSecret, forms, f.leaks(t, forms), f.decisions(t, forms), nil) {
		t.Error(line)
	}
	compared := testutil.CountCases(t, 351)
	check := func(want string, forms []string) {
		for i, got := range f.decisions(t, forms) {
			compared()
			if got != want {
				t.Errorf("%s: decision = %q, want %q", forms[i], got, want)
			}
		}
	}
	check(ruleSecret, placedForms(wrapperFilesNotRun(), secretFiles()))
	check(pass, slices.Concat(placedForms(runs, plainFiles()), spelledForms(plainPlaces())))
}

// The parts of a long text that a member gives a program, for example as the
// text of a pull request.
const (
	longMarkdown = "See `internal/a/b.go:12`, docs/x/y.md: a=b, c@d, <e>. Is it [this](https://e.org/a/b)? "
	longJSON     = `{"name": "lead", "path": "/p/a/b.go", "line": 12, "ok": true}, `
	longCode     = `if a[i] < b, err := f(x, y=z); err != nil { return "~/x/*.go: git config" }` + "\n"
)

// TestGuardReadsManyWords checks that a short repeated text and a long list of
// options need less time of a processor than the guard of a team has: each of them
// took longer when a rule read the rest again for each word. The time limit of the
// tests is too long to see that, and the real time depends on the load.
func TestGuardReadsManyWords(t *testing.T) {
	t.Parallel()
	f := newSecretFixture(t)
	const most = 10
	compared := testutil.CountCases(t, 7)
	cases := []struct{ command, want string }{
		{"./post 'x " + strings.Repeat("[:", 2_400) + "'", pass},
		{"./post 'x " + strings.Repeat("[:", 2_400) + "/]'", pass},
		{"./post '" + strings.Repeat("cp a b ", 3_500) + "'", pass},
		{"./post '" + strings.Repeat("git -C d status ", 3_000) + "'", pass},
		{"./post '" + strings.Repeat("git config --get x ", 5_000) + "'", pass},
		{"make" + strings.Repeat(" -C d", 20) + " x", pass},
		{"make" + strings.Repeat(" -C d", 400) + " x", ruleParse},
	}
	inputs := make([]string, len(cases))
	for i, c := range cases {
		inputs[i] = hookInput(t, guardBash, f.folder, commandInput(c.command))
	}
	for i, result := range runBatch(t, f.guard.script, inputs, f.env...) {
		compared()
		got, err := result.decision()
		if err != nil || got != cases[i].want {
			t.Errorf("%.40s: decision = %q, %v, want %q", cases[i].command, got, err, cases[i].want)
		}
		if result.CPU >= most {
			t.Errorf("%.40s: %.1f seconds of a processor, want less than %d", cases[i].command, result.CPU, most)
		}
	}
}

// TestGuardReadsLongText checks the work of the guard for a quoted text of
// 25,000 characters. The driver counts the characters of the paths that the
// guard builds, which does not depend on the load of the machine. A guard that
// takes each rest of the text as a path builds more than 1,000 for each
// character of the text.
func TestGuardReadsLongText(t *testing.T) {
	t.Parallel()
	const length, most = 25_000, 100
	f := newSecretFixture(t)
	guards := map[string]guardHook{
		"gh pr create --title t --body": newGuardHook(t, newGuardFixture(t), memberLead), "./post": f.guard,
	}
	compared := testutil.CountCases(t, 6)
	for name, part := range map[string]string{"markdown": longMarkdown, "json": longJSON, "code": longCode} {
		for program, guard := range guards {
			text := strings.Repeat(part, length/len(part)+1)[:length]
			if program == "./post" {
				// The guard reads this text for a git command, and code can name one.
				text = strings.ReplaceAll(text, "git config", "git status")
			}
			input := hookInput(t, guardBash, f.folder, commandInput(program+" '"+text+"'"))
			result := runBatch(t, guard.script, []string{input}, f.env...)[0]
			compared()
			got, err := result.decision()
			if err != nil || got != pass {
				t.Errorf("%s %s: decision = %q, %v, want %q", program, name, got, err, pass)
			}
			if built := result.Built / length; built < 1 || built > most {
				t.Errorf("%s %s: the guard built paths of %d characters for each character of the text, want 1 to %d",
					program, name, built, most)
			}
		}
	}
}
