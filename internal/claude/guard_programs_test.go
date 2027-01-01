// Copyright 2027 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"errors"
	"maps"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// programNeed is a program, or an option of one, that forms of a test use and that
// macOS lacks.
type programNeed struct {
	name  string
	in    *regexp.Regexp // matches a form that uses it
	probe []string       // a command that fails where the system lacks it
}

// programNeeds returns each one that a form of a comparison with bash uses and that the
// pages of Apple do not list. A probe runs in a folder with the file f and the folder d.
func programNeeds() []programNeed {
	need := func(name, in string, probe ...string) programNeed {
		return programNeed{name, regexp.MustCompile(in), probe}
	}
	return []programNeed{
		need("timeout", `\btimeout [0-9]`, "timeout", "5", "true"),
		need("cp -t", `\bcp (-[a-z] )*-t `, "cp", "-t", "d", "f"),
		need("cp -T", `\bcp (-[a-z] )*-T `, "cp", "-T", "f", "g"),
		need("install -t", `\binstall -t `, "install", "-t", "d", "f"),
		need("env --null", `\benv --null\b`, "env", "--null"),
		need("env --unset", `\benv --unset=`, "env", "--unset=X", "true"),
		need("env --uns", `\benv --uns=`, "env", "--uns=X", "true"),
		need("env --ignore-environment", `\benv --ignore-environment\b`, "env", "--ignore-environment", "true"),
		need("printenv -0", `\bprintenv -0\b`, "printenv", "-0"),
		need("printenv --null", `\bprintenv --null\b`, "printenv", "--null"),
		need("find -fprint", ` -fprint `, "find", "f", "-maxdepth", "0", "-fprint", "g"),
		need("find -fls", ` -fls `, "find", "f", "-maxdepth", "0", "-fls", "g"),
		need("jq", `\bjq `, "jq", "-n", "1"),
	}
}

// refusedHere reports whether this system lacks what probe runs.
func refusedHere(t *testing.T, probe []string) bool {
	t.Helper()
	dir := t.TempDir()
	mkdirs(t, filepath.Join(dir, "d"))
	writeFile(t, filepath.Join(dir, "f"), "x\n")
	cmd := exec.CommandContext(t.Context(), probe[0], probe[1:]...) //nolint:gosec // G204: a probe of the table
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	needStarts(t, out)
	if err == nil {
		return false
	}
	if !isExit(err) && !errors.Is(err, exec.ErrNotFound) {
		t.Fatalf("%q: %v\n%s", probe, err, out)
	}
	return true
}

// leftOut puts the effect that has returns in place of that of each form with a need
// that this system refuses: such a form cannot run as written, so its effect says
// nothing. It returns the number of these forms for each need. Where the system takes a
// need, it fails t for each form with it that has another effect than has returns.
func leftOut(
	t *testing.T, needs []programNeed, forms []string, effects []bool, has func(i int) bool,
) map[string]int {
	t.Helper()
	count := map[string]int{}
	for _, need := range needs {
		if !slices.ContainsFunc(forms, need.in.MatchString) {
			continue
		}
		refused := refusedHere(t, need.probe)
		for i, form := range forms {
			switch {
			case !need.in.MatchString(form):
			case refused:
				effects[i] = has(i)
				count[need.name]++
			case effects[i] != has(i):
				t.Errorf("%s: effect %t, and a system that refuses %s takes %t", form, effects[i], need.name, has(i))
			default:
			}
		}
	}
	return count
}

// leaveOut leaves out the forms that this system cannot run as written, for the needs of
// programNeeds, as leftOut does. The guard still decides each one, with the other forms.
// It logs their number, which is 0 on Linux.
func leaveOut(t *testing.T, forms []string, effects []bool, has func(i int) bool) {
	t.Helper()
	count := leftOut(t, programNeeds(), forms, effects, has)
	names := slices.Sorted(maps.Keys(count))
	for _, name := range names {
		t.Logf("%d forms left out: this system refuses %s", count[name], name)
	}
	if runtime.GOOS == "linux" && len(names) != 0 {
		t.Errorf("forms are left out, for %v, and Linux runs each one", names)
	}
}

// TestLeftOut gives leftOut a need that fails, one that works, one whose program the
// system does not have, and one that no form uses, whose probe must not run. A child
// gives it a form of a need that works, with another effect than has.
func TestLeftOut(t *testing.T) {
	t.Parallel()
	const name, variable = "TestLeftOut", "AGENT_TEAM_LEFT_OUT"
	need := func(name string, probe ...string) programNeed {
		return programNeed{name, regexp.MustCompile("^" + name + " "), probe}
	}
	if testutil.ChildValue(variable) != "" {
		t.Run("mismatch", func(t *testing.T) {
			t.Parallel()
			leftOut(t, []programNeed{need("works", "true")}, []string{"works d"}, []bool{false},
				func(int) bool { return true })
		})
		return
	}
	marker := filepath.Join(t.TempDir(), "probed")
	needs := []programNeed{
		need("fails", "false"), need("works", "true"), need("missing", "a-program-that-no-system-has"),
		need("unused", "touch", marker),
	}
	forms := []string{"fails a", "fails b", "works c", "missing e", "other f"}
	effects := []bool{false, true, true, false, false}
	count := leftOut(t, needs, forms, effects, func(i int) bool { return i != 1 })
	if want := []bool{true, false, true, true, false}; !slices.Equal(effects, want) {
		t.Errorf("the effects are %v, want %v", effects, want)
	}
	if want := map[string]int{"fails": 2, "missing": 1}; !maps.Equal(count, want) {
		t.Errorf("left out %v, want %v", count, want)
	}
	if exists(marker) {
		t.Error("leftOut runs the probe of a need that no form uses")
	}
	testutil.RequireChildFails(t, name, "mismatch", variable, "child",
		"works d: effect false, and a system that refuses works takes true")
}
