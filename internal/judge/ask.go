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
}

// Ask is the claude of a hook. For the one model call of the plugin it passes the
// text to [Serve] and writes the answer. --help names the flags of that call, and
// --version is that of the real claude. Each other call returns an error, and so
// does a call with no answer. A nil o has no arguments. No error but that of a
// missing login says that there is no login.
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

// version runs claude --version with the next claude on the PATH that is not the
// stand-in.
func version(o *AskOptions) error {
	own, _ := os.Stat(filepath.Join(o.Dir, path.Dir(StandInFile))) //nolint:errcheck // No folder, no stand-in.
	for _, dir := range filepath.SplitList(value(o.Environ, varPath)) {
		info, err := os.Stat(dir)
		if err != nil || !filepath.IsAbs(dir) || os.SameFile(own, info) {
			continue
		}
		found, err := exec.LookPath(filepath.Join(dir, program))
		if err != nil {
			continue
		}
		cmd := exec.CommandContext(context.Background(), found, "--version") //nolint:gosec // G204: claude of the PATH.
		cmd.Env, cmd.Stdout = o.Environ, o.Stdout
		err = cmd.Run()
		if err != nil {
			return fmt.Errorf("%s --version: %w", found, err)
		}
		return nil
	}
	return errNoVersion
}

// put writes text to w.
func put(w io.Writer, text string) error {
	_, err := io.WriteString(w, text)
	if err != nil {
		return fmt.Errorf("write: %w", err)
	}
	return nil
}
