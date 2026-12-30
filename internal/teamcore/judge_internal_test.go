// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/session"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	aPause   = `{"at": 1766620910.5, "reason": "Not logged in"}`
	saysLift = "lifted the pause of the judge\n"
	saysStay = "the pause of the judge stays"
)

// withJudge gives the members names of the team a judge, and all members one state
// folder of TokenEconomizer, as in a session of an older build. It returns the path
// of the pause file.
func (tm *team) withJudge(names ...string) string {
	tm.t.Helper()
	home := filepath.Join(tm.root, "te")
	all := map[string]any{}
	for _, name := range []string{dev, lead} {
		member := map[string]any{
			"persona": map[string]any{"permission_mode": auto}, "hc_session": private(name),
			"effective": map[string]any{"env": map[string]string{"TOKENECONOMIZER_HOME": home}},
		}
		output := "launch"
		if slices.Contains(names, name) {
			output = "judge/bin/claude"
		}
		member["outputs"] = map[string]string{"machines/local/" + name + "/" + output: "sha256:x"}
		all[name] = member
	}
	tm.manifest(members, all)
	return filepath.Join(home, "hosts", "claude", "sidecall.json")
}

// TestStartLiftsPause checks what start does with the pause file of the plugin. It
// goes by the form of the file and not by its reason, says what it did, and
// starts the team in each case.
func TestStartLiftsPause(t *testing.T) {
	t.Parallel()
	text := func(text string) func(*team, string) {
		return func(tm *team, file string) { tm.write(file, text) }
	}
	const noPause = `is no pause of the plugin: it has no JSON object with a number in "at"`
	compared := testutil.CountCases(t, 10)
	for name, c := range map[string]struct {
		put  func(tm *team, file string)
		says string // says is the reason why the file stays; "" is a file that goes.
	}{
		"a pause":      {text(aPause), ""},
		"a cut reason": {text(`{"at": 1, "reason": "exit 1"}`), ""},
		"nothing":      {func(*team, string) {}, ""},
		"a link": {func(tm *team, file string) {
			tm.write(file+".target", aPause)
			tm.check(os.Symlink(file+".target", file))
		}, "is no regular file"},
		"a linked folder": {func(tm *team, file string) {
			other := tm.t.TempDir()
			tm.write(filepath.Join(other, filepath.Base(file)), aPause)
			tm.check(os.MkdirAll(filepath.Dir(filepath.Dir(file)), 0o750))
			tm.check(os.Symlink(other, filepath.Dir(file)))
		}, "path escapes from parent"},
		"a folder":     {func(tm *team, file string) { tm.check(os.MkdirAll(file, 0o750)) }, "is no regular file"},
		"a large file": {text(`{"at": 1, "x": "` + strings.Repeat("x", 64<<10) + `"}`), "is larger than 64 KiB"},
		"a text":       {text("at 1"), noPause},
		"a list":       {text(`[{"at": 1}]`), noPause},
		"no number":    {text(`{"at": "1"}`), noPause},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			tm := twoMembers(t)
			file := tm.withJudge(dev, lead)
			c.put(tm, file)
			had := tm.exists(file)
			tm.check(tm.start(StartOptions{}))
			// Both members have the same state, so start speaks one time.
			lifted := strings.Count(tm.out.String(), saysLift)
			if goes := had && c.says == ""; (lifted == 1) != goes || lifted > 1 || tm.exists(file) != (had && !goes) {
				t.Errorf("lifted %d times, the file is there: %v; want it to go: %v", lifted, tm.exists(file), goes)
			}
			line := ""
			if c.says != "" {
				line = saysStay + ": " + file
			}
			got := tm.err.String()
			if strings.Count(got, saysStay) != strings.Count(line, saysStay) ||
				!strings.Contains(got, line) || !strings.Contains(got, c.says) {
				t.Errorf("stderr %q, want one line with %q and %q", got, line, c.says)
			}
		})
	}
}

// TestStartLiftsInItsPlace checks when start lifts the pause: after the check of the
// login and before the core, and only for a member with a judge.
func TestStartLiftsInItsPlace(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 3)
	for name, c := range map[string]struct {
		judges []string
		fails  string // fails is the call that fails.
		stays  bool
	}{
		"no login": {[]string{dev, lead}, callAuth, true},
		"core off": {[]string{dev}, callStart, false},
		"no judge": {nil, callStart, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			tm := twoMembers(t)
			file := tm.withJudge(c.judges...)
			tm.write(file, aPause)
			tm.fake.answer = answers(c.fails, "", "fails\n", 1)
			if err := tm.start(StartOptions{}); err == nil { //nolint:noinlineerr // The error is the wanted end.
				t.Fatal("the start passes")
			}
			if tm.exists(file) != c.stays {
				t.Errorf("the pause is there: %v, want %v", tm.exists(file), c.stays)
			}
		})
	}
}

// TestStartGivesItsProgram checks that the members get the path of this program, also
// when the caller has another value.
func TestStartGivesItsProgram(t *testing.T) {
	t.Parallel()
	tm := twoMembers(t)
	tm.set(session.ProgramVar + "=/of/the/caller")
	tm.check(tm.start(StartOptions{}))
	want, err := os.Executable()
	tm.check(err)
	env := tm.core().Env
	if got := value(env, session.ProgramVar); got != want {
		t.Errorf("%s=%q, want %q", session.ProgramVar, got, want)
	}
	handed := value(env, session.MemberEnvVar)
	if !strings.Contains(handed, "export "+session.ProgramVar+"='"+want+"'\n") {
		t.Errorf("the launch scripts get\n%s\nwant %s", handed, want)
	}
}
