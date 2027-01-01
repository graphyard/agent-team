// Copyright 2027 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil_test

import (
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// TestNeedBash asks for bash 4.3 in a child whose PATH holds a stand-in that
// prints a version, or no bash. The parent asks the bash of the machine.
func TestNeedBash(t *testing.T) {
	t.Parallel()
	const name, path = "TestNeedBash", "PATH"

	if testutil.ChildValue(path) != "" {
		testutil.NeedBash(t, 4, 3)

		return
	}

	testutil.NeedBash(t, 3, 2)

	tests := map[string]struct{ folder, want string }{
		"3.2":     {testutil.Testdata(t, "bash", "3.2"), "needs bash 4.3 or later"},
		"4.2":     {testutil.Testdata(t, "bash", "4.2"), "is bash 4.2. Put a newer bash first on the PATH"},
		"4.3":     {folder: testutil.Testdata(t, "bash", "4.3")},
		"5.0":     {folder: testutil.Testdata(t, "bash", "5.0")},
		"no bash": {t.TempDir(), "executable file not found"},
		// The failure holds what bash wrote to its standard error.
		"fails": {testutil.Testdata(t, "bash", "broken"), "the cause"},
	}
	compared := testutil.CountCases(t, 6)

	for bash, tt := range tests {
		t.Run(bash, func(t *testing.T) {
			t.Parallel()

			out, passed := testutil.RunChild(t, "^"+name+"$", path, tt.folder)
			compared()

			if passed != (tt.want == "") || !strings.Contains(out, tt.want) {
				t.Errorf("the child passes: %t, output:\n%s\nwant a failure with %q, or a pass with none",
					passed, out, tt.want)
			}
		})
	}
}
