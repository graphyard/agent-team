// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package library_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	corelib "github.com/graphyard/agent-team/library"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/schema"
	"github.com/graphyard/agent-team/internal/testutil"
	"github.com/graphyard/agent-team/internal/version"
)

func write(t *testing.T, p, content string) {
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

func mkLib(t *testing.T, name string, files ...string) *library.Library {
	t.Helper()
	root := t.TempDir()
	write(t, filepath.Join(root, "library.yaml"), "name: "+name+"\nschema: 1\n")
	for _, f := range files {
		write(t, filepath.Join(root, f), "x\n")
	}
	l, err := library.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func mustSet(t *testing.T, libs ...*library.Library) *library.Set {
	t.Helper()
	s, err := library.NewSet(libs...)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

const (
	coreLib  = "core"
	personaX = "personas/x"
	secLib   = "sec"
)

func TestParseRef(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in, def string
		want    library.Ref
		wantErr bool
	}{
		{"core:" + personaX, "", library.Ref{Lib: "core", Path: personaX}, false},
		{personaX, secLib, library.Ref{Lib: secLib, Path: personaX}, false},
		{"/abs", secLib, library.Ref{}, true},
		{"a:../x", "", library.Ref{}, true},
		{"a:x/../y", "", library.Ref{}, true},
		{"a:", "", library.Ref{}, true},
		{"a:x//y", "", library.Ref{}, true},
		{"x", "", library.Ref{}, true},
		{"", secLib, library.Ref{}, true},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			t.Parallel()
			got, err := library.ParseRef(tc.in, tc.def)
			if tc.wantErr {
				if !errors.Is(err, library.ErrInvalidRef) {
					t.Fatalf("err = %v, want ErrInvalidRef", err)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("got %v, %v; want %v", got, err, tc.want)
			}
			if got.Lib != "" && got.String() != got.Lib+":"+got.Path {
				t.Fatalf("String = %q", got.String())
			}
		})
	}
}

func TestIncludePathRules(t *testing.T) {
	t.Parallel()
	a := mkLib(t, "a", "personas/p.yaml", "fragments/x.md", "personas/loc.md")
	b := mkLib(t, "b", "fragments/y.md")
	set, err := library.NewSet(a, b)
	if err != nil {
		t.Fatal(err)
	}
	pers := filepath.Join(a.Root, "personas")
	tests := []struct{ name, spec, dir, want string }{
		{"dot-relative", "./loc.md", filepath.Join(a.Root, "personas"), filepath.Join(a.Root, "personas", "loc.md")},
		{"dotdot-relative", "../fragments/x.md", pers, filepath.Join(a.Root, "fragments", "x.md")},
		{"bare", fragmentX, filepath.Join(a.Root, "personas"), filepath.Join(a.Root, "fragments", "x.md")},
		{"qualified", qualifiedSpec, pers, filepath.Join(b.Root, "fragments", "y.md")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := library.IncludePath(tc.spec, tc.dir, a, set)
			if err != nil || got != tc.want {
				t.Fatalf("got %q, %v; want %q", got, err, tc.want)
			}
		})
	}
	t.Run("session", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		write(t, filepath.Join(dir, "notes", "n.md"), "n")
		got, err := library.IncludePath("notes/n.md", dir, nil, set)
		if err != nil || got != filepath.Join(dir, "notes", "n.md") {
			t.Fatalf("got %q, %v", got, err)
		}
	})
}

const qualifiedSpec = "b:fragments/y.md"

func TestIncludeFile(t *testing.T) {
	t.Parallel()
	a := mkLib(t, "a", "personas/p.yaml", "fragments/x.md")
	b := mkLib(t, "b", "fragments/y.md")
	set := mustSet(t, a, b)
	pers := filepath.Join(a.Root, "personas")
	tests := []struct {
		name, spec string
		lib        *library.Library
		want       *library.Library
		wantPath   string
	}{
		{"bare", "fragments/x.md", a, a, filepath.Join(a.Root, "fragments", "x.md")},
		{"dot", "./p.yaml", a, a, filepath.Join(pers, "p.yaml")},
		{"qualified", qualifiedSpec, a, b, filepath.Join(b.Root, "fragments", "y.md")},
		{"qualified-nil-lib", qualifiedSpec, nil, b, filepath.Join(b.Root, "fragments", "y.md")},
		{"dot-nil-lib", "./p.yaml", nil, nil, filepath.Join(pers, "p.yaml")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, lib, err := library.IncludeFile(tc.spec, pers, tc.lib, set)
			if err != nil || got != tc.wantPath || lib != tc.want {
				t.Fatalf("got %q, %v, %v; want %q, %v", got, lib, err, tc.wantPath, tc.want)
			}
		})
	}
	t.Run("outside", func(t *testing.T) {
		t.Parallel()
		got, lib, err := library.IncludeFile("../../x.md", pers, a, set)
		if _, ok := errors.AsType[*library.OutsideError](err); !ok || got != "" || lib != nil {
			t.Fatalf("got %q, %v, %v", got, lib, err)
		}
	})
	t.Run("error", func(t *testing.T) {
		t.Parallel()
		got, lib, err := library.IncludeFile("./none.md", pers, a, set)
		if !errors.Is(err, library.ErrNotFound) || got != "" || lib != nil {
			t.Fatalf("got %q, %v, %v", got, lib, err)
		}
	})
}

func TestIncludeEscapeRejected(t *testing.T) {
	t.Parallel()
	a := mkLib(t, "a", "personas/p.yaml")
	set := mustSet(t, a)
	write(t, filepath.Join(filepath.Dir(a.Root), "outside.md"), "o")
	for _, spec := range []string{"../../etc/passwd", "../../outside.md", "a:../x"} {
		t.Run(spec, func(t *testing.T) {
			t.Parallel()
			_, err := library.IncludePath(spec, filepath.Join(a.Root, "personas"), a, set)
			if err == nil {
				t.Fatal("want error")
			}
			if strings.HasPrefix(spec, "a:") {
				if !errors.Is(err, library.ErrInvalidRef) {
					t.Fatalf("err = %v", err)
				}
				return
			}
			var oe *library.OutsideError
			if !errors.As(err, &oe) || !errors.Is(err, library.ErrOutsideLibrary) ||
				!strings.Contains(err.Error(), "outside library a") {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func TestIncludeMissingFile(t *testing.T) {
	t.Parallel()
	a := mkLib(t, "a")
	set := mustSet(t, a)
	for _, spec := range []string{"fragments/none.md", "./none.md", "a:fragments/none.md"} {
		_, err := library.IncludePath(spec, a.Root, a, set)
		if !errors.Is(err, library.ErrNotFound) || !strings.Contains(err.Error(), spec) {
			t.Errorf("%s: err = %v", spec, err)
		}
	}
	_, err := library.IncludePath("zz:x.md", a.Root, a, set)
	if !errors.Is(err, library.ErrNotFound) {
		t.Errorf("unknown library: err = %v", err)
	}
}

func TestSplitInclude(t *testing.T) {
	t.Parallel()
	cases := []struct {
		spec, path, role string
		found            bool
	}{
		{spec: ""},
		{spec: "a/b.md", path: "a/b.md"},
		{spec: "protocols/x.md#lead", path: "protocols/x.md", role: "lead", found: true},
		{spec: "core:protocols/x.md#", path: "core:protocols/x.md", found: true},
		{spec: "#lead#dev", role: "lead#dev", found: true},
	}
	compared := testutil.CountCases(t, 5)
	for _, tc := range cases {
		t.Run(tc.spec, func(t *testing.T) {
			t.Parallel()
			compared()
			file, role, found := library.SplitInclude(tc.spec)
			if file != tc.path || role != tc.role || found != tc.found {
				t.Fatalf("SplitInclude(%q) = %q, %q, %v", tc.spec, file, role, found)
			}
		})
	}
}

func TestLoadChecksSchemaVersion(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, filepath.Join(root, "library.yaml"), "name: x\nschema: 3\n")
	_, err := library.Load(root)
	if !errors.Is(err, schema.ErrUnsupportedSchema) {
		t.Fatalf("err = %v", err)
	}
	want := filepath.Join(root, "library.yaml") + " uses schema 3; this agent-team reads up to 2; upgrade agent-team"
	if err.Error() != want {
		t.Fatalf("message = %q, want %q", err.Error(), want)
	}
}

func TestLoadFields(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, filepath.Join(root, "library.yaml"),
		"name: sec\nschema: 1\nversion: 1.2.3\nrequires:\n  core: \">=0.1\"\n  other:\n")
	l, err := library.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if l.Name != "sec" || l.Version != "1.2.3" || l.Root != root ||
		l.Requires["core"] != ">=0.1" || len(l.Requires) != 2 {
		t.Fatalf("lib = %+v", l)
	}
	if _, ok := l.Requires["other"]; !ok {
		t.Fatal("null requirement lost")
	}
	for name, content := range map[string]string{"invalid": "name: Bad\n", "missing": ""} {
		d := t.TempDir()
		if content != "" {
			write(t, filepath.Join(d, "library.yaml"), content)
		}
		_, err := library.Load(d)
		if err == nil {
			t.Fatalf("%s: want error", name)
		}
		if name == "invalid" && !errors.Is(err, schema.ErrInvalid) {
			t.Fatalf("%s: err = %v", name, err)
		}
	}
}

func TestSet(t *testing.T) {
	t.Parallel()
	a, b := mkLib(t, "a", "personas/p.yaml", "q.yaml"), mkLib(t, "b")
	t.Run("duplicate", func(t *testing.T) {
		t.Parallel()
		_, err := library.NewSet(a, a)
		if !errors.Is(err, library.ErrDuplicateName) {
			t.Fatalf("err = %v", err)
		}
	})
	set, err := library.NewSet(b, a)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(set.Names(), ","); got != "b,a" {
		t.Fatalf("names = %s", got)
	}
	_, err = set.Get("zz")
	if !errors.Is(err, library.ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
	abs, l, err := set.File(library.Ref{Lib: "a", Path: "personas/p"}, ".yaml")
	if err != nil || l != a || abs != filepath.Join(a.Root, "personas", "p.yaml") {
		t.Fatalf("File = %q, %v", abs, err)
	}
	_, _, err = set.File(library.Ref{Lib: "a", Path: "personas/none"}, ".yaml")
	if !errors.Is(err, library.ErrNotFound) || err.Error() != "a:personas/none not found" {
		t.Fatalf("err = %v", err)
	}
	gl, rel, ok := set.Attribute(abs)
	if !ok || gl != a || rel != "personas/p.yaml" {
		t.Fatalf("Attribute = %v %q %v", gl, rel, ok)
	}
	if _, _, ok := set.Attribute(t.TempDir()); ok {
		t.Fatal("foreign path attributed")
	}
}

func TestCoreHashStable(t *testing.T) {
	t.Parallel()
	h1, err := library.CoreHash()
	if err != nil {
		t.Fatal(err)
	}
	h2, err := library.CoreHash()
	if err != nil {
		t.Fatal(err)
	}
	if h1 != h2 || !strings.HasPrefix(h1, "sha256:") || len(h1) != len("sha256:")+64 {
		t.Fatalf("hashes %q %q", h1, h2)
	}
}

func TestCoreMaterializedOnce(t *testing.T) {
	t.Parallel()
	cache := t.TempDir()
	l1, err := library.Core(cache)
	if err != nil {
		t.Fatal(err)
	}
	if l1.Name != "core" || l1.Version != version.Version || !strings.HasPrefix(l1.ContentHash, "sha256:") {
		t.Fatalf("lib = %+v", l1)
	}
	if !strings.HasPrefix(l1.Root, filepath.Join(cache, "core", version.Version+"-")) {
		t.Fatalf("root = %s", l1.Root)
	}
	f := filepath.Join(l1.Root, "library.yaml")
	st1, err := os.Stat(f)
	if err != nil {
		t.Fatal(err)
	}
	_, err = os.Stat(filepath.Join(l1.Root, "personas"))
	if err != nil {
		t.Fatal(err)
	}
	// Mark the file so a rewrite would show.
	old := st1.ModTime().Add(-3600e9)
	err = os.Chtimes(f, old, old)
	if err != nil {
		t.Fatal(err)
	}
	l2, err := library.Core(cache)
	if err != nil || l2.Root != l1.Root {
		t.Fatalf("second call: %v %v", l2, err)
	}
	st2, err := os.Stat(f)
	if err != nil {
		t.Fatal(err)
	}
	if !st2.ModTime().Equal(old) {
		t.Fatal("second call rewrote files")
	}
	ents, err := os.ReadDir(filepath.Join(cache, "core"))
	if err != nil {
		t.Fatal(err)
	}
	if len(ents) != 1 {
		t.Fatalf("leftover entries: %v", ents)
	}
}

func TestCacheDir(t *testing.T) {
	// Not parallel: t.Setenv changes the environment.
	t.Setenv("XDG_CACHE_HOME", "/x/cache")
	t.Setenv("HOME", "/x/home")
	want := "/x/cache/agent-team"
	if runtime.GOOS == "darwin" {
		// On macOS, os.UserCacheDir reads HOME and not XDG_CACHE_HOME.
		want = "/x/home/Library/Caches/agent-team"
	}
	got, err := library.CacheDir()
	if err != nil || got != want {
		t.Fatalf("got %q, %v; want %q", got, err, want)
	}
}

func TestDataDir(t *testing.T) {
	// Not parallel: t.Setenv changes the environment.
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home folder")
	}
	fallback := filepath.Join(home, ".local", "share", "agent-team")
	for _, tt := range []struct {
		name, xdg, want string
		unset           bool
	}{
		{"set", "/x", "/x/agent-team", false},
		{"empty", "", fallback, false},
		{"unset", "", fallback, true},
		{"relative", "rel/path", fallback, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// t.Setenv first, so that the test restores the variable.
			t.Setenv("XDG_DATA_HOME", tt.xdg)
			if tt.unset {
				err := os.Unsetenv("XDG_DATA_HOME")
				if err != nil {
					t.Fatal(err)
				}
			}
			got, err := library.DataDir()
			if err != nil || got != tt.want {
				t.Fatalf("got %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}

func TestDataDirNoHome(t *testing.T) {
	// Not parallel: t.Setenv changes the environment.
	if runtime.GOOS != "linux" {
		t.Skip("an empty HOME is an error on Linux only")
	}
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("HOME", "")
	_, err := library.DataDir()
	if err == nil || !strings.Contains(err.Error(), "find data folder") {
		t.Fatalf("err = %v", err)
	}
}

func TestNilAndZeroValues(t *testing.T) {
	t.Parallel()
	var s *library.Set
	if s.Names() != nil {
		t.Error("nil set has names")
	}
	_, err := s.Get("a")
	if !errors.Is(err, library.ErrNotFound) {
		t.Errorf("Get err = %v", err)
	}
	_, _, ok := s.Attribute("/x")
	if ok {
		t.Error("nil set attributes a path")
	}
	_, _, err = s.File(library.Ref{Lib: "a", Path: "x"}, ".yaml")
	if !errors.Is(err, library.ErrNotFound) {
		t.Errorf("File err = %v", err)
	}
	_, err = library.NewSet(nil)
	if !errors.Is(err, library.ErrNilLibrary) {
		t.Errorf("NewSet err = %v", err)
	}
	var oe *library.OutsideError
	if oe.Error() != library.ErrOutsideLibrary.Error() {
		t.Errorf("nil OutsideError = %q", oe.Error())
	}
	root := mkLib(t, "a", "x.md").Root
	entries, err := s.ReadDir(root, root)
	if err != nil || len(entries) != 2 {
		t.Errorf("ReadDir of a nil set = %v, %v; want the 2 files", entries, err)
	}
	err = s.Exact(root, filepath.Join(root, "x.md"))
	if err != nil {
		t.Errorf("Exact of a nil set: %v", err)
	}
	if empty := s.WithReadDir(nil); empty == nil || len(empty.Names()) != 0 || empty.Exact(root, root) != nil {
		t.Errorf("WithReadDir(nil) of a nil set = %v", empty)
	}
	zero := &library.Set{}
	if len(zero.Names()) != 0 {
		t.Error("zero set has names")
	}
}

func TestFileOutsideAndRelative(t *testing.T) {
	t.Parallel()
	a := mkLib(t, "a", "x.yaml")
	set := mustSet(t, a)
	_, _, err := set.File(library.Ref{Lib: "a", Path: "../x"}, ".yaml")
	if !errors.Is(err, library.ErrOutsideLibrary) {
		t.Errorf("err = %v", err)
	}
	_, err = library.Load(filepath.Join(a.Root, "nope"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Load err = %v", err)
	}
}

func TestCoreCacheNotWritable(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	blocker := filepath.Join(dir, "file")
	write(t, blocker, "x")
	_, err := library.Core(blocker)
	if err == nil {
		t.Fatal("want error when the cache path is a file")
	}
}

func TestSymlinkEscape(t *testing.T) {
	t.Parallel()
	a := mkLib(t, "a", "fragments/real.md")
	set := mustSet(t, a)
	outside := filepath.Join(t.TempDir(), "secret.md")
	write(t, outside, "s")
	err := os.Symlink(outside, filepath.Join(a.Root, "fragments", "bad.md"))
	if err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	err = os.Symlink("real.md", filepath.Join(a.Root, "fragments", "good.md"))
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(a.Root, "fragments")
	_, err = library.IncludePath("fragments/bad.md", dir, a, set)
	if !errors.Is(err, library.ErrOutsideLibrary) {
		t.Errorf("IncludePath bad: err = %v", err)
	}
	_, _, err = set.File(library.Ref{Lib: "a", Path: "fragments/bad.md"}, ".md")
	if !errors.Is(err, library.ErrOutsideLibrary) {
		t.Errorf("File bad: err = %v", err)
	}
	got, err := library.IncludePath("./good.md", dir, a, set)
	if err != nil || got != filepath.Join(dir, "good.md") {
		t.Errorf("IncludePath good: %q, %v", got, err)
	}
	_, _, err = set.File(library.Ref{Lib: "a", Path: "fragments/good.md"}, ".md")
	if err != nil {
		t.Errorf("File good: %v", err)
	}
}

func TestLoadCoreTools(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, content string
		want          []string
		err           string
	}{
		{"core lists them", "name: core\nschema: 1\ncore_tools: [a, b-c]\n", []string{"a", "b-c"}, ""},
		{"none", "name: core\nschema: 1\n", nil, ""},
		{"other library", "name: ext\nschema: 1\ncore_tools: [a]\n", nil, "/name"},
		{"bad name", "name: core\nschema: 1\ncore_tools: [\"../a\"]\n", nil, "/core_tools/0"},
		{"repeated", "name: core\nschema: 1\ncore_tools: [a, a]\n", nil, "/core_tools"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			write(t, filepath.Join(root, "library.yaml"), tt.content)
			l, err := library.Load(root)
			if tt.err != "" {
				if !errors.Is(err, schema.ErrInvalid) || !strings.Contains(err.Error(), tt.err) {
					t.Fatalf("err = %v, want %q matching schema.ErrInvalid", err, tt.err)
				}
				return
			}
			if err != nil || !slices.Equal(l.CoreTools, tt.want) {
				t.Fatalf("CoreTools = %v, %v; want %v", l, err, tt.want)
			}
		})
	}
}

func TestEmbeddedCoreHasNoJunk(t *testing.T) {
	t.Parallel()
	n := 0
	err := fs.WalkDir(corelib.FS, ".", func(p string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		n++
		if junk(p) {
			t.Errorf("embedded core holds %s", p)
		}
		return nil
	})
	if err != nil || n < 2 {
		t.Fatalf("walked %d entries: %v", n, err)
	}
}

// templateFolder is the folder of the task file templates in a library.
const templateFolder = "task-templates"

// coreTemplates lists the files of the template folder of the embedded core.
func coreTemplates(t *testing.T) []string {
	t.Helper()
	entries, err := fs.ReadDir(corelib.FS, templateFolder)
	if err != nil {
		t.Fatalf("read %s: %v", templateFolder, err)
	}
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.Name()
	}
	return names
}

// TestCoreHasTemplates checks that the embedded core library holds the 11 task
// file templates.
func TestCoreHasTemplates(t *testing.T) {
	t.Parallel()
	want := []string{
		"change-brief.md", "design.md", "findings.md", "log.md", "report.md", "review-brief.md", "review.md",
		"status.md",
		"task-brief.md", "verdict-brief.md", "verdict.md",
	}
	if got := coreTemplates(t); !slices.Equal(got, want) {
		t.Errorf("task-templates holds %q, want %q", got, want)
	}
}

// TestCoreHashCoversTemplates checks that a changed byte in a template changes
// the hash of the core library.
func TestCoreHashCoversTemplates(t *testing.T) {
	t.Parallel()
	files := fstest.MapFS{}
	err := fs.WalkDir(corelib.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, rerr := fs.ReadFile(corelib.FS, p)
		if rerr != nil {
			return fmt.Errorf("read %s: %w", p, rerr)
		}
		files[p] = &fstest.MapFile{Data: data}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	before, err := library.HashOf(files)
	if err != nil {
		t.Fatal(err)
	}
	want, err := library.CoreHash()
	if err != nil || before != want {
		t.Fatalf("hash of the copy %q, want the core hash %q (%v)", before, want, err)
	}
	for _, name := range coreTemplates(t) {
		file := files[templateFolder+"/"+name]
		if file == nil || len(file.Data) == 0 {
			t.Fatalf("template %s is not in the copy, or it is empty", name)
		}
		file.Data[0]++
		after, herr := library.HashOf(files)
		file.Data[0]--
		if herr != nil || after == before {
			t.Errorf("a changed byte of %s leaves the hash %q (%v)", name, after, herr)
		}
	}
}

// junk reports whether the slash path p is a file that a tool writes next
// to the files of a library: a __pycache__ folder or a file in it, a .pyc
// file or a .DS_Store file.
func junk(p string) bool {
	base := path.Base(p)
	return base == "__pycache__" || strings.Contains(p, "__pycache__/") ||
		strings.HasSuffix(base, ".pyc") || base == ".DS_Store"
}

func TestJunk(t *testing.T) {
	t.Parallel()
	tests := []struct {
		p    string
		want bool
	}{
		{"plugins/x/__pycache__", true},
		{"plugins/x/__pycache__/a.cpython-314.pyc", true},
		{"plugins/x/lib/a.pyc", true},
		{".DS_Store", true},
		{"plugins/x/.DS_Store", true},
		{"plugins/x/lib/a.py", false},
		{"plugins/x/.claude-plugin/plugin.json", false},
		{"personas/base.yaml", false},
	}
	for _, tt := range tests {
		t.Run(tt.p, func(t *testing.T) {
			t.Parallel()
			if got := junk(tt.p); got != tt.want {
				t.Errorf("junk(%q) = %v, want %v", tt.p, got, tt.want)
			}
		})
	}
}
