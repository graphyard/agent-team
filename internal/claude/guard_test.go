// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/claude"
	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	pass = "pass"

	guardBash     = "Bash"
	guardMonitor  = "Monitor"
	guardEdit     = "Edit"
	guardWrite    = "Write"
	guardNotebook = "NotebookEdit"

	memberLead   = "lead"
	memberDev    = "developer"
	memberAdv    = "adversarial-reviewer"
	memberRev    = "reviewer"
	memberSolo   = "solo"
	configEnv    = "CLAUDE_CONFIG_DIR"
	userEnv      = "AGENT_TEAM_USER_CLAUDE_DIR"
	refusalInput = 100

	classWorktree   = "worktree"
	modeAuto        = "auto"
	eventPreTool    = "PreToolUse"
	keyCommand      = "command"
	ruleParse       = "parse"
	ruleProtected   = "protected"
	ruleDestructive = "destructive"
	ruleCd          = "cd"
	ruleGitFolder   = "git-folder"
	ruleTaskRead    = "task-read"

	keyGuard    = "guard"
	keyGit      = "git"
	keyGuardGit = keyGuard + "." + keyGit
	keyStatus   = "status"
	keyFilePath = "file_path"
)

var (
	errNoHook   = errors.New("settings.json has no PreToolUse hook")
	errNoScript = errors.New("no guard script")
)

// guardClass returns the folder class that the persona of the member name has,
// or "" for a member with none.
func guardClass(name string) string {
	switch name {
	case memberLead:
		return "coordinator"
	case memberDev, memberRev, "process-steward", memberAdv:
		return classWorktree
	default:
		return ""
	}
}

// guardCase is one row of testdata/guard-cases.json: a member, the folder of
// its shell, the call, and the decision: "pass" or the rule that refuses it.
type guardCase struct {
	Member  string `json:"member"`
	Folder  string `json:"folder"`
	Tool    string `json:"tool"`
	Command string `json:"command"`
	Want    string `json:"want"`
	Why     string `json:"why"`
}

// guardFixture is the folders of the guard tests: a project repository, a work
// root with a task and a worktree of the project, a scratch folder, another
// repository, the session folder and the state folder. start is the start
// folder of its members, or the project repository when it is empty.
type guardFixture struct {
	root, work, task, worktree, probes, scratch, other, session, state, start string
}

func newGuardFixture(t *testing.T) *guardFixture {
	t.Helper()
	f := &guardFixture{
		root:    testutil.GitSource(t, map[string]string{"README.md": "x\n"}),
		work:    filepath.Join(t.TempDir(), "work"),
		scratch: t.TempDir(),
		other:   testutil.GitSource(t, map[string]string{"README.md": "y\n"}),
	}
	f.task = filepath.Join(f.work, "2026-12-01-t1")
	f.worktree = filepath.Join(f.task, "worktrees", "proj")
	f.probes = filepath.Join(f.task, "outputs", "probes-"+memberAdv)
	f.session = filepath.Join(f.root, ".agent-team", "sessions", "s1")
	f.state = filepath.Join(f.root, ".agent-team", "state", "t")
	mkdirs(t, f.probes, filepath.Join(f.probes, "sub"), f.session, f.state)
	// A worktree of another task.
	mkdirs(t, filepath.Join(f.work, "t2", "worktrees", "proj"))
	add := exec.CommandContext(t.Context(), "git", "-C", f.root, //nolint:gosec // G204: git on folders of the test
		"worktree", "add", "--quiet", "--detach", f.worktree)
	add.Env = testutil.GitEnv()
	out, err := add.CombinedOutput()
	if err != nil {
		t.Fatalf("git worktree add: %v\n%s", err, out)
	}
	writeShownFiles(t, f)
	return f
}

// writeShownFiles writes the files that the rows of task-read name, and a link
// to the log of the task. The files 5 and 1p of the task folder have the names
// of an option value and of a sed script.
func writeShownFiles(t *testing.T, f *guardFixture) {
	t.Helper()
	archive := filepath.Join(f.work, "archive", "t1")
	other := filepath.Join(f.task, "outputs", "probes-reviewer")
	mkdirs(t, archive, other, f.folder("data"), f.folder("oldprobes"), filepath.Join(f.task, "briefs", "data-old"))
	for _, path := range []string{
		filepath.Join(f.folder("data"), "out.txt"), filepath.Join(f.folder("oldprobes"), "out.txt"),
		filepath.Join(f.task, "briefs", briefDev), filepath.Join(f.task, "briefs", "data-old", "out.txt"),
		filepath.Join(f.task, "outputs", "report-developer.md"),
		filepath.Join(f.task, "outputs", "data-notes.md"),
		filepath.Join(archive, "log.md"), filepath.Join(f.probes, "out.txt"), filepath.Join(other, "out.txt"),
		filepath.Join(f.work, "notes.md"),
		filepath.Join(f.scratch, "x"), filepath.Join(f.scratch, "script.sed"),
	} {
		writeFile(t, path, "1p\n")
	}
	for _, name := range []string{
		briefDev, "report-developer.md", "review-reviewer.md", "verdict-1-" + memberAdv + ".md",
		"findings.md", "log.md", "status.md", "5", "1p", "-n", "probes-note.md",
	} {
		writeFile(t, filepath.Join(f.task, name), "1p\n")
	}
	err := os.Symlink(filepath.Join(f.task, "log.md"), filepath.Join(f.scratch, "tlink"))
	if err != nil {
		t.Fatal(err)
	}
}

// fixedFolder returns a folder for /tmp, which the caller makes, whose path has no link and has the same number of
// characters and of folders for each TMPDIR. A test that counts the work of the guard needs both: a longer path, and
// one with more folders, is more work. A run of the letter f makes up for the length of the random name. It is a second
// name, but when /tmp is a link to a folder one level deeper, as on macOS, it ends the first one.
func fixedFolder(t *testing.T) string {
	t.Helper()
	//nolint:usetesting // t.TempDir is below TMPDIR, and the length of its name changes.
	made, err := os.MkdirTemp("/tmp", "guard-")
	if err != nil {
		t.Fatalf("the test needs a folder in /tmp, so that each path has a fixed length: %v", err)
	}
	dir, err := filepath.EvalSymlinks(made)
	if err != nil {
		t.Fatal(err)
	}
	var folder string
	if filepath.Dir(filepath.Dir(dir)) == "/" {
		folder = filepath.Join(dir, strings.Repeat("f", 40-len(dir)))
	} else {
		folder = dir + strings.Repeat("f", 41-len(dir))
	}
	t.Cleanup(func() {
		failed := errors.Join(os.RemoveAll(folder), os.RemoveAll(made))
		if failed != nil {
			t.Error(failed)
		}
	})
	return folder
}

func mkdirs(t *testing.T, dirs ...string) {
	t.Helper()
	for _, dir := range dirs {
		err := os.MkdirAll(dir, 0o750)
		if err != nil {
			t.Fatal(err)
		}
	}
}

// folder returns the folder that a case names.
func (f *guardFixture) folder(name string) string {
	return map[string]string{
		"main": f.root, "wt": f.worktree, "task": f.task, "probes": f.probes, "scratch": f.scratch,
		"other": f.other, "outside": "/usr", "gone": filepath.Join(f.task, "worktrees", "removed"),
		"session": f.session, "probesub": filepath.Join(f.probes, "sub"),
		"worktrees": filepath.Join(f.task, "worktrees"),
		"data":      filepath.Join(f.task, "outputs", "data-developer"),
		"oldprobes": filepath.Join(f.task, "probes-"+memberAdv),
	}[name]
}

// expand fills the placeholders of a command of a case.
func (f *guardFixture) expand(command string) string {
	return strings.NewReplacer(
		"{main}", f.root, "{wt}", f.worktree, "{task}", f.task, "{probes}", f.probes,
		"{scratch}", f.scratch, "{other}", f.other, "{work}", f.work, "{home}", os.Getenv("HOME"),
		"{session}", f.session, "{state}", f.state,
	).Replace(command)
}

// guardMember returns the member name of the team t, with the folder class of
// guardClass in its persona. Only the lead may run agent-team status, as in the
// core team.
func guardMember(f *guardFixture, name string) *resolve.Member {
	m := hookMember()
	m.Name, m.SessionName, m.Workdir = name, "t-"+name+"-RUN", cmp.Or(f.start, f.root)
	if class := guardClass(name); class != "" {
		m.Persona[keyGuard] = map[string]any{keyGit: class, keyStatus: name == memberLead}
	}
	switch name {
	case memberLead:
		m.Recipients = []string{developer}
	case memberSolo:
		m.Recipients = nil
	default:
	}
	return m
}

// guardMap returns the output of Map for the member name.
func guardMap(f *guardFixture, name string) (*claude.Output, error) {
	paths := claude.Paths{
		SessionDir: f.session, MemberDir: filepath.Join(f.session, "machines", "local", name),
		Root: f.root, WorkRoot: f.work, StateDir: f.state,
	}
	return claude.Map(guardMember(f, name), paths)
}

// preToolUse returns the command of the PreToolUse hook of settings that
// matches tool.
func preToolUse(t *testing.T, settings []byte, tool string) (string, error) {
	t.Helper()
	for _, entry := range readSettings(t, settings).Hooks[eventPreTool] {
		if slices.Contains(strings.Split(entry.Matcher, "|"), tool) && len(entry.Hooks) == 1 {
			if command, ok := entry.Hooks[0][keyCommand].(string); ok {
				return command, nil
			}
		}
	}
	return "", fmt.Errorf("%w for %s", errNoHook, tool)
}

// pyFile finds the script path that a hook command names, in single quotes.
var pyFile = regexp.MustCompile(`'([^']+\.py)'`)

// guardHook is one hook of one member: its command and the path of its
// script, which writeGuardHook wrote there.
type guardHook struct {
	command, script string
}

// newGuardHook writes the guard script of the member name where its settings
// command names it.
func newGuardHook(t *testing.T, f *guardFixture, name string) guardHook {
	t.Helper()
	out, err := guardMap(f, name)
	if err != nil {
		t.Fatalf("map %s: %v", name, err)
	}
	return writeGuardHook(t, out.Settings, guardBash, out.Guard)
}

// timeLimit finds the line of a hook script that sets its time limit.
var timeLimit = regexp.MustCompile(`(?m)^TIME_LIMIT = (\d+)$`)

// productLimit is the time limit, in seconds, of the hook scripts of a team.
const productLimit = 10

// testLimit is the time limit, in seconds, of the hook scripts that the tests run. It
// is for the real time, which grows with the load of the machine, so it is far above
// productLimit. The time of a processor keeps the limit of the product (see inTime).
const testLimit = 120

var errSlow = errors.New("the hook is too slow for a team")

// inTime returns an error for a call of a hook that used seconds of a processor, when
// that is limit or more. So a slow hook fails its test, and a busy machine does not.
func inTime(seconds, limit float64) error {
	if seconds >= limit {
		return fmt.Errorf("%w: %.1f seconds of a processor, want less than %g", errSlow, seconds, limit)
	}
	return nil
}

// hookOutputWithin runs cmd, a run of a hook, and returns its output. A run with an exit
// status other than 0, or with limit seconds of a processor or more, gives an error.
func hookOutputWithin(cmd *exec.Cmd, limit float64) ([]byte, error) {
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("run the hook: %w\n%s", err, stderr.String())
	}
	used := cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime()
	err = inTime(used.Seconds(), limit)
	if err != nil {
		return stdout, fmt.Errorf("%w\n%s", err, stderr.String())
	}
	return stdout, nil
}

// withTimeLimit returns a copy of script with a time limit of the given seconds. A
// copy in a test is the only place where a script has another limit.
func withTimeLimit(t *testing.T, script []byte, seconds int) []byte {
	t.Helper()
	if n := len(timeLimit.FindAll(script, -1)); n != 1 {
		t.Fatalf("the script has %d lines that set the time limit, want 1", n)
	}
	return timeLimit.ReplaceAll(script, fmt.Appendf(nil, "TIME_LIMIT = %d", seconds))
}

// writeScript writes a hook script that a test runs to path, with the time limit of
// the tests.
func writeScript(t *testing.T, path string, script []byte) {
	t.Helper()
	mkdirs(t, filepath.Dir(path))
	writeFile(t, path, string(withTimeLimit(t, script, testLimit)))
}

// writeGuardHook writes script where the PreToolUse command of settings for tool
// names it.
func writeGuardHook(t *testing.T, settings []byte, tool string, script []byte) guardHook {
	t.Helper()
	command, err := preToolUse(t, settings, tool)
	if err != nil {
		t.Fatal(err)
	}
	path := pyFile.FindStringSubmatch(command)
	if len(path) != 2 || len(script) == 0 {
		t.Fatalf("%v for the hook command %q", errNoScript, command)
	}
	writeScript(t, path[1], script)
	return guardHook{command: command, script: path[1]}
}

// fresh returns a copy of f with its own session folder and state folder, so
// that the files of its hooks are its own.
func (f *guardFixture) fresh(t *testing.T) *guardFixture {
	t.Helper()
	c := *f
	c.session, c.state = t.TempDir(), filepath.Join(t.TempDir(), "state")
	return &c
}

// env returns the environment of a hook run with no CLAUDE_CONFIG_DIR and no
// AGENT_TEAM_USER_CLAUDE_DIR but the ones in extra.
func env(extra ...string) []string {
	kept := slices.DeleteFunc(os.Environ(), func(kv string) bool {
		return strings.HasPrefix(kv, configEnv+"=") || strings.HasPrefix(kv, userEnv+"=")
	})
	return append(kept, extra...)
}

// commandInput returns the tool input of a call that runs command.
func commandInput(command string) map[string]string {
	return map[string]string{keyCommand: command}
}

// hookInput returns the JSON that Claude Code gives a PreToolUse hook for a
// call of tool with the input toolIn in the folder cwd. agent is the ID of the
// subagent that makes the call, when one does.
func hookInput[V any](t *testing.T, tool, cwd string, toolIn map[string]V, agent ...string) string {
	t.Helper()
	in := map[string]any{
		"hook_event_name": eventPreTool, "tool_name": tool, "tool_input": toolIn, "cwd": cwd,
		"permission_mode": "auto", "tool_use_id": "toolu_1",
	}
	for _, id := range agent {
		in["agent_id"] = id
	}
	data, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// decide runs cmd with stdin and returns "pass" when the hook printed nothing,
// else the rule that the reason of its deny decision starts with. A decision
// other than deny fails t.
func decide(t *testing.T, cmd *exec.Cmd, stdin string) string {
	t.Helper()
	cmd.Stdin = strings.NewReader(stdin)
	stdout, err := hookOutputWithin(cmd, productLimit)
	if err != nil {
		t.Fatalf("hook with input %s: %v", stdin, err)
	}
	rule, err := decisionOf(stdout)
	if err != nil {
		t.Fatalf("hook with input %s printed %q: %v", stdin, stdout, err)
	}
	return rule
}

var errNotDeny = errors.New("it must deny or print nothing")

// decisionOf returns "pass" when stdout, the output of a hook, is empty, else
// the rule that the reason of its deny decision starts with. Another output is
// an error.
func decisionOf(stdout []byte) (string, error) {
	if len(stdout) == 0 {
		return pass, nil
	}
	out, err := parseHookOutput(stdout)
	if err != nil {
		return "", err
	}
	if out["permissionDecision"] != deny {
		return "", errNotDeny
	}
	rule, _, _ := strings.Cut(out["permissionDecisionReason"], ":")
	return rule, nil
}

// runGuard runs the guard script as the settings command does, with python3 -I.
func runGuard(t *testing.T, g guardHook, stdin string, extraEnv ...string) string {
	t.Helper()
	cmd := hookProcess(t, g.script)
	cmd.Env = env(extraEnv...)
	return decide(t, cmd, stdin)
}

// guardCaseCount is the number of rows of testdata/guard-cases.json.
const guardCaseCount = 943

// TestGuardCommands runs the guard over each command that a member is told to
// run, and over each form that the guard refuses.
func TestGuardCommands(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(filepath.Join("testdata", "guard-cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []guardCase
	err = json.Unmarshal(data, &cases)
	if err != nil {
		t.Fatal(err)
	}
	f := newGuardFixture(t)
	compared := testutil.CountCases(t, guardCaseCount)
	for i, c := range cases {
		t.Run(fmt.Sprintf("%03d %s %s %s", i, c.Member, c.Want, c.Command), func(t *testing.T) {
			t.Parallel()
			defer compared()
			own := f.fresh(t)
			checkGuardCase(t, own, newGuardHook(t, own, c.Member), &c)
		})
	}
}

func checkGuardCase(t *testing.T, f *guardFixture, g guardHook, c *guardCase) {
	t.Helper()
	tool := c.Tool
	if tool == "" {
		tool = guardBash
	}
	folder := f.folder(c.Folder)
	if folder == "" {
		t.Fatalf("no folder %q", c.Folder)
	}
	stdin := hookInput(t, tool, folder, commandInput(f.expand(c.Command)))
	if got := runGuard(t, g, stdin); got != c.Want {
		t.Errorf("decision = %q, want %q (%s)", got, c.Want, c.Why)
	}
}

// TestGuardTaskReadNamesEachFile checks that a glob with one task file between many folders is refused, and that a
// bracket in the folder of the shell is no glob for a file that a variable names.
func TestGuardTaskReadNamesEachFile(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	many, bracket := filepath.Join(f.task, "many"), filepath.Join(f.task, "x[1]")
	mkdirs(t, bracket)
	for i := range 30 {
		mkdirs(t, filepath.Join(many, strconv.Itoa(i)))
	}
	writeFile(t, filepath.Join(many, "log.md"), "x\n")
	writeFile(t, filepath.Join(bracket, "log.md"), "x\n")
	g := newGuardHook(t, f, memberDev)
	compared := testutil.CountCases(t, 2)
	for folder, command := range map[string]string{many: "cat *", bracket: "n=log.md; cat $n"} {
		if got := runGuard(t, g, hookInput(t, guardBash, folder, commandInput(command))); got != ruleTaskRead {
			t.Errorf("%s in %s: decision = %q, want %q", command, folder, got, ruleTaskRead)
		}
		compared()
	}
}

// TestGuardTemporaryFolder checks that the folder that TMPDIR names is a
// temporary folder: a member can use git in it, and a recursive delete of a
// folder that holds it is refused.
func TestGuardTemporaryFolder(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	g := newGuardHook(t, f, memberDev)
	cases := []struct{ name, command, env, want string }{
		{"git in the folder", "git status", "TMPDIR=/usr", pass},
		{"git outside the folders", "git status", "TMPDIR=/usr/lib", ruleGitFolder},
		{"a folder that holds it", "chmod -R u+w '{scratch}'", "TMPDIR={scratch}/t", ruleDestructive},
		{"a folder that does not", "chmod -R u+w '{scratch}'", "TMPDIR=/usr", pass},
	}
	compared := testutil.CountCases(t, 4)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			stdin := hookInput(t, guardBash, "/usr", commandInput(f.expand(c.command)))
			if got := runGuard(t, g, stdin, f.expand(c.env)); got != c.want {
				t.Errorf("decision = %q, want %q", got, c.want)
			}
		})
	}
}

// TestGuardInput checks that the guard refuses a hook input that it cannot
// read, and passes a tool that it does not guard.
func TestGuardInput(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	g := newGuardHook(t, f, memberDev)
	cases := []struct{ name, stdin, want string }{
		{"empty input", "", ruleParse},
		{"not JSON text", "x", ruleParse},
		{"a list", "[]", ruleParse},
		{"no command", hookInput(t, guardBash, f.worktree, map[string]string{}), ruleParse},
		{"no folder", `{"tool_name": "Bash", "tool_input": {"command": "git status"}}`, "git-folder"},
		{"another tool", hookInput(t, "Read", f.root, map[string]string{keyFilePath: f.root}), pass},
		{
			"a monitor of a socket",
			`{"tool_name": "Monitor", "tool_input": {"ws": {"url": "ws://localhost"}, "description": "x"}}`, pass,
		},
		{"a monitor with no source", hookInput(t, guardMonitor, f.worktree, map[string]string{}), ruleParse},
		{"a command that is not text", `{"tool_name": "Bash", "tool_input": {"command": 1}}`, ruleParse},
		{"an input that is text", `{"tool_name": "Bash", "tool_input": "ls"}`, ruleParse},
		{
			"a folder that is not text",
			`{"tool_name": "Bash", "tool_input": {"command": "git status"}, "cwd": 5}`, "git-folder",
		},
		{
			"a monitor with a command and a socket",
			`{"tool_name": "Monitor", "tool_input": {"command": "rm -rf x", "ws": {}}}`, ruleDestructive,
		},
		{"a shell call with a socket and no command", `{"tool_name": "Bash", "tool_input": {"ws": {}}}`, ruleParse},
		{"a file tool with no path", hookInput(t, guardWrite, f.worktree, map[string]string{}), ruleParse},
	}
	compared := testutil.CountCases(t, 14)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			if got := runGuard(t, g, c.stdin); got != c.want {
				t.Errorf("decision = %q, want %q", got, c.want)
			}
		})
	}
}

// TestGuardProtected checks that the guard refuses an edit of the files that a
// member must not change: the Claude config folder that CLAUDE_CONFIG_DIR
// names, the session folder, the settings files of the project and of each
// worktree, and the refusal logs.
func TestGuardProtected(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	g := newGuardHook(t, f, memberDev)
	config := filepath.Join(t.TempDir(), "claude-config")
	mkdirs(t, config)
	link := filepath.Join(t.TempDir(), "link")
	err := os.Symlink(config, link)
	if err != nil {
		t.Fatal(err)
	}
	// A member that starts in the worktree, and not in the project root.
	started := *f
	started.start = f.worktree
	gw := newGuardHook(t, &started, memberRev)
	compared := testutil.CountCases(t, 33)
	check := func(g guardHook, c protectedCase) {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			var extra []string
			if c.env != "" {
				extra = []string{c.env}
			}
			if got := runGuard(t, g, hookInput(t, c.tool, f.worktree, c.input), extra...); got != c.want {
				t.Errorf("decision = %q, want %q", got, c.want)
			}
		})
	}
	for _, c := range protectedCases(f, config, link) {
		check(g, c)
	}
	file := func(path string) map[string]string { return map[string]string{keyFilePath: path} }
	rel := configEnv + "=rel-config"
	inWorktree := file(f.worktree + "/rel-config/x")
	inRoot := file(f.root + "/rel-config/x")
	check(gw, protectedCase{"relative to the start folder", rel, guardWrite, inWorktree, ruleProtected})
	check(gw, protectedCase{"relative, not to the project root", rel, guardWrite, inRoot, pass})
}

// protectedCase is one case of TestGuardProtected: the environment, the
// tool and its input, and the decision.
type protectedCase struct {
	name, env, tool string
	input           map[string]string
	want            string
}

// protectedCases returns the cases of TestGuardProtected for the config folder
// config and a link to it.
func protectedCases(f *guardFixture, config, link string) []protectedCase {
	set := configEnv + "=" + config
	file := func(path string) map[string]string { return map[string]string{keyFilePath: path} }
	return []protectedCase{
		{"edit config", set, guardEdit, file(config + "/settings.json"), ruleProtected},
		{"write config", set, guardWrite, file(config + "/new"), ruleProtected},
		{"notebook config", set, guardNotebook, map[string]string{"notebook_path": config + "/n.ipynb"}, ruleProtected},
		{"through a link", set, guardWrite, file(link + "/x"), ruleProtected},
		{"redirect", set, guardBash, commandInput("echo x > '" + config + "/settings.json'"), ruleProtected},
		{"tee", set, guardBash, commandInput("echo x | tee -a '" + config + "/a'"), ruleProtected},
		{"the folder of the config folder", set, guardWrite, file(config + "-other/x"), pass},
		{"relative", configEnv + "=rel-config", guardWrite, file(f.root + "/rel-config/x"), ruleProtected},
		{"unset", "", guardWrite, file(config + "/x"), pass},
		{"empty", configEnv + "=", guardWrite, file(config + "/x"), pass},
		{"project settings", "", guardEdit, file(f.root + "/.claude/settings.json"), ruleProtected},
		{"worktree settings", "", guardEdit, file(f.worktree + "/.claude/settings.local.json"), ruleProtected},
		{"a session file", "", guardWrite, file(f.session + "/machines/local/lead/mcp.json"), ruleProtected},
		{"a refusal log", "", guardWrite, file(f.state + "/refusals-developer.log"), ruleProtected},
		{"a record of a cd", "", guardWrite, file(f.state + "/cd-developer.json"), ruleProtected},
		{"another file of the state folder", "", guardWrite, file(f.state + "/notes"), pass},
		{"settings of another folder", "", guardWrite, file(f.scratch + "/.claude/settings.json"), pass},
		{"a relative redirect", "", guardBash, commandInput("echo x > .claude/settings.json"), ruleProtected},
		{"a relative redirect out", "", guardBash, commandInput("echo x > ../.claude/settings.json"), pass},
		{
			"a redirect to a path that a variable builds", set, guardBash,
			commandInput("echo x > \"$" + configEnv + "/settings.json\""), ruleProtected,
		},
		{
			"a copy into the config folder", set, guardBash,
			commandInput("cp x '" + config + "/settings.json'"), ruleProtected,
		},
		{
			"a copy to a path that a variable builds", set, guardBash,
			commandInput("cp x \"$" + configEnv + "/settings.json\""), ruleProtected,
		},
		{
			"a copy into a folder of the state with no slash", "", guardBash,
			commandInput("cp /tmp/x/cd-developer.json '" + f.state + "'"), ruleProtected,
		},
		{"a source file", set, guardWrite, file(f.worktree + "/a.go"), pass},
		{"another file of .claude", "", guardWrite, file(f.worktree + "/.claude/other.json"), pass},
		{"settings.json outside .claude", "", guardWrite, file(f.worktree + "/sub/settings.json"), pass},
		{"settings of a probe folder", "", guardWrite, file(f.probes + "/proj/.claude/settings.json"), pass},
		{"settings below a worktree folder", "", guardWrite, file(f.worktree + "/sub/.claude/settings.json"), pass},
		{"a log name in another folder", "", guardWrite, file(f.scratch + "/refusals-x.log"), pass},
		{
			"a quoted tilde", configEnv + "=" + os.Getenv("HOME") + "/guard-test-config",
			guardBash, commandInput("echo x > '~/guard-test-config/settings.json'"), pass,
		},
		{
			"a path from the home folder", configEnv + "=" + os.Getenv("HOME") + "/guard-test-config",
			guardBash, commandInput("echo x > ~/guard-test-config/settings.json"), ruleProtected,
		},
	}
}

// writesInto returns a call of each kind that writes the file x of the folder
// dir: Write, a redirection and cp.
func writesInto(dir string) []protectedCase {
	path := filepath.Join(dir, "x")
	return []protectedCase{
		{name: guardWrite, tool: guardWrite, input: map[string]string{keyFilePath: path}},
		{name: "redirection", tool: guardBash, input: commandInput("echo x > '" + path + "'")},
		{name: "cp", tool: guardBash, input: commandInput("cp /etc/hostname '" + path + "'")},
	}
}

// TestGuardProtectsUserConfig checks that the guard refuses a write into the
// Claude config folder of the user, which AGENT_TEAM_USER_CLAUDE_DIR names,
// and into that of the session, which CLAUDE_CONFIG_DIR names. Without the
// first variable, a write into the folder of the user passes.
func TestGuardProtectsUserConfig(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	g := newGuardHook(t, f, memberDev)
	user, own := filepath.Join(t.TempDir(), ".claude-work"), filepath.Join(t.TempDir(), "session-config")
	both := []string{configEnv + "=" + own, userEnv + "=" + user}
	for _, set := range []struct {
		name, folder string
		env          []string
		want         string
		count        int32
	}{
		{"the folder of the user", user, both, ruleProtected, 3},
		{"the folder of the session", own, both, ruleProtected, 3},
		{"no variable for the user", user, both[:1], pass, 3},
	} {
		t.Run(set.name, func(t *testing.T) {
			t.Parallel()
			compared := testutil.CountCases(t, set.count)
			for _, c := range writesInto(set.folder) {
				t.Run(c.name, func(t *testing.T) {
					t.Parallel()
					defer compared()
					if got := runGuard(t, g, hookInput(t, c.tool, f.worktree, c.input), set.env...); got != set.want {
						t.Errorf("decision = %q, want %q", got, set.want)
					}
				})
			}
		})
	}
}

// TestGuardProtectsSessionConfigs checks that the guard refuses a write into
// the Claude config of another session of the team, and on the folder of these
// configs, also when it is a link. A member can read them.
func TestGuardProtectsSessionConfigs(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	g := newGuardHook(t, f, memberDev)
	configs := filepath.Join(f.state, "claude")
	other := filepath.Join(configs, "other-session")
	mkdirs(t, other)
	linked := f.fresh(t)
	mkdirs(t, linked.state)
	link := filepath.Join(linked.state, "claude")
	err := os.Symlink(t.TempDir(), link)
	if err != nil {
		t.Fatal(err)
	}
	gl := newGuardHook(t, linked, memberDev)
	compared := testutil.CountCases(t, 6)
	check := func(g guardHook, c protectedCase) {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			if got := runGuard(t, g, hookInput(t, c.tool, f.worktree, c.input)); got != c.want {
				t.Errorf("decision = %q, want %q", got, c.want)
			}
		})
	}
	for _, c := range writesInto(other) {
		c.want = ruleProtected
		check(g, c)
	}
	empty := f.fresh(t)
	check(newGuardHook(t, empty, memberDev), protectedCase{
		name: "a link in the place of the folder", tool: guardBash,
		input: commandInput("ln -s /usr '" + empty.state + "/claude'"), want: ruleProtected,
	})
	check(gl, protectedCase{
		name: "the folder is a link", tool: guardBash,
		input: commandInput("ln -sfn /usr '" + link + "'"), want: ruleProtected,
	})
	check(g, protectedCase{
		name: "a copy of a transcript", tool: guardBash,
		input: commandInput("cp '" + other + "/x' '" + f.scratch + "/x'"), want: pass,
	})
}

// noLogNote is what the reason of a refusal ends with when the guard could not
// write its log.
const noLogNote = " (the refusal log could not be written)"

// refusal is one line of a refusal log.
type refusal struct {
	Time   string `json:"time"`
	Member string `json:"member"`
	Tool   string `json:"tool"`
	Rule   string `json:"rule"`
	Reason string `json:"reason"`
	Input  string `json:"input"`
}

// TestGuardLog checks that each refusal adds one line to the log of the member,
// with the fields of the design and a secret value masked, that a pass adds
// none, and that the guard still refuses when it cannot write the log.
func TestGuardLog(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	g := newGuardHook(t, f, memberDev)
	log := filepath.Join(f.state, "refusals-developer.log")
	long := "SETTING=plainvalue rm -rf x/" + strings.Repeat("y", 2*refusalInput)
	input := func(c string) string { return hookInput(t, guardBash, f.worktree, commandInput(c)) }
	if got := runGuard(t, g, input("ls")); got != pass {
		t.Fatalf("decision = %q, want pass", got)
	}
	_, err := os.Stat(log)
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a pass wrote the log: %v", err)
	}
	reason := refusalReason(t, g, input(long))
	if !strings.HasPrefix(reason, ruleDestructive+":") || strings.Contains(reason, noLogNote) {
		t.Fatalf("reason = %q, want the rule, and no note on the log", reason)
	}
	checkRefusalLog(t, log)
	// A folder in the place of the log makes it unwritable.
	err = os.Remove(log)
	if err != nil {
		t.Fatal(err)
	}
	mkdirs(t, log)
	reason = refusalReason(t, g, input(long))
	if !strings.HasPrefix(reason, ruleDestructive+":") || !strings.HasSuffix(reason, noLogNote) {
		t.Errorf("with an unwritable log: reason = %q, want the rule, and the note on the log", reason)
	}
}

func checkRefusalLog(t *testing.T, log string) {
	t.Helper()
	lines := readRefusals(t, log)
	if len(lines) != 1 {
		t.Fatalf("log has %d lines, want 1: %+v", len(lines), lines)
	}
	r := lines[0]
	if r.Time == "" || r.Reason == "" || r.Member != "t-developer-RUN" ||
		r.Tool != guardBash || r.Rule != ruleDestructive {
		t.Errorf("log line = %+v", r)
	}
	unmasked := strings.Contains(r.Input, "plainvalue") || !strings.HasPrefix(r.Input, "SETTING=")
	if len([]rune(r.Input)) > refusalInput || unmasked {
		t.Errorf("logged input = %q, want the first %d characters with the value masked", r.Input, refusalInput)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	err := os.WriteFile(path, []byte(content), 0o600) //nolint:gosec // G703: a file of the test
	if err != nil {
		t.Fatal(err)
	}
}

// checkToolsDenied checks that the settings, the args and the effective
// configuration of out deny each tool of denied.
func checkToolsDenied(t *testing.T, out *claude.Output, denied []string) {
	t.Helper()
	s := readSettings(t, out.Settings)
	i := slices.Index(out.Args, "--disallowed-tools")
	if i < 0 || i+1 >= len(out.Args) {
		t.Fatalf("args = %q have no --disallowed-tools", out.Args)
	}
	args := strings.Split(out.Args[i+1], ",")
	for _, tool := range denied {
		if !slices.Contains(s.Permissions.Deny, tool) || !slices.Contains(args, tool) ||
			!slices.Contains(out.Effective.Tools.Deny, tool) {
			t.Errorf("%s is not denied: settings %q, args %q", tool, s.Permissions.Deny, args)
		}
	}
}

// TestMapGuardSettings checks that each member, with recipients or not, gets
// the deny rules of the tools that act outside the team, and the guard hook
// for each tool that it guards.
func TestMapGuardSettings(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	denied := outside()
	if len(denied) != 15 {
		t.Fatalf("%d tools to deny, want 15", len(denied))
	}
	compared := testutil.CountCases(t, 3)
	for _, name := range []string{memberLead, memberDev, memberSolo} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			out, err := guardMap(f, name)
			if err != nil {
				t.Fatal(err)
			}
			checkToolsDenied(t, out, denied)
			for _, tool := range []string{
				guardBash, guardMonitor, guardRead, guardGrep, guardEdit, guardWrite, guardNotebook,
			} {
				_, err := preToolUse(t, out.Settings, tool)
				if err != nil {
					t.Error(err)
				}
			}
		})
	}
}
