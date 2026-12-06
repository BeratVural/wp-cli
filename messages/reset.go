// SPDX-License-Identifier: AGPL-3.0-only

package messages

import (
	"errors"
	"fmt"
	"os"
)

// purgeLocalSession runs only after both stores and their workers have closed.
// It retains configuration, downloaded media and the lifetime lock inode.
func purgeLocalSession(prefix string) error {
	var errs []error
	for _, base := range []string{prefix + ".db", prefix + "_meta.db"} {
		for _, suffix := range []string{"", "-wal", "-shm", "-journal"} {
			path := base + suffix
			info, err := os.Lstat(path)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				errs = append(errs, err)
				continue
			}
			if !info.Mode().IsRegular() {
				errs = append(errs, fmt.Errorf("refusing to remove non-regular session file: %s", path))
				continue
			}
			if err := os.Remove(path); err != nil {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}
