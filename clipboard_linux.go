// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/PalWorks/whatscli/config"
	"github.com/adrg/xdg"
)

const clipboardLimit = 16 * 1024 * 1024

type limitedClipboard struct {
	bytes.Buffer
	limit int
}

func (b *limitedClipboard) Write(data []byte) (int, error) {
	if len(data) > b.limit-b.Len() {
		return 0, errors.New("clipboard exceeds the size limit")
	}
	return b.Buffer.Write(data)
}

func clipboardRead(mime string, limit int) ([]byte, error) {
	operation, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	args := []string{"--no-newline", "--type", mime}
	if mime == "" {
		args = []string{"--list-types"}
	}
	command := exec.CommandContext(operation, "wl-paste", args...)
	output := &limitedClipboard{limit: limit}
	command.Stdout = output
	command.WaitDelay = 100 * time.Millisecond
	if err := command.Run(); err != nil {
		return nil, errors.New("Wayland clipboard is unavailable or has no requested format")
	}
	return output.Bytes(), nil
}

func clipboardWrite(text string) error {
	operation, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	command := exec.CommandContext(operation, "wl-copy", "--type", "text/plain;charset=utf-8")
	command.Stdin = strings.NewReader(text)
	if err := command.Run(); err != nil {
		return errors.New("Wayland clipboard copy failed")
	}
	return nil
}

func clipboardFileURI(data string) (string, error) {
	var paths []string
	for _, line := range strings.Split(strings.ReplaceAll(data, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		uri, err := url.Parse(line)
		if err != nil || uri.Scheme != "file" || uri.User != nil || (uri.Host != "" && uri.Host != "localhost") || uri.RawQuery != "" || uri.Fragment != "" || !filepath.IsAbs(uri.Path) {
			return "", errors.New("clipboard must contain a local file URI")
		}
		if strings.ContainsAny(uri.Path, "\x00\r\n") {
			return "", errors.New("invalid clipboard path")
		}
		paths = append(paths, uri.Path)
	}
	if len(paths) != 1 {
		return "", errors.New("copy exactly one file to attach")
	}
	info, err := os.Stat(paths[0])
	if err != nil || !info.Mode().IsRegular() {
		return "", errors.New("clipboard file is not a readable regular file")
	}
	return paths[0], nil
}

// stageClipboardAttachment only prepares a command. The user reviews the
// attachment path and presses Enter before any network upload is requested.
func stageClipboardAttachment() (command, path string, temporary bool, err error) {
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		return "", "", false, errors.New("clipboard attachments require a Wayland session and wl-clipboard")
	}
	raw, err := clipboardRead("", 4096)
	if err != nil {
		return "", "", false, err
	}
	formats := "\n" + string(raw) + "\n"
	fileFormat := ""
	if strings.Contains(formats, "\ntext/uri-list\n") {
		fileFormat = "text/uri-list"
	} else if strings.Contains(formats, "\nx-special/gnome-copied-files\n") {
		fileFormat = "x-special/gnome-copied-files"
	}
	if fileFormat != "" {
		raw, err := clipboardRead(fileFormat, 65536)
		if err != nil {
			return "", "", false, err
		}
		listing := string(raw)
		if fileFormat == "x-special/gnome-copied-files" {
			operation, tail, ok := strings.Cut(listing, "\n")
			if !ok || (strings.TrimSpace(operation) != "copy" && strings.TrimSpace(operation) != "cut") {
				return "", "", false, errors.New("invalid GNOME clipboard file list")
			}
			listing = tail
		}
		path, err := clipboardFileURI(listing)
		return "upload", path, false, err
	}
	if !strings.Contains(formats, "\nimage/png\n") {
		return "", "", false, errors.New("copy a PNG image or one file; use Ctrl+V for text")
	}
	raw, err = clipboardRead("image/png", clipboardLimit)
	if err != nil {
		return "", "", false, err
	}
	if !bytes.HasPrefix(raw, []byte{137, 80, 78, 71, 13, 10, 26, 10}) {
		return "", "", false, errors.New("clipboard image is not PNG")
	}
	dir := filepath.Join(xdg.CacheHome, "whatscli")
	// Reject a symlink app directory before staging content.
	if err := config.PrivateDirectory(dir); err != nil {
		return "", "", false, err
	}
	file, err := os.CreateTemp(dir, "clipboard-*.png")
	if err != nil {
		return "", "", false, err
	}
	path = file.Name()
	if _, err = file.Write(raw); err != nil {
		file.Close()
		os.Remove(path)
		return "", "", false, err
	}
	if err = file.Close(); err != nil {
		os.Remove(path)
		return "", "", false, err
	}
	return "sendimage", path, true, nil
}

func handleClipboardAttachment() {
	saveDraft()
	chat := ctx.CurrentReceiver.Id
	if chat == "" {
		PrintText("Open a chat before attaching clipboard content.")
		return
	}
	startUIWork(func() {
		command, path, temporary, err := stageClipboardAttachment()
		accepted := queueUI(func() {
			if err != nil {
				PrintError(err)
				return
			}
			if temporary {
				ctx.ClipboardFiles = append(ctx.ClipboardFiles, path)
			}
			if ctx.CurrentReceiver.Id != chat {
				PrintText("Chat changed; request the attachment again in the intended chat.")
				return
			}
			beginInputCommand(commandPrefix() + command + " " + path)
			PrintText("Review the attachment path, then press Enter to send.")
		})
		if !accepted && temporary {
			os.Remove(path)
		}
	})
}

func cleanupClipboardFiles(paths []string) {
	for _, path := range paths {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			fmt.Fprintln(os.Stderr, "wa: a temporary clipboard image could not be removed")
		}
	}
}
