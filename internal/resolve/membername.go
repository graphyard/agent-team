// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
)

// roundSuffix matches the end of a name that has the form of a round file
// suffix: "-fix-" and digits.
var roundSuffix = regexp.MustCompile(`-fix-\d+$`)

// ErrMemberName is the error when a member name ends in "-fix-" and digits.
// [*MemberNameError] matches it.
var ErrMemberName = errors.New("member name is a round file name")

// MemberNameError is the error when the member Name ends in "-fix-" and
// digits. The brief of the member is the file brief-<Name>.md, and a later
// round of the brief of another member is brief-<member>-fix-<n>.md, so
// brief-developer-fix-1.md would be the first brief of the member
// developer-fix-1 and round 1 of the member developer. It matches
// [ErrMemberName]. The zero value reports an empty name. A *MemberNameError
// is safe for concurrent reads.
type MemberNameError struct {
	// Name is the member name.
	Name string
}

// Error returns `member <name>: the name ends in "-fix-" and digits, so
// brief-<name>.md is also a round file of the form
// brief-<member>-fix-<n>.md`. A nil e returns the text of [ErrMemberName].
func (e *MemberNameError) Error() string {
	if e == nil {
		return ErrMemberName.Error()
	}
	return fmt.Sprintf(`member %s: the name ends in "-fix-" and digits, `+
		`so brief-%s.md is also a round file of the form brief-<member>-fix-<n>.md`, e.Name, e.Name)
}

// Unwrap returns [ErrMemberName].
func (*MemberNameError) Unwrap() error { return ErrMemberName }

// checkMemberNames returns a [*MemberNameError] for the first member of
// members, by name, whose name ends in "-fix-" and digits. The team schema
// does not hold this rule, because a schema error is not a typed error with
// this message.
func checkMemberNames(members map[string]*memberState) error {
	for _, name := range slices.Sorted(maps.Keys(members)) {
		if roundSuffix.MatchString(name) {
			return &MemberNameError{Name: name}
		}
	}
	return nil
}
