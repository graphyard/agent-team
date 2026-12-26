// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package session_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/graphyard/agent-team/internal/session"
	"github.com/graphyard/agent-team/internal/testutil"
)

// TestList checks the order of the sessions of a folder: by the build time, then
// by the ID, with a time that is missing or not valid first. The refused folders
// have the order of their names. The command agent-team start has the tests of each
// kind of entry.
func TestList(t *testing.T) {
	t.Parallel()
	p := newProject(t, t.TempDir(), nil, nil)
	built := build(t, open(t, p, t.TempDir()), session.Options{ID: "first", Now: fixedNow})
	data, err := os.ReadFile(filepath.Join(built, "manifest.json")) //nolint:gosec // built is a test folder.
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	utc := func(day, hour int) time.Time { return time.Date(2026, 1, day, hour, 0, 0, 0, time.UTC) }
	// The name is no hint to the time.
	want := []struct {
		id    string
		value any // value is build_time; nil takes it out.
		built time.Time
	}{
		{"x-strange", "yesterday", time.Time{}},
		{"y-missing", nil, time.Time{}},
		{"d", "2026-01-01T10:00:00Z", utc(1, 10)},
		{"a", "2026-01-03T01:00:00Z", utc(3, 1)},
		{"b", "2026-01-03T01:00:00Z", utc(3, 1)},
		{"c", "2026-01-02T23:00:00-05:00", utc(3, 4)}, // It is later than b in UTC.
	}
	for _, w := range want {
		o := &opened{dir: filepath.Join(dir, w.id)}
		testutil.CopyTree(t, built, o.dir)
		err = json.Unmarshal(data, &o.manifest)
		if err != nil {
			t.Fatal(err)
		}
		o.manifest["session_id"], o.manifest["session_dir"], o.manifest["build_time"] = w.id, o.dir, w.value
		if w.value == nil {
			delete(o.manifest, "build_time")
		}
		o.save(t)
	}
	writeFile(t, filepath.Join(dir, "z", "x"), "")
	writeFile(t, filepath.Join(dir, "e", "x"), "")
	all, refused, err := session.List(dir)
	if err != nil || len(all) != len(want) || len(refused) != 2 {
		t.Fatalf("List = %d sessions, %v, %v; want %d and 2 refused folders", len(all), refused, err, len(want))
	}
	for i, w := range want {
		if s := all[i]; s.ID != w.id || !s.Built.Equal(w.built) || s.Built.Location() != time.UTC {
			t.Errorf("session %d: %s, built %v; want %s, built %v", i, s.ID, s.Built, w.id, w.built)
		}
	}
	for i, name := range []string{"e", "z"} {
		file := filepath.Join(dir, name, "manifest.json")
		if !errors.Is(refused[i], session.ErrFolder) || !strings.Contains(refused[i].Error(), file) {
			t.Errorf("refused %d: %v, want ErrFolder with %s", i, refused[i], file)
		}
	}
}

// TestListNoFolder checks a folder that is not there: it holds no session. An
// empty name is the working folder, which has folders that are no session.
func TestListNoFolder(t *testing.T) {
	t.Parallel()
	all, refused, err := session.List(filepath.Join(t.TempDir(), "none"))
	if len(all) != 0 || len(refused) != 0 || err != nil {
		t.Errorf("List = %v, %v, %v; want nothing", all, refused, err)
	}
	_, here, err := session.List(".")
	if len(here) == 0 || err != nil {
		t.Fatalf("control: List(.) refused %v, %v; want the folder testdata", here, err)
	}
	_, refused, err = session.List("")
	same := slices.EqualFunc(refused, here, func(a, b error) bool { return a.Error() == b.Error() })
	if !same || err != nil {
		t.Errorf("List of an empty name refused %v, %v; want %v", refused, err, here)
	}
}
