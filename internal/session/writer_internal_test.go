// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package session

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
)

// TestWriteFailures checks that a task file template that cannot be written and
// a session folder that cannot be renamed are errors that name the file or the
// session.
func TestWriteFailures(t *testing.T) {
	t.Parallel()

	t.Run("template", func(t *testing.T) {
		t.Parallel()

		tmp := filepath.Join(t.TempDir(), "tmp")

		err := os.WriteFile(tmp, nil, filePerm)
		if err != nil {
			t.Fatal(err)
		}

		w := &writer{tmp: tmp, templates: []resolve.TaskTemplate{{Name: "log", Path: "task-templates/log.md"}}}

		entries, err := w.taskTemplates("local")
		if err == nil || !strings.Contains(err.Error(), "machines/local/task-templates/log.md") || entries != nil {
			t.Errorf("entries = %v, err = %v; want the write error of log.md", entries, err)
		}
	})

	t.Run("rename", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()

		err := rename(filepath.Join(dir, "none"), filepath.Join(dir, "final"), "s1")
		if err == nil || !strings.HasPrefix(err.Error(), "session s1: ") {
			t.Errorf("err = %v, want the rename error of session s1", err)
		}

		// Another build made the folder after the check of the ID.
		final := filepath.Join(dir, "taken")
		err = errors.Join(os.MkdirAll(filepath.Join(final, "x"), 0o750), os.Mkdir(filepath.Join(dir, "tmp"), 0o750))
		if err != nil {
			t.Fatal(err)
		}
		err = rename(filepath.Join(dir, "tmp"), final, "s1")
		ee, ok := errors.AsType[*ExistsError](err)
		if !ok || ee.Dir != final {
			t.Errorf("err = %v, want an *ExistsError with the folder %s", err, final)
		}
	})
}
