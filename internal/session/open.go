// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/graphyard/agent-team/internal/herdr"
	"github.com/graphyard/agent-team/internal/judge"
	"github.com/graphyard/agent-team/internal/project"
)

// ErrFolder matches each error that [Open] returns: the folder is not a session
// as the build wrote it, in its place.
var ErrFolder = errors.New("not a usable session folder")

// ErrOlder matches the error of [Open] for a session of an older agent-team, whose
// manifest has not each field. Such an error matches [ErrFolder] too.
var ErrOlder = fmt.Errorf("%w: built by an older agent-team", ErrFolder)

// folderError is the reason of an [ErrFolder], without the text of ErrFolder.
type folderError string

func (e folderError) Error() string { return string(e) }

func (folderError) Unwrap() error { return ErrFolder }

// olderError is the folder of an [ErrOlder].
type olderError string

func (e olderError) Error() string { return string(e) + ": built by an older agent-team: build again" }

func (olderError) Unwrap() error { return ErrOlder }

// Session is a built session folder, as [Open] reads it. The zero value names
// no folder. A Session is safe for concurrent reads.
type Session struct {
	// ID is the session ID, which is the name of the folder.
	ID string
	// Dir is the folder as the build wrote it: the files of the session hold
	// this path.
	Dir string
	// Team is the name of the team.
	Team string
	// Built is the time of the build in UTC, or the zero time when the manifest has
	// no time that can be read.
	Built time.Time
	// ConfigHome and StateHome are the XDG_CONFIG_HOME and the XDG_STATE_HOME
	// of the core of the session.
	ConfigHome, StateHome string
	// StateDir is the state folder of the team, which outlives the session.
	StateDir string
	// Hub is the member that each other member can send messages to, or "" for
	// a team with no hub.
	Hub string
	// TrustPaths holds the working folders of the members.
	TrustPaths []string
	// PassEnv holds the sorted names of pass_env of the project.
	PassEnv []string
	// Members holds the members in the order of members.json.
	Members []Member
}

// Member is one member of a [Session]. The zero value names no member. A
// Member is safe for concurrent reads.
type Member struct {
	Name string   // Name is the name of the member.
	Mode string   // Mode is the permission mode of its persona.
	Args []string // Args holds the arguments of hc run, without --bg.
	// HCSession is the private herdr name of the member: hc in the member uses
	// the core with this name, and not the core of the team.
	HCSession string
	// JudgeHome is the state folder of TokenEconomizer of a member with a judge, or
	// "" for a member with none.
	JudgeHome string
}

// Open reads the session folder dir. It returns an error that matches
// [ErrFolder] unless dir is a folder that [Build] wrote, in its place: not a
// link, not a copy and not moved, because the files of a session hold absolute
// paths. An empty dir is the working folder. Safe for concurrent use.
func Open(dir string) (*Session, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, folderError(err.Error())
	}
	refuse := func(format string, a ...any) (*Session, error) {
		return nil, folderError(fmt.Sprintf(format, a...))
	}
	info, err := os.Lstat(abs)
	if err != nil || !info.IsDir() {
		return refuse("%s is not a session folder", abs)
	}
	var m manifest
	err = readJSON(filepath.Join(abs, manifestFile), &m)
	if err != nil {
		return refuse("%v", err)
	}
	if m.Schema != manifestSchema {
		return refuse("%s: schema %d, want %d", filepath.Join(abs, manifestFile), m.Schema, manifestSchema)
	}
	if m.SessionDir == "" || m.PassEnv == nil {
		return nil, olderError(abs)
	}
	built, err := os.Stat(m.SessionDir)
	if err != nil || !os.SameFile(info, built) {
		return refuse("%s: the folder was moved or copied from %s: build again", abs, m.SessionDir)
	}
	if name := filepath.Base(abs); m.SessionID != name || !ValidID(name) {
		return refuse("%s: session_id %q is not the name of the folder, %q, or is not valid", abs, m.SessionID, name)
	}
	members, err := readMembers(abs, &m)
	if err != nil {
		return nil, err
	}
	// The time is only for a list of sessions, so a bad one refuses no session.
	at, _ := time.Parse(time.RFC3339, m.BuildTime) //nolint:errcheck // The zero time says it.
	return &Session{
		ID: m.SessionID, Dir: m.SessionDir, Team: m.TeamName, Built: at.UTC(), Hub: m.Hub,
		TrustPaths: m.TrustPaths, PassEnv: m.PassEnv,
		ConfigHome: filepath.Join(m.SessionDir, herdrDir, configDir),
		StateHome:  filepath.Join(m.SessionDir, herdrDir, stateDir),
		StateDir:   project.TeamStateDir(filepath.Dir(filepath.Dir(m.SessionDir)), m.TeamName),
		Members:    members,
	}, nil
}

// DirOf returns the session folder whose [Session.ConfigHome] has the path
// config, or "" for a path of another form. The folder need not exist.
func DirOf(config string) string {
	dir, ok := strings.CutSuffix(filepath.Clean(config), string(filepath.Separator)+filepath.Join(herdrDir, configDir))
	if !ok || !filepath.IsAbs(dir) {
		return ""
	}
	return dir
}

// readMembers returns the members of the session folder dir with the manifest m,
// in the order of members.json. Its error matches [ErrFolder].
func readMembers(dir string, m *manifest) ([]Member, error) {
	var doc struct {
		Members []herdr.RunSpec `json:"members"`
	}
	file := filepath.Join(dir, herdrDir, membersFile)
	err := readJSON(file, &doc)
	if err != nil {
		return nil, folderError(err.Error())
	}
	if len(doc.Members) == 0 {
		return nil, folderError(file + " has no member")
	}
	members := make([]Member, 0, len(doc.Members))
	for _, r := range doc.Members {
		own := m.Members[r.Name]
		if own.HCSession == "" {
			return nil, olderError(dir)
		}
		mode, _ := own.Persona["permission_mode"].(string) //nolint:errcheck,revive // "" is no mode.
		members = append(members, Member{
			Name: r.Name, Mode: mode, Args: r.Args, HCSession: own.HCSession, JudgeHome: judgeHome(&own),
		})
	}
	return members, nil
}

// judgeHome returns the state folder of TokenEconomizer of the member m when the
// build gave it a judge, or "".
func judgeHome(m *manifestMember) string {
	for rel := range m.Outputs {
		if strings.HasSuffix(rel, "/"+judgeDir+"/"+judge.StandInFile) {
			return m.Effective.Env[judgeHomeVar]
		}
	}
	return ""
}

// readJSON reads the JSON file into v. The error names the file.
func readJSON(file string, v any) error {
	data, err := os.ReadFile(file) //nolint:gosec // G304: a file of the session folder.
	if err != nil {
		return fmt.Errorf("read session: %w", err)
	}
	err = json.Unmarshal(data, v)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	return nil
}
