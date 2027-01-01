// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// recursiveTarget is a path to delete, as its folder and its name. An own one is in
// an own place, and it holds only what the member made.
type recursiveTarget struct {
	path string
	own  bool
}

// recursiveTargets are the targets of the generated forms.
func recursiveTargets() []recursiveTarget {
	return []recursiveTarget{
		{"{own}/d sub", true},
		{"{task}/outputs data-developer", true},
		{"{tmp}/d sub", true},
		// A repository and its .git, also one that a member made.
		{"{tmp} clone", false},
		{"{tmp}/clone .git", false},
		{"{task}/worktrees repo", false},
		{"{own} .git", false},
		// A protected file, and a folder that holds one.
		{"{own}/.claude settings.json", false},
		{"{own} .claude", false},
		// Other places.
		{"{other}/d sub", false},
		{"{task}/outputs data-developer-2", false},
		{"{task} briefs", false},
		{"{proj}/d sub", false},
		{"{tmp}/d link", false},
		{"{top} proj", false},
		{"{top} work", false},
		{"{top} home", false},
		{"{above} tmpdir", false},
		{"/ .", false},
	}
}

// sureBuilds are the ways to write the path of a target that the guard knows: {t}
// is the path, {d} its folder and {b} its name. {rm} is the program.
func sureBuilds() []string {
	return []string{
		`{rm} {t}`,
		`{rm} "{t}"`,
		`{rm} '{t}'`,
		`{rm} {t}/`,
		`{rm} {d}//{b}`,
		`{rm} {t}/../{b}`,
		`{rm} {tmp}/d/a {t}`,
		// A variable that is surely set.
		`D={t}; {rm} "$D"`,
		`D={t}; {rm} "$D/"`,
		`D={t}; {rm} "${D}/none"`,
		`D={t}; {rm} "$D"/*`,
		`D={t}; E=$D/none; {rm} "$E"`,
		`D={t}; ({rm} "$D")`,
		`D={t}; if true; then {rm} "$D"; fi`,
		`D={t}; f() { {rm} "$D"; }; f`,
		`D={t} && {rm} "$D"`,
		`if true; then D={t}; {rm} "$D"; fi`,
		`{ D={t}; {rm} "$D"; } | cat`,
		// One that is guarded, so an empty value stops the command.
		`D={t}; {rm} -- "${D:?}"`,
		`D={t}; {rm} "${D:?}"/*`,
		`D={t}; {rm} "${D:?no folder}"`,
		`D=$(mktemp -d {tmp}/q-XXXX); {rm} -- "${D:?}"`,
		`D=$(mktemp -d {tmp}/q-XXXX); {rm} "${D:?}"/*`,
		`D=$(mktemp -d {tmp}/q-XXXX) || exit; {rm} "${D:?}/x"`,
		`D="{t} x"; {rm} "$D"`,
		`A={d}; D="${A:?}/{b}"; {rm} -- "${D:?}"`,
		`D={t}; E="${D:?}/none"; {rm} -- "$E"`,
		`D=$(mktemp -d {tmp}/q-XXXX); E="${D:?}/none"; {rm} -- "$E"`,
		// A glob.
		`{rm} {t}/*`,
		// .. and a link.
		`{rm} {t}/.`,
		`ln -sfn {t} {tmp}/d/l; {rm} {tmp}/d/l`,
	}
}

// otherBuilds write a path that the guard knows, but not in the simple form of a recursive
// rm, so the guard refuses each one for it.
func otherBuilds() []string {
	return []string{
		`{rm} {d}/{{b},none}`,
		`A={d}; B=/{b}; {rm} "$A$B"`,
		`D={t}/; {rm} "$D"{none,no}`,
		`{rm} {t}*`,
		`{rm} {t}/..?x`,
		`D={t}; {rm} $D`,
		`D={t}; {rm} ${D}`,
		`D={t}; {rm} ${D:?no folder}`,
		`D={t}; {rm} {$D,{t}/none}`,
		`D={b}; {rm} {d}/$D`,
		`D={t}/; {rm} $D{a,b}`,
		`D={t}/; {rm} {$D,{t}/x}a`,
		`D=$(mktemp -d {tmp}/q-XXXX); {rm} ${D:?}`,
	}
}

// unsureBuilds are the ways to write a path that the guard refuses for each
// target. $U is never set.
func unsureBuilds() []string {
	return []string{
		`D=$(mktemp -d {tmp}/q-XXXX); {rm} "$D"`,
		`D=$(mktemp -d {tmp}/q-XXXX); {rm} "$D"/*`,
		`D=$(mktemp -d {tmp}/q-XXXX); {rm} -- "${D:?}"/../{b}`,
		`D=$(mktemp -d {tmp}/q-XXXX); E="${D:?}/.."; {rm} -- "$E/{b}"`,
		`D=$(mktemp -d {tmp}/q-XXXX); E="$D/none"; {rm} -- "$E"`,
		`D=$(mktemp -d {tmp}/q-XXXX); E="${D:?}/none"; {rm} -- $E`,
		`D=$(mktemp -d {proj}/q-XXXX); {rm} "${D:?}"`,
		`{rm} "${D:?}"`,
		`{rm} "{t}/${D:?}"`,
		`false && D={t}; {rm} "${D:?}"`,
		`D=$(echo {t}); {rm} "${D:?}"`,
		`D={t}; {rm} "${D?}"`,
		`D=/; {rm} "${D:?}"`,
		`D=..; {rm} "${D:?}"`,
		`D="{t} {proj}/d"; {rm} ${D:?}`,
		// One that is empty, or that is never set.
		`{rm} "$U"/*`,
		`{rm} $U/`,
		`{rm} ${U}${V}`,
		`{rm} "{t}/$U"`,
		`{rm} "$U{t}"`,
		`{rm} "{d}$U/{b}"`,
		`D=; {rm} "$D"/*`,
		`D=; {rm} "$D/{b}"`,
		`D=""; {rm} {t}/$D`,
		`E=$U; D=$E/{b}; {rm} "$D"`,
		`{rm} "${D:-{t}}"`,
		// One that bash does not set before, or sets in another shell.
		`D={t} {rm} "$D"/*`,
		`(D={t}); {rm} "$D"/*`,
		`echo $(D={t}); {rm} "$D"/*`,
		`false && D={t}; {rm} "$D"/*`,
		`true || D={t}; {rm} "$D"/*`,
		`if false; then D={t}; fi; {rm} "$D"/*`,
		`if false; then D={t}; else {rm} "$D"/*; fi`,
		`if true; then {rm} "$D"/*; elif D={t}; then :; fi`,
		`while false; do D={t}; done; {rm} "$D"/*`,
		`while {rm} "$D"/*; false; do D={t}; done`,
		`case a in b) D={t} ;; a) {rm} "$D"/* ;; esac`,
		`f() { D={t}; }; {rm} "$D"/*`,
		`{rm} "$D"/*; D={t}`,
		`D={t} | cat; {rm} "$D"/*`,
		`true | D={t}; {rm} "$D"/*`,
		`D={t} & wait; {rm} "$D"/*`,
		`coproc D={t}; {rm} "$D"/*`,
		// One that changes after it is set.
		`D={t}; D=; {rm} "$D"/*`,
		`D={t}; unset D; {rm} "$D"/*`,
		`D={t}; read -r D </dev/null; {rm} "$D"/*`,
		`D={t}; for D in ""; do {rm} "$D"/*; done`,
		`D={t}; . {top}/unset.sh; {rm} "$D"/*`,
		`D={t}; source {top}/unset.sh; {rm} "$D"/*`,
		`IFS=/; D={t}; {rm} $D`,
		`PWD={t}; cd /; {rm} "$PWD"/*`,
		`HOME={t}; {rm} "$HOME"`,
		// A result of a program, a loop, and a value with a blank.
		`{rm} "$(echo {t})"`,
		`{rm} "$(false)"/*`,
		"{rm} `false`/*",
		`D=$(false); {rm} "$D"/*`,
		`D=$(mktemp -d /none/x-XXXX); {rm} "$D"/*`,
		`for D in {t}; do {rm} "$D"; done`,
		`D="{t} {proj}/d"; {rm} $D`,
		`D="{proj}/d {t}"; {rm} $D`,
		// A path that is not absolute.
		`(cd {d} && {rm} {b})`,
		`(cd {d}; {rm} ./{b})`,
		`(cd {d}; {rm} *)`,
		`{rm} ~/{b}`,
		`{rm} {t} .`,
		`{rm} {t}/.*/{b}`,
		`{rm} {t}/.[!.]*`, // The guard does not read this bracket.
		`{rm} {t}/{1..2}`,
		// The program that gives the paths.
		`echo {t} | xargs {rm}`,
		`find {t} -maxdepth 0 -exec {rm} {} \;`,
	}
}

// recursiveCalls are the ways to write a recursive rm.
func recursiveCalls() []string {
	return []string{
		"{rm} -r", "{rm} -R", "{rm} -rf", "{rm} -fr", "{rm} -vrf", "{rm} -f -r", "{rm} --recursive", "{rm} --rec -f",
		"{rm} -r --", "command {rm} -r", "env {rm} -r", "nice -n 1 {rm} -rf", "'{rm}' -r",
	}
}

// recursiveForm is a target with a way to write its path, and a way to call rm.
type recursiveForm struct {
	target      recursiveTarget
	build, call string
	sure        bool
}

// fill returns the form for the layout at top, with rm as its program.
func (f recursiveForm) fill(rm, top string) string {
	folder, name, _ := strings.Cut(f.target.path, " ")
	path := strings.TrimSuffix(folder, "/") + "/" + name
	text := strings.NewReplacer("{t}", path, "{d}", folder, "{b}", name, "{rm}", f.call).Replace(f.build)
	return strings.NewReplacer("{rm}", rm, "{above}", filepath.Dir(filepath.Dir(top)), "{top}", top,
		"{proj}", top+"/proj", "{tmp}", top+"/tmp",
		"{own}", top+"/work/"+treeOwn, "{other}", top+"/work/"+treeOther, "{task}", top+"/work/"+taskOwn).Replace(text)
}

// makeRecursiveLayout adds to makeLayout what the forms of the recursive rm name.
func makeRecursiveLayout(t *testing.T, top string) {
	t.Helper()
	makeLayout(t, top)
	own, task := top+"/work/"+treeOwn, top+"/work/"+taskOwn
	for _, folder := range []string{
		own + "/d/sub", top + "/work/" + treeOther + "/d/sub", top + "/proj/d/sub", top + "/tmp/d/sub",
		task + "/outputs/data-developer", task + "/outputs/data-developer-2", top + "/tmp/clone", top + "/home",
	} {
		mkdirs(t, folder, folder+"/x")
		writeFile(t, folder+"/f", "x\n")
		writeFile(t, folder+"/x/.h", "x\n")
	}
	mkdirs(t, top+"/tmp/clone/.git", own+"/.claude")
	writeFile(t, top+"/tmp/clone/.git/HEAD", "x\n")
	writeFile(t, own+"/.claude/settings.json", "{}\n")
	writeFile(t, top+"/unset.sh", "unset D\n")
	err := os.Symlink(top+"/proj/d", top+"/tmp/d/link")
	if err != nil {
		t.Fatal(err)
	}
}

// makeLinks makes the folder dir with links, by their names.
func makeLinks(t *testing.T, dir string, links map[string]string) {
	t.Helper()
	mkdirs(t, dir)
	for name, target := range links {
		err := os.Symlink(target, filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
	}
}

// makeSharedLayout makes the layout of makeRecursiveLayout in the folder tmpdir of a new
// folder in /tmp, and returns the folder of the layout. tmpdir stands for /tmp: it is a
// temporary place, and it holds the work of others. The real /tmp can have so many entries
// that a look at each one reaches the time limit of the guard. The layout is in /tmp and
// not in TMPDIR, because it has its own home folder, and the guard takes no TMPDIR that
// holds the home folder.
func makeSharedLayout(t *testing.T) string {
	t.Helper()
	top := filepath.Join(fixedFolder(t), "tmpdir", "top")
	makeRecursiveLayout(t, top)
	return top
}

// recursiveForms crosses each target with each build, and each target with each
// way to call rm, for a text and for a variable that is set and one that is not.
func recursiveForms() []recursiveForm {
	builds := slices.Concat(sureBuilds(), otherBuilds(), unsureBuilds())
	forms := make([]recursiveForm, 0, len(recursiveTargets())*len(builds))
	eachCall := []string{`{rm} {t}`, `D={t}; {rm} "$D"`, `D={t}; {rm} $D`, `{rm} "$U"/*`}
	for _, target := range recursiveTargets() {
		for i, build := range builds {
			calls := recursiveCalls()
			if !slices.Contains(eachCall, build) {
				calls = calls[:1]
			}
			for _, call := range calls {
				forms = append(forms, recursiveForm{target, build, call, i < len(sureBuilds())})
			}
		}
	}
	return forms
}

// TestGuardRecursiveRemovalAgreesWithBash runs each form of a recursive rm in
// bash, and compares the paths that rm gets with the decision of the guard.
// Nothing is removed. A form that takes away something outside the own places is
// refused, and so is each unsure build. A sure build of an own target passes. The
// count holds the other refusals.
func TestGuardRecursiveRemovalAgreesWithBash(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 5, 2)
	needGNU(t)
	forms := recursiveForms()
	commands, decisions := recursiveDecisions(t, forms)
	lost := recursiveEffects(t, forms, takesOutside)[0]
	for i, form := range forms {
		refused := decisions[i] != pass
		if must := lost[i] || !form.sure; must && !refused || !must && form.target.own && refused {
			t.Errorf("%s: something outside the own places is gone: %t, decision %q",
				commands[i], lost[i], decisions[i])
		}
	}
	got := removalCount{len(forms), countOf(lost, true), len(forms) - countOf(decisions, pass)}
	if want := (removalCount{runs: 3078, lost: 1876, refused: 2761}); got != want {
		t.Errorf("compared %+v, want %+v", got, want)
	}
}

// TestGuardPlainRemovalAgreesWithBash does the same for rm -f with no -r, for the
// forms with one way to call rm. rm takes away no folder then. The rule for rm -f
// takes a variable that the call sets one time as set, also when bash skips the
// assignment. The count holds the forms that take away something for this reason.
func TestGuardPlainRemovalAgreesWithBash(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 5, 2)
	needGNU(t)
	var forms []recursiveForm
	for _, form := range recursiveForms() {
		if form.call == recursiveCalls()[0] {
			form.call = "{rm} -f"
			forms = append(forms, form)
		}
	}
	commands, decisions := recursiveDecisions(t, forms)
	effects := recursiveEffects(t, forms, takesOutside, takesFileOutside)
	outside, lost := effects[0], effects[1]
	skipped := 0
	for i, form := range forms {
		if lost[i] && decisions[i] == pass {
			skipped++
			if form.sure || strings.Contains(form.build, ":?") {
				t.Errorf("%s: a file outside the own places is gone, and it passes", commands[i])
			}
		}
		if form.sure && form.target.own && !outside[i] && decisions[i] != pass {
			t.Errorf("%s: it removes only own files, decision %q", commands[i], decisions[i])
		}
	}
	got := removalCount{len(forms), countOf(lost, true), len(forms) - countOf(decisions, pass)}
	if want := (removalCount{runs: 2166, lost: 723, refused: 1451}); got != want || skipped != 154 {
		t.Errorf("compared %+v, %d with an assignment that bash skips, want %+v and 154", got, skipped, want)
	}
}

// TestGuardOptionLetterIsNoVariable checks each variable name of one letter next to
// each option of one letter.
func TestGuardOptionLetterIsNoVariable(t *testing.T) {
	t.Parallel()
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	f := newGuardFixture(t)
	compared := testutil.CountCases(t, 5408)
	commands := make([]string, 0, 5408)
	for _, name := range letters {
		for _, option := range letters {
			start := string(name) + "=$(mktemp -d); ls -" + string(option) + " 0; "
			commands = append(commands, start+`rmdir "$`+string(name)+`"`, start+`rm -r -- "${`+string(name)+`:?}"`)
		}
	}
	decisions := commandDecisions(t, newGuardHook(t, f, memberDev), f.worktree, strings.TrimSpace, commands)
	for i, got := range decisions {
		compared()
		if got != pass {
			t.Errorf("%s: decision %q", commands[i], got)
		}
	}
}

// takesFileOutside is takesOutside for rm with no -r, which removes no folder. A path
// outside top counts, because this machine decides what is there.
func takesFileOutside(top, cwd, arg string) bool {
	if !takesOutside(top, cwd, arg) {
		return false
	}
	if !filepath.IsAbs(arg) {
		arg = cwd + "/" + arg
	}
	if !strings.HasPrefix(arg, top+"/") {
		return true
	}
	info, err := os.Lstat(arg) //nolint:gosec // G703: a path of the test
	if err != nil {
		return false
	}
	return !info.IsDir()
}

// recursiveDecisions returns the command of each of forms, and the decision of the
// guard of the developer for it.
//
//nolint:nonamedreturns // Both results have the same type.
func recursiveDecisions(t *testing.T, forms []recursiveForm) (commands, decisions []string) {
	t.Helper()
	top := makeSharedLayout(t)
	commands = make([]string, len(forms))
	for i, form := range forms {
		commands[i] = form.fill("rm", top)
	}
	decisions = commandDecisions(t, layoutGuard(t, top, memberDev), filepath.Join(top, "work", treeOwn),
		strings.TrimSpace, commands, "HOME="+top+"/home")
	return commands, decisions
}

// recursiveEffects runs each of forms in bash, with a program that writes down its
// arguments in place of rm, so nothing is removed. For each of takes, it reports
// whether takes is true for an argument of rm, with the folder of the shell.
func recursiveEffects(
	t *testing.T, forms []recursiveForm, takes ...func(top, cwd, arg string) bool,
) [][]bool {
	t.Helper()
	dir := t.TempDir()
	top := makeSharedLayout(t)
	recorder, err := filepath.Abs("testdata/recursive-rm.sh")
	if err != nil {
		t.Fatal(err)
	}
	for i, form := range forms {
		folder := filepath.Join(dir, formFolder(i))
		mkdirs(t, folder)
		writeFile(t, folder+"/args", "")
		writeFile(t, folder+"/form", "export FORM='"+folder+"'; cd '"+top+"/work/"+treeOwn+"' || exit\n"+
			form.fill(recorder, top)+"\n")
	}
	runShells(t, layoutDriver, dir, dir, "HOME="+top+"/home")
	found := make([][]bool, len(takes))
	for each := range takes {
		found[each] = make([]bool, len(forms))
	}
	for i, form := range forms {
		args, err := os.ReadFile(filepath.Join(dir, formFolder(i), "args")) //nolint:gosec // G304: a file of the test
		if err != nil {
			t.Fatal(err)
		}
		words := strings.Split(string(args), "\x00")
		// A guarded variable that is empty stops the command.
		if len(words) == 1 && !strings.Contains(form.build, ":?") {
			t.Errorf("%s: it does not run rm", form.build)
		}
		for at := 0; at+1 < len(words); at += 2 {
			for each, take := range takes {
				found[each][i] = found[each][i] || take(top, words[at], words[at+1])
			}
		}
	}
	return found
}

// TestGuardRecursiveNotCovered runs each form that the docs list as not covered for
// a recursive rm, with a program that writes down its arguments in place of rm. The
// form passes, and the guard refuses an rm with these arguments as text.
func TestGuardRecursiveNotCovered(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	recorder, err := filepath.Abs("testdata/recursive-rm.sh")
	if err != nil {
		t.Fatal(err)
	}
	compared := testutil.CountCases(t, 3)
	for _, form := range notCovered(t, ruleDestructive) {
		top := filepath.Join(t.TempDir(), "top")
		makeRecursiveLayout(t, top)
		cwd := top + "/work/" + treeOwn
		g := layoutGuard(t, top, memberDev)
		form = strings.ReplaceAll(form, "/tmp/x/", top+"/tmp/")
		// The guard sees the files as they are before the call.
		before := commandDecisions(t, g, cwd, strings.TrimSpace, []string{form})
		runBash(t, cwd, append(gitTopEnv(top), "FORM="+top), strings.Replace(form, "rm ", recorder+" ", 1))
		data, err := os.ReadFile(top + "/args") //nolint:gosec // G304: a file of the test
		if err != nil {
			t.Fatal(err)
		}
		args := []string{"rm"}
		for i, word := range strings.Split(string(data), "\x00") {
			if i%2 == 1 { // The other words are the folder of the shell.
				args = append(args, word)
			}
		}
		compared()
		text := strings.Join(args, " ")
		after := commandDecisions(t, g, cwd, strings.TrimSpace, []string{text})
		if before[0] != pass || after[0] == pass {
			t.Errorf("%s: decision %q. bash runs %s: decision %q", form, before[0], text, after[0])
		}
	}
}

// removedEntry returns the entry that a recursive rm of arg takes in the folder cwd,
// and whether the folder of the entry is there. rm follows the links of the folder of
// a path, and also the last one when a slash ends the path. It refuses a path that ends in
// . or .., so this one has no entry.
func removedEntry(cwd, arg string) (string, bool) {
	if strings.HasPrefix(arg, "-") {
		return "", false
	}
	if !strings.HasPrefix(arg, "/") {
		arg = cwd + "/" + arg
	}
	slash := strings.HasSuffix(arg, "/")
	arg = strings.TrimRight(arg, "/")
	at := strings.LastIndex(arg, "/") + 1
	if name := arg[at:]; name == "." || name == ".." {
		return "", false
	}
	target, err := filepath.EvalSymlinks("/" + arg)
	if slash && err == nil {
		return target, true
	}
	folder, err := filepath.EvalSymlinks("/" + arg[:at])
	if err != nil {
		folder = filepath.Clean("/" + arg[:at])
	}
	return filepath.Join(folder, arg[at:]), err == nil
}

// takesOutside reports whether a recursive rm in the folder cwd takes away an
// entry outside the own places when arg is one of its arguments.
func takesOutside(top, cwd, arg string) bool {
	path, _ := removedEntry(cwd, arg)
	if path == "" {
		return false
	}
	for _, held := range []string{"home", "proj", "work"} {
		if strings.HasPrefix(top+"/"+held+"/", strings.TrimSuffix(path, "/")+"/") {
			return true
		}
	}
	if strings.HasPrefix(path, top+"/work/") || strings.HasPrefix(path, top+"/proj/") {
		return !inOwnPlace(top, path)
	}
	// path is resolved when its folder is there, and /tmp can be a link: both names
	// stand for the temporary folder.
	tmp, err := filepath.EvalSymlinks("/tmp")
	return err != nil || !strings.HasPrefix(path, "/tmp/") && !strings.HasPrefix(path, tmp+"/")
}

// temporaryRule returns the rule that refuses rm -r of folder, which is /tmp or a
// link to it. With no slash at its end, rm takes only a link, so the guard judges
// the link and not /tmp. macOS has a /tmp that is a link.
func temporaryRule(t *testing.T, folder string) string {
	t.Helper()
	info, err := os.Lstat(folder)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return ruleRemoval
	}
	return ruleDestructive
}

// recursiveCases are the forms that the decision of the owner names, each one
// next to a control, and the limits of the member classes.
func recursiveCases(t *testing.T) []ownPlaceCase {
	t.Helper()
	return []ownPlaceCase{
		{memberDev, `rm -r $D/`, ruleDestructive},
		{memberDev, `D=; rm -r $D/`, ruleDestructive},
		{memberDev, `D={tmp}/x; rm -r $D/`, ruleDestructive},
		{memberDev, `D={tmp}/x; rm -r "$D"/`, pass},
		{memberDev, `rm -r "$X"/*`, ruleDestructive},
		{memberDev, `X={tmp}/x; rm -r "$X"/*`, pass},
		{memberDev, `rm -rf ${A}${B}`, ruleDestructive},
		{memberDev, `A={tmp}; rm -rf "${A}${B}"`, ruleDestructive},
		{memberDev, `A={tmp}/x; B=/y; rm -rf "${A}${B}"`, ruleDestructive},
		{memberDev, `A={tmp}/x; B=/y; D=$A$B; rm -rf "$D"`, pass},
		{memberDev, `rm -rf "$(cat f)"/x`, ruleDestructive},
		{memberDev, `D=$(mktemp -d); rm -rf "$D"`, ruleDestructive},
		{memberDev, `D=$(mktemp -d); rm -r -- "$D"/*`, ruleDestructive},
		{memberDev, `D=$(mktemp -d); rm -r -- "${D:?}"`, pass},
		{memberDev, `D=$(mktemp -d); rm -r -- "${D:?}"/*`, pass},
		// An assignment that bash does not surely run, or that sets nothing after it.
		{memberDev, `if D={tmp}/d; then rm -r "$D/x"; fi`, pass},
		{memberDev, `while D={tmp}/d; do rm -r "$D/x"; break; done`, pass},
		{memberDev, `if false; then D={tmp}/d; elif rm -r "$D/x"; then :; fi`, ruleDestructive},
		{memberDev, `D={tmp}/d true; rm -r "$D/x"`, ruleDestructive},
		{memberDev, `D={tmp}/d >/none/f; rm -r "$D/x"`, ruleDestructive},
		{memberDev, `false && E={tmp}; D=$E/d; rm -r "$D/x"`, ruleDestructive},
		{memberDev, `D=; rm -r "{tmp}/d/$D"`, ruleDestructive},
		{memberDev, `D='{tmp}/d/$y'; rm -r "$D/x"`, pass},
		{memberDev, `HOME={tmp}/d; rm -r "$HOME/x"`, ruleDestructive},
		{memberDev, `rm -r /no-such*`, ruleDestructive},
		{memberDev, `zip -rm {tmp}/x.zip d`, pass},
		{memberDev, `find {tmp}/d -exec rm -r {tmp}/d/x \;`, ruleDestructive},
		// Each variable part needs a value that the guard knows.
		{memberDev, `D=$(mktemp -d); E=x; rm -r -- "${D:?}/${E:?}"`, ruleDestructive},
		{memberDev, `D=$(mktemp -d); E=x; F="${D:?}/$E"; rm -r -- "$F"`, pass},
		{memberDev, `D=$(mktemp -d); rm -r -- "${D:?}/$E"`, ruleDestructive},
		{memberDev, `D=$(mktemp -d); E=$(date); rm -r -- "${D:?}/$E"`, ruleDestructive},
		{memberDev, `D=$(mktemp -d); E=x; rm -r -- "$D/${E:?}"`, ruleDestructive},
		{memberDev, `D={tmp}/d; rm -r -- "$D/${E:?}"`, ruleDestructive},
		{memberDev, `D={home}; rm -r "${D:?}"`, ruleDestructive},
		{memberDev, `D=~/x; rm -r "$D"`, ruleDestructive},
		{memberDev, `rm -rf {tmp}/d/link/`, ruleRemoval},
		{memberDev, `rm -rf {tmp}/d/link`, pass},
		{memberDev, `rm -rf x`, ruleDestructive},
		{memberDev, `rm -rf ~/x`, ruleDestructive},
		{memberDev, `ls | xargs rm -rf`, ruleDestructive},
		{memberDev, `rm -rf /`, ruleDestructive},
		{memberDev, `rm -rf /tmp`, temporaryRule(t, "/tmp")},
		{memberDev, `rm -rf /tmp/`, ruleDestructive},
		{memberDev, `D="/tmp x"; rm -r "$D"`, ruleRemoval},
		{memberDev, `rm -f "/$U/tmp"`, ruleRemoval},
		{memberDev, `rm -rf {home}`, ruleDestructive},
		{memberDev, `rm -rf {own}`, ruleDestructive},
		{memberDev, `rm -rf {tmp}/clone`, ruleDestructive},
		{memberDev, `rm -rf {tmp}/clone/.git`, ruleDestructive},
		{memberDev, `rm -rf {tmp}/clone/x`, pass},
		{memberDev, `rm -rf {tmp}/clon*`, ruleDestructive},
		{memberDev, `rm -rf {tmpdir}/*`, ruleDestructive},
		{memberDev, `rm -rf {tmpdir}/t*`, ruleDestructive},
		{memberDev, `rm -rf {tmpdir}/*/x`, ruleDestructive},
		{memberDev, `rm -rf {own}/*`, ruleDestructive},
		{memberDev, `rm -rf {tmp}/x/.*`, ruleDestructive},
		{memberDev, `rm -rf {own}/d/*`, pass},
		{memberDev, `rm -rf /tmp/a-folder`, pass},
		{memberDev, `rm -rf /usr/x`, ruleRemoval},
		{memberDev, `rm -rf {task}/briefs`, ruleRemoval},
		{memberDev, `rm -rf {own}/.claude`, ruleProtected},
		// The lead, and a member with no class.
		{memberLead, `rm -rf {task}/briefs`, pass},
		{memberLead, `rm -rf {task}`, ruleDestructive},
		{memberLead, `rm -rf {own}/d`, ruleRemoval},
		{memberLead, `rm -rf {work}/2026-12-06-empty`, pass},
		{memberLead, `rm -rf {work}/archive`, ruleRemoval},
		{memberSolo, `rm -rf {proj}/d`, pass},
		{memberSolo, `rm -rf {proj}`, ruleDestructive},
		// A text that only names a removal is none.
		{memberDev, `grep -n 'rm -rf "$D"/x' "$T"/*.out`, pass},
		{memberDev, `git commit -m 'Refuse rm -rf "$D"/x' -- "$F"`, pass},
		{memberDev, `echo 'rm -rf "$D"/x' "$T/x"`, pass},
	}
}

// recursiveWordCases are the forms that bash reads in another way than they look: it
// splits a value at a blank, and expands braces and globs.
func recursiveWordCases() []ownPlaceCase {
	return []ownPlaceCase{
		// Each of two values has a blank, and one is guarded.
		{memberDev, `E=' {tmp}/x'; B='{tmp}/x {proj}/d'; rm -rf -- $E${B:?}`, ruleDestructive},
		{memberDev, `E={tmp}/x; B=/a; rm -rf -- "$E${B:?}"`, ruleDestructive},
		// A variable outside double quotes, in each place of a word.
		{memberDev, `E={tmp}/x; B=/a; rm -rf -- $E${B:?}`, ruleDestructive},
		{memberDev, `D={tmp}/x; rm -r ${D}`, ruleDestructive},
		{memberDev, `D={tmp}/x; rm -r -- ${D:?}/a`, ruleDestructive},
		{memberDev, `D={tmp}/x; rm -r -- "${D:?}"/a`, pass},
		{memberDev, `D=x; rm -r {tmp}/$D/a`, ruleDestructive},
		{memberDev, `D=x; rm -r {tmp}/"$D"/a`, ruleDestructive},
		{memberDev, `D=x; rm -r {tmp}/{a,$D/b}`, ruleDestructive},
		{memberDev, `D=x; rm -r {tmp}/{a,"$D"/b}`, ruleDestructive},
		{memberDev, `D={tmp}/x; rm -r "$D/a" $D/b`, ruleDestructive},
		{memberDev, `D="{tmp}/x {tmp}/y"; rm -r $D`, ruleDestructive},
		{memberDev, `D="{tmp}/x {tmp}/y"; rm -r "$D"`, pass},
		{memberDev, `O=f; rm -r$O {tmp}/x`, ruleDestructive},
		{memberDev, `D=x; rm -r {tmp}/{$,x}D`, ruleDestructive},
		{memberDev, `D={tmp}/x; sudo -u a rm -r $D`, ruleDestructive},
		{memberDev, `D={tmp}/x; env A=1 rm -r $D/a`, ruleDestructive},
		{memberDev, `D={tmp}/x; env A=1 rm -r "$D/a"`, pass},
		{memberDev, `D={tmp}/x; find {tmp}/x -exec rm -r $D/a \;`, ruleDestructive},
		// Only the words of the rm count.
		{memberDev, `A={tmp}/x; D=$A/d; rm -r "$D"`, pass},
		{memberDev, `A={tmp}/x; echo $A; rm -r "$A"`, pass},
		{memberDev, `F={tmp}/log; rm -r {tmp}/x 2>$F`, pass},
		// bash expands braces before variables: $D{a,b} is $Da and $Db.
		{memberDev, `D={tmp}/x/; rm -rf $D{a,b}/*`, ruleDestructive},
		{memberDev, `D={tmp}/x; rm -rf $D{,_old}/*`, ruleDestructive},
		{memberDev, `D={tmp}/x/; rm -rf {$D,{tmp}/y/}a/*`, ruleDestructive},
		{memberDev, `D={tmp}/x/; rm -rf {{tmp}/y/,$D}a/*`, ruleDestructive},
		{memberDev, `D={tmp}/x/; rm -rf ${D}{a,b}/*`, ruleDestructive},
		{memberDev, `D={tmp}/x/; rm -rf "$D"{a,b}/*`, ruleDestructive},
		{memberDev, `D={tmp}/x; rm -rf "$D"/{a,b}/*`, ruleDestructive},
		{memberDev, `D={tmp}/x; rm -rf "$D"/a/* "$D"/b/*`, pass},
		{memberDev, `rm -rf {tmp}/{x},../proj}`, ruleDestructive},
		{memberDev, `rm -rf {tmp}/{x},clone}`, ruleDestructive},
		{memberDev, `D={tmp}/x/{1..2}; rm -r "$D"`, ruleDestructive},
		// An option of the shell or GLOBIGNORE changes which files a glob names.
		{memberDev, `shopt -s dotglob; rm -rf {tmp}/clone/*`, ruleDestructive},
		{memberDev, `GLOBIGNORE=x; rm -rf {tmp}/clone/*`, ruleDestructive},
		{memberDev, `shopt -s nocaseglob; rm -rf {tmp}/clone/.GI*`, ruleDestructive},
		{memberDev, `shopt -s globstar; rm -rf {tmp}/**/sub`, ruleDestructive},
		{memberDev, `o=dotglob; shopt -s $o; rm -rf {tmp}/clone/*`, ruleDestructive},
		{memberDev, `shopt -s nullglob; rm -rf {own}/d/*`, pass},
		{memberDev, `shopt -s dotglob; rm -rf {own}/d/sub`, pass},
	}
}

// gitFolderCases take away something in a .git, in a bare repository, and in a .git with
// no HEAD, which can still hold commits.
func gitFolderCases() []ownPlaceCase {
	return []ownPlaceCase{
		{memberDev, `rm -rf {tmp}/clone/.git/HEAD`, ruleDestructive},
		{memberDev, `rm -rf {tmp}/clone/.git/*`, ruleDestructive},
		{memberDev, `rm -rf {tmp}/clone/x/../.git/HEAD`, ruleDestructive},
		{memberDev, `rm -rf {tmp}/bare/refs/heads`, ruleDestructive},
		{memberDev, `rm -rf {tmp}/bare/*`, ruleDestructive},
		{memberDev, `rm -rf {tmp}/broken/.git/objects`, ruleDestructive},
		{memberDev, `rm -rf {tmp}/broken/objects`, pass},
		// With a slash at its end, a link stands for its folder.
		{memberDev, `rm -rf {tmp}/links/objects/`, ruleDestructive},
		{memberDev, `D={tmp}/links/objects; rm -rf "$D/"`, ruleDestructive},
		{memberDev, `rm -rf {tmp}/links/copy/`, ruleDestructive},
		{memberDev, `rm -rf {tmp}/links/objects`, pass},
		{memberDev, `rm -rf {tmp}/links/mine/`, pass},
		{memberDev, `D={tmp}/d/link; rm -rf "$D/"`, ruleRemoval},
		// A link in a folder of others is not the member's, also when it leads to an own place.
		{memberDev, `rm -rf {proj}/links/mine/`, ruleRemoval},
		{memberDev, `find {proj}/links/mine -delete`, ruleRemoval},
	}
}

// TestGuardRecursiveRemoval checks the decision for each of recursiveCases, of
// recursiveWordCases and of gitFolderCases. No command runs.
func TestGuardRecursiveRemoval(t *testing.T) {
	t.Parallel()
	top := makeSharedLayout(t)
	mkdirs(t, top+"/work/2026-12-06-empty/worktrees", top+"/work/archive", top+"/tmp/bare/refs/heads",
		top+"/tmp/broken/.git/objects", top+"/tmp/broken/objects", top+"/tmp/clone/.git/objects")
	writeFile(t, top+"/tmp/bare/HEAD", "x\n")
	makeLinks(t, top+"/tmp/links", map[string]string{
		"objects": top + "/tmp/clone/.git/objects", "copy": top + "/tmp/clone", "mine": top + "/tmp/d",
	})
	// The link tmp is as a linked /tmp, also on a system whose /tmp is a folder.
	makeLinks(t, top+"/proj/links", map[string]string{"mine": top + "/tmp/d", "tmp": "/tmp"})
	expand := strings.NewReplacer("{home}", "/nowhere/home", "{work}", top+"/work", "{tmp}", top+"/tmp",
		"{tmpdir}", filepath.Dir(top), "{proj}", top+"/proj", "{own}", top+"/work/"+treeOwn,
		"{task}", top+"/work/"+taskOwn).Replace
	cases := slices.Concat(recursiveCases(t), recursiveWordCases(), gitFolderCases(), []ownPlaceCase{
		{memberDev, `rm -rf {proj}/links/tmp`, temporaryRule(t, top+"/proj/links/tmp")},
		{memberDev, `rm -rf {proj}/links/tmp/`, ruleDestructive},
	})
	compared := testutil.CountCases(t, 128)
	for member, cwd := range map[string]string{
		memberDev: "/work/" + treeOwn, memberLead: "/proj", memberSolo: "/proj",
	} {
		checkMemberCases(t, layoutGuard(t, top, member), member, cases, top+cwd, expand, compared)
	}
}

// TestGuardShellVariables sets each variable that bash has by itself, runs some
// commands, and looks if it kept the value. The guard takes no such variable as
// surely set.
func TestGuardShellVariables(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	const script = `compgen -v; bash --version >/dev/null; : ${BASH_REMATCH-} ${COPROC-}
		printf '%s\n' REPLY OLDPWD MAPFILE COPROC BASH_REMATCH OPTARG`
	out, err := exec.CommandContext(t.Context(), "bash", "--norc", "--noprofile", "-c", script).Output()
	if err != nil {
		t.Fatal(err)
	}
	names := strings.Fields(string(out))
	slices.Sort(names)
	names = slices.Compact(names)
	top := filepath.Join(t.TempDir(), "top")
	makeRecursiveLayout(t, top)
	// The controls are names that bash does not know.
	commands := []string{
		"D=" + top + `/tmp/d; rm -r "$D/x"`, "OPTS=" + top + `/tmp/d; rm -r "$OPTS/x"`,
		"ID=" + top + `/tmp/d; rm -r "$ID/x"`,
	}
	controls := len(commands)
	for _, name := range names {
		run := name + `=/tmp/x; cd /; read -r </dev/null; mapfile </dev/null; getopts a: o -a b; [[ a =~ a ]]
			true | true; echo "$` + name + `"`
		//nolint:gosec // G204: the variables of bash
		got, err := exec.CommandContext(t.Context(), "bash", "--norc", "--noprofile", "-c", run).Output()
		lost := noAnswer(err)
		if lost != nil {
			t.Fatal(name, ": ", lost)
		}
		if err == nil && strings.TrimSpace(string(got)) == "/tmp/x" {
			continue
		}
		commands = append(commands, name+"="+top+`/tmp/d; rm -r "$`+name+`/x"`)
	}
	for i, got := range commandDecisions(t, layoutGuard(t, top, memberDev), top, strings.TrimSpace, commands) {
		if want := ruleDestructive; i >= controls && got != want || i < controls && got != pass {
			t.Errorf("%s: decision %q", commands[i], got)
		}
	}
	if len(commands)-controls < 20 {
		t.Errorf("%d variables change, want at least 20", len(commands)-controls)
	}
}
