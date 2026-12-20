// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"fmt"
	"io/fs"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/graphyard/agent-team/internal/testutil"
)

// A lesson ID of each form.
const (
	oldID = "I-1"
	newID = "L-20261216-a3f9c2"
)

// lessonRef matches a lesson ID in a text, also a malformed one such as I-012,
// so that deadRefs reports it. lessonIDPattern holds the two forms.
var lessonRef = regexp.MustCompile(`\b(?:I-\d\w*|L-\d\w*(?:-\w+)?)\b`)

// lessonStatuses reads the status of each lesson file of this repository.
func lessonStatuses(t *testing.T) map[string]string {
	t.Helper()
	folder := readLessons(os.DirFS(layerDir()), lessonsDir)
	if len(folder.problems) > 0 {
		t.Fatal(strings.Join(folder.problems, "\n"))
	}
	out := map[string]string{}
	for id, l := range folder.lessons {
		out[id] = l.status
	}
	return out
}

// layerRefs returns each lesson ID that a file of the project layer names, by
// file. It skips feedback/, which holds the lesson files and the hand-off, and
// sessions/ and state/, which a build writes.
func layerRefs(layer fs.FS) (map[string][]string, error) {
	out := map[string][]string{}
	err := fs.WalkDir(layer, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name == "feedback" || name == "sessions" || name == "state" {
				return fs.SkipDir
			}
			return nil
		}
		b, err := fs.ReadFile(layer, name)
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}
		if ids := lessonRef.FindAllString(string(b), -1); len(ids) > 0 {
			out[name] = ids
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk the project layer: %w", err)
	}
	return out, nil
}

// deadRefs returns a problem for each ID of refs that has no lesson, or whose
// lesson is not live. status maps each lesson ID to its status.
func deadRefs(status map[string]string, refs map[string][]string) []string {
	live := []string{statusTrial, statusAdopted, statusCandidate}
	var problems []string
	for name, ids := range refs {
		for _, id := range ids {
			s, ok := status[id]
			switch {
			case !ok:
				problems = append(problems, fmt.Sprintf("%s names %s, which has no lesson file", name, id))
			case !slices.Contains(live, s):
				problems = append(problems,
					fmt.Sprintf("%s names %s, whose status is %q, want one of %q", name, id, s, live))
			default:
			}
		}
	}
	return problems
}

// TestLayerRefsSkipsRecordsAndBuilds checks that layerRefs reads the prompt
// files, finds both ID forms, and skips feedback/, sessions/ and state/.
func TestLayerRefsSkipsRecordsAndBuilds(t *testing.T) {
	t.Parallel()
	layer := fstest.MapFS{
		personaFile:                   {Data: []byte("rule of " + oldID + " and " + newID)},
		"fragments/refs.md":           {Data: []byte("I-4; AI-3 is a word, A" + newID + " and " + newID + "x too")},
		"personas/state/y.yaml":       {Data: []byte("I-5")},
		"feedback/lessons/I-9.md":     {Data: []byte("I-9")},
		"sessions/s/system-prompt.md": {Data: []byte("I-9")},
		"state/x":                     {Data: []byte("I-9")},
	}
	got, err := layerRefs(layer)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		personaFile:             {oldID, newID},
		"fragments/refs.md":     {"I-4", newID + "x"},
		"personas/state/y.yaml": {"I-5"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("layerRefs = %v, want %v", got, want)
	}
}

func TestDeadRefs(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, id, status, want string
	}{
		{name: "trial", id: oldID, status: statusTrial},
		{name: "adopted", id: oldID, status: statusAdopted},
		{name: "core candidate", id: newID, status: statusCandidate},
		{name: "retired", id: oldID, status: statusRetired, want: `status is "retired"`},
		{name: "retired new ID", id: newID, status: statusRetired, want: `status is "retired"`},
		{name: "backported", id: oldID, status: statusBackported, want: `status is "backported"`},
		{name: "proposed", id: oldID, status: statusProposed, want: `status is "proposed"`},
		{name: "planned", id: newID, status: statusPlanned, want: `status is "planned"`},
		{name: "no file", id: oldID, want: "has no lesson file"},
		{name: "no file, new ID", id: newID, want: "has no lesson file"},
		{name: "leading zero", id: "I-012", want: "I-012, which has no lesson file"},
		{name: "number zero", id: "I-0", want: "I-0, which has no lesson file"},
		{name: "letter after the number", id: "I-1a", want: "I-1a, which has no lesson file"},
		{name: "upper-case hex", id: "L-20261216-A3F9C2", want: "L-20261216-A3F9C2, which has no lesson file"},
		{name: "short date", id: "L-2026121-a3f9c2", want: "L-2026121-a3f9c2, which has no lesson file"},
		{name: "no hex", id: "L-20261216", want: "L-20261216, which has no lesson file"},
	}
	compared := testutil.CountCases(t, 16)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			status := map[string]string{}
			if tt.status != "" {
				status[tt.id] = tt.status
			}
			refs, err := layerRefs(fstest.MapFS{personaFile: {Data: []byte("Trial `" + tt.id + "`")}})
			if err != nil {
				t.Fatal(err)
			}
			got := strings.Join(deadRefs(status, refs), "\n")
			if (tt.want == "") != (got == "") || !strings.Contains(got, tt.want) {
				t.Errorf("deadRefs = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestLessonReferencesAreLive checks that each lesson ID that a file of the
// project layer names (layerRefs) has a live status. So a retired rule cannot
// stay in a prompt.
func TestLessonReferencesAreLive(t *testing.T) {
	t.Parallel()
	refs, err := layerRefs(os.DirFS(layerDir()))
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) == 0 {
		t.Error("read no lesson reference")
	}
	for _, p := range deadRefs(lessonStatuses(t), refs) {
		t.Error(p)
	}
}
