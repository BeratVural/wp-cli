// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// PrivateFile creates an empty private file before a library opens it. Existing
// symlinks and non-regular files are rejected rather than followed.
func PrivateFile(path string) error {
	if err := PrivateDirectory(filepath.Dir(path)); err != nil {
		return err
	}

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err == nil {
		return f.Close()
	}
	if !os.IsExist(err) {
		return err
	}
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	f = os.NewFile(uintptr(fd), path)
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("private file is not a regular file: %s", path)
	}
	return f.Chmod(0600)
}

// PrivateDirectory provisions an app-owned private directory and rejects a
// symlink in its place. It does not create a sentinel file or lock.
func PrivateDirectory(dir string) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("private directory is not a regular directory: %s", dir)
	}
	return os.Chmod(dir, 0700)
}

// PrivateSQLiteFile also tightens existing crash-recovery sidecars before the
// SQLite library opens them. Missing sidecars are not created speculatively.
func PrivateSQLiteFile(path string) error {
	if err := PrivateFile(path); err != nil {
		return err
	}
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		if _, err := os.Lstat(path + suffix); os.IsNotExist(err) {
			continue
		} else if err != nil {
			return err
		}
		if err := PrivateFile(path + suffix); err != nil {
			return err
		}
	}
	return nil
}
