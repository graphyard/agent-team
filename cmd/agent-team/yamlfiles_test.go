// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"maps"
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// yamlFile is a YAML file that a user or a command writes. put gives the file the text
// that change makes of its text, and returns the command that reads it.
type yamlFile struct {
	name string // name is the part of the path that an error names.
	put  func(t *testing.T, f fixture, change func(string) string) []string
}

// yamlFiles returns each kind of YAML file with one document.
func yamlFiles() []yamlFile {
	inProject := func(name, text string) yamlFile {
		return yamlFile{name, func(t *testing.T, f fixture, change func(string) string) []string {
			t.Helper()
			file := f.inProject(name)
			good := text
			if good == "" {
				good = readFile(t, file)
			}
			write(t, file, change(good))
			return []string{nameValidate, teamFlag, "project:own"}
		}}
	}
	return []yamlFile{
		inProject("project.yaml", ""),
		inProject("agent-team.lock", ""),
		inProject("personas/own.yaml", ownPersona),
		inProject("teams/own.yaml", ownTeam),
		inProject("teams/patch.yaml", "patches: core:teams/default\nmachine: local\n"),
		inProject("capabilities/own.yaml", "env: {OWN: \"1\"}\n"),
		{libraryFile, func(t *testing.T, f fixture, change func(string) string) []string {
			t.Helper()
			testutil.Commit(t, f.url, map[string]string{libraryFile: change(extLibrary)})
			return []string{nameUpdate}
		}},
		{"session.yaml", func(t *testing.T, f fixture, change func(string) string) []string {
			t.Helper()
			write(t, filepath.Join(f.root, "session.yaml"), change("machine: local\n"))
			return []string{nameBuild, teamFlag, "project:own", "--session-file", "session.yaml"}
		}},
	}
}

const (
	libraryFile = "library.yaml"
	ownPersona  = "extends: core:personas/claude\nprompt: \"\"\nmodel: {name: sonnet, effort: medium}\n" +
		"capabilities: [own]\n"
	ownTeam = "name: own\nmembers:\n  own: {persona: own}\n"
)

// TestOneYAMLDocument checks that each YAML file has one document at most. A command
// that read only the first one would lose the keys of the others with no message.
func TestOneYAMLDocument(t *testing.T) {
	t.Parallel()
	behind := func(text string) func(string) string { return func(file string) string { return file + text } }
	forms := []struct {
		name   string
		change func(string) string
		err    string // err is a part of the error; "" is a file that is good.
	}{
		{"a second document", behind("---\nbogus: 1\n"), "more than one document"},
		{"an empty second document", behind("---\n"), "more than one document"},
		{"an error behind the first document", behind("---\nbogus: [\n"), "yaml: line "},
		{"a start line", func(file string) string { return "---\n" + file }, ""},
		{"an end line", behind("...\n"), ""},
		{"comments and blank lines behind", behind("\n# bogus: 1\n\n"), ""},
	}
	compared := testutil.CountCases(t, 8*6)
	for _, file := range yamlFiles() {
		for _, form := range forms {
			t.Run(file.name+"/"+form.name, func(t *testing.T) {
				t.Parallel()
				defer compared()
				f := newFixture(t, "main")
				write(t, f.inProject("personas/own.yaml"), ownPersona)
				write(t, f.inProject("teams/own.yaml"), ownTeam)
				write(t, f.inProject("capabilities/own.yaml"), "env: {}\n")
				f.mustOKIgnoringWarning(t, nameLock)
				r := f.exec(file.put(t, f, form.change)...)
				if form.err == "" {
					if r.code != 0 {
						t.Errorf("%+v, want exit 0", r)
					}
					return
				}
				if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, file.name+": ") ||
					!strings.Contains(r.stderr, form.err) {
					t.Errorf("%+v, want exit 1 and an error of %s with %q", r, file.name, form.err)
				}
			})
		}
	}
}

// TestEmptyLockFile checks each command that reads a lock file with nothing in it: the
// error says what to do, and the command works after that.
func TestEmptyLockFile(t *testing.T) {
	t.Parallel()
	commands := [][]string{
		{nameInit},
		{nameLock},
		{nameUpdate},
		{nameFetch},
		{nameValidate},
		{nameBuild},
		{nameExplain},
		{taskCmd, checkCmd, taskFolder},
	}
	core := testutil.FixtureCore(t)
	compared := testutil.CountCases(t, 8*3)
	for _, args := range commands {
		for name, text := range map[string]string{"empty": "", "comment": "# no lock\n", "null": "null\n"} {
			t.Run(strings.Join(args, " ")+"/"+name, func(t *testing.T) {
				t.Parallel()
				defer compared()
				f := emptyRepo(t, core)
				f.mustOK(t, nameInit)
				write(t, filepath.Join(f.root, taskFolder, fileTaskBrief), goodTaskBrief)
				lock := f.inProject("agent-team.lock")
				write(t, lock, text)
				before := tree(t, f.root)
				want := failure(lock + " has no settings: remove it, then run agent-team lock")
				if r := f.exec(args...); r != want {
					t.Errorf("%+v, want %+v", r, want)
				}
				if after := tree(t, f.root); !maps.Equal(after, before) {
					t.Errorf("the files are %v, want %v", after, before)
				}
				remove(t, lock)
				f.mustOK(t, nameLock)
				f.mustOK(t, args...)
			})
		}
	}
}
