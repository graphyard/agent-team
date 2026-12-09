// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// repoRoot is the root of the repository, seen from this package.
const repoRoot = "../.."

// progressPattern matches slice names and progress words. Go doc comments
// describe the current behavior only. Progress belongs in the status lines of
// docs/.
const progressPattern = `\bS[0-9]{1,2}(?:[a-z][0-9]*)?\b|(?i)\bfor now\b|\bnot yet\b|\bin this slice\b`

// skippedDir reports whether name is a directory that holds no source of the two modules.
func skippedDir(name string) bool {
	switch name {
	case ".git", ".worktrees", ".superpowers", "bin", "testdata", "node_modules":
		return true
	default:
		return false
	}
}

// goFiles returns the .go files under root, without the skipped directories.
func goFiles(root string) ([]string, error) {
	var files []string

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir() && path != root && skippedDir(d.Name()):
			return filepath.SkipDir
		case !d.IsDir() && strings.HasSuffix(path, ".go"):
			files = append(files, path)
		default:
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", root, err)
	}

	return files, nil
}

// progressComments returns one finding for each comment of the file at path
// that words matches. It parses the file in its own FileSet, so that
// parallel calls share no state.
func progressComments(path string, words *regexp.Regexp) ([]string, error) {
	fset := token.NewFileSet()

	f, err := parser.ParseFile(fset, path, nil, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}

	var found []string

	for _, group := range f.Comments {
		for _, c := range group.List {
			if m := words.FindString(c.Text); m != "" {
				pos := fset.Position(c.Pos())
				found = append(found, fmt.Sprintf("%s: comment refers to progress (%q): %s", pos, m, c.Text))
			}
		}
	}

	return found, nil
}

func TestNoSliceReferencesInGoComments(t *testing.T) {
	t.Parallel()

	files, err := goFiles(repoRoot)
	if err != nil || len(files) == 0 {
		t.Fatalf("goFiles() = %d files, %v", len(files), err)
	}

	words := regexp.MustCompile(progressPattern)

	for _, path := range files {
		// The name is the path from the repository root, with ":" for "/", so
		// that -run can select one file.
		rel, err := filepath.Rel(repoRoot, path)
		if err != nil {
			t.Fatal(err)
		}

		t.Run(strings.ReplaceAll(filepath.ToSlash(rel), "/", ":"), func(t *testing.T) {
			t.Parallel()

			found, err := progressComments(path, words)
			if err != nil {
				t.Fatal(err)
			}

			for _, f := range found {
				t.Error(f)
			}
		})
	}
}

// TestProgressPattern pins the slice names and progress words that
// progressPattern finds, and words that it does not find.
func TestProgressPattern(t *testing.T) {
	t.Parallel()

	words := regexp.MustCompile(progressPattern)

	for _, tc := range []struct {
		text string
		want bool
	}{
		{text: "as in S4", want: true},
		{text: "(S10 decision 3)", want: true},
		{text: "(S4t decision 8)", want: true},
		{text: "the S4e1 slice", want: true},
		{text: "S4b.", want: true},
		{text: "for now", want: true},
		{text: "not yet", want: true},
		{text: "S100 is a size", want: false},
		{text: "an S4ab label", want: false},
		{text: "SS4", want: false},
		{text: "the S4ex field", want: false},
	} {
		t.Run(tc.text, func(t *testing.T) {
			t.Parallel()

			if got := words.MatchString(tc.text); got != tc.want {
				t.Errorf("progressPattern matches %q = %v, want %v", tc.text, got, tc.want)
			}
		})
	}
}
