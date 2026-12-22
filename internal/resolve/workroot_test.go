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
		{"plain", "/a/proj", "t1", data + "/work/proj-fae85d11/t1"},
		{"other root", "/b/proj", "t1", filepath.Join(data, "work", homeID("proj", "/b/proj"), "t1")},
		{"empty team", "/a/proj", "", filepath.Join(data, "work", homeID("proj", "/a/proj"))},
		{"slash root", "/", "t1", filepath.Join(data, "work", homeID("_", "/"), "t1")},
		{"space", "/a/my proj", "t", filepath.Join(data, "work", homeID("my_proj", "/a/my proj"), "t")},
		{"brackets", "/a/proj[1]", "t", filepath.Join(data, "work", homeID("proj_1_", "/a/proj[1]"), "t")},
		{"star", "/a/my*proj", "t", filepath.Join(data, "work", homeID("my_proj", "/a/my*proj"), "t")},
		{"question", "/a/p?", "t", filepath.Join(data, "work", homeID("p_", "/a/p?"), "t")},
		{"unicode", "/a/prój", "t", filepath.Join(data, "work", homeID("pr_j", "/a/prój"), "t")},
		{"kept", "/a/A-z_0.9", "t", filepath.Join(data, "work", homeID("A-z_0.9", "/a/A-z_0.9"), "t")},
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
	if resolve.WorkRoot(data, "/a/my proj", "t") == resolve.WorkRoot(data, "/a/my*proj", "t") {
		t.Error("two names that sanitize alike share a work root")
	}
}
