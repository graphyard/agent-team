// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package judge

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	folderPerm = 0o700
	filePerm   = 0o600
	// outputDelay is the time that claude gets to close its output after its end.
	outputDelay = 2 * time.Second

	// groupScript runs the program of its arguments. A small shell in the same
	// group reads a pipe that the service holds. The pipe closes at the end of
	// the call and at each end of the service, also after a kill, and then the
	// shell ends the group.
	groupScript = `(read -r _ <&3; kill -s KILL -- "-$$") </dev/null >/dev/null 2>&1 & exec "$@" 3<&-`
)

// callName returns a new random name for the folder of a call.
func callName() string { return callPrefix + rand.Text() }

// callFiles are the files of one call. They are new: an entry that was there
// before the call can choose where the call sends its login.
type callFiles struct {
	dir    string // dir is the folder of the call. It holds config and mcp.
	config string // config is the empty config folder.
	mcp    string // mcp is the file with no MCP server.
	work   string // work is the empty working folder, outside the project.
}

// newCallFiles makes the files of a call in the new folder dir. It returns an
// error when dir is there, and then it changes nothing in it.
func newCallFiles(dir string) (*callFiles, error) {
	err := os.Mkdir(dir, folderPerm)
	if err != nil {
		return nil, err //nolint:wrapcheck // The error names the folder.
	}
	f := &callFiles{dir: dir, config: filepath.Join(dir, "config"), mcp: filepath.Join(dir, "mcp.json")}
	err = os.Mkdir(f.config, folderPerm)
	if err == nil {
		err = os.WriteFile(f.mcp, []byte(`{"mcpServers":{}}`), filePerm)
	}
	if err == nil {
		f.work, err = os.MkdirTemp("", "agent-team-judge-")
	}
	if err != nil {
		return nil, errors.Join(err, f.remove())
	}
	return f, nil
}

// remove removes the files of the call.
func (f *callFiles) remove() error { return errors.Join(os.RemoveAll(f.dir), os.RemoveAll(f.work)) }

// call runs claude with text as its input, and returns its answer.
func (s *service) call(ctx context.Context, text []byte) ([]byte, error) {
	f, err := newCallFiles(filepath.Join(s.dir, s.name()))
	if err != nil {
		s.sayf("the files of the call: %v", err)
		return nil, errNoStart
	}
	defer func() {
		bad := f.remove()
		if bad != nil {
			s.sayf("the files of the call: %v", bad)
		}
	}()
	read, hold, err := os.Pipe()
	if err != nil {
		s.sayf("the pipe of the call: %v", err)
		return nil, errNoStart
	}
	defer hold.Close() //nolint:errcheck // Nothing was written.
	ctx, cancel := context.WithTimeoutCause(ctx, s.limits.call, errTime)
	defer cancel()
	out, errOut := output{most: s.limits.answer}, output{most: s.limits.answer}
	cmd := s.command(ctx, f)
	cmd.Stdin, cmd.Stdout, cmd.Stderr, cmd.ExtraFiles = bytes.NewReader(text), &out, &errOut, []*os.File{read}
	err = cmd.Start()
	_ = read.Close() //nolint:errcheck // Nothing was read.
	if err != nil {
		s.sayf("claude: %v", err)
		return nil, errNoStart
	}
	err = cmd.Wait()
	if ctx.Err() != nil {
		return nil, context.Cause(ctx) //nolint:wrapcheck // It is errTime or the end of the member.
	}
	answer, err := result(&out, errOut.kept, err)
	if err == nil && has(answer, token(s.env)) {
		s.sayf("an answer was refused")
		return nil, errNoAnswer
	}
	return answer, err
}

// plain returns text in a form that claude reads as plain text, or an error when
// text does not start with a word. Each text of the plugin starts with one.
func plain(text []byte) ([]byte, error) {
	for _, sign := range []string{"@", "\uff20", "\ufe6b"} {
		text = bytes.ReplaceAll(text, []byte(sign), []byte("(at)"))
	}
	first, _ := utf8.DecodeRune(bytes.TrimSpace(text))
	if first != '(' && !unicode.IsLetter(first) {
		return nil, fmt.Errorf("%w does not start with a word", errText)
	}
	return text, nil
}

// has reports whether a key or a text of the JSON value data has word in it.
func has(data []byte, word string) bool {
	d := json.NewDecoder(bytes.NewReader(data))
	for {
		t, err := d.Token()
		if err != nil {
			return false
		}
		if text, ok := t.(string); ok && strings.Contains(text, word) {
			return true
		}
	}
}

// command returns the program of the one call. The caller chooses no part of it. The
// end of ctx kills claude, and the pipe of groupScript then ends its group.
func (s *service) command(ctx context.Context, f *callFiles) *exec.Cmd {
	args := append([]string{"-c", groupScript, "sh", s.claude}, callArgs(f.mcp)...)
	// The call reads no settings: those of a folder can decide where a call goes.
	args = append(args, "--setting-sources", "")
	cmd := exec.CommandContext(ctx, "/bin/sh", args...) //nolint:gosec // G204: the claude of the member.
	cmd.Dir = f.work
	cmd.Env = slices.Concat(s.env, []string{"CLAUDE_CONFIG_DIR=" + f.config, "DISABLE_AUTOUPDATER=1"})
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = outputDelay
	return cmd
}

// result returns the answer in the output of claude, which ended with end: a new
// object with only the keys that the plugin reads. The error for a failure has no
// text of claude.
func result(out *output, errOut []byte, end error) ([]byte, error) {
	if out.full {
		return nil, errLong
	}
	var r struct {
		Type    string          `json:"type"`
		IsError bool            `json:"is_error"`
		Result  string          `json:"result"`
		Usage   json.RawMessage `json:"usage,omitempty"`
		Models  json.RawMessage `json:"modelUsage,omitempty"` //nolint:tagliatelle // Claude's key.
	}
	bad := json.Unmarshal(out.kept, &r)
	if end == nil && bad == nil && !r.IsError && r.Result != "" {
		data, err := json.Marshal(r)
		if err != nil {
			return nil, fmt.Errorf("the answer: %w", err)
		}
		return data, nil
	}
	signedOut := regexp.MustCompile(`To authenticate|/login\b|\b[Nn]ot (?:logged|signed) in`)
	if signedOut.Match(errOut) || signedOut.MatchString(r.Result) || bad != nil && signedOut.Match(out.kept) {
		return nil, errLogin
	}
	return nil, errNoAnswer
}

// output keeps the first most bytes that a program writes.
type output struct {
	kept []byte
	most int
	full bool // full tells that there was more.
}

// Write keeps what fits of p, and takes all of it, so that the program goes on.
func (o *output) Write(p []byte) (int, error) {
	room := min(o.most-len(o.kept), len(p))
	o.full = o.full || room < len(p)
	o.kept = append(o.kept, p[:room]...)
	return len(p), nil
}
