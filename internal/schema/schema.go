// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package schema checks schema versions and validates each input format of
// agent-team against an embedded JSON Schema.
package schema

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"gopkg.in/yaml.v3"
)

// Current is the schema version that this agent-team writes and the highest
// that it reads. It also reads version 1. A file with a higher version is
// refused.
const Current = 2

// idPrefix is the base of the $id of each embedded schema.
const idPrefix = "https://agent-team.invalid/schemas/"

// Kind names an input format. The value is the name of the schema file.
type Kind string

// The input formats.
const (
	Library      Kind = "library"
	Project      Kind = "project"
	Lock         Kind = "lock"
	PersonaLayer Kind = "persona-layer"
	Persona      Kind = "persona"
	TeamLayer    Kind = "team-layer"
	Team         Kind = "team"
	Capability   Kind = "capability"
	// Protocol is the header of a protocol file.
	Protocol Kind = "protocol"
)

//go:embed schemas/*.json
var schemaFS embed.FS

// compiled holds the schemas compiled from schemaFS. It is immutable after
// the first call.
//
//nolint:gochecknoglobals // immutable after first use
var compiled = sync.OnceValues(compileAll)

// ErrUnsupportedSchema matches the [*VersionError] that [CheckVersion]
// returns.
var ErrUnsupportedSchema = errors.New("unsupported schema version")

// ErrInvalid matches the [*ValidationError] that [Validate] returns.
var ErrInvalid = errors.New("invalid document")

// VersionError reports a file with a schema version that is newer than
// [Current]. It matches [ErrUnsupportedSchema]. A *VersionError is safe for
// concurrent reads.
type VersionError struct {
	File    string // File is the name of the file.
	Version int    // Version is the schema version of the file.
}

// Error returns the message "<file> uses schema N; this agent-team reads up
// to M; upgrade agent-team".
func (e *VersionError) Error() string {
	if e == nil {
		return ErrUnsupportedSchema.Error()
	}
	return fmt.Sprintf("%s uses schema %d; this agent-team reads up to %d; upgrade agent-team",
		e.File, e.Version, Current)
}

// Unwrap returns [ErrUnsupportedSchema].
func (*VersionError) Unwrap() error { return ErrUnsupportedSchema }

// ValidationError reports a document that does not match its schema. It
// matches [ErrInvalid]. A *ValidationError is safe for concurrent reads.
type ValidationError struct {
	File    string // File is the name of the file.
	Path    string // Path is the JSON pointer of the problem; the root is "/".
	Message string // Message describes the problem.
}

// Error returns "<file>: <path>: <message>".
func (e *ValidationError) Error() string {
	if e == nil {
		return ErrInvalid.Error()
	}
	return e.File + ": " + e.Path + ": " + e.Message
}

// Unwrap returns [ErrInvalid].
func (*ValidationError) Unwrap() error { return ErrInvalid }

// kinds lists each Kind, in the order of the files.
func kinds() []Kind {
	return []Kind{Library, Project, Lock, PersonaLayer, Persona, TeamLayer, Team, Capability, Protocol}
}

func compileAll() (map[Kind]*jsonschema.Schema, error) {
	c := jsonschema.NewCompiler()
	for _, k := range kinds() {
		data, err := schemaFS.ReadFile("schemas/" + string(k) + ".json")
		if err != nil {
			return nil, fmt.Errorf("read schema %s: %w", k, err)
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("parse schema %s: %w", k, err)
		}
		err = c.AddResource(idPrefix+string(k)+".json", doc)
		if err != nil {
			return nil, fmt.Errorf("add schema %s: %w", k, err)
		}
	}
	out := make(map[Kind]*jsonschema.Schema, len(kinds()))
	for _, k := range kinds() {
		s, err := c.Compile(idPrefix + string(k) + ".json")
		if err != nil {
			return nil, fmt.Errorf("compile schema %s: %w", k, err)
		}
		out[k] = s
	}
	return out, nil
}

// ErrManyDocuments matches the error that [DecodeYAML] returns for a file with more
// than one YAML document.
var ErrManyDocuments = errors.New("yaml: more than one document: put each key in the first one")

// ErrNotPointer matches the error that [DecodeYAML] returns when out is nil, a nil
// pointer or no pointer.
var ErrNotPointer = errors.New("no pointer to a value")

// DecodeYAML decodes the one YAML document in data into out, a pointer. It reads all
// of data: more text would be lost with no message. Data with no document leaves out as
// it is. A second document, also an empty one, gives an error that matches
// [ErrManyDocuments]. An out that is nil, a nil pointer or no pointer gives an error that
// matches [ErrNotPointer]. Each error starts with file. Safe for concurrent use.
func DecodeYAML(file string, data []byte, out any) error {
	if v := reflect.ValueOf(out); v.Kind() != reflect.Pointer || v.IsNil() {
		return fmt.Errorf("%s: decode YAML into %T: %w", file, out, ErrNotPointer)
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	err := dec.Decode(out)
	if err == nil {
		var more yaml.Node
		err = dec.Decode(&more)
		if err == nil {
			err = ErrManyDocuments
		}
	}
	if errors.Is(err, io.EOF) {
		return nil
	}
	return fmt.Errorf("%s: %w", file, err)
}

// CheckVersion reports an error when v is newer than [Current]. The value 0
// means that the file has no schema field and counts as 1. The error is a
// [*VersionError] that matches [ErrUnsupportedSchema], and its message starts
// with file. Safe for concurrent use.
func CheckVersion(file string, v int) error {
	if v > Current {
		return &VersionError{File: file, Version: v}
	}
	return nil
}

// Validate checks doc against the schema of k. It first round-trips doc
// through encoding/json, so the document can come from a YAML decoder or be a
// Go value with JSON tags. A nil doc is the JSON value null. A document that
// does not match is reported as a [*ValidationError]; its message starts with
// file and names the JSON path of the first problem, for example
// "team.yaml: /members/lead: ...". The root is "/". An unknown k is also a
// [*ValidationError]. The error matches [ErrInvalid]. Safe for concurrent use.
func Validate(k Kind, file string, doc any) error {
	schemas, err := compiled()
	if err != nil {
		return fmt.Errorf("%s: load schemas: %w", file, err)
	}
	s, ok := schemas[k]
	if !ok {
		return &ValidationError{File: file, Path: "/", Message: fmt.Sprintf("unknown schema kind %q", string(k))}
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("%s: encode document: %w", file, err)
	}
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("%s: decode document: %w", file, err)
	}
	err = s.Validate(inst)
	if err == nil {
		return nil
	}
	var verr *jsonschema.ValidationError
	if !errors.As(err, &verr) {
		return fmt.Errorf("%s: %w", file, err)
	}
	for _, u := range verr.BasicOutput().Errors {
		if u.Error != nil {
			loc := u.InstanceLocation
			if loc == "" {
				loc = "/"
			}
			return &ValidationError{File: file, Path: loc, Message: u.Error.String()}
		}
	}
	return fmt.Errorf("%s: %w", file, err)
}
