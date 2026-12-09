// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package herdr writes the herdr v2 outputs of a team: the core config.toml,
// one hc template per member, and the hc run arguments of each member.
package herdr

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/graphyard/agent-team/internal/resolve"
)

// ErrBadValue matches the [*ValueError] that this package returns.
var ErrBadValue = errors.New("bad herdr value")

// ValueError reports a herdr value that has the wrong type, is out of range,
// or has an unknown key. It matches [ErrBadValue]. A *ValueError is safe for
// concurrent reads.
type ValueError struct {
	Member string // Member is the member name; empty for a team herdr key.
	Key    string // Key is the dotted key, such as "herdr.timeout" or "shell".
	Want   string // Want describes the expected value.
}

// Error returns "member <member>: persona <key> must be <want>", or
// "team herdr <key> must be <want>" when Member is empty.
func (e *ValueError) Error() string {
	if e.Member == "" {
		return fmt.Sprintf("team herdr %s must be %s", e.Key, e.Want)
	}
	return fmt.Sprintf("member %s: persona %s must be %s", e.Member, e.Key, e.Want)
}

// Unwrap returns [ErrBadValue].
func (*ValueError) Unwrap() error { return ErrBadValue }

const (
	wantString  = "a string without a line break"
	wantNonNeg  = "a whole number of at least 0"
	wantBool    = "true or false"
	wantLabels  = "a map of strings"
	wantStrings = "a list of strings"
	wantKnown   = "a known herdr key"
)

// asInt returns v as a non-negative whole number. YAML decoding gives int,
// and JSON decoding gives float64.
func asInt(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, n >= 0
	case int64:
		return int(n), n >= 0 && n <= math.MaxInt32
	case float64:
		return int(n), n >= 0 && n == math.Trunc(n) && n <= math.MaxInt32
	}
	return 0, false
}

// asLine returns v as a string that fits in one front matter line.
func asLine(v any) (string, bool) {
	s, ok := v.(string)
	return s, ok && !strings.ContainsAny(s, "\r\n")
}

// ConfigTOML returns the config.toml of the team core. It holds only the keys
// of h, sorted, and checks each value against the team schema. A nil or empty
// h gives empty output. It returns a [*ValueError] that matches
// [ErrBadValue] for an unknown key or a value of the wrong type.
func ConfigTOML(h map[string]any) ([]byte, error) {
	out := make(map[string]any, len(h))
	for k, v := range h {
		switch k {
		case "shell":
			list, ok := stringList(v)
			if !ok {
				return nil, &ValueError{Key: k, Want: wantStrings}
			}
			out[k] = list
		case "draft_wait", "wait_timeout", "notes_quiet":
			n, ok := asInt(v)
			if !ok {
				return nil, &ValueError{Key: k, Want: wantNonNeg}
			}
			out[k] = n
		case "restore_screen":
			b, ok := v.(bool)
			if !ok {
				return nil, &ValueError{Key: k, Want: wantBool}
			}
			out[k] = b
		default:
			return nil, &ValueError{Key: k, Want: wantKnown}
		}
	}
	var buf bytes.Buffer
	err := toml.NewEncoder(&buf).Encode(out)
	if err != nil {
		return nil, fmt.Errorf("encode config.toml: %w", err)
	}
	return buf.Bytes(), nil
}

func stringList(v any) ([]string, bool) {
	switch l := v.(type) {
	case []string:
		return slices.Clone(l), true
	case []any:
		out := make([]string, 0, len(l))
		for _, e := range l {
			s, ok := e.(string)
			if !ok {
				return nil, false
			}
			out = append(out, s)
		}
		return out, true
	}
	return nil, false
}

// settings is the checked herdr section of one persona.
type settings struct {
	ready, submit, stop           string
	pasteGap, timeout             int
	hasGap, hasTimeout            bool
	labels                        map[string]string
	outliveParent, noNotify, keep bool
}

// parse checks the herdr section of m's persona. A nil value counts as unset.
func parse(m *resolve.Member) (settings, error) {
	var s settings
	raw, present := m.Persona["herdr"]
	if !present || raw == nil {
		return s, nil
	}
	h, ok := raw.(map[string]any)
	if !ok {
		return s, &ValueError{Member: m.Name, Key: "herdr", Want: "a map"}
	}
	for _, k := range slices.Sorted(maps.Keys(h)) {
		v := h[k]
		if v == nil {
			continue
		}
		if want := s.set(k, v); want != "" {
			return s, &ValueError{Member: m.Name, Key: "herdr." + k, Want: want}
		}
	}
	return s, nil
}

// set stores one herdr key. It returns "" on success, or the Want text of
// the [ValueError] for the key.
func (s *settings) set(k string, v any) string {
	var ok bool
	want := wantString
	switch k {
	case "ready":
		s.ready, ok = asLine(v)
	case "submit":
		s.submit, ok = asLine(v)
	case "stop":
		s.stop, ok = asLine(v)
	case "paste_gap_ms":
		want = wantNonNeg
		s.pasteGap, ok = asInt(v)
		s.hasGap = ok
	case "timeout":
		want = wantNonNeg
		s.timeout, ok = asInt(v)
		s.hasTimeout = ok
	case "labels":
		want = wantLabels
		s.labels, ok = stringMap(v)
	case "outlive_parent":
		want = wantBool
		s.outliveParent, ok = v.(bool)
	case "notify":
		want = wantBool
		var notify bool
		notify, ok = v.(bool)
		s.noNotify = ok && !notify
	case "keep":
		want = wantBool
		s.keep, ok = v.(bool)
	default:
		want = wantKnown
	}
	if !ok {
		return want
	}
	return ""
}

func stringMap(v any) (map[string]string, bool) {
	switch m := v.(type) {
	case map[string]string:
		return m, true
	case map[string]any:
		out := make(map[string]string, len(m))
		for k, e := range m {
			s, ok := e.(string)
			if !ok {
				return nil, false
			}
			out[k] = s
		}
		return out, true
	}
	return nil, false
}

// Template returns the hc template of member m of team teamName: front matter
// with description, command (launchPath, shell-quoted), and the ready,
// submit, stop and paste_gap_ms values that the persona sets, then an empty
// body. A nil m is treated as an empty member. It returns a [*ValueError]
// that matches [ErrBadValue] when a herdr value of the persona has the wrong
// type.
func Template(teamName string, m *resolve.Member, launchPath string) ([]byte, error) {
	if m == nil {
		m = &resolve.Member{}
	}
	s, err := parse(m)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	fmt.Fprint(&b, "---\n")
	fmt.Fprintf(&b, "description: agent-team %s member %s (%s)\n", teamName, m.Name, m.PersonaRef)
	fmt.Fprintf(&b, "command: %s\n", ShellQuote(launchPath))
	for _, kv := range []struct{ key, val string }{{"ready", s.ready}, {"submit", s.submit}, {"stop", s.stop}} {
		if kv.val != "" {
			fmt.Fprintf(&b, "%s: %s\n", kv.key, kv.val)
		}
	}
	if s.hasGap {
		fmt.Fprintf(&b, "paste_gap_ms: %d\n", s.pasteGap)
	}
	fmt.Fprint(&b, "---\n")
	return []byte(b.String()), nil
}

// RunSpec holds the hc run arguments of one member. Args excludes the
// leading "hc run" and ends with the template name. A RunSpec is safe for
// concurrent reads.
type RunSpec struct {
	Name string   `json:"name"`
	Args []string `json:"args"`
}

// Members returns the [RunSpec] of each member of t, in member order. A nil t
// or a nil member entry gives no spec. It returns a [*ValueError] that
// matches [ErrBadValue] when a herdr value of a persona has the wrong type.
func Members(t *resolve.Team) ([]RunSpec, error) {
	if t == nil {
		return nil, nil
	}
	specs := make([]RunSpec, 0, len(t.Members))
	for _, m := range t.Members {
		if m == nil {
			continue
		}
		s, err := parse(m)
		if err != nil {
			return nil, err
		}
		args := []string{
			"--name", m.Name, "--cwd", m.Workdir,
			"--label", "team=" + t.Name, "--label", "role=" + m.Name,
		}
		for _, k := range slices.Sorted(maps.Keys(s.labels)) {
			args = append(args, "--label", k+"="+s.labels[k])
		}
		for _, f := range []struct {
			on   bool
			flag string
		}{{s.outliveParent, "--outlive-parent"}, {s.noNotify, "--no-notify"}, {s.keep, "--keep"}} {
			if f.on {
				args = append(args, f.flag)
			}
		}
		if s.hasTimeout {
			args = append(args, "--timeout", strconv.Itoa(s.timeout))
		}
		specs = append(specs, RunSpec{Name: m.Name, Args: append(args, m.Name)})
	}
	return specs, nil
}

// MembersJSON returns members.json: {"members":[{"name":...,"args":[...]}]},
// indented by two spaces and ending with a newline. It returns the errors of
// [Members].
func MembersJSON(t *resolve.Team) ([]byte, error) {
	specs, err := Members(t)
	if err != nil {
		return nil, err
	}
	if specs == nil {
		specs = []RunSpec{}
	}
	b, err := json.MarshalIndent(struct {
		Members []RunSpec `json:"members"`
	}{specs}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode members.json: %w", err)
	}
	return append(b, '\n'), nil
}

// ShellQuote returns s as one POSIX shell word in single quotes. Each single
// quote in s becomes quote, backslash, quote, quote. An empty s gives two
// single quotes.
func ShellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
