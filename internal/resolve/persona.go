// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/merge"
	"github.com/graphyard/agent-team/internal/schema"
)

// ErrExtendsCycle matches the [*CycleError] for an extends chain that
// returns to one of its personas.
var ErrExtendsCycle = errors.New("extends cycle")

// CycleError reports an extends chain with a cycle. It matches
// [ErrExtendsCycle]. A *CycleError is safe for concurrent reads.
type CycleError struct {
	// Chain holds the references as written, from the first persona of the
	// cycle back to it.
	Chain []string
}

// Error returns "extends cycle: a -> b -> a".
func (e *CycleError) Error() string { return "extends cycle: " + strings.Join(e.Chain, " -> ") }

// Unwrap returns [ErrExtendsCycle].
func (*CycleError) Unwrap() error { return ErrExtendsCycle }

// ErrNoMapping matches the [*MappingError] for a capability without a
// mapping for the provider of a persona.
var ErrNoMapping = errors.New("capability has no mapping")

// MappingError reports a capability that has no mapping for a provider.
// It matches [ErrNoMapping]. A *MappingError is safe for concurrent reads.
type MappingError struct {
	Capability string // Capability is the capability name as written.
	Provider   string // Provider is the provider of the persona.
}

// Error returns "capability <name> has no mapping for provider <provider>".
func (e *MappingError) Error() string {
	return "capability " + e.Capability + " has no mapping for provider " + e.Provider
}

// Unwrap returns [ErrNoMapping].
func (*MappingError) Unwrap() error { return ErrNoMapping }

// keyPrompt is the persona key whose lists append.
const keyPrompt = "prompt"

// defaultProvider is the provider of a persona that names none.
const defaultProvider = "claude"

// persona is a merged persona before the team layers.
type persona struct {
	doc     map[string]any
	sources []Source
}

// frame is one persona on the extends stack.
type frame struct{ key, written string }

// persona resolves ref: its parent, its file, then each project patch.
// written is the reference as the file that names it wrote it.
func (r *resolver) persona(ref library.Ref, written string, stack []frame) (*persona, error) {
	key := ref.String()
	for i, f := range stack {
		if f.key == key {
			chain := make([]string, 0, len(stack)-i+1)
			for _, g := range stack[i:] {
				chain = append(chain, g.written)
			}
			return nil, &CycleError{Chain: append(chain, written)}
		}
	}
	if p, ok := r.personas[key]; ok {
		return p, nil
	}
	abs, lib, err := r.file(ref)
	if err != nil {
		return nil, err
	}
	f, err := r.read(abs, lib, schema.PersonaLayer)
	if err != nil {
		return nil, err
	}
	p := &persona{}
	if parent := asString(f.doc["extends"]); parent != "" {
		pref, perr := parseRef(parent, lib.Name, "personas")
		if perr != nil {
			return nil, fmt.Errorf(errWrap, f.display, perr)
		}
		pp, perr := r.persona(pref, parent, append(slices.Clip(stack), frame{key, written}))
		if perr != nil {
			return nil, perr
		}
		p.doc, p.sources = pp.doc, slices.Clone(pp.sources)
	}
	for _, l := range append([]*layerFile{f}, r.patches[key]...) {
		p.doc, err = r.apply(p.doc, l.doc, l)
		if err != nil {
			return nil, err
		}
		p.sources = append(p.sources, l.src)
	}
	r.personas[key] = p
	return p, nil
}

// apply merges the persona layer doc of file f over lower. It resolves each
// include of doc to an absolute path, drops the prompt of lower when doc has
// prompt_mode: replace, and drops the keys extends, patches and prompt_mode.
func (r *resolver) apply(lower, doc map[string]any, f *layerFile) (map[string]any, error) {
	layer := maps.Clone(doc)
	delete(layer, "extends")
	delete(layer, "patches")
	delete(layer, "prompt_mode")
	if items := asList(doc[keyPrompt]); items != nil {
		out := make([]any, len(items))
		for i, it := range items {
			out[i] = it
			inc := asString(asMap(it)["include"])
			if inc == "" {
				continue
			}
			abs, err := library.IncludePath(inc, filepath.Dir(f.abs), f.lib, r.env.Libs)
			if err != nil {
				return nil, fmt.Errorf(errWrap, f.display, err)
			}
			out[i] = map[string]any{"include": abs}
		}
		layer[keyPrompt] = out
	}
	if doc["prompt_mode"] == "replace" {
		lower = maps.Clone(lower)
		delete(lower, keyPrompt)
	}
	return merge.Merge(lower, layer, keyPrompt), nil
}

// capability finds the capability name. A qualified name is looked up in its
// library. Otherwise the lookup order is the project, the extension
// libraries in project.yaml order, then core; the first match wins.
func (r *resolver) capability(name string) (string, *library.Library, error) {
	order := []string{""}
	if !strings.Contains(name, ":") {
		ext := make([]string, len(r.env.Project.Libraries))
		for i, l := range r.env.Project.Libraries {
			ext[i] = l.Name
		}
		order = slices.Concat([]string{projectLib}, ext, []string{"core"})
	}
	for _, lib := range order {
		if lib != "" {
			_, err := r.env.Libs.Get(lib)
			if err != nil {
				continue
			}
		}
		ref, err := parseRef(name, lib, "capabilities")
		if err != nil {
			return "", nil, fmt.Errorf("capability %s: %w", name, err)
		}
		abs, l, err := r.env.Libs.File(ref, ".yaml")
		if err == nil {
			return abs, l, nil
		}
		if !errors.Is(err, library.ErrNotFound) {
			return "", nil, fmt.Errorf("capability %s: %w", name, err)
		}
	}
	return "", nil, fmt.Errorf("capability %s %w", name, library.ErrNotFound)
}

// capabilities resolves the capabilities of m for provider and fills in its
// plugin folders, MCP servers and sources.
func (r *resolver) capabilities(m *Member, names []any, provider string) error {
	for _, n := range names {
		name := asString(n)
		abs, lib, err := r.capability(name)
		if err != nil {
			return err
		}
		f, err := r.read(abs, lib, schema.Capability)
		if err != nil {
			return err
		}
		m.Sources = append(m.Sources, f.src)
		mapping, ok := f.doc[provider]
		if !ok {
			return &MappingError{Capability: name, Provider: provider}
		}
		for _, p := range asList(asMap(mapping)["plugins"]) {
			spec := asString(p)
			dir, err := library.IncludePath(spec, filepath.Dir(abs), lib, r.env.Libs)
			if err != nil {
				return fmt.Errorf(errWrap, f.display, err)
			}
			if !slices.Contains(m.Plugins, dir) {
				m.Plugins = append(m.Plugins, dir)
			}
		}
		for _, s := range asList(f.doc["mcp_servers"]) {
			if !slices.Contains(m.MCPServers, asString(s)) {
				m.MCPServers = append(m.MCPServers, asString(s))
			}
		}
	}
	return nil
}
