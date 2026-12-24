// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

//go:build live

package teamcore

import (
	"os"
	"strings"
	"testing"
)

// TestLiveContract checks the facts of the contract on the real hc and claude.
// It needs both on the PATH and the token of claude setup-token in
// CLAUDE_CODE_OAUTH_TOKEN. It uses one short turn of the subscription. It has a
// home folder of its own, so it reads and writes no config of the user.
func TestLiveContract(t *testing.T) {
	t.Parallel()
	if os.Getenv(varToken) == "" {
		t.Skipf("%s is not set", varToken)
	}
	environ := without(os.Environ(), func(n string) bool {
		return n == varAgent || strings.HasPrefix(n, "ANTHROPIC_") ||
			(strings.HasPrefix(n, prefixClaude) && n != varToken)
	})
	runContract(t, append(environ, varHome+"="+t.TempDir()))
}
