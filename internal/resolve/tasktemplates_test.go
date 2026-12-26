// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
	corelib "github.com/graphyard/agent-team/library"
)

// Names of the task file templates that the tests use more than once.
const (
	tmplReport      = "report"
	tmplLog         = "log"
	tmplStatus      = "status"
	tmplChangeBrief = "change-brief"
	tmplFolder      = "task-templates/"
	tmplRelease     = "release-brief"
	libOne          = "ext1"
	libTwo          = "ext2"
)

// coreTemplateText returns the text of the core template name.
func coreTemplateText(t *testing.T, name string) string {
	t.Helper()
	data, err := fs.ReadFile(corelib.FS, tmplFolder+name+".md")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// dropLine returns text without the line that starts with prefix. It fails t
// when no line starts with it.
func dropLine(t *testing.T, text, prefix string) string {
	t.Helper()
	lines := strings.SplitAfter(text, "\n")
	i := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, prefix) })
	if i < 0 {
		t.Fatalf("no line starts with %q", prefix)
	}
	return strings.Join(slices.Delete(lines, i, i+1), "")
}

// swapLines returns text with the lines that start with a and b exchanged.
func swapLines(t *testing.T, text, a, b string) string {
	t.Helper()
	lines := strings.SplitAfter(text, "\n")
	i := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, a) })
	j := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, b) })
	if i < 0 || j < 0 {
		t.Fatalf("no line starts with %q or %q", a, b)
	}
	lines[i], lines[j] = lines[j], lines[i]
	return strings.Join(lines, "")
}

// libFiles holds the files that one library of a test has, by path below the
// library folder.
type libFiles map[string]string

// templateEnv returns an environment with the real core library, the extension
// libraries ext1 and ext2 (in this order in project.yaml) when they have
// files, and the project folder. It writes the files of each library.
func templateEnv(t *testing.T, own, ext1, ext2 libFiles) *resolve.Env {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, ".agent-team")
	core, err := library.Core(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	libs := []*library.Library{core, {Name: libProject, Root: dir}}
	p := &project.Project{Root: root, Dir: dir}
	for _, l := range []struct {
		name  string
		root  string
		files libFiles
	}{
		{libProject, dir, own},
		{libOne, filepath.Join(root, libOne), ext1},
		{libTwo, filepath.Join(root, libTwo), ext2},
	} {
		writeFiles(t, l.root, l.files)
		if l.name != libProject && l.files != nil {
			libs = append(libs, &library.Library{Name: l.name, Root: l.root})
			p.Libraries = append(p.Libraries, projectLib(l.name))
		}
	}
	set, err := library.NewSet(libs...)
	if err != nil {
		t.Fatal(err)
	}
	return resolve.NewEnv(p, &project.Lock{}, set)
}

// projectLib returns the entry of project.yaml for the library name.
func projectLib(name string) project.LibSpec { return project.LibSpec{Name: name} }

// writeFiles writes files below root.
func writeFiles(t *testing.T, root string, files libFiles) {
	t.Helper()
	for name, content := range files {
		writeFile(t, filepath.Join(root, name), content)
	}
}

// byName returns the template of the list that has the name, or fails t.
func byName(t *testing.T, list []resolve.TaskTemplate, name string) resolve.TaskTemplate {
	t.Helper()
	for _, tt := range list {
		if tt.Name == name {
			return tt
		}
	}
	t.Fatalf("no template %s in %v", name, list)
	return resolve.TaskTemplate{}
}

// TestTaskTemplatesCore checks that the core alone gives its 10 templates,
// sorted, with their library, path and bytes.
func TestTaskTemplatesCore(t *testing.T) {
	t.Parallel()
	list, err := resolve.TaskTemplates(templateEnv(t, nil, nil, nil))
	if err != nil {
		t.Fatal(err)
	}
	const want = 10
	if len(list) != want {
		t.Fatalf("%d templates, want %d", len(list), want)
	}
	if !slices.IsSortedFunc(list, func(a, b resolve.TaskTemplate) int { return strings.Compare(a.Name, b.Name) }) {
		t.Errorf("the templates are not sorted by name: %v", list)
	}
	for _, tt := range list {
		sameData := string(tt.Data) == coreTemplateText(t, tt.Name)
		if tt.Library != libCore || tt.Path != tmplFolder+tt.Name+".md" || !sameData {
			t.Errorf("template %s: library %q, path %q, same data %v", tt.Name, tt.Library, tt.Path, sameData)
		}
	}
}

// TestTemplatesOverrideByName checks A2: a project template replaces the core
// template of its name, and a replacement that adds a field, or that replaces
// a template with no field, passes.
func TestTemplatesOverrideByName(t *testing.T) {
	t.Parallel()
	addField := strings.Replace(coreTemplateText(t, tmplReport), "NEXT:", "RISK: <the risk>\nNEXT:", 1)
	cases := []struct {
		name string
		body string
	}{
		{tmplReport, addField},
		{tmplLog, "# Log\n\nOne line.\n"},
		{tmplStatus, coreTemplateText(t, tmplStatus)},
	}
	compared := testutil.CountCases(t, 3)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			env := templateEnv(t, libFiles{tmplFolder + c.name + ".md": c.body}, nil, nil)
			list, err := resolve.TaskTemplates(env)
			if err != nil {
				t.Fatal(err)
			}
			const wantTemplates = 10
			if len(list) != wantTemplates {
				t.Errorf("%d templates, want %d: one for each name", len(list), wantTemplates)
			}
			got := byName(t, list, c.name)
			if got.Library != libProject || string(got.Data) != c.body || got.Path != tmplFolder+c.name+".md" {
				t.Errorf("template %s = library %q, path %q; want the project file", c.name, got.Library, got.Path)
			}
		})
	}
}

// TestTemplatesLookupOrder checks A2, C22: the first match wins, in the order
// project, extension libraries in project.yaml order, core.
func TestTemplatesLookupOrder(t *testing.T) {
	t.Parallel()
	file := tmplFolder + tmplStatus + ".md"
	with := libFiles{file: coreTemplateText(t, tmplStatus)}
	cases := []struct {
		name              string
		project, one, two libFiles
		wantLibrary       string
	}{
		{"all three", with, with, with, libProject},
		{"two extensions", nil, with, with, libOne},
		{"the second extension", nil, nil, with, libTwo},
		{"only core", nil, libFiles{}, libFiles{}, libCore},
	}
	compared := testutil.CountCases(t, 4)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			list, err := resolve.TaskTemplates(templateEnv(t, c.project, c.one, c.two))
			if err != nil {
				t.Fatal(err)
			}
			if got := byName(t, list, tmplStatus); got.Library != c.wantLibrary {
				t.Errorf("status comes from %q, want %q", got.Library, c.wantLibrary)
			}
		})
	}
}

// TestTaskTemplatesNil checks the nil values of the environment.
func TestTaskTemplatesNil(t *testing.T) {
	t.Parallel()
	env := templateEnv(t, nil, nil, nil)
	cases := map[string]*resolve.Env{
		"nil env":      nil,
		"no libraries": {Project: env.Project},
		"no project":   {Libs: env.Libs},
	}
	compared := testutil.CountCases(t, 3)
	for name, e := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			list, err := resolve.TaskTemplates(e)
			if !errors.Is(err, resolve.ErrNilArgument) || list != nil {
				t.Errorf("TaskTemplates = %v, %v; want nil and ErrNilArgument", list, err)
			}
		})
	}
}

// TestTaskTemplatesCopy checks that the result does not share bytes: a change
// of one result does not change the next one.
func TestTaskTemplatesCopy(t *testing.T) {
	t.Parallel()
	env := templateEnv(t, nil, nil, nil)
	first, err := resolve.TaskTemplates(env)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) == 0 {
		t.Fatal("no template")
	}
	first[0].Data[0]++
	second, err := resolve.TaskTemplates(env)
	if err != nil {
		t.Fatal(err)
	}
	if string(second[0].Data) != coreTemplateText(t, second[0].Name) {
		t.Error("a change of the data of one result changed the next result")
	}
}

// fieldsCase is a replacement of a core template that the loader refuses.
type fieldsCase struct {
	name     string
	template string // the name of the template, and of its file
	body     string
	kind     resolve.TaskTemplateFieldsKind
	field    string
	core     string // the core file that the message names
	message  string
}

// TestTaskTemplateFieldsError checks A2, C21 and C43a: a replacement that lacks
// a core field, or has it out of order, or has a heading line between two
// fields, fails with the error that matches ErrTaskTemplateFields.
func TestTaskTemplateFieldsError(t *testing.T) {
	t.Parallel()
	report := coreTemplateText(t, tmplReport)
	const reportFile = "project:task-templates/report.md"
	const coreReport = "core:task-templates/report.md"
	cases := []fieldsCase{
		{
			"missing field", tmplReport, dropLine(t, report, "FILE:"), resolve.TaskTemplateFieldsMissing, "FILE",
			coreReport,
			"template report: " + reportFile + " lacks the field FILE of " + coreReport,
		},
		{
			"a template from before DESIGN CHOICES", tmplReport, dropLine(t, report, "DESIGN CHOICES:"),
			resolve.TaskTemplateFieldsMissing, "DESIGN CHOICES", coreReport,
			"template report: " + reportFile + " lacks the field DESIGN CHOICES of " + coreReport,
		},
		{
			"fields out of order", tmplReport, swapLines(t, report, "SUMMARY:", "EVIDENCE:"),
			resolve.TaskTemplateFieldsOutOfOrder, "EVIDENCE", coreReport,
			"template report: " + reportFile + " has the field EVIDENCE out of order",
		},
		{
			"heading between two fields", tmplReport, strings.Replace(report, "EVIDENCE:", "## Notes\n\nEVIDENCE:", 1),
			resolve.TaskTemplateFieldsMissing, "EVIDENCE", coreReport,
			"template report: " + reportFile + " lacks the field EVIDENCE of " + coreReport,
		},
		{
			"empty replacement", tmplStatus, "", resolve.TaskTemplateFieldsMissing, "STAGE",
			"core:task-templates/status.md",
			"template status: project:task-templates/status.md lacks the field STAGE of core:task-templates/status.md",
		},
	}
	compared := testutil.CountCases(t, 5)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			env := templateEnv(t, libFiles{tmplFolder + c.template + ".md": c.body}, nil, nil)
			_, err := resolve.TaskTemplates(env)
			var fe *resolve.TaskTemplateFieldsError
			if !errors.Is(err, resolve.ErrTaskTemplateFields) || !errors.As(err, &fe) {
				t.Fatalf("err = %v, want a *TaskTemplateFieldsError that matches ErrTaskTemplateFields", err)
			}
			if fe.Kind != c.kind || fe.Field != c.field || fe.Template != c.template {
				t.Errorf("error = %+v, want kind %q, field %q, template %q", fe, c.kind, c.field, c.template)
			}
			if err.Error() != c.message {
				t.Errorf("message = %q, want %q", err.Error(), c.message)
			}
		})
	}
}

// TestTaskTemplateFieldsErrorValues checks the nil error and the sentinel.
func TestTaskTemplateFieldsErrorValues(t *testing.T) {
	t.Parallel()
	var nilErr *resolve.TaskTemplateFieldsError
	if nilErr.Error() != resolve.ErrTaskTemplateFields.Error() {
		t.Errorf("nil error text = %q, want %q", nilErr.Error(), resolve.ErrTaskTemplateFields.Error())
	}
	if !errors.Is(nilErr, resolve.ErrTaskTemplateFields) {
		t.Error("a nil *TaskTemplateFieldsError does not match ErrTaskTemplateFields")
	}
}

// TestTaskTemplateNameError checks A2: a folder, a file with another extension,
// an upper case name and a file with no name in task-templates/ fail with the
// error that matches ErrTaskTemplateName, also in a library that loses.
func TestTaskTemplateNameError(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		files libFiles
		file  string
	}{
		{"folder", libFiles{tmplFolder + "notes/a.md": "x"}, "notes"},
		{"folder named like a file", libFiles{tmplFolder + "notes.md/a.md": "x"}, "notes.md"},
		{"txt", libFiles{tmplFolder + "notes.txt": "x"}, "notes.txt"},
		{"upper case", libFiles{tmplFolder + "Notes.md": "x"}, "Notes.md"},
		{"no name", libFiles{tmplFolder + ".md": "x"}, ".md"},
		{"digit first", libFiles{tmplFolder + "1notes.md": "x"}, "1notes.md"},
	}
	compared := testutil.CountCases(t, 6)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			// The bad file is in the second extension, which no template of
			// the first one replaces.
			env := templateEnv(t, nil, libFiles{tmplFolder + "good.md": "ok"}, c.files)
			_, err := resolve.TaskTemplates(env)
			var ne *resolve.TaskTemplateNameError
			if !errors.Is(err, resolve.ErrTaskTemplateName) || !errors.As(err, &ne) {
				t.Fatalf("err = %v, want a *TaskTemplateNameError that matches ErrTaskTemplateName", err)
			}
			if want := libTwo + ":" + tmplFolder + c.file; ne.File != want || !strings.Contains(err.Error(), want) {
				t.Errorf("File = %q and message %q, want the file %q", ne.File, err, want)
			}
		})
	}
	var nilErr *resolve.TaskTemplateNameError
	if nilErr.Error() != resolve.ErrTaskTemplateName.Error() || !errors.Is(nilErr, resolve.ErrTaskTemplateName) {
		t.Errorf("a nil *TaskTemplateNameError has the text %q", nilErr.Error())
	}
}

// TestTaskTemplateNamesOfEachLibrary checks that the error names the first wrong
// file of each library, and no template that lacks a field.
func TestTaskTemplateNamesOfEachLibrary(t *testing.T) {
	t.Parallel()
	env := templateEnv(t, libFiles{tmplFolder + tmplRelease + ".md": "no fields"},
		libFiles{tmplFolder + "a.txt": "x", tmplFolder + "b.txt": "x"},
		libFiles{tmplFolder + "c.txt": "x"})
	_, err := resolve.TaskTemplates(env)
	want := errors.Join(
		&resolve.TaskTemplateNameError{File: libOne + ":" + tmplFolder + "a.txt"},
		&resolve.TaskTemplateNameError{File: libTwo + ":" + tmplFolder + "c.txt"},
	).Error()
	if err == nil || err.Error() != want {
		t.Errorf("err = %v, want\n%s", err, want)
	}
}

// briefHeaderOf returns the text of change-brief up to and including the line
// of HOW TO REPORT, that is, the header fields of a member brief.
func briefHeaderOf(t *testing.T) string {
	t.Helper()
	text := coreTemplateText(t, tmplChangeBrief)
	i := strings.Index(text, "HOW TO REPORT:")
	if i < 0 {
		t.Fatal("change-brief has no HOW TO REPORT")
	}
	j := strings.Index(text[i:], "\n")
	return text[:i+j+1]
}

// TestTaskTemplateNewBriefHeader checks A29 and C38: a new template whose name
// ends in -brief holds the header fields of the core member briefs, and a new
// name that does not end in -brief needs no header.
func TestTaskTemplateNewBriefHeader(t *testing.T) {
	t.Parallel()
	header := briefHeaderOf(t)
	const file = "project:task-templates/release-brief.md"
	const core = "core:task-templates/change-brief.md"
	cases := []struct {
		name, template, body string
		wantErr              string
	}{
		{"with the header", tmplRelease, header + "RELEASE: <the release>\n", ""},
		{
			"a field removed", tmplRelease, dropLine(t, header, "LEAD:"),
			"template release-brief: " + file + " lacks the field LEAD of " + core,
		},
		{
			"two fields swapped", tmplRelease, swapLines(t, header, "SCOPE:", "OUT OF SCOPE:"),
			"template release-brief: " + file + " has the field OUT OF SCOPE out of order",
		},
		{
			"the last field of the header removed", tmplRelease, dropLine(t, header, "HOW TO REPORT:"),
			"template release-brief: " + file + " lacks the field HOW TO REPORT of " + core,
		},
		{"not a brief", "notes", "A note with no field.\n", ""},
	}
	compared := testutil.CountCases(t, 5)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			env := templateEnv(t, libFiles{tmplFolder + c.template + ".md": c.body}, nil, nil)
			list, err := resolve.TaskTemplates(env)
			if c.wantErr == "" {
				if err != nil {
					t.Fatal(err)
				}
				const wantTemplates = 11
				if len(list) != wantTemplates {
					t.Errorf("%d templates, want %d: the 10 of the core and the new one", len(list), wantTemplates)
				}
				return
			}
			if !errors.Is(err, resolve.ErrTaskTemplateFields) || err.Error() != c.wantErr {
				t.Errorf("err = %v, want ErrTaskTemplateFields with the text %q", err, c.wantErr)
			}
		})
	}
}

// TestTaskTemplatesIgnoreLosers checks that only the template that wins is
// compared with the core: a bad template of an extension library that a
// project template replaces does not fail.
func TestTaskTemplatesIgnoreLosers(t *testing.T) {
	t.Parallel()
	file := tmplFolder + tmplReport + ".md"
	env := templateEnv(t, libFiles{file: coreTemplateText(t, tmplReport)}, libFiles{file: "no fields\n"}, nil)
	list, err := resolve.TaskTemplates(env)
	if err != nil {
		t.Fatal(err)
	}
	if got := byName(t, list, tmplReport); got.Library != libProject {
		t.Errorf("report comes from %q, want the project", got.Library)
	}
	_, err = os.Stat(filepath.Join(env.Project.Root, libOne, file))
	if err != nil {
		t.Errorf("the losing file is not in the fixture: %v", err)
	}
}

// TestTaskTemplatesReadErrors checks that a task-templates folder that cannot
// be read and a template that cannot be read are errors that name the library,
// and that a library of project.yaml that the set lacks gives no template.
func TestTaskTemplatesReadErrors(t *testing.T) {
	t.Parallel()
	const name = "status.md"
	cases := []struct {
		name  string
		setup func(t *testing.T, dir string)
		want  string
		is    error
	}{
		{"a file in place of the folder", func(t *testing.T, dir string) {
			t.Helper()
			writeFiles(t, dir, libFiles{"task-templates": "x"})
		}, "library project: ", syscall.ENOTDIR},
		{"a link out of the library", func(t *testing.T, dir string) {
			t.Helper()
			outside := filepath.Join(t.TempDir(), name)
			writeFiles(t, filepath.Dir(outside), libFiles{name: "x"})
			link(t, outside, filepath.Join(dir, "task-templates", name))
		}, "task template project:task-templates/status.md: ", nil},
		{"an unreadable file", func(t *testing.T, dir string) {
			t.Helper()
			if os.Geteuid() == 0 {
				t.Skip("root reads a file of mode 0")
			}
			writeFiles(t, dir, libFiles{"task-templates/" + name: "x"})
			err := os.Chmod(filepath.Join(dir, "task-templates", name), 0)
			if err != nil {
				t.Fatal(err)
			}
		}, "task template project:task-templates/status.md: ", fs.ErrPermission},
	}
	compared := testutil.CountCases(t, 3)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			env := templateEnv(t, nil, nil, nil)
			c.setup(t, env.Project.Dir)
			_, err := resolve.TaskTemplates(env)
			if err == nil || !strings.Contains(err.Error(), c.want) || c.is != nil && !errors.Is(err, c.is) {
				t.Errorf("err = %v, want %q matching %v", err, c.want, c.is)
			}
		})
	}
	t.Run("a library that the set lacks", func(t *testing.T) {
		t.Parallel()
		env := templateEnv(t, nil, nil, nil)
		env.Project.Libraries = append(env.Project.Libraries, projectLib("gone"))
		list, err := resolve.TaskTemplates(env)
		const wantTemplates = 10
		if err != nil || len(list) != wantTemplates {
			t.Errorf("%d templates, err = %v; want %d and no error", len(list), err, wantTemplates)
		}
	})
}

// link makes a symbolic link at path to target.
func link(t *testing.T, target, path string) {
	t.Helper()
	err := os.MkdirAll(filepath.Dir(path), 0o700)
	if err == nil {
		err = os.Symlink(target, path)
	}
	if err != nil {
		t.Fatal(err)
	}
}
