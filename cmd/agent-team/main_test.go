// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"io/fs"
	"strings"
	"testing"

	corelib "github.com/graphyard/agent-team/library"

	"github.com/graphyard/agent-team/internal/version"
)

func wantCommands() []string {
	return []string{"lock", "update", "fetch", "validate", "build", "explain"}
}

func TestRunNoArgsPrintsUsage(t *testing.T) {
	t.Parallel()
	var out, errb bytes.Buffer
	if code := run(nil, &out, &errb); code != 2 {
		t.Fatalf("code=%d", code)
	}
	for _, c := range wantCommands() {
		if !strings.Contains(errb.String(), c) {
			t.Errorf("usage missing %q", c)
		}
	}
}

func TestRunUnknownCommandPrintsUsage(t *testing.T) {
	t.Parallel()
	var out, errb bytes.Buffer
	if code := run([]string{"bogus"}, &out, &errb); code != 2 || !strings.Contains(errb.String(), "build") {
		t.Fatalf("code=%d err=%q", code, errb.String())
	}
}

func TestRunVersion(t *testing.T) {
	t.Parallel()
	var out, errb bytes.Buffer
	if code := run([]string{"version"}, &out, &errb); code != 0 || strings.TrimSpace(out.String()) != version.Version {
		t.Fatalf("code=%d out=%q", code, out.String())
	}
}

func TestRunKnownCommandsNotImplemented(t *testing.T) {
	t.Parallel()
	for _, c := range wantCommands() {
		t.Run(c, func(t *testing.T) {
			t.Parallel()
			var out, errb bytes.Buffer
			if code := run([]string{c}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "not implemented") {
				t.Fatalf("code=%d err=%q", code, errb.String())
			}
		})
	}
}

func TestCoreLibraryEmbedded(t *testing.T) {
	t.Parallel()
	files := []string{
		"library.yaml",
		"personas/base.yaml", "personas/lead.yaml", "personas/reviewer.yaml",
		"teams/default.yaml",
		"fragments/base.md", "fragments/lead.md", "fragments/reviewer.md",
	}
	for _, p := range files {
		t.Run(p, func(t *testing.T) {
			t.Parallel()
			_, err := fs.Stat(corelib.FS, p)
			if err != nil {
				t.Error(err)
			}
		})
	}
}
