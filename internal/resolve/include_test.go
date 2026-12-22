// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/resolve"
)

const (
	layerPath = "personas/p.yaml" // the file that holds the text, in lib
	fragX     = "fragments/x.md"
	fragA     = "fragments/a.md"
	fragB     = "fragments/b.md"
	bareText  = "bare"
	layerName = "lib:" + layerPath
	// unterminated is an include without its closing braces.
	unterminated = `{{include "a.md"`
)

// includeEnv is an environment of two temp libraries: lib, which holds the
// text, and core.
type includeEnv struct {
	env  *resolve.Env
	lib  *library.Library
	core *library.Library
}

func writeInc(t *testing.T, path, content string) {
	t.Helper()
	err := os.MkdirAll(filepath.Dir(path), 0o750)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(path, []byte(content), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}

// newIncludeEnv writes files (path in library lib to content) and
// coreFiles (path in library core to content).
func newIncludeEnv(t *testing.T, files, coreFiles map[string]string) includeEnv {
	t.Helper()
	mk := func(name string, files map[string]string) *library.Library {
		root := t.TempDir()
		for p, c := range files {
			writeInc(t, filepath.Join(root, filepath.FromSlash(p)), c)
		}
		return &library.Library{Name: name, Root: root}
	}
	lib, core := mk("lib", files), mk(libCore, coreFiles)
	set, err := library.NewSet(lib, core)
	if err != nil {
		t.Fatal(err)
	}
	env := resolve.NewEnv(&project.Project{Libraries: []project.LibSpec{projectLib("lib")}}, &project.Lock{}, set)
	return includeEnv{env: env, lib: lib, core: core}
}

// expand expands text as the text of the file layerPath of lib.
func (e includeEnv) expand(text string) (string, []resolve.Source, error) {
	return e.expandIn(e.lib, layerPath, text)
}

// expandIn expands text as the text of the file path of lib.
func (e includeEnv) expandIn(lib *library.Library, path, text string) (string, []resolve.Source, error) {
	abs := filepath.Join(lib.Root, filepath.FromSlash(path))
	return resolve.Expand(e.env, "", text, filepath.Dir(abs), lib, []string{abs})
}

func includeOf(spec string) string { return `{{include "` + spec + `"}}` }

func sourcePaths(srcs []resolve.Source) []string {
	paths := make([]string, len(srcs))
	for i, s := range srcs {
		paths[i] = s.Path
	}
	return paths
}

func TestExpandIncludes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		run  func(t *testing.T)
	}{
		{"inline", expandInline},
		{"paths", expandPaths},
		{"nested", expandNested},
		{"cycle", expandCycle},
		{"malformed", expandMalformed},
		{"malformed-in-fragment", expandMalformedInFragment},
		{"error-order", expandErrorOrder},
		{"newlines", expandNewlines},
		{"repeat", expandRepeat},
		{"session", expandSession},
		{"outside-name", expandOutsideName},
		{"unterminated-line", expandUnterminatedLine},
		{"qualified-nested", expandQualifiedNested},
		{"self-include", expandSelfInclude},
		{"nested-path-error", expandNestedPathError},
		{"diamond", expandDiamond},
		{"two-includers", expandTwoIncluders},
		{"symlink-repeat", expandSymlinkRepeat},
		{"symlink-loop", expandSymlinkLoop},
		{"nil-errors", expandNilErrors},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.run(t)
		})
	}
}

func expandInline(t *testing.T) {
	t.Helper()
	e := newIncludeEnv(t, map[string]string{fragX: "X\n"}, nil)
	got, srcs, err := e.expand("A\n" + includeOf(fragX) + "\nB")
	if err != nil || got != "A\nX\nB" {
		t.Fatalf("got %q, %v", got, err)
	}
	if len(srcs) != 1 || srcs[0].Path != fragX || srcs[0].Library != "lib" {
		t.Fatalf("sources = %+v", srcs)
	}
}

func expandPaths(t *testing.T) {
	t.Helper()
	e := newIncludeEnv(t, map[string]string{
		"personas/loc.md": "loc", fragX: bareText, "../outside.md": "out",
	}, map[string]string{"fragments/c.md": libCore})
	tests := []struct{ name, spec, want string }{
		{"dot", "./loc.md", "loc"},
		{"dotdot", "../" + fragX, bareText},
		{"bare", fragX, bareText},
		{"qualified", libCore + ":fragments/c.md", libCore},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, _, err := e.expand(includeOf(tc.spec))
			if err != nil || got != tc.want {
				t.Fatalf("got %q, %v; want %q", got, err, tc.want)
			}
		})
	}
	t.Run("outside", func(t *testing.T) {
		t.Parallel()
		_, _, err := e.expand(includeOf("../../outside.md"))
		if _, ok := errors.AsType[*library.OutsideError](err); !ok {
			t.Fatalf("err = %v, want *library.OutsideError", err)
		}
	})
	t.Run("missing", func(t *testing.T) {
		t.Parallel()
		_, _, err := e.expand(includeOf("./none.md"))
		if !errors.Is(err, library.ErrNotFound) {
			t.Fatalf("err = %v, want ErrNotFound", err)
		}
	})
}

func expandNested(t *testing.T) {
	t.Helper()
	e := newIncludeEnv(t, map[string]string{
		fragA:                "a[" + includeOf("./sub/b.md") + "]\n",
		"fragments/sub/b.md": "b[" + includeOf("./c.md") + "]\n",
		"fragments/sub/c.md": "c\n",
	}, nil)
	got, srcs, err := e.expand(includeOf(fragA))
	if err != nil || got != "a[b[c]]" {
		t.Fatalf("got %q, %v", got, err)
	}
	want := []string{fragA, "fragments/sub/b.md", "fragments/sub/c.md"}
	if paths := sourcePaths(srcs); !reflect.DeepEqual(paths, want) {
		t.Fatalf("sources = %v, want %v", paths, want)
	}
}

func expandCycle(t *testing.T) {
	t.Helper()
	e := newIncludeEnv(t, map[string]string{
		fragA: includeOf("./b.md"),
		fragB: includeOf("./a.md"),
	}, nil)
	_, _, err := e.expandIn(e.lib, fragA, includeOf("./b.md"))
	ce, ok := errors.AsType[*resolve.IncludeCycleError](err)
	if !ok || !errors.Is(err, resolve.ErrIncludeCycle) {
		t.Fatalf("err = %v, want an include cycle", err)
	}
	want := []string{"lib:" + fragA, "lib:" + fragB, "lib:" + fragA}
	if !reflect.DeepEqual(ce.Chain, want) {
		t.Fatalf("Chain = %v, want %v", ce.Chain, want)
	}
	wantMsg := "include cycle: lib:" + fragA + " -> lib:" + fragB + " -> lib:" + fragA
	if err.Error() != wantMsg {
		t.Fatalf("message = %q, want %q", err.Error(), wantMsg)
	}
}

func expandMalformed(t *testing.T) {
	t.Helper()
	e := newIncludeEnv(t, map[string]string{"a.md": "a"}, nil)
	for _, text := range []string{`{{include x}}`, unterminated, `{{ include 'a.md' }}`} {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			_, _, err := e.expand("before " + text)
			se, ok := errors.AsType[*resolve.IncludeSyntaxError](err)
			if !ok || !errors.Is(err, resolve.ErrIncludeSyntax) {
				t.Fatalf("err = %v, want a syntax error", err)
			}
			if se.Text != text || se.File != layerName {
				t.Errorf("File, Text = %q, %q; want %q, %q", se.File, se.Text, layerName, text)
			}
			want := layerName + ": malformed include " + text + `; write {{include "path"}}`
			if err.Error() != want {
				t.Errorf("message = %q, want %q", err.Error(), want)
			}
		})
	}
	for _, text := range []string{"{{includes}}", "{{ .Include }}"} {
		t.Run("not "+text, func(t *testing.T) {
			t.Parallel()
			got, srcs, err := e.expand(text)
			if err != nil || got != text || len(srcs) != 0 {
				t.Fatalf("got %q, %v, %v", got, srcs, err)
			}
		})
	}
}

// The expander reads the includes of a text one at a time: the first error
// in the text is the one that it returns, whatever its kind.
func expandErrorOrder(t *testing.T) {
	t.Helper()
	e := newIncludeEnv(t, map[string]string{"a.md": "a"}, nil)
	_, _, err := e.expand(includeOf("fragments/missing.md") + " {{include x}}")
	if _, ok := errors.AsType[*resolve.IncludeSyntaxError](err); ok || err == nil {
		t.Errorf("a missing fragment before a malformed include: err = %v, want the error of the missing fragment", err)
	}
	_, _, err = e.expand(includeOf("a.md") + " {{include x}}")
	if _, ok := errors.AsType[*resolve.IncludeSyntaxError](err); !ok {
		t.Errorf("a fragment before a malformed include: err = %v, want a syntax error", err)
	}
	_, _, err = e.expand("{{include x}} " + includeOf("fragments/missing.md"))
	if _, ok := errors.AsType[*resolve.IncludeSyntaxError](err); !ok {
		t.Errorf("a malformed include before a missing fragment: err = %v, want a syntax error", err)
	}
}

func expandMalformedInFragment(t *testing.T) {
	t.Helper()
	e := newIncludeEnv(t, map[string]string{"fragments/bad.md": "{{include x}}"}, nil)
	_, _, err := e.expand(includeOf("fragments/bad.md"))
	se, ok := errors.AsType[*resolve.IncludeSyntaxError](err)
	if !ok || se.File != "lib:fragments/bad.md" {
		t.Fatalf("err = %v, want a syntax error in lib:fragments/bad.md", err)
	}
}

func expandNewlines(t *testing.T) {
	t.Helper()
	for _, frag := range []string{"", "\n", "\n\n\n", "\r\n", "\r\n\r\n"} {
		t.Run(strings.NewReplacer("\r", "r", "\n", "n").Replace(frag), func(t *testing.T) {
			t.Parallel()
			e := newIncludeEnv(t, map[string]string{"f.md": "F" + frag}, nil)
			got, _, err := e.expand("A\n\n" + includeOf("f.md") + "\n\nB")
			if err != nil || got != "A\n\nF\n\nB" {
				t.Fatalf("got %q, %v", got, err)
			}
		})
	}
}

// checkRepeat fails t unless err is an [*resolve.IncludeRepeatError] with
// the fragment, first and second files want.
func checkRepeat(t *testing.T, err error, want resolve.IncludeRepeatError) {
	t.Helper()
	re, ok := errors.AsType[*resolve.IncludeRepeatError](err)
	if !ok || !errors.Is(err, resolve.ErrIncludeRepeat) || *re != want {
		t.Fatalf("err = %v, want %+v", err, want)
	}
	same := ""
	if want.FirstFragment != "" {
		same = " (the same file as " + want.FirstFragment + ")"
	}
	msg := want.Second + ": repeated include of " + want.Fragment + same + "; " + want.First + " includes it first"
	if err.Error() != msg {
		t.Errorf("message = %q, want %q", err.Error(), msg)
	}
}

func expandRepeat(t *testing.T) {
	t.Helper()
	e := newIncludeEnv(t, map[string]string{"f.md": "F\n"}, nil)
	_, _, err := e.expand(includeOf("f.md") + "-" + includeOf("f.md"))
	checkRepeat(t, err, resolve.IncludeRepeatError{Fragment: "lib:f.md", First: layerName, Second: layerName})
}

// Two fragments that include one third fragment repeat it.
func expandTwoIncluders(t *testing.T) {
	t.Helper()
	e := newIncludeEnv(t, map[string]string{
		fragA: includeOf("./x.md"), fragB: includeOf("./x.md"), fragX: "X",
	}, nil)
	_, _, err := e.expand(includeOf(fragA) + includeOf(fragB))
	checkRepeat(t, err, resolve.IncludeRepeatError{
		Fragment: "lib:" + fragX, First: "lib:" + fragA, Second: "lib:" + fragB,
	})
}

// A symbolic link to a fragment that the text already includes repeats it.
func expandSymlinkRepeat(t *testing.T) {
	t.Helper()
	e := newIncludeEnv(t, map[string]string{fragA: "A"}, nil)
	err := os.Symlink("a.md", filepath.Join(e.lib.Root, "fragments", "link.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = e.expand(includeOf(fragA) + includeOf("fragments/link.md"))
	checkRepeat(t, err, resolve.IncludeRepeatError{
		Fragment: "lib:fragments/link.md", FirstFragment: "lib:" + fragA, First: layerName, Second: layerName,
	})
}

func expandSession(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	writeInc(t, filepath.Join(dir, "notes", "x.md"), "x["+includeOf("y.md")+"]\n")
	writeInc(t, filepath.Join(dir, "notes", "y.md"), "y\n")
	e := newIncludeEnv(t, nil, nil)
	session := filepath.Join(dir, "session.yaml")
	got, _, err := resolve.Expand(e.env, session, includeOf("./notes/x.md"), dir, nil, []string{session})
	if err != nil || got != "x[y]" {
		t.Fatalf("got %q, %v", got, err)
	}
}

// A file that no library holds is named by its absolute path.
func expandOutsideName(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	writeInc(t, filepath.Join(dir, "bad.md"), "{{include x}}")
	e := newIncludeEnv(t, nil, nil)
	session := filepath.Join(dir, "session.yaml")
	_, _, err := resolve.Expand(e.env, session, includeOf("./bad.md"), dir, nil, []string{session})
	se, ok := errors.AsType[*resolve.IncludeSyntaxError](err)
	if !ok || se.File != filepath.Join(dir, "bad.md") {
		t.Fatalf("err = %v, want the absolute file name", err)
	}
}

// An unterminated include ends at the end of its line.
func expandUnterminatedLine(t *testing.T) {
	t.Helper()
	e := newIncludeEnv(t, nil, nil)
	_, _, err := e.expand("{{include \"a.md\"\nsecond line\n")
	se, ok := errors.AsType[*resolve.IncludeSyntaxError](err)
	if !ok || se.Text != unterminated {
		t.Fatalf("err = %v, want a syntax error with the first-line text", err)
	}
	_, _, err = e.expand("{{include \"a.md\"\r\nsecond line\r\n")
	se, ok = errors.AsType[*resolve.IncludeSyntaxError](err)
	if !ok || se.Text != unterminated {
		t.Fatalf("CRLF: err = %v, want a syntax error without the carriage return", err)
	}
}

// The library of a fragment is the library that the qualified path names.
func expandQualifiedNested(t *testing.T) {
	t.Helper()
	e := newIncludeEnv(t, nil, map[string]string{
		fragX:            "x[" + includeOf("fragments/y.md") + "]\n",
		"fragments/y.md": "core-y\n",
	})
	e.lib.Root = t.TempDir() // the named library, whose fragments/y.md holds lib-y
	writeInc(t, filepath.Join(e.lib.Root, "fragments", "y.md"), "lib-y\n")
	got, srcs, err := e.expand(includeOf(libCore + ":" + fragX))
	if err != nil || got != "x[core-y]" {
		t.Fatalf("got %q, %v", got, err)
	}
	if len(srcs) != 2 || srcs[1].Library != libCore {
		t.Fatalf("sources = %+v", srcs)
	}
}

func expandSelfInclude(t *testing.T) {
	t.Helper()
	e := newIncludeEnv(t, map[string]string{fragA: includeOf("./a.md")}, nil)
	_, _, err := e.expandIn(e.lib, fragA, includeOf("./a.md"))
	ce, ok := errors.AsType[*resolve.IncludeCycleError](err)
	want := []string{"lib:" + fragA, "lib:" + fragA}
	if !ok || !reflect.DeepEqual(ce.Chain, want) {
		t.Fatalf("err = %v, want chain %v", err, want)
	}
}

// A path error of a nested include names the fragment that has the include.
func expandNestedPathError(t *testing.T) {
	t.Helper()
	e := newIncludeEnv(t, map[string]string{
		fragA: "A " + includeOf("./missing.md") + "\n",
		fragB: "B " + includeOf("../../../outside.md") + "\n",
	}, nil)
	tests := []struct {
		name, text, want string
		exact            bool  // want is the whole message, not a prefix
		is               error // a sentinel that the error matches, if any
	}{
		{"missing", includeOf("lib:" + fragA), "lib:" + fragA + ": ./missing.md", false, nil},
		{
			"outside", includeOf("lib:" + fragB),
			"lib:" + fragB + ": ../../../outside.md: outside library lib", true, library.ErrOutsideLibrary,
		},
		{"layer", includeOf("./none.md"), layerName + ": ./none.md", false, nil},
	}
	for _, tt := range tests {
		_, _, err := e.expand(tt.text)
		if err == nil || tt.is != nil && !errors.Is(err, tt.is) {
			t.Errorf("%s: err = %v, want an error that matches %v", tt.name, err, tt.is)
			continue
		}
		if got := err.Error(); tt.exact && got != tt.want || !strings.HasPrefix(got, tt.want) {
			t.Errorf("%s: err = %q, want %q (exact %v)", tt.name, got, tt.want, tt.exact)
		}
	}
}

// Each level includes the next twice: the first level that does so stops
// the expansion, so the text cannot double at each level.
func expandDiamond(t *testing.T) {
	t.Helper()
	const depth = 25
	files := map[string]string{}
	for i := range depth {
		next := includeOf("./l" + strconv.Itoa(i+1) + ".md")
		files["fragments/l"+strconv.Itoa(i)+".md"] = next + next
	}
	files["fragments/l"+strconv.Itoa(depth)+".md"] = "x"
	e := newIncludeEnv(t, files, nil)
	_, _, err := e.expand(includeOf("fragments/l0.md"))
	last := "lib:fragments/l" + strconv.Itoa(depth-1) + ".md"
	checkRepeat(t, err, resolve.IncludeRepeatError{
		Fragment: "lib:fragments/l" + strconv.Itoa(depth) + ".md", First: last, Second: last,
	})
}

// A folder that links to its parent makes an include cycle, not a missing file.
func expandSymlinkLoop(t *testing.T) {
	t.Helper()
	e := newIncludeEnv(t, map[string]string{fragA: "A " + includeOf("./d/a.md") + "\n"}, nil)
	err := os.Symlink(".", filepath.Join(e.lib.Root, "fragments", "d"))
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = e.expand(includeOf("fragments/a.md"))
	ce, ok := errors.AsType[*resolve.IncludeCycleError](err)
	if !ok || !errors.Is(err, resolve.ErrIncludeCycle) {
		t.Fatalf("err = %v, want an include cycle", err)
	}
	if want := "lib:fragments/d/a.md"; ce.Chain[len(ce.Chain)-1] != want {
		t.Errorf("chain = %v, want it to end with the unresolved path %s", ce.Chain, want)
	}
}

// The Error methods of the include errors accept a nil receiver.
func expandNilErrors(t *testing.T) {
	t.Helper()
	tests := []struct {
		err  error
		want string
	}{
		{(*resolve.IncludeCycleError)(nil), "include cycle"},
		{(*resolve.IncludeSyntaxError)(nil), "malformed include"},
		{(*resolve.PromptListError)(nil), "prompt is a list"},
		{(*resolve.IncludeRepeatError)(nil), "repeated include"},
	}
	for _, tt := range tests {
		if got := tt.err.Error(); got != tt.want {
			t.Errorf("Error() = %q, want %q", got, tt.want)
		}
		if !errors.Is(tt.err, errors.Unwrap(tt.err)) {
			t.Errorf("%T does not match its sentinel", tt.err)
		}
	}
}
