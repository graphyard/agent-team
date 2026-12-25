// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/graphyard/agent-team/internal/sources"
)

// ErrReleasePlugin matches the [*ReleasePluginError] for a source:<name>
// plugin that names a release source.
var ErrReleasePlugin = errors.New("release source as plugin")

// ReleasePluginError reports a source:<name> plugin of a capability that
// names a release source; only the prepared copy of a git source is a
// plugin. It matches [ErrReleasePlugin]. A *ReleasePluginError is safe for
// concurrent reads.
type ReleasePluginError struct {
	File   string // File names the capability file, for example "core:capabilities/x.yaml".
	Source string // Source is the source name.
}

// Error returns "<file>: source <source> is a release; use {{source.<source>}}".
func (e *ReleasePluginError) Error() string {
	if e == nil {
		return ErrReleasePlugin.Error()
	}
	return e.File + ": source " + e.Source + " is a release; use {{source." + e.Source + "}}"
}

// Unwrap returns [ErrReleasePlugin].
func (*ReleasePluginError) Unwrap() error { return ErrReleasePlugin }

// sourcePlugin adds the cache folder of the source src of the library of
// capability file f to m as a plugin, and records "source.<src>" in used. A
// source that the library does not declare returns a
// [*sources.UnknownSourceError], and a release source a
// [*ReleasePluginError].
func (r *resolver) sourcePlugin(m *Member, f *layerFile, src string, used map[string]bool) error {
	dir, locked := r.env.Sources[src]
	spec, own := f.lib.Sources[src]
	if !own || !locked {
		return fmt.Errorf(errWrap, f.display, &sources.UnknownSourceError{
			Name: src, Known: slices.Collect(maps.Keys(f.lib.Sources)),
		})
	}
	if spec.Kind == sources.KindRelease {
		return &ReleasePluginError{File: f.display, Source: src}
	}
	used[sourcePrefix+src] = true
	if !slices.ContainsFunc(m.Plugins, func(p Plugin) bool { return p.Abs == dir }) {
		m.Plugins = append(m.Plugins, Plugin{Library: sourceLib, Path: src, Abs: dir})
	}
	return nil
}
