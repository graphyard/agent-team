// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package session_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/session"
	"github.com/graphyard/agent-team/internal/testutil"
	"github.com/graphyard/agent-team/internal/version"
	corelib "github.com/graphyard/agent-team/library"
)

const (
	templateFolder = "task-templates"
	logFile        = "task-templates/log.md"
	statusFile     = "task-templates/status.md"
	templateMode   = 0o644
	hashPrefix     = "sha256:"
)

// manifestTemplate is the part of an entry of task_templates that the tests
// read.
type manifestTemplate struct {
	Name        string `json:"name"`
	Library     string `json:"library"`
	Path        string `json:"path"`
	Version     string `json:"version"`
	ContentHash string `json:"content_hash"`
}

// readTemplates returns the task_templates of the manifest of the session in
// dir, and whether the key is in the file.
func readTemplates(t *testing.T, dir string) ([]manifestTemplate, bool) {
	t.Helper()
	data, err := os.ReadFile(filepath.Clean(filepath.Join(dir, "manifest.json")))
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		TaskTemplates []manifestTemplate `json:"task_templates"`
	}
	err = json.Unmarshal(data, &m)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	err = json.Unmarshal(data, &raw)
	if err != nil {
		t.Fatal(err)
	}
	_, ok := raw["task_templates"]
	return m.TaskTemplates, ok
}

// coreTemplate returns the text of the template name of the core library.
func coreTemplate(t *testing.T, name string) string {
	t.Helper()
	data, err := fs.ReadFile(corelib.FS, templateFolder+"/"+name+".md")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// copyFolder returns the names of the files in machines/local/task-templates
// of the session in dir.
func copyFolder(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(dir, "machines", "local", templateFolder))
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.Name()
	}
	return names
}

// checkTemplateCopies checks that the hash of each entry of task_templates is
// the hash of its copy in the session folder dir, and returns the paths of the
// copies, relative to dir.
func checkTemplateCopies(t *testing.T, dir string, entries []manifestTemplate) []string {
	t.Helper()
	rels := make([]string, len(entries))
	for i, e := range entries {
		rels[i] = "machines/local/" + templateFolder + "/" + e.Name + ".md"
		content, err := os.ReadFile(filepath.Clean(filepath.Join(dir, filepath.FromSlash(rels[i]))))
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(content)
		if want := hashPrefix + hex.EncodeToString(sum[:]); e.ContentHash != want {
			t.Errorf("template %s: hash %s, want %s", e.Name, e.ContentHash, want)
		}
	}
	return rels
}

// extWithStatus returns a git repository of an extension library that holds
// the template status, with the URL and the commit of its main branch.
func extWithStatus(t *testing.T) (url, commit string) { //nolint:nonamedreturns // names document the results
	t.Helper()
	src := t.TempDir()
	writeFile(t, filepath.Join(src, "library.yaml"), "name: ext\nschema: 1\nversion: 1.0.0\n")
	writeFile(t, filepath.Join(src, statusFile), coreTemplate(t, "status")+"OWNER NOTES: <notes>\n")
	return testutil.GitRepo(t, src)
}

// TestBuildCopiesTemplates checks A4: the build copies each template in effect
// to machines/<machine>/task-templates/<name>.md with the mode 0644 and the
// bytes of the winning file.
func TestBuildCopiesTemplates(t *testing.T) {
	t.Parallel()
	const projectLog = "# Log\n\nA log of this project.\n"
	url, _ := extWithStatus(t)
	root := t.TempDir()
	p := newProject(t, root, []project.LibSpec{{Name: extName, Git: url, Ref: mainRef}},
		map[string]string{logFile: projectLog})
	dir := build(t, open(t, p, t.TempDir()), session.Options{ID: goldenID, Now: fixedNow})
	want := []string{
		"change-brief.md", "design.md", "findings.md", "log.md", "report.md", "review-brief.md", "review.md",
		"status.md",
		"task-brief.md", "verdict-brief.md", "verdict.md",
	}
	if got := copyFolder(t, dir); !slices.Equal(got, want) {
		t.Fatalf("copies %q, want %q", got, want)
	}
	for _, name := range want {
		path := filepath.Join(dir, "machines", "local", templateFolder, name)
		data, err := os.ReadFile(filepath.Clean(path))
		if err != nil {
			t.Fatal(err)
		}
		wantText := coreTemplate(t, strings.TrimSuffix(name, ".md"))
		switch name {
		case "log.md":
			wantText = projectLog
		case "status.md":
			wantText += "OWNER NOTES: <notes>\n"
		default:
		}
		if string(data) != wantText {
			t.Errorf("%s: the copy is not the file that wins", name)
		}
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != templateMode {
			t.Errorf("%s: mode %v, %v; want %v", name, info, err, fs.FileMode(templateMode))
		}
	}
}

// TestManifestTaskTemplates checks A4: task_templates lists the templates in
// effect, sorted by name, with the library, path, version and content hash of
// the file that won.
func TestManifestTaskTemplates(t *testing.T) {
	t.Parallel()
	url, commit := extWithStatus(t)
	p := newProject(t, t.TempDir(), []project.LibSpec{{Name: extName, Git: url, Ref: mainRef}},
		map[string]string{logFile: "# Log\n"})
	dir := build(t, open(t, p, t.TempDir()), session.Options{ID: goldenID, Now: fixedNow})
	got, _ := readTemplates(t, dir)
	const wantTemplates = 11
	if len(got) != wantTemplates {
		t.Fatalf("%d entries, want %d: %+v", len(got), wantTemplates, got)
	}
	if !slices.IsSortedFunc(got, func(a, b manifestTemplate) int { return strings.Compare(a.Name, b.Name) }) {
		t.Errorf("entries are not sorted by name: %+v", got)
	}
	for _, e := range got {
		data, err := os.ReadFile(filepath.Clean(filepath.Join(dir, "machines", "local", templateFolder, e.Name+".md")))
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(data)
		want := manifestTemplate{
			Name: e.Name, Library: "core", Path: templateFolder + "/" + e.Name + ".md", Version: version.Version,
			ContentHash: hashPrefix + hex.EncodeToString(sum[:]),
		}
		switch e.Name {
		case "log":
			want.Library, want.Version = "project", ""
		case "status":
			want.Library, want.Version = extName, commit
		default:
		}
		if e != want {
			t.Errorf("entry %s = %+v, want %+v", e.Name, e, want)
		}
	}
}

// TestManifestNoTemplates checks that a core library with no template gives an
// empty task_templates and no folder of copies.
func TestManifestNoTemplates(t *testing.T) {
	t.Parallel()
	core := testutil.FixtureCore(t)
	for name := range core {
		if strings.HasPrefix(name, templateFolder+"/") {
			delete(core, name)
		}
	}
	p := newProject(t, t.TempDir(), nil, nil)
	dir := build(t, openCore(t, p, t.TempDir(), core), session.Options{ID: goldenID, Now: fixedNow})
	got, present := readTemplates(t, dir)
	if !present || got == nil || len(got) != 0 {
		t.Errorf("task_templates = %v (present %v), want an empty list", got, present)
	}
	_, err := os.Stat(filepath.Join(dir, "machines", "local", templateFolder))
	if !os.IsNotExist(err) {
		t.Errorf("the folder of copies exists with no template: %v", err)
	}
}
