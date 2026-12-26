// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	manifestName = "manifest.json"
	buildTime    = "build_time"
	// mineLine is the end of the line of the session "mine", which runs.
	mineLine = "/mine' (team default, built 2026-01-02 10:00:00 UTC, runs)\n"
	// refusedTitle stands before the folders that start refuses.
	refusedTitle = "start refuses these folders:\n"
)

// listTitle returns the line before the sessions of the project root.
func listTitle(root string) string { return "sessions of " + root + ", the newest last:\n" }

// sessions returns the folder of the sessions of b.
func (b *builtTeam) sessions() string { return filepath.Dir(b.dir) }

// change sets the values of the manifest of the session folder dir. The value
// nil takes a key out.
func (*builtTeam) change(t *testing.T, dir string, values map[string]any) {
	t.Helper()
	file := filepath.Join(dir, manifestName)
	var manifest map[string]any
	err := json.Unmarshal([]byte(readFile(t, file)), &manifest)
	if err != nil {
		t.Fatal(err)
	}
	for key, value := range values {
		manifest[key] = value
		if value == nil {
			delete(manifest, key)
		}
	}
	data, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	write(t, file, string(data))
}

// add makes the session id with the build time built from the session of b.
func (b *builtTeam) add(t *testing.T, id string, built any) {
	t.Helper()
	dir := filepath.Join(b.sessions(), id)
	testutil.CopyTree(t, b.dir, dir)
	b.change(t, dir, map[string]any{"session_id": id, "session_dir": dir, buildTime: built})
}

// listedTeam returns the session "mine", which runs, with a fixed build time.
func listedTeam(t *testing.T, vars ...string) *builtTeam {
	t.Helper()
	b := builtSession(t, vars...)
	b.change(t, b.dir, map[string]any{buildTime: "2026-01-02T10:00:00Z"})
	return b
}

// listing returns the result of start with no folder: the lines and the usage
// line on stderr.
func listing(t *testing.T, lines string) result {
	t.Helper()
	return result{2, "", "agent-team start: give one session folder\n" + lines + usageOf(t, nameStart)}
}

// marks returns a folder with the programs hc and claude. Each one makes the file
// <program>.ran next to it.
func marks(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"hc", "claude"} {
		err := os.Symlink(testutil.Testdata(t, "marks", "program"), filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// TestStartLists checks the list of start with no folder: from each folder of the
// project, the newest build stands last, whatever its name is, and no program runs.
func TestStartLists(t *testing.T) {
	t.Parallel()
	programs := marks(t)
	b := listedTeam(t, "PATH="+programs, "HOME=/none", "CLAUDE_CODE_OAUTH_TOKEN=QWERTZUIOPYXCVBNMLKJ")
	b.add(t, "alpha", "2026-01-03T10:00:00Z")
	b.add(t, "zulu", "2026-01-01T10:00:00Z")
	write(t, filepath.Join(b.sessions(), "broken", manifestName), "x")
	write(t, filepath.Join(b.root, "docs", "x"), "")
	link := filepath.Join(t.TempDir(), "it's here")
	err := os.Symlink(b.root, link)
	if err != nil {
		t.Fatal(err)
	}
	compared := testutil.CountCases(t, 3)
	for from, root := range map[string]string{
		b.root: b.root, filepath.Join(b.root, "docs"): b.root, link: link,
	} {
		// The form of a shell word is written out: a quote ends the word.
		word := "'" + strings.ReplaceAll(root, "it's", `it'\''s`) + "/.agent-team/sessions"
		want := listing(t, refusedTitle+
			root+"/.agent-team/sessions/broken/manifest.json: invalid character 'x' looking for beginning of value\n"+
			listTitle(root)+
			word+"/zulu' (team default, built 2026-01-01 10:00:00 UTC)\n"+
			word+mineLine+
			word+"/alpha' (team default, built 2026-01-03 10:00:00 UTC)\n")
		r := b.from(from)(nameStart)
		if r != want {
			t.Errorf("from %s: %+v\nwant %+v", from, r, want)
		}
		compared()
	}
	for _, name := range []string{"hc.ran", "claude.ran"} {
		wantAbsent(t, filepath.Join(programs, name))
	}
	// The control: the two programs leave a mark when a command runs them.
	b.exec(nameStart, filepath.Join(b.sessions(), "alpha"))
	readFile(t, filepath.Join(programs, "claude.ran"))
	write(t, filepath.Join(b.dir, "run.json"), runRecord)
	b.exec(nameHC, mySession, dashes, "ls")
	readFile(t, filepath.Join(programs, "hc.ran"))
}

// TestStartListsEntry checks what the list says about one more entry of the folder
// sessions, next to the session "mine".
func TestStartListsEntry(t *testing.T) {
	t.Parallel()
	// Each case makes the entry file, and returns its lines, or "" for an entry that
	// the list leaves out.
	compared := testutil.CountCases(t, 8)
	for name, prepare := range map[string]func(t *testing.T, b *builtTeam, file string) string{
		"notes.txt": func(t *testing.T, _ *builtTeam, file string) string {
			t.Helper()
			write(t, file, "x")
			return ""
		},
		".tmp-new-1": func(t *testing.T, _ *builtTeam, file string) string {
			t.Helper()
			write(t, filepath.Join(file, "x"), "")
			return ""
		},
		"link": func(t *testing.T, b *builtTeam, file string) string {
			t.Helper()
			err := os.Symlink(b.dir, file)
			if err != nil {
				t.Fatal(err)
			}
			return refusedTitle + file + " is not a session folder\n"
		},
		"no-manifest": func(t *testing.T, _ *builtTeam, file string) string {
			t.Helper()
			write(t, filepath.Join(file, "x"), "")
			return refusedTitle + "read session: open " + file + "/manifest.json: no such file or directory\n"
		},
		"broken": func(t *testing.T, _ *builtTeam, file string) string {
			t.Helper()
			write(t, filepath.Join(file, manifestName), "")
			return refusedTitle + file + "/manifest.json: unexpected end of JSON input\n"
		},
		"older": func(t *testing.T, b *builtTeam, file string) string {
			t.Helper()
			b.add(t, "older", nil)
			b.change(t, file, map[string]any{"pass_env": nil})
			return "1 session of an older agent-team needs a new build\n"
		},
		"copied": func(t *testing.T, b *builtTeam, file string) string {
			t.Helper()
			testutil.CopyTree(t, b.dir, file)
			return refusedTitle + file + ": the folder was moved or copied from " + b.dir + ": build again\n"
		},
		"moved": func(t *testing.T, b *builtTeam, file string) string {
			t.Helper()
			b.add(t, "gone", nil)
			from := filepath.Join(b.sessions(), "gone")
			err := os.Rename(from, file)
			if err != nil {
				t.Fatal(err)
			}
			return refusedTitle + file + ": the folder was moved or copied from " + from + ": build again\n"
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			b := listedTeam(t)
			lines := prepare(t, b, filepath.Join(b.sessions(), name))
			want := listing(t, lines+listTitle(b.root)+"'"+b.sessions()+mineLine)
			if r := b.exec(nameStart); r != want {
				t.Errorf("%+v\nwant %+v", r, want)
			}
		})
	}
}

// TestStartListsNone checks a project with no session to start: the text names the
// command that makes one, unless the folder of the sessions cannot be read.
func TestStartListsNone(t *testing.T) {
	t.Parallel()
	away := func(t *testing.T, b *builtTeam) {
		t.Helper()
		err := os.Rename(b.sessions(), filepath.Join(b.root, "away"))
		if err != nil {
			t.Fatal(err)
		}
	}
	none := func(b *builtTeam) string {
		return "no session of " + b.root + " to start. Make one: agent-team build\n"
	}
	unreadable := func(b *builtTeam, reason string) result {
		return failure("read the sessions: open " + b.sessions() + ": " + reason)
	}
	compared := testutil.CountCases(t, 5)
	for name, prepare := range map[string]func(t *testing.T, b *builtTeam) result{
		"no folder of sessions": func(t *testing.T, b *builtTeam) result {
			t.Helper()
			away(t, b)
			return listing(t, none(b))
		},
		"empty": func(t *testing.T, b *builtTeam) result {
			t.Helper()
			away(t, b)
			err := os.Mkdir(b.sessions(), dirPerm)
			if err != nil {
				t.Fatal(err)
			}
			return listing(t, none(b))
		},
		"only refused": func(t *testing.T, b *builtTeam) result {
			t.Helper()
			write(t, filepath.Join(b.dir, manifestName), "")
			return listing(t, refusedTitle+b.dir+
				"/manifest.json: unexpected end of JSON input\n"+none(b))
		},
		"a file": func(t *testing.T, b *builtTeam) result {
			t.Helper()
			away(t, b)
			write(t, b.sessions(), "")
			return unreadable(b, "not a directory")
		},
		"not readable": func(t *testing.T, b *builtTeam) result {
			t.Helper()
			skipRoot(t)
			chmod(t, b.sessions(), 0, fs.FileMode(dirPerm))
			return unreadable(b, "permission denied")
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			b := listedTeam(t)
			want := prepare(t, b)
			if r := b.from(b.root)(nameStart); r != want {
				t.Errorf("%+v\nwant %+v", r, want)
			}
		})
	}
}

// TestStartListsNoTime checks a session with no build time in its manifest.
func TestStartListsNoTime(t *testing.T) {
	t.Parallel()
	b := listedTeam(t)
	b.add(t, "old", nil)
	want := listing(t, listTitle(b.root)+"'"+
		b.sessions()+"/old' (team default, build time not known)\n'"+b.sessions()+mineLine)
	if r := b.exec(nameStart); r != want {
		t.Errorf("%+v\nwant %+v", r, want)
	}
}

// TestStartListNeedsProject checks that start and stop with no folder give the same
// error outside a project.
func TestStartListNeedsProject(t *testing.T) {
	t.Parallel()
	exec := fixture{root: t.TempDir()}.exec
	r, stop := exec(nameStart), exec(nameStop)
	if r != stop || r.code != 1 || !strings.Contains(r.stderr, project.DirName) {
		t.Errorf("start: %+v\nstop: %+v\nwant the same error that names %s", r, stop, project.DirName)
	}
}

// TestStartArguments checks the arguments that ask for the list: an empty name
// too, as "$dir" gives it in a new shell, and with each flag. Two folders are an
// error with no list.
func TestStartArguments(t *testing.T) {
	t.Parallel()
	b := listedTeam(t)
	task := filepath.Join(b.root, "task.md")
	write(t, task, "Do it.")
	list := listing(t, listTitle(b.root)+"'"+b.sessions()+mineLine)
	compared := testutil.CountCases(t, 7)
	for _, c := range []struct {
		args []string
		want result
	}{
		{nil, list},
		{[]string{""}, list},
		{[]string{dashes, ""}, list},
		{[]string{taskFlag, task}, list},
		{[]string{taskFlag, task, ""}, list},
		{[]string{"", ""}, listing(t, "")},
		{[]string{"a", "b"}, listing(t, "")},
	} {
		if r := b.exec(append([]string{nameStart}, c.args...)...); r != c.want {
			t.Errorf("start %q: %+v\nwant %+v", c.args, r, c.want)
		}
		compared()
	}
}

// TestStartEmptyNameInSession checks that an empty name does not start the session
// of the working folder.
// It is not parallel, because it changes the working folder of the process.
func TestStartEmptyNameInSession(t *testing.T) {
	programs := marks(t)
	b := listedTeam(t, "PATH="+programs, "HOME=/none", "CLAUDE_CODE_OAUTH_TOKEN=QWERTZUIOPYXCVBNMLKJ")
	remove(t, filepath.Join(b.proc, "5", "cmdline"))
	t.Chdir(b.dir)
	exec := b.from("")
	want := listing(t, listTitle(b.root)+"'"+b.sessions()+strings.Replace(mineLine, ", runs", "", 1))
	if r := exec(nameStart, ""); r != want {
		t.Errorf("%+v\nwant %+v", r, want)
	}
	wantAbsent(t, filepath.Join(programs, "claude.ran"))
	// The control: the session of this folder can start.
	exec(nameStart, b.dir)
	readFile(t, filepath.Join(programs, "claude.ran"))
}
