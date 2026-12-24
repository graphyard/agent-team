// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean

import (
	"os"
	"syscall"
)

// noWait is MNT_NOWAIT of getfsstat(2): it asks no file system for new numbers.
const noWait = 2

// systemMounts returns the mount points of the system.
func systemMounts() ([]string, error) {
	n, err := syscall.Getfsstat(nil, noWait)
	if err != nil {
		return nil, os.NewSyscallError("getfsstat", err)
	}
	// One mount more than the system has now shows that the list is whole.
	list := make([]syscall.Statfs_t, n+1)
	n, err = syscall.Getfsstat(list, noWait)
	if err != nil {
		return nil, os.NewSyscallError("getfsstat", err)
	}
	if n == 0 || n == len(list) {
		return nil, os.NewSyscallError("getfsstat", syscall.EAGAIN)
	}
	mounts := make([]string, 0, n)
	for i := range list[:n] {
		var name []byte
		for _, b := range list[i].Mntonname {
			if b == 0 {
				break
			}
			name = append(name, byte(b))
		}
		mounts = append(mounts, string(name))
	}
	return mounts, nil
}
