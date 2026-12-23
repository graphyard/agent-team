// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/taskfile"
	"github.com/graphyard/agent-team/internal/testutil"
)

// checkIgnoringCase writes the folder in and checks it on a disk that ignores
// case for the files of aliases.
func checkIgnoringCase(t *testing.T, in files, aliases []string, names ...string) *taskfile.Result {
	t.Helper()
	dir := writeFolder(t, in)
	paths := make([]string, len(aliases))
	for i, a := range aliases {
		paths[i] = filepath.Join(dir, pathOf(a))
	}
	r, err := taskfile.CheckWith(testutil.IgnoreCase(t, paths...), dir, names, coreTemplates(t))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// folderReport is a folder of outputs/ with the name of a report.
const folderReport = "report-qa.md"

// TestCheckBuildsOnExactName checks that BUILDS ON names a file only by its
// name on the disk, also on a disk that ignores case, and never a folder.
func TestCheckBuildsOnExactName(t *testing.T) {
	t.Parallel()
	cases := []struct {
		builds, alias string
		bad           bool
	}{
		{builds: fileBriefDev},
		{builds: fileLog},
		{builds: "Brief-developer.md", alias: "briefs/Brief-developer.md", bad: true},
		{builds: "Log.md", alias: "Log.md", bad: true},
		{builds: folderReport, bad: true},
	}
	compared := testutil.CountCases(t, 5)
	for _, tc := range cases {
		t.Run(tc.builds, func(t *testing.T) {
			t.Parallel()
			compared()
			in := goodFolder(t).with(fileLog, "x").with("outputs/"+folderReport+"/x", "x").
				with(fileRoundOneDev, round(t, 1, tc.builds).text("Brief"))
			var aliases []string
			if tc.alias != "" {
				aliases = []string{tc.alias}
			}
			r := checkIgnoringCase(t, in, aliases, fileRoundOneDev)
			if !tc.bad {
				wantKinds(t, r)
				return
			}
			wantKinds(t, r, one(fileRoundOneDev, kBadValue)...)
		})
	}
}

// TestCheckArgumentExactName checks that a named file whose name on the disk
// differs by case does not exist, also on a disk that ignores case.
func TestCheckArgumentExactName(t *testing.T) {
	t.Parallel()
	const onDisk = "Report-developer.md"
	in := goodFolder(t).without(fileReportDev).with("outputs/"+onDisk, "x")
	r := checkIgnoringCase(t, in, []string{fileReportDev}, fileReportDev)
	wantKinds(t, r, one(fileReportDev, kFileName)...)
	if len(r.Problems) != 1 || !strings.Contains(r.Problems[0].Message, "does not exist") {
		t.Errorf("problems = %+v, want one that says the file does not exist", r.Problems)
	}
}
