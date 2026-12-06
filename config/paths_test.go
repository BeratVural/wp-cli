// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/adrg/xdg"
)

func testXDG(t *testing.T) string {
	t.Helper()
	saved := Config
	t.Cleanup(func() { xdg.Reload(); Config = saved })
	base := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(base, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(base, "data"))
	xdg.Reload()
	return base
}

func TestReadOnlyConfigAndPurePaths(t *testing.T) {
	base := testXDG(t)
	if err := ReadConfig(); err != nil {
		t.Fatal(err)
	}
	if GetConfigFilePath() != filepath.Join(base, "config", "whatscli", "whatscli.config") {
		t.Fatal("wrong config path")
	}
	if GetSessionFilePath() != filepath.Join(base, "data", "whatscli", "session") {
		t.Fatal("fresh storage did not use XDG_DATA_HOME")
	}
	entries, err := os.ReadDir(base)
	if err != nil || len(entries) != 0 {
		t.Fatalf("inspection wrote files: %v %v", entries, err)
	}
	legacy := filepath.Join(base, "config", "whatscli", "session.db")
	if err := PrivateFile(legacy); err != nil {
		t.Fatal(err)
	}
	if GetSessionFilePath() != filepath.Join(base, "config", "whatscli", "session") {
		t.Fatal("legacy session ignored")
	}
}

func TestInvalidConfigDoesNotReplaceEffectiveSettings(t *testing.T) {
	testXDG(t)
	path := GetConfigFilePath()
	if err := PrivateFile(path); err != nil {
		t.Fatal(err)
	}
	original := Config
	for _, bad := range []string{"[general]\ncmd_prefix =\n", "[ui]\nchat_sidebar_width = not-an-integer\n", "[ui]\nchat_sidebar_width = -1\n", "[general]\ndownload_path = relative\n"} {
		if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if err := ReadConfig(); err == nil {
			t.Fatalf("accepted invalid config %q", bad)
		}
		if Config.General != original.General {
			t.Fatal("invalid config replaced effective settings")
		}
	}
}

func TestSQLitePathEscaping(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keys ?mode=memory#İstanbul.db")
	dsn := SQLiteDSN(path, url.Values{"_busy_timeout": {"5000"}})
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if u.Path != path || u.Fragment != "" || len(u.Query()) != 1 {
		t.Fatalf("path became options: %q", dsn)
	}
}
