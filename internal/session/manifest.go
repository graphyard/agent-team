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
	"github.com/graphyard/agent-team/internal/version"
)

// manifestSchema is the schema version of manifest.json.
const manifestSchema = 1

// manifest is the content of manifest.json.
type manifest struct {
	Schema           int                       `json:"schema"`
	SessionID        string                    `json:"session_id"`
	Team             string                    `json:"team"`
	TeamName         string                    `json:"team_name"`
	BuildTime        string                    `json:"build_time"`
	AgentTeamVersion string                    `json:"agent_team_version"`
	Libraries        []manifestLibrary         `json:"libraries"`
	Members          map[string]manifestMember `json:"members"`
	Plugins          map[string]string         `json:"plugins"`
	TrustPaths       []string                  `json:"trust_paths"`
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

// manifestJSON returns manifest.json of session id. outputs holds the
// output hashes and the effective configuration of each member by name;
// plugins holds the listing hash of each plugin copy by slash path.
func manifestJSON(
	id string, e *resolve.Env, team *resolve.Team, built time.Time, outputs map[string]memberOutput,
	plugins map[string]string,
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
	for _, m := range team.Members {
		sources := make([]manifestSource, 0, len(m.Sources))
		for _, s := range m.Sources {
			sources = append(sources, manifestSource{
				Library: s.Library, Path: s.Path, Version: s.Version, ContentHash: hashPrefix + s.SHA256,
			})
		}
		members[m.Name] = manifestMember{
			PersonaRef: m.PersonaRef, Persona: m.Persona, Effective: outputs[m.Name].effective,
			Sources: sources, Outputs: outputs[m.Name].hashes,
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
		Team:             team.Ref,
		TeamName:         team.Name,
		BuildTime:        built.UTC().Format(time.RFC3339),
		AgentTeamVersion: version.Version,
		Libraries:        libs,
		Members:          members,
		Plugins:          plugins,
		TrustPaths:       slices.Compact(trust),
	})
	if err != nil {
		return nil, fmt.Errorf("encode manifest.json: %w", err)
	}
	return b.Bytes(), nil
}
