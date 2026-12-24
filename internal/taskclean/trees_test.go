// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean_test

import (
	"errors"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/taskclean"
)

// change is what happens in the middle of a cleanup of a generated tree.
type change int

const (
	changeNone    change = iota // nothing
	changeStop                  // the run stops, and a second run goes on
	changeSwap                  // a folder becomes a link to the same folder of another task
	changeAdd                   // a file comes
	changeContent               // a file gets another text
	changes                     // the count of the kinds
)

// chooser returns a number from 0 to n-1.
type chooser func(n int) int

// treeResult is what the cleanup of one generated tree did.
type treeResult struct {
	kind    change
	removed int // the files of the task that are gone
	ended   bool
}

// plant writes at most entries files and folders into the task of w, and the
// same names into another task. It returns the text of each file by its path.
func plant(tb testing.TB, w *world, choose chooser, entries, size int) map[string]string {
	tb.Helper()
	names := []string{"a", "b c", "-rf", "x\ny", `q"q`, "ü", "$HOME", "*", ".hidden", "it's"}
	folders, all := []string{""}, map[string]string{taskBrief: briefText}
	for range 1 + choose(entries) {
		path := filepath.Join(folders[choose(len(folders))], names[choose(len(names))])
		if _, taken := all[path]; taken || slices.Contains(folders, path) {
			continue
		}
		if choose(3) == 0 {
			folders = append(folders, path)
			continue
		}
		all[path] = strings.Repeat(names[choose(len(names))], choose(size/3))
	}
	for _, path := range folders[1:] {
		check(tb, os.MkdirAll(filepath.Join(w.task, path), 0o750))
		check(tb, os.MkdirAll(filepath.Join(w.root, otherID, path), 0o750))
	}
	for path, content := range all {
		put(tb, filepath.Join(w.task, path), content)
		put(tb, filepath.Join(w.root, otherID, path), "other "+content)
	}
	return all
}

// disturb returns a hook that makes the change kind before the n-th removal.
func disturb(w *world, kind change, n int) taskclean.Hooks {
	return onStep(taskclean.StepRemove, n, func(path string) error {
		dir := filepath.Dir(path)
		if path == w.task {
			dir = path
		}
		switch kind {
		case changeStop, changes:
			return errStop
		case changeSwap:
			mirror := strings.Replace(dir, taskID, otherID, 1)
			target, err := filepath.Rel(filepath.Dir(dir), mirror)
			return errors.Join(err, os.Rename(dir, dir+"-moved"), os.Symlink(target, dir))
		case changeAdd:
			return os.WriteFile(filepath.Join(dir, "added"), []byte(otherText), 0o600)
		case changeContent:
			if isFolder(path) {
				return nil
			}
			return os.WriteFile(path, []byte(otherText), 0o600)
		case changeNone:
			return nil
		default:
			return errors.ErrUnsupported
		}
	})
}

// cleanTree plants a tree, cleans it up with one change, and checks that
// nothing is lost: everything outside is the same, and each file that is gone
// has its copy.
func cleanTree(tb testing.TB, choose chooser, entries, size int) treeResult {
	tb.Helper()
	w := newWorld(tb, nil)
	all := plant(tb, w, choose, entries, size)
	before := w.outside(tb)
	result := treeResult{kind: change(choose(int(changes)))}
	_, err := w.clean(tb, disturb(w, result.kind, choose(len(all)+2)))
	if errors.Is(err, errStop) {
		_, err = w.clean(tb, taskclean.Hooks{})
	}
	if err != nil && (result.kind == changeNone || result.kind == changeStop) {
		tb.Fatalf("the cleanup failed with the change %d: %v", result.kind, err)
	}
	result.ended = err == nil
	if result.ended && exists(w.task) {
		tb.Error("the cleanup ended, and the task folder is there")
	}
	after := w.outside(tb)
	maps.DeleteFunc(after, func(path, _ string) bool { return strings.Contains(path, taskID+"-moved") })
	same(tb, "outside", after, before)
	for path, content := range all {
		if exists(filepath.Join(w.task, path)) && result.kind != changeSwap {
			continue
		}
		result.removed++
		if got := text(tb, w.archived(path)); got != content {
			tb.Errorf("the copy of %q is %q, want %q", path, got, content)
		}
	}
	return result
}

func TestGeneratedTrees(t *testing.T) {
	t.Parallel()
	const trees = 300
	random := rand.New(rand.NewPCG(20261224, 1)) //nolint:gosec // the trees must be the same in each run
	var kinds [changes]int
	removed, ended := 0, 0
	for range trees {
		r := cleanTree(t, random.IntN, 24, 300)
		kinds[r.kind]++
		removed += r.removed
		if r.ended {
			ended++
		}
	}
	if want := [changes]int{68, 56, 57, 71, 48}; kinds != want {
		t.Errorf("the trees of each change are %v, want %v", kinds, want)
	}
	if wantRemoved, wantEnded := 2082, 132; removed != wantRemoved || ended != wantEnded {
		t.Errorf("%d files went and %d cleanups ended, want %d and %d", removed, ended, wantRemoved, wantEnded)
	}
}

func FuzzCleanup(f *testing.F) {
	for _, seed := range []string{"", "\x05\x00\x01\x02\x03", strings.Repeat("\x07\x03\x01\x09\x02", 30)} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		cleanTree(t, func(n int) int {
			if len(input) == 0 {
				return 0
			}
			b := int(input[0])
			input = input[1:]
			return b % n
		}, 40, 4096)
	})
}
