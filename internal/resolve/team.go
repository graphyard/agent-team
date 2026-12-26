// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/merge"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/schema"
	"github.com/graphyard/agent-team/internal/sources"
)

// defaultTeam is the team of a project without default_team.
const defaultTeam = "core:teams/default"

// keyMembers is the team key that holds the members.
const keyMembers = "members"

// keyMessages is the team key that holds the messages setting, and keyHub
// its key that names the hub.
const (
	keyMessages = "messages"
	keyHub      = "hub"
)

var (
	// ErrNoTeam is the error for a reference to a team that no library has.
	ErrNoTeam = errors.New("no team")
	// ErrManyTeams is the error for a team name with no library that the project does
	// not have and more than one other library has.
	ErrManyTeams = errors.New("more than one library has the team")
)

// defaultMachine is the machine of a team that names none.
const defaultMachine = "local"

// Member is one resolved member of a team. The zero value is a member
// without a persona. A Member is safe for concurrent reads.
type Member struct {
	// Name is the instance name of the member.
	Name string
	// PersonaRef is the persona reference in "lib:path" form.
	PersonaRef string
	// Persona is the merged persona with each variable filled in. Its prompt
	// is the merged text, with the includes expanded. It matches the persona
	// schema.
	Persona map[string]any
	// Prompt is the rendered system prompt: the prompt text of the merged
	// persona without trailing newlines, then one blank line and the
	// generated section "## Hand-offs", which ends with one newline. It is
	// the section alone when the persona has no prompt text.
	Prompt string
	// SessionName is the name of the Claude session of the member,
	// "<team>-<member>-<run>": <run> is the first 6 hex digits of the
	// SHA-256 of [Vars].SessionID. It is always set; an empty session id
	// gives the run of the empty string.
	SessionName string
	// Recipients lists the session names that the member can send a
	// message to, sorted. It is nil when the team has no hub. The hub gets
	// each other member, and each other member gets the hub; it is nil for
	// a hub without other members.
	Recipients []string
	// Workdir is the rendered workdir; the project root when the persona
	// sets none.
	Workdir string
	// Capabilities lists the capabilities of the member in resolution
	// order: the persona list as written, then "core:<name>" for each core
	// tool that the persona core_tools map does not turn off.
	Capabilities []string
	// Plugins holds the plugin folders of the capabilities, without
	// repeats.
	Plugins []Plugin
	// MCPServers maps the name of each MCP server that the capabilities
	// define to its settings; nil when they define none.
	MCPServers map[string]MCPServer
	// Env holds the env variables of the capabilities that are not core
	// tools, with each variable filled in; nil when they set none. The
	// persona env is in Persona.
	Env map[string]string
	// CoreEnv holds the env variables of the core tools, with each variable
	// filled in; nil when they set none. A core tool variable wins over the
	// persona env.
	CoreEnv map[string]string
	// Allow and Deny hold the tool rules of the capabilities, sorted,
	// without repeats. The persona rules are in Persona.
	Allow, Deny []string
	// Sources lists each file that contributed, in contribution order,
	// without repeats.
	Sources []Source
	// ProtocolRoles lists the roles of the protocol sections in the prompt, as
	// "<protocol>#<role>", sorted and without repeats; nil when there is none.
	ProtocolRoles []string
	// ToolSources lists the names of the tool sources that the member uses,
	// sorted: each source of a source:<name> plugin and of a
	// {{source.<name>}} variable. It is nil when the member uses none.
	ToolSources []string
}

// HasRecipients reports whether m can send a message: whether
// m.Recipients has at least one name. A nil m returns false.
func (m *Member) HasRecipients() bool {
	return m != nil && len(m.Recipients) > 0
}

// Team is a resolved team. The zero value is a team without members.
// A Team is safe for concurrent reads.
type Team struct {
	// Ref is the team reference in "lib:path" form.
	Ref string
	// Name is the team name.
	Name string
	// Machine is the machine of the team; "local" when the team names none.
	Machine string
	// WorkRoot is the work folder of the team ([WorkRoot]); empty when
	// Env.DataDir is empty.
	WorkRoot string
	// Herdr holds the merged team herdr settings, or nil.
	Herdr map[string]any
	// Hub is the name of the member that can send a message to each member
	// and that each other member can send to; empty when the team has no
	// messages key.
	Hub string
	// Members holds the members sorted by name.
	Members []*Member
	// Sources lists the team file, the project team patches and the session
	// file.
	Sources []Source
}

// memberState collects the layers of one member while the team merges.
type memberState struct {
	persona string       // persona reference as written
	lib     string       // library that resolves an unqualified persona
	files   []*layerFile // team layers that name the member
	withs   []*layerFile // team layers with a with: for the member, in order
}

// Team resolves the team ref with the optional session file sessionFile
// ("" for none) and the session variables v. An empty ref means the
// default_team of the project, or "core:teams/default". An unqualified ref
// is the team of the project, or else of the one other library that has it, and
// a ref without a slash names a file in teams/. A team that is not there returns
// an error that matches [ErrNoTeam], and an unqualified ref that more than one
// other library has an error that matches [ErrManyTeams]. A nil environment,
// project or library set returns an error that matches [ErrNilArgument]. A DataDir with a character that a tool rule
// cannot hold returns a [*WorkRootCharError] that matches
// [ErrWorkRootChar]. A member name that ends in "-fix-" and digits returns a
// [*MemberNameError] that matches [ErrMemberName]. A messages key without a
// hub, or with a hub that is not a member, returns a [*HubError] that
// matches [ErrHub]. A wrong entry of a protocols folder returns a
// [*ProtocolNameError] that matches [ErrProtocolName], and a role of a member
// that needs a role that no member has returns a [*RoleNeedError] that matches
// [ErrRoleNeed]. When a member has recipients or a tool rule that holds
// the project root, a project root with a "*", "?", "[", "]" or "\" returns
// a [*RootCharError] that matches [ErrRootChar]. A work root at or below the project root, when a member has
// a tool rule that holds the project root outside the work root, returns a
// [*WorkRootInRootError] that matches [ErrWorkRootInRoot]. A persona layer or a member
// with: layer whose add or remove of a tool list cannot apply returns a
// [*ListChangeError] that matches [ErrListChange]. Errors of a member start
// with "member <name>:". The result shares no data with e or other results.
// Safe for concurrent use.
func (e *Env) Team(ref, sessionFile string, v Vars) (*Team, error) {
	return e.TeamFor(ref, sessionFile, func(string) (Vars, error) { return v, nil })
}

// TeamFor is [Env.Team] for variables that need the name of the team, as a new session
// ID does. It calls vars one time with the name, before it resolves a member, and
// returns the error of vars as it is. A nil vars returns an error that matches
// [ErrNilArgument].
func (e *Env) TeamFor(ref, sessionFile string, vars func(team string) (Vars, error)) (*Team, error) {
	if e == nil || e.Project == nil || e.Libs == nil || vars == nil {
		return nil, fmt.Errorf("team: %w", ErrNilArgument)
	}
	if ref == "" {
		ref = e.Project.DefaultTeam
	}
	if ref == "" {
		ref = defaultTeam
	}
	if sessionFile != "" {
		abs, err := filepath.Abs(sessionFile)
		if err != nil {
			return nil, fmt.Errorf("session file: %w", err)
		}
		sessionFile = abs
	}
	r := newResolver(e, sessionFile)
	err := r.scanProject()
	if err != nil {
		return nil, err
	}
	layers, tref, err := r.teamLayers(ref, sessionFile)
	if err != nil {
		return nil, err
	}
	return r.team(tref, layers, vars)
}

// teamLayers returns the team file, its project patches and the session
// file.
func (r *resolver) teamLayers(ref, sessionFile string) ([]*layerFile, library.Ref, error) {
	tref, err := r.findTeam(ref)
	if err != nil {
		return nil, tref, err
	}
	abs, lib, err := r.file(tref)
	if err != nil {
		return nil, tref, err
	}
	base, err := r.read(abs, lib, schema.TeamLayer)
	if err != nil {
		return nil, tref, err
	}
	layers := append([]*layerFile{base}, r.patches[tref.String()]...)
	if sessionFile != "" {
		s, err := r.read(sessionFile, nil, schema.TeamLayer)
		if err != nil {
			return nil, tref, err
		}
		layers = append(layers, s)
	}
	return layers, tref, nil
}

// findTeam returns the team that ref means. A name with no library means the
// team of the project, or else the one of the one other library that has it.
func (r *resolver) findTeam(ref string) (library.Ref, error) {
	tref, err := parseRef(ref, projectLib, "teams")
	if err != nil {
		return tref, err
	}
	_, _, err = r.file(tref)
	if err == nil || !errors.Is(err, library.ErrNotFound) {
		return tref, err
	}
	teams := r.env.Teams()
	if !strings.Contains(ref, ":") {
		found := slices.DeleteFunc(slices.Clone(teams), func(team string) bool {
			return !strings.HasSuffix(team, ":"+tref.Path)
		})
		if len(found) == 1 {
			tref.Lib = strings.TrimSuffix(found[0], ":"+tref.Path)
			return tref, nil
		}
		if len(found) > 1 {
			return tref, fmt.Errorf("%w %s: %s. Give the full name", ErrManyTeams, ref, sources.NameList(found))
		}
	}
	return tref, fmt.Errorf("%w %q. Teams: %s", ErrNoTeam, ref, sources.NameList(teams))
}

// members resolves each member of states into t, in name order and with the result
// of vars for the name of t, and then checks the needs of their roles.
func (r *resolver) members(
	t *Team, states map[string]*memberState, vars func(team string) (Vars, error),
) error {
	v, err := vars(t.Name)
	if err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(states)) {
		st, ok := states[name]
		if !ok {
			continue
		}
		m, err := r.member(t, name, st, v)
		if err != nil {
			return fmt.Errorf("member %s: %w", name, err)
		}
		t.Members = append(t.Members, m)
	}
	return r.checkRoleNeeds(t)
}

// team merges the layers of a team and resolves each member with the result of vars.
func (r *resolver) team(
	tref library.Ref, layers []*layerFile, vars func(team string) (Vars, error),
) (*Team, error) {
	t := &Team{Ref: tref.String()}
	doc := map[string]any{}
	members := map[string]*memberState{}
	removed := map[string]string{} // member name -> layer that last removed it
	file := ""                     // display name of the layer that a HubError names
	for _, l := range layers {
		file = hubFile(file, l)
		t.Sources = append(t.Sources, l.src)
		rest := maps.Clone(l.doc)
		delete(rest, keyMembers)
		delete(rest, "patches")
		delete(rest, "schema")
		doc = merge.Merge(doc, rest)
		mergeMembers(members, removed, l)
	}
	err := checkTeam(t.Ref, doc, members)
	if err != nil {
		return nil, err
	}
	err = checkMemberNames(members)
	if err != nil {
		return nil, err
	}
	t.Hub, err = hub(file, doc, members, removed)
	if err != nil {
		return nil, err
	}
	err = r.checkProtocolNames()
	if err != nil {
		return nil, err
	}
	t.Name = asString(doc["name"])
	t.Machine = asString(doc["machine"])
	if t.Machine == "" {
		t.Machine = defaultMachine
	}
	if r.env.DataDir != "" {
		if i := strings.IndexAny(r.env.DataDir, workRootBadChars); i >= 0 {
			return nil, &WorkRootCharError{Dir: r.env.DataDir, Char: rune(r.env.DataDir[i])}
		}
		t.WorkRoot = WorkRoot(r.env.DataDir, r.env.Project.Root, t.Name)
	}
	t.Herdr = asMap(doc["herdr"])
	err = r.members(t, members, vars)
	if err != nil {
		return nil, err
	}
	for _, m := range t.Members {
		m.Recipients = recipients(t, m)
		setPrompt(t, m)
	}
	rootErr := checkRoot(t, r.env.Project.Root)
	if rootErr != nil {
		return nil, rootErr
	}
	rootErr = checkWorkRoot(t, r.env.Project.Root)
	if rootErr != nil {
		return nil, rootErr
	}
	return t, nil
}

// mergeMembers applies the members of layer l. A null member is removed with
// its earlier layers, and removed records l as the layer that removed it.
func mergeMembers(members map[string]*memberState, removed map[string]string, l *layerFile) {
	for name, mv := range asMap(l.doc[keyMembers]) {
		if mv == nil {
			if _, ok := members[name]; ok {
				delete(members, name)
				removed[name] = l.display
			}
			continue
		}
		st, ok := members[name]
		if !ok {
			st = &memberState{}
			members[name] = st
		}
		st.files = append(st.files, l)
		if p := asString(asMap(mv)["persona"]); p != "" {
			st.persona, st.lib = p, libName(l)
		}
		if _, ok := asMap(mv)["with"]; ok {
			st.withs = append(st.withs, l)
		}
	}
}

// checkTeam checks the merged team doc with its members against the team
// schema.
func checkTeam(ref string, doc map[string]any, members map[string]*memberState) error {
	check := maps.Clone(doc)
	ms := map[string]any{}
	for name, st := range members {
		m := map[string]any{}
		if st.persona != "" {
			m["persona"] = st.persona
		}
		ms[name] = m
	}
	check[keyMembers] = ms
	err := schema.Validate(schema.Team, ref, check)
	if err != nil {
		return err
	}
	return nil
}

// ErrHub is the error when the messages key of a team has no hub, or names
// a hub that is not a member. [*HubError] matches it.
var ErrHub = errors.New("bad messages hub")

// HubError is the error when the messages key of a team has no hub (Hub is
// empty), or has a hub that is not a member of the team. It matches
// [ErrHub]. The zero value reports an empty file name and no hub, and
// names no removing layer. A *HubError is safe for concurrent reads.
type HubError struct {
	// File names the team file, project patch or session file of the last
	// layer that sets the hub, for example "core:teams/default.yaml". When
	// no layer sets the hub, it names the layer that sets messages.
	File string
	// Hub is the hub name that is not a member; empty when messages names
	// no hub.
	Hub string
	// Removed names the last layer that removed the member Hub with
	// "<name>: null", in the form of File; empty when Hub was never a
	// member.
	Removed string
}

// Error returns "<file>: messages: no hub" or "<file>: messages: hub <name>
// is not a member", followed by " (removed by <removed>)" when Removed is
// set. A nil e returns the text of [ErrHub].
func (e *HubError) Error() string {
	if e == nil {
		return ErrHub.Error()
	}
	if e.Hub == "" {
		return e.File + ": messages: no hub"
	}
	msg := fmt.Sprintf("%s: messages: hub %s is not a member", e.File, e.Hub)
	if e.Removed != "" {
		msg += " (removed by " + e.Removed + ")"
	}
	return msg
}

// Unwrap returns [ErrHub].
func (*HubError) Unwrap() error { return ErrHub }

// hubFile returns the display name of the layer that a [*HubError] names
// after layer l, given file, the name after the layers below l: the last
// layer whose messages map sets hub, or, while no layer sets hub, the first
// layer that sets messages. A null messages clears it.
func hubFile(file string, l *layerFile) string {
	v, ok := l.doc[keyMessages]
	switch {
	case !ok:
		return file
	case v == nil:
		return ""
	}
	if _, ok := asMap(v)[keyHub]; ok || file == "" {
		return l.display
	}
	return file
}

// hub returns the hub of the messages key of doc, or "" when it has none. It
// returns a [*HubError] that names file, the file of hubFile, when the key
// has no hub or the hub is not a member, and the layer of removed that
// removed the hub member.
func hub(file string, doc map[string]any, members map[string]*memberState, removed map[string]string) (string, error) {
	msgs, ok := doc[keyMessages].(map[string]any)
	if !ok {
		return "", nil
	}
	name := asString(msgs[keyHub])
	if _, ok := members[name]; !ok || name == "" {
		return "", &HubError{File: file, Hub: name, Removed: removed[name]}
	}
	return name, nil
}

// member resolves one member of t.
func (r *resolver) member(t *Team, name string, st *memberState, v Vars) (*Member, error) {
	ref, err := parseRef(st.persona, st.lib, "personas")
	if err != nil {
		return nil, err
	}
	p, err := r.persona(ref, st.persona, nil)
	if err != nil {
		return nil, err
	}
	m := &Member{
		Name: name, PersonaRef: ref.String(), SessionName: sessionName(t.Name, name, v.SessionID),
		Sources: slices.Clone(p.sources),
	}
	mp := &persona{doc: p.doc, roles: slices.Clone(p.roles)}
	for _, f := range st.files {
		m.Sources = append(m.Sources, f.src)
	}
	m.Sources = append(m.Sources, p.fragments...)
	for _, f := range st.withs {
		with := asMap(asMap(asMap(f.doc[keyMembers])[name])["with"])
		err = r.apply(mp, with, f)
		if err != nil {
			return nil, err
		}
	}
	doc := mp.doc
	m.Sources = append(m.Sources, mp.fragments...)
	slices.Sort(mp.roles)
	m.ProtocolRoles = slices.Compact(mp.roles)
	vals := map[string]string{
		"session.id":     v.SessionID,
		"session.dir":    v.SessionDir,
		"team.name":      t.Name,
		"team.state_dir": project.TeamStateDir(r.env.Project.Dir, t.Name),
		"persona.name":   name,
		"repo.path":      r.env.Project.Root,
		"machine":        t.Machine,
		// The folder of the copies of the task file templates, as the build
		// writes it (the session package).
		"team.task_templates_dir": filepath.Join(v.SessionDir, "machines", t.Machine, TaskTemplateFolder),
	}
	if t.WorkRoot != "" {
		vals["team.work_dir"] = t.WorkRoot
	}
	for name, dir := range r.env.Sources {
		vals[sourcePrefix+name] = dir
	}
	vs := newVarSet(vals)
	m.Workdir = r.env.Project.Root
	if w := asString(doc["workdir"]); w != "" {
		m.Workdir, err = renderString(vs, w)
		if err != nil {
			return nil, fmt.Errorf("workdir: %w", err)
		}
	}
	vals["member.workdir"] = m.Workdir
	rendered, err := renderValue(vs, doc)
	if err != nil {
		return nil, err
	}
	m.Persona = asMap(rendered)
	err = schema.Validate(schema.Persona, m.PersonaRef, m.Persona)
	if err != nil {
		return nil, err
	}
	err = r.finish(m, vs)
	if err != nil {
		return nil, err
	}
	m.Sources = dedupe(m.Sources)
	for name := range vs.used {
		if s, ok := strings.CutPrefix(name, sourcePrefix); ok {
			m.ToolSources = append(m.ToolSources, s)
		}
	}
	slices.Sort(m.ToolSources)
	return m, nil
}

// finish resolves the capabilities of m and checks its tools.
func (r *resolver) finish(m *Member, vs *varSet) error {
	// The schema requires a provider, and the validation runs first.
	err := r.capabilities(m, asString(m.Persona["provider"]), vs)
	if err != nil {
		return err
	}
	tools := asMap(m.Persona[keyTools])
	rules := slices.Concat(stringList(tools["allow"]), stringList(tools["deny"]))
	return CheckTools(rules, slices.Sorted(maps.Keys(m.MCPServers)))
}

// setPrompt sets the prompt of m in t from the merged persona text and the
// section Hand-offs.
func setPrompt(t *Team, m *Member) {
	m.Prompt = handoffs(t, m)
	if text := strings.TrimRight(asString(m.Persona[keyPrompt]), "\r\n"); text != "" {
		m.Prompt = text + "\n\n" + m.Prompt
	}
}

func dedupe(srcs []Source) []Source {
	seen := map[string]bool{}
	out := srcs[:0]
	for _, s := range srcs {
		if !seen[s.Abs] {
			seen[s.Abs] = true
			out = append(out, s)
		}
	}
	return out
}

// Teams returns the reference of each team that the environment can build,
// sorted: each file in teams/ of each library, and each project team file
// without patches:. A project team file that cannot be read is listed, so
// that a build of it reports the problem. A folder of the path to teams/ that
// cannot be listed leaves its library out. A nil environment or library set
// has no teams. Safe for concurrent use.
func (e *Env) Teams() []string {
	if e == nil || e.Libs == nil {
		return nil
	}
	var out []string
	for _, name := range e.Libs.Names() {
		lib, err := e.Libs.Get(name)
		if err != nil {
			continue
		}
		files, err := yamlFiles(e.Libs, lib, "teams")
		if err != nil {
			continue
		}
		for _, f := range files {
			if name == projectLib && isPatch(filepath.Join(lib.Root, "teams", f)) {
				continue
			}
			out = append(out, name+":teams/"+strings.TrimSuffix(f, ".yaml"))
		}
	}
	slices.Sort(out)
	return out
}

// isPatch reports whether the team file abs has a patches: key.
func isPatch(abs string) bool {
	data, err := os.ReadFile(abs) //nolint:gosec // the path is in the project folder
	if err != nil {
		return false
	}
	var doc map[string]any
	if schema.DecodeYAML(abs, data, &doc) != nil {
		return false
	}
	_, ok := doc["patches"]
	return ok
}
