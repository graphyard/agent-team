// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package judge_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/judge"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	pauseFile = "sidecall.json"
	pause     = `{"at": 1798174910.5, "reason": "Not logged in · Please run /login"}`
	lifted    = "lifted"
)

// file returns a function that writes content into a file.
func file(content string) func(*testing.T, string) error {
	return func(_ *testing.T, path string) error { return os.WriteFile(path, []byte(content), 0o600) }
}

// elsewhere returns a new folder that has a pause.
func elsewhere(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	err := file(pause)(t, filepath.Join(dir, pauseFile))
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestLift gives Lift a pause and each other thing that can stand in its place. It
// removes a pause by its form, whatever the reason says, and keeps the rest.
func TestLift(t *testing.T) {
	t.Parallel()
	const noPause = " is no pause of the plugin: it has no JSON object with a number in \"at\""
	compared := testutil.CountCases(t, 14)
	for name, c := range map[string]struct {
		put  func(t *testing.T, path string) error
		want string // lifted, "" for no file, or the end of the error behind the path.
	}{
		"a pause": {file(pause), lifted},
		// The plugin keeps the last 200 characters of the output of the call.
		"a cut reason": {file(`{"at": 1.0, "reason": "` + strings.Repeat("x", 200) + `"}`), lifted},
		"no reason":    {file(`{"at": 1}`), lifted},
		"no time":      {file(`{"reason": "Not logged in"}`), noPause},
		"another time": {file(`{"at": "now"}`), noPause},
		"no JSON":      {file("Not logged in"), noPause},
		"a list":       {file("[" + pause + "]"), noPause},
		"empty":        {file(""), noPause},
		"large":        {file(pause + strings.Repeat(" ", 64<<10)), " is larger than 64 KiB"},
		"unreadable": {func(_ *testing.T, path string) error {
			return os.WriteFile(path, []byte(pause), 0)
		}, ": permission denied"},
		"a folder": {func(_ *testing.T, path string) error {
			return os.Mkdir(path, 0o700)
		}, " is no regular file"},
		"a link": {func(t *testing.T, path string) error {
			t.Helper()
			return os.Symlink(filepath.Join(elsewhere(t), pauseFile), path)
		}, " is no regular file"},
		"a linked folder": {func(t *testing.T, path string) error {
			t.Helper()
			return errors.Join(os.Remove(filepath.Dir(path)), os.Symlink(elsewhere(t), filepath.Dir(path)))
		}, ": path escapes from parent"},
		"none": {func(*testing.T, string) error { return nil }, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			checkLift(t, c.put, c.want)
		})
	}
}

// checkLift calls Lift on a state folder in which put made the pause file.
func checkLift(t *testing.T, put func(*testing.T, string) error, want string) {
	t.Helper()
	home := t.TempDir()
	path := filepath.Join(home, "hosts", "claude", pauseFile)
	err := os.MkdirAll(filepath.Dir(path), 0o700)
	if err == nil {
		err = put(t, path)
	}
	if err != nil {
		t.Fatal(err)
	}
	_, before := os.Stat(path)
	done, err := judge.Lift(home)
	got := map[bool]string{true: lifted}[done]
	if err != nil {
		got = strings.TrimPrefix(err.Error(), path)
	}
	if got != want {
		t.Errorf("Lift = %t, %v; want %q", done, err, want)
	}
	_, after := os.Stat(path)
	if removed := before == nil && after != nil; removed != (want == lifted) {
		t.Errorf("the file was removed: %t", removed)
	}
}

// TestLiftWithNoState checks a team that has no state folder.
func TestLiftWithNoState(t *testing.T) {
	t.Parallel()
	for _, home := range []string{"", filepath.Join(t.TempDir(), "none"), t.TempDir()} {
		lifted, err := judge.Lift(home)
		if lifted || err != nil {
			t.Errorf("Lift(%q) = %t, %v; want nothing", home, lifted, err)
		}
	}
}
