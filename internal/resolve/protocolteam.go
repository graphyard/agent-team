// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/graphyard/agent-team/internal/library"
)

// limitRef matches each use of a limit in a section, also of a name that no
// header can have, and captures the name.
var limitRef = regexp.MustCompile(`\{\{\s*limit\.([^{}\s]+)\s*\}\}`)

// ErrProtocolMerge matches the [*ProtocolMergeError] for the files of one
// protocol that do not fit together.
var ErrProtocolMerge = errors.New("invalid protocol files")

// ProtocolMergeErrorKind is a kind of defect of the merge of the files of a
// protocol. The zero value is no kind. A ProtocolMergeErrorKind is safe for
// concurrent reads.
type ProtocolMergeErrorKind int

// The kinds of defect of a merge, in the order in which they are reported.
const (
	// ProtocolMergeNoSection is a declared role with no section in any file.
	ProtocolMergeNoSection ProtocolMergeErrorKind = iota + 1
	// ProtocolMergeUnknownNeed is a need that no file declares as a role.
	ProtocolMergeUnknownNeed
	// ProtocolMergeUnsetLimit is a limit that a section names and no file
	// sets.
	ProtocolMergeUnsetLimit
	// ProtocolMergeUnusedLimit is a limit that a file sets and no section
	// names.
	ProtocolMergeUnusedLimit
)

// protocolMergeKindNames are the tokens of the kinds, in the order of the
// constants.
func protocolMergeKindNames() []string {
	return []string{"no-section", "unknown-need", "unset-limit", "unused-limit"}
}

// String returns the token of k, for example "unused-limit", or "unknown" for
// a value that is not a kind.
func (k ProtocolMergeErrorKind) String() string { return tokenOf(protocolMergeKindNames(), int(k)) }

// ProtocolMergeError reports files of one protocol that do not fit together.
// It matches [ErrProtocolMerge]. The zero value names no protocol and no kind.
// A *ProtocolMergeError is safe for concurrent reads.
type ProtocolMergeError struct {
	Kind     ProtocolMergeErrorKind // Kind is the kind of the defect.
	Protocol string                 // Protocol is the name of the protocol.
	Role     string                 // Role is the role of the defect, or empty.
	Need     string                 // Need is the need of the defect, or empty.
	Limit    string                 // Limit is the limit of the defect, or empty.
	Files    []string               // Files are the display names of the files that the message names.
}

// Error returns "protocol <protocol>: <problem> <files>". A nil e and a zero
// Kind give the text of [ErrProtocolMerge].
func (e *ProtocolMergeError) Error() string {
	if e == nil {
		return ErrProtocolMerge.Error()
	}
	var problem string
	switch e.Kind {
	case ProtocolMergeNoSection:
		problem = "role " + e.Role + " has no section in any file; it is declared in "
	case ProtocolMergeUnknownNeed:
		problem = "role " + e.Role + " needs " + e.Need + ", which no file declares; the need is in "
	case ProtocolMergeUnsetLimit:
		problem = "role " + e.Role + " names the limit " + e.Limit + ", which no file sets; the name is in "
	case ProtocolMergeUnusedLimit:
		problem = "no section names the limit " + e.Limit + "; it is set in "
	default:
		return ErrProtocolMerge.Error()
	}
	return "protocol " + e.Protocol + ": " + problem + strings.Join(e.Files, ", ")
}

// Unwrap returns [ErrProtocolMerge].
func (*ProtocolMergeError) Unwrap() error { return ErrProtocolMerge }

// ErrProtocolName matches the [*ProtocolNameError] for an entry of a protocols
// folder that is not a file <name>.md with a valid name.
var ErrProtocolName = errors.New("bad protocol file name")

// ProtocolNameError reports an entry of a protocols folder that is not a file
// <name>.md with a name of lowercase letters, digits and "-" that starts with
// a letter. It matches [ErrProtocolName]. The zero value names no entry. A
// *ProtocolNameError is safe for concurrent reads.
type ProtocolNameError struct {
	File string // File is "<library>:protocols/<entry>".
}

// Error returns "<file>: a protocol is a file <name>.md, ...".
func (e *ProtocolNameError) Error() string {
	if e == nil {
		return ErrProtocolName.Error()
	}
	return e.File + `: a protocol is a file <name>.md, with a name of lowercase letters, digits and "-" ` +
		"that starts with a letter"
}

// Unwrap returns [ErrProtocolName].
func (*ProtocolNameError) Unwrap() error { return ErrProtocolName }

// ErrRoleNeed matches the [*RoleNeedError] for a role that needs a role that
// no member of the team has.
var ErrRoleNeed = errors.New("role with no member")

// RoleNeedError reports a role of a member that needs a role that no member of
// the team has. It matches [ErrRoleNeed]. The zero value names nothing. A
// *RoleNeedError is safe for concurrent reads.
type RoleNeedError struct {
	Member   string   // Member is the name of the member with the role.
	Protocol string   // Protocol is the name of the protocol.
	Role     string   // Role is the role of the member.
	Need     string   // Need is the role that no member has.
	Files    []string // Files are the display names of the files that give the need.
}

// Error returns "member <member>: protocol <protocol>: role <role> needs a
// member with the role <need>, and the team has none; the need is in
// <files>".
func (e *RoleNeedError) Error() string {
	if e == nil {
		return ErrRoleNeed.Error()
	}
	return "member " + e.Member + ": protocol " + e.Protocol + ": role " + e.Role +
		" needs a member with the role " + e.Need + ", and the team has none; the need is in " +
		strings.Join(e.Files, ", ")
}

// Unwrap returns [ErrRoleNeed].
func (*RoleNeedError) Unwrap() error { return ErrRoleNeed }

// checkProtocolNames returns a [*ProtocolNameError] for the first entry of a
// protocols folder that is not a protocol file, in the lookup order of the
// libraries. It reads no file. A folder of the path to the protocols folder
// that it cannot list, also a protocols folder that is a link to nothing, is an
// error that names the library.
func (r *resolver) checkProtocolNames() error {
	for _, name := range lookupOrder(r.env.Project) {
		lib, err := r.env.Libs.Get(name)
		if err != nil {
			continue
		}
		// A link to nothing is not a missing folder: its files would be lost.
		dir := filepath.Join(lib.Root, protocolFolder)
		err = r.env.Libs.Exact(lib.Root, dir)
		if err == nil {
			_, err = os.Stat(dir)
			if err != nil {
				return fmt.Errorf("library %s: %w", lib.Name, err)
			}
		}
		_, err = namedFiles(r.env.Libs, lib, protocolFolder, protocolExt, func(file string) error {
			return &ProtocolNameError{File: file}
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// protocol is the merge of the files of one protocol.
type protocol struct {
	name  string
	files []*protocolFile // in the order of their display names
	// needs holds each declared role with its needs, sorted and without
	// repeats.
	needs  map[string][]string
	limits map[string]mergedLimit
}

// mergedLimit is the value of a limit and the file that gives it.
type mergedLimit struct {
	value int
	src   Source
}

// protocolFile reads and parses the protocol file abs one time. self is the
// display name of the file that has the include.
func (r *resolver) protocolFile(abs, self string) (*protocolFile, error) {
	if f, ok := r.protocolFiles[abs]; ok {
		return f, nil
	}
	content, src, err := r.readSource(abs)
	if err != nil {
		return nil, fmt.Errorf(errWrap, self, err)
	}
	name := r.displayName(abs)
	f, err := parseProtocol(content, name)
	if err != nil {
		return nil, err
	}
	f.name, f.src = name, src
	r.protocolFiles[abs] = f
	return f, nil
}

// protocol returns the merge of the files of the protocol name: the
// protocols/<name>.md of each library that has an entry of that name. It reads
// and checks them one time, in the order of their display names, and an entry
// that it cannot read is an error. self is the display name of the file that
// has the first include.
func (r *resolver) protocol(name, self string) (protocol, error) {
	if p, ok := r.protocols[name]; ok {
		return p, nil
	}
	libs := lookupOrder(r.env.Project)
	p := protocol{name: name, needs: map[string][]string{}, limits: map[string]mergedLimit{}}
	byLib := map[string]*protocolFile{}
	for _, lib := range slices.SortedFunc(slices.Values(libs), func(a, b string) int {
		return strings.Compare(protocolSpec(a, name), protocolSpec(b, name))
	}) {
		f, err := r.libraryProtocol(lib, name, self)
		if err != nil {
			return protocol{}, err
		}
		if f == nil {
			continue
		}
		byLib[lib] = f
		p.files = append(p.files, f)
		for role, needs := range f.roles {
			p.needs[role] = append(p.needs[role], needs...)
		}
	}
	for role, needs := range p.needs {
		slices.Sort(needs)
		p.needs[role] = slices.Compact(needs)
	}
	for _, lib := range libs {
		f, ok := byLib[lib]
		if !ok {
			continue
		}
		for limit, value := range f.limits {
			if _, set := p.limits[limit]; !set {
				p.limits[limit] = mergedLimit{value: value, src: f.src}
			}
		}
	}
	err := p.check()
	if err != nil {
		return protocol{}, err
	}
	r.protocols[name] = p
	return p, nil
}

// protocolSpec returns the qualified include path of the file of the protocol
// name of the library lib.
func protocolSpec(lib, name string) string {
	return library.Ref{Lib: lib, Path: path.Join(protocolFolder, name+protocolExt)}.String()
}

// libraryProtocol returns the file of the protocol name of the library lib, or
// nil when lib has no entry protocols/<name>.md or is not in the environment.
// self is the display name of the file that has the include.
func (r *resolver) libraryProtocol(lib, name, self string) (*protocolFile, error) {
	l, err := r.env.Libs.Get(lib)
	if err != nil {
		return nil, nil //nolint:nilerr,nilnil // an environment can have no project library
	}
	// Only a missing entry means that the library has no file. So Lstat comes
	// before IncludeFile, which also reports a link to nothing as not found.
	// Lstat sees such a link as an entry, and in a folder that cannot be
	// searched it fails with another error than for a missing entry. Exact then
	// compares the name. A name that the disk finds in a folder that cannot be
	// listed is an error.
	file := filepath.Join(l.Root, protocolFolder, name+protocolExt)
	_, err = os.Lstat(file)
	if err == nil {
		err = r.env.Libs.Exact(l.Root, file)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil //nolint:nilnil // no file is not an error
	}
	abs, _, err := library.IncludeFile(protocolSpec(lib, name), "", nil, r.env.Libs)
	if err != nil {
		return nil, fmt.Errorf(errWrap, self, err)
	}
	return r.protocolFile(abs, self)
}

// check returns a [*ProtocolMergeError] for the first defect of the merge: by
// kind, then by role, then by need or limit.
func (p protocol) check() error {
	roles := slices.Sorted(maps.Keys(p.needs))
	for _, find := range []func([]string) *ProtocolMergeError{
		p.noSection, p.unknownNeed, p.unsetLimit, p.unusedLimit,
	} {
		e := find(roles)
		if e != nil {
			return e
		}
	}
	return nil
}

func (p protocol) noSection(roles []string) *ProtocolMergeError {
	for _, role := range roles {
		if !slices.ContainsFunc(p.files, func(f *protocolFile) bool {
			_, ok := f.texts[role]
			return ok
		}) {
			return p.defect(&ProtocolMergeError{Kind: ProtocolMergeNoSection, Role: role}, func(f *protocolFile) bool {
				_, declared := f.roles[role]
				return declared
			})
		}
	}
	return nil
}

func (p protocol) unknownNeed(roles []string) *ProtocolMergeError {
	for _, role := range roles {
		for _, need := range p.needs[role] {
			if _, declared := p.needs[need]; !declared {
				e := &ProtocolMergeError{Kind: ProtocolMergeUnknownNeed, Role: role, Need: need}
				return p.defect(e, gives(role, need))
			}
		}
	}
	return nil
}

func (p protocol) unsetLimit(roles []string) *ProtocolMergeError {
	for _, role := range roles {
		named := make([]string, 0, len(p.files))
		for _, f := range p.files {
			named = append(named, limitsNamed(f.texts[role])...)
		}
		slices.Sort(named)
		for _, limit := range named {
			if _, set := p.limits[limit]; !set {
				e := &ProtocolMergeError{Kind: ProtocolMergeUnsetLimit, Role: role, Limit: limit}
				return p.defect(e, namesLimit(role, limit))
			}
		}
	}
	return nil
}

func (p protocol) unusedLimit(roles []string) *ProtocolMergeError {
	for _, limit := range slices.Sorted(maps.Keys(p.limits)) {
		if !slices.ContainsFunc(roles, func(role string) bool {
			return slices.ContainsFunc(p.files, namesLimit(role, limit))
		}) {
			e := &ProtocolMergeError{Kind: ProtocolMergeUnusedLimit, Limit: limit}
			return p.defect(e, func(f *protocolFile) bool {
				_, set := f.limits[limit]
				return set
			})
		}
	}
	return nil
}

// defect returns e with the protocol and the files for which in is true.
func (p protocol) defect(e *ProtocolMergeError, in func(*protocolFile) bool) *ProtocolMergeError {
	e.Protocol, e.Files = p.name, p.namesWhere(in)
	return e
}

// namesWhere returns the display names of the files of p for which in is true.
func (p protocol) namesWhere(in func(*protocolFile) bool) []string {
	files := p.filesWhere(in)
	names := make([]string, len(files))
	for i, f := range files {
		names[i] = f.name
	}
	return names
}

// filesWhere returns the files of p for which in is true.
func (p protocol) filesWhere(in func(*protocolFile) bool) []*protocolFile {
	return slices.DeleteFunc(slices.Clone(p.files), func(f *protocolFile) bool { return !in(f) })
}

// gives returns whether a file gives the role the need.
func gives(role, need string) func(*protocolFile) bool {
	return func(f *protocolFile) bool { return slices.Contains(f.roles[role], need) }
}

// namesLimit returns whether the section of the role in a file names the limit.
func namesLimit(role, limit string) func(*protocolFile) bool {
	return func(f *protocolFile) bool { return slices.Contains(limitsNamed(f.texts[role]), limit) }
}

// limitsNamed returns the names of the limits that text names.
func limitsNamed(text string) []string {
	matches := limitRef.FindAllStringSubmatch(text, -1)
	out := make([]string, len(matches))
	for i, m := range matches {
		out[i] = m[1]
	}
	return out
}

// section returns the text of the section of the role of the target t, with
// the merged values of its limits, and the sources of the text: the file, the
// files that give a need to the role, and the files that give the values of
// its limits. self is the display name of the file that has the include.
func (r *resolver) section(t includeTarget, self string) (string, []Source, error) {
	p, err := r.protocol(t.protocol, self)
	if err != nil {
		return "", nil, err
	}
	f, err := r.protocolFile(t.abs, self)
	if err != nil {
		return "", nil, err
	}
	text, ok := f.texts[t.role]
	if !ok {
		return "", nil, &IncludeRoleError{Kind: IncludeRoleNoSection, File: self, Spec: t.path, Role: t.role}
	}
	srcs := []Source{f.src}
	for _, g := range p.filesWhere(func(g *protocolFile) bool { return len(g.roles[t.role]) > 0 }) {
		srcs = append(srcs, g.src)
	}
	text = limitRef.ReplaceAllStringFunc(text, func(m string) string {
		limit := limitRef.FindStringSubmatch(m)[1]
		from := p.limits[limit]
		srcs = append(srcs, from.src)
		return strconv.Itoa(from.value)
	})
	return text, srcs, nil
}

// checkRoleNeeds returns a [*RoleNeedError] for the first need of a role of a
// member of t that no member meets, by member, protocol, role and need. A
// member meets its own needs.
func (r *resolver) checkRoleNeeds(t *Team) error {
	has := map[string]bool{}
	for _, m := range t.Members {
		for _, role := range m.ProtocolRoles {
			has[role] = true
		}
	}
	for _, m := range t.Members {
		for _, protocolRole := range m.ProtocolRoles {
			name, role, _ := strings.Cut(protocolRole, "#")
			p := r.protocols[name]
			for _, need := range p.needs[role] {
				if has[sectionName(name, need)] {
					continue
				}
				files := p.namesWhere(gives(role, need))
				return &RoleNeedError{Member: m.Name, Protocol: name, Role: role, Need: need, Files: files}
			}
		}
	}
	return nil
}
