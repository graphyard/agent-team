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
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	// parentLook is the time between two looks at the parent of the service.
	parentLook = 500 * time.Millisecond
	// callPrefix starts the name of the folder of a call.
	callPrefix = "call-"
	socketPerm = 0o600
	// privateMask keeps each file of a call from the other users.
	privateMask = 0o077
)

// ServeOptions are the inputs of [Serve]. The zero value has no token, so Serve
// returns an error for it. A ServeOptions is safe for concurrent reads.
type ServeOptions struct {
	// Dir is the absolute path of the judge folder of the member.
	Dir string
	// Claude is the absolute path of the real claude.
	Claude string
	// Parent is the PID of the member.
	Parent int
	// Environ is the environment of the caller, with the token.
	Environ []string
	// Log gets one line for each start, end and call; nil discards it.
	Log io.Writer
}

// Serve makes the model calls of the member with the PID o.Parent until that
// process is no longer the parent of this one, or until ctx ends. A nil ctx never
// ends, and a nil o has no token. It waits for [Ask] on the socket of o.Dir, and
// gives it nothing but the result of claude or the reason why there is none. It
// returns an error when there is no token, when a path is not absolute, or when it
// cannot use o.Dir.
//
// Serve changes the working folder, the umask and the session of the process, so
// it needs a process of its own. Not safe for concurrent use.
func Serve(ctx context.Context, o *ServeOptions) error { //nolint:contextcheck // nil has nothing to inherit from.
	if ctx == nil {
		ctx = context.Background()
	}
	return serveWithin(ctx, o, defaultLimits())
}

// serveWithin is Serve with the limits l.
func serveWithin(ctx context.Context, o *ServeOptions, l limits) error {
	if o == nil || value(o.Environ, TokenVar) == "" {
		return errNoToken
	}
	if !filepath.IsAbs(o.Dir) || !filepath.IsAbs(o.Claude) {
		return errRelative
	}
	s := newService(o, l)
	// ctrl+z in the terminal stops each process of its session, and not this one.
	_, _ = syscall.Setsid() //nolint:errcheck // It fails only for a process that leads a group already.
	syscall.Umask(privateMask)
	err := os.Chdir(o.Dir)
	if err == nil {
		err = removeOld()
	}
	if err != nil {
		return fmt.Errorf("the judge is off: %w", err)
	}
	listener, err := listen(ctx)
	if err != nil {
		return fmt.Errorf("the judge is off: %w", err)
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	go func() {
		for os.Getppid() == o.Parent && ctx.Err() == nil {
			time.Sleep(parentLook)
		}
		cancel(errEnded)
	}()
	s.sayf("the judge is on: PID %d", os.Getpid())
	s.run(ctx, listener)
	s.sayf("the judge ends: %v", context.Cause(ctx))
	return nil
}

// removeOld removes from the working folder what an older service left: its socket
// and the folders of its calls. It follows no link.
func removeOld() error {
	entries, err := os.ReadDir(".")
	if err != nil {
		return fmt.Errorf("read the folder: %w", err)
	}
	for _, e := range entries {
		if e.Name() != socketFile && !strings.HasPrefix(e.Name(), callPrefix) {
			continue
		}
		err = os.RemoveAll(e.Name())
		if err != nil {
			return fmt.Errorf("remove an old file: %w", err)
		}
	}
	return nil
}

// listen returns the listener of the socket in the working folder. A service that
// ends late does not remove the socket of the next one.
func listen(ctx context.Context) (net.Listener, error) {
	l, err := (&net.ListenConfig{}).Listen(ctx, "unix", socketFile)
	if err != nil {
		return nil, fmt.Errorf("the socket: %w", err)
	}
	if u, ok := l.(*net.UnixListener); ok {
		u.SetUnlinkOnClose(false)
	}
	// The umask leaves the x bit of the owner. The mode of the folder covers the
	// moment before this line.
	err = os.Chmod(socketFile, socketPerm)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("the socket: %w", err), l.Close())
	}
	return l, nil
}

// service makes the calls of one member.
type service struct {
	dir, claude string
	env         []string // env is what claude gets of the variables of the caller.
	log         io.Writer
	limits      limits
	name        func() string // name returns the name of the folder of a call.

	mu   sync.Mutex  // mu guards the fields below.
	busy bool        // busy tells that a call runs.
	last []time.Time // last holds the begin of each call of the last hour.
}

func newService(o *ServeOptions, l limits) *service {
	log := o.Log
	if log == nil {
		log = io.Discard
	}
	return &service{dir: o.Dir, claude: o.Claude, env: callEnv(o.Environ), log: log, limits: l, name: callName}
}

// sayf writes a line with the time to the log.
func (s *service) sayf(format string, a ...any) {
	line := time.Now().UTC().Format(time.RFC3339) + " " + fmt.Sprintf(format, a...) + "\n"
	_, _ = io.WriteString(s.log, line) //nolint:errcheck // A full disk does not end the service.
}

// run answers each connection of l until ctx ends, and then waits for the last
// one.
func (s *service) run(ctx context.Context, l net.Listener) {
	stop := context.AfterFunc(ctx, func() { _ = l.Close() }) //nolint:errcheck // Accept returns the error.
	defer stop()
	var all sync.WaitGroup
	defer all.Wait()
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		all.Go(func() { s.handle(ctx, c) })
	}
}

// handle reads the text of c, makes the call and sends the reply.
func (s *service) handle(ctx context.Context, c net.Conn) {
	defer c.Close() //nolint:errcheck // The stand-in sees a short reply.
	begin := time.Now()
	_ = c.SetReadDeadline(begin.Add(s.limits.read)) //nolint:errcheck // The read has the error.
	// The end of the member does not wait for a text.
	stop := context.AfterFunc(ctx, func() { _ = c.SetReadDeadline(time.Unix(1, 0)) }) //nolint:errcheck // As above.
	defer stop()
	text, err := io.ReadAll(io.LimitReader(c, int64(s.limits.text)+1))
	var r reply
	if err != nil {
		err = fmt.Errorf("%w did not come in %g seconds", errText, s.limits.read.Seconds())
	} else {
		r.Answer, err = s.answer(ctx, text)
	}
	end := "answer"
	if err != nil {
		r.Error, end = err.Error(), err.Error()
	}
	s.sayf("%d bytes, %.1f s: %s", len(text), time.Since(begin).Seconds(), end)
	_ = json.NewEncoder(c).Encode(r) //nolint:errcheck,errchkjson // The stand-in went away.
}

// answer returns the answer of claude to text, in the limits of the service.
func (s *service) answer(ctx context.Context, text []byte) ([]byte, error) {
	if len(text) > s.limits.text {
		return nil, fmt.Errorf("%w is longer than %d KiB", errText, s.limits.text/kib)
	}
	if len(bytes.TrimSpace(text)) == 0 {
		return nil, errEmpty
	}
	text, err := plain(text)
	if err != nil {
		return nil, err
	}
	err = s.enter()
	if err != nil {
		return nil, err
	}
	defer s.leave()
	return s.call(ctx, text)
}

// enter takes the one place for a call, or returns the reason why there is none.
func (s *service) enter() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.busy {
		return errBusy
	}
	s.last = slices.DeleteFunc(s.last, func(t time.Time) bool { return time.Since(t) > time.Hour })
	if len(s.last) >= s.limits.hourly {
		return fmt.Errorf("%w %d calls in the last hour", errHourly, s.limits.hourly)
	}
	s.last, s.busy = append(s.last, time.Now()), true
	return nil
}

// leave gives the place back.
func (s *service) leave() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.busy = false
}
