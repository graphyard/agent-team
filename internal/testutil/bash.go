// Copyright 2027 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"
)

// NeedBash fails tb unless the bash on the PATH is version major.minor or
// later. A test calls it before it runs bash, with the oldest version that it
// needs. With an older bash, or with none, the test cannot check what its name
// says.
func NeedBash(tb testing.TB, major, minor int) {
	tb.Helper()

	path, err := exec.LookPath("bash")
	if err != nil {
		tb.Fatalf("the test needs bash %d.%d or later: %v", major, minor, err)
	}

	//nolint:gosec // G204: the bash on the PATH, which the tests run.
	cmd := exec.CommandContext(tb.Context(), path, "-c",
		`printf '%s %s' "${BASH_VERSINFO[0]}" "${BASH_VERSINFO[1]}"`)
	var stderr strings.Builder
	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		tb.Fatalf("the version of %s: %v\n%s", path, err, &stderr)
	}

	var got, gotMinor int

	_, err = fmt.Sscan(string(out), &got, &gotMinor)
	if err != nil {
		tb.Fatalf("the version of %s, %q: %v", path, out, err)
	}

	if got < major || got == major && gotMinor < minor {
		tb.Fatalf("the test needs bash %d.%d or later, and %s is bash %d.%d. Put a newer bash first on the PATH; "+
			"on macOS, `brew install bash` gets one", major, minor, path, got, gotMinor)
	}
}
