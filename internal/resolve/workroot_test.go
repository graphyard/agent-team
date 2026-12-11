// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
)

func homeID(name, root string) string {
	sum := sha256.Sum256([]byte(root))
	return name + "-" + hex.EncodeToString(sum[:])[:8]
}

func TestWorkRoot(t *testing.T) {
	t.Parallel()
	const data = "/d/agent-team"
	tests := []struct{ name, root, team, want string }{
		{"plain", "/a/proj", "t1", filepath.Join(data, "work", homeID("proj", "/a/proj"), "t1")},
		{"other root", "/b/proj", "t1", filepath.Join(data, "work", homeID("proj", "/b/proj"), "t1")},
		{"empty team", "/a/proj", "", filepath.Join(data, "work", homeID("proj", "/a/proj"))},
		{"slash root", "/", "t1", filepath.Join(data, "work", homeID("", "/"), "t1")},
		{"space", "/a/my proj", "t", filepath.Join(data, "work", homeID("my proj", "/a/my proj"), "t")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := resolve.WorkRoot(data, tt.root, tt.team); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
	if resolve.WorkRoot(data, "/a/proj", "t") == resolve.WorkRoot(data, "/b/proj", "t") {
		t.Error("two roots with one name share a work root")
	}
}
