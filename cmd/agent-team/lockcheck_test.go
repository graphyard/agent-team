// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// projectWith returns the text of project.yaml with the library ext at ref, and with
// more keys behind it.
func projectWith(f fixture, ref, more string) string {
	return "libraries:\n  - {name: ext, git: \"" + f.url + "\", ref: " + ref + "}\n" + more
}

// inLibrary writes the files into the repository of ext, and makes the project use them
// with the new tag ref.
func inLibrary(t *testing.T, f fixture, ref string, content map[string]string) {
	t.Helper()
	testutil.Commit(t, f.url, content)
	testutil.Tag(t, f.url, ref)
	write(t, f.inProject("project.yaml"), projectWith(f, ref, ""))
}

// lockFault is something that validate and build refuse. put breaks the project f, or
// repairs it.
type lockFault struct {
	name string
	put  func(t *testing.T, f fixture, broken bool)
	want []string // want has one line of stderr, or its start, for each failure.
}

// lockFaults returns the faults, in the project and in a library.
func lockFaults(t *testing.T) []lockFault {
	t.Helper()
	brief, err := fs.ReadFile(testutil.FixtureCore(t), "task-templates/change-brief.md")
	if err != nil {
		t.Fatal(err)
	}
	const team, template = "teams/bad.yaml", "task-templates/release-brief.md"
	content := func(name, suffix string, broken bool) map[string]string {
		name = strings.Replace(name, ".", suffix+".", 1)
		switch {
		case strings.HasPrefix(name, "teams/") && broken:
			return map[string]string{name: "name: bad\nmembers: {x: {persona: gone}}\n"}
		case strings.HasPrefix(name, "teams/"):
			return map[string]string{name: "name: bad\nmembers: {x: {persona: ext:personas/tester}}\n"}
		case broken:
			return map[string]string{name: "# Release\n\nRELEASE: x\n"}
		default:
			return map[string]string{name: string(brief)}
		}
	}
	project := func(name, suffix string) func(t *testing.T, f fixture, broken bool) {
		return func(t *testing.T, f fixture, broken bool) {
			t.Helper()
			for path, text := range content(name, suffix, broken) {
				write(t, f.inProject(path), text)
			}
		}
	}
	lib := func(names ...string) func(t *testing.T, f fixture, broken bool) {
		return func(t *testing.T, f fixture, broken bool) {
			t.Helper()
			all := map[string]string{}
			for _, name := range names {
				maps.Copy(all, content(name, "", broken))
			}
			inLibrary(t, f, map[bool]string{true: "broken", false: "repaired"}[broken], all)
		}
	}
	teamIn := func(where, name string) string {
		return where + ":teams/" + name + ": member x: " + where + ":personas/gone not found"
	}
	templateIn := func(where, name string) string {
		return "template " + name + ": " + where + ":task-templates/" + name + ".md lacks the field TEMPLATE of "
	}
	return []lockFault{
		{"a team of the project", project(team, ""), []string{teamIn("project", "bad")}},
		{"a team of a library", lib(team), []string{teamIn("ext", "bad")}},
		{"a template of the project", project(template, ""), []string{templateIn("project", "release-brief")}},
		{"a template of a library", lib(template), []string{templateIn("ext", "release-brief")}},
		{"the default team", func(t *testing.T, f fixture, broken bool) {
			t.Helper()
			name := map[bool]string{true: "gone", false: "dev"}[broken]
			write(t, f.inProject("project.yaml"), projectWith(f, "v1", "default_team: "+name+"\n"))
		}, []string{`default_team: no team "gone". Teams: `}},
		{"a broken default team", func(t *testing.T, f fixture, broken bool) {
			t.Helper()
			project(team, "")(t, f, broken)
			write(t, f.inProject("project.yaml"), projectWith(f, "v1", "default_team: bad\n"))
		}, []string{teamIn("project", "bad")}},
		{"all of them", func(t *testing.T, f fixture, broken bool) {
			t.Helper()
			lib(team, template)(t, f, broken)
			project(team, "2")(t, f, broken)
			project(template, "")(t, f, broken)
			project("task-templates/first-brief.md", "")(t, f, broken)
		}, []string{
			teamIn("ext", "bad"), teamIn("project", "bad2"),
			templateIn("project", "first-brief"), templateIn("project", "release-brief"),
		}},
	}
}

// TestLockChecks checks that lock, update and init write no file when validate or build
// would refuse what they lock, that they name each failure, and that the same command
// works after the repair.
func TestLockChecks(t *testing.T) {
	t.Parallel()
	const notChanged = "agent-team: lock file not changed\n"
	commands := []struct {
		name, end string
		old       bool // old tells that a lock file is there.
	}{
		{nameLock, notChanged, false},
		{nameLock, notChanged, true},
		{nameUpdate, notChanged, true},
		{nameInit, notChanged + "project.yaml is there and the lock file is not: " +
			"correct the error, then run agent-team init again\n", false},
	}
	compared := testutil.CountCases(t, 7*4)
	for _, fault := range lockFaults(t) {
		for _, command := range commands {
			name := fault.name + "/" + command.name + map[bool]string{true: " with a lock file"}[command.old]
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				defer compared()
				f := newFixture(t, "v1")
				testutil.Git(t, f.root, "init", "-q")
				if command.old {
					f.mustOK(t, nameLock)
					// A command that writes the lock file again would drop this line.
					lock := f.inProject("agent-team.lock")
					write(t, lock, readFile(t, lock)+"# mark\n")
					remove(t, f.inProject(".gitignore"))
				}
				fault.put(t, f, true)
				before := tree(t, f.root)
				r := f.exec(command.name)
				lines, ok := strings.CutSuffix(r.stderr, command.end)
				if r.code != 1 || r.stdout != "" || !ok {
					t.Errorf("%+v, want exit 1 and stderr that ends with %q", r, command.end)
				}
				checkLines(t, strings.Split(strings.TrimSuffix(lines, "\n"), "\n"), fault.want)
				if after := tree(t, f.root); !maps.Equal(after, before) {
					t.Errorf("the files are %v, want %v", after, before)
				}
				fault.put(t, f, false)
				f.mustOK(t, command.name)
				f.mustOK(t, nameValidate)
			})
		}
	}
}

// checkLines checks that each line of got starts with the line of want at its place.
func checkLines(t *testing.T, got, want []string) {
	t.Helper()
	ok := len(got) == len(want)
	for i := range want {
		ok = ok && strings.HasPrefix(got[i], want[i])
	}
	if !ok {
		t.Errorf("the failures are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestInitAfterBadGitignore checks the next step that init gives when .gitignore is no
// file: a second run alone fails in the same way, and it works after the correction.
func TestInitAfterBadGitignore(t *testing.T) {
	t.Parallel()
	core := testutil.FixtureCore(t)
	compared := testutil.CountCases(t, 2)
	for name, put := range map[string]func(file string) error{
		"link":   func(file string) error { return os.Symlink("../other", file) },
		"folder": func(file string) error { return os.Mkdir(file, dirPerm) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			f := emptyRepo(t, core)
			write(t, filepath.Join(f.root, "other"), "x\n")
			ignore := f.inProject(".gitignore")
			err := os.Mkdir(filepath.Dir(ignore), dirPerm)
			if err == nil {
				err = put(ignore)
			}
			if err != nil {
				t.Fatal(err)
			}
			want := failure(ignore + " is not a regular file\nproject.yaml is there and the lock file is not: " +
				"correct the error, then run agent-team init again")
			for range 2 {
				if r := f.exec(nameInit); r != want {
					t.Errorf("%+v, want %+v", r, want)
				}
			}
			if got := readFile(t, filepath.Join(f.root, "other")); got != "x\n" {
				t.Errorf("the target of the link has %q", got)
			}
			remove(t, ignore)
			f.mustOK(t, nameInit)
		})
	}
}
