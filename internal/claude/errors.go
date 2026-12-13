// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude

import (
	"errors"
	"fmt"
)

// ErrPluginCollision matches the [*PluginCollisionError] that [Map] returns.
var ErrPluginCollision = errors.New("plugin name collision")

// PluginCollisionError reports two plugin folders with the same base name.
// It matches [ErrPluginCollision]. A *PluginCollisionError is safe for
// concurrent reads.
type PluginCollisionError struct {
	Name string // Name is the shared base name.
	A, B string // A and B are the two source folders.
}

// Error returns "plugins <a> and <b> both named <name>".
func (e *PluginCollisionError) Error() string {
	return fmt.Sprintf("plugins %s and %s both named %s", e.A, e.B, e.Name)
}

// Unwrap returns [ErrPluginCollision].
func (*PluginCollisionError) Unwrap() error { return ErrPluginCollision }

// ErrBadValue matches the [*ValueError] that [Map] returns.
var ErrBadValue = errors.New("bad persona value")

// ValueError reports a persona value that has the wrong type or is missing
// where Claude needs it. It matches [ErrBadValue]. A *ValueError is safe for
// concurrent reads.
type ValueError struct {
	Member string // Member is the member name.
	Key    string // Key is the dotted persona key, such as "tools.deny".
	Want   string // Want describes the expected value.
}

// Error returns "member <member>: persona <key> must be <want>".
func (e *ValueError) Error() string {
	return fmt.Sprintf("member %s: persona %s must be %s", e.Member, e.Key, e.Want)
}

// Unwrap returns [ErrBadValue].
func (*ValueError) Unwrap() error { return ErrBadValue }
