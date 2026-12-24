// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean

import (
	"errors"
	"os"
	"strings"
)

// pointField is the place of the mount point in a line of mountinfo.
const pointField = 4

var errMountInfo = errors.New("/proc/self/mountinfo has an unknown form")

// systemMounts returns the mount points of the system.
func systemMounts() ([]string, error) {
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return nil, err //nolint:wrapcheck // the error names the file
	}
	return mountPoints(string(data))
}

// mountPoints returns the mount points of a text in the form of
// /proc/self/mountinfo. The system writes four characters as octal numbers.
func mountPoints(list string) ([]string, error) {
	unescape := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	var mounts []string
	for line := range strings.Lines(list) {
		fields := strings.Split(strings.TrimSuffix(line, "\n"), " ")
		if len(fields) <= pointField {
			return nil, errMountInfo
		}
		mounts = append(mounts, unescape.Replace(fields[pointField]))
	}
	if len(mounts) == 0 {
		return nil, errMountInfo
	}
	return mounts, nil
}
