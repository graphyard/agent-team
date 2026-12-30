// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package session

import "github.com/graphyard/agent-team/internal/claude"

// WriteLaunch calls launchScript for the tests, so that they can give it
// env keys that the schemas reject first.
func WriteLaunch(id, member, private, workRoot string, out *claude.Output) ([]byte, error) {
	return launchScript(id, member, private, workRoot, "", out)
}

// StandInScript calls standIn for the tests.
func StandInScript(folder string) []byte { return standIn(folder) }

// WriteLaunchWithJudge is WriteLaunch with no work root, for a member with the
// judge folder judge.
func WriteLaunchWithJudge(id, member, private, judge string, out *claude.Output) ([]byte, error) {
	return launchScript(id, member, private, "", judge, out)
}
