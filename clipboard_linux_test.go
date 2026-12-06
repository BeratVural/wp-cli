// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/adrg/xdg"
)

func fakeClipboard(t *testing.T, formats string, content []byte) string {
	t.Helper()
	dir := t.TempDir()
	fixture := filepath.Join(dir, "fixture")
	capture := filepath.Join(dir, "capture")
	for name, script := range map[string]string{
		"wl-paste": "#!/bin/sh\nif [ \"$1\" = --list-types ]; then printf '%s\\n' \"$WA_TEST_TYPES\"; else /bin/cat \"$WA_TEST_CLIPBOARD\"; fi\n",
		"wl-copy":  "#!/bin/sh\n/bin/cat > \"$WA_TEST_CAPTURE\"\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(fixture, content, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("WAYLAND_DISPLAY", "synthetic")
	t.Setenv("WA_TEST_TYPES", formats)
	t.Setenv("WA_TEST_CLIPBOARD", fixture)
	t.Setenv("WA_TEST_CAPTURE", capture)
	t.Cleanup(xdg.Reload)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(dir, "cache"))
	xdg.Reload()
	return capture
}

func TestWaylandTextClipboardUsesNativeHelpers(t *testing.T) {
	capture := fakeClipboard(t, "text/plain;charset=utf-8", []byte("İstanbul\nMerhaba 👋"))
	text, err := safeReadClipboard()
	if err != nil || text != "İstanbul\nMerhaba 👋" {
		t.Fatalf("paste: %q %v", text, err)
	}
	if err := safeWriteClipboard(text); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(capture)
	if err != nil || string(data) != text {
		t.Fatal("copy payload changed")
	}
}

func TestClipboardImageStagingIsPrivateAndDoesNotSend(t *testing.T) {
	png := []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 0}
	fakeClipboard(t, "image/png", png)
	command, path, temporary, err := stageClipboardAttachment()
	if err != nil || command != "sendimage" || !temporary {
		t.Fatalf("stage: %s %v %v", command, temporary, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("clipboard image not private")
	}
	cleanupClipboardFiles([]string{path})
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("staged image not cleaned")
	}
}

func TestClipboardLocalFileURIAndRejection(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Türkçe file  name.txt")
	if err := os.WriteFile(path, []byte("synthetic"), 0600); err != nil {
		t.Fatal(err)
	}
	uri := (&url.URL{Scheme: "file", Path: path}).String()
	fakeClipboard(t, "text/uri-list", []byte("# copied file\r\n"+uri+"\r\n"))
	command, staged, temporary, err := stageClipboardAttachment()
	if err != nil || command != "upload" || staged != path || temporary {
		t.Fatalf("file stage failed: %q %v", staged, err)
	}
	for _, bad := range []string{"https://example.com/file", "file://remote/etc/passwd", uri + "\n" + uri, "file:///tmp/a%0ab", uri + "?command=exec"} {
		if _, err := clipboardFileURI(bad); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
}

func TestClipboardOutputLimit(t *testing.T) {
	output := &limitedClipboard{limit: 4}
	if _, err := output.Write([]byte("12345")); err == nil || output.Len() != 0 {
		t.Fatal("clipboard allocation limit bypassed")
	}
}

func TestGNOMECopiedFileFormat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "GNOME file.txt")
	if err := os.WriteFile(path, []byte("synthetic"), 0600); err != nil {
		t.Fatal(err)
	}
	uri := (&url.URL{Scheme: "file", Path: path}).String()
	fakeClipboard(t, "x-special/gnome-copied-files", []byte("copy\n"+uri+"\n"))
	command, staged, temporary, err := stageClipboardAttachment()
	if err != nil || command != "upload" || staged != path || temporary {
		t.Fatalf("GNOME clipboard: %q %v", staged, err)
	}
}
