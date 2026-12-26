// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package project_test

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/schema"
	"github.com/graphyard/agent-team/internal/sources"
	"github.com/graphyard/agent-team/internal/testutil"
)

func writeFile(t *testing.T, p, content string) {
	t.Helper()
	err := os.MkdirAll(filepath.Dir(p), 0o750)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(p, []byte(content), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}

// libs returns a project.yaml that lists one library for each name.
func libs(names ...string) string {
	var b strings.Builder
	fmt.Fprint(&b, "libraries:\n")
	for _, n := range names {
		fmt.Fprintf(&b, "  - {name: %s, git: g, ref: r}\n", n)
	}
	return b.String()
}

func mkProject(t *testing.T, yaml string) *project.Project {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ".agent-team", "project.yaml"), yaml)
	p, err := project.Find(root)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

const (
	v030    = "0.3.0"
	secName = "security"
)

const sampleProject = `schema: 1
libraries:
  - name: security
    git: git@example.com:x/sec.git
    ref: v1
default_team: core:teams/default
`

func TestFindWalksUp(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ".agent-team", "project.yaml"), sampleProject)
	deep := filepath.Join(root, "a", "b")
	err := os.MkdirAll(deep, 0o750)
	if err != nil {
		t.Fatal(err)
	}
	p, err := project.Find(deep)
	if err != nil {
		t.Fatal(err)
	}
	if p.Root != root || p.Dir != filepath.Join(root, ".agent-team") {
		t.Errorf("Root=%q Dir=%q", p.Root, p.Dir)
	}
	want := []project.LibSpec{{Name: secName, Git: "git@example.com:x/sec.git", Ref: "v1"}}
	if !reflect.DeepEqual(p.Libraries, want) || p.DefaultTeam != "core:teams/default" {
		t.Errorf("got %+v", p)
	}
}

func TestTeamStateDir(t *testing.T) {
	t.Parallel()
	got := project.TeamStateDir(filepath.Join("p", project.DirName), "default")
	if want := filepath.Join("p", ".agent-team", "state", "default"); got != want {
		t.Errorf("TeamStateDir = %q, want %q", got, want)
	}
}

func TestFindMissing(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	_, err := project.Find(dir)
	want := "no .agent-team/project.yaml found from " + dir +
		": go to your project, or run agent-team init in the root of your git repository"
	if err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}

func TestFindInvalid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		yaml string
		is   error
		msg  string
	}{
		{"reserved core", libs("core"), project.ErrInvalidProject, "library name core is reserved"},
		{"reserved project", libs("project"), project.ErrInvalidProject, "library name project is reserved"},
		{"duplicate", libs("a", "a"), project.ErrInvalidProject, "library name a is duplicate"},
		{"bad pattern", libs("Bad"), schema.ErrInvalid, "/libraries/0/name"},
		{"unknown field", "extra: 1\n", schema.ErrInvalid, "project.yaml"},
		{"newer schema", "schema: 99\n", schema.ErrUnsupportedSchema, "schema 99"},
		{"not yaml", "a: [\n", nil, "project.yaml"},
		{"no settings", "# only a comment\n", nil, "project.yaml has no settings: write the line schema: 2 in it"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			writeFile(t, filepath.Join(root, ".agent-team", "project.yaml"), tc.yaml)
			_, err := project.Find(root)
			if err == nil {
				t.Fatal("want error")
			}
			if tc.is != nil && !errors.Is(err, tc.is) {
				t.Errorf("err = %v, want Is %v", err, tc.is)
			}
			if !strings.Contains(err.Error(), tc.msg) {
				t.Errorf("err = %q, want it to contain %q", err, tc.msg)
			}
		})
	}
}

func TestRebuiltFiles(t *testing.T) {
	t.Parallel()
	const first = "/rebuilt_files/0"
	compared := testutil.CountCases(t, 9)
	tests := []struct {
		name string
		yaml string
		want []string
		msg  string // the error holds it; empty means no error
	}{
		{"no key", "{}\n", nil, ""},
		{"an empty list", "rebuilt_files: []\n", nil, ""},
		{
			"a good list, in its order", "rebuilt_files: [\"bin/\", \"coverage*\", \"!bin/keep\"]\n",
			[]string{"bin/", "coverage*", "!bin/keep"},
			"",
		},
		{"a # that is not first", "rebuilt_files: [\"a#b\"]\n", []string{"a#b"}, ""},
		{"an empty pattern", "rebuilt_files: [\"\"]\n", nil, first},
		{"a line end", "rebuilt_files: [\"bin/\\n*\"]\n", nil, first},
		{"a comment of git", "rebuilt_files: [\"bin/\", \"#bin/\"]\n", nil, "/rebuilt_files/1"},
		{"a number", "rebuilt_files: [1]\n", nil, first},
		{"no list", "rebuilt_files: bin/\n", nil, "/rebuilt_files"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			root := t.TempDir()
			writeFile(t, filepath.Join(root, ".agent-team", "project.yaml"), tc.yaml)
			p, err := project.Find(root)
			if tc.msg != "" {
				if !errors.Is(err, schema.ErrInvalid) || !strings.Contains(err.Error(), tc.msg) {
					t.Errorf("err = %v, want an ErrInvalid that holds %q", err, tc.msg)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(p.RebuiltFiles, tc.want) {
				t.Errorf("RebuiltFiles = %q, want %q", p.RebuiltFiles, tc.want)
			}
		})
	}
}

func TestReservedLibraryName(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ".agent-team", "project.yaml"), "libraries:\n  - {name: core, git: g, ref: r}\n")
	_, err := project.Find(root)
	var ne *project.LibraryNameError
	if !errors.As(err, &ne) || ne.Name != "core" || ne.Reason != "reserved" {
		t.Errorf("err = %v", err)
	}
}

func TestReservedSourceName(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ".agent-team", "project.yaml"), "libraries:\n  - {name: source, git: g, ref: r}\n")
	_, err := project.Find(root)
	var ne *project.LibraryNameError
	if !errors.Is(err, project.ErrInvalidProject) || !errors.As(err, &ne) || ne.Name != "source" ||
		ne.Reason != "reserved" || !strings.HasSuffix(err.Error(), "project.yaml: library name source is reserved") {
		t.Errorf("err = %v", err)
	}
}

func TestLockRoundTrip(t *testing.T) {
	t.Parallel()
	p := mkProject(t, sampleProject)
	commit := strings.Repeat("a", 40)
	in := &project.Lock{
		Core: project.CoreLock{Version: v030, ContentHash: "abc"},
		Libraries: []project.LockedLib{
			{Name: "zeta", Git: "g2", Ref: "main", Kind: "branch", Commit: commit},
			{Name: "alpha", Git: "g1", Ref: "v1", Kind: "tag", Commit: commit},
		},
	}
	err := project.WriteLock(p, in)
	if err != nil {
		t.Fatal(err)
	}
	if in.Libraries[0].Name != "zeta" {
		t.Error("WriteLock changed its input")
	}
	data, err := os.ReadFile(filepath.Join(p.Dir, "agent-team.lock"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(data), "schema: 2\n") {
		t.Errorf("file starts %q", data)
	}
	if bytes.Index(data, []byte("alpha")) > bytes.Index(data, []byte("zeta")) {
		t.Error("libraries not sorted by name")
	}
	got, err := project.ReadLock(p)
	if err != nil {
		t.Fatal(err)
	}
	want := &project.Lock{Core: in.Core, Libraries: []project.LockedLib{in.Libraries[1], in.Libraries[0]}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	entries, err := os.ReadDir(p.Dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.Contains(e.Name(), ".tmp-") {
			t.Errorf("temp file left: %s", e.Name())
		}
	}
	e, ok := got.Entry("zeta")
	if !ok || e.Ref != "main" {
		t.Errorf("Entry = %+v, %v", e, ok)
	}
	_, ok = got.Entry("nope")
	if ok {
		t.Error("Entry found a missing library")
	}
}

func TestReadLockMissing(t *testing.T) {
	t.Parallel()
	p := mkProject(t, sampleProject)
	_, err := project.ReadLock(p)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("err = %v, want Is ErrNotExist", err)
	}
	if err == nil || !strings.HasPrefix(err.Error(), "no agent-team.lock; run agent-team lock") {
		t.Errorf("err = %v", err)
	}
}

const badCommit = `schema: 1
core: {version: v, content_hash: h}
libraries:
  - {name: a, git: g, ref: r, kind: tag, commit: xyz}
`

func TestReadLockInvalid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		yaml string
		is   error
		msg  string
	}{
		{"bad commit", badCommit, schema.ErrInvalid, "/libraries/0/commit"},
		{"newer schema", "schema: 3\n", schema.ErrUnsupportedSchema, "schema 3"},
		{"no settings", "# only a comment\n", nil, " has no settings: remove it, then run agent-team lock"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := mkProject(t, sampleProject)
			writeFile(t, filepath.Join(p.Dir, "agent-team.lock"), tc.yaml)
			_, err := project.ReadLock(p)
			if err == nil || !strings.Contains(err.Error(), tc.msg) || (tc.is != nil && !errors.Is(err, tc.is)) {
				t.Errorf("err = %v, want Is %v and %q", err, tc.is, tc.msg)
			}
		})
	}
}

func TestNilArguments(t *testing.T) {
	t.Parallel()
	p := mkProject(t, sampleProject)
	var l *project.Lock
	_, rerr := project.ReadLock(nil)
	errs := map[string]error{
		"ReadLock nil":           rerr,
		"WriteLock nil project":  project.WriteLock(nil, &project.Lock{}),
		"WriteLock nil lock":     project.WriteLock(p, nil),
		"WriteGitignore nil":     project.WriteGitignore(nil),
		"WriteGitignore zero":    project.WriteGitignore(&project.Project{}),
		"CheckCurrent nil lock":  l.CheckCurrent(p, "v", "h", nil),
		"CheckCurrent nil proj.": (&project.Lock{}).CheckCurrent(nil, "v", "h", nil),
	}
	for name, err := range errs {
		if !errors.Is(err, project.ErrNilArgument) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	_, ok := l.Entry("a")
	if ok {
		t.Error("nil Entry")
	}
}

func TestTypedErrors(t *testing.T) {
	t.Parallel()
	p := mkProject(t, sampleProject)
	l := &project.Lock{Core: project.CoreLock{Version: v030, ContentHash: "old"}}
	var ce *project.CoreChangedError
	err := l.CheckCurrent(p, "0.4.0", "new", nil)
	if !errors.Is(err, project.ErrCoreChanged) || !errors.As(err, &ce) || ce.Locked != v030 || ce.Current != "0.4.0" {
		t.Errorf("err = %v", err)
	}
	l.Core.ContentHash = "new"
	var pe *project.StaleLockError
	err = l.CheckCurrent(p, "0.4.0", "new", nil)
	if !errors.Is(err, project.ErrStaleLock) || !errors.As(err, &pe) || pe.Library != secName {
		t.Errorf("err = %v", err)
	}
	_, err = project.Find(t.TempDir())
	if !errors.Is(err, project.ErrNoProject) {
		t.Errorf("err = %v", err)
	}
	_, err = project.ReadLock(p)
	if !errors.Is(err, project.ErrNoLock) {
		t.Errorf("err = %v", err)
	}
	var nilCE *project.CoreChangedError
	var nilPE *project.StaleLockError
	var nilLN *project.LibraryNameError
	var nilNR *project.NotRegularError
	if (&project.StaleLockError{Source: "x", Kind: "bogus"}).Error() != project.ErrStaleLock.Error() {
		t.Error("unknown kind")
	}
	if nilCE.Error() == "" || nilPE.Error() == "" || nilLN.Error() == "" || nilNR.Error() == "" {
		t.Error("nil receiver message is empty")
	}
}

func TestWriteLockBadDir(t *testing.T) {
	t.Parallel()
	p := &project.Project{Dir: filepath.Join(t.TempDir(), "missing")}
	err := project.WriteLock(p, &project.Lock{})
	if err == nil {
		t.Error("want error")
	}
}

func TestCheckCurrentCoreChanged(t *testing.T) {
	t.Parallel()
	p := mkProject(t, sampleProject)
	l := &project.Lock{Core: project.CoreLock{Version: v030, ContentHash: "old"}}
	err := l.CheckCurrent(p, "0.4.0", "sha256:0123456789", nil)
	want := "the built-in library changed: the lock file has 0.3.0 (old), this agent-team has 0.4.0 (01234567). " +
		"Run agent-team lock to accept it"
	if err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}

func TestCheckCurrentProjectChanged(t *testing.T) {
	t.Parallel()
	locked := project.LockedLib{
		Name: secName, Git: "git@example.com:x/sec.git", Ref: "v1",
		Kind: "tag", Commit: strings.Repeat("a", 40),
	}
	tests := []struct {
		name string
		yaml string
		lock []project.LockedLib
		ok   bool
	}{
		{"same", sampleProject, []project.LockedLib{locked}, true},
		{"ref changed", strings.Replace(sampleProject, "ref: v1", "ref: v2", 1), []project.LockedLib{locked}, false},
		{"git changed", strings.Replace(sampleProject, "sec.git", "other.git", 1), []project.LockedLib{locked}, false},
		{"missing from lock", sampleProject, nil, false},
		{"extra in lock is fine", "schema: 1\n", []project.LockedLib{locked}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := mkProject(t, tc.yaml)
			l := &project.Lock{Core: project.CoreLock{Version: v030, ContentHash: "h"}, Libraries: tc.lock}
			err := l.CheckCurrent(p, v030, "h", nil)
			if tc.ok {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			want := "project.yaml changed since agent-team.lock was written (security); run agent-team lock"
			if err == nil || err.Error() != want {
				t.Errorf("err = %v, want %q", err, want)
			}
		})
	}
}

// TestPassEnv checks that the names are sorted, and that a name that would pass
// a login or that agent-team sets is refused with the file, the name and the
// reason.
func TestPassEnv(t *testing.T) {
	t.Parallel()
	p := mkProject(t, "pass_env: [SSH_AUTH_SOCK, HTTPS_PROXY]\n")
	if !slices.Equal(p.PassEnv, []string{"HTTPS_PROXY", "SSH_AUTH_SOCK"}) {
		t.Errorf("PassEnv = %q, want the two names, sorted", p.PassEnv)
	}
	compared := testutil.CountCases(t, 2)
	for name, reason := range map[string]string{"AI_AGENT": "a login or a setting", "XDG_STATE_HOME": "sets it"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			root := t.TempDir()
			file := filepath.Join(root, project.DirName, "project.yaml")
			writeFile(t, file, "pass_env: ["+name+"]\n")
			_, err := project.Find(root)
			if !errors.Is(err, project.ErrInvalidProject) ||
				!strings.Contains(err.Error(), file+": pass_env has "+name) || !strings.Contains(err.Error(), reason) {
				t.Errorf("Find = %v, want the file, %s and %q", err, name, reason)
			}
		})
	}
}

func TestProjectPins(t *testing.T) {
	t.Parallel()
	p := mkProject(t, "schema: 2\nsources:\n  x: {ref: v1}\n  y: {ref: "+strings.Repeat("a", 40)+"}\n")
	if p.Pins["x"] != "v1" || p.Pins["y"] != strings.Repeat("a", 40) || len(p.Pins) != 2 {
		t.Errorf("pins %v", p.Pins)
	}
	if q := mkProject(t, sampleProject); q.Pins != nil {
		t.Errorf("schema 1 pins %v", q.Pins)
	}
	for name, yaml := range map[string]string{
		"pin without ref": "schema: 2\nsources:\n  x: {}\n",
		"schema 1":        "schema: 1\nsources:\n  x: {ref: v1}\n",
		"no schema":       "sources:\n  x: {ref: v1}\n",
	} {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, ".agent-team", "project.yaml"), yaml)
		_, err := project.Find(root)
		if !errors.Is(err, schema.ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestLockSourcesRoundTrip(t *testing.T) {
	t.Parallel()
	p := mkProject(t, sampleProject)
	te := project.LockedSource{
		Name: "tokeneconomizer", Kind: sources.KindGit, URL: "u2", Track: sources.TrackBranch,
		Commit: strings.Repeat("b", 40), Recipe: strings.Repeat("c", 64),
	}
	cg := project.LockedSource{
		Name: "codegraph", Kind: sources.KindRelease, URL: "u1", Track: sources.TrackReleases,
		Version: "v1.6.7", Pinned: true, Recipe: strings.Repeat("f", 64),
		Assets: map[string]string{"linux/amd64": strings.Repeat("d", 64), "darwin/arm64": strings.Repeat("e", 64)},
	}
	pe := project.LockedSource{
		Name: "plain-english", Kind: sources.KindGit, URL: "u3", Track: sources.TrackReleases,
		Version: "v0.6.1", Commit: strings.Repeat("a", 40),
	}
	in := &project.Lock{
		Core:    project.CoreLock{Version: v030, ContentHash: "h"},
		Sources: []project.LockedSource{te, cg, pe},
	}
	err := project.WriteLock(p, in)
	if err != nil {
		t.Fatal(err)
	}
	if in.Sources[0].Name != "tokeneconomizer" {
		t.Error("WriteLock changed its input")
	}
	got, err := project.ReadLock(p)
	if err != nil {
		t.Fatal(err)
	}
	want := []project.LockedSource{cg, pe, te}
	if !reflect.DeepEqual(got.Sources, want) {
		t.Errorf("got %+v\nwant %+v", got.Sources, want)
	}
	s, ok := got.Source("codegraph")
	if !ok || !s.Pinned || s.Recipe != cg.Recipe {
		t.Errorf("Source: %+v %v", s, ok)
	}
	if _, ok := got.Source("nope"); ok {
		t.Error("found an unknown source")
	}
	s.Assets["linux/amd64"] = "changed"
	if again, _ := got.Source("codegraph"); again.Assets["linux/amd64"] != cg.Assets["linux/amd64"] {
		t.Error("Source returned the map of the lock")
	}
	data, err := os.ReadFile(filepath.Join(p.Dir, "agent-team.lock"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(data), "track:"); n != 1 || !strings.Contains(string(data), "track: branch") {
		t.Errorf("want track written once, for the branch source:\n%s", data)
	}
	var nilLock *project.Lock
	if _, ok := nilLock.Source("x"); ok {
		t.Error("nil lock has a source")
	}
}

func TestLockSchema1(t *testing.T) {
	t.Parallel()
	p := mkProject(t, sampleProject)
	writeFile(t, filepath.Join(p.Dir, "agent-team.lock"), `schema: 1
core: {version: 0.3.0, content_hash: h}
libraries:
  - {name: security, git: g, ref: v1, kind: tag, commit: `+strings.Repeat("a", 40)+`}
`)
	l, err := project.ReadLock(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Sources) != 0 || len(l.Libraries) != 1 {
		t.Errorf("got %+v", l)
	}
}

func TestLockSourcesInvalid(t *testing.T) {
	t.Parallel()
	const lockHead = "schema: 2\ncore: {version: 0.3.0, content_hash: h}\nsources:\n"
	c40, h64 := strings.Repeat("a", 40), strings.Repeat("b", 64)
	assets := "    assets: {linux/amd64: " + h64 + "}\n"
	cases := map[string]string{
		"git without commit":           "  - name: x\n    git: g\n    version: v1.0.0\n",
		"releases git without version": "  - name: x\n    git: g\n    commit: " + c40 + "\n",
		"release without version":      "  - name: x\n    release: r\n" + assets,
		"release without assets":       "  - name: x\n    release: r\n    version: v1.0.0\n",
		"release on branch w/o assets": "  - name: x\n    release: r\n    track: branch\n    commit: " + c40 + "\n",
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := mkProject(t, sampleProject)
			writeFile(t, filepath.Join(p.Dir, "agent-team.lock"), lockHead+src)
			_, err := project.ReadLock(p)
			if !errors.Is(err, schema.ErrInvalid) {
				t.Errorf("got %v", err)
			}
		})
	}
	t.Run("schema 1", func(t *testing.T) {
		t.Parallel()
		p := mkProject(t, sampleProject)
		writeFile(t, filepath.Join(p.Dir, "agent-team.lock"),
			strings.Replace(lockHead, "schema: 2", "schema: 1", 1)+
				"  - name: x\n    git: g\n    version: v1.0.0\n    commit: "+c40+"\n")
		_, err := project.ReadLock(p)
		if !errors.Is(err, schema.ErrInvalid) {
			t.Errorf("got %v", err)
		}
	})
	t.Run("branch git needs only a commit", func(t *testing.T) {
		t.Parallel()
		p := mkProject(t, sampleProject)
		writeFile(t, filepath.Join(p.Dir, "agent-team.lock"),
			lockHead+"  - name: x\n    git: g\n    track: branch\n    commit: "+c40+"\n")
		_, err := project.ReadLock(p)
		if err != nil {
			t.Errorf("got %v", err)
		}
	})
}

const (
	srcTool = "tool"
	schema2 = "schema: 2\n"
)

func TestCheckCurrentSources(t *testing.T) {
	t.Parallel()
	commit := strings.Repeat("c", 40)
	tool := project.LockedSource{Name: srcTool, Version: "v1.0.0", Commit: commit, Recipe: "r1"}
	pinned := tool
	pinned.Pinned = true
	const pin = "schema: 2\nsources:\n  tool: {ref: v1.0.0}\n"
	const (
		changed   = "project.yaml changed since agent-team.lock was written (tool); run agent-team lock"
		declared  = "tool: its declaration in the built-in library changed; run agent-team lock"
		notLocked = "tool: not in the lock file; run agent-team lock"
	)
	tests := []struct {
		name    string
		yaml    string
		lock    []project.LockedSource
		recipes map[string]string
		stale   string
		kind    project.StaleKind
		msg     string
	}{
		{"same", schema2, []project.LockedSource{tool}, map[string]string{srcTool: "r1"}, "", "", ""},
		{"same pin", pin, []project.LockedSource{pinned}, map[string]string{srcTool: "r1"}, "", "", ""},
		{
			"commit pin", "schema: 2\nsources:\n  tool: {ref: " + commit + "}\n",
			[]project.LockedSource{pinned},
			map[string]string{srcTool: "r1"},
			"", "", "",
		},
		{
			"recipe differs", schema2,
			[]project.LockedSource{tool},
			map[string]string{srcTool: "r2"},
			srcTool, project.StaleRecipe, declared,
		},
		{
			"source not locked", schema2, nil,
			map[string]string{srcTool: "r1"},
			srcTool, project.StaleNotLocked, notLocked,
		},
		{"pin added", pin, []project.LockedSource{tool}, map[string]string{srcTool: "r1"}, srcTool, "", changed},
		{
			"pin changed", "schema: 2\nsources:\n  tool: {ref: v1.1.0}\n",
			[]project.LockedSource{pinned},
			map[string]string{srcTool: "r1"},
			srcTool, "", changed,
		},
		{
			"pin removed", schema2,
			[]project.LockedSource{pinned},
			map[string]string{srcTool: "r1"},
			srcTool, "", changed,
		},
		{
			"pin of a source not locked", "schema: 2\nsources:\n  other: {ref: v1.0.0}\n", nil, nil, "other", "",
			"project.yaml changed since agent-team.lock was written (other); run agent-team lock",
		},
		{"extra in lock is fine", schema2, []project.LockedSource{tool}, nil, "", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := mkProject(t, tc.yaml)
			l := &project.Lock{Core: project.CoreLock{Version: v030, ContentHash: "h"}, Sources: tc.lock}
			err := l.CheckCurrent(p, v030, "h", tc.recipes)
			if tc.stale == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			var se *project.StaleLockError
			if !errors.Is(err, project.ErrStaleLock) || !errors.As(err, &se) || se.Source != tc.stale ||
				se.Kind != tc.kind {
				t.Fatalf("err = %v", err)
			}
			if err.Error() != tc.msg {
				t.Errorf("message %q, want %q", err, tc.msg)
			}
		})
	}
}
