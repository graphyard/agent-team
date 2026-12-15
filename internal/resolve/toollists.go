// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"errors"
	"maps"
	"slices"
)

// ErrListChange matches the [*ListChangeError] for an add or a remove of a
// tool list that cannot apply.
var ErrListChange = errors.New("bad list change")

// ListChangeKind names why a change of a tool list cannot apply. The zero
// value is not a valid kind. A ListChangeKind is safe for concurrent reads.
type ListChangeKind string

// The reasons of a [ListChangeError].
const (
	// ListChangeMissing is a remove entry that the lower layers do not have.
	ListChangeMissing ListChangeKind = "missing"
	// ListChangeBoth is an entry in both add and remove of one layer.
	ListChangeBoth ListChangeKind = "add-and-remove"
)

// ListChangeError reports an add or a remove of a tool list that cannot
// apply. It matches [ErrListChange]. The zero value names no file, key or
// rule. A *ListChangeError is safe for concurrent reads.
type ListChangeError struct {
	Kind ListChangeKind // Kind tells why the change cannot apply.
	File string         // File is the display name of the file with the change.
	Key  string         // Key is the persona key, "tools.allow" or "tools.deny".
	Rule string         // Rule is the tool rule as written.
}

// Error returns "<file>: <key>: <rule> is in add and in remove" for
// [ListChangeBoth], and otherwise "<file>: <key>: cannot remove <rule>:
// the lower layers do not have it". A nil e returns the text of
// [ErrListChange].
func (e *ListChangeError) Error() string {
	if e == nil {
		return ErrListChange.Error()
	}
	at := e.File + ": " + e.Key + ": "
	if e.Kind == ListChangeBoth {
		return at + e.Rule + " is in add and in remove"
	}
	return at + "cannot remove " + e.Rule + ": the lower layers do not have it"
}

// Unwrap returns [ErrListChange].
func (*ListChangeError) Unwrap() error { return ErrListChange }

// changeToolLists sets each tool list of layer that is an {add, remove} map to
// the list that the map makes from the list of lower. It drops a map that
// changes nothing when lower has no such list. file is the display name of
// the file of layer. It does not change lower, or a map that layer holds. Both
// maps match the persona layer schema, except that the lists of lower are
// plain.
func changeToolLists(lower, layer map[string]any, file string) error {
	tools := maps.Clone(asMap(layer[keyTools]))
	if tools == nil {
		return nil
	}
	for _, key := range []string{"allow", "deny"} {
		change, ok := tools[key].(map[string]any)
		if !ok {
			continue
		}
		base, found := asMap(lower[keyTools])[key].([]any)
		list, err := changeList(base, asList(change["add"]), asList(change["remove"]), file, keyTools+"."+key)
		if err != nil {
			return err
		}
		if !found && len(list) == 0 {
			delete(tools, key)
			continue
		}
		tools[key] = list
	}
	layer[keyTools] = tools
	return nil
}

// changeList returns base without each entry of remove, then each entry of
// add that the result does not have, in the order of add. Entries match by
// their exact text. It does not change base. file and key name the list in
// the [*ListChangeError] that it returns.
func changeList(base, add, remove []any, file, key string) ([]any, error) {
	for _, e := range remove {
		switch {
		case slices.Contains(add, e):
			return nil, &ListChangeError{Kind: ListChangeBoth, File: file, Key: key, Rule: asString(e)}
		case !slices.Contains(base, e):
			return nil, &ListChangeError{Kind: ListChangeMissing, File: file, Key: key, Rule: asString(e)}
		}
	}
	out := slices.DeleteFunc(slices.Clone(base), func(e any) bool { return slices.Contains(remove, e) })
	for _, e := range add {
		if !slices.Contains(out, e) {
			out = append(out, e)
		}
	}
	return out, nil
}
