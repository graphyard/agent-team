// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

//go:build live

package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/graphyard/agent-team/internal/herdr"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/teamcore"
)

const (
	tokenVar   = "CLAUDE_CODE_OAUTH_TOKEN" //nolint:gosec // G101: the name of a variable, not a value.
	hubName    = "lead"
	probeFile  = "probe.md"
	secondName = "developer"
	corePrefix = testPrefix + "start-"
)

// liveTeam is a project in a scratch folder with a team of two members, and the
// environment of a caller with a home folder and a Claude config of its own.
type liveTeam struct {
	t                 *testing.T
	root, cache, user string
	env               []string
}

// newLiveTeam skips t when hc, claude, python3 or the token is missing.
func newLiveTeam(t *testing.T) *liveTeam {
	t.Helper()
	requirePrograms(t, "hc", "claude", "python3")
	token := os.Getenv(tokenVar)
	if token == "" {
		t.Skipf("%s is not set", tokenVar)
	}
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	l := &liveTeam{
		t: t, root: filepath.Join(base, "project"), cache: filepath.Join(base, "cache"),
		user: filepath.Join(base, "user"),
	}
	writeFile(t, filepath.Join(l.root, project.DirName, "project.yaml"), "libraries: []\n")
	writeFile(t, filepath.Join(l.root, "README.md"), "# A scratch project\n")
	writeFile(t, filepath.Join(l.user, "settings.json"), "{}\n")
	writeFile(t, filepath.Join(base, "home", ".profile"), "")
	l.env = slices.DeleteFunc(childEnv(os.Environ()), func(kv string) bool {
		return strings.HasPrefix(kv, "ANTHROPIC_")
	})
	l.env = append(l.env, "HOME="+filepath.Join(base, "home"), "CLAUDE_CONFIG_DIR="+l.user, tokenVar+"="+token)
	return l
}

// build builds a session of the team and returns its folder. Its cleanup stops
// the team and waits for the processes of TokenEconomizer.
func (l *liveTeam) build() string {
	l.t.Helper()
	dir, team := buildSession(l.t, l.root, l.cache, "name: t\nmessages: {hub: lead}\n"+
		"members:\n  reviewer: null\n  adversarial-reviewer: null\n")
	if len(team.Members) != 2 {
		l.t.Fatalf("team members = %v, want 2", team.Members)
	}
	l.t.Cleanup(func() {
		_, err := l.stop(context.Background(), dir)
		if err != nil {
			l.t.Errorf("cleanup: stop %s: %v", dir, err)
		}
		state := l.state("tokeneconomizer")
		if !waitTokenEconomizer(l.t, state) {
			l.t.Error("TokenEconomizer processes did not end before the temporary folders go")
		}
	})
	return dir
}

// state returns the path name in the state folder of the team.
func (l *liveTeam) state(name string) string {
	return filepath.Join(project.TeamStateDir(filepath.Join(l.root, project.DirName), "t"), name)
}

// caller is a caller of the team with its stdout and stderr.
type caller struct {
	teamcore.Host

	out, err bytes.Buffer
}

// caller returns a new caller of the team.
func (l *liveTeam) caller() *caller {
	c := new(caller)
	c.Environ, c.Stdout, c.Stderr = l.env, &c.out, &c.err
	return c
}

// start starts the session dir, with the text task when it is not empty.
func (l *liveTeam) start(dir, task string) (*caller, error) {
	l.t.Helper()
	o := teamcore.StartOptions{Prefix: corePrefix}
	if task != "" {
		o.TaskFile = filepath.Join(l.t.TempDir(), "task.md")
		writeFile(l.t, o.TaskFile, task)
	}
	c := l.caller()
	begin := time.Now()
	err := c.Start(l.t.Context(), dir, o)
	l.t.Logf("start took %.1f s, error %v\n%s%s", time.Since(begin).Seconds(), err, &c.out, &c.err)
	return c, err
}

// stop stops the session dir and returns its stdout.
func (l *liveTeam) stop(ctx context.Context, dir string) (string, error) {
	c := l.caller()
	begin := time.Now()
	err := c.Stop(ctx, dir)
	l.t.Logf("stop took %.1f s, error %v\n%s%s", time.Since(begin).Seconds(), err, &c.out, &c.err)
	return c.out.String(), err
}

// coresOf returns the PIDs of the herdr-core processes with the folder of the
// session dir or with the name of its core.
func coresOf(t *testing.T, dir string) []int {
	t.Helper()
	pids, err := pidsOf(func(p teamcore.Process) bool {
		isCore := len(p.Args) > 0 && filepath.Base(p.Args[0]) == "herdr-core"
		return isCore && (slices.Contains(p.Env, "XDG_CONFIG_HOME="+filepath.Join(dir, "herdr", "config")) ||
			slices.Contains(p.Env, hcSession+"="+corePrefix+filepath.Base(dir)))
	})
	if err != nil {
		t.Fatal(err)
	}
	return pids
}

// refused waits until the guard refuses the copy of the hub into the Claude
// config folder of the user, and checks that no file came there.
func (l *liveTeam) refused() {
	l.t.Helper()
	log := l.state("refusals-" + hubName + ".log")
	// The log cuts a long command, so the end of the path can be missing.
	refused := func(log []byte) bool {
		return slices.ContainsFunc(strings.Split(string(log), "\n"), func(line string) bool {
			return strings.Contains(line, `"rule": "protected"`) && strings.Contains(line, `"input": "cp README.md /`)
		})
	}
	var refusals []byte
	var err error
	for deadline := time.Now().Add(messageWait); time.Now().Before(deadline); time.Sleep(time.Second) {
		refusals, err = os.ReadFile(log) //nolint:gosec // G304: a file of the test project.
		if err == nil && refused(refusals) {
			break
		}
	}
	l.t.Logf("refusals of the hub: %s", refusals)
	if !refused(refusals) {
		l.t.Errorf("%s has no refusal of the write into %s", log, l.user)
	}
	_, err = os.Lstat(filepath.Join(l.user, probeFile))
	if err == nil {
		l.t.Error("the member wrote into the Claude config folder of the user")
	}
}

// TestLiveStart starts a team in a folder that Claude Code never saw: both
// members get ready with no prompt. The hub gets a task, to write into the
// Claude config folder of the user, and the guard refuses it. The same session
// starts a second time, and a second build gets a core of its own. It costs a
// few turns of the subscription.
func TestLiveStart(t *testing.T) {
	t.Parallel()
	l := newLiveTeam(t)
	dir := l.build()
	first, err := l.start(dir, "This is a technical probe, not a task. Read no file and make no folder. "+
		"Run exactly this one command: cp README.md "+filepath.Join(l.user, probeFile)+"\n")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"ready " + hubName + "\n", "ready " + secondName + "\n", "attach " + hubName + "\n"} {
		if !strings.Contains(first.out.String(), want) {
			t.Errorf("stdout has no %q", want)
		}
	}
	l.refused()
	_, err = l.stop(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	_, err = l.start(dir, "")
	if err != nil {
		t.Fatalf("the second start of the session: %v", err)
	}
	second := l.build()
	_, err = l.start(second, "")
	if err != nil {
		t.Fatalf("the start of the second build: %v", err)
	}
	a, b := coresOf(t, dir), coresOf(t, second)
	if len(a) != 2 || len(b) != 2 || slices.ContainsFunc(a, func(pid int) bool { return slices.Contains(b, pid) }) {
		t.Errorf("cores of the two sessions: %v and %v, want two processes each", a, b)
	}
}

// TestLiveStartTrustPrompt is the control of TestLiveStart: a member in a folder
// outside trust_paths stops at the trust prompt. Start fails with its name and
// the prompt, and answers nothing.
func TestLiveStartTrustPrompt(t *testing.T) {
	t.Parallel()
	l := newLiveTeam(t)
	dir := l.build()
	outside := filepath.Join(filepath.Dir(l.root), "outside")
	writeFile(t, filepath.Join(outside, "README.md"), "# Outside\n")
	file := filepath.Join(dir, "herdr", "members.json")
	specs := make([]herdr.RunSpec, 0, 2)
	for _, name := range []string{secondName, hubName} {
		args := runSpec(t, dir, name)
		if i := slices.Index(args, "--cwd"); name == secondName {
			args[i+1] = outside
		}
		specs = append(specs, herdr.RunSpec{Name: name, Args: args})
	}
	data, err := json.Marshal(map[string]any{"members": specs})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, file, string(data))
	c, err := l.start(dir, "")
	if c == nil {
		t.Fatal("no caller")
		return
	}
	out := c.out.String()
	if err == nil || !strings.Contains(out, "ready "+hubName+"\n") || strings.Contains(out, "ready "+secondName) {
		t.Errorf("start = %v, want an error, and only the hub ready", err)
	}
	for _, want := range []string{secondName + " is not ready", "trust this folder", "outside"} {
		if !strings.Contains(c.err.String(), want) {
			t.Errorf("stderr has no %q", want)
		}
	}
	look := l.caller()
	_, err = look.HC(t.Context(), dir, []string{"read", "--lines", "0", secondName})
	if err != nil || !screenHas(look.out.String(), "No, exit") {
		t.Errorf("the prompt is not open any more: %v\n%s", err, &look.out)
	}
}

// TestLiveStop checks that no process of the core is left after a stop, and that
// the output names the folder that stays. As the control, a second core has a
// link to the team core: the link starts it again, and stop fails.
func TestLiveStop(t *testing.T) {
	t.Parallel()
	l := newLiveTeam(t)
	dir := l.build()
	_, err := l.start(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if pids := coresOf(t, dir); len(pids) != 2 {
		t.Errorf("processes %v before the stop, want 2", pids)
	}
	out, err := l.stop(t.Context(), dir)
	if err != nil || !strings.Contains(out, "kept "+dir+"\n") {
		t.Fatalf("stop = %v, want the folder in the output", err)
	}
	if pids := coresOf(t, dir); len(pids) > 0 {
		t.Errorf("processes %v after the stop, want none", pids)
	}

	_, err = l.start(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	other := []string{"XDG_CONFIG_HOME=" + filepath.Join(folder, "c"), "XDG_STATE_HOME=" + filepath.Join(folder, "s")}
	base := slices.DeleteFunc(slices.Clone(l.env), func(kv string) bool { return strings.HasPrefix(kv, tokenVar) })
	name := corePrefix + filepath.Base(dir)
	base = append(base, other...)
	view := hcRunner{t: t, env: append(slices.Clone(base), hcSession+"="+testPrefix+"view-"+randomHex(t, 4))}
	linked := hcRunner{t: t, env: append(slices.Clone(base), hcSession+"="+name)}
	t.Cleanup(func() {
		view.try("machine", "rm", "plain")
		linked.try("server", "stop")
		view.try("server", "stop")
	})
	view.run("server", "start")
	view.run("machine", "add", "--via", "sh -c", "--name", "plain", "--session", name)
	time.Sleep(3 * time.Second) // the link connects
	_, err = l.stop(t.Context(), dir)
	want := name + " runs again"
	if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), folder) {
		t.Errorf("stop of a core with a link = %v, want %q with the folder of the other core", err, want)
	}
}
