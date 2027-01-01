// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package judge

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	pathVar = "PATH="
	config  = "config"
	mcpFile = "mcp.json"
	aText   = "a text"
	// answered is the answer of the fake as the plugin gets it.
	answered = `{"type":"result","is_error":false,"result":"yes",` +
		`"usage":{"input_tokens":10},"modelUsage":{"m":{}}}` + "\n"
	helpCall    = "--help"
	versionCall = "--version"
	refusal     = "refused: this claude only passes on the one model call of TokenEconomizer. " + wrapped
	wrapped     = "If claude is a wrapper, put the folder of the real claude first on the PATH"
	noOther     = "there is no other claude on the PATH: put the folder of the real claude first on the PATH"
)

// TestDefaultLimits compares the limits of a member with those of ADR 0062.
func TestDefaultLimits(t *testing.T) {
	t.Parallel()
	want := limits{32 << 10, 256 << 10, 10 * time.Second, 150 * time.Second, 170 * time.Second, 60}
	if got := defaultLimits(); got != want {
		t.Errorf("limits %+v, want %+v", got, want)
	}
}

// TestAskForms gives the stand-in the fixed form with each word left out and with
// each word changed, and other calls. Each one is refused before the stand-in
// looks for a service.
func TestAskForms(t *testing.T) {
	t.Parallel()
	const mcpWord = "mcp"
	refused := map[string][]string{
		"none":       nil,
		"more":       append(fixed(), "x"),
		"effort":     append(fixed(), "--effort", "low"),
		"twice":      append(fixed(), fixed()...),
		"catalog":    {"-p", "Reply with OK", "--output-format", "stream-json", "--verbose", "--model", "haiku"},
		"help more":  {helpCall, "x"},
		"version of": {versionCall, "x"},
		"mcp":        {mcpWord, "list"},
	}
	for i, word := range fixed() {
		refused["without "+word] = slices.Delete(fixed(), i, i+1)
		if word != "/x/mcp.json" {
			other := fixed()
			other[i] = "x"
			refused["other "+word] = other
		}
	}
	compared := testutil.CountCases(t, 35)
	for name, args := range refused {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			err := Ask(&AskOptions{Dir: t.TempDir(), Args: args, Stdin: strings.NewReader(aText)})
			if err == nil || err.Error() != refusal {
				t.Errorf("%q: %v, want %q", args, err, refusal)
			}
		})
	}
	if signedOut().MatchString(refusal+NoProgram) || !strings.HasSuffix(NoProgram, wrapped) {
		t.Errorf("the error for no program is %q", NoProgram)
	}
}

// TestAskHelpAndVersion checks the two calls that the stand-in answers itself. The
// version is that of the next claude on the PATH, and not of the stand-in.
func TestAskHelpAndVersion(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	err := os.Symlink(testutil.Testdata(t, pathFolder, "own"), filepath.Join(dir, "bin"))
	if err != nil {
		t.Fatal(err)
	}
	const (
		// The claude of this folder is there, and does not count.
		relative  = "testdata"
		withToken = "version with a token"
		second    = "version of the second"
	)
	own, wrapper := pathVar+relative+":/gone:"+filepath.Join(dir, "bin"), testutil.Testdata(t, pathFolder, "shows")
	usual := own + ":" + testutil.Testdata(t) + ":/usr/bin:/bin"
	path := testutil.Testdata(t, pathFolder)
	compared := testutil.CountCases(t, 7)
	for name, c := range map[string]struct {
		arg, path, out, err string
	}{
		"help": {helpCall, own, "This claude only passes on the model call of TokenEconomizer, with these flags:\n" +
			"  --strict-mcp-config\n  --mcp-config\n  --no-session-persistence\n  --safe-mode\n", ""},
		"version":           {versionCall, usual, "9.9.9 (fake)\n", ""},
		withToken:           {versionCall, usual, "9.9.9 (fake)\n", ""},
		"no version":        {versionCall, own, "", noOther},
		"version of a text": {versionCall, own + ":" + path + "/late:/usr/bin:/bin", "late\n", ""},
		second:              {versionCall, pathVar + path + "/broken:" + path + "/late", "late\n", ""},
		// A wrapper that looks for the next claude does not find the stand-in.
		"version of a wrapper": {
			versionCall, own + ":" + wrapper + ":/usr/bin", relative + ":/gone:" + wrapper + ":/usr/bin\n", "",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			var out, errOut strings.Builder
			env := []string{c.path}
			if name == withToken {
				env = append(env, TokenVar+"="+marked, TriedVar+"="+testutil.Testdata(t, fakeName))
			}
			err := Ask(&AskOptions{Dir: dir, Args: []string{c.arg}, Environ: env, Stdout: &out, Stderr: &errOut})
			said := ""
			if name == second {
				said = "agent-team: passed over " + path + "/broken/claude: no such file or directory\n"
			}
			if errOut.String() != said {
				t.Errorf("the terminal shows %q, want %q", &errOut, said)
			}
			if out.String() != c.out || (err == nil) != (c.err == "") || err != nil && err.Error() != c.err {
				t.Errorf("%q, %v; want %q, %q", &out, err, c.out, c.err)
			}
		})
	}
}

// The folders with a claude in the folder pathFolder of testdata. The paths of a case have a ":"
// between them.
const (
	pathFolder = "path"

	one    = "one"
	two    = "two"
	oneTwo = one + ":" + two
	// again and more have a claude that starts the stand-in.
	again = "again"
	more  = "more"
	// rel is on the PATH with no path before it.
	rel = "relative"
	// noLine has a claude that only a shell can run. The next ones have one that cannot run.
	noLine = "text"
	late   = "late"
	broken = "broken"
	binary = "binary"
	denied = "denied"
	busy   = "busy"
	// heldToRead has a claude that the test holds open to read.
	heldToRead = "read"
	// others has a claude that this user has no right to run, so it is no program.
	others = "others"
	// fails has a claude that runs and fails.
	fails = "fails"
)

// TestAskWithToken runs the stand-in as the claude of a member: with a token in its
// environment, it becomes the next claude on the PATH with the same arguments. It
// passes over its own folder and each claude that ran before it. The cases busy and
// read hold a claude open, to write and to read, and ask the system if it runs it:
// where it does, that claude runs. Linux refuses the first one and runs the second
// one, so both answers are checked there.
func TestAskWithToken(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 16)
	for name, c := range map[string]struct {
		path  string // path are the folders of the PATH after that of the stand-in.
		tried string // tried are the folders of the claudes that ran before.
		args  []string
		want  string // want is the folder of the claude that runs, or "" for none.
		seen  string // seen are the folders of the claudes that this claude sees as run.
		over  string // over is the folder of a claude that cannot run, or "" for none.
		why   error  // why is the reason.
	}{
		"the next one":       {oneTwo, one, []string{"--resume", "it's"}, two, oneTwo, "", nil},
		"nothing ran before": {oneTwo, "", []string{"x"}, one, one, "", nil},
		"the fixed call":     {oneTwo, one, fixed(), two, oneTwo, "", nil},
		"a link to it":       {"link:" + two, one, []string{"--resume"}, two, oneTwo, "", nil},
		"no program":         {"file:folder:" + rel + ":" + two, one, nil, two, oneTwo, "", nil},
		"a text":             {noLine + ":" + two, one, []string{"it's"}, noLine, one + ":" + noLine, "", nil},
		"no interpreter":     {broken + ":" + two, one, []string{"x"}, two, oneTwo, broken, syscall.ENOENT},
		"a binary":           {binary + ":" + two, one, nil, two, oneTwo, binary, syscall.ENOEXEC},
		"no right to run":    {denied + ":" + two, one, nil, two, oneTwo, denied, syscall.EACCES},
		busy:                 {busy + ":" + two, one, nil, two, oneTwo, busy, syscall.ETXTBSY},
		heldToRead:           {heldToRead + ":" + two, one, nil, two, oneTwo, heldToRead, syscall.ETXTBSY},
		others:               {others + ":" + two, one, nil, two, oneTwo, "", nil},
		"none that can run":  {broken, one, nil, "", "", broken, syscall.ENOENT},
		"nothing left":       {oneTwo, oneTwo, nil, "", "", "", nil},
		"only itself":        {"", "", nil, "", "", "", nil},
		"round and round":    {again + ":" + more, again, nil, "", "", "", nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			m := newMember(t, judgeDir)
			base := testutil.Testdata(t, pathFolder)
			m.check(os.Symlink(filepath.Join(base, "own"), filepath.Join(m.dir, "bin")))
			if name == busy || name == heldToRead || name == others {
				base = m.withProgram(base, name)
			}
			if (name == busy || name == heldToRead) && ranHeld(t, base, name) {
				c.want, c.seen, c.over = name, one+":"+name, ""
			}
			cmd := m.asking("", c.args...)
			cmd.Dir = base
			cmd.Env = append(m.environ(), pathVar+filepath.Join(m.dir, "bin")+":"+under(base, c.path, ""),
				"ASK="+os.Args[0], "FOLDER="+m.dir, "AGENT_TEAM_CLAUDE_TRIED="+under(base, c.tried, fakeName))
			said := ""
			if c.over != "" {
				said = "agent-team: passed over " + under(base, c.over, fakeName) + ": " + c.why.Error() + "\n"
			}
			got, want := m.finish(cmd), answer{1, "", said + "agent-team: " + noOther + "\n"}
			if c.want != "" {
				lines := append([]string{
					strconv.Itoa(cmd.Process.Pid), under(base, c.want, fakeName), under(base, c.seen, fakeName),
				}, c.args...)
				want = answer{0, strings.Join(lines, "\n") + "\n", said}
			}
			if got != want {
				t.Errorf("%+v, want %+v", got, want)
			}
		})
	}
}

// ranHeld runs the claude of the folder name below base, which the test holds open, and reports
// whether the system ran it. A system can refuse a program that is open for writing, with
// ETXTBSY. Linux refuses the one held to write and runs the one held to read.
func ranHeld(t *testing.T, base, name string) bool {
	t.Helper()
	file := filepath.Join(base, name, fakeName)
	err := exec.CommandContext(t.Context(), file).Run() //nolint:gosec // G204: a program of the test.
	if err != nil && !errors.Is(err, syscall.ETXTBSY) {
		t.Fatalf("%s: %v", file, err)
	}
	ran := err == nil
	t.Logf("the system ran the claude held open: %t", ran)
	if runtime.GOOS == "linux" && ran != (name == heldToRead) {
		t.Fatalf("Linux refuses a program held to write and runs one held to read: ran %t", ran)
	}
	return ran
}

// withProgram returns a folder with links to the folders of base, and with the folder name.
// Its claude has the text of that of the folder one. For busy, the test holds it open to
// write to it, and for heldToRead to read it. For others, only other users have the right
// to run it.
func (m *member) withProgram(base, name string) string {
	m.t.Helper()
	const onlyOthers = 0o601
	dir := filepath.Join(m.tmp, name)
	m.check(errors.Join(os.Mkdir(dir, testPerm), os.Symlink(filepath.Join(base, one), filepath.Join(m.tmp, one)),
		os.Symlink(filepath.Join(base, two), filepath.Join(m.tmp, two))))
	text, err := os.ReadFile(filepath.Join(base, one, fakeName)) //nolint:gosec // G304: a program of the test.
	m.check(err)
	program := filepath.Join(dir, fakeName)
	// A process that another test starts has a copy of each open file until its exec, and it would
	// hold the program open to write. So no process starts while the text is written.
	syscall.ForkLock.RLock()
	err = os.WriteFile(program, text, testPerm) //nolint:gosec // G306, G703: a program of the test.
	syscall.ForkLock.RUnlock()
	m.check(err)
	if name == busy {
		m.holdOpen(program, os.O_WRONLY)
	}
	if name == heldToRead {
		m.holdOpen(program, os.O_RDONLY)
	}
	if name == others {
		m.check(os.Chmod(program, onlyOthers)) //nolint:gosec // G302: a program of the test.
	}
	return m.tmp
}

// holdOpen opens file with flag, and closes it when the test ends.
func (m *member) holdOpen(file string, flag int) {
	m.t.Helper()
	f, err := os.OpenFile(file, flag, 0) //nolint:gosec // G304: a program of the test.
	m.check(err)
	m.t.Cleanup(func() { m.check(f.Close()) })
}

// TestStartLine compares the choice of the programs that /bin/sh runs with that of
// bash, which runs a text itself and refuses a binary file.
func TestStartLine(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 4, 4)
	const noStart = 126 // noStart is the exit code of bash for a file that it cannot run.
	compared := testutil.CountCases(t, 4)
	for name, runs := range map[string]bool{noLine: true, late: true, "empty": true, binary: false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			file := testutil.Testdata(t, pathFolder, name, fakeName)
			line := startLine(file, []string{"x"})
			want := []string{file, "x"}
			if runs {
				want = append([]string{"/bin/sh"}, want...)
			}
			//nolint:gosec // a file of the test.
			cmd := exec.CommandContext(t.Context(), "bash", "-c", `exec "$0"`, file)
			out, err := cmd.CombinedOutput() // The exit code tells if bash runs the file.
			if cmd.ProcessState == nil || !cmd.ProcessState.Exited() {
				t.Fatalf("bash gave no answer: %v\n%s", err, out)
			}
			if (cmd.ProcessState.ExitCode() != noStart) != runs || !slices.Equal(line, want) {
				t.Errorf("%q, want %q; bash ends with %v\n%s", line, want, cmd.ProcessState, out)
			}
		})
	}
	// No file, a folder, which nobody can read, and a script with a first line.
	for _, file := range []string{"/gone/claude", t.TempDir(), testutil.Testdata(t, fakeName)} {
		if got := startLine(file, []string{"x"}); !slices.Equal(got, []string{file, "x"}) {
			t.Errorf("%q, want %s with no shell", got, file)
		}
	}
}

// under returns the paths of file in each folder of list, which are folders in base.
// rel stays as it is.
func under(base, list, file string) string {
	if list == "" {
		return ""
	}
	dirs := strings.Split(list, ":")
	for i, d := range dirs {
		if d != rel {
			dirs[i] = filepath.Join(base, d, file)
		}
	}
	return strings.Join(dirs, ":")
}

// TestServeCall compares the real call with the fixed one: its arguments, its
// folders, its input and the names of its variables. The answer has only the keys
// that the plugin reads.
func TestServeCall(t *testing.T) {
	t.Parallel()
	m := newMember(t, judgeDir).start()
	other := fixed()
	other[9] = "/of/the/caller/mcp.json"
	if got := m.ask(aText, other...); got != (answer{0, answered, ""}) {
		t.Fatalf("answer %+v, want %q; log:\n%s", got, answered, m.read(m.dir, "log"))
	}
	folder := filepath.Dir(strings.TrimSpace(m.record(config)))
	if filepath.Dir(folder) != m.dir || !strings.HasPrefix(filepath.Base(folder), "call-") {
		t.Errorf("the folder of the call is %s, want %s/call-*", folder, m.dir)
	}
	args := append(fixed(), "--setting-sources", "")
	args[9] = filepath.Join(folder, mcpFile)
	cwd := strings.TrimSpace(m.record("cwd"))
	for name, want := range map[string]string{
		"args":  strings.Join(args, "\n") + "\n",
		config:  filepath.Join(folder, config) + "\n",
		"stdin": aText,
		"mcp":   `{"mcpServers":{}}`,
		"calls": "call\n",
		"cwd":   filepath.Join(realPath(t, m.tmp), filepath.Base(cwd)) + "\n",
		"names": withShellNames(t, "CLAUDE_CODE_OAUTH_TOKEN", "CLAUDE_CONFIG_DIR", "DISABLE_AUTOUPDATER", "HOME",
			"HTTPS_PROXY", "LANG", "LC_ALL", "PATH", "PWD", "TMPDIR"),
		"config-files": "", "cwd-files": "",
	} {
		if got := m.record(name); got != want {
			t.Errorf("%s of the call: %q, want %q", name, got, want)
		}
	}
	left, err := os.ReadDir(m.tmp)
	if err != nil || len(left) > 0 || len(m.calls()) > 0 {
		t.Errorf("left %v and %v, %v; want nothing of the call", left, m.calls(), err)
	}
}

// withShellNames returns names and the names that /bin/sh, which runs the fake claude, adds to an empty
// environment, in order, one a line, as the fake writes them.
func withShellNames(t *testing.T, names ...string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "/bin/sh", "-c", "env | sed 's/=.*//'")
	cmd.Env = []string{}
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	all := slices.Concat(names, strings.Fields(string(out)))
	slices.Sort(all)
	return strings.Join(slices.Compact(all), "\n") + "\n"
}

func realPath(t *testing.T, path string) string {
	t.Helper()
	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// TestCallEnv checks each name of a variable that the call keeps, and that it keeps no other.
func TestCallEnv(t *testing.T) {
	t.Parallel()
	const (
		names = 20
		other = "=x TERM=x LC=x PATHS=x MY_HOME=x ANTHROPIC_BASE_URL=x ANTHROPIC_API_KEY=x CLAUDE_CONFIG_DIR=x " +
			TriedVar + "=x "
		kept = "PATH=x=y HOME=x USER=x LOGNAME=x SHELL=x LANG=x LANGUAGE=x LC_ALL=x LC_TIME=x TZ=x TMPDIR=x " +
			TokenVar + "=x HTTP_PROXY=x HTTPS_PROXY=x NO_PROXY=x http_proxy=x https_proxy=x no_proxy=x " +
			"SSL_CERT_FILE=x NODE_EXTRA_CA_CERTS="
	)
	got, want := callEnv(strings.Fields(other+kept)), strings.Fields(kept)
	if len(want) != names || !slices.Equal(got, want) {
		t.Errorf("%q, want the %d variables %q", got, names, want)
	}
}

// TestTextIsPlain compares the text that claude reads with that of the caller. A
// text that does not start with a word starts no call.
func TestTextIsPlain(t *testing.T) {
	t.Parallel()
	const noWord = "the text does not start with a word"
	compared := testutil.CountCases(t, 15)
	for text, want := range map[string]string{
		"@x is first":        "(at)x is first",
		"in the @x middle":   "in the (at)x middle",
		"on a line\n@x":      "on a line\n(at)x",
		"two @@x":            "two (at)(at)x",
		"wide \uff20x":       "wide (at)x",
		"small \ufe6bx":      "small (at)x",
		"a /x, !y, #z, &v":   "a /x, !y, #z, &v",
		" You are, \u00fc\n": " You are, \u00fc\n",
		"/x":                 "",
		"!x":                 "",
		"#x":                 "",
		"&x":                 "",
		" \n\t/x":            "",
		"\ufeff/x":           "",
		"\u200b!x":           "",
	} {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			defer compared()
			m := newMember(t, judgeDir)
			got, err := m.inProcess().answer(t.Context(), []byte(text))
			if want == "" {
				if err == nil || err.Error() != noWord || m.record("calls") != "" || signedOut().MatchString(noWord) {
					t.Errorf("%q, %v, calls %q; want %q and no call", got, err, m.record("calls"), noWord)
				}
				return
			}
			if err != nil || m.record("stdin") != want {
				t.Errorf("claude read %q, %v; want %q", m.record("stdin"), err, want)
			}
		})
	}
}

// TestAnswerHasNoToken gives the service answers that have the token. The caller gets
// the error for no answer, and the log does not have the token.
func TestAnswerHasNoToken(t *testing.T) {
	t.Parallel()
	const (
		noAnswer   = "agent-team: claude gave no answer\n"
		withBlanks = "with blanks"
	)
	compared := testutil.CountCases(t, 8)
	for name, c := range map[string]struct {
		keys   string // keys are the keys of the answer after the first one.
		passes bool
	}{
		"text":        {`"result":"it is ` + marked + `."`, false},
		"usage":       {`"result":"yes","usage":{"a":[1,{"b":"` + marked + `"}]}`, false},
		"model":       {`"result":"yes","modelUsage":{"` + marked + `":{}}`, false},
		"escaped":     {`"result":"yes","usage":{"a":"\u006d` + marked[1:] + `"}`, false},
		"two times":   {`"result":"yes","usage":{"a":"` + marked + `","a":1}`, false},
		"another key": {`"result":"yes","session_id":"` + marked + `"`, true},
		"a part":      {`"result":"` + marked[1:] + `"`, true},
		withBlanks:    {`"result":"` + marked + `"`, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			m := newMember(t, judgeDir)
			if name == withBlanks {
				m.token = " \t" + marked + "\r\n"
			}
			m.check(os.WriteFile(filepath.Join(m.home, "answer"), []byte(`{"type":"result",`+c.keys+`}`), testFile))
			m.start()
			got, log := m.ask(aText, fixed()...), m.read(m.dir, "log")
			if (got.code == 0) != c.passes || !c.passes && got != (answer{1, "", noAnswer}) {
				t.Errorf("%+v, want an answer: %t", got, c.passes)
			}
			if strings.Contains(log, marked) || strings.Contains(log, "an answer was refused") == c.passes {
				t.Errorf("an answer passes: %t, log:\n%s", c.passes, log)
			}
		})
	}
}

// TestTokenNowhere checks that the token is in no file, no argument and no output
// of the service and the stand-in, after each kind of end of a call.
func TestTokenNowhere(t *testing.T) {
	t.Parallel()
	m := newMember(t, judgeDir).start()
	texts := make([]string, 0, 10)
	for _, end := range []string{"", fail, login} {
		back := m.turn(end)
		a := m.ask(aText, fixed()...)
		texts = append(texts, a.out, a.err)
		back()
	}
	m.check(os.Remove(filepath.Join(m.home, recordDir, "pid")))
	open := m.hangs()
	compared := 0
	for _, pid := range []int{m.cmd.Process.Pid, m.service(), open.group} {
		args := commandLine(t, pid)
		if args == "" {
			t.Errorf("no arguments of %d", pid)
		}
		texts = append(texts, args)
		compared++
	}
	outputs := strings.Join(append(texts, open.kill()), "\n")
	if strings.Contains(outputs, marked) || !strings.Contains(outputs, "Not logged in") {
		t.Errorf("the outputs have the token, or not each end:\n%s", outputs)
	}
	err := filepath.WalkDir(filepath.Dir(m.home), func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		compared++
		if strings.Contains(m.read(path), marked) {
			t.Errorf("%s has the token", path)
		}
		return nil
	})
	if err != nil || compared < 10 || !strings.Contains(m.record("names"), TokenVar) {
		t.Errorf("compared %d places, %v; want 10 or more, and a call with the token", compared, err)
	}
}

// TestServeLongPath runs a service whose socket has an absolute path that no
// socket can have. The control shows that this path is too long.
func TestServeLongPath(t *testing.T) {
	t.Parallel()
	m := newMember(t, filepath.Join(strings.Repeat("a-long-folder/", 12), judgeDir))
	path := filepath.Join(m.dir, socketFile)
	if len(path) < 145 {
		t.Fatalf("the path has %d bytes, want 145 or more", len(path))
	}
	l, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", path)
	if err == nil {
		t.Errorf("control: a listen on %d bytes works: %v", len(path), l.Close())
	}
	m.start()
	if got := m.ask(aText, fixed()...); got != (answer{0, answered, ""}) {
		t.Errorf("answer %+v, want %q", got, answered)
	}
}

// TestServeModes checks the exact mode of each file that the service makes, while
// a call runs.
func TestServeModes(t *testing.T) {
	t.Parallel()
	m := newMember(t, judgeDir).start()
	m.hangs()
	calls := m.calls()
	if len(calls) != 1 {
		t.Fatalf("folders of calls: %v, want one", calls)
	}
	compared := testutil.CountCases(t, 4)
	for path, want := range map[string]fs.FileMode{
		filepath.Join(m.dir, socketFile): 0o600 | fs.ModeSocket,
		calls[0]:                         0o700 | fs.ModeDir,
		filepath.Join(calls[0], config):  0o700 | fs.ModeDir,
		filepath.Join(calls[0], mcpFile): 0o600,
	} {
		compared()
		info, err := os.Lstat(path)
		if err != nil {
			t.Error(err)
			continue
		}
		if info.Mode() != want {
			t.Errorf("%s has the mode %v, want %v", path, info.Mode(), want)
		}
	}
	// sh of Linux and of macOS write a different number of zeros.
	if got := strings.TrimLeft(m.record("umask"), "0"); got != "77\n" {
		t.Errorf("claude has the umask %q, want 077", got)
	}
}

// TestResult gives the output of claude and its exit to the service. Only a whole
// answer of a call with no failure passes.
func TestResult(t *testing.T) {
	t.Parallel()
	const (
		good   = `{"type":"result","is_error":false,"result":"yes"}`
		failed = `{"type":"result","is_error":true,"result":"yes"}`
		words  = "Not logged in"
	)
	compared := testutil.CountCases(t, 14)
	for _, c := range []struct {
		out, errOut string
		end         error
		want        error
	}{
		{good, "", nil, nil},
		{good, "", os.ErrProcessDone, errNoAnswer},
		{failed, "", nil, errNoAnswer},
		{`{"type":"result","is_error":false,"result":""}`, "", nil, errNoAnswer},
		{"yes", "", nil, errNoAnswer},
		{words, "", nil, errLogin},
		{failed, words, nil, errLogin},
		{failed, "You are not logged in.", nil, errLogin},
		{failed, "Not signed in", nil, errLogin},
		{failed, "To authenticate, open a page", nil, errLogin},
		{failed, "run /login now", nil, errLogin},
		{failed, "see /logins", nil, errNoAnswer},
		{failed, "cannot logged in", nil, errNoAnswer},
		// The words are in a key that is no text of claude on its login.
		{`{"type":"result","is_error":true,"result":"yes","session_id":"` + words + `"}`, "", nil, errNoAnswer},
	} {
		compared()
		got, err := result(&output{kept: []byte(c.out)}, []byte(c.errOut), c.end)
		if !errors.Is(err, c.want) || (err == nil) != (string(got) == good) {
			t.Errorf("%s, %q with the end %v: %s, %v; want %v", c.out, c.errOut, c.end, got, err, c.want)
		}
	}
}

// TestCallFolderIsNew puts entries into the places of a call before the call.
func TestCallFolderIsNew(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 3)
	fill := func(m *member, folder string) {
		m.check(os.MkdirAll(filepath.Join(folder, config), testPerm))
		m.check(os.WriteFile(filepath.Join(folder, config, "settings.json"), []byte("{}"), testFile))
		m.check(os.WriteFile(filepath.Join(folder, mcpFile), []byte("before"), testFile))
	}
	t.Run("a fixed name", func(t *testing.T) {
		t.Parallel()
		defer compared()
		m := newMember(t, judgeDir)
		fill(m, filepath.Join(m.dir, "call"))
		m.start()
		got := m.ask(aText, fixed()...)
		if got.code != 0 || m.record("config-files") != "" || m.record("mcp") != `{"mcpServers":{}}` {
			t.Errorf("%+v, config folder %q, servers %q; want an answer of an empty call",
				got, m.record("config-files"), m.record("mcp"))
		}
	})
	t.Run("the name of the call", func(t *testing.T) {
		t.Parallel()
		defer compared()
		m := newMember(t, judgeDir)
		fill(m, filepath.Join(m.dir, "call-known"))
		s := m.inProcess()
		s.name = func() string { return "call-known" }
		got, err := s.call(t.Context(), []byte(aText))
		if !errors.Is(err, errNoStart) || got != nil || m.record("calls") != "" {
			t.Errorf("%q, %v, calls %q; want %q and no call", got, err, m.record("calls"), errNoStart)
		}
		if m.read(m.dir, "call-known", mcpFile) != "before" {
			t.Error("the service changed or removed a folder that is not its own")
		}
	})
	t.Run("of an older service", func(t *testing.T) {
		t.Parallel()
		defer compared()
		m := newMember(t, judgeDir)
		target := t.TempDir()
		fill(m, target)
		fill(m, filepath.Join(m.dir, "call-old"))
		m.check(os.Symlink(target, filepath.Join(m.dir, "call-link")))
		m.start()
		if left := m.calls(); len(left) > 0 || m.read(target, mcpFile) != "before" {
			t.Errorf("left %v, want none and the target of the link", left)
		}
	})
}

// inProcess returns a service of the member in the process of the test, with no log.
func (m *member) inProcess() *service {
	return newService(&ServeOptions{
		Dir: m.dir, Claude: testutil.Testdata(m.t, fakeName), Environ: m.environ(),
	}, m.limits)
}

// signedOut is the pattern with which the plugin finds a missing login. It then
// makes no more calls. sidecall.py of the plugin has it as _SIGNED_OUT_RE.
func signedOut() *regexp.Regexp {
	return regexp.MustCompile(`To authenticate|/login\b|\b[Nn]ot (?:logged|signed) in`)
}

// TestServeLimits goes past each limit, and through each other failure of a call.
// Only the text for a missing login has the words that pause the plugin.
func TestServeLimits(t *testing.T) {
	t.Parallel()
	full := defaultLimits()
	compared := testutil.CountCases(t, 9)
	for name, c := range map[string]struct {
		text, turn string
		change     func(*limits)
		want       string
	}{
		"text":   {strings.Repeat("x", full.text+1), "", nil, "the text is longer than 32 KiB"},
		"most":   {strings.Repeat("x", full.text), "", nil, ""},
		"empty":  {" \n", "", nil, "the text is empty"},
		"answer": {aText, "large", nil, "the answer is too long"},
		"call":   {aText, hang, func(l *limits) { l.call = time.Second }, "no answer in the time limit"},
		"fail":   {aText, fail, nil, "claude gave no answer"},
		"login":  {aText, login, nil, "Not logged in"},
		// A child of claude holds the output for longer than the time of the stand-in.
		"holder": {aText, "holder", func(l *limits) { l.ask = 10 * time.Second }, "claude gave no answer"},
		"stand-in": {
			aText, hang, func(l *limits) { l.ask = time.Second },
			"the service of the judge ended with no answer",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			m := newMember(t, judgeDir)
			if c.change != nil {
				c.change(&m.limits)
			}
			m.turn(c.turn)
			m.start()
			got, want := m.ask(c.text, fixed()...), answer{0, answered, ""}
			if c.want != "" {
				want = answer{1, "", "agent-team: " + c.want + "\n"}
			}
			if got != want {
				t.Errorf("%+v, want %+v", got, want)
			}
			if signedOut().MatchString(got.err) != (c.turn == login) {
				t.Errorf("%q pauses the plugin: %t", got.err, c.turn != login)
			}
		})
	}
}

// TestServeCounts checks the two limits on the number of calls: one at a time, and
// the calls of one hour.
func TestServeCounts(t *testing.T) {
	t.Parallel()
	m := newMember(t, judgeDir)
	m.limits.hourly = 2
	m.start()
	open := m.hangs()
	busy := m.ask(aText, fixed()...)
	first := open.kill()
	second, third := m.ask(aText, fixed()...), m.ask(aText, fixed()...)
	for _, c := range []struct{ got, want string }{
		{busy.err, "agent-team: another call runs\n"},
		{first, "agent-team: claude gave no answer\n"},
		{second.out, answered},
		{third.err, "agent-team: there were 2 calls in the last hour\n"},
	} {
		if c.got != c.want || signedOut().MatchString(c.got) {
			t.Errorf("%q, want %q", c.got, c.want)
		}
	}
}

// TestEnterForgetsAfterAnHour checks that the limit is on the last hour, and not on
// the life of the service.
func TestEnterForgetsAfterAnHour(t *testing.T) {
	t.Parallel()
	s := &service{limits: limits{hourly: 1}, last: []time.Time{time.Now().Add(-time.Hour - time.Second)}}
	err := s.enter()
	if err != nil {
		t.Errorf("a call after an hour: %v", err)
	}
	s.leave()
	err = s.enter()
	if err == nil {
		t.Error("a second call in the hour passes")
	}
}

// loop is the loop of a service in the process of the test.
type loop struct {
	dial func() net.Conn // dial connects to the service.
	end  func() bool     // end ends the loop, and reports whether it ended.
}

func inLoop(t *testing.T, s *service) loop {
	t.Helper()
	// The path of t.TempDir can be too long for a socket.
	dir, err := os.MkdirTemp("", "j") //nolint:usetesting // See above.
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		bad := os.RemoveAll(dir)
		if bad != nil {
			t.Error(bad)
		}
	})
	path := filepath.Join(dir, socketFile)
	l, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.run(ctx, l)
	}()
	end := func() bool {
		cancel()
		select {
		case <-done:
			return true
		case <-time.After(settle):
			return false
		}
	}
	t.Cleanup(func() { end() })
	dial := func() net.Conn {
		c, err := (&net.Dialer{}).DialContext(t.Context(), "unix", path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Close() }) //nolint:errcheck // It is a test client.
		return c
	}
	return loop{dial, end}
}

// TestServiceAnswers runs a call, and a text that does not end, through the loop of
// the service.
func TestServiceAnswers(t *testing.T) {
	t.Parallel()
	m := newMember(t, judgeDir)
	var out strings.Builder
	err := exchange(inLoop(t, m.inProcess()).dial(), []byte(aText), &out, defaultLimits())
	if err != nil || out.String() != answered {
		t.Errorf("%q, %v; want %q", &out, err, answered)
	}
	m.limits.read = 200 * time.Millisecond
	slow, err := io.ReadAll(inLoop(t, m.inProcess()).dial())
	if want := `{"error":"the text did not come in 0.2 seconds"}` + "\n"; err != nil || string(slow) != want {
		t.Errorf("%q, %v; want %q", slow, err, want)
	}
}

// TestServiceEndsWhileItReads ends the loop while a caller has sent only a part of
// its text. The time for the text does not hold the end up.
func TestServiceEndsWhileItReads(t *testing.T) {
	t.Parallel()
	m := newMember(t, judgeDir)
	m.limits.read = time.Hour
	l := inLoop(t, m.inProcess())
	_, err := l.dial().Write([]byte("a part"))
	if err != nil {
		t.Fatal(err)
	}
	if !l.end() {
		t.Error("the service waits for the rest of the text")
	}
}

// TestServeRefuses checks the start of a service that cannot work. It ends before
// it changes its process.
func TestServeRefuses(t *testing.T) {
	t.Parallel()
	const (
		none     = "the judge is off: there is no token"
		relative = "the judge is off: the folder and claude need an absolute path"
	)
	token := []string{TokenVar + "=" + marked}
	var never context.Context // never is a nil context.
	err := Serve(never, nil)
	if err == nil || err.Error() != none {
		t.Errorf("no options: %v, want %q", err, none)
	}
	for _, c := range []struct {
		o    *ServeOptions
		want string
	}{
		{&ServeOptions{Dir: "/d", Claude: "/c"}, none},
		{&ServeOptions{Dir: "/d", Claude: "/c", Environ: []string{TokenVar + "="}}, none},
		{&ServeOptions{Dir: "/d", Claude: "/c", Environ: []string{TokenVar + "=" + sixBlanks}}, none},
		{&ServeOptions{Dir: "d", Claude: "/c", Environ: token}, relative},
		{&ServeOptions{Dir: "/d", Claude: "c", Environ: token}, relative},
	} {
		err := Serve(t.Context(), c.o)
		if err == nil || err.Error() != c.want {
			t.Errorf("%+v: %v, want %q", c.o, err, c.want)
		}
	}
}

// TestAskWithNoService checks the text of the stand-in when the service is gone,
// and when it never was there.
func TestAskWithNoService(t *testing.T) {
	t.Parallel()
	const want = "agent-team: the service of the judge does not answer: see the file log in "
	m := newMember(t, judgeDir)
	first := m.ask(aText, fixed()...)
	m.start()
	m.check(syscall.Kill(m.service(), syscall.SIGKILL))
	if !until(func() bool { return !runs(m.t, m.service()) }) {
		t.Fatal("the service still runs")
	}
	for _, got := range []answer{first, m.ask(aText, fixed()...)} {
		if got != (answer{1, "", want + m.dir + "\n"}) || signedOut().MatchString(got.err) {
			t.Errorf("%+v, want %q", got, want+m.dir)
		}
	}
}
