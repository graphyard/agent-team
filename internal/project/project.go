// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package project reads the project file .agent-team/project.yaml and reads,
// writes and checks the lock file agent-team.lock.
package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/graphyard/agent-team/internal/schema"
)

const (
	// DirName is the name of the project folder inside the project root.
	DirName = ".agent-team"
	// SessionsDir is the name of the folder of built sessions inside DirName.
	SessionsDir = "sessions"
	// StateDir is the name of the folder of tool state inside DirName.
	StateDir = "state"

	projectFile = "project.yaml"
	errFmt      = "%s: %w"
)

// TeamStateDir returns the folder of the tool state of the team name, in the
// .agent-team folder dir of its project: "<dir>/state/<name>". The state
// outlives each session. Safe for concurrent use.
func TeamStateDir(dir, name string) string { return filepath.Join(dir, StateDir, name) }

// ErrNoProject matches the error that [Find] returns when no project file
// exists.
var ErrNoProject = errors.New("no .agent-team/project.yaml found")

// errNoSettings is the error of decode for a file that is empty or null.
var errNoSettings = errors.New("has no settings")

// ErrNilArgument matches the error that an exported function of this package
// returns for a nil project or lock.
var ErrNilArgument = errors.New("nil argument")

// ErrInvalidProject matches the [*LibraryNameError] that [Find] returns for a
// library name that is reserved or listed twice, and its error for a name in
// pass_env that the members cannot get.
var ErrInvalidProject = errors.New("invalid project")

// LibraryNameError reports a library name in project.yaml that is reserved or
// used twice. It matches [ErrInvalidProject]. A *LibraryNameError is safe for
// concurrent reads.
type LibraryNameError struct {
	File   string // File is the path of project.yaml.
	Name   string // Name is the library name.
	Reason string // Reason is "reserved" or "duplicate".
}

// Error returns "<file>: library name <name> is <reason>".
func (e *LibraryNameError) Error() string {
	if e == nil {
		return ErrInvalidProject.Error()
	}
	return fmt.Sprintf("%s: library name %s is %s", e.File, e.Name, e.Reason)
}

// Unwrap returns [ErrInvalidProject].
func (*LibraryNameError) Unwrap() error { return ErrInvalidProject }

// LibSpec is one library that project.yaml lists. The zero value is an empty
// entry. A LibSpec is safe for concurrent reads.
type LibSpec struct {
	// Name is the library name.
	Name string
	// Git is the git URL of the library, or a path. A relative path counts from Root of
	// the project.
	Git string
	// Ref is a tag, branch or commit.
	Ref string
}

// Project is the content of a project file. The zero value is an empty
// project without a root. A Project is safe for concurrent reads.
type Project struct {
	// Root is the folder that holds .agent-team.
	Root string
	// Dir is Root/.agent-team.
	Dir string
	// Libraries lists the extension libraries, in file order.
	Libraries []LibSpec
	// DefaultTeam is the default team reference, or empty.
	DefaultTeam string
	// PassEnv holds the names of pass_env, sorted: variables of the shell that
	// agent-team start passes to the members.
	PassEnv []string
	// Pins maps a source name to the tag or commit that project.yaml pins it
	// to; nil when there are no pins.
	Pins map[string]string
	// RebuiltFiles holds the patterns of the files that git ignores and that a
	// rebuild makes again, in the syntax of .gitignore and in file order; nil
	// when there are none.
	RebuiltFiles []string
}

type libDoc struct {
	Name string `yaml:"name"`
	Git  string `yaml:"git"`
	Ref  string `yaml:"ref"`
}

type projectDoc struct {
	Libraries   []libDoc `yaml:"libraries"`
	DefaultTeam string   `yaml:"default_team"`
	PassEnv     []string `yaml:"pass_env"`
	Sources     map[string]struct {
		Ref string `yaml:"ref"`
	} `yaml:"sources"`
	RebuiltFiles []string `yaml:"rebuilt_files"`
}

// decode checks the schema version and the schema of the YAML in data, then
// decodes it into out. The file name is used in errors. A file with nothing in it
// gives errNoSettings: the caller knows what the user has to do.
func decode(kind schema.Kind, file string, data []byte, out any) error {
	var raw any
	err := schema.DecodeYAML(file, data, &raw)
	if err != nil {
		return err
	}
	if raw == nil {
		return errNoSettings
	}
	var head struct {
		Schema int `yaml:"schema"`
	}
	// A document that is not a mapping leaves head empty and fails Validate.
	err = schema.DecodeYAML(file, data, &head)
	if err != nil {
		head.Schema = 0
	}
	err = schema.CheckVersion(file, head.Schema)
	if err != nil {
		return err
	}
	err = schema.Validate(kind, file, raw)
	if err != nil {
		return err
	}
	return schema.DecodeYAML(file, data, out)
}

// Find looks for .agent-team/project.yaml in start and each parent folder,
// and reads the first one it finds. A relative start is made absolute. The
// file must match the project schema, the library names must not be
// "core", "project" or "source" and must be unique, and pass_env must not have a
// name that agent-team sets for the members or keeps from them, which gives an
// error that matches [ErrInvalidProject]. A missing file gives the error
// "no .agent-team/project.yaml found from <start>" with the next step. A file
// that is empty or null gives an error that says what to write; a schema
// problem gives a [*schema.ValidationError] or [*schema.VersionError]; a bad
// name gives a [*LibraryNameError]. Safe for concurrent use.
func Find(start string) (*Project, error) {
	abs, err := filepath.Abs(start)
	if err != nil {
		return nil, fmt.Errorf(errFmt, start, err)
	}
	for dir := abs; ; {
		file := filepath.Join(dir, DirName, projectFile)
		data, rerr := os.ReadFile(file) //nolint:gosec // path built from the caller's start folder
		if rerr == nil {
			return parse(dir, file, data)
		}
		if !errors.Is(rerr, os.ErrNotExist) {
			return nil, fmt.Errorf(errFmt, file, rerr)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil, fmt.Errorf("%w from %s: go to your project, "+
				"or run agent-team init in the root of your git repository", ErrNoProject, start)
		}
		dir = parent
	}
}

// notPassed returns the reason why the members cannot get the variable name of
// the caller, or "" (ADR 0053).
func notPassed(name string) string {
	starts := func(prefix string) bool { return strings.HasPrefix(name, prefix) }
	switch {
	case starts("HC_"), starts("CLAUDE"), starts("ANTHROPIC_"), name == "AI_AGENT":
		return "it is a login or a setting of the Claude session or the core of the caller"
	case starts("GIT_CONFIG_"), name == "XDG_CONFIG_HOME", name == "XDG_STATE_HOME",
		name == "AGENT_TEAM_USER_CLAUDE_DIR", name == "AGENT_TEAM_MEMBER_ENV",
		name == "AGENT_TEAM_PROGRAM", name == "AGENT_TEAM_CLAUDE_TRIED", name == "DISABLE_AUTOUPDATER":
		return "agent-team sets it for each member"
	default:
		return ""
	}
}

// firstSetting returns the line that each project file can start with.
func firstSetting() string { return fmt.Sprintf("schema: %d", schema.Current) }

func parse(root, file string, data []byte) (*Project, error) {
	var doc projectDoc
	err := decode(schema.Project, file, data, &doc)
	if errors.Is(err, errNoSettings) {
		return nil, fmt.Errorf("%s %w: write the line %s in it", file, err, firstSetting())
	}
	if err != nil {
		return nil, err
	}
	p := &Project{
		Root: root, Dir: filepath.Join(root, DirName), DefaultTeam: doc.DefaultTeam, RebuiltFiles: doc.RebuiltFiles,
	}
	for name, pin := range doc.Sources {
		if p.Pins == nil {
			p.Pins = map[string]string{}
		}
		p.Pins[name] = pin.Ref
	}
	p.PassEnv = slices.Sorted(slices.Values(doc.PassEnv))
	for _, name := range p.PassEnv {
		if reason := notPassed(name); reason != "" {
			return nil, fmt.Errorf("%w: %s: pass_env has %s: %s", ErrInvalidProject, file, name, reason)
		}
	}
	seen := map[string]bool{}
	for _, l := range doc.Libraries {
		reason := ""
		if l.Name == "core" || l.Name == "project" || l.Name == "source" {
			reason = "reserved"
		} else if seen[l.Name] {
			reason = "duplicate"
		}
		if reason != "" {
			return nil, &LibraryNameError{File: file, Name: l.Name, Reason: reason}
		}
		seen[l.Name] = true
		p.Libraries = append(p.Libraries, LibSpec(l))
	}
	return p, nil
}
