// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude

// SendMessageHook calls hookScript for the tests.
func SendMessageHook(member string, recipients []string) []byte {
	return hookScript(member, "", recipients)
}
