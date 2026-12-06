// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/adrg/xdg"
)

func TestConfigPrivateAndMalformedPreserved(t *testing.T) {
	savedPath := configFilePath
	t.Cleanup(func() { xdg.Reload(); configFilePath = savedPath })
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	xdg.Reload()
	if err := InitConfig(); err != nil {
		t.Fatal(err)
	}
	path := GetConfigFilePath()
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("config mode: %v %v", info, err)
	}
	bad := []byte("[unterminated")
	if err := os.WriteFile(path, bad, 0600); err != nil {
		t.Fatal(err)
	}
	if err := InitConfig(); err == nil {
		t.Fatal("accepted malformed config")
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != string(bad) {
		t.Fatal("malformed config overwritten")
	}
}

func TestPrivateFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "private", "session.db")
	if err := PrivateFile(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("synthetic session"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if err := PrivateFile(path); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]os.FileMode{path: 0600, filepath.Dir(path): 0700} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != want {
			t.Fatalf("mode %s: %o", path, info.Mode().Perm())
		}
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "synthetic session" {
		t.Fatalf("existing contents changed: %q %v", data, err)
	}
}

func TestPrivateFileRejectsSymlinkAndDirectory(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, []byte("untouched"), 0644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := PrivateFile(link); err == nil {
		t.Fatal("accepted symlink")
	}
	info, _ := os.Stat(target)
	if info.Mode().Perm() != 0644 {
		t.Fatal("changed symlink target")
	}
	if err := PrivateFile(dir); err == nil {
		t.Fatal("accepted directory")
	}
	parentLink := filepath.Join(t.TempDir(), "linked-dir")
	if err := os.Symlink(dir, parentLink); err != nil {
		t.Fatal(err)
	}
	if err := PrivateFile(filepath.Join(parentLink, "new")); err == nil {
		t.Fatal("accepted symlink directory")
	}
}

func TestExistingSQLiteSidecarsBecomePrivate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.db")
	for _, suffix := range []string{"", "-wal", "-shm", "-journal"} {
		if err := os.WriteFile(path+suffix, []byte("synthetic"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := PrivateSQLiteFile(path); err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{"", "-wal", "-shm", "-journal"} {
		info, err := os.Stat(path + suffix)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatalf("sidecar mode: %v %v", info, err)
		}
	}
}
