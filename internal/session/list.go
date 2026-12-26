// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package session

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// List reads the sessions folder dir of a project. It returns the sessions that
// [Open] accepts, the newest build last, and the error of Open for each other
// folder or link, in the order of the names. Sessions with the same build time have
// the order of their IDs. It leaves out a file, and a folder that a build has not
// finished. A dir that is not there has no session. An empty dir is the working
// folder. The error is not nil when List cannot read dir. Safe for concurrent use.
func List(dir string) ([]*Session, []error, error) {
	entries, err := os.ReadDir(filepath.Clean(dir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("read the sessions: %w", err)
	}
	var all []*Session
	var refused []error
	for _, e := range entries {
		if e.Type()&(fs.ModeDir|fs.ModeSymlink) == 0 || strings.HasPrefix(e.Name(), tmpPrefix) {
			continue
		}
		s, err := Open(filepath.Join(dir, e.Name()))
		if err != nil {
			refused = append(refused, err)
			continue
		}
		all = append(all, s)
	}
	slices.SortStableFunc(all, func(a, b *Session) int { return a.Built.Compare(b.Built) })
	return all, refused, nil
}
