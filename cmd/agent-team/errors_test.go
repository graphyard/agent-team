// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/locking"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/sources"
	"github.com/graphyard/agent-team/internal/version"
)

// nextStepCase is a command line that ends with a message for the user. prepare
// returns the outcome, and then the wanted one.
type nextStepCase struct {
	name    string
	prepare func(t *testing.T) (result, result)
}

// failure is the outcome of a command that ends with the error text.
func failure(text string) result { return result{1, "", "agent-team: " + text + "\n"} }

// projectFileOf returns the path of project.yaml in root.
func projectFileOf(root string) string { return filepath.Join(root, project.DirName, "project.yaml") }

// flagCases are the errors about a flag. The usage line stands below each one.
func flagCases() []nextStepCase {
	wrong := func(text string, args ...string) nextStepCase {
		return nextStepCase{text, func(t *testing.T) (result, result) {
			t.Helper()
			help := bare(t, append(args[:len(args)-1:len(args)-1], helpFlag)...).stdout
			line, _, _ := strings.Cut(help, "\n")
			name := strings.TrimSuffix(strings.Join(args[:len(args)-1], " "), " d")
			return bare(t, args...), result{2, "", "agent-team " + name + ": " + text + "\n" + line + "\n"}
		}}
	}
	return []nextStepCase{
		wrong("unknown flag --bogus", nameBuild, "-bogus=x"),
		wrong("the flag --id needs a value", nameBuild, idFlag),
		wrong("the flag --apply takes no value", taskCmd, "cleanup", "d", "--apply=x"),
	}
}

// projectCases are the errors about the project file.
func projectCases() []nextStepCase {
	texts := []string{"", "# only a comment\n", "null\n", "~\n", "---\n"}
	cases := make([]nextStepCase, 0, len(texts)+1)
	cases = append(cases, nextStepCase{"no project", func(t *testing.T) (result, result) {
		t.Helper()
		f := fixture{root: t.TempDir(), cache: t.TempDir()}
		return f.exec(nameLock), failure("no .agent-team/project.yaml found from " + f.root +
			": go to your project, or run agent-team init in the root of your git repository")
	}})
	for _, text := range texts {
		cases = append(cases, nextStepCase{"project.yaml has " + text, func(t *testing.T) (result, result) {
			t.Helper()
			f := fixture{root: t.TempDir(), cache: t.TempDir()}
			write(t, projectFileOf(f.root), text)
			return f.exec(nameLock), failure(projectFileOf(f.root) + " has no settings: write the line schema: 2 in it")
		}})
	}
	return cases
}

// lockCases are the messages about the lock file. The lock file records another
// built-in library than the one of the program.
func lockCases() []nextStepCase {
	changed := func(name, locked string) nextStepCase {
		return nextStepCase{name, func(t *testing.T) (result, result) {
			t.Helper()
			f := lockedFixture(t)
			file := filepath.Join(f.root, project.DirName, "agent-team.lock")
			lock := readFile(t, file)
			m := regexp.MustCompile(`version: (\S+)\n\s+content_hash: sha256:(\w{8})\w+`).FindStringSubmatch(lock)
			if m == nil {
				t.Fatalf("the lock file has no built-in library:\n%s", lock)
			}
			old := strings.Replace(m[0], "sha256:"+m[2], "sha256:01234567", 1)
			write(t, file, strings.Replace(lock, m[0], strings.Replace(old, m[1], locked, 1), 1))
			return f.exec(nameBuild), failure("the built-in library changed: the lock file has " + locked +
				" (01234567), this agent-team has " + m[1] + " (" + m[2] + "). Run agent-team lock to accept it")
		}}
	}
	return []nextStepCase{
		changed("a new library with the same version", version.Version),
		changed("a new library with another version", "0.0.9"),
		{"a source with no releases", func(t *testing.T) (result, result) {
			t.Helper()
			return newSourceFixture(t).exec(nameLock), result{0, "", "note: te has no releases: it stays at the " +
				"locked commit until you run agent-team update\n" + nextBuild}
		}},
	}
}

// buildCases are the errors of build about a name and a path.
func buildCases() []nextStepCase {
	return []nextStepCase{
		{"an ID with a wrong character", func(t *testing.T) (result, result) {
			t.Helper()
			return lockedFixture(t).exec(nameBuild, idFlag, "Bad ID"), failure(
				`invalid session id "Bad ID": use 1 to 63 lowercase letters, digits and hyphens, and no hyphen first`)
		}},
		{"an ID that is there", func(t *testing.T) (result, result) {
			t.Helper()
			f := lockedFixture(t)
			dir := strings.TrimSpace(f.exec(nameBuild, idFlag, mySession).stdout)
			return f.exec(nameBuild, idFlag, mySession),
				failure("the session folder " + dir + " already exists: use another --id")
		}},
		{"the data folder", func(t *testing.T) (result, result) {
			t.Helper()
			f := lockedFixture(t)
			data := filepath.Join(t.TempDir(), "a*b")
			t.Setenv("XDG_DATA_HOME", data)
			return f.exec(nameBuild), failure("data folder " + filepath.Join(data, "agent-team") +
				` has the character "*", which a tool rule cannot hold: ` +
				`set XDG_DATA_HOME to a folder with none of * ? [ ] \ , '`)
		}},
		{"the project folder", func(t *testing.T) (result, result) {
			t.Helper()
			f := newFixture(t, "v1")
			root := filepath.Join(t.TempDir(), "a*b")
			err := os.Rename(f.root, root)
			if err != nil {
				t.Fatal(err)
			}
			f.root = root
			f.exec(nameLock)
			return f.exec(nameBuild), failure("project root " + root +
				` has the character "*", which a tool rule cannot hold: ` +
				`rename or move the project, so that its path has none of * ? [ ] \`)
		}},
	}
}

// TestErrorsNameTheNextStep checks the full text of each message that says what
// to do next.
//
//nolint:paralleltest // One case calls t.Setenv, which changes the environment.
func TestErrorsNameTheNextStep(t *testing.T) {
	compared := 0
	for _, cases := range [][]nextStepCase{flagCases(), projectCases(), lockCases(), buildCases()} {
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				got, want := c.prepare(t)
				if got != want {
					t.Errorf("got  %+v\nwant %+v", got, want)
				}
				compared++
			})
		}
	}
	if compared != 16 {
		t.Errorf("compared %d cases, want 16", compared)
	}
}

// TestNamesInErrors checks that an error for an unknown name lists the names that
// exist, sorted, or "none".
func TestNamesInErrors(t *testing.T) {
	t.Parallel()
	f := newSourceFixture(t)
	f.exec(nameLock)
	check := func(r result, text string) {
		t.Helper()
		if want := failure(text); r != want {
			t.Errorf("%+v, want %+v", r, want)
		}
	}
	check(f.exec(nameExplain, teamFlag, devTeam, memberFlag, bogus),
		`no such member: "bogus" in team project:teams/dev. Members: tester`)
	check(f.exec(nameUpdate, bogus), "unknown library or source bogus. "+
		"Names: codegraph, ext, plain-english, superpowers, te, tokeneconomizer, tool")
	write(t, projectFileOf(f.root), "schema: 2\nsources:\n  bogus: {ref: v1}\n")
	check(f.exec(nameLock), "unknown source bogus. "+
		"Sources: codegraph, plain-english, superpowers, te, tokeneconomizer, tool")
	compared := 0
	for _, known := range [][]string{nil, {"a"}, {"b", "a"}} {
		want := strings.Split("none;a;a, b", ";")[len(known)]
		for text, err := range map[string]error{
			"unknown library or source x. Names: ": &locking.UnknownLibraryError{Name: "x", Known: known},
			"unknown source x. Sources: ":          &sources.UnknownSourceError{Name: "x", Known: known},
		} {
			compared++
			if err.Error() != text+want {
				t.Errorf("%q, want %q", err, text+want)
			}
		}
	}
	if compared != 6 {
		t.Errorf("compared %d errors, want 6", compared)
	}
}
