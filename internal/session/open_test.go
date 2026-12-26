// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package session_test

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/session"
	"github.com/graphyard/agent-team/internal/testutil"
)

// TestOpen opens the session folder of a build: the members have the order,
// the arguments and the permission mode of the build.
func TestOpen(t *testing.T) {
	t.Parallel()
	p := newProject(t, t.TempDir(), nil, nil)
	dir := build(t, open(t, p, t.TempDir()), session.Options{ID: "opened", Now: fixedNow})
	s, err := session.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.ID != "opened" || s.Dir != dir || s.Hub != lead ||
		!slices.Equal(s.TrustPaths, []string{p.Root}) {
		t.Errorf("Open = %+v", s)
	}
	names := make([]string, 0, len(s.Members))
	for _, m := range s.Members {
		names = append(names, m.Name)
		if m.Mode != "auto" || len(m.Args) == 0 || m.Args[len(m.Args)-1] != m.Name {
			t.Errorf("member %+v, want the mode auto and the name of the template at the end", m)
		}
	}
	if want := []string{"adversarial-reviewer", "developer", lead, "reviewer"}; !slices.Equal(names, want) {
		t.Errorf("members %v, want %v", names, want)
	}
	for _, c := range []struct{ name, got, want string }{
		{"StateDir", s.StateDir, filepath.Join(p.Dir, "state", "default")},
		{"ConfigHome", s.ConfigHome, filepath.Join(dir, "herdr", "config")},
		{"StateHome", s.StateHome, filepath.Join(dir, "herdr", "state")},
	} {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q", c.name, c.got, c.want)
		}
	}
}

// TestDirOf checks the session folder of a config folder of herdr.
func TestDirOf(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 5)
	for config, want := range map[string]string{
		"/p/s/herdr/config":       "/p/s",
		"/p/s/x/../herdr/config/": "/p/s",
		"p/s/herdr/config":        "",
		"/p/s/herdr/state":        "",
		"":                        "",
	} {
		if got := session.DirOf(config); got != want {
			t.Errorf("DirOf(%q) = %q, want %q", config, got, want)
		}
		compared()
	}
}

// opened is a session folder that a case of TestOpenRefuses changes.
type opened struct {
	dir      string
	manifest map[string]any
}

// save writes the manifest of o back.
func (o *opened) save(t *testing.T) {
	t.Helper()
	data, err := json.Marshal(o.manifest)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(o.dir, "manifest.json"), string(data))
}

// openRefusal is a change of a session folder that Open must refuse.
type openRefusal struct {
	change func(*testing.T, *opened) string // change returns the folder to open.
	want   string
}

// noPrivateName takes the private name of one member out of the manifest.
func noPrivateName(t *testing.T, o *opened) string {
	t.Helper()
	all, _ := o.manifest["members"].(map[string]any) //nolint:errcheck,revive // nil fails below.
	member, ok := all["reviewer"].(map[string]any)
	if !ok {
		t.Fatal("the manifest has no reviewer")
	}
	delete(member, "hc_session")
	o.save(t)
	return o.dir
}

// older is the end of the reason for a session of an older agent-team.
const older = "/refused: built by an older agent-team: build again"

// openRefusals returns the cases of TestOpenRefuses by their names.
func openRefusals() map[string]openRefusal {
	move := func(t *testing.T, o *opened) string {
		t.Helper()
		to := filepath.Join(filepath.Dir(o.dir), "moved")
		err := os.Rename(o.dir, to)
		if err != nil {
			t.Fatal(err)
		}
		return to
	}
	set := func(key string, value any) func(*testing.T, *opened) string {
		return func(t *testing.T, o *opened) string {
			t.Helper()
			o.manifest[key] = value
			o.save(t)
			return o.dir
		}
	}
	file := func(name, content string) func(*testing.T, *opened) string {
		return func(t *testing.T, o *opened) string {
			t.Helper()
			writeFile(t, filepath.Join(o.dir, filepath.FromSlash(name)), content)
			return o.dir
		}
	}
	return map[string]openRefusal{
		"missing": {
			func(_ *testing.T, o *opened) string { return o.dir + "-none" }, "-none is not a session folder",
		},
		"file": {
			func(_ *testing.T, o *opened) string { return filepath.Join(o.dir, "manifest.json") },
			"manifest.json is not a session folder",
		},
		"link": {
			func(t *testing.T, o *opened) string {
				t.Helper()
				link := filepath.Join(t.TempDir(), "link")
				err := os.Symlink(o.dir, link)
				if err != nil {
					t.Fatal(err)
				}
				return link
			}, "link is not a session folder",
		},
		"no manifest": {
			func(t *testing.T, _ *opened) string { t.Helper(); return t.TempDir() }, "manifest.json: no such file",
		},
		"no JSON":        {file("manifest.json", "x"), "manifest.json: invalid character"},
		"another schema": {set("schema", 2), "manifest.json: schema 2, want 1"},
		"no session_dir": {set("session_dir", ""), older},
		"no hc_session":  {noPrivateName, older},
		"no pass_env":    {set("pass_env", nil), older},
		"moved":          {move, "the folder was moved or copied from "},
		"another ID":     {set("session_id", "other"), `session_id "other" is not the name of the folder, "refused"`},
		"invalid ID": {
			func(t *testing.T, o *opened) string {
				t.Helper()
				to := filepath.Join(filepath.Dir(o.dir), "Not_Valid")
				o.manifest["session_id"], o.manifest["session_dir"] = "Not_Valid", to
				o.save(t)
				err := os.Rename(o.dir, to)
				if err != nil {
					t.Fatal(err)
				}
				return to
			}, `session_id "Not_Valid" is not the name of the folder, "Not_Valid", or is not valid`,
		},
		"no members.json": {file("herdr/members.json", "x"), "members.json: invalid character"},
		"no members":      {file("herdr/members.json", "{}"), "members.json has no member"},
	}
}

// TestOpenRefuses checks that Open refuses each folder that is not a session as
// the build wrote it, in its place, with the reason.
func TestOpenRefuses(t *testing.T) {
	t.Parallel()
	cases := openRefusals()
	p := newProject(t, t.TempDir(), nil, nil)
	built := build(t, open(t, p, t.TempDir()), session.Options{ID: "refused", Now: fixedNow})
	data, err := os.ReadFile(filepath.Join(built, "manifest.json")) //nolint:gosec // built is a test folder.
	if err != nil {
		t.Fatal(err)
	}
	compared := testutil.CountCases(t, 14)
	for _, name := range slices.Sorted(maps.Keys(cases)) {
		c := cases[name]
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			o := &opened{dir: filepath.Join(t.TempDir(), "refused")}
			testutil.CopyTree(t, built, o.dir)
			err := json.Unmarshal(data, &o.manifest)
			if err != nil {
				t.Fatal(err)
			}
			o.manifest["session_dir"] = o.dir
			o.save(t)
			_, err = session.Open(o.dir)
			if err != nil {
				t.Fatalf("control: %v", err)
			}
			_, err = session.Open(c.change(t, o))
			if !errors.Is(err, session.ErrFolder) || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Open = %v, want ErrFolder with %q", err, c.want)
			}
			if old := c.want == older; errors.Is(err, session.ErrOlder) != old {
				t.Errorf("Open = %v matches ErrOlder: %v, want %v", err, !old, old)
			}
		})
	}
}
