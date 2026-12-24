// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

//go:build linux

package taskclean

import (
	"slices"
	"strings"
	"testing"
)

func TestMountPoints(t *testing.T) {
	t.Parallel()
	const line = "36 35 98:0 /mnt1 PLACE rw,noatime master:1 - ext3 /dev/root rw,errors=continue\n"
	list := strings.Replace(line, "PLACE", `/a\040b`, 1) +
		strings.Replace(line, "PLACE", `/t\011n\012s\134e`, 1) +
		strings.Replace(line, "PLACE", `/a\134040`, 1)
	got, err := mountPoints(list)
	if want := []string{"/a b", "/t\tn\ns\\e", `/a\040`}; err != nil || !slices.Equal(got, want) {
		t.Errorf("the mounts are %q, %v, want %q", got, err, want)
	}
	for _, bad := range []string{"36 35 98:0 /mnt1\n", ""} {
		got, err = mountPoints(bad)
		if err == nil {
			t.Errorf("%q: the mounts are %q, want an error", bad, got)
		}
	}
}
