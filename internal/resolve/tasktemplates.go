// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/taskfile"
)

// TaskTemplateFolder is the name of the folder of the task file templates in
// a library, and in the folder of a machine of a session.
const TaskTemplateFolder = "task-templates"

// templateExt is the extension of a task file template.
const templateExt = ".md"

// briefTemplateSuffix ends the name of a template for a brief, and
// briefHeaderEnd is the last field of the header that each brief has.
const (
	briefTemplateSuffix = "-brief"
	briefHeaderEnd      = "HOW TO REPORT"
	briefHeaderSource   = "change-brief"
)

// templateName matches the name of a task file template, without its
// extension.
var templateName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// ErrTaskTemplateFields matches the [*TaskTemplateFieldsError] for a task file
// template that replaces a core template, or is a new template for a brief,
// and does not keep the field lines of the template that it follows.
var ErrTaskTemplateFields = errors.New("task template lacks a field")

// ErrTaskTemplateName matches the [*TaskTemplateNameError] for an entry of a
// task-templates folder that is not a file <name>.md with a valid name.
var ErrTaskTemplateName = errors.New("bad task template file name")

// TaskTemplateFieldsKind names why a template does not keep a field line of
// the core. The zero value is not a valid kind. A TaskTemplateFieldsKind is
// safe for concurrent reads.
type TaskTemplateFieldsKind string

// The reasons of a [TaskTemplateFieldsError].
const (
	// TaskTemplateFieldsMissing is a core field line that the template lacks.
	TaskTemplateFieldsMissing TaskTemplateFieldsKind = "missing"
	// TaskTemplateFieldsOutOfOrder is a core field line that the template has
	// before a field line that must come before it.
	TaskTemplateFieldsOutOfOrder TaskTemplateFieldsKind = "out-of-order"
)

// TaskTemplateFieldsError reports a template that does not keep the field lines
// of the core template that it replaces, or of the core member briefs. It
// matches [ErrTaskTemplateFields]. The zero value names no template. A
// *TaskTemplateFieldsError is safe for concurrent reads.
type TaskTemplateFieldsError struct {
	Kind     TaskTemplateFieldsKind // Kind tells why the field does not count.
	Template string                 // Template is the name of the template.
	File     string                 // File is the display name of the template file, "<library>:<path>".
	Field    string                 // Field is the first core field line that fails.
	Core     string                 // Core is the display name of the core file that has the field.
}

// Error returns "template <name>: <file> lacks the field <field> of <core
// file>" for [TaskTemplateFieldsMissing], and otherwise "template <name>:
// <file> has the field <field> out of order". A nil e returns the text of
// [ErrTaskTemplateFields].
func (e *TaskTemplateFieldsError) Error() string {
	if e == nil {
		return ErrTaskTemplateFields.Error()
	}
	at := "template " + e.Template + ": " + e.File
	if e.Kind == TaskTemplateFieldsOutOfOrder {
		return at + " has the field " + e.Field + " out of order"
	}
	return at + " lacks the field " + e.Field + " of " + e.Core
}

// Unwrap returns [ErrTaskTemplateFields].
func (*TaskTemplateFieldsError) Unwrap() error { return ErrTaskTemplateFields }

// TaskTemplateNameError reports an entry of a task-templates folder that is not
// a file <name>.md, where the name is a lowercase letter and then lowercase
// letters, digits and "-". It matches [ErrTaskTemplateName]. The zero value
// names no file. A *TaskTemplateNameError is safe for concurrent reads.
type TaskTemplateNameError struct {
	File string // File is the display name of the entry, "<library>:<path>".
}

// Error returns "<file>: a task template is a file <name>.md, with a name of
// lowercase letters, digits and "-" that starts with a letter". A nil e returns
// the text of [ErrTaskTemplateName].
func (e *TaskTemplateNameError) Error() string {
	if e == nil {
		return ErrTaskTemplateName.Error()
	}
	return e.File + `: a task template is a file <name>.md, with a name of lowercase letters, digits and "-" ` +
		"that starts with a letter"
}

// Unwrap returns [ErrTaskTemplateName].
func (*TaskTemplateNameError) Unwrap() error { return ErrTaskTemplateName }

// TaskTemplate is a task file template in effect: the file that won for its
// name. The zero value is an empty template. A TaskTemplate is safe for
// concurrent reads.
type TaskTemplate struct {
	Name    string // Name is the name of the file without ".md".
	Library string // Library is the name of the library of the file.
	Path    string // Path is the slash path of the file below the folder of its library.
	Version string // Version is the version that the manifest records, as for a [Source].
	Data    []byte // Data is the content of the file.
}

// TaskTemplates returns the task file templates in effect, sorted by name:
// for each name that a library has, the file that wins in the order of the
// lookup of a capability without a library (the project, the extension
// libraries in project.yaml order, then core; the first match wins). A
// library with no task-templates folder has no template. An entry of a
// task-templates folder that is not a file <name>.md returns a
// [*TaskTemplateNameError], also when a template of an earlier library
// replaces it. A template that replaces a core template must have each field
// line of the core template, in the same relative order, and a new template
// whose name ends in "-brief" must start with the header fields of the core
// change-brief up to "HOW TO REPORT"; otherwise the error is a
// [*TaskTemplateFieldsError]. A nil env, env.Libs or env.Project returns
// [ErrNilArgument]. The result holds its own copy of each content.
func TaskTemplates(env *Env) ([]TaskTemplate, error) {
	if env == nil || env.Libs == nil || env.Project == nil {
		return nil, fmt.Errorf("task templates: %w", ErrNilArgument)
	}
	order := []string{projectLib}
	for _, l := range env.Project.Libraries {
		order = append(order, l.Name)
	}
	order = append(order, coreLib)
	won := map[string]TaskTemplate{}
	core := map[string]TaskTemplate{}
	for _, name := range order {
		lib, err := env.Libs.Get(name)
		if err != nil {
			continue
		}
		list, err := libraryTaskTemplates(env.Libs, lib)
		if err != nil {
			return nil, err
		}
		for _, tt := range list {
			if _, ok := won[tt.Name]; !ok {
				won[tt.Name] = tt
			}
			if name == coreLib {
				core[tt.Name] = tt
			}
		}
	}
	names := make([]string, 0, len(won))
	for name := range won {
		names = append(names, name)
	}
	slices.Sort(names)
	out := make([]TaskTemplate, len(names))
	for i, name := range names {
		out[i] = won[name]
		err := checkTaskTemplate(&out[i], core)
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// libraryTaskTemplates reads the task-templates folder of lib.
func libraryTaskTemplates(libs *library.Set, lib *library.Library) ([]TaskTemplate, error) {
	entries, err := os.ReadDir(filepath.Join(lib.Root, TaskTemplateFolder))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("library %s: %w", lib.Name, err)
	}
	var out []TaskTemplate
	for _, e := range entries {
		rel := path.Join(TaskTemplateFolder, e.Name())
		name, ok := strings.CutSuffix(e.Name(), templateExt)
		if !ok || e.IsDir() || !templateName.MatchString(name) {
			return nil, &TaskTemplateNameError{File: lib.Name + ":" + rel}
		}
		abs, _, err := libs.File(library.Ref{Lib: lib.Name, Path: rel}, templateExt)
		if err != nil {
			return nil, fmt.Errorf("task template %s:%s: %w", lib.Name, rel, err)
		}
		data, err := os.ReadFile(abs) //nolint:gosec // the path is a file of a library, checked by Set.File
		if err != nil {
			return nil, fmt.Errorf("task template %s:%s: %w", lib.Name, rel, err)
		}
		out = append(out, TaskTemplate{Name: name, Library: lib.Name, Path: rel, Version: fileVersion(lib), Data: data})
	}
	return out, nil
}

// checkTaskTemplate checks that tt keeps the field lines of the core template
// of its name, or, for a new name that ends in "-brief", the header fields of
// the core member briefs. A template with no core template to follow passes.
// core holds each template of the core library by name.
func checkTaskTemplate(tt *TaskTemplate, core map[string]TaskTemplate) error {
	follow, ok := core[tt.Name]
	want := headerNames(follow.Data)
	switch {
	case ok:
	case strings.HasSuffix(tt.Name, briefTemplateSuffix):
		follow, ok = core[briefHeaderSource]
		if !ok {
			return nil
		}
		want = briefHeader(headerNames(follow.Data))
	default:
		return nil
	}
	field, kind := misplacedField(want, headerNames(tt.Data))
	if kind == "" {
		return nil
	}
	return &TaskTemplateFieldsError{
		Kind: kind, Template: tt.Name, File: tt.Library + ":" + tt.Path, Field: field,
		Core: coreLib + ":" + follow.Path,
	}
}

// headerNames returns the names of the field lines of the header of a template.
func headerNames(data []byte) []string {
	fields := taskfile.HeaderFields(data)
	names := make([]string, len(fields))
	for i, f := range fields {
		names[i] = f.Name
	}
	return names
}

// briefHeader returns the fields of a core brief up to and including the last
// field of the header that each brief has.
func briefHeader(fields []string) []string {
	if i := slices.Index(fields, briefHeaderEnd); i >= 0 {
		return fields[:i+1]
	}
	return fields
}

// misplacedField returns the first field of want that got lacks, or has before
// a field that must come before it, and the reason. The kind is empty when got
// holds each field of want in order; got may hold other fields.
func misplacedField(want, got []string) (string, TaskTemplateFieldsKind) {
	pos := 0
	for _, f := range want {
		i := slices.Index(got[pos:], f)
		if i < 0 {
			if slices.Contains(got, f) {
				return f, TaskTemplateFieldsOutOfOrder
			}
			return f, TaskTemplateFieldsMissing
		}
		pos += i + 1
	}
	return "", ""
}
