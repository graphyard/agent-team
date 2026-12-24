// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package session

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/graphyard/agent-team/internal/claude"
	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/sources"
	"github.com/graphyard/agent-team/internal/version"
)

// manifestSchema is the schema version of manifest.json.
const manifestSchema = 1

// manifest is the content of manifest.json.
type manifest struct {
	Schema           int                       `json:"schema"`
	SessionID        string                    `json:"session_id"`
	SessionDir       string                    `json:"session_dir"`
	Team             string                    `json:"team"`
	TeamName         string                    `json:"team_name"`
	Hub              string                    `json:"hub"`
	BuildTime        string                    `json:"build_time"`
	AgentTeamVersion string                    `json:"agent_team_version"`
	Libraries        []manifestLibrary         `json:"libraries"`
	Members          map[string]manifestMember `json:"members"`
	Sources          []manifestToolSource      `json:"sources"`
	Plugins          map[string]string         `json:"plugins"`
	TaskTemplates    []manifestTemplate        `json:"task_templates"`
	TrustPaths       []string                  `json:"trust_paths"`
	PassEnv          []string                  `json:"pass_env"`
}

// manifestTemplate records one task file template in effect: its name and the
// file that won.
type manifestTemplate struct {
	Name        string `json:"name"`
	Library     string `json:"library"`
	Path        string `json:"path"`
	Version     string `json:"version,omitempty"`
	ContentHash string `json:"content_hash"`
}

// manifestToolSource records one tool source that a member of the team
// uses. AssetSHA256 is the checksum of the archive of the build platform,
// for a release source only.
type manifestToolSource struct {
	Name        string        `json:"name"`
	Kind        sources.Kind  `json:"kind"`
	Track       sources.Track `json:"track"`
	Version     string        `json:"version,omitempty"`
	Commit      string        `json:"commit,omitempty"`
	AssetSHA256 string        `json:"asset_sha256,omitempty"`
}

// manifestLibrary records the core library (version and content hash) or
// an extension library (git URL, ref and commit).
type manifestLibrary struct {
	Name        string `json:"name"`
	Version     string `json:"version,omitempty"`
	ContentHash string `json:"content_hash,omitempty"`
	Git         string `json:"git,omitempty"`
	Ref         string `json:"ref,omitempty"`
	Commit      string `json:"commit,omitempty"`
}

// manifestMember records one member.
type manifestMember struct {
	PersonaRef string            `json:"persona_ref"`
	HCSession  string            `json:"hc_session"`
	Persona    map[string]any    `json:"persona"`
	Effective  claude.Effective  `json:"effective"`
	Sources    []manifestSource  `json:"sources"`
	Outputs    map[string]string `json:"outputs"`
}

// manifestSource records one file that contributed to a member.
type manifestSource struct {
	Library     string `json:"library,omitempty"`
	Path        string `json:"path"`
	Version     string `json:"version,omitempty"`
	ContentHash string `json:"content_hash"`
}

// manifestJSON returns manifest.json of session id in the folder dir. outputs holds the
// output hashes and the effective configuration of each member by name;
// plugins holds the listing hash of each plugin copy by slash path; templates
// holds the entry of each task file template in effect.
func manifestJSON(
	id, dir string, e *resolve.Env, team *resolve.Team, built time.Time, outputs map[string]memberOutput,
	plugins map[string]string, templates []manifestTemplate,
) ([]byte, error) {
	libs := make([]manifestLibrary, 0, 1+len(e.Project.Libraries))
	core := e.Lock.Core
	libs = append(libs, manifestLibrary{Name: "core", Version: core.Version, ContentHash: core.ContentHash})
	for _, s := range e.Project.Libraries {
		l, _ := e.Lock.Entry(s.Name) // resolve.Open checked that the lock has each library
		libs = append(libs, manifestLibrary{Name: l.Name, Git: l.Git, Ref: l.Ref, Commit: l.Commit})
	}
	members := make(map[string]manifestMember, len(team.Members))
	trust := make([]string, 0, len(team.Members))
	var used []string
	for _, m := range team.Members {
		used = append(used, m.ToolSources...)
		files := make([]manifestSource, 0, len(m.Sources))
		for _, s := range m.Sources {
			files = append(files, manifestSource{
				Library: s.Library, Path: s.Path, Version: s.Version, ContentHash: hashPrefix + s.SHA256,
			})
		}
		members[m.Name] = manifestMember{
			PersonaRef: m.PersonaRef, HCSession: m.SessionName, Persona: m.Persona,
			Effective: outputs[m.Name].effective, Sources: files, Outputs: outputs[m.Name].hashes,
		}
		trust = append(trust, m.Workdir)
	}
	slices.Sort(trust)
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	err := enc.Encode(manifest{
		Schema:           manifestSchema,
		SessionID:        id,
		SessionDir:       dir,
		Team:             team.Ref,
		TeamName:         team.Name,
		Hub:              team.Hub,
		BuildTime:        built.UTC().Format(time.RFC3339),
		AgentTeamVersion: version.Version,
		Libraries:        libs,
		Members:          members,
		Sources:          toolSources(e, used),
		Plugins:          plugins,
		TaskTemplates:    templates,
		TrustPaths:       slices.Compact(trust),
		PassEnv:          append([]string{}, e.Project.PassEnv...),
	})
	if err != nil {
		return nil, fmt.Errorf("encode manifest.json: %w", err)
	}
	return b.Bytes(), nil
}

// toolSources returns the manifest record of each locked source of e whose
// name is in names, sorted by name, without repeats. An empty e.Platform
// means the platform of the running program.
func toolSources(e *resolve.Env, names []string) []manifestToolSource {
	plat := e.Platform
	if plat == "" {
		plat = (&sources.Fetcher{}).InstallPlatform()
	}
	slices.Sort(names)
	out := make([]manifestToolSource, 0, len(names))
	for _, name := range slices.Compact(names) {
		s, _ := e.Lock.Source(name) // resolve.Open checked that the lock has each source
		r := manifestToolSource{Name: s.Name, Kind: s.Kind, Track: s.Track, Version: s.Version, Commit: s.Commit}
		if s.Kind == sources.KindRelease {
			r.AssetSHA256 = s.Assets[plat]
		}
		out = append(out, r)
	}
	return out
}
