// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package session builds the session folder of a team: the herdr config,
// templates and members.json, the launch script and Claude files of each
// member, the judge folder of a member with TokenEconomizer, the plugin copies
// of each machine and manifest.json.
package session

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/graphyard/agent-team/internal/claude"
	"github.com/graphyard/agent-team/internal/herdr"
	"github.com/graphyard/agent-team/internal/judge"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/resolve"
)

const (
	// maxIDLen is the longest session ID, in bytes.
	maxIDLen = 63
	// idRandomBytes is the number of random bytes at the end of a new ID.
	idRandomBytes = 2
	// idTimeLayout formats the build time in a new ID.
	idTimeLayout = "20060102-150405"

	dirPerm    = 0o750
	filePerm   = 0o600
	launchPerm = 0o755
	// privatePerm is the mode of the judge folder: the service of the judge has the
	// token, and only the user may reach its socket.
	privatePerm = 0o700
	// templatePerm is the mode of a copy of a task file template: each member
	// of the machine reads it.
	templatePerm = 0o644

	// herdrDir is the folder of the herdr files in the session folder, and
	// membersFile the file in it with the arguments of hc run.
	herdrDir    = "herdr"
	membersFile = "members.json"
	// configDir and stateDir are the folders in herdrDir that the core gets as
	// XDG_CONFIG_HOME and XDG_STATE_HOME.
	configDir = "config"
	stateDir  = "state"
	// judgeDir is the folder of the judge in the folder of a member.
	judgeDir = "judge"
	// judgeTool is the capability of the members with a judge, and judgeHomeVar its
	// variable with the state folder of the tool.
	judgeTool    = "core:tokeneconomizer"
	judgeHomeVar = "TOKENECONOMIZER_HOME"
	// manifestFile is the name of the manifest in the session folder.
	manifestFile = "manifest.json"

	// sep separates the parts of a new ID.
	sep = "-"

	// tmpPrefix starts the name of the folder of a build that has not finished.
	tmpPrefix = ".tmp-"

	// hashPrefix starts each content hash that the manifest records.
	hashPrefix = "sha256:"
)

// ErrInvalidID matches the [*InvalidIDError] that [Build] returns.
var ErrInvalidID = errors.New("invalid session id")

// InvalidIDError reports a session ID that [ValidID] rejects. It matches
// [ErrInvalidID]. An *InvalidIDError is safe for concurrent reads.
type InvalidIDError struct {
	ID string // ID is the session ID as given.
}

// Error returns the ID and the rule of [ValidID].
func (e *InvalidIDError) Error() string {
	return fmt.Sprintf("%v %q: use 1 to %d lowercase letters, digits and hyphens, and no hyphen first",
		ErrInvalidID, e.ID, maxIDLen)
}

// Unwrap returns [ErrInvalidID].
func (*InvalidIDError) Unwrap() error { return ErrInvalidID }

// ErrExists matches the [*ExistsError] that [Build] returns.
var ErrExists = errors.New("session already exists")

// ExistsError reports a session folder that exists already. It matches
// [ErrExists]. An *ExistsError is safe for concurrent reads.
type ExistsError struct {
	Dir string // Dir is the absolute path of the session folder.
}

// Error returns "the session folder <dir> already exists: use another --id".
func (e *ExistsError) Error() string {
	return "the session folder " + e.Dir + " already exists: use another --id"
}

// Unwrap returns [ErrExists].
func (*ExistsError) Unwrap() error { return ErrExists }

// ErrPluginFile matches the [*PluginFileError] that [Build] returns.
var ErrPluginFile = errors.New("plugin entry is not a regular file or a folder")

// PluginFileError reports an entry of a plugin folder that is not a regular
// file or a folder, such as a symbolic link. It matches [ErrPluginFile]. A
// *PluginFileError is safe for concurrent reads.
type PluginFileError struct {
	Path string // Path is the absolute path of the entry.
}

// Error returns "<path> is not a regular file or a folder".
func (e *PluginFileError) Error() string { return e.Path + " is not a regular file or a folder" }

// Unwrap returns [ErrPluginFile].
func (*PluginFileError) Unwrap() error { return ErrPluginFile }

// Options are the inputs of [Build]. The zero value builds the default team
// without a session file, with a new ID and the system clock. An Options is
// safe for concurrent reads.
type Options struct {
	// Team is the team reference, as [resolve.Env.Team] takes it; empty for
	// the default team.
	Team string
	// SessionFile is the path of the session file, or empty for none.
	SessionFile string
	// ID is the session ID; empty for a new ID from [NewID].
	ID string
	// Now returns the build time; nil means [time.Now].
	Now func() time.Time
}

// Build resolves the team of o in e and writes its session folder
// <project>/.agent-team/sessions/<id>. It writes the files into a temporary
// folder next to it and renames that folder at the end, so the session folder
// is complete or absent; on an error it removes the temporary folder. Each
// path in the files names the final folder. Build returns the absolute path
// of the session folder. Before it creates a folder, Build calls
// [project.WriteGitignore], so that git ignores the sessions.
//
// A nil e, or an e without a project or lock, returns an error that matches
// [resolve.ErrNilArgument]. An ID that [ValidID] rejects returns an
// [*InvalidIDError] that matches [ErrInvalidID]. An existing session folder
// returns an [*ExistsError] that matches [ErrExists]. A canceled ctx returns
// its error. Build also returns the errors of [resolve.Env.Team],
// [project.WriteGitignore], [claude.Map] and the herdr package, a
// [*claude.ValueError] for an env key that is not a shell variable name, and
// a [*PluginFileError] that matches [ErrPluginFile] for a plugin entry that
// is not a regular file or a folder.
// A nil ctx is never canceled. Safe for concurrent use with distinct session IDs.
func Build(ctx context.Context, e *resolve.Env, o Options) (string, error) {
	if e == nil || e.Project == nil || e.Lock == nil {
		return "", fmt.Errorf("build: %w", resolve.ErrNilArgument)
	}
	now := time.Now
	if o.Now != nil {
		now = o.Now
	}
	built := now()
	sessions := filepath.Join(e.Project.Dir, project.SessionsDir)
	var id, final string
	team, err := e.TeamFor(o.Team, o.SessionFile, func(name string) (resolve.Vars, error) {
		id = o.ID
		if id == "" {
			id = NewID(name, built)
		}
		final = filepath.Join(sessions, id)
		return resolve.Vars{SessionID: id, SessionDir: final}, checkID(id, final)
	})
	if err != nil {
		return "", err
	}
	templates, err := resolve.TaskTemplates(e)
	if err != nil {
		return "", err
	}
	err = project.WriteGitignore(e.Project)
	if err != nil {
		return "", err
	}
	err = os.MkdirAll(sessions, dirPerm)
	if err != nil {
		return "", fmt.Errorf("sessions folder: %w", err)
	}
	tmp, err := os.MkdirTemp(sessions, tmpPrefix+id+sep)
	if err != nil {
		return "", fmt.Errorf("session folder: %w", err)
	}
	w := &writer{
		tmp: tmp, final: final, id: id, root: e.Project.Root,
		project: e.Project.Dir,
		plugins: map[string]string{}, pluginHashes: map[string]string{}, templates: templates,
	}
	err = w.session(ctx, e, team, built)
	if err == nil {
		err = rename(tmp, final, id)
	}
	if err != nil {
		return "", errors.Join(err, os.RemoveAll(tmp))
	}
	return final, nil
}

// checkID returns an [*InvalidIDError] for an ID that is not valid and an
// [*ExistsError] when dir, the session folder of the ID, exists.
func checkID(id, dir string) error {
	if !ValidID(id) {
		return &InvalidIDError{ID: id}
	}
	_, err := os.Lstat(dir)
	if err == nil {
		return &ExistsError{Dir: dir}
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("session %s: %w", id, err)
	}
	return nil
}

// rename moves the finished folder tmp to final.
func rename(tmp, final, id string) error {
	err := os.Rename(tmp, final)
	if errors.Is(err, fs.ErrExist) {
		return &ExistsError{Dir: final}
	}
	if err != nil {
		return fmt.Errorf("session %s: %w", id, err)
	}
	return nil
}

// NewID returns a new session ID "<team>-<YYYYMMDD-HHMMSS>-<4 hex>", with the
// time now in UTC, each underscore of team made a hyphen, and two random
// bytes. A team name that is empty, too long or has other characters gives an
// ID that [ValidID] rejects. Safe for concurrent use.
func NewID(team string, now time.Time) string {
	var b [idRandomBytes]byte
	_, _ = rand.Read(b[:]) // crypto/rand.Read never returns an error
	return strings.ReplaceAll(team, "_", sep) + sep + now.UTC().Format(idTimeLayout) + sep + hex.EncodeToString(b[:])
}

// ValidID reports whether id is a valid session ID: 1 to 63 lowercase
// letters, digits and hyphens, not starting with a hyphen. An empty id is
// not valid. Safe for concurrent use.
func ValidID(id string) bool {
	if id == "" || len(id) > maxIDLen {
		return false
	}
	for i, c := range id {
		ok := c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' && i > 0
		if !ok {
			return false
		}
	}
	return true
}

// writer writes the files of one session into its temporary folder.
type writer struct {
	tmp     string            // temporary folder
	final   string            // session folder after the rename
	id      string            // session ID
	root    string            // project root
	project string            // .agent-team folder of the project
	plugins map[string]string // source folder of each plugin copy, by path relative to tmp

	// pluginHashes holds the hash of the listing of each plugin copy, by
	// slash path relative to tmp.
	pluginHashes map[string]string

	templates []resolve.TaskTemplate // the task file templates in effect
}

// session writes each file of team.
func (w *writer) session(ctx context.Context, e *resolve.Env, team *resolve.Team, built time.Time) error {
	core := filepath.Join(herdrDir, configDir, "herdr-core")
	cfg, err := herdr.ConfigTOML(team.Herdr)
	if err != nil {
		return err
	}
	members, err := herdr.MembersJSON(team)
	if err != nil {
		return err
	}
	_, err = w.file(filepath.Join(core, "config.toml"), cfg, filePerm)
	if err == nil {
		_, err = w.file(filepath.Join(herdrDir, membersFile), members, filePerm)
	}
	if err == nil {
		err = os.MkdirAll(filepath.Join(w.tmp, herdrDir, stateDir), dirPerm)
	}
	if err != nil {
		return fmt.Errorf("herdr: %w", err)
	}
	outputs := make(map[string]memberOutput, len(team.Members))
	for _, m := range team.Members {
		if ctx != nil && ctx.Err() != nil {
			return fmt.Errorf("build: %w", ctx.Err())
		}
		outputs[m.Name], err = w.member(team, m, core)
		if err != nil {
			return err
		}
	}
	templates, err := w.taskTemplates(team.Machine)
	if err != nil {
		return err
	}
	data, err := manifestJSON(w.id, w.final, e, team, built, outputs, w.pluginHashes, templates)
	if err != nil {
		return err
	}
	_, err = w.file(manifestFile, data, filePerm)
	return err
}

// taskTemplates copies each task file template in effect to
// machines/<machine>/task-templates/<name>.md and returns its entry for
// manifest.json. The members of a machine share the copies.
func (w *writer) taskTemplates(machine string) ([]manifestTemplate, error) {
	entries := make([]manifestTemplate, 0, len(w.templates))
	for _, tt := range w.templates {
		rel := filepath.Join("machines", machine, resolve.TaskTemplateFolder, path.Base(tt.Path))
		hash, err := w.file(rel, tt.Data, templatePerm)
		if err != nil {
			return nil, err
		}
		entries = append(entries, manifestTemplate{
			Name: tt.Name, Library: tt.Library, Path: tt.Path, Version: tt.Version, ContentHash: hash,
		})
	}
	return entries, nil
}

// memberOutput is what manifest.json records of the outputs of one member.
type memberOutput struct {
	hashes    map[string]string // hash of each file, by path relative to the session folder
	effective claude.Effective
}

// member writes the files of member m and its template, and returns the
// hash of each and the effective configuration of m.
func (w *writer) member(team *resolve.Team, m *resolve.Member, core string) (memberOutput, error) {
	rel := filepath.Join("machines", team.Machine, m.Name)
	dir := filepath.Join(w.final, rel)
	out, err := claude.Map(m, claude.Paths{
		SessionDir: w.final, MemberDir: dir, Root: w.root, WorkRoot: team.WorkRoot,
		StateDir: project.TeamStateDir(w.project, team.Name),
	})
	if err != nil {
		return memberOutput{}, err
	}
	judgePath := ""
	if slices.Contains(m.Capabilities, judgeTool) {
		judgePath = filepath.Join(dir, judgeDir)
	}
	launch, err := launchScript(w.id, m.Name, m.SessionName, team.WorkRoot, judgePath, out)
	if err != nil {
		return memberOutput{}, err
	}
	tmpl, err := herdr.Template(team.Name, m, filepath.Join(dir, "launch"))
	if err != nil {
		return memberOutput{}, err
	}
	hashes := map[string]string{}
	cdir := filepath.Join(rel, "claude")
	type file struct {
		path string
		data []byte
		perm fs.FileMode
	}
	files := []file{
		{filepath.Join(rel, "launch"), launch, launchPerm},
		{filepath.Join(cdir, "settings.json"), out.Settings, filePerm},
		{filepath.Join(cdir, "mcp.json"), out.MCP, filePerm},
		{filepath.Join(cdir, "system-prompt.md"), out.SystemPrompt, filePerm},
		// python3 -I runs each hook, so it needs no execute bit.
		{filepath.Join(cdir, filepath.FromSlash(claude.GuardFile)), out.Guard, filePerm},
		{filepath.Join(core, "templates", m.Name+".md"), tmpl, filePerm},
	}
	if out.Hook != nil {
		files = append(files, file{filepath.Join(cdir, filepath.FromSlash(claude.HookFile)), out.Hook, filePerm})
	}
	if judgePath != "" {
		err = w.privateDir(filepath.Join(rel, judgeDir))
		files = append(files, file{
			filepath.Join(rel, judgeDir, filepath.FromSlash(judge.StandInFile)), standIn(judgePath), launchPerm,
		})
	}
	for _, f := range files {
		if err == nil {
			err = w.record(hashes, f.path, f.data, f.perm)
		}
	}
	if err != nil {
		return memberOutput{}, err
	}
	for _, rel := range slices.Sorted(maps.Keys(out.Plugins)) {
		err = w.plugin(out.Plugins[rel], filepath.Join("machines", team.Machine, filepath.FromSlash(rel)))
		if err != nil {
			return memberOutput{}, fmt.Errorf("member %s: plugin %s: %w", m.Name, path.Base(rel), err)
		}
	}
	return memberOutput{hashes: hashes, effective: out.Effective}, nil
}

// privateDir makes the folder rel below the temporary folder, for the user only.
func (w *writer) privateDir(rel string) error {
	abs := filepath.Join(w.tmp, rel)
	return errors.Join(os.MkdirAll(filepath.Dir(abs), dirPerm), os.Mkdir(abs, privatePerm))
}

// plugin copies the plugin folder src to dst, relative to the session
// folder, keeping the mode of each file, and records the hash of the
// listing of the copy in w.pluginHashes. The listing has one line for each
// file, sorted: its slash path relative to dst, its mode in octal and the
// SHA-256 of its content in hex. The members of a machine share
// dst: a dst that the session has from src already is not copied again. A
// dst from another source, or a dst inside or around the copy of a folder
// that does not hold src at the same place, returns a
// [*claude.PluginCollisionError] that names the inner copy.
func (w *writer) plugin(src, dst string) error {
	if prev, ok := w.plugins[dst]; ok {
		if prev != src {
			return &claude.PluginCollisionError{Name: filepath.ToSlash(dst), A: prev, B: src}
		}
		return nil
	}
	for _, d := range slices.Sorted(maps.Keys(w.plugins)) {
		if nestedApart(d, w.plugins[d], dst, src) || nestedApart(dst, src, d, w.plugins[d]) {
			inner := max(d, dst) // the outer path is a prefix of the inner one, so it sorts first
			return &claude.PluginCollisionError{Name: filepath.ToSlash(inner), A: w.plugins[d], B: src}
		}
	}
	w.plugins[dst] = src
	var lines []string
	err := fs.WalkDir(os.DirFS(src), ".", func(rel string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("plugin folder %s: %w", src, err)
		}
		line, err := w.copyEntry(filepath.Join(src, rel), filepath.Join(dst, rel), rel, d)
		if line != "" {
			lines = append(lines, line)
		}
		return err
	})
	if err != nil {
		return err //nolint:wrapcheck // the walk function wraps its errors
	}
	slices.Sort(lines)
	sum := sha256.Sum256([]byte(strings.Join(lines, "")))
	w.pluginHashes[filepath.ToSlash(dst)] = hashPrefix + hex.EncodeToString(sum[:])
	return nil
}

// nestedApart reports whether the copy inner is inside the copy outer while
// its source innerSrc is not at the same place inside outerSrc.
func nestedApart(outer, outerSrc, inner, innerSrc string) bool {
	rel, err := filepath.Rel(outer, inner)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return filepath.Join(outerSrc, rel) != innerSrc
}

// copyEntry copies the plugin entry d at src to target, relative to the
// session folder. For a file it returns its listing line, with rel as its
// path; for a folder it returns "".
func (w *writer) copyEntry(src, target, rel string, d fs.DirEntry) (string, error) {
	if d.IsDir() {
		err := os.MkdirAll(filepath.Join(w.tmp, target), dirPerm)
		if err != nil {
			return "", fmt.Errorf("plugin folder: %w", err)
		}
		return "", nil
	}
	if !d.Type().IsRegular() {
		return "", &PluginFileError{Path: src}
	}
	info, err := d.Info()
	if err != nil {
		return "", fmt.Errorf("plugin file: %w", err)
	}
	data, err := os.ReadFile(filepath.Clean(src))
	if err != nil {
		return "", fmt.Errorf("plugin file: %w", err)
	}
	perm := info.Mode().Perm()
	return fmt.Sprintf("%s %04o %x\n", rel, perm, sha256.Sum256(data)), w.write(target, data, perm)
}

// record writes data to rel and records its hash in hashes by the slash
// form of rel.
func (w *writer) record(hashes map[string]string, rel string, data []byte, perm fs.FileMode) error {
	sum, err := w.file(rel, data, perm)
	if err != nil {
		return err
	}
	hashes[filepath.ToSlash(rel)] = sum
	return nil
}

// file writes data to rel below the temporary folder with mode perm, and
// returns its hash "sha256:<hex>" and the error of the write.
func (w *writer) file(rel string, data []byte, perm fs.FileMode) (string, error) {
	sum := sha256.Sum256(data)
	return hashPrefix + hex.EncodeToString(sum[:]), w.write(rel, data, perm)
}

// write writes data to rel below the temporary folder with mode perm.
func (w *writer) write(rel string, data []byte, perm fs.FileMode) error {
	abs := filepath.Join(w.tmp, rel)
	err := os.MkdirAll(filepath.Dir(abs), dirPerm)
	if err == nil {
		err = os.WriteFile(abs, data, perm) //nolint:gosec // G703: path is below the temporary session folder
	}
	if err == nil {
		// Chmod sets perm exactly, without the umask.
		err = os.Chmod(abs, perm)
	}
	if err != nil {
		return fmt.Errorf("write %s: %w", filepath.ToSlash(rel), err)
	}
	return nil
}
