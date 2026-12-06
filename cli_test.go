// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PalWorks/whatscli/config"
	"github.com/adrg/xdg"
)

func isolateCLI(t *testing.T) string {
	t.Helper()
	saved := config.Config
	t.Cleanup(func() { xdg.Reload(); config.Config = saved })
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(root, "data"))
	xdg.Reload()
	return root
}

func TestInspectionCommandsHaveNoSideEffects(t *testing.T) {
	root := isolateCLI(t)
	for _, args := range [][]string{{"help"}, {"--help"}, {"version"}, {"--version"}, {"status"}, {"config"}, {"doctor"}, {"--debug", "status"}} {
		var out, stderr bytes.Buffer
		if code := runCLI(args, &out, &stderr); code != 0 {
			t.Fatalf("%v: %d %s", args, code, stderr.String())
		}
		if out.Len() == 0 {
			t.Fatalf("%v had no output", args)
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatalf("inspection changed disk: %v %v", entries, err)
	}
}

func TestCLIRejectsUnsupportedAutomationAndArguments(t *testing.T) {
	isolateCLI(t)
	for _, args := range [][]string{{"send", "recipient"}, {"unknown"}, {"--unknown"}} {
		var out, stderr bytes.Buffer
		if code := runCLI(args, &out, &stderr); code != 2 {
			t.Fatalf("%v exit %d", args, code)
		}
	}
}

func TestStatusRequiresLiveLockAndMatchingOwner(t *testing.T) {
	isolateCLI(t)
	prefix := config.GetSessionFilePath()
	lock, err := lockInstance(prefix + ".lock")
	if err != nil {
		t.Fatal(err)
	}
	reporter, err := newStatusReporter(lock, prefix+".status.json")
	if err != nil {
		lock.Close()
		t.Fatal(err)
	}
	defer reporter.Close()
	status, err := inspectStatus(prefix)
	if err != nil || !status.Running || status.State != "starting" {
		t.Fatalf("initial status: %+v %v", status, err)
	}
	stale := status
	stale.Owner = "previous-process"
	stale.State = "online"
	if err := writeRuntimeStatus(prefix+".status.json", stale); err != nil {
		t.Fatal(err)
	}
	status, err = inspectStatus(prefix)
	if err != nil || status.State == "online" {
		t.Fatalf("stale status trusted: %+v %v", status, err)
	}
	lock.Close()
	status, err = inspectStatus(prefix)
	if err != nil || status.Running {
		t.Fatalf("stale file looked live: %+v %v", status, err)
	}
}

func TestRuntimeStatusRejectsSymlinks(t *testing.T) {
	dir := t.TempDir()
	prefix := filepath.Join(dir, "session")
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, []byte("synthetic"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, prefix+".lock"); err != nil {
		t.Fatal(err)
	}
	if _, err := inspectStatus(prefix); err == nil {
		t.Fatal("followed symlink lock")
	}
}

func TestLogoutWithNoSessionDoesNotPair(t *testing.T) {
	isolateCLI(t)
	var out, stderr bytes.Buffer
	if code := runCLI([]string{"logout"}, &out, &stderr); code != 0 {
		t.Fatalf("%d %s", code, stderr.String())
	}
	if !strings.Contains(out.String(), "history retained") {
		t.Fatal(out.String())
	}
	if _, err := os.Stat(config.GetSessionFilePath() + ".db"); !os.IsNotExist(err) {
		t.Fatal("logout created a device store")
	}
}
