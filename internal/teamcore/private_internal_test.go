// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"

	"github.com/graphyard/agent-team/internal/testutil"
)

// TestStopFailsAtPrivateCore checks a stop that cannot end the core that a
// member started: the core of the team is gone, and the error says what failed.
func TestStopFailsAtPrivateCore(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 3)
	for name, c := range map[string]struct {
		at   string // at is the core whose stop starts the fault.
		do   func(tm *team, cancel func())
		want string
	}{
		"ctrl+c": {
			private(dev), func(_ *team, cancel func()) { cancel() },
			"wait for the end of " + private(dev) + ": interrupted",
		},
		"the processes cannot be read": {
			private(dev), func(tm *team, _ func()) {
				tm.check(os.Rename(tm.host.Proc, tm.host.Proc+"-old"))
				tm.write(tm.host.Proc, "")
			}, "read the processes",
		},
		"hc is gone": {
			coreName, func(tm *team, _ func()) {
				tm.check(os.Remove(filepath.Join(value(tm.host.Environ, varPath), progHC)))
			}, "hc is not on the PATH",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			synctest.Test(t, func(t *testing.T) {
				tm := running(t)
				tm.fake.start(private(dev), []string{varSession + "=" + private(dev)})
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				tm.fake.answer = func(_ string, p *program) (int, bool) {
					core := value(p.env, varSession)
					if core == c.at {
						c.do(tm, cancel)
					}
					return 0, core != coreName
				}
				tm.failed(tm.host.Stop(ctx, tm.dir), c.want)
			})
		})
	}
}
