// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile_test

import (
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// TestRoundNumberIsNamed checks that the placeholder of ROUND in each brief
// template, and the message of a wrong ROUND, say which number it has: that of the
// round file, and in a verdict brief the VERDICT NUMBER.
func TestRoundNumberIsNamed(t *testing.T) {
	t.Parallel()
	const ofFile = " <k> for the round file brief-<member>-fix-<k>.md>"
	kinds := map[string]string{
		tChangeBrief: "Fix round" + ofFile, tReviewBrief: "Review round" + ofFile,
		tVerdictBrief: "Verdict <n> for a round file, where <n> is the VERDICT NUMBER>",
	}
	compared := testutil.CountCases(t, 3)
	for tmpl, kind := range kinds {
		t.Run(tmpl, func(t *testing.T) {
			t.Parallel()
			defer compared()
			want := "<first brief, or " + kind
			if got := value(t, tmpl, "ROUND"); got != want {
				t.Errorf("ROUND = %q, want %q", got, want)
			}
		})
	}
	wrong := round(t, 1, fileBriefDev).with(t, "ROUND", "Fix round 2").text("Brief")
	r := run(t, goodFolder(t).with(fileRoundOneDev, wrong))
	want := "use Fix round 1 or Review round 1"
	if got := messages(r); !strings.Contains(got, want) {
		t.Errorf("message %q lacks %q", got, want)
	}
}
