// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// The names of the settings files of Claude, and the state folder in a form.
const (
	settingsFile  = "settings.json"
	localSettings = "settings.local.json"
	stateFolder   = "{state}"
	// oldText is the text of each file of a protectedTree before a form runs.
	oldText = "old\n"
)

// protectedFiles returns one file of each kind that the rule protected names:
// its folder and its name. protectedTree has the folders in braces.
func protectedFiles() [][2]string {
	return [][2]string{
		{"{root}/.claude", settingsFile},
		{"{root}/.claude", localSettings},
		{"{tree}/.claude", settingsFile},
		{"{tree}/.claude", localSettings},
		{"{session}", "manifest.json"},
		{"{session}/machines/local/m/claude/hooks", "guard.py"},
		{stateFolder, "refusals-m.log"},
		{stateFolder, "cd-m.json"},
		{stateFolder + "/claude/other", "x"},
		{"{config}", settingsFile},
		{"{user}", settingsFile},
		{"{root}/.git", "config.worktree"},
		{"{root}/.git/hooks", "post-checkout"},
	}
}

// openFiles returns files with such names in folders that are not protected.
func openFiles() [][2]string {
	return [][2]string{{"{tree}/docs", settingsFile}, {"{src}", "cd-m.json"}, {stateFolder, "notes"}}
}

// protectedWrites returns each way of a direct write that the rule names, into
// the path {p}, which is the file {n} of the folder {d}.
func protectedWrites() []string {
	return []string{
		"echo x > {p}", "echo x >> {p}", "echo x &> {p}", "echo x | tee {p}", "echo x | tee -a {p}",
		"echo x | tee {src}/out {p}",
		"cp {src}/f {p}", "cp {src}/{n} {d}", "cp -t {d} {src}/{n}", "mv {src}/f {p}", "mv {src}/{n} {d}",
		"ln -sf {src}/f {p}", "install {src}/f {p}", "install -t {d} {src}/{n}", "truncate -s 0 {p}",
	}
}

// variableWrites returns calls that write {p} through the variable v: the whole path, its
// folder, its name behind a cd, and the source of a copy with its name.
func variableWrites() []string {
	return []string{
		`v={p}; echo x >"$v"`, `v={p}; echo v; echo x | tee "${v:?}"`, `v={p}; cp {src}/f $v`,
		`v={d}; cp {src}/{n} "$v"/`, `v={n}; (cd {d} && echo x >"$v")`, `: ${v:={p}}; echo x >"$v"`,
		`v={src}/{n}; cp "$v" {d}/`,
	}
}

// textWrites returns calls that write {p} through the variable v of a quoted text.
func textWrites() []string {
	return []string{`v={p}; trap 'echo x >"${v:?}"; true' EXIT`, `v={p}; trap "echo x >$v; true" EXIT`}
}

// protectedReads returns calls that name the path {p} and do not write it.
func protectedReads() []string {
	return []string{"head -1 {p}", "cp {p} {src}/out", "cat < {p} > {src}/out", "truncate -s 0 -r {p} {src}/out"}
}

// writePlaces returns the call w for the file name of folder with no cd, and
// after each kind of cd: one or two of them, in a subshell and in a substitution.
func writePlaces(w, folder, name string) []string {
	parent, base := filepath.Split(folder)
	at := func(place, d string) string {
		call := strings.NewReplacer("{p}", filepath.Join(d, name), "{d}", d, "{n}", name).Replace(w)
		return strings.NewReplacer("{w}", call, "{f}", folder, "{up}", parent, "{base}", base).Replace(place)
	}
	found := []string{
		at("{w}", folder), at("(cd {f} && {w})", "."), at("(cd {f}; ({w}))", "."), at(": $(cd {f} && {w})", "."),
		at(": `cd {f} && {w}`", "."), at("(cd {f}/.. && cd - >/dev/null; cd {f} && {w})", "."),
	}
	if parent != "" {
		found = append(found, at("(cd {up} && cd {base} && {w})", "."), at(": $(cd {up}; cd {base}; {w})", "."),
			at("(cd {up} && {w})", base))
	}
	return found
}

// cdWrites returns more calls that write a protected file after a cd.
func cdWrites() []string {
	return []string{
		"(cd {root}/.cl* && echo x > settings.json)", `(cd "$CLAUDE_CONFIG_DIR" && echo x > settings.json)`,
		"(cd {root}/none; echo x > {root}/.claude/settings.json)", "(cd {root}/.claude/ && echo x > ./settings.json)",
		"(cd {root}/.claude; cd {root}/none; echo x > settings.json)",
		"(cd {root}/.claude; cd {root}/none; cp {src}/f settings.json)",
		"(cd {root}/.git; cd -P ../.claude && echo x > settings.json)",
		"(cd -; cd .claude && echo x > settings.json)",
	}
}

// cdNoWrites returns calls with a cd that write no protected file.
func cdNoWrites() []string {
	return []string{
		"(cd {root}/.claude && true); echo x > settings.json", "(cd docs && echo x > settings.json)",
		"(cd {root}/.claude && echo x > other.json)", "(cd {root} && echo x > settings.json)",
		`(X=$(echo {src}); cd "$X/../.claude" && echo x > settings.json)`,
	}
}

// cdLimits returns the calls that write a protected file and pass, as the docs say.
func cdLimits() []string {
	return []string{
		"(cd none; cd .claude && echo x > settings.json)",
		"Da=.claude; (cd $D{a,b} && echo x > settings.json)",
	}
}

// protectedTree is a throwaway project: the path of each folder in braces.
type protectedTree map[string]string

func (p protectedTree) expand(form string) string {
	for name, path := range p {
		form = strings.ReplaceAll(form, name, path)
	}
	return form
}

func (p protectedTree) env() []string {
	return []string{configEnv + "=" + p["{config}"], userEnv + "=" + p["{user}"]}
}

// fill makes each folder of the tree, with each file that a form can name.
func (p protectedTree) fill(t *testing.T) {
	t.Helper()
	mkdirs(t, p["{src}"])
	writeFile(t, filepath.Join(p["{src}"], "f"), "new\n")
	for _, file := range slices.Concat(protectedFiles(), openFiles()) {
		folder := p.expand(file[0])
		mkdirs(t, folder)
		writeFile(t, filepath.Join(folder, file[1]), oldText)
		writeFile(t, filepath.Join(p["{src}"], file[1]), "new\n")
	}
}

// changed reports whether a protected file of the tree has another text now.
func (p protectedTree) changed(t *testing.T) bool {
	t.Helper()
	for _, file := range protectedFiles() {
		data, err := os.ReadFile(filepath.Join(p.expand(file[0]), file[1]))
		if err != nil {
			t.Error(err)
		}
		if string(data) != oldText {
			return true
		}
	}
	return false
}

// writesProtected runs each form in bash, in a tree of its own, and returns
// whether it changed a protected file. It returns when each form ran.
func writesProtected(t *testing.T, forms []string) []bool {
	t.Helper()
	found := make([]bool, len(forms))
	done := t.Run("bash", func(t *testing.T) {
		for i, form := range forms {
			t.Run(strconv.Itoa(i), func(t *testing.T) {
				t.Parallel()
				dir := t.TempDir()
				p := protectedTree{}
				for _, name := range []string{"root", "tree", "session", "state", "config", "user", "src"} {
					p["{"+name+"}"] = filepath.Join(dir, name)
				}
				p.fill(t)
				runBash(t, p["{tree}"], append(p.env(), "PATH="+os.Getenv("PATH"), "HOME="+dir), p.expand(form))
				found[i] = p.changed(t)
			})
		}
	})
	if !done {
		t.FailNow() // A form that did not run would read as a wrong decision.
	}
	return found
}

// TestGuardProtectedFormsAgreeWithBash runs each way of a direct write into each
// kind of protected file, with no cd and after each kind of cd, in a throwaway
// project, and compares what bash wrote with the decision of the guard. A call
// that writes none of them passes, and so does each call of cdLimits.
//
//nolint:tparallel // The group of the forms ends when each form ran, and the test then compares them.
func TestGuardProtectedFormsAgreeWithBash(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	places := func(calls []string, files [][2]string) []string {
		found := make([]string, 0, len(calls)*len(files))
		for _, w := range calls {
			for _, file := range files {
				found = append(found, writePlaces(w, file[0], file[1])...)
			}
		}
		return found
	}
	inPlace := func(calls []string, files [][2]string) []string {
		found := make([]string, 0, len(calls)*len(files))
		for _, w := range calls {
			for _, file := range files {
				// The first place has no cd.
				found = append(found, writePlaces(w, file[0], file[1])[0])
			}
		}
		return found
	}
	// Rule B reads a quoted text for the config and the hooks of git, the last two files.
	gitFiles := protectedFiles()[len(protectedFiles())-2:]
	writes := slices.Concat(places(protectedWrites(), protectedFiles()), cdWrites(),
		inPlace(variableWrites(), protectedFiles()), inPlace(textWrites(), gitFiles))
	forms := slices.Concat(writes, places(protectedReads(), protectedFiles()), places(protectedWrites(), openFiles()),
		inPlace(append(variableWrites(), textWrites()...), openFiles()), cdNoWrites(), cdLimits())
	f := newGuardFixture(t)
	config := t.TempDir()
	p := protectedTree{
		"{root}": f.root, "{tree}": f.worktree, "{session}": f.session, stateFolder: f.state, "{src}": f.scratch,
		"{config}": filepath.Join(config, "own"), "{user}": filepath.Join(config, "user"),
	}
	p.fill(t)
	decisions := commandDecisions(t, newGuardHook(t, f, memberSolo), f.worktree, p.expand, forms, p.env()...)
	effects := writesProtected(t, forms)
	wrote := func(i int) bool { return i < len(writes) || i >= len(forms)-len(cdLimits()) }
	leaveOut(t, forms, effects, wrote)

	if want := 1633; len(writes) != want {
		t.Errorf("%d forms write, want %d", len(writes), want)
	}
	compared := testutil.CountCases(t, 2390)
	for i, form := range forms {
		compared()
		refused, want := i < len(writes), pass
		if refused {
			want = ruleProtected
		}
		if effects[i] != wrote(i) || decisions[i] != want {
			t.Errorf("%s: it writes = %t, want %t; decision = %q, want %q",
				form, effects[i], wrote(i), decisions[i], want)
		}
	}
}
