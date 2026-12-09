// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package herdr_test

import (
	"encoding/json"
	"errors"
	"os/exec"
	"reflect"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/herdr"
	"github.com/graphyard/agent-team/internal/resolve"
)

const (
	devName    = "dev"
	devDir     = "/w/dev"
	keyWait    = "wait_timeout"
	keyShell   = "shell"
	keyRestore = "restore_screen"
	keyBogus   = "bogus"
	yes        = "yes"
	keyHerdr   = "herdr"
	keyReady   = "ready"
	keySubmit  = "submit"
	keyStop    = "stop"
	keyGap     = "paste_gap_ms"
	keyLabels  = "labels"
	keyOutlive = "outlive_parent"
	keyNotify  = "notify"
	keyKeep    = "keep"
	keyTimeout = "timeout"
	minName    = "min"
	calmName   = "calm"
	flagName   = "--name"
	flagCwd    = "--cwd"
	flagLabel  = "--label"
	teamLabel  = "team=t"
)

func member(persona map[string]any) *resolve.Member {
	return &resolve.Member{Name: devName, PersonaRef: "core:dev", Workdir: devDir, Persona: persona}
}

func TestConfigTOML(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   map[string]any
		want string
	}{
		{"nil", nil, ""},
		{
			"sorted",
			map[string]any{keyWait: 600, keyShell: []any{"/bin/bash"}},
			"shell = [\"/bin/bash\"]\nwait_timeout = 600\n",
		},
		{
			"float integer",
			map[string]any{"draft_wait": 2.0, keyRestore: true},
			"draft_wait = 2\nrestore_screen = true\n",
		},
		{
			"string slice",
			map[string]any{keyShell: []string{"/bin/sh", "-l"}},
			"shell = [\"/bin/sh\", \"-l\"]\n",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := herdr.ConfigTOML(tc.in)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestConfigTOMLBadValues(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   map[string]any
		key  string
	}{
		{"unknown key", map[string]any{keyBogus: 1}, keyBogus},
		{"shell string", map[string]any{keyShell: "/bin/sh"}, keyShell},
		{"shell item", map[string]any{keyShell: []any{1}}, keyShell},
		{"fractional", map[string]any{keyWait: 1.5}, keyWait},
		{"negative", map[string]any{"notes_quiet": -1}, "notes_quiet"},
		{"bool as string", map[string]any{keyRestore: yes}, keyRestore},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := herdr.ConfigTOML(tc.in)
			var ve *herdr.ValueError
			if !errors.As(err, &ve) || !errors.Is(err, herdr.ErrBadValue) {
				t.Fatalf("err = %v, want *ValueError", err)
			}
			if ve.Key != tc.key || ve.Member != "" || !strings.Contains(err.Error(), tc.key) {
				t.Errorf("err = %v, key %q", err, ve.Key)
			}
		})
	}
}

func TestTemplate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		persona map[string]any
		want    string
	}{
		{
			"ready only",
			map[string]any{keyHerdr: map[string]any{keyReady: "status"}},
			"---\ndescription: agent-team t member dev (core:dev)\ncommand: '/s/launch'\nready: status\n---\n",
		},
		{
			"all",
			map[string]any{keyHerdr: map[string]any{
				keyReady: "quiet", keySubmit: "enter", keyStop: "ctrl-c", keyGap: 150.0,
			}},
			"---\ndescription: agent-team t member dev (core:dev)\ncommand: '/s/launch'\n" +
				"ready: quiet\nsubmit: enter\nstop: ctrl-c\npaste_gap_ms: 150\n---\n",
		},
		{
			"no herdr",
			map[string]any{},
			"---\ndescription: agent-team t member dev (core:dev)\ncommand: '/s/launch'\n---\n",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := herdr.Template("t", member(tc.persona), "/s/launch")
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestTemplateQuotesPath(t *testing.T) {
	t.Parallel()
	got, err := herdr.Template("t", member(nil), "/a b/it's/launch")
	if err != nil {
		t.Fatal(err)
	}
	if want := `command: '/a b/it'\''s/launch'` + "\n"; !strings.Contains(string(got), want) {
		t.Errorf("got %q, want it to contain %q", got, want)
	}
}

func TestBadPersonaValues(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		h    map[string]any
		key  string
	}{
		{"ready int", map[string]any{keyReady: 1}, keyReady},
		{"ready newline", map[string]any{keyReady: "a\nb"}, keyReady},
		{"submit bool", map[string]any{keySubmit: true}, keySubmit},
		{"stop list", map[string]any{keyStop: []any{}}, keyStop},
		{"gap string", map[string]any{keyGap: "5"}, keyGap},
		{"gap negative", map[string]any{keyGap: -5}, keyGap},
		{"labels list", map[string]any{keyLabels: []any{"a"}}, keyLabels},
		{"label value int", map[string]any{keyLabels: map[string]any{"a": 1}}, keyLabels},
		{"outlive string", map[string]any{keyOutlive: yes}, keyOutlive},
		{"notify string", map[string]any{keyNotify: "no"}, keyNotify},
		{"keep string", map[string]any{keyKeep: yes}, keyKeep},
		{"timeout float", map[string]any{keyTimeout: 1.5}, keyTimeout},
		{"unknown", map[string]any{keyBogus: 1}, keyBogus},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := member(map[string]any{keyHerdr: tc.h})
			check := func(err error) {
				t.Helper()
				var ve *herdr.ValueError
				if !errors.As(err, &ve) || !errors.Is(err, herdr.ErrBadValue) {
					t.Fatalf("err = %v, want *ValueError", err)
				}
				if ve.Member != devName || ve.Key != "herdr."+tc.key {
					t.Errorf("err = %v", err)
				}
			}
			_, err := herdr.Template("t", m, "/l")
			check(err)
			_, err = herdr.Members(&resolve.Team{Name: "t", Members: []*resolve.Member{m}})
			check(err)
		})
	}
}

func TestMembersArgs(t *testing.T) {
	t.Parallel()
	team := &resolve.Team{Name: "t", Members: []*resolve.Member{
		member(map[string]any{keyHerdr: map[string]any{
			keyLabels:  map[string]any{"zeta": "1", "alpha": "a b"},
			keyOutlive: true,
			keyNotify:  false,
			keyKeep:    true,
			keyTimeout: 90.0,
		}}),
		{Name: minName, Workdir: "/w/min"},
		member(map[string]any{keyHerdr: map[string]any{keyNotify: true, keyOutlive: false, keyKeep: false}}),
	}}
	team.Members[2].Name = calmName
	got, err := herdr.Members(team)
	if err != nil {
		t.Fatal(err)
	}
	want := []herdr.RunSpec{
		{Name: devName, Args: []string{
			flagName, devName, flagCwd, devDir, flagLabel, teamLabel, flagLabel, "role=dev",
			flagLabel, "alpha=a b", flagLabel, "zeta=1",
			"--outlive-parent", "--no-notify", "--keep", "--timeout", "90", devName,
		}},
		{Name: minName, Args: []string{
			flagName, minName, flagCwd, "/w/min", flagLabel, teamLabel, flagLabel, "role=min", minName,
		}},
		{Name: calmName, Args: []string{
			flagName, calmName, flagCwd, devDir, flagLabel, teamLabel, flagLabel, "role=calm", calmName,
		}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v\nwant %#v", got, want)
	}
}

func TestMembersJSON(t *testing.T) {
	t.Parallel()
	team := &resolve.Team{Name: "t", Members: []*resolve.Member{{Name: "a", Workdir: "/w"}}}
	got, err := herdr.MembersJSON(team)
	if err != nil {
		t.Fatal(err)
	}
	want := `{
  "members": [
    {
      "name": "a",
      "args": [
        "--name",
        "a",
        "--cwd",
        "/w",
        "--label",
        "team=t",
        "--label",
        "role=a",
        "a"
      ]
    }
  ]
}
`
	if string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
	var back struct {
		Members []herdr.RunSpec `json:"members"`
	}
	err = json.Unmarshal(got, &back)
	if err != nil || len(back.Members) != 1 {
		t.Errorf("round trip: %v %v", back, err)
	}

	empty, err := herdr.MembersJSON(&resolve.Team{})
	if err != nil || string(empty) != "{\n  \"members\": []\n}\n" {
		t.Errorf("empty = %q, %v", empty, err)
	}
	_, err = herdr.MembersJSON(nil)
	if err != nil {
		t.Errorf("nil team: %v", err)
	}
}

func TestNilInputs(t *testing.T) {
	t.Parallel()
	_, err := herdr.Template("t", nil, "/l")
	if err != nil {
		t.Errorf("nil member: %v", err)
	}
	got, err := herdr.Members(nil)
	if err != nil || len(got) != 0 {
		t.Errorf("nil team: %v %v", got, err)
	}
	got, err = herdr.Members(&resolve.Team{Members: []*resolve.Member{nil}})
	if err != nil || len(got) != 0 {
		t.Errorf("nil entry: %v %v", got, err)
	}
}

func TestShellQuoteRoundTrip(t *testing.T) {
	t.Parallel()
	inputs := []string{"", "plain", "a b", "it's", "'", "''", `a"b$c\d`, "x\ny", "$(id)", "`id`", "*?[a]", "é ü"}
	for _, s := range inputs {
		t.Run(s, func(t *testing.T) {
			t.Parallel()
			script := "printf %s " + herdr.ShellQuote(s)
			out, err := exec.CommandContext(t.Context(), "sh", "-c", script).Output() //nolint:gosec // test input
			if err != nil {
				t.Fatal(err)
			}
			if string(out) != s {
				t.Errorf("got %q, want %q", out, s)
			}
		})
	}
}
