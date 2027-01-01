// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/graphyard/agent-team/internal/session"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	dev      = "developer"
	lead     = "lead"
	reviewer = "reviewer"
	auto     = "auto"
	manual   = "manual"
	// token is a marked token with the form of a real one. It has no digit and
	// no word, so that no folder of a test has a part of it.
	token = "sk-ant-marked-QWERTZUIOP-YXCVBNMLKJ_hgf" //nolint:gosec // G101: a made-up token.
	// marked is a value that no output has.
	marked = "marked-secret-value"

	sessionID = "t-20261224-120000-ab12"
	coreName  = "agent-team-" + sessionID
	authToken = "ANTHROPIC_AUTH_TOKEN" //nolint:gosec // G101: the name of a variable.
	baseURL   = "ANTHROPIC_BASE_URL"
	projFile  = ".claude/settings.json"
	localFile = ".claude/settings.local.json"
	authFile  = "auth-status.json"
	hasLock   = "lock"
	hasRecord = "lock config record"
	notInTime = "not ready after 2m0s"
	noRead    = "unreadable"
	// otherConfig is the config folder of a core that is not ours.
	otherConfig = "/other/config"
	members     = "members"
	keyHub      = "hub"
	keySchema   = "schema"
	keyPassEnv  = "pass_env"
	sshSocket   = "SSH_AUTH_SOCK"
	proxy       = "HTTPS_PROXY"
	notSet      = "not set"
	outName     = "stdout"
	errName     = "stderr"
	noProc      = "no process folder"
	getFirst    = "hc get --json t1"
	getSecond   = "hc get --json t2"
	saysDialog  = "it shows a dialog"
)

// memberSpec is one member of a test team. An empty mode is auto, and an empty
// dir is the root of the project.
type memberSpec struct{ name, mode, dir string }

// team is a session folder with a fake hc.
type team struct {
	t         *testing.T
	root, dir string
	user      string // user is the Claude config folder of the user.
	fake      *fake
	host      Host
	out, err  bytes.Buffer
}

// newTeam makes a session with the members of specs and the hub, "" for none.
func newTeam(t *testing.T, hub string, specs ...memberSpec) *team {
	t.Helper()
	base := testutil.TempDir(t)
	tm := &team{t: t, root: filepath.Join(base, "project"), user: filepath.Join(base, "user-claude")}
	tm.dir = filepath.Join(tm.root, ".agent-team", "sessions", sessionID)
	bin, proc := filepath.Join(base, "bin"), filepath.Join(base, "proc")
	for _, d := range []string{bin, proc, tm.configHome(), filepath.Join(tm.dir, "herdr", "state")} {
		tm.check(os.MkdirAll(d, 0o750))
	}
	for _, name := range []string{progHC, progClaude} {
		tm.check(os.WriteFile(filepath.Join(bin, name), nil, 0o700)) //nolint:gosec // G306: a program
	}
	personas, trust := map[string]any{}, make([]string, 0, len(specs))
	args := make([]map[string]any, 0, len(specs))
	for _, m := range specs {
		mode, dir := m.mode, m.dir
		if mode == "" {
			mode = auto
		}
		if dir == "" {
			dir = tm.root
		}
		personas[m.name] = map[string]any{
			"persona": map[string]any{"permission_mode": mode}, "hc_session": private(m.name),
		}
		trust = append(trust, dir)
		args = append(args, map[string]any{
			keyName: m.name, "args": []string{argName, m.name, argCWD, dir, "--label", "role=" + m.name, m.name},
		})
	}
	slices.Sort(trust)
	tm.writeJSON(filepath.Join(tm.dir, "manifest.json"), map[string]any{
		keySchema: 1, "session_id": sessionID, "session_dir": tm.dir, "team_name": "t", keyHub: hub,
		"build_time": "2026-01-02T10:00:00Z",
		members:      personas, "trust_paths": slices.Compact(trust), keyPassEnv: []string{},
	})
	tm.writeJSON(filepath.Join(tm.dir, "herdr", "members.json"), map[string]any{members: args})
	tm.fake = newFake(proc)
	tm.host = Host{
		Environ: []string{
			varPath + "=" + bin, varHome + "=" + filepath.Join(base, "home"), varConfigDir + "=" + tm.user,
			varToken + "=" + token, "OTHER=" + marked,
		},
		Proc: proc, Stdout: &tm.out, Stderr: &tm.err, run: tm.fake.run,
	}
	return tm
}

// private is the private herdr name of the member name.
func private(name string) string { return "t-" + name + "-ab12" }

// twoMembers is a team with a hub that is not the last name.
func twoMembers(t *testing.T) *team {
	t.Helper()
	return newTeam(t, dev, memberSpec{name: dev}, memberSpec{name: lead})
}

func (tm *team) check(err error) {
	tm.t.Helper()
	if err != nil {
		tm.t.Fatal(err)
	}
}

func (tm *team) writeJSON(file string, v any) {
	tm.t.Helper()
	data, err := json.Marshal(v)
	tm.check(err)
	tm.write(file, string(data))
}

func (tm *team) write(file, content string) {
	tm.t.Helper()
	tm.check(os.MkdirAll(filepath.Dir(file), 0o750))
	tm.check(os.WriteFile(file, []byte(content), filePerm))
}

func (tm *team) set(vars ...string) { tm.host.Environ = append(tm.host.Environ, vars...) }

func (tm *team) start(o StartOptions) error { return startHost(tm.t, &tm.host, tm.dir, o) }

// startHost runs the start of h in a bubble of testing/synctest, so that no test
// waits in real time until a member settles. A test in a bubble uses its own.
func startHost(t *testing.T, h *Host, dir string, o StartOptions) error {
	t.Helper()
	if time.Now().UTC().Year() == 2000 { // The clock of a bubble begins in this year.
		return h.Start(t.Context(), dir, o)
	}
	var err error
	synctest.Test(t, func(t *testing.T) { err = h.Start(t.Context(), dir, o) })
	return err
}

// startTask starts the team with the task text.
func (tm *team) startTask(text string) error {
	tm.t.Helper()
	file := filepath.Join(tm.t.TempDir(), "task.md")
	tm.write(file, text)
	return tm.start(StartOptions{TaskFile: file})
}

// configFile is the .claude.json of the session.
func (tm *team) configFile() string { return filepath.Join(tm.configDir(), ".claude.json") }

func (tm *team) configDir() string {
	return filepath.Join(tm.root, ".agent-team", "state", "t", "claude", sessionID)
}

func (tm *team) exists(file string) bool {
	tm.t.Helper()
	_, err := os.Lstat(file)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		tm.t.Fatal(err)
	}
	return err == nil
}

// left returns what a start left: the lock, the config, the record and the
// number of terminals of a running core ("core 2").
func (tm *team) left() string {
	tm.t.Helper()
	var parts []string
	for _, f := range []struct{ name, path string }{
		{hasLock, filepath.Join(tm.dir, "run.lock")},
		{"config", tm.configFile()},
		{"record", filepath.Join(tm.dir, recordFile)},
	} {
		if tm.exists(f.path) {
			parts = append(parts, f.name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(tm.fake.state.Cores)) {
		if c := tm.fake.state.Cores[name]; c != nil && c.Serve != 0 {
			parts = append(parts, fmt.Sprintf("core %d", len(c.Terms)))
		}
	}
	return strings.Join(parts, " ")
}

// refused checks that err has each text of want, and that the start wrote
// nothing and ran no program.
func (tm *team) refused(err error, want ...string) {
	tm.t.Helper()
	tm.failed(err, want...)
	if tm.left() != "" || len(tm.fake.lines()) > 0 || tm.exists(filepath.Dir(tm.configDir())) {
		tm.t.Errorf("left %q after the calls %q, want nothing", tm.left(), tm.fake.lines())
	}
}

// failed checks that err has each text of want.
func (tm *team) failed(err error, want ...string) {
	tm.t.Helper()
	if err == nil {
		tm.t.Fatalf("no error, want one with %q; stdout:\n%s", want, &tm.out)
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			tm.t.Errorf("error %q, want one with %q", err, w)
		}
	}
}

// hasParts checks that text has each part of want.
func hasParts(t *testing.T, name, text string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(text, w) {
			t.Errorf("%s has no %q:\n%s", name, w, text)
		}
	}
}

// addCore adds a process of a core that the fake did not start.
func (tm *team) addCore(pid int, role, name, config string) {
	tm.process(pid, progCore, role, varSession+"="+name, varConfigHome+"="+config)
}

// process adds a process that the fake did not start.
func (tm *team) process(pid int, prog, role string, env ...string) {
	writeProcess(tm.host.Proc, pid, []string{"/usr/bin/" + prog, role}, env)
}

// core returns the core of the team in the fake.
func (tm *team) core() *fakeCore {
	tm.t.Helper()
	c := tm.fake.state.Cores[coreName]
	if c == nil {
		tm.t.Fatal("no core started")
		return &fakeCore{}
	}
	return c
}

func (tm *team) configHome() string { return filepath.Join(tm.dir, "herdr", "config") }

// checkEnv checks the environment of a call of hc: no other variable of herdr,
// the folders of the session, and the token only for the core.
func (tm *team) checkEnv(c fakeCall) {
	tm.t.Helper()
	var names []string
	for _, kv := range c.env {
		if strings.HasPrefix(kv, "HC_") {
			names = append(names, kv)
		}
	}
	if !slices.Equal(names, []string{varSession + "=" + coreName}) ||
		value(c.env, varConfigHome) != tm.configHome() ||
		value(c.env, varStateHome) != filepath.Join(tm.dir, "herdr", "state") {
		tm.t.Errorf("%s: environment %q", c.line, c.env)
	}
	if gets := strings.Contains(strings.Join(c.env, "\n"), token); gets != (c.line == callStart) {
		tm.t.Errorf("%s: has the token: %v", c.line, gets)
	}
}

func TestStartStartsEachMember(t *testing.T) {
	t.Parallel()
	tm := twoMembers(t)
	tm.set("HC_SOCKET=/s", "HC_TERMINAL_ID=t9", "HC_SESSION=old", "XDG_CONFIG_HOME=/old", handedToken)
	tm.check(tm.start(StartOptions{}))
	args := func(name string) string {
		return "hc run --bg --name " + name + " --cwd " + tm.root + " --label role=" + name + " " + name
	}
	got := tm.fake.lines()
	want := []string{callVersion, callAuth, callStart, args(lead), args(dev)}
	if len(got) < len(want) || !slices.Equal(got[:len(want)], want) {
		t.Errorf("calls %q, want first %q", got, want)
	}
	looks := func(line string) bool {
		return strings.HasPrefix(line, "hc get --json t") || strings.HasPrefix(line, "hc read --lines 0 t")
	}
	if rest := slices.DeleteFunc(got, looks); len(rest) != len(want) {
		t.Errorf("calls %q, want only hc get and hc read on an address after the first %d", rest, len(want))
	}
	for _, c := range tm.fake.calls {
		if strings.HasPrefix(c.line, progHC) {
			tm.checkEnv(c)
		}
	}
	tm.hasRecord(map[string]string{lead: "t1", dev: "t2"})
	hasParts(t, outName, tm.out.String(), coreName, "0.1.23", tm.configDir(), "ready "+lead+"\n", "ready "+dev+"\n",
		"agent-team hc '"+tm.dir+"' -- attach t2\n", "agent-team stop '"+tm.dir+"'\n")
	if tm.err.Len() > 0 {
		t.Errorf("stderr:\n%s", &tm.err)
	}
}

// hasRecord checks that run.json has the core and the addresses of members, and
// no other field.
func (tm *team) hasRecord(addresses map[string]string) {
	tm.t.Helper()
	data, err := os.ReadFile(filepath.Join(tm.dir, recordFile))
	tm.check(err)
	want, err := json.MarshalIndent(map[string]any{keySchema: 1, "core": coreName, members: addresses}, "", "  ")
	tm.check(err)
	var got, wanted map[string]any
	tm.check(json.Unmarshal(data, &got))
	tm.check(json.Unmarshal(want, &wanted))
	if !reflect.DeepEqual(got, wanted) {
		tm.t.Errorf("record %s, want %s", data, want)
	}
}

// TestStartPassesListedVariables checks that each program gets the listed
// variables of the caller with their values, the ones that start sets, and no
// other name. A login of the caller does not reach the team, and is no reason to
// refuse. The core also gets the variables that the launch script of a member
// sets: the same ones, without those of the core and of a terminal.
func TestStartPassesListedVariables(t *testing.T) {
	t.Parallel()
	listed := []string{
		varPath, varHome, "USER", "LOGNAME", "SHELL", "LANG", "LANGUAGE", "LC_ALL", "LC_TIME", "TZ", "TERM",
		"COLORTERM", "TMPDIR", "XDG_RUNTIME_DIR", "XDG_DATA_HOME", "XDG_CACHE_HOME",
	}
	others := []string{
		authToken, "ANTHROPIC_API_KEY", "CLAUDE_CODE_USE_BEDROCK", "CLAUDE_CODE_USE_VERTEX", "CLAUDE_CODE_USE_FOUNDRY",
		"CLAUDE_CODE_USE_ANTHROPIC_AWS", "CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD", "CLAUDE_CODE_USE_MANTLE",
		"CLAUDECODE", "AI_AGENT", "CLAUDE_CODE_SESSION_ID", "HC_SOCKET", sshSocket, "MARKED",
	}
	tm := twoMembers(t)
	for _, name := range slices.Concat(listed[2:], others) { // The team has a PATH and a HOME.
		tm.set(name + "=" + marked + "-" + name)
	}
	tm.check(tm.start(StartOptions{}))
	want := append(slices.Clone(listed), varSession, varConfigHome, varStateHome, varConfigDir, varUserConfig,
		session.ProgramVar)
	more := map[string][]string{callAuth: {varToken}, callStart: {varToken, session.MemberEnvVar}}
	calls, values := map[string]int{}, 0
	for _, c := range tm.fake.calls {
		gets := slices.Concat(want, more[c.line])
		slices.Sort(gets)
		if got := names(c.env); !slices.Equal(got, gets) {
			t.Errorf("%s gets %q, want %q", c.line, got, gets)
		}
		for _, name := range listed {
			values++
			if got := value(c.env, name); got == "" || got != value(tm.host.Environ, name) {
				t.Errorf("%s gets %s=%q", c.line, name, got)
			}
		}
		calls[strings.Join(strings.Fields(c.line)[:2], " ")]++
	}
	// hc get and hc read run 7 times for each member, whose screen stands still.
	kinds := map[string]int{callVersion: 1, "claude auth": 1, "hc server": 1, "hc run": 2, "hc get": 14, "hc read": 14}
	if !maps.Equal(calls, kinds) || values != 33*16 {
		t.Errorf("compared the calls %v with %d values, want %v with 528", calls, values, kinds)
	}
	handed := without(tm.host.Environ, func(n string) bool { return !slices.Contains(listed, n) })
	program, err := os.Executable()
	tm.check(err)
	handed = append(handed, varConfigDir+"="+tm.configDir(), varUserConfig+"="+tm.user,
		session.ProgramVar+"="+program, varToken+"="+token)
	got := entry(session.MemberEnvVar, value(tm.core().Env, session.MemberEnvVar))
	if want := session.MemberEnv(handed, nil); len(handed) != 20 || got != want {
		t.Errorf("the launch scripts get\n%s\nwant %d variables:\n%s", got, len(handed), want)
	}
}

// TestStartPassEnv checks what the members get from pass_env of the manifest, and
// what start prints about the variables: names, and no value.
func TestStartPassEnv(t *testing.T) {
	t.Parallel()
	const base = "variables of the members: HOME PATH\n"
	const others = " other variables of this shell. When a member needs one, add its name to pass_env in " +
		".agent-team/project.yaml, and build again.\n"
	cases := map[string]struct {
		passEnv, vars []string
		want          string // want is what start prints about the variables.
		core          string // core is the entry that the core gets, or "".
	}{
		"set": {
			[]string{sshSocket},
			[]string{sshSocket + "=" + marked},
			base + "from pass_env: SSH_AUTH_SOCK\nnot passed: 1" + others, sshSocket + "=" + marked,
		},
		"set empty": {
			[]string{sshSocket},
			[]string{sshSocket + "="},
			base + "from pass_env: SSH_AUTH_SOCK\nnot passed: 1" + others, sshSocket + "=",
		},
		notSet: {
			[]string{proxy}, nil, base + "in pass_env but not set: HTTPS_PROXY\nnot passed: 1" + others, "",
		},
		"in the list too": {
			[]string{"TMPDIR"},
			[]string{"TMPDIR=" + marked},
			"variables of the members: HOME PATH TMPDIR\nnot passed: 1" + others, "TMPDIR=" + marked,
		},
		"one of a terminal": {
			[]string{"TERM"},
			[]string{"TERM=" + marked},
			"variables of the members: HOME PATH TERM\nnot passed: 1" + others, "TERM=" + marked,
		},
		"no key": {
			nil,
			[]string{sshSocket + "=" + marked, "no_proxy=" + marked},
			base + "not passed, and often needed: SSH_AUTH_SOCK no_proxy\nnot passed: 1" + others, "",
		},
	}
	compared := testutil.CountCases(t, 6)
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			tm := twoMembers(t)
			if c.passEnv != nil {
				tm.manifest(keyPassEnv, c.passEnv)
			}
			tm.set(c.vars...)
			tm.check(tm.start(StartOptions{}))
			hasParts(t, outName, tm.out.String(), tm.configDir()+"\n"+c.want+"ready ")
			if strings.Contains(tm.out.String()+tm.err.String(), marked) {
				t.Errorf("a value is in the output:\n%s%s", &tm.out, &tm.err)
			}
			passed := slices.DeleteFunc(slices.Clone(c.vars), func(kv string) bool {
				return !slices.Contains(tm.core().Env, kv)
			})
			if got := strings.Join(passed, " "); got != c.core {
				t.Errorf("the core gets %q, want %q", got, c.core)
			}
			for _, kv := range c.vars {
				name, val, _ := strings.Cut(kv, "=")
				line := "export " + name + "='" + val + "'\n"
				got := strings.Contains(value(tm.core().Env, session.MemberEnvVar), line)
				if got != (kv == c.core) {
					t.Errorf("the launch scripts get %q: %v", line, got)
				}
			}
		})
	}
}

func TestStartPrefix(t *testing.T) {
	t.Parallel()
	tm := twoMembers(t)
	tm.check(tm.start(StartOptions{Prefix: "at-test-"}))
	if tm.fake.state.Cores["at-test-"+sessionID] == nil {
		t.Errorf("cores %v, want at-test-%s", tm.fake.state.Cores, sessionID)
	}
	bad := twoMembers(t)
	bad.refused(bad.start(StartOptions{Prefix: "a_b"}), `"a_b"`)
}

// configCase is a start with a Claude config folder that prepare changed.
type configCase struct {
	prepare func(tm *team)
	trust   string // trust replaces trust_paths, with its order.
	want    string // want is in the error; "" is a start.
	check   func(tm *team)
}

func (c *configCase) run(t *testing.T) {
	t.Helper()
	tm := newTeam(t, "", memberSpec{name: dev})
	if c.trust != "" {
		tm.retrust(c.trust)
	}
	if c.prepare != nil {
		c.prepare(tm)
	}
	err := tm.start(StartOptions{})
	if c.want == "" {
		tm.check(err)
		c.check(tm)
		return
	}
	tm.failed(err, c.want)
	if c.check != nil {
		c.check(tm)
	} else if tm.exists(tm.configFile()) {
		t.Error("there is a .claude.json")
	}
	if tm.exists(filepath.Join(tm.dir, recordFile)) {
		t.Error("there is a record")
	}
}

// TestSessionConfig checks the Claude config that start makes for the session.
func TestSessionConfig(t *testing.T) {
	t.Parallel()
	cases := map[string]configCase{
		"new": {
			prepare: func(tm *team) {
				tm.check(os.MkdirAll(filepath.Join(tm.root, "real"), 0o750))
				tm.check(os.Symlink(filepath.Join(tm.root, "real"), filepath.Join(tm.root, "link")))
			}, trust: "link", check: checkNewConfig,
		},
		"there": {
			prepare: func(tm *team) { tm.write(tm.configFile(), writtenConfig(tm.root)) },
			check:   func(tm *team) { tm.keeps(writtenConfig(tm.root)) },
		},
		"the folder is a link": {
			prepare: func(tm *team) {
				tm.check(os.MkdirAll(filepath.Dir(tm.configDir()), 0o750))
				tm.check(os.Symlink(tm.t.TempDir(), tm.configDir()))
			}, want: "is a link",
		},
		"the folder above is a link": {
			prepare: func(tm *team) {
				tm.check(os.MkdirAll(filepath.Dir(filepath.Dir(tm.configDir())), 0o750))
				tm.check(os.Symlink(tm.t.TempDir(), filepath.Dir(tm.configDir())))
			}, want: "is a link",
		},
		"claude fails": {
			prepare: func(tm *team) { tm.fake.answer = answers(callVersion, "2.1.0 (Claude Code)\n", "broken\n", 7) },
			want:    "broken",
		},
		"no version": {
			prepare: func(tm *team) { tm.fake.answer = answers(callVersion, "v2 beta\n", "", 0) },
			want:    "v2 beta",
		},
		"relative trust path": {trust: ".", want: `trust_paths has "."`},
		"missing trust path":  {trust: "none", want: "none"},
	}
	compared := testutil.CountCases(t, 8)
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			c.run(t)
		})
	}
}

// TestOldSessionConfig checks a config that is there, as after an earlier start.
func TestOldSessionConfig(t *testing.T) {
	t.Parallel()
	cases := map[string]configCase{
		"there, with open modes": {
			prepare: func(tm *team) {
				tm.write(tm.configFile(), writtenConfig(tm.root))
				tm.check(os.Chmod(tm.configDir(), 0o755))  //nolint:gosec // G302: the wrong mode of the case
				tm.check(os.Chmod(tm.configFile(), 0o644)) //nolint:gosec // G302: the wrong mode of the case
			},
			check: func(tm *team) { tm.modes(); tm.keeps(writtenConfig(tm.root)) },
		},
		"there, without the working folder": {
			prepare: func(tm *team) { tm.write(tm.configFile(), noTrust("/other")) },
			want:    ".claude.json does not trust the working folder ",
			check:   func(tm *team) { tm.keeps(noTrust("/other")) },
		},
		"there, with no trust": {
			prepare: func(tm *team) { tm.write(tm.configFile(), noTrust(tm.root)) },
			want:    ".claude.json does not trust the working folder ",
			check:   func(tm *team) { tm.keeps(noTrust(tm.root)) },
		},
		"there, no JSON": {
			prepare: func(tm *team) { tm.write(tm.configFile(), "{") },
			want:    ".claude.json: ",
			check:   func(tm *team) { tm.keeps("{") },
		},
		"the file is a link": {
			prepare: func(tm *team) {
				target := filepath.Join(tm.t.TempDir(), "c.json")
				tm.write(target, writtenConfig(tm.root))
				tm.check(os.MkdirAll(tm.configDir(), 0o750))
				tm.check(os.Symlink(target, tm.configFile()))
			},
			want:  ".claude.json is a link",
			check: func(tm *team) { tm.keeps(writtenConfig(tm.root)) },
		},
		"the file is a folder": {
			prepare: func(tm *team) { tm.check(os.MkdirAll(tm.configFile(), 0o750)) },
			want:    ".claude.json is no regular file",
			check:   func(*team) {},
		},
	}
	compared := testutil.CountCases(t, 6)
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			c.run(t)
		})
	}
}

// retrust makes dir, below the root unless it is ".", the working folder of
// each member.
func (tm *team) retrust(dir string) {
	tm.t.Helper()
	if dir != "." {
		dir = filepath.Join(tm.root, dir)
	}
	tm.manifest("trust_paths", []string{dir})
	tm.writeJSON(filepath.Join(tm.dir, "herdr", "members.json"), map[string]any{members: []map[string]any{
		{keyName: dev, "args": []string{argName, dev, argCWD, dir, dev}},
	}})
}

// manifest changes one field of the manifest.
func (tm *team) manifest(key string, v any) {
	tm.t.Helper()
	file := filepath.Join(tm.dir, "manifest.json")
	data, err := os.ReadFile(file) //nolint:gosec // a file of the test
	tm.check(err)
	m := map[string]any{}
	tm.check(json.Unmarshal(data, &m))
	m[key] = v
	tm.writeJSON(file, m)
}

// writtenConfig is a config that Claude Code wrote since the first start.
func writtenConfig(root string) string {
	return `{"numStartups": 3, "hasCompletedOnboarding":true,"lastOnboardingVersion":"2.1.300","projects":{` +
		strconv.Quote(root) + `:{"hasTrustDialogAccepted":true,"x":1}}}`
}

// noTrust is a config that has the folder root and does not trust it.
func noTrust(root string) string {
	return strings.Replace(writtenConfig(root), "true,\"x\"", "false,\"x\"", 1)
}

// keeps checks that the config has each byte of want.
func (tm *team) keeps(want string) {
	tm.t.Helper()
	tm.keepsFile(tm.configFile(), want)
}

// keepsFile checks that file has each byte of want.
func (tm *team) keepsFile(file, want string) {
	tm.t.Helper()
	data, err := os.ReadFile(file) //nolint:gosec // G304: a file of the test
	if err != nil || string(data) != want {
		tm.t.Errorf("%s is %s, %v; want each byte as before", file, data, err)
	}
}

// modes checks the modes of the config and of its folder.
func (tm *team) modes() {
	tm.t.Helper()
	for file, mode := range map[string]fs.FileMode{tm.configDir(): 0o700, tm.configFile(): 0o600} {
		info, err := os.Lstat(file)
		if err != nil {
			tm.t.Fatal(err)
		}
		if info.Mode().Perm() != mode {
			tm.t.Errorf("%s has mode %v, want %v", file, info.Mode(), mode)
		}
	}
}

// checkNewConfig checks the modes and the keys of a new config for a working
// folder that is a link.
func checkNewConfig(tm *team) {
	tm.t.Helper()
	tm.modes()

	data, err := os.ReadFile(tm.configFile())
	tm.check(err)
	var got, want map[string]any
	tm.check(json.Unmarshal(data, &got))
	target, err := filepath.EvalSymlinks(filepath.Join(tm.root, "real"))
	tm.check(err)
	tm.check(json.Unmarshal([]byte(`{"hasCompletedOnboarding":true,"lastOnboardingVersion":"2.1.358","projects":{`+
		strconv.Quote(target)+`:{"hasTrustDialogAccepted":true}}}`), &want))
	if fmt.Sprint(got) != fmt.Sprint(want) {
		tm.t.Errorf("config %v, want %v", got, want)
	}
	entries, err := os.ReadDir(tm.configDir())
	if err != nil || len(entries) != 1 {
		tm.t.Errorf("entries of the config: %v, %v; want only .claude.json", entries, err)
	}
	call := tm.fake.calls[0]
	if value(call.env, varConfigDir) != tm.configDir() || value(call.env, varToken) != "" {
		tm.t.Errorf("%s has the environment %q, want the new config and no token", call.line, call.env)
	}
}

// answers returns an answer of a fake for each call that starts with prefix.
// "<env>" in a text is the environment of the call.
func answers(prefix, out, errOut string, code int) func(string, *program) (int, bool) {
	return func(line string, p *program) (int, bool) {
		if !strings.HasPrefix(line, prefix) {
			return 0, false
		}
		env := strings.Join(p.env, "\n")
		sayf(p.stdout, "%s", strings.ReplaceAll(out, "<env>", env))
		sayf(p.stderr, "%s", strings.ReplaceAll(errOut, "<env>", env))
		return code, true
	}
}

func TestStartNeedsToken(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 2)
	for name, change := range map[string]func(tm *team){
		notSet: func(tm *team) {
			tm.host.Environ = without(tm.host.Environ, func(n string) bool { return n == varToken })
		},
		"empty": func(tm *team) { tm.set(varToken + "=") },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			tm := twoMembers(t)
			change(tm)
			tm.refused(tm.start(StartOptions{}), varToken, "claude setup-token", "also when you are logged in")
		})
	}
}

// loginAnswer returns an answer of a fake that is text and code for claude auth
// status in the folder last. An empty text leaves each answer to the fake. The
// config of the session must be there at each such call.
func (tm *team) loginAnswer(last, text string, code int) func(line string, p *program) (int, bool) {
	return func(line string, p *program) (int, bool) {
		if line != callAuth {
			return 0, false
		}
		if !tm.exists(tm.configFile()) {
			tm.t.Error("start looks at the login before the config is there")
		}
		if p.dir != last || text == "" {
			return 0, false
		}
		sayf(p.stdout, "%s", text)
		return code, true
	}
}

// TestStartChecksLogin checks that start asks Claude Code in each working folder
// which login wins, after the config of the session is there, and that it starts
// no core when it is not the token.
func TestStartChecksLogin(t *testing.T) {
	t.Parallel()
	const loggedIn, method, provider = "loggedIn", "authMethod", "apiProvider"
	cases := map[string]struct {
		answer string // answer replaces the one in the last folder; "" is the one of the fake.
		code   int
		want   []string // want is in the error; nil is a start.
	}{
		"token": {},
		"no login": {
			with(authFile, loggedIn, "false", method, `"none"`), 1,
			[]string{"authMethod none", "apiProvider firstParty"},
		},
		"API key": {with(authFile, method, `"api_key"`), 0, []string{"authMethod api_key,"}},
		"key helper": {
			with(authFile, method, `"api_key_helper"`), 0, []string{"authMethod api_key_helper", "(apiKeyHelper, env)"},
		},
		"provider": {
			with(authFile, method, `"third_party"`, provider, `"bedrock"`), 0,
			[]string{"authMethod third_party", "apiProvider bedrock"},
		},
		"not logged in": {with(authFile, loggedIn, "false"), 0, []string{"authMethod oauth_token"}},
		"no JSON":       {"Login method: token\n", 0, []string{"Login method: token", "claude 2.1.358"}},
		"no output":     {"\n", 0, []string{"claude 2.1.358"}},
		"one folder":    {},
	}
	compared := testutil.CountCases(t, 9)
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			second := filepath.Join(testutil.TempDir(t), "second")
			tm := newTeam(t, "", memberSpec{name: dev}, memberSpec{name: lead, dir: second}, memberSpec{name: "x"})
			tm.check(os.MkdirAll(second, 0o750))
			folders := []string{tm.root, second}
			if name == "one folder" {
				tm = twoMembers(t)
				folders = []string{tm.root}
			}
			slices.Sort(folders)
			last := folders[len(folders)-1]
			tm.fake.answer = tm.loginAnswer(last, c.answer, c.code)
			err := tm.start(StartOptions{})
			calls := slices.DeleteFunc(slices.Clone(tm.fake.calls), func(f fakeCall) bool { return f.line != callAuth })
			if !slices.EqualFunc(calls, folders, func(f fakeCall, dir string) bool { return f.dir == dir }) {
				t.Errorf("asked %+v, want a call in each of %q", calls, folders)
			}
			if c.want == nil {
				tm.check(err)
				return
			}
			tm.failed(err, append(c.want, last)...)
			if tm.left() != "lock config" {
				t.Errorf("left %q after the calls %q, want only the lock and the config", tm.left(), tm.fake.lines())
			}
		})
	}
}

// TestStartSaysTokenNotChecked checks that a start that succeeds says what it
// does not know.
func TestStartSaysTokenNotChecked(t *testing.T) {
	t.Parallel()
	tm := twoMembers(t)
	tm.check(tm.start(StartOptions{}))
	hasParts(t, outName, tm.out.String(),
		"the token was not checked: a wrong or expired one shows at the first turn\n")
}

func TestStartRefusesLoginSettings(t *testing.T) {
	t.Parallel()
	in := func(name string) string { return `{"env":{"` + name + `":"` + marked + `"}}` }
	cases := map[string]struct{ file, content, want string }{
		"token in the project":    {projFile, in(authToken), authToken},
		"token in the local file": {localFile, in(authToken), authToken},
		"URL in the project":      {projFile, in(baseURL), baseURL},
		"URL in the local file":   {localFile, in(baseURL), baseURL},
		"the second member":       {"second/" + projFile, in(authToken), authToken},
		"empty value":             {projFile, `{"env":{"ANTHROPIC_AUTH_TOKEN":""}}`, ""},
		"no file":                 {},
		"no JSON":                 {projFile, "{" + authToken, ""},
	}
	compared := testutil.CountCases(t, 8)
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			second := filepath.Join(testutil.TempDir(t), "second")
			tm := newTeam(t, "", memberSpec{name: dev}, memberSpec{name: lead, dir: second})
			tm.check(os.MkdirAll(second, 0o750))
			file := filepath.Join(tm.root, c.file)
			if strings.HasPrefix(c.file, "second/") {
				file = filepath.Join(filepath.Dir(second), c.file)
			}
			if c.file != "" {
				tm.write(file, c.content)
			}
			err := tm.start(StartOptions{})
			if c.want == "" {
				tm.check(err)
				if len(tm.fake.lines()) == 0 {
					t.Error("no member started")
				}
				return
			}
			tm.refused(err, file, c.want)
			if strings.Contains(err.Error(), marked) {
				t.Errorf("the value is in the error: %v", err)
			}
		})
	}
}

// addFiles adds each file of the project to texts, by its path.
func (tm *team) addFiles(texts map[string]string) {
	tm.t.Helper()
	tm.check(filepath.WalkDir(tm.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		data, err := os.ReadFile(path) //nolint:gosec // a file of the test
		if err != nil {
			return fmt.Errorf("read a file of the project: %w", err)
		}
		texts[path] = string(data)
		return nil
	}))
	if len(texts) < 6 {
		tm.t.Errorf("found only %d texts", len(texts))
	}
}

// noToken checks that no text has a part of secret.
func noToken(t *testing.T, secret string, texts map[string]string) {
	t.Helper()
	const size = 5
	for where, text := range texts {
		for part := range slices.Chunk([]byte(secret), size) {
			if len(part) == size && strings.Contains(text, string(part)) {
				t.Errorf("%s has %q of the token:\n%s", where, part, text)
			}
		}
	}
}

// statusHidesToken checks that status prints no token of a member, for a caller
// whose variables include vars and no other token.
func (tm *team) statusHidesToken(vars []string) {
	tm.t.Helper()
	tm.host.Environ = append(without(tm.host.Environ, func(n string) bool { return n == varToken }), vars...)
	*tm.term(dev) = fakeTerm{
		Address: "t2", Name: dev, State: stateLive,
		Status: `{"app":"claude-code","state":"error","msg":"` + token + `"}`,
		Screen: "│ " + token[:9] + " │\n│ " + token[9:] + " is not valid, and look at it\n",
	}
	tm.check(tm.status())
	texts := map[string]string{outName: tm.out.String(), errName: tm.err.String()}
	noToken(tm.t, token, texts)
	hasParts(tm.t, outName, texts[outName], "msg: "+tokenMark, "│ "+tokenMark+" is not valid, and look at it\n")
}

// TestTokenNowhere checks that no part of the token is in an output or in a file
// of the project, wherever a program prints it.
func TestTokenNowhere(t *testing.T) {
	t.Parallel()
	leak := "<env>\n" + varToken + "=" + token + "\n"
	screen := func(text string) func(tm *team) {
		return func(tm *team) {
			tm.fake.ready = func(term *fakeTerm, _ string) {
				term.Status, term.Screen = `{"app":"claude-code","state":"error","msg":"`+token+`"}`, text
			}
		}
	}
	const other = "sk-ant-another-YXCVBNMLKJ_hgf-QWERTZUIOP" // a made-up token
	cases := map[string]struct {
		prepare func(tm *team)
		fails   bool
		stays   string // stays is a part of the leak that is in stderr.
	}{
		"success":      {func(*team) {}, false, ""},
		"server start": {func(tm *team) { tm.fake.answer = answers(callStart, "", leak, 1) }, true, ""},
		"run":          {func(tm *team) { tm.fake.answer = answers("hc run", leak, leak, 1) }, true, ""},
		"claude": {func(tm *team) {
			// The program has no token, but a token can come from another place.
			tm.fake.answer = answers(callVersion, leak, leak, 0)
		}, true, ""},
		"claude auth status": {func(tm *team) { tm.fake.answer = answers(callAuth, leak, leak, 0) }, true, ""},
		"screen":             {screen(leak), true, ""},
		"wrapped": {
			screen("│ token " + token[:5] + " │\n│ " + token[5:20] + " \n  │ " + token[20:] + "\n"), true, "",
		},
		"not the one of the caller": {
			screen("│ " + other[:9] + " │\n│ " + other[9:] + " is not valid, and look at it\n"), true,
			tokenMark + " is not valid, and look at it\n",
		},
	}
	compared := testutil.CountCases(t, 10)
	for name, vars := range map[string][]string{"status": {varToken + "=" + token}, "status with no token": nil} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			running(t).statusHidesToken(vars)
		})
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			tm := twoMembers(t)
			c.prepare(tm)
			err := tm.start(StartOptions{})
			if (err != nil) != c.fails {
				t.Fatalf("start = %v, want an error: %v", err, c.fails)
			}
			texts := map[string]string{outName: tm.out.String(), errName: tm.err.String(), stateError: fmt.Sprint(err)}
			if c.fails && !strings.Contains(texts[errName]+texts[stateError], tokenMark) {
				t.Errorf("no %s in %q", tokenMark, texts)
			}
			hasParts(t, errName, texts[errName], c.stays)
			tm.addFiles(texts)
			noToken(t, token, texts)
			noToken(t, other, texts)
			if tm.fake.state.Cores[coreName] != nil && value(tm.core().Env, varToken) != token {
				t.Error("the core has no token")
			}
		})
	}
}

func TestStartNamesUserConfig(t *testing.T) {
	t.Parallel()
	const home = "/home/u"
	cases := map[string]struct {
		vars []string
		want string // want is the folder that the core gets; "" is a refusal.
		bad  string // bad is in the refusal.
	}{
		"set":                 {[]string{varConfigDir + "=<there>"}, "<there>", ""},
		notSet:                {nil, home + "/.claude", ""},
		"empty":               {[]string{varConfigDir + "="}, home + "/.claude", ""},
		"missing on the disk": {[]string{varConfigDir + "=/none/claude"}, "/none/claude", ""},
		"relative":            {[]string{varConfigDir + "=claude"}, "", varConfigDir + `="claude" is relative`},
		"relative home":       {[]string{varHome + "=me"}, "", varHome + `="me" is relative`},
		"no home":             {[]string{varHome + "="}, "", varHome + " has no value"},
		"an earlier start":    {[]string{varConfigDir + "=/old/session", varUserConfig + "=/first"}, "/first", ""},
		"an earlier start, relative": {
			[]string{varConfigDir + "=/old/session", varUserConfig + "=first"},
			"",
			varUserConfig + `="first" is relative`,
		},
	}
	compared := testutil.CountCases(t, 9)
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			tm := twoMembers(t)
			there := t.TempDir()
			tm.host.Environ = without(tm.host.Environ, func(n string) bool { return n == varConfigDir })
			tm.set(varHome + "=" + home)
			for _, kv := range c.vars {
				tm.set(strings.ReplaceAll(kv, "<there>", there))
			}
			err := tm.start(StartOptions{})
			if c.want == "" {
				tm.refused(err, c.bad)
				return
			}
			tm.check(err)
			env := tm.core().Env
			if got, want := value(env, varUserConfig), strings.ReplaceAll(c.want, "<there>", there); got != want {
				t.Errorf("%s = %q, want %q", varUserConfig, got, want)
			}
			if got := value(env, varConfigDir); got != tm.configDir() {
				t.Errorf("%s = %q, want %q", varConfigDir, got, tm.configDir())
			}
		})
	}
}

func TestStartPrintsNoOtherValue(t *testing.T) {
	t.Parallel()
	tm := twoMembers(t)
	tm.fake.ready = func(term *fakeTerm, _ string) { term.State, term.Exit = stateFinished, 1 }
	err := tm.start(StartOptions{})
	tm.failed(err, "2 of 2 members")
	if strings.Contains(tm.out.String()+tm.err.String()+fmt.Sprint(err), marked) {
		t.Errorf("a value of the environment is in the output:\n%s%s%v", &tm.out, &tm.err, err)
	}
}

// oneRun checks that start called hc run one time, and nothing that writes into
// a terminal.
func (tm *team) oneRun() {
	tm.t.Helper()
	runs := 0
	for _, line := range tm.fake.lines() {
		switch {
		case strings.HasPrefix(line, "hc run"):
			runs++
		case strings.HasPrefix(line, "hc get"), strings.HasPrefix(line, "hc read"):
		case line == callStart, line == callVersion, line == callAuth:
		default:
			tm.t.Errorf("call %q", line)
		}
	}
	if runs != 1 {
		tm.t.Errorf("%d runs, want 1", runs)
	}
}

func TestStartReadsFirstMessage(t *testing.T) {
	t.Parallel()
	const sent, idle, done = `{"sent":true}`, "screen-idle.txt", "screen-done.txt"
	cases := map[string]struct {
		first, status, screen string
		want                  string // want is in stderr; "" is ready.
	}{
		stateIdle:        {sent, statusIdle, recorded(idle), ""},
		stateWorking:     {sent, statusWorking, recorded(done), ""},
		stateDone:        {sent, statusDone, recorded(done), ""},
		"no footer":      {sent, statusDone, noMode, notInTime},
		"auto mode only": {sent, statusDone, noMode + "auto mode only\n", notInTime},
		"not sent": {
			`{"sent":false,"reason":"a dialog"}`, statusIdle, settledScreen,
			"the task was not sent: a dialog",
		},
		"no field": {"", statusIdle, settledScreen, "first_message.sent"},
	}
	compared := testutil.CountCases(t, 7)
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			synctest.Test(t, func(t *testing.T) {
				tm := newTeam(t, "", memberSpec{name: dev})
				tm.fake.ready = func(term *fakeTerm, _ string) {
					term.FirstMessage, term.Status, term.Screen = c.first, c.status, c.screen
				}
				err := tm.startTask("the task")
				tm.oneRun()
				if c.want == "" {
					tm.check(err)
					hasParts(t, outName, tm.out.String(), "ready "+dev)
					return
				}
				tm.failed(err, "1 of 1 members")
				hasParts(t, errName, tm.err.String(), dev, c.want, "the screen")
				if name == "no field" {
					hasParts(t, errName, tm.err.String(), "0.1.23")
				}
			})
		})
	}
}

func TestStartGivesTaskToHub(t *testing.T) {
	t.Parallel()
	const text = "- Read the plan.\nThen begin.\n"
	runs := func(tm *team) []string {
		return slices.DeleteFunc(tm.fake.lines(), func(l string) bool { return !strings.HasPrefix(l, "hc run") })
	}
	compared := testutil.CountCases(t, 3)
	t.Run(keyHub, func(t *testing.T) {
		t.Parallel()
		defer compared()
		for _, task := range []string{"", text} {
			tm := newTeam(t, lead, memberSpec{name: dev}, memberSpec{name: lead}, memberSpec{name: reviewer})
			if task == "" {
				tm.check(tm.start(StartOptions{}))
			} else {
				tm.check(tm.startTask(task))
			}
			got := runs(tm)
			if len(got) != 3 {
				t.Fatalf("runs %q, want 3", got)
			}
			end := " " + lead
			if task != "" {
				end += " " + task
			}
			if !strings.HasSuffix(got[0], " "+dev) || !strings.HasSuffix(got[1], " reviewer") ||
				!strings.HasSuffix(got[2], end) {
				t.Errorf("runs %q, want %s, reviewer and then %s, only it with the text %q", got, dev, lead, task)
			}
		}
	})
	t.Run("one member", func(t *testing.T) {
		t.Parallel()
		defer compared()
		tm := newTeam(t, "", memberSpec{name: dev})
		tm.check(tm.startTask(text))
		if got := runs(tm); len(got) != 1 || !strings.HasSuffix(got[0], " "+dev+" "+text) {
			t.Errorf("runs %q, want the text", got)
		}
	})
	t.Run("no hub", func(t *testing.T) {
		t.Parallel()
		defer compared()
		tm := newTeam(t, "", memberSpec{name: dev}, memberSpec{name: lead})
		tm.refused(tm.startTask(text), "messages.hub")
	})
}

// memberState is what hc shows of a member, and what start says to it.
type memberState struct {
	mode, state, status, screen string
	task, unsent                bool   // task gives it a task, and unsent one that does not arrive.
	exit, get                   int    // get is an exit code of hc get, or 0.
	want                        string // want is in stderr; "" is ready.
	// later returns the screen for the time since the start; nil is screen.
	later func(time.Duration) string
	read  int           // read is the exit code of hc read with later.
	run   time.Duration // run is the time that hc run takes.
	// change changes the terminal at each hc get, by the time since the start,
	// and returns the exit code of a hc get that fails, or 0. nil changes nothing.
	change func(t *fakeTerm, since time.Duration) int
	after  time.Duration // after is the time of the end; 0 is at once.
}

// show puts the state into the answers of the fake.
func (c *memberState) show(tm *team) {
	tm.fake.ready = func(term *fakeTerm, _ string) {
		time.Sleep(c.run)
		term.Status, term.Screen, term.Exit = c.status, c.screen, c.exit
		if c.state != "" {
			term.State = c.state
		}
		if c.unsent {
			term.FirstMessage = `{"sent":false,"reason":"busy"}`
		}
	}
	if c.get != 0 {
		tm.fake.answer = answers("hc get", "", `{"error":{"kind":"not_found"}}`, c.get)
		return
	}
	start := time.Now()
	tm.fake.answer = func(line string, p *program) (int, bool) {
		since := time.Since(start)
		if c.change != nil && strings.HasPrefix(line, "hc get") {
			code := c.change(tm.term(dev), since)
			return code, code != 0
		}
		if c.later == nil || !strings.HasPrefix(line, "hc read") {
			return 0, false
		}
		sayf(p.stdout, "%s", c.later(since))
		return c.read, true
	}
}

// check starts a member in the state c.
func (c *memberState) check(t *testing.T) {
	t.Helper()
	tm := newTeam(t, "", memberSpec{name: dev, mode: c.mode})
	c.show(tm)
	began := time.Now()
	var err error
	if c.task || c.unsent {
		err = tm.startTask("x")
	} else {
		err = tm.start(StartOptions{})
	}
	tm.oneRun()
	if took := time.Since(began); took < c.after || took > c.after+readyPoll {
		t.Errorf("start took %v, want %v", took, c.after)
	}
	if c.want == "" {
		tm.check(err)
		hasParts(t, outName, tm.out.String(), "ready "+dev)
		return
	}
	tm.failed(err, "1 of 1 members")
	hasParts(t, errName, tm.err.String(), dev, c.want, c.screen, coreName+" runs", "agent-team stop")
	if strings.Contains(tm.out.String(), "ready "+dev) {
		t.Errorf("stdout says ready:\n%s", &tm.out)
	}
}

// TestStartPrintsEqualScreensOnce checks that members that stop at the same
// screen for the same reason share one text.
func TestStartPrintsEqualScreensOnce(t *testing.T) {
	t.Parallel()
	tm := newTeam(t, "", memberSpec{name: "a"}, memberSpec{name: "b"}, memberSpec{name: "c"}, memberSpec{name: "d"},
		memberSpec{name: "e"})
	const first, second = "Choose the text style\n", "Another dialog\n"
	tm.fake.ready = func(term *fakeTerm, _ string) {
		term.Status, term.Screen = statusTrust, first
		switch term.Name {
		case "b":
			term.Screen = second
		case "c":
			term.Screen = "Choose the text style  \n\n"
		case "e":
			term.Status = statusError
		default:
		}
	}
	tm.failed(tm.start(StartOptions{}), "5 of 5 members are not ready")
	const dialog = " not ready: it shows a dialog\nstatus: " + statusTrust + "\n"
	want := "a, c, d are" + dialog + first + "b is" + dialog + second +
		"e is not ready: it reports an error\nstatus: " + statusError + "\n" + first + "the core "
	if got := tm.err.String(); !strings.HasPrefix(got, want) {
		t.Errorf("stderr:\n%s\nwant first:\n%s", got, want)
	}
}

// TestMemberStates checks each state of a member, and that start presses no key.
func TestMemberStates(t *testing.T) {
	t.Parallel()
	const dialog = "it shows a dialog\nstatus: " + statusTrust
	const reported = "it reports an error\nstatus: " + statusError
	const noWords = `it is idle, and its screen does not say "auto mode on". ` +
		"Is this a new version of Claude Code (2.1.358)?\nstatus: " + statusIdle
	// The banner of Claude Code moves, and the words stand in the last line.
	banner := func(d time.Duration) string { return fmt.Sprintf("banner %d\n%s", d.Milliseconds(), noMode) }
	cases := map[string]*memberState{
		"starting":              {status: statusNull, screen: noMode, want: notInTime},
		"ready":                 {status: statusIdle, screen: settledScreen, after: 1500 * time.Millisecond},
		"ready with a task":     {task: true, status: statusWorking, screen: settledScreen},
		"task not sent":         {unsent: true, status: statusIdle, screen: settledScreen, want: "not sent"},
		"dialog":                {status: statusTrust, screen: noMode, want: dialog},
		"dialog with no status": {mode: manual, status: statusNull, screen: noMode, want: notInTime},
		stateError:              {status: statusError, screen: settledScreen, want: reported},
		"ended": {
			state: stateFinished, exit: 3, status: statusNull, screen: noMode, want: "exit code 3",
		},
		wordGone:          {get: 3, status: statusIdle, want: "its terminal is gone"},
		"auto, no footer": {status: statusIdle, later: banner, want: noWords, after: 10 * time.Second},
		"auto, only": {
			status: statusIdle, screen: noMode + "auto mode only", want: noWords, after: 10 * time.Second,
		},
		"auto, an empty screen": {status: statusIdle, want: noWords, after: 10 * time.Second},
		"auto, a last line that changes": {
			status: statusIdle, want: notInTime, after: readyLimit,
			later: func(d time.Duration) string {
				return fmt.Sprintf("%s\nworks for %d s\n\n", noMode, int(d.Seconds()))
			},
		},
		"auto, late footer": {
			status: statusIdle, after: 9 * time.Second,
			later: func(d time.Duration) string {
				if d < 9*time.Second {
					return noMode
				}
				return settledScreen
			},
		},
		"manual, without footer": {mode: manual, status: statusIdle, screen: noMode, after: stillTime},
	}
	compared := testutil.CountCases(t, 15)
	runStates(t, compared, cases)
}

const (
	noMode        = "the screen\n" // noMode is a screen with no words of the mode.
	settledScreen = noMode + footer
)

// movingScreen is a screen that moves at each look above the words of the mode.
func movingScreen(d time.Duration) string {
	return fmt.Sprintf("snow %d\n%s", d.Milliseconds(), settledScreen)
}

// turn is a new status of a member from the time at on.
type turn struct {
	at     time.Duration
	status string
}

// turns gives a member the status of each of steps that is due, in their order.
func turns(steps ...turn) func(*fakeTerm, time.Duration) int {
	return func(t *fakeTerm, since time.Duration) int {
		for _, s := range steps {
			if since >= s.at {
				t.Status = s.status
			}
		}
		return 0
	}
}

// TestMemberSettles checks when an idle member is ready: its screen stands
// still, or its terminal is old enough. hc can refuse a message before that.
func TestMemberSettles(t *testing.T) {
	t.Parallel()
	// until stands still from the time from up to the time to, and moves else.
	until := func(from, to time.Duration) func(time.Duration) string {
		return func(d time.Duration) string {
			if d >= from && d < to {
				return settledScreen
			}
			return movingScreen(d)
		}
	}
	const idle = statusIdle
	cases := map[string]*memberState{
		"never still":                {status: idle, later: movingScreen, after: 6 * time.Second},
		"manual, never still":        {mode: manual, status: idle, later: movingScreen, after: settledAge},
		"still for 1.1 s, then snow": {status: idle, later: until(0, 1100*time.Millisecond), after: settledAge},
		"snow for 2 s, then still": {
			status: idle, later: until(2*time.Second, time.Hour), after: 2*time.Second + stillTime,
		},
		"the words go away for 1 s": {
			status: idle, after: 2*time.Second + stillTime,
			later: func(d time.Duration) string {
				if d >= time.Second && d < 2*time.Second {
					return noMode
				}
				return settledScreen
			},
		},
		"only blanks at the ends change": {
			status: idle, after: stillTime,
			later: func(d time.Duration) string {
				return settledScreen + strings.Repeat(" ", int(d/readyPoll)%2) + "\n"
			},
		},
		"manual, an empty screen": {mode: manual, status: idle, screen: " \n\n", after: settledAge},
		"manual, a screen that hc did not give": {
			mode: manual, status: idle, later: func(time.Duration) string { return noMode }, read: 1, after: settledAge,
		},
		"idle after 7 s": {
			status: statusNull, later: movingScreen, change: turns(turn{7 * time.Second, idle}), after: 7 * time.Second,
		},
		"the age begins when hc run came back": {
			run: 3 * time.Second, status: idle, later: movingScreen, after: 3*time.Second + settledAge,
		},
		"a dialog in the wait": {
			status: idle, later: movingScreen, screen: noMode, change: turns(turn{time.Second, statusTrust}),
			after: time.Second, want: saysDialog,
		},
		"an end in the wait": {
			status: idle, later: movingScreen, screen: noMode, after: time.Second, want: "exit code 3",
			change: func(t *fakeTerm, since time.Duration) int {
				if since >= time.Second {
					t.State, t.Exit = stateFinished, 3
				}
				return 0
			},
		},
		"no words, and no status for 4 s": {
			status: idle, screen: noMode, after: 18 * time.Second, want: "does not say",
			change: turns(turn{4 * time.Second, statusNull}, turn{8 * time.Second, idle}),
		},
	}
	compared := testutil.CountCases(t, 13)
	runStates(t, compared, cases)
}

// TestMemberWorks checks a member that works. One with a task has its message
// and is ready at once. Another one can get a message while start waits, and
// still has to settle.
func TestMemberWorks(t *testing.T) {
	t.Parallel()
	const idle = statusIdle
	cases := map[string]*memberState{
		"a message in the wait": {
			status: idle, later: movingScreen, change: turns(turn{time.Second, statusWorking}), after: settledAge,
		},
		"a message in the wait, and its turn ends": {
			status: idle, later: movingScreen, after: settledAge,
			change: turns(turn{time.Second, statusWorking}, turn{4 * time.Second, statusDone}),
		},
		"no words, and work for 4 s": {
			status: idle, screen: noMode, after: 18 * time.Second, want: "does not say",
			change: turns(turn{4 * time.Second, statusWorking}, turn{8 * time.Second, idle}),
		},
		"a task, never still":         {task: true, status: statusWorking, later: movingScreen},
		"a task that is done, snow":   {task: true, status: statusDone, later: movingScreen},
		"a task, manual, never still": {task: true, mode: manual, status: idle, later: movingScreen},
	}
	compared := testutil.CountCases(t, 6)
	runStates(t, compared, cases)
}

// TestMemberTurns crosses each state of a member with no task with each next one
// in the wait. The first state lasts 1 second and the next one 2 seconds. Then the
// member is idle. Time counts for the still screen only while the member is idle,
// works or is done.
func TestMemberTurns(t *testing.T) {
	t.Parallel()
	states := []struct {
		name, status string
		counts       bool
	}{
		{stateIdle, statusIdle, true},
		{stateWorking, statusWorking, true},
		{stateDone, statusDone, true},
		{"not known", statusNull, false},
		{"another program", `{"app":"other","state":"idle"}`, false},
		{"a status of another form", `"idle"`, false},
		{"hc get fails", "", false},
	}
	cases := map[string]*memberState{}
	for _, first := range states {
		for _, next := range states {
			after := 4500 * time.Millisecond // idle since 3 seconds
			switch {
			case first.counts && next.counts:
				after = 1500 * time.Millisecond
			case next.counts:
				after = 2500 * time.Millisecond
			default:
			}
			change := func(term *fakeTerm, since time.Duration) int {
				term.Status = statusIdle
				if since < time.Second {
					term.Status = first.status
				} else if since < 3*time.Second {
					term.Status = next.status
				}
				if term.Status == "" {
					return 1
				}
				return 0
			}
			name := first.name + ", then " + next.name
			cases[name+", still"] = &memberState{screen: settledScreen, change: change, after: after}
			cases[name+", moves"] = &memberState{later: movingScreen, change: change, after: 6 * time.Second}
		}
	}
	compared := testutil.CountCases(t, 98)
	runStates(t, compared, cases)
}

// runStates checks each state of cases in a bubble of its own.
func runStates(t *testing.T, compared func(), cases map[string]*memberState) {
	t.Helper()
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			synctest.Test(t, func(t *testing.T) {
				if c.want == notInTime {
					c.after = readyLimit
				}
				c.check(t)
			})
		})
	}
}

// TestMembersSettleTogether checks that a member whose screen moves again while
// start waits for another member is not ready by its earlier still screen.
func TestMembersSettleTogether(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		tm := newTeam(t, "", memberSpec{name: dev}, memberSpec{name: lead})
		tm.fake.ready = func(term *fakeTerm, _ string) { term.Status, term.Screen = statusNull, settledScreen }
		began := time.Now()
		tm.fake.answer = func(line string, p *program) (int, bool) {
			since := time.Since(began)
			if !strings.HasPrefix(line, "hc get") && !strings.HasPrefix(line, "hc read") {
				return 0, false
			}
			tm.term(dev).Status = statusIdle
			if since >= 2500*time.Millisecond {
				tm.term(lead).Status = statusIdle
			}
			if since < 2*time.Second || line != "hc read --lines 0 "+tm.term(dev).Address {
				return 0, false
			}
			sayf(p.stdout, "%s", movingScreen(since))
			return 0, true
		}
		tm.check(tm.start(StartOptions{}))
		if took := time.Since(began); took < settledAge || took > settledAge+readyPoll {
			t.Errorf("start took %v, want %v", took, settledAge)
		}
		if !strings.Contains(tm.out.String(), "ready "+dev+"\nready "+lead) {
			t.Errorf("stdout:\n%s", &tm.out)
		}
	})
}

// TestReadyMemberFails checks a member that was ready and can get no message any
// more while start waits for another one: start fails with its reason, also when
// the member is older than the age that makes it ready.
func TestReadyMemberFails(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 4)
	for reason, change := range map[string]func(tm *team) int{
		saysDialog:             func(tm *team) int { tm.term(dev).Status = statusTrust; return 0 },
		"its terminal is gone": func(*team) int { return exitNotFound },
	} {
		for _, at := range []time.Duration{3 * time.Second, 7 * time.Second} {
			t.Run(fmt.Sprintf("%s after %v", reason, at), func(t *testing.T) {
				t.Parallel()
				defer compared()
				synctest.Test(t, func(t *testing.T) { failLater(t, reason, at, change) })
			})
		}
	}
}

// failLater changes the developer at the time at, when it is ready. The lead is
// idle 2 seconds later. change returns the exit code of hc get, or 0 for the
// answer of the fake.
func failLater(t *testing.T, reason string, at time.Duration, change func(tm *team) int) {
	t.Helper()
	tm := newTeam(t, "", memberSpec{name: dev}, memberSpec{name: lead})
	began := time.Now()
	tm.fake.answer = func(line string, _ *program) (int, bool) {
		since := time.Since(began)
		if line == getSecond {
			turns(turn{0, statusNull}, turn{at + 2*time.Second, statusIdle})(tm.term(lead), since)
		}
		if line != getFirst || since < at {
			return 0, false
		}
		code := change(tm)
		return code, code != 0
	}
	tm.failed(tm.start(StartOptions{}), "1 of 2 members")
	hasParts(t, errName, tm.err.String(), dev+" is not ready: "+reason+"\n")
	hasParts(t, outName, tm.out.String(), "ready "+lead+"\n")
	if strings.Contains(tm.out.String(), "ready "+dev) {
		t.Errorf("stdout:\n%s", &tm.out)
	}
}

// TestReadyMemberAtTheEnd checks the end of the wait in each call of hc of a
// round: a member that was ready stays ready, and only the other one gets the
// reason. The wait ends before and after the age that makes a member ready.
func TestReadyMemberAtTheEnd(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 12)
	for _, call := range []string{getFirst, "hc read --lines 0 t1", getSecond} {
		for _, reason := range []string{notInTime, "interrupted"} {
			for _, at := range []time.Duration{3 * time.Second, 7 * time.Second} {
				t.Run(fmt.Sprintf("%s, %s, after %v", call, reason, at), func(t *testing.T) {
					t.Parallel()
					defer compared()
					synctest.Test(t, func(t *testing.T) { cutWait(t, call, reason, at) })
				})
			}
		}
	}
}

// cutWait ends the wait in the first call from the time at on, by the limit or by
// ctrl+c. The developer is ready then, and the lead is not.
func cutWait(t *testing.T, call, reason string, at time.Duration) {
	t.Helper()
	tm := newTeam(t, "", memberSpec{name: dev}, memberSpec{name: lead})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	tm.fake.ready = func(term *fakeTerm, _ string) {
		if term.Name == lead {
			term.Status = statusNull
		}
	}
	began, ended := time.Now(), false
	tm.fake.answer = func(line string, _ *program) (int, bool) {
		if line != call || time.Since(began) < at {
			return 0, false
		}
		ended = true
		if reason == notInTime {
			time.Sleep(readyLimit) // The call lasts until the limit ends it.
		} else {
			cancel()
		}
		return 1, true
	}
	tm.failed(tm.host.Start(ctx, tm.dir, StartOptions{}), "1 of 2 members")
	hasParts(t, outName, tm.out.String(), "ready "+dev+"\n")
	hasParts(t, errName, tm.err.String(), lead+" is not ready: "+reason)
	if !ended {
		t.Error("the wait did not end in the call")
	}
}

// TestHubEndsItsTurn checks a hub with a task whose turn ends while start waits
// for another member.
func TestHubEndsItsTurn(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		tm := twoMembers(t)
		began := time.Now()
		looks := map[string]int{}
		tm.fake.answer = func(line string, _ *program) (int, bool) {
			if strings.HasPrefix(line, "hc get") {
				turns(turn{0, statusWorking}, turn{2 * time.Second, statusDone})(tm.term(dev), time.Since(began))
				turns(turn{0, statusNull}, turn{4 * time.Second, statusIdle})(tm.term(lead), time.Since(began))
				looks[tm.term(dev).Status]++
			}
			return 0, false
		}
		tm.check(tm.startTask("x"))
		hasParts(t, outName, tm.out.String(), "ready "+lead+"\n", "ready "+dev+"\n")
		if took := time.Since(began); took != 4*time.Second+stillTime {
			t.Errorf("start took %v", took)
		}
		if looks[statusWorking] == 0 || looks[statusDone] == 0 {
			t.Errorf("looks %v, want some at each status of the hub", looks)
		}
	})
}

// act is one thing that a member does in the wait, from one time after its first
// idle to another one.
type act struct {
	kind     actKind
	from, to time.Duration
}

func (a act) String() string { return fmt.Sprintf("%s %v to %v", a.kind, a.from, a.to) }

type actKind string

const (
	actNothing actKind = "nothing"
	actMoves   actKind = "an animation"
	actWorks   actKind = "a message"
	actGap     actKind = "no status"
	actFails   actKind = "hc get fails"
	actWords   actKind = "no words of the mode"
	actDialog  actKind = "a dialog"
	actEnds    actKind = "an end"
)

// acts returns each thing that a member does in TestMembersMeet.
func acts() []act {
	const forever = time.Hour
	all := []act{{kind: actNothing}}
	for from := 500 * time.Millisecond; from <= 4*time.Second; from += 500 * time.Millisecond {
		all = append(all, act{actMoves, from, forever})
	}
	for _, from := range []time.Duration{500 * time.Millisecond, 2 * time.Second} {
		for _, kind := range []actKind{actMoves, actWorks, actGap, actFails, actWords} {
			all = append(all, act{kind, from, from + 2*time.Second})
		}
		for _, kind := range []actKind{actDialog, actEnds} {
			all = append(all, act{kind, from, forever})
		}
	}
	return all
}

// actor is a member that gets idle at the age idle and then does act.
type actor struct {
	act

	name string
	idle time.Duration
}

// doing returns what the member does at this age.
func (a *actor) doing(age time.Duration) actKind {
	if age >= a.idle+a.from && age < a.idle+a.to {
		return a.kind
	}
	return actNothing
}

// reason tells why the member can get no message at this age, or "".
func (a *actor) reason(age time.Duration) string {
	kind := a.doing(age)
	if kind == actDialog {
		return saysDialog
	}
	if kind == actEnds {
		return "its program ended: exit code 3"
	}
	return ""
}

// changed returns the age at which the output changed last, up to age.
func (a *actor) changed(age time.Duration) time.Duration {
	begin, end := a.idle+a.from, a.idle+a.to
	switch {
	case age < a.idle:
		return age
	case age < begin || a.kind == actGap || a.kind == actFails:
		return a.idle
	case age >= end:
		return end
	case a.kind == actMoves || a.kind == actWorks:
		return age
	default:
		return begin
	}
}

// accepts is a model of an hc send that begins at this age. It types when the
// output was quiet for 1 second or the terminal is 10 seconds old, and refuses
// after 5 seconds. This is the inference of the record in
// docs/10-research/50-start-stop-probes.md, and no fact about hc. The numbers are
// no constants of start, so that the rule of start does not judge itself.
func (a *actor) accepts(age time.Duration) bool {
	for end := age + 5*time.Second; age <= end; age += 50 * time.Millisecond {
		if a.reason(age) != "" {
			return false
		}
		if age-a.changed(age) >= time.Second || age >= 10*time.Second {
			return true
		}
	}
	return false
}

// get puts the state at this age into t, and returns the exit code of a hc get
// that fails, or 0.
func (a *actor) get(t *fakeTerm, age time.Duration) int {
	t.Status = statusNull
	switch kind := a.doing(age); {
	case kind == actFails:
		return 1
	case kind == actEnds:
		t.State, t.Exit = stateFinished, 3
	case age < a.idle, kind == actGap:
	case kind == actDialog:
		t.Status = statusTrust
	case kind == actWorks:
		t.Status = statusWorking
	case a.kind == actWorks && age >= a.idle+a.to:
		t.Status = statusDone
	default:
		t.Status = statusIdle
	}
	return 0
}

// screen returns the screen at this age. Each change of the output shows.
func (a *actor) screen(age time.Duration) string {
	text := fmt.Sprintf("%s, changed at %v\n", a.name, a.changed(age))
	if a.doing(age) != actWords {
		text += footer
	}
	return text
}

// TestMembersMeet crosses what two members do in the wait of one start, and when
// each one gets idle. Each member that start calls ready accepts a message by the
// model of accepts, and start names each other one with its reason. The calls of
// hc take no time here, so nothing happens between the last look and the message.
func TestMembersMeet(t *testing.T) {
	t.Parallel()
	const early, soon, late = time.Second, 2100 * time.Millisecond, 3500 * time.Millisecond
	idles := [][2]time.Duration{{early, early}, {early, soon}, {soon, early}, {early, late}, {late, early}}
	compared := testutil.CountCases(t, 2645)
	accepted := testutil.CountCases(t, 4510)
	named := testutil.CountCases(t, 780)
	for _, first := range acts() {
		for _, second := range acts() {
			for _, idle := range idles {
				pair := []*actor{{first, dev, idle[0]}, {second, lead, idle[1]}}
				t.Run(fmt.Sprintf("idle %v, %v; idle %v, %v", idle[0], first, idle[1], second), func(t *testing.T) {
					t.Parallel()
					defer compared()
					synctest.Test(t, func(t *testing.T) { meet(t, pair, accepted, named) })
				})
			}
		}
	}
}

// meet starts a team of pair. It calls accepted for each member that accepts a
// message after the start, and named for each one that start names with the
// right reason.
func meet(t *testing.T, pair []*actor, accepted, named func()) {
	t.Helper()
	tm := newTeam(t, "", memberSpec{name: pair[0].name}, memberSpec{name: pair[1].name})
	began := time.Now()
	tm.fake.answer = func(line string, _ *program) (int, bool) {
		for i, a := range pair {
			switch line {
			case fmt.Sprintf("hc get --json t%d", i+1):
				code := a.get(tm.term(a.name), time.Since(began))
				return code, code != 0
			case fmt.Sprintf("hc read --lines 0 t%d", i+1):
				tm.term(a.name).Screen = a.screen(time.Since(began))
			default:
			}
		}
		return 0, false
	}
	err := tm.start(StartOptions{})
	took := time.Since(began)
	// The last act ends at an age of 7.5 seconds, and each member is old enough then.
	if took > 7750*time.Millisecond {
		t.Errorf("start took %v", took)
	}
	fails := false
	for _, a := range pair {
		ready := strings.Contains(tm.out.String(), "ready "+a.name+"\n")
		reason := a.reason(took)
		fails = fails || reason != ""
		switch {
		case ready != (reason == ""):
			t.Errorf("%s is ready after %v: %v, want the reason %q", a.name, took, ready, reason)
		case ready && a.accepts(took):
			accepted()
		case ready:
			t.Errorf("%s is ready after %v, and refuses a message", a.name, took)
		case strings.Contains(tm.err.String(), a.name+" is not ready: "+reason+"\n"):
			named()
		default:
			t.Errorf("stderr does not say of %s %q:\n%s", a.name, reason, &tm.err)
		}
	}
	if (err != nil) != fails {
		t.Errorf("start = %v, want an error: %v", err, fails)
	}
}

// TestStartRefuses checks each state of the core in which start does not go on.
func TestStartRefuses(t *testing.T) {
	t.Parallel()
	const pid = 77
	cases := map[string]struct {
		prepare func(tm *team)
		want    []string
	}{
		"ours": {func(tm *team) {
			tm.addCore(pid, roleServe, coreName, tm.configHome())
		}, []string{
			"the team runs already", "77", "attach (ctrl+\\ detaches): agent-team hc '", " -- attach " + dev,
			"stop: agent-team stop '",
		}},
		"name taken": {func(tm *team) {
			tm.addCore(pid, roleServe, coreName, otherConfig)
		}, []string{coreName, "77", "/other/config"}},
		"name taken by a holder": {func(tm *team) {
			tm.addCore(pid, roleHold, coreName, otherConfig)
		}, []string{coreName, "77", "/other/config"}},
		"other name": {func(tm *team) {
			tm.addCore(pid, roleServe, "by-hand", tm.configHome())
		}, []string{"by-hand", "77"}},
		"holder only": {func(tm *team) {
			tm.addCore(pid, roleHold, coreName, tm.configHome())
		}, []string{"holder", "77"}},
		noRead: {func(tm *team) { tm.unreadable(pid) }, []string{"cannot read", "77"}},
	}
	compared := testutil.CountCases(t, 7)
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			tm := twoMembers(t)
			c.prepare(tm)
			tm.failed(tm.start(StartOptions{}), c.want...)
			if tm.left() != hasLock || len(tm.fake.lines()) > 0 {
				t.Errorf("left %q after the calls %q, want only the lock", tm.left(), tm.fake.lines())
			}
		})
	}
	t.Run("the cores of others", func(t *testing.T) {
		t.Parallel()
		defer compared()
		tm := twoMembers(t)
		tm.process(70, progCore, roleServe, "PATH=/bin")
		tm.addCore(71, roleServe, "other", otherConfig)
		tm.process(72, "vim", roleServe, "HC_SESSION="+coreName, "XDG_CONFIG_HOME="+tm.configHome())
		tm.process(73, progCore, "connect", "HC_SESSION="+coreName, "XDG_CONFIG_HOME="+tm.configHome())
		tm.check(tm.start(StartOptions{}))
		if len(tm.fake.lines()) == 0 {
			t.Error("no member started")
		}
	})
}

// unreadable adds a herdr-core process of this user whose environment cannot
// be read: the file is a folder, so that also root cannot read it.
func (tm *team) unreadable(pid int) {
	tm.t.Helper()
	dir := filepath.Join(tm.host.Proc, strconv.Itoa(pid))
	tm.write(filepath.Join(dir, "cmdline"), "/usr/bin/"+progCore+"\x00"+roleServe+"\x00")
	tm.write(filepath.Join(dir, "status"), fmt.Sprintf("Name:\therdr-core\nUid:\t%d\t0\t0\t0\n", os.Getuid()))
	tm.check(os.MkdirAll(filepath.Join(dir, "environ"), 0o750))
}

// TestStartChecksTask checks the task file, before anything starts.
func TestStartChecksTask(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 4)
	for name, c := range map[string]struct {
		size int
		text string
		want string
	}{
		"blank":     {1, " \n", "is empty"},
		"too large": {100<<10 + 1, "x", "larger than 100 KiB"},
		"missing":   {0, "", "no such file"},
		"largest":   {100 << 10, "x", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			tm := twoMembers(t)
			var err error
			if c.size == 0 {
				err = tm.start(StartOptions{TaskFile: filepath.Join(t.TempDir(), "none")})
			} else {
				err = tm.startTask(strings.Repeat(c.text, c.size))
			}
			if c.want == "" {
				tm.check(err)
				return
			}
			tm.refused(err, c.want)
		})
	}
}

// TestStartFailsAtEachStep compares what is there after a failure in each step.
func TestStartFailsAtEachStep(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		prepare func(tm *team)
		want    string // want is in the error.
		left    string
	}{
		"1, hc is missing": {
			func(tm *team) { tm.check(os.Remove(filepath.Join(value(tm.host.Environ, varPath), progHC))) },
			"hc is not on the PATH", "",
		},
		"1, claude is missing": {
			func(tm *team) { tm.check(os.Remove(filepath.Join(value(tm.host.Environ, varPath), progClaude))) },
			"claude is not on the PATH", "",
		},
		"2, the core runs": {func(tm *team) {
			tm.addCore(7, roleServe, coreName, tm.configHome())
		}, "runs already", hasLock},
		"3, a broken claude": {(*team).brokenClaude, callVersion, hasLock},
		"3, the config":      {func(tm *team) { tm.fake.answer = answers("claude", "", "x", 1) }, callVersion, hasLock},
		"3, the record": {
			func(tm *team) { tm.check(os.MkdirAll(filepath.Join(tm.dir, "run.json", "x"), 0o750)) },
			"run.json", hasRecord,
		},
		"4, the core": {
			func(tm *team) { tm.fake.answer = answers(callStart, "", "no core\n", 1) }, "no core", hasRecord,
		},
		"5, the first member": {
			func(tm *team) { tm.fake.answer = answers("hc run", "", "no member\n", 1) },
			"2 of 2 members", hasRecord + " core 0",
		},
		"5, the second member": {
			func(tm *team) { tm.fake.answer = answers("hc run --bg --name "+dev, "", "no member\n", 1) },
			"2 of 2 members", hasRecord + " core 1",
		},
		"6, a member": {func(tm *team) {
			tm.fake.ready = func(term *fakeTerm, _ string) {
				if term.Name == lead {
					term.State = stateFinished
				}
			}
		}, "1 of 2 members", hasRecord + " core 2"},
	}
	compared := testutil.CountCases(t, 10)
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			tm := twoMembers(t)
			c.prepare(tm)
			tm.failed(tm.start(StartOptions{}), c.want)
			if got := tm.left(); got != c.left {
				t.Errorf("left %q, want %q", got, c.left)
			}
			if core := strings.Contains(c.left, "core"); core != strings.Contains(tm.err.String(), "agent-team stop") {
				t.Errorf("a core runs: %v, but stderr is\n%s", core, &tm.err)
			}
		})
	}
}

// brokenClaude puts a claude whose interpreter is gone before the one that can run on
// the PATH. A run of the first one is a real one.
func (tm *team) brokenClaude() {
	tm.t.Helper()
	dir := tm.t.TempDir()
	broken := filepath.Join(dir, progClaude)
	tm.check(os.WriteFile(broken, []byte("#!/gone\n"), 0o700)) //nolint:gosec // G306: a program
	path := dir + string(filepath.ListSeparator) + value(tm.host.Environ, varPath)
	tm.host.Environ = append(slices.Clone(tm.host.Environ), entry(varPath, path))
	tm.host.run = func(ctx context.Context, p *program) (int, error) {
		if p.path == broken {
			return runProgram(ctx, p)
		}
		return tm.fake.run(ctx, p)
	}
}

// TestStartExitCodeOfRun checks that an output with an address is a start with
// any exit code.
func TestStartExitCodeOfRun(t *testing.T) {
	t.Parallel()
	tm := newTeam(t, "", memberSpec{name: dev})
	fakeRun := tm.fake.run
	tm.host.run = func(ctx context.Context, p *program) (int, error) {
		code, err := fakeRun(ctx, p)
		if len(p.args) > 0 && p.args[0] == cmdRun {
			code = 9
		}
		return code, err
	}
	tm.check(tm.start(StartOptions{}))
	hasParts(t, outName, tm.out.String(), "ready "+dev)
}

func TestStartReadsServerStart(t *testing.T) {
	t.Parallel()
	const long = "a-prefix-that-makes-the-name-of-the-core-longer-than-a-socket-path-"
	compared := testutil.CountCases(t, 4)
	for name, c := range map[string]struct {
		prefix, output string
		want           []string
	}{
		"live terminals": {
			"", with("server-start-again.json", "pid", "1001"),
			[]string{
				"1 terminals of an earlier start of this session came back", "Stop the team and build a new session",
			},
		},
		"another core": {"", with("server-start.json", "pid", "555"), []string{"555"}},
		"no pid":       {"", `{"live":0,"version":"0.9"}`, []string{"pid", "0.9"}},
		"long name":    {long, "", []string{"is too long here", "--hc-prefix", "--id"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			tm := twoMembers(t)
			tm.addCore(555, roleServe, "other", otherConfig)
			if c.output != "" {
				tm.fake.answer = func(line string, p *program) (int, bool) {
					if line != callStart {
						return 0, false
					}
					tm.fake.start(coreName, p.env)
					sayf(p.stdout, "%s", c.output)
					return 0, true
				}
			}
			tm.failed(tm.start(StartOptions{Prefix: c.prefix}), c.want...)
			for _, line := range tm.fake.lines() {
				if strings.HasPrefix(line, "hc run") {
					t.Errorf("call %q", line)
				}
			}
		})
	}
}

// TestStartTwice holds the first start in its first call of a program.
func TestStartTwice(t *testing.T) {
	t.Parallel()
	tm := twoMembers(t)
	reached, release, first := make(chan struct{}), make(chan struct{}), make(chan error)
	held := tm.host
	held.run = func(ctx context.Context, p *program) (int, error) {
		if filepath.Base(p.path) == progClaude && p.args[0] == "--version" {
			close(reached)
			<-release
		}
		return tm.fake.run(ctx, p)
	}
	go func() { first <- startHost(t, &held, tm.dir, StartOptions{}) }()
	select {
	case <-reached:
	case err := <-first:
		t.Fatalf("the first start ended before it ran claude: %v", err)
	}
	second := Host{Environ: tm.host.Environ, Proc: tm.host.Proc, run: tm.fake.run}
	err := second.Start(t.Context(), tm.dir, StartOptions{})
	if err == nil || !strings.Contains(err.Error(), "another agent-team command") {
		t.Errorf("the second start: %v, want the error of the lock", err)
	}
	err = second.Stop(t.Context(), tm.dir)
	if err == nil || !strings.Contains(err.Error(), "wait for its end, or end it with ctrl+c") {
		t.Errorf("a stop during the start: %v, want the error of the lock with the way to go on", err)
	}
	close(release)
	tm.check(<-first)
	if n := len(slices.DeleteFunc(tm.fake.lines(), func(l string) bool { return l != callStart })); n != 1 {
		t.Errorf("%d cores started, want 1", n)
	}
}

// TestStartCoreEnds checks a core that ends after one member was ready: no member
// is ready then, and start looks at no other one, which would start a new core.
func TestStartCoreEnds(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 4)
	for name, c := range map[string]struct {
		dies   bool // dies ends the core at the look at the second member.
		answer int  // answer is the exit code of that look; 0 leaves it to the fake.
		noProc bool
	}{
		"only the terminal is gone":            {false, exitNotFound, false},
		"the core is new, and has no terminal": {true, exitNotFound, false},
		"the core is new, and has an old one":  {true, 0, false},
		noProc:                                 {false, exitNotFound, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			tm := newTeam(t, "", memberSpec{name: dev}, memberSpec{name: lead}, memberSpec{name: reviewer})
			if c.noProc {
				tm.host.Proc = filepath.Join(t.TempDir(), "none")
			}
			tm.fake.answer = func(line string, p *program) (int, bool) {
				if line != getSecond {
					return 0, false
				}
				if c.dies { // Each call of hc starts a core that is down (U2).
					tm.fake.stop(coreName)
					tm.fake.start(coreName, p.env)
				}
				return c.answer, c.answer != 0
			}
			err := tm.start(StartOptions{})
			if c.dies {
				tm.coreEnded(err, getSecond)
				return
			}
			tm.failed(err, "1 of 3 members")
			hasParts(t, outName, tm.out.String(), "ready "+dev, "ready "+reviewer)
			hasParts(t, errName, tm.err.String(), lead+" is not ready: its terminal is gone", coreName+" runs")
		})
	}
}

// coreEnded checks the report of a start whose core ended at the call last.
func (tm *team) coreEnded(err error, last string) {
	tm.t.Helper()
	tm.failed(err, "3 of 3 members")
	hasParts(tm.t, errName, tm.err.String(), "the core "+coreName+" ended during the start",
		"agent-team stop '"+tm.dir)
	if text := tm.out.String() + tm.err.String(); strings.Contains(text, "ready "+dev) ||
		strings.Contains(text, coreName+" runs") || strings.Contains(text, "attach") {
		tm.t.Errorf("the report says that the team runs:\n%s", text)
	}
	if lines := tm.fake.lines(); lines[len(lines)-1] != last {
		tm.t.Errorf("calls %q, want none after %s", lines, last)
	}
}

// TestStartInterrupted checks ctrl+c while start waits: it calls hc no more, and
// says how to go on.
func TestStartInterrupted(t *testing.T) {
	t.Parallel()
	tm := newTeam(t, "", memberSpec{name: dev})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	tm.fake.answer = func(line string, _ *program) (int, bool) {
		if strings.HasPrefix(line, "hc get") {
			cancel()
		}
		return 0, false
	}
	tm.fake.ready = func(term *fakeTerm, _ string) { term.Status = statusNull }
	tm.failed(tm.host.Start(ctx, tm.dir, StartOptions{}), "1 of 1 members")
	hasParts(t, errName, tm.err.String(), "interrupted", coreName+" runs", "agent-team stop")
	if lines := tm.fake.lines(); !strings.HasPrefix(lines[len(lines)-1], "hc get") {
		t.Errorf("calls %q, want none after the interrupt", lines)
	}
}

// TestStartStopsAtMember checks a member that does not start: start starts and
// looks at no other one.
func TestStartStopsAtMember(t *testing.T) {
	t.Parallel()
	tm := newTeam(t, "", memberSpec{name: dev}, memberSpec{name: lead}, memberSpec{name: reviewer})
	noRoom := answers("hc run --bg --name "+lead, "", "no room", 1)
	tm.fake.answer = func(line string, p *program) (int, bool) {
		if line == callStart { // The record is there before the core.
			tm.hasRecord(map[string]string{})
		}
		return noRoom(line, p)
	}
	tm.failed(tm.start(StartOptions{}), "3 of 3 members")
	hasParts(t, errName, tm.err.String(),
		dev+" is not ready: start did not look at it, because "+lead+" did not start",
		lead+" is not ready: hc run gave no address, with exit code 1: no room",
		reviewer+" is not ready: it did not start, because "+lead+" did not start",
		"-- attach t1\n")
	tm.hasRecord(map[string]string{dev: "t1"})
	for _, line := range tm.fake.lines() {
		if strings.HasPrefix(line, "hc get") || strings.Contains(line, "--name "+reviewer) {
			t.Errorf("call %q", line)
		}
	}
}

// TestStartLooksAgain checks an answer of hc get that is no JSON: the next look
// decides. The context is nil, which never ends.
func TestStartLooksAgain(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		tm := newTeam(t, "", memberSpec{name: dev})
		looks := 0
		tm.fake.answer = func(line string, p *program) (int, bool) {
			if !strings.HasPrefix(line, "hc get") {
				return 0, false
			}
			looks++
			if looks < 3 {
				sayf(p.stdout, "busy\n")
			}
			return 1, looks < 3
		}
		var never context.Context
		tm.check(tm.host.Start(never, tm.dir, StartOptions{}))
		if looks != 9 { // Two looks fail, and 7 see a screen that stands still.
			t.Errorf("%d looks, want 9", looks)
		}
	})
}

// TestStartOnNoProc checks a system with no process folder: only the output of
// hc server start decides.
func TestStartOnNoProc(t *testing.T) {
	t.Parallel()
	tm := twoMembers(t)
	tm.host.Proc = filepath.Join(t.TempDir(), "none")
	tm.check(tm.start(StartOptions{}))
	again := tm.start(StartOptions{})
	tm.failed(again, "2 terminals of an earlier start of this session came back")
}

// TestCommandsCheckTheSession checks that each command refuses a folder that is
// no session, and runs nothing.
func TestCommandsCheckTheSession(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 5)
	for name, command := range map[string]func(*Host, string) error{
		"status": func(h *Host, dir string) error { return h.Status(context.Background(), dir) },
		"start":  func(h *Host, dir string) error { return h.Start(context.Background(), dir, StartOptions{}) },
		"stop":   func(h *Host, dir string) error { return h.Stop(context.Background(), dir) },
		"hc": func(h *Host, dir string) error {
			_, err := h.HC(context.Background(), dir, []string{"ls"})
			return err
		},
		"print": func(h *Host, dir string) error { return h.PrintEnv(dir) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			tm := twoMembers(t)
			err := command(&tm.host, tm.root)
			if !errors.Is(err, session.ErrFolder) || len(tm.fake.lines()) > 0 {
				t.Errorf("%v after the calls %q, want session.ErrFolder and no call", err, tm.fake.lines())
			}
		})
	}
}
