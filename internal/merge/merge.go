// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package merge combines two layers of decoded YAML configuration.
package merge

import "slices"

// Merge returns a new map that holds lower overlaid with higher. It does not
// change its inputs and the result shares no map or list with them. Both
// inputs can be nil; a nil input counts as empty.
//
// Maps merge key by key. A scalar or a list in higher replaces the value in
// lower. A nil value in higher deletes the key from the result at any depth.
// Nil values inside values that the result takes from higher are dropped.
// A top-level key named in appendKeys whose values in lower and higher are
// both lists gets the list of lower followed by the list of higher.
//
// Merge is safe for concurrent use if no caller changes the inputs during
// the call.
func Merge(lower, higher map[string]any, appendKeys ...string) map[string]any {
	out := cloneMap(lower)
	for k, hv := range higher {
		if hv == nil {
			delete(out, k)
			continue
		}
		if hl, ok := hv.([]any); ok && slices.Contains(appendKeys, k) {
			if ll, ok := out[k].([]any); ok {
				out[k] = append(ll, cloneList(hl)...)
				continue
			}
		}
		out[k] = mergeValue(out[k], hv)
	}
	return out
}

// mergeValue returns the merge of lo and hi, where hi is not nil.
func mergeValue(lo, hi any) any {
	hm, hiIsMap := hi.(map[string]any)
	lm, loIsMap := lo.(map[string]any)
	if !hiIsMap || !loIsMap {
		return clone(hi)
	}
	for k, hv := range hm {
		if hv == nil {
			delete(lm, k)
			continue
		}
		lm[k] = mergeValue(lm[k], hv)
	}
	return lm
}

// clone returns a deep copy of v without nil map values.
func clone(v any) any {
	switch t := v.(type) {
	case map[string]any:
		return cloneMap(t)
	case []any:
		return cloneList(t)
	default:
		return v
	}
}

// cloneMap returns a deep copy of m without nil values. A nil map becomes an
// empty map.
func cloneMap(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	for k, e := range m {
		if e != nil {
			out[k] = clone(e)
		}
	}
	return out
}

// cloneList returns a deep copy of l.
func cloneList(l []any) []any {
	out := make([]any, len(l))
	for i, e := range l {
		out[i] = clone(e)
	}
	return out
}
