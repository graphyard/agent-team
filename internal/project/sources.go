// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package project

import (
	"cmp"
	"maps"

	"github.com/graphyard/agent-team/internal/sources"
)

// LockedSource records one locked tool source. The zero value is an empty
// record. A LockedSource is safe for concurrent reads.
type LockedSource struct {
	// Name is the source name.
	Name string
	// Kind is [sources.KindGit] or [sources.KindRelease].
	Kind sources.Kind
	// URL is the git URL or the release URL.
	URL string
	// Track is the track of the source when it was locked.
	Track sources.Track
	// Version is the tag; empty for a branch commit.
	Version string
	// Commit is the full commit hash; empty for a release source.
	Commit string
	// Assets maps "<os>/<arch>" to the SHA-256 hex of the archive. Release
	// sources only.
	Assets map[string]string
	// Pinned is true when project.yaml pinned the source.
	Pinned bool
	// Recipe is the declaration hash of the source ([sources.Spec.DeclHash]).
	Recipe string
}

type lockSourceDoc struct {
	Name    string            `yaml:"name"`
	Git     string            `yaml:"git,omitempty"`
	Release string            `yaml:"release,omitempty"`
	Track   sources.Track     `yaml:"track,omitempty"`
	Version string            `yaml:"version,omitempty"`
	Commit  string            `yaml:"commit,omitempty"`
	Assets  map[string]string `yaml:"assets,omitempty"`
	Pinned  bool              `yaml:"pinned,omitempty"`
	Recipe  string            `yaml:"recipe,omitempty"`
}

func (d *lockSourceDoc) locked() LockedSource {
	s := LockedSource{
		Name: d.Name, Kind: sources.KindGit, URL: d.Git, Track: cmp.Or(d.Track, sources.TrackReleases),
		Version: d.Version, Commit: d.Commit, Assets: d.Assets, Pinned: d.Pinned, Recipe: d.Recipe,
	}
	if d.Release != "" {
		s.Kind, s.URL = sources.KindRelease, d.Release
	}
	return s
}

func (s *LockedSource) doc() lockSourceDoc {
	d := lockSourceDoc{
		Name: s.Name, Version: s.Version, Commit: s.Commit, Assets: s.Assets,
		Pinned: s.Pinned, Recipe: s.Recipe,
	}
	if s.Track == sources.TrackBranch {
		d.Track = s.Track
	}
	if s.Kind == sources.KindRelease {
		d.Release = s.URL
	} else {
		d.Git = s.URL
	}
	return d
}

// Source returns the locked source with the given name. The second result is
// false when the lock has no such source. The Assets map of the result is a
// copy. A nil l has no sources. Safe for concurrent reads.
func (l *Lock) Source(name string) (LockedSource, bool) {
	if l == nil {
		return LockedSource{}, false
	}
	for i := range l.Sources {
		if l.Sources[i].Name == name {
			s := l.Sources[i]
			s.Assets = maps.Clone(s.Assets)
			return s, true
		}
	}
	return LockedSource{}, false
}
