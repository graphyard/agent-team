// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil_test

import (
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// TestPagePart checks that a part needs its page, its start and its end.
func TestPagePart(t *testing.T) {
	t.Parallel()
	const page, start = "README.md", "# agent-"
	if got := testutil.PagePart(t, page, start, "\n"); got != "team" {
		t.Errorf("the part is %q, want %q", got, "team")
	}
	if got := testutil.PagePart(t, page, start, ""); !strings.Contains(got, "\n## ") {
		t.Errorf("the part to the end of the page has no section: %q", got)
	}
	compared := testutil.CountCases(t, 4)
	for name, args := range map[string][3]string{
		"no page":                        {"no-page.md", start, "\n"},
		"no start":                       {page, "\nno such start", "\n"},
		"no end":                         {page, start, "\nno such end"},
		"no start, and no end asked for": {page, "\nno such start", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			r := &recorder{}
			done := make(chan struct{})
			go func() {
				defer close(done)
				testutil.PagePart(r, args[0], args[1], args[2])
			}()
			<-done
			if len(r.fatals) != 1 {
				t.Errorf("%d fatal messages, want 1", len(r.fatals))
			}
		})
	}
}
