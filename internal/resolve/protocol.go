// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/schema"
	"github.com/graphyard/agent-team/internal/taskfile"
)

// The protocol files of a library.
const (
	protocolFolder = "protocols"
	protocolExt    = ".md"
)

// maxLimit is the largest value of a limit of a protocol.
const maxLimit = 999999999

// The levels of the heading lines of a protocol file.
const (
	titleHeading   = 1
	sectionHeading = 2
)

// newline ends each line of a protocol file.
const newline = "\n"

// unknownToken is the token of a value of an enum that is no kind.
const unknownToken = "unknown"

// errSecondDocument is the error of a header that holds more than one YAML
// document.
var errSecondDocument = errors.New("yaml: the header has more than one document")

// ErrProtocol matches the [*ProtocolError] for a protocol file that does not
// follow the format of protocols.
var ErrProtocol = errors.New("invalid protocol")

// ProtocolErrorKind is a kind of defect of a protocol file. The zero value is
// no kind. A ProtocolErrorKind is safe for concurrent reads.
type ProtocolErrorKind int

// The kinds of defect of a protocol file. The rule of each kind is in section
// 7.9 of the configuration generator design.
const (
	// ProtocolNoHeader is a file whose first line is not a "---" line.
	ProtocolNoHeader ProtocolErrorKind = iota + 1
	// ProtocolOpenHeader is a header with no closing "---" line.
	ProtocolOpenHeader
	// ProtocolSelfNeed is a role that needs itself.
	ProtocolSelfNeed
	// ProtocolLimitTooLarge is a limit of more than 999999999.
	ProtocolLimitTooLarge
	// ProtocolTextBeforeRole is text before the first role section.
	ProtocolTextBeforeRole
	// ProtocolHeadingForm is a level-2 heading that is not "## <role>".
	ProtocolHeadingForm
	// ProtocolUndeclaredRole is a section of a role that the header does not
	// declare.
	ProtocolUndeclaredRole
	// ProtocolSecondSection is a second section of one role.
	ProtocolSecondSection
	// ProtocolEmptySection is a section with no text.
	ProtocolEmptySection
)

// protocolKindNames are the tokens of the kinds, in the order of the
// constants.
func protocolKindNames() []string {
	return []string{
		"no-header", "open-header", "self-need", "limit-too-large", "text-before-role", "heading-form",
		"undeclared-role", "second-section", "empty-section",
	}
}

// String returns the token of k, for example "empty-section", or "unknown" for
// a value that is not a kind.
func (k ProtocolErrorKind) String() string { return tokenOf(protocolKindNames(), int(k)) }

// tokenOf returns the token of the enum value k, whose tokens are names from
// the value 1, or "unknown".
func tokenOf(names []string, k int) string {
	if k < 1 || k > len(names) {
		return unknownToken
	}
	return names[k-1]
}

// ProtocolError reports a protocol file that does not follow the format of
// protocols. It matches [ErrProtocol]. The zero value names no file and no
// kind. A *ProtocolError is safe for concurrent reads.
type ProtocolError struct {
	Kind  ProtocolErrorKind // Kind is the kind of the defect.
	File  string            // File is the display name of the file.
	Line  int               // Line is the line of the defect, from 1; 0 means that the message has no line.
	Role  string            // Role is the role of the defect, or empty.
	Limit string            // Limit is the limit of the defect, or empty.
}

// Error returns "<file>:<line>: <problem>", or "<file>: <problem>" when Line
// is 0. A nil e and a zero Kind give the text of [ErrProtocol].
func (e *ProtocolError) Error() string {
	if e == nil {
		return ErrProtocol.Error()
	}
	var problem string
	switch e.Kind {
	case ProtocolNoHeader:
		problem = `no header; a protocol starts with a "---" line`
	case ProtocolOpenHeader:
		problem = `the header has no closing "---" line`
	case ProtocolSelfNeed:
		problem = "role " + e.Role + " needs itself"
	case ProtocolLimitTooLarge:
		problem = "limit " + e.Limit + " is more than " + strconv.Itoa(maxLimit)
	case ProtocolTextBeforeRole:
		problem = "text before the first role section"
	case ProtocolHeadingForm:
		problem = `a level-2 heading is "## <role>"`
	case ProtocolUndeclaredRole:
		problem = "the header does not declare the role " + e.Role
	case ProtocolSecondSection:
		problem = "a second section of role " + e.Role
	case ProtocolEmptySection:
		problem = "role " + e.Role + " has no text"
	default:
		return ErrProtocol.Error()
	}
	if e.Line > 0 {
		return e.File + ":" + strconv.Itoa(e.Line) + ": " + problem
	}
	return e.File + ": " + problem
}

// Unwrap returns [ErrProtocol].
func (*ProtocolError) Unwrap() error { return ErrProtocol }

// ErrIncludeRole matches the [*IncludeRoleError] for an include whose path and
// role do not name a section of a protocol.
var ErrIncludeRole = errors.New("invalid include of a role")

// IncludeRoleKind is a kind of defect of an include of a role. The zero value
// is no kind. An IncludeRoleKind is safe for concurrent reads.
type IncludeRoleKind int

// The kinds of defect of an include of a role.
const (
	// IncludeRoleFileName is a file below protocols/ whose path is not
	// protocols/<name>.md.
	IncludeRoleFileName IncludeRoleKind = iota + 1
	// IncludeRoleMissing is a protocol with no role.
	IncludeRoleMissing
	// IncludeRoleNotProtocol is a role on a file that is not a protocol.
	IncludeRoleNotProtocol
	// IncludeRoleNoSection is a role that has no section in the file.
	IncludeRoleNoSection
)

// includeRoleKindNames are the tokens of the kinds, in the order of the
// constants.
func includeRoleKindNames() []string {
	return []string{"file-name", "missing-role", "not-protocol", "no-section"}
}

// String returns the token of k, for example "no-section", or "unknown" for a
// value that is not a kind.
func (k IncludeRoleKind) String() string { return tokenOf(includeRoleKindNames(), int(k)) }

// IncludeRoleError reports an include whose path and role do not name a
// section of a protocol. It matches [ErrIncludeRole]. The zero value names no
// file and no kind. A *IncludeRoleError is safe for concurrent reads.
type IncludeRoleError struct {
	Kind IncludeRoleKind // Kind is the kind of the defect.
	File string          // File is the display name of the file that has the include.
	Path string          // Path is the path of the include as written, without the role.
	Role string          // Role is the text after the first "#", or empty.
}

// Error returns "<file>: include of <path>: <problem>", with "#<role>" after
// the path for a role that the include cannot take. A nil e and a zero Kind
// give the text of [ErrIncludeRole].
func (e *IncludeRoleError) Error() string {
	if e == nil {
		return ErrIncludeRole.Error()
	}
	spec := e.Path
	var problem string
	switch e.Kind {
	case IncludeRoleFileName:
		problem = `a protocol is protocols/<name>.md, with a name of lowercase letters, digits and "-"`
	case IncludeRoleMissing:
		problem = "a protocol needs a role, as " + e.Path + "#<role>"
	case IncludeRoleNotProtocol:
		spec, problem = e.Path+"#"+e.Role, "only a protocol takes a role"
	case IncludeRoleNoSection:
		spec, problem = e.Path+"#"+e.Role, "the file has no section for role "+e.Role
	default:
		return ErrIncludeRole.Error()
	}
	return e.File + ": include of " + spec + ": " + problem
}

// Unwrap returns [ErrIncludeRole].
func (*IncludeRoleError) Unwrap() error { return ErrIncludeRole }

// includeTarget is the file and the role that one include names.
type includeTarget struct {
	abs      string
	lib      *library.Library
	path     string // the path as written, without the role
	role     string
	protocol string // the name of the protocol, or "" for another file
}

// includeTargetOf returns the target of the include of the file abs of lib,
// written as spec in the file self, and checks its role. A file below
// protocols/ is a protocol, and each include of it has a role. Each other
// include has none. A nil lib marks a file of no library.
func includeTargetOf(abs string, lib *library.Library, spec, self string) (includeTarget, error) {
	path, role, hasRole := library.SplitInclude(spec)
	t := includeTarget{abs: abs, lib: lib, path: path, role: role}
	fail := func(k IncludeRoleKind) (includeTarget, error) {
		return includeTarget{}, &IncludeRoleError{Kind: k, File: self, Path: path, Role: role}
	}
	name, below := "", false
	if lib != nil {
		rel, err := filepath.Rel(lib.Root, abs)
		if err == nil {
			name, below = strings.CutPrefix(filepath.ToSlash(rel), protocolFolder+"/")
		}
	}
	if !below {
		if hasRole {
			return fail(IncludeRoleNotProtocol)
		}
		return t, nil
	}
	name, md := strings.CutSuffix(name, protocolExt)
	switch {
	case !md || !kebabName.MatchString(name):
		return fail(IncludeRoleFileName)
	case role == "":
		return fail(IncludeRoleMissing)
	}
	t.protocol = name
	return t, nil
}

// protocolFile is a parsed protocol file.
type protocolFile struct {
	name   string // display name
	src    Source
	roles  map[string][]string // the needs of each role that the header declares
	limits map[string]int
	texts  map[string]string // the text of each role section
}

// parseProtocol checks the protocol file data, called name in errors, and
// returns its header and its role sections.
func parseProtocol(data, name string) (*protocolFile, error) {
	lines := taskfile.Lines([]byte(data))
	isRule := func(l string) bool { return strings.TrimRight(l, " \t") == "---" }
	if !isRule(lines[0]) {
		return nil, &ProtocolError{Kind: ProtocolNoHeader, File: name, Line: 1}
	}
	end := slices.IndexFunc(lines[1:], isRule) + 1
	if end == 0 {
		return nil, &ProtocolError{Kind: ProtocolOpenHeader, File: name, Line: 1}
	}
	f, err := parseHeader(strings.Join(lines[:end], newline)+newline, name)
	if err != nil {
		return nil, err
	}
	f.texts, err = sections(lines, end+1, f.roles, name)
	if err != nil {
		return nil, err
	}
	return f, nil
}

// parseHeader checks the YAML header of the protocol file name and returns a
// file with its roles and limits. header starts with the opening "---" line, so the line numbers of a
// YAML error are those of the file.
func parseHeader(header, name string) (*protocolFile, error) {
	dec := yaml.NewDecoder(strings.NewReader(header))
	var doc, more any
	err := dec.Decode(&doc)
	if err != nil {
		return nil, fmt.Errorf(errWrap, name, err)
	}
	err = dec.Decode(&more)
	switch {
	case err == nil:
		return nil, fmt.Errorf(errWrap, name, errSecondDocument)
	case !errors.Is(err, io.EOF):
		return nil, fmt.Errorf(errWrap, name, err)
	}
	err = schema.Validate(schema.Protocol, name, doc)
	if err != nil {
		return nil, err
	}
	f := &protocolFile{roles: map[string][]string{}, limits: map[string]int{}}
	roles := asMap(asMap(doc)["roles"])
	for _, role := range slices.Sorted(maps.Keys(roles)) {
		f.roles[role] = stringList(asMap(roles[role])["needs"])
		if slices.Contains(f.roles[role], role) {
			return nil, &ProtocolError{Kind: ProtocolSelfNeed, File: name, Role: role}
		}
	}
	limits := asMap(asMap(doc)["limits"])
	for _, limit := range slices.Sorted(maps.Keys(limits)) {
		n, ok := limitValue(limits[limit])
		if !ok {
			return nil, &ProtocolError{Kind: ProtocolLimitTooLarge, File: name, Limit: limit}
		}
		f.limits[limit] = n
	}
	return f, nil
}

// limitValue returns the YAML number v, which the schema took as a whole
// number from 1, and whether it is at most maxLimit. The YAML library gives a
// number with a zero fraction as a float64, and a large number as a uint64 or
// a float64.
func limitValue(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, n <= maxLimit
	case uint64:
		return int(min(n, maxLimit)), n <= maxLimit
	case float64:
		return int(min(n, maxLimit)), n <= maxLimit
	default:
		return 0, false
	}
}

// sections returns the text of each role section of the lines of the protocol
// file name, whose body starts at index start and whose header declares roles.
// The first problem in line order is a [*ProtocolError].
func sections(lines []string, start int, roles map[string][]string, name string) (map[string]string, error) {
	var twos []taskfile.Heading
	title := -1 // the index of the title line
	// The header is left out, so that a header comment is no heading.
	for _, h := range taskfile.Headings([]byte(strings.Join(lines[start:], newline))) {
		h.Line += start
		switch h.Level {
		case titleHeading:
			if title < 0 {
				title = h.Line - 1
			}
		case sectionHeading:
			twos = append(twos, h)
		default:
		}
	}
	first := len(lines)
	if len(twos) > 0 {
		first = twos[0].Line - 1
	}
	err := checkPreamble(lines[:first], start, title, name)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for i, h := range twos {
		end := len(lines)
		if i+1 < len(twos) {
			end = twos[i+1].Line - 1
		}
		fail := func(k ProtocolErrorKind) error {
			return &ProtocolError{Kind: k, File: name, Line: h.Line, Role: h.Text}
		}
		if !kebabName.MatchString(h.Text) {
			return nil, fail(ProtocolHeadingForm)
		}
		if _, ok := roles[h.Text]; !ok {
			return nil, fail(ProtocolUndeclaredRole)
		}
		if _, ok := out[h.Text]; ok {
			return nil, fail(ProtocolSecondSection)
		}
		text := trimBlankLines(lines[h.Line:end])
		if text == "" {
			return nil, fail(ProtocolEmptySection)
		}
		out[h.Text] = text
	}
	return out, nil
}

// checkPreamble checks the lines of the body before the first role section,
// from index start: they hold the title line, at index title, and blank lines.
func checkPreamble(lines []string, start, title int, name string) error {
	for i := start; i < len(lines); i++ {
		if i != title && strings.TrimSpace(lines[i]) != "" {
			return &ProtocolError{Kind: ProtocolTextBeforeRole, File: name, Line: i + 1}
		}
	}
	return nil
}

// trimBlankLines joins lines without the blank lines at their start and at
// their end.
func trimBlankLines(lines []string) string {
	blank := func(l string) bool { return strings.TrimSpace(l) == "" }
	for len(lines) > 0 && blank(lines[0]) {
		lines = lines[1:]
	}
	for len(lines) > 0 && blank(lines[len(lines)-1]) {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, newline)
}
