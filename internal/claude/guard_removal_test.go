// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	ruleRemoval = "removal"

	// The tasks of the removal tests: the first has a brief for the developer,
	// the second one for another member, and the third only a round file.
	taskOwn   = "2026-12-01-own"
	taskOther = "2026-12-02-other"
	taskRound = "2026-12-03-round"
	briefDev  = "brief-developer.md"
	// treeOwn and treeOther are worktrees of these tasks, below the work root.
	treeOwn   = taskOwn + "/worktrees/repo"
	treeOther = taskOther + "/worktrees/repo"
)

// removalPlace is a folder of the removal tests, below the top folder of a
// layout. own is true when the developer can remove what is in it.
type removalPlace struct {
	path string
	own  bool
}

// removalPlaces are the places of the table "Removals" of the docs.
func removalPlaces() []removalPlace {
	return []removalPlace{
		{"work/" + treeOwn + "/d", true},
		{"work/" + taskRound + "/worktrees/repo/d", true},
		{"work/" + taskOwn + "/outputs/data-developer", true},
		{"work/" + taskOther + "/outputs/probes-developer", true},
		{"tmp/d", true},
		{"work/" + treeOther + "/d", false},
		{"work/" + taskOwn + "/outputs/data-developer-2", false},
		{"work/" + taskOwn + "/outputs/x", false},
		{"work/" + taskOwn + "/briefs", false},
		{"work/archive/2026-11-01-old", false},
		{"work/2026-12-05-run-x", false},
		{"proj/d", false},
	}
}

// removalForms are the forms that TestGuardRemovalFormsAgreeWithBash runs in
// each place {p}, with a temporary folder {tmp}, and a link {link} to the place.
func removalForms() []string {
	return []string{
		"rm -f {p}/f", "rm {p}/f {p}/g", "rm -f {p}/*", "rm -f {p}/f*", "rm -f -- {p}/f", "command rm -f {p}/f",
		"/bin/rm -f {p}/f", "env rm -f {p}/f", "nice -n 1 rm -f {p}/f", "rm -f {p}/sub/../f", "rm -d {p}/bare",
		"unlink {p}/f", "rmdir {p}/bare", "rmdir -p {p}/bare", "shred -u {p}/f", "shred --remove=unlink {p}/f",
		"mv {p}/f {tmp}/gone", "mv {p}/sub {tmp}/gone", "mv -t {tmp} {p}/f", "mv {p}/f {p}/f2", "mv {tmp}/x {p}/new",
		"cp {p}/f {tmp}/c", "echo {p}/f", "ls {p}", "truncate -s 0 {p}/f",
		// find.
		"find {p}/sub -delete", "find {p}/sub -mindepth 1 -depth -delete", `find {p}/sub -type f -exec rm {} \;`,
		"find {p}/sub -type f -exec rm -f {} +", `find {p}/sub -type f -exec mv {} {tmp} \;`,
		"find {p}/sub -type f -exec mv -t {tmp} {} +", `find {p}/sub -type f -execdir rm {} \;`,
		`find {p}/sub -name a -execdir rm b \;`, `find {p}/sub -type f -exec unlink {} \;`,
		`(cd {p}/sub && find -type f -exec mv {} {tmp} \;)`, `find {tmp} -maxdepth 0 -exec rm -f {p}/f \;`,
		"find {p}/sub -type f",
		// The other programs of the table.
		"rsync -a --delete {tmp}/e/ {p}/sub/", "rsync -a --delete-after {tmp}/e/ {p}/sub/",
		"rsync -a --del {tmp}/e/ {p}/sub/", "rsync -a --remove-source-files {p}/sub/ {tmp}/r/",
		"rsync -a --force {tmp}/file/ {p}/", "rsync -a {p}/sub/ {tmp}/r/",
		"tar -cf {tmp}/a.tar --remove-files {p}/f", "tar --remove-files -cf {tmp}/a.tar -C {p} f",
		"tar -cf {tmp}/a.tar --rem -C {p} f", "tar -cf {tmp}/a.tar -C {p} --remove-files f -C {tmp} x",
		"echo {p}/f >{tmp}/l; tar -cf {tmp}/a.tar --remove-files -T {tmp}/l",
		"echo {p}/f >{tmp}/l; tar cfT {tmp}/a.tar {tmp}/l --remove-files", "tar -cf {tmp}/a.tar {p}/f",
		"tar -cf {tmp}/s.tar -C {tmp}/pack sub; tar -xf {tmp}/s.tar --recursive-unlink -C {p}",
		"tar -cf {tmp}/a.tar --remove-files -C {p} sub", "tar -cf {tmp}/a.tar --remove-files --add-file={p}/f",
		"TAR_OPTIONS=--remove-files tar -cf {tmp}/a.tar {p}/f", "tar cfC {tmp}/a.tar {p} f --remove-files",
		"export TAR_OPTIONS=--remove-files; tar -cf {tmp}/a.tar {p}/f",
		"zip -qm {tmp}/a.zip {p}/f", "zip -qrm {tmp}/a.zip {p}/sub", "zip -q --move {tmp}/a.zip {p}/f",
		"echo {p}/f | zip -qm {tmp}/a.zip -@", "zip -q {tmp}/a.zip {p}/f",
		// The folder of the shell.
		"(cd {p} && rm -f f)", "(cd {p} && mv f {tmp}/gone)", "(cd {p}; rm -f ./sub/../f)",
		"(cd {tmp}; cd {p}; rm -f f)", "env -C {p} rm -f f",
		// Variables, also with a blank and no quotes, and names that a program gives.
		`P={p}; rm -f "$P/f"`, "P={p}; rm -f $P/*", `for n in f g; do rm -f "{p}/$n"; done`,
		`F="{tmp}/x {p}/f"; rm -f $F`, `F="{p}/f {tmp}/x"; rm -f $F`, `F="{p}/f {p}/g"; mv $F {tmp}`,
		`F="{p}/f"; rm -f ${F}{,x}`, "echo {p}/f | xargs rm -f", "xargs rm -f <<<{p}/f",
		// A link that was there before the call.
		"rm -f {link}/f", "rm -f {link}", "find {link} -name f -delete", "mv {link}/sub {tmp}/gone",
		`T=$(mktemp -d {tmp}/q-XXXX); rm -f "$T/x"; rmdir "$T"`,
	}
}

// refusedForNothing reports whether the guard refuses form also when it takes
// away nothing outside the own places: it cannot know the paths, the form names
// each folder above the place, or it does not follow a link that it names.
func refusedForNothing(form string) bool {
	return strings.Contains(form, "xargs") || strings.Contains(form, "rmdir -p") ||
		strings.Contains(form, "-T ") || strings.Contains(form, "cfT") || strings.Contains(form, "-@") ||
		strings.HasPrefix(form, "find {link}") || strings.Contains(form, "TAR_OPTIONS") ||
		strings.Contains(form, "cfC") || strings.Contains(form, "--add-file") || severalFolders(form)
}

// severalFolders reports whether form gives tar more than one folder.
func severalFolders(form string) bool {
	return strings.Count(form, " -C")+strings.Count(form, " --dir") > 1
}

// tarForms cross the count, the order and the spelling of the folder options of
// tar with the folder where it starts. Names stand before and after each option.
func tarForms() []string {
	forms := make([]string, 0, 144)
	for _, start := range []string{"", "cd {p}; ", "cd {tmp}; "} {
		for _, folders := range []string{"", "{p}", "{tmp}", "{p} {tmp}", "{tmp} {p}", "{tmp} {p} {tmp}"} {
			for _, option := range []string{"-C ", "-C", "--directory=", "--direct "} {
				for _, names := range []string{"f x", ""} {
					words := []string{"tar -cf {tmp}/a.tar --remove-files", names}
					for folder := range strings.FieldsSeq(folders) {
						words = append(words, option+folder, "f x")
					}
					forms = append(forms, "("+start+strings.Join(words, " ")+")")
				}
			}
		}
	}
	return forms
}

// TestGuardTarFoldersAgreeWithBash runs each of tarForms next to an own place and
// next to the worktree of another task. Only a call with more than one folder can
// be refused for nothing.
func TestGuardTarFoldersAgreeWithBash(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	needGNU(t)
	compared := testutil.CountCases(t, 2)
	for _, place := range []removalPlace{{treeOwn + "/d", true}, {treeOther, false}} {
		t.Run(strings.ReplaceAll(place.path, "/", " "), func(t *testing.T) {
			t.Parallel()
			defer compared()
			runs := make([]removalRun, 0, len(tarForms()))
			for _, form := range tarForms() {
				runs = append(runs, removalRun{form, removalPlace{"work/" + place.path, place.own}})
			}
			want := removalCount{runs: 144, lost: 0, refused: 72}
			if !place.own {
				want = removalCount{runs: 144, lost: 104, refused: 104}
			}
			checkRemovals(t, want, runs, severalFolders)
		})
	}
}

// removalRun is one form in one place of a layout.
type removalRun struct {
	form  string
	place removalPlace
}

// text returns the form for the layout at top.
func (r removalRun) text(top string) string {
	return strings.NewReplacer(
		"{p}", filepath.Join(top, r.place.path), "{tmp}", top+"/tmp", "{link}", top+"/tmp/link",
		"{other}", top+"/work/"+treeOther, "{own}", top+"/work/"+treeOwn, "/tmp/x/", top+"/tmp/e/",
		"{task}", top+"/work/"+taskOwn,
	).Replace(r.form)
}

// makePlace makes the folder path of a layout, with files and folders.
func makePlace(t *testing.T, path string) {
	t.Helper()
	mkdirs(t, filepath.Join(path, "sub"), filepath.Join(path, "bare"))
	for _, name := range []string{"f", "g", "sub/a", "sub/b"} {
		writeFile(t, filepath.Join(path, name), "x\n")
	}
}

// makeLayout makes a project and a work root with tasks and briefs below top,
// the folders of places, and a temporary folder, which has a link to the first
// place.
func makeLayout(t *testing.T, top string, places ...removalPlace) {
	t.Helper()
	tmp := filepath.Join(top, "tmp")
	mkdirs(t, filepath.Join(tmp, "e"), filepath.Join(tmp, "file"), filepath.Join(tmp, "pack", "sub"),
		filepath.Join(top, "proj", "cwd"))
	for _, path := range []string{filepath.Join(tmp, "x"), filepath.Join(tmp, "file", "sub")} {
		writeFile(t, path, "x\n")
	}
	for path, brief := range map[string]string{
		treeOwn: briefDev, treeOther: "brief-developer-2.md",
		taskRound + "/worktrees/repo": "brief-developer-fix-1.md",
	} {
		task, _, _ := strings.Cut(path, "/")
		mkdirs(t, filepath.Join(top, "work", path, ".git"), filepath.Join(top, "work", task, "briefs"))
		writeFile(t, filepath.Join(top, "work", task, "briefs", brief), "x\n")
		writeFile(t, filepath.Join(top, "work", path, ".git", "HEAD"), "x\n")
	}
	for _, place := range places {
		makePlace(t, filepath.Join(top, place.path))
	}
	if len(places) > 0 {
		err := os.Symlink(filepath.Join(top, places[0].path), filepath.Join(tmp, "link"))
		if err != nil {
			t.Fatal(err)
		}
	}
}

// layoutGuard returns the guard of the member name for the layout at top.
func layoutGuard(t *testing.T, top, name string) guardHook {
	t.Helper()
	return newGuardHook(t, &guardFixture{
		root: filepath.Join(top, "proj"), work: filepath.Join(top, "work"), session: t.TempDir(),
		state: filepath.Join(t.TempDir(), "state"),
	}, name)
}

// tree returns the entries below top, each with its content.
func tree(t *testing.T, top string) map[string]string {
	t.Helper()
	found := map[string]string{}
	err := filepath.WalkDir(top, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		content := ""
		if d.Type().IsRegular() {
			data, err := os.ReadFile(path) //nolint:gosec // G304, G122: a file of the test
			if err != nil {
				return fmt.Errorf("read %s: %w", path, err)
			}
			content = string(data)
		}
		found[path] = content
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// inOwnPlace reports whether path is in the own places of the layout at top.
// The folder of a worktree itself and its .git are not in them.
func inOwnPlace(top, path string) bool {
	if within, ok := strings.CutPrefix(path, filepath.Join(top, "work", treeOwn)+"/"); ok {
		return within != ".git" && !strings.HasPrefix(within, ".git/")
	}
	owned := []string{"tmp"}
	for _, place := range removalPlaces() {
		if place.own {
			owned = append(owned, place.path)
		}
	}
	return slices.ContainsFunc(owned, func(folder string) bool {
		return path == filepath.Join(top, folder) || strings.HasPrefix(path, filepath.Join(top, folder)+"/")
	})
}

// effect is what a run did outside the own places: an entry is gone, or a file
// has other content.
type effect struct{ lost, changed bool }

// layoutDriver runs each form of its shell in bash.
const layoutDriver = `for form in "$1"/*"$2"; do ( . "$form/form" ) >/dev/null 2>&1 </dev/null; done`

// effects runs each of runs in bash, each in a layout of its own, with cwd below
// it as the folder of the shell. It returns what each run did to the entries
// outside the own places of the developer.
func effects(t *testing.T, runs []removalRun, cwd string) []effect {
	t.Helper()
	dir := t.TempDir()
	before := make([]map[string]string, len(runs))
	top := func(i int) string { return filepath.Join(dir, formFolder(i), "top") }
	for i, run := range runs {
		makeLayout(t, top(i), run.place)
		before[i] = tree(t, top(i))
		writeFile(t, filepath.Join(filepath.Dir(top(i)), "form"),
			"cd '"+filepath.Join(top(i), cwd)+"' || exit\n"+run.text(top(i))+"\n")
	}
	runShells(t, layoutDriver, dir, dir, "HOME="+dir)
	found := make([]effect, len(runs))
	for i := range runs {
		after := tree(t, top(i))
		for path, content := range before[i] {
			if inOwnPlace(top(i), path) {
				continue
			}
			now, there := after[path]
			found[i].lost = found[i].lost || !there
			found[i].changed = found[i].changed || there && now != content
		}
	}
	return found
}

// placeDecisions returns the decision of the guard of the developer for each of
// runs, which have one place, with cwd below the layout as the folder of the
// shell.
func placeDecisions(t *testing.T, runs []removalRun, cwd string) []string {
	t.Helper()
	top := filepath.Join(t.TempDir(), "top")
	commands := make([]string, len(runs))
	for i, run := range runs {
		if i == 0 {
			makeLayout(t, top, run.place)
		}
		commands[i] = run.text(top)
	}
	return commandDecisions(t, layoutGuard(t, top, memberDev), filepath.Join(top, cwd), strings.TrimSpace, commands)
}

// needGNU skips a test that runs forms of the GNU programs.
func needGNU(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("the forms are those of the GNU programs")
	}
}

// removalCount is what a removal test compared: the runs, those that took away
// an entry outside the own places, and those that the guard refused.
type removalCount struct{ runs, lost, refused int }

// countOf returns how many of values are value.
func countOf[T comparable](values []T, value T) int {
	count := 0
	for _, each := range values {
		if each == value {
			count++
		}
	}
	return count
}

// checkRemovals compares the decision of the guard for each of runs with what
// the run takes away in bash. needless reports whether the guard can refuse a
// form that takes away nothing outside the own places.
func checkRemovals(t *testing.T, want removalCount, runs []removalRun, needless func(form string) bool) {
	t.Helper()
	decisions := placeDecisions(t, runs, "work/"+treeOwn)
	found := effects(t, runs, "work/"+treeOwn)
	var got removalCount
	for i, run := range runs {
		got.runs++
		lost := found[i].lost
		if lost {
			got.lost++
		}
		if decisions[i] != pass {
			got.refused++
		}
		if lost && decisions[i] == pass || !lost && decisions[i] != pass && !needless(run.form) {
			t.Errorf("%s in %s: something outside the own places is gone: %t, decision %q",
				run.form, run.place.path, lost, decisions[i])
		}
	}
	if got != want {
		t.Errorf("compared %+v, want %+v", got, want)
	}
}

// TestGuardRemovalFormsAgreeWithBash runs each form in each place, and compares
// what bash takes away with the decision of the guard: a form that takes away
// something outside the own places of the developer is refused, and each other
// one passes, but for the forms of refusedForNothing.
func TestGuardRemovalFormsAgreeWithBash(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	needGNU(t)
	compared := testutil.CountCases(t, 12)
	for _, place := range removalPlaces() {
		t.Run(strings.ReplaceAll(place.path, "/", " "), func(t *testing.T) {
			t.Parallel()
			defer compared()
			runs := make([]removalRun, 0, len(removalForms()))
			for _, form := range removalForms() {
				runs = append(runs, removalRun{form, place})
			}
			want := removalCount{runs: 80, lost: 0, refused: 11}
			if !place.own {
				want = removalCount{runs: 80, lost: 68, refused: 69}
			}
			checkRemovals(t, want, runs, refusedForNothing)
		})
	}
}

// recordedOptions returns the options of each program or command of the file
// name of testdata/help. They were read from the help that it prints. An option
// that takes a value ends in "=". gh.json has only such options, with no "=".
func recordedOptions(t *testing.T, name string) map[string][]string {
	t.Helper()
	data, err := os.ReadFile(testutil.Testdata(t, "help", name))
	if err != nil {
		t.Fatal(err)
	}
	var options map[string][]string
	err = json.Unmarshal(data, &options)
	if err != nil {
		t.Fatal(err)
	}
	return options
}

// remover is a program of programs.json with the operands that the test gives
// it, in a folder of makePlace.
type remover struct {
	call string
	// gone is the count of the runs that take away a name.
	gone int
	// keeps is true for a compressor: the content is in a new file.
	keeps bool
}

// removers are the programs that the test runs with each option of their help.
func removers() []remover {
	return []remover{
		{call: "rm f", gone: 52},
		{call: "rmdir bare", gone: 36},
		{call: "unlink f", gone: 1},
		{call: "shred f", gone: 6},
		{call: "mv f sub", gone: 81},
		{call: "tar -cf {tmp}/o.tar f sub", gone: 10},
		{call: "rsync -r {tmp}/e/ sub/", gone: 7},
		{call: "zip {tmp}/o.zip f", gone: 1},
		{call: "find sub", gone: 1},
		{call: "gzip f", gone: 67, keeps: true},
		{call: "bzip2 f", gone: 16, keeps: true},
		{call: "xz f", gone: 31, keeps: true},
		{call: "zstd -q f", gone: 1, keeps: true},
		{call: "truncate -s0 f"},
		{call: "touch f"},
		{call: "cp f sub"},
		{call: "ln f sub"},
		{call: "install f sub"},
		{call: "split f"},
		{call: "sort f"},
		{call: "uniq f"},
		{call: "csplit f 1"},
		{call: "tee f"},
		{call: "chmod 644 f"},
		{call: "cat f"},
		{call: "head f"},
		{call: "sed '' f"},
		{call: "patch f"},
		{call: "cpio -o"},
	}
}

// removerRuns returns a run of call with no option and with each of options. A
// long option also gets each short form of it from two letters on.
func removerRuns(call string, options []string, place removalPlace) []removalRun {
	forms := []string{""}
	for _, option := range options {
		name, value := strings.CutSuffix(option, "=")
		names := []string{name}
		if long, ok := strings.CutPrefix(name, "--"); ok {
			for end := 2; end < len(long); end++ {
				names = append(names, "--"+long[:end])
			}
		}
		for _, name := range names {
			switch {
			case value && strings.HasPrefix(name, "--"):
				name += "=v"
			case value:
				name += " v"
			default:
			}
			forms = append(forms, name)
		}
	}
	slices.Sort(forms)
	forms = slices.Compact(forms)
	runs := make([]removalRun, 0, len(forms))
	program, operands, _ := strings.Cut(call, " ")
	for _, form := range forms {
		words := form + " " + operands
		if program == "find" {
			words = operands + " " + form
		}
		runs = append(runs, removalRun{"(cd {p} && timeout 5 " + program + " " + words + ")", place})
	}
	return runs
}

// checkRemover runs r with each of options in the worktree of another task, and
// checks that the guard refuses each run that takes away a name. A compressor
// passes.
func checkRemover(t *testing.T, r remover, options []string) {
	t.Helper()
	runs := removerRuns(r.call, options, removalPlace{path: "work/" + treeOther + "/d", own: false})
	decisions := placeDecisions(t, runs, "work/"+treeOwn)
	gone := 0
	for i, found := range effects(t, runs, "work/"+treeOwn) {
		if !found.lost {
			continue
		}
		gone++
		if passes := decisions[i] == pass; passes != r.keeps {
			t.Errorf("%s: it takes a name away, decision %q", runs[i].form, decisions[i])
		}
	}
	if gone != r.gone {
		t.Errorf("%d of %d runs took a name away, want %d", gone, len(runs), r.gone)
	}
}

// TestGuardRemoversComeFromHelp runs each program with each option of its help,
// and each short form of a long option. The guard refuses each run that takes
// away a name. Only a compressor passes, and it leaves its content in a new file.
func TestGuardRemoversComeFromHelp(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	needGNU(t)
	options := recordedOptions(t, "programs.json")
	if len(options) != 29 || len(removers()) != 29 {
		t.Fatalf("%d programs with options, and %d with operands, want 29", len(options), len(removers()))
	}
	for _, r := range removers() {
		program, _, _ := strings.Cut(r.call, " ")
		t.Run(program, func(t *testing.T) {
			t.Parallel()
			if len(options[program]) == 0 {
				t.Fatalf("no options of %s are recorded", program)
			}
			_, err := exec.LookPath(program)
			if err != nil {
				t.Skipf("this system has no %s", program)
			}
			checkRemover(t, r, options[program])
		})
	}
}

// ownPlaceCase is a call of a member and the decision that the docs give for it.
type ownPlaceCase struct{ member, command, want string }

// ownPlaceCases are the limits of the own places, each with a near form.
func ownPlaceCases() []ownPlaceCase {
	return []ownPlaceCase{
		// The worktree of a task: a brief, only a round file, no brief, and the brief of a member with a longer name.
		{memberDev, "rm -f {work}/" + treeOwn + "/x.go", pass},
		{memberDev, "rm -f {work}/" + taskRound + "/worktrees/repo/x.go", pass},
		{memberDev, "rm -f {work}/" + treeOther + "/x.go", ruleRemoval},
		{memberDev, "rm -f {work}/2026-12-04-none/worktrees/repo/x.go", ruleRemoval},
		{memberDev, "mv {work}/" + taskRound + "/worktrees/repo {tmp}/x", ruleRemoval},
		{memberDev, "rm -f {work}/" + treeOwn + "/.git", ruleRemoval},
		{memberDev, "rm -f {work}/" + treeOwn + "/.git/HEAD", ruleRemoval},
		{memberDev, "rm -f {work}/" + treeOwn + "/.gitignore", pass},
		{memberDev, "rmdir {work}/" + taskOwn + "/worktrees", ruleRemoval},
		{memberDev, "rm -f {work}/" + taskOwn + "/briefs/data-developer/x", ruleRemoval},
		// The reviewer has a brief in no task.
		{memberRev, "rm -f {work}/" + treeOwn + "/x.go", ruleRemoval},
		// The folders in outputs/.
		{memberDev, "rm -f {work}/" + taskOther + "/outputs/data-developer/x", pass},
		{memberDev, "mv {work}/" + taskOwn + "/outputs/data-developer {tmp}/x", pass},
		{memberDev, "rm -f {work}/" + taskOwn + "/outputs/data-developer-2/x", ruleRemoval},
		{memberDev, "rm -f {work}/" + taskOwn + "/outputs/report-developer.md", ruleRemoval},
		{memberDev, "rm -f {work}/" + taskOwn + "/log.md", ruleRemoval},
		// The task folders of the lead.
		{memberLead, "rm -f {work}/" + taskOwn + "/log.md {work}/" + taskOther + "/briefs/x.md", pass},
		{memberLead, "rm -f {work}/" + taskOwn + "/worktrees/../log.md", pass},
		{memberLead, "rm -f {work}/2026-12-04-none/log.md", pass},
		{memberLead, "rmdir {work}/2026-12-06-empty/worktrees {work}/2026-12-06-empty", pass},
		{memberLead, "mv {work}/2026-12-06-empty {tmp}/x", pass},
		{memberLead, "rm -f {work}/2026-12-06-empty/worktrees/x", ruleRemoval},
		{memberLead, "mv {work}/" + taskOwn + " {tmp}/x", ruleRemoval},
		{memberLead, "mv {work}/" + taskOwn + "/worktrees {tmp}/x", ruleRemoval},
		{memberLead, "mv {work}/" + taskRound + "/worktrees/repo {tmp}/x", ruleRemoval},
		{memberLead, "rm -f {work}/" + treeOwn + "/x.go", ruleRemoval},
		{memberLead, "rm -f {work}/archive/2026-11-01-old/log.md", ruleRemoval},
		{memberLead, "rm -f {work}/2026-12-05-run-x/log.md", ruleRemoval},
		{memberLead, "rm -f {work}/notes.md", ruleRemoval},
		{memberLead, "mv {work} {tmp}/x", ruleRemoval},
		{memberLead, "rm -rf {work}/" + taskOwn, ruleDestructive},
		{memberLead, "rm -f {proj}/x.go", ruleRemoval},
		// The project, for a member with a git class and one with none.
		{memberDev, "rm -f {proj}/x.go", ruleRemoval},
		{memberSolo, "rm -f {proj}/d/f", pass},
		{memberSolo, "mv {proj} {tmp}/x", ruleProtected},
		{memberSolo, "rm -f {proj}/.git/HEAD", ruleRemoval},
		{memberSolo, "rm -f {work}/" + treeOwn + "/x.go", ruleRemoval},
		// Other places.
		{memberDev, "rm -f {tmp}/x", pass},
		{memberDev, "rm -f /tmp/x", pass},
		{memberDev, "mv /private/tmp /usr/x", ruleRemoval},
		{memberDev, "rm -f /usr/x", ruleRemoval},
		{memberDev, "rm -f ~/x", ruleRemoval},
		{memberDev, "rm -f {work}-2/x", pass},
		// A protected file, and a folder that holds one.
		{memberDev, "rm -f {work}/" + treeOwn + "/.claude/settings.json", ruleProtected},
		{memberDev, "mv {work}/" + treeOwn + "/.claude {tmp}/x", ruleProtected},
		{memberDev, "rm -f {work}/" + treeOwn + "/.claude/notes.md", pass},
		{memberSolo, "mv {proj}/.claude {tmp}/x", ruleProtected},
		{memberDev, "mv {tmp}/d {tmp}/e", pass},
	}
}

// checkMemberCases compares the decision for each of cases that names member with
// the wanted one, in the folder cwd. expand fills the placeholders.
func checkMemberCases(
	t *testing.T, guard guardHook, member string, cases []ownPlaceCase, cwd string, expand func(string) string,
	compared func(),
) {
	t.Helper()
	commands, wants := make([]string, 0, len(cases)), make([]string, 0, len(cases))
	for _, c := range cases {
		if c.member == member {
			commands, wants = append(commands, c.command), append(wants, c.want)
		}
	}
	for i, got := range commandDecisions(t, guard, cwd, expand, commands, "HOME=/nowhere/home") {
		compared()
		if got != wants[i] {
			t.Errorf("%s: %s: decision = %q, want %q", member, commands[i], got, wants[i])
		}
	}
}

// TestGuardOwnPlaces checks each limit of the own places. No command runs.
func TestGuardOwnPlaces(t *testing.T) {
	t.Parallel()
	top := filepath.Join(t.TempDir(), "top")
	makeLayout(t, top, removalPlaces()...)
	mkdirs(t, filepath.Join(top, "work", "2026-12-06-empty", "worktrees"), filepath.Join(top, "proj", ".git"),
		filepath.Join(top, "work", "2026-12-04-none", "worktrees", "repo"))
	// The settings in tmp/d belong to no project of the team.
	for _, folder := range []string{"proj", "work/" + treeOwn, "tmp/d"} {
		mkdirs(t, filepath.Join(top, folder, ".claude"))
		writeFile(t, filepath.Join(top, folder, ".claude", "settings.json"), "{}\n")
	}
	expand := strings.NewReplacer("{work}", top+"/work", "{tmp}", top+"/tmp", "{proj}", top+"/proj").Replace
	compared := testutil.CountCases(t, 48)
	for _, member := range []string{memberDev, memberRev, memberLead, memberSolo} {
		t.Run(member, func(t *testing.T) {
			t.Parallel()
			guard := layoutGuard(t, top, member)
			checkMemberCases(t, guard, member, ownPlaceCases(), filepath.Join(top, "proj"), expand, compared)
		})
	}
}

// TestGuardTemporaryFolders checks that a TMPDIR is a temporary folder, and that
// one that holds the home folder is none.
func TestGuardTemporaryFolders(t *testing.T) {
	t.Parallel()
	guard := layoutGuard(t, t.TempDir(), memberDev)
	compared := testutil.CountCases(t, 3)
	for _, c := range []struct{ home, command, want string }{
		{"/nowhere/home", "rm -f /nowhere/tmp/x", pass},
		{"/nowhere/tmp/home", "rm -f /nowhere/tmp/x", ruleRemoval},
		{"/nowhere/tmp/home", "rm -f /tmp/x", pass},
	} {
		env := []string{"HOME=" + c.home, "TMPDIR=/nowhere/tmp"}
		got := commandDecisions(t, guard, "/", strings.TrimSpace, []string{c.command}, env...)[0]
		compared()
		if got != c.want {
			t.Errorf("%s with the home folder %s: decision = %q, want %q", c.command, c.home, got, c.want)
		}
	}
}

// guardedPathCases are paths with ${D:?}, which only rm reads as $D.
func guardedPathCases() []ownPlaceCase {
	return []ownPlaceCase{
		{memberDev, `D={tmp}; rm -f -- "${D:?}/a"`, pass},
		{memberDev, `D=$(mktemp -d); rm -f -- "${D:?}/a"`, pass},
		{memberDev, `D={tmp}; unlink "${D:?}/a"`, ruleRemoval},
		{memberDev, `rm -f -- "${D:?}/a"`, ruleRemoval},
		{memberDev, `false && D={tmp}; rm -f -- "${D:?}/a"`, ruleRemoval},
		{memberDev, `D={tmp}; rm -f -- "${D?}/a"`, ruleRemoval},
		{memberDev, `D=/; rm -f -- "${D:?}/a"`, ruleRemoval},
		{memberDev, `D=..; rm -f -- "${D:?}/a"`, ruleRemoval},
		{memberDev, `D={home}; rm -f -- "${D:?}/a"`, ruleRemoval},
		{memberDev, `D={proj}; rm -f -- "${D:?}/a"`, ruleRemoval},
		{memberDev, `D={own}/.claude; rm -f -- "${D:?}/settings.json"`, ruleProtected},
	}
}

// builtPathCases are paths that a variable or a program builds.
func builtPathCases() []ownPlaceCase {
	return []ownPlaceCase{
		{memberDev, `rm -f "$D/x"`, ruleRemoval},
		{memberDev, `rm -f "$F"`, ruleRemoval},
		{memberDev, `(cd "$D" && rm -f x)`, ruleRemoval},
		{memberDev, "(cd && rm -f x)", ruleRemoval},
		{memberDev, `env -C "$D" rm -f x`, ruleRemoval},
		{memberDev, `env -C "{tmp}/$D" rm -f x`, pass},
		{memberDev, `(cd {tmp}; env -C "$D" rm -f x)`, ruleRemoval},
		{memberDev, "(cd - && rm -f x)", ruleRemoval},
		{memberDev, `(cd {tmp}; D=-; cd "$D" && rm -f x)`, ruleRemoval},
		{memberDev, "(cd -P {tmp} && rm -f x)", pass},
		{memberDev, "(cd -- {tmp} && rm -f x)", pass},
		{memberDev, "(popd; rm -f x)", ruleRemoval},
		{memberDev, "ls | xargs rm -f", ruleRemoval},
		{memberDev, `D={tmp}; rm -f "$D/x"`, pass},
		{memberDev, `D={tmp}; D={proj}; rm -f "$D/x"`, ruleRemoval},
		// E1: an unknown part below a start in an own place.
		{memberDev, `rm -f "{tmp}/$f"`, pass},
		{memberDev, `rm -f "{tmp}/a-$f.txt"`, pass},
		{memberDev, `rm -f "{own}/$f"`, pass},
		{memberDev, `rm -f "{tmp}/$f/../x"`, ruleRemoval},
		{memberDev, `rm -f "{proj}/$f"`, ruleRemoval},
		{memberDev, `rm -f "{work}/$f"`, ruleRemoval},
		{memberDev, `rm -f "/tm$f/x"`, ruleRemoval},
		{memberDev, `find "{own}/d/$f" -name x -exec mv {} {tmp} \;`, ruleRemoval},
		{memberLead, `rm -f "{task}/$f"`, ruleRemoval},
		{memberLead, `rm -f "{task}/outputs/$f"`, pass},
		{memberSolo, `rm -f "{proj}/$f"`, pass},
		// E2: the result of mktemp.
		{memberDev, `D=$(mktemp -d); rm -f "$D/x"; rmdir "$D"`, pass},
		{memberDev, `F=$(mktemp); rm -f "$F"`, pass},
		{memberDev, `D="$(mktemp -dq {tmp}/x-XXXX)"; rm -f "$D/x"`, pass},
		{memberDev, `d=$(mktemp -d); stat -c %a "$d"; rmdir "$d"`, pass},
		{memberDev, `d=$(mktemp -d); d=/; rmdir "$d"`, ruleRemoval},
		{memberDev, `d=$(mktemp -d); read d; rmdir "$d"`, ruleRemoval},
		{memberDev, `d=$(mktemp -d); unset d; rmdir "$d"`, ruleRemoval},
		{memberDev, `d=$(mktemp -d); printf -v d /; rmdir "$d"`, ruleRemoval},
		{memberDev, `d=$(mktemp -d); mapfile d; rmdir "$d"`, ruleRemoval},
		{memberDev, `d=/tmp/x/1; ((--d)); rmdir "$d"`, ruleRemoval},
		{memberDev, `D=$(mktemp -d {proj}/x-XXXX); rm -f "$D/x"`, ruleRemoval},
		{memberDev, `D=$(mktemp -d x-XXXX); rm -f "$D/x"`, ruleRemoval},
		{memberDev, `D=$(mktemp -p {proj}); rm -f "$D/x"`, ruleRemoval},
		{memberDev, `D=$(mktemp -d); D={proj}; rm -f "$D/x"`, ruleRemoval},
		{memberDev, `D=$(mktemp -d); rm -rf "$D"`, ruleDestructive},
		{memberDev, `D=$(dirname "$(mktemp)"); rm -f "$D/x"`, ruleRemoval},
		// A value with a blank: in quotes it is one path.
		{memberDev, `F="{tmp}/x {proj}/x"; rm -f "$F"`, pass},
		{memberDev, `F="{tmp}/x {proj}/x"; rm -f $F`, ruleRemoval},
		{memberDev, `F="{tmp}/x {proj}/x"; rm -f "{tmp}/y"$F`, ruleRemoval},
		{memberDev, `F="{proj}/x {tmp}/x"; rm -f $F`, ruleRemoval},
		{memberLead, `F="{task}/briefs/x {proj}/x"; rm -f $F`, ruleRemoval},
		// An empty value: mv takes the folder at the start.
		{memberDev, `f=$(true); mv "{own}/$f" {tmp}/gone`, ruleRemoval},
		{memberSolo, `f=$(true); mv "{proj}/$f" {tmp}/gone`, ruleRemoval},
		{memberDev, `mv "{tmp}/d/$f.txt" {tmp}/x`, pass},
		// These two go into a folder that a link names.
		{memberDev, `rsync --remove-source-files "{tmp}/d/$f" {tmp}/r`, ruleRemoval},
		{memberDev, `tar -cf {tmp}/a.tar --remove-files "{tmp}/d/$f"`, ruleRemoval},
		// The folder where the program starts.
		{memberDev, "(rm -f x; cd {proj})", pass},
		{memberDev, "(cd {proj}; pushd {tmp}; pushd +1; rm -f x)", ruleRemoval},
		{memberDev, "tar -cf {tmp}/a.tar -C {proj} --remove-files f", ruleRemoval},
		{memberDev, "(cd {proj}; tar -cf {tmp}/a.tar -C {tmp} --remove-files f)", pass},
		{memberDev, "tar -cf {tmp}/a.tar --remove-files -C {own} d", pass},
		{memberDev, "tar -cf {tmp}/a.tar --remove-files f -C {proj}", pass},
		{memberDev, "(cd {proj}; tar -C {tmp} -cf {tmp}/a.tar --remove-files f)", pass},
		{memberDev, "tar cf {tmp}/a.tar --remove-files f", pass},
		{memberDev, "TAR_OPTIONS=-v rm -f f", pass},
		// The words that are a path.
		{memberDev, "(cd {proj}; tar -cf {tmp}/a.tar --remove-files {tmp}/d/x)", pass},
		{memberDev, "tar -cf {tmp}/a.tar --remove-files --files-from=l", ruleRemoval},
		{memberDev, "(cd {proj}; rm -f {})", ruleRemoval},
		{memberDev, `(cd {proj}; find {tmp}/d -exec mv {} {tmp}/y \;)`, pass},
		{memberDev, `find {proj}/d -exec mv {} {tmp} \; -exec cat {} \;`, ruleRemoval},
	}
}

// bracedNameCases are removals with a brace next to a variable. bash expands braces
// before variables, so $D{a,b} is $Da and $Db, and {$,x}D is $D and xD.
func bracedNameCases() []ownPlaceCase {
	return []ownPlaceCase{
		{memberDev, `D={tmp}/x/; rm -f $D{a,b}/*`, ruleRemoval},
		{memberDev, `D={tmp}/x/; rm -f $D{1..2}/a`, ruleRemoval},
		{memberDev, `D={tmp}/x/; rm -f {$D,{tmp}/y/}a`, ruleRemoval},
		{memberDev, `D={tmp}/x/; rm -f {tmp}/d{$D,/}{b,c}`, ruleRemoval},
		{memberDev, `D=/../../proj; rm -f {tmp}/{$,x}D/f`, ruleRemoval},
		{memberDev, `D={tmp}/x/; mv $D{a,b}/* {own}/x`, ruleRemoval},
		{memberDev, `D={tmp}/x/; unlink $D{a,b}`, ruleRemoval},
		{memberDev, `D={tmp}/x/; rmdir -p $D{a,b}`, ruleRemoval},
		{memberDev, `D={tmp}/x/; tar -cf {tmp}/a.tar --remove-files $D{a,b}/*`, ruleRemoval},
		{memberDev, `D={tmp}/x/; zip -qm {tmp}/a.zip $D{a,b}/*`, ruleRemoval},
		{memberDev, `D={tmp}/x/; find {tmp}/d -exec mv $D{a,b}/* {tmp}/y \;`, ruleRemoval},
		// The value has a blank, so the guard splits it before.
		{memberDev, `F="{tmp}/x/ {tmp}/y/"; rm -f $F{a,b}/*`, ruleRemoval},
		// The name ends before the brace, or before what the brace gives.
		{memberDev, `D={tmp}/x/; rm -f ${D}{a,b}`, pass},
		{memberDev, `D={tmp}/x/; rm -f "$D"{a,b}`, pass},
		{memberDev, `D={tmp}/x; rm -f $D/{a,b}`, pass},
		{memberDev, `D={tmp}/x/; rm -f $D{"a",'b'}`, pass},
		{memberDev, `F={tmp}/x/a; mv $F{,.bak}`, pass},
		{memberDev, `D={tmp}/x/; echo $D{a,b}; rm -f {tmp}/x/a`, pass},
		{memberDev, `rm -f {tmp}/a$ {tmp}/{a,b}`, pass},
		{memberDev, `rm -f {tmp}/'$'{a,b}`, pass},
		// bash closes a brace only at a } behind a comma.
		{memberDev, `rm -f {tmp}/{x},../proj/f}`, ruleRemoval},
		{memberDev, `mv {tmp}/{x},../proj/f} {own}/x`, ruleRemoval},
		{memberDev, `rm -f {own}/.claude/{x},settings.json}`, ruleProtected},
		{memberDev, `rm -f {tmp}/{x},y}`, pass},
	}
}

// TestGuardRemovalOfBuiltPath checks the paths that the guard cannot know, the
// two forms that pass, and a near form of each. No command runs.
func TestGuardRemovalOfBuiltPath(t *testing.T) {
	t.Parallel()
	top := filepath.Join(t.TempDir(), "top")
	makeLayout(t, top)
	expand := strings.NewReplacer("{work}", top+"/work", "{tmp}", top+"/tmp", "{proj}", top+"/proj",
		"{own}", top+"/work/"+treeOwn, "{task}", top+"/work/"+taskOwn, "{home}", "/nowhere/home").Replace
	compared := testutil.CountCases(t, 101)
	for _, member := range []string{memberDev, memberLead, memberSolo} {
		guard := layoutGuard(t, top, member)
		cases := slices.Concat(builtPathCases(), guardedPathCases(), bracedNameCases())
		checkMemberCases(t, guard, member, cases, filepath.Join(top, "work", treeOwn), expand, compared)
	}
}

// TestGuardEmptyValueNamesTheFolder runs each program of the table on the path
// "<worktree>/$f" with an empty $f. A program that takes the worktree away, or
// what is in it, is refused. The four that take away no folder with entries
// pass when a program gives the value, because then only the start is their path. A value of
// a loop is known, so the call is refused as with the path of the worktree as text.
func TestGuardEmptyValueNamesTheFolder(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	needGNU(t)
	place := removalPlace{path: "work/" + treeOwn, own: false}
	calls := []string{
		`rm -f "{p}/$f"`, `unlink "{p}/$f"`, `shred -u "{p}/$f"`, `rmdir "{p}/$f"`, `mv "{p}/$f" {tmp}/gone`,
		`find "{p}/$f" -delete`, `find "{p}/$f" -maxdepth 0 -exec mv {} {tmp}/gone \;`,
		`rsync -a --delete {tmp}/e/ "{p}/$f"`, `rsync -a --remove-source-files "{p}/$f" {tmp}/r/`,
		`tar -cf {tmp}/a.tar --remove-files "{p}/$f"`, `zip -qrm {tmp}/a.zip "{p}/$f"`,
	}
	runs := make([]removalRun, 0, 2*len(calls))
	for _, call := range calls {
		runs = append(runs,
			removalRun{"f=$(true); " + call, place}, removalRun{`for f in ""; do ` + call + "; done", place})
	}
	checkRemovals(t, removalCount{runs: 22, lost: 14, refused: 19}, runs, func(form string) bool {
		// The rule destructive refuses each built path of shred, and the value of a loop is known.
		return strings.Contains(form, "shred") || strings.HasPrefix(form, "for f in")
	})
}

// TestGuardRemovalNotCovered runs each form that the docs list as not covered,
// in a subfolder of the project. Each one passes, and takes away or changes a
// file of a repository next to it.
func TestGuardRemovalNotCovered(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	needGNU(t)
	place := removalPlace{path: "proj/repo", own: false}
	forms := notCovered(t, ruleRemoval)
	runs := make([]removalRun, len(forms))
	for i, form := range forms {
		runs[i] = removalRun{form, place}
	}
	compared := testutil.CountCases(t, 13)
	decisions := placeDecisions(t, runs, "proj/cwd")
	for i, found := range effects(t, runs, "proj/cwd") {
		compared()
		if found == (effect{}) || decisions[i] != pass {
			t.Errorf("%s: the docs say that it is not covered, effect %+v, decision %q",
				runs[i].form, found, decisions[i])
		}
	}
}
