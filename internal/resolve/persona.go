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
	"github.com/graphyard/agent-team/internal/project"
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

// ErrPromptList matches the [*PromptListError] for a prompt that is a list.
var ErrPromptList = errors.New("prompt is a list")

// PromptListError reports a persona layer, or a member with: layer, whose
// prompt is a list. A prompt is one text. It matches [ErrPromptList]. The
// zero value names no file. A *PromptListError is safe for concurrent reads.
type PromptListError struct {
	File string // File is the display name of the file with the list.
	// Library names the extension library that holds the file. It is empty
	// for a file of the project, of core, or the session file.
	Library string
}

// Error returns "<file>: prompt is a list; " and then a fix. For a file of
// an extension library, the fix is to update the library or to ask its
// owner to convert it. For another file, it is an example with an include.
func (e *PromptListError) Error() string {
	if e == nil {
		return ErrPromptList.Error()
	}
	if e.Library != "" {
		return e.File + ": prompt is a list; library " + e.Library +
			" uses the old list form. Run update to move it to a newer version," +
			" or ask its owner to convert it"
	}
	return e.File + ": prompt is a list; write one text, for example:\n" +
		"prompt: |\n  {{include \"fragments/base.md\"}}"
}

// Unwrap returns [ErrPromptList].
func (*PromptListError) Unwrap() error { return ErrPromptList }

// keyPrompt is the persona key that holds the prompt text.
const keyPrompt = "prompt"

// persona is a merged persona before the team layers.
type persona struct {
	doc     map[string]any
	sources []Source
	// fragments holds the sources of the includes in the prompts of the layers,
	// as [resolver.expand] returns them.
	fragments []Source
	// roles holds the roles of the sections in the prompt, as
	// "<protocol>#<role>".
	roles []string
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
		p.doc, p.sources, p.fragments = pp.doc, slices.Clone(pp.sources), slices.Clone(pp.fragments)
		p.roles = slices.Clone(pp.roles)
	}
	for _, l := range append([]*layerFile{f}, r.patches[key]...) {
		err = r.apply(p, l.doc, l)
		if err != nil {
			return nil, err
		}
		p.sources = append(p.sources, l.src)
	}
	r.personas[key] = p
	return p, nil
}

// apply merges the persona layer doc of file f into p. It expands the includes
// of the prompt of doc, appends the text to the prompt of p, and adds the
// sources and the roles of the includes to p. With prompt_mode: replace it
// first drops the prompt of p and its roles, and prompt: null drops them too.
// It applies each {add, remove} map of a tool list to the list of p. It drops
// the keys extends, patches and prompt_mode. A change of a tool list that
// cannot apply returns a [*ListChangeError].
func (r *resolver) apply(p *persona, doc map[string]any, f *layerFile) error {
	lower := p.doc
	layer := maps.Clone(doc)
	delete(layer, "extends")
	delete(layer, "patches")
	delete(layer, "prompt_mode")
	if doc["prompt_mode"] == "replace" {
		lower = maps.Clone(lower)
		delete(lower, keyPrompt)
		p.roles = nil
	}
	if prompt, ok := doc[keyPrompt]; ok && prompt == nil {
		p.roles = nil
	}
	err := changeToolLists(lower, layer, f.display)
	if err != nil {
		return err
	}
	if text, ok := doc[keyPrompt].(string); ok {
		seen := includers{}
		body, srcs, err := r.expand(seen, text, filepath.Dir(f.abs), f.lib, []string{f.abs})
		if err != nil {
			return err
		}
		layer[keyPrompt] = joinPrompts(asString(lower[keyPrompt]), body)
		p.fragments = append(p.fragments, srcs...)
		p.roles = append(p.roles, seen.roles()...)
	}
	p.doc = merge.Merge(lower, layer)
	return nil
}

// joinPrompts puts upper after lower with one empty line between them. Each
// text loses its trailing newlines; an empty text adds nothing.
func joinPrompts(lower, upper string) string {
	lower, upper = strings.TrimRight(lower, "\r\n"), strings.TrimRight(upper, "\r\n")
	if lower == "" || upper == "" {
		return lower + upper
	}
	return lower + "\n\n" + upper
}

// lookupOrder returns the names of the libraries in the order of a lookup of a
// name without a library: the project, the extension libraries in project.yaml
// order, then core.
func lookupOrder(p *project.Project) []string {
	order := []string{projectLib}
	for _, l := range p.Libraries {
		order = append(order, l.Name)
	}
	return append(order, coreLib)
}

// capability finds the capability name. A qualified name is looked up in its
// library. Otherwise the lookup order is the project, the extension
// libraries in project.yaml order, then core; the first match wins.
func (r *resolver) capability(name string) (string, *library.Library, error) {
	order := []string{""}
	if !strings.Contains(name, ":") {
		order = lookupOrder(r.env.Project)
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
