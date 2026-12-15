// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"errors"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
)

// TestRenderValueListError checks that an unknown variable in a list
// entry fails the render. TestTeamWorkRootVariable reaches this path only
// when Go's map order visits a list before the prompt, so this test pins
// it for the coverage ratchet.
func TestRenderValueListError(t *testing.T) {
	t.Parallel()
	_, err := resolve.RenderVars(map[string]string{}, []any{"ok", "{{team.work_dir}}"})
	if !errors.Is(err, resolve.ErrUnknownVariable) {
		t.Errorf("err = %v, want ErrUnknownVariable", err)
	}
}
