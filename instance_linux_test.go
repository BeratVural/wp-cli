// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"path/filepath"
	"testing"
)

func TestInstanceLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.lock")
	first, err := lockInstance(path)
	if err != nil {
		t.Fatal(err)
	}
	if second, err := lockInstance(path); err == nil {
		second.Close()
		t.Fatal("second connection allowed")
	}
	first.Close()
	third, err := lockInstance(path)
	if err != nil {
		t.Fatalf("lock not released: %v", err)
	}
	third.Close()
}
