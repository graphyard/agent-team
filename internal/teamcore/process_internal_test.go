// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// TestProcessesEndDuringTheRead ends a core after the read of its arguments and
// before the read of its environment. The tests that read the real /proc meet
// this order only in some runs. The file with the arguments is a pipe, which
// holds the read there.
func TestProcessesEndDuringTheRead(t *testing.T) {
	t.Parallel()
	const ends, stays = 7, 8
	proc := t.TempDir()
	args := []string{"/usr/bin/" + progCore, roleServe}
	writeProcess(proc, ends, args, nil)
	writeProcess(proc, stays, args, nil)
	folder := filepath.Join(proc, strconv.Itoa(ends))
	pipe := filepath.Join(folder, "cmdline")
	// The status names this user, so only the missing environment tells that the
	// process is gone, and not that this user cannot read it.
	status := fmt.Appendf(nil, "Uid:\t%d\n", os.Getuid())
	err := errors.Join(os.Remove(pipe), syscall.Mkfifo(pipe, filePerm),
		os.WriteFile(filepath.Join(folder, "status"), status, filePerm))
	if err != nil {
		t.Fatal(err)
	}
	type result struct {
		found []Process
		err   error
	}
	done := make(chan result)
	go func() {
		found, scanErr := Processes(proc)
		done <- result{found, scanErr}
	}()
	// The open waits until the scan opens the pipe.
	f, err := os.OpenFile(pipe, os.O_WRONLY, 0) //nolint:gosec // G304: a file of the test.
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.WriteString(strings.Join(args, "\x00") + "\x00")
	err = errors.Join(err, os.Remove(filepath.Join(folder, "environ")), f.Close())
	if err != nil {
		t.Fatal(err)
	}
	got := <-done
	if got.err != nil || len(got.found) != 1 || got.found[0].PID != stays {
		t.Errorf("Processes = %v, %v; want only the process %d", got.found, got.err, stays)
	}
}

// TestParent reads the proc file with the parent of a process.
func TestParent(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 6)
	for name, c := range map[string]struct {
		stat string
		want int
		err  error
	}{
		"a process":                  {"7 (sh) S 5 7 7 0", 5, nil},
		"parentheses in the name":    {"7 (a) S 9 (b)) S 5 7 7 0", 5, nil},
		"no field after the state":   {"7 (sh) S", 0, errNoParent},
		"a parent that is no number": {"7 (sh) S x 7", 0, errNoParent},
		"an empty file":              {"", 0, errNoParent},
		"no file":                    {"", 0, fs.ErrNotExist},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			proc := t.TempDir()
			err := os.Mkdir(filepath.Join(proc, "7"), 0o750)
			if err == nil && !errors.Is(c.err, fs.ErrNotExist) {
				err = os.WriteFile(filepath.Join(proc, "7", "stat"), []byte(c.stat), 0o600)
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := parent(proc, 7)
			if got != c.want || !errors.Is(err, c.err) {
				t.Errorf("parent = %d, %v; want %d, %v", got, err, c.want, c.err)
			}
		})
	}
}
