// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"errors"
	"testing"
)

// TestCheckOverlapPairs checks that checkOverlap compares each ordered pair
// of members, so that no member is left out in one direction.
func TestCheckOverlapPairs(t *testing.T) {
	t.Parallel()
	rules := func(name string) memberRules {
		return memberRules{name: name, rules: []string{"Edit(//w/*/verdict-*-" + name + ".md)"}}
	}
	tests := []struct {
		name    string
		members []memberRules
		pairs   int
		overlap bool
	}{
		{"no member", nil, 0, false},
		{"one member", []memberRules{rules("a")}, 0, false},
		{"three members", []memberRules{rules("a"), rules("b"), rules("c")}, 6, false},
		{"the last pair", []memberRules{rules("c-a"), rules("b"), rules("a")}, 5, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			pairs, err := checkOverlap("", "/w", tt.members)
			if pairs != tt.pairs || errors.Is(err, ErrFileOverlap) != tt.overlap {
				t.Errorf("checkOverlap = %d, %v, want %d pairs, overlap %t", pairs, err, tt.pairs, tt.overlap)
			}
		})
	}
}

// TestCheckOverlapInstance checks that the file of a rule with a character
// class or a "?" is one that the rule itself matches.
func TestCheckOverlapInstance(t *testing.T) {
	t.Parallel()
	_, err := checkOverlap("", "", []memberRules{
		{name: "a", rules: []string{"Edit(//w/*/verdict-*-a.md)"}},
		{name: "b-a", rules: []string{"Edit(//w/*/[v]erdict-?-b-a.md)"}},
	})
	var overlap *FileOverlapError
	if !errors.As(err, &overlap) || overlap.File != "/w/*/verdict-1-b-a.md" {
		t.Errorf("err = %v, want an overlap on /w/*/verdict-1-b-a.md", err)
	}
}

// TestFileOverlapErrorNil checks that a nil error has a text and matches its
// sentinel.
func TestFileOverlapErrorNil(t *testing.T) {
	t.Parallel()
	var err error = (*FileOverlapError)(nil)
	if got := err.Error(); got != "overlapping task files" || !errors.Is(err, ErrFileOverlap) {
		t.Errorf("nil error = %q, matches sentinel %t", got, errors.Is(err, ErrFileOverlap))
	}
}
