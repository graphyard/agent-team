// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

const (
	toolsGoMod = "go.mod"
	matchGcl   = "match.custom-gcl.yml"
)

func TestCheckLintVersion(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		goMod     string
		customGcl string
		wantErr   string // Empty means no error.
	}{
		{name: "match", goMod: toolsGoMod, customGcl: matchGcl},
		{name: "drift", goMod: toolsGoMod, customGcl: "drift.custom-gcl.yml", wantErr: "v2.14.0"},
		{name: "no_version", goMod: toolsGoMod, customGcl: "noversion.custom-gcl.yml", wantErr: "no version"},
		{name: "no_golangci_lint", goMod: "nolint.go.mod", customGcl: matchGcl, wantErr: "does not require"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			goMod := filepath.Join("testdata", "lintversion", tt.goMod)
			customGcl := filepath.Join("testdata", "lintversion", tt.customGcl)
			err := checkLintVersion(goMod, customGcl)

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("checkLintVersion() = %v, want nil", err)
				}

				return
			}

			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("checkLintVersion() = %v, want an error that contains %q", err, tt.wantErr)
			}
		})
	}
}
