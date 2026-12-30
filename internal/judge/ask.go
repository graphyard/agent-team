// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package judge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

// AskOptions are the inputs of [Ask]. The zero value has no arguments, which Ask
// refuses. An AskOptions is safe for concurrent reads.
type AskOptions struct {
	// Dir is the judge folder of the member.
	Dir string
	// Args are the arguments of claude.
	Args []string
	// Environ is the environment of the caller.
	Environ []string
	// Stdin has the text; nil is empty.
	Stdin io.Reader
	// Stdout gets the answer; nil discards it.
	Stdout io.Writer
	// Stderr gets one line for each program claude that cannot run; nil discards it.
	Stderr io.Writer
}

// Ask is the claude of a hook, which has no token. For the one model call of the
// plugin it passes the text to [Serve] and writes the answer. --help names the flags
// of that call. Each other call returns an error, and so does a call with no answer.
// A nil o has no arguments. No error but that of a missing login says that there is
// no login.
//
// A caller with a token is no hook. It can be the start of a member whose claude looks
// for the next claude on the PATH. So Ask replaces the process by the next claude that
// did not run for this start, with the same arguments, and returns only an error. With
// or without a token, --version is that of the next claude. A claude that is a text with
// no "#!" line runs by /bin/sh, as in a shell. For each program that cannot run, Ask
// writes a line and goes on. A file that this user has no right to run is no program.
//
// Ask changes the working folder of the process for the model call. Not safe for
// concurrent use.
func Ask(o *AskOptions) error { return askWithin(o, defaultLimits()) }

// askWithin is Ask with the limits l.
func askWithin(o *AskOptions, l limits) error {
	if o == nil {
		return errForm
	}
	stdin, stdout := o.Stdin, o.Stdout
	if stdin == nil {
		stdin = bytes.NewReader(nil)
	}
	if stdout == nil {
		stdout = io.Discard
	}
	switch {
	case slices.Equal(o.Args, []string{"--version"}):
		return version(o)
	case token(o.Environ) != "":
		return next(o)
	case slices.Equal(o.Args, []string{"--help"}):
		return put(stdout, "This claude only passes on the model call of TokenEconomizer, with these flags:\n"+
			"  --strict-mcp-config\n  --mcp-config\n  --no-session-persistence\n  --safe-mode\n")
	case !sameForm(o.Args):
		return errForm
	default:
	}
	text, err := io.ReadAll(io.LimitReader(stdin, int64(l.text)+1))
	if err != nil {
		return fmt.Errorf("read the text: %w", err)
	}
	err = os.Chdir(o.Dir)
	if err != nil {
		return fmt.Errorf("%w %s", errNoService, o.Dir)
	}
	c, err := (&net.Dialer{Timeout: l.ask}).DialContext(context.Background(), "unix", socketFile)
	if err != nil {
		return fmt.Errorf("%w %s", errNoService, o.Dir)
	}
	return exchange(c, text, stdout, l)
}

// exchange sends text to the service at c and writes its answer to out. It closes
// c.
func exchange(c net.Conn, text []byte, out io.Writer, l limits) error {
	defer c.Close()                          //nolint:errcheck // The reply is there, or errNoReply tells it.
	_ = c.SetDeadline(time.Now().Add(l.ask)) //nolint:errcheck // The read has the error.
	// A service that refuses a long text closes before the end of the write, and
	// its reply has the reason.
	_, _ = c.Write(text) //nolint:errcheck // As above.
	if u, ok := c.(*net.UnixConn); ok {
		_ = u.CloseWrite() //nolint:errcheck // As above.
	}
	var r reply
	err := json.NewDecoder(c).Decode(&r)
	if err != nil {
		return errNoReply
	}
	if r.Error != "" {
		return errors.New(r.Error) //nolint:err113 // The text comes from the service.
	}
	return put(out, string(r.Answer)+"\n")
}

// next replaces the process by the first claude on the PATH that did not run before
// for this start. Each one that it runs goes into TriedVar, so a chain of claudes
// that look for each other ends.
func next(o *AskOptions) error {
	tried := filepath.SplitList(value(o.Environ, TriedVar))
	for _, found := range claudesIn(otherFolders(o)) {
		if slices.ContainsFunc(tried, func(t string) bool { return sameFile(t, found) }) {
			continue
		}
		line := startLine(found, o.Args)
		env := with(o.Environ, TriedVar, append(tried, found))
		// Exec returns only when the program cannot run.
		passOver(o, found, syscall.Exec(line[0], line, env)) //nolint:gosec // G204: as below.
	}
	return errNoOther
}

// passOver writes that the program found cannot run because of err.
func passOver(o *AskOptions, found string, err error) {
	if reason, ok := errors.AsType[syscall.Errno](err); ok {
		err = reason // The error of a child has the path too.
	}
	if o.Stderr != nil {
		//nolint:errcheck // The next one can run without this line.
		_, _ = fmt.Fprintf(o.Stderr, "agent-team: passed over %s: %v\n", found, err)
	}
}

// version runs claude --version with the next claude on the PATH. That one gets a
// PATH with no stand-in, so when it looks for the next claude, it finds a real one.
func version(o *AskOptions) error {
	dirs := otherFolders(o)
	for _, found := range claudesIn(dirs) {
		line := startLine(found, o.Args)
		//nolint:gosec // G204: claude of the PATH.
		cmd := exec.CommandContext(context.Background(), line[0], line[1:]...)
		cmd.Env, cmd.Stdout = with(o.Environ, varPath, dirs), o.Stdout
		err := cmd.Start()
		if err != nil {
			passOver(o, found, err)
			continue
		}
		err = cmd.Wait()
		if err != nil {
			return fmt.Errorf("%s --version: %w", found, err)
		}
		return nil
	}
	return errNoOther
}

// startLine returns the words that start the program found with args. The kernel cannot
// run a text with no "#!" line, so /bin/sh gets it. As bash does it, a file with a
// zero byte in its first line is no text.
func startLine(found string, args []string) []string {
	const looked = 80
	line := append([]string{found}, args...)
	f, err := os.Open(found) //nolint:gosec // G304: a claude of the PATH.
	if err != nil {
		return line
	}
	defer f.Close() //nolint:errcheck // Nothing was written.
	start, err := io.ReadAll(io.LimitReader(f, looked))
	first, _, _ := bytes.Cut(start, []byte("\n"))
	if err != nil || bytes.HasPrefix(first, []byte("#!")) || bytes.IndexByte(first, 0) >= 0 {
		return line
	}
	return append([]string{"/bin/sh"}, line...)
}

// otherFolders returns the folders of the PATH but that of the stand-in.
func otherFolders(o *AskOptions) []string {
	own := filepath.Join(o.Dir, path.Dir(StandInFile))
	return slices.DeleteFunc(filepath.SplitList(value(o.Environ, varPath)), func(dir string) bool {
		return sameFile(own, dir)
	})
}

// claudesIn returns the path of the claude in each folder of dirs that is an absolute
// path and has one.
func claudesIn(dirs []string) []string {
	var claudes []string
	for _, dir := range dirs {
		found, err := exec.LookPath(filepath.Join(dir, program))
		if err == nil && filepath.IsAbs(dir) {
			claudes = append(claudes, found)
		}
	}
	return claudes
}

// sameFile reports whether a and b are paths of one file or folder.
func sameFile(a, b string) bool {
	one, err := os.Stat(a)
	if err != nil {
		return false
	}
	other, err := os.Stat(b)
	return err == nil && os.SameFile(one, other)
}

// with returns env with the variable name, which has the paths list.
func with(env []string, name string, list []string) []string {
	env = slices.DeleteFunc(slices.Clone(env), func(kv string) bool { return strings.HasPrefix(kv, name+"=") })
	return append(env, name+"="+strings.Join(list, string(filepath.ListSeparator)))
}

// put writes text to w.
func put(w io.Writer, text string) error {
	_, err := io.WriteString(w, text)
	if err != nil {
		return fmt.Errorf("write: %w", err)
	}
	return nil
}
