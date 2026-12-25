// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package teamcore starts and stops the herdr core of a built session, and
// runs hc on it. It knows a core by the session folder in the environment of
// its process. It never asks hc whether a core runs, because hc starts a
// stopped core.
package teamcore

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/graphyard/agent-team/internal/session"
)

// Names of the variables that the commands read or set.
const (
	varSession    = "HC_SESSION"
	varConfigHome = "XDG_CONFIG_HOME"
	varStateHome  = "XDG_STATE_HOME"
	varToken      = "CLAUDE_CODE_OAUTH_TOKEN" //nolint:gosec // G101: the name of a variable, not a value.
	varConfigDir  = "CLAUDE_CONFIG_DIR"
	varUserConfig = "AGENT_TEAM_USER_CLAUDE_DIR"
	varHome       = "HOME"
	varPath       = "PATH"

	// prefixHC starts the name of each variable of herdr.
	prefixHC = "HC_"
)

const (
	progHC     = "hc"
	progClaude = "claude"

	// tokenMark stands in place of the token in each text that start prints.
	tokenMark = "<token>"
	// killDelay is the time that a program gets to end after an interrupt.
	killDelay = 5 * time.Second

	filePerm = 0o600
	dirPerm  = 0o700
)

var errNotOnPath = errors.New("not on the PATH")

// Host is the system that a command works on: the environment of the caller,
// its streams and the running processes. The zero value has an empty
// environment and no streams, and reads the processes of the system. A nil Host
// is the zero value. The commands do not change a Host. It is safe for
// concurrent use when its streams are.
type Host struct {
	// Environ is the environment of the caller, as [os.Environ] returns it.
	Environ []string
	// Proc is the folder with the processes; "" is /proc.
	Proc string
	// Stdin goes to hc in [Host.HC]; nil is empty.
	Stdin io.Reader
	// Stdout and Stderr get the output of the commands; nil discards it.
	Stdout, Stderr io.Writer

	// run runs a program; nil is runProgram. A test puts its fake here.
	run func(context.Context, *program) (int, error)
}

// program is one run of a program.
type program struct {
	path           string
	args, env      []string
	dir            string // dir is the working folder; "" is the one of the caller.
	stdin          io.Reader
	stdout, stderr io.Writer
}

// withDefaults returns a copy of h, or of the zero Host for nil, with a value in
// each field but Stdin.
func (h *Host) withDefaults() *Host {
	var c Host
	if h != nil {
		c = *h
	}
	if c.Proc == "" {
		c.Proc = "/proc"
	}
	if c.Stdout == nil {
		c.Stdout = io.Discard
	}
	if c.Stderr == nil {
		c.Stderr = io.Discard
	}
	if c.run == nil {
		c.run = runProgram
	}
	return &c
}

// sayf prints a message for the user. A stream that cannot take it does not stop
// the command.
func sayf(w io.Writer, format string, a ...any) {
	_, _ = fmt.Fprintf(w, format, a...) //nolint:errcheck // The doc comment has the reason.
}

// orBackground returns ctx, or a context that never ends for nil.
func orBackground(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

// runProgram runs p and returns its exit code. An end of ctx interrupts it. The
// error is not nil when p did not run, or when a signal ended it.
func runProgram(ctx context.Context, p *program) (int, error) {
	cmd := exec.CommandContext(ctx, p.path, p.args...) //nolint:gosec // G204: hc or claude from the PATH.
	cmd.Env, cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = p.env, p.dir, p.stdin, p.stdout, p.stderr
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = killDelay
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.Exited() {
		return exit.ExitCode(), nil
	}
	if err != nil {
		return 1, fmt.Errorf("run %s: %w", filepath.Base(p.path), err)
	}
	return 0, nil
}

// answer is the end of a program: its output and its exit code. For a program
// that did not run, the code is 1 and stderr has the reason.
type answer struct {
	stdout, stderr string
	code           int
}

// text returns the output of a program that failed.
func (a answer) text() string { return strings.TrimSpace(a.stderr + a.stdout) }

// ask runs the program path and returns its answer.
func (h *Host) ask(ctx context.Context, path string, env []string, args ...string) answer {
	return h.askIn(ctx, "", path, env, args...)
}

// askIn is ask in the working folder dir.
func (h *Host) askIn(ctx context.Context, dir, path string, env []string, args ...string) answer {
	var out, errOut bytes.Buffer
	code, err := h.run(ctx, &program{path: path, args: args, env: env, dir: dir, stdout: &out, stderr: &errOut})
	if err != nil {
		sayf(&errOut, "%v\n", err)
	}
	return answer{out.String(), errOut.String(), code}
}

// find returns the path of the program name on the PATH of the caller.
func (h *Host) find(name string) (string, error) {
	for _, dir := range filepath.SplitList(value(h.Environ, varPath)) {
		if !filepath.IsAbs(dir) {
			continue
		}
		file, err := exec.LookPath(filepath.Join(dir, name))
		if err == nil {
			return file, nil
		}
	}
	return "", fmt.Errorf("%s is %w", name, errNotOnPath)
}

// entry returns the variable name with the value v, as an environment holds it.
func entry(name, v string) string { return name + "=" + v }

// value returns the value of the variable name in env, or "". The last entry
// counts, as in [exec.Cmd].
func value(env []string, name string) string {
	for _, kv := range slices.Backward(env) {
		if k, v, _ := strings.Cut(kv, "="); k == name {
			return v
		}
	}
	return ""
}

// without returns a copy of env without each variable whose name drop accepts.
func without(env []string, drop func(name string) bool) []string {
	return slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return drop(name)
	})
}

// coreEnv returns env for hc on the core name of the session s: with no other
// variable of herdr, which can choose another core or terminal, and without the
// token of the members, which only hc server start gets.
func coreEnv(env []string, s *session.Session, name string) []string {
	return core{name: name, config: s.ConfigHome, state: s.StateHome}.ownEnv(env)
}

// hasToken reports whether the variable name holds the token of the members.
func hasToken(name string) bool { return name == varToken || name == session.MemberEnvVar }

// withoutCore returns env without the variables that choose a core, and without
// the token.
func withoutCore(env []string) []string {
	return without(env, func(n string) bool {
		return strings.HasPrefix(n, prefixHC) || n == varConfigHome || n == varStateHome || hasToken(n)
	})
}

// mask replaces each token in text: the token of the caller, unless it is "",
// and each text with the form of a token of Claude, because a member can show
// another one. A screen can wrap a token: one line end, with blanks and frame
// characters around it, can stand between two of its characters. A blank inside
// a line ends the token, so the words after it stay.
func mask(text, token string) string {
	const (
		wrap  = `(?:[ \t│]*\n[ \t│]*)?`
		start = "sk-ant-"
	)
	wrapped := func(s string) string {
		chars := strings.Split(s, "")
		for i, c := range chars {
			chars[i] = regexp.QuoteMeta(c)
		}
		return strings.Join(chars, wrap)
	}
	if token != "" {
		text = regexp.MustCompile(wrapped(token)).ReplaceAllLiteralString(text, tokenMark)
	}
	return regexp.MustCompile(wrapped(start)+`(?:`+wrap+`[A-Za-z0-9_-])*`).ReplaceAllLiteralString(text, tokenMark)
}

// masked runs do with a copy of h whose streams mask the token. The error of do
// masks it too.
func (h *Host) masked(do func(h *Host) error) error {
	h = h.withDefaults()
	token := value(h.Environ, varToken)
	h.Stdout, h.Stderr = maskWriter{h.Stdout, token}, maskWriter{h.Stderr, token}
	err := do(h)
	if err != nil {
		return &maskedError{err, token}
	}
	return nil
}

// maskWriter masks the token in each text that goes to w. Each text comes in
// one Write.
type maskWriter struct {
	w     io.Writer
	token string
}

func (m maskWriter) Write(p []byte) (int, error) {
	_, err := io.WriteString(m.w, mask(string(p), m.token))
	if err != nil {
		return 0, fmt.Errorf("write: %w", err)
	}
	return len(p), nil
}

// maskedError is an error whose text has no token.
type maskedError struct {
	err   error
	token string
}

func (e *maskedError) Error() string { return mask(e.err.Error(), e.token) }
func (e *maskedError) Unwrap() error { return e.err }
