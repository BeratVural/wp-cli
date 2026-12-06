// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"fmt"
	"os"

	"github.com/PalWorks/whatscli/config"
	"golang.org/x/sys/unix"
)

func privateUmask() { unix.Umask(0077) }

// lockInstance holds an advisory lock for the entire process lifetime. The
// lock file is never unlinked, avoiding races between different inodes.
// The kernel releases the lock on crashes.
func lockInstance(path string) (*os.File, error) {
	if err := config.PrivateFile(path); err != nil {
		return nil, err
	}
	fd, err := unix.Open(path, unix.O_RDWR|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), path)
	if err := unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB); err != nil {
		f.Close()
		return nil, fmt.Errorf("another wa instance owns this session; close it first")
	}
	return f, nil
}
