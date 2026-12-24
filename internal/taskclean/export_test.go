// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean

import (
	"context"
	"io"
)

// Hooks is hooks, for the tests outside the package.
type Hooks = hooks

// The steps, for the tests outside the package.
const (
	StepOpen   = stepOpen
	StepCopy   = stepCopy
	StepLink   = stepLink
	StepPart   = stepPart
	StepRecord = stepRecord
	StepEnter  = stepEnter
	StepRemove = stepRemove
	StepHead   = stepHead
	StepForget = stepForget
	StepBranch = stepBranch
	StepResult = stepResult
	StepDone   = stepDone
)

// Mounts is systemMounts, for the tests outside the package.
func Mounts() ([]string, error) { return systemMounts() }

// RunWith is [Run] with the given hooks.
func RunWith(ctx context.Context, out io.Writer, opts Options, h Hooks) error {
	return runWithHooks(ctx, out, opts, h)
}
